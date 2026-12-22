// MapLinknameForwardTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The bodies the //go:linkname map and allocation pulls of github.com/modern-go/reflect2 forward to (T36
/// MAP-FORWARDS): reflect_package.GoLinknameMapiterinit, GoLinknameMapiternext, GoLinknameMakemap,
/// GoLinknameMapassign, GoLinknameMapaccess and GoLinknameUnsafeNew, called as reflect2 calls its pulls, with the Data
/// word of a reflect.Type interface as the type word; and typedmemmove's read-through of a slot holding a map's word.
/// </summary>
/// <remarks>
/// Criteria: a made map's word is the word a load from a map variable reads, and a copy out of a slot holding it lands
/// the same map; assign and access go through the map; a range visits every entry once and then writes nil to both
/// words; a nil map ranges over nothing, answers nil to an access and panics on an assign as Go does; an iterator no
/// mapiterinit started, a type word that names no map, and a destination slot holding a map's word are refused by
/// name. unsafe_NewArray answers element 0 of a new backing and typedslicecopy copies the shorter length. The rows
/// ReflectMapLinknamePull and ReflectSliceLinknamePull drive the converted pulls end to end.
/// </remarks>
[TestClass]
public class MapLinknameForwardTests
{
    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    // reflect2's rtype word: the Data word of the reflect.Type interface for v's type.
    private static @unsafe.Pointer RTypeOf(object v)
    {
        builtin.heap((object?)reflect.TypeOf(v), out ж<object?> t);
        return t.Reinterpret<object?, Eface>().Value.data;
    }

    private static @unsafe.Pointer MapType => RTypeOf(default(map<@string, nint>));

    private static @unsafe.Pointer Word<T>(T value) => @unsafe.Pointer.FromBoxObject(new StandardBox<T>(value));

    private static T Read<T>(@unsafe.Pointer word) => ((ж<T>)word.RetainedSource!).Value;

    private static map<@string, nint> MapOf(params (string key, nint value)[] entries) =>
        new(entries.Select(e => new KeyValuePair<@string, nint>(e.key, e.value)));

    private static List<string> Range(@unsafe.Pointer m)
    {
        object it = new();
        @unsafe.Pointer key = default!, elem = default!;
        reflect.GoLinknameMapiterinit(MapType, m, it, ref key, ref elem);
        List<string> got = [];

        while (key != nil)
        {
            Assert.IsTrue(elem != nil, "a live key comes with a live elem");
            got.Add($"{Read<@string>(key)}={Read<nint>(elem)}");
            reflect.GoLinknameMapiternext(it, ref key, ref elem);
        }

        Assert.IsTrue(elem == nil, "past the end both words are nil");
        reflect.GoLinknameMapiternext(it, ref key, ref elem);
        Assert.IsTrue(key == nil && elem == nil, "an iterator past the end stays there");
        got.Sort(System.StringComparer.Ordinal);
        return got;
    }

    [TestMethod]
    public void AMadeMapsWordIsTheMapAndACopyOutOfItsSlotLandsTheSameMap()
    {
        @unsafe.Pointer made = reflect.GoLinknameMakemap(MapType, 4);
        Assert.IsInstanceOfType(made.RetainedSource, typeof(map<@string, nint>), "the word carries the map, as a load from a map variable does");

        // reflect2's UnsafeMakeMap returns &m; json-iterator copies the map out of that slot (UnsafeSet -> typedmemmove).
        // The decoded variable's pointer is minted as the converter mints `unsafe.Pointer(&decoded)` (FromPinnedBox).
        builtin.heap(default(map<@string, nint>), out ж<map<@string, nint>> decoded);
        reflect.GoLinknameTypedmemmove(MapType, @unsafe.Pointer.FromPinnedBox(decoded), Word(made));
        Assert.IsFalse(decoded.Value.IsNil);

        reflect.GoLinknameMapassign(MapType, made, Word<@string>("a"), Word<nint>(1));
        Assert.AreEqual((nint)1, decoded.Value["a"], "the copy is the same map, not a snapshot of it");
    }

    [TestMethod]
    public void AssignAndAccessGoThroughTheMap()
    {
        ж<map<@string, nint>> box = new StandardBox<map<@string, nint>>(MapOf(("x", 10)));
        @unsafe.Pointer m = @unsafe.Pointer.FromBoxObject(box);

        reflect.GoLinknameMapassign(MapType, m, Word<@string>("y"), Word<nint>(20));
        reflect.GoLinknameMapassign(MapType, m, Word<@string>("x"), Word<nint>(11));
        Assert.AreEqual(2, box.Value.Count);
        Assert.AreEqual((nint)11, box.Value["x"]);

        @unsafe.Pointer found = reflect.GoLinknameMapaccess(MapType, m, Word<@string>("y"));
        Assert.AreEqual((nint)20, Read<nint>(found));
        Assert.IsTrue(reflect.GoLinknameMapaccess(MapType, m, Word<@string>("w")) == nil, "reflect wants nil for a missing element");
    }

