// Copyright 2016 The Gorilla WebSocket Authors. All rights reserved.  Use of
// this source code is governed by a BSD-style license that can be found in the
// LICENSE file.

namespace go.github.com.gorilla;

using @unsafe = unsafe_package;

partial class websocket_package {

internal const nint wordSize = /* int(unsafe.Sizeof(uintptr(0))) */ 8;

internal static nint maskBytes(/*[4]*/ array<byte> key, nint pos, slice<byte> b) {
    key = key.Clone();

    if (len(b) < 2 * wordSize) {
        foreach (var i in range(len(b))) {
            b[i] ^= (byte)(key[(pos & 3)]);
            pos++;
        }
        return pos & 3;
    }

    nint nΔ1 = (nint)(uintptr)Ꮡ(b, 0) % wordSize; if (nΔ1 != 0) {
        nΔ1 = wordSize - nΔ1;
        foreach (var i in range(len(b.slice(0, nΔ1)))) {
            b[i] ^= (byte)(key[(pos & 3)]);
            pos++;
        }
        b = b.slice(nΔ1);
    }

    ref var k = ref heap(new array<byte>(8), out var Ꮡk);
    foreach (var i in range(len(k))) {
        k[i] = key[((pos + i) & 3)];
    }
    var kw = ~Ꮡk.Reinterpret<array<byte>, uintptr>();

    nint n = (len(b) / wordSize) * wordSize;
    for (nint i = 0; i < n; i += wordSize) {
        (@unsafe.Pointer.To<uintptr>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), (uintptr)i))).Value ^= kw;
    }

    b = b.slice(n);
    foreach (var i in range(len(b))) {
        b[i] ^= (byte)(key[(pos & 3)]);
        pos++;
    }

    return pos & 3;
}

} // end websocket_package
