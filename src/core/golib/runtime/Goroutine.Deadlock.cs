// Goroutine.Deadlock.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Reflection;
using System.Threading;

namespace go.golib;

// ---- Go's checkdead for the ordinary waits ----
//
// Go reports "all goroutines are asleep - deadlock!" when no goroutine can run again (runtime/proc.go
// checkdead): every goroutine waiting, no M running, no timer pending. The forever-wait rule above
// (IsProvableDeadlock) covers only the waits nothing can ever end. This covers the waits something
// could end, where the proof has to show that nothing will:
//
// 1. ASLEEP IS AN ALLOW-LIST (IsAsleepWait): a wait reason joins only where every wake of it calls
//    Goroutine.Ready BEFORE it signals, so "parked and not readied" is exact. Census 2026-11-30 at
//    4e3850f0b8: channel send and receive (channel.cs Waiter.Wake), select (the claimant's Wake),
//    WaitGroup.Wait (sync/waitgroup.cs), Cond.Wait (sync/runtime_impl.cs notifyList), the RWMutex
//    reader and writer waits (sync's runtime_SemacquireRWMutex[R] park on RuntimeSemaphore, whose Release
//    readies), and the three waits nothing ends (a nil-channel receive or send, `select {}`). Left out, so
//    a goroutine in one reads as running and the result is a missed report, never a false one:
//    sync.Mutex (a SemaphoreSlim with no Ready; an RWMutex writer queued behind another writer waits on
//    one), "semacquire" (internal/poll's fd mutex parks with it and readies nothing), IO wait, sleep.
//
// 2. THE PROOF COUNTS. s_epoch moves on every Ready, on every goroutine's registration (inside the
//    `go` statement, before it returns), on every waker registration and on every finalizer the queue
//    takes (NoteSystemWork). The check reads the epoch, then: main asleep; every user goroutine parked on
//    an asleep reason and not readied; no waker registered; no timer pending or running
//    (GoTimer.AnyPending, which holds a fired timer's count until its callback has returned); the
//    finalizer queue idle, as Go's checkdead waits out a running fing; and reads the epoch again.
//    Equal epochs make it one instant: anything that could have woken a goroutine in between moved it.
//
// 3. THE GRACE IS MARGIN, not the proof. The monitor reports only when the proof holds twice, a grace
//    apart (GO2CS_DEADLOCK_GRACE_MS, 1 s by default), with the epoch unmoved between. What the margin
//    covers is the residual the census cannot: a thread that is no goroutine, no timer and no
//    registered waker readying a goroutine for the first time. The first such Ready turns detection
//    off for the process (UnknownWakers, sticky); the near-miss rows assert it never fires.
//
// 4. WHO IS CHECKED. A Go program only: its entry assembly carries [GoProgram], which go2cs-gen writes
//    beside the generated Main, so a package init (a module initializer, before Main) is checked too, and a
//    C# host or a converted-test host never is. Off under the M:N switch (GO2CS_MN=1) for .5; off once any
//    cgo package has loaded (a C thread is a waker golib cannot see); off with GO2CS_DEADLOCK=0.
//
// System goroutines are left out of the scan, as Go's checkdead leaves them out of its count. The one
// that runs user code, the finalizer runner, counts as user while it does (CountsAsUser). Its queue is a
// waker: a finalizer handed to it moves the epoch, and the queue counts as pending work until it drains
// (SystemWorkPending). A finalizer body that blocks forever is a missed report.
public sealed partial class Goroutine
{
    /// <summary>
    /// Whether a goroutine parked with <paramref name="reason"/> is asleep in Go's checkdead sense: only a
    /// goroutine can wake it, and every wake readies it before it signals.
    /// </summary>
    internal static bool IsAsleepWait(WaitReason reason) =>
        reason is WaitReason.ChanReceive or WaitReason.ChanSend or WaitReason.Select or
            WaitReason.SyncWaitGroupWait or WaitReason.SyncCondWait or
            WaitReason.SyncRWMutexRLock or WaitReason.SyncRWMutexLock or
            WaitReason.ChanReceiveNilChan or WaitReason.ChanSendNilChan or WaitReason.SelectNoCases;

    // Moves on every Ready, goroutine registration and waker registration (see 2 above).
    private static long s_epoch;