    [TestMethod]
    public void ARangeVisitsEveryEntryOnceThenWritesNil()
    {
        ж<map<@string, nint>> box = new StandardBox<map<@string, nint>>(MapOf(("x", 10), ("y", 20), ("z", 30)));

        CollectionAssert.AreEqual(new[] { "x=10", "y=20", "z=30" }, Range(@unsafe.Pointer.FromBoxObject(box)));
        CollectionAssert.AreEqual(new[] { "x=10", "y=20", "z=30" }, Range(@unsafe.Pointer.OfWordValue(box.Value)), "the word a map variable's load reads ranges the same map");
    }

    [TestMethod]
    public void ANilMapRangesOverNothingAnswersNilAndPanicsOnAssign()
    {
        Assert.AreEqual(0, Range(nil).Count);
        Assert.IsTrue(reflect.GoLinknameMapaccess(MapType, nil, Word<@string>("a")) == nil);

        PanicException panic = Assert.ThrowsException<PanicException>(() =>
            reflect.GoLinknameMapassign(MapType, nil, Word<@string>("a"), Word<nint>(1)));

        StringAssert.Contains(panic.Message, "assignment to entry in nil map");
    }

    [TestMethod]
    public void UnsafeNewIsAPointerToAZeroValue()
    {
        @unsafe.Pointer p = reflect.GoLinknameUnsafeNew(RTypeOf((nint)0));
        Assert.AreEqual((nint)0, Read<nint>(p));
        Assert.AreNotSame(p.RetainedSource, reflect.GoLinknameUnsafeNew(RTypeOf((nint)0)).RetainedSource, "each call is a new value");
    }

    [TestMethod]
    public void UnsafeNewArrayIsElementZeroOfANewBacking()
    {
        @unsafe.Pointer three = reflect.GoLinknameUnsafeNewArray(RTypeOf((nint)0), 3);
        slice<nint> window = @unsafe.Slice<nint>(@unsafe.Pointer.To<nint>(three), (uintptr)3);
        window[2] = 7;
        Assert.AreEqual((nint)7, @unsafe.Slice<nint>(@unsafe.Pointer.To<nint>(three), (uintptr)3)[2], "one backing behind the pointer");
        Assert.AreEqual((nint)0, window[0]);

        Assert.IsTrue(reflect.GoLinknameUnsafeNewArray(RTypeOf((nint)0), 0) != nil, "no elements is the zerobase, not nil");

        PanicException panic = Assert.ThrowsException<PanicException>(() => reflect.GoLinknameUnsafeNewArray(RTypeOf((nint)0), -1));
        StringAssert.Contains(panic.Message, "allocation size out of range");
    }

    [TestMethod]
    public void TypedslicecopyCopiesTheShorterLengthAndKeepsAnOverlap()
    {
        @unsafe.Pointer type = RTypeOf(new @string("")), at = reflect.GoLinknameUnsafeNewArray(type, 4);
        slice<@string> window = @unsafe.Slice<@string>(@unsafe.Pointer.To<@string>(at), (uintptr)4);
        (window[0], window[1], window[2], window[3]) = ("a", "b", "c", "d");

        @unsafe.Pointer second = @unsafe.Pointer.FromBoxObject(Ꮡ(window, 1));
        Assert.AreEqual((nint)3, reflect.GoLinknameTypedslicecopy(type, second, 3, at, 4));
        CollectionAssert.AreEqual(new[] { "a", "a", "b", "c" }, window.ToArray().Select(s => s.ToString()).ToArray());
        Assert.AreEqual((nint)0, reflect.GoLinknameTypedslicecopy(type, at, 4, nil, 0), "a nil header has nothing to copy");
    }

    [TestMethod]
    public void AnIteratorNoMapiterinitStartedIsRefusedByName()
    {
        @unsafe.Pointer key = default!, elem = default!;

        PanicException refusal = Assert.ThrowsException<PanicException>(() => reflect.GoLinknameMapiternext(new object(), ref key, ref elem));

        StringAssert.Contains(refusal.Message, "reflect.mapiternext: the iterator was not started by reflect.mapiterinit");
    }

    [TestMethod]
    public void ATypeWordThatNamesNoMapIsRefusedByName()
    {
        object it = new();
        @unsafe.Pointer key = default!, elem = default!;

        PanicException refusal = Assert.ThrowsException<PanicException>(() =>
            reflect.GoLinknameMapiterinit(RTypeOf((nint)0), nil, it, ref key, ref elem));

        StringAssert.Contains(refusal.Message, "reflect.mapiterinit: the type word names no map type");
    }

    [TestMethod]
    public void ADestinationSlotHoldingAMapsWordIsNotReadThrough()
    {
        @unsafe.Pointer made = reflect.GoLinknameMakemap(MapType, 0);
        ж<map<@string, nint>> src = new StandardBox<map<@string, nint>>(MapOf(("a", 1)));

        // A copy INTO a fresh box over the carried map would drop the store, so the destination is refused, not served.
        PanicException refusal = Assert.ThrowsException<PanicException>(() =>
            reflect.GoLinknameTypedmemmove(MapType, Word(made), @unsafe.Pointer.FromBoxObject(src)));

        StringAssert.Contains(refusal.Message, "reflect.typedmemmove: the destination pointer names no");
    }
}
