namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using net = net_package;
using http = go.net.http_package;
using netip = go.net.netip_package;
using slices = slices_package;
using strings = strings_package;
using go.net;
using iter = iter_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class middleware_package {

internal static ж<contextKey> clientIPCtxKey = Ꮡ(new contextKey("clientIP"));

internal static readonly @string xForwardedForHeader = "X-Forwarded-For"u8;

public static Func<http.Handler, http.Handler> ClientIPFromHeader(@string trustedHeader, params ꓸꓸꓸstring trustedIPPrefixesʗp) {
    var trustedIPPrefixes = trustedIPPrefixesʗp.slice();

    @string header = http.CanonicalHeaderKey(trustedHeader);
    var prefixes = mustParsePrefixes(trustedIPPrefixes);
    var prefixesʗ1 = prefixes;
    return [GoFunc("ClientIPFromHeader.func1")] (http.Handler h) => {
        var prefixesʗ2 = prefixesʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("ClientIPFromHeader.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            netip.Addr found = default;
            var (peer, untrusted) = untrustedPeer(ref (r).DerefOrNull(), prefixesʗ2); if (untrusted) {
                found = peer;
            } else if (r.Header.Values(header) is var values && len(values) > 0) {
                (found, _) = parseHeaderAddr(values[len(values) - 1]);
            }
            if (found.IsValid()) {
                r = r.WithContext(context.WithValue(r.Context(), clientIPCtxKey.OrTypedNil(), found));
            }
            h.ServeHTTP(w, r);
        }));
    };
}

public static Func<http.Handler, http.Handler> ClientIPFromXFF(params ꓸꓸꓸstring trustedIPPrefixesʗp) {
    var trustedIPPrefixes = trustedIPPrefixesʗp.slice();

    if (len(trustedIPPrefixes) == 0) {
        throw panic("middleware.ClientIPFromXFF: at least one trusted IP prefix is required; use ClientIPFromXFFTrustedProxies(1) to trust any peer");
    }
    var prefixes = mustParsePrefixes(trustedIPPrefixes);
    var prefixesʗ1 = prefixes;
    return [GoFunc("ClientIPFromXFF.func1")] (http.Handler h) => {
        var prefixesʗ2 = prefixesʗ1;
        return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("ClientIPFromXFF.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            ref var found = ref heap(new netip.Addr(), out var Ꮡfound);
            {
                var (peer, untrusted) = untrustedPeer(ref (r).DerefOrNull(), prefixesʗ2); if (untrusted) {
                    Ꮡfound.Value = peer;
                } else {
                    var prefixesʗ3 = prefixesʗ2;
                    walkXFF(r.Header[xForwardedForHeader], [GoFunc("ClientIPFromXFF.func1.1.1")] (@string v) => {
                        var (ip, ok) = parseHeaderAddr(v);
                        if (!ok) {
                            return true;
                        }
                        if (inAnyPrefix(ip, prefixesʗ3)) {
                            return false;
                        }
                        Ꮡfound.Value = ip;
                        return true;
                    });
                }
            }
            if (Ꮡfound.Value.IsValid()) {
                r = r.WithContext(context.WithValue(r.Context(), clientIPCtxKey.OrTypedNil(), Ꮡfound.Value));
            }
            h.ServeHTTP(w, r);
        }));
    };
}

public static Func<http.Handler, http.Handler> ClientIPFromXFFTrustedProxies(nint numTrustedProxies) {
    if (numTrustedProxies < 1) {
        throw panic("middleware.ClientIPFromXFFTrustedProxies: numTrustedProxies must be >= 1");
    }
    return [GoFunc("ClientIPFromXFFTrustedProxies.func1")] (http.Handler h) => new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("ClientIPFromXFFTrustedProxies.func1.1")] (http.ResponseWriter w, ж<http.Request> r) => {
            nint n = numTrustedProxies;
            @string entry = default;
            walkXFF(r.Header[xForwardedForHeader], [GoFunc("ClientIPFromXFFTrustedProxies.func1.1.1")] (@string v) => {
                n--;
                if (n == 0) {
                    entry = v;
                    return true;
                }
                return false;
            });
            if (entry != ""u8) {
                var (ip, ok) = parseHeaderAddr(entry); if (ok) {
                    r = r.WithContext(context.WithValue(r.Context(), clientIPCtxKey.OrTypedNil(), ip));
                }
            }
            h.ServeHTTP(w, r);
        }));
}

public static http.Handler ClientIPFromRemoteAddr(http.Handler h) {
    return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("ClientIPFromRemoteAddr.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        var (ip, ok) = parseRemoteAddr(r.RemoteAddr); if (ok) {
            r = r.WithContext(context.WithValue(r.Context(), clientIPCtxKey.OrTypedNil(), ip));
        }
        h.ServeHTTP(w, r);
    }));
}

public static @string GetClientIP(context.Context ctx) {
    var ip = GetClientIPAddr(ctx);
    if (!ip.IsValid()) {
        return "";
    }
    return ip.String();
}

public static partial netip.Addr GetClientIPAddr(context.Context ctx) {
    var (ip, _) = ctx.Value(clientIPCtxKey.OrTypedNil())._<netip.Addr>(ᐧ);
    return ip;
}

internal static void walkXFF(slice<@string> headers, Func<@string, bool> visit) {
    // for _, h := range slices.Backward(headers)
    var seqᴛ1 = slices.Backward<slice<@string>, @string>(headers);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("walkXFF-range1")] (nint _, @string h) => {
        rangeᴛ1.Enter();
        while (h != ""u8) {
            @string v = default;
            nint i = strings.LastIndexByte(h, (byte)','); if (i >= 0) {
                (v, h) = (h.slice(i + 1), h.slice(0, i));
            } else {
                (v, h) = (h, "");
            }
            v = strings.TrimSpace(v);
            if (v == ""u8) {
                continue;
            }
            if (visit(v)) {
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return;
    }
}

internal static slice<netip.Prefix> mustParsePrefixes(slice<@string> cidrs) {
    var prefixes = new slice<netip.Prefix>(len(cidrs));
    foreach (var (i, p) in range(cidrs)) {
        prefixes[i] = netip.MustParsePrefix(p);
    }
    return prefixes;
}

internal static (netip.Addr peer, bool untrusted) untrustedPeer(ref http.Request r, slice<netip.Prefix> prefixes) {
    netip.Addr peer = default;

    if (len(prefixes) == 0) {
        return (new netip.Addr(), false);
    }
    (peer, var ok) = parseRemoteAddr(r.RemoteAddr);
    if (!ok) {
        return (new netip.Addr(), true);
    }
    return (peer, !inAnyPrefix(peer.WithZone(""), prefixes));
}

internal static (netip.Addr, bool) parseRemoteAddr(@string remoteAddr) {
    var (host, _, err) = net.SplitHostPort(remoteAddr);
    if (err != nil) {
        host = remoteAddr;
    }
    (var ip, err) = netip.ParseAddr(host);
    if (err != nil) {
        return (new netip.Addr(), false);
    }
    return (ip.Unmap(), true);
}

internal static bool inAnyPrefix(netip.Addr ip, slice<netip.Prefix> prefixes) {
    foreach (var (_, p) in range(prefixes)) {
        if (p.Contains(ip)) {
            return true;
        }
    }
    return false;
}

internal static (netip.Addr, bool) parseHeaderAddr(@string s) {
    var (ip, err) = netip.ParseAddr(s);
    if (err != nil) {
        return (new netip.Addr(), false);
    }
    return (ip.Unmap().WithZone(""), true);
}

} // end middleware_package
