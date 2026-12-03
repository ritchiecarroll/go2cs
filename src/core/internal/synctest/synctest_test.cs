// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using context = context_package;
using fmt = fmt_package;
using synctest = go.@internal.synctest_package;
using testenv = go.@internal.testenv_package;
using iter = iter_package;
using os = os_package;
using reflect = reflect_package;
using Δruntime = runtime_package;
using slices = slices_package;
using strconv = go.strconv_package;
using strings = strings_package;
using sync = go.sync_package;
using atomic = go.sync.atomic_package;
using testing = testing_package;
using time = time_package;
using weak = weak_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using exec = go.os.exec_package;
using go;
using go.@internal;
using go.os;
using go.sync;

partial class synctest_test_package {

public static void TestNow(ж<testing.T> t) {
    ref var start = ref heap<time.Time>(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).In(time.Local), out var Ꮡstart);
    var startʗ1 = start;
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestNow.func1")] () => {
        // Time starts at 2000-1-1 00:00:00.
        {
            var (got, want) = (time.Now(), startʗ1); if (!got.Equal(want)) {
                t.Errorf("at start: time.Now = %v, want %v", got, want);
            }
        }
        var startʗ2 = startʗ1;
        goǃ([GoFunc("TestNow.func1.1")] () => {
            // New goroutines see the same fake clock.
            ref var got = ref heap<time.Time>(out var Ꮡgot);
            got = time.Now();
            ref var want = ref heap<time.Time>(out var Ꮡwant);
            want = startʗ2; if (!got.Equal(want)) {
                t.Errorf("time.Now = %v, want %v", got, want);
            }
        });
        // Time advances after a sleep.
        time.Sleep(1 * time.Second);
        {
            var (got, want) = (time.Now(), startʗ1.Add(1 * time.Second)); if (!got.Equal(want)) {
                t.Errorf("after sleep: time.Now = %v, want %v", got, want);
            }
        }
    });
}

// TestMonotonicClock exercises comparing times from within a bubble
// with ones from outside the bubble.
public static void TestMonotonicClock(ж<testing.T> t) {
    ref var start = ref heap<time.Time>(time.Now(), out var Ꮡstart);
    var startʗ1 = start;
    synctest.Run([GoFunc("TestMonotonicClock.func1")] () => {
        time.Sleep(time.Until(startʗ1.Round(0)));
        {
            var (got, want) = (time.Now().In(time.UTC), startʗ1.In(time.UTC)); if (!got.Equal(want)) {
                t.Fatalf("time.Now() = %v, want %v", got, want);
            }
        }

        var wait = 1 * time.Second;
        time.Sleep(wait);
        {
            var got = time.Since(startʗ1); if (got != wait) {
                t.Fatalf("time.Since(start) = %v, want %v", got, wait);
            }
        }
        {
            var got = time.Now().Sub(startʗ1); if (got != wait) {
                t.Fatalf("time.Now().Sub(start) = %v, want %v", got, wait);
            }
        }
    });
}

public static void TestRunEmpty(ж<testing.T> t) {
    synctest.Run([GoFunc("TestRunEmpty.func1")] () => {
    });
}

public static void TestSimpleWait(ж<testing.T> t) {
    synctest.Run([GoFunc("TestSimpleWait.func1")] () => {
        synctest.Wait();
    });
}

public static void TestGoroutineWait(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestGoroutineWait.func1")] () => {
        goǃ([GoFunc("TestGoroutineWait.func1.1")] () => {
        });
        synctest.Wait();
    });
}

// TestWait starts a collection of goroutines.
// It checks that synctest.Wait waits for all goroutines to exit before returning.
public static void TestWait(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestWait.func1")] () => {
        var done = false;
        var ch = new channel<nint>(0);
        ref var f = ref heap<Action>(out var Ꮡf);
        var chʗ1 = ch;
        Ꮡf.ValueSlot = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestWait.func1.1")] () => {
            nint count = ᐸꟷ(chʗ1);
            if (count == 0) {
                done = true;
            } else {
                goǃ(Ꮡf.ValueSlot);
                chʗ1.ᐸꟷ(count - 1);
            }
        };
        goǃ(Ꮡf.ValueSlot);
        ch.ᐸꟷ(100);
        synctest.Wait();
        if (!done) {
            t.Fatalf("done = false, want true");
        }
    });
}

public static void TestMallocs(ж<testing.T> t) {
    for (nint i = 0; i < 100; i++) {
        synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestMallocs.func1")] () => {
            var done = false;
            var ch = new channel<slice<byte>>(0);
            ref var f = ref heap<Action>(out var Ꮡf);
            var chʗ1 = ch;
            Ꮡf.ValueSlot = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestMallocs.func1.1")] () => {
                var b = ᐸꟷ(chʗ1);
                if (len(b) == 0) {
                    done = true;
                } else {
                    goǃ(Ꮡf.ValueSlot);
                    chʗ1.ᐸꟷ(new slice<byte>(len(b) - 1));
                }
            };
            goǃ(Ꮡf.ValueSlot);
            ch.ᐸꟷ(new slice<byte>(100));
            synctest.Wait();
            if (!done) {
                t.Fatalf("done = false, want true");
            }
        });
    }
}

public static void TestTimerReadBeforeDeadline(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerReadBeforeDeadline.func1")] () => {
        var start = time.Now();
        var tm = time.NewTimer((time.Duration)(5000000000L));
        ᐸꟷ(tm.C);
        var (got, want) = (time.Since(start), (time.Duration)(5000000000L)); if (got != want) {
            t.Errorf("after sleep: time.Since(start) = %v, want %v", got, want);
        }
    });
}

