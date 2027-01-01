namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using http = go.net.http_package;
using time = time_package;
using go.net;

partial class middleware_package {

public static Func<http.Handler, http.Handler> Timeout(time.Duration timeout) {
    return [GoFunc("Timeout.func1")] (http.Handler next) => {
        var fn = [GoFunc("Timeout.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => { GoFrame ᒐ = default; try {
            var (ctx, cancel) = context.WithTimeout(r.Context(), timeout);
            var cancelʗ1 = cancel;
            var ctxʗ1 = ctx;
            defer([GoFunc("Timeout.func1.1.1")] () => {
                cancelʗ1();
                if (AreEqual(ctxʗ1.Err(), context.DeadlineExceeded)) {
                    w.WriteHeader(http.StatusGatewayTimeout);
                }
            }, ref ᒐ);

            r = r.WithContext(ctx);
            next.ServeHTTP(w, r);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
}

} // end middleware_package
