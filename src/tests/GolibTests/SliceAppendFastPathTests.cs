// SliceAppendFastPathTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// The inline arm of <c>slice&lt;T&gt;.Append(in slice&lt;T&gt;, params ReadOnlySpan&lt;T&gt;)</c>: a managed backing with
/// room for the new elements, which Go's <c>append</c> writes in place.
/// </summary>
/// <remarks>
/// <para>
/// The arm writes at the slice's HIGH index (low + len, not len) and keeps low and capacity, so a window over the
/// middle of its array is the case that tells a right arm from a wrong one: a slice with low 0 reads the same either
/// way. The rows here use a window with low 2 and spare room, append one element (the direct store) and three (the
/// span copy), and read the result back through the base array and through a second slice sharing it, as Go's
/// aliasing rule requires.
/// </para>
/// <para>
/// The cases the arm must leave to the full body are pinned beside it: a 3-index capped window detaches, nil and a
/// zero-capacity slice grow, and an empty append returns the same header (nil stays nil). A pack overlapping the
/// destination is copied as Go's memmove copies it.
/// </para>
/// </remarks>
[TestClass]
public class SliceAppendFastPathTests
{
    // [10, 11, 12, 13, 14, 15, 16, 17]
    private static int[] Backing()
    {
        int[] backing = new int[8];

        for (int i = 0; i < backing.Length; i++)
            backing[i] = 10 + i;

        return backing;
    }

    // s := backing[2:4] (len 2, cap 6), the window with a non-zero low and spare room.
    private static slice<int> Window(int[] backing) => new(backing, 2, 4, 8);

    [TestMethod]
    public void OneElementLandsAtTheWindowsHighIndex()
    {
        int[] backing = Backing();
        slice<int> s = Window(backing);
        slice<int> sharer = new(backing, 0, 8);

        slice<int> r = go.slice<int>.Append(s, 100);

        Assert.AreEqual(100, backing[4], "the element is stored at low + len of the window, in the base array");
        Assert.AreEqual(15, backing[5], "nothing past the new element moves");
        Assert.AreEqual(12, backing[2], "the window's own elements stay where they were");
        Assert.AreEqual(100, sharer[4], "a slice sharing the backing sees the write");

        Assert.AreEqual((nint)2, r.Low, "low is kept");
        Assert.AreEqual((nint)3, r.Length, "length grows by one");
        Assert.AreEqual((nint)6, r.Capacity, "capacity is kept");
        Assert.AreEqual(12, r[0]);
        Assert.AreEqual(13, r[1]);
        Assert.AreEqual(100, r[2]);

        Assert.AreEqual((nint)2, s.Length, "the operand's own header is unchanged");

        r[0] = -1;
        Assert.AreEqual(-1, backing[2], "the result shares the base array: it did not detach");
    }

    [TestMethod]
    public void ThreeElementsAreCopiedFromTheWindowsHighIndex()
    {
        int[] backing = Backing();
        slice<int> s = Window(backing);
        slice<int> sharer = new(backing, 0, 8);

        slice<int> r = go.slice<int>.Append(s, 7, 8, 9);

        CollectionAssert.AreEqual(new[] { 10, 11, 12, 13, 7, 8, 9, 17 }, backing, "three elements land at indices 4, 5 and 6");
        Assert.AreEqual(8, sharer[5], "a slice sharing the backing sees the writes");

        Assert.AreEqual((nint)2, r.Low, "low is kept");
        Assert.AreEqual((nint)5, r.Length, "length grows by three");
        Assert.AreEqual((nint)6, r.Capacity, "capacity is kept");
        Assert.AreEqual(9, r[4]);

        r[0] = -1;
        Assert.AreEqual(-1, backing[2], "the result shares the base array: it did not detach");
    }

    [TestMethod]
    public void AppendingUpToTheCapacityStaysInPlace()
    {
        int[] backing = Backing();
        slice<int> s = Window(backing);

        slice<int> r = go.slice<int>.Append(s, 1, 2, 3, 4);

        CollectionAssert.AreEqual(new[] { 10, 11, 12, 13, 1, 2, 3, 4 }, backing, "four elements exactly fill the spare room");
        Assert.AreEqual((nint)6, r.Length);
        Assert.AreEqual((nint)6, r.Capacity);
    }

    [TestMethod]
    public void AnOverlappingPackIsCopiedAsMemmoveCopiesIt()
    {
        // Go: s := backing[0:2]; append(s, backing[1:4]...) reads 11, 12, 13 and writes them at indices 2, 3, 4.
        int[] backing = Backing();
        slice<int> s = new(backing, 0, 2, 8);

        slice<int> r = go.slice<int>.Append(s, new ReadOnlySpan<int>(backing, 1, 3));

        CollectionAssert.AreEqual(new[] { 10, 11, 11, 12, 13, 15, 16, 17 }, backing);
        Assert.AreEqual((nint)5, r.Length);

        // One element read from the slot it is written to: Go reads elems[0] and then stores it.
        int[] single = Backing();
        slice<int> t = new(single, 0, 2, 8);

        slice<int> u = go.slice<int>.Append(t, new ReadOnlySpan<int>(single, 2, 1));

        Assert.AreEqual(12, single[2]);
        Assert.AreEqual((nint)3, u.Length);
    }

    [TestMethod]
    public void ACappedWindowDetaches()
    {
        // Go: s := backing[0:2:2]; append(s, 5) has no room and copies into a new array.
        int[] backing = Backing();
        slice<int> s = new(backing, 0, 2, 2);

        slice<int> r = go.slice<int>.Append(s, 5);

        Assert.AreEqual(12, backing[2], "the base array is not written past the capped window");
        Assert.AreEqual((nint)3, r.Length);
        Assert.AreEqual(5, r[2]);

        r[0] = -1;
        Assert.AreEqual(10, backing[0], "the result owns a new array");
    }

    [TestMethod]
    public void NilAndZeroCapacitySlicesGrow()
    {
        slice<int> nilSlice = default;
        slice<int> fromNil = go.slice<int>.Append(nilSlice, 1);

        Assert.IsFalse(fromNil.IsNil);
        Assert.AreEqual((nint)1, fromNil.Length);
        Assert.AreEqual(1, fromNil[0]);

        slice<int> empty = new(0, 0);
        slice<int> fromEmpty = go.slice<int>.Append(empty, 1, 2);

        Assert.AreEqual((nint)2, fromEmpty.Length);
        Assert.AreEqual(2, fromEmpty[1]);
    }

    [TestMethod]
    public void AnEmptyAppendReturnsTheSameHeader()
    {
        int[] backing = Backing();
        slice<int> s = Window(backing);

        slice<int> r = go.slice<int>.Append(s, ReadOnlySpan<int>.Empty);

        Assert.AreEqual(s.Low, r.Low);
        Assert.AreEqual(s.Length, r.Length);
        Assert.AreEqual(s.Capacity, r.Capacity);
        CollectionAssert.AreEqual(Backing(), backing, "nothing is written");

        r[0] = -1;
        Assert.AreEqual(-1, backing[2], "the same backing comes back");

        slice<int> nilSlice = default;
        Assert.IsTrue(go.slice<int>.Append(nilSlice, ReadOnlySpan<int>.Empty).IsNil, "nil stays nil");
    }
}
