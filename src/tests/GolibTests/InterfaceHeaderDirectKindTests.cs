// InterfaceHeaderDirectKindTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;

namespace GolibTests;

/// <summary>
/// The Data word of a kind Go stores directly in an interface (a map, chan, func, <c>[1]*T</c> or one-pointer struct).
/// A nil one's word is nil, as in Go: json-iterator writes <c>null</c> for a nil map only because of it. A live one's word
/// points to a COPY of the value here, where Go's word is the value itself, so a caller reads THROUGH it.
/// </summary>
/// <remarks>
/// The go2cs fork of reflect2 answers LikePtr from the second fact (COORD ruling 2026-12-19, reflect2 (ii), option (A)), and
/// true over these words would send a caller to read the word as the value, which panics by name. The live arms turn red when
/// the words become direct, which is when the KnownIssues limit and the fork's documented difference go too. The six live
/// types are the ones the fork's identity program prints.
/// </remarks>
[TestClass]
public class InterfaceHeaderDirectKindTests
{
    private struct OnePtr
    {
        public ж<nint> P;
    }

    private static @unsafe.Pointer DataWord(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value.data;
    }

    // `*(*T)(word)`, the read a false LikePtr tells a caller to make, as the converter emits it.
    private static T Through<T>(object value)
    {
        @unsafe.Pointer word = DataWord(value);

        Assert.IsFalse(word == nil, $"{typeof(T).Name}: the word points to the value");
        return @unsafe.Pointer.To<T>(word).ValueSlot;
    }

    private struct MapHolder
    {
        public map<@string, nint> M;
    }

    private struct TwoWords
    {
        public ж<nint> P;
        public nint N;
    }

    // The value a header written whole from value's own two words holds: reflect2's packEFace over unpackEFace.
    private static object? RoundTrip(object? value)
    {
        heap(value, out ж<object?> source);
        heap<object?>(null, out ж<object?> target);
        HeaderStore.Store(target.Reinterpret<object?, Eface>(), source.Reinterpret<object?, Eface>().Value);
        return target.ValueSlot;
    }

    [TestMethod]
    public void ANilMapsDataWordIsNil() => Assert.IsTrue(DataWord(default(map<nint, nint>)) == nil);

    [TestMethod]
    public void ANilChansDataWordIsNil() => Assert.IsTrue(DataWord(default(channel<nint>)) == nil);

    [TestMethod]
    public void ANilFuncsDataWordIsNil() => Assert.IsTrue(DataWord(((Action?)null).OrTypedNilFunc()) == nil);

    [TestMethod]
    public void ANilUnsafePointersDataWordIsNil() => Assert.IsTrue(DataWord(@unsafe.Pointer.OrTypedNil(null!)) == nil);

    [TestMethod]
    public void AOnePointerArrayOfNilsDataWordIsNil() => Assert.IsTrue(DataWord(array<ж<nint>>([null!])) == nil);

    [TestMethod]
    public void AOnePointerStructOfNilsDataWordIsNil()
    {
        Assert.IsTrue(DataWord(new OnePtr()) == nil, "struct{ P *int }");
        Assert.IsTrue(DataWord(new MapHolder()) == nil, "struct{ M map[string]int }");
    }

    [TestMethod]
    public void AZeroValueGoStoresBehindAPointerKeepsItsDataWord()
    {
        // Go's word points at the value for each of these, so it is not nil whatever the value holds.
        Assert.IsFalse(DataWord(new TwoWords()) == nil, "a struct of a nil pointer and an int");
        Assert.IsFalse(DataWord(default(slice<nint>)) == nil, "a nil slice");
        Assert.IsFalse(DataWord(array<ж<nint>>([null!, null!])) == nil, "[2]*int");
        Assert.IsFalse(DataWord(new map<@string, nint>()) == nil, "an empty map");
    }

    [TestMethod]
    public void ANilDirectValueSurvivesTheHeaderRoundTrip()
    {
        Assert.IsTrue(RoundTrip(default(map<nint, nint>)) is map<nint, nint> m && m == nil, "map[int]int");
        Assert.IsTrue(RoundTrip(default(channel<nint>)) is channel<nint> c && c == nil, "chan int");
        Assert.IsTrue(RoundTrip(new OnePtr()) is OnePtr { P: null }, "struct{ P *int }");
        Assert.IsTrue(RoundTrip(array<ж<nint>>([null!])) is array<ж<nint>> a && len(a) == 1 && a[0] == nil, "[1]*int");
        Assert.AreSame(((Action?)null).OrTypedNilFunc(), RoundTrip(((Action?)null).OrTypedNilFunc()), "func()");
        Assert.IsTrue(DataWord(default(map<nint, nint>)) == DataWord(default(channel<nint>)), "two nil words are one pointer");
    }

    [TestMethod]
    public void AMapIsReadThroughItsDataWord()
    {
        Assert.AreEqual((nint)1, Through<map<@string, nint>>(new map<@string, nint> { ["a"] = 1 })["a"], "map[string]int");
        Assert.IsTrue(Through<map<nint, bool>>(new map<nint, bool> { [3] = true })[3], "map[int]bool");
    }

    [TestMethod]
    public void AChanIsReadThroughItsDataWord()
    {
        channel<nint> c = new(1);
        Assert.IsTrue(Through<channel<nint>>(c) == c, "chan int");
    }

    [TestMethod]
    public void AFuncIsReadThroughItsDataWord()
    {
        nint calls = 0;
        Through<Action>((Action)(() => calls++))();
        Assert.AreEqual((nint)1, calls, "func()");
    }

    [TestMethod]
    public void AOnePointerArrayIsReadThroughItsDataWord()
    {
        heap((nint)7, out ж<nint> n);
        Assert.AreSame(n, Through<array<ж<nint>>>(array<ж<nint>>([n]))[0], "[1]*int");
    }

    [TestMethod]
    public void AOnePointerStructIsReadThroughItsDataWord()
    {
        heap((nint)7, out ж<nint> n);
        Assert.AreSame(n, Through<OnePtr>(new OnePtr { P = n }).P, "struct{ P *int }");
    }
}
