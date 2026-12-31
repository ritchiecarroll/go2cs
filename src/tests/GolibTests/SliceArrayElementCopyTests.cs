// SliceArrayElementCopyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// Every golib path that moves the elements of a slice copies an array element's VALUE, as Go's copy and append do:
/// after the move the two sides share no inner array, so a write to one is never seen by the other.
/// </summary>
/// <remarks>
/// <para>
/// An array element is a struct over its own storage, and the moves were span copies, which carried that storage
/// along: <c>copy(dst, src)</c> then <c>src[0][1] = 9</c> changed <c>dst</c> too. The behavioral fixture
/// SliceArrayElementCopies holds the paths converted Go reaches by name; these arms hold the paths it reaches only
/// through an interface, a variadic pack, reflect or a stack buffer, and the cost of the copies.
/// </para>
/// </remarks>
[TestClass]
public class SliceArrayElementCopyTests
{
    [ClassInitialize]
    public static void EnableCounting(TestContext _) => AllocationCounter.Enable();

    // [][2]int{{1, 2}, {3, 4}}, cap = len.
    private static slice<array<nint>> Pairs() =>
        new array<nint>[] { new nint[] { 1, 2 }.array(), new nint[] { 3, 4 }.array() }.slice();

    private static slice<array<nint>> ZeroPairs(int length)
    {
        slice<array<nint>> s = new(length);

        for (int i = 0; i < length; i++)
            s[i] = new array<nint>(2);

        return s;
    }

    private static void AssertPairs(slice<array<nint>> s, string what)
    {
        Assert.AreEqual((nint)2, s[0][1], $"{what}: element 0 kept its own value");
        Assert.AreEqual((nint)3, s[1][0], $"{what}: element 1 kept its own value");
    }

    // Writes through both of the source's elements, in place as converted Go writes them.
    private static void Scribble(slice<array<nint>> s)
    {
        s[0][1] = 9;
        s[1][0] = 9;
    }

    [TestMethod]
    public void CopyBetweenSliceInterfacesCopiesEachElement()
    {
        slice<array<nint>> src = Pairs();
        slice<array<nint>> dst = ZeroPairs(2);

        Assert.AreEqual((nint)2, copy((ISlice<array<nint>>)dst, (ISlice<array<nint>>)src));
        Scribble(src);
        AssertPairs(dst, "copy(ISlice, ISlice)");
    }

    [TestMethod]
    public void CopyFromASliceInterfaceCopiesEachElement()
    {
        slice<array<nint>> src = Pairs();
        slice<array<nint>> dst = ZeroPairs(2);

        copy(dst, (ISlice<array<nint>>)src);
        Scribble(src);
        AssertPairs(dst, "copy(slice, ISlice)");
    }

    // copy writes INTO the destination's elements: storage taken from one beforehand sees the copied values.
    [TestMethod]
    public void CopyWritesIntoTheDestinationElementsOwnStorage()
    {
        slice<array<nint>> dst = ZeroPairs(2);
        slice<nint> view = dst[0][..];

        copy(dst, Pairs());

        Assert.AreEqual((nint)1, view[0], "a slice of a destination element, taken before the copy");
        Assert.AreEqual((nint)2, view[1], "a slice of a destination element, taken before the copy");
    }

    [TestMethod]
    public void CopyFromAVariadicPackCopiesEachElement()
    {
        slice<array<nint>> src = Pairs();
        array<nint>[] pack = [src[0], src[1]];
        slice<array<nint>> dst = ZeroPairs(2);

        copy(dst, pack.AsSpan().sslice());
        pack[0][1] = 9;
        pack[1][0] = 9;
        AssertPairs(dst, "copy(slice, sslice)");
    }

    [TestMethod]
    public void AppendOfAVariadicPackCopiesEachElement()
    {
        slice<array<nint>> src = Pairs();
        array<nint>[] pack = [src[0], src[1]];

        slice<array<nint>> appended = appendꓸꓸꓸ(default(slice<array<nint>>), pack.AsSpan().sslice());
        pack[0][1] = 9;
        pack[1][0] = 9;
        AssertPairs(appended, "append(nil, pack...)");
    }

    // Go's reflect_growslice keeps what lies between the length and the capacity, which append drops.
    [TestMethod]
    public void ReflectGrowKeepsTheSpareElements()
    {
        var grown = (slice<int>)GoReflect.GrowSlice(new slice<int>([1, 2, 3])[..1], typeof(int), 5)!;
        CollectionAssert.AreEqual(new[] { 1, 2, 3, 0, 0, 0 }, grown[..6].ToSpan().ToArray());

        slice<array<nint>> rows = new([new array<nint>([1, 2]), new array<nint>([3, 4])]);
        var grownRows = (slice<array<nint>>)GoReflect.GrowSlice(rows[..0], typeof(array<nint>), 3)!;
        Assert.AreEqual((nint)4, grownRows[..3][1][1]);
        Assert.AreEqual((nint)2, grownRows[..3][2].Length);

        rows[1][1] = 40;
        Assert.AreEqual((nint)4, grownRows[..3][1][1], "the grown slice has elements of its own");
    }

