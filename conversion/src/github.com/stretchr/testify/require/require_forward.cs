namespace go.github.com.stretchr.testify;

using Δassert = global::go.github.com.stretchr.testify.assert_package;
using http = net.http_package;
using url = net.url_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class require_package {

internal static partial void Condition⁔(/*this*/ ref Assertions a, Δassert.Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Condition(a.t, comp, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Conditionf⁔(/*this*/ ref Assertions a, Δassert.Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Conditionf(a.t, comp, msg, args.ꓸꓸꓸ);
}

internal static partial void Contains⁔(/*this*/ ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Contains(a.t, s, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Containsf⁔(/*this*/ ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Containsf(a.t, s, contains, msg, args.ꓸꓸꓸ);
}

internal static partial void DirExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    DirExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void DirExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    DirExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial void ElementsMatch⁔(/*this*/ ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ElementsMatch(a.t, listA, listB, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void ElementsMatchf⁔(/*this*/ ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ElementsMatchf(a.t, listA, listB, msg, args.ꓸꓸꓸ);
}

internal static partial void Empty⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Empty(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Emptyf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Emptyf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void Equal⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Equal(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EqualError⁔(/*this*/ ref Assertions a, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualError(a.t, theError, errString, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EqualErrorf⁔(/*this*/ ref Assertions a, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualErrorf(a.t, theError, errString, msg, args.ꓸꓸꓸ);
}

internal static partial void EqualExportedValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualExportedValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EqualExportedValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualExportedValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void EqualValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EqualValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EqualValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Equalf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Equalf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Error⁔(/*this*/ ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Error(a.t, err, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void ErrorAs⁔(/*this*/ ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorAs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void ErrorAsf⁔(/*this*/ ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorAsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial void ErrorContains⁔(/*this*/ ref Assertions a, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorContains(a.t, theError, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void ErrorContainsf⁔(/*this*/ ref Assertions a, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorContainsf(a.t, theError, contains, msg, args.ꓸꓸꓸ);
}

internal static partial void ErrorIs⁔(/*this*/ ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorIs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void ErrorIsf⁔(/*this*/ ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ErrorIsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial void Errorf⁔(/*this*/ ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Errorf(a.t, err, msg, args.ꓸꓸꓸ);
}

internal static partial void Eventually⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Eventually(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EventuallyWithT⁔(/*this*/ ref Assertions a, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EventuallyWithT(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void EventuallyWithTf⁔(/*this*/ ref Assertions a, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    EventuallyWithTf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial void Eventuallyf⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Eventuallyf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial void Exactly⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Exactly(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Exactlyf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Exactlyf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Fail⁔(/*this*/ ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Fail(a.t, failureMessage, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void FailNow⁔(/*this*/ ref Assertions a, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    FailNow(a.t, failureMessage, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void FailNowf⁔(/*this*/ ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    FailNowf(a.t, failureMessage, msg, args.ꓸꓸꓸ);
}

internal static partial void Failf⁔(/*this*/ ref Assertions a, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Failf(a.t, failureMessage, msg, args.ꓸꓸꓸ);
}

internal static partial void False⁔(/*this*/ ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    False(a.t, value, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Falsef⁔(/*this*/ ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Falsef(a.t, value, msg, args.ꓸꓸꓸ);
}

internal static partial void FileExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    FileExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void FileExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    FileExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial void Greater⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Greater(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void GreaterOrEqual⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    GreaterOrEqual(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void GreaterOrEqualf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    GreaterOrEqualf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial void Greaterf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Greaterf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPBodyContains⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPBodyContains(a.t, handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPBodyContainsf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPBodyContainsf(a.t, handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPBodyNotContains⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPBodyNotContains(a.t, handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPBodyNotContainsf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPBodyNotContainsf(a.t, handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPError⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPError(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPErrorf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPErrorf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPRedirect⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPRedirect(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPRedirectf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPRedirectf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPStatusCode⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPStatusCode(a.t, handler, method, urlΔ1, values, statuscode, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPStatusCodef⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPStatusCodef(a.t, handler, method, urlΔ1, values, statuscode, msg, args.ꓸꓸꓸ);
}

internal static partial void HTTPSuccess⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPSuccess(a.t, handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void HTTPSuccessf⁔(/*this*/ ref Assertions a, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    HTTPSuccessf(a.t, handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ);
}

internal static partial void Implements⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Implements(a.t, interfaceObject, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Implementsf⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Implementsf(a.t, interfaceObject, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void InDelta⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDelta(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void InDeltaMapValues⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDeltaMapValues(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void InDeltaMapValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDeltaMapValuesf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial void InDeltaSlice⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDeltaSlice(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void InDeltaSlicef⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDeltaSlicef(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial void InDeltaf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InDeltaf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial void InEpsilon⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InEpsilon(a.t, expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void InEpsilonSlice⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InEpsilonSlice(a.t, expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void InEpsilonSlicef⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InEpsilonSlicef(a.t, expected, actual, epsilon, msg, args.ꓸꓸꓸ);
}

internal static partial void InEpsilonf⁔(/*this*/ ref Assertions a, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    InEpsilonf(a.t, expected, actual, epsilon, msg, args.ꓸꓸꓸ);
}

internal static partial void IsDecreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsDecreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsDecreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsDecreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void IsIncreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsIncreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsIncreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsIncreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void IsNonDecreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNonDecreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsNonDecreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNonDecreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void IsNonIncreasing⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNonIncreasing(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsNonIncreasingf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNonIncreasingf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void IsNotType⁔(/*this*/ ref Assertions a, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNotType(a.t, theType, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsNotTypef⁔(/*this*/ ref Assertions a, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsNotTypef(a.t, theType, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void IsType⁔(/*this*/ ref Assertions a, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsType(a.t, expectedType, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void IsTypef⁔(/*this*/ ref Assertions a, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    IsTypef(a.t, expectedType, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void JSONEq⁔(/*this*/ ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    JSONEq(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void JSONEqf⁔(/*this*/ ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    JSONEqf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Len⁔(/*this*/ ref Assertions a, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Len(a.t, @object, length, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Lenf⁔(/*this*/ ref Assertions a, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Lenf(a.t, @object, length, msg, args.ꓸꓸꓸ);
}

internal static partial void Less⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Less(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void LessOrEqual⁔(/*this*/ ref Assertions a, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    LessOrEqual(a.t, e1, e2, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void LessOrEqualf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    LessOrEqualf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial void Lessf⁔(/*this*/ ref Assertions a, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Lessf(a.t, e1, e2, msg, args.ꓸꓸꓸ);
}

internal static partial void Negative⁔(/*this*/ ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Negative(a.t, e, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Negativef⁔(/*this*/ ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Negativef(a.t, e, msg, args.ꓸꓸꓸ);
}

internal static partial void Never⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Never(a.t, condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Neverf⁔(/*this*/ ref Assertions a, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Neverf(a.t, condition, waitFor, tick, msg, args.ꓸꓸꓸ);
}

internal static partial void Nil⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Nil(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Nilf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Nilf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void NoDirExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoDirExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NoDirExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoDirExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial void NoError⁔(/*this*/ ref Assertions a, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoError(a.t, err, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NoErrorf⁔(/*this*/ ref Assertions a, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoErrorf(a.t, err, msg, args.ꓸꓸꓸ);
}

internal static partial void NoFileExists⁔(/*this*/ ref Assertions a, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoFileExists(a.t, path, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NoFileExistsf⁔(/*this*/ ref Assertions a, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NoFileExistsf(a.t, path, msg, args.ꓸꓸꓸ);
}

internal static partial void NotContains⁔(/*this*/ ref Assertions a, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotContains(a.t, s, contains, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotContainsf⁔(/*this*/ ref Assertions a, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotContainsf(a.t, s, contains, msg, args.ꓸꓸꓸ);
}

internal static partial void NotElementsMatch⁔(/*this*/ ref Assertions a, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotElementsMatch(a.t, listA, listB, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotElementsMatchf⁔(/*this*/ ref Assertions a, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotElementsMatchf(a.t, listA, listB, msg, args.ꓸꓸꓸ);
}

internal static partial void NotEmpty⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEmpty(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotEmptyf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEmptyf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void NotEqual⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEqual(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotEqualValues⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEqualValues(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotEqualValuesf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEqualValuesf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void NotEqualf⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotEqualf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void NotErrorAs⁔(/*this*/ ref Assertions a, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotErrorAs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotErrorAsf⁔(/*this*/ ref Assertions a, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotErrorAsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial void NotErrorIs⁔(/*this*/ ref Assertions a, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotErrorIs(a.t, err, target, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotErrorIsf⁔(/*this*/ ref Assertions a, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotErrorIsf(a.t, err, target, msg, args.ꓸꓸꓸ);
}

internal static partial void NotImplements⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotImplements(a.t, interfaceObject, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotImplementsf⁔(/*this*/ ref Assertions a, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotImplementsf(a.t, interfaceObject, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void NotNil⁔(/*this*/ ref Assertions a, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotNil(a.t, @object, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotNilf⁔(/*this*/ ref Assertions a, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotNilf(a.t, @object, msg, args.ꓸꓸꓸ);
}

internal static partial void NotPanics⁔(/*this*/ ref Assertions a, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotPanics(a.t, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotPanicsf⁔(/*this*/ ref Assertions a, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotPanicsf(a.t, f, msg, args.ꓸꓸꓸ);
}

internal static partial void NotRegexp⁔(/*this*/ ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotRegexp(a.t, rx, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotRegexpf⁔(/*this*/ ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotRegexpf(a.t, rx, str, msg, args.ꓸꓸꓸ);
}

internal static partial void NotSame⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotSame(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotSamef⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotSamef(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void NotSubset⁔(/*this*/ ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotSubset(a.t, list, subset, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotSubsetf⁔(/*this*/ ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotSubsetf(a.t, list, subset, msg, args.ꓸꓸꓸ);
}

internal static partial void NotZero⁔(/*this*/ ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotZero(a.t, i, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void NotZerof⁔(/*this*/ ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    NotZerof(a.t, i, msg, args.ꓸꓸꓸ);
}

internal static partial void Panics⁔(/*this*/ ref Assertions a, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Panics(a.t, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void PanicsWithError⁔(/*this*/ ref Assertions a, @string errString, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    PanicsWithError(a.t, errString, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void PanicsWithErrorf⁔(/*this*/ ref Assertions a, @string errString, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    PanicsWithErrorf(a.t, errString, f, msg, args.ꓸꓸꓸ);
}

internal static partial void PanicsWithValue⁔(/*this*/ ref Assertions a, any expected, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    PanicsWithValue(a.t, expected, f, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void PanicsWithValuef⁔(/*this*/ ref Assertions a, any expected, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    PanicsWithValuef(a.t, expected, f, msg, args.ꓸꓸꓸ);
}

internal static partial void Panicsf⁔(/*this*/ ref Assertions a, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Panicsf(a.t, f, msg, args.ꓸꓸꓸ);
}

internal static partial void Positive⁔(/*this*/ ref Assertions a, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Positive(a.t, e, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Positivef⁔(/*this*/ ref Assertions a, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Positivef(a.t, e, msg, args.ꓸꓸꓸ);
}

internal static partial void Regexp⁔(/*this*/ ref Assertions a, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Regexp(a.t, rx, str, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Regexpf⁔(/*this*/ ref Assertions a, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Regexpf(a.t, rx, str, msg, args.ꓸꓸꓸ);
}

internal static partial void Same⁔(/*this*/ ref Assertions a, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Same(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Samef⁔(/*this*/ ref Assertions a, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Samef(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Subset⁔(/*this*/ ref Assertions a, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Subset(a.t, list, subset, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Subsetf⁔(/*this*/ ref Assertions a, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Subsetf(a.t, list, subset, msg, args.ꓸꓸꓸ);
}

internal static partial void True⁔(/*this*/ ref Assertions a, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    True(a.t, value, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Truef⁔(/*this*/ ref Assertions a, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Truef(a.t, value, msg, args.ꓸꓸꓸ);
}

internal static partial void WithinDuration⁔(/*this*/ ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    WithinDuration(a.t, expected, actual, delta, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void WithinDurationf⁔(/*this*/ ref Assertions a, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    WithinDurationf(a.t, expected, actual, delta, msg, args.ꓸꓸꓸ);
}

internal static partial void WithinRange⁔(/*this*/ ref Assertions a, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    WithinRange(a.t, actual, start, end, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void WithinRangef⁔(/*this*/ ref Assertions a, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    WithinRangef(a.t, actual, start, end, msg, args.ꓸꓸꓸ);
}

internal static partial void YAMLEq⁔(/*this*/ ref Assertions a, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    YAMLEq(a.t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void YAMLEqf⁔(/*this*/ ref Assertions a, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    YAMLEqf(a.t, expected, actual, msg, args.ꓸꓸꓸ);
}

internal static partial void Zero⁔(/*this*/ ref Assertions a, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Zero(a.t, i, msgAndArgs.ꓸꓸꓸ);
}

internal static partial void Zerof⁔(/*this*/ ref Assertions a, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = a.t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    Zerof(a.t, i, msg, args.ꓸꓸꓸ);
}

} // end require_package
