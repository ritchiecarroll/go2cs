// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using fmt = fmt_package;
using Δruntime = runtime_package;
using Δsync = sync_package;
using Δtesting = testing_package;
using static time_package;
using @internal;
using static go.time_internal_test_package;
using Δtime = time_package;

partial class time_test_package {

internal partial struct TestTicker_type /*dyn*/ {
    internal nint count;
    internal Δtime.Duration delta;
}

public static void TestTicker(ж<Δtesting.T> t) {
    var errsᴷ = new stackAppend<@string>();

    t.Parallel();

    // We want to test that a ticker takes as much time as expected.
    // Since we don't want the test to run for too long, we don't
    // want to use lengthy times. This makes the test inherently flaky.
    // Start with a short time, but try again with a long one if the
    // first test fails.

    nint baseCount = 10;
    var baseDelta = 20 * Millisecond;

    // On Darwin ARM64 the tick frequency seems limited. Issue 35692.
    if ((Δruntime.GOOS == "darwin"u8 || Δruntime.GOOS == "ios"u8) && Δruntime.GOARCH == "arm64"u8) {
        // The following test will run ticker count/2 times then reset
        // the ticker to double the duration for the rest of count/2.
        // Since tick frequency is limited on Darwin ARM64, use even
        // number to give the ticks more time to let the test pass.
        // See CL 220638.
        baseCount = 6;
        baseDelta = 100 * Millisecond;
    }

    ref var errs = ref heap<slice<@string>>(out var Ꮡerrs);
    [GoFunc("TestTicker.func1")] void logErrs() {
        foreach (var (_, e) in range(Ꮡerrs.ValueSlot)) {
            t.Log(e);
        }
    }

    foreach (var (_, test) in range(slice<TestTicker_type>([new(
        count: baseCount,
        delta: baseDelta
    ), new(
        count: 8,
        delta: 1 * Second
    )
    ]))) {
        nint count = test.count;
        var delta = test.delta;
        var ticker = NewTicker(delta);
        var t0 = Now();
        foreach (var _ᴛ1 in range(count / 2)) {
            ᐸꟷ(ticker.C);
        }
        ticker.Reset(delta * 2);
        foreach (var _ᴛ2 in range(count - count / 2)) {
            ᐸꟷ(ticker.C);
        }
        ticker.Stop();
        var t1 = Now();
        var dt = t1.Sub(t0);
        var target = 3 * delta * ((Δtime.Duration)(int64)(count / 2));
        var slop = target * 3 / 10;
        if (dt < target - slop || dt > target + slop) {
            var evalᴛ1 = fmt.Sprintf("%d %s ticks then %d %s ticks took %s, expected [%s,%s]"u8, count / 2, delta, count / 2, delta * 2, dt, target - slop, target + slop);
            errs = append(errsᴷ, errs, evalᴛ1);
            if (dt > target + slop) {
                // System may be overloaded; sleep a bit
                // in the hopes it will recover.
                Sleep(Second / 2);
            }
            continue;
        }
        // Now test that the ticker stopped.
        Sleep(2 * delta);
        var selᴛ20 = ticker.C;
        switch (builtin.trySelect(ᐸꟷ(selᴛ20, ꓸꓸꓸ))) {
        case 0 when selᴛ20.ꟷᐳ(out _): {
            errs = append(errs, (@string)"Ticker did not shut down");
            continue;
            break;
        }
        default: {
            // ok
            break;
        }}

        // Test passed, so all done.
        if (len(errs) > 0) {
            t.Logf("saw %d errors, ignoring to avoid flakiness", len(errs));
            logErrs();
        }

        return;
    }

    t.Errorf("saw %d errors", len(errs));
    logErrs();
}

// Issue 21874
public static void TestTickerStopWithDirectInitialization(ж<Δtesting.T> t) {
    var c = new channel<Δtime.Time>(0);
    var tk = Ꮡ(new Ticker(C: c.AsRecvOnly()));
    tk.Stop();
}

// Test that a bug tearing down a ticker has been fixed. This routine should not deadlock.
public static void TestTeardown(ж<Δtesting.T> t) {
    t.Parallel();

    var Delta = 100 * Millisecond;
    if (Δtesting.Short()) {
        Delta = 20 * Millisecond;
    }
    foreach (var _ᴛ1 in range(3)) {
        var ticker = NewTicker(Delta);
        ᐸꟷ(ticker.C);
        ticker.Stop();
    }
}

// Test the Tick convenience wrapper.
public static partial void TestTick(ж<Δtesting.T> t) {
    // Test that giving a negative duration returns nil.
    var got = Tick(-1); if (got != nil) {
        t.Errorf("Tick(-1) = %v; want nil", got.AsRecvOnly());
    }
}

// Test that NewTicker panics when given a duration less than zero.
public static void TestNewTickerLtZeroDuration(ж<Δtesting.T> t) { GoFrame ᒐ = default; try {
    defer([GoFunc("TestNewTickerLtZeroDuration.func1")] () => {
        var err = recover(); if (err == nil) {
            t.Errorf("NewTicker(-1) should have panicked");
        }
    }, ref ᒐ);
    NewTicker(-1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Test that Ticker.Reset panics when given a duration less than zero.
public static void TestTickerResetLtZeroDuration(ж<Δtesting.T> t) { GoFrame ᒐ = default; try {
    defer([GoFunc("TestTickerResetLtZeroDuration.func1")] () => {
        var err = recover(); if (err == nil) {
            t.Errorf("Ticker.Reset(0) should have panicked");
        }
    }, ref ᒐ);
    var tk = NewTicker(Second);
    tk.Reset(0);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object outputChannelIsClosedˢ = (@string)"output channel is closed"u8;
internal static readonly object timerExpiredˢ = (@string)"timer expired"u8;

public static partial void TestLongAdjustTimers(ж<Δtesting.T> t) { GoFrame ᒐ = default; try {
    if (Δruntime.GOOS == "android"u8 || Δruntime.GOOS == "ios"u8 || Δruntime.GOOS == "plan9"u8) {
        t.Skipf("skipping on %s - too slow", Δruntime.GOOS);
    }
    if (Δtesting.Short() && Δruntime.NumCPU() < 2) {
        t.Skipf("skipping in short mode, insufficient CPUs");
    }

    t.Parallel();
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    defer(Ꮡwg.Wait, ref ᒐ);

    // Build up the timer heap.
    const nint count = 5000;
    Ꮡwg.Add(count);
    foreach (var _ᴛ1 in range(count)) {
        goǃ([GoFunc("TestLongAdjustTimers.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            Sleep(10 * Microsecond);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    foreach (var _ᴛ2 in range(count)) {
        Sleep(1 * Microsecond);
    }

    // Give ourselves 60 seconds to complete.
    // This used to reliably fail on a Mac M3 laptop,
    // which needed 77 seconds.
    // Trybots are slower, so it will fail even more reliably there.
    // With the fix, the code runs in under a second.
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    AfterFunc((Δtime.Duration)(60000000000L), [GoFunc("TestLongAdjustTimers.func2")] () => {
        close(doneʗ1);
    });

    // Set up a queuing goroutine to ping pong through the scheduler.
    var inQ = new channel<Action>(0);
    var outQ = new channel<Action>(0);

    defer(ᴛ1 => close(ᴛ1), inQ, ref ᒐ);

    Ꮡwg.Add(1);
    var doneʗ2 = done;
    var inQʗ1 = inQ;
    var outQʗ1 = outQ;
    goǃ([GoFunc("TestLongAdjustTimers.func3")] () => { GoFrame ᒐ = default; try {
        var qᴷ = new stackAppend<Action>();
        defer(Ꮡwg.Done, ref ᒐ);
        defer(ᴛ1 => close(ᴛ1), outQʗ1, ref ᒐ);
        slice<Action> q = default;
        for (;;) {
            channel<Action> sendTo = default;
            Action send = default;
            if (len(q) > 0) {
                sendTo = outQʗ1;
                send = q[0];
            }
            var sendToᴛ1 = sendTo.ᐸꟷ(send, ꓸꓸꓸ);
            var inQᴛ1 = inQʗ1;
            var doneᴛ1 = doneʗ2;
            switch (select(sendToᴛ1, ᐸꟷ(inQᴛ1, ꓸꓸꓸ), ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
            case 0: {
                q = q[1..];
                break;
            }
            case 1 when inQᴛ1.ꟷᐳ(out var f, out var ok): {
                if (!ok) {
                    return;
                }
                q = append(qᴷ, q, f);
                break;
            }
            case 2 when doneᴛ1.ꟷᐳ(out _): {
                return;
            }}
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    foreach (var i in range(50000)) {
        const nint @try = 20;
        foreach (var _ᴛ3 in range(@try)) {
            inQ.ᐸꟷ([GoFunc("TestLongAdjustTimers.func4")] () => {
            });
        }
        foreach (var _ᴛ4 in range(@try)) {
            var outQᴛ1 = outQ;
            var selᴛ25 = After((Δtime.Duration)(5000000000L));
            var doneᴛ2 = done;
            switch (select(ᐸꟷ(outQᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ25, ꓸꓸꓸ), ᐸꟷ(doneᴛ2, ꓸꓸꓸ))) {
            case 0 when outQᴛ1.ꟷᐳ(out var _, out var ok): {
                if (!ok) {
                    t.Fatal(outputChannelIsClosedˢ);
                }
                break;
            }
            case 1 when selᴛ25.ꟷᐳ(out _): {
                t.Fatalf("failed to read work, iteration %d", i);
                break;
            }
            case 2 when doneᴛ2.ꟷᐳ(out _): {
                t.Fatal(timerExpiredˢ);
                break;
            }}
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
public static void BenchmarkTicker(ж<Δtesting.B> b) {
    benchmark(b, [GoFunc("BenchmarkTicker.func1")] (ж<Δtesting.PB> pb) => {
        var ticker = NewTicker(Nanosecond);
        while (pb.Next()) {
            ᐸꟷ(ticker.C);
        }
        ticker.Stop();
    });
}

public static void BenchmarkTickerReset(ж<Δtesting.B> b) {
    benchmark(b, [GoFunc("BenchmarkTickerReset.func1")] (ж<Δtesting.PB> pb) => {
        var ticker = NewTicker(Nanosecond);
        while (pb.Next()) {
            ticker.Reset(Nanosecond * 2);
        }
        ticker.Stop();
    });
}

public static void BenchmarkTickerResetNaive(ж<Δtesting.B> b) {
    benchmark(b, [GoFunc("BenchmarkTickerResetNaive.func1")] (ж<Δtesting.PB> pb) => {
        var ticker = NewTicker(Nanosecond);
        while (pb.Next()) {
            ticker.Stop();
            ticker = NewTicker(Nanosecond * 2);
        }
        ticker.Stop();
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingTestTimerGCWithˢ = (@string)"skipping TestTimerGC with asynctimerchan=1"u8;
internal static ref readonly @string afterˢ => ref afterˢᵇ;
private static readonly @string afterˢᵇ = "After"u8;
internal static ref readonly @string tickˢ => ref tickˢᵇ;
private static readonly @string tickˢᵇ = "Tick"u8;
internal static ref readonly @string newTimerˢ => ref newTimerˢᵇ;
private static readonly @string newTimerˢᵇ = "NewTimer"u8;
internal static ref readonly @string newTickerˢ => ref newTickerˢᵇ;
private static readonly @string newTickerˢᵇ = "NewTicker"u8;
internal static ref readonly @string newTimerStopˢ => ref newTimerStopˢᵇ;
private static readonly @string newTimerStopˢᵇ = "NewTimerStop"u8;
internal static ref readonly @string newTickerStopˢ => ref newTickerStopˢᵇ;
private static readonly @string newTickerStopˢᵇ = "NewTickerStop"u8;

public static partial void TestTimerGC(ж<Δtesting.T> t) {
    if (time_internal_test_package.AsynctimerChan.Value() == "1"u8) {
        t.Skip(skippingTestTimerGCWithˢ);
    }

    [GoFunc("TestTimerGC.func1")] void run(ж<Δtesting.T> tΔ1, @string what, Action f) {
        tΔ1.Helper();
        tΔ1.Run(what, [GoFunc("TestTimerGC.func1.1")] (ж<Δtesting.T> tΔ2) => {
            tΔ2.Helper();
            UntypedFloat N = 1e4;
            ref var stats = ref heap(new Δruntime.MemStats(), out var Ꮡstats);
            Δruntime.GC();
            Δruntime.GC();
            Δruntime.GC();
            Δruntime.ReadMemStats(Ꮡstats);
            var before = (int64)(stats.Mallocs - stats.Frees);

            for (nint j = 0; j < (nint)N; j++) {
                f();
            }

            Δruntime.GC();
            Δruntime.GC();
            Δruntime.GC();
            Δruntime.ReadMemStats(Ꮡstats);
            var after = (int64)(stats.Mallocs - stats.Frees);

            // Allow some slack, but inuse >= N means at least 1 allocation per iteration.
            var inuse = after - before;
            if (inuse >= (int64)N) {
                tΔ2.Errorf("%s did not get GC'ed: %d allocations", what, inuse);

                Sleep(1 * Second);
                Δruntime.ReadMemStats(Ꮡstats);
                var afterΔ1 = (int64)(stats.Mallocs - stats.Frees);
                inuse = afterΔ1 - before;
                tΔ2.Errorf("after a sleep: %d allocations", inuse);
            }
        });
    }

    run(t, afterˢ, [GoFunc("TestTimerGC.func2")] () => {
        After(Hour);
    });
    run(t, tickˢ, [GoFunc("TestTimerGC.func3")] () => {
        Tick(Hour);
    });
    run(t, newTimerˢ, [GoFunc("TestTimerGC.func4")] () => {
        NewTimer(Hour);
    });
    run(t, newTickerˢ, [GoFunc("TestTimerGC.func5")] () => {
        NewTicker(Hour);
    });
    run(t, newTimerStopˢ, [GoFunc("TestTimerGC.func6")] () => {
        NewTimer(Hour).Stop();
    });
    run(t, newTickerStopˢ, [GoFunc("TestTimerGC.func7")] () => {
        NewTicker(Hour).Stop();
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string timerˢ => ref timerˢᵇ;
private static readonly @string timerˢᵇ = "Timer"u8;
internal static ref readonly @string tickerˢ => ref tickerˢᵇ;
private static readonly @string tickerˢᵇ = "Ticker"u8;

public static void TestChan(ж<Δtesting.T> t) {
    foreach (var (_, name) in range(slice<@string>(["0", "1", "2"]))) {
        t.Run("asynctimerchan="u8 + name, [GoFunc("TestChan.func1")] (ж<Δtesting.T> tΔ1) => {
            tΔ1.Setenv(godebugˢ, "asynctimerchan="u8 + name);
            tΔ1.Run(timerˢ, [GoFunc("TestChan.func1.1")] (ж<Δtesting.T> tΔ2) => {
                var tim = NewTimer((Δtime.Duration)(10000000000000L));
                testTimerChan(tΔ2, new time_test_package.time_Timerжtimer(tim), tim.C, name == "0"u8);
            });
            tΔ1.Run(tickerˢ, [GoFunc("TestChan.func1.2")] (ж<Δtesting.T> tΔ3) => {
                var tim = Ꮡ(new tickerTimer(Ticker: NewTicker((Δtime.Duration)(10000000000000L))));
                testTimerChan(tΔ3, new time_test_package.tickerTimerжtimer(tim), tim.C, name == "0"u8);
            });
        });
    }
}

partial interface timer {
    bool Stop();
    bool Reset(Δtime.Duration _);
}

// tickerTimer is a Timer with Reset and Stop methods that return bools,
// to have the same signatures as Timer.
partial struct tickerTimer {
    /*embed*/ public ж<time_package.Ticker> Ticker;
    internal bool stopped;
}

internal static bool Stop⁔(/*this*/ ref tickerTimer t) {
    var pending = !t.stopped;
    t.stopped = true;
    t.Ticker.Stop();
    return pending;
}

internal static bool Reset⁔(/*this*/ ref tickerTimer t, Δtime.Duration d) {
    var pending = !t.stopped;
    t.stopped = false;
    t.Ticker.Reset(d);
    return pending;
}

internal static partial void testTimerChan(ж<Δtesting.T> t, timer tim, /*<-*/channel<Δtime.Time> C, bool synctimerchan) {
    var (_, isTimer) = tim._<ж<Δtime.Timer>>(ᐧ);
    var isTicker = !isTimer;

    // Retry parameters. Enough to deflake even on slow machines.
    // Windows in particular has very coarse timers so we have to
    // wait 10ms just to make a timer go off.
    Δtime.Duration sched = /* 10 * Millisecond */ 10000000;
    const nint tries = 100;
    const nint drainTries = 5;

    // drain1 removes one potential stale time value
    // from the timer/ticker channel after Reset.
    // When using Go 1.23 sync timers/tickers, draining is never needed
    // (that's the whole point of the sync timer/ticker change).
    var Cʗ1 = C;
    [GoFunc("testTimerChan.func1")] void drain1() {
        foreach (var _ᴛ1 in range(drainTries)) {
            var Cᴛ1 = Cʗ1;
            switch (builtin.trySelect(ᐸꟷ(Cᴛ1, ꓸꓸꓸ))) {
            case 0 when Cᴛ1.ꟷᐳ(out _): {
                return;
            }
            default: {
                break;
            }}
            Sleep(sched);
        }
    }

    // drainAsync removes potential stale time values after Stop/Reset.
    // When using Go 1 async timers, draining one or two values
    // may be needed after Reset or Stop (see comments in body for details).
    var drain1ʗ1 = drain1;
    [GoFunc("testTimerChan.func2")] void drainAsync() {
        if (synctimerchan) {
            // sync timers must have the right semantics without draining:
            // there are no stale values.
            return;
        }

        // async timers can send one stale value (then the timer is disabled).
        drain1ʗ1();
        if (isTicker) {
            // async tickers can send two stale values: there may be one
            // sitting in the channel buffer, and there may also be one
            // send racing with the Reset/Stop+drain that arrives after
            // the first drain1 has pulled the value out.
            // This is rare, but it does happen on overloaded builder machines.
            // It can also be reproduced on an M3 MacBook Pro using:
            //
            //	go test -c strings
            //	stress ./strings.test &   # chew up CPU
            //	go test -c -race time
            //	stress -p 48 ./time.test -test.count=10 -test.run=TestChan/asynctimerchan=1/Ticker
            drain1ʗ1();
        }
    }
    var Cʗ2 = C;
    [GoFunc("testTimerChan.func3")] void noTick() {
        t.Helper();
        var Cᴛ2 = Cʗ2;
        switch (builtin.trySelect(ᐸꟷ(Cᴛ2, ꓸꓸꓸ))) {
        case 0 when Cᴛ2.ꟷᐳ(out _): {
            t.Errorf("extra tick");
            break;
        }
        default: {
            break;
        }}
    }
    var Cʗ3 = C;
    [GoFunc("testTimerChan.func4")] void assertTick() {
        t.Helper();
        var Cᴛ3 = Cʗ3;
        switch (builtin.trySelect(ᐸꟷ(Cᴛ3, ꓸꓸꓸ))) {
        case 0 when Cᴛ3.ꟷᐳ(out _): {
            return;
        }
        default: {
            break;
        }}
        foreach (var _ᴛ2 in range(tries)) {
            Sleep(sched);
            var Cᴛ4 = Cʗ3;
            switch (builtin.trySelect(ᐸꟷ(Cᴛ4, ꓸꓸꓸ))) {
            case 0 when Cᴛ4.ꟷᐳ(out _): {
                return;
            }
            default: {
                break;
            }}
        }
        t.Errorf("missing tick");
    }
    var Cʗ4 = C;
    [GoFunc("testTimerChan.func5")] void assertLen() {
        t.Helper();
        if (synctimerchan) {
            nint nΔ1 = len(Cʗ4); if (nΔ1 != 0) {
                t.Errorf("synctimer has len(C) = %d, want 0 (always)", nΔ1);
            }
            return;
        }
        nint n = default;
        n = len(Cʗ4); if (n == 1) {
            return;
        }
        foreach (var _ᴛ3 in range(tries)) {
            Sleep(sched);
            n = len(Cʗ4); if (n == 1) {
                return;
            }
        }
        t.Errorf("len(C) = %d, want 1", n);
    }

    // Test simple stop; timer never in heap.
    tim.Stop();
    noTick();

    // Test modify of timer not in heap.
    tim.Reset((Δtime.Duration)(10000000000000L));
    noTick();

    if (synctimerchan) {
        // Test modify of timer in heap.
        tim.Reset(1);
        Sleep(sched);
        nint l = len(C);
        nint c = cap(C); if (l != 0 || c != 0) {
            // t.Fatalf("len(C), cap(C) = %d, %d, want 0, 0", l, c)
        }
        assertTick();
    } else {
        // Test modify of timer in heap.
        tim.Reset(1);
        assertTick();
        Sleep(sched);
        tim.Reset((Δtime.Duration)(10000000000000L));
        drainAsync();
        noTick();

        // Test that len sees an immediate tick arrive
        // for Reset of timer in heap.
        tim.Reset(1);
        assertLen();
        assertTick();

        // Test that len sees an immediate tick arrive
        // for Reset of timer NOT in heap.
        tim.Stop();
        drainAsync();
        tim.Reset(1);
        assertLen();
        assertTick();
    }

    // Sleep long enough that a second tick must happen if this is a ticker.
    // Test that Reset does not lose the tick that should have happened.
    Sleep(sched);
    tim.Reset((Δtime.Duration)(10000000000000L));
    drainAsync();
    noTick();

    [GoFunc("testTimerChan.func6")] void notDone(channel<bool> doneΔ1) {
        t.Helper();
        var doneᴛ1 = doneΔ1;
        switch (builtin.trySelect(ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
        case 0 when doneᴛ1.ꟷᐳ(out _): {
            t.Fatalf("early done");
            break;
        }
        default: {
            break;
        }}
    }

    [GoFunc("testTimerChan.func7")] void waitDone(channel<bool> doneΔ2) {
        t.Helper();
        foreach (var _ᴛ4 in range(tries)) {
            Sleep(sched);
            var doneᴛ2 = doneΔ2;
            switch (builtin.trySelect(ᐸꟷ(doneᴛ2, ꓸꓸꓸ))) {
            case 0 when doneᴛ2.ꟷᐳ(out _): {
                return;
            }
            default: {
                break;
            }}
        }
        t.Fatalf("never got done");
    }

    // Reset timer in heap (already reset above, but just in case).
    tim.Reset((Δtime.Duration)(10000000000000L));
    drainAsync();

    // Test stop while timer in heap (because goroutine is blocked on <-C).
    ref var done = ref heap<channel<bool>>(new channel<bool>(0), out var Ꮡdone);
    notDone(done);
    var Cʗ5 = C;
    goǃ([GoFunc("testTimerChan.func8")] () => {
        ᐸꟷ(Cʗ5);
        close(Ꮡdone.ValueSlot);
    });
    Sleep(sched);
    notDone(done);

    // Test reset far away while timer in heap.
    tim.Reset((Δtime.Duration)(20000000000000L));
    Sleep(sched);
    notDone(done);

    // Test imminent reset while in heap.
    tim.Reset(1);
    waitDone(done);

    // If this is a ticker, another tick should have come in already
    // (they are 1ns apart). If a timer, it should have stopped.
    if (isTicker) {
        assertTick();
    } else {
        noTick();
    }

    tim.Stop();
    drainAsync();
    noTick();

    // Again using select and with two goroutines waiting.
    tim.Reset((Δtime.Duration)(10000000000000L));
    drainAsync();
    done = new channel<bool>(2);
    var done1 = new channel<bool>(0);
    var done2 = new channel<bool>(0);
    ref var stop = ref heap<channel<bool>>(new channel<bool>(0), out var Ꮡstop);
    var Cʗ6 = C;
    var done1ʗ1 = done1;
    goǃ([GoFunc("testTimerChan.func9")] () => {
        var Cᴛ5 = Cʗ6;
        var stopᴛ1 = Ꮡstop.ValueSlot;
        switch (select(ᐸꟷ(Cᴛ5, ꓸꓸꓸ), ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
        case 0 when Cᴛ5.ꟷᐳ(out _): {
            Ꮡdone.ValueSlot.ᐸꟷ(true);
            break;
        }
        case 1 when stopᴛ1.ꟷᐳ(out _): {
            break;
        }}
        close(done1ʗ1);
    });
    var Cʗ7 = C;
    var done2ʗ1 = done2;
    goǃ([GoFunc("testTimerChan.func10")] () => {
        var Cᴛ6 = Cʗ7;
        var stopᴛ2 = Ꮡstop.ValueSlot;
        switch (select(ᐸꟷ(Cᴛ6, ꓸꓸꓸ), ᐸꟷ(stopᴛ2, ꓸꓸꓸ))) {
        case 0 when Cᴛ6.ꟷᐳ(out _): {
            Ꮡdone.ValueSlot.ᐸꟷ(true);
            break;
        }
        case 1 when stopᴛ2.ꟷᐳ(out _): {
            break;
        }}
        close(done2ʗ1);
    });
    Sleep(sched);
    notDone(done);
    tim.Reset(sched / 2);
    Sleep(sched);
    waitDone(done);
    tim.Stop();
    close(stop);
    waitDone(done1);
    waitDone(done2);
    if (isTicker) {
        // extra send might have sent done again
        // (handled by buffering done above).
        var doneᴛ3 = done;
        switch (builtin.trySelect(ᐸꟷ(doneᴛ3, ꓸꓸꓸ))) {
        case 0 when doneᴛ3.ꟷᐳ(out _): {
            break;
        }
        default: {
            break;
        }}
        // extra send after that might have filled C.
        var Cᴛ7 = C;
        switch (builtin.trySelect(ᐸꟷ(Cᴛ7, ꓸꓸꓸ))) {
        case 0 when Cᴛ7.ꟷᐳ(out _): {
            break;
        }
        default: {
            break;
        }}
    }
    notDone(done);

    // Test enqueueTimerChan when timer is stopped.
    stop = new channel<bool>(0);
    done = new channel<bool>(2);
    foreach (var _ᴛ5 in range(2)) {
        var Cʗ8 = C;
        goǃ([GoFunc("testTimerChan.func11")] () => {
            var Cᴛ8 = Cʗ8;
            var stopᴛ3 = Ꮡstop.ValueSlot;
            switch (select(ᐸꟷ(Cᴛ8, ꓸꓸꓸ), ᐸꟷ(stopᴛ3, ꓸꓸꓸ))) {
            case 0 when Cᴛ8.ꟷᐳ(out _): {
                throw panic("unexpected data");
                break;
            }
            case 1 when stopᴛ3.ꟷᐳ(out _): {
                break;
            }}
            Ꮡdone.ValueSlot.ᐸꟷ(true);
        });
    }
    Sleep(sched);
    close(stop);
    waitDone(done);
    waitDone(done);

    // Test that Stop and Reset block old values from being received.
    // (Proposal go.dev/issue/37196.)
    if (synctimerchan) {
        tim.Reset(1);
        Sleep(10 * Millisecond);
        {
            var pending = tim.Stop(); if (pending != true) {
                t.Errorf("tim.Stop() = %v, want true", pending);
            }
        }
        noTick();

        tim.Reset(Hour);
        noTick();
        {
            var pending = tim.Reset(1); if (pending != true) {
                t.Errorf("tim.Stop() = %v, want true", pending);
            }
        }
        assertTick();
        Sleep(10 * Millisecond);
        if (isTicker) {
            assertTick();
            Sleep(10 * Millisecond);
        } else {
            noTick();
        }
        {
            var (pending, want) = (tim.Reset(Hour), isTicker); if (pending != want) {
                t.Errorf("tim.Stop() = %v, want %v", pending, want);
            }
        }
        noTick();
    }
}

public static void TestManualTicker(ж<Δtesting.T> t) {
    // Code should not do this, but some old code dating to Go 1.9 does.
    // Make sure this doesn't crash.
    // See go.dev/issue/21874.
    var c = new channel<Δtime.Time>(0);
    var tick = Ꮡ(new Ticker(C: c.AsRecvOnly()));
    tick.Stop();
}

public static void TestAfterTimes(ж<Δtesting.T> t) {
    t.Parallel();
    // Using After(10ms) but waiting for 500ms to read the channel
    // should produce a time from start+10ms, not start+500ms.
    // Make sure it does.
    // To avoid flakes due to very long scheduling delays,
    // require 10 failures in a row before deciding something is wrong.
    foreach (var _ᴛ1 in range(10)) {
        var start = Now();
        var c = After(10 * Millisecond);
        Sleep(500 * Millisecond);
        var dt = (ᐸꟷ(c)).Sub(start);
        if (dt < 400 * Millisecond) {
            return;
        }
        t.Logf("After(10ms) time is +%v, want <400ms", dt);
    }
    t.Errorf("not working");
}

public static void TestTickTimes(ж<Δtesting.T> t) {
    t.Parallel();
    // See comment in TestAfterTimes
    foreach (var _ᴛ1 in range(10)) {
        var start = Now();
        var c = Tick(10 * Millisecond);
        Sleep(500 * Millisecond);
        var dt = (ᐸꟷ(c)).Sub(start);
        if (dt < 400 * Millisecond) {
            return;
        }
        t.Logf("Tick(10ms) time is +%v, want <400ms", dt);
    }
    t.Errorf("not working");
}

} // end time_test_package
