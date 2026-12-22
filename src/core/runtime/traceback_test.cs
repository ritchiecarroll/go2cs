// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using bytes = bytes_package;
using context = context_package;
using fmt = fmt_package;
using abi = @internal.abi_package;
using asan = @internal.asan_package;
using msan = @internal.msan_package;
using race = @internal.race_package;
using testenv = @internal.testenv_package;
using Δregexp = regexp_package;
using Δruntime = runtime_package;
using Δdebug = global::go.runtime.debug_package;
using pprof = global::go.runtime.pprof_package;
using strconv = strconv_package;
using strings = strings_package;
using Δsync = sync_package;
using testing = testing_package;
// import _ "unsafe" (nothing to initialize)
using @internal;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using global::go.runtime;
using static global::go.runtime_internal_test_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;

partial class runtime_test_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string endˢ2 => ref endˢ2ᵇ;
private static readonly @string endˢ2ᵇ = "<end>"u8;
internal static ref readonly @string runtimeTestTtiSimple3ˢ => ref runtimeTestTtiSimple3ˢᵇ;
private static readonly @string runtimeTestTtiSimple3ˢᵇ = "runtime_test.ttiSimple3(...)"u8;
internal static ref readonly @string runtimeTestTtiSimple2ˢ => ref runtimeTestTtiSimple2ˢᵇ;
private static readonly @string runtimeTestTtiSimple2ˢᵇ = "runtime_test.ttiSimple2(...)"u8;
internal static ref readonly @string runtimeTestTtiSimple1ˢ => ref runtimeTestTtiSimple1ˢᵇ;
private static readonly @string runtimeTestTtiSimple1ˢᵇ = "runtime_test.ttiSimple1()"u8;
internal static ref readonly @string runtimeTestTtiSigpanic1ˢ => ref runtimeTestTtiSigpanic1ˢᵇ;
private static readonly @string runtimeTestTtiSigpanic1ˢᵇ = "runtime_test.ttiSigpanic1.func1()"u8;
internal static ref readonly @string runtimeTestTtiSigpanic3ˢ => ref runtimeTestTtiSigpanic3ˢᵇ;
private static readonly @string runtimeTestTtiSigpanic3ˢᵇ = "runtime_test.ttiSigpanic3(...)"u8;
internal static ref readonly @string runtimeTestTtiSigpanic2ˢ => ref runtimeTestTtiSigpanic2ˢᵇ;
private static readonly @string runtimeTestTtiSigpanic2ˢᵇ = "runtime_test.ttiSigpanic2(...)"u8;
internal static ref readonly @string runtimeTestTtiSigpanic1ˢ2 => ref runtimeTestTtiSigpanic1ˢ2ᵇ;
private static readonly @string runtimeTestTtiSigpanic1ˢ2ᵇ = "runtime_test.ttiSigpanic1()"u8;
internal static ref readonly @string wrapperˢ => ref wrapperˢᵇ;
private static readonly @string wrapperˢᵇ = "wrapper"u8;
internal static ref readonly @string runtimeTestTtiWrapperM1ˢ => ref runtimeTestTtiWrapperM1ˢᵇ;
private static readonly @string runtimeTestTtiWrapperM1ˢᵇ = "runtime_test.ttiWrapper.m1(...)"u8;
internal static ref readonly @string runtimeTestTtiWrapper1ˢ => ref runtimeTestTtiWrapper1ˢᵇ;
private static readonly @string runtimeTestTtiWrapper1ˢᵇ = "runtime_test.ttiWrapper1()"u8;
internal static ref readonly @string excludedˢ => ref excludedˢᵇ;
private static readonly @string excludedˢᵇ = "excluded"u8;
internal static ref readonly @string runtimeTestTtiExcluded3ˢ => ref runtimeTestTtiExcluded3ˢᵇ;
private static readonly @string runtimeTestTtiExcluded3ˢᵇ = "runtime_test.ttiExcluded3(...)"u8;
internal static ref readonly @string runtimeTestTtiExcluded1ˢ => ref runtimeTestTtiExcluded1ˢᵇ;
private static readonly @string runtimeTestTtiExcluded1ˢᵇ = "runtime_test.ttiExcluded1()"u8;

// Test traceback printing of inlined frames.
public static void TestTracebackInlined(ж<testing.T> t) {
    testenv.SkipIfOptimizationOff(new runtime_test_package.testing_TжTB(t)); // This test requires inlining
    [GoFunc("TestTracebackInlined.func1")] void check(ж<testing.T> tΔ1, ж<ttiResult> r, params ꓸꓸꓸstring funcsʗp) {
        var funcs = funcsʗp.sslice();
        tΔ1.Helper();

        // Check the printed traceback.
        var frames = parseTraceback1(tΔ1, r.printed).frames;
        tΔ1.Log(r.printed);
        // Find ttiLeaf
        while (len(frames) > 0 && frames[0].funcName != "runtime_test.ttiLeaf"u8) {
            frames = frames[1..];
        }
        if (len(frames) == 0) {
            tΔ1.Errorf("missing runtime_test.ttiLeaf");
            return;
        }
        frames = frames[1..];
        // Check the function sequence.
        foreach (var (i, want) in range(funcs)) {
            @string got = endˢ2;
            if (i < len(frames)) {
                got = frames[i].funcName;
                if (strings.HasSuffix(want, ")")) {
                    got += "("u8 + frames[i].args + ")"u8;
                }
            }
            if (got != want) {
                tΔ1.Errorf("got %s, want %s", got, want);
                return;
            }
        }
    }

    var checkʗ1 = check;
    t.Run(simpleˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackInlined.func2")] (ж<testing.T> tΔ2) => {
        // Check a simple case of inlining
        var r = ttiSimple1();
        checkʗ1(tΔ2, r, runtimeTestTtiSimple3ˢ, runtimeTestTtiSimple2ˢ, runtimeTestTtiSimple1ˢ);
    });

    var checkʗ2 = check;
    t.Run(sigpanicˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackInlined.func3")] (ж<testing.T> tΔ3) => {
        // Check that sigpanic from an inlined function prints correctly
        var r = ttiSigpanic1();
        checkʗ2(tΔ3, r, runtimeTestTtiSigpanic1ˢ, panicˢ2, runtimeTestTtiSigpanic3ˢ, runtimeTestTtiSigpanic2ˢ, runtimeTestTtiSigpanic1ˢ2);
    });

    var checkʗ3 = check;
    t.Run(wrapperˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackInlined.func4")] (ж<testing.T> tΔ4) => {
        // Check that a method inlined into a wrapper prints correctly
        var r = ttiWrapper1();
        checkʗ3(tΔ4, r, runtimeTestTtiWrapperM1ˢ, runtimeTestTtiWrapper1ˢ);
    });

    var checkʗ4 = check;
    t.Run(excludedˢ, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackInlined.func5")] (ж<testing.T> tΔ5) => {
        // Check that when F -> G is inlined and F is excluded from stack
        // traces, G still appears.
        var r = ttiExcluded1();
        checkʗ4(tΔ5, r, runtimeTestTtiExcluded3ˢ, runtimeTestTtiExcluded1ˢ);
    });
}

