global using test = go.github.com.stretchr.testify.suite_package.testᴛ1;

namespace go.github.com.stretchr.testify;

using flag = flag_package;
using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using regexp = regexp_package;
using debug = runtime.debug_package;
using strings = strings_package;
using sync = sync_package;
using testing = testing_package;
using time = time_package;
using Δassert = global::go.github.com.stretchr.testify.assert_package;
using require = global::go.github.com.stretchr.testify.require_package;
using global::go.github.com.stretchr.testify;
using io = io_package;
using runtime;

partial class suite_package {

internal static ж<@string> matchMethod = flag.String("testify.m", "", "regular expression to select tests of the testify suite to run");

partial struct Suite {
    /*embed*/ public ж<global::go.github.com.stretchr.testify.assert_package.Assertions> Assertions;
    internal sync.RWMutex mu;
    internal ж<require.Assertions> require;
    internal ж<testing.T> t;
    internal TestingSuite s;
}

internal static ж<testing.T> T⁔(/*this*/ ж<Suite> Ꮡsuite) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var suite = ref Ꮡsuite.DerefOrNull();

    Ꮡsuite.Ꮡmu.RLock();
    /* defer suite.mu.RUnlock() */ ᒐd1 = true;
    return suite.t;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡsuite.Ꮡmu.RUnlock(); ᒐ.Run(); } }

internal static void SetT⁔(/*this*/ ж<Suite> Ꮡsuite, ж<testing.T> Ꮡt) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var suite = ref Ꮡsuite.DerefOrNull();
    ref var t = ref Ꮡt.DerefOrNull();

    Ꮡsuite.Ꮡmu.Lock();
    /* defer suite.mu.Unlock() */ ᒐd1 = true;
    suite.t = Ꮡt;
    suite.Assertions = Δassert.New(new testing_Tжassert_TestingT(Ꮡt));
    suite.require = require.New(new testing_Tжrequire_TestingT(Ꮡt));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡsuite.Ꮡmu.Unlock(); ᒐ.Run(); } }

internal static void SetS⁔(/*this*/ ref Suite suite, TestingSuite s) {
    suite.s = s;
}

internal static ж<require.Assertions> Require⁔(/*this*/ ж<Suite> Ꮡsuite) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var suite = ref Ꮡsuite.DerefOrNull();

    Ꮡsuite.Ꮡmu.Lock();
    /* defer suite.mu.Unlock() */ ᒐd1 = true;
    if (suite.require == nil) {
        throw panic("'Require' must not be called before 'Run' or 'SetT'");
    }
    return suite.require;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡsuite.Ꮡmu.Unlock(); ᒐ.Run(); } }

internal static ж<Δassert.Assertions> Assert⁔(/*this*/ ж<Suite> Ꮡsuite) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var suite = ref Ꮡsuite.DerefOrNull();

    Ꮡsuite.Ꮡmu.Lock();
    /* defer suite.mu.Unlock() */ ᒐd1 = true;
    if (suite.Assertions == nil) {
        throw panic("'Assert' must not be called before 'Run' or 'SetT'");
    }
    return suite.Assertions;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡsuite.Ꮡmu.Unlock(); ᒐ.Run(); } }

internal static partial void recoverAndFailOnPanic(ж<testing.T> t) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    t.Helper();
    var r = recover(calledByDefer);
    failOnPanic(t, r);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void failOnPanic(ж<testing.T> t, any r) {
    t.Helper();
    if (r != nil) {
        t.Errorf("test panicked: %v\n%s", r, debug.Stack());
        t.FailNow();
    }
}

