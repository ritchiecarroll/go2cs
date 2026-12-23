// SchedulerSurplusTests.cs - Gbtc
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

// The threads added while goroutines held theirs go away again although the run queue never runs empty (GO2CS_MN=1).
// A carrier retired only after 100 ms without work, and goroutines that yield in a loop keep the queue filled: after 100
// goroutines had blocked at once, 100 carriers took turns on 4 Ps, a step cost a thread wake, and the program ran a hundred
// times slower for as long as the yielding went on (sync/atomic's TestValueCompareAndSwapConcurrent: 1,640 s, 2026-12-23).
//
// In a CHILD, because GO2CS_MN is read once per process, with two Ps. The burst comes three times, so a carrier is added
// again after others retired. A goroutine locked to its thread parks all the while: its carrier is never surplus.
//
// The second row: a surplus carrier that a waker chose for the goroutine it queued serves it before it retires. One that
// retired first left the goroutine to the next idle timeout: after a burst, a sleep of 30 ms took 100.
[TestClass]
public class SchedulerSurplusTests
{
    private const string ChildVariable = "GO2CS_TEST_SURPLUS_CHILD";
    private const int Procs = 2, Blockers = 20, Yielders = 64, Bursts = 3;

    // The CHILD. Run on its own (no variable) it does nothing.
    [TestMethod]
    public void ChildBurstOfBlockedThreadsUnderAFullQueue()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        // The two Ps, the locked goroutine's carrier, and one for a P the monitor injected.
        const int Settled = Procs + 2;
        bool stop = false;
        long turns = 0;
        int threads = 0, moves = 0;
        using CountdownEvent ended = new(Yielders + 1);

        async GoTask Yielder()
        {
            while (!Volatile.Read(ref stop))
            {
                Interlocked.Increment(ref turns);
                await builtin.Goschedꞏtwin();
            }

            ended.Signal();
        }

        async GoTask Locked()
        {
            runtime_package.LockOSThread();
            int thread = Environment.CurrentManagedThreadId;

            while (!Volatile.Read(ref stop))
            {
                await time_package.Sleepꞏtwin(time_package.Millisecond);
                threads++;

                if (Environment.CurrentManagedThreadId != thread)
                    moves++;
            }

            runtime_package.UnlockOSThread();
            ended.Signal();
        }

        static void Never() => throw new InvalidOperationException("the twin runs");

        for (int i = 0; i < Yielders; i++)
            builtin.goǃtwin(Never, Yielder);

        builtin.goǃtwin(Never, Locked);

        bool fell = true;
        string counts = "";

        for (int burst = 0; fell && burst < Bursts; burst++)
        {
            using CountdownEvent blocked = new(Blockers), back = new(Blockers);
            using ManualResetEventSlim gate = new();

            void Blocker()
            {
                blocked.Signal();
                gate.Wait();
                back.Signal();
            }

            for (int i = 0; i < Blockers; i++)
                builtin.goǃtwin(Blocker, () => { Blocker(); return default; });

            Assert.IsTrue(blocked.Wait(TimeSpan.FromSeconds(60)), "every blocker holds a thread");
            int peak = GoScheduler.CarriersForTest;
            gate.Set();
            Assert.IsTrue(back.Wait(TimeSpan.FromSeconds(60)), "every blocker came back");

            long since = Stopwatch.GetTimestamp();

            while (GoScheduler.CarriersForTest > Settled && Stopwatch.GetElapsedTime(since) < TimeSpan.FromSeconds(10))
                Thread.Sleep(5);

            int left = GoScheduler.CarriersForTest;
            fell = left <= Settled;
            counts += $" {peak}->{left}";
        }

        // Those left serve the queue.
        long before = Interlocked.Read(ref turns);
        Thread.Sleep(200);
        long after = Interlocked.Read(ref turns);

        Volatile.Write(ref stop, true);
        bool all = ended.Wait(TimeSpan.FromSeconds(30));

