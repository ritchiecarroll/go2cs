// SliceElementViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace go;

/// <summary>
/// A slice variable read as a slice of elements of another size, <c>*(*[]byte)(unsafe.Pointer(&amp;runes))</c>
/// (SliceElementViewBox). The behavioral row UnsafeSliceOfOtherSize has the shapes beside Go; the refusals are here.
/// </summary>
[TestClass]
public class SliceElementViewTests
{
    private static ж<slice<int>> Runes(params int[] runes) => new StandardBox<slice<int>>(new slice<int>(runes));

    private static string Refusal(Action action) => Assert.ThrowsException<PanicException>(action).Message;

    [TestMethod]
    public void TheBytesAreTheArraysOwnAndTheWayBackIsTheSameSlice()
    {
        ж<slice<int>> runes = Runes(0xE4, 'b', 0x20AC);
        slice<byte> bytes = ~runes.Reinterpret<slice<int>, slice<byte>>();

        Assert.AreEqual((nint)3, len(bytes));
        CollectionAssert.AreEqual(new byte[] { 0xE4, 0, 0 }, bytes.ToSpan().ToArray());
        bytes[1] = 1;
        Assert.AreEqual(0x1E4, runes.Value[0]);

        ж<slice<byte>> cut = new StandardBox<slice<byte>>(bytes[..2]);
        slice<int> back = ~cut.Reinterpret<slice<byte>, slice<int>>();
        CollectionAssert.AreEqual(new[] { 0x1E4, (int)'b' }, back.ToSpan().ToArray());
        Assert.AreSame(runes.Value.m_array, back.m_array);
    }

    [TestMethod]
    public void EveryStoreAndEveryUseThatMayBeOneIsRefused()
    {
        ж<slice<int>> runes = Runes(1, 2, 3);
        ж<slice<byte>> pointer = runes.Reinterpret<slice<int>, slice<byte>>();

        StringAssert.Contains(Refusal(() => pointer.ValueSlot = new slice<byte>(new byte[8])), "whose elements have another size");
        StringAssert.Contains(Refusal(() => _ = pointer.ValueSlot), "a store through it is not supported");
        StringAssert.Contains(Refusal(() => { ref slice<byte> p = ref pointer.DerefOrNull(); p = default; }), "whose elements have another size");
        Assert.AreEqual((nint)3, len(runes.Value));
    }

    [TestMethod]
    public void AnArrayThatDoesNotHoldTheElementsIsRefused()
    {
        // Bytes as runes: Go reads four bytes for each element, past the array's end.
        ж<slice<byte>> bytes = new StandardBox<slice<byte>>(new slice<byte>(new byte[16]));
        StringAssert.Contains(Refusal(() => _ = ~bytes.Reinterpret<slice<byte>, slice<int>>()), "its array does not hold whole ones");

        // runes[1:] with a cap of 7 bytes from byte 4 of an array of 8 elements.
        ж<slice<int>> tail = new StandardBox<slice<int>>(new slice<int>(new int[8])[1..]);
        StringAssert.Contains(Refusal(() => _ = ~tail.Reinterpret<slice<int>, slice<byte>>()), "at its place");

        // A cut of a wider array's bytes that starts inside an element.
        ж<slice<byte>> inside = new StandardBox<slice<byte>>((~Runes(1, 2, 3, 4).Reinterpret<slice<int>, slice<byte>>())[2..3]);
        StringAssert.Contains(Refusal(() => _ = ~inside.Reinterpret<slice<byte>, slice<int>>()), "at its place");
    }

    [TestMethod]
    public void TheArraysRealElementsDecideNotTheStaticType()
    {
        // The array was made of shorts. As bytes they are read, and as ints not, however the variable is typed.
        ж<slice<short>> shorts = new StandardBox<slice<short>>(new slice<short>(new short[] { 1, 2, 3, 4 }));
        ж<slice<byte>> bytes = new StandardBox<slice<byte>>(~shorts.Reinterpret<slice<short>, slice<byte>>());

        Assert.AreEqual((nint)4, len(~bytes.Reinterpret<slice<byte>, slice<short>>()));
        StringAssert.Contains(Refusal(() => _ = ~bytes.Reinterpret<slice<byte>, slice<int>>()), "its array does not hold whole ones");
    }

    [TestMethod]
    public void NilStaysNilAndThePointerIsTheVariables()
    {
        ж<slice<int>> none = new StandardBox<slice<int>>(default(slice<int>));
        Assert.IsTrue((~none.Reinterpret<slice<int>, slice<byte>>()).IsNil);

        ж<slice<int>> runes = Runes(1, 2);
        ж<slice<byte>> pointer = runes.Reinterpret<slice<int>, slice<byte>>();
        Assert.IsTrue(pointer == runes.Reinterpret<slice<int>, slice<byte>>());
        Assert.IsFalse(pointer == none.Reinterpret<slice<int>, slice<byte>>());
        Assert.AreEqual((nuint)(uintptr)runes, (nuint)(uintptr)pointer);
        Assert.AreSame(runes, pointer.Reinterpret<slice<byte>, slice<int>>());
        Assert.AreSame(runes, @unsafe_package.Pointer.To<slice<int>>(@unsafe_package.Pointer.FromPinnedBox(pointer)));
        Assert.AreEqual((nint)2, len(~@unsafe_package.Pointer.To<slice<byte>>(@unsafe_package.Pointer.FromPinnedBox(runes))));
    }
}
