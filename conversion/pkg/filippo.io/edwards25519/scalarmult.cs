// Copyright (c) 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io;

using sync = sync_package;

partial class edwards25519_package {

internal static /*[32]*/ ж<array<affineLookupTable>> basepointTable() {
    ᏑbasepointTablePrecomp.of(basepointTablePrecompᴛ1.ᏑinitOnce).Do([GoFunc("basepointTable.func1")] () => {
        var p = NewGeneratorPoint();
        for (nint i = 0; i < 32; i++) {
            basepointTablePrecomp.table[i].FromP3(p);
            for (nint j = 0; j < 8; j++) {
                p.Add(p, p);
            }
        }
    });
    return ᏑbasepointTablePrecomp.of(basepointTablePrecompᴛ1.Ꮡtable);
}


partial struct basepointTablePrecompᴛ1 /*dyn*/ {
    internal array<affineLookupTable> table = new(32, () => new());
    internal sync.Once initOnce;
}
internal static readonly ж<basepointTablePrecompᴛ1> ᏑbasepointTablePrecomp = new StaticBox<basepointTablePrecompᴛ1>(new basepointTablePrecompᴛ1());
internal static ref basepointTablePrecompᴛ1 basepointTablePrecomp => ref ((StaticBox<basepointTablePrecompᴛ1>)ᏑbasepointTablePrecomp).ValueSlot;

internal static ж<Point> ScalarBaseMult⁔(/*this*/ ж<Point> Ꮡv, ж<Scalar> x) {
    var basepointTableΔ1 = basepointTable();

    var digits = x.signedRadix16();

    var multiple = Ꮡ(new affineCached());
    var tmp1 = Ꮡ(new projP1xP1());
    var tmp2 = Ꮡ(new projP2());

    Ꮡv.Set(NewIdentityPoint());
    for (nint i = 1; i < 64; i += 2) {
        basepointTableΔ1.at<affineLookupTable>(i / 2).SelectInto(multiple, digits[i]);
        tmp1.AddAffine(Ꮡv, multiple);
        Ꮡv.fromP1xP1(tmp1);
    }

    tmp2.FromP3(Ꮡv);
    tmp1.Double(tmp2);
    tmp2.FromP1xP1(tmp1);
    tmp1.Double(tmp2);
    tmp2.FromP1xP1(tmp1);
    tmp1.Double(tmp2);
    tmp2.FromP1xP1(tmp1);
    tmp1.Double(tmp2);
    Ꮡv.fromP1xP1(tmp1);

    for (nint i = 0; i < 64; i += 2) {
        basepointTableΔ1.at<affineLookupTable>(i / 2).SelectInto(multiple, digits[i]);
        tmp1.AddAffine(Ꮡv, multiple);
        Ꮡv.fromP1xP1(tmp1);
    }

    return Ꮡv;
}

internal static ж<Point> ScalarMult⁔(/*this*/ ж<Point> Ꮡv, ж<Scalar> x, ж<Point> q) {
    checkInitialized(q);

    projLookupTable table = new();
    table.FromP3(q);

    var digits = x.signedRadix16();

    var multiple = Ꮡ(new projCached());
    var tmp1 = Ꮡ(new projP1xP1());
    var tmp2 = Ꮡ(new projP2());
    table.SelectInto(multiple, digits[63]);

    Ꮡv.Set(NewIdentityPoint());
    tmp1.Add(Ꮡv, multiple);
    for (nint i = 62; i >= 0; i--) {
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        tmp2.FromP1xP1(tmp1);
        tmp1.Double(tmp2);
        Ꮡv.fromP1xP1(tmp1);
        table.SelectInto(multiple, digits[i]);
        tmp1.Add(Ꮡv, multiple);
    }
    Ꮡv.fromP1xP1(tmp1);
    return Ꮡv;
}

internal static ж<nafLookupTable8> basepointNafTable() {
    ᏑbasepointNafTablePrecomp.of(basepointNafTablePrecompᴛ1.ᏑinitOnce).Do([GoFunc("basepointNafTable.func1")] () => {
        ᏑbasepointNafTablePrecomp.of(basepointNafTablePrecompᴛ1.Ꮡtable).FromP3(NewGeneratorPoint());
    });
    return ᏑbasepointNafTablePrecomp.of(basepointNafTablePrecompᴛ1.Ꮡtable);
}


partial struct basepointNafTablePrecompᴛ1 /*dyn*/ {
    internal nafLookupTable8 table;
    internal sync.Once initOnce;
}
internal static readonly ж<basepointNafTablePrecompᴛ1> ᏑbasepointNafTablePrecomp = new StaticBox<basepointNafTablePrecompᴛ1>(new basepointNafTablePrecompᴛ1());
internal static ref basepointNafTablePrecompᴛ1 basepointNafTablePrecomp => ref ((StaticBox<basepointNafTablePrecompᴛ1>)ᏑbasepointNafTablePrecomp).ValueSlot;

internal static ж<Point> VarTimeDoubleScalarBaseMult⁔(/*this*/ ж<Point> Ꮡv, ж<Scalar> a, ж<Point> A, ж<Scalar> b) {
    checkInitialized(A);

    var basepointNafTableΔ1 = basepointNafTable();
    nafLookupTable5 aTable = new();
    aTable.FromP3(A);
    var aNaf = a.nonAdjacentForm(5);
    var bNaf = b.nonAdjacentForm(8);

    nint i = 255;
    for (nint j = i; j >= 0; j--) {
        if (aNaf[j] != 0 || bNaf[j] != 0) {
            break;
        }
    }

    var multA = Ꮡ(new projCached());
    var multB = Ꮡ(new affineCached());
    var tmp1 = Ꮡ(new projP1xP1());
    var tmp2 = Ꮡ(new projP2());
    tmp2.Zero();

    for (; i >= 0; i--) {
        tmp1.Double(tmp2);

        if (aNaf[i] > 0) {
            Ꮡv.fromP1xP1(tmp1);
            aTable.SelectInto(multA, aNaf[i]);
            tmp1.Add(Ꮡv, multA);
        } else if (aNaf[i] < 0) {
            Ꮡv.fromP1xP1(tmp1);
            aTable.SelectInto(multA, (int8)(-aNaf[i]));
            tmp1.Sub(Ꮡv, multA);
        }

        if (bNaf[i] > 0) {
            Ꮡv.fromP1xP1(tmp1);
            basepointNafTableΔ1.SelectInto(multB, bNaf[i]);
            tmp1.AddAffine(Ꮡv, multB);
        } else if (bNaf[i] < 0) {
            Ꮡv.fromP1xP1(tmp1);
            basepointNafTableΔ1.SelectInto(multB, (int8)(-bNaf[i]));
            tmp1.SubAffine(Ꮡv, multB);
        }

        tmp2.FromP1xP1(tmp1);
    }

    Ꮡv.fromP2(tmp2);
    return Ꮡv;
}

} // end edwards25519_package
