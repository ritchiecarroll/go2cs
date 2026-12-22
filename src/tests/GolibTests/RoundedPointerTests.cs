// RoundedPointerTests.cs - Gbtc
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
/// Go's <c>unsafe.Pointer((uintptr(p) + 63) &amp;^ 63)</c>, how a program finds an aligned place in a buffer: rule 3 of package
/// unsafe names it. <c>unsafe.Number</c> and <c>unsafe.MoveTo</c> make it a pointer moved in its buffer, as unsafe.Add does.
/// </summary>
/// <remarks>
/// It was a pointer made from a number, which kept nothing: the next compacting collection moved the buffer, and the program
/// went on writing where it had been. The converted forms are the RoundedPointer behavioral row.
/// </remarks>
[TestClass]
public unsafe class RoundedPointerTests
{
    private static @unsafe.Pointer Rounded(@unsafe.Pointer p, nuint by) =>
        @unsafe.MoveTo(@unsafe.Number(p, out uintptr n), (uintptr)((n.Value + by - 1) & ~(by - 1)));

    private static @unsafe.Pointer Of(slice<byte> buffer) => @unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 0));

    [TestMethod]
    public void ARoundedPointerKeepsItsBufferStillAndAlive()
    {
        (@unsafe.Pointer[] rounded, WeakReference[] buffers) = Buffers(100);

        for (int i = 0; i < 4; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }

        for (int i = 0; i < rounded.Length; i++)
        {
            Assert.IsTrue(buffers[i].IsAlive, "the rounded pointer does not hold its buffer");
            byte[] buffer = (byte[])buffers[i].Target!;
            nuint start = (nuint)Unsafe.AsPointer(ref MemoryMarshal.GetArrayDataReference(buffer));
            nuint at = (nuint)((uintptr)rounded[i]).Value;

            Assert.AreEqual((nuint)0, at & 63);
            Assert.IsTrue(at >= start && at < start + 64, "the buffer moved from under the pointer");
            @unsafe.Pointer.To<byte>(rounded[i]).Value = (byte)(i + 1);
            Assert.AreEqual((byte)(i + 1), buffer[at - start]);
        }
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static (@unsafe.Pointer[], WeakReference[]) Buffers(int count)
    {
        @unsafe.Pointer[] rounded = new @unsafe.Pointer[count];
        WeakReference[] buffers = new WeakReference[count];

        for (int i = 0; i < count; i++)
        {
            _ = new byte[100 + i % 9 * 24];
            byte[] buffer = new byte[256];
            rounded[i] = Rounded(Of(buffer), 64);
            buffers[i] = new WeakReference(buffer);
        }

        return (rounded, buffers);
    }

    // The rounded pointer is the one unsafe.Add makes to that place, as a pointer and as a key.
    [TestMethod]
    public void ARoundedPointerIsTheMovedOne()
    {
        slice<byte> buffer = new byte[256];
        @unsafe.Pointer start = Of(buffer), rounded = Rounded(start, 64);
        nuint by = (nuint)((uintptr)rounded).Value - (nuint)((uintptr)start).Value;
        ж<byte> one = @unsafe.Pointer.To<byte>(rounded), other = @unsafe.Pointer.To<byte>(@unsafe.Add(start, (nint)by));

        Assert.IsTrue(one == other);
        Assert.AreEqual(one.GetHashCode(), other.GetHashCode());
        Assert.IsTrue(rounded == @unsafe.Add(start, (nint)by));
        GC.KeepAlive(buffer);
    }

    // Over C memory a move keeps nothing, and nil rounds to nil or to a number, as in Go.
    [TestMethod]
    public void OverCMemoryAndNilItIsANumber()
    {
        nint block = Marshal.AllocHGlobal(256);

        try
        {
            @unsafe.Pointer rounded = Rounded((@unsafe.Pointer)(uintptr)(nuint)block, 64);
            Assert.AreEqual(((nuint)block + 63) & ~(nuint)63, (nuint)((uintptr)rounded).Value);
            Assert.IsNull(NativeDerivation.Kept(@unsafe.Pointer.To<byte>(rounded)));
            @unsafe.Pointer.To<byte>(rounded).Value = 7;
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }

        Assert.IsTrue(@unsafe.MoveTo(@unsafe.Number(nil, out uintptr zero), (uintptr)(zero.Value & ~(nuint)63)) == nil);
        Assert.AreEqual((nuint)64, (nuint)((uintptr)@unsafe.MoveTo(@unsafe.Number(nil, out uintptr none), (uintptr)((none.Value + 100) & ~(nuint)63))).Value);
    }
}
