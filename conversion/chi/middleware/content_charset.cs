namespace go.github.com.go_chi.chi.v5;

using mime = mime_package;
using http = go.net.http_package;
using slices = slices_package;
using strings = strings_package;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

public static Func<http.Handler, http.Handler> ContentCharset(params ꓸꓸꓸstring charsetsʗp) {
    var charsets = charsetsʗp.slice();

    foreach (var (i, c) in range(charsets)) {
        charsets[i] = strings.ToLower(c);
    }

    var charsetsʗ1 = charsets;
    return [GoFunc("ContentCharset.func1")] (http.Handler next) => {
        var charsetsʗ2 = charsetsʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("ContentCharset.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            if (r.ContentLength == 0) {
                next.ServeHTTP(w, r);
                return;
            }

            if (!contentEncoding(r.Header.Get("Content-Type"), charsetsʗ2.ꓸꓸꓸ)) {
                w.WriteHeader(http.StatusUnsupportedMediaType);
                return;
            }

            next.ServeHTTP(w, r);
        }));
    };
}

internal static bool contentEncoding(@string ce, params ꓸꓸꓸstring charsetsʗp) {
    var charsets = charsetsʗp.slice();

    var (_, @params, err) = mime.ParseMediaType(ce);
    if (err == nil) {
        return slices.Contains(charsets, strings.ToLower(@params["charset"]));
    }

    (_, ce) = split(strings.ToLower(ce), ";");
    (_, ce) = split(ce, "charset=");
    (ce, _) = split(ce, ";");
    return slices.Contains(charsets, ce);
}

internal static (@string, @string) split(@string str, @string sep) {
    var (a, b, found) = strings.Cut(str, sep);
    a = strings.TrimSpace(a);
    if (found) {
        b = strings.TrimSpace(b);
    }

    return (a, b);
}

} // end middleware_package
