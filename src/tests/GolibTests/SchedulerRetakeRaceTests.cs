// SchedulerRetakeRaceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

#nullable enable

using System;
using System.Diagnostics;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

// The monitor's retake against a step that moves on (GO2CS_MN=1). The monitor reads a carrier as blocked (in a step, and
// in a native call or a managed wait for two ticks), and only then publishes the retake of its P. Between the reading and
// the exchange the step can move on by itself, and each row here lets it, through GoScheduler.BeforeRetakeForTest (null
// in every program). Each order is forced in a CHILD (GO2CS_MN is read once per process), with one P and the monitor's P
// injection off.
//
//   pinned     a goroutine locked to its thread hands its P off (a blocking native call) in that gap. It counted itself
//              blocked, the monitor counted it again, and the carrier kept one flag for the two: the pinned-blocked
//              count stayed one too high for good. The shared carriers are then read as one more than there are, the
//              last one retires when idle, and a goroutine queued afterwards never runs.
//   stood      the same, and the step then comes back from its call and blocks again before the monitor reads it a
//              second time (GoScheduler.AfterRetakeForTest). The second hand-off meets the retake, so the monitor cannot
//              withdraw it: the retake counts, and the carrier's two pinned shares each fall once.
//   ended      a step ends in that gap. The retake stood against a carrier holding no step: one P too many and one
//              carrier counted blocked, until that carrier ran its next step to the end.
//   blocked    a step that handed its P off readies a goroutine. It must not wait in that carrier's run-next slot: the
//              thread is not running, and the monitor empties the slot of a running step only.
[TestClass]
public class SchedulerRetakeRaceTests
{
    private const string ChildVariable = "GO2CS_TEST_RETAKE_CHILD";

    // The CHILD of the pinned row. Run on its own (no variable) it does nothing.
    [TestMethod]
    public void ChildPinnedStepHandsItsPOffAsTheMonitorRetakesIt()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        using ManualResetEventSlim inStep = new(), atRetake = new(), entered = new(), waiterRan = new(), served = new();
        Thread? pinned = null;
        int forced = 0;

        GoScheduler.BeforeRetakeForTest = thread =>
        {
            if (!ReferenceEquals(thread, Volatile.Read(ref pinned)) || Interlocked.Exchange(ref forced, 1) != 0)
                return;

            // The monitor has read the step as waiting. The step now hands its P off, before the retake is published.
            atRetake.Set();

            if (!entered.Wait(TimeSpan.FromSeconds(10)))
                Volatile.Write(ref forced, 2);
        };

        async GoTask Locked()
        {
            runtime_package.LockOSThread();

            // A park while locked: from here on the carrier serves this goroutine alone (the pin).
            await builtin.Goschedꞏtwin();

            Volatile.Write(ref pinned, Thread.CurrentThread);
            inStep.Set();

            // A managed wait while a goroutine waits for the P: the monitor reads this step as blocked.
            atRetake.Wait();

            GoNativeCall.Enter(NativeCallHint.Blocks);
            entered.Set();
            Thread.Sleep(200);
            GoNativeCall.Exit();
        }

        builtin.goǃtwin(static () => throw new InvalidOperationException("the child runs the twin"), Locked);
        Assert.IsTrue(inStep.Wait(TimeSpan.FromSeconds(30)), "the locked goroutine reached its second step");

        // Work that waits for the only P, so the monitor looks for a step to retake.
        Go(waiterRan.Set);

        bool moved = entered.Wait(TimeSpan.FromSeconds(30));
        bool waited = waiterRan.Wait(TimeSpan.FromSeconds(30));

        // The locked goroutine ends, and its thread with it; then the shared carrier idles past its retire check.
        bool retired = Poll(() => Counter(GoScheduler.Reading(), "pin-retired") == 1);
        Thread.Sleep(500);

        Go(served.Set);
        bool ran = served.Wait(TimeSpan.FromSeconds(20));

