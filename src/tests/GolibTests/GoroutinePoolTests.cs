// GoroutinePoolTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go.golib;

namespace GolibTests;

/// <summary>
/// Guards goroutines starting on reused threads (<see cref="GoroutineThreadPool"/>), not one new thread each.
/// </summary>
/// <remarks>
/// <para>
/// Creating a thread costs ~100 µs and does not get faster with more creators, so a program that starts
/// millions of goroutines spent its life creating threads: runtime's TestChanSendBarrier (10M goroutines)
/// did not finish inside an hour on a laptop, and TestConcurrentReadsAfterGrowth starved beside it (measured
/// 2026-10-23). These arms hold what reuse must keep: a thread is reused (REUSE), a goroutine that exits
/// locked to its thread takes the thread with it as Go's does (LOCKED EXIT), a reused thread has a
/// goroutine's stack (STACK), carries nothing of its previous goroutine (STATE; the census of what it could
/// carry is ThreadStateCensusTests), and runs each goroutine under its own creator's ExecutionContext
/// (CONTEXT).
/// </para>
/// <para>
/// Each arm detects a reused thread with a thread-static of its own, which golib's reset never touches
/// because nothing registers it: a goroutine that finds it set is running on a thread an earlier goroutine
/// used.
/// </para>
/// </remarks>
[TestClass]
public class GoroutinePoolTests
{
    [ThreadStatic]
    private static object? t_marker;

    // ---- REUSE ----

    [TestMethod]
    public void SequentialGoroutines_RunOnReusedThreads()
    {
        const int count = 1_000;
        int fresh = 0;

        for (int i = 0; i < count; i++)
        {
            RunGoroutine(() =>
            {
                if (t_marker is null)
                {
                    t_marker = new object();
                    Interlocked.Increment(ref fresh);
                }
            });
        }

        // One goroutine at a time, each waited for: a reusing executor needs a few dozen threads at most. A
        // goroutine signals done before its worker is back in the idle set, so a quick next start sometimes
        // finds none and creates one (measured: up to 17 of 1,000); those join the idle set, which is capped
        // at GoroutineThreadPool.MaxIdle. A thread per goroutine needs all thousand.
        Assert.IsTrue(fresh <= count / 10, $"{count} sequential goroutines started on {fresh} fresh threads; a reused thread was expected");
    }

    // ---- LOCKED EXIT ----

    [TestMethod]
    public void GoroutineExitingLocked_TakesItsThreadWithIt()
    {
        // The control's precondition: room in the idle set, and no other worker on its way back to it. A worker that
        // finishes with the set at MaxIdle exits by design, so a test run just after a burst (a full set, the burst's
        // last workers still returning) saw the control's thread exit at once and read red -- 3 of 6 unfiltered Release
        // runs on one host, and 4 of 5 runs of the burst-then-test sequence (i9, 2026-11-18). Idle workers retire after
        // IdleTimeout, so the set settles below the cap in bounded time; if it does not, the control cannot be asked.
        if (!IdleSetSettlesBelowTheCap(GoroutineThreadPool.IdleTimeout + TimeSpan.FromSeconds(5), out int idle))
            Assert.Inconclusive($"the goroutine pool's idle set did not settle below its cap ({idle} idle, cap {GoroutineThreadPool.MaxIdle}) within {(GoroutineThreadPool.IdleTimeout + TimeSpan.FromSeconds(5)).TotalSeconds} s; the control cannot be asked");

        // Control: an unlocked goroutine's thread stays alive, idle, for the next one.
        Thread unlocked = ThreadOfGoroutine(lockThread: false);
        Assert.IsFalse(WaitForExit(unlocked, TimeSpan.FromSeconds(2)), "control: an unlocked goroutine's thread must stay alive for reuse");

        // Go: "If the calling goroutine exits without unlocking the thread, the thread will be terminated."
        Thread locked = ThreadOfGoroutine(lockThread: true);
        Assert.IsTrue(WaitForExit(locked, TimeSpan.FromSeconds(5)), "a goroutine that exited locked to its thread left the thread alive for reuse");
    }

