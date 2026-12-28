// InterfaceWordsViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An interface variable read as <c>[2]unsafe.Pointer</c>: go-toml/v2's internal/danger.MakeTypeID,
/// <c>TypeID((*[2]unsafe.Pointer)(unsafe.Pointer(&amp;t))[1])</c> over a reflect.Type (C45-INTERIOR-REACH, wall W6).
/// </summary>
/// <remarks>
/// The view is <see cref="InterfaceWordsBox{TDst}"/>, reached from the number conversion at an interface box's own
/// token. No descriptor provider is registered here: internal/abi's is (reflect is referenced), unless
/// InterfaceHeaderBoxTests registered its stand-in first, and every assertion is a RELATION that holds under either:
/// the words equal the struct form's, one type has one word, a reflect.Type's word 1 is stable per type. Refusals kept: a write through the view, a non-interface pointee, and an array of uintptr.
/// </remarks>
[TestClass]
public class InterfaceWordsViewTests
{
    // reflect2's eface: the struct form of the same two words.
    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    public struct Rec
    {
        public long N;
        public string S;
    }

    public struct Node
    {
        public object Data;
    }

    // What the converter emits for `(*[2]unsafe.Pointer)(unsafe.Pointer(&i))`.
    private static ж<array<@unsafe.Pointer>> Words<T>(ж<T> variable) =>
        @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(variable));

    private static nuint Number(@unsafe.Pointer word) => word.IsNull ? 0 : word.Value.Value;

    // go-toml's MakeTypeID, as converted: word 1 of a reflect.Type variable.
    private static nuint TypeID(reflect.Type t)
    {
        builtin.heap(t, out ж<reflect.Type> variable);
        return Number(Words(variable).Value[1]);
    }

    [TestMethod]
    public void TheWordsAreTheStructFormsWords()
    {
        ж<long> pointer = new StandardBox<long>(5L);

        builtin.heap((object?)pointer, out ж<object?> x);
        ж<array<@unsafe.Pointer>> words = Words(x);
        Eface header = x.Reinterpret<object?, Eface>().Value;

        Assert.IsInstanceOfType(words, typeof(InterfaceWordsBox<array<@unsafe.Pointer>>));
        Assert.AreEqual(2, words.Value.Length, "an interface is two words");
        Assert.AreEqual(Number(header.rtype), Number(words.Value[0]), "word 0 is the struct form's Type word");
        Assert.AreEqual(Number(header.data), Number(words.Value[1]), "word 1 is the struct form's Data word");
        Assert.AreEqual(Number(@unsafe.Pointer.FromBoxObject(pointer)), Number(words.Value[1]), "a pointer's Data is the pointer itself");
        Assert.AreNotEqual((nuint)0, Number(words.Value[0]));
    }

    [TestMethod]
    public void AReflectTypesWordOneIsOnePerType()
    {
        nuint a = TypeID(reflect.TypeOf(new Rec()));
        nuint b = TypeID(reflect.TypeOf(new Rec { N = 1, S = "s" }));
        nuint c = TypeID(reflect.TypeOf(new Node()));

        Assert.AreEqual(a, b, "one type, one id: go-toml's caches key on it");
        Assert.AreNotEqual(a, c, "distinct types, distinct ids");
        Assert.AreNotEqual((nuint)0, a);
    }

    [TestMethod]
    public void ANilInterfaceReadsNilWords()
    {
        builtin.heap((object?)null, out ж<object?> x);
        ж<array<@unsafe.Pointer>> words = Words(x);

        Assert.AreEqual((nuint)0, Number(words.Value[0]));
        Assert.AreEqual((nuint)0, Number(words.Value[1]));
    }

    [TestMethod]
    public void TheWordsFollowTheLiveInterface()
    {
        builtin.heap((object?)new StandardBox<long>(1L), out ж<object?> x);
        ж<array<@unsafe.Pointer>> words = Words(x);
        nuint before = Number(words.Value[1]);

        ж<long> next = new StandardBox<long>(2L);
        x.ValueSlot = next;

        Assert.AreNotEqual(before, Number(words.Value[1]));
        Assert.AreEqual(Number(@unsafe.Pointer.FromBoxObject(next)), Number(words.Value[1]), "materialized on every read");
    }

    [TestMethod]
    public void AStoreOfBothWordsIsTheInterface()
    {
        builtin.heap((object?)(nint)1, out ж<object?> x);
        builtin.heap((object?)(@string)"two", out ж<object?> y);

        Words(x).Assign(Words(y).Value);
        Assert.AreEqual((@string)"two", x.ValueSlot, "*hx = *hy");

        x.ValueSlot = 1.5;
        ж<array<@unsafe.Pointer>> left = Words(x), right = Words(y);
        builtin.swap(left, right);
        Assert.AreEqual((@string)"two", x.ValueSlot, "*hx, *hy = *hy, *hx in a generic body");
        Assert.AreEqual(1.5, y.ValueSlot);

        ж<long> pointer = new StandardBox<long>(7L);
        y.ValueSlot = pointer;
        builtin.assign(left, right.Value);
        Assert.AreSame(pointer, x.ValueSlot, "a pointer is its own Data word");

        x.ValueSlot = null;
        right.Assign(left.Value);
        Assert.IsNull(y.ValueSlot, "two nil words are the nil interface");
        Assert.AreEqual((nuint)0, Number(right.Value[0]), "and the view reads on");
    }

    [TestMethod]
    public void WordsThatNameNoValueAreRefusedByName()
    {
        builtin.heap((object?)(nint)1, out ж<object?> x);
        ж<array<@unsafe.Pointer>> words = Words(x);
        array<@unsafe.Pointer> wrong = Words(x).Value;
        wrong[0] = @unsafe.Pointer.FromBoxObject(new StandardBox<long>(9L));

        PanicException refusal = Assert.ThrowsException<PanicException>(() => words.Assign(wrong));
        StringAssert.Contains(refusal.Message, "interface words not committed");
        Assert.AreEqual((nint)1, x.ValueSlot);
    }

    [TestMethod]
    public void AWriteOfOneWordThroughTheViewIsRefusedByName()
    {
        builtin.heap((object?)new StandardBox<long>(1L), out ж<object?> x);
        ж<array<@unsafe.Pointer>> words = Words(x);

        words.Value[1] = @unsafe.Pointer.FromBoxObject(new StandardBox<long>(9L));

        PanicException refusal = Assert.ThrowsException<PanicException>(() => _ = words.Value[1]);
        StringAssert.Contains(refusal.Message, "interface words written through a reinterpretation");
    }

    [TestMethod]
    public void AReferenceBearingStructKeepsTodaysCarrier()
    {
        builtin.heap(new Node { Data = "d" }, out ж<Node> n);
        ж<array<@unsafe.Pointer>> view = @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(n));

        Assert.IsNotInstanceOfType(view, typeof(InterfaceWordsBox<array<@unsafe.Pointer>>), "only an interface's pointee has two words");
        Assert.ThrowsException<PanicException>(() => _ = view.Value[0]);
    }

    [TestMethod]
    public void AnArrayOfUintptrOverAnInterfaceKeepsTodaysCarrier()
    {
        builtin.heap((object?)new StandardBox<long>(1L), out ж<object?> x);
        ж<array<uintptr>> view = @unsafe.Pointer.To<array<uintptr>>(@unsafe.Pointer.FromPinnedBox(x));

        Assert.IsNotInstanceOfType(view, typeof(InterfaceWordsBox<array<uintptr>>), "a reference-bearing Data has no number to read");
        Assert.ThrowsException<PanicException>(() => _ = view.Value[0]);
    }
}
