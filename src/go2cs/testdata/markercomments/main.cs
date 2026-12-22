// main.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Go comments shaped like the member facts go2cs-gen reads (docs/PLAN-marker-comment-parity.md, 6),
// beside the real facts. Converted with -comments, each Go comment is carried re-spelled, so the records
// go2cs-gen writes for this file are those of the same source without them: the real embeds of marked
// and tagged, the struct tags of tagged, each in the spelling a comment can hold, and the array dims of
// the declarations below, a generic func's included (a lambda's and a local function's stay attributes).
namespace go.example.com;

using fmt = fmt_package;

partial class main_package {

partial struct Inner {
    internal nint n;
}

partial interface Reader {
    nint Read();
}

partial struct inline {
/* embed*/
    internal nint x;
}

partial struct marked {
/* embed*/
    internal nint a;
    /* embed*/
    internal nint b;
    internal nint c; /* embed*/
    internal nint d;
/* embed*/
    /*embed*/ public Reader Reader;
    /*embed*/ internal nint @int;
}

partial struct tagged {
    public @string Plain; /*`json:"plain"`*/
    public nint Grouped, Pair; /*`json:"g"`*/
    public nint Mixed; /*`json:"m"`*/
    internal nint mixed; /*`json:"m"`*/
    public @string Quoted; /*"a:\"`b`\""*/
    public @string Closer; /*"x:\"*\x2f\""*/
    public @string Tabbed; /*"t:\"\t\""*/
    public @string Separator; /*"u:\"\u2028\""*/
    public @string Wide; /*`json:"ü"`*/
    public @string Spaced; /*`json:"s"`*/ /* `json:"other"`*/
    public nint Bare;   /* `json:"bare"`*/
    public nint Quote;   /* "json:\"q\""*/
    public nint Empty;
    /*embed*/ public Inner Inner; /*`json:"inner"`*/
    /*embed*/ public fmt_package.Stringer Stringer; /*`json:"str"`*/
}

/*[2][3]*/ partial struct nn /*[2]array<nint>*/;

/*[4]*/ partial struct P /*ж<array<byte>>*/;

/*key[2]*/ partial struct MK /*map[array<nint>, nint]*/;

/*key[2]*/ /*[3]*/ partial struct MKS /*map[array<nint>, array<nint>]*/;

/* key[11]*/
partial struct keyed /*map[nint, nint]*/;

partial struct holder {
    internal /*[3]*/ ж<array<nint>> p;
    internal /*[3]*/ map</*[2]*/ array<@string>, array<nint>> m;
    internal ж<map</*[3]*/ array<byte>, nint>> pm;
    internal /*[5]*/ slice<ж<array<byte>>> s;
    internal nint n; /* [9]*/
/* [7]*/
    internal /*[6]*/ ж<array<nint>> q;
}

internal static nint hash(/*[32]*/ array<byte> b) {
    b = b.Clone();

    return len(b);
}

internal static void fill(nint n, ref array<int32> p, /*[4][8]*/ array<array<byte>> grid) { grid = grid.Clone(); }

internal static T first<T>(/*[2]*/ array<T> a) {
    a = a.Clone();

    return a[0].ΔCopy();
}

internal static nint noted(/*[4]*/ array<byte> a, nint b) {
    a = a.Clone();

    /* [9]*/
    /* [10]*/
    return len(a) + b;
}

// put, a package-level name, keeps holder's method put in its method holder in package main.
internal static UntypedInt put => 3;

internal static void put⁔(/*this*/ ref holder h, /*[3]*/ array<nint> v) { v = v.Clone(); }

internal static void main() {
    var lambda = [GoFunc("main.func1")] ([GoArrayDims(32)] array<byte> x) => {
        x = x.Clone();
        return len(x);
    };
    [GoFunc("main.func2")] nint local([GoArrayDims(3)] array<nint> x) {
        x = x.Clone();
        return len(x);
    }
    any sink = (lambda).OrTypedNilFunc();
    holder h = default;
    h.put(new nint[]{}.array(3));
    var evalᴛ1 = new inline();
    var evalᴛ2 = new marked();
    var evalᴛ3 = new tagged();
    var evalᴛ4 = new nn(new array<array<nint>>(2, () => new(3)));
    var evalᴛ5 = hash(new byte[]{}.array(32));
    var evalᴛ6 = first(new nint[]{}.array(2));
    var evalᴛ7 = noted(new byte[]{}.array(4), 1);
    var evalᴛ8 = local(new nint[]{}.array(3));
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, (P)nil, h, evalᴛ5, evalᴛ6, evalᴛ7, evalᴛ8, sink != nil);
    fill(0, ref ((ж<array<int32>>)default).DerefOrNull(), new array<byte>[]{}.array(4, () => new(8)));
}

} // end main_package
