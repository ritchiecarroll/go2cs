namespace go.github.com.gorilla;

using errors = errors_package;
using io = io_package;
using net = net_package;
using url = go.net.url_package;
using os = os_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using go.net;

partial class websocket_package {

partial struct proxy_direct {
}

internal static proxy_direct proxy_Direct = new proxy_direct();

internal static (net.Conn, error) Dial⁔(/*this*/ proxy_direct _, @string network, @string addr) {
    return net.Dial(network, addr);
}

partial struct proxy_PerHost {
    internal proxy_Dialer def, bypass;
    internal slice<ж<net.IPNet>> bypassNetworks;
    internal slice<net.IP> bypassIPs;
    internal slice<@string> bypassZones;
    internal slice<@string> bypassHosts;
}

internal static ж<proxy_PerHost> proxy_NewPerHost(proxy_Dialer defaultDialer, proxy_Dialer bypass) {
    return Ꮡ(new proxy_PerHost(
        def: defaultDialer,
        bypass: bypass
    ));
}

internal static partial (net.Conn c, error err) Dial⁔(/*this*/ ref proxy_PerHost p, @string network, @string addr) {
    error err = default;

    (var host, _, err) = net.SplitHostPort(addr);
    if (err != nil) {
        return (default, err);
    }

    return p.dialerForRequest(host).Dial(network, addr);
}

internal static proxy_Dialer dialerForRequest⁔(/*this*/ ref proxy_PerHost p, @string host) {
    var ip = net.ParseIP(host); if (ip != nil) {
        foreach (var (_, netΔ1) in range(p.bypassNetworks)) {
            if (netΔ1.Contains(ip)) {
                return p.bypass;
            }
        }
        foreach (var (_, bypassIP) in range(p.bypassIPs)) {
            if (bypassIP.Equal(ip)) {
                return p.bypass;
            }
        }
        return p.def;
    }

    foreach (var (_, zone) in range(p.bypassZones)) {
        if (strings.HasSuffix(host, zone)) {
            return p.bypass;
        }
        if (host == zone[1..]) {
            return p.bypass;
        }
    }
    foreach (var (_, bypassHost) in range(p.bypassHosts)) {
        if (bypassHost == host) {
            return p.bypass;
        }
    }
    return p.def;
}

internal static void AddFromString⁔(/*this*/ ref proxy_PerHost p, @string s) {
    var hosts = strings.Split(s, ",");
    foreach (var (_, vᴛ1) in range(hosts)) {
        var host = vᴛ1;

        host = strings.TrimSpace(host);
        if (len(host) == 0) {
            continue;
        }
        if (strings.Contains(host, "/")) {
            var (_, netΔ1, err) = net.ParseCIDR(host); if (err == nil) {
                p.AddNetwork(netΔ1);
            }
            continue;
        }
        var ip = net.ParseIP(host); if (ip != nil) {
            p.AddIP(ip);
            continue;
        }
        if (strings.HasPrefix(host, "*.")) {
            p.AddZone(host[1..]);
            continue;
        }
        p.AddHost(host);
    }
}

internal static void AddIP⁔(/*this*/ ref proxy_PerHost p, net.IP ip) {
    p.bypassIPs = append(p.bypassIPs, ip);
}

internal static void AddNetwork⁔(/*this*/ ref proxy_PerHost p, ж<net.IPNet> netΔ1) {
    p.bypassNetworks = append(p.bypassNetworks, netΔ1);
}

internal static void AddZone⁔(/*this*/ ref proxy_PerHost p, @string zone) {
    if (strings.HasSuffix(zone, ".")) {
        zone = zone.slice(0, len(zone) - 1);
    }
    if (!strings.HasPrefix(zone, ".")) {
        zone = "."u8 + zone;
    }
    p.bypassZones = append(p.bypassZones, zone);
}

internal static void AddHost⁔(/*this*/ ref proxy_PerHost p, @string host) {
    if (strings.HasSuffix(host, ".")) {
        host = host.slice(0, len(host) - 1);
    }
    p.bypassHosts = append(p.bypassHosts, host);
}

partial interface proxy_Dialer {
    (net.Conn c, error err) Dial(@string network, @string addr);
}

partial struct proxy_Auth {
    public @string User, Password;
}

internal static proxy_Dialer proxy_FromEnvironment() {
    @string allProxy = proxy_allProxyEnv.Get();
    if (len(allProxy) == 0) {
        return proxy_Direct;
    }

    var (proxyURL, err) = url.Parse(allProxy);
    if (err != nil) {
        return proxy_Direct;
    }
    (var proxy, err) = proxy_FromURL(proxyURL, proxy_Direct);
    if (err != nil) {
        return proxy_Direct;
    }

    @string noProxy = proxy_noProxyEnv.Get();
    if (len(noProxy) == 0) {
        return proxy;
    }

    var perHost = proxy_NewPerHost(proxy, proxy_Direct);
    perHost.AddFromString(noProxy);
    return new proxy_PerHostжproxy_Dialer(perHost);
}

internal static map<@string, Func<ж<url.URL>, proxy_Dialer, (proxy_Dialer, error)>> proxy_proxySchemes;

internal static void proxy_RegisterDialerType(@string scheme, Func<ж<url.URL>, proxy_Dialer, (proxy_Dialer, error)> f) {
    if (proxy_proxySchemes == nil) {
        proxy_proxySchemes = new map<@string, Func<ж<url.URL>, proxy_Dialer, (proxy_Dialer, error)>>();
    }
    proxy_proxySchemes[scheme] = f;
}

internal static (proxy_Dialer, error) proxy_FromURL(ж<url.URL> Ꮡu, proxy_Dialer forward) {
    ref var u = ref Ꮡu.DerefOrNull();

    ж<proxy_Auth> auth = default;
    if (u.User != nil) {
        auth = @new<proxy_Auth>();
        auth.User = u.User.Username();
        var (p, ok) = u.User.Password(); if (ok) {
            auth.Password = p;
        }
    }

    var exprᴛ1 = u.Scheme;
    switch (ᐧ) {
    case {} when exprᴛ1 == "socks5"u8: {
        return proxy_SOCKS5("tcp", u.Host, auth, forward);
    }}

    if (proxy_proxySchemes != nil) {
        var (f, ok) = proxy_proxySchemes[u.Scheme, ꟷ]; if (ok) {
            return f(Ꮡu, forward);
        }
    }

    return (default, errors.New("proxy: unknown scheme: "u8 + u.Scheme));
}

internal static ж<proxy_envOnce> proxy_allProxyEnv = Ꮡ(new proxy_envOnce(
    names: ["ALL_PROXY", "all_proxy"]
));
internal static ж<proxy_envOnce> proxy_noProxyEnv = Ꮡ(new proxy_envOnce(
    names: ["NO_PROXY", "no_proxy"]
));

partial struct proxy_envOnce {
    internal slice<@string> names;
    internal sync.Once once;
    internal @string val;
}

internal static @string Get⁔(/*this*/ ж<proxy_envOnce> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.Ꮡonce.Do(Ꮡe.init);
    return e.val;
}

internal static void init⁔(/*this*/ ref proxy_envOnce e) {
    foreach (var (_, n) in range(e.names)) {
        e.val = os.Getenv(n);
        if (e.val != ""u8) {
            return;
        }
    }
}

internal static (proxy_Dialer, error) proxy_SOCKS5(@string network, @string addr, ж<proxy_Auth> Ꮡauth, proxy_Dialer forward) {
    ref var auth = ref Ꮡauth.DerefOrNull();

    var s = Ꮡ(new proxy_socks5(
        network: network,
        addr: addr,
        forward: forward
    ));
    if (Ꮡauth != nil) {
        s.user = auth.User;
        s.password = auth.Password;
    }

    return (new proxy_socks5жproxy_Dialer(s), default);
}

partial struct proxy_socks5 {
    internal @string user, password;
    internal @string network, addr;
    internal proxy_Dialer forward;
}

internal static UntypedInt proxy_socks5Version => 5;

internal static UntypedInt proxy_socks5AuthNone => 0;
internal static UntypedInt proxy_socks5AuthPassword => 2;

internal static UntypedInt proxy_socks5Connect => 1;

internal static UntypedInt proxy_socks5IP4 => 1;
internal static UntypedInt proxy_socks5Domain => 3;
internal static UntypedInt proxy_socks5IP6 => 4;

internal static slice<@string> proxy_socks5Errors = [
    "",
    "general failure",
    "connection forbidden",
    "network unreachable",
    "host unreachable",
    "connection refused",
    "TTL expired",
    "command not supported",
    "address type not supported"
];

internal static (net.Conn, error) Dial⁔(/*this*/ ref proxy_socks5 s, @string network, @string addr) {
    switch (ᐧ) {
    case {} when network == "tcp"u8 || network == "tcp6"u8 || network == "tcp4"u8: {
        break;
    }
    default: {
        return (default, errors.New("proxy: no support for SOCKS5 proxy connections of type "u8 + network));
    }}

    var (conn, err) = s.forward.Dial(s.network, s.addr);
    if (err != nil) {
        return (default, err);
    }
    var errΔ1 = s.connect(conn, addr); if (errΔ1 != nil) {
        conn.Close();
        return (default, errΔ1);
    }
    return (conn, default);
}

internal static error connect⁔(/*this*/ ref proxy_socks5 s, net.Conn conn, @string target) {
    var (host, portStr, err) = net.SplitHostPort(target);
    if (err != nil) {
        return err;
    }

    (var port, err) = strconv.Atoi(portStr);
    if (err != nil) {
        return errors.New("proxy: failed to parse port number: "u8 + portStr);
    }
    if (port < 1 || port > 0xffff) {
        return errors.New("proxy: port number out of range: "u8 + portStr);
    }

    var buf = new slice<byte>(0, 6 + len(host));

    buf = append(buf, (byte)(proxy_socks5Version));
    if (len(s.user) > 0 && len(s.user) < 256 && len(s.password) < 256) {
        buf = append(buf, (byte)2, (byte)(proxy_socks5AuthNone), (byte)(proxy_socks5AuthPassword));
    } else {
        buf = append(buf, (byte)1, (byte)(proxy_socks5AuthNone));
    }

    var (_, errΔ1) = conn.Write(buf); if (errΔ1 != nil) {
        var evalᴛ1 = errΔ1.Error();
        return errors.New("proxy: failed to write greeting to SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ1);
    }

    var (_, errΔ2) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf[..2]); if (errΔ2 != nil) {
        var evalᴛ2 = errΔ2.Error();
        return errors.New("proxy: failed to read greeting from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ2);
    }
    if (buf[0] != 5) {
        var evalᴛ3 = strconv.Itoa((nint)buf[0]);
        return errors.New("proxy: SOCKS5 proxy at "u8 + s.addr + " has unexpected version "u8 + evalᴛ3);
    }
    if (buf[1] == 0xff) {
        return errors.New("proxy: SOCKS5 proxy at "u8 + s.addr + " requires authentication"u8);
    }

    if (buf[1] == proxy_socks5AuthPassword) {
        buf = buf[..0];
        buf = append(buf, (byte)1);
        buf = append(buf, (uint8)len(s.user));
        buf = append(buf, s.user.ꓸꓸꓸ);
        buf = append(buf, (uint8)len(s.password));
        buf = append(buf, s.password.ꓸꓸꓸ);

        var (_, errΔ3) = conn.Write(buf); if (errΔ3 != nil) {
            var evalᴛ4 = errΔ3.Error();
            return errors.New("proxy: failed to write authentication request to SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ4);
        }

        var (_, errΔ4) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf[..2]); if (errΔ4 != nil) {
            var evalᴛ5 = errΔ4.Error();
            return errors.New("proxy: failed to read authentication reply from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ5);
        }

        if (buf[1] != 0) {
            return errors.New("proxy: SOCKS5 proxy at "u8 + s.addr + " rejected username/password"u8);
        }
    }

    buf = buf[..0];
    buf = append(buf, (byte)(proxy_socks5Version), (byte)(proxy_socks5Connect), (byte)0);

    var ip = net.ParseIP(host); if (ip != nil) {
        var ip4 = ip.To4(); if (ip4 != nil) {
            buf = append(buf, (byte)(proxy_socks5IP4));
            ip = ip4;
        } else {
            buf = append(buf, (byte)(proxy_socks5IP6));
        }
        buf = appendꓸꓸꓸ(buf, ip);
    } else {
        if (len(host) > 255) {
            return errors.New("proxy: destination host name too long: "u8 + host);
        }
        buf = append(buf, (byte)(proxy_socks5Domain));
        buf = append(buf, (byte)len(host));
        buf = append(buf, host.ꓸꓸꓸ);
    }
    buf = append(buf, (byte)(port >> 8), (byte)port);

    var (_, errΔ5) = conn.Write(buf); if (errΔ5 != nil) {
        var evalᴛ6 = errΔ5.Error();
        return errors.New("proxy: failed to write connect request to SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ6);
    }

    var (_, errΔ6) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf[..4]); if (errΔ6 != nil) {
        var evalᴛ7 = errΔ6.Error();
        return errors.New("proxy: failed to read connect reply from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ7);
    }

    @string failure = "unknown error";
    if ((nint)buf[1] < len(proxy_socks5Errors)) {
        failure = proxy_socks5Errors[buf[1]];
    }

    if (len(failure) > 0) {
        return errors.New("proxy: SOCKS5 proxy at "u8 + s.addr + " failed to connect: "u8 + failure);
    }

    nint bytesToDiscard = 0;
    switch (buf[3]) {
    case var ᴛ when ᴛ == proxy_socks5IP4: {
        bytesToDiscard = net.IPv4len;
        break;
    }
    case var ᴛ when ᴛ == proxy_socks5IP6: {
        bytesToDiscard = net.IPv6len;
        break;
    }
    case var ᴛ when ᴛ == proxy_socks5Domain: {
        var (_, errΔ8) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf[..1]);
        if (errΔ8 != nil) {
            var evalᴛ8 = errΔ8.Error();
            return errors.New("proxy: failed to read domain length from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ8);
        }
        bytesToDiscard = (nint)buf[0];
        break;
    }
    default: {
        return errors.New("proxy: got unknown address type "u8 + strconv.Itoa((nint)buf[3]) + " from SOCKS5 proxy at "u8 + s.addr);
    }}

    if (cap(buf) < bytesToDiscard) {
        buf = new slice<byte>(bytesToDiscard);
    } else {
        buf = buf.slice(0, bytesToDiscard);
    }
    var (_, errΔ9) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf); if (errΔ9 != nil) {
        var evalᴛ9 = errΔ9.Error();
        return errors.New("proxy: failed to read address from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ9);
    }

    var (_, errΔ10) = io.ReadFull(net_ConnᴠReader.ᐧFrom(conn), buf[..2]); if (errΔ10 != nil) {
        var evalᴛ10 = errΔ10.Error();
        return errors.New("proxy: failed to read port from SOCKS5 proxy at "u8 + s.addr + ": "u8 + evalᴛ10);
    }

    return default;
}

} // end websocket_package
