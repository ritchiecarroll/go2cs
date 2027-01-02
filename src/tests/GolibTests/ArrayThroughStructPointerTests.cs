// ArrayThroughStructPointerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>(*[N]E)(unsafe.Pointer(h))</c> with h a struct laid over part of a slice, <c>(*header)(unsafe.Pointer(&amp;b[8]))</c>. The pointer that
/// h was cast from holds nothing still; the cast holds the slice's own array. The conversion asked only the first and refused.
/// The converted forms are the HeaderReadAsArray behavioral row.
/// </summary>
[TestClass]
public class ArrayThroughStructPointerTests
{
    private struct Header
    {
        public uint Kind, Size;
    }

    private static slice<byte> Numbered(int length)
    {
        slice<byte> bytes = new(length);

        for (int i = 0; i < length; i++)
            bytes[i] = (byte)(i + 1);

        return bytes;
    }

    private static ж<Header> HeaderAt(slice<byte> bytes, int index) => Ꮡ(bytes, index).Reinterpret<byte, Header>();

    // A pointer that is moved, by no bytes too, carries a view of bytes and was right; the pointer itself was refused.
    private static ж<array<E>> ArrayOf<E>(ж<Header> header, long length, nint moved = 0)
    {
        @unsafe.Pointer pointer = @unsafe.Pointer.FromPinnedBox(header);
        return @unsafe.Pointer.ToArray<E>(moved == 0 ? pointer : @unsafe.Add(pointer, moved), length);
    }

    private static void Compact()
    {
        for (int i = 0; i < 4; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    [TestMethod]
    public void TheArrayIsTheSlicesMemory()
    {
        slice<byte> bytes = Numbered(32);
        ж<Header> header = HeaderAt(bytes, 8);
        ж<array<byte>> raw = ArrayOf<byte>(header, 8);

        Assert.AreEqual((byte)9, raw.ElementRef(0));

        raw.ElementRef(7) = 99;
        bytes[8] = 1;

        Assert.AreEqual((byte)99, bytes[15]);
        Assert.AreEqual((byte)99, (byte)(header.Value.Size >> 24));
        Assert.AreEqual((byte)1, raw.ElementRef(0));
    }

    [TestMethod]
    public void TheArrayAloneHoldsTheMemory()
    {
        ж<array<uint>> words = Kept();
        Compact();
        words.ElementRef(1) = 7;
        Compact();

        Assert.AreEqual(0x0C0B0A09u, words.ElementRef(0));
        Assert.AreEqual(7u, words.ElementRef(1));
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static ж<array<uint>> Kept() => ArrayOf<uint>(HeaderAt(Numbered(32), 8), 2);

    [TestMethod]
    public void TheArrayReachesWhereverTheSlicesArrayDoes()
    {
        slice<byte> bytes = Numbered(32);
        ж<Header> header = HeaderAt(bytes, 8);

        Assert.AreEqual((byte)32, ArrayOf<byte>(header, 24).ElementRef(23));
        Assert.AreEqual((byte)1, ArrayOf<byte>(header, 32, moved: -8).ElementRef(0));
        Assert.AreEqual((byte)17, ArrayOf<byte>(header, 8, moved: 8).ElementRef(0));
    }

    // (*[6][4]byte)(unsafe.Pointer(h)): the rows are views of the slice's memory, and so is a row kept.
    [TestMethod]
    public void AnArrayOfArraysIsTheSlicesMemory()
    {
        slice<byte> bytes = Numbered(32);
        ж<array<array<byte>>> rows = RowsOf(HeaderAt(bytes, 8), 6);
        array<byte> last = rows.Value[5];

        Compact();
        rows.Value[0][1] = 77;
        last[3] = 88;
        bytes[12] = 1;

        Assert.AreEqual((byte)77, bytes[9]);
        Assert.AreEqual((byte)88, bytes[31]);
        Assert.AreEqual((byte)1, rows.Value[1][0]);
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => RowsOf(HeaderAt(bytes, 8), 7)).Message, "cannot view");
    }

    private static ж<array<array<byte>>> RowsOf(ж<Header> header, long rows) =>
        @unsafe.Pointer.ToArrayOf<array<byte>>(@unsafe.Pointer.FromPinnedBox(header), rows, 4);

    // What lies past the slice's array is another object of the collector's. Go's rules do not allow the conversion.
    [TestMethod]
    public void AnArrayPastTheSlicesArrayIsRefused()
    {
        ж<Header> header = HeaderAt(Numbered(32), 8);

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => ArrayOf<byte>(header, 25)).Message, "cannot view native memory as");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => ArrayOf<uint>(header, 2, moved: 20)).Message, "cannot view native memory as");
    }
}