    // ---- KEPT THREAD ----

    // The kernel sends a child its parent death signal when the THREAD that started it exits, and Go never ends an idle
    // one: syscall keeps the thread of such a start. It is still a worker, and a locked goroutine still ends it.
    [TestMethod]
    public void KeptThread_OutlivesTheIdleTimeout()
    {
        Thread? kept = null, other = null;
        using ManualResetEventSlim both = new(false);

        RunGoroutine(() =>
        {
            kept = Thread.CurrentThread;
            GoroutineThreadState.KeepThread();

            // Two goroutines alive at once have two threads.
            Goroutine.Start(() =>
            {
                other = Thread.CurrentThread;
                both.Set();
            });

            both.Wait();
        });

        Assert.IsTrue(WaitForExit(other!, GoroutineThreadPool.IdleTimeout + TimeSpan.FromSeconds(5)), "control: an idle worker exits after its idle time");
        Assert.IsFalse(WaitForExit(kept!, TimeSpan.FromSeconds(5)), "a kept thread exited idle");

        for (int i = 0; i < 1000 && kept!.IsAlive; i++)
        {
            RunGoroutine(() =>
            {
                if (Thread.CurrentThread == kept)
                    go.runtime_package.LockOSThread();
            });

            Thread.Sleep(5);
        }

        Assert.IsFalse(kept!.IsAlive, "the kept thread ran no other goroutine, or outlived one that ended locked to it");
    }

    // The locked-exit arm's precondition, held on demand: a burst leaves the idle set at its cap with workers still on
    // their way back, and the arm runs at once. Without the precondition this read red 4 runs of 5.
    [TestMethod]
    public void GoroutineExitingLocked_HoldsRightAfterABurst()
    {
        RunBurst(GoroutineThreadPool.MaxIdle + 16, whileRunning: null);
        GoroutineExitingLocked_TakesItsThreadWithIt();
    }

    private static Thread ThreadOfGoroutine(bool lockThread)
    {
        Thread? thread = null;

        RunGoroutine(() =>
        {
            thread = Thread.CurrentThread;

            if (lockThread)
                go.runtime_package.LockOSThread();
        });

        return thread!;
    }

    private static bool WaitForExit(Thread thread, TimeSpan timeout)
    {
        DateTime deadline = DateTime.UtcNow + timeout;

        while (thread.IsAlive && DateTime.UtcNow < deadline)
            Thread.Sleep(10);

        return !thread.IsAlive;
    }

    // ---- STACK ----

    // Each frame holds this much of the stack, so the recursion reaches past any default thread's ~1 MB
    // quickly and stays well inside a goroutine's 256 MiB reservation.
    private const int FrameBytes = 16 * 1024;
    private const int DeepBytes = 64 * 1024 * 1024;

    [TestMethod]
    public void ReusedThread_HasAGoroutineStack()
    {
        // Warm a worker, then recurse on it: the stack under test is a REUSED thread's.
        RunGoroutine(static () => t_marker ??= new object());
        WaitForIdleWorker();

        bool reused = false;
        int reached = 0;

        RunGoroutine(() =>
        {
            reused = t_marker is not null;
            reached = Recurse(DeepBytes / FrameBytes);
        });

        if (!reused)
            Assert.Inconclusive("the second goroutine did not land on a reused thread; nothing to assert");

        Assert.AreEqual(DeepBytes / FrameBytes, reached,
            $"a reused goroutine thread ran out of stack after {reached * (long)FrameBytes / 1024} KiB of recursion; a goroutine's thread reserves {Goroutine.StackReserve / (1024 * 1024)} MiB");
    }

