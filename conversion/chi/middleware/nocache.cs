namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using time = time_package;
using go.net;

partial class middleware_package {

internal static @string epoch = time.Unix(0, 0).UTC().Format(http.TimeFormat);

internal static map<@string, @string> noCacheHeaders = new map<@string, @string>{
    ["Expires"] = epoch,
    ["Cache-Control"] = "no-cache, no-store, no-transform, must-revalidate, private, max-age=0",
    ["Pragma"] = "no-cache",
    ["X-Accel-Expires"] = "0"
};

internal static slice<@string> etagHeaders = [
    "ETag",
    "If-Modified-Since",
    "If-Match",
    "If-None-Match",
    "If-Range",
    "If-Unmodified-Since"
];

public static http.Handler NoCache(http.Handler h) {
    var fn = [GoFunc("NoCache.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        foreach (var (_, v) in range(etagHeaders)) {
            if (r.Header.Get(v) != ""u8) {
                r.Header.Del(v);
            }
        }

        foreach (var (k, v) in noCacheHeaders) {
            w.Header().Set(k, v);
        }

        h.ServeHTTP(w, r);
    };

    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

} // end middleware_package
