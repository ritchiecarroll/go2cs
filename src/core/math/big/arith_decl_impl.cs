// arith_decl_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// This file is derived from Go, whose notice it carries (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE:
// - addVV, subVV, lshVU, rshVU, mulAddVWW, addMulVVWW: DERIVED FROM src/math/big/arith.go, Go 1.26.12, funcs addVV_g,
//   subVV_g, lshVU_g, rshVU_g, mulAddVWW_g, addMulVVWW_g. Go's loops, over spans.

using System;
using System.Runtime.InteropServices;
using go;

// The marker every manualConversionFuncs companion carries: the six functions are suppressed at emission and
// provided here.
[module: GoManualConversion]

namespace go.math;

// Hand-owned vector operations for math/big (manualConversionFuncs).
//
// WHY THIS EXISTS. These six loops are what every big.Int operation runs, and Go writes them in assembly. The converted
// package binds Go's portable versions (arith_decl_pure.go), where each word goes through a slice index, the generated
// Word struct and a tuple: 7 to 10 times Go's cost. Over spans of the same words, from about 1,000 bits on, a product or a
// division takes half of that time and a sum or a shift about two fifths; below 300 bits little changes, since there the
// call and the result's own allocation are the cost (linux-x64, Release, .NET 10.0.16, one box).
//
// WHAT THEY COMPUTE. What Go's portable versions compute, in the same order from the same end, so that z may be x or y,
// and with the same panics when the lengths differ. The portable versions stay in arith.cs, where Go's own tests
// (arith_test.go) compare the two. A big.Int makes no promise about constant time, in Go either.

partial class big_package {

private static Span<nuint> words(slice<Word> z) => MemoryMarshal.Cast<Word, nuint>(z.ToSpan());

// The resulting carry c is either 0 or 1.
internal static Word /*c*/ addVV(slice<Word> z, slice<Word> x, slice<Word> y) {
    if (len(x) != len(z) || len(y) != len(z)) {
        throw panic("addVV len");
    }

    Span<nuint> zw = words(z);
    ReadOnlySpan<nuint> xw = words(x)[..zw.Length], yw = words(y)[..zw.Length];
    nuint c = 0;

    for (int i = 0; i < zw.Length; i++) {
        nuint xi = xw[i];
        nuint sum = xi + yw[i];
        nuint zi = sum + c;
        c = (sum < xi ? (nuint)1 : 0) | (zi < sum ? (nuint)1 : 0);
        zw[i] = zi;
    }

    return (Word)c;
}

// The resulting carry c is either 0 or 1.
internal static Word /*c*/ subVV(slice<Word> z, slice<Word> x, slice<Word> y) {
    if (len(x) != len(z) || len(y) != len(z)) {
        throw panic("subVV len");
    }

    Span<nuint> zw = words(z);
    ReadOnlySpan<nuint> xw = words(x)[..zw.Length], yw = words(y)[..zw.Length];
    nuint c = 0;

    for (int i = 0; i < zw.Length; i++) {
        nuint xi = xw[i], yi = yw[i];
        nuint diff = xi - yi;
        nuint zi = diff - c;
        c = (xi < yi ? (nuint)1 : 0) | (diff < c ? (nuint)1 : 0);
        zw[i] = zi;
    }

    return (Word)c;
}

internal static Word /*c*/ lshVU(slice<Word> z, slice<Word> x, nuint s) {
    if (len(x) != len(z)) {
        throw panic("lshVU len");
    }

    if (s == 0) {
        copy(z, x);
        return 0;
    }

    Span<nuint> zw = words(z);

    if (zw.Length == 0) {
        return 0;
    }

    ReadOnlySpan<nuint> xw = words(x)[..zw.Length];
    int left = (int)s & (nuint.Size * 8 - 1), right = nuint.Size * 8 - left;
    nuint high = xw[^1];
    nuint c = high >> right;

    for (int i = zw.Length - 1; i > 0; i--) {
        nuint low = xw[i - 1];
        zw[i] = high << left | low >> right;
        high = low;
    }

    zw[0] = high << left;
    return (Word)c;
}

internal static Word /*c*/ rshVU(slice<Word> z, slice<Word> x, nuint s) {
    if (len(x) != len(z)) {
        throw panic("rshVU len");
    }

    if (s == 0) {
        copy(z, x);
        return 0;
    }

    Span<nuint> zw = words(z);

    if (zw.Length == 0) {
        return 0;
    }

    ReadOnlySpan<nuint> xw = words(x)[..zw.Length];
    int right = (int)s & (nuint.Size * 8 - 1), left = nuint.Size * 8 - right;
    nuint low = xw[0];
    nuint c = low << left;

    for (int i = 1; i < zw.Length; i++) {
        nuint high = xw[i];
        zw[i - 1] = low >> right | high << left;
        low = high;
    }

    zw[^1] = low >> right;
    return (Word)c;
}

internal static Word /*c*/ mulAddVWW(slice<Word> z, slice<Word> x, Word y, Word r) {
    if (len(x) != len(z)) {
        throw panic("mulAddVWW len");
    }

    Span<nuint> zw = words(z);
    ReadOnlySpan<nuint> xw = words(x)[..zw.Length];
    ulong m = (nuint)y, c = (nuint)r;

    for (int i = 0; i < zw.Length; i++) {
        // hi cannot overflow: x[i] * y + c < 2^128.
        ulong hi = Math.BigMul(xw[i], m, out ulong lo);
        lo += c;
        c = hi + (lo < c ? 1UL : 0);
        zw[i] = (nuint)lo;
    }

    return (Word)(nuint)c;
}

internal static Word /*c*/ addMulVVWW(slice<Word> z, slice<Word> x, slice<Word> y, Word m, Word a) {
    if (len(x) != len(z) || len(y) != len(z)) {
        throw panic("rshVU len");
    }

    Span<nuint> zw = words(z);
    ReadOnlySpan<nuint> xw = words(x)[..zw.Length], yw = words(y)[..zw.Length];
    ulong mw = (nuint)m, c = (nuint)a;

    for (int i = 0; i < zw.Length; i++) {
        // hi cannot overflow: y[i] * m + x[i] + c < 2^128.
        ulong xi = xw[i];
        ulong hi = Math.BigMul(yw[i], mw, out ulong lo);
        lo += xi;
        hi += lo < xi ? 1UL : 0;
        lo += c;
        c = hi + (lo < c ? 1UL : 0);
        zw[i] = (nuint)lo;
    }

    return (Word)(nuint)c;
}

} // end big_package
