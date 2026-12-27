// UnsafeAtTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;
using uintptr = go.uintptr;

namespace GolibTests;

/// <summary>
/// unsafe.At (issue 167): the number at a place in an array's or a slice's numbers, `*(*U)(unsafe.Pointer(uintptr(
/// unsafe.Pointer(&amp;s[i])) + n))` in one expression. Where the number lies in the array whole the answer is that memory, and
/// everywhere else it is what the pointers answer, which refuse by name. Never a read or a write past the array.
/// </summary>
[TestClass]
public class UnsafeAtTests
{
    private static slice<byte> Bytes(int length)
    {
        byte[] bytes = new byte[length];

        for (int i = 0; i < length; i++)
            bytes[i] = (byte)(i + 1);

        return new slice<byte>(bytes);
    }

    [TestMethod]
    public void EveryPlaceAnswersAsThePointersDo()
    {
        slice<byte> whole = Bytes(24);

        foreach (slice<byte> s in new[] { whole, whole[4..12], whole[8..9] })
        {
            for (int index = 0; index < (int)s.Length; index++)
            {
                for (nint offset = -28; offset <= 28; offset++)
                {
                    int i = index;
                    nint n = offset;
                    Assert.AreEqual(Try(() => ByPointers<ulong>(s, i, n)), Try(() => @unsafe.At<byte, ulong>(s, i, n)), $"uint64 at [{i}] + {n} of {s.Length}");
                    Assert.AreEqual(Try(() => ByPointers<ushort>(s, i, n)), Try(() => @unsafe.At<byte, ushort>(s, i, n)), $"uint16 at [{i}] + {n} of {s.Length}");
                    Assert.AreEqual(Try(() => ByPointers<ushort>(s, i, n)), Try(() => @unsafe.At<byte, ushort>(s, i, (uintptr)n)), $"uint16 at [{i}] + uintptr {n} of {s.Length}");
                }
            }
        }
    }

    private static U ByPointers<U>(slice<byte> s, int index, nint offset) =>
        @unsafe.Pointer.To<U>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, index)), offset)).Value;

    // The value, or the panic's text.
    private static string Try<U>(Func<U> read)
    {
        try
        {
            return $"{read()}";
        }
        catch (PanicException ex)
        {
            return ex.Message;
        }
    }

    [TestMethod]
    public void AWritePastTheArrayIsRefusedAndWritesNothing()
    {
        slice<byte> s = Bytes(16);

        foreach (nint offset in new nint[] { 13, 16, 4096, -1, nint.MaxValue, nint.MinValue })
            Assert.ThrowsException<PanicException>(() => @unsafe.At<byte, uint>(s, 0, offset) = 0xFFFFFFFF, $"offset {offset}");

        for (int i = 0; i < 16; i++)
            Assert.AreEqual((byte)(i + 1), s[i]);
    }

    [TestMethod]
    public void TheIndexIsCheckedFirst()
    {
        slice<byte> s = Bytes(4);
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => @unsafe.At<byte, byte>(s, 4, -1)).Message, "index out of range [4] with length 4");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => @unsafe.At<byte, byte>(new slice<byte>(0), 0, 0)).Message, "index out of range [0] with length 0");
    }

    [TestMethod]
    public void AnArrayAndAWindowOfOneAreReadInPlace()
    {
        array<ushort> a = new(4);
        @unsafe.At<ushort, uint>(a, 1, 2) = 0x1234_5678;
        Assert.AreEqual((ushort)0x5678, a[2]);
        Assert.AreEqual((ushort)0x1234, a[3]);
        Assert.AreEqual((byte)0x12, @unsafe.At<ushort, byte>(a, 3, 1));
        slice<ushort> window = a[2..3];
        Assert.AreEqual(0x1234_5678u, @unsafe.At<ushort, uint>(window, 0, 0), "past the slice's end, inside the array");
        Assert.AreEqual((ushort)0, @unsafe.At<ushort, ushort>(window, 0, -4));
    }

    [TestMethod]
    public unsafe void NativeMemoryAnswersAsBefore()
    {
        byte* memory = (byte*)NativeMemory.AllocZeroed(32);

        try
        {
            memory[12] = 9;
            slice<byte> s = global::go.slice<byte>.OverNativeMemory((nuint)memory, 8);
            Assert.IsTrue(s.IsNativeBacked, "premise");
            Assert.AreEqual(9u, @unsafe.At<byte, uint>(s, 4, 8), "C memory goes on after the slice");
            @unsafe.At<byte, uint>(s, 0, 16) = 0x01020304;
            Assert.AreEqual((byte)4, memory[16]);
        }
        finally
        {
            NativeMemory.Free(memory);
        }
    }

    [TestMethod]
    public void NothingIsAllocated()
    {
        slice<byte> s = Bytes(4096);
        ulong sum = Walk(s);
        long before = GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 100; i++)
            sum += Walk(s);

        Assert.AreEqual(0L, GC.GetAllocatedBytesForCurrentThread() - before, $"{sum}");
    }

    private static ulong Walk(slice<byte> s)
    {
        ulong sum = 0;

        for (nint i = 0; i < 4096; i += 8)
            sum += @unsafe.At<byte, ulong>(s, 0, i) ^= 0x5555;

        return sum;
    }
}