internal static bool Run⁔(/*this*/ ж<Suite> Ꮡsuite, @string name, Action subtest) {
    var oldT = Ꮡsuite.T();

    var oldTʗ1 = oldT;
    return oldT.Run(name, [GoFunc("(*Suite).Run.func1")] (ж<testing.T> t) => { GoFrame ᒐ = default; try {
        Ꮡsuite.SetT(t);
        defer(Ꮡsuite.SetT, oldTʗ1, ref ᒐ);

        defer(recoverAndFailOnPanic, t, ref ᒐ, recovers: true);

        if (Ꮡsuite.Value.s._<SetupSubTest>(out var setupSubTest)) {
            setupSubTest.SetupSubTest();
        }

        {
            var (tearDownSubTest, ok) = Ꮡsuite.Value.s._<TearDownSubTest>(ᐧ); if (ok) {
                defer(tearDownSubTest.TearDownSubTest, ref ᒐ);
            }
        }

        subtest();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

partial struct testᴛ1 /*dyn*/ {
    internal @string name;
    internal Action<ж<testing.T>> run;
}

public static void Run(ж<testing.T> t, TestingSuite suite) { GoFrame ᒐ = default; try {
    var testsᴷ = new stackAppend<test>();

    defer(recoverAndFailOnPanic, t, ref ᒐ, recovers: true);

    suite.SetT(t);
    suite.SetS(suite);

    ж<SuiteInformation> stats = default;
    if (suite._<WithStats>(out _)) {
        stats = newSuiteInformation();
    }

    slice<test> tests = default;
    var methodFinder = reflect.TypeOf(suite);
    @string suiteName = methodFinder.Elem().Name();

    ж<regexp.Regexp> matchMethodRE = default;
    if (matchMethod.Value != ""u8) {
        error err = default;
        (matchMethodRE, err) = regexp.Compile(matchMethod.Value);
        if (err != nil) {
            fmt.Fprintf(new os.FileжWriter(os.Stderr), "testify: invalid regexp for -m: %s\n"u8, err);
            os.Exit(1);
        }
    }

    for (nint i = 0; i < methodFinder.NumMethod(); i++) {
        ref var method = ref heap<reflect.Method>(methodFinder.Method(i), out var Ꮡmethod);

        if (!strings.HasPrefix(method.Name, "Test")) {
            continue;
        }
        if (matchMethodRE != nil && !matchMethodRE.MatchString(method.Name)) {
            continue;
        }
        if (method.Type.NumIn() > 1 || method.Type.NumOut() > 0) {
                var methodʗ1 = method;
            tests = append(testsᴷ, tests, new test(
                name: method.Name,
                run: [GoFunc("Run.func1")] (ж<testing.T> tΔ1) => {
                    tΔ1.Errorf(
                        "testify: suite method %q has invalid signature: expected no input or output parameters, method has %d input parameters and %d output parameters",
                        methodʗ1.Name, methodʗ1.Type.NumIn() - 1, methodʗ1.Type.NumOut());
                }
            ));
            continue;
        }
            var methodʗ2 = method;
            var methodFinderʗ1 = methodFinder;
            var statsʗ1 = stats;
        var test = new test(
            name: method.Name,
            run: [GoFunc("Run.func2")] (ж<testing.T> tΔ2) => { GoFrame ᒐ = default; try {
                var parentT = suite.T();
                suite.SetT(tΔ2);
                defer(recoverAndFailOnPanic, tΔ2, ref ᒐ, recovers: true);
                var methodʗ3 = methodʗ2;
                var parentTʗ1 = parentT;
                var statsʗ2 = statsʗ1;
                defer([GoFunc("Run.func2.1")] () => {
                    tΔ2.Helper();

                    var r = recover();

                    var evalᴛ1 = !tΔ2.Failed() && r == nil;
                    statsʗ2.end(methodʗ3.Name, evalᴛ1);

                    if (suite._<AfterTest>(out var afterTestSuite)) {
                        afterTestSuite.AfterTest(suiteName, methodʗ3.Name);
                    }

                    if (suite._<TearDownTestSuite>(out var tearDownTestSuite)) {
                        tearDownTestSuite.TearDownTest();
                    }

                    suite.SetT(parentTʗ1);
                    failOnPanic(tΔ2, r);
                }, ref ᒐ);

                statsʗ1.start(methodʗ2.Name);

                if (suite._<SetupTestSuite>(out var setupTestSuite)) {
                    setupTestSuite.SetupTest();
                }
                if (suite._<BeforeTest>(out var beforeTestSuite)) {
                    beforeTestSuite.BeforeTest(methodFinderʗ1.Elem().Name(), methodʗ2.Name);
                }

                methodʗ2.Func.Call(slice<reflect.Value>([reflect.ValueOf(suite)]));
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
        );
        tests = append(tests, test);
    }

    if (len(tests) == 0) {
        return;
    }

    if (stats != nil) {
        var evalᴛ2 = time.Now();
        stats.Start = evalᴛ2;
    }

    if (suite._<SetupAllSuite>(out var setupAllSuite)) {
        setupAllSuite.SetupSuite();
    }

    var statsʗ3 = stats;
    defer([GoFunc("Run.func3")] () => {
        var (tearDownAllSuite, ok) = suite._<TearDownAllSuite>(ᐧ); if (ok) {
            tearDownAllSuite.TearDownSuite();
        }

        var (suiteWithStats, measureStats) = suite._<WithStats>(ᐧ); if (measureStats) {
            var evalᴛ3 = time.Now();
            statsʗ3.End = evalᴛ3;
            suiteWithStats.HandleStats(suiteName, statsʗ3);
        }
    }, ref ᒐ);

    runTests(t, tests);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object warningNoTestsToRunˢ = (@string)"warning: no tests to run"u8;

internal static void runTests(ж<testing.T> t, slice<test> tests) {
    if (len(tests) == 0) {
        t.Log(warningNoTestsToRunˢ);
        return;
    }

    foreach (var (_, test) in range(tests)) {
        t.Run(test.name, test.run);
    }
}

} // end suite_package
