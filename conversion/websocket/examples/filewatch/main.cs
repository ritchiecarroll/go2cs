// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using flag = flag_package;
using template = html.template_package;
using ioutil = io.ioutil_package;
using Δlog = log_package;
using http = net.http_package;
using os = os_package;
using strconv = strconv_package;
using time = time_package;
using websocket = github.com.gorilla.websocket_package;
using fs = io.fs_package;
using github.com.gorilla;
using html;
using io;
using net;
using Δio = io_package;

partial class main_package {

internal static time.Duration writeWait => /* 10 * time.Second */ 10000000000;
internal static time.Duration pongWait => /* 60 * time.Second */ 60000000000;
internal static time.Duration pingPeriod => /* (pongWait * 9) / 10 */ 54000000000;
internal static time.Duration filePeriod => /* 10 * time.Second */ 10000000000;

internal static ж<@string> addr = flag.String("addr", ":8080", "http service address");
internal static ж<template.Template> homeTempl;
internal static void initᴛhomeTempl() {
    var (ᴛ1, ᴛ2) = template.New("").Parse(homeHTML);
    homeTempl = template.Must(ᴛ1, ᴛ2);
}
internal static @string filename;
internal static readonly ж<websocket.Upgrader> Ꮡupgrader = new StaticBox<websocket.Upgrader>(new websocket.Upgrader(
    ReadBufferSize: 1024,
    WriteBufferSize: 1024
));
internal static ref websocket.Upgrader upgrader => ref ((StaticBox<websocket.Upgrader>)Ꮡupgrader).ValueSlot;

internal static partial (slice<byte>, time.Time, error) readFileIfModified(time.Time lastMod) {
    var (fi, err) = os.Stat(filename);
    if (err != nil) {
        return (default, lastMod, err);
    }
    if (!fi.ModTime().After(lastMod)) {
        return (default, lastMod, default);
    }
    (var p, err) = ioutil.ReadFile(filename);
    if (err != nil) {
        return (default, fi.ModTime(), err);
    }
    return (p, fi.ModTime(), default);
}

internal static void reader(ж<websocket.Conn> Ꮡws) { GoFrame ᒐ = default; try {
    ref var ws = ref Ꮡws.DerefOrNull();

    defer(() => Ꮡws.Value.Close(), ref ᒐ);
    ws.SetReadLimit(512);
    ws.SetReadDeadline(time.Now().Add(pongWait));
    ws.SetPongHandler([GoFunc("reader.func1")] (@string _Δp0) => {
        Ꮡws.Value.SetReadDeadline(time.Now().Add(pongWait));
        return default;
    });
    for (;;) {
        var (_, _, err) = Ꮡws.ReadMessage();
        if (err != nil) {
            break;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void writer(ж<websocket.Conn> Ꮡws, time.Time lastMod) { GoFrame ᒐ = default; try {
    ref var ws = ref Ꮡws.DerefOrNull();

    @string lastError = "";
    var pingTicker = time.NewTicker(pingPeriod);
    var fileTicker = time.NewTicker(filePeriod);
    var fileTickerʗ1 = fileTicker;
    var pingTickerʗ1 = pingTicker;
    defer([GoFunc("writer.func1")] () => {
        pingTickerʗ1.Stop();
        fileTickerʗ1.Stop();
        Ꮡws.Value.Close();
    }, ref ᒐ);
    for (;;) {
        var selᴛ1 = fileTicker.C;
        var selᴛ2 = pingTicker.C;
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out _): {
            slice<byte> p = default;
            error err = default;

            (p, lastMod, err) = readFileIfModified(lastMod);

            if (err != nil) {
                @string s = err.Error(); if (s != lastError) {
                    lastError = s;
                    p = slice<byte>(lastError);
                }
            } else {
                lastError = "";
            }

            if (p != nil) {
                ws.SetWriteDeadline(time.Now().Add(writeWait));
                var errΔ1 = Ꮡws.WriteMessage(websocket.TextMessage, p); if (errΔ1 != nil) {
                    return;
                }
            }
            break;
        }
        case 1 when selᴛ2.ꟷᐳ(out _): {
            ws.SetWriteDeadline(time.Now().Add(writeWait));
            {
                var err = Ꮡws.WriteMessage(websocket.PingMessage, []); if (err != nil) {
                    return;
                }
            }
            break;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void serveWs(http.ResponseWriter w, ж<http.Request> r) {
    var (ws, err) = upgrader.Upgrade(w, r, default);
    if (err != nil) {
        var (_, ok) = err._<websocket.HandshakeError>(ᐧ); if (!ok) {
            Δlog.Println(err);
        }
        return;
    }

    ref var lastMod = ref heap(new time.Time(), out var ᏑlastMod);
    var (n, errΔ1) = strconv.ParseInt(r.FormValue("lastMod"), 16, 64); if (errΔ1 == nil) {
        lastMod = time.Unix(0, n);
    }

    goǃ(writer, ws, lastMod);
    reader(ws);
}

internal partial struct serveHome_type /*dyn*/ {
    public @string Host;
    public @string Data;
    public @string LastMod;
}

internal static partial void serveHome(http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.URL.Path != "/"u8) {
        http.Error(w, "Not found", http.StatusNotFound);
        return;
    }
    if (r.Method != http.MethodGet) {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed);
        return;
    }
    w.Header().Set("Content-Type", "text/html; charset=utf-8");
    var (p, lastMod, err) = readFileIfModified(new time.Time());
    if (err != nil) {
        p = slice<byte>(err.Error());
        lastMod = time.Unix(0, 0);
    }
    var evalᴛ1 = lastMod.UnixNano();
    var evalᴛ2 = strconv.FormatInt(evalᴛ1, 16);
    ref var v = ref heap(new serveHome_type(), out var Ꮡv);

    v = new serveHome_type(
        r.Host,
        (@string)p,
        evalᴛ2
    );
    homeTempl.Execute(http_ResponseWriterᴠWriter.ᐧFrom(w), Ꮡv);
}

internal static void main() {
    flag.Parse();
    if (flag.NArg() != 1) {
        Δlog.Fatal("filename not specified");
    }
    filename = flag.Args()[0];
    http.HandleFunc("/", serveHome);
    http.HandleFunc("/ws", serveWs);
    var err = http.ListenAndServe(addr.Value, default); if (err != nil) {
        Δlog.Fatal(err);
    }
}

internal static readonly @string homeHTML = """
<!DOCTYPE html>
<html lang="en">
    <head>
        <title>WebSocket Example</title>
    </head>
    <body>
        <pre id="fileData">{{.Data}}</pre>
        <script type="text/javascript">
            (function() {
                var data = document.getElementById("fileData");
                var conn = new WebSocket("ws://{{.Host}}/ws?lastMod={{.LastMod}}");
                conn.onclose = function(evt) {
                    data.textContent = 'Connection closed';
                }
                conn.onmessage = function(evt) {
                    console.log('file updated');
                    data.textContent = evt.data;
                }
            })();
        </script>
    </body>
</html>

"""u8.Raw();

} // end main_package
