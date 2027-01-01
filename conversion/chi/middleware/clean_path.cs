namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using path = path_package;
using chi = go.github.com.go_chi.chi.v5.chi_package;
using context = context_package;
using go.github.com.go_chi.chi.v5;
using go.net;

partial class middleware_package {

public static http.Handler CleanPath(http.Handler next) {
    return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("CleanPath.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        var rctx = chi.RouteContext(r.Context());

        @string routePath = rctx.RoutePath;
        if (routePath == ""u8) {
            if (r.URL.RawPath != ""u8) {
                routePath = r.URL.RawPath;
            } else {
                routePath = r.URL.Path;
            }
            rctx.RoutePath = path.Clean(routePath);
        }

        next.ServeHTTP(w, r);
    }));
}

} // end middleware_package
