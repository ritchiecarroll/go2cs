// SchedulerStrandedQueueTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

#nullable enable

using System;
using System.Diagnostics;
using System.Threading;
using System.Threading.Tasks;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

// A queued goroutine is served although every carrier left is blocked (GO2CS_MN=1). A goroutine that ends locked to its
// thread ends the thread with it, and the refill at that point counts carriers, the blocked ones included. When those
// had given their P back already, the monitor had nothing more to retake, and it started a carrier only at a retake: a
// goroutine queued before the locked one ended stood in the queue for good, with every P free. Met in os's own tests
// (TestProgWideChdir after 25 parallel tests, 2026-12-23).
//
// The order is forced in a CHILD (GO2CS_MN is read once per process), with one P and the monitor's P injection off:
//   blocker    blocks its carrier in a managed wait, and the monitor retakes its P for the next goroutine queued;
//   locker     takes the second carrier and spins, so that carrier counts as free to serve and none is added;
//   stranded   is queued now, then the locker locks its thread and ends, and the second carrier ends with it.
//
// The second row: a goroutine that readies another, then locks its thread and ends, must not take the readied one with
// it. That one waits in the run-next slot of the carrier that ends, and nothing else knows of it.
[TestClass]
public class SchedulerStrandedQueueTests
{
    private const string ChildVariable = "GO2CS_TEST_STRANDED_CHILD";

    // The CHILD. Run on its own (no variable) it does nothing.
    [TestMethod]
    public void ChildQueuedGoroutineWhileTheLastFreeCarrierEnds()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        using ManualResetEventSlim blocked = new(), unblock = new(), spinning = new(), served = new();
        bool queued = false;

        Go(() =>
        {
            blocked.Set();
            unblock.Wait();
        });

        Assert.IsTrue(blocked.Wait(TimeSpan.FromSeconds(30)), "the blocker started");

        // Spins rather than waits: a carrier seen waiting is retaken, and a retake starts a carrier.
        Go(() =>
        {
            spinning.Set();

            while (!Volatile.Read(ref queued))
                Thread.SpinWait(50);

            runtime_package.LockOSThread();
        });

        Assert.IsTrue(spinning.Wait(TimeSpan.FromSeconds(30)), "the monitor retook the blocker's P and the locker started");

        Go(served.Set);
        Volatile.Write(ref queued, true);

        bool ran = served.Wait(TimeSpan.FromSeconds(20));
        Console.WriteLine($"STRANDED {(ran ? "SERVED" : "NEVER RAN")}: {GoScheduler.Reading()}");
        unblock.Set();

        Assert.IsTrue(ran, "the queued goroutine ran");
    }

    // The CHILD of the run-next row. A goroutine readied by another waits in the run-next slot of the waker's carrier; the
    // waker then locks its thread and ends in the same step, and the carrier ends with it, the slot still full.
    [TestMethod]
    public void ChildGoroutineReadiedByOneThatThenEndsLocked()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        // The monitor empties the slot of a step that runs past a millisecond, so the step must be short: the first rounds
        // compile it, and a later one ends before the monitor looks.
        const int Rounds = 200;
        int round = 0;
        bool ran = true;

        for (; ran && round < Rounds; round++)
        {
            using ManualResetEventSlim served = new();

            Go(() =>
            {
                Go(served.Set);
                runtime_package.LockOSThread();
            });

            ran = served.Wait(TimeSpan.FromSeconds(20));
        }

        Console.WriteLine($"STRANDED {(ran ? "SERVED" : "NEVER RAN")} round={round}: {GoScheduler.Reading()}");

        Assert.IsTrue(ran, $"the readied goroutine ran, round {round}");
    }

    [TestMethod]
    public void AQueuedGoroutineIsServedWhenEveryCarrierLeftIsBlocked() =>
        RunChild(nameof(ChildQueuedGoroutineWhileTheLastFreeCarrierEnds), "1 ");

    [TestMethod]
    public void AReadiedGoroutineOutlivesTheCarrierOfAWakerThatEndsLocked() =>
        RunChild(nameof(ChildGoroutineReadiedByOneThatThenEndsLocked), "");

    private static void RunChild(string row, string retired)
    {
        string filter = $"FullyQualifiedName={typeof(SchedulerStrandedQueueTests).FullName}.{row}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(SchedulerStrandedQueueTests).Assembly.Location, "--filter", filter, "--logger", "console;verbosity=detailed"])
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

        // The locker's thread ended with it (pin-retired), or the row did not reach the state it guards.
        Assert.IsTrue(child.Contains("STRANDED SERVED", StringComparison.Ordinal), $"the queued goroutine ran:\n{child}");
        Assert.IsTrue(child.Contains($"pin-retired={retired}", StringComparison.Ordinal), $"each locked goroutine's carrier ended with it:\n{child}");
        Assert.AreEqual(0, process.ExitCode, $"the child failed:\n{child}");
    }

    private static void Go(Action body) => builtin.goǃtwin(body, () => { body(); return default; });
}
