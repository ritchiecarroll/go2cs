// GoroutineThreadPool.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Threading;

namespace go.golib;

/// <summary>
/// Reuses goroutine-sized threads for goroutines (<see cref="Goroutine.Start(Action)"/>) and
/// <see cref="Coro"/> bodies, so starting one costs a hand-off rather than a thread creation.
/// </summary>
/// <remarks>
/// <para>
/// <b>Why.</b> A goroutine needs a stack of its own, and a fresh thread with the goroutine stack reserve
/// (<see cref="Goroutine.StackReserve"/>) costs on the order of 100 µs to create and hand-shake -- for a
/// coro, once per <c>iter.Pull</c> and once per range-over-func loop, measured at ~110 µs a loop against
/// ~1 µs for the thread-pool hand-off it replaced. Thread creation also does not scale: 6-9.5k threads a
/// second on a 16-thread laptop whether 1 creator asks or 100, so a program starting goroutines by the
/// million (runtime's TestChanSendBarrier, 10M) spent its life there and starved every other test beside
/// it (2026-10-23). An idle worker waits for its next body instead.
/// </para>
/// <para>
/// <b>What a worker carries between bodies: NOTHING.</b> Each body mints its own goroutine identity
/// (<see cref="Goroutine.Run(Action, SyncTestBubble?)"/>), runs under the ExecutionContext its creator
/// captured -- exactly what a new thread's start would have flowed, so AsyncLocals (pprof labels, the
/// test host's current test) are the creator's -- and after it the worker resets every thread-static
/// the tree declares (<see cref="GoroutineThreadState"/>), whose census a GolibTests guard keeps
/// complete.
/// </para>
/// <para>
/// <b>Bounded.</b> At most <see cref="MaxIdle"/> workers wait at once, and an idle worker exits after
/// <see cref="IdleTimeout"/>, so an idle program holds no extra threads. Demand beyond the idle set
/// creates threads exactly as before; nothing ever waits for a worker. The exception is a thread the
/// kernel ties something else to (<see cref="GoroutineThreadState.KeepThread"/>), which never exits idle.
/// On Linux a program that is about to run out of memory mappings for one more thread ends with Go's report
/// (<see cref="ThreadMapLimit"/>).
/// </para>
/// </remarks>
internal static class GoroutineThreadPool
{
    /// <summary>The most workers kept waiting for a body at once.</summary>
    internal const int MaxIdle = 64;

    /// <summary>How long an idle worker waits for its next body before its thread exits.</summary>
    internal static readonly TimeSpan IdleTimeout = TimeSpan.FromSeconds(10);

    // One pool per stack reserve, so a worker only ever runs bodies its stack was sized for: a goroutine the
    // converter proved bounded (Goroutine.BoundedStackReserve) never lends its small stack to one that may recurse.
    private static readonly Pool s_default = new(Goroutine.StackReserve);
    private static readonly Pool s_bounded = new(Goroutine.BoundedStackReserve);

    private static long s_created;
    private static int s_live;

    // The reserve the current thread's stack was created with, 0 on a thread this pool did not create.
    [ThreadStatic]
    private static int t_stackReserve;

    // Set by GoroutineThreadState.KeepThread, and never cleared.
    [ThreadStatic]
    internal static bool t_keepThread;

    /// <summary>Threads this pool has created, for the guard's reuse assertion.</summary>
    internal static long Created => Interlocked.Read(ref s_created);

    /// <summary>Worker threads that exist now, running a body or waiting for one.</summary>
    internal static int Live => Volatile.Read(ref s_live);

    /// <summary>Workers currently waiting for a body, across both reserves.</summary>
    internal static int IdleCount => s_default.IdleCount + s_bounded.IdleCount;

    /// <summary>The stack reserve the current worker thread was created with; 0 off a pooled worker.</summary>
    internal static int CurrentStackReserve => t_stackReserve;

