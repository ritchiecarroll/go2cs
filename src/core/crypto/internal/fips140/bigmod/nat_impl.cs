// nat_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// This file is derived from Go, whose notice it carries (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE:
// - montgomeryMul: DERIVED FROM src/crypto/internal/fips140/bigmod/nat.go, Go 1.26.12, method Nat.montgomeryMul. Go's
//   word-by-word loop and its comments; one body for every size, over spans.
// - mulAddRows: DERIVED FROM src/crypto/internal/fips140/bigmod/nat.go, Go 1.26.12, func addMulVVW. Two such rows in one
//   pass, over spans.

using System;
using go;

// The marker every manualConversionFuncs companion carries: Nat.montgomeryMul is suppressed at
// emission and provided here.
[module: GoManualConversion]

namespace go.crypto.@internal.fips140;

// Hand-owned Nat.montgomeryMul for crypto/internal/fips140/bigmod (manualConversionFuncs).
//
// WHY THIS EXISTS. Every RSA signature, decryption and key generation is a few thousand of these products. For the
// sizes of RSA, Go hands each row to assembly, addMulVVW1024(&T[i], &aLimbs[0], d); nat_noasm.cs takes those rows by ref.
// Here the two rows of a step are one pass, and a size that Go does not treat apart, such as the modulus of a 3072- or
// 4096-bit public key, reads spans too instead of slices. Beside the converted method with nat_noasm.cs, a signature takes
// 3.4 ms instead of 3.7 with a 2048-bit key and 19.1 instead of 23.9 with 4096 bits, and a verification with 4096 bits
// 0.32 instead of 0.85 (Go: 0.95, 6.0 and 0.44; linux-x64, Release, .NET 10.0.16, one box, the programs run in turn).
//
// WHAT IT COMPUTES. Go's result, unchanged: x = a * b / R mod m, fully reduced, x resized to m. Go's four cases differ
// only in the row they call, so there is one body here.
//
// CONSTANT TIME, as Go's is. The loops run over the size of the modulus, which is public. No branch and no index depends
// on a limb: the products are Math.BigMul and the carries UInt128 additions, which is what bits.Mul and bits.Add are, and
// the last subtraction is Go's own maybeSubtractModulus. CHECKED by reading the compiled loop on linux-x64: mulx, add, cmp
// and setb, and no jump but the loop's own.
//
// VERIFIED by GolibTests BigmodDifferentialTests against System.Numerics.BigInteger, at every size Go treats apart and
// between them, on the edges of the limbs and on random numbers; by bigmod's own Go suite; and by the behavioral test
// RsaDeterministicBytes beside Go. The displaced Go functions are pinned by source hash (repoguard
// TestHandOwnedReimplementationsMatchPinnedGoSource).

partial class bigmod_package {

// montgomeryMul calculates x = a * b / R mod m, with R = 2^(_W * n) and
// n = len(m.nat.limbs), also known as a Montgomery multiplication.
//
// All inputs should be the same length and already reduced modulo m.
// x will be resized to the size of m and overwritten.
//
//go:norace
internal static ж<Nat> montgomeryMul(this ж<Nat> Ꮡx, ж<Nat> Ꮡa, ж<Nat> Ꮡb, ж<Modulus> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    nint n = len(m.nat.limbs);
    ReadOnlySpan<nuint> mLimbs = m.nat.limbs.slice(0, n).ToSpan();
    ReadOnlySpan<nuint> aLimbs = Ꮡa.DerefOrNull().limbs.slice(0, n).ToSpan();
    ReadOnlySpan<nuint> bLimbs = Ꮡb.DerefOrNull().limbs.slice(0, n).ToSpan();

    // Go's own bound for a T on the stack: preallocLimbs * 2 limbs.
    Span<nuint> T = n <= (nint)preallocLimbs ? stackalloc nuint[2 * mLimbs.Length] : new nuint[2 * mLimbs.Length];

    // This loop implements Word-by-Word Montgomery Multiplication, as
    // described in Algorithm 4 (Fig. 3) of "Efficient Software
    // Implementations of Modular Exponentiation" by Shay Gueron
    // [https://eprint.iacr.org/2011/239.pdf].
    ulong c = 0;

    for (int i = 0; i < bLimbs.Length; i++) {
        Span<nuint> window = T.Slice(i, mLimbs.Length);

        // Step 1 (T = a × b) is computed as a large pen-and-paper column
        // multiplication of two numbers with n base-2^_W digits, one row
        // for each iteration.
        ulong d = bLimbs[i];

        // Step 6 is replaced by shifting the virtual window we operate
        // over: T of the algorithm is T[i:] for us. That means that T1 in
        // Step 2 (T mod 2^_W) is simply T[i], after step 1. k0 in Step 3 is
        // our m0inv.
        ulong Y = (window[0] + aLimbs[0] * d) * m.m0inv;

        // Step 4 and 5 add Y × m to T, which as mentioned above is stored
        // at T[i:]. The two carries (from a × d and Y × m) are added up in
        // the next word T[n+i], and the carry bit from that addition is
        // brought forward to the next iteration.
        ulong c1 = mulAddRows(window, aLimbs, d, mLimbs, Y, out ulong c2);

        UInt128 sum = (UInt128)c1 + c2 + c;
        c = (ulong)(sum >> 64);
        T[mLimbs.Length + i] = (nuint)(ulong)sum;
    }

    // Finally for Step 7 we copy the final T window into x, and subtract m
    // if necessary (which as explained in maybeSubtractModulus can be the
    // case both if x >= m, or if x overflowed).
    //
    // The paper suggests in Section 4 that we can do an "Almost Montgomery
    // Multiplication" by subtracting only in the overflow case, but the
    // cost is very similar since the constant time subtraction tells us if
    // x >= m as a side effect, and taking care of the broken invariant is
    // highly undesirable (see https://go.dev/issue/13907).
    T[mLimbs.Length..].CopyTo(Ꮡx.reset(n).limbs.ToSpan());
    Ꮡx.maybeSubtractModulus((choice)(nuint)c, Ꮡm);

    return Ꮡx;
}

// mulAddRows adds x * y and then m * Y to the multi-word value z, and returns the
// final carry of each. They are two of Go's addMulVVW rows in one pass: the two chains
// of carries do not wait for each other, so a word takes little longer than in one row.
//
//go:norace
private static ulong mulAddRows(Span<nuint> z, ReadOnlySpan<nuint> x, ulong y, ReadOnlySpan<nuint> m, ulong Y, out ulong carryOfM) {
    ulong c1 = 0, c2 = 0;
    x = x[..z.Length]; // bounds check elimination hints
    m = m[..z.Length];

    for (int i = 0; i < z.Length; i++) {
        // Neither sum can overflow: x * y + word + carry < 2^128.
        ulong hi = Math.BigMul(x[i], y, out ulong lo);
        UInt128 row = new UInt128(hi, lo) + z[i] + c1;
        c1 = (ulong)(row >> 64);

        hi = Math.BigMul(m[i], Y, out lo);
        row = new UInt128(hi, lo) + (ulong)row + c2;
        c2 = (ulong)(row >> 64);

        z[i] = (nuint)(ulong)row;
    }

    carryOfM = c2;
    return c1;
}

} // end bigmod_package
