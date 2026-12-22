// SyncMapGoEqualityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using go;
using go.@internal;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using static go.@internal.sync_package;

namespace GolibTests;

internal interface IGoEqualityProbe
{
    nint ID();
}

internal struct goEqualityTarget
{
    public nint Id;
}

// What go2cs-gen emits for a pointer held in an interface: the box, compared and hashed as the box.
internal sealed class goEqualityTargetжIGoEqualityProbe(ж<goEqualityTarget> box) : IGoEqualityProbe, IжAdapter
{
    public object? Box => box;

    public nint ID() => box.Value.Id;

    public override bool Equals(object? obj) => box.Equals(obj is IжAdapter adapter ? adapter.Box : obj);

    public override int GetHashCode() => box.GetHashCode();
}

/// <summary>
/// sync.Map (internal/sync's HashTrieMap[any, any]) compares keys and values with Go's <c>==</c> on interface values: the
/// dynamic value under whatever adapter it is held in. Its store used .NET's default comparer, so an entry stored under a
/// pointer was not found through an interface holding that pointer, an unhashable key was stored, and a NaN was found
/// again. The converted-program half is the InterfaceAssertionMapKey row; <c>make</c>'s is MakeSlicePanicRange.
/// </summary>
[TestClass]
public class SyncMapGoEqualityTests
{
    private static ж<HashTrieMap<object, object>> newMap() => new StandardBox<HashTrieMap<object, object>>(default(HashTrieMap<object, object>));

    private static (ж<goEqualityTarget> box, object adapter) pointer()
    {
        ж<goEqualityTarget> box = new StandardBox<goEqualityTarget>(new goEqualityTarget { Id = 1 });
        return (box, new goEqualityTargetжIGoEqualityProbe(box));
    }

    private static void assertPanics(Action action, string message) =>
        StringAssert.Contains(Assert.ThrowsException<PanicException>(action).Message, message);

    [TestMethod]
    public void AnEntryStoredUnderAPointerIsFoundThroughAnInterfaceHoldingIt()
    {
        (ж<goEqualityTarget> box, object adapter) = pointer();
        ж<HashTrieMap<object, object>> map = newMap();

        map.Store(box, "alice");
        Assert.AreEqual(((object)"alice", true), map.Load(adapter));
        Assert.AreEqual(((object)"alice", true), map.LoadOrStore(adapter, "bob"));
        Assert.IsFalse(map.Load(pointer().adapter).ok, "another pointer to an equal value is another key");
        map.Delete(adapter);
        Assert.IsFalse(map.Load(box).ok, "the delete through the interface left the entry");

        map.Store(adapter, "carol");
        Assert.AreEqual(((object)"carol", true), map.LoadAndDelete(box));
    }

    [TestMethod]
    public void ACompareAndSwapComparesTheDynamicValues()
    {
        (ж<goEqualityTarget> box, object adapter) = pointer();
        ж<HashTrieMap<object, object>> map = newMap();

        map.Store("k", box);
        Assert.IsFalse(map.CompareAndSwap("k", pointer().adapter, "other"));
        Assert.IsTrue(map.CompareAndSwap("k", adapter, adapter));
        Assert.IsTrue(map.CompareAndDelete("k", box));

        // The nil key has a slot of its own.
        map.Store(null!, box);
        Assert.IsTrue(map.CompareAndSwap(null!, adapter, adapter));
        Assert.IsTrue(map.CompareAndDelete(null!, box));

        // efaceeq answers false for two dynamic types, and asks for a type's `==` only when they are one.
        slice<nint> old = new(new nint[] { 1 });
        map.Store("k", (nint)1);
        Assert.IsFalse(map.CompareAndSwap("k", old, "other"));
        Assert.IsFalse(map.CompareAndDelete("k", old));
        map.Store("k", old);
        assertPanics(() => map.CompareAndSwap("k", old, "other"), "comparing uncomparable type []int");
    }

    [TestMethod]
    public void AnUnhashableKeyPanicsAsInGo()
    {
        ж<HashTrieMap<object, object>> map = newMap();
        slice<nint> key = new(new nint[] { 1 });

        assertPanics(() => map.Store(key, "v"), "runtime error: hash of unhashable type []int");
        assertPanics(() => map.Load(key), "runtime error: hash of unhashable type []int");
        assertPanics(() => map.Delete(key), "runtime error: hash of unhashable type []int");
    }

    // One boxed NaN is not equal to itself either, in sync.Map, in a map, and as a value a compare-and-swap compares.
    [TestMethod]
    public void ANaNIsNeverFoundAgain()
    {
        ж<HashTrieMap<object, object>> map = newMap();
        object nan = double.NaN;

        map.Store(nan, "v");
        Assert.IsFalse(map.Load(nan).ok);
        map.Store("k", nan);
        Assert.IsFalse(map.CompareAndSwap("k", nan, "other"));

        map<object, nint> plain = new map<object, nint> { [nan] = 1 };
        Assert.AreEqual((nint)0, plain[nan]);
        Assert.AreEqual((nint)1, len(plain));

        // A value type of its own has the same rule.
        ж<HashTrieMap<@string, double>> floats = new StandardBox<HashTrieMap<@string, double>>(default(HashTrieMap<@string, double>));
        floats.Store("k", double.NaN);
        Assert.IsFalse(floats.CompareAndSwap("k", double.NaN, 1));
        Assert.IsTrue(floats.Load("k").ok);
    }

    // object.Equals is symmetric: a .NET collection asks whichever of the two it holds.
    [TestMethod]
    public void APointerEqualsTheInterfaceAdapterOverIt()
    {
        (ж<goEqualityTarget> box, object adapter) = pointer();

        Assert.IsTrue(adapter.Equals(box));
        Assert.IsTrue(box.Equals(adapter));
        Assert.AreEqual(adapter.GetHashCode(), box.GetHashCode());
        Assert.IsFalse(box.Equals(pointer().adapter));
        Assert.IsTrue(new HashSet<object> { adapter }.Contains(box));
        Assert.IsTrue(new HashSet<object> { box }.Contains(adapter));
    }

    // -1 is the constructor's own mark for "no capacity given" and stays so where it is given with the third parameter, as
    // an assembly compiled against an earlier golib gives it.
    [TestMethod]
    public void AWrittenCapacityBelowTheLengthPanics()
    {
        foreach (nint capacity in new nint[] { 3, 0, -1, -7 })
        {
            assertPanics(() => new slice<nint>(5, capacity), "makeslice: cap out of range");
            assertPanics(() => new slice<EmptyStruct>(5, capacity), "makeslice: cap out of range");
            assertPanics(() => new slice<nint>(5, () => 1, capacity), "makeslice: cap out of range");
        }

        assertPanics(() => new slice<nint>(-1, -1), "makeslice: len out of range");
        Assert.AreEqual((nint)5, cap(new slice<nint>(5)));
        Assert.AreEqual((nint)5, cap(new slice<nint>(5, -1, 0)));
        Assert.AreEqual((nint)6, cap(new slice<nint>(5, 6)));
        Assert.AreEqual((nint)5, cap(go.slice<nint>.Make(5)));
    }
}