    /// <summary>
    /// GolibTests' seam: runs on a worker after a body's goroutine has ended and before its thread is
    /// reset (ThreadStateCensusTests plants a finished goroutine's leftovers through it). Null otherwise.
    /// </summary>
    internal static volatile Action? AfterBodyForTest;

    /// <summary>
    /// Runs <paramref name="work"/> on a pooled worker (or a new one), under the caller's
    /// ExecutionContext. Returns once the work is handed over, not when it finishes.
    /// </summary>
    internal static void Run(Action work) => Run(work, GoStack.Default);

    /// <summary>
    /// Runs <paramref name="work"/> on a pooled worker whose stack reserve suits <paramref name="stack"/>.
    /// </summary>
    internal static void Run(Action work, GoStack stack) =>
        (stack == GoStack.Bounded ? s_bounded : s_default).Run(work);

    // The workers that share one stack reserve.
    private sealed class Pool(int stackReserve)
    {
        internal readonly int StackReserve = stackReserve;
        internal readonly ConcurrentStack<Worker> Idle = new();
        internal int IdleWorkers;

        internal int IdleCount => Volatile.Read(ref IdleWorkers);

        internal void Run(Action work)
        {
            ExecutionContext? context = ExecutionContext.Capture();

            // LIFO: the most recently idled worker is the warmest. The count is given back only for a worker
            // actually claimed: a worker that idled out left its entry here and gave its own count back as it
            // retired, so decrementing for that entry too drove the count below zero and let the cap admit twice
            // MaxIdle (G's review, 2026-10-23).
            while (Idle.TryPop(out Worker? worker))
            {
                if (worker.TryAssign(work, context))
                {
                    Interlocked.Decrement(ref IdleWorkers);
                    return;
                }
            }

            ThreadMapLimit.Admit();

            Worker created = new(this);
            Interlocked.Increment(ref s_created);
            Interlocked.Increment(ref s_live);

            try
            {
                created.Start(work, context);
            }
            catch
            {
                // No thread: nothing of it will run to take these back.
                ThreadMapLimit.Started();
                Interlocked.Decrement(ref s_live);
                throw;
            }
        }
    }

    private sealed class Worker(Pool pool)
    {
        private const int Idle = 0, Assigned = 1, Retired = 2;

        private readonly SemaphoreSlim m_signal = new(0, 1);
        private Action? m_work;
        private ExecutionContext? m_context;
        private int m_state = Assigned;

        internal void Start(Action work, ExecutionContext? context)
        {
            m_work = work;
            m_context = context;

            Thread thread = new(loop, pool.StackReserve)
            {
                IsBackground = true
            };

            // UnsafeStart: the worker's own loop takes no ExecutionContext. Start would capture the context of
            // whichever goroutine happened to need a new worker and keep it for the worker's whole life -- its
            // AsyncLocals (pprof labels, the test host's current test) on every later body, and the context a
            // flow-suppressed body would run under instead of an empty one. Each body gets its creator's context
            // from Run (G's review, 2026-10-23).
            thread.UnsafeStart();
        }

        // Claims an idle worker. Fails when the worker retired on its idle timeout in the meantime.
        internal bool TryAssign(Action work, ExecutionContext? context)
        {
            if (Interlocked.CompareExchange(ref m_state, Assigned, Idle) != Idle)
                return false;

            m_work = work;
            m_context = context;
            m_signal.Release();

            return true;
        }

