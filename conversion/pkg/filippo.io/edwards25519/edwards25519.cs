// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io;

using errors = errors_package;
using field = go.filippo.io.edwards25519.field_package;
using go.filippo.io.edwards25519;
using ꓸꓸꓸжPoint = variadic<ж<edwards25519_package.Point>>;

partial class edwards25519_package {

partial struct projP1xP1 {
    public field.Element X, Y, Z, T;
}

partial struct projP2 {
    public field.Element X, Y, Z;
}

partial struct Point {
    internal incomparable _;
    internal field.Element x, y, z, t;
}

partial struct incomparable /*[0]Action*/;

internal static void checkInitialized(params ꓸꓸꓸжPoint pointsʗp) {
    var points = pointsʗp.sslice();

    foreach (var (_, p) in range(points)) {
        if (p.x == (new field.Element()) && p.y == (new field.Element())) {
            throw panic("edwards25519: use of uninitialized Point");
        }
    }
}

partial struct projCached {
    public field.Element YplusX, YminusX, Z, T2d;
}

partial struct affineCached {
    public field.Element YplusX, YminusX, T2d;
}

internal static ж<projP2> Zero⁔(/*this*/ ж<projP2> Ꮡv) {
    Ꮡv.ᏑX.Zero();
    Ꮡv.ᏑY.One();
    Ꮡv.ᏑZ.One();
    return Ꮡv;
}

internal static ж<Point> identity;
internal static void initᴛidentity() { identity = @new<Point>().SetBytes([
    1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]).Item1; }

public static ж<Point> NewIdentityPoint() {
    return @new<Point>().Set(identity);
}

internal static ж<Point> generator;
internal static void initᴛgenerator() { generator = @new<Point>().SetBytes([
    0x58, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66,
    0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66,
    0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66,
    0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66]).Item1; }

public static ж<Point> NewGeneratorPoint() {
    return @new<Point>().Set(generator);
}

internal static ж<projCached> Zero⁔(/*this*/ ж<projCached> Ꮡv) {
    Ꮡv.ᏑYplusX.One();
    Ꮡv.ᏑYminusX.One();
    Ꮡv.ᏑZ.One();
    Ꮡv.ᏑT2d.Zero();
    return Ꮡv;
}

internal static ж<affineCached> Zero⁔(/*this*/ ж<affineCached> Ꮡv) {
    Ꮡv.ᏑYplusX.One();
    Ꮡv.ᏑYminusX.One();
    Ꮡv.ᏑT2d.Zero();
    return Ꮡv;
}

internal static ж<Point> Set⁔(/*this*/ ж<Point> Ꮡv, ж<Point> Ꮡu) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var u = ref Ꮡu.DerefOrNull();

    v = u;
    return Ꮡv;
}

internal static slice<byte> Bytes⁔(/*this*/ ж<Point> Ꮡv) {
    ref var buf = ref heap(new array<byte>(32), out var Ꮡbuf);
    return Ꮡv.bytes(Ꮡbuf);
}

internal static slice<byte> bytes⁔(/*this*/ ж<Point> Ꮡv, /*[32]*/ ж<array<byte>> buf) {
    checkInitialized(Ꮡv);

    ref var zInv = ref heap(new field.Element(), out var ᏑzInv);
    ref var x = ref heap(new field.Element(), out var Ꮡx);
    ref var y = ref heap(new field.Element(), out var Ꮡy);
    ᏑzInv.Invert(Ꮡv.Ꮡz);
    Ꮡx.Multiply(Ꮡv.Ꮡx, ᏑzInv);
    Ꮡy.Multiply(Ꮡv.Ꮡy, ᏑzInv);

    var @out = copyFieldElement(buf, Ꮡy);
    var evalᴛ1 = x.IsNegative();
    @out[31] |= (byte)((byte)(evalᴛ1 << 7));
    return @out;
}

internal static ж<field.Element> feOne = @new<field.Element>().One();

