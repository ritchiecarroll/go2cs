namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> New(http.Handler h) {
    return [GoFunc("New.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("New.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            h.ServeHTTP(w, r);
        }));
}

public partial struct contextKey {
    internal @string name;
}

internal static @string String⁔(/*this*/ ref contextKey k) {
    return "chi/middleware context value "u8 + k.name;
}

} // end middleware_package
