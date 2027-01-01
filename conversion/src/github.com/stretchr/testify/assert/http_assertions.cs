namespace go.github.com.stretchr.testify;

using fmt = fmt_package;
using http = net.http_package;
using httptest = net.http.httptest_package;
using url = net.url_package;
using strings = strings_package;
using io = io_package;
using net;
using net.http;
using ꓸꓸꓸany = variadic<any>;

partial class assert_package {

internal static partial (nint, error) httpCode(http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values) {
    var w = httptest.NewRecorder();
    var (req, err) = http.NewRequest(method, urlΔ1, new http_noBodyᴠReader(http.NoBody));
    if (err != nil) {
        return (-1, err);
    }
    var evalᴛ1 = values.Encode();
    req.URL.RawQuery = evalᴛ1;
    handler(new httptest_ResponseRecorderжResponseWriter(w), req);
    return (w.Code, default);
}

public static partial bool HTTPSuccess(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (code, err) = httpCode(handler, method, urlΔ1, values);
    if (err != nil) {
        Fail(t, fmt.Sprintf("Failed to build test request, got error: %s"u8, err), msgAndArgs.ꓸꓸꓸ);
    }

    var isSuccessCode = code >= http.StatusOK && code <= http.StatusPartialContent;
    if (!isSuccessCode) {
        Fail(t, fmt.Sprintf("Expected HTTP success status code for %q but received %d"u8, urlΔ1 + "?" + values.Encode(), code), msgAndArgs.ꓸꓸꓸ);
    }

    return isSuccessCode;
}

public static partial bool HTTPRedirect(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (code, err) = httpCode(handler, method, urlΔ1, values);
    if (err != nil) {
        Fail(t, fmt.Sprintf("Failed to build test request, got error: %s"u8, err), msgAndArgs.ꓸꓸꓸ);
    }

    var isRedirectCode = code >= http.StatusMultipleChoices && code <= http.StatusTemporaryRedirect;
    if (!isRedirectCode) {
        Fail(t, fmt.Sprintf("Expected HTTP redirect status code for %q but received %d"u8, urlΔ1 + "?" + values.Encode(), code), msgAndArgs.ꓸꓸꓸ);
    }

    return isRedirectCode;
}

public static partial bool HTTPError(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (code, err) = httpCode(handler, method, urlΔ1, values);
    if (err != nil) {
        Fail(t, fmt.Sprintf("Failed to build test request, got error: %s"u8, err), msgAndArgs.ꓸꓸꓸ);
    }

    var isErrorCode = code >= http.StatusBadRequest;
    if (!isErrorCode) {
        Fail(t, fmt.Sprintf("Expected HTTP error status code for %q but received %d"u8, urlΔ1 + "?" + values.Encode(), code), msgAndArgs.ꓸꓸꓸ);
    }

    return isErrorCode;
}

public static partial bool HTTPStatusCode(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, nint statuscode, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (code, err) = httpCode(handler, method, urlΔ1, values);
    if (err != nil) {
        Fail(t, fmt.Sprintf("Failed to build test request, got error: %s"u8, err), msgAndArgs.ꓸꓸꓸ);
    }

    var successful = code == statuscode;
    if (!successful) {
        Fail(t, fmt.Sprintf("Expected HTTP status code %d for %q but received %d"u8, statuscode, urlΔ1 + "?" + values.Encode(), code), msgAndArgs.ꓸꓸꓸ);
    }

    return successful;
}

public static partial @string HTTPBody(http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values) {
    var w = httptest.NewRecorder();
    if (len(values) > 0) {
        urlΔ1 += "?"u8 + values.Encode();
    }
    var (req, err) = http.NewRequest(method, urlΔ1, new http_noBodyᴠReader(http.NoBody));
    if (err != nil) {
        return "";
    }
    handler(new httptest_ResponseRecorderжResponseWriter(w), req);
    return w.Body.String();
}

public static partial bool HTTPBodyContains(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string body = HTTPBody(handler, method, urlΔ1, values);

    var contains = strings.Contains(body, fmt.Sprint(str));
    if (!contains) {
        Fail(t, fmt.Sprintf("Expected response body for %q to contain %q but found %q"u8, urlΔ1 + "?" + values.Encode(), str, body), msgAndArgs.ꓸꓸꓸ);
    }

    return contains;
}

public static partial bool HTTPBodyNotContains(TestingT t, http.HandlerFunc handler, @string method, @string urlΔ1, url.Values values, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string body = HTTPBody(handler, method, urlΔ1, values);

    var contains = strings.Contains(body, fmt.Sprint(str));
    if (contains) {
        Fail(t, fmt.Sprintf("Expected response body for %q to NOT contain %q but found %q"u8, urlΔ1 + "?" + values.Encode(), str, body), msgAndArgs.ꓸꓸꓸ);
    }

    return !contains;
}

} // end assert_package
