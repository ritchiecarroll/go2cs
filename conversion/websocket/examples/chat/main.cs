// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using flag = flag_package;
using Δlog = log_package;
using http = net.http_package;
using System.Runtime.CompilerServices;
using net;
using url = net.url_package;

partial class main_package {

internal static ж<@string> addr = flag.String("addr", ":8080", "http service address");

internal static void serveHome(http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    Δlog.Println(r.URL.OrTypedNil());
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

internal static partial void main() {
    flag.Parse();
    var hub = newHub();
    var hubʗ1 = hub;
    goǃ(hubʗ1.run);
    http.HandleFunc("/", serveHome);
    var hubʗ2 = hub;
    http.HandleFunc("/ws", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        serveWs(hubʗ2, w, r);
    });
    var err = http.ListenAndServe(addr.Value, default);
    if (err != nil) {
        Δlog.Fatal("ListenAndServe: ", err);
    }
}

} // end main_package
