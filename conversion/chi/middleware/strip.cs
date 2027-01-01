namespace go.github.com.go_chi.chi.v5;

using fmt = fmt_package;
using http = go.net.http_package;
using strings = strings_package;
using chi = go.github.com.go_chi.chi.v5.chi_package;
using context = context_package;
using go.github.com.go_chi.chi.v5;
using go.net;

partial class middleware_package {

public static http.Handler StripSlashes(http.Handler next) {
    var fn = [GoFunc("StripSlashes.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        @string path = default;
        var rctx = chi.RouteContext(r.Context());
        if (rctx != nil && rctx.RoutePath != ""u8) {
            path = rctx.RoutePath;
        } else {
            path = r.URL.Path;
        }
        if (len(path) > 1 && path[len(path) - 1] == '/') {
            @string newPath = path.slice(0, len(path) - 1);
            if (rctx == nil) {
                r.URL.Path = newPath;
            } else {
                rctx.RoutePath = newPath;
            }
        }
        next.ServeHTTP(w, r);
    };
    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

public static http.Handler RedirectSlashes(http.Handler next) {
    var fn = [GoFunc("RedirectSlashes.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        @string path = default;
        var rctx = chi.RouteContext(r.Context());
        if (rctx != nil && rctx.RoutePath != ""u8) {
            path = rctx.RoutePath;
        } else {
            path = r.URL.Path;
        }

        if (len(path) > 1 && path[len(path) - 1] == '/') {
            path = strings.ReplaceAll(path, @"\", @"/");

            @string pathΔ1 = "/"u8 + strings.Trim(path, "/");

            if (r.URL.RawQuery != ""u8) {
                pathΔ1 = fmt.Sprintf("%s?%s"u8, pathΔ1, r.URL.RawQuery);
            }
            http.Redirect(w, r, pathΔ1, 301);
            return;
        }

        next.ServeHTTP(w, r);
    };
    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

public static Func<http.Handler, http.Handler> StripPrefix(@string prefix) {
    return [GoFunc("StripPrefix.func1")] (http.Handler next) => http.StripPrefix(prefix, next);
}

} // end middleware_package
