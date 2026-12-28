namespace go.github.com.rs;

using log = log_package;
using http = net.http_package;
using os = os_package;
using strconv = strconv_package;
using strings = strings_package;
using @internal = go.github.com.rs.cors.internal_package;
using go.github.com.rs.cors;
using io = io_package;
using net;
using ꓸꓸꓸany = variadic<any>;

partial class cors_package {

internal static slice<@string> headerVaryOrigin = ["Origin"];
internal static slice<@string> headerOriginAll = ["*"];
internal static slice<@string> headerTrue = ["true"];

partial struct Options {
    public slice<@string> AllowedOrigins;
    public Func<@string, bool> AllowOriginFunc;
    public Func<ж<http.Request>, @string, bool> AllowOriginRequestFunc;
    public Func<ж<http.Request>, @string, (bool, slice<@string>)> AllowOriginVaryRequestFunc;
    public slice<@string> AllowedMethods;
    public slice<@string> AllowedHeaders;
    public slice<@string> ExposedHeaders;
    public nint MaxAge;
    public bool AllowCredentials;
    public bool AllowPrivateNetwork;
    public bool OptionsPassthrough;
    public nint OptionsSuccessStatus;
    public bool Debug;
    public Logger Logger;
}

partial interface Logger {
    void Printf(@string _Δp0, params ꓸꓸꓸany ʗp);
}

partial struct Cors {
    public Logger Log;
    internal slice<@string> allowedOrigins;
    internal slice<wildcard> allowedWOrigins;
    internal Func<ж<http.Request>, @string, (bool, slice<@string>)> allowOriginFunc;
    internal @internal.SortedSet allowedHeaders;
    internal slice<@string> allowedMethods;
    internal slice<@string> exposedHeaders;
    internal slice<@string> maxAge;
    internal bool allowedOriginsAll;
    internal bool allowedHeadersAll;
    internal nint optionsSuccessStatus;
    internal bool allowCredentials;
    internal bool allowPrivateNetwork;
    internal bool optionPassthrough;
    internal slice<@string> preflightVary;
}

public static ж<Cors> New(Options options) {
    var c = Ꮡ(new Cors(
        allowCredentials: options.AllowCredentials,
        allowPrivateNetwork: options.AllowPrivateNetwork,
        optionPassthrough: options.OptionsPassthrough,
        Log: options.Logger
    ));
    if (options.Debug && c.Log == nil) {
        c.Log = new log_LoggerжLogger(log.New(new os.FileжWriter(os.Stdout), "[cors] ", log.LstdFlags));
    }

    switch (ᐧ) {
    case {} when options.AllowOriginVaryRequestFunc != nil: {
        c.allowOriginFunc = options.AllowOriginVaryRequestFunc;
        break;
    }
    case {} when options.AllowOriginRequestFunc != nil: {
        var optionsʗ1 = options;
        c.allowOriginFunc = [GoFunc("New.func1")] (bool, slice<@string>) (ж<http.Request> r, @string origin) => (optionsʗ1.AllowOriginRequestFunc(r, origin), default);
        break;
    }
    case {} when options.AllowOriginFunc != nil: {
        var optionsʗ2 = options;
        c.allowOriginFunc = [GoFunc("New.func2")] (bool, slice<@string>) (ж<http.Request> r, @string origin) => (optionsʗ2.AllowOriginFunc(origin), default);
        break;
    }
    case {} when len(options.AllowedOrigins) is 0: {
        if (c.allowOriginFunc == nil) {
            c.allowedOriginsAll = true;
        }
        break;
    }
    default: {
        c.allowedOrigins = [];
        c.allowedWOrigins = [];
        foreach (var (_, vᴛ1) in range(options.AllowedOrigins)) {
            var origin = vᴛ1;

            origin = strings.ToLower(origin);
            if (origin == "*"u8) {
                c.allowedOriginsAll = true;
                c.allowedOrigins = default;
                c.allowedWOrigins = default;
                break;
            } else {
                nint i = strings.IndexByte(origin, (byte)'*'); if (i >= 0) {
                    var w = new wildcard(origin.slice(0, i), origin.slice(i + 1));
                    c.allowedWOrigins = append(c.allowedWOrigins, w);
                } else {
                    c.allowedOrigins = append(c.allowedOrigins, origin);
                }
            }
        }
        break;
    }}

    if (len(options.AllowedHeaders) == 0) {
        c.allowedHeaders = @internal.NewSortedSet("accept", "content-type", "x-requested-with");
    } else {
        var normalized = convert(options.AllowedHeaders, strings.ToLower);
        c.allowedHeaders = @internal.NewSortedSet(normalized.ꓸꓸꓸ);
        foreach (var (_, h) in range(options.AllowedHeaders)) {
            if (h == "*"u8) {
                c.allowedHeadersAll = true;
                c.allowedHeaders = new @internal.SortedSet();
                break;
            }
        }
    }

    if (len(options.AllowedMethods) == 0) {
        c.allowedMethods = [http.MethodGet, http.MethodPost, http.MethodHead];
    } else {
        c.allowedMethods = options.AllowedMethods;
    }

    if (options.OptionsSuccessStatus == 0) {
        c.optionsSuccessStatus = http.StatusNoContent;
    } else {
        c.optionsSuccessStatus = options.OptionsSuccessStatus;
    }

    if (len(options.ExposedHeaders) > 0) {
        c.exposedHeaders = slice<@string>([strings.Join(convert(options.ExposedHeaders, http.CanonicalHeaderKey), ", ")]);
    }

    if (c.allowPrivateNetwork) {
        c.preflightVary = ["Origin, Access-Control-Request-Method, Access-Control-Request-Headers, Access-Control-Request-Private-Network"];
    } else {
        c.preflightVary = ["Origin, Access-Control-Request-Method, Access-Control-Request-Headers"];
    }

    if (options.MaxAge > 0) {
        c.maxAge = slice<@string>([strconv.Itoa(options.MaxAge)]);
    } else if (options.MaxAge < 0) {
        c.maxAge = ["0"];
    }

    return c;
}

public static ж<Cors> Default() {
    return New(new Options());
}

public static ж<Cors> AllowAll() {
    return New(new Options(
        AllowedOrigins: ["*"],
        AllowedMethods: [
            http.MethodHead,
            http.MethodGet,
            http.MethodPost,
            http.MethodPut,
            http.MethodPatch,
            http.MethodDelete
        ],
        AllowedHeaders: ["*"],
        AllowCredentials: false
    ));
}

internal static http.Handler Handler⁔(/*this*/ ж<Cors> Ꮡc, http.Handler h) {
    return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("(*Cors).Handler.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        if (r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""u8) {
            Ꮡc.Value.logf("Handler: Preflight request");
            Ꮡc.Value.handlePreflight(w, r);
            if (Ꮡc.Value.optionPassthrough) {
                h.ServeHTTP(w, r);
            } else {
                w.WriteHeader(Ꮡc.Value.optionsSuccessStatus);
            }
        } else {
            Ꮡc.Value.logf("Handler: Actual request");
            Ꮡc.Value.handleActualRequest(w, r);
            h.ServeHTTP(w, r);
        }
    }));
}