        Console.WriteLine($"RETAKE-RACE pinned {(ran ? "SERVED" : "NEVER RAN")} forced={Volatile.Read(ref forced)} pinned-blocked={GoScheduler.PinnedBlocked}: {GoScheduler.Reading()}");

        Assert.IsTrue(moved && waited && retired, $"the order was forced: moved={moved} waited={waited} retired={retired}");
        Assert.AreEqual(1, Volatile.Read(ref forced), "the step handed its P off between the monitor's reading and its retake");
        Assert.AreEqual(0, GoScheduler.PinnedBlocked, "no pinned carrier is counted blocked once every locked goroutine has ended");
        Assert.IsTrue(ran, "a goroutine queued afterwards ran");
    }

    // The CHILD of the stood row.
    [TestMethod]
    public void ChildPinnedStepMeetsTheRetakeAfterItHandedItsPOff()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        using ManualResetEventSlim inStep = new(), atRetake = new(), entered = new(), published = new(), reentered = new(), counted = new(), waiterRan = new(), served = new();
        Thread? pinned = null;
        int forced = 0, met = 0;

        GoScheduler.BeforeRetakeForTest = thread =>
        {
            if (!ReferenceEquals(thread, Volatile.Read(ref pinned)) || Interlocked.Exchange(ref forced, 1) != 0)
                return;

            // The monitor has read the step as waiting. The step now hands its P off, before the retake is published.
            atRetake.Set();

            if (!entered.Wait(TimeSpan.FromSeconds(10)))
                Volatile.Write(ref forced, 2);
        };

        GoScheduler.AfterRetakeForTest = thread =>
        {
            if (!ReferenceEquals(thread, Volatile.Read(ref pinned)) || Interlocked.Exchange(ref met, 1) != 0)
                return;

            // The retake is published. The step comes back from its call and blocks again, and that second hand-off meets
            // the retake, before the monitor reads the step a second time.
            published.Set();

            if (!reentered.Wait(TimeSpan.FromSeconds(10)))
                Volatile.Write(ref met, 2);
        };

        async GoTask Locked()
        {
            runtime_package.LockOSThread();

            // A park while locked: from here on the carrier serves this goroutine alone (the pin).
            await builtin.Goschedꞏtwin();

            Volatile.Write(ref pinned, Thread.CurrentThread);
            inStep.Set();

            // A managed wait while a goroutine waits for the P: the monitor reads this step as blocked.
            atRetake.Wait();

            GoNativeCall.Enter(NativeCallHint.Blocks);
            entered.Set();
            published.Wait(TimeSpan.FromSeconds(15));

            // The waiting goroutine has run, so the run queue is empty and the second hand-off below asks for no carrier
            // (that would wait for the lock the monitor holds across its walk).
            waiterRan.Wait(TimeSpan.FromSeconds(15));
            GoNativeCall.Exit();

            GoNativeCall.Enter(NativeCallHint.Blocks);
            reentered.Set();
            counted.Wait(TimeSpan.FromSeconds(15));
            GoNativeCall.Exit();
        }

        builtin.goǃtwin(static () => throw new InvalidOperationException("the child runs the twin"), Locked);
        Assert.IsTrue(inStep.Wait(TimeSpan.FromSeconds(30)), "the locked goroutine reached its second step");

        // Work that waits for the only P, so the monitor looks for a step to retake.
        Go(waiterRan.Set);

        bool moved = entered.Wait(TimeSpan.FromSeconds(30));
        bool waited = waiterRan.Wait(TimeSpan.FromSeconds(30));

        // The monitor's walk ends and counts the retake; only then does the locked goroutine come back a second time.
        bool stood = Poll(() => Counter(GoScheduler.Reading(), "sensed") + Counter(GoScheduler.Reading(), "retakes") >= 1);
        long retakes = Counter(GoScheduler.Reading(), "sensed") + Counter(GoScheduler.Reading(), "retakes");
        counted.Set();

        // The locked goroutine ends, and its thread with it; then the shared carrier idles past its retire check.
        bool retired = Poll(() => Counter(GoScheduler.Reading(), "pin-retired") == 1);
        Thread.Sleep(500);

        Go(served.Set);
        bool ran = served.Wait(TimeSpan.FromSeconds(20));

        Console.WriteLine($"RETAKE-RACE stood {(ran ? "SERVED" : "NEVER RAN")} forced={Volatile.Read(ref forced)} met={Volatile.Read(ref met)} counted={retakes} pinned-blocked={GoScheduler.PinnedBlocked}: {GoScheduler.Reading()}");

        Assert.IsTrue(moved && waited && retired, $"the order was forced: moved={moved} waited={waited} retired={retired}");
        Assert.AreEqual(1, Volatile.Read(ref forced), "the step handed its P off between the monitor's reading and its retake");
        Assert.AreEqual(1, Volatile.Read(ref met), "the step's second hand-off met the retake before the monitor read the step again");
        Assert.IsTrue(stood, "the monitor counted the retake");
        Assert.AreEqual(1L, retakes, "the retake stood");
        Assert.AreEqual(0, GoScheduler.PinnedBlocked, "no pinned carrier is counted blocked once every locked goroutine has ended");
        Assert.IsTrue(ran, "a goroutine queued afterwards ran");
    }

    // The CHILD of the ended row.
    [TestMethod]
    public void ChildStepEndsAsTheMonitorRetakesIt()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        using ManualResetEventSlim inStep = new(), atRetake = new(), waiterRan = new(), published = new();
        Thread? carrier = null;
        int forced = 0;

        // The scheduler starts with the first goroutine: the base is read after one has run and ended.
        using (ManualResetEventSlim warm = new())
        {
            Go(warm.Set);
            Assert.IsTrue(warm.Wait(TimeSpan.FromSeconds(30)), "the scheduler started");
            Thread.Sleep(200);
        }

        (long blocked, long free) before = Base();

        GoScheduler.BeforeRetakeForTest = thread =>
        {
            if (!ReferenceEquals(thread, Volatile.Read(ref carrier)) || Interlocked.Exchange(ref forced, 1) != 0)
                return;

            // The monitor has read the step as waiting. The step now ends and gives its P to the next goroutine, which runs
            // and ends too; the carrier is idle when the retake is published.
            atRetake.Set();

            if (!waiterRan.Wait(TimeSpan.FromSeconds(10)))
                Volatile.Write(ref forced, 2);

            Thread.Sleep(50);
            published.Set();
        };

        Go(() =>
        {
            Volatile.Write(ref carrier, Thread.CurrentThread);
            inStep.Set();
            atRetake.Wait();
        });

        Assert.IsTrue(inStep.Wait(TimeSpan.FromSeconds(30)), "the goroutine started");
        Go(waiterRan.Set);

        bool waited = waiterRan.Wait(TimeSpan.FromSeconds(30));
        bool done = published.Wait(TimeSpan.FromSeconds(30));
        Thread.Sleep(200);

        (long blocked, long free) after = Base();

        Console.WriteLine($"RETAKE-RACE ended {(after == before ? "AT BASE" : "RAISED")} forced={Volatile.Read(ref forced)} before={before} after={after}: {GoScheduler.Reading()}");

        Assert.IsTrue(waited && done, $"the order was forced: waited={waited} published={done}");
        Assert.AreEqual(1, Volatile.Read(ref forced), "the step ended between the monitor's reading and its retake");
        Assert.AreEqual(before, after, "no carrier is counted blocked and no P is added once every goroutine has ended");
    }

    // The CHILD of the blocked row.
    [TestMethod]
    public void ChildStepThatHandedItsPOffReadiesAGoroutine()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        using ManualResetEventSlim receiving = new(), received = new(), ended = new();
        channel<int> wake = new(0);
        bool ran = false;

        async GoTask Receiver()
        {
            receiving.Set();
            await wake.Receiveꞏtwin();
            received.Set();
        }

        builtin.goǃtwin(static () => throw new InvalidOperationException("the child runs the twin"), Receiver);
        Assert.IsTrue(receiving.Wait(TimeSpan.FromSeconds(30)), "the receiver started");
        Thread.Sleep(300);

        Go(() =>
        {
            GoNativeCall.Enter(NativeCallHint.Blocks);

            try
            {
                // The receiver is parked, so the send completes at once and readies it, on a thread that holds no P.
                wake.Send(1);
                ran = received.Wait(TimeSpan.FromSeconds(3));
            }
            finally
            {
                GoNativeCall.Exit();
            }

            ended.Set();
        });

        Assert.IsTrue(ended.Wait(TimeSpan.FromSeconds(30)), "the sender ended");

        Console.WriteLine($"RETAKE-RACE blocked {(ran ? "SERVED" : "WAITED")}: {GoScheduler.Reading()}");

        Assert.IsTrue(ran, "the readied goroutine ran while the step that readied it was still blocked");
    }

    [TestMethod]
    public void APinnedStepThatHandsItsPOffAsTheMonitorRetakesItIsCountedOnce() =>
        RunChild(nameof(ChildPinnedStepHandsItsPOffAsTheMonitorRetakesIt), "RETAKE-RACE pinned SERVED forced=1 pinned-blocked=0:");

    [TestMethod]
    public void APinnedStepThatMeetsTheRetakeAfterItHandedItsPOffLowersBothShares() =>
        RunChild(nameof(ChildPinnedStepMeetsTheRetakeAfterItHandedItsPOff), "RETAKE-RACE stood SERVED forced=1 met=1 counted=1 pinned-blocked=0:");

    [TestMethod]
    public void ARetakeOfAStepThatEndedIsTakenBack() =>
        RunChild(nameof(ChildStepEndsAsTheMonitorRetakesIt), "RETAKE-RACE ended AT BASE forced=1 ");

    [TestMethod]
    public void AGoroutineReadiedByABlockedStepDoesNotWaitInItsSlot() =>
        RunChild(nameof(ChildStepThatHandedItsPOffReadiesAGoroutine), "RETAKE-RACE blocked SERVED:");

    private static void RunChild(string row, string expected)
    {
        string filter = $"FullyQualifiedName={typeof(SchedulerRetakeRaceTests).FullName}.{row}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(SchedulerRetakeRaceTests).Assembly.Location, "--filter", filter, "--logger", "console;verbosity=detailed"])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment[ChildVariable] = "1";
        start.Environment["GO2CS_MN"] = "1";
        start.Environment["GO2CS_MN_PROCS"] = "1";
        start.Environment["GO2CS_MN_PREEMPT_MS"] = "0";

        using Process process = Process.Start(start)!;
        Task<string> stdout = process.StandardOutput.ReadToEndAsync();
        Task<string> stderr = process.StandardError.ReadToEndAsync();

        if (!process.WaitForExit(180_000))
        {
            process.Kill(entireProcessTree: true);
            Assert.Fail("the child did not finish in 180 s");
        }

        string child = stdout.Result + stderr.Result;

        Assert.IsTrue(child.Contains(expected, StringComparison.Ordinal), $"the child's line begins \"{expected}\":\n{child}");
        Assert.AreEqual(0, process.ExitCode, $"the child failed:\n{child}");
    }

    // The carriers counted blocked and the Ps free now: equal before and after a row whose goroutines have all ended.
    private static (long blocked, long free) Base()
    {
        string reading = GoScheduler.Reading();
        return (Counter(reading, "blocked"), Counter(reading, "p-free"));
    }

    private static long Counter(string reading, string name)
    {
        Match match = Regex.Match(reading, $@"(?:^|\s){Regex.Escape(name)}=(?<value>-?\d+)");
        return match.Success ? long.Parse(match.Groups["value"].Value) : -1;
    }

    private static bool Poll(Func<bool> reached, int seconds = 20)
    {
        Stopwatch watch = Stopwatch.StartNew();

        while (!reached())
        {
            if (watch.Elapsed > TimeSpan.FromSeconds(seconds))
                return false;

            Thread.Sleep(20);
        }

        return true;
    }

    private static void Go(Action body) => builtin.goǃtwin(body, () => { body(); return default; });
}
