namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using http = go.net.http_package;
using strings = strings_package;
using chi = go.github.com.go_chi.chi.v5.chi_package;
using go.github.com.go_chi.chi.v5;
using go.net;

partial class middleware_package {

public static ж<contextKey> URLFormatCtxKey = Ꮡ(new contextKey("URLFormat"));

public static http.Handler URLFormat(http.Handler next) {
    var fn = [GoFunc("URLFormat.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        var ctx = r.Context();

        @string format = default;
        @string path = r.URL.Path;

        var rctx = chi.RouteContext(r.Context());
        if (rctx != nil && rctx.RoutePath != ""u8) {
            path = rctx.RoutePath;
        }

        if (strings.Index(path, ".") > 0) {
            nint @base = strings.LastIndex(path, "/");
            nint idx = strings.LastIndex(path.slice(@base), ".");

            if (idx > 0) {
                idx += @base;
                format = path.slice(idx + 1);

                if (rctx != nil) {
                    rctx.RoutePath = path.slice(0, idx);
                }
            }
        }

        r = r.WithContext(context.WithValue(ctx, URLFormatCtxKey.OrTypedNil(), format));

        next.ServeHTTP(w, r);
    };
    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

} // end middleware_package
