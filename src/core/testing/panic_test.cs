// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using flag = flag_package;
using fmt = fmt_package;
using testenv = @internal.testenv_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using Δruntime = runtime_package;
using strings = strings_package;
using testing = testing_package;
using @internal;
using go.os;
using Δio = io_package;

partial class testing_test_package {

internal static ж<@string> testPanicTest = flag.String("test_panic_test", "", "TestPanic: indicates which test should panic");
internal static ж<bool> testPanicParallel = flag.Bool("test_panic_parallel", false, "TestPanic: run subtests in parallel");
internal static ж<bool> testPanicCleanup = flag.Bool("test_panic_cleanup", false, "TestPanic: indicates whether test should call Cleanup");
internal static ж<@string> testPanicCleanupPanic = flag.String("test_panic_cleanup_panic", "", "TestPanic: indicate whether test should call Cleanup function that panics");

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string testRunTestPanicHelperˢ => ref testRunTestPanicHelperˢᵇ;
private static readonly @string testRunTestPanicHelperˢᵇ = "-test.run=^TestPanicHelper$"u8;

internal partial struct TestPanic_testCases /*dyn*/ {
    internal @string desc;
    internal slice<@string> flags;
    internal @string want;
}

public static void TestPanic(ж<testing.T> t) {
    testenv.MustHaveExec(new testing_TжTB(t));

    var testCases = slice<TestPanic_testCases>([new(
        desc: "root test panics",
        flags: ["-test_panic_test=TestPanicHelper"],
        want: """

--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper

"""u8.Raw()
    ), new(
        desc: "subtest panics",
        flags: ["-test_panic_test=TestPanicHelper/1"],
        want: """

--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "subtest panics with cleanup",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "subtest panics with outer cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=outer"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper

"""u8.Raw()
    ), new(
        desc: "subtest panics with middle cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=middle"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "subtest panics with inner cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=inner"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "parallel subtest panics with cleanup",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_parallel"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "parallel subtest panics with outer cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=outer", "-test_panic_parallel"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper

"""u8.Raw()
    ), new(
        desc: "parallel subtest panics with middle cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=middle", "-test_panic_parallel"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    ), new(
        desc: "parallel subtest panics with inner cleanup panic",
        flags: ["-test_panic_test=TestPanicHelper/1", "-test_panic_cleanup", "-test_panic_cleanup_panic=inner", "-test_panic_parallel"],
        want: """

ran inner cleanup 1
ran middle cleanup 1
ran outer cleanup
--- FAIL: TestPanicHelper (N.NNs)
    panic_test.go:NNN: TestPanicHelper
    TestPanicHelper
    --- FAIL: TestPanicHelper/1 (N.NNs)
        panic_test.go:NNN: TestPanicHelper/1
        TestPanicHelper/1

"""u8.Raw()
    )
    ]);
    foreach (var (_, vᴛ1) in range(testCases)) {
        ref var tc = ref heap(new TestPanic_testCases(), out var Ꮡtc);
        tc = vᴛ1;

        var tcʗ1 = tc;
        t.Run(tc.desc, [GoFunc("TestPanic.func1")] (ж<testing.T> tΔ1) => {
            var cmd = exec.Command(testenv.Executable(new testing_TжTB(tΔ1)), testRunTestPanicHelperˢ);
            cmd.Args = appendꓸꓸꓸ(cmd.Args, tcʗ1.flags);
            cmd.Env = append(Δos.Environ(), (@string)"GO_WANT_HELPER_PROCESS=1");
            var (b, _) = cmd.CombinedOutput();
            @string got = (@string)b;
            @string want = strings.TrimSpace(tcʗ1.want);
            @string re = makeRegexp(want);
            var (ok, err) = Δregexp.MatchString(re, got); if (!ok || err != nil) {
                tΔ1.Errorf("output:\ngot:\n%s\nwant:\n%s", got, want);
            }
        });
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string nnnˢ => ref nnnˢᵇ;
private static readonly @string nnnˢᵇ = ":NNN:"u8;
private static ref readonly @string nNNsˢ => ref nNNsˢᵇ;
private static readonly @string nNNsˢᵇ = "N\\.NNs"u8;
private static ref readonly @string dDSˢ => ref dDSˢᵇ;
private static readonly @string dDSˢᵇ = @"\d*\.\d*s"u8;

internal static @string makeRegexp(@string s) {
    s = Δregexp.QuoteMeta(s);
    s = strings.ReplaceAll(s, nnnˢ, @":\d+:");
    s = strings.ReplaceAll(s, nNNsˢ, dDSˢ);
    return s;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object ranOuterCleanupˢ = (@string)"ran outer cleanup"u8;

public static void TestPanicHelper(ж<testing.T> t) {
    if (Δos.Getenv(goWantHelperProcessˢ) != "1"u8) {
        return;
    }
    t.Log(t.Name());
    t.Output().Write(slice<byte>(t.Name()));
    if (t.Name() == testPanicTest.Value) {
        throw panic("panic");
    }
    var exprᴛ1 = testPanicCleanupPanic.Value;
    switch (ᐧ) {
    case {} when exprᴛ1 == ""u8 || exprᴛ1 == "outer"u8 || exprᴛ1 == "middle"u8 || exprᴛ1 == "inner"u8: {
        break;
    }
    default: {
        t.Fatalf("bad -test_panic_cleanup_panic: %s", testPanicCleanupPanic.Value);
        break;
    }}
    t.Cleanup([GoFunc("TestPanicHelper.func1")] () => {
        fmt.Println(ranOuterCleanupˢ);
        if (testPanicCleanupPanic.Value == "outer"u8) {
            throw panic("outer cleanup");
        }
    });
    for (nint iᴛ1 = 0; iᴛ1 < 3; iᴛ1++) {
        var i = iᴛ1;
        t.Run(fmt.Sprintf("%v"u8, i), [GoFunc("TestPanicHelper.func2")] (ж<testing.T> tΔ1) => {
            var chosen = tΔ1.Name() == testPanicTest.Value;
            if (chosen && testPanicCleanup.Value) {
                tΔ1.Cleanup([GoFunc("TestPanicHelper.func2.1")] () => {
                    fmt.Printf("ran middle cleanup %d\n"u8, i);
                    if (testPanicCleanupPanic.Value == "middle"u8) {
                        throw panic("middle cleanup");
                    }
                });
            }
            if (chosen && testPanicParallel.Value) {
                tΔ1.Parallel();
            }
            tΔ1.Log(tΔ1.Name());
            tΔ1.Output().Write(slice<byte>(tΔ1.Name()));
            if (chosen) {
                if (testPanicCleanup.Value) {
                    tΔ1.Cleanup([GoFunc("TestPanicHelper.func2.2")] () => {
                        fmt.Printf("ran inner cleanup %d\n"u8, i);
                        if (testPanicCleanupPanic.Value == "inner"u8) {
                            throw panic("inner cleanup");
                        }
                    });
                }
                throw panic("panic");
            }
        });
    }
}

internal partial struct TestMorePanic_testCases /*dyn*/ {
    internal @string desc;
    internal slice<@string> flags;
    internal @string want;
}

public static void TestMorePanic(ж<testing.T> t) {
    testenv.MustHaveExec(new testing_TжTB(t));

    var testCases = slice<TestMorePanic_testCases>([
        new(
            desc: "Issue 48502: call runtime.Goexit in t.Cleanup after panic",
            flags: ["-test.run=^TestGoexitInCleanupAfterPanicHelper$"],
            want: """
panic: die
	panic: test executed panic(nil) or runtime.Goexit
"""u8.Raw()
        ),
        new(
            desc: "Issue 48515: call t.Run in t.Cleanup should trigger panic",
            flags: ["-test.run=^TestCallRunInCleanupHelper$"],
            want: @"panic: testing: t.Run called during t.Cleanup"
        )
    ]);

    foreach (var (_, tc) in range(testCases)) {
        var cmd = exec.Command(testenv.Executable(new testing_TжTB(t)), tc.flags.ꓸꓸꓸ);
        cmd.Env = append(Δos.Environ(), (@string)"GO_WANT_HELPER_PROCESS=1");
        var (b, _) = cmd.CombinedOutput();
        @string got = (@string)b;
        @string want = tc.want;
        @string re = makeRegexp(want);
        var (ok, err) = Δregexp.MatchString(re, got); if (!ok || err != nil) {
            t.Errorf("output:\ngot:\n%s\nwant:\n%s", got, want);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static ref readonly @string inCleanupˢ => ref inCleanupˢᵇ;
private static readonly @string inCleanupˢᵇ = "in-cleanup"u8;
private static readonly object mustNotBeExecutedˢ = (@string)"must not be executed"u8;

public static void TestCallRunInCleanupHelper(ж<testing.T> t) {
    if (Δos.Getenv(goWantHelperProcessˢ) != "1"u8) {
        return;
    }

    t.Cleanup([GoFunc("TestCallRunInCleanupHelper.func1")] () => {
        t.Run(inCleanupˢ, [GoFunc("TestCallRunInCleanupHelper.func1.1")] (ж<testing.T> tΔ1) => {
            tΔ1.Log(mustNotBeExecutedˢ);
        });
    });
}

public static void TestGoexitInCleanupAfterPanicHelper(ж<testing.T> t) {
    if (Δos.Getenv(goWantHelperProcessˢ) != "1"u8) {
        return;
    }

    t.Cleanup([GoFunc("TestGoexitInCleanupAfterPanicHelper.func1")] () => {
        Δruntime.Goexit();
    });
    t.Parallel();
    throw panic("die");
}

} // end testing_test_package