public static void TestTimerReadAfterDeadline(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerReadAfterDeadline.func1")] () => {
        var delay = 1 * time.Second;
        var want = time.Now().Add(delay);
        var tm = time.NewTimer(delay);
        time.Sleep(2 * delay);
        var got = ᐸꟷ(tm.C);
        if (got != want) {
            t.Errorf("<-tm.C = %v, want %v", got, want);
        }
    });
}

public static void TestTimerReset(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerReset.func1")] () => {
        var start = time.Now();
        var tm = time.NewTimer(1 * time.Second);
        {
            var (got, want) = (ᐸꟷ(tm.C), start.Add(1 * time.Second)); if (got != want) {
                t.Errorf("first sleep: <-tm.C = %v, want %v", got, want);
            }
        }

        tm.Reset(2 * time.Second);
        {
            var (got, want) = (ᐸꟷ(tm.C), start.Add((time.Duration)(3000000000L))); if (got != want) {
                t.Errorf("second sleep: <-tm.C = %v, want %v", got, want);
            }
        }

        tm.Reset((time.Duration)(3000000000L));
        time.Sleep(1 * time.Second);
        tm.Reset((time.Duration)(3000000000L));
        {
            var (got, want) = (ᐸꟷ(tm.C), start.Add((time.Duration)(7000000000L))); if (got != want) {
                t.Errorf("third sleep: <-tm.C = %v, want %v", got, want);
            }
        }
    });
}

public static void TestTimeAfter(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimeAfter.func1")] () => {
        nint i = 0;
        time.AfterFunc(1 * time.Second, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTimeAfter.func1.1")] () => {
            // Ensure synctest group membership propagates through the AfterFunc.
            i++; // 1
            goǃ([GoFunc("TestTimeAfter.func1.1.1")] () => {
                time.Sleep(1 * time.Second);
                i++; // 2
            });
        });
        time.Sleep((time.Duration)(3000000000L));
        synctest.Wait();
        nint got = i;
        nint want = 2; if (got != want) {
            t.Errorf("after sleep and wait: i = %v, want %v", got, want);
        }
    });
}

public static void TestTimerAfterBubbleExit(ж<testing.T> t) {
    var run = false;
    synctest.Run([GoFunc("TestTimerAfterBubbleExit.func1")] () => {
        time.AfterFunc(1 * time.Second, [GoFunc("TestTimerAfterBubbleExit.func1.1")] () => {
            run = true;
        });
    });
    if (run) {
        t.Errorf("timer ran before bubble exit");
    }
}

public static void TestTimerFromOutsideBubble(ж<testing.T> t) {
    var tm = time.NewTimer(10 * time.Millisecond);
    var tmʗ1 = tm;
    synctest.Run([GoFunc("TestTimerFromOutsideBubble.func1")] () => {
        ᐸꟷ(tmʗ1.C);
    });
    if (tm.Stop()) {
        t.Errorf("synctest.Run unexpectedly returned before timer fired");
    }
}

// TestTimerNondeterminism verifies that timers firing at the same instant
// don't always fire in exactly the same order.
public static void TestTimerNondeterminism(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerNondeterminism.func1")] () => {
        const nint iterations = 1000;
        bool seen1 = default, seen2 = default;
        foreach (var _ᴛ1 in range(iterations)) {
            var tm1 = time.NewTimer(1);
            var tm2 = time.NewTimer(1);
            var selᴛ1 = tm1.C;
            var selᴛ2 = tm2.C;
            switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
            case 0 when selᴛ1.ꟷᐳ(out _): {
                seen1 = true;
                break;
            }
            case 1 when selᴛ2.ꟷᐳ(out _): {
                seen2 = true;
                break;
            }}
            if (seen1 && seen2) {
                return;
            }
            synctest.Wait();
        }
        t.Errorf("after %v iterations, seen timer1:%v, timer2:%v; want both", (nint)(iterations), seen1, seen2);
    });
}

// TestSleepNondeterminism verifies that goroutines sleeping to the same instant
// don't always schedule in exactly the same order.
public static void TestSleepNondeterminism(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestSleepNondeterminism.func1")] () => {
        const nint iterations = 1000;
        bool seen1 = default, seen2 = default;
        foreach (var _ᴛ1 in range(iterations)) {
            ref var first = ref heap(new atomic.Int32(), out var Ꮡfirst);
            goǃ([GoFunc("TestSleepNondeterminism.func1.1")] () => {
                time.Sleep(1);
                Ꮡfirst.CompareAndSwap(0, 1);
            });
            goǃ([GoFunc("TestSleepNondeterminism.func1.2")] () => {
                time.Sleep(1);
                Ꮡfirst.CompareAndSwap(0, 2);
            });
            time.Sleep(1);
            synctest.Wait();
            var v = Ꮡfirst.Load();
            switch (v) {
            case 1: {
                seen1 = true;
                break;
            }
            case 2: {
                seen2 = true;
                break;
            }
            default: {
                t.Fatalf("first = %v, want 1 or 2", v);
                break;
            }}
            if (seen1 && seen2) {
                return;
            }
            synctest.Wait();
        }
        t.Errorf("after %v iterations, seen goroutine 1:%v, 2:%v; want both", (nint)(iterations), seen1, seen2);
    });
}