partial struct ttiResult {
    internal @string printed;
}

//go:noinline
internal static partial ж<ttiResult> ttiLeaf() {
    // Get a printed stack trace.
    ref var printed = ref heap<@string>((@string)Δdebug.Stack(), out var Ꮡprinted);
    return Ꮡ(new ttiResult(printed));
}

//go:noinline
internal static partial ж<ttiResult> ttiSimple1() {
    return ttiSimple2();
}
internal static partial ж<ttiResult> ttiSimple2() {
    return ttiSimple3();
}
internal static partial ж<ttiResult> ttiSimple3() {
    return ttiLeaf();
}

//go:noinline
internal static partial ж<ttiResult> /*res*/ ttiSigpanic1() { ж<ttiResult> res = default; GoFrame ᒐ = default; try {
    defer([GoFunc("ttiSigpanic1.func1")] () => {
        res = ttiLeaf();
        recover();
    }, ref ᒐ);
    ttiSigpanic2();
    // without condition below the inliner might decide to de-prioritize
    // the callsite above (since it would be on an "always leads to panic"
    // path).
    if (alwaysTrue) {
        throw panic("did not panic");
    }
    res = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return res; }
internal static void ttiSigpanic2() {
    ttiSigpanic3();
}
internal static void ttiSigpanic3() {
    ж<nint> p = default;
    p.Value = 3;
}

internal static bool alwaysTrue = true;

//go:noinline
internal static partial ж<ttiResult> ttiWrapper1() {
    ref var w = ref heap(new ttiWrapper(), out var Ꮡw);
    var m = ((Func<ж<ttiWrapper>, ж<ttiResult>>)([GoWrapper("(*ttiWrapper).m1")] (p0) => runtime_test_package.m1⁔(builtin.panicwrapRecv(p0, "value method runtime_test.ttiWrapper.m1 called using nil *ttiWrapper pointer").Value)));
    return m(Ꮡw);
}

partial struct ttiWrapper {
}

internal static partial ж<ttiResult> m1⁔(/*this*/ ttiWrapper w) {
    return ttiLeaf();
}

//go:noinline
internal static partial ж<ttiResult> ttiExcluded1() {
    return ttiExcluded2();
}

// ttiExcluded2 should be excluded from tracebacks. There are
// various ways this could come up. Linking it to a "runtime." name is
// rather synthetic, but it's easy and reliable. See issue #42754 for
// one way this happened in real code.
//
//go:linkname ttiExcluded2 runtime.ttiExcluded2
//go:noinline
internal static partial ж<ttiResult> ttiExcluded2() {
    return ttiExcluded3();
}
internal static partial ж<ttiResult> ttiExcluded3() {
    return ttiLeaf();
}

internal static array<byte> testTracebackArgsBuf = new(1000);

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string runtimeDebugStackˢ => ref runtimeDebugStackˢᵇ;
private static readonly @string runtimeDebugStackˢᵇ = "runtime/debug.Stack"u8;
internal static ref readonly @string runtimeTestTteStackˢ => ref runtimeTestTteStackˢᵇ;
private static readonly @string runtimeTestTteStackˢᵇ = "runtime_test.tteStack"u8;

public static void TestTracebackElision(ж<testing.T> t) {
    // Test printing exactly the maximum number of frames to make sure we don't
    // print any "elided" message, eliding exactly 1 so we have to pick back up
    // in the paused physical frame, and eliding 10 so we have to advance the
    // physical frame forward.
    foreach (var (_, elided) in range(slice<nint>([0, 1, 10]))) {
        t.Run(fmt.Sprintf("elided=%d"u8, elided), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackElision.func1")] (ж<testing.T> tΔ1) => {
            nint n = elided + (nint)runtime_internal_test_package.TracebackInnerFrames + (nint)runtime_internal_test_package.TracebackOuterFrames;

            // Start a new goroutine so we have control over the whole stack.
            var stackChan = new channel<@string>(0);
            goǃ(tteStack, n, stackChan.AsSendOnly());
            @string stack = ᐸꟷ(stackChan);
            var tb = parseTraceback1(tΔ1, stack);

            // Check the traceback.
            nint i = 0;
            while (i < n) {
                if (len(tb.frames) == 0) {
                    tΔ1.Errorf("traceback ended early");
                    break;
                }
                var fr = tb.frames[0];
                if (i == runtime_internal_test_package.TracebackInnerFrames && elided > 0) {
                    // This should be an "elided" frame.
                    if (fr.elided != elided) {
                        tΔ1.Errorf("want %d frames elided", elided);
                        break;
                    }
                    i += fr.elided;
                } else {
                    @string want = fmt.Sprintf("runtime_test.tte%d"u8, (i + 1) % 5);
                    if (i == 0) {
                        want = runtimeDebugStackˢ;
                    } else if (i == n - 1) {
                        want = runtimeTestTteStackˢ;
                    }
                    if (fr.funcName != want) {
                        tΔ1.Errorf("want %s, got %s", want, fr.funcName);
                        break;
                    }
                    i++;
                }
                tb.frames = tb.frames[1..];
            }
            if (!tΔ1.Failed() && len(tb.frames) > 0) {
                tΔ1.Errorf("got %d more frames than expected", len(tb.frames));
            }
            if (tΔ1.Failed()) {
                tΔ1.Logf("traceback diverged at frame %d", i);
                nint off = len(stack);
                if (len(tb.frames) > 0) {
                    off = tb.frames[0].off;
                }
                tΔ1.Logf("traceback before error:\n%s", stack.slice(0, off));
                tΔ1.Logf("traceback after error:\n%s", stack.slice(off));
            }
        });
    }
}

