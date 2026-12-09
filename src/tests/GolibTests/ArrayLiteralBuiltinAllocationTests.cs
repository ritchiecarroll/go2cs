// ArrayLiteralBuiltinAllocationTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// Guards allocation parity between the two spellings of a Go array literal: the converter's
/// <c>array&lt;nint&gt;([1, 2, 3])</c> (Tour visual-parity item 4) and the <c>new nint[]{1, 2, 3}.array()</c>
/// projection it replaced.
/// </summary>
/// <remarks>
/// <see cref="builtin.array{T}(T[])"/> must keep the collection expression's fresh array as the result's
/// backing, with no second copy, so a literal evaluated in a loop allocates exactly what the projection did.
/// <c>GC.GetAllocatedBytesForCurrentThread</c> is the meter behind <c>runtime.ReadMemStats</c>'s
/// <c>TotalAlloc</c>. The short form, <see cref="builtin.array{T}(nint, T[])"/>, pads as
/// <c>.array(length)</c> does, and is held to the same parity. A deliberate copy in the full-length builtin
/// turns <see cref="FullLengthLiteralAllocatesWhatTheProjectionDid"/> red.
/// <para>
/// Each side is the least of <see cref="Windows"/> equal windows of <see cref="LoopCount"/> literals after the
/// warm-up, and the two are compared for equality. Any cost that lands in every window fails the equality, however
/// small; a per-literal one moves each window by <see cref="LoopCount"/> times its size. A one-time event cannot land
/// in all five. What the minimum gives up is a cost that lands in some windows but not all: a one-time allocation
/// after the warm-up, or amortized growth whose period is longer than <see cref="LoopCount"/> literals. A single
/// window would have read either one; the minimum does not. A single window once read 24 B over on the short
/// builtin in a full Release run and never reproduced in isolation, neither with tier-up forced inside the window
/// nor with the thread's allocations shifted before it; the mechanism is unmeasured.
/// </para>
/// </remarks>
[TestClass]
public class ArrayLiteralBuiltinAllocationTests
{
    private const int LoopCount = 1000;
    private const int Windows = 5;

    [MethodImpl(MethodImplOptions.AggressiveOptimization)]
    private static long MeasureProjection()
    {
        for (int warm = 0; warm < 32; warm++)
            AllocationProbe.Escape(new nint[] { 1, 2, 3 }.array());

        long least = long.MaxValue;

        for (int window = 0; window < Windows; window++)
        {
            long before = GC.GetAllocatedBytesForCurrentThread();

            for (int i = 0; i < LoopCount; i++)
                AllocationProbe.Escape(new nint[] { 1, 2, 3 }.array());

            least = Math.Min(least, GC.GetAllocatedBytesForCurrentThread() - before);
        }

        return least;
    }

    [MethodImpl(MethodImplOptions.AggressiveOptimization)]
    private static long MeasureBuiltin()
    {
        for (int warm = 0; warm < 32; warm++)
            AllocationProbe.Escape(builtin.array<nint>([1, 2, 3]));

        long least = long.MaxValue;

        for (int window = 0; window < Windows; window++)
        {
            long before = GC.GetAllocatedBytesForCurrentThread();

            for (int i = 0; i < LoopCount; i++)
                AllocationProbe.Escape(builtin.array<nint>([1, 2, 3]));

            least = Math.Min(least, GC.GetAllocatedBytesForCurrentThread() - before);
        }

        return least;
    }

    [MethodImpl(MethodImplOptions.AggressiveOptimization)]
    private static long MeasureShortProjection()
    {
        for (int warm = 0; warm < 32; warm++)
            AllocationProbe.Escape(new byte[] { 1, 2 }.array(8));

        long least = long.MaxValue;

        for (int window = 0; window < Windows; window++)
        {
            long before = GC.GetAllocatedBytesForCurrentThread();

            for (int i = 0; i < LoopCount; i++)
                AllocationProbe.Escape(new byte[] { 1, 2 }.array(8));

            least = Math.Min(least, GC.GetAllocatedBytesForCurrentThread() - before);
        }

        return least;
    }

    [MethodImpl(MethodImplOptions.AggressiveOptimization)]
    private static long MeasureShortBuiltin()
    {
        for (int warm = 0; warm < 32; warm++)
            AllocationProbe.Escape(builtin.array<byte>(8, [1, 2]));

        long least = long.MaxValue;

        for (int window = 0; window < Windows; window++)
        {
            long before = GC.GetAllocatedBytesForCurrentThread();

            for (int i = 0; i < LoopCount; i++)
                AllocationProbe.Escape(builtin.array<byte>(8, [1, 2]));

            least = Math.Min(least, GC.GetAllocatedBytesForCurrentThread() - before);
        }

        return least;
    }

    [TestMethod]
    public void FullLengthLiteralAllocatesWhatTheProjectionDid()
    {
        long projection = MeasureProjection();
        long builtinForm = MeasureBuiltin();

        // Self-control: the meter sees the literal's own array, so an equal pair is not two blind zeros.
        Assert.IsTrue(projection >= LoopCount * 3 * IntPtr.Size, $"the projection read {projection} B: the meter is blind");
        Assert.AreEqual(projection, builtinForm, $"array<nint>([1, 2, 3]) allocated {builtinForm} B against the projection's {projection} B over {LoopCount} literals, the least of {Windows} windows");
    }

    [TestMethod]
    public void ShortLiteralAllocatesWhatTheProjectionDid()
    {
        long projection = MeasureShortProjection();
        long builtinForm = MeasureShortBuiltin();

        Assert.IsTrue(projection >= LoopCount * 8, $"the short projection read {projection} B: the meter is blind");
        Assert.AreEqual(projection, builtinForm, $"array<byte>(8, [1, 2]) allocated {builtinForm} B against the projection's {projection} B over {LoopCount} literals, the least of {Windows} windows");
    }

    [TestMethod]
    public void TheBuiltinKeepsTheCollectionArrayAsItsBacking()
    {
        nint[] source = [1, 2, 3];
        array<nint> wrapped = builtin.array<nint>(source);

        source[0] = 9;

        Assert.AreEqual((nint)9, wrapped[0], "array<T>(T[]) copied its source instead of wrapping it");
        Assert.AreEqual((nint)3, builtin.len(wrapped));
    }
}