    [TestMethod]
    public void BoundedGoroutine_RunsOnTheBoundedReserve()
    {
        // A goroutine the converter proved cannot recurse (GoStack.Bounded) starts on a worker created with the
        // small reservation, and its stack really is that small: recursion stops near BoundedStackReserve, far short
        // of the 64 MiB a default goroutine reaches.
        int reserve = 0;
        int reached = 0;

        RunGoroutine(() =>
        {
            reserve = GoroutineThreadPool.CurrentStackReserve;
            reached = Recurse(DeepBytes / FrameBytes);
        }, go.GoStack.Bounded);

        Assert.AreEqual(Goroutine.BoundedStackReserve, reserve, "a bounded goroutine ran on a worker of another reserve");

        if (Goroutine.BoundedStackReserve >= DeepBytes || Goroutine.BoundedStackReserve == 0)
            Assert.Inconclusive($"the bounded reserve is {Goroutine.BoundedStackReserve} bytes in this environment; nothing to measure");

        long bytes = reached * (long)FrameBytes;

        Assert.IsTrue(bytes <= Goroutine.BoundedStackReserve,
            $"a bounded goroutine recursed {bytes / 1024} KiB on a {Goroutine.BoundedStackReserve / 1024} KiB reservation");
        Assert.IsTrue(bytes >= Goroutine.BoundedStackReserve / 2,
            $"a bounded goroutine stopped after {bytes / 1024} KiB of a {Goroutine.BoundedStackReserve / 1024} KiB reservation");
    }

    [TestMethod]
    public void DefaultGoroutine_NeverRunsOnABoundedWorker()
    {
        // The deep-recursion arm across the two pools: warm a BOUNDED worker, then start a default goroutine. It must
        // land on a default-reserve thread and recurse its full depth -- a small stack lent to a goroutine that may
        // recurse would end the process where Go grows the stack.
        RunGoroutine(static () => t_marker ??= new object(), go.GoStack.Bounded);
        WaitForIdleWorker();

        int reserve = 0;
        int reached = 0;

        RunGoroutine(() =>
        {
            reserve = GoroutineThreadPool.CurrentStackReserve;
            reached = Recurse(DeepBytes / FrameBytes);
        });

        Assert.AreEqual(Goroutine.StackReserve, reserve, "a default goroutine ran on a bounded worker");
        Assert.AreEqual(DeepBytes / FrameBytes, reached,
            $"a default goroutine ran out of stack after {reached * (long)FrameBytes / 1024} KiB of recursion; a goroutine's thread reserves {Goroutine.StackReserve / (1024 * 1024)} MiB");
    }

    // Returns how many levels it reached before the runtime reported the stack near its end. Checked before
    // each frame is spent, so an undersized stack fails this test instead of the process.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static int Recurse(int levels)
    {
        if (levels == 0 || !RuntimeHelpers.TryEnsureSufficientExecutionStack())
            return 0;

        // Touch both ends of the frame, so its whole size is really on the stack.
        Span<byte> frame = stackalloc byte[FrameBytes];
        frame[0] = 1;
        frame[^1] = 1;

        return frame[0] + frame[^1] - 1 + Recurse(levels - 1);
    }

    // ---- STATE ----

    [TestMethod]
    public void ReusedThread_CarriesNoThreadStateFromItsPreviousGoroutine()
    {
        // The census arm's own reuse scenario, driven by plain goroutines instead of coros.
        ThreadStateCensusTests.RunReuseScenario(static work => RunGoroutine(work));
    }

    // ---- CONTEXT ----

    private static readonly AsyncLocal<string?> s_flowed = new();

    [TestMethod]
    public void EachGoroutine_RunsUnderItsOwnCreatorsContext()
    {
        string? seenByFirst = null, seenBySecond = null;
        bool reused = false;

        s_flowed.Value = "creator-1";

        RunGoroutine(() =>
        {
            t_marker ??= new object();
            seenByFirst = s_flowed.Value;

            // Set INSIDE the goroutine: it must stay this goroutine's, never the worker's.
            s_flowed.Value = "goroutine-1";
        });

        WaitForIdleWorker();
        s_flowed.Value = "creator-2";

        RunGoroutine(() =>
        {
            reused = t_marker is not null;
            seenBySecond = s_flowed.Value;
        });

        s_flowed.Value = null;

        Assert.AreEqual("creator-1", seenByFirst, "a goroutine must see the AsyncLocals of the code that started it");

        if (!reused)
            Assert.Inconclusive("the second goroutine did not land on a reused thread; nothing to assert");

        Assert.AreEqual("creator-2", seenBySecond, "a goroutine on a reused thread saw the previous goroutine's AsyncLocal");
    }

