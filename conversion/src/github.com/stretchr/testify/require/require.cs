namespace go.github.com.stretchr.testify;

using Δassert = global::go.github.com.stretchr.testify.assert_package;
using http = net.http_package;
using url = net.url_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class require_package {

public static partial void Condition(TestingT t, Δassert.Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Condition(TestingTᴠTestingT.ᐧFrom(t), comp, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Conditionf(TestingT t, Δassert.Comparison comp, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Conditionf(TestingTᴠTestingT.ᐧFrom(t), comp, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Contains(TestingT t, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Contains(TestingTᴠTestingT.ᐧFrom(t), s, contains, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Containsf(TestingT t, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Containsf(TestingTᴠTestingT.ᐧFrom(t), s, contains, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void DirExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.DirExists(TestingTᴠTestingT.ᐧFrom(t), path, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void DirExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.DirExistsf(TestingTᴠTestingT.ᐧFrom(t), path, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ElementsMatch(TestingT t, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ElementsMatch(TestingTᴠTestingT.ᐧFrom(t), listA, listB, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ElementsMatchf(TestingT t, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ElementsMatchf(TestingTᴠTestingT.ᐧFrom(t), listA, listB, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Empty(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Empty(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Emptyf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Emptyf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Equal(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Equal(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualError(TestingT t, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualError(TestingTᴠTestingT.ᐧFrom(t), theError, errString, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualErrorf(TestingT t, error theError, @string errString, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualErrorf(TestingTᴠTestingT.ᐧFrom(t), theError, errString, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualExportedValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualExportedValues(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualExportedValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualExportedValuesf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualValues(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EqualValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EqualValuesf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Equalf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Equalf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Error(TestingT t, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Error(TestingTᴠTestingT.ᐧFrom(t), err, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorAs(TestingT t, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorAs(TestingTᴠTestingT.ᐧFrom(t), err, target, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorAsf(TestingT t, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorAsf(TestingTᴠTestingT.ᐧFrom(t), err, target, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorContains(TestingT t, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorContains(TestingTᴠTestingT.ᐧFrom(t), theError, contains, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorContainsf(TestingT t, error theError, @string contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorContainsf(TestingTᴠTestingT.ᐧFrom(t), theError, contains, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorIs(TestingT t, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorIs(TestingTᴠTestingT.ᐧFrom(t), err, target, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void ErrorIsf(TestingT t, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.ErrorIsf(TestingTᴠTestingT.ᐧFrom(t), err, target, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Errorf(TestingT t, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Errorf(TestingTᴠTestingT.ᐧFrom(t), err, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Eventually(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Eventually(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EventuallyWithT(TestingT t, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EventuallyWithT(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void EventuallyWithTf(TestingT t, Action<ж<Δassert.CollectT>> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.EventuallyWithTf(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Eventuallyf(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Eventuallyf(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Exactly(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Exactly(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Exactlyf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Exactlyf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Fail(TestingT t, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Fail(TestingTᴠTestingT.ᐧFrom(t), failureMessage, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void FailNow(TestingT t, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.FailNow(TestingTᴠTestingT.ᐧFrom(t), failureMessage, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void FailNowf(TestingT t, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.FailNowf(TestingTᴠTestingT.ᐧFrom(t), failureMessage, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Failf(TestingT t, @string failureMessage, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Failf(TestingTᴠTestingT.ᐧFrom(t), failureMessage, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void False(TestingT t, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.False(TestingTᴠTestingT.ᐧFrom(t), value, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Falsef(TestingT t, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Falsef(TestingTᴠTestingT.ᐧFrom(t), value, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void FileExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.FileExists(TestingTᴠTestingT.ᐧFrom(t), path, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void FileExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.FileExistsf(TestingTᴠTestingT.ᐧFrom(t), path, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Greater(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Greater(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void GreaterOrEqual(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.GreaterOrEqual(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void GreaterOrEqualf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.GreaterOrEqualf(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Greaterf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Greaterf(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPBodyContains(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPBodyContains(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPBodyContainsf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPBodyContainsf(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPBodyNotContains(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPBodyNotContains(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, str, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPBodyNotContainsf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPBodyNotContainsf(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, str, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPError(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPError(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPErrorf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPErrorf(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPRedirect(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPRedirect(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPRedirectf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPRedirectf(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPStatusCode(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPStatusCode(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, statuscode, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPStatusCodef(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPStatusCodef(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, statuscode, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPSuccess(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPSuccess(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void HTTPSuccessf(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.HTTPSuccessf(TestingTᴠTestingT.ᐧFrom(t), handler, method, urlΔ1, values, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Implements(TestingT t, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Implements(TestingTᴠTestingT.ᐧFrom(t), interfaceObject, @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Implementsf(TestingT t, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Implementsf(TestingTᴠTestingT.ᐧFrom(t), interfaceObject, @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDelta(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDelta(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDeltaMapValues(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDeltaMapValues(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDeltaMapValuesf(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDeltaMapValuesf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDeltaSlice(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDeltaSlice(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDeltaSlicef(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDeltaSlicef(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InDeltaf(TestingT t, any expected, any actual, float64 delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InDeltaf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InEpsilon(TestingT t, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InEpsilon(TestingTᴠTestingT.ᐧFrom(t), expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InEpsilonSlice(TestingT t, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InEpsilonSlice(TestingTᴠTestingT.ᐧFrom(t), expected, actual, epsilon, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InEpsilonSlicef(TestingT t, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InEpsilonSlicef(TestingTᴠTestingT.ᐧFrom(t), expected, actual, epsilon, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void InEpsilonf(TestingT t, any expected, any actual, float64 epsilon, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.InEpsilonf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, epsilon, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsDecreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsDecreasing(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsDecreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsDecreasingf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsIncreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsIncreasing(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsIncreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsIncreasingf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNonDecreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNonDecreasing(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNonDecreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNonDecreasingf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNonIncreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNonIncreasing(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNonIncreasingf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNonIncreasingf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNotType(TestingT t, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNotType(TestingTᴠTestingT.ᐧFrom(t), theType, @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsNotTypef(TestingT t, any theType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsNotTypef(TestingTᴠTestingT.ᐧFrom(t), theType, @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsType(TestingT t, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsType(TestingTᴠTestingT.ᐧFrom(t), expectedType, @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void IsTypef(TestingT t, any expectedType, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.IsTypef(TestingTᴠTestingT.ᐧFrom(t), expectedType, @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void JSONEq(TestingT t, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.JSONEq(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void JSONEqf(TestingT t, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.JSONEqf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Len(TestingT t, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Len(TestingTᴠTestingT.ᐧFrom(t), @object, length, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Lenf(TestingT t, any @object, nint length, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Lenf(TestingTᴠTestingT.ᐧFrom(t), @object, length, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Less(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Less(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void LessOrEqual(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.LessOrEqual(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void LessOrEqualf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.LessOrEqualf(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Lessf(TestingT t, any e1, any e2, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Lessf(TestingTᴠTestingT.ᐧFrom(t), e1, e2, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Negative(TestingT t, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Negative(TestingTᴠTestingT.ᐧFrom(t), e, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Negativef(TestingT t, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Negativef(TestingTᴠTestingT.ᐧFrom(t), e, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Never(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Never(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Neverf(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Neverf(TestingTᴠTestingT.ᐧFrom(t), condition, waitFor, tick, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Nil(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Nil(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Nilf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Nilf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoDirExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoDirExists(TestingTᴠTestingT.ᐧFrom(t), path, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoDirExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoDirExistsf(TestingTᴠTestingT.ᐧFrom(t), path, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoError(TestingT t, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoError(TestingTᴠTestingT.ᐧFrom(t), err, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoErrorf(TestingT t, error err, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoErrorf(TestingTᴠTestingT.ᐧFrom(t), err, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoFileExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoFileExists(TestingTᴠTestingT.ᐧFrom(t), path, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NoFileExistsf(TestingT t, @string path, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NoFileExistsf(TestingTᴠTestingT.ᐧFrom(t), path, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotContains(TestingT t, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotContains(TestingTᴠTestingT.ᐧFrom(t), s, contains, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotContainsf(TestingT t, any s, any contains, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotContainsf(TestingTᴠTestingT.ᐧFrom(t), s, contains, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotElementsMatch(TestingT t, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotElementsMatch(TestingTᴠTestingT.ᐧFrom(t), listA, listB, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotElementsMatchf(TestingT t, any listA, any listB, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotElementsMatchf(TestingTᴠTestingT.ᐧFrom(t), listA, listB, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEmpty(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEmpty(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEmptyf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEmptyf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEqual(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEqual(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEqualValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEqualValues(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEqualValuesf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEqualValuesf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotEqualf(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotEqualf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotErrorAs(TestingT t, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotErrorAs(TestingTᴠTestingT.ᐧFrom(t), err, target, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotErrorAsf(TestingT t, error err, any target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotErrorAsf(TestingTᴠTestingT.ᐧFrom(t), err, target, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotErrorIs(TestingT t, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotErrorIs(TestingTᴠTestingT.ᐧFrom(t), err, target, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotErrorIsf(TestingT t, error err, error target, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotErrorIsf(TestingTᴠTestingT.ᐧFrom(t), err, target, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotImplements(TestingT t, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotImplements(TestingTᴠTestingT.ᐧFrom(t), interfaceObject, @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotImplementsf(TestingT t, any interfaceObject, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotImplementsf(TestingTᴠTestingT.ᐧFrom(t), interfaceObject, @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotNil(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotNil(TestingTᴠTestingT.ᐧFrom(t), @object, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotNilf(TestingT t, any @object, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotNilf(TestingTᴠTestingT.ᐧFrom(t), @object, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotPanics(TestingT t, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotPanics(TestingTᴠTestingT.ᐧFrom(t), f, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotPanicsf(TestingT t, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotPanicsf(TestingTᴠTestingT.ᐧFrom(t), f, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotRegexp(TestingT t, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotRegexp(TestingTᴠTestingT.ᐧFrom(t), rx, str, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotRegexpf(TestingT t, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotRegexpf(TestingTᴠTestingT.ᐧFrom(t), rx, str, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotSame(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotSame(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotSamef(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotSamef(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotSubset(TestingT t, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotSubset(TestingTᴠTestingT.ᐧFrom(t), list, subset, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotSubsetf(TestingT t, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotSubsetf(TestingTᴠTestingT.ᐧFrom(t), list, subset, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotZero(TestingT t, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotZero(TestingTᴠTestingT.ᐧFrom(t), i, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void NotZerof(TestingT t, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.NotZerof(TestingTᴠTestingT.ᐧFrom(t), i, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Panics(TestingT t, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Panics(TestingTᴠTestingT.ᐧFrom(t), f, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void PanicsWithError(TestingT t, @string errString, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.PanicsWithError(TestingTᴠTestingT.ᐧFrom(t), errString, f, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void PanicsWithErrorf(TestingT t, @string errString, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.PanicsWithErrorf(TestingTᴠTestingT.ᐧFrom(t), errString, f, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void PanicsWithValue(TestingT t, any expected, Δassert.PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.PanicsWithValue(TestingTᴠTestingT.ᐧFrom(t), expected, f, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void PanicsWithValuef(TestingT t, any expected, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.PanicsWithValuef(TestingTᴠTestingT.ᐧFrom(t), expected, f, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Panicsf(TestingT t, Δassert.PanicTestFunc f, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Panicsf(TestingTᴠTestingT.ᐧFrom(t), f, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Positive(TestingT t, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Positive(TestingTᴠTestingT.ᐧFrom(t), e, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Positivef(TestingT t, any e, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Positivef(TestingTᴠTestingT.ᐧFrom(t), e, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Regexp(TestingT t, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Regexp(TestingTᴠTestingT.ᐧFrom(t), rx, str, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Regexpf(TestingT t, any rx, any str, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Regexpf(TestingTᴠTestingT.ᐧFrom(t), rx, str, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Same(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Same(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Samef(TestingT t, any expected, any actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Samef(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Subset(TestingT t, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Subset(TestingTᴠTestingT.ᐧFrom(t), list, subset, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Subsetf(TestingT t, any list, any subset, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Subsetf(TestingTᴠTestingT.ᐧFrom(t), list, subset, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void True(TestingT t, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.True(TestingTᴠTestingT.ᐧFrom(t), value, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Truef(TestingT t, bool value, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Truef(TestingTᴠTestingT.ᐧFrom(t), value, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void WithinDuration(TestingT t, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.WithinDuration(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void WithinDurationf(TestingT t, time.Time expected, time.Time actual, time.Duration delta, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.WithinDurationf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, delta, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void WithinRange(TestingT t, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.WithinRange(TestingTᴠTestingT.ᐧFrom(t), actual, start, end, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void WithinRangef(TestingT t, time.Time actual, time.Time start, time.Time end, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.WithinRangef(TestingTᴠTestingT.ᐧFrom(t), actual, start, end, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void YAMLEq(TestingT t, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.YAMLEq(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void YAMLEqf(TestingT t, @string expected, @string actual, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.YAMLEqf(TestingTᴠTestingT.ᐧFrom(t), expected, actual, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Zero(TestingT t, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Zero(TestingTᴠTestingT.ᐧFrom(t), i, msgAndArgs.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

public static partial void Zerof(TestingT t, any i, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (Δassert.Zerof(TestingTᴠTestingT.ᐧFrom(t), i, msg, args.ꓸꓸꓸ)) {
        return;
    }
    t.FailNow();
}

} // end require_package
