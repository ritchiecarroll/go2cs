// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io.edwards25519;

using subtle = crypto.subtle_package;
using binary = encoding.binary_package;
using errors = errors_package;
using bits = math.bits_package;
using crypto;
using encoding;
using math;

partial class field_package {

partial struct Element {
    internal uint64 l0;
    internal uint64 l1;
    internal uint64 l2;
    internal uint64 l3;
    internal uint64 l4;
}

internal const uint64 maskLow51Bits = /* (1 << 51) - 1 */ 2251799813685247;

internal static ж<Element> feZero = Ꮡ(new Element(0, 0, 0, 0, 0));

internal static ж<Element> Zero⁔(/*this*/ ж<Element> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    v = feZero.Value;
    return Ꮡv;
}

internal static ж<Element> feOne = Ꮡ(new Element(1, 0, 0, 0, 0));

internal static ж<Element> One⁔(/*this*/ ж<Element> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    v = feOne.Value;
    return Ꮡv;
}

internal static ж<Element> reduce⁔(/*this*/ ж<Element> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    Ꮡv.carryPropagate();

    var c = (v.l0 + 19) >> 51;
    c = (v.l1 + c) >> 51;
    c = (v.l2 + c) >> 51;
    c = (v.l3 + c) >> 51;
    c = (v.l4 + c) >> 51;

    v.l0 += 19 * c;

    v.l1 += (v.l0 >> 51);
    v.l0 = v.l0 & maskLow51Bits;
    v.l2 += (v.l1 >> 51);
    v.l1 = v.l1 & maskLow51Bits;
    v.l3 += (v.l2 >> 51);
    v.l2 = v.l2 & maskLow51Bits;
    v.l4 += (v.l3 >> 51);
    v.l3 = v.l3 & maskLow51Bits;
    v.l4 = v.l4 & maskLow51Bits;

    return Ꮡv;
}

internal static ж<Element> Add⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡa, ж<Element> Ꮡb) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    v.l0 = a.l0 + b.l0;
    v.l1 = a.l1 + b.l1;
    v.l2 = a.l2 + b.l2;
    v.l3 = a.l3 + b.l3;
    v.l4 = a.l4 + b.l4;
    return Ꮡv.carryPropagate();
}

internal static ж<Element> Subtract⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡa, ж<Element> Ꮡb) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    v.l0 = (a.l0 + 0xFFFFFFFFFFFDAUL) - b.l0;
    v.l1 = (a.l1 + 0xFFFFFFFFFFFFEUL) - b.l1;
    v.l2 = (a.l2 + 0xFFFFFFFFFFFFEUL) - b.l2;
    v.l3 = (a.l3 + 0xFFFFFFFFFFFFEUL) - b.l3;
    v.l4 = (a.l4 + 0xFFFFFFFFFFFFEUL) - b.l4;
    return Ꮡv.carryPropagate();
}

internal static ж<Element> Negate⁔(/*this*/ ж<Element> Ꮡv, ж<Element> a) {
    return Ꮡv.Subtract(feZero, a);
}

