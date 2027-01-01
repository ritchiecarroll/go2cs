namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strconv = strconv_package;
using time = time_package;
using context = context_package;
using go.net;

partial class middleware_package {

internal static readonly @string errCapacityExceeded = "Server capacity exceeded."u8;
internal static readonly @string errTimedOut = "Timed out while waiting for a pending request to complete."u8;
internal static readonly @string errContextCanceled = "Context was canceled."u8;

internal static time.Duration defaultBacklogTimeout = (time.Duration)(60000000000L);

partial struct ThrottleOpts {
    public Func<bool, time.Duration> RetryAfterFn;
    public nint Limit;
    public nint BacklogLimit;
    public time.Duration BacklogTimeout;
    public nint StatusCode;
}

public static Func<http.Handler, http.Handler> Throttle(nint limit) {
    return ThrottleWithOpts(new ThrottleOpts(Limit: limit, BacklogTimeout: defaultBacklogTimeout));
}

public static Func<http.Handler, http.Handler> ThrottleBacklog(nint limit, nint backlogLimit, time.Duration backlogTimeout) {
    return ThrottleWithOpts(new ThrottleOpts(Limit: limit, BacklogLimit: backlogLimit, BacklogTimeout: backlogTimeout));
}

public static Func<http.Handler, http.Handler> ThrottleWithOpts(ThrottleOpts opts) {
    if (opts.Limit < 1) {
        throw panic("chi/middleware: Throttle expects limit > 0");
    }

    if (opts.BacklogLimit < 0) {
        throw panic("chi/middleware: Throttle expects backlogLimit to be positive");
    }

    nint statusCode = opts.StatusCode;
    if (statusCode == 0) {
        statusCode = http.StatusTooManyRequests;
    }

    ref var t = ref heap<throttler>(new throttler(
        tokens: new channel<token>(opts.Limit),
        backlogTokens: new channel<token>(opts.Limit + opts.BacklogLimit),
        backlogTimeout: opts.BacklogTimeout,
        statusCode: statusCode,
        retryAfterFn: opts.RetryAfterFn
    ), out var Ꮡt);

    for (nint i = 0; i < opts.Limit + opts.BacklogLimit; i++) {
        if (i < opts.Limit) {
            t.tokens.ᐸꟷ(new token());
        }
        t.backlogTokens.ᐸꟷ(new token());
    }

    var tʗ1 = t;
    return [GoFunc("ThrottleWithOpts.func1")] (http.Handler next) => {
        var tʗ2 = tʗ1;
        var fn = [GoFunc("ThrottleWithOpts.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => { GoFrame ᒐ = default; try {
            var ctx = r.Context();

            var selᴛ1 = ctx.Done();
            var selᴛ2 = tʗ2.backlogTokens;
            switch (builtin.trySelect(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
            case 0 when selᴛ1.ꟷᐳ(out _): {
                tʗ2.setRetryAfterHeaderIfNeeded(w, true);
                http.Error(w, errContextCanceled, tʗ2.statusCode);
                return;
            }
            case 1 when selᴛ2.ꟷᐳ(out var btokᴛ1): {
                ref var btok = ref heap(btokᴛ1, out var Ꮡbtok);
                var btokʗ1 = btok;
                var tʗ3 = tʗ2;
                defer([GoFunc("ThrottleWithOpts.func1.1.1")] () => {
                    tʗ3.backlogTokens.ᐸꟷ(btokʗ1);
                }, ref ᒐ);

                var selᴛ3 = tʗ2.tokens;
                switch (builtin.trySelect(ᐸꟷ(selᴛ3, ꓸꓸꓸ))) {
                case 0 when selᴛ3.ꟷᐳ(out var tokᴛ1): {
                    ref var tok = ref heap(tokᴛ1, out var Ꮡtok);
                    var tʗ4 = tʗ2;
                    var tokʗ1 = tok;
                    defer([GoFunc("ThrottleWithOpts.func1.1.2")] () => {
                        tʗ4.tokens.ᐸꟷ(tokʗ1);
                    }, ref ᒐ);
                    next.ServeHTTP(w, r);
                    return;
                }
                default: {
                    break;
                }}

                var timer = time.NewTimer(tʗ2.backlogTimeout);
                var selᴛ4 = timer.C;
                var selᴛ5 = ctx.Done();
                var selᴛ6 = tʗ2.tokens;
                switch (select(ᐸꟷ(selᴛ4, ꓸꓸꓸ), ᐸꟷ(selᴛ5, ꓸꓸꓸ), ᐸꟷ(selᴛ6, ꓸꓸꓸ))) {
                case 0 when selᴛ4.ꟷᐳ(out _): {
                    tʗ2.setRetryAfterHeaderIfNeeded(w, false);
                    http.Error(w, errTimedOut, tʗ2.statusCode);
                    return;
                }
                case 1 when selᴛ5.ꟷᐳ(out _): {
                    timer.Stop();
                    tʗ2.setRetryAfterHeaderIfNeeded(w, true);
                    http.Error(w, errContextCanceled, tʗ2.statusCode);
                    return;
                }
                case 2 when selᴛ6.ꟷᐳ(out var tokᴛ2): {
                    ref var tok = ref heap(tokᴛ2, out var Ꮡtok);
                    var tʗ5 = tʗ2;
                    var timerʗ1 = timer;
                    var tokʗ2 = tok;
                    defer([GoFunc("ThrottleWithOpts.func1.1.3")] () => {
                        timerʗ1.Stop();
                        tʗ5.tokens.ᐸꟷ(tokʗ2);
                    }, ref ᒐ);
                    next.ServeHTTP(w, r);
                    break;
                }}
                return;
            }
            default: {
                tʗ2.setRetryAfterHeaderIfNeeded(w, false);
                http.Error(w, errCapacityExceeded, tʗ2.statusCode);
                return;
            }}
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };

        return new http_HandlerFuncᴠHandler((fn is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null));
    };
}

partial struct token {
}

partial struct throttler {
    internal channel<token> tokens;
    internal channel<token> backlogTokens;
    internal Func<bool, time.Duration> retryAfterFn;
    internal time.Duration backlogTimeout;
    internal nint statusCode;
}

internal static partial void setRetryAfterHeaderIfNeeded⁔(/*this*/ throttler t, http.ResponseWriter w, bool ctxDone) {
    if (t.retryAfterFn == nil) {
        return;
    }
    var delay = t.retryAfterFn(ctxDone);
    var seconds = delay / time.Second;
    if (delay < 0) {
        seconds = 0;
    } else if (delay % time.Second != 0) {
        seconds++;
    }
    w.Header().Set("Retry-After", strconv.FormatInt((int64)seconds, 10));
}

} // end middleware_package
