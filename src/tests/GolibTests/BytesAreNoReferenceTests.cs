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

    // Go's nil is a word of zero: three words, the outer two filled.
    [TestMethod]
    public void AZeroWordIsANilMapOrChannel()
    {
        slice<ulong> words = new slice<ulong>([1, 0, 2]);

        ж<map<@string, nint>> m = builtin.Ꮡ(words, 1).Reinterpret<ulong, map<@string, nint>>();
        Assert.AreEqual(0, builtin.len(m.Value));
        Assert.IsTrue(m.ValueSlot == default(NilType));
        m.Value = default;

        ж<channel<nint>> c = builtin.Ꮡ(words, 1).Reinterpret<ulong, channel<nint>>();
        channel<nint> copy = c.Value;
        GC.Collect();
        Assert.AreEqual(0, builtin.len(copy));
        c.Value = default;

        Assert.AreEqual(1ul, words[0]);
        Assert.AreEqual(2ul, words[2], "the word behind a channel is not the channel's");
    }

    private struct OnlyHere;

    [TestMethod]
    public void AMapOrAChannelThatIsStoredIsRefusedByTheNextRead()
    {
        slice<ulong> words = new slice<ulong>(3);

        builtin.Ꮡ(words, 0).Reinterpret<ulong, map<@string, nint>>().Value = new map<@string, nint>();
        Assert.ThrowsException<PanicException>(() => builtin.len(builtin.Ꮡ(words, 0).Reinterpret<ulong, map<@string, nint>>().Value));

        // An element type of its own: the refusal holds for each nil channel of the type in memory.
        builtin.Ꮡ(words, 1).Reinterpret<ulong, channel<OnlyHere>>().Value = new channel<OnlyHere>(1);
        Assert.ThrowsException<PanicException>(() => builtin.len(builtin.Ꮡ(words, 1).Reinterpret<ulong, channel<OnlyHere>>().Value));
        Assert.AreEqual(0ul, words[2]);
    }

    [TestMethod]
    public void ASliceAndAString()
    {
        refuses<slice<int>>(p => builtin.len(p.Value));
        refuses<@string>(p => builtin.len(p.Value));
    }

    // So is a func the one that its word names (GoFuncCookie), and no other number is a func.
    [TestMethod]
    public void AFuncIsTheOneThatItsWordNames()
    {
        Func<nint> seven = static () => 7;
        slice<ulong> words = new slice<ulong>([0, GoFuncCookie.Of(seven)]);

        Assert.IsNull(builtin.Ꮡ(words, 0).Reinterpret<ulong, Func<nint>>().ValueSlot);
        Assert.AreEqual((nint)7, builtin.Ꮡ(words, 1).Reinterpret<ulong, Func<nint>>().Value());

        ж<Func<nint>> none = builtin.Ꮡ(bytes(), 0).Reinterpret<byte, Func<nint>>();
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => none.Value()).Message, "is not a func word");
    }

    // What a word can hold of a pointer is its number, and a read of the pointer is (*T)(unsafe.Pointer(number)), as in Go
    // (PointerWordViews.cs). A word of zero is nil. The words of the last buffer name no memory, so the test reads through none.
    [TestMethod]
    public void APointerIsTheOneThatItsNumberNames()
    {
        ж<int> kept = builtin.Ꮡ(7);
        slice<ulong> words = new slice<ulong>([0, ((uintptr)kept).Value, 1]);

        Assert.IsNull(builtin.Ꮡ(words, 0).Reinterpret<ulong, ж<int>>().ValueSlot);
        Assert.IsTrue(builtin.Ꮡ(words, 1).Reinterpret<ulong, ж<int>>().Value.Equals(kept));
        Assert.AreEqual(7, builtin.Ꮡ(words, 1).Reinterpret<ulong, ж<int>>().Value.Value);

        ж<int> named = builtin.Ꮡ(bytes(), 0).Reinterpret<byte, ж<int>>().Value;
        Assert.AreEqual((2ul << 32) | 1, ((uintptr)named).Value, "the first eight bytes, little endian");
    }

    // Zeros as well: a store goes through the same reference as a read, and golib's slice, for one, is wider than Go's header.
    [TestMethod]
    public void AnyOtherReferenceIsRefusedOverZerosToo()
    {
        refuses<slice<int>>(p => p.ValueSlot);
        refuses<@string>(p => p.Value);
        refuses<object>(p => p.ValueSlot);
        refuses<array<array<int>>>(p => p.ValueSlot);

        static void refuses<T>(Func<ж<T>, object?> read)
        {
            ж<T> pointer = builtin.Ꮡ(new slice<byte>(64), 0).Reinterpret<byte, T>();
            PanicException panic = Assert.ThrowsException<PanicException>(() => read(pointer), typeof(T).ToString());
            StringAssert.Contains(panic.Message, "a managed reference where Go stores words");
        }
    }

    [TestMethod]
    public void ANilPointerKeepsItsPanic()
    {
        ж<array<array<int>>> none = ((ж<byte>?)null).Reinterpret<byte, array<array<int>>>();
        PanicException panic = Assert.ThrowsException<PanicException>(() => none.Value);
        StringAssert.Contains(panic.Message, "nil pointer dereference");
    }
}
