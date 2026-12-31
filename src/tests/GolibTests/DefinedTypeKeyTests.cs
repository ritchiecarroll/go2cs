// DefinedTypeKeyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// A defined string, bool or channel type has no Equals or GetHashCode of its own, and .NET's work by reflection and box
/// what they compare. golib compares and hashes the value itself (DefinedEquality), so a lookup allocates nothing: in a
/// map, in an array or a struct that is the key, and in a generic ==. The behavioral row DefinedTypeMapKeys reads the
/// answers against go run.
/// </summary>
[TestClass]
public class DefinedTypeKeyTests
{
    // The shapes go2cs-gen writes: one field, the wrapper interface, and the == that an interface calls.
    private struct Name(@string value) : IGoStringWrapper<Name>, IGoEquatable
    {
        private @string m_value = value;

        Name IGoStringWrapper<Name>.FromString(@string value) => new(value);

        bool IGoEquatable.GoEquals(object? other) => other is Name value && m_value == value.m_value;
    }

    private struct Flag(bool value) : IGoBoolWrapper<Flag>, IGoEquatable
    {
        private bool m_value = value;

        Flag IGoBoolWrapper<Flag>.FromBool(bool value) => new(value);

        bool IGoBoolWrapper<Flag>.ToBool(Flag value) => value.m_value;

        bool IGoEquatable.GoEquals(object? other) => other is Flag value && m_value == value.m_value;
    }

    // A type that states its own equality keeps it: Go has none like this, a hand-written type may.
    private struct Folded(@string value) : IGoStringWrapper<Folded>, IEquatable<Folded>
    {
        private @string m_value = value;

        Folded IGoStringWrapper<Folded>.FromString(@string value) => new(value);

        public bool Equals(Folded other) => m_value.ToString().Equals(other.m_value.ToString(), StringComparison.OrdinalIgnoreCase);

        public override bool Equals(object? obj) => obj is Folded other && Equals(other);

        public override int GetHashCode() => StringComparer.OrdinalIgnoreCase.GetHashCode(m_value.ToString());
    }

    // A generated struct's equality: == on each field, and golib's HashCode over them.
    private struct Pair(Name name, nint id) : IEquatable<Pair>
    {
        private Name m_name = name;
        private nint m_id = id;

        public bool Equals(Pair other) => builtin.AreEqual(m_name, other.m_name) && m_id == other.m_id;

        public override bool Equals(object? obj) => obj is Pair other && Equals(other);

        public override int GetHashCode() => go.golib.HashCode.Combine(m_name, m_id);
    }

    private static Name Text(string value) => new((@string)value);

    // The bytes a hundred lookups allocate, after the first.
    private static long Allocated<K>(K stored, K equal)
    {
        map<K, nint> m = new() { [stored] = 7 };
        Assert.AreEqual((nint)7, m[equal], typeof(K).Name);

        long before = GC.GetAllocatedBytesForCurrentThread();
        nint sum = 0;

        for (int i = 0; i < 100; i++)
            sum += m[equal];

        long bytes = GC.GetAllocatedBytesForCurrentThread() - before;
        Assert.AreEqual((nint)700, sum, typeof(K).Name);
        return bytes;
    }

    [TestMethod]
    public void ALookupByADefinedTypeAllocatesNothing()
    {
        channel<nint> c = new(1);

        Assert.AreEqual(0, Allocated<@string>("key", "key"), "string, the control");
        Assert.AreEqual(0, Allocated(Text("key"), Text("key")), "defined string");
        Assert.AreEqual(0, Allocated(new Flag(true), new Flag(true)), "defined bool");
        Assert.AreEqual(0, Allocated(c, c), "channel");
        Assert.AreEqual(0, Allocated(new Pair(Text("key"), 1), new Pair(Text("key"), 1)), "a struct with a defined string");
    }

    // An interface key is a box already; the lookup makes no other.
    [TestMethod]
    public void ALookupByAnInterfaceThatHoldsADefinedTypeAllocatesNothing()
    {
        Assert.AreEqual(0, Allocated<object>((@string)"key", (@string)"key"), "string, the control");
        Assert.AreEqual(0, Allocated<object>(Text("key"), Text("key")), "defined string");
        Assert.AreEqual(0, Allocated<object>(new Flag(true), new Flag(true)), "defined bool");
    }

    private sealed class Shell(object value) : IValueAdapter
    {
        public object? Value => value;
    }

    // A value of another package's type is held by an adapter when an interface of this package holds it.
    [TestMethod]
    public void AnAdapterAndTheValueInItAreOneKey()
    {
        map<object, nint> m = new() { [Text("key")] = 1, [new Flag(true)] = 2 };

        Assert.AreEqual((nint)1, m[new Shell(Text("key"))]);
        Assert.AreEqual((nint)2, m[new Shell(new Flag(true))]);
        Assert.AreEqual((nint)0, m[new Shell((@string)"key")]);

        m[new Shell(Text("key"))] = 3;
        Assert.AreEqual((nint)3, m[Text("key")]);
        Assert.AreEqual((nint)2, m.Count);
    }

    private sealed class InterfaceShell(object? value) : IInterfaceAdapter
    {
        public object? Value => value;
    }

    private sealed class PointerShell(object? box) : IжAdapter
    {
        public object? Box => box;
    }

