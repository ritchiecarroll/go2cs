namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using rand = crypto.rand_package;
using base64 = encoding.base64_package;
using fmt = fmt_package;
using http = go.net.http_package;
using os = os_package;
using strings = strings_package;
using atomic = go.sync.atomic_package;
using crypto;
using encoding;
using go.net;
using go.sync;

partial class middleware_package {

public partial struct ctxKeyRequestID /*num:nint*/;

public static ctxKeyRequestID RequestIDKey => 0;

public static readonly ж<@string> ᏑRequestIDHeader = new StaticBox<@string>("X-Request-Id");
public static ref @string RequestIDHeader => ref ((StaticBox<@string>)ᏑRequestIDHeader).ValueSlot;

internal static @string prefix;
internal static readonly ж<atomic.Uint64> Ꮡreqid = new StaticBox<atomic.Uint64>(default(atomic.Uint64));
internal static ref atomic.Uint64 reqid => ref ((StaticBox<atomic.Uint64>)Ꮡreqid).ValueSlot;

internal static void initΔ1() {
    var (hostname, err) = os.Hostname();
    if (hostname == ""u8 || err != nil) {
        hostname = "localhost";
    }
    array<byte> buf = new(12);
    @string b64 = default;
    while (len(b64) < 10) {
        rand.Read(buf[..]);
        b64 = base64.StdEncoding.EncodeToString(buf[..]);
        b64 = strings.NewReplacer("+", "", "/", "").Replace(b64);
    }

    prefix = fmt.Sprintf("%s/%s"u8, hostname, b64[0..10]);
}

public static http.Handler RequestID(http.Handler next) {
    var fn = [GoFunc("RequestID.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        var ctx = r.Context();
        @string requestID = r.Header.Get(RequestIDHeader);
        if (requestID == ""u8) {
            var myid = Ꮡreqid.Add(1);
            requestID = fmt.Sprintf("%s-%06d"u8, prefix, myid);
        }
        ctx = context.WithValue(ctx, RequestIDKey, requestID);
        next.ServeHTTP(w, r.WithContext(ctx));
    };
    return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
}

public static partial @string GetReqID(context.Context ctx) {
    if (ctx == nil) {
        return "";
    }
    var (reqID, ok) = ctx.Value(RequestIDKey)._<@string>(ᐧ); if (ok) {
        return reqID;
    }
    return "";
}

public static uint64 NextRequestID() {
    return Ꮡreqid.Add(1);
}

} // end middleware_package