// tteStack creates a stack of n logical frames and sends the traceback to
// stack. It cycles through 5 logical frames per physical frame to make it
// unlikely that any part of the traceback will end on a physical boundary.
internal static void tteStack(nint n, channel/*<-*/<@string> stack) {
    n--; // Account for this frame
    // This is basically a Duff's device for starting the inline stack in the
    // right place so we wind up at tteN when n%5=N.
    switch (n % 5) {
    case 0: {
        stack.ᐸꟷ(tte0(n));
        break;
    }
    case 1: {
        stack.ᐸꟷ(tte1(n));
        break;
    }
    case 2: {
        stack.ᐸꟷ(tte2(n));
        break;
    }
    case 3: {
        stack.ᐸꟷ(tte3(n));
        break;
    }
    case 4: {
        stack.ᐸꟷ(tte4(n));
        break;
    }
    default: {
        throw panic("unreachable");
        break;
    }}
}
internal static partial @string tte0(nint n) {
    return tte4(n - 1);
}
internal static partial @string tte1(nint n) {
    return tte0(n - 1);
}
internal static partial @string tte2(nint n) {
    // tte2 opens n%5 == 2 frames. It's also the base case of the recursion,
    // since we can open no fewer than two frames to call debug.Stack().
    if (n < 2) {
        throw panic("bad n");
    }
    if (n == 2) {
        return (@string)Δdebug.Stack();
    }
    return tte1(n - 1);
}
internal static partial @string tte3(nint n) {
    return tte2(n - 1);
}
internal static partial @string tte4(nint n) {
    return tte3(n - 1);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testTracebackArgs90x1ˢ => ref testTracebackArgs90x1ˢᵇ;
private static readonly @string testTracebackArgs90x1ˢᵇ = "testTracebackArgs9(0x1, 0xffffffff?, 0x3, 0xff?, {0x5, 0x6}, 0x7)"u8;
internal static ref readonly @string testTracebackArgs90x10x2ˢ => ref testTracebackArgs90x10x2ˢᵇ;
private static readonly @string testTracebackArgs90x10x2ˢᵇ = "testTracebackArgs9(0x1, 0x2, 0x3, 0x4, {0x5, 0x6}, 0x7)"u8;
internal static ref readonly @string testTracebackArgs10ˢ => ref testTracebackArgs10ˢᵇ;
private static readonly @string testTracebackArgs10ˢᵇ = "testTracebackArgs10(0xffffffff?, 0xffffffff?, 0xffffffff?, 0xffffffff?, 0xffffffff?)"u8;
internal static ref readonly @string testTracebackArgs100x1ˢ => ref testTracebackArgs100x1ˢᵇ;
private static readonly @string testTracebackArgs100x1ˢᵇ = "testTracebackArgs10(0x1, 0x2, 0x3, 0x4, 0x5)"u8;
internal static ref readonly @string testTracebackArgs11aˢ => ref testTracebackArgs11aˢᵇ;
private static readonly @string testTracebackArgs11aˢᵇ = "testTracebackArgs11a(0xffffffff?, 0xffffffff?, 0xffffffff?)"u8;
internal static ref readonly @string testTracebackArgs11a0x1ˢ => ref testTracebackArgs11a0x1ˢᵇ;
private static readonly @string testTracebackArgs11a0x1ˢᵇ = "testTracebackArgs11a(0x1, 0x2, 0x3)"u8;
internal static ref readonly @string testTracebackArgs11bˢ => ref testTracebackArgs11bˢᵇ;
private static readonly @string testTracebackArgs11bˢᵇ = "testTracebackArgs11b(0xffffffff?, 0xffffffff?, 0x3?, 0x4)"u8;
internal static ref readonly @string testTracebackArgs11b0x1ˢ => ref testTracebackArgs11b0x1ˢᵇ;
private static readonly @string testTracebackArgs11b0x1ˢᵇ = "testTracebackArgs11b(0x1, 0x2, 0x3, 0x4)"u8;

internal partial struct TestTracebackArgs_tests /*dyn*/ {
    internal Func<nint> fn;
    internal @string expect;
}

internal partial struct TestTracebackArgs_b /*dyn*/ {
    internal nint a, b, c;
    internal array<nint> x = new(2);
}

internal partial struct TestTracebackArgs_x /*dyn*/ {
    internal nint x;
    internal array<nint> y = new(0);
    internal array<array<nint>> z = new(2, () => new(0));
}

public static void TestTracebackArgs(ж<testing.T> t) {
    if (flagQuick.Value) {
        t.Skip(quickˢ);
    }
    var optimized = !testenv.OptimizationOff();
    [GoFunc("TestTracebackArgs.func1")] @string abiSel(@string x, @string y) {
        // select expected output based on ABI
        // In noopt build we always spill arguments so the output is the same as stack ABI.
        if (optimized && abi.IntArgRegs > 0) {
            return x;
        }
        return y;
    }

    var tests = new TestTracebackArgs_tests[]{
        // simple ints
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func2")] () => testTracebackArgs1(1, 2, 3, 4, 5),
            "testTracebackArgs1(0x1, 0x2, 0x3, 0x4, 0x5)"
        ),
        // some aggregates
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func3")] () => testTracebackArgs2(false, new TestTracebackArgs_b(1, 2, 3, array<nint>([4, 5])), new nint[]{}.array(), array<byte>([6, 7, 8])),
            "testTracebackArgs2(0x0, {0x1, 0x2, 0x3, {0x4, 0x5}}, {}, {0x6, 0x7, 0x8})"
        ),
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func4")] () => testTracebackArgs3(array<byte>([1, 2, 3]), 4, 5, 6, array<byte>([7, 8, 9])),
            "testTracebackArgs3({0x1, 0x2, 0x3}, 0x4, 0x5, 0x6, {0x7, 0x8, 0x9})"
        ),
        // too deeply nested type
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func5")] () => testTracebackArgs4(false, new array<array<array<array<array<array<array<array<array<nint>>>>>>>>>[]{}.array(1, () => new(1, () => new(1, () => new(1, () => new(1, () => new(1, () => new(1, () => new(1, () => new(1, () => new(1))))))))))),
            "testTracebackArgs4(0x0, {{{{{...}}}}})"
        ),
        // a lot of zero-sized type
        new(
            [GoFunc("TestTracebackArgs.func6")] () => {
                var z = new nint[]{}.array();
                return testTracebackArgs5(false, new TestTracebackArgs_x(1, z.Clone(), new array<nint>[]{}.array(2, () => new(0))), z, z, z, z, z, z, z, z, z, z, z, z);
            },
            "testTracebackArgs5(0x0, {0x1, {}, {{}, {}}}, {}, {}, {}, {}, {}, ...)"
        ),

        // edge cases for ...
        // no ... for 10 args
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func7")] () => testTracebackArgs6a(1, 2, 3, 4, 5, 6, 7, 8, 9, 10),
            "testTracebackArgs6a(0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa)"
        ),
        // has ... for 11 args
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func8")] () => testTracebackArgs6b(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
            "testTracebackArgs6b(0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa, ...)"
        ),
        // no ... for aggregates with 10 words
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func9")] () => testTracebackArgs7a(array<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])),
            "testTracebackArgs7a({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa})"
        ),
        // has ... for aggregates with 11 words
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func10")] () => testTracebackArgs7b(array<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11])),
            "testTracebackArgs7b({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa, ...})"
        ),
        // no ... for aggregates, but with more args
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func11")] () => testTracebackArgs7c(array<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]), 11),
            "testTracebackArgs7c({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa}, ...)"
        ),
        // has ... for aggregates and also for more args
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func12")] () => testTracebackArgs7d(array<nint>([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]), 12),
            "testTracebackArgs7d({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, 0x9, 0xa, ...}, ...)"
        ),
        // nested aggregates, no ...
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func13")] () => testTracebackArgs8a(new testArgsType8a(1, 2, 3, 4, 5, 6, 7, 8, array<nint>([9, 10]))),
            "testTracebackArgs8a({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, {0x9, 0xa}})"
        ),
        // nested aggregates, ... in inner but not outer
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func14")] () => testTracebackArgs8b(new testArgsType8b(1, 2, 3, 4, 5, 6, 7, 8, array<nint>([9, 10, 11]))),
            "testTracebackArgs8b({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, {0x9, 0xa, ...}})"
        ),
        // nested aggregates, ... in outer but not inner
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func15")] () => testTracebackArgs8c(new testArgsType8c(1, 2, 3, 4, 5, 6, 7, 8, array<nint>([9, 10]), 11)),
            "testTracebackArgs8c({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, {0x9, 0xa}, ...})"
        ),
        // nested aggregates, ... in both inner and outer
        new(
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackArgs.func16")] () => testTracebackArgs8d(new testArgsType8d(1, 2, 3, 4, 5, 6, 7, 8, array<nint>([9, 10, 11]), 12)),
            "testTracebackArgs8d({0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8, {0x9, 0xa, ...}, ...})"
        ),

        // Register argument liveness.
        // 1, 3 are used and live, 2, 4 are dead (in register ABI).
        // Address-taken (7) and stack ({5, 6}) args are always live.
        new(
            [GoFunc("TestTracebackArgs.func17")] () => {
                poisonStack(); // poison arg area to make output deterministic
                return testTracebackArgs9(1, 2, 3, 4, array<nint>([5, 6]), 7);
            },
            abiSel(
                testTracebackArgs90x1ˢ,
                testTracebackArgs90x10x2ˢ)
        ),
        // No live.
        // (Note: this assume at least 5 int registers if register ABI is used.)
        new(
            [GoFunc("TestTracebackArgs.func18")] () => {
                poisonStack(); // poison arg area to make output deterministic
                return testTracebackArgs10(1, 2, 3, 4, 5);
            },
            abiSel(
                testTracebackArgs10ˢ,
                testTracebackArgs100x1ˢ)
        ),
        // Conditional spills.
        // Spill in conditional, not executed.
        new(
            [GoFunc("TestTracebackArgs.func19")] () => {
                poisonStack(); // poison arg area to make output deterministic
                return testTracebackArgs11a(1, 2, 3);
            },
            abiSel(
                testTracebackArgs11aˢ,
                testTracebackArgs11a0x1ˢ)
        ),
        // 2 spills in conditional, not executed; 3 spills in conditional, executed, but not statically known.
        // So print 0x3?.
        new(
            [GoFunc("TestTracebackArgs.func20")] () => {
                poisonStack(); // poison arg area to make output deterministic
                return testTracebackArgs11b(1, 2, 3, 4);
            },
            abiSel(
                testTracebackArgs11bˢ,
                testTracebackArgs11b0x1ˢ)
        ),
        // Make sure spilled slice data pointers are spilled to the right location
        // to ensure we see it listed without a ?.
        // See issue 64414.
        new(
            [GoFunc("TestTracebackArgs.func21")] () => {
                poisonStack();
                return testTracebackArgsSlice(testTracebackArgsSliceBackingStore[..]);
            },
            // Note: capacity of the slice might be junk, as it is not used.
            fmt.Sprintf("testTracebackArgsSlice({%p, 0x2, "u8, ᏑtestTracebackArgsSliceBackingStore.at<nint>(0))
        )
    }.slice();
    foreach (var (_, test) in range(tests)) {
        nint n = test.fn();
        var got = testTracebackArgsBuf.slice(0, n);
        if (!bytes.Contains(got, slice<byte>(test.expect))) {
            t.Errorf("traceback does not contain expected string: want %q, got\n%s", test.expect, got);
        }
    }
}

