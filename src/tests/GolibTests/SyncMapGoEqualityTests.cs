// SyncMapGoEqualityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Reflection;
using go;
using go.@internal;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using static go.@internal.sync_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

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

    // A pointer and an interface holding it, as converted code has them: strconv.Atoi's *NumError inside the adapter
    // go2cs-gen emitted for it, which compares its box by reference (AdapterImplTemplate). A pointer of its own each time.
    private static (ж<go.strconv_package.NumError> box, object adapter) pointer()
    {
        (_, error err) = go.strconv_package.Atoi("x"u8);
        Assert.IsInstanceOfType(err, typeof(IжAdapter), "premise: the error is held in the emitted adapter");
        return ((ж<go.strconv_package.NumError>)((IжAdapter)err).Box!, err);
    }

    private static void assertPanics(Action action, string message) =>
        StringAssert.Contains(Assert.ThrowsException<PanicException>(action).Message, message);

    [TestMethod]
    public void AnEntryStoredUnderAPointerIsFoundThroughAnInterfaceHoldingIt()
    {
        (ж<go.strconv_package.NumError> box, object adapter) = pointer();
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
        (ж<go.strconv_package.NumError> box, object adapter) = pointer();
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

    // GoEqualityComparer compares int, string and float64 keys itself and every other pair through AreEqual. The rule is
    // one: Go's type and then Go's ==, whichever box a key is in.
    [TestMethod]
    public void AKeysTypeAndValueDecideWhicheverBoxItIsIn()
    {
        map<object, nint> keys = new map<object, nint>
        {
            [(nint)1] = 1, [1L] = 2, [(@string)"s"] = 3, [0.0] = 4, [1.0] = 5, [true] = 6, [(byte)1] = 7, [1.0f] = 8,
            [go.time_package.January] = 9 // a named int, time.Month(1)
        };

        Assert.AreEqual((nint)9, len(keys));
        Assert.AreEqual((nint)9, keys[go.time_package.January]);
        Assert.AreEqual((nint)0, new map<object, nint> { [(nint)1] = 1 }[go.time_package.January], "a named int is another key");
        Assert.AreEqual((nint)1, keys[(nint)1]);
        Assert.AreEqual((nint)2, keys[1L]);
        Assert.AreEqual((nint)3, keys[(@string)new string('s', 1)]);
        Assert.AreEqual((nint)4, keys[-0.0]);
        Assert.AreEqual((nint)5, keys[1.0]);
        Assert.AreEqual((nint)6, keys[true]);
        Assert.AreEqual((nint)7, keys[(byte)1]);
        Assert.AreEqual((nint)8, keys[1.0f]);
        Assert.AreEqual((nint)0, keys[(nint)2]);
        Assert.AreEqual((nint)0, keys[1]);
        Assert.AreEqual((nint)0, keys[(@string)"t"]);
        Assert.AreEqual((nint)0, keys[2.0]);
    }

    // The comparer of a store with an installed hash (Go's whitebox tests replace keyHash) moves only the bucket: keys stay
    // equal as an unhooked store has them, by K's own equality for a concrete K, as `map` compares for an interface K.
    [TestMethod]
    public void AnInstalledHashLeavesEqualityAlone()
    {
        IEqualityComparer<@string> strings = hooked<@string>();
        Assert.IsTrue(strings.Equals("ab", (@string)new string(['a', 'b'])));
        Assert.IsFalse(strings.Equals("ab", "ac"));
        Assert.AreEqual(strings.GetHashCode("ab"), strings.GetHashCode("ac"), "premise: the installed hash collides");

        (ж<go.strconv_package.NumError> box, object adapter) = pointer();
        IEqualityComparer<object> interfaces = hooked<object>();
        Assert.IsTrue(interfaces.Equals(box, adapter));
        Assert.IsTrue(interfaces.Equals(adapter, box));
        Assert.IsFalse(interfaces.Equals(box, pointer().adapter));
        Assert.IsFalse(interfaces.Equals((nint)1, 1L));
        object nan = double.NaN;
        Assert.IsFalse(interfaces.Equals(nan, nan), "one boxed NaN is not equal to itself");

        static IEqualityComparer<K> hooked<K>()
        {
            Type definition = typeof(go.@internal.sync_package).GetNestedType("hookedHash`1", BindingFlags.NonPublic)!;
            Type hashFunc = typeof(go.@internal.sync_package).GetNestedType("hashFunc", BindingFlags.NonPublic)!;
            Func<@unsafe.Pointer, uintptr, uintptr> seven = static (_, _) => (uintptr)7;
            Delegate hash = Delegate.CreateDelegate(hashFunc, seven.Target, seven.Method);
            return (IEqualityComparer<K>)Activator.CreateInstance(definition.MakeGenericType(typeof(K)),
                BindingFlags.Instance | BindingFlags.NonPublic, null, [hash, (uintptr)0], null)!;
        }
    }

    // object.Equals is symmetric: a .NET collection asks whichever of the two it holds.
    [TestMethod]
    public void APointerEqualsTheInterfaceAdapterOverIt()
    {
        (ж<go.strconv_package.NumError> box, object adapter) = pointer();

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
        assertPanics(() => new slice<nint>(0, -1), "makeslice: cap out of range");
        assertPanics(() => new slice<EmptyStruct>(0, -1), "makeslice: cap out of range");

        // makeslice's order past .NET's array limit: the capacity while Go could allocate the length, then the length.
        nint big = (nint)1 << 33;
        assertPanics(() => new slice<byte>(big, 2), "makeslice: cap out of range");
        assertPanics(() => new slice<byte>(big, -1), "makeslice: cap out of range");
        assertPanics(() => go.slice<nint>.Make(big, 2), "makeslice: cap out of range");
        assertPanics(() => new slice<byte>((nint)1 << 49, 2), "makeslice: len out of range");
        assertPanics(() => new slice<nint>((nint)1 << 46, 2), "makeslice: len out of range");
        assertPanics(() => new slice<byte>(big), "makeslice: len out of range");
        Assert.AreEqual((nint)5, cap(new slice<nint>(5)));
        Assert.AreEqual((nint)5, cap(new slice<nint>(5, -1, 0)));
        Assert.AreEqual((nint)6, cap(new slice<nint>(5, 6)));
        Assert.AreEqual((nint)5, cap(go.slice<nint>.Make(5)));
    }
}