// TestTimerRunsImmediately verifies that a 0-duration timer sends on its channel
// without waiting for the bubble to block.
public static void TestTimerRunsImmediately(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerRunsImmediately.func1")] () => {
        var start = time.Now();
        var tm = time.NewTimer(0);
        var selᴛ3 = tm.C;
        switch (builtin.trySelect(ᐸꟷ(selᴛ3, ꓸꓸꓸ))) {
        case 0 when selᴛ3.ꟷᐳ(out var got): {
            if (!got.Equal(start)) {
                t.Errorf("<-tm.C = %v, want %v", got, start);
            }
            break;
        }
        default: {
            t.Errorf("0-duration timer channel is not readable; want it to be");
            break;
        }}
    });
}

// TestTimerRunsLater verifies that reading from a timer's channel receives the
// timer fired, even when that time is in reading from a timer's channel receives the
// time the timer fired, even when that time is in the past.
public static void TestTimerRanInPast(ж<testing.T> t) {
    synctest.Run([GoFunc("TestTimerRanInPast.func1")] () => {
        var delay = 1 * time.Second;
        var want = time.Now().Add(delay);
        var tm = time.NewTimer(delay);
        time.Sleep(2 * delay);
        var selᴛ4 = tm.C;
        switch (builtin.trySelect(ᐸꟷ(selᴛ4, ꓸꓸꓸ))) {
        case 0 when selᴛ4.ꟷᐳ(out var got): {
            if (!got.Equal(want)) {
                t.Errorf("<-tm.C = %v, want %v", got, want);
            }
            break;
        }
        default: {
            t.Errorf("0-duration timer channel is not readable; want it to be");
            break;
        }}
    });
}

// TestAfterFuncRunsImmediately verifies that a 0-duration AfterFunc is scheduled
// without waiting for the bubble to block.
public static void TestAfterFuncRunsImmediately(ж<testing.T> t) {
    synctest.Run([GoFunc("TestAfterFuncRunsImmediately.func1")] () => {
        ref var b = ref heap(new atomic.Bool(), out var Ꮡb);
        time.AfterFunc(0, [GoFunc("TestAfterFuncRunsImmediately.func1.1")] () => {
            Ꮡb.Store(true);
        });
        while (!Ꮡb.Load()) {
            Δruntime.Gosched();
        }
    });
}

// TestTimerResetZeroDoNotHang verifies that using timer.Reset(0) does not
// cause the test to hang indefinitely. See https://go.dev/issue/76052.
public static void TestTimerResetZeroDoNotHang(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTimerResetZeroDoNotHang.func1")] () => {
        var timer = time.NewTimer(0);
        var (ctx, cancel) = context.WithCancel(context.Background());

        var ctxʗ1 = ctx;
        var timerʗ1 = timer;
        goǃ([GoFunc("TestTimerResetZeroDoNotHang.func1.1")] () => {
            for (;;) {
                var selᴛ5 = ctxʗ1.Done();
                var selᴛ6 = timerʗ1.C;
                switch (select(ᐸꟷ(selᴛ5, ꓸꓸꓸ), ᐸꟷ(selᴛ6, ꓸꓸꓸ))) {
                case 0 when selᴛ5.ꟷᐳ(out _): {
                    return;
                }
                case 1 when selᴛ6.ꟷᐳ(out _): {
                    break;
                }}
            }
        });

        synctest.Wait();
        timer.Reset(0);
        synctest.Wait();
        cancel();
        synctest.Wait();
    });
}

internal partial struct TestChannelFromOutsideBubble_type /*dyn*/ {
    internal @string desc;
    internal Action<channel<nint>> outside;
    internal Action<channel<nint>> inside;
}

