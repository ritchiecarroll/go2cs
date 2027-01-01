namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> Heartbeat(@string endpoint) {
    var f = [GoFunc("Heartbeat.func1")] http.Handler (http.Handler h) => {
        var fn = [GoFunc("Heartbeat.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            if ((r.Method == "GET"u8 || r.Method == "HEAD"u8) && strings.EqualFold(r.URL.Path, endpoint)) {
                w.Header().Set("Content-Type", "text/plain");
                w.WriteHeader(http.StatusOK);
                w.Write(slice<byte>("."u8));
                return;
            }
            h.ServeHTTP(w, r);
        };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
    return f;
}

} // end middleware_package
