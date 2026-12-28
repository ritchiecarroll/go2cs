// Copyright (c) 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.filippo.io.edwards25519;

using bits = math.bits_package;
using math;

partial class field_package {

partial struct uint128 {
    internal uint64 lo, hi;
}

internal static uint128 mul(uint64 a, uint64 b) {
    var (hi, lo) = bits.Mul64(a, b);
    return new uint128(lo, hi);
}

internal static uint128 addMul(uint128 v, uint64 a, uint64 b) {
    var (hi, lo) = bits.Mul64(a, b);
    (lo, var c) = bits.Add64(lo, v.lo, 0);
    (hi, _) = bits.Add64(hi, v.hi, c);
    return new uint128(lo, hi);
}

internal static uint64 mul19(uint64 v) {
    return v + ((v + (v << 3)) << 1);
}

internal static uint128 addMul19(uint128 v, uint64 a, uint64 b) {
    var (hi, lo) = bits.Mul64(mul19(a), b);
    (lo, var c) = bits.Add64(lo, v.lo, 0);
    (hi, _) = bits.Add64(hi, v.hi, c);
    return new uint128(lo, hi);
}

internal static uint128 addMul38(uint128 v, uint64 a, uint64 b) {
    var (hi, lo) = bits.Mul64(mul19(a), b * 2);
    (lo, var c) = bits.Add64(lo, v.lo, 0);
    (hi, _) = bits.Add64(hi, v.hi, c);
    return new uint128(lo, hi);
}

internal static uint64 shiftRightBy51(uint128 a) {
    return (a.hi << (int)(64 - 51)) | (a.lo >> 51);
}

internal static void feMulGeneric(ref Element v, ref Element a, ref Element b) {
    var a0 = a.l0;
    var a1 = a.l1;
    var a2 = a.l2;
    var a3 = a.l3;
    var a4 = a.l4;

    var b0 = b.l0;
    var b1 = b.l1;
    var b2 = b.l2;
    var b3 = b.l3;
    var b4 = b.l4;

    var r0 = mul(a0, b0);
    r0 = addMul19(r0, a1, b4);
    r0 = addMul19(r0, a2, b3);
    r0 = addMul19(r0, a3, b2);
    r0 = addMul19(r0, a4, b1);

    var r1 = mul(a0, b1);
    r1 = addMul(r1, a1, b0);
    r1 = addMul19(r1, a2, b4);
    r1 = addMul19(r1, a3, b3);
    r1 = addMul19(r1, a4, b2);

    var r2 = mul(a0, b2);
    r2 = addMul(r2, a1, b1);
    r2 = addMul(r2, a2, b0);
    r2 = addMul19(r2, a3, b4);
    r2 = addMul19(r2, a4, b3);

    var r3 = mul(a0, b3);
    r3 = addMul(r3, a1, b2);
    r3 = addMul(r3, a2, b1);
    r3 = addMul(r3, a3, b0);
    r3 = addMul19(r3, a4, b4);

    var r4 = mul(a0, b4);
    r4 = addMul(r4, a1, b3);
    r4 = addMul(r4, a2, b2);
    r4 = addMul(r4, a3, b1);
    r4 = addMul(r4, a4, b0);

    var c0 = shiftRightBy51(r0);
    var c1 = shiftRightBy51(r1);
    var c2 = shiftRightBy51(r2);
    var c3 = shiftRightBy51(r3);
    var c4 = shiftRightBy51(r4);

    var rr0 = (r0.lo & maskLow51Bits) + mul19(c4);
    var rr1 = (r1.lo & maskLow51Bits) + c0;
    var rr2 = (r2.lo & maskLow51Bits) + c1;
    var rr3 = (r3.lo & maskLow51Bits) + c2;
    var rr4 = (r4.lo & maskLow51Bits) + c3;

    v.l0 = (rr0 & maskLow51Bits) + mul19(rr4 >> 51);
    v.l1 = (rr1 & maskLow51Bits) + (rr0 >> 51);
    v.l2 = (rr2 & maskLow51Bits) + (rr1 >> 51);
    v.l3 = (rr3 & maskLow51Bits) + (rr2 >> 51);
    v.l4 = (rr4 & maskLow51Bits) + (rr3 >> 51);
}

internal static void feSquareGeneric(ref Element v, ref Element a) {
    var l0 = a.l0;
    var l1 = a.l1;
    var l2 = a.l2;
    var l3 = a.l3;
    var l4 = a.l4;

    var r0 = mul(l0, l0);
    r0 = addMul38(r0, l1, l4);
    r0 = addMul38(r0, l2, l3);

    var r1 = mul(l0 * 2, l1);
    r1 = addMul38(r1, l2, l4);
    r1 = addMul19(r1, l3, l3);

    var r2 = mul(l0 * 2, l2);
    r2 = addMul(r2, l1, l1);
    r2 = addMul38(r2, l3, l4);

    var r3 = mul(l0 * 2, l3);
    r3 = addMul(r3, l1 * 2, l2);
    r3 = addMul19(r3, l4, l4);

    var r4 = mul(l0 * 2, l4);
    r4 = addMul(r4, l1 * 2, l3);
    r4 = addMul(r4, l2, l2);

    var c0 = shiftRightBy51(r0);
    var c1 = shiftRightBy51(r1);
    var c2 = shiftRightBy51(r2);
    var c3 = shiftRightBy51(r3);
    var c4 = shiftRightBy51(r4);

    var rr0 = (r0.lo & maskLow51Bits) + mul19(c4);
    var rr1 = (r1.lo & maskLow51Bits) + c0;
    var rr2 = (r2.lo & maskLow51Bits) + c1;
    var rr3 = (r3.lo & maskLow51Bits) + c2;
    var rr4 = (r4.lo & maskLow51Bits) + c3;

    v.l0 = (rr0 & maskLow51Bits) + mul19(rr4 >> 51);
    v.l1 = (rr1 & maskLow51Bits) + (rr0 >> 51);
    v.l2 = (rr2 & maskLow51Bits) + (rr1 >> 51);
    v.l3 = (rr3 & maskLow51Bits) + (rr2 >> 51);
    v.l4 = (rr4 & maskLow51Bits) + (rr3 >> 51);
}

internal static ж<Element> carryPropagate⁔(/*this*/ ж<Element> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    var l0 = v.l0;
    var evalᴛ1 = mul19(v.l4 >> 51);
    v.l0 = (v.l0 & maskLow51Bits) + evalᴛ1;
    v.l4 = (v.l4 & maskLow51Bits) + (v.l3 >> 51);
    v.l3 = (v.l3 & maskLow51Bits) + (v.l2 >> 51);
    v.l2 = (v.l2 & maskLow51Bits) + (v.l1 >> 51);
    v.l1 = (v.l1 & maskLow51Bits) + (l0 >> 51);

    return Ꮡv;
}

} // end field_package
