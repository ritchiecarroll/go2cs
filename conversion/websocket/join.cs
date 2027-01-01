// Copyright 2019 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using io = io_package;
using strings = strings_package;

partial class websocket_package {

public static io.Reader JoinMessages(ж<Conn> c, @string term) {
    return new joinReaderжReader(Ꮡ(new joinReader(c: c, term: term)));
}

partial struct joinReader {
    internal ж<Conn> c;
    internal @string term;
    internal io.Reader r;
}

internal static partial (nint, error) Read⁔(/*this*/ ref joinReader r, slice<byte> p) {
    if (r.r == nil) {
        error errΔ1 = default;
        (_, r.r, errΔ1) = r.c.NextReader();
        if (errΔ1 != nil) {
            return (0, errΔ1);
        }
        if (r.term != ""u8) {
            var evalᴛ1 = strings.NewReader(r.term);
            r.r = io.MultiReader(r.r, new strings_ReaderжReader(evalᴛ1));
        }
    }
    var (n, err) = r.r.Read(p);
    if (AreEqual(err, io.EOF)) {
        err = default;
        r.r = default;
    }
    return (n, err);
}

} // end websocket_package
