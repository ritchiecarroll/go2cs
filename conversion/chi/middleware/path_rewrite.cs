namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> PathRewrite(@string old, @string @new) {
    return [GoFunc("PathRewrite.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("PathRewrite.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            var evalᴛ1 = strings.Replace(r.URL.Path, old, @new, 1);
            r.URL.Path = evalᴛ1;
            next.ServeHTTP(w, r);
        }));
}

} // end middleware_package
