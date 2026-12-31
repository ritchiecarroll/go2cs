// LinkedMapStoresTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// A map read as another map type of one layout, <c>*(*map[core.Name]Q)(unsafe.Pointer(&amp;m))</c>, is the same map: what is
/// stored, deleted or cleared through one is seen through the other (issue 103).
/// </summary>
[TestClass]
public class LinkedMapStoresTests
{
    private readonly record struct NameA(@string Value);

    private readonly record struct NameB(@string Value);

    private struct QuantityA { public long I; public ж<int>? F; public @string U; }

    private struct QuantityB { public long I; public ж<int>? F; public @string U; }

    private struct HolderA { public nint N; public map<NameA, QuantityA> Limits; }

    private struct HolderB { public nint N; public map<NameB, QuantityB> Limits; }

    private struct WrapA { public map<NameA, int> Value; }

    private struct PointerA { public ж<QuantityA> To; }

    private struct PointerB { public ж<QuantityB> To; }

    private static NameA A(string name) => new(name);

    private static NameB B(string name) => new(name);

    private static map<TKey2, TValue2> Read<TKey1, TValue1, TKey2, TValue2>(map<TKey1, TValue1> m) where TKey1 : notnull where TKey2 : notnull =>
        Ꮡ(m).Reinterpret<map<TKey1, TValue1>, map<TKey2, TValue2>>().Value;

    [TestMethod]
    public void AStoreAndADeleteAreSeenThroughBoth()
    {
        map<NameA, QuantityA> m = new() { [A("cpu")] = new QuantityA { I = 1, U = "m" }, [A("mem")] = new QuantityA { I = 2 } };
        map<NameB, QuantityB> v = Read<NameA, QuantityA, NameB, QuantityB>(m);

        Assert.AreEqual(2, v.Count);
        Assert.AreEqual(1L, v[B("cpu")].I);
        Assert.AreEqual("m", v[B("cpu")].U.ToString());

        v[B("new")] = new QuantityB { I = 3 };
        Assert.IsTrue(v.Remove(B("mem")));
        m[A("back")] = new QuantityA { I = 4 };
        m.Set(A("cpu"), new QuantityA { I = 5 });

        Assert.AreEqual(3L, m[A("new")].I);
        Assert.IsFalse(m.ContainsKey(A("mem")));
        Assert.AreEqual(4L, v[B("back")].I);
        Assert.AreEqual(5L, v[B("cpu")].I);
        Assert.AreEqual(3, m.Count);
        Assert.AreEqual(3, v.Count);

        for (int i = 0; i < 1000; i++)
        {
            if (i % 2 == 0)
                m[A($"k{i}")] = new QuantityA { I = i };
            else
                v[B($"k{i}")] = new QuantityB { I = i };
        }

        Assert.AreEqual(1003, m.Count);
        Assert.IsTrue(m.All(entry => v[B(entry.Key.Value.ToString())].I == entry.Value.I));
        Assert.IsTrue(v.All(entry => m[A(entry.Key.Value.ToString())].I == entry.Value.I));

        v.Clear();
        Assert.AreEqual(0, m.Count);
        m.Add(A("x"), default);
        Assert.IsTrue(v.ContainsKey(B("x")));
        Assert.ThrowsException<ArgumentException>(() => v.Add(B("x"), default));
    }

    [TestMethod]
    public void EveryReadOfOneMapIsThatMap()
    {
        map<NameA, int> m = new() { [A("a")] = 1 };
        map<NameB, int> v = Read<NameA, int, NameB, int>(m), w = Read<NameA, int, NameB, int>(m);
        map<@string, int> s = Read<NameB, int, @string, int>(v);

        Assert.IsTrue(v == w);
        v[B("b")] = 2;
        s["c"] = 3;

        Assert.AreEqual(2, w[B("b")]);
        Assert.AreEqual(3, m[A("c")]);
        Assert.AreEqual(3, v[B("c")]);
        Assert.AreEqual(3, s.Count);
        Assert.IsTrue(Read<@string, int, NameA, int>(s) == m);
    }

    [TestMethod]
    public void TheSlotIsShared()
    {
        ж<map<NameA, int>> slot = Ꮡ(default(map<NameA, int>));
        ж<map<NameB, int>> view = slot.Reinterpret<map<NameA, int>, map<NameB, int>>();

        Assert.IsTrue(view.Value == nil);
        Assert.AreEqual(0, view.Value.Count);
        Assert.IsFalse(view.Value.TryGetValue(B("z"), out _));
        Assert.ThrowsException<PanicException>(() => view.Value.Set(B("z"), 1));

        view.Value = new map<NameB, int> { [B("z")] = 5 };
        Assert.AreEqual(5, slot.Value[A("z")]);
        slot.Value[A("y")] = 6;
        Assert.AreEqual(6, view.Value[B("y")]);

        slot.Value = default;
        Assert.IsTrue(view.Value == nil);
    }

