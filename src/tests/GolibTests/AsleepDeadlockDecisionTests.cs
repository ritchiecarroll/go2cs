using System;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// The deadlock monitor's decision table (golib Goroutine.Deadlock.cs), pinned row by row: Go's checkdead for
// the ordinary waits, in a Go program.
//
// A wait is ASLEEP only where every wake of it readies the goroutine before it signals (the allow-list), so
// "parked and not readied" is exact. The proof counts: an epoch that every Ready, every goroutine's
// registration and every waker registration moves, read on both sides of the check. Detection runs only in a
// Go program (its entry assembly carries [GoProgram]), not under M:N, not once a cgo package has loaded, and not
// with GO2CS_DEADLOCK=0. A wake from a thread nothing counts turns it off (UnknownWakers).
//
// The process-level arms are behavioral: DeadlockAsleepShapes must report (and its Mutex shape must finish);
// DeadlockNearMisses must not, and its census must read 0.
[TestClass]
public class AsleepDeadlockDecisionTests
{
    private const int TimeoutMs = 10_000;

    private static bool Decide(params (WaitReason Reason, bool Readied, bool IsMain)[] users) =>
        Goroutine.IsAsleepDeadlock(users, mainExited: false);

    // Every reason golib can set, against the allow-list. A reason added later lands on the "not asleep" side
    // until it is decided here on purpose.
    [TestMethod]
    public void TheAllowListIsExactlyTheWaitsEveryWakeReadies()
    {
        WaitReason[] asleep =
        [
            WaitReason.ChanReceive, WaitReason.ChanSend, WaitReason.Select,
            WaitReason.SyncWaitGroupWait, WaitReason.SyncCondWait,
            WaitReason.SyncRWMutexRLock, WaitReason.SyncRWMutexLock,
            WaitReason.ChanReceiveNilChan, WaitReason.ChanSendNilChan, WaitReason.SelectNoCases
        ];

        foreach (WaitReason reason in WaitReasons.Parked())
            Assert.AreEqual(Array.IndexOf(asleep, reason) >= 0, Goroutine.IsAsleepWait(reason), $"{reason} ({WaitReasons.Text(reason)})");

        Assert.IsFalse(Goroutine.IsAsleepWait(WaitReason.Zero), "running");
    }

    // What the allow-list leaves out, by name: a goroutine in one reads as running, so the result is a missed
    // report and never a false one.
    [TestMethod]
    public void WaitsWhoseWakeIsNotReadiedAreNotAsleep()
    {
        Assert.IsFalse(Goroutine.IsAsleepWait(WaitReason.SyncMutexLock), "sync.Mutex: a SemaphoreSlim that readies nothing");
        Assert.IsFalse(Goroutine.IsAsleepWait(WaitReason.Semacquire), "internal/poll's fd mutex parks as semacquire and readies nothing");
        Assert.IsFalse(Goroutine.IsAsleepWait(WaitReason.IOWait), "the poller wakes it");
        Assert.IsFalse(Goroutine.IsAsleepWait(WaitReason.Sleep), "an event wakes it");
    }

    [TestMethod]
    public void EveryGoroutineAsleepWithMainIsADeadlock()
    {
        Assert.IsTrue(Decide((WaitReason.ChanReceive, false, true)), "main alone on a receive");
        Assert.IsTrue(Decide((WaitReason.ChanSend, false, true), (WaitReason.ChanReceive, false, false)), "main and a worker");
        Assert.IsTrue(Decide((WaitReason.SyncWaitGroupWait, false, true), (WaitReason.Select, false, false), (WaitReason.SyncCondWait, false, false)));
        Assert.IsTrue(Decide((WaitReason.SyncRWMutexLock, false, true), (WaitReason.SyncRWMutexRLock, false, false)));
    }

    // The forever-wait rule's named residual (ForeverWaitDeadlockDecisionTests) is what this table reports.
    [TestMethod]
    public void TheForeverRulesResidualIsReportedHere()
    {
        Assert.IsTrue(Decide((WaitReason.ChanReceiveNilChan, false, true), (WaitReason.ChanReceive, false, false)));
        Assert.IsTrue(Decide((WaitReason.SelectNoCases, false, true), (WaitReason.ChanSend, false, false)));
        Assert.IsTrue(Decide((WaitReason.SelectNoCases, false, true), (WaitReason.Select, false, false)));
    }

