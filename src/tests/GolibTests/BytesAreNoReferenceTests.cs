// BytesAreNoReferenceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A pointer to a field of a struct laid over bytes, <c>&amp;h.M</c> with <c>h := (*mesh)(unsafe.Pointer(&amp;b[0]))</c>, whose
/// C# type is a .NET reference or holds one: the bytes there are none. A read of them panics by name (J530). Taken for one,
/// a matrix of small integers named an address of no object, and the process ended with an access violation, which
/// nothing recovers.
/// </summary>
[TestClass]
public class BytesAreNoReferenceTests
{
    // Small integers: each pair of them is an address that a process can have.
    private static slice<byte> bytes()
    {
        slice<byte> b = new slice<byte>(64);

        for (int i = 0; i < b.Length; i += 4)
            b[i] = (byte)(i / 4 + 1);

        return b;
    }

    private static void refuses<T>(Func<ж<T>, object?> read)
    {
        ж<T> pointer = builtin.Ꮡ(bytes(), 0).Reinterpret<byte, T>();
        PanicException panic = Assert.ThrowsException<PanicException>(() => read(pointer), typeof(T).ToString());
        StringAssert.Contains(panic.Message, "a managed reference where Go stores words");
    }

    [TestMethod]
    public void AnArrayOfArrays()
    {
        refuses<array<array<int>>>(p => p.Value[0]);
        refuses<array<array<int>>>(p => p.ElementRef(0)[1]);
        refuses<array<array<array<byte>>>>(p => p.ValueSlot[1]);
        refuses<array<@string>>(p => p.Value.Length);
    }

    [TestMethod]
    public void AMapAndAChannel()
    {
        refuses<map<@string, nint>>(p => builtin.len(p.Value));
        refuses<channel<nint>>(p => builtin.len(p.Value));
    }

    [TestMethod]
    public void ASliceAStringAPointerAndAFunc()
    {
        refuses<slice<int>>(p => builtin.len(p.Value));
        refuses<@string>(p => builtin.len(p.Value));
        refuses<ж<int>>(p => p.Value.Value);
        refuses<Func<nint>>(p => p.Value());
    }

    [TestMethod]
    public void ANilPointerKeepsItsPanic()
    {
        ж<array<array<int>>> none = ((ж<byte>?)null).Reinterpret<byte, array<array<int>>>();
        PanicException panic = Assert.ThrowsException<PanicException>(() => none.Value);
        StringAssert.Contains(panic.Message, "nil pointer dereference");
    }
}