    [TestMethod]
    public void AStructAndASliceThatHoldTheMapShareIt()
    {
        ж<HolderA> holder = Ꮡ(new HolderA { N = 1, Limits = new map<NameA, QuantityA> { [A("cpu")] = new QuantityA { I = 1 } } });
        ref HolderB view = ref holder.Reinterpret<HolderA, HolderB>().Value;
        Assert.AreEqual(1L, view.Limits[B("cpu")].I);
        view.Limits.Set(B("mem"), new QuantityB { I = 2 });
        Assert.AreEqual(2L, holder.Value.Limits[A("mem")].I);

        slice<HolderA> items = new([holder.Value]);
        slice<HolderB> read = Ꮡ(items).Reinterpret<slice<HolderA>, slice<HolderB>>().Value;
        read[0].Limits.Set(B("disk"), new QuantityB { I = 3 });
        Assert.AreEqual(3L, holder.Value.Limits[A("disk")].I);

        map<@string, map<NameA, int>> outer = new() { ["o"] = new map<NameA, int> { [A("a")] = 1 } };
        map<@string, map<NameB, int>> outerView = Read<@string, map<NameA, int>, @string, map<NameB, int>>(outer);
        outerView["o"].Set(B("b"), 2);
        Assert.AreEqual(2, outer["o"][A("b")]);

        WrapA wrapped = new() { Value = new map<NameA, int> { [A("a")] = 1 } };
        Ꮡ(wrapped).Reinterpret<WrapA, map<NameB, int>>().Value[B("b")] = 2;
        Assert.AreEqual(2, wrapped.Value[A("b")]);
    }

    [TestMethod]
    public void ARangeSeesWhatTheOtherTypeDeletes()
    {
        map<NameA, int> m = new();

        for (int i = 0; i < 20; i++)
            m[A($"k{i}")] = i;

        map<NameB, int> v = Read<NameA, int, NameB, int>(m);
        int visited = 0;

        foreach (KeyValuePair<NameB, int> entry in (IEnumerable<KeyValuePair<NameB, int>>)v)
        {
            visited++;

            foreach (NameA key in m.Select(static pair => pair.Key).Where(key => key.Value.ToString() != entry.Key.Value.ToString()).ToArray())
                m.Remove(key);
        }

        Assert.AreEqual(1, visited);
        Assert.AreEqual(1, v.Count);
    }

    [TestMethod]
    public void ANilKeyIsStoredAndDeletedInBoth()
    {
        map<object, NameA> m = new() { [null!] = A("nil"), ["a"] = A("a") };
        map<object, NameB> v = Read<object, NameA, object, NameB>(m);
        Assert.AreEqual("nil", v[null!].Value.ToString());
        Assert.AreEqual(2, v.Count);
        v[null!] = B("other");
        Assert.AreEqual("other", m[null!].Value.ToString());
        Assert.IsTrue(m.Remove(null!));
        Assert.IsFalse(v.ContainsKey(null!));
    }

    [TestMethod]
    public void AReplacedKeyIsReplacedInBoth()
    {
        map<double, NameA> m = new() { [0.0] = A("a") };
        map<double, NameB> v = Read<double, NameA, double, NameB>(m);
        v[-0.0] = B("b");
        Assert.AreEqual(1, m.Count);
        Assert.IsTrue(double.IsNegative(m.Single().Key));
        Assert.AreEqual("b", m[0.0].Value.ToString());
    }

    [TestMethod]
    public void ManyGoroutinesMayReadItFirst()
    {
        for (int round = 0; round < 200; round++)
        {
            map<NameA, int> m = new();

            for (int i = 0; i < 50; i++)
                m[A($"k{i}")] = i;

            int[] sums = new int[8];
            Parallel.For(0, sums.Length, index => sums[index] = Read<NameA, int, NameB, int>(m).Sum(static entry => entry.Value));
            Assert.IsTrue(sums.All(static sum => sum == 49 * 25), string.Join(" ", sums));
        }
    }

    // A pointer to another type, and a string beside a number, are not one layout here: refused by name, as a slice of them is.
    [TestMethod]
    public void MapsOfDifferentLayoutsAreRefused()
    {
        Refused(() => Read<@string, ж<QuantityA>, @string, ж<QuantityB>>(new map<@string, ж<QuantityA>> { ["a"] = Ꮡ(new QuantityA { I = 1 }) }).Count);
        Refused(() => Read<@string, PointerA, @string, PointerB>(new map<@string, PointerA> { ["a"] = new PointerA { To = Ꮡ(new QuantityA { I = 1 }) } }).Count);
        Refused(() => Read<@string, int, @string, long>(new map<@string, int> { ["a"] = 1 }).Count);
        Refused(() => Read<@string, int, long, int>(new map<@string, int> { ["a"] = 1 }).Count);

        static void Refused(Func<int> read)
        {
            int entries;

            try
            {
                entries = read();
            }
            catch (PanicException panic)
            {
                StringAssert.Contains(panic.Message, "dereference of a managed pointer with no address");
                return;
            }

            Assert.Fail($"read {entries} entries");
        }
    }
}