    // P3's shape: main parked on a receive, a worker parked on a sync.Mutex that main has unlocked. The worker's
    // wake is not readied, so however long its thread takes to run, it is never read as asleep.
    [TestMethod]
    public void AGoroutineOnAMutexIsNeverAsleep()
    {
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, true), (WaitReason.SyncMutexLock, false, false)));
    }

    [TestMethod]
    public void AGoroutineThatCanRunIsNotADeadlock()
    {
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, true), (WaitReason.Zero, false, false)), "a running worker");
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, true), (WaitReason.ChanSend, true, false)), "a readied worker");
        Assert.IsFalse(Decide((WaitReason.ChanReceive, true, true)), "a readied main");
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, true), (WaitReason.IOWait, false, false)), "a worker in I/O");
    }

    // A host thread that never entered through the generated Main is no Go main: with no main among the
    // goroutines, nothing is reported, unless main ended by runtime.Goexit.
    [TestMethod]
    public void MainMustBeAmongTheAsleep()
    {
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, false)), "no main");
        Assert.IsFalse(Decide(), "no goroutines");
        Assert.IsFalse(Decide((WaitReason.Zero, false, true), (WaitReason.ChanReceive, false, false)), "main running");
        Assert.IsTrue(Goroutine.IsAsleepDeadlock([(WaitReason.ChanReceive, false, false)], mainExited: true), "main gone by Goexit");
    }

    [TestMethod]
    public void DetectionRunsInAGoProgramOnly()
    {
        Assert.IsTrue(Goroutine.DeadlockDetectionEnabled(null, multiplexed: false, goProgram: true), "on by default");
        Assert.IsTrue(Goroutine.DeadlockDetectionEnabled("1", multiplexed: false, goProgram: true));
        Assert.IsFalse(Goroutine.DeadlockDetectionEnabled("0", multiplexed: false, goProgram: true), "GO2CS_DEADLOCK=0");
        Assert.IsFalse(Goroutine.DeadlockDetectionEnabled(null, multiplexed: true, goProgram: true), "off under M:N for .5");
        Assert.IsFalse(Goroutine.DeadlockDetectionEnabled(null, multiplexed: false, goProgram: false), "a C# host or a test host");
    }

    // This assembly's entry is the test host, which carries no [GoProgram]: the monitor never runs here.
    [TestMethod]
    public void TheTestHostIsNoGoProgram()
    {
        Assert.IsFalse(System.Reflection.Assembly.GetEntryAssembly()?.IsDefined(typeof(GoProgramAttribute), inherit: false) == true);
    }

    // The counting invariants: a Ready moves the epoch, and so does a goroutine's creation, before `go` returns.
    [TestMethod]
    public void ReadyAndCreationMoveTheEpoch()
    {
        long before = Goroutine.DeadlockEpoch;
        using ManualResetEventSlim release = new(false);
        Goroutine.Start(() => release.Wait());
        Assert.IsTrue(Goroutine.DeadlockEpoch > before, "creation");
        release.Set();

        channel<int> ch = new(0);
        using ManualResetEventSlim done = new(false);
        WaitParked(StartReceiver(ch, done));
        before = Goroutine.DeadlockEpoch;
        ch.Send(1);
        Assert.IsTrue(Goroutine.DeadlockEpoch > before, "a Ready");
        Assert.IsTrue(done.Wait(TimeoutMs));
    }

    // The census gate: a goroutine readied by a thread that is no goroutine, not the timer service and holds no
    // waker registration is a wake nothing counts. A goroutine's own wake is not.
    [TestMethod]
    public void AWakeFromAnUncountedThreadIsCounted()
    {
        int before = Goroutine.UnknownWakers;

        channel<int> fromGoroutine = new(0);
        using ManualResetEventSlim done1 = new(false);
        WaitParked(StartReceiver(fromGoroutine, done1));
        Goroutine.Start(() => fromGoroutine.Send(1));
        Assert.IsTrue(done1.Wait(TimeoutMs));
        Assert.AreEqual(before, Goroutine.UnknownWakers, "a goroutine's wake is counted by the epoch");

        channel<int> fromThread = new(0);
        using ManualResetEventSlim done2 = new(false);
        WaitParked(StartReceiver(fromThread, done2));
        Thread host = new(() => fromThread.Send(1)) { IsBackground = true };
        host.Start();
        Assert.IsTrue(done2.Wait(TimeoutMs));
        host.Join();
        Assert.AreEqual(before + 1, Goroutine.UnknownWakers, "a plain thread's wake is one nothing counts");
    }

    // A goroutine that receives once from ch, then sets done; its identity is published before it receives.
    private static StrongBox<Goroutine?> StartReceiver(channel<int> ch, ManualResetEventSlim done)
    {
        StrongBox<Goroutine?> receiver = new(null);

        Goroutine.Start(() =>
        {
            Volatile.Write(ref receiver.Value, Goroutine.Current);
            ch.Receive();
            done.Set();
        });

        return receiver;
    }

    // Parked on its receive, as golib counts it.
    private static void WaitParked(StrongBox<Goroutine?> receiver)
    {
        long deadline = Environment.TickCount64 + TimeoutMs;

        while (Volatile.Read(ref receiver.Value) is not { } g || g.Reason != WaitReason.ChanReceive)
        {
            if (Environment.TickCount64 > deadline)
                Assert.Fail("the receiver never parked");

            Thread.Sleep(1);
        }
    }
}
