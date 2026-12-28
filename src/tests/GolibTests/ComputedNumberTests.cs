// ComputedNumberTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A pointer made from a number the program computed, <c>n := uintptr(unsafe.Pointer(&amp;s[0])) + 16</c> and later
/// <c>(*int64)(unsafe.Pointer(n))</c>: it is the pointer to the place the number names (PinnedRuns.SourceOf, issue 70).
/// </summary>
/// <remarks>
/// It was an address with nothing behind it. It read the right memory and compared unequal to <c>&amp;s[2]</c>, and nothing held
/// that memory where the number said.
/// </remarks>
[TestClass]
[DoNotParallelize]
public class ComputedNumberTests
{
    private struct point
    {
        internal int x, y;

        internal static ref int Ꮡy(ref point instance) => ref instance.y;
    }

    private static uintptr NumberOf<T>(ж<T> p) => (uintptr)@unsafe.Pointer.FromPinnedBox(p);

    private static ж<T> At<T>(nuint number) => @unsafe.Pointer.To<T>((uintptr)number);

    [TestMethod]
    public void ItEqualsThePointerOfThePlace()
    {
        slice<long> s = new long[5];
        nuint first = NumberOf(Ꮡ(s, 0)).Value;
        ж<long> two = At<long>(first + 16);

        Assert.IsTrue(two == Ꮡ(s, 2));
        Assert.IsTrue(Ꮡ(s, 2) == two);
        Assert.IsFalse(two == Ꮡ(s, 3));
        Assert.AreEqual(Ꮡ(s, 2).GetHashCode(), two.GetHashCode());
        Assert.IsTrue((@unsafe.Pointer)(uintptr)(first + 16) == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2)));
        Assert.AreEqual(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 2)).GetHashCode(), ((@unsafe.Pointer)(uintptr)(first + 16)).GetHashCode());

        two.Value = 7;
        Assert.AreEqual(7L, s[2]);
    }

    [TestMethod]
    public void InAVariableItIsTheField()
    {
        ref point v = ref heap(new point { x = 1, y = 2 }, out ж<point> p);
        ж<int> y = At<int>(NumberOf(p).Value + 4);

        Assert.IsTrue(y == p.of(point.Ꮡy));
        Assert.IsTrue(At<int>(NumberOf(p.of(point.Ꮡy)).Value - 4) == At<int>(NumberOf(p).Value));
        y.Value = 5;
        Assert.AreEqual(5, v.y);
    }

    // The box whose number was taken is gone, and the array has not moved: the pointer is an element's again and holds it.
    [TestMethod]
    public void ItHoldsTheArrayStill()
    {
        long[] backing = GC.AllocateArray<long>(5, pinned: true);
        slice<long> s = backing;
        nuint first = TakeNumber(s);

        for (int i = 0; i < 3; i++)
            GC.Collect();

        ж<long> two = At<long>(first + 16);
        Assert.IsTrue(two == Ꮡ(s, 2));
        Assert.IsTrue(NativeDerivation.HeldSource(((INativeRooted)two).NativeDerivedFrom) is IHeldStorage held && held.HoldsAddress(first + 16));
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint TakeNumber(slice<long> s) => NumberOf(Ꮡ(s, 0)).Value;

    // A buffer the system filled with pointers into itself, as Windows does (GetTokenInformation). No pointer into it was made from
    // them before, and none to it is left.
    [TestMethod]
    public void ANumberWrittenIntoItsOwnBufferIsThere()
    {
        byte[] buffer = GC.AllocateArray<byte>(256, pinned: true);
        nint first = Marshal.UnsafeAddrOfPinnedArrayElement(buffer, 0);

        for (int i = 0; i < 4; i++)
        {
            Marshal.WriteIntPtr(first, i * 8, first + 128 + i * 16);
            buffer[128 + i * 16] = (byte)(i + 1);
        }

        TakeNumber(buffer);

        for (int i = 0; i < 3; i++)
            GC.Collect();

        for (int i = 0; i < 4; i++)
        {
            ж<byte> place = At<byte>((nuint)Marshal.ReadIntPtr(first, i * 8));
            Assert.AreEqual((byte)(i + 1), place.Value);
            Assert.IsTrue(place == Ꮡ((slice<byte>)buffer, 128 + i * 16));
        }
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void TakeNumber(byte[] buffer) => NumberOf(Ꮡ((slice<byte>)buffer, 0));

    // Many more arrays than the table of the latest and that of the buffers hold, and no pointer to the buffer: it is there as long
    // as the program holds it.
    [TestMethod]
    [DataRow(256, 2000)]
    [DataRow(200_000, int.MaxValue)]
    public void ABufferIsFoundLongAfterItsAddressWasTaken(int length, int collectAfter)
    {
        byte[] buffer = GC.AllocateArray<byte>(length, pinned: true);
        nuint first = (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(buffer, 0);

        for (int round = 0; round < 3; round++)
        {
            TakeNumber(buffer);

            for (int i = 0; i < 20000; i++)
            {
                NumberOf(Ꮡ((slice<long>)new long[100], 0));

                if (i % collectAfter == collectAfter - 1)
                    GC.Collect();
            }

            ж<byte> place = At<byte>(first + 100);
            place.Value++;
            Assert.IsTrue(place == Ꮡ((slice<byte>)buffer, 100));
        }

        Assert.AreEqual((byte)3, buffer[100]);
    }

    // One past the end is a pointer in Go, equal to no element.
    [TestMethod]
    public void AtTheEndItIsAPointerToNoElement()
    {
        slice<long> s = new long[5];
        nuint end = NumberOf(Ꮡ(s, 0)).Value + 40;
        ж<long> past = At<long>(end);

        Assert.AreEqual(end, NumberOf(past).Value);

        for (int i = 0; i < 5; i++)
            Assert.IsFalse(past == Ꮡ(s, i));

        // What lies there is the next object of the heap.
        Assert.ThrowsException<PanicException>(() => past.Value);
        Assert.ThrowsException<PanicException>(() => past.Value = 1);
        Assert.ThrowsException<PanicException>(() => At<int>(end).Value = 1);
    }

    // Nothing whose address was taken is there: C must never get such an address in silence, nor a load read it.
    [TestMethod]
    public void WhereNoGoValueIsItIsRefused()
    {
        nuint number = LostNumber();
        PanicException refused = Assert.ThrowsException<PanicException>(() => At<long>(number));

        StringAssert.Contains(refused.Message, "no Go value whose address was taken is there");

        // Compared and hashed, it is a number.
        Assert.IsTrue((@unsafe.Pointer)(uintptr)number == (@unsafe.Pointer)(uintptr)number);
        Assert.IsFalse((@unsafe.Pointer)(uintptr)number == @unsafe.Pointer.FromPinnedBox(Ꮡ((slice<long>)new long[1], 0)));
    }

    // A number in a block of the heap an array was in, past every array: the middle of a large one that is not pinned any more
    // would do as well, but another may take its place.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint LostNumber()
    {
        long[] big = GC.AllocateUninitializedArray<long>(1 << 14, pinned: true);
        long[] mute = GC.AllocateUninitializedArray<long>(1 << 14, pinned: true);
        nuint known = NumberOf(Ꮡ((slice<long>)big, 0)).Value;
        nuint unknown = (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(mute, 1 << 13);
        GC.KeepAlive(big);
        Assert.IsTrue(PinnedRuns.InHeap(known));
        Assert.IsTrue(PinnedRuns.InHeap(unknown), "the two arrays lie apart");
        s_mute = mute;
        return unknown;
    }

    private static long[]? s_mute;

    // C memory is outside every block, and nothing is kept for a pointer into it.
    [TestMethod]
    public void InCMemoryItKeepsNothing()
    {
        nint block = Marshal.AllocHGlobal(64);

        try
        {
            ж<long> p = At<long>((nuint)block + 8);
            Assert.IsNull(((INativeRooted)p).NativeDerivedFrom);
            p.Value = 3;
            Assert.AreEqual(3L, Marshal.ReadInt64(block, 8));
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    // More arrays than the table of the latest holds: one whose pointer is alive is found through the pointer.
    [TestMethod]
    public void AnOldArrayIsFoundThroughItsPointer()
    {
        slice<long> s = new long[8];
        ж<long> kept = Ꮡ(s, 0);
        nuint first = NumberOf(kept).Value;

        for (int i = 0; i < 2000; i++)
            NumberOf(Ꮡ((slice<long>)new long[600], 0));

        Assert.IsTrue(At<long>(first + 24) == Ꮡ(s, 3));
        GC.KeepAlive(kept);
    }

    private static readonly ж<array<int>> Ꮡtable = new StaticBox<array<int>>(new array<int>(300));
    private static readonly ж<array<array<int>>> Ꮡtables = new StaticBox<array<array<int>>>(new array<array<int>>(3, () => new(40)));
    private static readonly ж<point> Ꮡpair = new StaticBox<point>(new point { x = 1, y = 2 });

    // Go never moves nor frees a package variable, so a number of one is right with no pointer to it left.
    [TestMethod]
    public void APackageVariablesNumberStaysRight()
    {
        (nuint whole, nuint element, nuint inner, nuint field) = PackageNumbers();

        for (int i = 0; i < 600; i++)
            NumberOf(Ꮡ((slice<long>)new long[600], 0));

        Compact();

        Assert.AreEqual((whole, element, inner, field), PackageNumbers());
        Assert.AreEqual(whole + 5 * 4, element);

        At<int>(whole + 16).Value = 7;
        At<int>(inner + 8).Value = 8;
        At<int>(field - 4).Value = 9;
        Assert.AreEqual(7, Ꮡtable.Value[4]);
        Assert.AreEqual(8, Ꮡtables.Value[1][3]);
        Assert.AreEqual(9, Ꮡpair.Value.x);
        Assert.IsTrue(At<int>(element) == Ꮡtable.at<int>(5));
        Assert.IsTrue(At<int>(inner + 4) == Ꮡtables.at<array<int>>(1).at<int>(2));

        // One past the end is a pointer in Go.
        ж<int> past = At<int>(whole + 300 * 4);
        Assert.IsFalse(past == Ꮡtable.at<int>(299));
        Assert.AreEqual(whole + 300 * 4, NumberOf(past).Value);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static (nuint, nuint, nuint, nuint) PackageNumbers() =>
        (NumberOf(Ꮡtable.at<int>(0)).Value, NumberOf(Ꮡtable.at<int>(5)).Value, NumberOf(Ꮡtables.at<array<int>>(1).at<int>(1)).Value, NumberOf(Ꮡpair.of(point.Ꮡy)).Value);

    // The array behind a package variable that is a slice is any array: it is not held once nothing holds it.
    [TestMethod]
    public void TheArrayOfAPackageSliceIsNotKept()
    {
        WeakReference array = TakePackageSlice();
        Compact();
        Assert.IsFalse(array.IsAlive);
    }

    private static readonly ж<slice<int>> Ꮡlist = new StaticBox<slice<int>>(default);

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference TakePackageSlice()
    {
        int[] backing = new int[50];
        Ꮡlist.Value = backing;
        NumberOf(Ꮡlist.at<int>(3));
        Ꮡlist.Value = default;
        return new WeakReference(backing);
    }

    private static void Compact()
    {
        for (int i = 0; i < 3; i++)
        {
            GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }
}