        private void loop()
        {
            ThreadMapLimit.Started();
            t_stackReserve = pool.StackReserve;

            while (true)
            {
                Action work = m_work!;
                ExecutionContext? context = m_context;
                m_work = null;
                m_context = null;

                if (context is null)
                    work();
                else
                    ExecutionContext.Run(context, static state => ((Action)state!)(), work);

                // The guard's seam: what a finished goroutine can leave on its thread is planted HERE,
                // after its goroutine scope has closed and before the reset -- planting it inside a live
                // goroutine would hand it to golib's own goroutine-exit machinery instead.
                AfterBodyForTest?.Invoke();

                // A goroutine that exited locked to its thread takes the thread with it (Go: "If the calling
                // goroutine exits without unlocking the thread, the thread will be terminated"). Asked before
                // the reset, which clears what the checks read.
                if (GoroutineThreadState.MustRetire())
                {
                    Interlocked.Decrement(ref s_live);
                    return;
                }

                // Nothing of that goroutine survives into the next one -- its name included, so the next
                // goroutine's Adopt names the thread for itself.
                GoroutineThreadState.ResetForReuse();
                Thread.CurrentThread.Name = null;

                if (Interlocked.Increment(ref pool.IdleWorkers) > MaxIdle && !t_keepThread)
                {
                    Interlocked.Decrement(ref pool.IdleWorkers);
                    Interlocked.Decrement(ref s_live);
                    return;
                }

                Volatile.Write(ref m_state, Idle);
                pool.Idle.Push(this);

                if (m_signal.Wait(t_keepThread ? Timeout.InfiniteTimeSpan : IdleTimeout))
                    continue;

                // Timed out. Retire -- unless a caller claimed this worker just now, in which case its
                // release is on the way.
                if (Interlocked.CompareExchange(ref m_state, Retired, Idle) == Idle)
                {
                    // The stack entry stays behind and is skipped by TryAssign; the count it held is
                    // given back here, where the worker stops being available.
                    Interlocked.Decrement(ref pool.IdleWorkers);
                    Interlocked.Decrement(ref s_live);
                    return;
                }

                m_signal.Wait();
            }
        }
    }
}

