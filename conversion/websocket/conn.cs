// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bufio = bufio_package;
using binary = encoding.binary_package;
using errors = errors_package;
using io = io_package;
using ioutil = go.io.ioutil_package;
using rand = math.rand_package;
using net = net_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using time = time_package;
using utf8 = unicode.utf8_package;
using encoding;
using go.io;
using math;
using unicode;
using ꓸꓸꓸnint = variadic<nint>;

partial class websocket_package {

internal static UntypedInt finalBit => /* 1 << 7 */ 128;
internal static UntypedInt rsv1Bit => /* 1 << 6 */ 64;
internal static UntypedInt rsv2Bit => /* 1 << 5 */ 32;
internal static UntypedInt rsv3Bit => /* 1 << 4 */ 16;
internal static UntypedInt maskBit => /* 1 << 7 */ 128;
internal static UntypedInt maxFrameHeaderSize => /* 2 + 8 + 4 */ 14;
internal static UntypedInt maxControlFramePayloadSize => 125;
internal static time.Duration writeWait => /* time.Second */ 1000000000;
internal static UntypedInt defaultReadBufferSize => 4096;
internal static UntypedInt defaultWriteBufferSize => 4096;
internal static UntypedInt continuationFrame => 0;
internal static UntypedInt noFrame => -1;

public static UntypedInt CloseNormalClosure => 1000;
public static UntypedInt CloseGoingAway => 1001;
public static UntypedInt CloseProtocolError => 1002;
public static UntypedInt CloseUnsupportedData => 1003;
public static UntypedInt CloseNoStatusReceived => 1005;
public static UntypedInt CloseAbnormalClosure => 1006;
public static UntypedInt CloseInvalidFramePayloadData => 1007;
public static UntypedInt ClosePolicyViolation => 1008;
public static UntypedInt CloseMessageTooBig => 1009;
public static UntypedInt CloseMandatoryExtension => 1010;
public static UntypedInt CloseInternalServerErr => 1011;
public static UntypedInt CloseServiceRestart => 1012;
public static UntypedInt CloseTryAgainLater => 1013;
public static UntypedInt CloseTLSHandshake => 1015;

public static UntypedInt TextMessage => 1;
public static UntypedInt BinaryMessage => 2;
public static UntypedInt CloseMessage => 8;
public static UntypedInt PingMessage => 9;
public static UntypedInt PongMessage => 10;

public static error ErrCloseSent = errors.New("websocket: close sent");

public static error ErrReadLimit = errors.New("websocket: read limit exceeded");

partial struct netError {
    internal @string msg;
    internal bool temporary;
    internal bool timeout;
}

internal static @string Error⁔(/*this*/ ref netError e) { return e.msg; }
internal static bool Temporary⁔(/*this*/ ref netError e) { return e.temporary; }
internal static bool Timeout⁔(/*this*/ ref netError e) { return e.timeout; }

partial struct CloseError {
    public nint Code;
    public @string Text;
}

internal static @string Error⁔(/*this*/ ref CloseError e) {
    var s = slice<byte>("websocket: close "u8);
    s = strconv.AppendInt(s, (int64)e.Code, 10);
    switch (e.Code) {
    case var ᴛ when ᴛ == CloseNormalClosure: {
        s = append(s, ((@string)" (normal)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseGoingAway: {
        s = append(s, ((@string)" (going away)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseProtocolError: {
        s = append(s, ((@string)" (protocol error)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseUnsupportedData: {
        s = append(s, ((@string)" (unsupported data)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseNoStatusReceived: {
        s = append(s, ((@string)" (no status)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseAbnormalClosure: {
        s = append(s, ((@string)" (abnormal closure)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseInvalidFramePayloadData: {
        s = append(s, ((@string)" (invalid payload data)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == ClosePolicyViolation: {
        s = append(s, ((@string)" (policy violation)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseMessageTooBig: {
        s = append(s, ((@string)" (message too big)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseMandatoryExtension: {
        s = append(s, ((@string)" (mandatory extension missing)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseInternalServerErr: {
        s = append(s, ((@string)" (internal server error)").ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == CloseTLSHandshake: {
        s = append(s, ((@string)" (TLS handshake error)").ꓸꓸꓸ);
        break;
    }}

    if (e.Text != ""u8) {
        s = append(s, ((@string)": ").ꓸꓸꓸ);
        s = append(s, e.Text.ꓸꓸꓸ);
    }
    return (@string)s;
}

public static bool IsCloseError(error err, params ꓸꓸꓸnint codesʗp) {
    var codes = codesʗp.sslice();

    var (e, ok) = err._<ж<CloseError>>(ᐧ); if (ok) {
        foreach (var (_, code) in range(codes)) {
            if (e.Code == code) {
                return true;
            }
        }
    }
    return false;
}

public static bool IsUnexpectedCloseError(error err, params ꓸꓸꓸnint expectedCodesʗp) {
    var expectedCodes = expectedCodesʗp.sslice();

    var (e, ok) = err._<ж<CloseError>>(ᐧ); if (ok) {
        foreach (var (_, code) in range(expectedCodes)) {
            if (e.Code == code) {
                return false;
            }
        }
        return true;
    }
    return false;
}

internal static ж<netError> errWriteTimeout = Ꮡ(new netError(msg: "websocket: write timeout", timeout: true, temporary: true));
internal static ж<CloseError> errUnexpectedEOF;
internal static void initᴛerrUnexpectedEOF() { errUnexpectedEOF = Ꮡ(new CloseError(Code: CloseAbnormalClosure, Text: io.ErrUnexpectedEOF.Error())); }
internal static error errBadWriteOpCode = errors.New("websocket: bad write message type");
internal static error errWriteClosed = errors.New("websocket: write closed");
internal static error errInvalidControlFrame = errors.New("websocket: invalid control frame");

internal static /*[4]*/ array<byte> newMaskKey() {
    var n = rand.Uint32();
    return array<byte>([(byte)n, (byte)(n >> 8), (byte)(n >> 16), (byte)(n >> 24)]);
}

internal static partial error hideTempErr(error err) {
    var (e, ok) = err._<net.Error>(ᐧ); if (ok && e.Temporary()) {
        err = new netErrorжerror(Ꮡ(new netError(msg: e.Error(), timeout: e.Timeout())));
    }
    return err;
}

internal static bool isControl(nint frameType) {
    return frameType == CloseMessage || frameType == PingMessage || frameType == PongMessage;
}

internal static bool isData(nint frameType) {
    return frameType == TextMessage || frameType == BinaryMessage;
}

[GoLazy] partial class lazyᴛvalidReceivedCloseCodes { internal static map<nint, bool> validReceivedCloseCodes = new map<nint, bool>{
    [CloseNormalClosure] = true,
    [CloseGoingAway] = true,
    [CloseProtocolError] = true,
    [CloseUnsupportedData] = true,
    [CloseNoStatusReceived] = false,
    [CloseAbnormalClosure] = false,
    [CloseInvalidFramePayloadData] = true,
    [ClosePolicyViolation] = true,
    [CloseMessageTooBig] = true,
    [CloseMandatoryExtension] = true,
    [CloseInternalServerErr] = true,
    [CloseServiceRestart] = true,
    [CloseTryAgainLater] = true,
    [CloseTLSHandshake] = false
}; }

internal static bool isValidReceivedCloseCode(nint code) {
    return validReceivedCloseCodes[code] || (code >= 3000 && code <= 4999);
}

partial interface BufferPool {
    any Get();
    void Put(any _);
}

partial struct writePoolData {
    internal slice<byte> buf;
}

partial struct Conn {
    internal net.Conn conn;
    internal bool isServer;
    internal @string subprotocol;
    internal channel<EmptyStruct> mu;
    internal slice<byte> writeBuf;
    internal BufferPool writePool;
    internal nint writeBufSize;
    internal time.Time writeDeadline;
    internal io.WriteCloser writer;
    internal bool isWriting;
    internal sync.Mutex writeErrMu;
    internal error writeErr;
    internal bool enableWriteCompression;
    internal nint compressionLevel;
    internal Func<io.WriteCloser, nint, io.WriteCloser> newCompressionWriter;
    internal io.ReadCloser reader;
    internal error readErr;
    internal ж<bufio.Reader> br;
    internal int64 readRemaining;
    internal bool readFinal;
    internal int64 readLength;
    internal int64 readLimit;
    internal nint readMaskPos;
    internal array<byte> readMaskKey = new(4);
    internal Func<@string, error> handlePong;
    internal Func<@string, error> handlePing;
    internal Func<nint, @string, error> handleClose;
    internal nint readErrCount;
    internal ж<messageReader> messageReader;
    internal bool readDecompress;
    internal Func<io.Reader, io.ReadCloser> newDecompressionReader;
}

internal static ж<Conn> newConn(net.Conn conn, bool isServer, nint readBufferSize, nint writeBufferSize, BufferPool writeBufferPool, ж<bufio.Reader> Ꮡbr, slice<byte> writeBuf) {
    ref var br = ref Ꮡbr.DerefOrNull();

    if (Ꮡbr == nil) {
        if (readBufferSize == 0) {
            readBufferSize = defaultReadBufferSize;
        } else if (readBufferSize < maxControlFramePayloadSize) {
            readBufferSize = maxControlFramePayloadSize;
        }
        Ꮡbr = bufio.NewReaderSize(net_ConnᴠReader.ᐧFrom(conn), readBufferSize); br = ref Ꮡbr.DerefOrNull();
    }

    if (writeBufferSize <= 0) {
        writeBufferSize = defaultWriteBufferSize;
    }
    writeBufferSize += maxFrameHeaderSize;

    if (writeBuf == nil && writeBufferPool == nil) {
        writeBuf = new slice<byte>(writeBufferSize);
    }

    var mu = new channel<EmptyStruct>(1);
    mu.ᐸꟷ(new EmptyStruct());
    var c = Ꮡ(new Conn(
        isServer: isServer,
        br: Ꮡbr,
        conn: conn,
        mu: mu,
        readFinal: true,
        writeBuf: writeBuf,
        writePool: writeBufferPool,
        writeBufSize: writeBufferSize,
        enableWriteCompression: true,
        compressionLevel: defaultCompressionLevel
    ));
    c.SetCloseHandler(default);
    c.SetPingHandler(default);
    c.SetPongHandler(default);
    return c;
}

internal static error setReadRemaining⁔(/*this*/ ref Conn c, int64 n) {
    if (n < 0) {
        return ErrReadLimit;
    }

    c.readRemaining = n;
    return default;
}

internal static @string Subprotocol⁔(/*this*/ ref Conn c) {
    return c.subprotocol;
}

internal static partial error Close⁔(/*this*/ ref Conn c) {
    return c.conn.Close();
}

internal static partial net.Addr LocalAddr⁔(/*this*/ ref Conn c) {
    return c.conn.LocalAddr();
}

internal static partial net.Addr RemoteAddr⁔(/*this*/ ref Conn c) {
    return c.conn.RemoteAddr();
}

internal static error writeFatal⁔(/*this*/ ж<Conn> Ꮡc, error err) {
    ref var c = ref Ꮡc.DerefOrNull();

    err = hideTempErr(err);
    c.writeErrMu.Lock();
    if (c.writeErr == nil) {
        c.writeErr = err;
    }
    c.writeErrMu.Unlock();
    return err;
}

internal static (slice<byte>, error) read⁔(/*this*/ ref Conn c, nint n) {
    var (p, err) = c.br.Peek(n);
    if (AreEqual(err, io.EOF)) {
        err = new CloseErrorжerror(errUnexpectedEOF);
    }
    c.br.Discard(len(p));
    return (p, err);
}

internal static error write⁔(/*this*/ ж<Conn> Ꮡc, nint frameType, time.Time deadline, slice<byte> buf0, slice<byte> buf1) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    ᐸꟷ(c.mu);
    defer([GoFunc("(*Conn).write.func1")] () => {
        Ꮡc.Value.mu.ᐸꟷ(new EmptyStruct());
    }, ref ᒐ);

    c.writeErrMu.Lock();
    var err = c.writeErr;
    c.writeErrMu.Unlock();
    if (err != nil) {
        return err;
    }

    c.conn.SetWriteDeadline(deadline);
    if (len(buf1) == 0) {
        (_, err) = c.conn.Write(buf0);
    } else {
        err = c.writeBufs(buf0, buf1);
    }
    if (err != nil) {
        return Ꮡc.writeFatal(err);
    }
    if (frameType == CloseMessage) {
        Ꮡc.writeFatal(ErrCloseSent);
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error writeBufs⁔(/*this*/ ref Conn c, params variadic<slice<byte>> bufsʗp) {
    var bufs = bufsʗp.slice();

    ref var b = ref heap<net.Buffers>((net.Buffers)bufs, out var Ꮡb);
    var (_, err) = Ꮡb.WriteTo(net_ConnᴠWriter.ᐧFrom(c.conn));
    return err;
}

internal static error WriteControl⁔(/*this*/ ж<Conn> Ꮡc, nint messageType, slice<byte> data, time.Time deadline) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    if (!isControl(messageType)) {
        return errBadWriteOpCode;
    }
    if (len(data) > maxControlFramePayloadSize) {
        return errInvalidControlFrame;
    }

    var b0 = (byte)((byte)messageType | (byte)finalBit);
    var b1 = (byte)len(data);
    if (!c.isServer) {
        b1 |= (byte)(maskBit);
    }

    var buf = new slice<byte>(0, maxFrameHeaderSize + maxControlFramePayloadSize);
    buf = append(buf, b0, b1);

    if (c.isServer) {
        buf = appendꓸꓸꓸ(buf, data);
    } else {
        var key = newMaskKey();
        buf = appendꓸꓸꓸ(buf, key[..]);
        buf = appendꓸꓸꓸ(buf, data);
        maskBytes(key, 0, buf[6..]);
    }

    var d = (time.Duration)(3600000000000000L);
    if (!deadline.IsZero()) {
        d = deadline.Sub(time.Now());
        if (d < 0) {
            return new netErrorжerror(errWriteTimeout);
        }
    }

    var timer = time.NewTimer(d);
    var selᴛ1 = c.mu;
    var selᴛ2 = timer.C;
    switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out _): {
        timer.Stop();
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        return new netErrorжerror(errWriteTimeout);
    }}
    defer([GoFunc("(*Conn).WriteControl.func1")] () => {
        Ꮡc.Value.mu.ᐸꟷ(new EmptyStruct());
    }, ref ᒐ);

    c.writeErrMu.Lock();
    var err = c.writeErr;
    c.writeErrMu.Unlock();
    if (err != nil) {
        return err;
    }

    c.conn.SetWriteDeadline(deadline);
    (_, err) = c.conn.Write(buf);
    if (err != nil) {
        return Ꮡc.writeFatal(err);
    }
    if (messageType == CloseMessage) {
        Ꮡc.writeFatal(ErrCloseSent);
    }
    return err;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial error beginMessage⁔(/*this*/ ж<Conn> Ꮡc, ж<messageWriter> Ꮡmw, nint messageType) {
    ref var c = ref Ꮡc.DerefOrNull();
    ref var mw = ref Ꮡmw.DerefOrNull();

    if (c.writer != nil) {
        c.writer.Close();
        c.writer = default;
    }

    if (!isControl(messageType) && !isData(messageType)) {
        return errBadWriteOpCode;
    }

    c.writeErrMu.Lock();
    var err = c.writeErr;
    c.writeErrMu.Unlock();
    if (err != nil) {
        return err;
    }

    mw.c = Ꮡc;
    mw.frameType = messageType;
    mw.pos = maxFrameHeaderSize;

    if (c.writeBuf == nil) {
        var (wpd, ok) = c.writePool.Get()._<writePoolData>(ᐧ);
        if (ok) {
            c.writeBuf = wpd.buf;
        } else {
            c.writeBuf = new slice<byte>(c.writeBufSize);
        }
    }
    return default;
}

internal static partial (io.WriteCloser, error) NextWriter⁔(/*this*/ ж<Conn> Ꮡc, nint messageType) {
    ref var c = ref Ꮡc.DerefOrNull();

    ref var mw = ref heap(new messageWriter(), out var Ꮡmw);
    var err = Ꮡc.beginMessage(Ꮡmw, messageType); if (err != nil) {
        return (default, err);
    }
    c.writer = new messageWriterжWriteCloser(Ꮡmw);
    if (c.newCompressionWriter != nil && c.enableWriteCompression && isData(messageType)) {
        var w = c.newCompressionWriter(c.writer, c.compressionLevel);
        mw.compress = true;
        c.writer = w;
    }
    return (c.writer, default);
}

partial struct messageWriter {
    internal ж<Conn> c;
    internal bool compress;
    internal nint pos;
    internal nint frameType;
    internal error err;
}

internal static partial error endMessage⁔(/*this*/ ref messageWriter w, error err) {
    if (w.err != nil) {
        return err;
    }
    var c = w.c;
    w.err = err;
    c.writer = default;
    if (c.writePool != nil) {
        c.writePool.Put(new writePoolData(buf: c.writeBuf));
        c.writeBuf = default;
    }
    return err;
}

internal static error flushFrame⁔(/*this*/ ref messageWriter w, bool final, slice<byte> extra) {
    var c = w.c;
    nint length = w.pos - (nint)maxFrameHeaderSize + len(extra);

    if (isControl(w.frameType) && (!final || length > maxControlFramePayloadSize)) {
        return w.endMessage(errInvalidControlFrame);
    }

    var b0 = (byte)w.frameType;
    if (final) {
        b0 |= (byte)(finalBit);
    }
    if (w.compress) {
        b0 |= (byte)(rsv1Bit);
    }
    w.compress = false;

    var b1 = (byte)0;
    if (!c.isServer) {
        b1 |= (byte)(maskBit);
    }

    nint framePos = 0;
    if (c.isServer) {
        framePos = 4;
    }

    switch (ᐧ) {
    case {} when length is >= 65536: {
        c.writeBuf[framePos] = b0;
        c.writeBuf[framePos + 1] = (byte)(b1 | 127);
        binary.BigEndian.PutUint64(c.writeBuf.slice(framePos + 2), (uint64)length);
        break;
    }
    case {} when length is > 125: {
        framePos += 6;
        c.writeBuf[framePos] = b0;
        c.writeBuf[framePos + 1] = (byte)(b1 | 126);
        binary.BigEndian.PutUint16(c.writeBuf.slice(framePos + 2), (uint16)length);
        break;
    }
    default: {
        framePos += 8;
        c.writeBuf[framePos] = b0;
        c.writeBuf[framePos + 1] = (byte)(b1 | (byte)length);
        break;
    }}

    if (!c.isServer) {
        var key = newMaskKey();
        copy(c.writeBuf[(int)(maxFrameHeaderSize - 4)..], key[..]);
        maskBytes(key, 0, c.writeBuf.slice(maxFrameHeaderSize, w.pos));
        if (len(extra) > 0) {
            return w.endMessage(c.writeFatal(errors.New("websocket: internal error, extra used in client mode")));
        }
    }

    if (c.isWriting) {
        throw panic("concurrent write to websocket connection");
    }
    c.isWriting = true;

    var err = c.write(w.frameType, c.writeDeadline, c.writeBuf.slice(framePos, w.pos), extra);

    if (!c.isWriting) {
        throw panic("concurrent write to websocket connection");
    }
    c.isWriting = false;

    if (err != nil) {
        return w.endMessage(err);
    }

    if (final) {
        w.endMessage(errWriteClosed);
        return default;
    }

    w.pos = maxFrameHeaderSize;
    w.frameType = continuationFrame;
    return default;
}

internal static (nint, error) ncopy⁔(/*this*/ ref messageWriter w, nint max) {
    nint n = len(w.c.writeBuf) - w.pos;
    if (n <= 0) {
        var err = w.flushFrame(false, default); if (err != nil) {
            return (0, err);
        }
        n = len(w.c.writeBuf) - w.pos;
    }
    if (n > max) {
        n = max;
    }
    return (n, default);
}

internal static (nint, error) Write⁔(/*this*/ ref messageWriter w, slice<byte> p) {
    if (w.err != nil) {
        return (0, w.err);
    }

    if (len(p) > 2 * len(w.c.writeBuf) && w.c.isServer) {
        var err = w.flushFrame(false, p);
        if (err != nil) {
            return (0, err);
        }
        return (len(p), default);
    }

    nint nn = len(p);
    while (len(p) > 0) {
        var (n, err) = w.ncopy(len(p));
        if (err != nil) {
            return (0, err);
        }
        copy(w.c.writeBuf.slice(w.pos), p.slice(0, n));
        w.pos += n;
        p = p.slice(n);
    }
    return (nn, default);
}

internal static (nint, error) WriteString⁔(/*this*/ ref messageWriter w, @string p) {
    if (w.err != nil) {
        return (0, w.err);
    }

    nint nn = len(p);
    while (len(p) > 0) {
        var (n, err) = w.ncopy(len(p));
        if (err != nil) {
            return (0, err);
        }
        copy(w.c.writeBuf.slice(w.pos), p.slice(0, n));
        w.pos += n;
        p = p.slice(n);
    }
    return (nn, default);
}

internal static (int64 nn, error err) ReadFrom⁔(/*this*/ ref messageWriter w, io.Reader r) {
    int64 nn = default;
    error err = default;

    if (w.err != nil) {
        return (0, w.err);
    }
    for (;;) {
        if (w.pos == len(w.c.writeBuf)) {
            err = w.flushFrame(false, default);
            if (err != nil) {
                break;
            }
        }
        nint n = default;
        (n, err) = r.Read(w.c.writeBuf.slice(w.pos));
        w.pos += n;
        nn += (int64)n;
        if (err != nil) {
            if (AreEqual(err, io.EOF)) {
                err = default;
            }
            break;
        }
    }
    return (nn, err);
}

internal static error Close⁔(/*this*/ ref messageWriter w) {
    if (w.err != nil) {
        return w.err;
    }
    return w.flushFrame(true, default);
}

internal static error WritePreparedMessage⁔(/*this*/ ж<Conn> Ꮡc, ж<PreparedMessage> Ꮡpm) {
    ref var c = ref Ꮡc.DerefOrNull();
    ref var pm = ref Ꮡpm.DerefOrNull();

    var evalᴛ1 = c.newCompressionWriter != nil && c.enableWriteCompression && isData(pm.messageType);
    var (frameType, frameData, err) = Ꮡpm.frame(new prepareKey(
        isServer: c.isServer,
        compress: evalᴛ1,
        compressionLevel: c.compressionLevel
    ));
    if (err != nil) {
        return err;
    }
    if (c.isWriting) {
        throw panic("concurrent write to websocket connection");
    }
    c.isWriting = true;
    err = Ꮡc.write(frameType, c.writeDeadline, frameData, default);
    if (!c.isWriting) {
        throw panic("concurrent write to websocket connection");
    }
    c.isWriting = false;
    return err;
}

internal static partial error WriteMessage⁔(/*this*/ ж<Conn> Ꮡc, nint messageType, slice<byte> data) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (c.isServer && (c.newCompressionWriter == nil || !c.enableWriteCompression)) {
        ref var mw = ref heap(new messageWriter(), out var Ꮡmw);
        var errΔ1 = Ꮡc.beginMessage(Ꮡmw, messageType); if (errΔ1 != nil) {
            return errΔ1;
        }
        nint n = copy(c.writeBuf.slice(mw.pos), data);
        mw.pos += n;
        data = data.slice(n);
        return mw.flushFrame(true, data);
    }

    var (w, err) = Ꮡc.NextWriter(messageType);
    if (err != nil) {
        return err;
    }
    (_, err) = w.Write(data); if (err != nil) {
        return err;
    }
    return w.Close();
}

internal static error SetWriteDeadline⁔(/*this*/ ref Conn c, time.Time t) {
    c.writeDeadline = t;
    return default;
}

internal static (nint, error) advanceFrame⁔(/*this*/ ж<Conn> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();
    var errorsᴷ = new stackAppend<@string>();

    if (c.readRemaining > 0) {
        var (_, errΔ1) = io.CopyN(ioutil.Discard, new bufio_ReaderжReader(c.br), c.readRemaining); if (errΔ1 != nil) {
            return (noFrame, errΔ1);
        }
    }

    slice<@string> errors = default;

    var (p, err) = c.read(2);
    if (err != nil) {
        return (noFrame, err);
    }

    nint frameType = (nint)((byte)(p[0] & 0xf));
    var final = (byte)(p[0] & (byte)finalBit) != 0;
    var rsv1 = (byte)(p[0] & (byte)rsv1Bit) != 0;
    var rsv2 = (byte)(p[0] & (byte)rsv2Bit) != 0;
    var rsv3 = (byte)(p[0] & (byte)rsv3Bit) != 0;
    var mask = (byte)(p[1] & (byte)maskBit) != 0;
    c.setReadRemaining((int64)((byte)(p[1] & 0x7f)));

    c.readDecompress = false;
    if (rsv1) {
        if (c.newDecompressionReader != nil) {
            c.readDecompress = true;
        } else {
            errors = append(errorsᴷ, errors, (@string)"RSV1 set");
        }
    }

    if (rsv2) {
        errors = append(errors, (@string)"RSV2 set");
    }

    if (rsv3) {
        errors = append(errors, (@string)"RSV3 set");
    }

    switch (frameType) {
    case var ᴛ when ᴛ == CloseMessage || ᴛ == PingMessage || ᴛ == PongMessage: {
        if (c.readRemaining > maxControlFramePayloadSize) {
            errors = append(errors, (@string)"len > 125 for control");
        }
        if (!final) {
            errors = append(errors, (@string)"FIN not set on control");
        }
        break;
    }
    case var ᴛ when ᴛ == TextMessage || ᴛ == BinaryMessage: {
        if (!c.readFinal) {
            errors = append(errors, (@string)"data before FIN");
        }
        c.readFinal = final;
        break;
    }
    case var ᴛ when ᴛ == continuationFrame: {
        if (c.readFinal) {
            errors = append(errors, (@string)"continuation after FIN");
        }
        c.readFinal = final;
        break;
    }
    default: {
        errors = append(errors, "bad opcode "u8 + strconv.Itoa(frameType));
        break;
    }}

    if (mask != c.isServer) {
        errors = append(errors, (@string)"bad MASK");
    }

    if (len(errors) > 0) {
        return (noFrame, Ꮡc.handleProtocolError(strings.Join(errors, ", ")));
    }

    switch (c.readRemaining) {
    case 126: {
        var (pΔ2, errΔ5) = c.read(2);
        if (errΔ5 != nil) {
            return (noFrame, errΔ5);
        }

        var errΔ6 = c.setReadRemaining((int64)binary.BigEndian.Uint16(pΔ2)); if (errΔ6 != nil) {
            return (noFrame, errΔ6);
        }
        break;
    }
    case 127: {
        var (pΔ3, errΔ7) = c.read(8);
        if (errΔ7 != nil) {
            return (noFrame, errΔ7);
        }

        var errΔ8 = c.setReadRemaining((int64)binary.BigEndian.Uint64(pΔ3)); if (errΔ8 != nil) {
            return (noFrame, errΔ8);
        }
        break;
    }}

    if (mask) {
        c.readMaskPos = 0;
        var (pΔ4, errΔ9) = c.read(len(c.readMaskKey));
        if (errΔ9 != nil) {
            return (noFrame, errΔ9);
        }
        copy(c.readMaskKey[..], pΔ4);
    }

    if (frameType == continuationFrame || frameType == TextMessage || frameType == BinaryMessage) {
        c.readLength += c.readRemaining;
        if (c.readLength < 0) {
            return (noFrame, ErrReadLimit);
        }

        if (c.readLimit > 0 && c.readLength > c.readLimit) {
            Ꮡc.WriteControl(CloseMessage, FormatCloseMessage(CloseMessageTooBig, ""), time.Now().Add(writeWait));
            return (noFrame, ErrReadLimit);
        }

        return (frameType, default);
    }

    slice<byte> payload = default;
    if (c.readRemaining > 0) {
        (payload, err) = c.read((nint)c.readRemaining);
        c.setReadRemaining(0);
        if (err != nil) {
            return (noFrame, err);
        }
        if (c.isServer) {
            maskBytes(c.readMaskKey, 0, payload);
        }
    }

    switch (frameType) {
    case var ᴛ when ᴛ == PongMessage: {
        var errΔ13 = c.handlePong((@string)payload); if (errΔ13 != nil) {
            return (noFrame, errΔ13);
        }
        break;
    }
    case var ᴛ when ᴛ == PingMessage: {
        var errΔ14 = c.handlePing((@string)payload); if (errΔ14 != nil) {
            return (noFrame, errΔ14);
        }
        break;
    }
    case var ᴛ when ᴛ == CloseMessage: {
        ref var closeCode = ref heap<nint>(CloseNoStatusReceived, out var ᏑcloseCode);
        ref var closeText = ref heap<@string>("", out var ᏑcloseText);
        if (len(payload) >= 2) {
            closeCode = (nint)binary.BigEndian.Uint16(payload);
            if (!isValidReceivedCloseCode(closeCode)) {
                return (noFrame, Ꮡc.handleProtocolError("bad close code "u8 + strconv.Itoa(closeCode)));
            }
            closeText = (@string)(payload[2..]);
            if (!utf8.ValidString(closeText)) {
                return (noFrame, Ꮡc.handleProtocolError("invalid utf8 payload in close frame"));
            }
        }
        var errΔ15 = c.handleClose(closeCode, closeText); if (errΔ15 != nil) {
            return (noFrame, errΔ15);
        }
        return (noFrame, new CloseErrorжerror(Ꮡ(new CloseError(Code: closeCode, Text: closeText))));
    }}

    return (frameType, default);
}

internal static error handleProtocolError⁔(/*this*/ ж<Conn> Ꮡc, @string message) {
    var data = FormatCloseMessage(CloseProtocolError, message);
    if (len(data) > maxControlFramePayloadSize) {
        data = data[..(int)(maxControlFramePayloadSize)];
    }
    Ꮡc.WriteControl(CloseMessage, data, time.Now().Add(writeWait));
    return errors.New("websocket: "u8 + message);
}

internal static (nint messageType, io.Reader r, error err) NextReader⁔(/*this*/ ж<Conn> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (c.reader != nil) {
        c.reader.Close();
        c.reader = default;
    }

    c.messageReader = default;
    c.readLength = 0;

    while (c.readErr == nil) {
        var (frameType, errΔ1) = Ꮡc.advanceFrame();
        if (errΔ1 != nil) {
            c.readErr = hideTempErr(errΔ1);
            break;
        }

        if (frameType == TextMessage || frameType == BinaryMessage) {
            c.messageReader = Ꮡ(new messageReader(Ꮡc));
            c.reader = new messageReaderжReadCloser(c.messageReader);
            if (c.readDecompress) {
                c.reader = c.newDecompressionReader(c.reader);
            }
            return (frameType, c.reader, default);
        }
    }

    c.readErrCount++;
    if (c.readErrCount >= 1000) {
        throw panic("repeated read on failed websocket connection");
    }

    return (noFrame, default, c.readErr);
}

partial struct messageReader {
    internal ж<Conn> c;
}

internal static (nint, error) Read⁔(/*this*/ ж<messageReader> Ꮡr, slice<byte> b) {
    ref var r = ref Ꮡr.DerefOrNull();

    var c = r.c;
    if (c.messageReader != Ꮡr) {
        return (0, io.EOF);
    }

    while (c.readErr == nil) {
        if (c.readRemaining > 0) {
            if ((int64)len(b) > c.readRemaining) {
                b = b.slice(0, (nint)(c.readRemaining));
            }
            var (n, errΔ1) = c.br.Read(b);
            c.readErr = hideTempErr(errΔ1);
            if (c.isServer) {
                c.readMaskPos = maskBytes(c.readMaskKey, c.readMaskPos, b.slice(0, n));
            }
            var rem = c.readRemaining;
            rem -= (int64)n;
            c.setReadRemaining(rem);
            if (c.readRemaining > 0 && AreEqual(c.readErr, io.EOF)) {
                c.readErr = new CloseErrorжerror(errUnexpectedEOF);
            }
            return (n, c.readErr);
        }

        if (c.readFinal) {
            c.messageReader = default;
            return (0, io.EOF);
        }

        var (frameType, errΔ2) = c.advanceFrame();
        switch (ᐧ) {
        case {} when errΔ2 != nil: {
            c.readErr = hideTempErr(errΔ2);
            break;
        }
        case {} when frameType == TextMessage || frameType == BinaryMessage: {
            c.readErr = errors.New("websocket: internal error, unexpected text or binary in Reader");
            break;
        }}

    }

    var err = c.readErr;
    if (AreEqual(err, io.EOF) && c.messageReader == Ꮡr) {
        err = new CloseErrorжerror(errUnexpectedEOF);
    }
    return (0, err);
}

internal static error Close⁔(/*this*/ ref messageReader r) {
    return default;
}

internal static (nint messageType, slice<byte> p, error err) ReadMessage⁔(/*this*/ ж<Conn> Ꮡc) {
    nint messageType = default;
    slice<byte> p = default;
    error err = default;

    io.Reader r = default;
    (messageType, r, err) = Ꮡc.NextReader();
    if (err != nil) {
        return (messageType, default, err);
    }
    (p, err) = ioutil.ReadAll(r);
    return (messageType, p, err);
}

internal static partial error SetReadDeadline⁔(/*this*/ ref Conn c, time.Time t) {
    return c.conn.SetReadDeadline(t);
}

internal static void SetReadLimit⁔(/*this*/ ref Conn c, int64 limit) {
    c.readLimit = limit;
}

internal static Func<nint, @string, error> CloseHandler⁔(/*this*/ ref Conn c) {
    return c.handleClose;
}

internal static void SetCloseHandler⁔(/*this*/ ж<Conn> Ꮡc, Func<nint, @string, error> h) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (h == nil) {
        h = [GoFunc("(*Conn).SetCloseHandler.func1")] error (nint code, @string text) => {
            var message = FormatCloseMessage(code, "");
            Ꮡc.WriteControl(CloseMessage, message, time.Now().Add(writeWait));
            return default;
        };
    }
    c.handleClose = h;
}

internal static Func<@string, error> PingHandler⁔(/*this*/ ref Conn c) {
    return c.handlePing;
}

internal static void SetPingHandler⁔(/*this*/ ж<Conn> Ꮡc, Func<@string, error> h) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (h == nil) {
        h = [GoFunc("(*Conn).SetPingHandler.func1")] error (@string message) => {
            var err = Ꮡc.WriteControl(PongMessage, slice<byte>(message), time.Now().Add(writeWait));
            if (AreEqual(err, ErrCloseSent)) {
                return default;
            } else if (err._<net.Error>(ᐧ) is var (e, ok) && ok && e.Temporary()) {
                return default;
            }
            return err;
        };
    }
    c.handlePing = h;
}

internal static Func<@string, error> PongHandler⁔(/*this*/ ref Conn c) {
    return c.handlePong;
}

internal static void SetPongHandler⁔(/*this*/ ref Conn c, Func<@string, error> h) {
    if (h == nil) {
        h = [GoFunc("(*Conn).SetPongHandler.func1")] error (@string _) => default;
    }
    c.handlePong = h;
}

internal static net.Conn NetConn⁔(/*this*/ ref Conn c) {
    return c.conn;
}

internal static net.Conn UnderlyingConn⁔(/*this*/ ref Conn c) {
    return c.conn;
}

internal static void EnableWriteCompression⁔(/*this*/ ref Conn c, bool enable) {
    c.enableWriteCompression = enable;
}

internal static error SetCompressionLevel⁔(/*this*/ ref Conn c, nint level) {
    if (!isValidCompressionLevel(level)) {
        return errors.New("websocket: invalid compression level");
    }
    c.compressionLevel = level;
    return default;
}

public static slice<byte> FormatCloseMessage(nint closeCode, @string text) {
    if (closeCode == CloseNoStatusReceived) {
        return [];
    }
    var buf = new slice<byte>(2 + len(text));
    binary.BigEndian.PutUint16(buf, (uint16)closeCode);
    copy(buf[2..], text);
    return buf;
}

} // end websocket_package
