// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bytes = bytes_package;
using context = context_package;
using tls = crypto.tls_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using ioutil = go.io.ioutil_package;
using net = net_package;
using http = go.net.http_package;
using httptrace = go.net.http.httptrace_package;
using url = go.net.url_package;
using strings = strings_package;
using time = time_package;
using bufio = bufio_package;
using crypto;
using go.io;
using go.net;
using go.net.http;

partial class websocket_package {

public static error ErrBadHandshake = errors.New("websocket: bad handshake");

internal static error errInvalidCompression = errors.New("websocket: invalid compression negotiation");

public static (ж<Conn> c, ж<http.Response> response, error err) NewClient(net.Conn netConn, ж<url.URL> Ꮡu, http.Header requestHeader, nint readBufSize, nint writeBufSize) {
    ref var u = ref Ꮡu.DerefOrNull();

    ref var d = ref heap<Dialer>(new Dialer(
        ReadBufferSize: readBufSize,
        WriteBufferSize: writeBufSize,
        NetDial: [GoFunc("NewClient.func1")] (@string netΔ1, @string addr) => (netConn, default)
    ), out var Ꮡd);
    return Ꮡd.Dial(u.String(), requestHeader);
}

partial struct Dialer {
    public Func<@string, @string, (net.Conn, error)> NetDial;
    public Func<context.Context, @string, @string, (net.Conn, error)> NetDialContext;
    public Func<context.Context, @string, @string, (net.Conn, error)> NetDialTLSContext;
    public Func<ж<http.Request>, (ж<url.URL>, error)> Proxy;
    public ж<tls.Config> TLSClientConfig;
    public time.Duration HandshakeTimeout;
    public nint ReadBufferSize, WriteBufferSize;
    public BufferPool WriteBufferPool;
    public slice<@string> Subprotocols;
    public bool EnableCompression;
    public http.CookieJar Jar;
}

internal static (ж<Conn>, ж<http.Response>, error) Dial⁔(/*this*/ ж<Dialer> Ꮡd, @string urlStr, http.Header requestHeader) {
    return Ꮡd.DialContext(context.Background(), urlStr, requestHeader);
}

internal static error errMalformedURL = errors.New("malformed ws or wss URL");

internal static (@string hostPort, @string hostNoPort) hostPortNoPort(ref url.URL u) {
    @string hostPort = default;
    @string hostNoPort = default;

    hostPort = u.Host;
    hostNoPort = u.Host;
    nint i = strings.LastIndex(u.Host, ":"); if (i > strings.LastIndex(u.Host, "]")) {
        hostNoPort = hostNoPort.slice(0, i);
    } else {
        var exprᴛ1 = u.Scheme;
        switch (ᐧ) {
        case {} when exprᴛ1 == "wss"u8: {
            hostPort += ":443"u8;
            break;
        }
        case {} when exprᴛ1 == "https"u8: {
            hostPort += ":443"u8;
            break;
        }
        default: {
            hostPort += ":80"u8;
            break;
        }}

    }
    return (hostPort, hostNoPort);
}

public static ж<Dialer> DefaultDialer = Ꮡ(new Dialer(
    Proxy: http.ProxyFromEnvironment,
    HandshakeTimeout: (time.Duration)(45000000000L)
));

internal static readonly ж<Dialer> ᏑnilDialer = new StaticBox<Dialer>(DefaultDialer.Value);
internal static ref Dialer nilDialer => ref ((StaticBox<Dialer>)ᏑnilDialer).ValueSlot;

internal static (ж<Conn>, ж<http.Response>, error) DialContext⁔(/*this*/ ж<Dialer> Ꮡd, context.Context ctx, @string urlStr, http.Header requestHeader) { GoFrame ᒐ = default; try {
    ref var d = ref Ꮡd.DerefOrNull();

    if (Ꮡd == nil) {
        Ꮡd = ᏑnilDialer; d = ref Ꮡd.DerefOrNull();
    }

    var (challengeKey, err) = generateChallengeKey();
    if (err != nil) {
        return (default, default, err);
    }

    (var u, err) = url.Parse(urlStr);
    if (err != nil) {
        return (default, default, err);
    }

    var exprᴛ1 = u.Scheme;
    switch (ᐧ) {
    case {} when exprᴛ1 == "ws"u8: {
        u.Scheme = "http";
        break;
    }
    case {} when exprᴛ1 == "wss"u8: {
        u.Scheme = "https";
        break;
    }
    default: {
        return (default, default, errMalformedURL);
    }}

    if (u.User != nil) {
        return (default, default, errMalformedURL);
    }

    var req = Ꮡ(new http.Request(
        Method: http.MethodGet,
        URL: u,
        Proto: "HTTP/1.1",
        ProtoMajor: 1,
        ProtoMinor: 1,
        Header: new http.Header(0),
        Host: u.Host
    ));
    req = req.WithContext(ctx);

    if (d.Jar != nil) {
        foreach (var (_, cookie) in range(d.Jar.Cookies(u))) {
            req.AddCookie(cookie);
        }
    }

    req.Header["Upgrade"] = ["websocket"];
    req.Header["Connection"] = ["Upgrade"];
    req.Header["Sec-WebSocket-Key"] = [challengeKey];
    req.Header["Sec-WebSocket-Version"] = ["13"];
    if (len(d.Subprotocols) > 0) {
        var evalᴛ1 = strings.Join(d.Subprotocols, ", ");
        req.Header["Sec-WebSocket-Protocol"] = slice<@string>([evalᴛ1]);
    }
    foreach (var (k, vs) in requestHeader) {
        switch (ᐧ) {
        case {} when k == "Host"u8: {
            if (len(vs) > 0) {
                req.Host = vs[0];
            }
            break;
        }
        case {} when k == "Upgrade"u8 || k == "Connection"u8 || k == "Sec-Websocket-Key"u8 || k == "Sec-Websocket-Version"u8 || k == "Sec-Websocket-Extensions"u8 || (k == "Sec-Websocket-Protocol"u8 && len(d.Subprotocols) > 0): {
            return (default, default, errors.New("websocket: duplicate header not allowed: "u8 + k));
        }
        case {} when k == "Sec-Websocket-Protocol"u8: {
            req.Header["Sec-WebSocket-Protocol"] = vs;
            break;
        }
        default: {
            req.Header[k] = vs;
            break;
        }}

    }

    if (d.EnableCompression) {
        req.Header["Sec-WebSocket-Extensions"] = ["permessage-deflate; server_no_context_takeover; client_no_context_takeover"];
    }

    if (d.HandshakeTimeout != 0) {
        Action cancel = default;
        (ctx, var cancelᴛ1) = context.WithTimeout(ctx, d.HandshakeTimeout);
        cancel = (cancelᴛ1 is {} fnᴛ1 ? new Action(fnᴛ1) : null);
        var cancelʗ1 = cancel;
        defer(cancelʗ1, ref ᒐ);
    }

    Func<@string, @string, (net.Conn, error)> netDial = default;

    var exprᴛ2 = u.Scheme;
    switch (ᐧ) {
    case {} when exprᴛ2 == "http"u8: {
        if (d.NetDialContext != nil) {
            netDial = [GoFunc("(*Dialer).DialContext.func1")] (@string network, @string addr) => Ꮡd.Value.NetDialContext(ctx, network, addr);
        } else if (d.NetDial != nil) {
            netDial = d.NetDial;
        }
        break;
    }
    case {} when exprᴛ2 == "https"u8: {
        if (d.NetDialTLSContext != nil) {
            netDial = [GoFunc("(*Dialer).DialContext.func2")] (@string network, @string addr) => Ꮡd.Value.NetDialTLSContext(ctx, network, addr);
        } else if (d.NetDialContext != nil) {
            netDial = [GoFunc("(*Dialer).DialContext.func3")] (@string network, @string addr) => Ꮡd.Value.NetDialContext(ctx, network, addr);
        } else if (d.NetDial != nil) {
            netDial = d.NetDial;
        }
        break;
    }
    default: {
        return (default, default, errMalformedURL);
    }}

    if (netDial == nil) {
        var netDialer = Ꮡ(new net.Dialer());
        var netDialerʗ1 = netDialer;
        netDial = [GoFunc("(*Dialer).DialContext.func4")] (@string network, @string addr) => netDialerʗ1.DialContext(ctx, network, addr);
    }

    {
        ref var deadline = ref heap<time.Time>(out var Ꮡdeadline);
        (deadline, var ok) = ctx.Deadline(); if (ok) {
            var forwardDial = netDial;
            var deadlineʗ1 = deadline;
            var forwardDialʗ1 = forwardDial;
            netDial = [GoFunc("(*Dialer).DialContext.func5")] (net.Conn, error) (@string network, @string addr) => {
                var (c, errΔ1) = forwardDialʗ1(network, addr);
                if (errΔ1 != nil) {
                    return (default, errΔ1);
                }
                errΔ1 = c.SetDeadline(deadlineʗ1);
                if (errΔ1 != nil) {
                    c.Close();
                    return (default, errΔ1);
                }
                return (c, default);
            };
        }
    }

    if (d.Proxy != nil) {
        var (proxyURL, errΔ2) = d.Proxy(req);
        if (errΔ2 != nil) {
            return (default, default, errΔ2);
        }
        if (proxyURL != nil) {
            var (dialer, errΔ3) = proxy_FromURL(proxyURL, new netDialerFuncᴠproxy_Dialer((netDial is {} fnᴛ2 ? new netDialerFunc(fnᴛ2) : null)));
            if (errΔ3 != nil) {
                return (default, default, errΔ3);
            }
            var dialerʗ1 = dialer;
                        netDial = dialerʗ1.Dial;
        }
    }

    var (hostPort, hostNoPort) = hostPortNoPort(ref (u).DerefOrNull());
    var trace = httptrace.ContextClientTrace(ctx);
    if (trace != nil && trace.GetConn != nil) {
        trace.GetConn(hostPort);
    }

    ref var netConn = ref heap<net.Conn>(out var ᏑnetConn);
    (netConn, err) = netDial("tcp", hostPort);
    if (err != nil) {
        return (default, default, err);
    }
    if (trace != nil && trace.GotConn != nil) {
        trace.GotConn(new httptrace.GotConnInfo(
            Conn: netConn
        ));
    }

    defer([GoFunc("(*Dialer).DialContext.func6")] () => {
        if (ᏑnetConn.ValueSlot != nil) {
            ᏑnetConn.ValueSlot.Close();
        }
    }, ref ᒐ);

    if (u.Scheme == "https"u8 && d.NetDialTLSContext == nil) {
        var cfg = cloneTLSConfig(d.TLSClientConfig);
        if (cfg.ServerName == ""u8) {
            cfg.ServerName = hostNoPort;
        }
        var tlsConn = tls.Client(netConn, cfg);
        netConn = new tls.ConnжConn(tlsConn);

        if (trace != nil && trace.TLSHandshakeStart != nil) {
            trace.TLSHandshakeStart();
        }
        var errΔ4 = doHandshake(ctx, tlsConn, ref (cfg).DerefOrNull());
        if (trace != nil && trace.TLSHandshakeDone != nil) {
            trace.TLSHandshakeDone(tlsConn.ConnectionState(), errΔ4);
        }

        if (errΔ4 != nil) {
            return (default, default, errΔ4);
        }
    }

    var conn = newConn(netConn, false, d.ReadBufferSize, d.WriteBufferSize, d.WriteBufferPool, nil, default);

    var errΔ5 = req.Write(net_ConnᴠWriter.ᐧFrom(netConn)); if (errΔ5 != nil) {
        return (default, default, errΔ5);
    }

    if (trace != nil && trace.GotFirstResponseByte != nil) {
        var (peek, errΔ6) = conn.br.Peek(1); if (errΔ6 == nil && len(peek) == 1) {
            trace.GotFirstResponseByte();
        }
    }

    (var resp, err) = http.ReadResponse(conn.br, req);
    if (err != nil) {
        if (d.TLSClientConfig != nil) {
            foreach (var (_, proto) in range(d.TLSClientConfig.NextProtos)) {
                if (proto != "http/1.1"u8) {
                    return (default, default, fmt.Errorf(
                        "websocket: protocol %q was given but is not supported;"u8 + "sharing tls.Config with net/http Transport can cause this error: %w"u8,
                        proto, err));
                }
            }
        }
        return (default, default, err);
    }

    if (d.Jar != nil) {
        var rc = resp.Cookies(); if (len(rc) > 0) {
            d.Jar.SetCookies(u, rc);
        }
    }

    if (resp.StatusCode != 101 || !tokenListContainsValue(resp.Header, "Upgrade", "websocket") || !tokenListContainsValue(resp.Header, "Connection", "upgrade") || resp.Header.Get("Sec-Websocket-Accept") != computeAcceptKey(challengeKey)) {
        var buf = new slice<byte>(1024);
        var (n, _) = io.ReadFull(resp.Body, buf);
        resp.Body = ioutil.NopCloser(new bytes_ReaderжReader(bytes.NewReader(buf.slice(0, n))));
        return (default, resp, ErrBadHandshake);
    }

    foreach (var (_, ext) in range(parseExtensions(resp.Header))) {
        if (ext[""] != "permessage-deflate") {
            continue;
        }
        var (_, snct) = ext["server_no_context_takeover", ꟷ];
        var (_, cnct) = ext["client_no_context_takeover", ꟷ];
        if (!snct || !cnct) {
            return (default, resp, errInvalidCompression);
        }
        conn.newCompressionWriter = compressNoContextTakeover;
        conn.newDecompressionReader = decompressNoContextTakeover;
        break;
    }

    resp.Body = ioutil.NopCloser(new bytes_ReaderжReader(bytes.NewReader([])));
    conn.subprotocol = resp.Header.Get("Sec-Websocket-Protocol");

    netConn.SetDeadline(new time.Time());
    netConn = default;
    return (conn, resp, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static ж<tls.Config> cloneTLSConfig(ж<tls.Config> cfg) {
    if (cfg == nil) {
        return Ꮡ(new tls.Config());
    }
    return cfg.Clone();
}

} // end websocket_package