public static void TestChannelFromOutsideBubble(ж<testing.T> t) {
    var choutside = new channel<EmptyStruct>(0);
        var choutsideʗ1 = choutside;


    foreach (var (_, vᴛ1) in range(new TestChannelFromOutsideBubble_type[]{new(
        desc: "read closed",
        outside: [GoFunc("TestChannelFromOutsideBubble.func1")] (channel<nint> ch) => {
            close(ch);
        },
        inside: [GoFunc("TestChannelFromOutsideBubble.func2")] (channel<nint> ch) => {
            ᐸꟷ(ch);
        }
    ), new(
        desc: "read value",
        outside: [GoFunc("TestChannelFromOutsideBubble.func3")] (channel<nint> ch) => {
            ch.ᐸꟷ(0);
        },
        inside: [GoFunc("TestChannelFromOutsideBubble.func4")] (channel<nint> ch) => {
            ᐸꟷ(ch);
        }
    ), new(
        desc: "write value",
        outside: [GoFunc("TestChannelFromOutsideBubble.func5")] (channel<nint> ch) => {
            ᐸꟷ(ch);
        },
        inside: [GoFunc("TestChannelFromOutsideBubble.func6")] (channel<nint> ch) => {
            ch.ᐸꟷ(0);
        }
    ), new(
        desc: "select outside only",
        outside: [GoFunc("TestChannelFromOutsideBubble.func7")] (channel<nint> ch) => {
            close(ch);
        },
        inside: [GoFunc("TestChannelFromOutsideBubble.func8")] (channel<nint> ch) => {
            var chᴛ1 = ch;
            var choutsideᴛ1 = choutsideʗ1;
            switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ), ᐸꟷ(choutsideᴛ1, ꓸꓸꓸ))) {
            case 0 when chᴛ1.ꟷᐳ(out _): {
                break;
            }
            case 1 when choutsideᴛ1.ꟷᐳ(out _): {
                break;
            }}
        }
    ), new(
        desc: "select mixed",
        outside: [GoFunc("TestChannelFromOutsideBubble.func9")] (channel<nint> ch) => {
            close(ch);
        },
        inside: [GoFunc("TestChannelFromOutsideBubble.func10")] (channel<nint> ch) => {
            var ch2 = new channel<EmptyStruct>(0);
            var chᴛ2 = ch;
            var ch2ᴛ1 = ch2;
            switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ), ᐸꟷ(ch2ᴛ1, ꓸꓸꓸ))) {
            case 0 when chᴛ2.ꟷᐳ(out _): {
                break;
            }
            case 1 when ch2ᴛ1.ꟷᐳ(out _): {
                break;
            }}
        }
    )
    }.slice())) {
        ref var test = ref heap(new TestChannelFromOutsideBubble_type(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.desc, [GoFunc("TestChannelFromOutsideBubble.func11")] (ж<testing.T> tΔ1) => {
            var ch = new channel<nint>(0);
            var chʗ1 = ch;
            var testʗ2 = testʗ1;
            time.AfterFunc(1 * time.Millisecond, [GoFunc("TestChannelFromOutsideBubble.func11.1")] () => {
                testʗ2.outside(chʗ1);
            });
            var chʗ2 = ch;
            var testʗ3 = testʗ1;
            synctest.Run([GoFunc("TestChannelFromOutsideBubble.func11.2")] () => {
                testʗ3.inside(chʗ2);
            });
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string outsideBubbleˢ => ref outsideBubbleˢᵇ;
private static readonly @string outsideBubbleˢᵇ = "outside_bubble"u8;
private static ref readonly @string differentBubbleˢ => ref differentBubbleˢᵇ;
private static readonly @string differentBubbleˢᵇ = "different_bubble"u8;

internal partial struct TestChannelMovedOutOfBubble_type /*dyn*/ {
    internal @string desc;
    internal Action<channel<EmptyStruct>> f;
    internal @string wantFatal;
}

public static void TestChannelMovedOutOfBubble(ж<testing.T> t) {
    foreach (var (_, vᴛ1) in range(new TestChannelMovedOutOfBubble_type[]{new(
        desc: "receive",
        f: [GoFunc("TestChannelMovedOutOfBubble.func1")] (channel<EmptyStruct> ch) => {
            ᐸꟷ(ch);
        },
        wantFatal: "receive on synctest channel from outside bubble"
    ), new(
        desc: "send",
        f: [GoFunc("TestChannelMovedOutOfBubble.func2")] (channel<EmptyStruct> ch) => {
            ch.ᐸꟷ(new EmptyStruct());
        },
        wantFatal: "send on synctest channel from outside bubble"
    ), new(
        desc: "close",
        f: [GoFunc("TestChannelMovedOutOfBubble.func3")] (channel<EmptyStruct> ch) => {
            close(ch);
        },
        wantFatal: "close of synctest channel from outside bubble"
    )
    }.slice())) {
        ref var test = ref heap(new TestChannelMovedOutOfBubble_type(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.desc, [GoFunc("TestChannelMovedOutOfBubble.func4")] (ж<testing.T> tΔ1) => {
            // Bubbled channel accessed from outside any bubble.
            var testʗ2 = testʗ1;
            tΔ1.Run(outsideBubbleˢ, [GoFunc("TestChannelMovedOutOfBubble.func4.1")] (ж<testing.T> tΔ2) => {
                var testʗ3 = testʗ2;
                wantFatal(tΔ2, testʗ2.wantFatal, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestChannelMovedOutOfBubble.func4.1.1")] () => {
                    var donec = new channel<EmptyStruct>(0);
                    var ch = new channel<channel<EmptyStruct>>(0);
                    var chʗ1 = ch;
                    var donecʗ1 = donec;
                    var testʗ4 = testʗ3;
                    goǃ([GoFunc("TestChannelMovedOutOfBubble.func4.1.1.1")] () => { GoFrame ᒐ = default; try {
                        defer(ᴛ1 => close(ᴛ1), donecʗ1, ref ᒐ);
                        var evalᴛ1 = ᐸꟷ(chʗ1);
                        testʗ4.f(evalᴛ1);
                    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
                    var chʗ2 = ch;
                    synctest.Run([GoFunc("TestChannelMovedOutOfBubble.func4.1.1.2")] () => {
                        chʗ2.ᐸꟷ(new channel<EmptyStruct>(0));
                    });
                    ᐸꟷ(donec);
                });
            });
            // Bubbled channel accessed from a different bubble.
            var testʗ5 = testʗ1;
            tΔ1.Run(differentBubbleˢ, [GoFunc("TestChannelMovedOutOfBubble.func4.2")] (ж<testing.T> tΔ3) => {
                var testʗ6 = testʗ5;
                wantFatal(tΔ3, testʗ5.wantFatal, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestChannelMovedOutOfBubble.func4.2.1")] () => {
                    var donec = new channel<EmptyStruct>(0);
                    var ch = new channel<channel<EmptyStruct>>(0);
                    var chʗ3 = ch;
                    var donecʗ2 = donec;
                    var testʗ7 = testʗ6;
                    goǃ([GoFunc("TestChannelMovedOutOfBubble.func4.2.1.1")] () => { GoFrame ᒐ = default; try {
                        defer(ᴛ1 => close(ᴛ1), donecʗ2, ref ᒐ);
                        var c = ᐸꟷ(chʗ3);
                        var cʗ1 = c;
                        var testʗ8 = testʗ7;
                        synctest.Run([GoFunc("TestChannelMovedOutOfBubble.func4.2.1.1.1")] () => {
                            testʗ8.f(cʗ1);
                        });
                    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
                    var chʗ4 = ch;
                    synctest.Run([GoFunc("TestChannelMovedOutOfBubble.func4.2.1.2")] () => {
                        chʗ4.ᐸꟷ(new channel<EmptyStruct>(0));
                    });
                    ᐸꟷ(donec);
                });
            });
        });
    }
}

internal partial struct TestTimerFromInsideBubble_type /*dyn*/ {
    internal @string desc;
    internal Action<ж<time.Timer>> f;
    internal @string wantFatal;
}

public static void TestTimerFromInsideBubble(ж<testing.T> t) {
    foreach (var (_, vᴛ1) in range(new TestTimerFromInsideBubble_type[]{new(
        desc: "read channel",
        f: [GoFunc("TestTimerFromInsideBubble.func1")] (ж<time.Timer> tm) => {
            ᐸꟷ(tm.C);
        },
        wantFatal: "receive on synctest channel from outside bubble"
    ), new(
        desc: "Reset",
        f: [GoFunc("TestTimerFromInsideBubble.func2")] (ж<time.Timer> tm) => {
            tm.Reset(1 * time.Second);
        },
        wantFatal: "reset of synctest timer from outside bubble"
    ), new(
        desc: "Stop",
        f: [GoFunc("TestTimerFromInsideBubble.func3")] (ж<time.Timer> tm) => {
            tm.Stop();
        },
        wantFatal: "stop of synctest timer from outside bubble"
    )
    }.slice())) {
        ref var test = ref heap(new TestTimerFromInsideBubble_type(), out var Ꮡtest);
        test = vᴛ1;

        var testʗ1 = test;
        t.Run(test.desc, [GoFunc("TestTimerFromInsideBubble.func4")] (ж<testing.T> tΔ1) => {
            var testʗ2 = testʗ1;
            wantFatal(tΔ1, testʗ1.wantFatal, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTimerFromInsideBubble.func4.1")] () => {
                var donec = new channel<EmptyStruct>(0);
                var ch = new channel<ж<time.Timer>>(0);
                var chʗ1 = ch;
                var donecʗ1 = donec;
                var testʗ3 = testʗ2;
                goǃ([GoFunc("TestTimerFromInsideBubble.func4.1.1")] () => { GoFrame ᒐ = default; try {
                    defer(ᴛ1 => close(ᴛ1), donecʗ1, ref ᒐ);
                    var evalᴛ1 = ᐸꟷ(chʗ1);
                    testʗ3.f(evalᴛ1);
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
                var chʗ2 = ch;
                synctest.Run([GoFunc("TestTimerFromInsideBubble.func4.1.2")] () => {
                    var tm = time.NewTimer(1 * time.Second);
                    chʗ2.ᐸꟷ(tm);
                });
                ᐸꟷ(donec);
            });
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string deadlockAllGoroutinesInˢ => ref deadlockAllGoroutinesInˢᵇ;
private static readonly @string deadlockAllGoroutinesInˢᵇ = "deadlock: all goroutines in bubble are blocked"u8;

public static void TestDeadlockRoot(ж<testing.T> t) { GoFrame ᒐ = default; try {
    defer(wantPanic, t, deadlockAllGoroutinesInˢ, ref ᒐ, recovers: true);
    synctest.Run([GoFunc("TestDeadlockRoot.func1")] () => {
        select();
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string deadlockMainBubbleˢ => ref deadlockMainBubbleˢᵇ;
private static readonly @string deadlockMainBubbleˢᵇ = "deadlock: main bubble goroutine has exited but blocked goroutines remain"u8;

public static void TestDeadlockChild(ж<testing.T> t) { GoFrame ᒐ = default; try {
    defer(wantPanic, t, deadlockMainBubbleˢ, ref ᒐ, recovers: true);
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestDeadlockChild.func1")] () => {
        goǃ([GoFunc("TestDeadlockChild.func1.1")] () => {
            select();
        });
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void TestDeadlockTicker(ж<testing.T> t) { GoFrame ᒐ = default; try {
    defer(wantPanic, t, deadlockMainBubbleˢ, ref ᒐ, recovers: true);
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestDeadlockTicker.func1")] () => {
        goǃ([GoFunc("TestDeadlockTicker.func1.1")] () => {
            foreach (var _ᴛ1 in time.Tick(1 * time.Second)) {
                t.Errorf("ticker unexpectedly ran");
                return;
            }
        });
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void TestCond(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCond.func1")] () => {
        ref var mu = ref heap(new sync.Mutex(), out var Ꮡmu);
        var cond = sync.NewCond(new sync.MutexжLocker(Ꮡmu));
        var start = time.Now();
        time.Duration waitTime = /* 1 * time.Millisecond */ 1000000;

        var condʗ1 = cond;
        goǃ([GoFunc("TestCond.func1.1")] () => {
            // Signal the cond.
            time.Sleep(waitTime);
            Ꮡmu.Lock();
            condʗ1.Signal();
            Ꮡmu.Unlock();

            // Broadcast to the cond.
            time.Sleep(waitTime);
            Ꮡmu.Lock();
            condʗ1.Broadcast();
            Ꮡmu.Unlock();
        });

        // Wait for cond.Signal.
        Ꮡmu.Lock();
        cond.Wait();
        Ꮡmu.Unlock();
        {
            var (got, want) = (time.Since(start), waitTime); if (got != want) {
                t.Errorf("after cond.Signal: time elapsed = %v, want %v", got, want);
            }
        }

        // Wait for cond.Broadcast in two goroutines.
        var waiterDone = false;
        var condʗ2 = cond;
        goǃ([GoFunc("TestCond.func1.2")] () => {
            Ꮡmu.Lock();
            condʗ2.Wait();
            Ꮡmu.Unlock();
            waiterDone = true;
        });
        Ꮡmu.Lock();
        cond.Wait();
        Ꮡmu.Unlock();
        synctest.Wait();
        if (!waiterDone) {
            t.Errorf("after cond.Broadcast: waiter not done");
        }
        {
            var (got, want) = (time.Since(start), 2 * waitTime); if (got != want) {
                t.Errorf("after cond.Broadcast: time elapsed = %v, want %v", got, want);
            }
        }
    });
}

public static void TestIteratorPush(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestIteratorPush.func1")] () => {
        [GoFunc("TestIteratorPush.func1.1")] void seq(Func<time.Time, bool> yield) {
            while (yield(time.Now())) {
                time.Sleep(1 * time.Second);
            }
        }
        ref var got = ref heap<slice<time.Time>>(out var Ꮡgot);
        var seqʗ1 = seq;
        goǃ([GoFunc("TestIteratorPush.func1.2")] () => {
            // for now := range seq
            var rangeᴛ1 = new golib.RangeFuncState();
            seqʗ1([GoFunc("TestIteratorPush.func1.2-range1")] (time.Time now) => {
                rangeᴛ1.Enter();
                Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, now);
                if (len(Ꮡgot.ValueSlot) >= 3) {
                    return rangeᴛ1.Break();
                }
                return rangeᴛ1.Continue();
            });
            rangeᴛ1.Exit();
        });
        var want = slice<time.Time>([
            time.Now(),
            time.Now().Add(1 * time.Second),
            time.Now().Add(2 * time.Second)
        ]);
        time.Sleep((time.Duration)(5000000000L));
        synctest.Wait();
        if (!slices.Equal<slice<time.Time>, time.Time>(Ꮡgot.ValueSlot, want)) {
            t.Errorf("got: %v; want: %v", Ꮡgot.ValueSlot, want);
        }
    });
}

public static void TestIteratorPull(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestIteratorPull.func1")] () => {
        var seq = [GoFunc("TestIteratorPull.func1.1")] (Func<time.Time, bool> yield) => {
            while (yield(time.Now())) {
                time.Sleep(1 * time.Second);
            }
        };
        ref var got = ref heap<slice<time.Time>>(out var Ꮡgot);
        var seqʗ1 = seq;
        goǃ([GoFunc("TestIteratorPull.func1.2")] () => { GoFrame ᒐ = default; try {
            var (next, stop) = iter.Pull(builtin.NilSafeDelegateConversion<iter.Seq<time.Time>, Action<Func<time.Time, bool>>>(seqʗ1));
            var stopʗ1 = stop;
            defer(stopʗ1, ref ᒐ);
            while (len(Ꮡgot.ValueSlot) < 3) {
                ref var now = ref heap<time.Time>(out var Ꮡnow);
                (now, _) = next();
                Ꮡgot.ValueSlot = append(Ꮡgot.ValueSlot, now);
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        var want = slice<time.Time>([
            time.Now(),
            time.Now().Add(1 * time.Second),
            time.Now().Add(2 * time.Second)
        ]);
        time.Sleep((time.Duration)(5000000000L));
        synctest.Wait();
        if (!slices.Equal<slice<time.Time>, time.Time>(Ꮡgot.ValueSlot, want)) {
            t.Errorf("got: %v; want: %v", Ꮡgot.ValueSlot, want);
        }
    });
}

public static partial void TestReflectFuncOf(ж<testing.T> t) {
    [GoFunc("TestReflectFuncOf.func1")] void mkfunc(@string name, nint i) {
        reflect.FuncOf(slice<reflect.Type>([reflect.StructOf(slice<reflect.StructField>([new(
            Name: name + strconv.Itoa(i),
            Type: reflect.TypeOf((nint)0)
        )
        ]))
        ]), default, false);
    }
    var mkfuncʗ1 = mkfunc;
    goǃ([GoFunc("TestReflectFuncOf.func2")] () => {
        for (nint i = 0; i < 100000; i++) {
            mkfuncʗ1("A", i);
        }
    });
    var mkfuncʗ2 = mkfunc;
    synctest.Run([GoFunc("TestReflectFuncOf.func3")] () => {
        for (nint i = 0; i < 100000; i++) {
            mkfuncʗ2("A", i);
        }
    });
}

public static void TestWaitGroupInBubble(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestWaitGroupInBubble.func1")] () => {
        ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
        Ꮡwg.Add(1);
        time.Duration delay = /* 1 * time.Second */ 1000000000;
        goǃ([GoFunc("TestWaitGroupInBubble.func1.1")] () => {
            time.Sleep(delay);
            Ꮡwg.Done();
        });
        var start = time.Now();
        Ꮡwg.Wait();
        var got = time.Since(start); if (got != delay) {
            t.Fatalf("WaitGroup.Wait() took %v, want %v", got, delay);
        }
    });
}

// https://go.dev/issue/74386
public static void TestWaitGroupRacingAdds(ж<testing.T> t) {
    synctest.Run([GoFunc("TestWaitGroupRacingAdds.func1")] () => {
        ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
        foreach (var _ᴛ1 in range(100)) {
            Ꮡwg.Go([GoFunc("TestWaitGroupRacingAdds.func1.1")] () => {
            });
        }
        Ꮡwg.Wait();
    });
}

public static partial void TestWaitGroupOutOfBubble(ж<testing.T> t) {
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    var donec = new channel<EmptyStruct>(0);
    var donecʗ1 = donec;
    goǃ(synctest.Run, [GoFunc("TestWaitGroupOutOfBubble.func1")] () => {
        // Since wg.Add was called outside the bubble, Wait is not durably blocking
        // and this waits until wg.Done is called below.
        Ꮡwg.Wait();
        close(donecʗ1);
    });
    var donecᴛ1 = donec;
    var selᴛ12 = time.After(1 * time.Millisecond);
    switch (select(ᐸꟷ(donecᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ12, ꓸꓸꓸ))) {
    case 0 when donecᴛ1.ꟷᐳ(out _): {
        t.Fatalf("synctest.Run finished before WaitGroup.Done called");
        break;
    }
    case 1 when selᴛ12.ꟷᐳ(out _): {
        break;
    }}
    Ꮡwg.Done();
    ᐸꟷ(donec);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string fatalErrorSyncWaitGroupˢ => ref fatalErrorSyncWaitGroupˢᵇ;
private static readonly @string fatalErrorSyncWaitGroupˢᵇ = "fatal error: sync: WaitGroup.Add called from inside and outside synctest bubble"u8;

public static void TestWaitGroupMovedIntoBubble(ж<testing.T> t) {
    wantFatal(t, fatalErrorSyncWaitGroupˢ, [GoFunc("TestWaitGroupMovedIntoBubble.func1")] () => {
        ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
        Ꮡwg.Add(1);
        synctest.Run([GoFunc("TestWaitGroupMovedIntoBubble.func1.1")] () => {
            Ꮡwg.Add(1);
        });
    });
}

public static void TestWaitGroupMovedOutOfBubble(ж<testing.T> t) {
    wantFatal(t, fatalErrorSyncWaitGroupˢ, [GoFunc("TestWaitGroupMovedOutOfBubble.func1")] () => {
        ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
        synctest.Run([GoFunc("TestWaitGroupMovedOutOfBubble.func1.1")] () => {
            Ꮡwg.Add(1);
        });
        Ꮡwg.Add(1);
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string fatalErrorSyncWaitGroupˢ2 => ref fatalErrorSyncWaitGroupˢ2ᵇ;
private static readonly @string fatalErrorSyncWaitGroupˢ2ᵇ = "fatal error: sync: WaitGroup.Add called from multiple synctest bubbles"u8;

public static void TestWaitGroupMovedBetweenBubblesWithNonZeroCount(ж<testing.T> t) {
    wantFatal(t, fatalErrorSyncWaitGroupˢ2, [GoFunc("TestWaitGroupMovedBetweenBubblesWithNonZeroCount.func1")] () => {
        ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
        synctest.Run([GoFunc("TestWaitGroupMovedBetweenBubblesWithNonZeroCount.func1.1")] () => {
            Ꮡwg.Add(1);
        });
        synctest.Run([GoFunc("TestWaitGroupMovedBetweenBubblesWithNonZeroCount.func1.2")] () => {
            Ꮡwg.Add(1);
        });
    });
}

public static void TestWaitGroupDisassociateInWait(ж<testing.T> t) {
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    synctest.Run([GoFunc("TestWaitGroupDisassociateInWait.func1")] () => {
        Ꮡwg.Add(1);
        Ꮡwg.Done();
        // Count and waiters are 0, so Wait disassociates the WaitGroup.
        Ꮡwg.Wait();
    });
    synctest.Run([GoFunc("TestWaitGroupDisassociateInWait.func2")] () => {
        // Reusing the WaitGroup is safe, because it is no longer bubbled.
        Ꮡwg.Add(1);
        Ꮡwg.Done();
    });
}

public static void TestWaitGroupDisassociateInAdd(ж<testing.T> t) {
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestWaitGroupDisassociateInAdd.func1")] () => {
        Ꮡwg.Add(1);
        goǃ(Ꮡwg.Wait);
        synctest.Wait(); // wait for Wait to block
        // Count is 0 and waiters != 0, so Done wakes the waiters and
        // disassociates the WaitGroup.
        Ꮡwg.Done();
    });
    synctest.Run([GoFunc("TestWaitGroupDisassociateInAdd.func2")] () => {
        // Reusing the WaitGroup is safe, because it is no longer bubbled.
        Ꮡwg.Add(1);
        Ꮡwg.Done();
    });
}

internal static readonly ж<sync.WaitGroup> ᏑtestWaitGroupLinkerAllocatedWG = new StaticBox<sync.WaitGroup>(default(sync.WaitGroup));
internal static ref sync.WaitGroup testWaitGroupLinkerAllocatedWG => ref ((StaticBox<sync.WaitGroup>)ᏑtestWaitGroupLinkerAllocatedWG).ValueSlot;

public static void TestWaitGroupLinkerAllocated(ж<testing.T> t) {
    synctest.Run([GoFunc("TestWaitGroupLinkerAllocated.func1")] () => {
        // This WaitGroup is probably linker-allocated and has no span,
        // so we won't be able to add a special to it associating it with
        // this bubble.
        //
        // Operations on it may not be durably blocking,
        // but they shouldn't fail.
        ᏑtestWaitGroupLinkerAllocatedWG.Go([GoFunc("TestWaitGroupLinkerAllocated.func1.1")] () => {
        });
        ᏑtestWaitGroupLinkerAllocatedWG.Wait();
    });
}

internal static ж<sync.WaitGroup> testWaitGroupHeapAllocatedWG = @new<sync.WaitGroup>();

public static void TestWaitGroupHeapAllocated(ж<testing.T> t) {
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestWaitGroupHeapAllocated.func1")] () => {
        // This package-scoped WaitGroup var should have been heap-allocated,
        // so we can associate it with a bubble.
        testWaitGroupHeapAllocatedWG.Add(1);
        goǃ(testWaitGroupHeapAllocatedWG.Wait);
        synctest.Wait();
        testWaitGroupHeapAllocatedWG.Done();
    });
}

// Issue #75134: Many racing bubble associations.
public static void TestWaitGroupManyBubbles(ж<testing.T> t) {
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    foreach (var _ᴛ1 in range(100)) {
        Ꮡwg.Go([GoFunc("TestWaitGroupManyBubbles.func1")] () => {
            synctest.Run([GoFunc("TestWaitGroupManyBubbles.func1.1")] () => {
                var cancelc = new channel<EmptyStruct>(0);
                ref var wg2 = ref heap(new sync.WaitGroup(), out var Ꮡwg2);
                foreach (var _ᴛ2 in range(100)) {
                    var cancelcʗ1 = cancelc;
                    Ꮡwg2.Go([GoFunc("TestWaitGroupManyBubbles.func1.1.1")] () => {
                        ᐸꟷ(cancelcʗ1);
                    });
                }
                synctest.Wait();
                close(cancelc);
                Ꮡwg2.Wait();
            });
        });
    }
    Ꮡwg.Wait();
}

public static void TestHappensBefore(ж<testing.T> t) {
    // Use two parallel goroutines accessing different vars to ensure that
    // we correctly account for multiple goroutines in the bubble.
    nint v1 = default;
    nint v2 = default;
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestHappensBefore.func1")] () => {
        v1++; // 1
        v2++; // 1

        // Wait returns after these goroutines exit.
        goǃ([GoFunc("TestHappensBefore.func1.1")] () => {
            v1++; // 2
        });
        goǃ([GoFunc("TestHappensBefore.func1.2")] () => {
            v2++; // 2
        });
        synctest.Wait();

        v1++; // 3
        v2++; // 3

        // Wait returns after these goroutines block.
        var ch1 = new channel<EmptyStruct>(0);
        var ch1ʗ1 = ch1;
        goǃ([GoFunc("TestHappensBefore.func1.3")] () => {
            v1++; // 4
            ᐸꟷ(ch1ʗ1);
        });
        var ch1ʗ2 = ch1;
        goǃ([GoFunc("TestHappensBefore.func1.4")] () => {
            v2++; // 4
            ᐸꟷ(ch1ʗ2);
        });
        synctest.Wait();

        v1++; // 5
        v2++; // 5
        close(ch1);

        // Wait returns after these timers run.
        time.AfterFunc(0, [GoFunc("TestHappensBefore.func1.5")] () => {
            v1++; // 6
        });
        time.AfterFunc(0, [GoFunc("TestHappensBefore.func1.6")] () => {
            v2++; // 6
        });
        synctest.Wait();

        v1++; // 7
        v2++; // 7

        // Wait returns after these timer goroutines block.
        var ch2 = new channel<EmptyStruct>(0);
        var ch2ʗ1 = ch2;
        time.AfterFunc(0, [GoFunc("TestHappensBefore.func1.7")] () => {
            v1++; // 8
            ᐸꟷ(ch2ʗ1);
        });
        var ch2ʗ2 = ch2;
        time.AfterFunc(0, [GoFunc("TestHappensBefore.func1.8")] () => {
            v2++; // 8
            ᐸꟷ(ch2ʗ2);
        });
        synctest.Wait();

        v1++; // 9
        v2++; // 9
        close(ch2);
    });
    // This Run happens after the previous Run returns.
    synctest.Run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestHappensBefore.func2")] () => {
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestHappensBefore.func2.1")] () => {
            goǃ([GoFunc("TestHappensBefore.func2.1.1")] () => {
                v1++; // 10
            });
        });
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestHappensBefore.func2.2")] () => {
            goǃ([GoFunc("TestHappensBefore.func2.2.1")] () => {
                v2++; // 10
            });
        });
    });
    // These tests happen after Run returns.
    {
        nint got = v1;
        nint want = 10; if (got != want) {
            t.Errorf("v1 = %v, want %v", got, want);
        }
    }
    {
        nint got = v2;
        nint want = 10; if (got != want) {
            t.Errorf("v2 = %v, want %v", got, want);
        }
    }
}

// https://go.dev/issue/73817
public static void TestWeak(ж<testing.T> t) {
    synctest.Run([GoFunc("TestWeak.func1")] () => {
        foreach (var _ᴛ1 in range(5)) {
            Δruntime.GC();
            ref var b = ref heap<slice<byte>>(new slice<byte>(1024), out var Ꮡb);
            weak.Make<slice<byte>>(Ꮡb);
        }
    });
}

internal static void wantPanic(ж<testing.T> t, @string want) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    var e = recover(calledByDefer); if (e != nil) {
        @string got = fmt.Sprint(e); if (got != want) {
            t.Errorf("got panic message %q, want %q", got, want);
        }
    } else {
        t.Errorf("got no panic, want one");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string goWantHelperProcessˢ => ref goWantHelperProcessˢᵇ;
private static readonly @string goWantHelperProcessˢᵇ = "GO_WANT_HELPER_PROCESS"u8;

internal static void wantFatal(ж<testing.T> t, @string want, Action f) {
    t.Helper();

    if (os.Getenv(goWantHelperProcessˢ) == "1"u8) {
        f();
        return;
    }

    var cmd = testenv.Command(new testing_TжTB(t), testenv.Executable(new testing_TжTB(t)), "-test.run=^"u8 + t.Name() + "$"u8);
    cmd = testenv.CleanCmdEnv(cmd);
    cmd.Env = append(cmd.Env, (@string)"GO_WANT_HELPER_PROCESS=1");
    var (@out, err) = cmd.CombinedOutput();
    if (err == nil) {
        t.Errorf("expected test function to panic, but test returned successfully");
    }
    if (!strings.Contains((@string)@out, want)) {
        t.Errorf("wanted test output contaiing %q; got %q", want, (@string)@out);
    }
}

} // end synctest_test_package