    [TestMethod]
    public void ReflectGrowCopiesTheMovedElements()
    {
        slice<array<nint>> old = Pairs();
        slice<array<nint>> grown = (slice<array<nint>>)GoReflect.GrowSlice(old, typeof(array<nint>), 1)!;

        Assert.IsTrue(cap(grown) > cap(old), "the grow reallocated");
        Scribble(old);
        AssertPairs(grown, "reflect.Value.Grow");
    }

    [TestMethod]
    public void AppendOfZeroesCopiesTheMovedElements()
    {
        slice<array<nint>> old = Pairs();
        slice<array<nint>> grown = appendꓸꓸꓸ(old, makeꓸꓸꓸ<array<nint>>(1));

        Scribble(old);
        AssertPairs(grown, "append(s, make([][2]int, 1)...)");
    }

    // runtime.growsliceBuf: a growth that fits the stack buffer moves the old elements into it.
    [TestMethod]
    public void AStackBufferGrowthCopiesTheOldElements()
    {
        slice<array<nint>> old = new array<nint>[] { new nint[] { 1, 2 }.array() }.slice();
        var bufᴷ = new stackAppend<array<nint>>(moves: true, capacityUsed: true);

        slice<array<nint>> grown = append(bufᴷ, old, new nint[] { 3, 4 }.array());

        Assert.AreEqual((nint)2, len(grown));
        old[0][1] = 9;
        Assert.AreEqual((nint)2, grown[0][1], "the buffer's element kept its own value");
    }

    [TestMethod]
    public void SliceToArrayConversionCopiesEachElement()
    {
        slice<array<nint>> src = Pairs();
        array<array<nint>> converted = new(src, 2);
        array<array<nint>> implicitly = src;

        Scribble(src);
        Assert.AreEqual((nint)2, converted[0][1], "[2][2]int(s)");
        Assert.AreEqual((nint)3, converted[1][0], "[2][2]int(s)");
        Assert.AreEqual((nint)2, implicitly[0][1], "the implicit slice-to-array conversion");
    }

    // An append within capacity writes INTO the slot (Go stores the elements into the shared backing), so storage taken
    // from the slot's old element beforehand sees the new one, and still sees every write after it.
    [TestMethod]
    public void AppendWithinCapacityWritesIntoTheSlotsOwnStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> view = rows[1][..];

        rows = append(rows[..1], new nint[] { 5, 6 }.array());
        Assert.AreEqual((nint)5, view[0], "a slice of the slot's element, taken before the append");
        Assert.AreEqual((nint)6, view[1], "a slice of the slot's element, taken before the append");