        Console.WriteLine($"SURPLUS {(fell ? "FELL" : "STAYED")}{counts} turns={after - before} locked={threads} moves={moves}: {GoScheduler.Reading()}");
        Assert.IsTrue(fell, $"the carriers fell to {Settled} at most after each burst:{counts}");
        Assert.IsTrue(after > before, "the yielding goroutines go on");
        Assert.IsTrue(all, "every goroutine ended");
        Assert.AreEqual(0, moves, "the locked goroutine kept its thread");
    }

    // The CHILD of the wake row. After each burst every carrier is idle, most of them surplus, and the timer's thread wakes
    // one for the goroutine whose sleep ended.
    [TestMethod]
    public void ChildSleepAfterABurstOfBlockedThreads()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        const int Rounds = 10;
        int late = 0;
        string took = "";

        for (int round = 0; round < Rounds; round++)
        {
            using CountdownEvent blocked = new(Blockers), back = new(Blockers);
            using ManualResetEventSlim gate = new(), woke = new();

            void Blocker()
            {
                blocked.Signal();
                gate.Wait();
                back.Signal();
            }

            async GoTask Sleeper()
            {
                await time_package.Sleepꞏtwin(30 * time_package.Millisecond);
                woke.Set();
            }

            for (int i = 0; i < Blockers; i++)
                builtin.goǃtwin(Blocker, () => { Blocker(); return default; });

            Assert.IsTrue(blocked.Wait(TimeSpan.FromSeconds(60)), "every blocker holds a thread");
            gate.Set();
            Assert.IsTrue(back.Wait(TimeSpan.FromSeconds(60)), "every blocker came back");

            long since = Stopwatch.GetTimestamp();
            builtin.goǃtwin(() => throw new InvalidOperationException("the twin runs"), Sleeper);
            Assert.IsTrue(woke.Wait(TimeSpan.FromSeconds(30)), "the sleep ended");

            double ms = Stopwatch.GetElapsedTime(since).TotalMilliseconds;
            took += $" {ms:F0}";

            if (ms > 60)
                late++;
        }

        // Nine rounds of ten took 100 ms when the wake was spent; a busy machine may still delay some.
        Console.WriteLine($"SURPLUS {(late <= Rounds / 2 ? "WOKE" : "LATE")} ms={took}: {GoScheduler.Reading()}");
        Assert.IsTrue(late <= Rounds / 2, $"{late} of {Rounds} sleeps of 30 ms took more than 60:{took}");
    }

    [TestMethod]
    public void SurplusCarriersRetireWhileTheQueueIsNeverEmpty() =>
        RunChild(nameof(ChildBurstOfBlockedThreadsUnderAFullQueue), "SURPLUS FELL");

    [TestMethod]
    public void ASurplusCarrierServesTheWakeItWasChosenFor() =>
        RunChild(nameof(ChildSleepAfterABurstOfBlockedThreads), "SURPLUS WOKE");

    private static void RunChild(string row, string expected)
    {
        string filter = $"FullyQualifiedName={typeof(SchedulerSurplusTests).FullName}.{row}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(SchedulerSurplusTests).Assembly.Location, "--filter", filter, "--logger", "console;verbosity=detailed"])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment[ChildVariable] = "1";
        start.Environment["GO2CS_MN"] = "1";
        start.Environment["GO2CS_MN_PROCS"] = $"{Procs}";
        start.Environment["GO2CS_MN_READING"] = "1"; // the monitor counts the violations only then

        using Process process = Process.Start(start)!;
        Task<string> stdout = process.StandardOutput.ReadToEndAsync();
        Task<string> stderr = process.StandardError.ReadToEndAsync();

        if (!process.WaitForExit(240_000))
        {
            process.Kill(entireProcessTree: true);
            Assert.Fail("the child did not finish in 240 s");
        }

        string child = stdout.Result + stderr.Result;

        Assert.IsTrue(child.Contains(expected, StringComparison.Ordinal), $"{expected}:\n{child}");
        Assert.IsTrue(child.Contains("shared-floor-violations=0", StringComparison.Ordinal), $"never fewer than P shared carriers:\n{child}");
        Assert.AreEqual(0, process.ExitCode, $"the child failed:\n{child}");
    }
}