    // Wakers that are not goroutines and not timers, registered from before they can wake until their wake
    // has returned. The census found none in the hand-owned tree; the count is the door for the first one.
    private static int s_wakers;

    // How many Readies of an asleep wait came from a thread with no goroutine identity, not the timer service
    // thread and with no waker registered. One turns detection off for the process.
    private static int s_unknownWakers;

    // The timer service thread: its wakes are counted by GoTimer.AnyPending.
    [ThreadStatic] private static bool t_countedWaker;

    /// <summary>The deadlock epoch (see the comment above <see cref="IsAsleepWait"/>).</summary>
    internal static long DeadlockEpoch => Interlocked.Read(ref s_epoch);

    /// <summary>How many uncounted wakes were seen; any turns deadlock detection off for the process.</summary>
    internal static int UnknownWakers => Volatile.Read(ref s_unknownWakers);

    /// <summary>
    /// Whether a runtime-owned system goroutine has work queued or running that can wake a user goroutine: the
    /// finalizer queue, which the hand-owned runtime package registers when it starts its runner.
    /// </summary>
    internal static Func<bool>? SystemWorkPending;

    /// <summary>
    /// Moves the epoch for work a system goroutine was handed that can wake a user goroutine: a finalizer the queue
    /// took (runtime mfinal.cs), before it is visible to <see cref="SystemWorkPending"/>'s reader as pending.
    /// </summary>
    internal static void NoteSystemWork() => Interlocked.Increment(ref s_epoch);

    /// <summary>Marks the calling thread as a waker whose pending wakes another count holds (the timer service).</summary>
    internal static void MarkCountedWakerThread() => t_countedWaker = true;

    /// <summary>
    /// Registers a waker that is not a goroutine and not a timer, from before it can wake a goroutine until the
    /// returned scope is disposed after its wake has returned. While any is registered no deadlock is reported.
    /// </summary>
    internal static WakerScope RegisterWaker()
    {
        Interlocked.Increment(ref s_wakers);
        Interlocked.Increment(ref s_epoch);
        return new WakerScope(true);
    }

    /// <summary>A waker registration; see <see cref="RegisterWaker"/>.</summary>
    internal readonly struct WakerScope(bool registered) : IDisposable
    {
        public void Dispose()
        {
            if (registered)
                Interlocked.Decrement(ref s_wakers);
        }
    }

    // Ready's half: every Ready moves the epoch, and a Ready of an asleep wait from a thread nothing counts
    // turns detection off.
    private static void NoteReady(int reason)
    {
        Interlocked.Increment(ref s_epoch);

        if (t_current is null && !t_countedWaker && Volatile.Read(ref s_wakers) == 0 && IsAsleepWait((WaitReason)reason))
            Interlocked.Increment(ref s_unknownWakers);
    }

    // ---- the monitor ----

    private const int MonitorTickMilliseconds = 100;
    private const int DefaultGraceMilliseconds = 1000;

    // 0: not yet decided; 1: decided (running, or off).
    private static int s_monitorDecided;

    /// <summary>
    /// Whether detection runs, from what the process is (pure, for the decision table): the switch is not
    /// <c>0</c>, the M:N switch is off, and the entry assembly is a Go program's.
    /// </summary>
    internal static bool DeadlockDetectionEnabled(string? setting, bool multiplexed, bool goProgram) =>
        setting != "0" && !multiplexed && goProgram;

