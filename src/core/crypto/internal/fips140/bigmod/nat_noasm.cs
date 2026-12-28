// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - addMulVVW1024, addMulVVW1536, addMulVVW2048: DERIVED FROM src/crypto/internal/fips140/bigmod/nat_noasm.go, Go 1.26.12,
//   the same three funcs, with spans in place of the slices of unsafe.Slice.
// - addMulVVW: DERIVED FROM src/crypto/internal/fips140/bigmod/nat.go, Go 1.26.12, func addMulVVW. Go's loop and comment.
//go:build purego || !(386 || amd64 || arm || arm64 || loong64 || ppc64 || ppc64le || riscv64 || s390x || wasm)

// go2cs NATIVE IMPLEMENTATION (hand-owned; replaces the converted nat_noasm.go output).
//
// These three functions are the inner row of every RSA operation. Go hands each the address of a slice element,
// `addMulVVW1024(&T[i], &aLimbs[0], bLimb)`, and makes a slice of it again with unsafe.Slice. Converted word for word, each
// call made two pointer objects: 14 MB for one signature with a 2048-bit key, and half of its time.
//
// So these take the two places by `ref`. The converter knows the three names (refLoweringHandOwnRefs) and writes a call as
// `addMulVVW1024(ref T[i], ref aLimbs[0], bLimb)`.
//
// As with unsafe.Slice in Go, only the first element is checked: the caller must have room for the rest.

using System;
using System.Runtime.InteropServices;
using bits = go.math.bits_package;

[module: go.GoManualConversion]

namespace go.crypto.@internal.fips140;

partial class bigmod_package {

internal static nuint /*c*/ addMulVVW1024(ref nuint z, ref nuint x, nuint y) {
    return addMulVVW(MemoryMarshal.CreateSpan(ref z, 1024 / _W), MemoryMarshal.CreateReadOnlySpan(ref x, 1024 / _W), y);
}

internal static nuint /*c*/ addMulVVW1536(ref nuint z, ref nuint x, nuint y) {
    return addMulVVW(MemoryMarshal.CreateSpan(ref z, 1536 / _W), MemoryMarshal.CreateReadOnlySpan(ref x, 1536 / _W), y);
}

internal static nuint /*c*/ addMulVVW2048(ref nuint z, ref nuint x, nuint y) {
    return addMulVVW(MemoryMarshal.CreateSpan(ref z, 2048 / _W), MemoryMarshal.CreateReadOnlySpan(ref x, 2048 / _W), y);
}

// addMulVVW is nat.cs's addMulVVW over spans: over a slice<nuint> the same loop takes more than twice the time.
private static nuint /*carry*/ addMulVVW(Span<nuint> z, ReadOnlySpan<nuint> x, nuint y) {
    nuint carry = default;

    for (int i = 0; i < z.Length; i++) {
        var (hi, lo) = bits.Mul(x[i], y);
        (lo, var c) = bits.Add(lo, z[i], 0);
        // We use bits.Add with zero to get an add-with-carry instruction that
        // absorbs the carry from the previous bits.Add.
        (hi, _) = bits.Add(hi, 0, c);
        (lo, c) = bits.Add(lo, carry, 0);
        (hi, _) = bits.Add(hi, 0, c);
        carry = hi;
        z[i] = lo;
    }

    return carry;
}

} // end bigmod_package
