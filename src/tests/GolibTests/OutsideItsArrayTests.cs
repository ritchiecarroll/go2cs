// OutsideItsArrayTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A pointer that arithmetic moved outside the Go array or variable it was made from (NativeExtent.cs): legal to have, to
/// compare and to move back, and refused by name when it is read or written.
/// </summary>
/// <remarks>
/// In Go the field after an array is the next word. Here the array is an object of its own, so the read answered whatever came
/// after it on the heap, and the write damaged it, in silence.
/// </remarks>
[TestClass]
public class OutsideItsArrayTests
{
    private struct record
    {
        internal byte tag;
        internal array<nint> arr;
        internal nint n;

        internal static ref array<nint> Ꮡarr(ref record instance) => ref instance.arr;
        internal static ref nint Ꮡn(ref record instance) => ref instance.n;
    }

    private struct header
    {
        internal uint first;
        internal uint second;

        internal static ref uint Ꮡsecond(ref header instance) => ref instance.second;
    }

    private const string Outside = "that pointer arithmetic moved outside the Go array or variable it was made from cannot be read or written";

    private static ж<T> Moved<TFrom, T>(ж<TFrom> p, nint by) => @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), by));

    private static void Refused<T>(ж<T> p, string text = Outside)
    {
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = p.Value).Message, text);
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => p.Value = default!).Message, text);
    }

    [TestMethod]
    public void OutsideEachKindOfStorageItIsRefused()
    {
        ж<record> t = new StandardBox<record>(new record { arr = new array<nint>(4), n = 9 });
        ж<array<nint>> field = t.of(record.Ꮡarr);
        ref array<nint> variable = ref heap(new array<nint>(4), out ж<array<nint>> Ꮡvariable);
        slice<nint> s = new nint[] { 1, 2, 3, 4 };
        @string text = "abcdef";

        Refused(Moved<nint, nint>(field.at<nint>(3), 8));
        Refused(Moved<nint, nint>(field.at<nint>(0), -8));
        Refused(Moved<array<nint>, nint>(field, 32));
        Refused(Moved<nint, nint>(Ꮡvariable.at<nint>(3), 8));
        Refused(Moved<nint, byte>(Ꮡ(s, 0), -1));
        Refused(Moved<nint, nint>(Ꮡ(s, 0), 32));
        Refused(Moved<nint, nint>(Ꮡ(s, 0), 1 << 20));
        Refused(Moved<byte, ulong>(@unsafe.StringData(text), 1 << 20));
        Assert.AreEqual((nint)0, variable[0]);
        Assert.AreEqual((nint)9, t.Value.n);
    }

    // A field of a struct that holds references: the struct is not pinned by its own box, and its fields are in the CLR's order.
    [TestMethod]
    public void FromAFieldBesideAReferenceItEndsWithTheField()
    {
        ж<record> t = new StandardBox<record>(new record { arr = new array<nint>(4), n = 9 });
        ж<nint> n = t.of(record.Ꮡn);

        Refused(Moved<nint, nint>(n, -8));
        Refused(Moved<nint, nint>(n, 8));
        Refused(Moved<nint, nint>(n, 4), "made from a pointer to a field cannot be read or written outside the field");

        ж<nint> same = Moved<nint, nint>(n, 0);
        same.Value = 10;
        Assert.AreEqual((nint)10, t.Value.n);
        Assert.IsTrue(same == n);
        Assert.AreEqual(n.GetHashCode(), same.GetHashCode());
        Assert.IsTrue(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(n), 0) == @unsafe.Pointer.FromPinnedBox(n));
        Assert.AreEqual((ushort)10, Moved<nint, ushort>(n, 0).Value);
    }

    private struct pair
    {
        internal @string name;
        internal nint a, b;

        internal static ref nint Ꮡa(ref pair instance) => ref instance.a;
        internal static ref nint Ꮡb(ref pair instance) => ref instance.b;
    }

    // Where the struct's layout in Go is known, the pointer moved off the field is the field that Go has there. It was the first
    // field again for a while, in silence, where the two have one type (issue 72).
    [TestMethod]
    public void FromAFieldBesideAReferenceItReachesTheNextField()
    {
        ж<pair> t = new StandardBox<pair>(new pair { name = "s", a = 1, b = 2 });
        ж<nint> a = t.of(pair.Ꮡa), b = t.of(pair.Ꮡb);

        Assert.AreEqual((nint)2, Moved<nint, nint>(a, 8).Value);
        Assert.AreEqual((nint)1, Moved<nint, nint>(b, -8).Value);
        Moved<nint, nint>(b, -8).Value = 7;
        Assert.AreEqual((nint)7, t.Value.a);
        Assert.IsTrue(Moved<nint, nint>(a, 8) == b);

        Assert.AreEqual((nint)2 << 32, Moved<nint, nint>(a, 4).Value); // half of each, as in Go

        foreach (int by in new[] { -16, -8, 12, 16, 24 })
            Assert.ThrowsException<PanicException>(() => Moved<nint, nint>(a, by).Value, by.ToString());

        Refused(Moved<nint, nint>(b, 8)); // the end of the struct: a pointer a loop compares with, which only a load refuses
    }

    // A view whose bytes cross the end, and the words of the atomics.
    [TestMethod]
    public void AViewThatCrossesTheEndIsRefused()
    {
        slice<int> s = new[] { 1, 2, 3, 4 };

        Assert.AreEqual(0x0000000400000003L, Moved<int, long>(Ꮡ(s, 0), 8).Value);
        Refused(Moved<int, long>(Ꮡ(s, 0), 12));
        Refused(Moved<int, int>(Ꮡ(s, 0), 13));
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => Moved<int, long>(Ꮡ(s, 0), 12).ExchangePointerWord(1)).Message, Outside);
        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(Moved<int, int>(Ꮡ(s, 0), 8), 3));
        Assert.AreEqual(4, @unsafe.Slice(Moved<int, int>(Ꮡ(s, 0), 8), 2)[1]);
    }

    // `h := (*header)(unsafe.Pointer(&b[off]))` near the end of a buffer: the fields that are there are read, as in Go.
    [TestMethod]
    public void AStructOverAShortBufferHasTheFieldsThatAreThere()
    {
        slice<byte> b = new byte[] { 0, 0, 0, 0, 1, 0, 0, 0 };
        ж<header> h = Moved<byte, header>(Ꮡ(b, 0), 4);

        Assert.AreEqual(1u, h.Value.first);
        Refused(h.of(header.Ꮡsecond));
        Refused(Moved<byte, header>(Ꮡ(b, 0), 8));
    }

    [TestMethod]
    public void ThePointerItselfIsLegal()
    {
        slice<nint> s = new nint[] { 1, 2, 3, 4 };
        @unsafe.Pointer start = @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), end = @unsafe.Add(start, 32), far = @unsafe.Add(end, 4000);

        nint sum = 0;

        for (@unsafe.Pointer p = start; p != end; p = @unsafe.Add(p, 8))
            sum += @unsafe.Pointer.To<nint>(p).Value;

        Assert.AreEqual((nint)10, sum);
        Assert.AreEqual((nuint)4000, (nuint)((uintptr)far).Value - (nuint)((uintptr)end).Value);
        Assert.AreEqual((nint)4, @unsafe.Pointer.To<nint>(@unsafe.Add(far, -4008)).Value);
        Assert.IsTrue(@unsafe.Pointer.To<nint>(@unsafe.Add(far, -4008)) == Ꮡ(s, 3));

        // Within the capacity, past the length.
        Assert.AreEqual((nint)4, Moved<nint, nint>(Ꮡ(s[..2], 0), 24).Value);
        GC.KeepAlive(s);
    }

    // C memory has no end that is known here, and a number is the program's own arithmetic.
    [TestMethod]
    public void CMemoryAndNumbersAreNotBound()
    {
        nint block = Marshal.AllocHGlobal(64);

        try
        {
            Moved<byte, int>(new NativeBox<byte>((nuint)block), 60).Value = 7;
            Assert.AreEqual(7, Marshal.ReadInt32(block, 60));
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }

        slice<byte> b = new byte[8];
        uintptr number = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));
        Assert.AreEqual((nint)4096, @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)number), 4096).Length);
        _ = Ꮡ(@unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)number), 4096), 9).Value;
        GC.KeepAlive(b);
    }
}
