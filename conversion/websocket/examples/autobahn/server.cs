// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla.websocket.examples;

using errors = errors_package;
using flag = flag_package;
using io = io_package;
using log = log_package;
using http = net.http_package;
using time = time_package;
using utf8 = unicode.utf8_package;
using websocket = go.github.com.gorilla.websocket_package;
using go.github.com.gorilla;
using net;
using unicode;

partial class main_package {

[GoLazy] partial class lazyᴛupgrader { internal static readonly ж<websocket.Upgrader> Ꮡupgrader = new StaticBox<websocket.Upgrader>(new websocket.Upgrader(
    ReadBufferSize: 4096,
    WriteBufferSize: 4096,
    EnableCompression: true,
    CheckOrigin: [GoFunc("init.func1")] (ж<http.Request> r) => true
)); }
internal static ref websocket.Upgrader upgrader => ref ((StaticBox<websocket.Upgrader>)Ꮡupgrader).ValueSlot;

internal partial struct echoCopy_dst /*dyn*/ {
    /*embed*/ public io_package.Writer Writer;
}

internal static void echoCopy(http.ResponseWriter w, ж<http.Request> r, bool writerOnly) { GoFrame ᒐ = default; try {
    var (conn, err) = upgrader.Upgrade(w, r, default);
    if (err != nil) {
        log.Println("Upgrade:", err);
        return;
    }
    var connʗ1 = conn;
    defer(() => connʗ1.Close(), ref ᒐ);
    for (;;) {
        var (mt, rΔ1, errΔ1) = conn.NextReader();
        if (errΔ1 != nil) {
            if (!AreEqual(errΔ1, io.EOF)) {
                log.Println("NextReader:", errΔ1);
            }
            return;
        }
        if (mt == websocket.TextMessage) {
            rΔ1 = new validatorжReader(Ꮡ(new validator(r: rΔ1)));
        }
        (var wΔ1, errΔ1) = conn.NextWriter(mt);
        if (errΔ1 != nil) {
            log.Println("NextWriter:", errΔ1);
            return;
        }
        if (mt == websocket.TextMessage) {
            rΔ1 = new validatorжReader(Ꮡ(new validator(r: rΔ1)));
        }
        if (writerOnly) {
            (_, errΔ1) = io.Copy(new echoCopy_dst(wΔ1), rΔ1);
        } else {
            (_, errΔ1) = io.Copy(wΔ1, rΔ1);
        }
        if (errΔ1 != nil) {
            if (AreEqual(errΔ1, errInvalidUTF8)) {
                conn.WriteControl(websocket.CloseMessage,
                    websocket.FormatCloseMessage(websocket.CloseInvalidFramePayloadData, ""),
                    new time.Time());
            }
            log.Println("Copy:", errΔ1);
            return;
        }
        errΔ1 = wΔ1.Close();
        if (errΔ1 != nil) {
            log.Println("Close:", errΔ1);
            return;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void echoCopyWriterOnly(http.ResponseWriter w, ж<http.Request> r) {
    echoCopy(w, r, true);
}

internal static void echoCopyFull(http.ResponseWriter w, ж<http.Request> r) {
    echoCopy(w, r, false);
}

internal static void echoReadAll(http.ResponseWriter w, ж<http.Request> r, bool writeMessage, bool writePrepared) { GoFrame ᒐ = default; try {
    var (conn, err) = upgrader.Upgrade(w, r, default);
    if (err != nil) {
        log.Println("Upgrade:", err);
        return;
    }
    var connʗ1 = conn;
    defer(() => connʗ1.Close(), ref ᒐ);
    for (;;) {
        var (mt, b, errΔ1) = conn.ReadMessage();
        if (errΔ1 != nil) {
            if (!AreEqual(errΔ1, io.EOF)) {
                log.Println("NextReader:", errΔ1);
            }
            return;
        }
        if (mt == websocket.TextMessage) {
            if (!utf8.Valid(b)) {
                conn.WriteControl(websocket.CloseMessage,
                    websocket.FormatCloseMessage(websocket.CloseInvalidFramePayloadData, ""),
                    new time.Time());
                log.Println("ReadAll: invalid utf8");
            }
        }
        if (writeMessage) {
            if (!writePrepared) {
                errΔ1 = conn.WriteMessage(mt, b);
                if (errΔ1 != nil) {
                    log.Println("WriteMessage:", errΔ1);
                }
            } else {
                var (pm, errΔ2) = websocket.NewPreparedMessage(mt, b);
                if (errΔ2 != nil) {
                    log.Println("NewPreparedMessage:", errΔ2);
                    return;
                }
                errΔ2 = conn.WritePreparedMessage(pm);
                if (errΔ2 != nil) {
                    log.Println("WritePreparedMessage:", errΔ2);
                }
            }
        } else {
            var (wΔ1, errΔ3) = conn.NextWriter(mt);
            if (errΔ3 != nil) {
                log.Println("NextWriter:", errΔ3);
                return;
            }
            var (_, errΔ4) = wΔ1.Write(b); if (errΔ4 != nil) {
                log.Println("Writer:", errΔ4);
                return;
            }
            var errΔ5 = wΔ1.Close(); if (errΔ5 != nil) {
                log.Println("Close:", errΔ5);
                return;
            }
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void echoReadAllWriter(http.ResponseWriter w, ж<http.Request> r) {
    echoReadAll(w, r, false, false);
}

internal static void echoReadAllWriteMessage(http.ResponseWriter w, ж<http.Request> r) {
    echoReadAll(w, r, true, false);
}

internal static void echoReadAllWritePreparedMessage(http.ResponseWriter w, ж<http.Request> r) {
    echoReadAll(w, r, true, true);
}

internal static partial void serveHome(http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.URL.Path != "/"u8) {
        http.Error(w, "Not found.", http.StatusNotFound);
        return;
    }
    if (r.Method != http.MethodGet) {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed);
        return;
    }
    w.Header().Set("Content-Type", "text/html; charset=utf-8");
    io.WriteString(http_ResponseWriterᴠWriter.ᐧFrom(w), "<html><body>Echo Server</body></html>");
}

internal static ж<@string> addr = flag.String("addr", ":9000", "http service address");

internal static void main() {
    flag.Parse();
    http.HandleFunc("/", serveHome);
    http.HandleFunc("/c", echoCopyWriterOnly);
    http.HandleFunc("/f", echoCopyFull);
    http.HandleFunc("/r", echoReadAllWriter);
    http.HandleFunc("/m", echoReadAllWriteMessage);
    http.HandleFunc("/p", echoReadAllWritePreparedMessage);
    var err = http.ListenAndServe(addr.Value, default);
    if (err != nil) {
        log.Fatal("ListenAndServe: ", err);
    }
}

partial struct validator {
    internal nint state;
    internal rune x;
    internal io.Reader r;
}

internal static error errInvalidUTF8 = errors.New("invalid utf8");

internal static (nint, error) Read(this ref validator r, slice<byte> p) {
    var (n, err) = r.r.Read(p);
    nint state = r.state;
    var x = r.x;
    foreach (var (_, b) in range(p.slice(0, n))) {
        (state, x) = decode(state, x, b);
        if (state == utf8Reject) {
            break;
        }
    }
    r.state = state;
    r.x = x;
    if (state == utf8Reject || (AreEqual(err, io.EOF) && state != utf8Accept)) {
        return (n, errInvalidUTF8);
    }
    return (n, err);
}

[GoLazy] partial class lazyᴛutf8d { internal static array<byte> utf8d = array<byte>([
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9,
    7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
    8, 8, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
    0xa, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x3, 0x4, 0x3, 0x3,
    0xb, 0x6, 0x6, 0x6, 0x5, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8, 0x8,
    0x0, 0x1, 0x2, 0x3, 0x5, 0x8, 0x7, 0x1, 0x1, 0x1, 0x4, 0x6, 0x1, 0x1, 0x1, 0x1,
    1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1,
    1, 2, 1, 1, 1, 1, 1, 2, 1, 2, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 1, 1, 1, 1, 1, 1, 1, 1,
    1, 2, 1, 1, 1, 1, 1, 1, 1, 2, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 3, 1, 1, 1, 1, 1, 1,
    1, 3, 1, 1, 1, 1, 1, 3, 1, 3, 1, 1, 1, 1, 1, 1, 1, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1
]); }

internal static UntypedInt utf8Accept => 0;
internal static UntypedInt utf8Reject => 1;

internal static (nint, rune) decode(nint state, rune x, byte b) {
    var t = utf8d[b];
    if (state != utf8Accept) {
        x = (rune)((byte)(b & 0x3f)) | (x << 6);
    } else {
        x = (rune)((byte)((((byte)0xff).Rsh((uint64)(t))) & b));
    }
    state = (nint)utf8d[256 + state * 16 + (nint)t];
    return (state, x);
}

} // end main_package