internal static (ж<Point>, error) SetBytes⁔(/*this*/ ж<Point> Ꮡv, slice<byte> x) {
    var (y, err) = @new<field.Element>().SetBytes(x);
    if (err != nil) {
        return (default, errors.New("edwards25519: invalid point encoding length"));
    }

    var y2 = @new<field.Element>().Square(y);
    var u = @new<field.Element>().Subtract(y2, feOne);

    var vv = @new<field.Element>().Multiply(y2, d);
    vv = vv.Add(vv, feOne);

    var (xx, wasSquare) = @new<field.Element>().SqrtRatio(u, vv);
    if (wasSquare == 0) {
        return (default, errors.New("edwards25519: invalid point encoding"));
    }

    var xxNeg = @new<field.Element>().Negate(xx);
    xx = xx.Select(xxNeg, xx, (nint)(x[31] >> 7));

    Ꮡv.Ꮡx.Set(xx);
    Ꮡv.Ꮡy.Set(y);
    Ꮡv.Ꮡz.One();
    Ꮡv.Ꮡt.Multiply(xx, y);

    return (Ꮡv, default);
}

internal static slice<byte> copyFieldElement(/*[32]*/ ж<array<byte>> Ꮡbuf, ж<field.Element> Ꮡv) {
    ref var buf = ref Ꮡbuf.DerefOrNull();
    ref var v = ref Ꮡv.DerefOrNull();

    copy(buf[..], v.Bytes());
    return buf[..];
}

internal static ж<projP2> FromP1xP1⁔(/*this*/ ж<projP2> Ꮡv, ж<projP1xP1> p) {
    Ꮡv.ᏑX.Multiply(p.ᏑX, p.ᏑT);
    Ꮡv.ᏑY.Multiply(p.ᏑY, p.ᏑZ);
    Ꮡv.ᏑZ.Multiply(p.ᏑZ, p.ᏑT);
    return Ꮡv;
}

internal static ж<projP2> FromP3⁔(/*this*/ ж<projP2> Ꮡv, ж<Point> p) {
    Ꮡv.ᏑX.Set(p.Ꮡx);
    Ꮡv.ᏑY.Set(p.Ꮡy);
    Ꮡv.ᏑZ.Set(p.Ꮡz);
    return Ꮡv;
}

internal static ж<Point> fromP1xP1⁔(/*this*/ ж<Point> Ꮡv, ж<projP1xP1> p) {
    Ꮡv.Ꮡx.Multiply(p.ᏑX, p.ᏑT);
    Ꮡv.Ꮡy.Multiply(p.ᏑY, p.ᏑZ);
    Ꮡv.Ꮡz.Multiply(p.ᏑZ, p.ᏑT);
    Ꮡv.Ꮡt.Multiply(p.ᏑX, p.ᏑY);
    return Ꮡv;
}

internal static ж<Point> fromP2⁔(/*this*/ ж<Point> Ꮡv, ж<projP2> p) {
    Ꮡv.Ꮡx.Multiply(p.ᏑX, p.ᏑZ);
    Ꮡv.Ꮡy.Multiply(p.ᏑY, p.ᏑZ);
    Ꮡv.Ꮡz.Square(p.ᏑZ);
    Ꮡv.Ꮡt.Multiply(p.ᏑX, p.ᏑY);
    return Ꮡv;
}

internal static ж<field.Element> d = @new<field.Element>().SetBytes([
    0xa3, 0x78, 0x59, 0x13, 0xca, 0x4d, 0xeb, 0x75,
    0xab, 0xd8, 0x41, 0x41, 0x4d, 0x0a, 0x70, 0x00,
    0x98, 0xe8, 0x79, 0x77, 0x79, 0x40, 0xc7, 0x8c,
    0x73, 0xfe, 0x6f, 0x2b, 0xee, 0x6c, 0x03, 0x52]).Item1;
internal static ж<field.Element> d2;
internal static void initᴛd2() { d2 = @new<field.Element>().Add(d, d); }

