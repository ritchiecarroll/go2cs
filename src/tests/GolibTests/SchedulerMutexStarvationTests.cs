// SchedulerMutexStarvationTests.cs - Gbtc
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

// A parked waiter of a sync.Mutex is not starved by a goroutine that unlocks and locks again at once (GO2CS_MN=1). Go
// hands the lock to a waiter that has waited past 1 ms. Go's own TestMutexFairness failed half its runs with four copies
// side by side, "can't acquire Mutex in 10 seconds" (2026-12-23).
//
// In a CHILD, because GO2CS_MN is read once per process. The hog is a thread that holds the lock for a millisecond at a
// time and lets go of it for some nanoseconds, so a waiter that only looks after it was woken always comes too late.
[TestClass]
public class SchedulerMutexStarvationTests
{
    private const string ChildVariable = "GO2CS_TEST_STARVE_CHILD";
    private const int Waiters = 4, Rounds = 25, Counters = 8, CountRounds = 1000;

    // The CHILD. Run on its own (no variable) it does nothing.
    [TestMethod]
    public void ChildParkedWaitersUnderABusyLock()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        ж<sync_package.Mutex> mu = builtin.Ꮡ(new sync_package.Mutex());
        bool stop = false;
        int inside = 0, overlaps = 0, taken = 0, turns = 0;
        using CountdownEvent done = new(Waiters);

        void Enter()
        {
            if (Interlocked.Increment(ref inside) != 1)
                Interlocked.Increment(ref overlaps);
        }

        Thread hog = new(() =>
        {
            while (!Volatile.Read(ref stop))
            {
                mu.Value.Lock();
                Enter();
                turns++;
                Thread.Sleep(1);
                Interlocked.Decrement(ref inside);
                mu.Value.Unlock();
            }
        });

        hog.Start();

        async GoTask Waiter()
        {
            for (int i = 0; i < Rounds; i++)
            {
                await mu.Lockꞏtwin();
                Enter();
                Interlocked.Increment(ref taken);
                Interlocked.Decrement(ref inside);
                mu.Value.Unlock();

                // The hog has the lock again before the next round, as in Go's test.
                await time_package.Sleepꞏtwin(5 * time_package.Millisecond);
            }

            done.Signal();
        }

        for (int i = 0; i < Waiters; i++)
            builtin.goǃtwin(() => throw new InvalidOperationException("the twin runs"), Waiter);

        bool all = done.Wait(TimeSpan.FromSeconds(30));
        int got = Volatile.Read(ref taken);
        Volatile.Write(ref stop, true);
        hog.Join();

        // With the hand-off a round costs the hog two or three turns; without it, 40 to 1,200 (one waiter in reach of the
        // lock for some nanoseconds a turn).
        Console.WriteLine($"STARVE {(all ? "SERVED" : "STARVED")} taken={got} overlaps={overlaps} turns={turns}: {GoScheduler.Reading()}");
        Assert.AreEqual(0, overlaps, "one holder at a time");
        Assert.IsTrue(all, $"every waiter got the lock {Rounds} times, {got} in all");
        Assert.IsTrue(turns <= 10 * Waiters * Rounds, $"the busy thread had the lock {turns} times for {got} of the waiters'");
    }

    // The CHILD of the counting row: a handed lock has one owner at every moment, and none is handed to nobody. Eight
    // goroutines count under the lock without atomics. One round in eight holds it across a sleep, so the others wait past a
    // millisecond and the lock is handed on; one in eight leaves the Unlock to another goroutine, as Go allows. A thread tries the
    // lock all the time, so that some hand-offs find it taken by a newcomer.
    [TestMethod]
    public void ChildCountUnderAHandedLock()
    {
        if (Environment.GetEnvironmentVariable(ChildVariable) != "1")
            return;

        Assert.IsTrue(GoScheduler.Enabled, "the child runs with GO2CS_MN=1");

        ж<sync_package.Mutex> mu = builtin.Ꮡ(new sync_package.Mutex());
        int inside = 0, overlaps = 0, count = 0, tried = 0;
        bool stop = false;
        using CountdownEvent done = new(Counters);

        Thread newcomer = new(() =>
        {
            while (!Volatile.Read(ref stop))
            {
                if (!mu.Value.TryLock())
                    continue;

                if (Interlocked.Increment(ref inside) != 1)
                    Interlocked.Increment(ref overlaps);

                count++;
                tried++;
                Interlocked.Decrement(ref inside);
                mu.Value.Unlock();
            }
        });

        newcomer.Start();

        async GoTask Counter()
        {
            for (int i = 0; i < CountRounds; i++)
            {
                await mu.Lockꞏtwin();

                if (Interlocked.Increment(ref inside) != 1)
                    Interlocked.Increment(ref overlaps);

                int before = count;

                if (i % 8 == 3)
                    await time_package.Sleepꞏtwin(200 * time_package.Microsecond);

                count = before + 1;
                Interlocked.Decrement(ref inside);

                if (i % 8 == 5)
                    builtin.goǃtwin(() => mu.Value.Unlock(), () => { mu.Value.Unlock(); return default; });
                else
                    mu.Value.Unlock();
            }

            done.Signal();
        }

        for (int i = 0; i < Counters; i++)
            builtin.goǃtwin(() => throw new InvalidOperationException("the twin runs"), Counter);

        bool all = done.Wait(TimeSpan.FromSeconds(120));
        Volatile.Write(ref stop, true);
        newcomer.Join();

        // The last Unlock can still be on its way, in a goroutine of its own.
        bool free = SpinWait.SpinUntil(() => mu.Value.TryLock(), TimeSpan.FromSeconds(20));

        Console.WriteLine($"COUNT {(all && free ? "DONE" : "STUCK")} count={count - tried} overlaps={overlaps} tried={tried}: {GoScheduler.Reading()}");
        Assert.IsTrue(all, $"every goroutine counted to the end, {count} in all");
        Assert.IsTrue(free, "the lock is free at the end");
        Assert.AreEqual(0, overlaps, "one holder at a time");
        Assert.AreEqual(Counters * CountRounds + tried, count, "no count is lost");
    }

    [TestMethod]
    public void AParkedWaiterIsNotStarvedByABusyLock() =>
        RunChild(nameof(ChildParkedWaitersUnderABusyLock), $"STARVE SERVED taken={Waiters * Rounds} overlaps=0");

    [TestMethod]
    public void AHandedLockHasOneOwner() =>
        RunChild(nameof(ChildCountUnderAHandedLock), $"COUNT DONE count={Counters * CountRounds} overlaps=0");

    private static void RunChild(string row, string expected)
    {
        string filter = $"FullyQualifiedName={typeof(SchedulerMutexStarvationTests).FullName}.{row}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(SchedulerMutexStarvationTests).Assembly.Location, "--filter", filter, "--logger", "console;verbosity=detailed"])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment[ChildVariable] = "1";
        start.Environment["GO2CS_MN"] = "1";

        using Process process = Process.Start(start)!;
        Task<string> stdout = process.StandardOutput.ReadToEndAsync();
        Task<string> stderr = process.StandardError.ReadToEndAsync();

        if (!process.WaitForExit(180_000))
        {
            process.Kill(entireProcessTree: true);
            Assert.Fail("the child did not finish in 180 s");
        }

        string child = stdout.Result + stderr.Result;

        Assert.IsTrue(child.Contains(expected, StringComparison.Ordinal), $"the child prints {expected}:\n{child}");
        Assert.AreEqual(0, process.ExitCode, $"the child failed:\n{child}");
    }
}
