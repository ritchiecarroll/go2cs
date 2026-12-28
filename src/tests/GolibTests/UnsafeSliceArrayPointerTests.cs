// UnsafeSliceArrayPointerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Go's <c>unsafe.Slice(p, n)</c> where p names an array, or another variable's bytes: the slice shares that storage for
/// all n elements, or it is refused by name.
/// </summary>
/// <remarks>
/// It was a copy. Every write through it was lost with no panic, and a length past the storage read whatever object came
/// next: <c>unsafe.Slice(&amp;m[0][0], 6)</c> over a <c>[3][2]int32</c>, whose rows Go lays end to end and go2cs keeps
/// apart. The converted forms are the UnsafeSliceArrayPointer behavioral row; the refusals are here, since Go has none.
/// </remarks>
[TestClass]
public class UnsafeSliceArrayPointerTests
{
    private const string PastTheEnd = "passes the end of the Go array or variable ptr points into";

    private struct flat
    {
        internal uint a;
        internal uint b;
    }

    // `type Named struct{ S string }`
    private struct one
    {
        internal @string S;
    }

    private static void Refused(Action action, string text)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(action);
        StringAssert.Contains(panic.Message, text);
    }

    [TestMethod]
    public void OverAnArrayOfTheElementTypeItIsAWindowOnTheArray()
    {
        ref array<byte> a = ref heap(new array<byte>(4), out ж<array<byte>> Ꮡa);

        slice<byte> s = @unsafe.Slice(Ꮡa.Reinterpret<array<byte>, byte>(), 4);
        s[1] = 9;

        Assert.AreEqual((byte)9, a[1]);
        Assert.IsFalse(s.IsNativeBacked, "the array's own backing");
        Assert.AreEqual((nint)4, cap(s));
        Assert.IsTrue(Ꮡ(s, 0) == Ꮡa.at<byte>(0), "&s[0] == &a[0]");
    }

    [TestMethod]
    public void OverAnotherElementTypeItSharesTheBytes()
    {
        ref array<uint> pair = ref heap(new array<uint>(2), out ж<array<uint>> Ꮡpair);

        slice<byte> s = @unsafe.Slice(Ꮡpair.Reinterpret<array<uint>, byte>(), 8);

        for (int i = 0; i < 8; i++)
            s[i] = 1;

        Assert.AreEqual(0x01010101u, pair[0]);
        Assert.AreEqual(0x01010101u, pair[1]);
        pair[1] = 0;
        Assert.AreEqual((byte)0, s[4], "a write to the array is read through the slice");
    }

    [TestMethod]
    public void OverAVariableOrAStructItSharesTheBytes()
    {
        ref uint x = ref heap(0u, out ж<uint> Ꮡx);
        @unsafe.Slice(Ꮡx.Reinterpret<uint, byte>(), 4)[3] = 1;
        Assert.AreEqual(0x01000000u, x);

        ref flat f = ref heap(new flat(), out ж<flat> Ꮡf);
        @unsafe.Slice(Ꮡf.of((ref flat v) => ref v.a), 2)[1] = 5;
        Assert.AreEqual(5u, f.b, "two fields, from the first one's pointer");
    }

    // C3's shape: `unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), 16)` over a []Point.
    [TestMethod]
    public void OverASlicesElementsItSharesTheirBytes()
    {
        slice<flat> pts = new[] { new flat { a = 1, b = 2 }, new flat { a = 3, b = 4 } };

        slice<byte> b = @unsafe.Slice(Ꮡ(pts, 0).Reinterpret<flat, byte>(), 16);
        b[0] = 9;
        Assert.AreEqual(9u, pts[0].a);

        pts[1].b = 5;
        Assert.AreEqual((byte)5, b[12], "a write to the slice is read through the bytes");

        @unsafe.Slice(Ꮡ(pts, 1).Reinterpret<flat, byte>(), 8)[0] = 7;
        Assert.AreEqual(7u, pts[1].a, "from an element past the first");

        Refused(() => @unsafe.Slice(Ꮡ(pts, 1).Reinterpret<flat, byte>(), 9), PastTheEnd);
    }

    // COORD, from the account-A reviewer: `var m [3][2]int32; unsafe.Slice(&m[0][0], 6)`.
    [TestMethod]
    public void ASlicePastARowOfAnArrayOfArraysIsRefused()
    {
        ref array<array<int>> m = ref heap(new array<array<int>>(3), out ж<array<array<int>>> Ꮡm);

        for (int i = 0; i < 3; i++)
            m[i] = new array<int>(2);

        ж<int> first = Ꮡm.at<array<int>>(0).at<int>(0);

        Refused(() => @unsafe.Slice(first, 6), PastTheEnd);

        slice<int> row = @unsafe.Slice(first, 2);
        row[1] = 7;
        Assert.AreEqual(7, m[0][1], "one row is shared");

        Refused(() => @unsafe.Slice(first.Reinterpret<int, byte>(), 9), PastTheEnd);
    }

    [TestMethod]
    public void ALengthPastTheStorageIsRefusedForEveryForm()
    {
        ж<array<byte>> a = Ꮡ(new array<byte>(4));
        ж<uint> x = Ꮡ(1u);
        slice<uint> us = new uint[] { 1, 2 };

        Refused(() => @unsafe.Slice(a.Reinterpret<array<byte>, byte>(), 5), PastTheEnd);
        Refused(() => @unsafe.Slice(a.Reinterpret<array<byte>, uint>(), 2), PastTheEnd);
        Refused(() => @unsafe.Slice(x.Reinterpret<uint, byte>(), 5), PastTheEnd);
        Refused(() => @unsafe.Slice(x, 2), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(us, 1), 2), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(us, 1).Reinterpret<uint, byte>(), 5), PastTheEnd);
    }

    // `unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&a), 2)), n)`: the address is a's, and so is its end.
    [TestMethod]
    public void AnAddressInsideAValueIsBoundedByTheValue()
    {
        ref array<byte> a = ref heap(new array<byte>(8), out ж<array<byte>> Ꮡa);
        ж<byte> middle = @unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡa), 2));

        @unsafe.Slice(middle, 6)[5] = 3;
        Assert.AreEqual((byte)3, a[7]);
        Refused(() => @unsafe.Slice(middle, 7), PastTheEnd);
    }

    // A window ends inside its slice's storage, and Go's slice may go on to the storage's end, in either element type.
    [TestMethod]
    public void OverAWindowItSharesTheSlicesStorageToItsEnd()
    {
        slice<byte> bs = new byte[10];
        ж<array<byte>> bw = Ꮡ(go.array<byte>.Alias(bs[4..], 4));

        @unsafe.Slice(bw.Reinterpret<array<byte>, ushort>(), 2)[1] = 0x0403;
        Assert.AreEqual((byte)3, bs[6], "another element type");
        @unsafe.Slice(bw.Reinterpret<array<byte>, ushort>(), 3)[2] = 0x0605;
        Assert.AreEqual((byte)5, bs[8], "past the window");
        @unsafe.Slice(bw.Reinterpret<array<byte>, byte>(), 6)[5] = 7;
        Assert.AreEqual((byte)7, bs[9], "the same type, past the window");
        @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(bw), 3)), 3)[1] = 9;
        Assert.AreEqual((byte)9, bs[8], "from the middle of the window");

        Refused(() => @unsafe.Slice(bw.Reinterpret<array<byte>, ushort>(), 4), PastTheEnd);
        Refused(() => @unsafe.Slice(bw.Reinterpret<array<byte>, byte>(), 7), PastTheEnd);
        Refused(() => @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(bw), 3)), 4), PastTheEnd);
    }

    // An array read at one element size (`[8]byte` as int8, `[2]string` as a struct of one string) is a window on the
    // array's own storage, as it is from `&a[0]`, so it converts to an array pointer in turn (i9's close-check).
    [TestMethod]
    public void AtOneElementSizeItIsAWindowOnTheArrayItself()
    {
        ref array<byte> a = ref heap(new array<byte>(8), out ж<array<byte>> Ꮡa);

        slice<sbyte> s = @unsafe.Slice(Ꮡa.Reinterpret<array<byte>, sbyte>(), 8);
        Assert.IsFalse(s.IsNativeBacked, "the array's own backing");
        s[7] = -1;
        Assert.AreEqual((byte)255, a[7]);
        Ꮡ(go.array<sbyte>.Alias(s, 4)).Value[1] = 5;
        Assert.AreEqual((byte)5, a[1], "through an array pointer over the view");

        ref array<@string> strings = ref heap(new array<@string>(new @string[] { "a", "b" }), out ж<array<@string>> Ꮡstrings);
        @unsafe.Slice(Ꮡstrings.Reinterpret<array<@string>, one>(), 2)[1] = new one { S = "z" };
        Assert.AreEqual((@string)"z", strings[1], "elements that hold references");
    }

    // A cast to a wider element from a slice's element pins the slice's backing, which says where it ends, whether or not
    // the element's address was ever taken as a number.
    [TestMethod]
    public void AWiderElementIsBoundedByTheSlicesStorage()
    {
        slice<byte> b = new byte[8];

        @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, ushort>(), 4)[3] = 0x0201;
        Assert.AreEqual((byte)1, b[6]);
        Refused(() => @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, ushort>(), 5), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, ulong>(), 9), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(b, 7).Reinterpret<byte, ushort>(), 1), PastTheEnd);

        ж<byte> last = Ꮡ(b, 7);
        _ = (uintptr)last;
        Refused(() => @unsafe.Slice(last.Reinterpret<byte, ushort>(), 1), PastTheEnd);

        ж<ushort> moved = @unsafe.Pointer.To<ushort>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0).Reinterpret<byte, ushort>()), 4));
        @unsafe.Slice(moved, 2)[1] = 0x0403;
        Assert.AreEqual((byte)3, b[6], "moved within the storage");
        Refused(() => @unsafe.Slice(moved, 3), PastTheEnd);
    }

    // Go's `(*[4]byte)(b)` where b's elements are the bytes of an int: the pointer's array is over that memory
    // (ArrayMemory.cs), by either rewrite of the conversion, and a value taken from it is a copy.
    [TestMethod]
    public void AnArrayPointerOverAViewSharesTheMemory()
    {
        ref ulong k = ref heap(0x4847464544434241UL, out ж<ulong> Ꮡk);
        slice<byte> b = @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8);

        array<byte> window = go.array<byte>.Alias(b, 4);

        Assert.AreEqual((byte)'D', window[3]);
        Assert.AreEqual((nint)0, go.array<byte>.Alias(b, 0).Length, "no element to reach");

        array<byte> copy = window.Clone();
        window[0] = (byte)'Q';

        Assert.AreEqual((byte)'Q', (byte)k, "the window shares");
        Assert.AreEqual((byte)'A', copy[0], "the copy does not");
        Assert.AreEqual((byte)'E', go.array<byte>.Alias(b[4..], 4)[0], "a window further on");

        ж<array<byte>> p = go.array<byte>.AliasPointer(Ꮡ(b, 2), 4);

        p.Value[3]++;
        Assert.AreEqual((byte)'G', b[5], "p[i]++ through the pointer");

        p.slice()[1] = (byte)'R';
        Assert.AreEqual((byte)'R', p.Value[1], "the pointer's slice and its array are one memory");
        Assert.AreEqual((byte)'R', b[3]);
    }

    // The box of an array that is a view's memory is a pointer to that memory, and so it is where the platform passes the
    // array by the address of the caller's copy (BoxAndClear, which Ꮡ and heap take on Windows): that copy is cleared too.
    [TestMethod]
    public void BoxingAnArrayOverAViewPointsAtTheMemory()
    {
        ref ulong k = ref heap(0x4847464544434241UL, out ж<ulong> Ꮡk);
        slice<byte> b = @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8);

        Ꮡ(go.array<byte>.Alias(b, 4)).Value[0] = (byte)'Q';
        Assert.AreEqual((byte)'Q', (byte)k, "by value");

        array<byte> window = go.array<byte>.Alias(b, 4);
        ж<array<byte>> p = BoxAndClear(ref window);
        p.Value[1] = (byte)'R';

        Assert.AreEqual((byte)'R', (byte)(k >> 8), "by the address of the caller's copy");
        Assert.AreEqual((nint)0, window.Length, "the caller's copy is cleared");
    }

    // `(*[4]byte)(b)[i]`, read where it stands: the slice's own array where it has one, and a copy of a view's elements.
    [TestMethod]
    public void AnArrayOnlyReadSharesASliceAndCopiesAView()
    {
        slice<byte> s = new byte[] { 1, 2, 3, 4, 5, 6 }.slice();
        array<byte> shared = go.array<byte>.Read(s[1..], 4);
        s[2] = 30;
        Assert.AreEqual((nint)4, shared.Length);
        Assert.AreEqual((byte)30, shared[1], "a slice's array is shared, so a loop over i copies nothing");

        ref ulong k = ref heap(0x4847464544434241UL, out ж<ulong> Ꮡk);
        slice<byte> b = @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8);
        array<byte> copied = go.array<byte>.Read(b, 8);
        b[1] = (byte)'x';
        Assert.AreEqual((byte)'H', copied[7]);
        Assert.AreEqual((byte)'B', copied[1], "a view has no array to share");
        Assert.AreEqual((nint)0, go.array<byte>.Read(default, 0).Length);

        Refused(() => go.array<byte>.Read(s, 7), "cannot convert slice with length 6 to array or pointer to array with length 7");
        Refused(() => go.array<byte>.Read(b, 9), "cannot convert slice with length 8 to array or pointer to array with length 9");
    }

    // The array pointer over a view keeps the value the view is of.
    [TestMethod]
    public void AnArrayPointerOverAViewKeepsItsStorageAlive()
    {
        slice<byte> s = SliceOfAnArrayPointerNothingElseHolds();

        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, true, true);
            GC.WaitForPendingFinalizers();
            _ = new byte[1 << 16];
        }

        Assert.AreEqual((byte)7, s[0]);
        Assert.AreEqual((byte)7, s[3]);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static slice<byte> SliceOfAnArrayPointerNothingElseHolds()
    {
        slice<byte> b = @unsafe.Slice(Ꮡ(0x0707070707070707UL).Reinterpret<ulong, byte>(), 8);
        return go.array<byte>.AliasPointer(Ꮡ(b, 2), 4).slice();
    }

    // The slice over a view is held by the view's chain root, at the ROOT's address, so the two must be one address, for
    // every kind of box a view can be over. The variable's box is then pinned once, however many views are made of it.
    [TestMethod]
    public void AViewAndItsRootAreOneAddress()
    {
        ref ulong k = ref heap(1UL, out ж<ulong> Ꮡk);
        ref flat f = ref heap(new flat(), out ж<flat> Ꮡf);
        slice<flat> fs = new flat[3];

        OneAddress<ulong, byte>(Ꮡk);
        OneAddress<flat, byte>(Ꮡf);
        OneAddress<flat, uint>(Ꮡf);
        OneAddress<uint, byte>(Ꮡf.of((ref flat v) => ref v.b));
        OneAddress<flat, byte>(Ꮡ(fs, 1));
        OneAddress<uint, ushort>(Ꮡ(fs, 2).of((ref flat v) => ref v.b));

        @unsafe.Slice(Ꮡf.of((ref flat v) => ref v.b).Reinterpret<uint, byte>(), 4)[0] = 7;
        Assert.AreEqual(7u, f.b, "a view of a field starts at the field");
        @unsafe.Slice(Ꮡ(fs, 1).Reinterpret<flat, byte>(), 8)[4] = 5;
        Assert.AreEqual(5u, fs[1].b);
        Refused(() => @unsafe.Slice(Ꮡf.of((ref flat v) => ref v.b).Reinterpret<uint, byte>(), 5), PastTheEnd);
    }

    private static void OneAddress<TFrom, TTo>(ж<TFrom> root)
    {
        ж<TTo> view = root.Reinterpret<TFrom, TTo>();

        Assert.AreEqual(((uintptr)root).Value, ((uintptr)view).Value, $"{typeof(TFrom).Name} as {typeof(TTo).Name}");
        GC.KeepAlive(root);
    }

    // Many views of one variable name one storage, and a slice of one keeps it alive when nothing else does.
    [TestMethod]
    public void SlicesOfManyViewsOfOneVariableShareIt()
    {
        ref ulong k = ref heap(0UL, out ж<ulong> Ꮡk);
        slice<byte> first = @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8);

        for (int i = 0; i < 100; i++)
            @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8)[i % 8]++;

        Assert.AreEqual(0x0C0C0C0C0D0D0D0DUL, k);
        Assert.AreEqual((byte)13, first[0]);
        Assert.IsTrue(Ꮡ(first, 3) == Ꮡ(@unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8), 3), "&s[3] of either is one pointer");
    }

    // `[][8]byte` read as uint64: each [8]byte is storage of its own, so one word is shared and two are refused.
    [TestMethod]
    public void AWordOverAnArrayElementIsSharedAndTwoAreRefused()
    {
        slice<array<byte>> keys = new[] { new array<byte>(8), new array<byte>(8) };
        ж<ulong> word = Ꮡ(keys, 1).Reinterpret<array<byte>, ulong>();

        @unsafe.Slice(word, 1)[0] = 0x0202020202020202UL;
        Assert.AreEqual((byte)2, keys[1][7]);
        Assert.AreEqual((byte)0, keys[0][0]);

        ж<ulong> first = Ꮡ(keys, 0).Reinterpret<array<byte>, ulong>();
        Refused(() => @unsafe.Slice(first, 2), PastTheEnd);

        // The same over a defined array type, whose zero value has filled no backing yet.
        slice<FloorSmallMem> named = new FloorSmallMem[2];
        @unsafe.Slice(Ꮡ(named, 1).Reinterpret<FloorSmallMem, ulong>(), 8)[7] = 0x0300000000000000UL;
        Assert.AreEqual((byte)3, named[1][63]);
        Refused(() => @unsafe.Slice(Ꮡ(named, 0).Reinterpret<FloorSmallMem, ulong>(), 9), PastTheEnd);
    }

    [TestMethod]
    public void AZeroLengthIsGosEmptySlice()
    {
        ж<uint> x = Ꮡ(1u);
        slice<byte> empty = @unsafe.Slice(x.Reinterpret<uint, byte>(), 0);

        Assert.AreEqual((nint)0, len(empty));
        Assert.IsFalse(empty == nil);
    }

    // An element of a view of C memory is that memory: `&p[0]`, p a *[N]byte over a C block.
    [TestMethod]
    public void AnElementOfANativeArrayIsTheNativeMemory()
    {
        nint block = Marshal.AllocHGlobal(8);

        try
        {
            Marshal.WriteInt64(block, 0);
            ж<array<byte>> p = NativeArrayPointer<byte>((nuint)block, 8);

            @unsafe.Slice(p.at<byte>(2), 6)[5] = 4;
            Assert.AreEqual((byte)4, Marshal.ReadByte(block, 7));
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    [TestMethod]
    public void TheSliceKeepsItsStorageStillAndAlive()
    {
        slice<byte> s = BytesOfAValueNothingElseHolds();

        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, true, true);
            GC.WaitForPendingFinalizers();
            _ = new byte[1 << 16];
        }

        Assert.AreEqual((byte)7, s[0]);
        Assert.AreEqual((byte)7, s[7]);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static slice<byte> BytesOfAValueNothingElseHolds()
    {
        ж<array<uint>> box = Ꮡ(new array<uint>(new uint[] { 0x07070707, 0x07070707 }));
        return @unsafe.Slice(box.Reinterpret<array<uint>, byte>(), 8);
    }

    // A POINTER MADE FROM A NUMBER may name a length past the object it is in: Go checks neither the object nor the page, and
    // libc's strlen views memory to the end of the page to read up to the NUL. Refusing it stopped every program built on
    // modernc.org/libc. The bytes inside the object are the object's own.
    [TestMethod]
    public void ANumbersSliceMayPassTheObjectsEnd()
    {
        slice<byte> b = new byte[] { (byte)'h', (byte)'i', 0 };
        uintptr p = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0));

        slice<byte> page = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)p), 4096);
        Assert.AreEqual((nint)4096, page.Length);
        page[1] = (byte)'o';
        Assert.AreEqual((byte)'o', b[1], "the object's own bytes are shared");

        ref ulong k = ref heap(0x0000000000434241UL, out ж<ulong> Ꮡk);
        uintptr word = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡk);
        slice<byte> bytes = @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)word), 4096);
        bytes[0] = (byte)'Z';
        Assert.AreEqual(0x000000000043425AUL, k, "and a value's of another type");

        ref flat f = ref heap(new flat(), out ж<flat> Ꮡf);
        uintptr field = (uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡf.of((ref flat v) => ref v.b));
        @unsafe.Slice(@unsafe.Pointer.To<byte>((@unsafe.Pointer)field), 4096)[0] = 7;
        Assert.AreEqual(7, (int)f.b, "and a field's");

        // The same number, kept as an array pointer and moved.
        ж<array<ushort>> huge = @unsafe.Pointer.ToArray<ushort>((@unsafe.Pointer)word, 1 << 20);
        Assert.AreEqual((ushort)0x425A, huge.slice(0, 4, 4)[0]);
        GC.KeepAlive(Ꮡf);
        GC.KeepAlive(Ꮡk);
    }

    // The same lengths from a pointer made from a Go value are refused as before, and golib's own number conversions, which
    // serve a cast of a Go pointer, are no program's number.
    [TestMethod]
    public void AGoPointersSliceMayNotPassTheObjectsEnd()
    {
        slice<byte> b = new byte[] { (byte)'h', (byte)'i', 0 };
        Refused(() => @unsafe.Slice(Ꮡ(b, 0), 4096), PastTheEnd);
        Refused(() => @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0))), 4096), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(b, 0).Reinterpret<byte, ushort>(), 2), PastTheEnd);

        slice<array<int>> m = new[] { new array<int>(2), new array<int>(2), new array<int>(2) };
        Refused(() => @unsafe.Slice(Ꮡ(m[0], 0), 6), PastTheEnd);
        Refused(() => @unsafe.Slice(@unsafe.Pointer.To<int>(@unsafe.Pointer.FromPinnedBox(Ꮡ(m[0], 0))), 6), PastTheEnd);
        Refused(() => @unsafe.Slice(Ꮡ(m[0], 0).Reinterpret<int, byte>(), 24), PastTheEnd);

        ref ulong k = ref heap(0UL, out ж<ulong> Ꮡk);
        Refused(() => @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 9), PastTheEnd);
        Refused(() => @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Pointer.FromPinnedBox(Ꮡk)), 9), PastTheEnd);
        Assert.AreEqual(0UL, k);
    }

    // Pointer words read from a byte buffer end with the buffer, as every other element's do: this arm returned before the
    // bound, and the words past the end were read as pointers.
    [TestMethod]
    public void AViewOfPointersOverBytesEndsWithThem()
    {
        NativeArrayOpeners.RegisterPointerArray<int>(); // what go2cs-gen writes where a package spells []*int32 over an address
        slice<byte> b = new byte[32];
        ж<ж<int>> second = @unsafe.Pointer.To<ж<int>>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 8));

        slice<ж<int>> words = @unsafe.Slice(second, 3);
        Assert.AreEqual((nint)3, words.Length);
        Assert.IsTrue(words[2] == nil, "a zero word is nil");
        Refused(() => @unsafe.Slice(second, 4), PastTheEnd);

        // C memory has no end that is known here.
        nint block = System.Runtime.InteropServices.Marshal.AllocHGlobal(16);

        try
        {
            System.Runtime.InteropServices.Marshal.WriteIntPtr(block, 0);
            System.Runtime.InteropServices.Marshal.WriteIntPtr(block, 8, 0);
            Assert.IsTrue(@unsafe.Slice(new NativeBox<ж<int>>((nuint)block), 2)[1] == nil);
        }
        finally
        {
            System.Runtime.InteropServices.Marshal.FreeHGlobal(block);
        }

        GC.KeepAlive(b);
    }

    // A []*int's elements are .NET references. A view of pointers at the number of one read them as C's words, and a store
    // through it broke the heap: the next collection ended the process. The number is the element's place in the slice, so
    // the view is of the slice's own elements, and one that leaves the slice is refused by name.
    [TestMethod]
    public void AViewOfPointersAtAGoNumberIsTheSlicesOwnElements()
    {
        nint x = 1, y = 2;
        slice<ж<nint>> ptrs = new[] { Ꮡ(x), Ꮡ(y), go.ж<nint>.NilBox };
        @unsafe.Pointer pointer = @unsafe.Pointer.FromBox(Ꮡ(ptrs, 0));
        uintptr number = (uintptr)pointer;

        slice<ж<nint>> view = @unsafe.Slice(@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)number), 3);
        view[0] = ptrs[1];
        Assert.AreEqual((nint)2, ptrs[0].Value);
        view = @unsafe.Slice(@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)(uintptr)(number.Value + 8)), 1);
        view[0] = Ꮡ(x);
        Assert.AreEqual((nint)1, ptrs[1].Value);
        ptrs[0] = ptrs[1];

        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)(uintptr)(number.Value + 8)), 3));
        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(@unsafe.Pointer.To<ж<nint>>((@unsafe.Pointer)(uintptr)(number.Value + 24)), 1));

        slice<ж<nint>> same = @unsafe.Slice(@unsafe.Pointer.To<ж<nint>>(pointer), 3);
        same[2] = ptrs[0];
        Assert.AreEqual((nint)1, ptrs[2].Value, "the pointer that keeps its box is the slice's own element");
        GC.KeepAlive(ptrs);
    }
}
