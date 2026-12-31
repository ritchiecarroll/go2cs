// SliceWordPointerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A pointer to a slice's length or capacity (SliceWordBox), made as <c>&amp;h.Len</c> of a header laid over the slice or as
/// <c>(*int)(unsafe.Add(unsafe.Pointer(&amp;b), 8))</c>, and the stores of reflection through a header. Before 2026-12-27 each
/// wrote a copy of the header, and the slice kept its old value. The behavioral row HeaderStoreCommits holds the same forms to
/// Go; these are the arms a program cannot tell apart, and the ones that are refused.
/// </summary>
[TestClass]
public class SliceWordPointerTests
{
    private struct Header
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;

        internal static ref nint ᏑLen(ref Header instance) => ref instance.Len;
        internal static ref nint ᏑCap(ref Header instance) => ref instance.Cap;
    }

    private struct TextHeader
    {
        public @unsafe.Pointer Data;
        public nint Len;

        internal static ref nint ᏑLen(ref TextHeader instance) => ref instance.Len;
    }

    private static ж<slice<nint>> Variable(params nint[] values)
    {
        heap(new slice<nint>(values), out ж<slice<nint>> Ꮡb);
        return Ꮡb;
    }

    private static @unsafe.Pointer Add(ж<slice<nint>> Ꮡb, nint offset) => @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡb), offset);

    [TestMethod]
    public void AStoreThroughTheAddressOfALengthIsOneToTheSlice()
    {
        ж<slice<nint>> Ꮡb = Variable(1, 2, 3);
        ж<Header> h = Ꮡb.Reinterpret<slice<nint>, Header>();
        ж<nint> length = h.of(Header.ᏑLen), capacity = h.of(Header.ᏑCap);

        length.Value = 2;
        capacity.Value--;

        Assert.AreEqual((nint)2, len(Ꮡb.ValueSlot));
        Assert.AreEqual((nint)2, cap(Ꮡb.ValueSlot));
        Assert.AreEqual((nint)2, h.Value.Len, "the header reads the slice as it is now");

        Ꮡb.ValueSlot = new slice<nint>(new nint[7]);
        Assert.AreEqual((nint)7, length.Value, "the pointer names the variable, not the slice it held");
    }

    [TestMethod]
    public void AComputedPointerIsTheSamePointer()
    {
        ж<slice<nint>> Ꮡb = Variable(1, 2, 3);
        ж<Header> h = Ꮡb.Reinterpret<slice<nint>, Header>();
        ж<nint> length = @unsafe.Pointer.To<nint>(Add(Ꮡb, 8)), capacity = @unsafe.Pointer.To<nint>(Add(Ꮡb, 16));

        Assert.IsTrue(length == h.of(Header.ᏑLen));
        Assert.AreEqual(length.GetHashCode(), h.of(Header.ᏑLen).GetHashCode());
        Assert.IsFalse(length == capacity);
        Assert.IsFalse(length == Variable(1, 2, 3).Reinterpret<slice<nint>, Header>().of(Header.ᏑLen), "another variable's length");

        length.Value = 1;
        Assert.AreEqual((nint)1, len(Ꮡb.ValueSlot));
    }

    [TestMethod]
    public void AWrongLengthIsRefusedAtTheUseOfTheSlice()
    {
        ж<slice<nint>> Ꮡb = Variable(1, 2, 3);
        Ꮡb.Reinterpret<slice<nint>, Header>().of(Header.ᏑLen).Value = 100;

        // Go reads past the array here; the CLR's own bounds stop it.
        Assert.ThrowsException<System.IndexOutOfRangeException>(() => _ = Ꮡb.ValueSlot[50]);
    }

    [TestMethod]
    public void AHeaderStoredHalfThroughAPointerIsRefusedByName()
    {
        // `p := &h.Len; h.Cap = 9; *p = 2`: a Cap past the array is held until the header is whole, and the slice cannot say
        // whether its new length completes the header or replaces it.
        ж<slice<nint>> Ꮡb = Variable(1, 2, 3);
        ж<Header> h = Ꮡb.Reinterpret<slice<nint>, Header>();
        ж<nint> length = h.of(Header.ᏑLen);

        h.Value.Cap = 9;
        h.OnHeaderStore();
        length.Value = 2;

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = h.Value.Len).Message, "half stored through the header");
        Assert.AreEqual((nint)2, h.Value.Len, "and the header follows the slice again");
    }

    [TestMethod]
    public void ReflectionStoresThroughAHeaderCommit()
    {
        ж<slice<nint>> Ꮡb = Variable(1, 2, 3);
        ж<Header> h = Ꮡb.Reinterpret<slice<nint>, Header>();
        Header shorter = h.Value;
        shorter.Len = 1;

        ((IGoReflectBox)h).WriteBoxSlot(shorter);
        Assert.AreEqual((nint)1, len(Ꮡb.ValueSlot));

        heap((@string)"hello", out ж<@string> Ꮡs);
        ((IGoReflectBox)Ꮡs.Reinterpret<@string, TextHeader>().of(TextHeader.ᏑLen)).WriteBoxSlot((nint)4);
        Assert.AreEqual("hell", Ꮡs.Value.ToString());
    }
}