    // ---- IDLE ACCOUNTING (G's review) ----

    // A worker that idles out leaves its entry on the idle stack (it cannot remove itself) and gives its count
    // back as it retires. The next start pops that entry and must not give the count back a second time:
    // done twice, one idle-out burst of MaxIdle drove the count to -MaxIdle, and the cap then admitted 2 x MaxIdle.
    [TestMethod]
    public void IdleCount_StaysTrueAcrossAnIdleOutBurst()
    {
        const int burst = GoroutineThreadPool.MaxIdle + 16;

        RunBurst(burst, whileRunning: null);
        DrainIdleWorkers();
        Assert.AreEqual(0, GoroutineThreadPool.IdleCount, "every idle worker retired, so none is counted");

        int lowest = int.MaxValue;
        RunBurst(burst, whileRunning: () => lowest = Math.Min(lowest, GoroutineThreadPool.IdleCount));
        Assert.IsTrue(lowest >= 0, $"the idle count read {lowest} while a burst ran over retired workers' entries");

        int idle = SettledIdleWorkers();
        Assert.IsTrue(idle <= GoroutineThreadPool.MaxIdle, $"{idle} workers idle after a burst of {burst}; the cap is {GoroutineThreadPool.MaxIdle}");
        Assert.AreEqual(idle, GoroutineThreadPool.IdleCount, "the idle count disagrees with the workers actually idle");
    }

    // Starts n goroutines that are all live at once, calls whileRunning while they are, then lets them finish.
    private static void RunBurst(int n, Action? whileRunning)
    {
        using CountdownEvent started = new(n);
        using CountdownEvent finished = new(n);
        using ManualResetEventSlim release = new(false);

        for (int i = 0; i < n; i++)
        {
            Goroutine.Start(() =>
            {
                started.Signal();
                release.Wait();
                finished.Signal();
            });
        }

        Assert.IsTrue(started.Wait(30_000), "the burst never got all its goroutines running");
        whileRunning?.Invoke();
        release.Set();
        Assert.IsTrue(finished.Wait(30_000), "the burst never finished");
    }

    // Waits for every idle worker to idle out, so the next goroutine gets a NEW worker.
    private static void DrainIdleWorkers()
    {
        DateTime deadline = DateTime.UtcNow + GoroutineThreadPool.IdleTimeout + TimeSpan.FromSeconds(10);

        while (LiveIdleWorkers() > 0 && DateTime.UtcNow < deadline)
            Thread.Sleep(100);

        Assert.AreEqual(0, LiveIdleWorkers(), "idle workers outlived the idle timeout");
    }

    // The idle workers once the burst's workers have all gone back (or retired at the cap).
    private static int SettledIdleWorkers()
    {
        int last = -1;

        for (int spin = 0; spin < 60; spin++)
        {
            Thread.Sleep(50);
            int now = LiveIdleWorkers();

            if (now == last)
                return now;

            last = now;
        }

        return last;
    }

    // True once the idle set is settled (no worker still returning to it) with room for one more, by both the count the
    // cap reads and the workers actually idle; false at the deadline. `idle` is the last settled reading.
    private static bool IdleSetSettlesBelowTheCap(TimeSpan timeout, out int idle)
    {
        DateTime deadline = DateTime.UtcNow + timeout;

        while (true)
        {
            idle = SettledIdleWorkers();

            if (idle < GoroutineThreadPool.MaxIdle && GoroutineThreadPool.IdleCount < GoroutineThreadPool.MaxIdle)
                return true;

            if (DateTime.UtcNow >= deadline)
                return false;

            Thread.Sleep(100);
        }
    }