        view[0] = 9;
        Assert.AreEqual((nint)9, rows[1][0], "a write through that slice reaches the element");
    }

    [TestMethod]
    public void AppendOfSeveralWithinCapacityWritesIntoEachSlotsOwnStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> first = rows[0][..], second = rows[1][..];

        rows = append(rows[..0], new nint[] { 5, 6 }.array(), new nint[] { 7, 8 }.array());
        Assert.AreEqual((nint)6, first[1], "slot 0");
        Assert.AreEqual((nint)7, second[0], "slot 1");

        first[0] = 9;
        Assert.AreEqual((nint)9, rows[0][0], "a write through the slice reaches the element");
    }

    // The buffered append's within-capacity arms end in the same core.
    [TestMethod]
    public void AppendThroughAStackBufferWritesIntoTheSlotsOwnStorage()
    {
        var bufᴷ = new stackAppend<array<nint>>(moves: true, capacityUsed: true);
        slice<array<nint>> rows = append(bufᴷ, default(slice<array<nint>>), new nint[] { 1, 2 }.array());
        slice<nint> view = rows[0][..];

        rows = append(bufᴷ, rows[..0], new nint[] { 5, 6 }.array());
        Assert.AreEqual((nint)5, view[0], "a slice of the buffer's element, taken before the append");
    }

    // The appended element is a value of its own already, so a slot that holds no storage takes it as it is: one
    // element that owns an array costs nothing more within capacity than it did.
    [TestMethod]
    public void AppendIntoASlotWithNoStorageCopiesNothing()
    {
        slice<array<nint>> rows = new(0, 4);
        array<nint> extra = new nint[] { 5, 6 }.array();

        Assert.AreEqual(0L, Charge(() => append(rows, extra)), "append into spare capacity that was never filled");
    }

    [TestMethod]
    public void ClearWritesIntoTheElementsOwnStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> view = rows[1][..];

        clear(rows);
        Assert.AreEqual((nint)0, view[0], "a slice of an element, taken before the clear");
        Assert.AreEqual((nint)0, view[1], "a slice of an element, taken before the clear");

        view[0] = 7;
        Assert.AreEqual((nint)7, rows[1][0], "a write through that slice reaches the element");
        Assert.AreEqual((nint)0, rows[0][0], "and no other element");
        Assert.AreEqual((nint)2, rows[0].Length, "a cleared element keeps its length");
    }

    // sort.Slice's and reflect.Swapper's swap: Go exchanges the two elements' bytes, so storage taken from one
    // beforehand names what the swap put there.
    [TestMethod]
    public void ReflectSwapExchangesTheElementsInTheirOwnStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> v0 = rows[0][..], v1 = rows[1][..];

        Assert.IsTrue(((IGoReflectSlice)rows).ReflectSwap(0, 1), "the slice swaps its own elements");
        Assert.AreEqual((nint)3, rows[0][0], "element 0 after the swap");
        Assert.AreEqual((nint)2, rows[1][1], "element 1 after the swap");
        Assert.AreEqual((nint)3, v0[0], "a slice of element 0, taken before the swap");
        Assert.AreEqual((nint)2, v1[1], "a slice of element 1, taken before the swap");

        v0[0] = 9;
        Assert.AreEqual((nint)9, rows[0][0], "a write through that slice reaches element 0");
        Assert.AreEqual((nint)1, rows[1][0], "and not element 1");

        Assert.IsTrue(((IGoReflectSlice)rows).ReflectSwap(1, 1));
        Assert.AreEqual((nint)1, rows[1][0], "an element swapped with itself");

        slice<nint> ints = new nint[] { 1, 2 }.slice();
        Assert.IsTrue(((IGoReflectSlice)ints).ReflectSwap(0, 1));
        Assert.AreEqual((nint)2, ints[0], "any other element type exchanges its values");
    }

    [TestMethod]
    public void ReflectClearZeroesEachElementInItsOwnStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> v1 = rows[1][..];

        Assert.IsTrue(((IGoReflectSlice)rows).ReflectClear(), "the slice clears its own elements");
        Assert.AreEqual((nint)2, rows[0].Length, "a cleared element keeps its length");

        v1[0] = 7;
        Assert.AreEqual((nint)7, rows[1][0], "a write through a slice taken before the clear reaches the element");
        Assert.AreEqual((nint)0, rows[0][0], "and no other: the elements share no zero value");
    }

    // The cost, stated: a growth copies each moved element that owns an array, and builds one zero for each spare slot
    // (one counted malloc each, where Go's memmove and memclr have none); copy into existing elements and every other
    // element type cost what they did.
    [TestMethod]
    public void TheCopiesCostOneMallocPerMovedArrayElementAndNothingElse()
    {
        slice<array<nint>> full = Pairs();
        array<nint> extra = new nint[] { 5, 6 }.array();
        slice<array<nint>> grown = append(full, extra);
        Assert.AreEqual(1L + 2L + (cap(grown) - len(grown)), Charge(() => append(full, extra)),
            "growth of [][2]int by one element: the new backing, one copy per moved element, one zero per spare slot");

        slice<array<nint>> dst = ZeroPairs(2);
        slice<array<nint>> src = Pairs();
        Assert.AreEqual(0L, Charge(() => copy(dst, src)), "copy into existing [2]int elements");

        slice<nint> ints = new nint[] { 1, 2 }.slice();
        Assert.AreEqual(1L, Charge(() => append(ints, 3)), "growth of []int: the new backing alone");

        Assert.AreEqual(0L, Charge(() => GoValueAssign.Swap(ref src[0], ref src[1])), "a swap of two [2]int elements exchanges them");
    }

    // A generic body's `s[i], s[j] = s[j], s[i]` and `*p = v`: what was taken from a location beforehand names what lands there.
    [TestMethod]
    public void AGenericStoreAndSwapKeepEachLocationsStorage()
    {
        slice<array<nint>> rows = Pairs();
        slice<nint> first = rows[0][..], second = rows[1][..];
        nint a = rows[0][0], b = rows[1][0];

        GoValueAssign.Swap(ref rows[0], ref rows[1]);
        Assert.AreEqual((b, a), (rows[0][0], rows[1][0]), "the rows change places");
        Assert.AreEqual((b, a), (first[0], second[0]), "and each slice names the row that is there now");

        GoValueAssign.Swap(ref rows[0], ref rows[0]);
        Assert.AreEqual(b, first[0], "a swap with itself changes nothing");

        GoValueAssign.CopyInto(ref rows[0], new nint[] { 7, 8 }.array());
        Assert.AreEqual((nint)7, first[0], "a store writes into the storage that is there");

        // One side has no storage yet, as spare capacity has none: the values change places all the same.
        array<nint> held = new nint[] { 1, 2 }.array(), empty = default;
        GoValueAssign.Swap(ref held, ref empty);
        Assert.AreEqual((nint)1, empty[0]);

        string s = "x", t = "y";
        GoValueAssign.Swap(ref s, ref t);
        Assert.AreEqual(("y", "x"), (s, t), "a type that owns no array storage is exchanged");
    }

    private static long Charge(Action action)
    {
        action();

        long before = AllocationCounter.CurrentThreadCount;
        action();

        return AllocationCounter.CurrentThreadCount - before;
    }
}
