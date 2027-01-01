// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using bytes = bytes_package;
using Δlog = log_package;
using http = net.http_package;
using time = time_package;
using websocket = github.com.gorilla.websocket_package;
using github.com.gorilla;
using net;
using Δio = io_package;

partial class main_package {

internal static time.Duration writeWait => /* 10 * time.Second */ 10000000000;
internal static time.Duration pongWait => /* 60 * time.Second */ 60000000000;
internal static time.Duration pingPeriod => /* (pongWait * 9) / 10 */ 54000000000;
internal static UntypedInt maxMessageSize => 512;

internal static slice<byte> newline = [(byte)'\n'];
internal static slice<byte> space = [(byte)' '];

internal static readonly ж<websocket.Upgrader> Ꮡupgrader = new StaticBox<websocket.Upgrader>(new websocket.Upgrader(
    ReadBufferSize: 1024,
    WriteBufferSize: 1024
));
internal static ref websocket.Upgrader upgrader => ref ((StaticBox<websocket.Upgrader>)Ꮡupgrader).ValueSlot;

partial struct Client {
    internal ж<Hub> hub;
    internal ж<websocket.Conn> conn;
    internal channel<slice<byte>> send;
}

internal static void readPump(this ж<Client> Ꮡc) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    defer([GoFunc("(*Client).readPump.func1")] () => {
        Ꮡc.Value.hub.unregister.ᐸꟷ(Ꮡc);
        Ꮡc.Value.conn.Close();
    }, ref ᒐ);
    c.conn.SetReadLimit(maxMessageSize);
    var evalᴛ1 = time.Now();
    var evalᴛ2 = evalᴛ1.Add(pongWait);
    c.conn.SetReadDeadline(evalᴛ2);
    c.conn.SetPongHandler([GoFunc("(*Client).readPump.func2")] (@string _Δp0) => {
        var evalᴛ3 = time.Now();
        var evalᴛ4 = evalᴛ3.Add(pongWait);
        Ꮡc.Value.conn.SetReadDeadline(evalᴛ4);
        return default;
    });
    for (;;) {
        var (_, message, err) = c.conn.ReadMessage();
        if (err != nil) {
            if (websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure)) {
                Δlog.Printf("error: %v", err);
            }
            break;
        }
        message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1));
        c.hub.broadcast.ᐸꟷ(message);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void writePump(this ж<Client> Ꮡc) { GoFrame ᒐ = default; try {
    ref var c = ref Ꮡc.DerefOrNull();

    var ticker = time.NewTicker(pingPeriod);
    var tickerʗ1 = ticker;
    defer([GoFunc("(*Client).writePump.func1")] () => {
        tickerʗ1.Stop();
        Ꮡc.Value.conn.Close();
    }, ref ᒐ);
    for (;;) {
        var selᴛ1 = c.send;
        var selᴛ2 = ticker.C;
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out var message, out var ok): {
            var evalᴛ1 = time.Now();
            var evalᴛ2 = evalᴛ1.Add(writeWait);
            c.conn.SetWriteDeadline(evalᴛ2);
            if (!ok) {
                c.conn.WriteMessage(websocket.CloseMessage, []);
                return;
            }

            var (w, err) = c.conn.NextWriter(websocket.TextMessage);
            if (err != nil) {
                return;
            }
            w.Write(message);

            nint n = len(c.send);
            for (nint i = 0; i < n; i++) {
                w.Write(newline);
                w.Write(ᐸꟷ(c.send));
            }

            var errΔ1 = w.Close(); if (errΔ1 != nil) {
                return;
            }
            break;
        }
        case 1 when selᴛ2.ꟷᐳ(out _): {
            var evalᴛ3 = time.Now();
            var evalᴛ4 = evalᴛ3.Add(writeWait);
            c.conn.SetWriteDeadline(evalᴛ4);
            {
                var err = c.conn.WriteMessage(websocket.PingMessage, default); if (err != nil) {
                    return;
                }
            }
            break;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void serveWs(ж<Hub> Ꮡhub, http.ResponseWriter w, ж<http.Request> r) {
    ref var hub = ref Ꮡhub.DerefOrNull();

    var (conn, err) = upgrader.Upgrade(w, r, default);
    if (err != nil) {
        Δlog.Println(err);
        return;
    }
    var client = Ꮡ(new Client(hub: Ꮡhub, conn: conn, send: new channel<slice<byte>>(256)));
    client.hub.register.ᐸꟷ(client);

    var clientʗ1 = client;
    goǃ(clientʗ1.writePump);
    var clientʗ2 = client;
    goǃ(clientʗ2.readPump);
}

} // end main_package