internal static ж<Element> Invert⁔(/*this*/ ж<Element> Ꮡv, ж<Element> z) {
    ref var z2 = ref heap(new Element(), out var Ꮡz2);
    ref var z9 = ref heap(new Element(), out var Ꮡz9);
    ref var z11 = ref heap(new Element(), out var Ꮡz11);
    ref var z2_5_0 = ref heap(new Element(), out var Ꮡz2_5_0);
    ref var z2_10_0 = ref heap(new Element(), out var Ꮡz2_10_0);
    ref var z2_20_0 = ref heap(new Element(), out var Ꮡz2_20_0);
    ref var z2_50_0 = ref heap(new Element(), out var Ꮡz2_50_0);
    ref var z2_100_0 = ref heap(new Element(), out var Ꮡz2_100_0);
    ref var t = ref heap(new Element(), out var Ꮡt);

    Ꮡz2.Square(z);
    Ꮡt.Square(Ꮡz2);
    Ꮡt.Square(Ꮡt);
    Ꮡz9.Multiply(Ꮡt, z);
    Ꮡz11.Multiply(Ꮡz9, Ꮡz2);
    Ꮡt.Square(Ꮡz11);
    Ꮡz2_5_0.Multiply(Ꮡt, Ꮡz9);

    Ꮡt.Square(Ꮡz2_5_0);
    for (nint i = 0; i < 4; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡz2_10_0.Multiply(Ꮡt, Ꮡz2_5_0);

    Ꮡt.Square(Ꮡz2_10_0);
    for (nint i = 0; i < 9; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡz2_20_0.Multiply(Ꮡt, Ꮡz2_10_0);

    Ꮡt.Square(Ꮡz2_20_0);
    for (nint i = 0; i < 19; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡt.Multiply(Ꮡt, Ꮡz2_20_0);

    Ꮡt.Square(Ꮡt);
    for (nint i = 0; i < 9; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡz2_50_0.Multiply(Ꮡt, Ꮡz2_10_0);

    Ꮡt.Square(Ꮡz2_50_0);
    for (nint i = 0; i < 49; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡz2_100_0.Multiply(Ꮡt, Ꮡz2_50_0);

    Ꮡt.Square(Ꮡz2_100_0);
    for (nint i = 0; i < 99; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡt.Multiply(Ꮡt, Ꮡz2_100_0);

    Ꮡt.Square(Ꮡt);
    for (nint i = 0; i < 49; i++) {
        Ꮡt.Square(Ꮡt);
    }
    Ꮡt.Multiply(Ꮡt, Ꮡz2_50_0);

    Ꮡt.Square(Ꮡt);
    Ꮡt.Square(Ꮡt);
    Ꮡt.Square(Ꮡt);
    Ꮡt.Square(Ꮡt);
    Ꮡt.Square(Ꮡt);

    return Ꮡv.Multiply(Ꮡt, Ꮡz11);
}

internal static ж<Element> Set⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡa) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var a = ref Ꮡa.DerefOrNull();

    v = a;
    return Ꮡv;
}

internal static (ж<Element>, error) SetBytes⁔(/*this*/ ж<Element> Ꮡv, slice<byte> x) {
    ref var v = ref Ꮡv.DerefOrNull();

    if (len(x) != 32) {
        return (default, errors.New("edwards25519: invalid field element input size"));
    }

    v.l0 = binary.LittleEndian.Uint64(x[0..8]);
    v.l0 &= (uint64)(maskLow51Bits);
    v.l1 = binary.LittleEndian.Uint64(x[6..14]) >> 3;
    v.l1 &= (uint64)(maskLow51Bits);
    v.l2 = binary.LittleEndian.Uint64(x[12..20]) >> 6;
    v.l2 &= (uint64)(maskLow51Bits);
    v.l3 = binary.LittleEndian.Uint64(x[19..27]) >> 1;
    v.l3 &= (uint64)(maskLow51Bits);
    v.l4 = binary.LittleEndian.Uint64(x[24..32]) >> 12;
    v.l4 &= (uint64)(maskLow51Bits);

    return (Ꮡv, default);
}

internal static slice<byte> Bytes⁔(/*this*/ ref Element v) {
    ref var @out = ref heap(new array<byte>(32), out var Ꮡout);
    return v.bytes(Ꮡout);
}

internal static slice<byte> bytes⁔(/*this*/ ref Element v, /*[32]*/ ж<array<byte>> Ꮡout) {
    ref var @out = ref Ꮡout.DerefOrNull();

    ref var t = ref heap<Element>(v, out var Ꮡt);
    Ꮡt.reduce();

    var u0 = t.l1 << 51 | t.l0;
    var u1 = t.l2 << (int)(102 - 64) | t.l1 >> (int)(64 - 51);
    var u2 = t.l3 << (int)(153 - 128) | t.l2 >> (int)(128 - 102);
    var u3 = t.l4 << (int)(204 - 192) | t.l3 >> (int)(192 - 153);

    binary.LittleEndian.PutUint64(@out[(int)(0 * 8)..], u0);
    binary.LittleEndian.PutUint64(@out[(int)(1 * 8)..], u1);
    binary.LittleEndian.PutUint64(@out[(int)(2 * 8)..], u2);
    binary.LittleEndian.PutUint64(@out[(int)(3 * 8)..], u3);

    return @out[..];
}

internal static nint Equal⁔(/*this*/ ref Element v, ж<Element> Ꮡu) {
    ref var u = ref Ꮡu.DerefOrNull();

    var (sa, sv) = (u.Bytes(), v.Bytes());
    return subtle.ConstantTimeCompare(sa, sv);
}

internal static uint64 mask64Bits(nint cond) { return ~((uint64)cond - 1); }

internal static ж<Element> Select⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡa, ж<Element> Ꮡb, nint cond) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    var m = mask64Bits(cond);
    v.l0 = (m & a.l0) | (~m & b.l0);
    v.l1 = (m & a.l1) | (~m & b.l1);
    v.l2 = (m & a.l2) | (~m & b.l2);
    v.l3 = (m & a.l3) | (~m & b.l3);
    v.l4 = (m & a.l4) | (~m & b.l4);
    return Ꮡv;
}

internal static void Swap⁔(/*this*/ ref Element v, ж<Element> Ꮡu, nint cond) {
    ref var u = ref Ꮡu.DerefOrNull();

    var m = mask64Bits(cond);
    var t = m & (v.l0 ^ u.l0);
    v.l0 ^= (uint64)(t);
    u.l0 ^= (uint64)(t);
    t = m & (v.l1 ^ u.l1);
    v.l1 ^= (uint64)(t);
    u.l1 ^= (uint64)(t);
    t = m & (v.l2 ^ u.l2);
    v.l2 ^= (uint64)(t);
    u.l2 ^= (uint64)(t);
    t = m & (v.l3 ^ u.l3);
    v.l3 ^= (uint64)(t);
    u.l3 ^= (uint64)(t);
    t = m & (v.l4 ^ u.l4);
    v.l4 ^= (uint64)(t);
    u.l4 ^= (uint64)(t);
}

internal static nint IsNegative⁔(/*this*/ ref Element v) {
    return (nint)((byte)(v.Bytes()[0] & 1));
}

internal static ж<Element> Absolute⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡu) {
    ref var u = ref Ꮡu.DerefOrNull();

    return Ꮡv.Select(@new<Element>().Negate(Ꮡu), Ꮡu, u.IsNegative());
}

internal static ж<Element> Multiply⁔(/*this*/ ж<Element> Ꮡv, ж<Element> x, ж<Element> y) {
    feMul(ref (Ꮡv).DerefOrNull(), ref (x).DerefOrNull(), ref (y).DerefOrNull());
    return Ꮡv;
}

internal static ж<Element> Square⁔(/*this*/ ж<Element> Ꮡv, ж<Element> x) {
    feSquare(ref (Ꮡv).DerefOrNull(), ref (x).DerefOrNull());
    return Ꮡv;
}

internal static ж<Element> Mult32⁔(/*this*/ ж<Element> Ꮡv, ж<Element> Ꮡx, uint32 y) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var x = ref Ꮡx.DerefOrNull();

    var (x0lo, x0hi) = mul51(x.l0, y);
    var (x1lo, x1hi) = mul51(x.l1, y);
    var (x2lo, x2hi) = mul51(x.l2, y);
    var (x3lo, x3hi) = mul51(x.l3, y);
    var (x4lo, x4hi) = mul51(x.l4, y);
    v.l0 = x0lo + 19 * x4hi;
    v.l1 = x1lo + x0hi;
    v.l2 = x2lo + x1hi;
    v.l3 = x3lo + x2hi;
    v.l4 = x4lo + x3hi;
    return Ꮡv;
}

