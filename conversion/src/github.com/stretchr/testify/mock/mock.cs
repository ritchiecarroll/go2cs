global using AnythingOfTypeArgument = go.github.com.stretchr.testify.mock_package.anythingOfTypeArgument;

namespace go.github.com.stretchr.testify;

using errors = errors_package;
using fmt = fmt_package;
using path = path_package;
using reflect = reflect_package;
using regexp = regexp_package;
using runtime = runtime_package;
using strings = strings_package;
using sync = sync_package;
using time = time_package;
using objx = global::go.github.com.stretchr.objx_package;
using Δassert = global::go.github.com.stretchr.testify.assert_package;
using difflib = global::go.github.com.stretchr.testify.@internal.difflib_package;
using spew = global::go.github.com.stretchr.testify.@internal.spew_package;
using global::go.github.com.stretchr;
using global::go.github.com.stretchr.testify;
using global::go.github.com.stretchr.testify.@internal;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸжCall = variadic<ж<mock_package.Call>>;

partial class mock_package {

internal static ж<regexp.Regexp> gccgoRE = regexp.MustCompile(@"\.pN\d+_");

partial interface TestingT :
    Δassert.TestingT
{
    void Logf(@string format, params ꓸꓸꓸany argsʗp);
    void FailNow();
}

partial struct Call {
    public ж<Mock> Parent;
    public @string Method;
    public Arguments Arguments;
    public Arguments ReturnArguments;
    internal slice<@string> callerInfo;
    public nint Repeatability;
    internal nint totalCalls;
    internal bool optional;
    public /*<-*/channel<time.Time> WaitFor = /*<-*/channel<time.Time>.RecvOnly;
    internal time.Duration waitTime;
    public Action<Arguments> RunFn;
    public ж<@string> PanicMsg;
    internal slice<ж<Call>> requires;
}

internal static ж<Call> newCall(ж<Mock> parent, @string methodName, slice<@string> callerInfo, Arguments methodArguments, Arguments returnArguments) {
    return Ꮡ(new Call(
        Parent: parent,
        Method: methodName,
        Arguments: methodArguments,
        ReturnArguments: returnArguments,
        callerInfo: callerInfo,
        Repeatability: 0,
        WaitFor: default,
        RunFn: default,
        PanicMsg: nil
    ));
}

internal static void lock⁔(/*this*/ ref Call c) {
    c.Parent.Ꮡmutex.Lock();
}

internal static void unlock⁔(/*this*/ ref Call c) {
    c.Parent.Ꮡmutex.Unlock();
}

internal static ж<Call> Return⁔(/*this*/ ж<Call> Ꮡc, params ꓸꓸꓸany returnArgumentsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var returnArguments = returnArgumentsʗp.slice();
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;

    c.ReturnArguments = returnArguments;

    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> Panic⁔(/*this*/ ж<Call> Ꮡc, @string msgʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();
    ref var msg = ref heap(msgʗp, out var Ꮡmsg);

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;

    c.PanicMsg = Ꮡmsg;

    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> Once⁔(/*this*/ ж<Call> Ꮡc) {
    return Ꮡc.Times(1);
}

internal static ж<Call> Twice⁔(/*this*/ ж<Call> Ꮡc) {
    return Ꮡc.Times(2);
}

internal static ж<Call> Times⁔(/*this*/ ж<Call> Ꮡc, nint i) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;
    c.Repeatability = i;
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> WaitUntil⁔(/*this*/ ж<Call> Ꮡc, /*<-*/channel<time.Time> w) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;
    c.WaitFor = w;
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> After⁔(/*this*/ ж<Call> Ꮡc, time.Duration d) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;
    c.waitTime = d;
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> Run⁔(/*this*/ ж<Call> Ꮡc, Action<Arguments> fn) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;
    c.RunFn = fn;
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static ж<Call> Maybe⁔(/*this*/ ж<Call> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;
    c.optional = true;
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

internal static partial ж<Call> On⁔(/*this*/ ref Call c, @string methodName, params ꓸꓸꓸany argumentsʗp) {
    var arguments = argumentsʗp;

    return c.Parent.On(methodName, arguments.ꓸꓸꓸ);
}

internal static ж<Call> Unset⁔(/*this*/ ж<Call> Ꮡc) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    ref var unlockOnce = ref heap(new sync.Once(), out var ᏑunlockOnce);

    foreach (var (_, arg) in range<any>(c.Arguments)) {
        var v = reflect.ValueOf(arg); if (v.Kind() == reflect.Func) {
            throw panic(fmt.Sprintf("cannot use Func in expectations. Use mock.AnythingOfType(\"%T\")"u8, arg));
        }
    }

    c.@lock();
    defer(ᏑunlockOnce.Do, Ꮡc.unlock, ref ᒐ);

    var foundMatchingCall = false;

    nint index = default;
    foreach (var (_, call) in range(c.Parent.ExpectedCalls)) {
        if (call.Method == c.Method) {
            var (_, diffCount) = call.Arguments.Diff(c.Arguments);
            if (diffCount == 0) {
                foundMatchingCall = true;
                continue;
            }
        }
        c.Parent.ExpectedCalls[index] = call;
        index++;
    }
    c.Parent.ExpectedCalls = c.Parent.ExpectedCalls.slice(0, index);

    if (!foundMatchingCall) {
        ᏑunlockOnce.Do(Ꮡc.unlock);
        var evalᴛ1 = callString(c.Method, c.Arguments, true);
        c.Parent.fail("\n\nmock: Could not find expected call\n-----------------------------\n\n%s\n\n",
            evalᴛ1);
    }

    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static ж<Call> NotBefore⁔(/*this*/ ж<Call> Ꮡc, params ꓸꓸꓸжCall callsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var calls = callsʗp.sslice();
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock();
    /* defer c.unlock() */ ᒐd1 = true;

    foreach (var (_, call) in range(calls)) {
        if (call.Parent == nil) {
            throw panic("not before calls must be created with Mock.On()");
        }
    }

    c.requires = appendꓸꓸꓸ(c.requires, calls);
    return Ꮡc;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().unlock(); ᒐ.Run(); } }

public static void InOrder(params ꓸꓸꓸжCall callsʗp) {
    var calls = callsʗp.sslice();

    for (nint i = 1; i < len(calls); i++) {
        calls[i].NotBefore(calls[i - 1]);
    }
}

partial struct Mock {
    public slice<ж<Call>> ExpectedCalls;
    public slice<Call> Calls;
    internal TestingT test;
    internal objx.Map testData;
    internal sync.Mutex mutex;
}

internal static @string String⁔(/*this*/ ж<Mock> Ꮡm) {
    return fmt.Sprintf("%[1]T<%[1]p>"u8, Ꮡm.OrTypedNil());
}

internal static objx.Map TestData⁔(/*this*/ ref Mock m) {
    if (m.testData == nil) {
        m.testData = new objx.Map(0);
    }

    return m.testData;
}

internal static void Test⁔(/*this*/ ж<Mock> Ꮡm, TestingT t) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var m = ref Ꮡm.DerefOrNull();

    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;
    m.test = t;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static void fail⁔(/*this*/ ж<Mock> Ꮡm, @string format, params ꓸꓸꓸany argsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var args = argsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();

    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;

    if (m.test == nil) {
        throw panic(fmt.Sprintf(format, args.ꓸꓸꓸ));
    }
    m.test.Errorf(format, args.ꓸꓸꓸ);
    m.test.FailNow();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static ж<Call> On⁔(/*this*/ ж<Mock> Ꮡm, @string methodName, params ꓸꓸꓸany argumentsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var arguments = argumentsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();

    foreach (var (_, arg) in range(arguments)) {
        var v = reflect.ValueOf(arg); if (v.Kind() == reflect.Func) {
            throw panic(fmt.Sprintf("cannot use Func in expectations. Use mock.AnythingOfType(\"%T\")"u8, arg));
        }
    }

    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;

    var c = newCall(Ꮡm, methodName, Δassert.CallerInfo(), arguments, new slice<any>(0));
    m.ExpectedCalls = append(m.ExpectedCalls, c);
    return c;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static (nint, ж<Call>) findExpectedCall⁔(/*this*/ ref Mock m, @string method, params ꓸꓸꓸany argumentsʗp) {
    var arguments = argumentsʗp.slice();

    ж<Call> expectedCall = default;

    foreach (var (i, call) in range(m.ExpectedCalls)) {
        if (call.Method == method) {
            var (_, diffCount) = call.Arguments.Diff(arguments);
            if (diffCount == 0) {
                expectedCall = call;
                if (call.Repeatability > -1) {
                    return (i, call);
                }
            }
        }
    }

    return (-1, expectedCall);
}

partial struct matchCandidate {
    internal ж<Call> call;
    internal @string mismatch;
    internal nint diffCount;
}

internal static bool isBetterMatchThan⁔(/*this*/ matchCandidate c, matchCandidate other) {
    if (c.call == nil) {
        return false;
    }
    if (other.call == nil) {
        return true;
    }

    if (c.diffCount > other.diffCount) {
        return false;
    }
    if (c.diffCount < other.diffCount) {
        return true;
    }

    if (c.call.Repeatability > 0 && other.call.Repeatability <= 0) {
        return true;
    }
    return false;
}

internal static (ж<Call>, @string) findClosestCall⁔(/*this*/ ref Mock m, @string method, params ꓸꓸꓸany argumentsʗp) {
    var arguments = argumentsʗp.slice();

    matchCandidate bestMatch = default;

    foreach (var (_, call) in range(m.expectedCalls())) {
        if (call.Method == method) {
            var (errInfo, tempDiffCount) = call.Arguments.Diff(arguments);
            var tempCandidate = new matchCandidate(
                call: call,
                mismatch: errInfo,
                diffCount: tempDiffCount
            );
            if (tempCandidate.isBetterMatchThan(bestMatch)) {
                bestMatch = tempCandidate;
            }
        }
    }

    return (bestMatch.call, bestMatch.mismatch);
}

internal static @string callString(@string method, Arguments arguments, bool includeArgumentValues) {
    var argValsᴷ = new stackAppend<@string>();

    @string argValsString = default;
    if (includeArgumentValues) {
        slice<@string> argVals = default;
        foreach (var (argIndex, arg) in range<any>(arguments)) {
            var (_, ok) = arg._<ж<FunctionalOptionsArgument>>(ᐧ); if (ok) {
                argVals = append(argValsᴷ, argVals, fmt.Sprintf("%d: %s"u8, argIndex, arg));
                continue;
            }
            argVals = append(argVals, fmt.Sprintf("%d: %#v"u8, argIndex, arg));
        }
        argValsString = fmt.Sprintf("\n\t\t%s"u8, strings.Join(argVals, "\n\t\t"));
    }

    return fmt.Sprintf("%s(%s)%s"u8, method, arguments.String(), argValsString);
}

internal static partial Arguments Called⁔(/*this*/ ж<Mock> Ꮡm, params ꓸꓸꓸany argumentsʗp) {
    var arguments = argumentsʗp;

    var (pc, _, _, ok) = runtime.Caller(1);
    if (!ok) {
        throw panic("Couldn't get the caller information");
    }
    @string functionPath = runtime.FuncForPC(pc).Name();
    if (gccgoRE.MatchString(functionPath)) {
        functionPath = gccgoRE.Split(functionPath, -1)[0];
    }
    var parts = strings.Split(functionPath, ".");
    @string functionName = parts[len(parts) - 1];
    return Ꮡm.MethodCalled(functionName, arguments.ꓸꓸꓸ);
}

internal static Arguments MethodCalled⁔(/*this*/ ж<Mock> Ꮡm, @string methodName, params ꓸꓸꓸany argumentsʗp) {
    var arguments = argumentsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();

    m.mutex.Lock();
    var (found, call) = m.findExpectedCall(methodName, arguments.ꓸꓸꓸ);

    if (found < 0) {
        if (call != nil) {
            m.mutex.Unlock();
            var evalᴛ1 = callString(methodName, arguments, true);
            var evalᴛ2 = Δassert.CallerInfo();
            Ꮡm.fail("\nassert: mock: The method has been called over %d times.\n\tEither do one more Mock.On(%#v).Return(...), or remove extra call.\n\tThis call was unexpected:\n\t\t%s\n\tat: %s", call.totalCalls, methodName, evalᴛ1, evalᴛ2);
        }
        var (closestCall, mismatch) = m.findClosestCall(methodName, arguments.ꓸꓸꓸ);
        m.mutex.Unlock();

        if (closestCall != nil) {
            Ꮡm.fail("\n\nmock: Unexpected Method Call\n-----------------------------\n\n%s\n\nThe closest call I have is: \n\n%s\n\n%s\nDiff: %s\nat: %s\n",
                callString(methodName, arguments, true),
                callString(methodName, closestCall.Arguments, true),
                diffArguments(closestCall.Arguments, arguments),
                strings.TrimSpace(mismatch),
                Δassert.CallerInfo());
        } else {
            Ꮡm.fail("\nassert: mock: I don't know what to return because the method call was unexpected.\n\tEither do Mock.On(%#v).Return(...) first, or remove the %s() call.\n\tThis method was unexpected:\n\t\t%s\n\tat: %s", methodName, methodName, callString(methodName, arguments, true), Δassert.CallerInfo());
        }
    }

    {
        ref var requirement = ref heap<ж<Call>>(out var Ꮡrequirement);
        foreach (var (_, vᴛ1) in range(call.requires)) {
            requirement = vᴛ1;

            {
                var (satisfied, _) = requirement.Parent.checkExpectation(requirement); if (!satisfied) {
                    m.mutex.Unlock();
                        var callʗ1 = call;
                    Ꮡm.fail("mock: Unexpected Method Call\n-----------------------------\n\n%s\n\nMust not be called before%s:\n\n%s",
                        callString(call.Method, call.Arguments, true),
                        func([GoFunc("(*Mock).MethodCalled.func1")] @string () => {
                            @string s = default;
                            if (Ꮡrequirement.ValueSlot.totalCalls > 0) {
                                s = " another call of";
                            }
                            if (callʗ1.Parent != Ꮡrequirement.ValueSlot.Parent) {
                                s += " method from another mock instance"u8;
                            }
                            return s;
                        })(),
                        callString(requirement.Method, requirement.Arguments, true));
                }
            }
        }
    }

    if (call.Repeatability == 1) {
        call.Repeatability = -1;
    } else if (call.Repeatability > 1) {
        call.Repeatability--;
    }
    call.totalCalls++;

    var evalᴛ3 = Δassert.CallerInfo();
    var evalᴛ4 = newCall(Ꮡm, methodName, evalᴛ3, arguments, call.ReturnArguments);
    m.Calls = append(m.Calls, evalᴛ4.Value);
    m.mutex.Unlock();

    if (call.WaitFor != nil) {
        ᐸꟷ(call.WaitFor);
    } else {
        time.Sleep(call.waitTime);
    }

    m.mutex.Lock();
    var panicMsg = call.PanicMsg;
    m.mutex.Unlock();
    if (panicMsg != nil) {
        throw panic(panicMsg.Value);
    }

    m.mutex.Lock();
    var runFn = call.RunFn;
    m.mutex.Unlock();

    if (runFn != nil) {
        runFn(arguments);
    }

    m.mutex.Lock();
    var returnArgs = call.ReturnArguments;
    m.mutex.Unlock();

    return returnArgs;
}

partial interface assertExpectationiser {
    bool AssertExpectations(TestingT _);
}

public static bool AssertExpectationsForObjects(TestingT t, params ꓸꓸꓸany testObjectsʗp) {
    var testObjects = testObjectsʗp.sslice();

    if (t._<tHelper>(out var h)) {
        h.Helper();
    }
    foreach (var (_, obj) in range(testObjects)) {
        var (m, ok) = obj._<assertExpectationiser>(ᐧ);
        if (!ok) {
            t.Errorf("Invalid test object type %T. Expected reference to a mock.Mock, eg: 'AssertExpectationsForObjects(t, myMock)' or 'AssertExpectationsForObjects(t, &myMock.Mock)'", obj);
            continue;
        }
        if (!m.AssertExpectations(t)) {
            t.Logf("Expectations didn't match for Mock: %+v", reflect.TypeOf(m));
            return false;
        }
    }
    return true;
}

internal partial interface AssertExpectations_type /*dyn*/ {
    bool Skipped();
}

internal static bool AssertExpectations⁔(/*this*/ ж<Mock> Ꮡm, TestingT t) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var m = ref Ꮡm.DerefOrNull();

    var (s, ok) = t._<AssertExpectations_type>(ᐧ); if (ok && s.Skipped()) {
        return true;
    }
    if (t._<tHelper>(out var h)) {
        h.Helper();
    }

    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;
    nint failedExpectations = default;

    var expectedCalls = m.expectedCalls();
    foreach (var (_, expectedCall) in range(expectedCalls)) {
        var (satisfied, reason) = m.checkExpectation(expectedCall);
        if (!satisfied) {
            failedExpectations++;
            t.Logf(reason);
        }
    }

    if (failedExpectations != 0) {
        t.Errorf("FAIL: %d out of %d expectation(s) were met.\n\tThe code you are testing needs to make %d more call(s).\n\tat: %s", len(expectedCalls) - failedExpectations, len(expectedCalls), failedExpectations, Δassert.CallerInfo());
    }

    return failedExpectations == 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static (bool, @string) checkExpectation⁔(/*this*/ ref Mock m, ж<Call> Ꮡcall) {
    ref var call = ref Ꮡcall.DerefOrNull();

    if (!call.optional && !m.methodWasCalled(call.Method, call.Arguments) && call.totalCalls == 0) {
        var evalᴛ1 = call.Arguments.String();
        return (false, fmt.Sprintf("FAIL:\t%s(%s)\n\t\tat: %s"u8, call.Method, evalᴛ1, call.callerInfo));
    }
    if (call.Repeatability > 0) {
        var evalᴛ2 = call.Arguments.String();
        return (false, fmt.Sprintf("FAIL:\t%s(%s)\n\t\tat: %s"u8, call.Method, evalᴛ2, call.callerInfo));
    }
    var evalᴛ3 = call.Arguments.String();
    return (true, fmt.Sprintf("PASS:\t%s(%s)"u8, call.Method, evalᴛ3));
}

internal static bool AssertNumberOfCalls⁔(/*this*/ ж<Mock> Ꮡm, TestingT t, @string methodName, nint expectedCalls) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var m = ref Ꮡm.DerefOrNull();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;
    nint actualCalls = default;
    foreach (var (_, call) in range(m.calls())) {
        if (call.Method == methodName) {
            actualCalls++;
        }
    }
    return Δassert.Equal(t, expectedCalls, actualCalls, fmt.Sprintf("Expected number of calls (%d) of method %s does not match the actual number of calls (%d)."u8, expectedCalls, methodName, actualCalls));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static bool AssertCalled⁔(/*this*/ ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var arguments = argumentsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();
    var calledWithArgsᴷ = new stackAppend<@string>();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;
    if (!m.methodWasCalled(methodName, arguments)) {
        slice<@string> calledWithArgs = default;
        foreach (var (_, call) in range(m.calls())) {
            calledWithArgs = append(calledWithArgsᴷ, calledWithArgs, fmt.Sprintf("%v"u8, call.Arguments));
        }
        if (len(calledWithArgs) == 0) {
            return Δassert.Fail(t, "Should have called with given arguments",
                fmt.Sprintf("Expected %q to have been called with:\n%v\nbut no actual calls happened"u8, methodName, arguments));
        }
        return Δassert.Fail(t, "Should have called with given arguments",
            fmt.Sprintf("Expected %q to have been called with:\n%v\nbut actual calls were:\n        %v"u8, methodName, arguments, strings.Join(calledWithArgs, "\n")));
    }
    return true;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static bool AssertNotCalled⁔(/*this*/ ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var arguments = argumentsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;
    if (m.methodWasCalled(methodName, arguments)) {
        return Δassert.Fail(t, "Should not have called with given arguments",
            fmt.Sprintf("Expected %q to not have been called with:\n%v\nbut actually it was."u8, methodName, arguments));
    }
    return true;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static bool IsMethodCallable⁔(/*this*/ ж<Mock> Ꮡm, TestingT t, @string methodName, params ꓸꓸꓸany argumentsʗp) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    var arguments = argumentsʗp.slice();
    ref var m = ref Ꮡm.DerefOrNull();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    m.mutex.Lock();
    /* defer m.mutex.Unlock() */ ᒐd1 = true;

    foreach (var (_, v) in range(m.ExpectedCalls)) {
        if (v.Method != methodName) {
            continue;
        }
        if (len(arguments) != len(v.Arguments)) {
            continue;
        }
        if (v.Repeatability < v.totalCalls) {
            continue;
        }
        if (isArgsEqual(v.Arguments, arguments)) {
            return true;
        }
    }
    return false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡm.DerefOrNull().mutex.Unlock(); ᒐ.Run(); } }

internal static bool isArgsEqual(Arguments expected, slice<any> args) {
    if (len(expected) != len(args)) {
        return false;
    }
    foreach (var (i, v) in range(args)) {
        if (!reflect.DeepEqual(expected[i], v)) {
            return false;
        }
    }
    return true;
}

internal static bool methodWasCalled⁔(/*this*/ ref Mock m, @string methodName, slice<any> expected) {
    foreach (var (_, call) in range(m.calls())) {
        if (call.Method == methodName) {
            var (_, differences) = ((Arguments)expected).Diff(call.Arguments);

            if (differences == 0) {
                return true;
            }
        }
    }
    return false;
}

internal static slice<ж<Call>> expectedCalls⁔(/*this*/ ref Mock m) {
    return appendꓸꓸꓸ(slice<ж<Call>>([]), m.ExpectedCalls);
}

internal static slice<Call> calls⁔(/*this*/ ref Mock m) {
    return appendꓸꓸꓸ(slice<Call>([]), m.Calls);
}

partial struct Arguments /*[]any*/;

public static readonly @string Anything = "mock.Anything"u8;

public partial struct anythingOfTypeArgument /*@string*/;

public static AnythingOfTypeArgument AnythingOfType(@string t) {
    return (anythingOfTypeArgument)t;
}

partial struct IsTypeArgument {
    internal reflect.Type t;
}

public static ж<IsTypeArgument> IsType(any t) {
    return Ꮡ(new IsTypeArgument(t: reflect.TypeOf(t)));
}

partial struct FunctionalOptionsArgument {
    internal slice<any> values;
}

internal static partial @string String⁔(/*this*/ ref FunctionalOptionsArgument f) {
    @string name = default;
    if (len(f.values) > 0) {
        name = "[]"u8 + reflect.TypeOf(f.values[0]).String();
    }

    return strings.Replace(fmt.Sprintf("%#v"u8, (any)(f.values)), "[]interface {}", name, 1);
}

public static ж<FunctionalOptionsArgument> FunctionalOptions(params ꓸꓸꓸany valuesʗp) {
    var values = valuesʗp.slice();

    return Ꮡ(new FunctionalOptionsArgument(
        values: values
    ));
}

public partial struct argumentMatcher {
    internal reflect.Value fn;
}

internal static bool Matches⁔(/*this*/ argumentMatcher f, any argument) {
    var expectType = f.fn.Type().In(0);
    var expectTypeNilSupported = false;
    switch (expectType.Kind()) {
    case var ᴛ when ᴛ == reflect.Interface || ᴛ == reflect.Chan || ᴛ == reflect.Func || ᴛ == reflect.Map || ᴛ == reflect.Slice || ᴛ == reflect.Ptr: {
        expectTypeNilSupported = true;
        break;
    }}

    var argType = reflect.TypeOf(argument);
    reflect.Value arg = new(nil);
    if (argType == nil) {
        arg = reflect.New(expectType).Elem();
    } else {
        arg = reflect.ValueOf(argument);
    }

    if (argType == nil && !expectTypeNilSupported) {
        throw panic(errors.New("attempting to call matcher with nil for non-nil expected type"));
    }
    if (argType == nil || argType.AssignableTo(expectType)) {
        var result = f.fn.Call([arg]);
        return result[0].Bool();
    }
    return false;
}

internal static partial @string String⁔(/*this*/ argumentMatcher f) {
    return fmt.Sprintf("func(%s) bool"u8, f.fn.Type().In(0).String());
}

public static partial argumentMatcher MatchedBy(any fn) {
    var fnType = reflect.TypeOf(fn);

    if (fnType.Kind() != reflect.Func) {
        throw panic(fmt.Sprintf("assert: arguments: %s is not a func"u8, fn));
    }
    if (fnType.NumIn() != 1) {
        throw panic(fmt.Sprintf("assert: arguments: %s does not take exactly one argument"u8, fn));
    }
    if (fnType.NumOut() != 1 || fnType.Out(0).Kind() != reflect.Bool) {
        throw panic(fmt.Sprintf("assert: arguments: %s does not return a bool"u8, fn));
    }

    return new argumentMatcher(fn: reflect.ValueOf(fn));
}

internal static any Get⁔(/*this*/ Arguments args, nint index) {
    if (index + 1 > len(args)) {
        throw panic(fmt.Sprintf("assert: arguments: Cannot call Get(%d) because there are %d argument(s)."u8, index, len(args)));
    }
    return args[index];
}

internal static bool Is⁔(/*this*/ Arguments args, params ꓸꓸꓸany objectsʗp) {
    var objects = objectsʗp.sslice();

    foreach (var (i, obj) in range<any>(args)) {
        if (!AreEqual(obj, objects[i])) {
            return false;
        }
    }
    return true;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object missingˢ = (@string)"(Missing)"u8;

internal static (@string, nint) Diff⁔(/*this*/ Arguments args, slice<any> objects) {
    @string output = "\n";
    nint differences = default;

    nint maxArgCount = len(args);
    if (len(objects) > maxArgCount) {
        maxArgCount = len(objects);
    }

    for (nint i = 0; i < maxArgCount; i++) {
        ref var actual = ref heap<any>(out var Ꮡactual);
        any expected = default;
        @string actualFmt = default, expectedFmt = default;

        if (len(objects) <= i) {
            actual = missingˢ;
            actualFmt = "(Missing)";
        } else {
            actual = objects[i];
            actualFmt = fmt.Sprintf("(%[1]T=%[1]v)"u8, actual);
        }

        if (len(args) <= i) {
            expected = missingˢ;
            expectedFmt = "(Missing)";
        } else {
            expected = args[i];
            expectedFmt = fmt.Sprintf("(%[1]T=%[1]v)"u8, expected);
        }

        {
            ref var matcher = ref heap<argumentMatcher>(out var Ꮡmatcher);
            (matcher, var ok) = expected._<argumentMatcher>(ᐧ); if (ok) {
                bool matches = default;
                var matcherʗ1 = matcher;
                func([GoFunc("Arguments.Diff.func1")] () => { GoFrame ᒐ = default; try {
                    defer([GoFunc("Arguments.Diff.func1.1")] () => {
                        var r = recover(); if (r != nil) {
                            actualFmt = fmt.Sprintf("panic in argument matcher: %v"u8, r);
                        }
                    }, ref ᒐ);
                    matches = matcherʗ1.Matches(Ꮡactual.ValueSlot);
                } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
                if (matches) {
                    output = fmt.Sprintf("%s\t%d: PASS:  %s matched by %s\n"u8, output, i, actualFmt, matcher);
                } else {
                    differences++;
                    output = fmt.Sprintf("%s\t%d: FAIL:  %s not matched by %s\n"u8, output, i, actualFmt, matcher);
                }
            } else {
                switch (expected.type()) {
                case anythingOfTypeArgument expectedΔ1: {
                    if (reflect.TypeOf(actual).Name() != ((@string)expectedΔ1) && reflect.TypeOf(actual).String() != ((@string)expectedΔ1)) {
                        differences++;
                        output = fmt.Sprintf("%s\t%d: FAIL:  type %s != type %s - %s\n"u8, output, i, expectedΔ1, reflect.TypeOf(actual).Name(), actualFmt);
                    }
                    break;
                }
                case ж<IsTypeArgument> expectedΔ1: {
                    var actualT = reflect.TypeOf(actual);
                    if (!AreEqual(actualT, expectedΔ1.t)) {
                        differences++;
                        output = fmt.Sprintf("%s\t%d: FAIL:  type %s != type %s - %s\n"u8, output, i, safeTypeName(expectedΔ1.t), safeTypeName(actualT), actualFmt);
                    }
                    break;
                }
                case ж<FunctionalOptionsArgument> expectedΔ1: {
                    @string name = default;
                    if (len(expectedΔ1.values) > 0) {
                        name = "[]"u8 + reflect.TypeOf(expectedΔ1.values[0]).String();
                    }

                    @string tName = "[]interface{}";
                    if (name != reflect.TypeOf(actual).String() && len(expectedΔ1.values) != 0) {
                        differences++;
                        output = fmt.Sprintf("%s\t%d: FAIL:  type %s != type %s - %s\n"u8, output, i, tName, reflect.TypeOf(actual).Name(), actualFmt);
                    } else {
                        var (ef, af) = assertOpts(expectedΔ1.values, actual); if (ef == ""u8 && af == ""u8) {
                            output = fmt.Sprintf("%s\t%d: PASS:  %s == %s\n"u8, output, i, tName, tName);
                        } else {
                            differences++;
                            output = fmt.Sprintf("%s\t%d: FAIL:  %s != %s\n"u8, output, i, af, ef);
                        }
                    }
                    break;
                }
                default: {
                    var expectedΔ1 = expected;
                    if (Δassert.ObjectsAreEqual(expectedΔ1, Anything) || Δassert.ObjectsAreEqual(actual, Anything) || Δassert.ObjectsAreEqual(actual, expectedΔ1)) {
                        output = fmt.Sprintf("%s\t%d: PASS:  %s == %s\n"u8, output, i, actualFmt, expectedFmt);
                    } else {
                        differences++;
                        output = fmt.Sprintf("%s\t%d: FAIL:  %s != %s\n"u8, output, i, actualFmt, expectedFmt);
                    }
                    break;
                }}
            }
        }
    }

    if (differences == 0) {
        return ("No differences.", differences);
    }

    return (output, differences);
}

internal static partial bool Assert⁔(/*this*/ Arguments args, TestingT t, params ꓸꓸꓸany objectsʗp) {
    var objects = objectsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (diff, diffCount) = args.Diff(objects);

    if (diffCount == 0) {
        return true;
    }

    t.Logf(diff);
    t.Errorf("%sArguments do not match.", Δassert.CallerInfo());

    return false;
}

internal static @string String⁔(/*this*/ Arguments args, params ꓸꓸꓸnint indexOrNilʗp) {
    var indexOrNil = indexOrNilʗp.sslice();
    var argsStrᴷ = new stackAppend<@string>();

    if (len(indexOrNil) == 0) {
        slice<@string> argsStr = default;
        foreach (var (_, arg) in range<any>(args)) {
            argsStr = append(argsStrᴷ, argsStr, fmt.Sprintf("%T"u8, arg));
        }
        return strings.Join(argsStr, ",");
    } else if (len(indexOrNil) == 1) {
        nint index = indexOrNil[0];
        @string s = default;
        bool ok = default;
        (s, ok) = args.Get(index)._<@string>(ᐧ); if (!ok) {
            throw panic(fmt.Sprintf("assert: arguments: String(%d) failed because object wasn't correct type: %s"u8, index, args.Get(index)));
        }
        return s;
    }

    throw panic(fmt.Sprintf("assert: arguments: Wrong number of arguments passed to String.  Must be 0 or 1, not %d"u8, len(indexOrNil)));
}

internal static nint Int⁔(/*this*/ Arguments args, nint index) {
    nint s = default;
    bool ok = default;
    (s, ok) = args.Get(index)._<nint>(ᐧ); if (!ok) {
        throw panic(fmt.Sprintf("assert: arguments: Int(%d) failed because object wasn't correct type: %v"u8, index, args.Get(index)));
    }
    return s;
}

internal static error Error⁔(/*this*/ Arguments args, nint index) {
    var obj = args.Get(index);
    error s = default;
    bool ok = default;
    if (obj == nil) {
        return default;
    }
    (s, ok) = obj._<error>(ᐧ); if (!ok) {
        throw panic(fmt.Sprintf("assert: arguments: Error(%d) failed because object wasn't correct type: %v"u8, index, obj));
    }
    return s;
}

internal static bool Bool⁔(/*this*/ Arguments args, nint index) {
    bool s = default;
    bool ok = default;
    (s, ok) = args.Get(index)._<bool>(ᐧ); if (!ok) {
        throw panic(fmt.Sprintf("assert: arguments: Bool(%d) failed because object wasn't correct type: %v"u8, index, args.Get(index)));
    }
    return s;
}

internal static partial @string safeTypeName(reflect.Type t) {
    if (t == nil) {
        return "<nil>";
    }
    return t.Name();
}

internal static partial (reflect.Type, reflect.Kind) typeAndKind(any v) {
    var t = reflect.TypeOf(v);
    reflect.Kind k = t.Kind();

    if (k == reflect.Ptr) {
        t = t.Elem();
        k = t.Kind();
    }
    return (t, k);
}

internal static @string diffArguments(Arguments expected, Arguments actual) {
    if (len(expected) != len(actual)) {
        return fmt.Sprintf("Provided %v arguments, mocked for %v arguments"u8, len(expected), len(actual));
    }

    foreach (var x in range(len(expected))) {
        @string diffString = diff(expected[x], actual[x]); if (diffString != ""u8) {
            return fmt.Sprintf("Difference found in argument %v:\n\n%s"u8, x, diffString);
        }
    }

    return "";
}

internal static @string diff(any expected, any actual) {
    if (expected == nil || actual == nil) {
        return "";
    }

    var (et, ek) = typeAndKind(expected);
    var (at, _) = typeAndKind(actual);

    if (!AreEqual(et, at)) {
        return "";
    }

    if (ek != reflect.Struct && ek != reflect.Map && ek != reflect.Slice && ek != reflect.Array) {
        return "";
    }

    @string e = ᏑspewConfig.Sdump(expected);
    @string a = ᏑspewConfig.Sdump(actual);

    var (diff, _) = difflib.GetUnifiedDiffString(new difflib.UnifiedDiff(
        A: difflib.SplitLines(e),
        B: difflib.SplitLines(a),
        FromFile: "Expected",
        FromDate: "",
        ToFile: "Actual",
        ToDate: "",
        Context: 1
    ));

    return diff;
}

internal static readonly ж<spew.ConfigState> ᏑspewConfig = new StaticBox<spew.ConfigState>(new spew.ConfigState(
    Indent: " ",
    DisablePointerAddresses: true,
    DisableCapacities: true,
    SortKeys: true
));
internal static ref spew.ConfigState spewConfig => ref ((StaticBox<spew.ConfigState>)ᏑspewConfig).ValueSlot;

partial interface tHelper {
    void Helper();
}

internal static (@string expectedFmt, @string actualFmt) assertOpts(any expected, any actual) {
    @string expectedFmt = default;
    @string actualFmt = default;
    var expectedFuncsᴷ = new stackAppend<ж<runtime.Func>>();
    var actualFuncsᴷ = new stackAppend<ж<runtime.Func>>();
    var expectedValuesᴷ = new stackAppend<reflect.Value>();
    var actualValuesᴷ = new stackAppend<reflect.Value>();

    var expectedOpts = reflect.ValueOf(expected);
    var actualOpts = reflect.ValueOf(actual);

    slice<ж<runtime.Func>> expectedFuncs = default;
    slice<@string> expectedNames = default;
    for (nint i = 0; i < expectedOpts.Len(); i++) {
        var f = runtimeFunc(expectedOpts.Index(i).Interface());
        expectedFuncs = append(expectedFuncsᴷ, expectedFuncs, f);
        expectedNames = append(expectedNames, funcName(f));
    }
    slice<ж<runtime.Func>> actualFuncs = default;
    slice<@string> actualNames = default;
    for (nint i = 0; i < actualOpts.Len(); i++) {
        var f = runtimeFunc(actualOpts.Index(i).Interface());
        actualFuncs = append(actualFuncsᴷ, actualFuncs, f);
        actualNames = append(actualNames, funcName(f));
    }

    if (expectedOpts.Len() != actualOpts.Len()) {
        expectedFmt = fmt.Sprintf("%v"u8, expectedNames);
        actualFmt = fmt.Sprintf("%v"u8, actualNames);
        return (expectedFmt, actualFmt);
    }

    for (nint i = 0; i < expectedOpts.Len(); i++) {
        if (!isFuncSame(expectedFuncs[i], actualFuncs[i])) {
            expectedFmt = expectedNames[i];
            actualFmt = actualNames[i];
            return (expectedFmt, actualFmt);
        }

        var expectedOpt = expectedOpts.Index(i).Interface();
        var actualOpt = actualOpts.Index(i).Interface();

        var ot = reflect.TypeOf(expectedOpt);
        slice<reflect.Value> expectedValues = default;
        slice<reflect.Value> actualValues = default;
        if (ot.NumIn() == 0) {
            return (expectedFmt, actualFmt);
        }

        for (nint iΔ1 = 0; iΔ1 < ot.NumIn(); iΔ1++) {
            var vt = ot.In(iΔ1).Elem();
            expectedValues = append(expectedValuesᴷ, expectedValues, reflect.New(vt));
            actualValues = append(actualValuesᴷ, actualValues, reflect.New(vt));
        }

        reflect.ValueOf(expectedOpt).Call(expectedValues);
        reflect.ValueOf(actualOpt).Call(actualValues);

        for (nint iΔ2 = 0; iΔ2 < ot.NumIn(); iΔ2++) {
            var (expectedArg, actualArg) = (expectedValues[iΔ2].Interface(), actualValues[iΔ2].Interface()); if (!Δassert.ObjectsAreEqual(expectedArg, actualArg)) {
                expectedFmt = fmt.Sprintf("%s(%T) -> %#v"u8, expectedNames[iΔ2], expectedArg, expectedArg);
                actualFmt = fmt.Sprintf("%s(%T) -> %#v"u8, expectedNames[iΔ2], actualArg, actualArg);
                return (expectedFmt, actualFmt);
            }
        }
    }

    return ("", "");
}

internal static ж<runtime.Func> runtimeFunc(any opt) {
    return runtime.FuncForPC(reflect.ValueOf(opt).Pointer());
}

internal static @string funcName(ж<runtime.Func> f) {
    @string name = f.Name();
    @string trimmed = strings.TrimSuffix(path.Base(name), path.Ext(name));
    var splitted = strings.Split(trimmed, ".");

    if (len(splitted) == 0) {
        return trimmed;
    }

    return splitted[len(splitted) - 1];
}

internal static bool isFuncSame(ж<runtime.Func> f1, ж<runtime.Func> f2) {
    var (f1File, f1Loc) = f1.FileLine(f1.Entry());
    var (f2File, f2Loc) = f2.FileLine(f2.Entry());

    return f1File == f2File && f1Loc == f2Loc;
}

} // end mock_package
