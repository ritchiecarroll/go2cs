// KeptPointersTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// What weak.Make and runtime.SetFinalizer key and keep a pointer by (KeptPointers.cs, J524): one object for all pointers to one
/// place, whichever conversion made each, and a pointer that does not hold that object still. The WeakPointersOfConvertedPointers
/// row runs the packages themselves beside Go.
/// </summary>
[TestClass]
public class KeptPointersTests
{
    private struct Pair
    {
        internal long A;
        internal long B;
    }

    private static readonly Dictionary<string, Func<(object Storage, ж<byte> Made, ж<byte> Again)>> s_pointers = new()
    {
        ["element"] = static () =>
        {
            byte[] storage = new byte[16];
            slice<byte> s = new(storage);
            return (storage, Ꮡ(s, 3), Ꮡ(s, 3));
        },
        ["byte of an array"] = static () =>
        {
            ж<array<long>> box = Ꮡ(new array<long>(4));
            return (box.Value.Source!, box.Reinterpret<array<long>, byte>(), box.Reinterpret<array<long>, byte>());
        },
        ["byte of an array and of its first element"] = static () =>
        {
            ж<array<long>> box = Ꮡ(new array<long>(4));
            return (box.Value.Source!, box.Reinterpret<array<long>, byte>(), box.at<long>(0).Reinterpret<long, byte>());
        },
        ["byte of two arrays over one slice"] = static () =>
        {
            long[] storage = new long[4];
            slice<long> s = new(storage);
            return (storage, Ꮡ(go.array<long>.Alias(s, 4)).Reinterpret<array<long>, byte>(), Ꮡ(go.array<long>.Alias(s, 4)).Reinterpret<array<long>, byte>());
        },
        ["byte of a struct element"] = static () =>
        {
            Pair[] storage = new Pair[4];
            slice<Pair> s = new(storage);
            return (storage, Ꮡ(s, 2).Reinterpret<Pair, byte>(), Ꮡ(s, 2).Reinterpret<Pair, byte>());
        }
    };

    private static IEnumerable<object[]> Names => System.Linq.Enumerable.Select(s_pointers.Keys, name => new object[] { name });

    [TestMethod]
    [DynamicData(nameof(Names))]
    public void PointersToOnePlaceHaveOneKeyAndAreFoundByEachOther(string name)
    {
        (object storage, ж<byte> made, ж<byte> again) = s_pointers[name]();

        Assert.AreEqual(made, again);
        Assert.AreSame(storage, KeptPointers.KeyOf(made));
        Assert.AreSame(storage, KeptPointers.KeyOf(again));

        object kept = KeptPointers.Keep(made);
        Dictionary<object, int> index = new(KeptPointers.Comparer) { [kept] = 1 };

        Assert.IsTrue(index.ContainsKey(again));
        Assert.IsTrue(index.ContainsKey(KeptPointers.Keep(again)));

        ж<byte> restored = (ж<byte>)KeptPointers.Restore(kept);
        restored.Value = 7;

        Assert.AreEqual(made, restored);
        Assert.AreEqual((byte)7, again.Value);
    }

    [TestMethod]
    [DynamicData(nameof(Names))]
    public void AKeptPointerWhoseAddressIsTakenDoesNotKeepItsArray(string name)
    {
        ConditionalWeakTable<object, object> table = new();
        WeakReference storage = keep(name, table);

        for (int i = 0; i < 10 && storage.IsAlive; i++)
        {
            GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true);
            GC.WaitForPendingFinalizers();
        }

        Assert.IsFalse(storage.IsAlive, "the table's own pointer held its key still");
        GC.KeepAlive(table);
    }

    // The address is taken before the table has the pointer, and after, of the pointer that the table hands out.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference keep(string name, ConditionalWeakTable<object, object> table)
    {
        (object storage, ж<byte> made, _) = s_pointers[name]();
        Assert.AreNotEqual(0u, (nuint)(uintptr)made);

        object kept = KeptPointers.Keep(made);
        table.Add(KeptPointers.KeyOf(made), kept);
        Assert.AreEqual((nuint)(uintptr)made, (nuint)(uintptr)(ж<byte>)KeptPointers.Restore(kept));

        return new WeakReference(storage);
    }

    [TestMethod]
    public void APointerToAStructIsKeptItself()
    {
        ж<Pair> box = Ꮡ(new Pair { A = 1 });

        Assert.AreSame(box, KeptPointers.Keep(box));
        Assert.AreSame(box, KeptPointers.KeyOf(box));
        Assert.AreSame(box, KeptPointers.KeyOf(box.Reinterpret<Pair, byte>()));
    }

    // A struct that holds a reference has a number and no address: the pointer converted from it names the struct all the same.
    [TestMethod]
    public void APointerFromAStructWithAStringNamesTheStruct()
    {
        ж<(@string Name, nint N)> box = Ꮡ<(@string Name, nint N)>(("a", 1));
        ж<byte> made = (ж<byte>)(uintptr)box, again = (ж<byte>)(uintptr)box;

        Assert.AreEqual(made, again);
        Assert.AreEqual(made.GetHashCode(), again.GetHashCode());
        Assert.AreSame(box, KeptPointers.KeyOf(made));
        Assert.AreSame(box, made.ReferentObject);
    }
}
