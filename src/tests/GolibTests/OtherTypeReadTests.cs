// OtherTypeReadTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using abi = go.@internal.abi_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Go values read through a pointer to a type of the program's own that has the same memory: a slice as a struct whose Data is a
/// <c>*byte</c>, a func variable as a func of another parameter type, and a map's type descriptor as a struct that repeats
/// Go's layout of it, for the hash function in it (golib's SliceHeaderBox, FuncViewBox and DescriptorViews). The behavioral
/// rows TypedSliceHeaders, FuncReadAsOtherFunc and MapTypeHashFunc compare the same with Go; here are the refusals and the parts that a
/// program cannot see.
/// </summary>
[TestClass]
public class OtherTypeReadTests
{
    private struct BytesHeader
    {
        public ж<byte> Data;
        public nint Len;
        public nint Cap;
    }

    // The fields of internal/abi's Type, and those behind it of a map's.
    private struct TypeWords
    {
        public uintptr Size;
        public uintptr PtrBytes;
        public uint Hash;
        public byte TFlag;
        public byte Align;
        public byte FieldAlign;
        public byte Kind;
        public Func<@unsafe.Pointer, @unsafe.Pointer, bool> Equal;
        public ж<byte> GCData;
        public int Str;
        public int PtrToThis;
    }

    private struct MapWords
    {
        public TypeWords Type;
        public ж<TypeWords> Key;
        public ж<TypeWords> Elem;
        public ж<TypeWords> Group;
        public Func<@unsafe.Pointer, uintptr, uintptr> Hasher;
        public uintptr GroupSize;
        public uintptr SlotSize;
        public uintptr ElemOff;
        public uint Flags;
    }

    private struct StructWords
    {
        public TypeWords Type;
        public ж<byte> PkgPath;
        public slice<uintptr> Fields;
    }

    private static ж<T> At<T>(T value)
    {
        heap(value, out ж<T> Ꮡvalue);
        return Ꮡvalue;
    }

    private static string Refusal(Action action) => Assert.ThrowsException<PanicException>(action).Message;

    [TestMethod]
    public void ASliceIsAHeaderWithATypedData()
    {
        ж<slice<byte>> Ꮡs = At(new slice<byte>("hello"u8.ToArray()));
        ж<BytesHeader> h = Ꮡs.Reinterpret<slice<byte>, BytesHeader>();

        Assert.AreEqual(5, (int)h.Value.Len);
        Assert.AreEqual((byte)'h', h.Value.Data.Value);

        h.Value.Data.Value = (byte)'j';
        Assert.AreEqual((byte)'j', Ꮡs.Value[0], "Data points at the slice's own array");

        slice<byte> back = At(h.Value).Reinterpret<BytesHeader, slice<byte>>().Value;
        back[1] = (byte)'u';
        Assert.AreEqual((byte)'u', Ꮡs.Value[1], "and a slice read from the header shares it");
    }

    [TestMethod]
    public void AFuncVariableIsReadAsAFuncOfAnotherParameter()
    {
        ж<Func<ulong, uintptr>> Ꮡf = At<Func<ulong, uintptr>>(static n => (uintptr)(nuint)(n + 1));
        ж<Func<nint, uintptr>> other = Ꮡf.Reinterpret<Func<ulong, uintptr>, Func<nint, uintptr>>();

        Assert.AreEqual((nuint)6, (nuint)other.Value(5));
        Assert.AreSame(other.Value, other.Value, "one variable gives one func");

        Ꮡf.Value = static n => (uintptr)(nuint)(n * 2);
        Assert.AreEqual((nuint)10, (nuint)other.Value(5), "the pointer sees what the variable holds now");

        Ꮡf.Value = null!;
        Assert.IsNull(other.Value);
    }

    [TestMethod]
    public void AFuncWithItsParameterInAnotherRegisterIsRefusedByName()
    {
        ж<Func<ulong, uintptr>> Ꮡf = At<Func<ulong, uintptr>>(static n => (uintptr)(nuint)n);

        StringAssert.Contains(Refusal(() => _ = Ꮡf.Reinterpret<Func<ulong, uintptr>, Func<double, uintptr>>().Value), "not passed in the same registers");
        StringAssert.Contains(Refusal(() => _ = Ꮡf.Reinterpret<Func<ulong, uintptr>, Func<uint, uintptr>>().Value), "not passed in the same registers");
        StringAssert.Contains(Refusal(() => _ = Ꮡf.Reinterpret<Func<ulong, uintptr>, Func<ulong, ulong, uintptr>>().Value), "another number of parameters or results");
    }

    private static MapWords WordsOf(object map) => abi.TypeOf(map).Reinterpret<abi.Type, MapWords>().Value;

    [TestMethod]
    public void AMapsDescriptorHasGosWords()
    {
        MapWords words = WordsOf(new map<@string, int>());

        // unsafe.Sizeof and the like of Go 1.26 on a 64-bit system.
        Assert.AreEqual((nuint)8, (nuint)words.Type.Size);
        Assert.AreEqual((byte)21, words.Type.Kind & 31);
        Assert.IsNull(words.Type.Equal, "a map is not comparable");
        Assert.AreEqual((nuint)16, (nuint)words.Key.Value.Size);
        Assert.AreEqual((byte)24, words.Key.Value.Kind & 31);
        Assert.AreEqual((nuint)4, (nuint)words.Elem.Value.Size);
        Assert.AreEqual((nuint)24, (nuint)words.SlotSize);
        Assert.AreEqual((nuint)16, (nuint)words.ElemOff);
        Assert.AreEqual((nuint)(8 + 8 * 24), (nuint)words.GroupSize);
    }

    [TestMethod]
    public void AMapsHasherReadsTheKeyAtThePointer()
    {
        var hasher = WordsOf(new map<@string, int>()).Hasher;

        nuint first = Hash("ab" + "c", 1), again = Hash(new string(['a', 'b', 'c']), 1);

        Assert.AreEqual(first, again, "equal keys have equal hashes");
        Assert.AreNotEqual(first, Hash("abd", 1));
        Assert.AreNotEqual(first, Hash("abc", 2), "the seed counts");

        Parallel.For(0, 1000, i => Assert.AreEqual(Hash($"k{i}", 3), Hash($"k{i}", 3)));

        nuint Hash(string key, nuint seed) => (nuint)hasher(@unsafe.Pointer.FromPinnedBox(At<@string>(key)), (uintptr)seed);
    }

    [TestMethod]
    public void ADescriptorsEqualComparesTheValues()
    {
        var equal = WordsOf(new map<double, int>()).Key.Value.Equal;

        Assert.IsTrue(equal(@unsafe.Pointer.FromPinnedBox(At(0.0)), @unsafe.Pointer.FromPinnedBox(At(-0.0))));
        Assert.IsFalse(equal(@unsafe.Pointer.FromPinnedBox(At(double.NaN)), @unsafe.Pointer.FromPinnedBox(At(double.NaN))));
    }

    [TestMethod]
    public void AStructsFieldsInItsDescriptorAreRefused()
    {
        object value = new BytesHeader();

        Assert.IsTrue(Refusal(() => _ = abi.TypeOf(value).Reinterpret<abi.Type, StructWords>().Value).Length > 0);
        Assert.AreEqual((nuint)24, (nuint)abi.TypeOf(value).Reinterpret<abi.Type, TypeWords>().Value.Size, "the common words are there");
    }
}