internal static partial void HandlerFunc⁔(/*this*/ ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""u8) {
        c.logf("HandlerFunc: Preflight request");
        c.handlePreflight(w, Ꮡr);

        w.WriteHeader(c.optionsSuccessStatus);
    } else {
        c.logf("HandlerFunc: Actual request");
        c.handleActualRequest(w, Ꮡr);
    }
}

internal static partial void ServeHTTP⁔(/*this*/ ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr, http.HandlerFunc next) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""u8) {
        c.logf("ServeHTTP: Preflight request");
        c.handlePreflight(w, Ꮡr);
        if (c.optionPassthrough) {
            next(w, Ꮡr);
        } else {
            w.WriteHeader(c.optionsSuccessStatus);
        }
    } else {
        c.logf("ServeHTTP: Actual request");
        c.handleActualRequest(w, Ꮡr);
        next(w, Ꮡr);
    }
}

internal static partial void handlePreflight⁔(/*this*/ ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var headers = w.Header();
    @string origin = r.Header.Get("Origin");

    if (r.Method != http.MethodOptions) {
        c.logf("  Preflight aborted: %s!=OPTIONS", r.Method);
        return;
    }
    var (vary, foundΔ1) = headers["Vary", ꟷ]; if (foundΔ1) {
        headers["Vary"] = append(vary, c.preflightVary[0]);
    } else {
        headers["Vary"] = c.preflightVary;
    }
    var (allowed, additionalVaryHeaders) = c.isOriginAllowed(Ꮡr, origin);
    if (len(additionalVaryHeaders) > 0) {
        headers.Add("Vary", strings.Join(convert(additionalVaryHeaders, http.CanonicalHeaderKey), ", "));
    }

    if (origin == ""u8) {
        c.logf("  Preflight aborted: empty origin");
        return;
    }
    if (!allowed) {
        c.logf("  Preflight aborted: origin '%s' not allowed", origin);
        return;
    }

    @string reqMethod = r.Header.Get("Access-Control-Request-Method");
    if (!c.isMethodAllowed(reqMethod)) {
        c.logf("  Preflight aborted: method '%s' not allowed", reqMethod);
        return;
    }
    var (reqHeaders, found) = r.Header["Access-Control-Request-Headers", ꟷ];
    if (found && !c.allowedHeadersAll && !c.allowedHeaders.Accepts(reqHeaders)) {
        c.logf("  Preflight aborted: headers '%v' not allowed", reqHeaders);
        return;
    }
    if (c.allowedOriginsAll) {
        headers["Access-Control-Allow-Origin"] = headerOriginAll;
    } else {
        headers["Access-Control-Allow-Origin"] = r.Header["Origin"];
    }
    headers["Access-Control-Allow-Methods"] = r.Header["Access-Control-Request-Method"];
    if (found && len(reqHeaders[0]) > 0) {
        headers["Access-Control-Allow-Headers"] = reqHeaders;
    }
    if (c.allowCredentials) {
        headers["Access-Control-Allow-Credentials"] = headerTrue;
    }
    if (c.allowPrivateNetwork && r.Header.Get("Access-Control-Request-Private-Network") == "true"u8) {
        headers["Access-Control-Allow-Private-Network"] = headerTrue;
    }
    if (len(c.maxAge) > 0) {
        headers["Access-Control-Max-Age"] = c.maxAge;
    }
    c.logf("  Preflight response headers: %v", headers);
}

