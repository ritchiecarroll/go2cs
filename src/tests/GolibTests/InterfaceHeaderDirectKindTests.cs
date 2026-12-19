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
/// The Data word of a kind Go stores directly in an interface (a map, chan, func, <c>[1]*T</c> or one-pointer struct)
/// points to a COPY of the value here, where Go's word is the value itself. The go2cs fork of reflect2 reads that fact
/// at run time, <c>unpackEFace(map[int]int(nil)).data == nil</c>, and its <c>LikePtr</c> answers from it: false, so a
/// caller reads THROUGH the word (COORD ruling 2026-12-19, reflect2 (ii), option (A)).
/// </summary>
/// <remarks>
/// The answer and the word must move together: LikePtr true over these words sends a caller to read the word as the value,
/// which panics by name. These arms turn red when the words become direct, which is when the KnownIssues limit and the
/// fork's documented difference go too. The six types are the ones the fork's identity program prints.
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

    [TestMethod]
    public void ANilMapsDataWordIsNotNil()
    {
        // The fork's directWords test. Go answers nil here, and the fork's LikePtr is then true, as the original's is.
        Assert.IsFalse(DataWord(default(map<nint, nint>)) == nil);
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
