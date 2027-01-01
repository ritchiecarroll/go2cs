namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

public static Func<http.Handler, http.Handler> SetHeader(@string key, @string value) {
    return [GoFunc("SetHeader.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("SetHeader.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            w.Header().Set(key, value);
            next.ServeHTTP(w, r);
        }));
}

public static Func<http.Handler, http.Handler> AllowContentType(params ꓸꓸꓸstring contentTypesʗp) {
    var contentTypes = contentTypesʗp.sslice();

    var allowedContentTypes = new map<@string, EmptyStruct>(len(contentTypes));
    foreach (var (_, ctype) in range(contentTypes)) {
        allowedContentTypes[strings.TrimSpace(strings.ToLower(ctype))] = new EmptyStruct();
    }

    var allowedContentTypesʗ1 = allowedContentTypes;
    return [GoFunc("AllowContentType.func1")] (http.Handler next) => {
        var allowedContentTypesʗ2 = allowedContentTypesʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("AllowContentType.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            if (r.ContentLength == 0) {
                next.ServeHTTP(w, r);
                return;
            }

            var (s, _, _) = strings.Cut(r.Header.Get("Content-Type"), ";");
            s = strings.ToLower(strings.TrimSpace(s));

            var (_, ok) = allowedContentTypesʗ2[s, ꟷ]; if (ok) {
                next.ServeHTTP(w, r);
                return;
            }

            w.WriteHeader(http.StatusUnsupportedMediaType);
        }));
    };
}

} // end middleware_package