/// <summary>
/// Resets the per-thread state a goroutine leaves behind, so a reused thread starts the next goroutine
/// clean.
/// </summary>
/// <remarks>
/// golib's own thread-statics are reset directly below. Packages above golib cannot be named from here,
/// so each registers its reset from its own static initialization with <see cref="Register"/>: a
/// thread-static is only ever non-default after its declaring type initialized, and type initialization
/// runs the registration first. The census of every <c>[ThreadStatic]</c>, <c>ThreadLocal</c> and
/// <c>AsyncLocal</c> in the tree, and each one's disposition, is GolibTests' ThreadStateCensusTests.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoroutineThreadState
{
    private static readonly List<Action> s_resets = [];
    private static Action[] s_snapshot = [];
    private static readonly Lock s_lock = new();

    /// <summary>
    /// Registers a reset for a package's per-goroutine thread-static state; returns true so it can
    /// initialize a static field.
    /// </summary>
    /// <param name="reset">Restores this thread's slots to their defaults.</param>
    public static bool Register(Action reset)
    {
        lock (s_lock)
        {
            s_resets.Add(reset);
            s_snapshot = [.. s_resets];
        }

        return true;
    }

    /// <summary>
    /// Exchanges a package's goroutine-scoped thread-statics with the goroutine's own saved copy (see
    /// <see cref="RegisterMounted"/>).
    /// </summary>
    /// <param name="saved">
    /// The goroutine's slot for this registration: null until the swap first stores something there. A swap may keep
    /// a holder object in it and exchange fields with the holder in place, so a park allocates nothing.
    /// </param>
    public delegate void MountedSwap(ref object? saved);

    private static readonly List<MountedSwap> s_mounted = [];
    private static MountedSwap[] s_mountedSnapshot = [];

    // TEST-ONLY: how many swaps are registered now (MountedThreadStateTests' growth row).
    internal static int MountedSwapCountForTest => Volatile.Read(ref s_mountedSnapshot).Length;

    /// <summary>
    /// Registers a swap for a package's goroutine-scoped thread-statics, which then move with a MULTIPLEXED goroutine
    /// from carrier to carrier (M:N); returns true so it can initialize a static field.
    /// </summary>
    /// <param name="swap">
    /// Exchanges this thread's slots with the goroutine's saved copy. A carrier holds the defaults while no goroutine is
    /// mounted on it, so one exchange serves both directions: at a mount it hands the goroutine its values and parks the
    /// defaults in the slot, and at the unmount it does the reverse.
    /// </param>
    /// <remarks>
    /// A goroutine bound to one thread (every goroutine with the scheduler off) is never mounted, so a swap never runs
    /// there and a thread-static stays the exact, cheap per-goroutine slot; <see cref="Register"/>'s reset still clears
    /// it between the goroutines a pooled thread runs. golib's own goroutine-scoped thread-statics are exchanged
    /// directly (Goroutine.SwapLogicalState). The census is GolibTests' ThreadStateCensusTests; the move is
    /// MountedThreadStateTests (M:N row 11, N10).
    /// </remarks>
    public static bool RegisterMounted(MountedSwap swap)
    {
        lock (s_lock)
        {
            s_mounted.Add(swap);
            s_mountedSnapshot = [.. s_mounted];
        }

        return true;
    }

    /// <summary>
    /// Runs every registered swap against a goroutine's saved slots, which grow to the number of registrations (a
    /// package that registers between a goroutine's mount and its unmount gets a slot at the unmount). A goroutine
    /// whose state is all defaults never allocates them: until a swap stores something, each runs against a local
    /// null slot, which a swap leaves null when both sides hold the defaults.
    /// </summary>
    internal static void SwapMounted(ref object?[]? saved)
    {
        MountedSwap[] swaps = Volatile.Read(ref s_mountedSnapshot);

        if (saved is null)
        {
            for (int i = 0; i < swaps.Length; i++)
            {
                object? slot = null;
                swaps[i](ref slot);

                if (slot is not null)
                    (saved ??= new object?[swaps.Length])[i] = slot;
            }

            return;
        }

        if (saved.Length < swaps.Length)
            Array.Resize(ref saved, swaps.Length);

        for (int i = 0; i < swaps.Length; i++)
            swaps[i](ref saved[i]);
    }

    /// <summary>
    /// Keeps the current thread for the life of the process: it no longer exits when no goroutine needs it.
    /// </summary>
    /// <remarks>
    /// Go never ends an idle thread, and the kernel gives some things the life of the thread that asked for them: a
    /// child process with a parent death signal gets it when the thread that started it exits. A goroutine that ends
    /// locked to its thread still ends the thread, as in Go.
    /// </remarks>
    public static void KeepThread() => GoroutineThreadPool.t_keepThread = true;

    private static readonly List<Func<bool>> s_retires = [];
    private static Func<bool>[] s_retireSnapshot = [];

    /// <summary>
    /// Registers a check, asked on a pooled thread after each goroutine ends and before its state is reset,
    /// that the thread must not be reused; returns true so it can initialize a static field.
    /// </summary>
    /// <param name="mustRetire">True when the goroutine that just ended leaves its thread unfit for another.</param>
    /// <remarks>
    /// <c>runtime</c> registers Go's one such rule: a goroutine that exits locked to its thread
    /// (<c>LockOSThread</c> without its <c>UnlockOSThread</c>) takes the thread with it.
    /// </remarks>
    public static bool RegisterRetire(Func<bool> mustRetire)
    {
        lock (s_lock)
        {
            s_retires.Add(mustRetire);
            s_retireSnapshot = [.. s_retires];
        }

        return true;
    }

    /// <summary>
    /// True when a registered check says the goroutine that just ended on this thread leaves it unfit for reuse.
    /// </summary>
    internal static bool MustRetire()
    {
        foreach (Func<bool> mustRetire in Volatile.Read(ref s_retireSnapshot))
        {
            if (mustRetire())
                return true;
        }

        return false;
    }

    /// <summary>
    /// Restores every registered and golib-owned thread-static slot on this thread to its default.
    /// </summary>
    internal static void ResetForReuse()
    {
        AllocationCounter.ResetThread();
        GoschedBackoff.ResetThread();
        SelectPending.ResetThread();
        GoFuncRoot.ResetThread();
        builtin.ResetFallthrough();

        foreach (Action reset in Volatile.Read(ref s_snapshot))
            reset();
    }
}
