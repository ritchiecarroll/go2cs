namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using chi = go.github.com.go_chi.chi.v5.chi_package;
using context = context_package;
using go.github.com.go_chi.chi.v5;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> SupressNotFound(ж<chi.Mux> router) {
    return [GoFunc("SupressNotFound.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("SupressNotFound.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            var rctx = chi.RouteContext(r.Context());
            var evalᴛ1 = chi.NewRouteContext();
            var match = rctx.Routes.Match(evalᴛ1, r.Method, r.URL.Path);
            if (!match) {
                router.NotFoundHandler().ServeHTTP(w, r);
                return;
            }
            next.ServeHTTP(w, r);
        }));
}

} // end middleware_package