    // Called by a park on an asleep reason, the first time only: decides once whether this process is
    // checked, and if it is, starts the monitor.
    private static void DecideDeadlockMonitor()
    {
        if (Interlocked.CompareExchange(ref s_monitorDecided, 1, 0) != 0)
            return;

        // The census the near-miss rows read (Behavioral DeadlockNearMisses): with GO2CS_DEADLOCK_CENSUS=1 the process
        // prints, at exit, how many wakes it could not account for. Any is a waker the census missed.
        if (Environment.GetEnvironmentVariable("GO2CS_DEADLOCK_CENSUS") == "1")
            AppDomain.CurrentDomain.ProcessExit += static (_, _) => Console.Error.WriteLine($"go2cs deadlock census: unknown wakers {UnknownWakers}");

        bool goProgram = Assembly.GetEntryAssembly()?.IsDefined(typeof(GoProgramAttribute), inherit: false) == true;

        if (!DeadlockDetectionEnabled(Environment.GetEnvironmentVariable("GO2CS_DEADLOCK"), GoScheduler.Enabled, goProgram))
            return;

        int grace = int.TryParse(Environment.GetEnvironmentVariable("GO2CS_DEADLOCK_GRACE_MS"), out int parsed) && parsed >= 0
            ? parsed
            : DefaultGraceMilliseconds;

        Thread monitor = new(() => DeadlockMonitor(grace))
        {
            IsBackground = true,
            Name = "go2cs deadlock monitor"
        };

        // Started without the parking goroutine's ExecutionContext, as the timer service thread is.
        using (ExecutionContext.SuppressFlow())
            monitor.Start();
    }

    private static void DeadlockMonitor(int grace)
    {
        long seen = -1;           // the epoch at the last tick
        long provenEpoch = -1;    // the epoch the proof last held at, or -1
        long provenAt = 0;

        while (true)
        {
            Thread.Sleep(MonitorTickMilliseconds);

            if (Volatile.Read(ref s_unknownWakers) != 0 || GoCgoLibraries.AnyRegistered)
                return; // off for the process

            long epoch = Interlocked.Read(ref s_epoch);
            long now = Environment.TickCount64;

            if (epoch != seen)
            {
                // Something ran: the process is not quiet, and no earlier proof stands.
                seen = epoch;
                provenEpoch = -1;
                continue;
            }

            // A cheap gate before the snapshot: main must be asleep (or gone by Goexit).
            if (!s_mainExited && !(s_main is { } main && IsAsleepWait(main.Reason) && !main.IsReadied))
            {
                provenEpoch = -1;
                continue;
            }

            if (provenEpoch == epoch && now - provenAt < grace)
                continue;

            if (!AllGoroutinesAsleep(out long at))
            {
                provenEpoch = -1;
                continue;
            }

            if (provenEpoch == at)
                FatalReport.Deadlock(FatalError.DeadLock()); // held a grace apart with the epoch unmoved

            provenEpoch = at;
            provenAt = now;
        }
    }

    /// <summary>
    /// The counting proof at one instant: whether every user goroutine, main among them, is parked on an asleep
    /// wait and not readied, with no waker registered, no timer pending and no system work pending, all read
    /// between two equal readings of the epoch, which <paramref name="epoch"/> returns.
    /// </summary>
    internal static bool AllGoroutinesAsleep(out long epoch)
    {
        epoch = Interlocked.Read(ref s_epoch);

        if (Volatile.Read(ref s_wakers) != 0 || GoTimer.AnyPending || SystemWorkPending?.Invoke() == true)
            return false;

        Goroutine[] live;

        // Exclusive on the profile gate, as AllGoroutinesForeverBlocked: no goroutine is half-registered.
        s_profileGate.EnterWriteLock();

        try
        {
            live = Snapshot();
        }
        finally
        {
            s_profileGate.ExitWriteLock();
        }

        List<(WaitReason Reason, bool Readied, bool IsMain)> users = new(live.Length);

        foreach (Goroutine goroutine in UserGoroutines(live))
            users.Add((goroutine.Reason, goroutine.IsReadied, ReferenceEquals(goroutine, s_main)));

        if (!IsAsleepDeadlock(users, s_mainExited))
            return false;

        return Interlocked.Read(ref s_epoch) == epoch;
    }

    /// <summary>
    /// The decision over each user goroutine's (wait reason, readied, is main): every one parked on an asleep wait
    /// and not readied, and main among them unless it ended by <c>runtime.Goexit</c>. GolibTests
    /// AsleepDeadlockDecisionTests pins the table.
    /// </summary>
    internal static bool IsAsleepDeadlock(IEnumerable<(WaitReason Reason, bool Readied, bool IsMain)> users, bool mainExited)
    {
        bool mainBlocked = mainExited;

        foreach ((WaitReason reason, bool readied, bool isMain) in users)
        {
            if (readied || !IsAsleepWait(reason))
                return false;

            if (isMain)
                mainBlocked = true;
        }

        return mainBlocked;
    }
}