    // The workers actually waiting for a body: the idle stacks' entries whose state is Idle, across both reserves'
    // pools. A retired worker's entry stays on its stack and is not one.
    private static int LiveIdleWorkers()
    {
        int idle = 0;

        foreach (string poolField in new[] { "s_default", "s_bounded" })
        {
            object pool = typeof(GoroutineThreadPool).GetField(poolField, BindingFlags.Static | BindingFlags.NonPublic)!.GetValue(null)!;
            object stack = pool.GetType().GetField("Idle", BindingFlags.Instance | BindingFlags.NonPublic)!.GetValue(pool)!;

            foreach (object worker in (System.Collections.IEnumerable)stack)
            {
                if ((int)worker.GetType().GetField("m_state", BindingFlags.Instance | BindingFlags.NonPublic)!.GetValue(worker)! == 0)
                    idle++;
            }
        }

        return idle;
    }

    // ---- A WORKER'S OWN CONTEXT (G's review) ----

    // A worker thread is created by whichever goroutine needed one; its loop must not run under that creator's
    // ExecutionContext, or the creator's AsyncLocals (pprof labels, the test host's current test) ride the worker
    // for its whole life.
    [TestMethod]
    public void NewWorker_DoesNotKeepItsCreatorsContext()
    {
        DrainIdleWorkers();

        object? seenByLoop = "unset";
        int target = 0;
        using ManualResetEventSlim seen = new(false);

        GoroutineThreadPool.AfterBodyForTest = () =>
        {
            if (Environment.CurrentManagedThreadId != Volatile.Read(ref target) || seen.IsSet)
                return;

            seenByLoop = s_flowed.Value;
            seen.Set();
        };

        try
        {
            s_flowed.Value = "creator-1";
            RunGoroutine(() => Volatile.Write(ref target, Environment.CurrentManagedThreadId));
            Assert.IsTrue(seen.Wait(10_000), "the new worker never reached the post-body seam");
        }
        finally
        {
            GoroutineThreadPool.AfterBodyForTest = null;
            s_flowed.Value = null;
        }

        Assert.IsNull(seenByLoop, "a worker's own loop runs under the context of the goroutine that created it");
    }

    // A creator that suppressed flow captures no context, so its goroutine runs under an EMPTY one -- not the
    // context of whichever creator made the worker it lands on.
    [TestMethod]
    public void SuppressedFlow_RunsUnderAnEmptyContext()
    {
        DrainIdleWorkers();

        string? seen = "unset";
        bool reused = false;

        try
        {
            s_flowed.Value = "creator-1";
            RunGoroutine(static () => t_marker ??= new object());
            WaitForIdleWorker();

            s_flowed.Value = "creator-2";

            using (ExecutionContext.SuppressFlow())
            {
                RunGoroutine(() =>
                {
                    reused = t_marker is not null;
                    seen = s_flowed.Value;
                });
            }
        }
        finally
        {
            s_flowed.Value = null;
        }

        if (!reused)
            Assert.Inconclusive("the suppressed goroutine did not land on the worker creator-1 made; nothing to assert");

        Assert.IsNull(seen, "a goroutine started with flow suppressed saw the context of the creator that made its worker");
    }

    // ---- helpers ----

    // Starts body as a goroutine and waits for it; a failure inside is rethrown here, since a failure on a
    // worker would reach golib's process-killing backstop.
    internal static void RunGoroutine(Action body) => RunGoroutine(body, go.GoStack.Default);

    internal static void RunGoroutine(Action body, go.GoStack stack)
    {
        Exception? error = null;
        using ManualResetEventSlim done = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                body();
            }
            catch (Exception ex)
            {
                error = ex;
            }
            finally
            {
                done.Set();
            }
        }, stack, "", 0);

        Assert.IsTrue(done.Wait(30_000), "the goroutine never finished");

        if (error is not null)
            System.Runtime.ExceptionServices.ExceptionDispatchInfo.Capture(error).Throw();
    }

    // A goroutine signals done before its worker is back in the idle set; give the worker that moment, so
    // the next start finds it.
    private static void WaitForIdleWorker()
    {
        int before = GoroutineThreadPool.IdleCount;

        for (int spin = 0; spin < 200 && GoroutineThreadPool.IdleCount <= before; spin++)
            Thread.Sleep(5);
    }
}
