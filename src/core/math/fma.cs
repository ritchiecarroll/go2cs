// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using bits = math.bits_package;
using math;

partial class math_package {

internal static uint64 zero(uint64 x) {
    if (x == 0) {
        return 1;
    }
    return 0;
    // branchless:
    // return ((x>>1 | x&1) - 1) >> 63
}

internal static uint64 nonzero(uint64 x) {
    if (x != 0) {
        return 1;
    }
    return 0;
    // branchless:
    // return 1 - ((x>>1|x&1)-1)>>63
}

internal static (uint64 r1, uint64 r2) shl(uint64 u1, uint64 u2, nuint n) {
    uint64 r1 = default;
    uint64 r2 = default;

    r1 = u1.Lsh(n) | u2.Rsh((64 - n)) | u2.Lsh((n - 64));
    r2 = u2.Lsh(n);
    return (r1, r2);
}

internal static (uint64 r1, uint64 r2) shr(uint64 u1, uint64 u2, nuint n) {
    uint64 r1 = default;
    uint64 r2 = default;

    r2 = u2.Rsh(n) | u1.Lsh((64 - n)) | u1.Rsh((n - 64));
    r1 = u1.Rsh(n);
    return (r1, r2);
}

// shrcompress compresses the bottom n+1 bits of the two-word
// value into a single bit. the result is equal to the value
// shifted to the right by n, except the result's 0th bit is
// set to the bitwise OR of the bottom n+1 bits.
internal static (uint64 r1, uint64 r2) shrcompress(uint64 u1, uint64 u2, nuint n) {
    uint64 r1 = default;
    uint64 r2 = default;

    // TODO: Performance here is really sensitive to the
    // order/placement of these branches. n == 0 is common
    // enough to be in the fast path. Perhaps more measurement
    // needs to be done to find the optimal order/placement?
    switch (ᐧ) {
    case {} when n is 0: {
        return (u1, u2);
    }
    case {} when n is 64: {
        return (0, u1 | nonzero(u2));
    }
    case {} when n is >= 128: {
        return (0, nonzero(u1 | u2));
    }
    case {} when n is < 64: {
        (r1, r2) = shr(u1, u2, n);
        r2 |= (uint64)(nonzero(u2 & (((uint64)1).Lsh(n) - 1)));
        break;
    }
    case {} when n is < 128: {
        (r1, r2) = shr(u1, u2, n);
        r2 |= (uint64)(nonzero(u1 & (((uint64)1).Lsh((n - 64)) - 1) | u2));
        break;
    }}
    return (r1, r2);
}

internal static int32 /*l*/ lz(uint64 u1, uint64 u2) {
    int32 l = default;

    l = (int32)bits.LeadingZeros64(u1);
    if (l == 64) {
        l += (int32)bits.LeadingZeros64(u2);
    }
    return l;
}

// split splits b into sign, biased exponent, and mantissa.
// It adds the implicit 1 bit to the mantissa for normal values,
// and normalizes subnormal values.
internal static (uint32 sign, int32 exp, uint64 mantissa) split(uint64 b) {
    uint32 sign = default;
    int32 exp = default;
    uint64 mantissa = default;

    sign = (uint32)(b >> 63);
    exp = (int32)(b >> 52) & (int32)mask;
    mantissa = b & (uint64)fracMask;

    if (exp == 0) {
        // Normalize value if subnormal.
        nuint shift = (nuint)(bits.LeadingZeros64(mantissa) - 11);
        mantissa.LshAssign(shift);
        exp = 1 - (int32)shift;
    } else {
        // Add implicit 1 bit
        mantissa |= (uint64)(((uint64)1 << 52));
    }
    return (sign, exp, mantissa);
}

// go2cs generated this placeholder — func FMA is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

} // end math_package