    // The hash is asked for by the type of each layer, so every order of the layers has to end at the value that Go hashes.
    [TestMethod]
    public void AKeyIsOneKeyInEveryAdapter()
    {
        ж<nint> pointer = builtin.Ꮡ((nint)1), other = builtin.Ꮡ((nint)1);
        map<object, nint> m = new() { [pointer] = 1, [Text("key")] = 2, [(@string)"key"] = 3, [new Pair(Text("key"), 1)] = 4 };

        Assert.AreEqual((nint)1, m[new PointerShell(pointer)]);
        Assert.AreEqual((nint)1, m[new InterfaceShell(pointer)]);
        Assert.AreEqual((nint)1, m[new InterfaceShell(new InterfaceShell(new PointerShell(pointer)))]);
        Assert.AreEqual((nint)0, m[other]);
        Assert.AreEqual((nint)0, m[new PointerShell(other)]);
        Assert.AreEqual((nint)2, m[new InterfaceShell(new Shell(Text("key")))]);
        Assert.AreEqual((nint)3, m[new InterfaceShell((@string)"key")]);
        Assert.AreEqual((nint)4, m[new InterfaceShell(new Shell(new Pair(Text("key"), 1)))]);

        m[new InterfaceShell(new PointerShell(pointer))] = 5;
        Assert.AreEqual((nint)5, m[pointer]);
        Assert.AreEqual((nint)4, m.Count);
    }

    [TestMethod]
    public void AKeyThatGoCannotHashIsRefusedInEveryAdapter()
    {
        map<object, nint> m = new() { [(nint)1] = 1 };
        slice<nint> key = new nint[] { 1 };

        foreach (object value in new object[] { key, new Shell(key), new InterfaceShell(key), new InterfaceShell(new Shell(key)) })
        {
            Exception refusal = Assert.ThrowsException<PanicException>(() => m[value]);
            StringAssert.Contains(refusal.Message, "hash of unhashable type []int");
        }
    }

    [TestMethod]
    public void ALookupByAnArrayMakesNoBox()
    {
        array<nint> a = new nint[] { 1, 2 }, same = new nint[] { 1, 2 };
        Assert.IsTrue(EqualityComparer<array<nint>>.Default.Equals(a, same));

        long before = GC.GetAllocatedBytesForCurrentThread();
        bool equal = EqualityComparer<array<nint>>.Default.Equals(a, same);
        long bytes = GC.GetAllocatedBytesForCurrentThread() - before;

        Assert.IsTrue(equal);
        Assert.AreEqual(0, bytes);
    }

    [TestMethod]
    public void AnArrayOfADefinedTypeComparesAndHashesWithoutABox()
    {
        array<Name> a = new[] { Text("a"), Text("b") }, same = new[] { Text("a"), Text("b") }, other = new[] { Text("b"), Text("a") };
        _ = a == same && a.GetHashCode() == same.GetHashCode();

        long before = GC.GetAllocatedBytesForCurrentThread();
        bool equal = a == same, hashes = a.GetHashCode() == same.GetHashCode(), unequal = a == other;
        long bytes = GC.GetAllocatedBytesForCurrentThread() - before;

        Assert.IsTrue(equal && hashes);
        Assert.IsFalse(unequal);
        Assert.AreEqual(0, bytes);
    }

    [TestMethod]
    public void AGenericCompareOfADefinedTypeAllocatesNothing()
    {
        Name a = Text("a"), same = Text("a"), other = Text("b");
        _ = builtin.AreEqual(a, same);

        long before = GC.GetAllocatedBytesForCurrentThread();
        bool equal = builtin.AreEqual(a, same), unequal = builtin.AreEqual(a, other);
        long bytes = GC.GetAllocatedBytesForCurrentThread() - before;

        Assert.IsTrue(equal);
        Assert.IsFalse(unequal);
        Assert.AreEqual(0, bytes);
    }

    [TestMethod]
    public void ATypeThatStatesItsOwnEqualityKeepsIt()
    {
        map<Folded, nint> m = new() { [new Folded("Key")] = 1 };

        Assert.AreEqual((nint)1, m[new Folded("KEY")]);
        Assert.IsTrue(builtin.AreEqual(new Folded("a"), new Folded("A")));
        Assert.IsFalse(DefinedEquality.Applies<Folded>());
    }

    [TestMethod]
    public void OnlyTheseTypesAreReadInPlace()
    {
        Assert.IsTrue(DefinedEquality.Applies<Name>());
        Assert.IsTrue(DefinedEquality.Applies<Flag>());
        Assert.IsTrue(DefinedEquality.Applies<channel<@string>>());
        Assert.IsFalse(DefinedEquality.Applies<@string>());
        Assert.IsFalse(DefinedEquality.Applies<bool>());
        Assert.IsFalse(DefinedEquality.Applies<nint>());
        Assert.IsFalse(DefinedEquality.Applies<Pair>());
        Assert.IsFalse(DefinedEquality.Applies<object>());
        Assert.IsFalse(DefinedEquality.Applies<array<Name>>());
    }

    [TestMethod]
    public void ANilChannelIsOneKey()
    {
        channel<nint> c = new(1), d = new(1);
        map<channel<nint>, nint> m = new() { [default] = 1, [c] = 2, [d] = 3 };

        Assert.AreEqual((nint)3, m.Count);
        Assert.AreEqual((nint)1, m[default]);
        Assert.AreEqual((nint)2, m[c]);
        Assert.AreEqual((nint)3, m[d]);
    }
}
