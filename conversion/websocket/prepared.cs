// Copyright 2017 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bytes = bytes_package;
using net = net_package;
using sync = sync_package;
using time = time_package;
using io = io_package;

partial class websocket_package {

partial struct PreparedMessage {
    internal nint messageType;
    internal slice<byte> data;
    internal sync.Mutex mu;
    internal map<prepareKey, ж<preparedFrame>> frames;
}

partial struct prepareKey {
    internal bool isServer;
    internal bool compress;
    internal nint compressionLevel;
}

partial struct preparedFrame {
    internal sync.Once once;
    internal slice<byte> data;
}

public static (ж<PreparedMessage>, error) NewPreparedMessage(nint messageType, slice<byte> data) {
    var pm = Ꮡ(new PreparedMessage(
        messageType: messageType,
        frames: new map<prepareKey, ж<preparedFrame>>(),
        data: data
    ));

    var (_, frameData, err) = pm.frame(new prepareKey(isServer: true, compress: false));
    if (err != nil) {
        return (default, err);
    }

    pm.data = frameData.slice(len(frameData) - len(data));
    return (pm, default);
}

internal static (nint, slice<byte>, error) frame⁔(/*this*/ ж<PreparedMessage> Ꮡpm, prepareKey key) {
    ref var pm = ref Ꮡpm.DerefOrNull();

    pm.mu.Lock();
    var (frame, ok) = pm.frames[key, ꟷ];
    if (!ok) {
        frame = Ꮡ(new preparedFrame());
        pm.frames[key] = frame;
    }
    pm.mu.Unlock();

    ref var err = ref heap<error>(out var Ꮡerr);
    var frameʗ1 = frame;
    var keyʗ1 = key;
    frame.Ꮡonce.Do([GoFunc("(*PreparedMessage).frame.func1")] () => {
        var mu = new channel<EmptyStruct>(1);
        mu.ᐸꟷ(new EmptyStruct());
        ref var nc = ref heap(new prepareConn(), out var Ꮡnc);
        var c = Ꮡ(new Conn(
            conn: new prepareConnжConn(Ꮡnc),
            mu: mu,
            isServer: keyʗ1.isServer,
            compressionLevel: keyʗ1.compressionLevel,
            enableWriteCompression: true,
            writeBuf: new slice<byte>(defaultWriteBufferSize + maxFrameHeaderSize)
        ));
        if (keyʗ1.compress) {
            c.newCompressionWriter = compressNoContextTakeover;
        }
        Ꮡerr.ValueSlot = c.WriteMessage(Ꮡpm.Value.messageType, Ꮡpm.Value.data);
        var evalᴛ1 = nc.buf.Bytes();
        frameʗ1.data = evalᴛ1;
    });
    return (pm.messageType, frame.data, err);
}

partial struct prepareConn {
    internal bytes.Buffer buf;
    /*embed*/ public net_package.Conn Conn;
}

// Go method set entry for the promoted 'Conn.Close()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static error Close⁔(/*this*/ prepareConn recvᴛ) => recvᴛ.Conn.Close();

// Go method set entry for the promoted 'Conn.LocalAddr()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static net.Addr LocalAddr⁔(/*this*/ prepareConn recvᴛ) => recvᴛ.Conn.LocalAddr();

// Go method set entry for the promoted 'Conn.Read()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static (nint, error) Read⁔(/*this*/ prepareConn recvᴛ, slice<byte> b) => recvᴛ.Conn.Read(b);

// Go method set entry for the promoted 'Conn.RemoteAddr()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static net.Addr RemoteAddr⁔(/*this*/ prepareConn recvᴛ) => recvᴛ.Conn.RemoteAddr();

// Go method set entry for the promoted 'Conn.SetDeadline()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static error SetDeadline⁔(/*this*/ prepareConn recvᴛ, time.Time t) => recvᴛ.Conn.SetDeadline(t);

// Go method set entry for the promoted 'Conn.SetReadDeadline()' - provided ONLY by the embedded
// interface field in *prepareConn's method set; see the pointer-only satisfaction record.
internal static error SetReadDeadline⁔(/*this*/ prepareConn recvᴛ, time.Time t) => recvᴛ.Conn.SetReadDeadline(t);

internal static (nint, error) Write⁔(/*this*/ ref prepareConn pc, slice<byte> p) { return pc.buf.Write(p); }
internal static error SetWriteDeadline⁔(/*this*/ ref prepareConn pc, time.Time t) { return default; }

} // end websocket_package