internal static ж<projCached> FromP3⁔(/*this*/ ж<projCached> Ꮡv, ж<Point> p) {
    Ꮡv.ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    Ꮡv.ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);
    Ꮡv.ᏑZ.Set(p.Ꮡz);
    Ꮡv.ᏑT2d.Multiply(p.Ꮡt, d2);
    return Ꮡv;
}

internal static ж<affineCached> FromP3⁔(/*this*/ ж<affineCached> Ꮡv, ж<Point> p) {
    Ꮡv.ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    Ꮡv.ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);
    Ꮡv.ᏑT2d.Multiply(p.Ꮡt, d2);

    ref var invZ = ref heap(new field.Element(), out var ᏑinvZ);
    ᏑinvZ.Invert(p.Ꮡz);
    Ꮡv.ᏑYplusX.Multiply(Ꮡv.ᏑYplusX, ᏑinvZ);
    Ꮡv.ᏑYminusX.Multiply(Ꮡv.ᏑYminusX, ᏑinvZ);
    Ꮡv.ᏑT2d.Multiply(Ꮡv.ᏑT2d, ᏑinvZ);
    return Ꮡv;
}

internal static ж<Point> Add⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p, ж<Point> q) {
    checkInitialized(p, q);
    var qCached = @new<projCached>().FromP3(q);
    var result = @new<projP1xP1>().Add(p, qCached);
    return Ꮡv.fromP1xP1(result);
}

internal static ж<Point> Subtract⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p, ж<Point> q) {
    checkInitialized(p, q);
    var qCached = @new<projCached>().FromP3(q);
    var result = @new<projP1xP1>().Sub(p, qCached);
    return Ꮡv.fromP1xP1(result);
}

internal static ж<projP1xP1> Add⁔(/*this*/ ж<projP1xP1> Ꮡv, ж<Point> p, ж<projCached> q) {
    ref var YplusX = ref heap(new field.Element(), out var ᏑYplusX);
    ref var YminusX = ref heap(new field.Element(), out var ᏑYminusX);
    ref var PP = ref heap(new field.Element(), out var ᏑPP);
    ref var MM = ref heap(new field.Element(), out var ᏑMM);
    ref var TT2d = ref heap(new field.Element(), out var ᏑTT2d);
    ref var ZZ2 = ref heap(new field.Element(), out var ᏑZZ2);

    ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);

    ᏑPP.Multiply(ᏑYplusX, q.ᏑYplusX);
    ᏑMM.Multiply(ᏑYminusX, q.ᏑYminusX);
    ᏑTT2d.Multiply(p.Ꮡt, q.ᏑT2d);
    ᏑZZ2.Multiply(p.Ꮡz, q.ᏑZ);

    ᏑZZ2.Add(ᏑZZ2, ᏑZZ2);

    Ꮡv.ᏑX.Subtract(ᏑPP, ᏑMM);
    Ꮡv.ᏑY.Add(ᏑPP, ᏑMM);
    Ꮡv.ᏑZ.Add(ᏑZZ2, ᏑTT2d);
    Ꮡv.ᏑT.Subtract(ᏑZZ2, ᏑTT2d);
    return Ꮡv;
}

internal static ж<projP1xP1> Sub⁔(/*this*/ ж<projP1xP1> Ꮡv, ж<Point> p, ж<projCached> q) {
    ref var YplusX = ref heap(new field.Element(), out var ᏑYplusX);
    ref var YminusX = ref heap(new field.Element(), out var ᏑYminusX);
    ref var PP = ref heap(new field.Element(), out var ᏑPP);
    ref var MM = ref heap(new field.Element(), out var ᏑMM);
    ref var TT2d = ref heap(new field.Element(), out var ᏑTT2d);
    ref var ZZ2 = ref heap(new field.Element(), out var ᏑZZ2);

    ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);

    ᏑPP.Multiply(ᏑYplusX, q.ᏑYminusX);
    ᏑMM.Multiply(ᏑYminusX, q.ᏑYplusX);
    ᏑTT2d.Multiply(p.Ꮡt, q.ᏑT2d);
    ᏑZZ2.Multiply(p.Ꮡz, q.ᏑZ);

    ᏑZZ2.Add(ᏑZZ2, ᏑZZ2);

    Ꮡv.ᏑX.Subtract(ᏑPP, ᏑMM);
    Ꮡv.ᏑY.Add(ᏑPP, ᏑMM);
    Ꮡv.ᏑZ.Subtract(ᏑZZ2, ᏑTT2d);
    Ꮡv.ᏑT.Add(ᏑZZ2, ᏑTT2d);
    return Ꮡv;
}

