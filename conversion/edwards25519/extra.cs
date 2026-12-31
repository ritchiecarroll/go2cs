// Copyright (c) 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io;

using errors = errors_package;
using slices = slices_package;
using field = go.filippo.io.edwards25519.field_package;
using go.filippo.io.edwards25519;

partial class edwards25519_package {

internal static (ж<field.Element> X, ж<field.Element> Y, ж<field.Element> Z, ж<field.Element> T) ExtendedCoordinates⁔(/*this*/ ж<Point> Ꮡv) {
    ж<field.Element> X = default;
    ж<field.Element> Y = default;
    ж<field.Element> Z = default;
    ж<field.Element> T = default;

    ref var e = ref heap(new array<field.Element>(4), out var Ꮡe);
    (X, Y, Z, T) = Ꮡv.extendedCoordinates(Ꮡe);
    return (X, Y, Z, T);
}

internal static (ж<field.Element> X, ж<field.Element> Y, ж<field.Element> Z, ж<field.Element> T) extendedCoordinates⁔(/*this*/ ж<Point> Ꮡv, /*[4]*/ ж<array<field.Element>> e) {
    ж<field.Element> X = default;
    ж<field.Element> Y = default;
    ж<field.Element> Z = default;
    ж<field.Element> T = default;

    checkInitialized(Ꮡv);
    X = e.at<field.Element>(0).Set(Ꮡv.Ꮡx);
    Y = e.at<field.Element>(1).Set(Ꮡv.Ꮡy);
    Z = e.at<field.Element>(2).Set(Ꮡv.Ꮡz);
    T = e.at<field.Element>(3).Set(Ꮡv.Ꮡt);
    return (X, Y, Z, T);
}

internal static (ж<Point>, error) SetExtendedCoordinates⁔(/*this*/ ж<Point> Ꮡv, ж<field.Element> X, ж<field.Element> Y, ж<field.Element> Z, ж<field.Element> T) {
    if (!isOnCurve(X, Y, Z, T)) {
        return (default, errors.New("edwards25519: invalid point coordinates"));
    }
    Ꮡv.Ꮡx.Set(X);
    Ꮡv.Ꮡy.Set(Y);
    Ꮡv.Ꮡz.Set(Z);
    Ꮡv.Ꮡt.Set(T);
    return (Ꮡv, default);
}

internal static bool isOnCurve(ж<field.Element> X, ж<field.Element> Y, ж<field.Element> Z, ж<field.Element> T) {
    ref var lhs = ref heap(new field.Element(), out var Ꮡlhs);
    ref var rhs = ref heap(new field.Element(), out var Ꮡrhs);
    var XX = @new<field.Element>().Square(X);
    var YY = @new<field.Element>().Square(Y);
    var ZZ = @new<field.Element>().Square(Z);
    var TT = @new<field.Element>().Square(T);
    Ꮡlhs.Subtract(YY, XX);
    Ꮡrhs.Multiply(d, TT).Add(Ꮡrhs, ZZ);
    if (lhs.Equal(Ꮡrhs) != 1) {
        return false;
    }
    Ꮡlhs.Multiply(X, Y);
    Ꮡrhs.Multiply(T, Z);
    return lhs.Equal(Ꮡrhs) == 1;
}

internal static slice<byte> BytesMontgomery⁔(/*this*/ ж<Point> Ꮡv) {
    ref var buf = ref heap(new array<byte>(32), out var Ꮡbuf);
    return Ꮡv.bytesMontgomery(Ꮡbuf);
}

internal static slice<byte> bytesMontgomery⁔(/*this*/ ж<Point> Ꮡv, /*[32]*/ ж<array<byte>> buf) {
    checkInitialized(Ꮡv);

    ref var n = ref heap(new field.Element(), out var Ꮡn);
    ref var r = ref heap(new field.Element(), out var Ꮡr);
    ref var u = ref heap(new field.Element(), out var Ꮡu);

    Ꮡn.Add(Ꮡv.Ꮡz, Ꮡv.Ꮡy);
    Ꮡr.Invert(Ꮡr.Subtract(Ꮡv.Ꮡz, Ꮡv.Ꮡy));
    Ꮡu.Multiply(Ꮡn, Ꮡr);

    return copyFieldElement(buf, Ꮡu);
}

internal static ж<Point> MultByCofactor⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p) {
    checkInitialized(p);
    ref var result = ref heap<projP1xP1>(new projP1xP1(), out var Ꮡresult);
    var pp = (Ꮡ(new projP2())).FromP3(p);
    Ꮡresult.Double(pp);
    pp.FromP1xP1(Ꮡresult);
    Ꮡresult.Double(pp);
    pp.FromP1xP1(Ꮡresult);
    Ꮡresult.Double(pp);
    return Ꮡv.fromP1xP1(Ꮡresult);
}