internal static partial void handleActualRequest⁔(/*this*/ ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var headers = w.Header();
    @string origin = r.Header.Get("Origin");

    var (allowed, additionalVaryHeaders) = c.isOriginAllowed(Ꮡr, origin);

    var vary = headers["Vary"]; if (vary == nil) {
        headers["Vary"] = headerVaryOrigin;
    } else {
        headers["Vary"] = append(vary, headerVaryOrigin[0]);
    }
    if (len(additionalVaryHeaders) > 0) {
        headers.Add("Vary", strings.Join(convert(additionalVaryHeaders, http.CanonicalHeaderKey), ", "));
    }
    if (origin == ""u8) {
        c.logf("  Actual request no headers added: missing origin");
        return;
    }
    if (!allowed) {
        c.logf("  Actual request no headers added: origin '%s' not allowed", origin);
        return;
    }

    if (!c.isMethodAllowed(r.Method)) {
        c.logf("  Actual request no headers added: method '%s' not allowed", r.Method);
        return;
    }
    if (c.allowedOriginsAll) {
        headers["Access-Control-Allow-Origin"] = headerOriginAll;
    } else {
        headers["Access-Control-Allow-Origin"] = r.Header["Origin"];
    }
    if (len(c.exposedHeaders) > 0) {
        headers["Access-Control-Expose-Headers"] = c.exposedHeaders;
    }
    if (c.allowCredentials) {
        headers["Access-Control-Allow-Credentials"] = headerTrue;
    }
    c.logf("  Actual response added headers: %v", headers);
}

internal static partial void logf⁔(/*this*/ ref Cors c, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    if (c.Log != nil) {
        c.Log.Printf(format, a.ꓸꓸꓸ);
    }
}

internal static bool OriginAllowed⁔(/*this*/ ref Cors c, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    @string origin = r.Header.Get("Origin");
    var (allowed, _) = c.isOriginAllowed(Ꮡr, origin);
    return allowed;
}

internal static (bool allowed, slice<@string> varyHeaders) isOriginAllowed⁔(/*this*/ ref Cors c, ж<http.Request> r, @string origin) {
    if (c.allowOriginFunc != nil) {
        return c.allowOriginFunc(r, origin);
    }
    if (c.allowedOriginsAll) {
        return (true, default);
    }
    origin = strings.ToLower(origin);
    foreach (var (_, o) in range(c.allowedOrigins)) {
        if (o == origin) {
            return (true, default);
        }
    }
    foreach (var (_, w) in range(c.allowedWOrigins)) {
        if (w.match(origin)) {
            return (true, default);
        }
    }
    return (false, default);
}

internal static bool isMethodAllowed⁔(/*this*/ ref Cors c, @string method) {
    if (len(c.allowedMethods) == 0) {
        return false;
    }
    if (method == http.MethodOptions) {
        return true;
    }
    foreach (var (_, m) in range(c.allowedMethods)) {
        if (m == method) {
            return true;
        }
    }
    return false;
}

} // end cors_package
