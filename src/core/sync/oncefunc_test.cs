// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using bytes = bytes_package;
using Δmath = math_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using Δtesting = testing_package;
// import _ "unsafe" (nothing to initialize)
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using go.runtime;
using go.sync;
using static go.sync_internal_test_package;

partial class sync_test_package {

// We assume that the Once.Do tests have already covered parallelism.
public static void TestOnceFunc(ж<Δtesting.T> t) {
    nint calls = 0;
    var of = [GoFunc("TestOnceFunc.func1")] () => {
        calls++;
    };
    ref var f = ref heap<Action>(Δsync.OnceFunc(of), out var Ꮡf);
    var allocs = Δtesting.AllocsPerRun(10, f);
    if (calls != 1) {
        t.Errorf("want calls==1, got %d", calls);
    }
    if (allocs != 0D) {
        t.Errorf("want 0 allocations per call to f, got %v", allocs);
    }
    var ofʗ1 = of;
    allocs = Δtesting.AllocsPerRun(10, [GoFunc("TestOnceFunc.func2")] () => {
        Ꮡf.ValueSlot = Δsync.OnceFunc(ofʗ1);
    });
    if (allocs > 2D) {
        t.Errorf("want at most 2 allocations per call to OnceFunc, got %v", allocs);
    }
}

public static void TestOnceValue(ж<Δtesting.T> t) {
    nint calls = 0;
    var of = [GoFunc("TestOnceValue.func1")] () => {
        calls++;
        return calls;
    };
    ref var f = ref heap<Func<nint>>(Δsync.OnceValue(of), out var Ꮡf);
    var allocs = Δtesting.AllocsPerRun(10, [GoFunc("TestOnceValue.func2")] () => {
        Ꮡf.ValueSlot();
    });
    nint value = f();
    if (calls != 1) {
        t.Errorf("want calls==1, got %d", calls);
    }
    if (value != 1) {
        t.Errorf("want value==1, got %d", value);
    }
    if (allocs != 0D) {
        t.Errorf("want 0 allocations per call to f, got %v", allocs);
    }
    var ofʗ1 = of;
    allocs = Δtesting.AllocsPerRun(10, [GoFunc("TestOnceValue.func3")] () => {
        Ꮡf.ValueSlot = Δsync.OnceValue(ofʗ1);
    });
    if (allocs > 2D) {
        t.Errorf("want at most 2 allocations per call to OnceValue, got %v", allocs);
    }
}

public static void TestOnceValues(ж<Δtesting.T> t) {
    nint calls = 0;
    var of = [GoFunc("TestOnceValues.func1")] () => {
        calls++;
        return (calls, calls + 1);
    };
    ref var f = ref heap<Func<(nint, nint)>>(Δsync.OnceValues(of), out var Ꮡf);
    var allocs = Δtesting.AllocsPerRun(10, [GoFunc("TestOnceValues.func2")] () => {
        Ꮡf.ValueSlot();
    });
    var (v1, v2) = f();
    if (calls != 1) {
        t.Errorf("want calls==1, got %d", calls);
    }
    if (v1 != 1 || v2 != 2) {
        t.Errorf("want v1==1 and v2==2, got %d and %d", v1, v2);
    }
    if (allocs != 0D) {
        t.Errorf("want 0 allocations per call to f, got %v", allocs);
    }
    var ofʗ1 = of;
    allocs = Δtesting.AllocsPerRun(10, [GoFunc("TestOnceValues.func3")] () => {
        Ꮡf.ValueSlot = Δsync.OnceValues(ofʗ1);
    });
    if (allocs > 2D) {
        t.Errorf("want at most 2 allocations per call to OnceValues, got %v", allocs);
    }
}

internal static void testOncePanicX(ж<Δtesting.T> t, ж<nint> calls, Action f) {
    testOncePanicWith(t, calls, f, [GoFunc("testOncePanicX.func1")] (@string label, any p) => {
        if (!AreEqual(p, (@string)("x"))) {
            t.Fatalf("%s: want panic %v, got %v", label, (@string)"x", p);
        }
    });
}

internal static void testOncePanicWith(ж<Δtesting.T> t, ж<nint> Ꮡcalls, Action f, Action<@string, any> check) {
    ref var calls = ref Ꮡcalls.DerefOrNull();

    // Check that the each call to f panics with the same value, but the
    // underlying function is only called once.
    foreach (var (_, label) in range(slice<@string>(["first time", "second time"]))) {
        ref var p = ref heap<any>(out var Ꮡp);
        var panicked = true;
        func([GoFunc("testOncePanicWith.func1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("testOncePanicWith.func1.1")] () => {
                Ꮡp.ValueSlot = recover();
            }, ref ᒐ);
            f();
            panicked = false;
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        if (!panicked) {
            t.Fatalf("%s: f did not panic", label);
        }
        check(label, p);
    }
    if (calls != 1) {
        t.Errorf("want calls==1, got %d", calls);
    }
}

public static void TestOnceFuncPanic(ж<Δtesting.T> t) {
    ref var calls = ref heap<nint>(0, out var Ꮡcalls);
    var f = Δsync.OnceFunc([GoFunc("TestOnceFuncPanic.func1")] () => {
        Ꮡcalls.Value++;
        throw panic("x");
    });
    testOncePanicX(t, Ꮡcalls, f);
}

public static void TestOnceValuePanic(ж<Δtesting.T> t) {
    ref var calls = ref heap<nint>(0, out var Ꮡcalls);
    var f = Δsync.OnceValue([GoFunc("TestOnceValuePanic.func1")] nint () => {
        Ꮡcalls.Value++;
        throw panic("x");
    });
    var fʗ1 = f;
    testOncePanicX(t, Ꮡcalls, [GoFunc("TestOnceValuePanic.func2")] () => {
        fʗ1();
    });
}

public static void TestOnceValuesPanic(ж<Δtesting.T> t) {
    ref var calls = ref heap<nint>(0, out var Ꮡcalls);
    var f = Δsync.OnceValues([GoFunc("TestOnceValuesPanic.func1")] (nint, nint) () => {
        Ꮡcalls.Value++;
        throw panic("x");
    });
    var fʗ1 = f;
    testOncePanicX(t, Ꮡcalls, [GoFunc("TestOnceValuesPanic.func2")] () => {
        fʗ1();
    });
}

public static void TestOnceFuncPanicNil(ж<Δtesting.T> t) {
    ref var calls = ref heap<nint>(0, out var Ꮡcalls);
    var f = Δsync.OnceFunc([GoFunc("TestOnceFuncPanicNil.func1")] () => {
        Ꮡcalls.Value++;
        throw panic(default);
    });
    testOncePanicWith(t, Ꮡcalls, f, [GoFunc("TestOnceFuncPanicNil.func2")] (@string label, any p) => {
        switch (p.type()) {
        case null:
        case ж<Δruntime.PanicNilError> _: {
            return;
        }}
        t.Fatalf("%s: want nil panic, got %v", label, p);
    });
}

public static partial void TestOnceFuncGoexit(ж<Δtesting.T> t) {
    // If f calls Goexit, the results are unspecified. But check that f doesn't
    // get called twice.
    nint calls = 0;
    var f = Δsync.OnceFunc([GoFunc("TestOnceFuncGoexit.func1")] () => {
        calls++;
        Δruntime.Goexit();
    });
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    for (nint i = 0; i < 2; i++) {
        Ꮡwg.Add(1);
        var fʗ1 = f;
        goǃ([GoFunc("TestOnceFuncGoexit.func2")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            defer([GoFunc("TestOnceFuncGoexit.func2.1")] () => {
                recover();
            }, ref ᒐ);
            fʗ1();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        Ꮡwg.Wait();
    }
    if (calls != 1) {
        t.Errorf("want calls==1, got %d", calls);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string syncTestOnceFuncPanicˢ => ref syncTestOnceFuncPanicˢᵇ;
private static readonly @string syncTestOnceFuncPanicˢᵇ = "sync_test.onceFuncPanic"u8;

public static void TestOnceFuncPanicTraceback(ж<Δtesting.T> t) { GoFrame ᒐ = default; try {
    // Test that on the first invocation of a OnceFunc, the stack trace goes all
    // the way to the origin of the panic.
    var f = Δsync.OnceFunc(onceFuncPanic);

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestOnceFuncPanicTraceback.func1")] () => {
        var p = recover(); if (!AreEqual(p, (@string)("x"))) {
            t.Fatalf("want panic %v, got %v", (@string)"x", p);
        }
        var stack = debug.Stack();
        @string want = syncTestOnceFuncPanicˢ;
        if (!bytes.Contains(stack, slice<byte>(want))) {
            t.Fatalf("want stack containing %v, got:\n%s", want, (@string)stack);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void onceFuncPanic() {
    throw panic("x");
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object wrappedFunctionGarbageˢ = (@string)"wrapped function garbage collected too early"u8;
internal static readonly object wrappedFunctionShouldBeˢ = (@string)"wrapped function should be garbage collected, but still live"u8;

public static void TestOnceXGC(ж<Δtesting.T> t) {




    var fns = new map<@string, Func<slice<byte>, Action>>{
        ["OnceFunc"] = [GoFunc("TestOnceXGC.func1")] (slice<byte> buf) => {
            var bufʗ1 = buf;
            return Δsync.OnceFunc([GoFunc("TestOnceXGC.func1.1")] () => {
                bufʗ1[0] = 1;
            });
        },
        ["OnceValue"] = [GoFunc("TestOnceXGC.func2")] (slice<byte> buf) => {
            var bufʗ2 = buf;
            var f = Δsync.OnceValue([GoFunc("TestOnceXGC.func2.1")] any () => {
                bufʗ2[0] = 1;
                return default;
            });
            var fʗ1 = f;
            return [GoFunc("TestOnceXGC.func2.2")] () => {
                fʗ1();
            };
        },
        ["OnceValues"] = [GoFunc("TestOnceXGC.func3")] (slice<byte> buf) => {
            var bufʗ3 = buf;
            var f = Δsync.OnceValues([GoFunc("TestOnceXGC.func3.1")] (any, any) () => {
                bufʗ3[0] = 1;
                return (default, default);
            });
            var fʗ2 = f;
            return [GoFunc("TestOnceXGC.func3.2")] () => {
                fʗ2();
            };
        },
        ["OnceFunc panic"] = [GoFunc("TestOnceXGC.func4")] (slice<byte> buf) => {
            var bufʗ4 = buf;
            return Δsync.OnceFunc([GoFunc("TestOnceXGC.func4.1")] () => {
                bufʗ4[0] = 1;
                throw panic("test panic");
            });
        },
        ["OnceValue panic"] = [GoFunc("TestOnceXGC.func5")] (slice<byte> buf) => {
            var bufʗ5 = buf;
            var f = Δsync.OnceValue([GoFunc("TestOnceXGC.func5.1")] any () => {
                bufʗ5[0] = 1;
                throw panic("test panic");
            });
            var fʗ3 = f;
            return [GoFunc("TestOnceXGC.func5.2")] () => {
                fʗ3();
            };
        },
        ["OnceValues panic"] = [GoFunc("TestOnceXGC.func6")] (slice<byte> buf) => {
            var bufʗ6 = buf;
            var f = Δsync.OnceValues([GoFunc("TestOnceXGC.func6.1")] (any, any) () => {
                bufʗ6[0] = 1;
                throw panic("test panic");
            });
            var fʗ4 = f;
            return [GoFunc("TestOnceXGC.func6.2")] () => {
                fʗ4();
            };
        }
    };
    foreach (var (n, fn) in fns) {
        var fnʗ1 = fn;
        t.Run(n, [GoFunc("TestOnceXGC.func7")] (ж<Δtesting.T> tΔ1) => {
            var buf = new slice<byte>(1024);
            ref var gc = ref heap(new atomic.Bool(), out var Ꮡgc);
            Δruntime.AddCleanup(Ꮡ(buf, 0), [GoFunc("TestOnceXGC.func7.1")] (ж<atomic.Bool> g) => {
                g.Store(true);
            }, Ꮡgc);
            var f = fnʗ1(buf);
            runCleanups();
            if (Ꮡgc.Load() != false) {
                tΔ1.Fatal(wrappedFunctionGarbageˢ);
            }
            var fʗ5 = f;
            func([GoFunc("TestOnceXGC.func7.2")] () => { GoFrame ᒐ = default; try {
                defer([GoFunc("TestOnceXGC.func7.2.1")] () => {
                    recover();
                }, ref ᒐ);
                fʗ5();
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
            runCleanups();
            if (Ꮡgc.Load() != true) {
                // Even if f is still alive, the function passed to Once(Func|Value|Values)
                // is not kept alive after the first call to f.
                tΔ1.Fatal(wrappedFunctionShouldBeˢ);
            }
            var fʗ6 = f;
            func([GoFunc("TestOnceXGC.func7.3")] () => { GoFrame ᒐ = default; try {
                defer([GoFunc("TestOnceXGC.func7.3.1")] () => {
                    recover();
                }, ref ᒐ);
                fʗ6();
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        });
    }
}

// runCleanups performs garbage collection and waits for all cleanups to run.
internal static void runCleanups() {
    Δruntime.GC();
    runtime_blockUntilEmptyCleanupQueue(Δmath.MaxInt64);
}

//go:linkname runtime_blockUntilEmptyCleanupQueue
/*linkname*/ internal static partial bool runtime_blockUntilEmptyCleanupQueue(int64 _) {
    return Δruntime.sync_test_runtime_blockUntilEmptyCleanupQueue(_);
}

internal static Action onceFunc = Δsync.OnceFunc([GoFunc("init.func10")] () => {
});

internal static readonly ж<Δsync.Once> ᏑonceFuncOnce = new StaticBox<Δsync.Once>(default(Δsync.Once));
internal static ref Δsync.Once onceFuncOnce => ref ((StaticBox<Δsync.Once>)ᏑonceFuncOnce).ValueSlot;

internal static Action onceFuncFunc;

internal static void doOnceFunc() {
    ᏑonceFuncOnce.Do([GoFunc("doOnceFunc.func1")] () => {
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string vOnceˢ => ref vOnceˢᵇ;
private static readonly @string vOnceˢᵇ = "v=Once"u8;
internal static ref readonly @string vGlobalˢ => ref vGlobalˢᵇ;
private static readonly @string vGlobalˢᵇ = "v=Global"u8;
internal static ref readonly @string vLocalˢ => ref vLocalˢᵇ;
private static readonly @string vLocalˢᵇ = "v=Local"u8;
internal static ref readonly @string vMakeˢ => ref vMakeˢᵇ;
private static readonly @string vMakeˢᵇ = "v=Make"u8;

public static void BenchmarkOnceFunc(ж<Δtesting.B> b) {
    b.Run(vOnceˢ, [GoFunc("BenchmarkOnceFunc.func1")] (ж<Δtesting.B> bΔ1) => {
        bΔ1.ReportAllocs();
        for (nint i = 0; i < (~bΔ1).N; i++) {
            // The baseline is direct use of sync.Once.
            doOnceFunc();
        }
    });
    b.Run(vGlobalˢ, [GoFunc("BenchmarkOnceFunc.func2")] (ж<Δtesting.B> bΔ2) => {
        bΔ2.ReportAllocs();
        for (nint i = 0; i < (~bΔ2).N; i++) {
            // As of 3/2023, the compiler doesn't recognize that onceFunc is
            // never mutated and is a closure that could be inlined.
            // Too bad, because this is how OnceFunc will usually be used.
            onceFunc();
        }
    });
    b.Run(vLocalˢ, [GoFunc("BenchmarkOnceFunc.func3")] (ж<Δtesting.B> bΔ3) => {
        bΔ3.ReportAllocs();
        // As of 3/2023, the compiler *does* recognize this local binding as an
        // inlinable closure. This is the best case for OnceFunc, but probably
        // not typical usage.
        var f = Δsync.OnceFunc([GoFunc("BenchmarkOnceFunc.func3.1")] () => {
        });
        for (nint i = 0; i < (~bΔ3).N; i++) {
            f();
        }
    });
    b.Run(vMakeˢ, [GoFunc("BenchmarkOnceFunc.func4")] (ж<Δtesting.B> bΔ4) => {
        bΔ4.ReportAllocs();
        for (nint i = 0; i < (~bΔ4).N; i++) {
            onceFuncFunc = Δsync.OnceFunc([GoFunc("BenchmarkOnceFunc.func4.1")] () => {
            });
        }
    });
}

internal static Func<nint> onceValue = Δsync.OnceValue([GoFunc("init.func11")] nint () => 42);

internal static readonly ж<Δsync.Once> ᏑonceValueOnce = new StaticBox<Δsync.Once>(default(Δsync.Once));
internal static ref Δsync.Once onceValueOnce => ref ((StaticBox<Δsync.Once>)ᏑonceValueOnce).ValueSlot;
internal static nint onceValueValue;

internal static Func<nint> onceValueFunc;

internal static nint doOnceValue() {
    ᏑonceValueOnce.Do([GoFunc("doOnceValue.func1")] () => {
        onceValueValue = 42;
    });
    return onceValueValue;
}

public static void BenchmarkOnceValue(ж<Δtesting.B> b) {
    // See BenchmarkOnceFunc
    b.Run(vOnceˢ, [GoFunc("BenchmarkOnceValue.func1")] (ж<Δtesting.B> bΔ1) => {
        bΔ1.ReportAllocs();
        for (nint i = 0; i < (~bΔ1).N; i++) {
            nint want = 42;
            nint got = doOnceValue(); if (want != got) {
                bΔ1.Fatalf("want %d, got %d", want, got);
            }
        }
    });
    b.Run(vGlobalˢ, [GoFunc("BenchmarkOnceValue.func2")] (ж<Δtesting.B> bΔ2) => {
        bΔ2.ReportAllocs();
        for (nint i = 0; i < (~bΔ2).N; i++) {
            nint want = 42;
            nint got = onceValue(); if (want != got) {
                bΔ2.Fatalf("want %d, got %d", want, got);
            }
        }
    });
    b.Run(vLocalˢ, [GoFunc("BenchmarkOnceValue.func3")] (ж<Δtesting.B> bΔ3) => {
        bΔ3.ReportAllocs();
        var onceValueΔ1 = Δsync.OnceValue([GoFunc("BenchmarkOnceValue.func3.1")] nint () => 42);
        for (nint i = 0; i < (~bΔ3).N; i++) {
            nint want = 42;
            nint got = onceValueΔ1(); if (want != got) {
                bΔ3.Fatalf("want %d, got %d", want, got);
            }
        }
    });
    b.Run(vMakeˢ, [GoFunc("BenchmarkOnceValue.func4")] (ж<Δtesting.B> bΔ4) => {
        bΔ4.ReportAllocs();
        for (nint i = 0; i < (~bΔ4).N; i++) {
            onceValueFunc = Δsync.OnceValue([GoFunc("BenchmarkOnceValue.func4.1")] nint () => 42);
        }
    });
}

internal static UntypedInt onceValuesWant1 => 42;
internal const bool onceValuesWant2 = true;

internal static Func<(nint, bool)> onceValues = Δsync.OnceValues([GoFunc("init.func12")] (nint, bool) () => (onceValuesWant1, onceValuesWant2));

internal static readonly ж<Δsync.Once> ᏑonceValuesOnce = new StaticBox<Δsync.Once>(default(Δsync.Once));
internal static ref Δsync.Once onceValuesOnce => ref ((StaticBox<Δsync.Once>)ᏑonceValuesOnce).ValueSlot;
internal static nint onceValuesValue1;
internal static bool onceValuesValue2;

internal static Func<(nint, bool)> onceValuesFunc;

internal static (nint, bool) doOnceValues() {
    ᏑonceValuesOnce.Do([GoFunc("doOnceValues.func1")] () => {
        onceValuesValue1 = onceValuesWant1;
        onceValuesValue2 = onceValuesWant2;
    });
    return (onceValuesValue1, onceValuesValue2);
}

public static void BenchmarkOnceValues(ж<Δtesting.B> b) {
    // See BenchmarkOnceFunc
    b.Run(vOnceˢ, [GoFunc("BenchmarkOnceValues.func1")] (ж<Δtesting.B> bΔ1) => {
        bΔ1.ReportAllocs();
        for (nint i = 0; i < (~bΔ1).N; i++) {
            var (got1, got2) = doOnceValues(); if (got1 != onceValuesWant1) {
                bΔ1.Fatalf("value 1: got %d, want %d", got1, (nint)(onceValuesWant1));
            } else if (got2 != onceValuesWant2) {
                bΔ1.Fatalf("value 2: got %v, want %v", got2, onceValuesWant2);
            }
        }
    });
    b.Run(vGlobalˢ, [GoFunc("BenchmarkOnceValues.func2")] (ж<Δtesting.B> bΔ2) => {
        bΔ2.ReportAllocs();
        for (nint i = 0; i < (~bΔ2).N; i++) {
            var (got1, got2) = onceValues(); if (got1 != onceValuesWant1) {
                bΔ2.Fatalf("value 1: got %d, want %d", got1, (nint)(onceValuesWant1));
            } else if (got2 != onceValuesWant2) {
                bΔ2.Fatalf("value 2: got %v, want %v", got2, onceValuesWant2);
            }
        }
    });
    b.Run(vLocalˢ, [GoFunc("BenchmarkOnceValues.func3")] (ж<Δtesting.B> bΔ3) => {
        bΔ3.ReportAllocs();
        var onceValuesΔ1 = Δsync.OnceValues([GoFunc("BenchmarkOnceValues.func3.1")] (nint, bool) () => (onceValuesWant1, onceValuesWant2));
        for (nint i = 0; i < (~bΔ3).N; i++) {
            var (got1, got2) = onceValuesΔ1(); if (got1 != onceValuesWant1) {
                bΔ3.Fatalf("value 1: got %d, want %d", got1, (nint)(onceValuesWant1));
            } else if (got2 != onceValuesWant2) {
                bΔ3.Fatalf("value 2: got %v, want %v", got2, onceValuesWant2);
            }
        }
    });
    b.Run(vMakeˢ, [GoFunc("BenchmarkOnceValues.func4")] (ж<Δtesting.B> bΔ4) => {
        bΔ4.ReportAllocs();
        for (nint i = 0; i < (~bΔ4).N; i++) {
            onceValuesFunc = Δsync.OnceValues([GoFunc("BenchmarkOnceValues.func4.1")] (nint, bool) () => (onceValuesWant1, onceValuesWant2));
        }
    });
}

} // end sync_test_package
