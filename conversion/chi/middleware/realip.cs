namespace go.github.com.go_chi.chi.v5;

using net = net_package;
using http = go.net.http_package;
using strings = strings_package;
using go.net;

partial class middleware_package {

internal static @string trueClientIP;
internal static void initᴛtrueClientIP() { trueClientIP = http.CanonicalHeaderKey("True-Client-IP"); }
internal static @string xForwardedFor;
internal static void initᴛxForwardedFor() { xForwardedFor = http.CanonicalHeaderKey("X-Forwarded-For"); }
internal static @string xRealIP;
internal static void initᴛxRealIP() { xRealIP = http.CanonicalHeaderKey("X-Real-IP"); }

public static http.Handler RealIP(http.Handler h) {
    var fn = [GoFunc("RealIP.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        @string rip = realIP(ref (r).DerefOrNull()); if (rip != ""u8) {
            r.RemoteAddr = rip;
        }
        h.ServeHTTP(w, r);
    };

    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

internal static @string realIP(ref http.Request r) {
    @string ip = default;

    @string tcip = r.Header.Get(trueClientIP); if (tcip != ""u8) {
        ip = tcip;
    } else {
        @string xrip = r.Header.Get(xRealIP); if (xrip != ""u8) {
            ip = xrip;
        } else {
            @string xff = r.Header.Get(xForwardedFor); if (xff != ""u8) {
                (ip, _, _) = strings.Cut(xff, ",");
            }
        }
    }
    if (ip == ""u8 || net.ParseIP(ip) == nil) {
        return "";
    }
    return ip;
}

} // end middleware_package
