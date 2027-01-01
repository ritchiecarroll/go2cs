namespace go.github.com.stretchr.testify;

using http = net.http_package;
using url = net.url_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class assert_package {

internal static partial bool Condition⁔(/*this*/ ref Assertions a, Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Condition(a.t, comp, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Conditionf⁔(/*this*/ ref Assertions a, Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Conditionf(a.t, comp, msg, args.ꓸꓸꓸ);
}

internal static partial bool Contains⁔(/*this*/ ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Contains(a.t, s, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Containsf⁔(/*this*/ ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Containsf(a.t, s, contains, msg, args.ꓸꓸꓸ);
}

internal static partial bool DirExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return DirExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool DirExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return DirExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial bool ElementsMatch⁔(/*this*/ ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ElementsMatch(a.t, listA, listB, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool ElementsMatchf⁔(/*this*/ ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ElementsMatchf(a.t, listA, listB, msg, args.ꓸꓸꓸ);
}

internal static partial bool Empty⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Empty(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Emptyf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Emptyf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool Equal⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Equal(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EqualError⁔(/*this*/ ref Assertions a, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualError(a.t, theError, errString, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EqualErrorf⁔(/*this*/ ref Assertions a, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualErrorf(a.t, theError, errString, msg, args.ꓸꓸꓸ);
}

internal static partial bool EqualExportedValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualExportedValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EqualExportedValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualExportedValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool EqualValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EqualValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Equalf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Equalf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Error⁔(/*this*/ ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Error(a.t, err, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool ErrorAs⁔(/*this*/ ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorAs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool ErrorAsf⁔(/*this*/ ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorAsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial bool ErrorContains⁔(/*this*/ ref Assertions a, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorContains(a.t, theError, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool ErrorContainsf⁔(/*this*/ ref Assertions a, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorContainsf(a.t, theError, contains, msg, args.ꓸꓸꓸ);
}

internal static partial bool ErrorIs⁔(/*this*/ ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorIs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool ErrorIsf⁔(/*this*/ ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorIsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial bool Errorf⁔(/*this*/ ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Errorf(a.t, err, msg, args.ꓸꓸꓸ);
}

internal static partial bool Eventually⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Eventually(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EventuallyWithT⁔(/*this*/ ref Assertions a, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EventuallyWithT(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool EventuallyWithTf⁔(/*this*/ ref Assertions a, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EventuallyWithTf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial bool Eventuallyf⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Eventuallyf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial bool Exactly⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Exactly(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Exactlyf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Exactlyf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Fail⁔(/*this*/ ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(a.t, failureMessage, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool FailNow⁔(/*this*/ ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FailNow(a.t, failureMessage, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool FailNowf⁔(/*this*/ ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FailNowf(a.t, failureMessage, msg, args.ꓸꓸꓸ);
}

internal static partial bool Failf⁔(/*this*/ ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Failf(a.t, failureMessage, msg, args.ꓸꓸꓸ);
}

internal static partial bool False⁔(/*this*/ ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return False(a.t, value, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Falsef⁔(/*this*/ ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Falsef(a.t, value, msg, args.ꓸꓸꓸ);
}

internal static partial bool FileExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FileExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool FileExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FileExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial bool Greater⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Greater(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool GreaterOrEqual⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return GreaterOrEqual(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool GreaterOrEqualf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return GreaterOrEqualf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial bool Greaterf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Greaterf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPBodyContains⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyContains(a.t, handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPBodyContainsf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyContainsf(a.t, handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPBodyNotContains⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyNotContains(a.t, handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPBodyNotContainsf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyNotContainsf(a.t, handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPError⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPError(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPErrorf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPErrorf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPRedirect⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPRedirect(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPRedirectf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPRedirectf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPStatusCode⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPStatusCode(a.t, handler, method, urlΔ1, values, statuscode, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPStatusCodef⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPStatusCodef(a.t, handler, method, urlΔ1, values, statuscode, msg, args.ꓸꓸꓸ);
}

internal static partial bool HTTPSuccess⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPSuccess(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool HTTPSuccessf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPSuccessf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial bool Implements⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Implements(a.t, interfaceObject, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Implementsf⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Implementsf(a.t, interfaceObject, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool InDelta⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDelta(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool InDeltaMapValues⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaMapValues(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool InDeltaMapValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaMapValuesf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial bool InDeltaSlice⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaSlice(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool InDeltaSlicef⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaSlicef(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial bool InDeltaf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial bool InEpsilon⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilon(a.t, expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool InEpsilonSlice⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilonSlice(a.t, expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool InEpsilonSlicef⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilonSlicef(a.t, expected, actual, epsilon, msg, args.ꓸꓸꓸ);
}

internal static partial bool InEpsilonf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilonf(a.t, expected, actual, epsilon, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsDecreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsDecreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsDecreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsDecreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsIncreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsIncreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsIncreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsIncreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsNonDecreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonDecreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsNonDecreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonDecreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsNonIncreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonIncreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsNonIncreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonIncreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsNotType⁔(/*this*/ ref Assertions a, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNotType(a.t, theType, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsNotTypef⁔(/*this*/ ref Assertions a, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNotTypef(a.t, theType, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool IsType⁔(/*this*/ ref Assertions a, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsType(a.t, expectedType, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool IsTypef⁔(/*this*/ ref Assertions a, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsTypef(a.t, expectedType, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool JSONEq⁔(/*this*/ ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return JSONEq(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool JSONEqf⁔(/*this*/ ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return JSONEqf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Len⁔(/*this*/ ref Assertions a, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Len(a.t, @object, length, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Lenf⁔(/*this*/ ref Assertions a, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Lenf(a.t, @object, length, msg, args.ꓸꓸꓸ);
}

internal static partial bool Less⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Less(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool LessOrEqual⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return LessOrEqual(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool LessOrEqualf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return LessOrEqualf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial bool Lessf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Lessf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial bool Negative⁔(/*this*/ ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Negative(a.t, e, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Negativef⁔(/*this*/ ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Negativef(a.t, e, msg, args.ꓸꓸꓸ);
}

internal static partial bool Never⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Never(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Neverf⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Neverf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial bool Nil⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Nil(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Nilf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Nilf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool NoDirExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoDirExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NoDirExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoDirExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial bool NoError⁔(/*this*/ ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoError(a.t, err, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NoErrorf⁔(/*this*/ ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoErrorf(a.t, err, msg, args.ꓸꓸꓸ);
}

internal static partial bool NoFileExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoFileExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NoFileExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoFileExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotContains⁔(/*this*/ ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotContains(a.t, s, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotContainsf⁔(/*this*/ ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotContainsf(a.t, s, contains, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotElementsMatch⁔(/*this*/ ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotElementsMatch(a.t, listA, listB, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotElementsMatchf⁔(/*this*/ ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotElementsMatchf(a.t, listA, listB, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotEmpty⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEmpty(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotEmptyf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEmptyf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotEqual⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqual(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotEqualValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqualValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotEqualValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqualValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotEqualf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqualf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotErrorAs⁔(/*this*/ ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorAs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotErrorAsf⁔(/*this*/ ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorAsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotErrorIs⁔(/*this*/ ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorIs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotErrorIsf⁔(/*this*/ ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorIsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotImplements⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotImplements(a.t, interfaceObject, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotImplementsf⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotImplementsf(a.t, interfaceObject, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotNil⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotNil(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotNilf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotNilf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotPanics⁔(/*this*/ ref Assertions a, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotPanics(a.t, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotPanicsf⁔(/*this*/ ref Assertions a, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotPanicsf(a.t, f, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotRegexp⁔(/*this*/ ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotRegexp(a.t, rx, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotRegexpf⁔(/*this*/ ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotRegexpf(a.t, rx, str, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotSame⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSame(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotSamef⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSamef(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotSubset⁔(/*this*/ ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSubset(a.t, list, subset, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotSubsetf⁔(/*this*/ ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSubsetf(a.t, list, subset, msg, args.ꓸꓸꓸ);
}

internal static partial bool NotZero⁔(/*this*/ ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotZero(a.t, i, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool NotZerof⁔(/*this*/ ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotZerof(a.t, i, msg, args.ꓸꓸꓸ);
}

internal static partial bool Panics⁔(/*this*/ ref Assertions a, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Panics(a.t, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool PanicsWithError⁔(/*this*/ ref Assertions a, @string errString, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithError(a.t, errString, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool PanicsWithErrorf⁔(/*this*/ ref Assertions a, @string errString, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithErrorf(a.t, errString, f, msg, args.ꓸꓸꓸ);
}

internal static partial bool PanicsWithValue⁔(/*this*/ ref Assertions a, any expected, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithValue(a.t, expected, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool PanicsWithValuef⁔(/*this*/ ref Assertions a, any expected, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithValuef(a.t, expected, f, msg, args.ꓸꓸꓸ);
}

internal static partial bool Panicsf⁔(/*this*/ ref Assertions a, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Panicsf(a.t, f, msg, args.ꓸꓸꓸ);
}

internal static partial bool Positive⁔(/*this*/ ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Positive(a.t, e, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Positivef⁔(/*this*/ ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Positivef(a.t, e, msg, args.ꓸꓸꓸ);
}

internal static partial bool Regexp⁔(/*this*/ ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Regexp(a.t, rx, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Regexpf⁔(/*this*/ ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Regexpf(a.t, rx, str, msg, args.ꓸꓸꓸ);
}

internal static partial bool Same⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Same(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Samef⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Samef(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Subset⁔(/*this*/ ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Subset(a.t, list, subset, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Subsetf⁔(/*this*/ ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Subsetf(a.t, list, subset, msg, args.ꓸꓸꓸ);
}

internal static partial bool True⁔(/*this*/ ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return True(a.t, value, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Truef⁔(/*this*/ ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Truef(a.t, value, msg, args.ꓸꓸꓸ);
}

internal static partial bool WithinDuration⁔(/*this*/ ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinDuration(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool WithinDurationf⁔(/*this*/ ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinDurationf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial bool WithinRange⁔(/*this*/ ref Assertions a, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinRange(a.t, actual, start, end, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool WithinRangef⁔(/*this*/ ref Assertions a, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinRangef(a.t, actual, start, end, msg, args.ꓸꓸꓸ);
}

internal static partial bool YAMLEq⁔(/*this*/ ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return YAMLEq(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool YAMLEqf⁔(/*this*/ ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return YAMLEqf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial bool Zero⁔(/*this*/ ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Zero(a.t, i, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool Zerof⁔(/*this*/ ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Zerof(a.t, i, msg, args.ꓸꓸꓸ);
}

} // end assert_package
