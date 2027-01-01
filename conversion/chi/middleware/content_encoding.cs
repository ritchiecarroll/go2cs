namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

public static Func<http.Handler, http.Handler> AllowContentEncoding(params ꓸꓸꓸstring contentEncodingʗp) {
    var contentEncoding = contentEncodingʗp.sslice();

    var allowedEncodings = new map<@string, EmptyStruct>(len(contentEncoding));
    foreach (var (_, encoding) in range(contentEncoding)) {
        allowedEncodings[strings.TrimSpace(strings.ToLower(encoding))] = new EmptyStruct();
    }
    var allowedEncodingsʗ1 = allowedEncodings;
    return [GoFunc("AllowContentEncoding.func1")] (http.Handler next) => {
        var allowedEncodingsʗ2 = allowedEncodingsʗ1;
        var fn = [GoFunc("AllowContentEncoding.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            var requestEncodings = r.Header["Content-Encoding"];
            if (r.ContentLength == 0) {
                next.ServeHTTP(w, r);
                return;
            }
            foreach (var (_, encoding) in range(requestEncodings)) {
                var (_, ok) = allowedEncodingsʗ2[strings.TrimSpace(strings.ToLower(encoding)), ꟷ]; if (!ok) {
                    w.WriteHeader(http.StatusUnsupportedMediaType);
                    return;
                }
            }
            next.ServeHTTP(w, r);
        };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
}

} // end middleware_package
