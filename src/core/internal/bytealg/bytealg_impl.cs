// bytealg_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using System;
using go.golib;

namespace go.@internal;

partial class bytealg_package
{
    public static partial slice<byte> MakeNoZero(nint n)
    {
        // Go's runtime implementation panics (uintptr(len) > maxAlloc) with a recoverable
        // "runtime error: makeslice: len out of range"; .NET's heap ceiling for a byte[] is
        // Array.MaxLength, and exceeding it raised OverflowException — which recover() cannot
        // catch, so strings/bytes TestRepeatCatchesOverflow died instead of observing the panic.
        if (n < 0 || n > Array.MaxLength)
            throw RuntimeErrorPanic.MakeSliceLenOutOfRange();

        // REC-F (iii), docs/phase4/DESIGN-allocation-counting.md section 9. Go's runtime gives this
        // slice its SIZE CLASS as capacity -- `cap := roundupsize(uintptr(len), true)` in
        // runtime/slice.go's bytealg_MakeNoZero -- and strings.Builder's growth reads that capacity:
        // Grow(18) holds 24 bytes, so a 19th byte fits without a regrow. And the buffer is the ONE
        // allocation Go counts for a Builder (TestBuilderAllocs, bufio's TestReadStringAllocs), so it
        // goes through AllocationCounter like every other backing golib mints. The size classes are
        // golib's (GoSizeClasses, guarded against the pinned GOROOT), the table append's growth reads:
        // internal/bytealg sits BELOW runtime in the import graph, so the converted runtime's own table
        // is out of reach.
        nint capacity = (nint)GoSizeClasses.RoundUpSize((nuint)n, noscan: true);

        if (capacity > Array.MaxLength)
            capacity = n;

        return new slice<byte>(AllocationCounter.NewArray<byte>(capacity), 0, n);
    }

    // internal/bytealg's Index/Compare/Count family are assembly-optimized on amd64, so the
    // converter emitted the platform (asm-linked) variants as bodyless partials — throwing stubs.
    // Go ships pure-Go fallbacks for non-asm platforms; these supply the equivalent managed bodies
    // so the family RUNS (e.g. syscall.UTF16FromString scans for a NUL via IndexByteString on the
    // way into any Windows FFI call, and strings/bytes route Index/Compare/Count through here).
    // Each returns Go's contract: a 0-based index or -1, a count, or a -1/0/1 comparison.

    // One span at a time: a slice of a mapped file can have more bytes than a .NET span.
    private const int Piece = 1 << 30;

    public static partial nint IndexByte(slice<byte> b, byte c)
    {
        if (b.Length <= Piece)
            return b.ToSpan().IndexOf(c);

        for (nint low = 0; ; low += Piece)
        {
            if (b.Length - low <= Piece)
                return b.slice(low).ToSpan().IndexOf(c) is var last and >= 0 ? low + last : -1;

            if (b.slice(low, low + Piece).ToSpan().IndexOf(c) is var index and >= 0)
                return low + index;
        }
    }

    public static partial nint IndexByteString(@string s, byte c)
    {
        for (int i = 0, n = s.Length; i < n; i++)
        {
            if (s[i] == c)
                return i;
        }

        return -1;
    }

    public static partial nint Index(slice<byte> a, slice<byte> b)
    {
        if (b.Length == 0)
            return 0;

        if (a.Length <= Piece)
            return a.ToSpan().IndexOf(b.ToSpan());

        for (nint low = 0; ; low += Piece)
        {
            // Each piece goes on for len(b) - 1 bytes, so an occurrence that starts at its end is whole in it.
            nint high = low + Piece + (b.Length - 1);

            if (high >= a.Length)
                return a.slice(low).ToSpan().IndexOf(b.ToSpan()) is var last and >= 0 ? low + last : -1;

            if (a.slice(low, high).ToSpan().IndexOf(b.ToSpan()) is var index and >= 0)
                return low + index;
        }
    }

    public static partial nint IndexString(@string a, @string b)
    {
        int n = a.Length;
        int m = b.Length;

        if (m == 0)
            return 0;

        for (int i = 0; i + m <= n; i++)
        {
            int j = 0;

            while (j < m && a[i + j] == b[j])
                j++;

            if (j == m)
                return i;
        }

        return -1;
    }

    public static partial nint Count(slice<byte> b, byte c)
    {
        nint count = 0;

        for (; b.Length > Piece; b = b.slice(Piece))
            count += b.slice(0, Piece).ToSpan().Count(c);

        return count + b.ToSpan().Count(c);
    }

    public static partial nint CountString(@string s, byte c)
    {
        nint count = 0;

        for (int i = 0, n = s.Length; i < n; i++)
        {
            if (s[i] == c)
                count++;
        }

        return count;
    }

    public static partial nint Compare(slice<byte> a, slice<byte> b)
    {
        if (a.Length <= Piece && b.Length <= Piece)
            return Math.Sign(a.ToSpan().SequenceCompareTo(b.ToSpan()));

        for (; a.Length > Piece && b.Length > Piece; a = a.slice(Piece), b = b.slice(Piece))
        {
            if (a.slice(0, Piece).ToSpan().SequenceCompareTo(b.slice(0, Piece).ToSpan()) is var order and not 0)
                return Math.Sign(order);
        }

        // One of the two ends within the piece, so the other's bytes past it decide nothing but the length.
        nint common = Math.Min(a.Length, b.Length);
        int rest = a.slice(0, common).ToSpan().SequenceCompareTo(b.slice(0, common).ToSpan());

        return rest != 0 ? Math.Sign(rest) : a.Length.CompareTo(b.Length);
    }

    internal static partial nint abigen_runtime_cmpstring(@string a, @string b)
    {
        int n = Math.Min(a.Length, b.Length);

        for (int i = 0; i < n; i++)
        {
            if (a[i] != b[i])
                return a[i] < b[i] ? -1 : 1;
        }

        return Math.Sign(a.Length - b.Length);
    }
}
