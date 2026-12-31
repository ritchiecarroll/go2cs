// Copyright (c) 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io;

using subtle = crypto.subtle_package;
using crypto;

partial class edwards25519_package {

partial struct projLookupTable {
    internal array<projCached> points = new(8);
}

partial struct affineLookupTable {
    internal array<affineCached> points = new(8);
}

partial struct nafLookupTable5 {
    internal array<projCached> points = new(8);
}

partial struct nafLookupTable8 {
    internal array<affineCached> points = new(64);
}

internal static void FromP3⁔(/*this*/ ref projLookupTable v, ж<Point> q) {
    Ꮡ(v.points, 0).FromP3(q);
    ref var tmpP3 = ref heap<Point>(new Point(), out var ᏑtmpP3);
    ref var tmpP1xP1 = ref heap<projP1xP1>(new projP1xP1(), out var ᏑtmpP1xP1);
    for (nint i = 0; i < 7; i++) {
        var evalᴛ1 = ᏑtmpP1xP1.Add(q, Ꮡ(v.points, i));
        var evalᴛ2 = ᏑtmpP3.fromP1xP1(evalᴛ1);
        Ꮡ(v.points, i + 1).FromP3(evalᴛ2);
    }
}

internal static void FromP3⁔(/*this*/ ref affineLookupTable v, ж<Point> q) {
    Ꮡ(v.points, 0).FromP3(q);
    ref var tmpP3 = ref heap<Point>(new Point(), out var ᏑtmpP3);
    ref var tmpP1xP1 = ref heap<projP1xP1>(new projP1xP1(), out var ᏑtmpP1xP1);
    for (nint i = 0; i < 7; i++) {
        var evalᴛ1 = ᏑtmpP1xP1.AddAffine(q, Ꮡ(v.points, i));
        var evalᴛ2 = ᏑtmpP3.fromP1xP1(evalᴛ1);
        Ꮡ(v.points, i + 1).FromP3(evalᴛ2);
    }
}

internal static void FromP3⁔(/*this*/ ref nafLookupTable5 v, ж<Point> q) {
    Ꮡ(v.points, 0).FromP3(q);
    ref var q2 = ref heap<Point>(new Point(), out var Ꮡq2);
    Ꮡq2.Add(q, q);
    ref var tmpP3 = ref heap<Point>(new Point(), out var ᏑtmpP3);
    ref var tmpP1xP1 = ref heap<projP1xP1>(new projP1xP1(), out var ᏑtmpP1xP1);
    for (nint i = 0; i < 7; i++) {
        var evalᴛ1 = ᏑtmpP1xP1.Add(Ꮡq2, Ꮡ(v.points, i));
        var evalᴛ2 = ᏑtmpP3.fromP1xP1(evalᴛ1);
        Ꮡ(v.points, i + 1).FromP3(evalᴛ2);
    }
}

internal static void FromP3⁔(/*this*/ ref nafLookupTable8 v, ж<Point> q) {
    Ꮡ(v.points, 0).FromP3(q);
    ref var q2 = ref heap<Point>(new Point(), out var Ꮡq2);
    Ꮡq2.Add(q, q);
    ref var tmpP3 = ref heap<Point>(new Point(), out var ᏑtmpP3);
    ref var tmpP1xP1 = ref heap<projP1xP1>(new projP1xP1(), out var ᏑtmpP1xP1);
    for (nint i = 0; i < 63; i++) {
        var evalᴛ1 = ᏑtmpP1xP1.AddAffine(Ꮡq2, Ꮡ(v.points, i));
        var evalᴛ2 = ᏑtmpP3.fromP1xP1(evalᴛ1);
        Ꮡ(v.points, i + 1).FromP3(evalᴛ2);
    }
}

internal static void SelectInto⁔(/*this*/ ref projLookupTable v, ж<projCached> dest, int8 x) {
    var xmask = (int8)((x >> 7));
    var xabs = (uint8)((int8)((x + xmask) ^ xmask));

    dest.Zero();
    for (nint j = 1; j <= 8; j++) {
        nint cond = subtle.ConstantTimeByteEq(xabs, (uint8)j);
        dest.Select(Ꮡ(v.points, j - 1), dest, cond);
    }
    dest.CondNeg((nint)((int8)(xmask & 1)));
}

internal static void SelectInto⁔(/*this*/ ref affineLookupTable v, ж<affineCached> dest, int8 x) {
    var xmask = (int8)((x >> 7));
    var xabs = (uint8)((int8)((x + xmask) ^ xmask));

    dest.Zero();
    for (nint j = 1; j <= 8; j++) {
        nint cond = subtle.ConstantTimeByteEq(xabs, (uint8)j);
        dest.Select(Ꮡ(v.points, j - 1), dest, cond);
    }
    dest.CondNeg((nint)((int8)(xmask & 1)));
}

internal static void SelectInto⁔(/*this*/ ref nafLookupTable5 v, ж<projCached> Ꮡdest, int8 x) {
    ref var dest = ref Ꮡdest.DerefOrNull();

    dest = v.points[(int8)(x / 2)];
}

internal static void SelectInto⁔(/*this*/ ref nafLookupTable8 v, ж<affineCached> Ꮡdest, int8 x) {
    ref var dest = ref Ꮡdest.DerefOrNull();

    dest = v.points[(int8)(x / 2)];
}

} // end edwards25519_package
