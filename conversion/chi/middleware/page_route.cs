namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> PageRoute(@string path, http.Handler handler) {
    return [GoFunc("PageRoute.func1")] (http.Handler next) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("PageRoute.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            if (r.Method == "GET"u8 && strings.EqualFold(r.URL.Path, path)) {
                handler.ServeHTTP(w, r);
                return;
            }
            next.ServeHTTP(w, r);
        }));
}

} // end middleware_package
