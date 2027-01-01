// MainGoexitTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Threading;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

// runtime.Goexit from the MAIN goroutine (docs/DESIGN-goexit-main.md, COORD's D1 rulings). Main has no goroutine root,
// and an exception nothing catches runs no finally, so every deferring frame catches a from-main Goexit through
// GoFrame.IsPanic's marker, runs its deferred calls with recover() reading nil, and raises a fresh from-main Goexit
// at its end. A goroutine's Goexit keeps failing the filter. The process-level arms (the park, the two fatal errors,
// os.Exit and a panic after it, iter.Pull) are the behavioral GoexitFromMain.
//
// Each frame test runs on a thread of its own: GoexitException marks its thread as exiting (GoexitException.Started),
// which must not leak into the next test on a shared thread.
[TestClass]
public class MainGoexitTests
{
    private static Exception? OnFreshThread(Action body)
    {
        Exception? escaped = null;

        Thread thread = new(() =>
        {
            try
            {
                body();
            }
            catch (Exception ex)
            {
                escaped = ex;
            }
        });

        thread.Start();
        thread.Join();
        return escaped;
    }

    // func f() { defer deferred(); runtime.Goexit() } on main, in the emitted shape.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void deferringFrame(Action deferred, Action body)
    {
        GoFrame ᒐ = default;
        try {
            defer(deferred, ref ᒐ);
            body();
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    }

    private static void mainGoexit() => throw new GoexitException(fromMain: true);

    [TestMethod]
    public void AFrameRunsItsDeferredCallsAndRaisesMainsGoexitAgain()
    {
        bool ran = false;
        object? recovered = "not called";

        Exception? escaped = OnFreshThread(() => deferringFrame(() =>
        {
            ran = true;
            recovered = recover();
        }, mainGoexit));

        Assert.IsTrue(ran, "the frame's deferred call must run");
        Assert.IsNull(recovered, "recover() reads nil while a Goexit runs the deferred calls");
        Assert.IsInstanceOfType(escaped, typeof(GoexitException), "the Goexit must leave the frame, not end in its catch");
        Assert.IsTrue(((GoexitException)escaped!).FromMain, "it leaves the frame still marked as main's");
    }

    // Go runs the deferred calls of every frame on main's stack, innermost first (the design's arm (e)).
    [TestMethod]
    public void EveryFrameOnTheStackRunsItsDeferredCallsInnermostFirst()
    {
        List<string> order = [];

        Exception? escaped = OnFreshThread(() =>
            deferringFrame(() => order.Add("outer"), () =>
                deferringFrame(() => order.Add("inner"), mainGoexit)));

        CollectionAssert.AreEqual(new[] { "inner", "outer" }, order);
        Assert.IsTrue(escaped is GoexitException { FromMain: true }, $"escaped: {escaped}");
    }

    // The marker answers only for main: a goroutine's Goexit still fails the filter and unwinds to its root, exactly
    // as before (GoexitDefers is the behavioral control).
    [TestMethod]
    public void AGoroutinesGoexitStillFailsTheFilter()
    {
        Assert.IsFalse(GoFrame.IsPanic(new GoexitException(), out _), "a goroutine's Goexit is not caught by a deferring frame");
        Assert.IsTrue(GoFrame.IsPanic(new GoexitException(fromMain: true), out PanicException? marker), "main's is");
        Assert.IsNull(marker!.State, "the marker carries no value a recover() could return");
    }

    // A deferred call that panics while main's Goexit runs: recovered, the Goexit goes on (Go's
    // TestRecoveredPanicAfterGoexit); unrecovered, the panic wins.
    [TestMethod]
    public void APanicInADeferredCallDecidesWhetherTheGoexitGoesOn()
    {
        object? recovered = null;

        Exception? escaped = OnFreshThread(() =>
        {
            GoFrame ᒐ = default;
            try {
                defer(() => recovered = recover(), ref ᒐ);
                defer(() => throw panic("in a deferred call"), ref ᒐ);
                mainGoexit();
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        });

        Assert.AreEqual("in a deferred call", recovered?.ToString(), "the earlier-registered deferred call recovers the panic");
        Assert.IsTrue(escaped is GoexitException { FromMain: true }, $"a recovered panic lets main's Goexit go on; escaped: {escaped}");

        escaped = OnFreshThread(() => deferringFrame(() => throw panic("unrecovered"), mainGoexit));

        Assert.IsInstanceOfType(escaped, typeof(PanicException), "an unrecovered panic in a deferred call replaces the Goexit");
    }

    // The park's two entry points see main's Goexit through what wrapped it: the test host's Task (an
    // AggregateException) and reflection.
    [TestMethod]
    public void MainGoexitIsSeenThroughItsWrappers()
    {
        GoexitException main = new(fromMain: true);

        Assert.IsTrue(MainGoexit.Is(main));
        Assert.IsTrue(MainGoexit.Is(new AggregateException(main)));
        Assert.IsTrue(MainGoexit.Is(new TargetInvocationException(new AggregateException(main))));
        Assert.IsFalse(MainGoexit.Is(new GoexitException()), "a goroutine's Goexit is not main's");
        Assert.IsFalse(MainGoexit.Is(new InvalidOperationException()));
        Assert.IsFalse(MainGoexit.Is(null));
    }

    // The dead-program check with main ended by Goexit: main counts as blocked for good, so the goroutines left decide
    // alone (the design's step 5). The rows beside ForeverWaitDeadlockDecisionTests' table.
    [TestMethod]
    public void AnExitedMainLeavesTheDecisionToTheGoroutinesLeft()
    {
        static bool Decide(params (WaitReason Reason, bool Readied, bool IsMain)[] users) =>
            Goroutine.IsProvableDeadlock(users, mainExited: true);

        Assert.IsTrue(Decide((WaitReason.SelectNoCases, false, false)), "the one goroutine left in select {}");
        Assert.IsTrue(Decide((WaitReason.ChanReceiveNilChan, false, false), (WaitReason.ChanSendNilChan, false, false)), "every goroutine left in a forever wait");
        Assert.IsFalse(Decide((WaitReason.SelectNoCases, false, false), (WaitReason.Zero, false, false)), "a goroutine left that can still run");
        Assert.IsFalse(Decide((WaitReason.SelectNoCases, true, false)), "a goroutine already readied");
        Assert.IsFalse(Decide((WaitReason.ChanReceive, false, false)), "the named residual: an ordinary channel wait blocks instead of reporting");
        Assert.IsFalse(Goroutine.IsProvableDeadlock([(WaitReason.SelectNoCases, false, false)]), "control: with main not exited, no main among them is no deadlock");
    }

    // THE ORDER THE PARK'S PROOF RESTS ON (J674, G's review). MainGoexit.NothingLeft reads the deadlock epoch, the
    // count, the system count, the timers and the epoch again, and answers "nothing left" only between two equal
    // epochs. Whether that can be wrong depends on the order in which Goroutine.Register and Goroutine.Unregister
    // move the count, the epoch and the system count. These tests read that order FROM THE SOURCE and then walk every
    // interleaving of the writes with the five reads: no sleeps, no threads. The control walks the orders that were
    // there before and finds the false answers.
    private static string GoroutineSource([CallerFilePath] string thisFile = "") =>
        Path.GetFullPath(Path.Combine(Path.GetDirectoryName(thisFile)!, "..", "..", "core", "golib", "runtime", "Goroutine.cs"));

    // The statements of one method of Goroutine.cs that move a counter, in source order.
    private static List<string> CounterWritesOf(string source, string signature)
    {
        int start = source.IndexOf(signature, StringComparison.Ordinal);
        Assert.IsTrue(start >= 0, $"Goroutine.cs has no \"{signature}\"");

        // The method ends at the first closing brace at member indentation.
        int end = source.IndexOf("\n    }", start, StringComparison.Ordinal);
        Assert.IsTrue(end > start, $"the end of \"{signature}\" was not found");

        string body = source[start..end];
        SortedDictionary<int, string> found = [];

        foreach ((string statement, string name) in new[]
        {
            ("Interlocked.Increment(ref s_count)", "count+"), ("Interlocked.Decrement(ref s_count)", "count-"),
            ("Interlocked.Increment(ref s_systemCount)", "system+"), ("Interlocked.Decrement(ref s_systemCount)", "system-"),
            ("Interlocked.Increment(ref s_epoch)", "epoch+")
        })
        {
            int at = body.IndexOf(statement, StringComparison.Ordinal);

            if (at < 0)
                continue;

            Assert.AreEqual(-1, body.IndexOf(statement, at + 1, StringComparison.Ordinal), $"\"{statement}\" stands twice in \"{signature}\"");
            found[at] = name;
        }

        return [.. found.Values];
    }

    // How many interleavings of `writes` (in their order) with the park's five reads (in theirs) end in "nothing
    // left", and how many there are. `count` and `system` are the counters at the start, `running` whether a timer's
    // callback is running at the start; the write "callback-" is that callback's return.
    private static (int False, int All) NothingLeftAnswers(IReadOnlyList<string> writes, int count, int system, bool running)
    {
        string[] reads = ["epoch1", "count", "system", "timers", "epoch2"];
        int falseAnswers = 0, all = 0;

        void Walk(int w, int r, int c, int s, int e, bool run, int e1, int readCount, int readSystem, bool readTimers, int e2)
        {
            if (w == writes.Count && r == reads.Length)
            {
                all++;

                // MainGoexit.NothingLeft: UserCount > 1 or a pending timer is "something left"; else the epochs decide.
                if (readCount - readSystem <= 1 && !readTimers && e1 == e2)
                    falseAnswers++;

                return;
            }

            if (w < writes.Count)
            {
                switch (writes[w])
                {
                    case "count+": Walk(w + 1, r, c + 1, s, e, run, e1, readCount, readSystem, readTimers, e2); break;
                    case "count-": Walk(w + 1, r, c - 1, s, e, run, e1, readCount, readSystem, readTimers, e2); break;
                    case "system+": Walk(w + 1, r, c, s + 1, e, run, e1, readCount, readSystem, readTimers, e2); break;
                    case "system-": Walk(w + 1, r, c, s - 1, e, run, e1, readCount, readSystem, readTimers, e2); break;
                    case "epoch+": Walk(w + 1, r, c, s, e + 1, run, e1, readCount, readSystem, readTimers, e2); break;
                    case "callback-": Walk(w + 1, r, c, s, e, false, e1, readCount, readSystem, readTimers, e2); break;
                    default: Assert.Fail($"unknown write {writes[w]}"); break;
                }
            }

            if (r < reads.Length)
            {
                switch (reads[r])
                {
                    case "epoch1": Walk(w, r + 1, c, s, e, run, e, readCount, readSystem, readTimers, e2); break;
                    case "count": Walk(w, r + 1, c, s, e, run, e1, c, readSystem, readTimers, e2); break;
                    case "system": Walk(w, r + 1, c, s, e, run, e1, readCount, s, readTimers, e2); break;
                    case "timers": Walk(w, r + 1, c, s, e, run, e1, readCount, readSystem, run, e2); break;
                    case "epoch2": Walk(w, r + 1, c, s, e, run, e1, readCount, readSystem, readTimers, e); break;
                }
            }
        }

        Walk(0, 0, count, system, 0, running, 0, 0, 0, false, 0);

        return (falseAnswers, all);
    }

    [TestMethod]
    public void ARegistrationMovesTheCountBeforeTheEpochAndTheSystemCountLast()
    {
        string path = GoroutineSource();

        if (!File.Exists(path))
            Assert.Inconclusive($"golib source not found at {path}; this guard reads the source tree it was built from");

        string source = File.ReadAllText(path);

        // UserCount reads the count first and the system count after it; the walks below read in that order.
        StringAssert.Contains(source, "UserCount => Volatile.Read(ref s_count) - Volatile.Read(ref s_systemCount);");

        List<string> register = CounterWritesOf(source, "private static Goroutine Register(");
        List<string> unregister = CounterWritesOf(source, "private static void Unregister(");

        CollectionAssert.AreEqual(new[] { "count+", "epoch+", "system+" }, register, "Register: the count, then the epoch, then the system count");
        CollectionAssert.AreEqual(new[] { "system-", "count-" }, unregister, "Unregister: the system count, then the count; no epoch");

        // 1. A timer's callback starts a user goroutine and returns; main is the only goroutine before. Something is
        //    left the whole time: the running callback first, the goroutine after.
        List<string> userFromTimer = [.. register.FindAll(static write => write != "system+"), "callback-"];
        Assert.AreEqual((0, 56), NothingLeftAnswers(userFromTimer, count: 1, system: 0, running: true), "a timer's callback starts a goroutine");

        // 2. A system goroutine registers beside main and one user goroutine: the user goroutine is left.
        Assert.AreEqual((0, 56), NothingLeftAnswers(register, count: 2, system: 0, running: false), "a system goroutine starts beside a user goroutine");

        // 3. A system goroutine ends beside main and one user goroutine: the user goroutine is left.
        Assert.AreEqual((0, 21), NothingLeftAnswers(unregister, count: 3, system: 1, running: false), "a system goroutine ends beside a user goroutine");

        // CONTROL: the orders as they stood before are walked the same way and give false answers.
        Assert.AreEqual((3, 56), NothingLeftAnswers(["epoch+", "count+", "callback-"], count: 1, system: 0, running: true), "control: the epoch before the count");
        Assert.AreEqual((1, 56), NothingLeftAnswers(["epoch+", "count+", "system+"], count: 2, system: 0, running: false), "control: the epoch before the count, a system goroutine");
        Assert.AreEqual((6, 21), NothingLeftAnswers(["count-", "system-"], count: 3, system: 1, running: false), "control: the count before the system count");
    }
}