internal static ж<projP1xP1> AddAffine⁔(/*this*/ ж<projP1xP1> Ꮡv, ж<Point> p, ж<affineCached> q) {
    ref var YplusX = ref heap(new field.Element(), out var ᏑYplusX);
    ref var YminusX = ref heap(new field.Element(), out var ᏑYminusX);
    ref var PP = ref heap(new field.Element(), out var ᏑPP);
    ref var MM = ref heap(new field.Element(), out var ᏑMM);
    ref var TT2d = ref heap(new field.Element(), out var ᏑTT2d);
    ref var Z2 = ref heap(new field.Element(), out var ᏑZ2);

    ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);

    ᏑPP.Multiply(ᏑYplusX, q.ᏑYplusX);
    ᏑMM.Multiply(ᏑYminusX, q.ᏑYminusX);
    ᏑTT2d.Multiply(p.Ꮡt, q.ᏑT2d);

    ᏑZ2.Add(p.Ꮡz, p.Ꮡz);

    Ꮡv.ᏑX.Subtract(ᏑPP, ᏑMM);
    Ꮡv.ᏑY.Add(ᏑPP, ᏑMM);
    Ꮡv.ᏑZ.Add(ᏑZ2, ᏑTT2d);
    Ꮡv.ᏑT.Subtract(ᏑZ2, ᏑTT2d);
    return Ꮡv;
}

internal static ж<projP1xP1> SubAffine⁔(/*this*/ ж<projP1xP1> Ꮡv, ж<Point> p, ж<affineCached> q) {
    ref var YplusX = ref heap(new field.Element(), out var ᏑYplusX);
    ref var YminusX = ref heap(new field.Element(), out var ᏑYminusX);
    ref var PP = ref heap(new field.Element(), out var ᏑPP);
    ref var MM = ref heap(new field.Element(), out var ᏑMM);
    ref var TT2d = ref heap(new field.Element(), out var ᏑTT2d);
    ref var Z2 = ref heap(new field.Element(), out var ᏑZ2);

    ᏑYplusX.Add(p.Ꮡy, p.Ꮡx);
    ᏑYminusX.Subtract(p.Ꮡy, p.Ꮡx);

    ᏑPP.Multiply(ᏑYplusX, q.ᏑYminusX);
    ᏑMM.Multiply(ᏑYminusX, q.ᏑYplusX);
    ᏑTT2d.Multiply(p.Ꮡt, q.ᏑT2d);

    ᏑZ2.Add(p.Ꮡz, p.Ꮡz);

    Ꮡv.ᏑX.Subtract(ᏑPP, ᏑMM);
    Ꮡv.ᏑY.Add(ᏑPP, ᏑMM);
    Ꮡv.ᏑZ.Subtract(ᏑZ2, ᏑTT2d);
    Ꮡv.ᏑT.Add(ᏑZ2, ᏑTT2d);
    return Ꮡv;
}

internal static ж<projP1xP1> Double⁔(/*this*/ ж<projP1xP1> Ꮡv, ж<projP2> p) {
    ref var XX = ref heap(new field.Element(), out var ᏑXX);
    ref var YY = ref heap(new field.Element(), out var ᏑYY);
    ref var ZZ2 = ref heap(new field.Element(), out var ᏑZZ2);
    ref var XplusYsq = ref heap(new field.Element(), out var ᏑXplusYsq);

    ᏑXX.Square(p.ᏑX);
    ᏑYY.Square(p.ᏑY);
    ᏑZZ2.Square(p.ᏑZ);
    ᏑZZ2.Add(ᏑZZ2, ᏑZZ2);
    ᏑXplusYsq.Add(p.ᏑX, p.ᏑY);
    ᏑXplusYsq.Square(ᏑXplusYsq);

    Ꮡv.ᏑY.Add(ᏑYY, ᏑXX);
    Ꮡv.ᏑZ.Subtract(ᏑYY, ᏑXX);

    Ꮡv.ᏑX.Subtract(ᏑXplusYsq, Ꮡv.ᏑY);
    Ꮡv.ᏑT.Subtract(ᏑZZ2, Ꮡv.ᏑZ);
    return Ꮡv;
}

