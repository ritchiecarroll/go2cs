// NewAtCrossPointeeTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;

namespace GolibTests;

/// <summary>
/// reflect.NewAt over a pointer that carries a box of ANOTHER pointee type reads and writes that box's storage, as in
/// Go (COORD ruling 2026-12-07, I9-NEWAT-CROSS): NewAt's type says how to read the variable the pointer was taken
/// from. Where the two types have no one representation the read is refused by name, never answered with a zero.
/// </summary>
/// <remarks>
/// Before the seat every arm but the last read the zero value: the source resolution is exact, the number a carried
/// pointer holds is the box's own address or token, and the exact token lookup misses on a type mismatch, so NewAt
/// fell through to its zero box. Go's answers are the behavioral row NewAtCrossPointee.
/// </remarks>
[TestClass]
public class NewAtCrossPointeeTests
{
    private struct Point
    {
        public nint A;
        public nint B;

        internal static ref nint ᏑA(ref Point instance) => ref instance.A;
    }

    private struct Vec
    {
        public nint X;
        public nint Y;
    }

    private struct Named
    {
        public @string Name;
        public nint N;
    }

    private struct Label
    {
        public @string Text;
        public nint Count;
    }

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    [TestMethod]
    public void Float64BitsReadAsUint64()
    {
        heap(1.5, out ж<double> f);

        reflect.Value v = reflect.NewAt(reflect.TypeOf((ulong)0), @unsafe.Pointer.FromPinnedBox(f)).Elem();

        Assert.AreEqual(0x3FF8000000000000UL, v.Uint(), "the bits of 1.5");
    }

    [TestMethod]
    public void AnInt64sLowHalfReadAsInt32()
    {
        // The low half is the first four bytes on every target go2cs ships (all little-endian).
        heap(0x100000002L, out ж<long> w);

        Assert.AreEqual(2L, reflect.NewAt(reflect.TypeOf(0), @unsafe.Pointer.FromPinnedBox(w)).Elem().Int());
    }

    [TestMethod]
    public void AStructReadAndWrittenAsAStructOfTheSameFields()
    {
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new Vec()), @unsafe.Pointer.FromPinnedBox(p)).Elem();
        Assert.AreEqual(3L, v.Field(0).Int(), "X over A");
        Assert.AreEqual(4L, v.Field(1).Int(), "Y over B");

        v.Field(1).SetInt(9);
        Assert.AreEqual((nint)9, p.Value.B, "the store reached p");
    }

    [TestMethod]
    public void AStringHoldingStructThroughItsOrderToken()
    {
        // A struct holding a string has no address, so the pointer's number is the box's order token.
        heap(new Named { Name = "go", N = 5 }, out ж<Named> s);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new Label()), @unsafe.Pointer.FromPinnedBox(s)).Elem();
        Assert.AreEqual("go", v.Field(0).String().ToString(), "Text over Name");

        v.Field(1).SetInt(6);
        Assert.AreEqual((nint)6, s.Value.N, "the store reached s");
    }

    [TestMethod]
    public void ADataWordReadAsAnotherType()
    {
        heap((nint)7, out ж<nint> n);

        Assert.AreEqual(7UL, reflect.NewAt(reflect.TypeOf((ulong)0), Header(n).data).Elem().Uint());
    }

    [TestMethod]
    public void AStringReadAsAnIntIsRefusedByName()
    {
        heap((@string)"go", out ж<@string> s);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.NewAt(reflect.TypeOf((nint)0), @unsafe.Pointer.FromPinnedBox(s)),
            "a string's storage has no int representation: NewAt refuses rather than reading a zero");

        StringAssert.Contains(panic.Message, "reflect.NewAt", "the refusal names its door");
        StringAssert.Contains(panic.Message, "a pointer to string", "the refusal names the source's Go type");
        StringAssert.Contains(panic.Message, "read as *int", "the refusal names the target's Go type");
    }

    [TestMethod]
    public void ABareNumberReadAsAnotherTypeIsTheKnownIssuesZeroValue()
    {
        // The pin of docs/KnownIssues.md's NewAt entry (I9-NEWAT-BARE): a pointer rebuilt from a uintptr carries no
        // source, so its own type still resolves through the token table and another type reads a zero value. A cure
        // flips the second half.
        heap(1.5, out ж<double> f);
        @unsafe.Pointer bare = (uintptr)@unsafe.Pointer.FromPinnedBox(f);

        Assert.IsNull(bare.RetainedSource, "the premise: a pointer rebuilt from a number carries no source");
        Assert.AreEqual(1.5, reflect.NewAt(reflect.TypeOf(0.0), bare).Elem().Float(), "its own type: the variable");

        reflect.Value v = reflect.NewAt(reflect.TypeOf((ulong)0), bare).Elem();
        Assert.AreEqual(0UL, v.Uint(), "another type: a zero value, not the bits of 1.5");

        v.SetUint(7);
        Assert.AreEqual(1.5, f.Value, "and a write through it does not reach the variable");
    }

    [TestMethod]
    public void AFirstFieldPointerStillResolvesToItsContainerThroughTheTokenTable()
    {
        // G2: a struct and its first field share the number. The pointer carries the FIELD's box, whose type is not the
        // struct's and which is too small to view as it; the exact token lookup runs before the reinterpret, finds the
        // container among the number's registrants, and answers the container itself.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        @unsafe.Pointer whole = @unsafe.Pointer.FromPinnedBox(p);
        @unsafe.Pointer first = @unsafe.Pointer.FromPinnedBox(p.of(Point.ᏑA));

        Assert.AreEqual((nuint)(uintptr)whole, (nuint)(uintptr)first, "the premise: the struct and its first field share the number");

        reflect.Value v = reflect.NewAt(reflect.TypeOf(p.Value), first);
        Assert.AreSame(p, v.Interface(), "the container's own box");

        v.Elem().Field(1).SetInt(8);
        Assert.AreEqual((nint)8, p.Value.B, "the store reached p");
    }
}