internal static (uint64 lo, uint64 hi) mul51(uint64 a, uint32 b) {
    uint64 lo = default;
    uint64 hi = default;

    var (mh, ml) = bits.Mul64(a, (uint64)b);
    lo = ml & maskLow51Bits;
    hi = (mh << 13) | (ml >> 51);
    return (lo, hi);
}

internal static ж<Element> Pow22523⁔(/*this*/ ж<Element> Ꮡv, ж<Element> x) {
    ref var t0 = ref heap(new Element(), out var Ꮡt0);
    ref var t1 = ref heap(new Element(), out var Ꮡt1);
    ref var t2 = ref heap(new Element(), out var Ꮡt2);

    Ꮡt0.Square(x);
    Ꮡt1.Square(Ꮡt0);
    Ꮡt1.Square(Ꮡt1);
    Ꮡt1.Multiply(x, Ꮡt1);
    Ꮡt0.Multiply(Ꮡt0, Ꮡt1);
    Ꮡt0.Square(Ꮡt0);
    Ꮡt0.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt1.Square(Ꮡt0);
    for (nint i = 1; i < 5; i++) {
        Ꮡt1.Square(Ꮡt1);
    }
    Ꮡt0.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt1.Square(Ꮡt0);
    for (nint i = 1; i < 10; i++) {
        Ꮡt1.Square(Ꮡt1);
    }
    Ꮡt1.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt2.Square(Ꮡt1);
    for (nint i = 1; i < 20; i++) {
        Ꮡt2.Square(Ꮡt2);
    }
    Ꮡt1.Multiply(Ꮡt2, Ꮡt1);
    Ꮡt1.Square(Ꮡt1);
    for (nint i = 1; i < 10; i++) {
        Ꮡt1.Square(Ꮡt1);
    }
    Ꮡt0.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt1.Square(Ꮡt0);
    for (nint i = 1; i < 50; i++) {
        Ꮡt1.Square(Ꮡt1);
    }
    Ꮡt1.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt2.Square(Ꮡt1);
    for (nint i = 1; i < 100; i++) {
        Ꮡt2.Square(Ꮡt2);
    }
    Ꮡt1.Multiply(Ꮡt2, Ꮡt1);
    Ꮡt1.Square(Ꮡt1);
    for (nint i = 1; i < 50; i++) {
        Ꮡt1.Square(Ꮡt1);
    }
    Ꮡt0.Multiply(Ꮡt1, Ꮡt0);
    Ꮡt0.Square(Ꮡt0);
    Ꮡt0.Square(Ꮡt0);
    return Ꮡv.Multiply(Ꮡt0, x);
}

