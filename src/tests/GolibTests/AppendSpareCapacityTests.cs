// AppendSpareCapacityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// The spare capacity an append allocates holds zero values, as Go's does: <c>s = s[:cap(s)]</c> on a grown
/// <c>[][2]int</c> shows whole <c>[2]int</c> zeros, each with storage of its own.
/// </summary>
/// <remarks>
/// <c>default(array&lt;E&gt;)</c> has length 0, because the length is no part of the C# type, so the slots past the
/// appended elements read as <c>[0]int</c>. The behavioral fixture AppendSpareArrayElements holds the paths converted
/// Go reaches by name; these arms hold where the length comes from, and that no other element type is touched.
/// </remarks>
[TestClass]
public class AppendSpareCapacityTests
{
    private static array<nint> Pair(nint a, nint b) => new nint[] { a, b }.array();

    private static void AssertWhole(slice<array<nint>> s, nint from, string what)
    {
        slice<array<nint>> all = s[..(int)cap(s)];

        Assert.IsTrue(cap(s) > from, $"{what}: control, there is spare capacity to look at");

        for (nint i = from; i < len(all); i++)
        {
            Assert.AreEqual((nint)2, all[i].Length, $"{what}: length of spare element {i}");
            Assert.AreEqual((nint)0, all[i][1], $"{what}: spare element {i} is zero");
            all[i][1] = 100 + i;
        }

        for (nint i = from; i < len(all); i++)
            Assert.AreEqual(100 + i, all[i][1], $"{what}: spare element {i} has storage of its own");
    }

    [TestMethod]
    public void GrowthFillsTheSpareCapacity()
    {
        // 17 elements of 16 bytes take the 288-byte size class: capacity 18.
        array<nint>[] seventeen = new array<nint>[17];

        for (int i = 0; i < seventeen.Length; i++)
            seventeen[i] = Pair(i, i);

        AssertWhole(append(default(slice<array<nint>>), seventeen), 17, "append(nil, 17 elements)");

        slice<array<nint>> full = new array<nint>[] { Pair(1, 2), Pair(3, 4) }.slice();
        AssertWhole(append(full, Pair(5, 6)), 3, "append(full, c)");
    }

    [TestMethod]
    public void AppendIntoTheSpareCapacityWritesIntoItsZeros()
    {
        slice<array<nint>> s = append(new array<nint>[] { Pair(1, 2), Pair(3, 4) }.slice(), Pair(5, 6));
        slice<nint> view = s[..(int)cap(s)][3][..];

        s = append(s, Pair(7, 8));
        Assert.AreEqual((nint)7, view[0], "a slice of the spare element, taken before the append, sees the new value");

        view[1] = 9;
        Assert.AreEqual((nint)9, s[3][1], "a write through that slice reaches the element");
    }

    // append(s, make([]E, n)...) in a generic body names no length: an element of the slice has it.
    [TestMethod]
    public void AppendOfZeroesTakesTheLengthFromAnElement()
    {
        slice<array<nint>> full = new array<nint>[] { Pair(1, 2), Pair(3, 4) }.slice();
        AssertWhole(appendꓸꓸꓸ(full, makeꓸꓸꓸ<array<nint>>(1)), 2, "growing");

        slice<array<nint>> roomy = new(new[] { Pair(1, 2), default, Pair(3, 4), default }, 0, 1);
        slice<array<nint>> extended = appendꓸꓸꓸ(roomy, makeꓸꓸꓸ<array<nint>>(3));

        for (nint i = 1; i < 4; i++)
        {
            Assert.AreEqual((nint)2, extended[i].Length, $"within capacity: length of element {i}");
            Assert.AreEqual((nint)0, extended[i][0], $"within capacity: element {i} is cleared");
        }
    }

    // An empty slice has no element; make recorded the length on it.
    [TestMethod]
    public void AppendOfZeroesTakesTheLengthFromTheSlicesRecord()
    {
        slice<array<nint>> empty = GoReflect.WithElemDims(new array<nint>[0].slice(), 2);

        AssertWhole(appendꓸꓸꓸ(empty, makeꓸꓸꓸ<array<nint>>(3)), 0, "append(make([][2]int, 0), make([][2]int, 3)...)");
    }

    // Go's 32-byte stack buffer (runtime.growsliceBuf), where a non-escaping append takes it: ten [3]byte.
    [TestMethod]
    public void AStackBuffersSpareCapacityIsFilled()
    {
        var takenᴷ = new stackAppend<array<byte>>();
        slice<array<byte>> taken = append(takenᴷ, default(slice<array<byte>>), new byte[] { 1, 2, 3 }.array());
        AssertBytes(taken, "the append that takes the buffer");

        var movingᴷ = new stackAppend<array<byte>>(moves: true, capacityUsed: true);
        slice<array<byte>> moving = append(movingᴷ, default(slice<array<byte>>), new byte[] { 1, 2, 3 }.array());
        AssertBytes(moving, "a growth inside the buffer");
    }

    // runtime.moveSliceNoCap: the heap copy has the capacity of its size class, zero past the length.
    [TestMethod]
    public void AMoveToTheHeapFillsTheSpareCapacity()
    {
        var bufᴷ = new stackAppend<array<byte>>(moves: true, capacityUsed: false);
        slice<array<byte>> s = append(bufᴷ, default(slice<array<byte>>), new byte[] { 1, 2, 3 }.array());

        AssertBytes(move2heap(bufᴷ, s), "move2heap");
    }

    private static void AssertBytes(slice<array<byte>> s, string what)
    {
        Assert.IsTrue(cap(s) > len(s), $"{what}: control, there is spare capacity to look at");
        Assert.AreEqual((byte)3, s[0][2], $"{what}: the appended element");

        foreach (array<byte> element in s[(int)len(s)..(int)cap(s)])
            Assert.AreEqual((nint)3, element.Length, $"{what}: length of a spare element");
    }

    [TestMethod]
    public void AnOrdinaryElementCostsOnlyTheBacking()
    {
        AllocationCounter.Enable();

        slice<nint> ints = new nint[] { 1, 2 }.slice();
        slice<@string> strings = new @string[] { "a", "b" }.slice();

        Assert.AreEqual(1L, Charge(() => append(ints, 3)), "[]int");
        Assert.AreEqual(1L, Charge(() => append(strings, "c")), "[]string");
        Assert.AreEqual(1L, Charge(() => appendꓸꓸꓸ(ints, makeꓸꓸꓸ<nint>(3))), "append([]int, make([]int, 3)...)");
    }

    private static long Charge(System.Action action)
    {
        action();

        long before = AllocationCounter.CurrentThreadCount;
        action();

        return AllocationCounter.CurrentThreadCount - before;
    }
}
