namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using go.net;
using io = io_package;

partial class middleware_package {

public static Func<http.Handler, http.Handler> RequestSize(int64 bytes) {
    var f = [GoFunc("RequestSize.func1")] http.Handler (http.Handler h) => {
        var fn = [GoFunc("RequestSize.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            r.Body = http.MaxBytesReader(w, r.Body, bytes);
            h.ServeHTTP(w, r);
        };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
    return f;
}

} // end middleware_package