internal static void pow2k⁔(/*this*/ ж<Scalar> Ꮡs, nint k) {
    for (nint i = 0; i < k; i++) {
        Ꮡs.Multiply(Ꮡs, Ꮡs);
    }
}

internal static ж<Scalar> Invert⁔(/*this*/ ж<Scalar> Ꮡs, ж<Scalar> Ꮡt) {
    ref var s = ref Ꮡs.DerefOrNull();
    ref var t = ref Ꮡt.DerefOrNull();

    ref var table = ref heap(new array<Scalar>(8, () => new()), out var Ꮡtable);
    ref var tt = ref heap(new Scalar(), out var Ꮡtt);
    Ꮡtt.Multiply(Ꮡt, Ꮡt);
    table[0].AssignFrom(t);
    for (nint i = 0; i < 7; i++) {
        Ꮡtable.at<Scalar>(i + 1).Multiply(Ꮡtable.at<Scalar>(i), Ꮡtt);
    }

    s.AssignFrom(table[1 / 2]);
    Ꮡs.pow2k(127 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(1 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(9 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(11 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(13 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(15 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(7 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(15 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(5 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(1 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(15 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(15 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(7 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(3 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(11 / 2));
    Ꮡs.pow2k(5 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(11 / 2));
    Ꮡs.pow2k(9 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(9 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(3 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(3 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(3 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(9 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(7 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(3 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(13 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(7 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(9 / 2));
    Ꮡs.pow2k(3 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(15 / 2));
    Ꮡs.pow2k(4 + 1);
    Ꮡs.Multiply(Ꮡs, Ꮡtable.at<Scalar>(11 / 2));

    return Ꮡs;
}

internal static ж<Point> MultiScalarMult⁔(/*this*/ ж<Point> Ꮡv, slice<ж<Scalar>> scalars, slice<ж<Point>> points) {
    if (len(scalars) != len(points)) {
        throw panic("edwards25519: called MultiScalarMult with different size inputs");
    }
    checkInitialized(points.ꓸꓸꓸ);

    var tables = new slice<projLookupTable>(0, () => new(), 2);
    tables = slices.Grow<slice<projLookupTable>, projLookupTable>(tables, len(points)).slice(0, len(points));
    foreach (var i in range(len(tables))) {
        tables[i].FromP3(points[i]);
    }
    var digits = GoReflect.WithElemDims(new slice<array<int8>>(0, () => new(64), 2), 64);
    digits = GoReflect.WithElemDims(slices.Grow<slice<array<int8>>, array<int8>>(digits, len(scalars)).slice(0, len(scalars)), 64);
    foreach (var i in range(len(digits))) {
        digits[i].Assign(scalars[i].signedRadix16());
    }

    var multiple = Ꮡ(new projCached());
    var tmp1 = Ꮡ(new projP1xP1());
    var tmp2 = Ꮡ(new projP2());
    Ꮡv.Set(NewIdentityPoint());
    foreach (var j in range(len(tables))) {
        tables[j].SelectInto(multiple, digits[j][63]);
        tmp1.Add(Ꮡv, multiple);
        Ꮡv.fromP1xP1(tmp1);
    }
    tmp2.FromP3(Ꮡv);
    for (nint i = 62; i >= 0; i--) {
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        Ꮡv.fromP1xP1(tmp1);
        foreach (var j in range(len(tables))) {
            tables[j].SelectInto(multiple, digits[j][i]);
            tmp1.Add(Ꮡv, multiple);
            Ꮡv.fromP1xP1(tmp1);
        }
        tmp2.FromP3(Ꮡv);
    }
    return Ꮡv;
}

internal static ж<Point> VarTimeMultiScalarMult⁔(/*this*/ ж<Point> Ꮡv, slice<ж<Scalar>> scalars, slice<ж<Point>> points) {
    if (len(scalars) != len(points)) {
        throw panic("edwards25519: called VarTimeMultiScalarMult with different size inputs");
    }
    checkInitialized(points.ꓸꓸꓸ);

    var tables = new slice<nafLookupTable5>(len(points), () => new());
    foreach (var i in range(len(tables))) {
        tables[i].FromP3(points[i]);
    }
    var nafs = GoReflect.WithElemDims(new slice<array<int8>>(len(scalars), () => new(256)), 256);
    foreach (var i in range(len(nafs))) {
        nafs[i].Assign(scalars[i].nonAdjacentForm(5));
    }

    var multiple = Ꮡ(new projCached());
    var tmp1 = Ꮡ(new projP1xP1());
    var tmp2 = Ꮡ(new projP2());
    tmp2.Zero();

    for (nint i = 255; i >= 0; i--) {
        tmp1.Double(tmp2);

        foreach (var j in range(len(nafs))) {
            if (nafs[j][i] > 0) {
                Ꮡv.fromP1xP1(tmp1);
                tables[j].SelectInto(multiple, nafs[j][i]);
                tmp1.Add(Ꮡv, multiple);
            } else if (nafs[j][i] < 0) {
                Ꮡv.fromP1xP1(tmp1);
                tables[j].SelectInto(multiple, (int8)(-nafs[j][i]));
                tmp1.Sub(Ꮡv, multiple);
            }
        }

        tmp2.FromP1xP1(tmp1);
    }

    Ꮡv.fromP2(tmp2);
    return Ꮡv;
}

internal static ж<Point> Select⁔(/*this*/ ж<Point> Ꮡv, ж<Point> a, ж<Point> b, nint cond) {
    checkInitialized(a, b);
    Ꮡv.Ꮡx.Select(a.Ꮡx, b.Ꮡx, cond);
    Ꮡv.Ꮡy.Select(a.Ꮡy, b.Ꮡy, cond);
    Ꮡv.Ꮡz.Select(a.Ꮡz, b.Ꮡz, cond);
    Ꮡv.Ꮡt.Select(a.Ꮡt, b.Ꮡt, cond);
    return Ꮡv;
}

internal static ж<Point> Double⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p) {
    checkInitialized(p);

    var pp = @new<projP2>().FromP3(p);
    var p1 = @new<projP1xP1>().Double(pp);
    return Ꮡv.fromP1xP1(p1);
}

internal static ж<Point> addCached⁔(/*this*/ ж<Point> Ꮡv, ж<Point> p, ж<projCached> qCached) {
    var result = @new<projP1xP1>().Add(p, qCached);
    return Ꮡv.fromP1xP1(result);
}

internal static ж<Point> ScalarMultSlow⁔(/*this*/ ж<Point> Ꮡv, ж<Scalar> x, ж<Point> q) {
    checkInitialized(q);

    var s = x.Bytes();
    var qCached = @new<projCached>().FromP3(q);
    Ꮡv.Set(NewIdentityPoint());
    var t = @new<Point>();

    for (nint i = 255; i >= 0; i--) {
        Ꮡv.Double(Ꮡv);
        t.addCached(Ꮡv, qCached);
        var cond = (byte)((s[i / 8].Rsh((int64)(i % 8))) & 1);
        Ꮡv.Select(t, Ꮡv, (nint)cond);
    }

    return Ꮡv;
}

} // end edwards25519_package
