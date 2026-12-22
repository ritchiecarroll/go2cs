// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using flag = flag_package;
using asan = @internal.asan_package;
using cpu = @internal.cpu_package;
using msan = @internal.msan_package;
using race = @internal.race_package;
using atomic = @internal.runtime.atomic_package;
using testenv = @internal.testenv_package;
using Δio = io_package;
using bits = global::go.math.bits_package;
using static runtime_package;
using Δdebug = global::go.runtime.debug_package;
using slices = slices_package;
using strings = strings_package;
using Δsync = sync_package;
using testing = testing_package;
using time = time_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using FieldOffsetAttribute = global::System.Runtime.InteropServices.FieldOffsetAttribute;
using LayoutKind = global::System.Runtime.InteropServices.LayoutKind;
using StructLayoutAttribute = global::System.Runtime.InteropServices.StructLayoutAttribute;
using global::go.math;
using global::go.runtime;
using static global::go.runtime_internal_test_package;
using Δruntime = runtime_package;

partial class runtime_test_package {

// flagQuick is set by the -quick option to skip some relatively slow tests.
// This is used by the cmd/dist test runtime:cpu124.
// The cmd/dist test passes both -test.short and -quick;
// there are tests that only check testing.Short, and those tests will
// not be skipped if only -quick is used.
internal static ж<bool> flagQuick = flag.Bool("quick", false, "skip slow tests, for cmd/dist test runtime:cpu124");

[GoInit] internal static void initΔ5() {
    // We're testing the runtime, so make tracebacks show things
    // in the runtime. This only raises the level, so it won't
    // override GOTRACEBACK=crash from the user.
    runtime_internal_test_package.SetTracebackEnv("system");
}

internal static error errf;

internal static error errfn() {
    return errf;
}

internal static error errfn1() {
    return Δio.EOF;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object badComparisonˢ = (@string)"bad comparison"u8;

public static void BenchmarkIfaceCmp100(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        for (nint j = 0; j < 100; j++) {
            if (AreEqual(errfn(), Δio.EOF)) {
                Ꮡb.Fatal(badComparisonˢ);
            }
        }
    }
}

public static void BenchmarkIfaceCmpNil100(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        for (nint j = 0; j < 100; j++) {
            if (errfn1() == nil) {
                Ꮡb.Fatal(badComparisonˢ);
            }
        }
    }
}

internal static any efaceCmp1;
internal static any efaceCmp2;

public static void BenchmarkEfaceCmpDiff(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var x = ref heap<nint>(5, out var Ꮡx);
    efaceCmp1 = Ꮡx;
    ref var y = ref heap<nint>(6, out var Ꮡy);
    efaceCmp2 = Ꮡy;
    for (nint i = 0; i < b.N; i++) {
        for (nint j = 0; j < 100; j++) {
            if (AreEqual(efaceCmp1, efaceCmp2)) {
                Ꮡb.Fatal(badComparisonˢ);
            }
        }
    }
}

public static void BenchmarkEfaceCmpDiffIndirect(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    efaceCmp1 = array<nint>([1, 2]);
    efaceCmp2 = array<nint>([1, 2]);
    for (nint i = 0; i < b.N; i++) {
        for (nint j = 0; j < 100; j++) {
            if (!AreEqual(efaceCmp1, efaceCmp2)) {
                Ꮡb.Fatal(badComparisonˢ);
            }
        }
    }
}

public static void BenchmarkDefer(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        defer1();
    }
}

