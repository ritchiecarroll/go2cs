// Copyright 2017 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bufio = bufio_package;
using base64 = encoding.base64_package;
using errors = errors_package;
using net = net_package;
using http = go.net.http_package;
using url = go.net.url_package;
using strings = strings_package;
using encoding;
using go.net;
using io = io_package;

partial class websocket_package {

internal delegate (net.Conn, error) netDialerFunc(@string network, @string addr);

internal static partial (net.Conn, error) Dial⁔(/*this*/ netDialerFunc fn, @string network, @string addr) {
    return fn(network, addr);
}

internal static void init() {
    proxy_RegisterDialerType("http", [GoFunc("init.0.func1")] (ж<url.URL> proxyURL, proxy_Dialer forwardDialer) => (new httpProxyDialerжproxy_Dialer(Ꮡ(new httpProxyDialer(proxyURL: proxyURL, forwardDial: forwardDialer.Dial))), default));
}

partial struct httpProxyDialer {
    internal ж<url.URL> proxyURL;
    internal Func<@string, @string, (net.Conn, error)> forwardDial;
}

internal static partial (net.Conn, error) Dial⁔(/*this*/ ref httpProxyDialer hpd, @string network, @string addr) {
    var (hostPort, _) = hostPortNoPort(ref (hpd.proxyURL).DerefOrNull());
    var (conn, err) = hpd.forwardDial(network, hostPort);
    if (err != nil) {
        return (default, err);
    }

    var connectHeader = new http.Header(0);
    var user = hpd.proxyURL.User; if (user != nil) {
        @string proxyUser = user.Username();
        var (proxyPassword, passwordSet) = user.Password(); if (passwordSet) {
            @string credential = base64.StdEncoding.EncodeToString(slice<byte>(proxyUser + ":" + proxyPassword));
            connectHeader.Set("Proxy-Authorization", "Basic "u8 + credential);
        }
    }

    var connectReq = Ꮡ(new http.Request(
        Method: http.MethodConnect,
        URL: Ꮡ(new url.URL(Opaque: addr)),
        Host: addr,
        Header: connectHeader
    ));

    var errΔ1 = connectReq.Write(net_ConnᴠWriter.ᐧFrom(conn)); if (errΔ1 != nil) {
        conn.Close();
        return (default, errΔ1);
    }

    var br = bufio.NewReader(net_ConnᴠReader.ᐧFrom(conn));
    (var resp, err) = http.ReadResponse(br, connectReq);
    if (err != nil) {
        conn.Close();
        return (default, err);
    }

    if (resp.StatusCode != 200) {
        conn.Close();
        var f = strings.SplitN(resp.Status, " ", 2);
        return (default, errors.New(f[1]));
    }
    return (conn, default);
}

} // end websocket_package
