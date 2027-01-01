namespace go.github.com.gorilla;

using http = net.http_package;
using strings = strings_package;
using net;
using ꓸꓸꓸMiddlewareFunc = variadic<mux_package.MiddlewareFunc>;

partial class mux_package {

public delegate http.Handler MiddlewareFunc(http.Handler _);

partial interface middleware {
    http.Handler Middleware(http.Handler handler);
}

internal static partial http.Handler Middleware⁔(/*this*/ MiddlewareFunc mw, http.Handler handler) {
    return mw(handler);
}

internal static void Use⁔(/*this*/ ref Router r, params ꓸꓸꓸMiddlewareFunc mwfʗp) {
    var mwf = mwfʗp.sslice();

    foreach (var (_, fn) in range(mwf)) {
        r.middlewares = append(r.middlewares, (middleware)(new MiddlewareFuncᴠmiddleware(fn)));
    }
}

internal static void useInterface⁔(/*this*/ ref Router r, middleware mw) {
    r.middlewares = append(r.middlewares, mw);
}

public static MiddlewareFunc CORSMethodMiddleware(ж<Router> r) {
    return [GoFunc("CORSMethodMiddleware.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("CORSMethodMiddleware.func1.1")] (http.ResponseWriter w, ж<http.Request> req) => {
            var (allMethods, err) = getAllMethodsForRoute(ref (r).DerefOrNull(), req);
            if (err == nil) {
                foreach (var (_, v) in range(allMethods)) {
                    if (v == http.MethodOptions) {
                        w.Header().Set("Access-Control-Allow-Methods", strings.Join(allMethods, ","));
                    }
                }
            }

            next.ServeHTTP(w, req);
        }));
}

internal static (slice<@string>, error) getAllMethodsForRoute(ref Router r, ж<http.Request> req) {
    slice<@string> allMethods = default;

    foreach (var (_, route) in range(r.routes)) {
        ref var match = ref heap(new RouteMatch(), out var Ꮡmatch);
        if (route.Match(req, Ꮡmatch) || AreEqual(match.MatchErr, ErrMethodMismatch)) {
            var (methods, err) = route.GetMethods();
            if (err != nil) {
                return (default, err);
            }

            allMethods = appendꓸꓸꓸ(allMethods, methods);
        }
    }

    return (allMethods, default);
}

} // end mux_package