//go:noinline
internal static partial nint testTracebackArgs1(nint a, nint b, nint c, nint d, nint e) {
    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a < 0) {
        // use in-reg args to keep them alive
        return a + b + c + d + e;
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs2(bool a, TestTracebackArgs_b b, /*[0]*/ array<nint> _, /*[3]*/ array<byte> d) {
    b = b.ΔClone();
    d = d.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a) {
        // use in-reg args to keep them alive
        return b.a + b.b + b.c + b.x[0] + b.x[1] + (nint)d[0] + (nint)d[1] + (nint)d[2];
    }
    return n;
}

//go:noinline
//go:registerparams
internal static partial nint testTracebackArgs3(/*[3]*/ array<byte> x, nint a, nint b, nint c, /*[3]*/ array<byte> y) {
    x = x.Clone();
    y = y.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a < 0) {
        // use in-reg args to keep them alive
        return (nint)x[0] + (nint)x[1] + (nint)x[2] + a + b + c + (nint)y[0] + (nint)y[1] + (nint)y[2];
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs4(bool a, /*[1][1][1][1][1][1][1][1][1][1]*/ array<array<array<array<array<array<array<array<array<array<nint>>>>>>>>>> x) {
    x = x.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a) {
        throw panic(x.Clone()); // use args to keep them alive
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs5(bool a, TestTracebackArgs_x x, /*[0]*/ array<nint> _Δp2, /*[0]*/ array<nint> _Δp3, /*[0]*/ array<nint> _Δp4, /*[0]*/ array<nint> _Δp5, /*[0]*/ array<nint> _Δp6, /*[0]*/ array<nint> _Δp7, /*[0]*/ array<nint> _Δp8, /*[0]*/ array<nint> _Δp9, /*[0]*/ array<nint> _Δp10, /*[0]*/ array<nint> _Δp11, /*[0]*/ array<nint> _Δp12, /*[0]*/ array<nint> _Δp13) {
    x = x.ΔClone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a) {
        throw panic(x.ΔClone()); // use args to keep them alive
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs6a(nint a, nint b, nint c, nint d, nint e, nint f, nint g, nint h, nint i, nint j) {
    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a < 0) {
        // use in-reg args to keep them alive
        return a + b + c + d + e + f + g + h + i + j;
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs6b(nint a, nint b, nint c, nint d, nint e, nint f, nint g, nint h, nint i, nint j, nint k) {
    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a < 0) {
        // use in-reg args to keep them alive
        return a + b + c + d + e + f + g + h + i + j + k;
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs7a(/*[10]*/ array<nint> a) {
    a = a.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a[0] < 0) {
        // use in-reg args to keep them alive
        return a[1] + a[2] + a[3] + a[4] + a[5] + a[6] + a[7] + a[8] + a[9];
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs7b(/*[11]*/ array<nint> a) {
    a = a.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a[0] < 0) {
        // use in-reg args to keep them alive
        return a[1] + a[2] + a[3] + a[4] + a[5] + a[6] + a[7] + a[8] + a[9] + a[10];
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs7c(/*[10]*/ array<nint> a, nint b) {
    a = a.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a[0] < 0) {
        // use in-reg args to keep them alive
        return a[1] + a[2] + a[3] + a[4] + a[5] + a[6] + a[7] + a[8] + a[9] + b;
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs7d(/*[11]*/ array<nint> a, nint b) {
    a = a.Clone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a[0] < 0) {
        // use in-reg args to keep them alive
        return a[1] + a[2] + a[3] + a[4] + a[5] + a[6] + a[7] + a[8] + a[9] + a[10] + b;
    }
    return n;
}

partial struct testArgsType8a {
    internal nint a, b, c, d, e, f, g, h;
    internal array<nint> i = new(2);
}
partial struct testArgsType8b {
    internal nint a, b, c, d, e, f, g, h;
    internal array<nint> i = new(3);
}
partial struct testArgsType8c {
    internal nint a, b, c, d, e, f, g, h;
    internal array<nint> i = new(2);
    internal nint j;
}
partial struct testArgsType8d {
    internal nint a, b, c, d, e, f, g, h;
    internal array<nint> i = new(3);
    internal nint j;
}

//go:noinline
internal static partial nint testTracebackArgs8a(testArgsType8a a) {
    a = a.ΔClone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a.a < 0) {
        // use in-reg args to keep them alive
        return a.b + a.c + a.d + a.e + a.f + a.g + a.h + a.i[0] + a.i[1];
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs8b(testArgsType8b a) {
    a = a.ΔClone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a.a < 0) {
        // use in-reg args to keep them alive
        return a.b + a.c + a.d + a.e + a.f + a.g + a.h + a.i[0] + a.i[1] + a.i[2];
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs8c(testArgsType8c a) {
    a = a.ΔClone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a.a < 0) {
        // use in-reg args to keep them alive
        return a.b + a.c + a.d + a.e + a.f + a.g + a.h + a.i[0] + a.i[1] + a.j;
    }
    return n;
}

//go:noinline
internal static partial nint testTracebackArgs8d(testArgsType8d a) {
    a = a.ΔClone();

    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a.a < 0) {
        // use in-reg args to keep them alive
        return a.b + a.c + a.d + a.e + a.f + a.g + a.h + a.i[0] + a.i[1] + a.i[2] + a.j;
    }
    return n;
}

// nosplit to avoid preemption or morestack spilling registers.
//
//go:nosplit
//go:noinline
internal static partial nint testTracebackArgs9(int64 a, int32 b, int16 c, int8 d, /*[2]*/ array<nint> x, nint yʗp) {
    x = x.Clone();
    ref var y = ref heap(yʗp, out var Ꮡy);

    if (a < 0) {
        println(Ꮡy); // take address, make y live, even if no longer used at traceback
    }
    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    if (a < 0) {
        // use half of in-reg args to keep them alive, the other half are dead
        return (nint)a + (nint)c;
    }
    return n;
}

// nosplit to avoid preemption or morestack spilling registers.
//
//go:nosplit
//go:noinline
internal static partial nint testTracebackArgs10(int32 a, int32 b, int32 c, int32 d, int32 e) {
    // no use of any args
    return Δruntime.Stack(testTracebackArgsBuf[..], false);
}

// norace to avoid race instrumentation changing spill locations.
// nosplit to avoid preemption or morestack spilling registers.
//
//go:norace
//go:nosplit
//go:noinline
internal static partial nint testTracebackArgs11a(int32 a, int32 b, int32 c) {
    if (a < 0) {
        println(a, b, c); // spill in a conditional, may not execute
    }
    if (b < 0) {
        return (nint)(a + b + c);
    }
    return Δruntime.Stack(testTracebackArgsBuf[..], false);
}

// norace to avoid race instrumentation changing spill locations.
// nosplit to avoid preemption or morestack spilling registers.
//
//go:norace
//go:nosplit
//go:noinline
internal static partial nint testTracebackArgs11b(int32 a, int32 b, int32 c, int32 d) {
    int32 x = default;
    if (a < 0) {
        print(); // spill b in a conditional
        x = b;
    } else {
        print(); // spill c in a conditional
        x = c;
    }
    if (d < 0) { // d is always needed
        return (nint)(x + d);
    }
    return Δruntime.Stack(testTracebackArgsBuf[..], false);
}

// norace to avoid race instrumentation changing spill locations.
// nosplit to avoid preemption or morestack spilling registers.
//
//go:norace
//go:nosplit
//go:noinline
internal static partial nint testTracebackArgsSlice(slice<nint> a) {
    nint n = Δruntime.Stack(testTracebackArgsBuf[..], false);
    return a[1] + n;
}

internal static readonly ж<array<nint>> ᏑtestTracebackArgsSliceBackingStore = new StaticBox<array<nint>>(new array<nint>(2));
internal static ref array<nint> testTracebackArgsSliceBackingStore => ref ((StaticBox<array<nint>>)ᏑtestTracebackArgsSliceBackingStore).ValueSlot;

// Poison the arg area with deterministic values.
//
//go:noinline
internal static partial /*[20]*/ array<nint> poisonStack() {
    return array<nint>([-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1]);
}

public static partial void TestTracebackParentChildGoroutines(ж<testing.T> t) {
    @string parent = fmt.Sprintf("goroutine %d"u8, runtime_internal_test_package.Goid());
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackParentChildGoroutines.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        var buf = new slice<byte>((1 << 10));
        // We collect the stack only for this goroutine (by passing
        // false to runtime.Stack). We expect to see the current
        // goroutine ID, and the parent goroutine ID in a message like
        // "created by ... in goroutine N".
        @string stack = (@string)(buf.slice(0, Δruntime.Stack(buf, false)));
        @string child = fmt.Sprintf("goroutine %d"u8, runtime_internal_test_package.Goid());
        if (!strings.Contains(stack, parent) || !strings.Contains(stack, child)) {
            t.Errorf("did not see parent (%s) and child (%s) IDs in stack, got %s", parent, child, stack);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
}

partial struct traceback {
    internal slice<ж<tbFrame>> frames;
    internal ж<tbFrame> createdBy; // no args
}

partial struct tbFrame {
    internal @string funcName;
    internal @string args;
    internal bool inlined;
    // elided is set to the number of frames elided, and the other fields are
    // set to the zero value.
    internal nint elided;
    internal nint off; // byte offset in the traceback text of this frame
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string missingSourceLineˢ => ref missingSourceLineˢᵇ;
private static readonly @string missingSourceLineˢᵇ = "missing source line"u8;
internal static ref readonly @string framesElidedˢ => ref framesElidedˢᵇ;
private static readonly @string framesElidedˢᵇ = @"^\.\.\.([0-9]+) frames elided\.\.\.$"u8;
internal static ref readonly @string unexpectedIndentˢ => ref unexpectedIndentˢᵇ;
private static readonly @string unexpectedIndentˢᵇ = "unexpected indent"u8;
internal static ref readonly @string missingˢ => ref missingˢᵇ;
private static readonly @string missingˢᵇ = "missing ("u8;

// parseTraceback parses a printed traceback to make it easier for tests to
// check the result.
internal static slice<ж<traceback>> parseTraceback(ж<testing.T> t, @string tb) {
    var tbsᴷ = new stackAppend<ж<traceback>>(moves: true);

    //lines := strings.Split(tb, "\n")
    //nLines := len(lines)
    ref var off = ref heap<nint>(0, out var Ꮡoff);
    nint lineNo = 0;
    [GoFunc("parseTraceback.func1")] void fatal(@string f, params ꓸꓸꓸany argsʗp) {
        var args = argsʗp;
        @string msg = fmt.Sprintf(f, args.ꓸꓸꓸ);
        t.Fatalf("%s (line %d):\n%s", msg, lineNo, tb);
    }
    var fatalʗ1 = fatal;
    [GoFunc("parseTraceback.func2")] ж<tbFrame> parseFrame(@string funcName, @string args) {
        // Consume file/line/etc
        if (!strings.HasPrefix(tb, "\t")) {
            fatalʗ1(missingSourceLineˢ);
        }
        (_, tb, _) = strings.Cut(tb, "\n");
        lineNo++;
        ref var inlined = ref heap<bool>(args == "..."u8, out var Ꮡinlined);
        return Ꮡ(new tbFrame(funcName: funcName, args: args, inlined: inlined, off: Ꮡoff.Value));
    }
    ж<Δregexp.Regexp> elidedRe = Δregexp.MustCompile(framesElidedˢ);
    slice<ж<traceback>> tbs = default;
    ж<traceback> cur = default;
    nint tbLen = len(tb);
    while (len(tb) > 0) {
        @string line = default;
        off = tbLen - len(tb);
        (line, tb, _) = strings.Cut(tb, "\n");
        lineNo++;
        switch (ᐧ) {
        case {} when strings.HasPrefix(line, goroutineˢ2): {
            cur = Ꮡ(new traceback());
            tbs = append(tbsᴷ, tbs, cur);
            break;
        }
        case {} when line == ""u8: {
            // Separator between goroutines
            cur = default;
            break;
        }
        case {} when line[0] is (byte)'\t': {
            fatal(unexpectedIndentˢ);
            break;
        }
        case {} when strings.HasPrefix(line, createdByˢ2): {
            @string funcName = line[(int)(len("created by "))..];
            cur.createdBy = parseFrame(funcName, ""u8);
            break;
        }
        case {} when strings.HasSuffix(line, ")"): {
            line = line.slice(0, len(line) - 1); // Trim trailing ")"
            var (funcName, args, found) = strings.Cut(line, "(");
            if (!found) {
                fatal(missingˢ);
            }
            var frame = parseFrame(funcName, args);
            cur.frames = append(cur.frames, frame);
            break;
        }
        case {} when elidedRe.MatchString(line): {
            // "...N frames elided..."
            var nStr = elidedRe.FindStringSubmatch(line);
            ref var n = ref heap<nint>(out var Ꮡn);
            (n, _) = strconv.Atoi(nStr[1]);
            var frame = Ꮡ(new tbFrame(elided: n));
            cur.frames = append(cur.frames, frame);
            break;
        }}
    }
    tbs = builtin.move2heap(tbsᴷ, tbs);
    return tbs;
}

// parseTraceback1 is like parseTraceback, but expects tb to contain exactly one
// goroutine.
internal static ж<traceback> parseTraceback1(ж<testing.T> t, @string tb) {
    var tbs = parseTraceback(t, tb);
    if (len(tbs) != 1) {
        t.Fatalf("want 1 goroutine, got %d:\n%s", len(tbs), tb);
    }
    return tbs[0];
}

//go:noinline
internal static partial nint testTracebackGenericFn<T>(slice<byte> buf) {
    return Δruntime.Stack(buf[..], false);
}

internal static partial nint testTracebackGenericFnInlined<T>(slice<byte> buf) {
    return Δruntime.Stack(buf[..], false);
}

partial struct testTracebackGenericTyp<P> {
    internal P x;
}

//go:noinline
internal static partial nint M⁔<P>(/*this*/ testTracebackGenericTyp<P> t, slice<byte> buf) {
    return Δruntime.Stack(buf[..], false);
}

internal static partial nint Inlined⁔<P>(/*this*/ testTracebackGenericTyp<P> t, slice<byte> buf) {
    return Δruntime.Stack(buf[..], false);
}

internal partial struct TestTracebackGeneric_tests /*dyn*/ {
    internal Func<slice<byte>, nint> fn;
    internal @string expect;
}

public static void TestTracebackGeneric(ж<testing.T> t) {
    if (flagQuick.Value) {
        t.Skip(quickˢ);
    }
    ref var x = ref heap(new testTracebackGenericTyp<nint>(), out var Ꮡx);
            var xʗ1 = x;

            var xʗ2 = x;
    var tests = new TestTracebackGeneric_tests[]{
        // function, not inlined
        new(
            testTracebackGenericFn<nint>,
            "testTracebackGenericFn[...]("
        ),
        // function, inlined
        new(
            [GoFunc("TestTracebackGeneric.func1")] (slice<byte> bufΔ1) => testTracebackGenericFnInlined<nint>(bufΔ1),
            "testTracebackGenericFnInlined[...]("
        ),
        // method, not inlined
        new(
            (slice<byte> p1) => xʗ1.M(p1),
            "testTracebackGenericTyp[...].M("
        ),
        // method, inlined
        new(
            [GoFunc("TestTracebackGeneric.func2")] (slice<byte> bufΔ2) => xʗ2.Inlined(bufΔ2),
            "testTracebackGenericTyp[...].Inlined("
        )
    }.slice();
    array<byte> buf = new(1000);
    foreach (var (_, test) in range(tests)) {
        nint n = test.fn(buf[..]);
        var got = buf.slice(0, n);
        if (!bytes.Contains(got, slice<byte>(test.expect))) {
            t.Errorf("traceback does not contain expected string: want %q, got\n%s", test.expect, got);
        }
        if (bytes.Contains(got, slice<byte>("shape"u8))) { // should not contain shape name
            t.Errorf("traceback contains shape name: got\n%s", got);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippedTestSanitizerˢ = (@string)"skipped test: sanitizer builds use cgo"u8;
internal static ref readonly @string setCgoTracebackNoCgoˢ => ref setCgoTracebackNoCgoˢᵇ;
private static readonly @string setCgoTracebackNoCgoˢᵇ = "SetCgoTracebackNoCgo"u8;

public static void TestSetCgoTracebackNoCgo(ж<testing.T> t) {
    if (asan.Enabled || msan.Enabled || race.Enabled) {
        t.Skip(skippedTestSanitizerˢ);
    }

    @string output = runTestProg(t, testprogˢ, setCgoTracebackNoCgoˢ);
    @string want = "OK\n";
    if (output != want) {
        t.Fatalf("want %s, got %s\n", want, output);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tracebacklabels1ˢ => ref tracebacklabels1ˢᵇ;
private static readonly @string tracebacklabels1ˢᵇ = "tracebacklabels=1"u8;
internal static ref readonly @string foobarˢ => ref foobarˢᵇ;
private static readonly @string foobarˢᵇ = "foobar"u8;
internal static ref readonly @string bazˢ => ref bazˢᵇ;
private static readonly @string bazˢᵇ = "baz"u8;
internal static ref readonly @string fizzleˢ => ref fizzleˢᵇ;
private static readonly @string fizzleˢᵇ = "fizzle"u8;
internal static ref readonly @string bitˢ => ref bitˢᵇ;
private static readonly @string bitˢᵇ = "bit"u8;
internal static ref readonly @string bazˢ2 => ref bazˢ2ᵇ;
private static readonly @string bazˢ2ᵇ = "baz\n"u8;
internal static ref readonly @string bItˢ => ref bItˢᵇ;
private static readonly @string bItˢᵇ = "b\u001bit"u8;
internal static ref readonly @string fooBaRˢ => ref fooBaRˢᵇ;
private static readonly @string fooBaRˢᵇ = "foo\"ba\x00r"u8;
internal static ref readonly @string foobaRˢ => ref foobaRˢᵇ;
private static readonly @string foobaRˢᵇ = "fooba\x00r"u8;
internal static ref readonly @string fizzLeˢ => ref fizzLeˢᵇ;
private static readonly @string fizzLeˢᵇ = "fizz\tle"u8;
internal static ref readonly @string boopˢ => ref boopˢᵇ;
private static readonly @string boopˢᵇ = "\U00045678boop"u8;
internal static ref readonly @string fizZlEˢ => ref fizZlEˢᵇ;
private static readonly @string fizZlEˢᵇ = "fiz\\zl\re"u8;

internal partial struct TestTracebackGoroutineLabels_type /*dyn*/ {
    internal pprof.LabelSet l;
    internal @string expTB;
}

public static void TestTracebackGoroutineLabels(ж<testing.T> t) {
    t.Setenv(godebugˢ, tracebacklabels1ˢ);
    foreach (var (_, vᴛ1) in range(slice<TestTracebackGoroutineLabels_type>([
        new(l: pprof.Labels(foobarˢ, bazˢ), expTB: @"{""foobar"": ""baz""}"),
        // Make sure the keys are sorted because the runtime/pprof package sorts for consistency
        new(l: pprof.Labels(foobarˢ, bazˢ, fizzleˢ, bitˢ), expTB: @"{""fizzle"": ""bit"", ""foobar"": ""baz""}"),
        // make sure newlines get escaped
        new(l: pprof.Labels(fizzleˢ, bitˢ, foobarˢ, bazˢ2), expTB: @"{""fizzle"": ""bit"", ""foobar"": ""baz\n""}"),
        // make sure null and escape bytes are properly escaped
        new(l: pprof.Labels(fizzleˢ, bItˢ, fooBaRˢ, bazˢ2), expTB: @"{""fizzle"": ""b\x1bit"", ""foo\""ba\x00r"": ""baz\n""}"),
        // verify that simple 16-bit unicode runes are escaped with \u, including a greek upper-case sigma and an arbitrary unicode character.
        new(l: pprof.Labels(fizzleˢ, "\u1234Σ", foobaRˢ, bazˢ2), expTB: @"{""fizzle"": ""\u1234\u03a3"", ""fooba\x00r"": ""baz\n""}"),
        // verify that 32-bit unicode runes are escaped with \U along with tabs
        new(l: pprof.Labels(fizzLeˢ, boopˢ, foobaRˢ, bazˢ2), expTB: @"{""fizz\tle"": ""\U00045678boop"", ""fooba\x00r"": ""baz\n""}"),
        // verify carriage returns and backslashes get escaped along with our nulls, newlines and a 32-bit unicode character
        new(l: pprof.Labels(fizZlEˢ, boopˢ, foobaRˢ, bazˢ2), expTB: @"{""fiz\\zl\re"": ""\U00045678boop"", ""fooba\x00r"": ""baz\n""}")
    ]))) {
        ref var tbl = ref heap(new TestTracebackGoroutineLabels_type(), out var Ꮡtbl);
        tbl = vᴛ1;

        var tblʗ1 = tbl;
        t.Run(tbl.expTB, [GoFunc("TestTracebackGoroutineLabels.func1")] (ж<testing.T> tΔ1) => {
            var tblʗ2 = tblʗ1;
            var verifyLabels = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackGoroutineLabels.func1.1")] () => {
                tΔ1.Helper();
                var buf = new slice<byte>((1 << 10));
                // We collect the stack only for this goroutine (by passing
                // false to runtime.Stack). We expect to see the parent's goroutine labels in the traceback.
                @string stack = (@string)(buf.slice(0, Δruntime.Stack(buf, false)));
                if (!strings.Contains(stack, "labels:"u8 + tblʗ2.expTB)) {
                    tΔ1.Errorf("failed to find goroutine labels with labels %s (as %s) got:\n%s\n---", tblʗ2.l, tblʗ2.expTB, stack);
                }
            };
            // Use a clean context so the testing package can add whatever goroutine labels it wants to the testing.T context.
            var lblCtx = pprof.WithLabels(context.Background(), tblʗ1.l);
            pprof.SetGoroutineLabels(lblCtx);
            ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
            // make sure the labels are visible in a child goroutine
            Ꮡwg.Go(verifyLabels);
            // and in this parent goroutine
            verifyLabels();
            Ꮡwg.Wait();
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string tracebacklabels0ˢ => ref tracebacklabels0ˢᵇ;
private static readonly @string tracebacklabels0ˢᵇ = "tracebacklabels=0"u8;
internal static ref readonly @string labelsˢ => ref labelsˢᵇ;
private static readonly @string labelsˢᵇ = "labels:"u8;

public static void TestTracebackGoroutineLabelsDisabledGODEBUG(ж<testing.T> t) {
    t.Setenv(godebugˢ, tracebacklabels0ˢ);
    ref var lbls = ref heap<pprof.LabelSet>(pprof.Labels(foobarˢ, bazˢ), out var Ꮡlbls);
    var lblsʗ1 = lbls;
    var verifyLabels = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestTracebackGoroutineLabelsDisabledGODEBUG.func1")] () => {
        t.Helper();
        var buf = new slice<byte>((1 << 10));
        // We collect the stack only for this goroutine (by passing
        // false to runtime.Stack).
        @string stack = (@string)(buf.slice(0, Δruntime.Stack(buf, false)));
        if (strings.Contains(stack, labelsˢ)) {
            t.Errorf("found goroutine labels with labels %s  got:\n%s\n---", lblsʗ1, stack);
        }
    };
    // Use a clean context so the testing package can add whatever goroutine labels it wants to the testing.T context.
    var lblCtx = pprof.WithLabels(context.Background(), lbls);
    pprof.SetGoroutineLabels(lblCtx);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    // make sure the labels are visible in a child goroutine
    Ꮡwg.Go(verifyLabels);
    // and in this parent goroutine
    verifyLabels();
    Ꮡwg.Wait();
}

} // end runtime_test_package
