namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> Maybe(Func<http.Handler, http.Handler> mw, Func<ж<http.Request>, bool> maybeFn) {
    return [GoFunc("Maybe.func1")] (http.Handler next) => {
        var wrapped = mw(next);
        var wrappedʗ1 = wrapped;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("Maybe.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            if (maybeFn(r)) {
                wrappedʗ1.ServeHTTP(w, r);
            } else {
                next.ServeHTTP(w, r);
            }
        }));
    };
}

} // end middleware_package
