namespace go.github.com.stretchr.testify;

using http = net.http_package;
using url = net.url_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class assert_package {

public static partial bool Conditionf(TestingT t, Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Condition(t, comp, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Containsf(TestingT t, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Contains(t, s, contains, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool DirExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return DirExists(t, path, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool ElementsMatchf(TestingT t, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ElementsMatch(t, listA, listB, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Emptyf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Empty(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Equalf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Equal(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool EqualErrorf(TestingT t, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualError(t, theError, errString, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool EqualExportedValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualExportedValues(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool EqualValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EqualValues(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Errorf(TestingT t, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Error(t, err, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool ErrorAsf(TestingT t, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorAs(t, err, target, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool ErrorContainsf(TestingT t, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorContains(t, theError, contains, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool ErrorIsf(TestingT t, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return ErrorIs(t, err, target, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Eventuallyf(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Eventually(t, condition, waitFor, tick, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool EventuallyWithTf(TestingT t, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return EventuallyWithT(t, condition, waitFor, tick, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Exactlyf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Exactly(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Failf(TestingT t, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(t, failureMessage, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool FailNowf(TestingT t, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FailNow(t, failureMessage, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Falsef(TestingT t, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return False(t, value, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool FileExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return FileExists(t, path, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Greaterf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Greater(t, e1, e2, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool GreaterOrEqualf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return GreaterOrEqual(t, e1, e2, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPBodyContainsf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyContains(t, handler, method, urlΔ1, values, str, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPBodyNotContainsf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPBodyNotContains(t, handler, method, urlΔ1, values, str, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPErrorf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPError(t, handler, method, urlΔ1, values, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPRedirectf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPRedirect(t, handler, method, urlΔ1, values, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPStatusCodef(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPStatusCode(t, handler, method, urlΔ1, values, statuscode, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool HTTPSuccessf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return HTTPSuccess(t, handler, method, urlΔ1, values, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Implementsf(TestingT t, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Implements(t, interfaceObject, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool InDeltaf(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDelta(t, expected, actual, delta, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool InDeltaMapValuesf(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaMapValues(t, expected, actual, delta, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool InDeltaSlicef(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InDeltaSlice(t, expected, actual, delta, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool InEpsilonf(TestingT t, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilon(t, expected, actual, epsilon, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool InEpsilonSlicef(TestingT t, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return InEpsilonSlice(t, expected, actual, epsilon, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsDecreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsDecreasing(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsIncreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsIncreasing(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsNonDecreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonDecreasing(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsNonIncreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNonIncreasing(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsNotTypef(TestingT t, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsNotType(t, theType, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool IsTypef(TestingT t, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return IsType(t, expectedType, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool JSONEqf(TestingT t, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return JSONEq(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Lenf(TestingT t, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Len(t, @object, length, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Lessf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Less(t, e1, e2, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool LessOrEqualf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return LessOrEqual(t, e1, e2, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Negativef(TestingT t, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Negative(t, e, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Neverf(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Never(t, condition, waitFor, tick, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Nilf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Nil(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NoDirExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoDirExists(t, path, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NoErrorf(TestingT t, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoError(t, err, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NoFileExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NoFileExists(t, path, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotContainsf(TestingT t, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotContains(t, s, contains, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotElementsMatchf(TestingT t, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotElementsMatch(t, listA, listB, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotEmptyf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEmpty(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotEqualf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqual(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotEqualValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotEqualValues(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotErrorAsf(TestingT t, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorAs(t, err, target, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotErrorIsf(TestingT t, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotErrorIs(t, err, target, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotImplementsf(TestingT t, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotImplements(t, interfaceObject, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotNilf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotNil(t, @object, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotPanicsf(TestingT t, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotPanics(t, f, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotRegexpf(TestingT t, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotRegexp(t, rx, str, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotSamef(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSame(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotSubsetf(TestingT t, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotSubset(t, list, subset, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool NotZerof(TestingT t, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return NotZero(t, i, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Panicsf(TestingT t, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Panics(t, f, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool PanicsWithErrorf(TestingT t, @string errString, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithError(t, errString, f, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool PanicsWithValuef(TestingT t, any expected, PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return PanicsWithValue(t, expected, f, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Positivef(TestingT t, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Positive(t, e, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Regexpf(TestingT t, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Regexp(t, rx, str, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Samef(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Same(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Subsetf(TestingT t, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Subset(t, list, subset, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Truef(TestingT t, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return True(t, value, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool WithinDurationf(TestingT t, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinDuration(t, expected, actual, delta, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool WithinRangef(TestingT t, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return WithinRange(t, actual, start, end, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool YAMLEqf(TestingT t, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return YAMLEq(t, expected, actual, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

public static partial bool Zerof(TestingT t, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Zero(t, i, appendꓸꓸꓸ(slice<any>([msg]), args).ꓸꓸꓸ);
}

} // end assert_package
