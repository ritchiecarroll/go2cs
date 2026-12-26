// Copyright 2015 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using bufio = bufio_package;
using flag = flag_package;
using Δio = io_package;
using Δlog = log_package;
using http = net.http_package;
using Δos = os_package;
using exec = go.os.exec_package;
using time = time_package;
using websocket = github.com.gorilla.websocket_package;
using github.com.gorilla;
using go.os;
using net;

partial class main_package {

internal static ж<@string> addr = flag.String("addr", "127.0.0.1:8080", "http service address");
internal static @string cmdPath;

internal static time.Duration writeWait => /* 10 * time.Second */ 10000000000;
internal static UntypedInt maxMessageSize => 8192;
internal static time.Duration pongWait => /* 60 * time.Second */ 60000000000;
internal static time.Duration pingPeriod => /* (pongWait * 9) / 10 */ 54000000000;
internal static time.Duration closeGracePeriod => /* 10 * time.Second */ 10000000000;

internal static void pumpStdin(ж<websocket.Conn> Ꮡws, Δio.Writer w) { GoFrame ᒐ = default; try {
    ref var ws = ref Ꮡws.DerefOrNull();

    defer(() => Ꮡws.Value.Close(), ref ᒐ);
    ws.SetReadLimit(maxMessageSize);
    ws.SetReadDeadline(time.Now().Add(pongWait));
    ws.SetPongHandler([GoFunc("pumpStdin.func1")] (@string _Δp0) => {
        Ꮡws.Value.SetReadDeadline(time.Now().Add(pongWait));
        return default;
    });
    for (;;) {
        var (_, message, err) = Ꮡws.ReadMessage();
        if (err != nil) {
            break;
        }
        message = append(message, (byte)'\n');
        var (_, errΔ1) = w.Write(message); if (errΔ1 != nil) {
            break;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pumpStdout(ж<websocket.Conn> Ꮡws, Δio.Reader r, channel<EmptyStruct> done) { GoFrame ᒐ = default; try {
    ref var ws = ref Ꮡws.DerefOrNull();

    defer([GoFunc("pumpStdout.func1")] () => {
    }, ref ᒐ);
    var s = bufio.NewScanner(r);
    while (s.Scan()) {
        ws.SetWriteDeadline(time.Now().Add(writeWait));
        var err = Ꮡws.WriteMessage(websocket.TextMessage, s.Bytes()); if (err != nil) {
            ws.Close();
            break;
        }
    }
    if (s.Err() != nil) {
        Δlog.Println("scan:", s.Err());
    }
    close(done);

    ws.SetWriteDeadline(time.Now().Add(writeWait));
    Ꮡws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""));
    time.Sleep(closeGracePeriod);
    ws.Close();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void ping(ж<websocket.Conn> ws, channel<EmptyStruct> done) { GoFrame ᒐ = default; try {
    var ticker = time.NewTicker(pingPeriod);
    var tickerʗ1 = ticker;
    defer(tickerʗ1.Stop, ref ᒐ);
    for (;;) {
        var selᴛ1 = ticker.C;
        var doneᴛ1 = done;
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(doneᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out _): {
            var err = ws.WriteControl(websocket.PingMessage, [], time.Now().Add(writeWait)); if (err != nil) {
                Δlog.Println("ping:", err);
            }
            break;
        }
        case 1 when doneᴛ1.ꟷᐳ(out _): {
            return;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void internalError(ж<websocket.Conn> ws, @string msg, error err) {
    Δlog.Println(msg, err);
    ws.WriteMessage(websocket.TextMessage, slice<byte>("Internal server error."u8));
}

internal static readonly ж<websocket.Upgrader> Ꮡupgrader = new StaticBox<websocket.Upgrader>(new websocket.Upgrader());
internal static ref websocket.Upgrader upgrader => ref ((StaticBox<websocket.Upgrader>)Ꮡupgrader).ValueSlot;

internal static partial void serveWs(http.ResponseWriter w, ж<http.Request> r) { GoFrame ᒐ = default; try {
    var (ws, err) = upgrader.Upgrade(w, r, default);
    if (err != nil) {
        Δlog.Println("upgrade:", err);
        return;
    }

    var wsʗ1 = ws;
    defer(() => wsʗ1.Close(), ref ᒐ);

    (var outr, var outw, err) = Δos.Pipe();
    if (err != nil) {
        internalError(ws, "stdout:", err);
        return;
    }
    var outrʗ1 = outr;
    defer(() => outrʗ1.Close(), ref ᒐ);
    var outwʗ1 = outw;
    defer(() => outwʗ1.Close(), ref ᒐ);

    (var inr, var inw, err) = Δos.Pipe();
    if (err != nil) {
        internalError(ws, "stdin:", err);
        return;
    }
    var inrʗ1 = inr;
    defer(() => inrʗ1.Close(), ref ᒐ);
    var inwʗ1 = inw;
    defer(() => inwʗ1.Close(), ref ᒐ);

    var evalᴛ1 = flag.Args();
    (var proc, err) = Δos.StartProcess(cmdPath, evalᴛ1, Ꮡ(new Δos.ProcAttr(
        Files: [inr, outw, outw]
    )));
    if (err != nil) {
        internalError(ws, "start:", err);
        return;
    }

    inr.Close();
    outw.Close();

    var stdoutDone = new channel<EmptyStruct>(0);
    goǃ(pumpStdout, ws, new os_FileжReader(outr), stdoutDone);
    goǃ(ping, ws, stdoutDone);

    pumpStdin(ws, new Δos.FileжWriter(inw));

    inw.Close();

    var errΔ1 = proc.Signal(Δos.Interrupt); if (errΔ1 != nil) {
        Δlog.Println("inter:", errΔ1);
    }

    var stdoutDoneᴛ1 = stdoutDone;
    var selᴛ4 = time.After(time.Second);
    switch (select(ᐸꟷ(stdoutDoneᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ4, ꓸꓸꓸ))) {
    case 0 when stdoutDoneᴛ1.ꟷᐳ(out _): {
        break;
    }
    case 1 when selᴛ4.ꟷᐳ(out _): {
        var errΔ2 = proc.Signal(Δos.Kill); if (errΔ2 != nil) {
            Δlog.Println("term:", errΔ2);
        }
        ᐸꟷ(stdoutDone);
        break;
    }}

    var (_, errΔ3) = proc.Wait(); if (errΔ3 != nil) {
        Δlog.Println("wait:", errΔ3);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void serveHome(http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.URL.Path != "/"u8) {
        http.Error(w, "Not found", http.StatusNotFound);
        return;
    }
    if (r.Method != http.MethodGet) {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed);
        return;
    }
    http.ServeFile(w, Ꮡr, "home.html");
}

internal static void main() {
    flag.Parse();
    if (len(flag.Args()) < 1) {
        Δlog.Fatal("must specify at least one argument");
    }
    error err = default;
    (cmdPath, err) = exec.LookPath(flag.Args()[0]);
    if (err != nil) {
        Δlog.Fatal(err);
    }
    http.HandleFunc("/", serveHome);
    http.HandleFunc("/ws", serveWs);
    Δlog.Fatal(http.ListenAndServe(addr.Value, default));
}

} // end main_package
