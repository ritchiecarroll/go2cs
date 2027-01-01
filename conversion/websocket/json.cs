// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using json = encoding.json_package;
using io = io_package;
using encoding;

partial class websocket_package {

public static partial error WriteJSON(ж<Conn> c, any v) {
    return c.WriteJSON(v);
}

internal static partial error WriteJSON⁔(/*this*/ ж<Conn> Ꮡc, any v) {
    var (w, err) = Ꮡc.NextWriter(TextMessage);
    if (err != nil) {
        return err;
    }
    var err1 = json.NewEncoder(w).Encode(v);
    var err2 = w.Close();
    if (err1 != nil) {
        return err1;
    }
    return err2;
}

public static error ReadJSON(ж<Conn> c, any v) {
    return c.ReadJSON(v);
}

internal static error ReadJSON⁔(/*this*/ ж<Conn> Ꮡc, any v) {
    var (_, r, err) = Ꮡc.NextReader();
    if (err != nil) {
        return err;
    }
    err = json.NewDecoder(r).Decode(v);
    if (AreEqual(err, io.EOF)) {
        err = io.ErrUnexpectedEOF;
    }
    return err;
}

} // end websocket_package
