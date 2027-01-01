namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using http = go.net.http_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> WithValue(any key, any val) {
    return [GoFunc("WithValue.func1")] (http.Handler next) => {
        var fn = [GoFunc("WithValue.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            r = r.WithContext(context.WithValue(r.Context(), key, val));
            next.ServeHTTP(w, r);
        };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
}

} // end middleware_package