internal static ж<Element> sqrtM1 = Ꮡ(new Element(1718705420411056UL, 234908883556509UL,
    2233514472574048UL, 2117202627021982UL, 765476049583133UL));

internal static (ж<Element> R, nint wasSquare) SqrtRatio⁔(/*this*/ ж<Element> Ꮡr, ж<Element> u, ж<Element> v) {
    var t0 = @new<Element>();

    var v2 = @new<Element>().Square(v);
    var uv3 = @new<Element>().Multiply(u, t0.Multiply(v2, v));
    var uv7 = @new<Element>().Multiply(uv3, t0.Square(v2));
    var rr = @new<Element>().Multiply(uv3, t0.Pow22523(uv7));

    var check = @new<Element>().Multiply(v, t0.Square(rr));

    var uNeg = @new<Element>().Negate(u);
    nint correctSignSqrt = check.Equal(u);
    nint flippedSignSqrt = check.Equal(uNeg);
    nint flippedSignSqrtI = check.Equal(t0.Multiply(uNeg, sqrtM1));

    var rPrime = @new<Element>().Multiply(rr, sqrtM1);
    rr.Select(rPrime, rr, flippedSignSqrt | flippedSignSqrtI);

    Ꮡr.Absolute(rr);
    return (Ꮡr, correctSignSqrt | flippedSignSqrt);
}

} // end field_package
