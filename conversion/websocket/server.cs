// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bufio = bufio_package;
using errors = errors_package;
using io = io_package;
using http = go.net.http_package;
using url = go.net.url_package;
using strings = strings_package;
using time = time_package;
using go.net;
using net = net_package;

partial class websocket_package {

partial struct HandshakeError {
    internal @string message;
}

internal static @string Error⁔(/*this*/ HandshakeError e) { return e.message; }

partial struct Upgrader {
    public time.Duration HandshakeTimeout;
    public nint ReadBufferSize, WriteBufferSize;
    public BufferPool WriteBufferPool;
    public slice<@string> Subprotocols;
    public Action<http.ResponseWriter, ж<http.Request>, nint, error> Error;
    public Func<ж<http.Request>, bool> CheckOrigin;
    public bool EnableCompression;
}

internal static partial (ж<Conn>, error) returnError⁔(/*this*/ ref Upgrader u, http.ResponseWriter w, ж<http.Request> r, nint status, @string reason) {
    var err = new HandshakeError(reason);
    if (u.Error != nil) {
        u.Error(w, r, status, err);
    } else {
        w.Header().Set("Sec-Websocket-Version", "13");
        http.Error(w, http.StatusText(status), status);
    }
    return (default, err);
}

internal static bool checkSameOrigin(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var origin = r.Header["Origin"];
    if (len(origin) == 0) {
        return true;
    }
    var (u, err) = url.Parse(origin[0]);
    if (err != nil) {
        return false;
    }
    return equalASCIIFold(u.Host, r.Host);
}

internal static @string selectSubprotocol⁔(/*this*/ ref Upgrader u, ж<http.Request> r, http.Header responseHeader) {
    if (u.Subprotocols != nil) {
        var clientProtocols = Subprotocols(r);
        foreach (var (_, serverProtocol) in range(u.Subprotocols)) {
            foreach (var (_, clientProtocol) in range(clientProtocols)) {
                if (clientProtocol == serverProtocol) {
                    return clientProtocol;
                }
            }
        }
    } else if (responseHeader != nil) {
        return responseHeader.Get("Sec-Websocket-Protocol");
    }
    return "";
}

internal static (ж<Conn>, error) Upgrade⁔(/*this*/ ref Upgrader u, http.ResponseWriter w, ж<http.Request> Ꮡr, http.Header responseHeader) {
    ref var r = ref Ꮡr.DerefOrNull();

    @string badHandshake = "websocket: the client is not using the websocket protocol: ";

    if (!tokenListContainsValue(r.Header, "Connection", "upgrade")) {
        return u.returnError(w, Ꮡr, http.StatusBadRequest, badHandshake + "'upgrade' token not found in 'Connection' header");
    }

    if (!tokenListContainsValue(r.Header, "Upgrade", "websocket")) {
        return u.returnError(w, Ꮡr, http.StatusBadRequest, badHandshake + "'websocket' token not found in 'Upgrade' header");
    }

    if (r.Method != http.MethodGet) {
        return u.returnError(w, Ꮡr, http.StatusMethodNotAllowed, badHandshake + "request method is not GET");
    }

    if (!tokenListContainsValue(r.Header, "Sec-Websocket-Version", "13")) {
        return u.returnError(w, Ꮡr, http.StatusBadRequest, "websocket: unsupported version: 13 not found in 'Sec-Websocket-Version' header");
    }

    var (_, okΔ1) = responseHeader["Sec-Websocket-Extensions", ꟷ]; if (okΔ1) {
        return u.returnError(w, Ꮡr, http.StatusInternalServerError, "websocket: application specific 'Sec-WebSocket-Extensions' headers are unsupported");
    }

    var checkOrigin = u.CheckOrigin;
    if (checkOrigin == nil) {
        checkOrigin = checkSameOrigin;
    }
    if (!checkOrigin(Ꮡr)) {
        return u.returnError(w, Ꮡr, http.StatusForbidden, "websocket: request origin not allowed by Upgrader.CheckOrigin");
    }

    @string challengeKey = r.Header.Get("Sec-Websocket-Key");
    if (!isValidChallengeKey(challengeKey)) {
        return u.returnError(w, Ꮡr, http.StatusBadRequest, "websocket: not a websocket handshake: 'Sec-WebSocket-Key' header must be Base64 encoded value of 16-byte in length");
    }

    @string subprotocol = u.selectSubprotocol(Ꮡr, responseHeader);

    bool compress = default;
    if (u.EnableCompression) {
        foreach (var (_, ext) in range(parseExtensions(r.Header))) {
            if (ext[""] != "permessage-deflate") {
                continue;
            }
            compress = true;
            break;
        }
    }

    var (h, ok) = w._<http.Hijacker>(ᐧ);
    if (!ok) {
        return u.returnError(w, Ꮡr, http.StatusInternalServerError, "websocket: response does not implement http.Hijacker");
    }
    ж<bufio.ReadWriter> brw = default;
    (var netConn, brw, var err) = h.Hijack();
    if (err != nil) {
        return u.returnError(w, Ꮡr, http.StatusInternalServerError, err.Error());
    }

    if (brw.Reader.Buffered() > 0) {
        netConn.Close();
        return (default, errors.New("websocket: client sent data before handshake is complete"));
    }

    ж<bufio.Reader> br = default;
    if (u.ReadBufferSize == 0 && bufioReaderSize(net_ConnᴠReader.ᐧFrom(netConn), brw.Reader) > 256) {
        br = brw.Reader;
    }

    var buf = bufioWriterBuffer(net_ConnᴠWriter.ᐧFrom(netConn), brw.Writer);

    slice<byte> writeBuf = default;
    if (u.WriteBufferPool == nil && u.WriteBufferSize == 0 && len(buf) >= (nint)(maxFrameHeaderSize + 256)) {
        writeBuf = buf;
    }

    var c = newConn(netConn, true, u.ReadBufferSize, u.WriteBufferSize, u.WriteBufferPool, br, writeBuf);
    c.subprotocol = subprotocol;

    if (compress) {
        c.newCompressionWriter = compressNoContextTakeover;
        c.newDecompressionReader = decompressNoContextTakeover;
    }

    var p = buf;
    if (len(c.writeBuf) > len(p)) {
        p = c.writeBuf;
    }
    p = p[..0];

    p = append(p, ((@string)"HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ").ꓸꓸꓸ);
    p = append(p, computeAcceptKey(challengeKey).ꓸꓸꓸ);
    p = append(p, ((@string)"\r\n").ꓸꓸꓸ);
    if (c.subprotocol != ""u8) {
        p = append(p, ((@string)"Sec-WebSocket-Protocol: ").ꓸꓸꓸ);
        p = append(p, c.subprotocol.ꓸꓸꓸ);
        p = append(p, ((@string)"\r\n").ꓸꓸꓸ);
    }
    if (compress) {
        p = append(p, ((@string)"Sec-WebSocket-Extensions: permessage-deflate; server_no_context_takeover; client_no_context_takeover\r\n").ꓸꓸꓸ);
    }
    foreach (var (k, vs) in responseHeader) {
        if (k == "Sec-Websocket-Protocol"u8) {
            continue;
        }
        foreach (var (_, v) in range(vs)) {
            p = append(p, k.ꓸꓸꓸ);
            p = append(p, ((@string)": ").ꓸꓸꓸ);
            for (nint i = 0; i < len(v); i++) {
                var b = v[i];
                if (b <= 31) {
                    b = (byte)' ';
                }
                p = append(p, b);
            }
            p = append(p, ((@string)"\r\n").ꓸꓸꓸ);
        }
    }
    p = append(p, ((@string)"\r\n").ꓸꓸꓸ);

    netConn.SetDeadline(new time.Time());

    if (u.HandshakeTimeout > 0) {
        netConn.SetWriteDeadline(time.Now().Add(u.HandshakeTimeout));
    }
    (_, err) = netConn.Write(p); if (err != nil) {
        netConn.Close();
        return (default, err);
    }
    if (u.HandshakeTimeout > 0) {
        netConn.SetWriteDeadline(new time.Time());
    }

    return (c, default);
}

public static (ж<Conn>, error) Upgrade(http.ResponseWriter w, ж<http.Request> r, http.Header responseHeader, nint readBufSize, nint writeBufSize) {
    var u = new Upgrader(ReadBufferSize: readBufSize, WriteBufferSize: writeBufSize);
    u.Error = [GoFunc("Upgrade.func1")] (http.ResponseWriter wΔ1, ж<http.Request> rΔ1, nint status, error reason) => {
    };
    u.CheckOrigin = [GoFunc("Upgrade.func2")] (ж<http.Request> rΔ2) => true;
    return u.Upgrade(w, r, responseHeader);
}

public static slice<@string> Subprotocols(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    @string h = strings.TrimSpace(r.Header.Get("Sec-Websocket-Protocol"));
    if (h == ""u8) {
        return default;
    }
    var protocols = strings.Split(h, ",");
    foreach (var i in range(len(protocols))) {
        protocols[i] = strings.TrimSpace(protocols[i]);
    }
    return protocols;
}

public static bool IsWebSocketUpgrade(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    return tokenListContainsValue(r.Header, "Connection", "upgrade") && tokenListContainsValue(r.Header, "Upgrade", "websocket");
}

internal static nint bufioReaderSize(io.Reader originalReader, ж<bufio.Reader> Ꮡbr) {
    ref var br = ref Ꮡbr.DerefOrNull();

    Ꮡbr.Reset(originalReader);
    var (p, err) = br.Peek(0); if (err == nil) {
        return cap(p);
    }
    return 0;
}

partial struct writeHook {
    internal slice<byte> p;
}

internal static (nint, error) Write⁔(/*this*/ ref writeHook wh, slice<byte> p) {
    wh.p = p;
    return (len(p), default);
}

internal static slice<byte> bufioWriterBuffer(io.Writer originalWriter, ж<bufio.Writer> Ꮡbw) {
    ref var bw = ref Ꮡbw.DerefOrNull();

    ref var wh = ref heap(new writeHook(), out var Ꮡwh);
    Ꮡbw.Reset(new writeHookжWriter(Ꮡwh));
    bw.WriteByte(0);
    bw.Flush();

    Ꮡbw.Reset(originalWriter);

    return wh.p.slice(0, cap(wh.p));
}

} // end websocket_package