internal static ж<Point> Negate⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p) {
    checkInitialized(p);
    Ꮡv.Ꮡx.Negate(p.Ꮡx);
    Ꮡv.Ꮡy.Set(p.Ꮡy);
    Ꮡv.Ꮡz.Set(p.Ꮡz);
    Ꮡv.Ꮡt.Negate(p.Ꮡt);
    return Ꮡv;
}

internal static nint Equal⁔(/*this*/ ж<Point> Ꮡv, ж<Point> u) {
    checkInitialized(Ꮡv, u);

    ref var t1 = ref heap(new field.Element(), out var Ꮡt1);
    ref var t2 = ref heap(new field.Element(), out var Ꮡt2);
    ref var t3 = ref heap(new field.Element(), out var Ꮡt3);
    ref var t4 = ref heap(new field.Element(), out var Ꮡt4);
    Ꮡt1.Multiply(Ꮡv.Ꮡx, u.Ꮡz);
    Ꮡt2.Multiply(u.Ꮡx, Ꮡv.Ꮡz);
    Ꮡt3.Multiply(Ꮡv.Ꮡy, u.Ꮡz);
    Ꮡt4.Multiply(u.Ꮡy, Ꮡv.Ꮡz);

    return t1.Equal(Ꮡt2) & t3.Equal(Ꮡt4);
}

internal static ж<projCached> Select⁔(/*this*/ ж<projCached> Ꮡv, ж<projCached> a, ж<projCached> b, nint cond) {
    Ꮡv.ᏑYplusX.Select(a.ᏑYplusX, b.ᏑYplusX, cond);
    Ꮡv.ᏑYminusX.Select(a.ᏑYminusX, b.ᏑYminusX, cond);
    Ꮡv.ᏑZ.Select(a.ᏑZ, b.ᏑZ, cond);
    Ꮡv.ᏑT2d.Select(a.ᏑT2d, b.ᏑT2d, cond);
    return Ꮡv;
}

internal static ж<affineCached> Select⁔(/*this*/ ж<affineCached> Ꮡv, ж<affineCached> a, ж<affineCached> b, nint cond) {
    Ꮡv.ᏑYplusX.Select(a.ᏑYplusX, b.ᏑYplusX, cond);
    Ꮡv.ᏑYminusX.Select(a.ᏑYminusX, b.ᏑYminusX, cond);
    Ꮡv.ᏑT2d.Select(a.ᏑT2d, b.ᏑT2d, cond);
    return Ꮡv;
}

internal static ж<projCached> CondNeg⁔(/*this*/ ж<projCached> Ꮡv, nint cond) {
    ref var v = ref Ꮡv.DerefOrNull();

    v.YplusX.Swap(Ꮡv.ᏑYminusX, cond);
    Ꮡv.ᏑT2d.Select(@new<field.Element>().Negate(Ꮡv.ᏑT2d), Ꮡv.ᏑT2d, cond);
    return Ꮡv;
}

internal static ж<affineCached> CondNeg⁔(/*this*/ ж<affineCached> Ꮡv, nint cond) {
    ref var v = ref Ꮡv.DerefOrNull();

    v.YplusX.Swap(Ꮡv.ᏑYminusX, cond);
    Ꮡv.ᏑT2d.Select(@new<field.Element>().Negate(Ꮡv.ᏑT2d), Ꮡv.ᏑT2d, cond);
    return Ꮡv;
}

} // end edwards25519_package