internal static void defer1() { GoFrame ᒐ = default; try {
    defer([GoFunc("defer1.func1")] (nint x, nint y, nint z) => {
        if (recover() != nil || x != 1 || y != 2 || z != 3) {
            throw panic("bad recover");
        }
    }, (nint)1, (nint)2, (nint)3, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void BenchmarkDefer10(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N / 10; i++) {
        defer2();
    }
}

internal static void defer2() { GoFrame ᒐ = default; try {
    for (nint i = 0; i < 10; i++) {
        defer([GoFunc("defer2.func1")] (nint x, nint y, nint z) => {
            if (recover() != nil || x != 1 || y != 2 || z != 3) {
                throw panic("bad recover");
            }
        }, (nint)1, (nint)2, (nint)3, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void BenchmarkDeferMany(ж<testing.B> Ꮡb) { GoFrame ᒐ = default; try {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        defer([GoFunc("BenchmarkDeferMany.func1")] (nint x, nint y, nint z) => {
            if (recover() != nil || x != 1 || y != 2 || z != 3) {
                throw panic("bad recover");
            }
        }, (nint)1, (nint)2, (nint)3, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void BenchmarkPanicRecover(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        defer3();
    }
}

internal static void defer3() { GoFrame ᒐ = default; try {
    defer([GoFunc("defer3.func1")] (nint x, nint y, nint z) => {
        if (recover() == nil) {
            throw panic("failed recover");
        }
    }, (nint)1, (nint)2, (nint)3, ref ᒐ);
    throw panic("hi");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// golang.org/issue/7063
public static void TestStopCPUProfilingWithProfilerOff(ж<testing.T> t) {
    SetCPUProfileRate(0);
}

// Addresses to test for faulting behavior.
// This is less a test of SetPanicOnFault and more a check that
// the operating system and the runtime can process these faults
// correctly. That is, we're indirectly testing that without SetPanicOnFault
// these would manage to turn into ordinary crashes.
// Note that these are truncated on 32-bit systems, so the bottom 32 bits
// of the larger addresses must themselves be invalid addresses.
// We might get unlucky and the OS might have mapped one of these
// addresses, but probably not: they're all in the first page, very high
// addresses that normally an OS would reserve for itself, or malformed
// addresses. Even so, we might have to remove one or two on different
// systems. We will see.
internal static slice<uint64> faultAddrs = [
    // low addresses
    0,
    1,
    0xfff,
    // high (kernel) addresses
    // or else malformed.
    0xffffffffffffffffUL,
    0xfffffffffffff001UL,
    0xffffffffffff0001UL,
    0xfffffffffff00001UL,
    0xffffffffff000001UL,
    0xfffffffff0000001UL,
    0xffffffff00000001UL,
    0xfffffff000000001UL,
    0xffffff0000000001UL,
    0xfffff00000000001UL,
    0xffff000000000001UL,
    0xfff0000000000001UL,
    0xff00000000000001UL,
    0xf000000000000001UL,
    0x8000000000000001UL
];

public static void TestSetPanicOnFault(ж<testing.T> t) { GoFrame ᒐ = default; try {
    var old = Δdebug.SetPanicOnFault(true);
    defer(Δdebug.SetPanicOnFault, old, ref ᒐ);

    ref var nfault = ref heap<nint>(0, out var Ꮡnfault);
    foreach (var (_, addr) in range(faultAddrs)) {
        testSetPanicOnFault(t, (uintptr)addr, Ꮡnfault);
    }
    if (nfault == 0) {
        t.Fatalf("none of the addresses faulted");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// testSetPanicOnFault tests one potentially faulting address.
// It deliberately constructs and uses an invalid pointer,
// so mark it as nocheckptr.
//
//go:nocheckptr
internal static void testSetPanicOnFault(ж<testing.T> t, uintptr addr, ж<nint> nfault) { GoFrame ᒐ = default; try {
    if (GOOS == "js"u8 || GOOS == "wasip1"u8) {
        t.Skip(GOOS + " does not support catching faults");
    }

    defer([GoFunc("testSetPanicOnFault.func1")] () => {
        var err = recover(); if (err != nil) {
            nfault.Value++;
        }
    }, ref ᒐ);

    // The read should fault, except that sometimes we hit
    // addresses that have had C or kernel pages mapped there
    // readable by user code. So just log the content.
    // If no addresses fault, we'll fail the test.
    var v = ~@unsafe.Pointer.To<byte>((@unsafe.Pointer)addr);
    t.Logf("addr %#x: %#x\n", addr, v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool eqstring_generic(@string s1, @string s2) {
    if (len(s1) != len(s2)) {
        return false;
    }
    // optimization in assembly versions:
    // if s1.str == s2.str { return true }
    for (nint i = 0; i < len(s1); i++) {
        if (s1[i] != s2[i]) {
            return false;
        }
    }
    return true;
}

public static void TestEqString(ж<testing.T> t) {
    // This isn't really an exhaustive test of == on strings, it's
    // just a convenient way of documenting (via eqstring_generic)
    // what == does.
    var s = slice<@string>([
        "",
        "a",
        "c",
        "aaa",
        "ccc",
        "cccc"u8[..3], // same contents, different string
        "1234567890"
    ]);
    foreach (var (_, s1) in range(s)) {
        foreach (var (_, s2) in range(s)) {
            var x = s1 == s2;
            var y = eqstring_generic(s1, s2);
            if (x != y) {
                t.Errorf(@"(""%s"" == ""%s"") = %t, want %t", s1, s2, x, y);
            }
        }
    }
}

// make sure we add padding for structs with trailing zero-sized fields
internal partial struct TestTrailingZero_T1 /*dyn*/ {
    internal int32 n;
    internal array<byte> z = new(0);
}

[StructLayout(LayoutKind.Explicit, Size = 16)] internal partial struct TestTrailingZero_T2 /*dyn*/ {
    [FieldOffset(0)] internal int64 n;
    [FieldOffset(8)] internal readonly EmptyStruct z;
}

internal partial struct TestTrailingZero_T3 /*dyn*/ {
    internal byte n;
    internal array<EmptyStruct> z = new(4);
}

// make sure padding can double for both zerosize and alignment
[StructLayout(LayoutKind.Explicit, Size = 8)] internal partial struct TestTrailingZero_T4 /*dyn*/ {
    [FieldOffset(0)] internal int32 a;
    [FieldOffset(4)] internal int16 b;
    [FieldOffset(6)] internal int8 c;
    [FieldOffset(7)] internal readonly EmptyStruct z;
}

// make sure we don't pad a zero-sized thing
internal partial struct TestTrailingZero_T5 /*dyn*/ {
}

public static void TestTrailingZero(ж<testing.T> t) {
    if (/* unsafe.Sizeof(T1{}) */ (uintptr)8 != 8) {
        t.Errorf("sizeof(%#v)==%d, want 8", new TestTrailingZero_T1(), /* unsafe.Sizeof(T1{}) */ (uintptr)8);
    }
    if (/* unsafe.Sizeof(T2{}) */ (uintptr)16 != 8 + /* unsafe.Sizeof(uintptr(0)) */ (uintptr)8) {
        t.Errorf("sizeof(%#v)==%d, want %d", new TestTrailingZero_T2(), /* unsafe.Sizeof(T2{}) */ (uintptr)16, 8 + /* unsafe.Sizeof(uintptr(0)) */ (uintptr)8);
    }
    if (/* unsafe.Sizeof(T3{}) */ (uintptr)2 != 2) {
        t.Errorf("sizeof(%#v)==%d, want 2", new TestTrailingZero_T3(), /* unsafe.Sizeof(T3{}) */ (uintptr)2);
    }
    if (/* unsafe.Sizeof(T4{}) */ (uintptr)8 != 8) {
        t.Errorf("sizeof(%#v)==%d, want 8", new TestTrailingZero_T4(), /* unsafe.Sizeof(T4{}) */ (uintptr)8);
    }
    if (/* unsafe.Sizeof(T5{}) */ (uintptr)0 != 0) {
        t.Errorf("sizeof(%#v)==%d, want 0", new TestTrailingZero_T5(), /* unsafe.Sizeof(T5{}) */ (uintptr)0);
    }
}

public static void TestAppendGrowthHeap(ж<testing.T> t) {
    ref var x = ref heap<slice<int64>>(out var Ꮡx);
    [GoFunc("TestAppendGrowthHeap.func1")] void check(nint wantΔ1) {
        if (cap(Ꮡx.ValueSlot) != wantΔ1) {
            t.Errorf("len=%d, cap=%d, want cap=%d", len(Ꮡx.ValueSlot), cap(Ꮡx.ValueSlot), wantΔ1);
        }
    }

    check(0);
    nint want = 1;
    for (nint i = 1; i <= 100; i++) {
        x = append(x, (int64)1);
        check(want);
        if ((i & (i - 1)) == 0) {
            want = 2 * i;
        }
    }
    runtime_internal_test_package.Escape(Ꮡ(x, 0)); // suppress stack-allocated backing store
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object instrumentationBreaksˢ = (@string)"instrumentation breaks this optimization"u8;

public static void TestAppendGrowthStack(ж<testing.T> t) {
    var xᴷ = new stackAppend<int64>();

    if (race.Enabled || asan.Enabled || msan.Enabled) {
        t.Skip(instrumentationBreaksˢ);
    }
    ref var x = ref heap<slice<int64>>(out var Ꮡx);
    [GoFunc("TestAppendGrowthStack.func1")] void check(nint wantΔ1) {
        if (cap(Ꮡx.ValueSlot) != wantΔ1) {
            t.Errorf("len=%d, cap=%d, want cap=%d", len(Ꮡx.ValueSlot), cap(Ꮡx.ValueSlot), wantΔ1);
        }
    }

    check(0);
    nint want = 32 / 8; // 32 is the default for cmd/compile/internal/base.DebugFlags.VariableMakeThreshold
    if (testenv.OptimizationOff()) {
        want = 1;
    }
    for (nint i = 1; i <= 100; i++) {
        x = append(xᴷ, x, (int64)1);
        check(want);
        if ((i & (i - 1)) == 0) {
            want = max(want, 2 * i);
        }
    }
}

public static readonly ж<slice<int64>> ᏑOne = new StaticBox<slice<int64>>([1]);
public static ref slice<int64> One => ref ((StaticBox<slice<int64>>)ᏑOne).ValueSlot;

public static void TestAppendSliceGrowth(ж<testing.T> t) {
    ref var x = ref heap<slice<int64>>(out var Ꮡx);
    [GoFunc("TestAppendSliceGrowth.func1")] void check(nint wantΔ1) {
        if (cap(Ꮡx.ValueSlot) != wantΔ1) {
            t.Errorf("len=%d, cap=%d, want cap=%d", len(Ꮡx.ValueSlot), cap(Ꮡx.ValueSlot), wantΔ1);
        }
    }

    check(0);
    nint want = 1;
    for (nint i = 1; i <= 100; i++) {
        x = appendꓸꓸꓸ(x, One);
        check(want);
        if ((i & (i - 1)) == 0) {
            want = 2 * i;
        }
    }
}

public static void TestGoroutineProfileTrivial(ж<testing.T> t) {
    // Calling GoroutineProfile twice in a row should find the same number of goroutines,
    // but it's possible there are goroutines just about to exit, so we might end up
    // with fewer in the second call. Try a few times; it should converge once those
    // zombies are gone.
    for (nint i = 0; ; i++) {
        var (n1, ok) = GoroutineProfile(default); // should fail, there's at least 1 goroutine
        if (n1 < 1 || ok) {
            t.Fatalf("GoroutineProfile(nil) = %d, %v, want >0, false", n1, ok);
        }
        (var n2, ok) = GoroutineProfile(new slice<Δruntime.StackRecord>(n1, () => new()));
        if (n2 == n1 && ok) {
            break;
        }
        t.Logf("GoroutineProfile(%d) = %d, %v, want %d, true", n1, n2, ok, n1);
        if (i >= 10) {
            t.Fatalf("GoroutineProfile not converging");
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object goroutineProfileFailedˢ = (@string)"goroutine profile failed"u8;
internal static ref readonly @string idleˢ => ref idleˢᵇ;
private static readonly @string idleˢᵇ = "idle"u8;
internal static ref readonly @string loadedˢ => ref loadedˢᵇ;
private static readonly @string loadedˢᵇ = "loaded"u8;
internal static ref readonly @string smallNilˢ => ref smallNilˢᵇ;
private static readonly @string smallNilˢᵇ = "small-nil"u8;
internal static ref readonly @string smallˢ => ref smallˢᵇ;
private static readonly @string smallˢᵇ = "small"u8;
internal static ref readonly @string largeNilˢ => ref largeNilˢᵇ;
private static readonly @string largeNilˢᵇ = "large-nil"u8;
internal static ref readonly @string largeˢ => ref largeˢᵇ;
private static readonly @string largeˢᵇ = "large"u8;
internal static ref readonly @string sparseNilˢ => ref sparseNilˢᵇ;
private static readonly @string sparseNilˢᵇ = "sparse-nil"u8;
internal static ref readonly @string sparseˢ => ref sparseˢᵇ;
private static readonly @string sparseˢᵇ = "sparse"u8;

public static partial void BenchmarkGoroutineProfile(ж<testing.B> b) {
    [GoFunc("BenchmarkGoroutineProfile.func1")] Action<ж<testing.B>> run(Func<bool> fn) {
        var runOne = [GoFunc("BenchmarkGoroutineProfile.func1.1")] (ж<testing.B> bΔ1) => {
            var latenciesᴷ = new stackAppend<time.Duration>();
            var latencies = new slice<time.Duration>(0, (~bΔ1).N);

            bΔ1.ResetTimer();
            for (nint i = 0; i < (~bΔ1).N; i++) {
                var start = time.Now();
                var ok = fn();
                if (!ok) {
                    bΔ1.Fatal(goroutineProfileFailedˢ);
                }
                latencies = append(latenciesᴷ, latencies, time.Since(start));
            }
            bΔ1.StopTimer();

            // Sort latencies then report percentiles.
            slices.Sort<slice<time.Duration>, time.Duration>(latencies);
            bΔ1.ReportMetric((float64)latencies[len(latencies) * 50 / 100], p50Nsˢ);
            bΔ1.ReportMetric((float64)latencies[len(latencies) * 90 / 100], p90Nsˢ);
            bΔ1.ReportMetric((float64)latencies[len(latencies) * 99 / 100], p99Nsˢ);
        };
        var runOneʗ1 = runOne;
        return [GoFunc("BenchmarkGoroutineProfile.func1.2")] (ж<testing.B> bΔ2) => {
            bΔ2.Run(idleˢ, runOneʗ1);

            var runOneʗ2 = runOneʗ1;
            bΔ2.Run(loadedˢ, [GoFunc("BenchmarkGoroutineProfile.func1.2.1")] (ж<testing.B> bΔ3) => {
                var stop = applyGCLoad(bΔ3);
                runOneʗ2(bΔ3);
                // Make sure to stop the timer before we wait! The load created above
                // is very heavy-weight and not easy to stop, so we could end up
                // confusing the benchmarking framework for small b.N.
                bΔ3.StopTimer();
                stop();
            });
        };
    }

    // Measure the cost of counting goroutines
    b.Run(smallNilˢ, run([GoFunc("BenchmarkGoroutineProfile.func2")] () => {
        GoroutineProfile(default);
        return true;
    }));

    // Measure the cost with a small set of goroutines
    nint n = NumGoroutine();
    ref var p = ref heap<slice<Δruntime.StackRecord>>(new slice<Δruntime.StackRecord>(2 * n + 2 * GOMAXPROCS(0), () => new()), out var Ꮡp);
    b.Run(smallˢ, run([GoFunc("BenchmarkGoroutineProfile.func3")] () => {
        var (_, ok) = GoroutineProfile(Ꮡp.ValueSlot);
        return ok;
    }));

    // Measure the cost with a large set of goroutines
    var ch = new channel<nint>(0);
    ref var ready = ref heap(new Δsync.WaitGroup(), out var Ꮡready);
    ref var done = ref heap(new Δsync.WaitGroup(), out var Ꮡdone);
    for (nint i = 0; i < 5000; i++) {
        Ꮡready.Add(1);
        Ꮡdone.Add(1);
        var chʗ1 = ch;
        goǃ([GoFunc("BenchmarkGoroutineProfile.func4")] () => {
            Ꮡready.Done();
            ᐸꟷ(chʗ1);
            Ꮡdone.Done();
        });
    }
    Ꮡready.Wait();

    // Count goroutines with a large allgs list
    b.Run(largeNilˢ, run([GoFunc("BenchmarkGoroutineProfile.func5")] () => {
        GoroutineProfile(default);
        return true;
    }));

    n = NumGoroutine();
    p = new slice<Δruntime.StackRecord>(2 * n + 2 * GOMAXPROCS(0), () => new());
    b.Run(largeˢ, run([GoFunc("BenchmarkGoroutineProfile.func6")] () => {
        var (_, ok) = GoroutineProfile(Ꮡp.ValueSlot);
        return ok;
    }));

    close(ch);
    Ꮡdone.Wait();

    // Count goroutines with a large (but unused) allgs list
    b.Run(sparseNilˢ, run([GoFunc("BenchmarkGoroutineProfile.func7")] () => {
        GoroutineProfile(default);
        return true;
    }));

    // Measure the cost of a large (but unused) allgs list
    n = NumGoroutine();
    p = new slice<Δruntime.StackRecord>(2 * n + 2 * GOMAXPROCS(0), () => new());
    b.Run(sparseˢ, run([GoFunc("BenchmarkGoroutineProfile.func8")] () => {
        var (_, ok) = GoroutineProfile(Ꮡp.ValueSlot);
        return ok;
    }));
}

public static partial void TestVersion(ж<testing.T> t) {
    // Test that version does not contain \r or \n.
    @string vers = Version();
    if (strings.Contains(vers, "\r") || strings.Contains(vers, "\n")) {
        t.Fatalf("cr/nl in version: %q", vers);
    }
}

public static void BenchmarkProcYield(ж<testing.B> b) {
    [GoFunc("BenchmarkProcYield.func1")] Action<ж<testing.B>> benchN(uint32 n) => [GoFunc("BenchmarkProcYield.func1.1")] (ж<testing.B> bΔ1) => {
            for (nint i = 0; i < (~bΔ1).N; i++) {
                runtime_internal_test_package.ProcYield(n);
            }
        };

    b.Run("1", benchN(1));
    b.Run("10", benchN(10));
    b.Run("30", benchN(30)); // active_spin_cnt in lock_sema.go and lock_futex.go
    b.Run("100", benchN(100));
    b.Run("1000", benchN(1000));
}

public static void BenchmarkOSYield(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    for (nint i = 0; i < b.N; i++) {
        runtime_internal_test_package.OSYield();
    }
}

internal partial struct BenchmarkMutexContention_state /*dyn*/ {
    internal cpu.CacheLinePad _;
    internal Mutex @lock;
    internal cpu.CacheLinePad __;
    internal atomic.Int64 count;
    internal cpu.CacheLinePad ___;
}

public static partial void BenchmarkMutexContention(ж<testing.B> b) {
    // Measure throughput of a single mutex with all threads contending
    //
    // Share a single counter across all threads. Progress from any thread is
    // progress for the benchmark as a whole. We don't measure or give points
    // for fairness here, arbitrary delay to any given thread's progress is
    // invisible and allowed.
    //
    // The cache line that holds the count value will need to move between
    // processors, but not as often as the cache line that holds the mutex. The
    // mutex protects access to the count value, which limits contention on that
    // cache line. This is a simple design, but it helps to make the behavior of
    // the benchmark clear. Most real uses of mutex will protect some number of
    // cache lines anyway.

    ref var state = ref heap(new BenchmarkMutexContention_state(), out var Ꮡstate);

    nint procs = GOMAXPROCS(0);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var _ᴛ1 in range(procs)) {
        Ꮡwg.Add(1);
        goǃ([GoFunc("BenchmarkMutexContention.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            for (;;) {
                runtime_internal_test_package.Lock(Ꮡstate.of(BenchmarkMutexContention_state.Ꮡlock));
                var ours = Ꮡstate.of(BenchmarkMutexContention_state.Ꮡcount).Add(1);
                runtime_internal_test_package.Unlock(Ꮡstate.of(BenchmarkMutexContention_state.Ꮡlock));
                if (ours >= (int64)b.Value.N) {
                    return;
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string nsStreakP100ˢ => ref nsStreakP100ˢᵇ;
private static readonly @string nsStreakP100ˢᵇ = "ns/streak-p100"u8;
internal static ref readonly @string nsStreakP90ˢ => ref nsStreakP90ˢᵇ;
private static readonly @string nsStreakP90ˢᵇ = "ns/streak-p90"u8;
internal static ref readonly @string nsStarveP100ˢ => ref nsStarveP100ˢᵇ;
private static readonly @string nsStarveP100ˢᵇ = "ns/starve-p100"u8;
internal static ref readonly @string nsStarveP90ˢ => ref nsStarveP90ˢᵇ;
private static readonly @string nsStarveP90ˢᵇ = "ns/starve-p90"u8;

internal partial struct BenchmarkMutexCapture_state /*dyn*/ {
    internal cpu.CacheLinePad _;
    internal Mutex @lock;
    internal cpu.CacheLinePad __;
    internal atomic.Int64 count;
    internal cpu.CacheLinePad ___;
}

public static partial void BenchmarkMutexCapture(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    // Measure mutex fairness.
    //
    // Have several threads contend for a single mutex value. Measure how
    // effectively a single thread is able to capture the lock and report the
    // duration of those "streak" events. Measure how long other individual
    // threads need to wait between their turns with the lock. Report the
    // duration of those "starve" events.
    //
    // Report in terms of wall clock time (assuming a constant time per
    // lock/unlock pair) rather than number of locks/unlocks. This keeps
    // timekeeping overhead out of the critical path, and avoids giving an
    // advantage to lock/unlock implementations that take less time per
    // operation.

    ref var state = ref heap(new BenchmarkMutexCapture_state(), out var Ꮡstate);

    nint procs = GOMAXPROCS(0);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var histograms = new channel<array<array<nint>>>(0, ChanCargo.Of(null, new nint[] { 2, 65 }));
    foreach (var _ᴛ1 in range(procs)) {
        Ꮡwg.Add(1);
        var histogramsʗ1 = histograms;
        goǃ([GoFunc("BenchmarkMutexCapture.func1")] () => {
            int64 prev = default;
            int64 streak = default;
            ref var histogramΔ1 = ref heap(new array<array<nint>>(2, () => new(65)), out var ᏑhistogramΔ1);
            for (;;) {
                runtime_internal_test_package.Lock(Ꮡstate.of(BenchmarkMutexCapture_state.Ꮡlock));
                var ours = Ꮡstate.of(BenchmarkMutexCapture_state.Ꮡcount).Add(1);
                runtime_internal_test_package.Unlock(Ꮡstate.of(BenchmarkMutexCapture_state.Ꮡlock));
                var delta = ours - prev - 1;
                prev = ours;
                if (delta == 0) {
                    streak++;
                } else {
                    histogramΔ1[0][bits.LeadingZeros64((uint64)streak)]++;
                    histogramΔ1[1][bits.LeadingZeros64((uint64)delta)]++;
                    streak = 1;
                }
                if (ours >= (int64)Ꮡb.Value.N) {
                    Ꮡwg.Done();
                    if (delta == 0) {
                        histogramΔ1[0][bits.LeadingZeros64((uint64)streak)]++;
                        histogramΔ1[1][bits.LeadingZeros64((uint64)delta)]++;
                    }
                    histogramsʗ1.ᐸꟷ(histogramΔ1.Clone());
                    return;
                }
            }
        });
    }

    Ꮡwg.Wait();
    b.StopTimer();

    array<array<nint>> histogram = new(2, () => new(65));
    foreach (var _ᴛ2 in range(procs)) {
        var h = ᐸꟷ(histograms);
        foreach (var i in range(len(h))) {
            foreach (var j in range(/* h[i] */ 65)) {
                histogram[i][j] += h[i][j];
            }
        }
    }

    [GoFunc("BenchmarkMutexCapture.func2")] nint percentile([GoArrayDims(65)] array<nint> h, float64 p) {
        h = h.Clone();
        nint sum = 0;
        foreach (var (i, v) in range(h.ΔRangeSnapshot())) {
            var bound = ((uint64)((uint64)1 << 63)).Rsh((int64)(i));
            sum += (nint)bound * v;
        }

        // Imagine that the longest streak / starvation events were instead half
        // as long but twice in number. (Note that we've pre-multiplied by the
        // [lower] "bound" value.) Continue those splits until we meet the
        // percentile target.
        nint part = 0;
        foreach (var (i, v) in range(h.ΔRangeSnapshot())) {
            var bound = ((uint64)((uint64)1 << 63)).Rsh((int64)(i));
            part += (nint)bound * v;
            // have we trimmed off enough at the head to dip below the percentile goal
            if ((float64)(sum - part) < (float64)sum * p) {
                return (nint)bound;
            }
        }

        return 0;
    }

    var perOp = (float64)b.Elapsed().Nanoseconds() / (float64)b.N;
    var evalᴛ1 = percentile(histogram[0], 1.0D);
    b.ReportMetric(perOp * (float64)evalᴛ1, nsStreakP100ˢ);
    var evalᴛ2 = percentile(histogram[0], 0.9D);
    b.ReportMetric(perOp * (float64)evalᴛ2, nsStreakP90ˢ);
    var evalᴛ3 = percentile(histogram[1], 1.0D);
    b.ReportMetric(perOp * (float64)evalᴛ3, nsStarveP100ˢ);
    var evalᴛ4 = percentile(histogram[1], 0.9D);
    b.ReportMetric(perOp * (float64)evalᴛ4, nsStarveP90ˢ);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string soloˢ => ref soloˢᵇ;
private static readonly @string soloˢᵇ = "Solo"u8;
internal static ref readonly @string fastPingPongˢ => ref fastPingPongˢᵇ;
private static readonly @string fastPingPongˢᵇ = "FastPingPong"u8;
internal static ref readonly @string slowPingPongˢ => ref slowPingPongˢᵇ;
private static readonly @string slowPingPongˢᵇ = "SlowPingPong"u8;

internal partial struct BenchmarkMutexHandoff_state /*dyn*/ {
    internal cpu.CacheLinePad _;
    internal Mutex @lock;
    internal cpu.CacheLinePad __;
    internal atomic.Int64 turn;
    internal cpu.CacheLinePad ___;
}

public static void BenchmarkMutexHandoff(ж<testing.B> b) {
    [GoFunc("BenchmarkMutexHandoff.func1")] Action<ж<testing.B>> testcase(Action<ж<Mutex>> delay) => [MethodImpl(MethodImplOptions.NoInlining), GoFunc("BenchmarkMutexHandoff.func1.1")] (ж<testing.B> bΔ1) => {
            nint workers = 2; if (GOMAXPROCS(0) < workers) {
                bΔ1.Skipf("requires GOMAXPROCS >= %d", workers);
            }

            // Measure latency of mutex handoff between threads.
            //
            // Hand off a runtime.mutex between two threads, one running a
            // "coordinator" goroutine and the other running a "worker"
            // goroutine. We don't override the runtime's typical
            // goroutine/thread mapping behavior.
            //
            // Measure the latency, starting when the coordinator enters a call
            // to runtime.unlock and ending when the worker's call to
            // runtime.lock returns. The benchmark can specify a "delay"
            // function to simulate the length of the mutex-holder's critical
            // section, including to arrange for the worker's thread to be in
            // either the "spinning" or "sleeping" portions of the runtime.lock2
            // implementation. Measurement starts after any such "delay".
            //
            // The two threads' goroutines communicate their current position to
            // each other in a non-blocking way via the "turn" state.

            ref var state = ref heap(new BenchmarkMutexHandoff_state(), out var Ꮡstate);

            ref var delta = ref heap(new atomic.Int64(), out var Ꮡdelta);
            ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);

            // coordinator:
            //  - acquire the mutex
            //  - set the turn to 2 mod 4, instructing the worker to begin its Lock call
            //  - wait until the mutex is contended
            //  - wait a bit more so the worker can commit to its sleep
            //  - release the mutex and wait for it to be our turn (0 mod 4) again
            Ꮡwg.Add(1);
            goǃ([GoFunc("BenchmarkMutexHandoff.func1.1.1")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡwg.Done, ref ᒐ);
                int64 t = default;
                foreach (var _ᴛ1 in range((~bΔ1).N)) {
                    runtime_internal_test_package.Lock(Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡlock));
                    Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡturn).Add(2);
                    delay(Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡlock));
                    t -= runtime_internal_test_package.Nanotime(); // start the timer
                    runtime_internal_test_package.Unlock(Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡlock));
                    while ((Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡturn).Load() & 0x2) != 0) {
                    }
                }
                Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡturn).Add(1);
                Ꮡdelta.Add(t);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

            // worker:
            //  - wait until its our turn (2 mod 4)
            //  - acquire and release the mutex
            //  - switch the turn counter back to the coordinator (0 mod 4)
            Ꮡwg.Add(1);
            goǃ([GoFunc("BenchmarkMutexHandoff.func1.1.2")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡwg.Done, ref ᒐ);
                int64 t = default;
                for (;;) {
                    switch ((Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡturn).Load() & 0x3)) {
                    case 0: {
                        break;
                    }
                    case 1 or 3: {
                        Ꮡdelta.Add(t);
                        return;
                    }
                    case 2: {
                        runtime_internal_test_package.Lock(Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡlock));
                        t += runtime_internal_test_package.Nanotime(); // stop the timer
                        runtime_internal_test_package.Unlock(Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡlock));
                        Ꮡstate.of(BenchmarkMutexHandoff_state.Ꮡturn).Add(2);
                        break;
                    }}
                }
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

            Ꮡwg.Wait();
            var evalᴛ1 = Ꮡdelta.Load();
            bΔ1.ReportMetric((float64)evalᴛ1 / (float64)(~bΔ1).N, nsOpˢ);
        };

    b.Run(soloˢ, [GoFunc("BenchmarkMutexHandoff.func2")] (ж<testing.B> bΔ2) => {
        ref var @lock = ref heap(new Mutex(), out var Ꮡlock);
        foreach (var _ᴛ2 in range((~bΔ2).N)) {
            runtime_internal_test_package.Lock(Ꮡlock);
            runtime_internal_test_package.Unlock(Ꮡlock);
        }
    });

    b.Run(fastPingPongˢ, testcase([GoFunc("BenchmarkMutexHandoff.func3")] (ж<Mutex> l) => {
    }));
    b.Run(slowPingPongˢ, testcase([GoFunc("BenchmarkMutexHandoff.func4")] (ж<Mutex> l) => {
        // Wait for the worker to stop spinning and prepare to sleep
        while (!runtime_internal_test_package.MutexContended(l)) {
        }
        // Wait a bit longer so the OS can finish committing the worker to its
        // sleep. Balance consistency against getting enough iterations.
        const int64 extraNs = 10000;
        for (var t0 = runtime_internal_test_package.Nanotime(); runtime_internal_test_package.Nanotime() - t0 < extraNs; ) {
        }
    }));
}

} // end runtime_test_package
