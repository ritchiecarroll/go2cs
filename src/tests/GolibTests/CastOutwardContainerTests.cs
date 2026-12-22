// CastOutwardContainerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using go.@internal;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;
using abi = go.@internal.abi_package;

namespace GolibTests;

/// <summary>
/// go2cs's own <c>(*D)(unsafe.Pointer(&amp;s.f))</c> over a struct's FIRST field, where D starts with f's type but is not s's
/// type, reads the nearest container outward that can be read as D, as reflect.NewAt and an interface header's store
/// already do (COORD 2026-12-08, I9-CAST-OUTWARD-CONTAINER, from G's re-review of the NEWAT stack). In Go
/// <c>(*Vec)(unsafe.Pointer(&amp;p.A))</c> with <c>p</c> a <c>Point{A, B}</c> aliases <c>p</c>: the write reads back and the
/// pointer equals <c>(*Vec)(unsafe.Pointer(&amp;p))</c>. Before the seat the cast panicked "invalid prefix downcast" because
/// its prefix downcast looked only for a box of exactly D on the field's chain, while both doors walked on outward.
/// </summary>
/// <remarks>
/// The shapes are G's probe's, the ones NewAtFirstFieldTests pins through NewAt: Vec over <c>&amp;p.A</c>, OVec over
/// <c>&amp;o.In.A</c> (the inner Point is too small for an OVec, so the walk goes on to <c>o</c>), Label over
/// <c>&amp;n.Name</c> (a reference-bearing pair). Each arm asserts the cast's premise, then that the cast, NewAt and the
/// header store answer one pointer. A pointer inside no container of D's layout still panics by name. A D that does not
/// start with the field's type is not a prefix downcast and keeps the cast's address route, a disclosed difference
/// (docs/KnownIssues.md, "A pointer to a struct's first field, read as a larger type of another layout, is not the
/// struct's pointer").
/// </remarks>
[TestClass]
public class CastOutwardContainerTests
{
    private struct Point
    {
        public nint A;
        public nint B;

        internal static ref nint ᏑA(ref Point instance) => ref instance.A;
    }

    private struct Outer
    {
        public Point In;
        public nint Z;

        internal static ref Point ᏑIn(ref Outer instance) => ref instance.In;
    }

    private struct Vec
    {
        public nint X;
        public nint Y;
    }

    private struct OVec
    {
        public Vec V;
        public nint W;
    }

    private struct Named
    {
        public @string Name;
        public nint N;

        internal static ref @string ᏑName(ref Named instance) => ref instance.Name;
    }

    private struct Label
    {
        public @string Text;
        public nint Count;
    }

    private struct Mixed
    {
        public nint X;
        public @string S;
    }

    private struct FPair
    {
        public double X;
        public double Y;
    }

    // &t.Size_ for an abi.Type t: the token resolves its field by name, as a converted Ꮡ accessor does.
    private static class AbiTypeFields
    {
        internal static ref uintptr ᏑSize_(ref abi.Type instance) => ref instance.Size_;
    }

    // The box a view reads: IFirstFieldView is internal to golib, so its property is read through the interface type.
    private static object? ViewedBox(object? view) =>
        view?.GetType().GetInterface("go.IFirstFieldView")?.GetProperty("FirstFieldParent")?.GetValue(view);

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    // An interface header committed from a Type word and a Data word, as reflect2's PackEFace writes one.
    private static object? Pack(@unsafe.Pointer rtype, @unsafe.Pointer data)
    {
        heap((object?)null, out ж<object?> box);
        HeaderStore.Store(box.Reinterpret<object?, Eface>(), new Eface { rtype = rtype, data = data });
        return box.ValueSlot;
    }

    [TestMethod]
    public void AFirstFieldCastToAStructOfItsContainersFieldsIsTheContainerViewed()
    {
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        ж<nint> a = p.of(Point.ᏑA);

        ж<Vec> cast = a.Reinterpret<nint, Vec>();
        Assert.AreSame(p, ViewedBox(cast), "a view over the container's box");
        Assert.AreEqual((nint)3, cast.Value.X, "X over A");
        Assert.AreEqual((nint)4, cast.Value.Y, "Y over B");

        cast.Value.Y = 9;
        Assert.AreEqual((nint)9, p.Value.B, "the write reached p");

        Assert.AreEqual(p.Reinterpret<Point, Vec>(), cast, "(*Vec)(unsafe.Pointer(&p.A)) == (*Vec)(unsafe.Pointer(&p))");

        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new Vec()), @unsafe.Pointer.FromPinnedBox(a));
        Assert.AreEqual(cast, newAt.Interface(), "NewAt answers the cast's pointer");

        heap(new Vec(), out ж<Vec> aVec);
        Assert.AreEqual(cast, Pack(Header(aVec).rtype, @unsafe.Pointer.FromPinnedBox(a)), "the header store answers the cast's pointer");
    }

    [TestMethod]
    public void ANestedFirstFieldCastToAnOuterOfTheSameFieldsIsTheOuterViewed()
    {
        // The inner Point is too small to read as an OVec, so the walk goes on outward to o.
        heap(new Outer { In = new Point { A = 5, B = 6 }, Z = 7 }, out ж<Outer> o);
        ж<nint> a = o.of(Outer.ᏑIn).of(Point.ᏑA);

        ж<OVec> cast = a.Reinterpret<nint, OVec>();
        Assert.AreSame(o, ViewedBox(cast), "a view over the outer container's box");
        Assert.AreEqual((nint)6, cast.Value.V.Y, "V.Y over In.B");
        Assert.AreEqual((nint)7, cast.Value.W, "W over Z");

        cast.Value.W = 8;
        Assert.AreEqual((nint)8, o.Value.Z, "the write reached o");

        Assert.AreEqual(o.Reinterpret<Outer, OVec>(), cast, "the outer container's own cast");

        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new OVec()), @unsafe.Pointer.FromPinnedBox(a));
        Assert.AreEqual(cast, newAt.Interface(), "NewAt answers the cast's pointer");

        heap(new OVec(), out ж<OVec> anOVec);
        Assert.AreEqual(cast, Pack(Header(anOVec).rtype, @unsafe.Pointer.FromPinnedBox(a)), "the header store answers the cast's pointer");
    }

    [TestMethod]
    public void ANestedFirstFieldCastToAStructOfTheInnerFieldsIsTheNearestContainerViewed()
    {
        // The inner Point can be read as a Vec, so the walk stops there: the nearest container, as NewAt's walk stops.
        heap(new Outer { In = new Point { A = 5, B = 6 }, Z = 7 }, out ж<Outer> o);
        ж<Point> inner = o.of(Outer.ᏑIn);
        ж<nint> a = inner.of(Point.ᏑA);

        ж<Vec> cast = a.Reinterpret<nint, Vec>();
        Assert.AreSame(inner, ViewedBox(cast), "a view over the inner field's box");

        cast.Value.Y = 9;
        Assert.AreEqual((nint)9, o.Value.In.B, "the write reached o.In");

        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new Vec()), @unsafe.Pointer.FromPinnedBox(a));
        Assert.AreEqual(cast, newAt.Interface(), "NewAt answers the cast's pointer");
    }

    [TestMethod]
    public void AStringFirstFieldCastToAStructOfItsContainersFieldsIsTheContainerViewed()
    {
        heap(new Named { Name = "go", N = 5 }, out ж<Named> n);
        ж<@string> name = n.of(Named.ᏑName);

        ж<Label> cast = name.Reinterpret<@string, Label>();
        Assert.AreSame(n, ViewedBox(cast), "a view over the container's box");
        Assert.AreEqual("go", cast.Value.Text.ToString(), "Text over Name");

        cast.Value.Count = 6;
        Assert.AreEqual((nint)6, n.Value.N, "the write reached n");

        Assert.AreEqual(n.Reinterpret<Named, Label>(), cast, "the container's own cast");

        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new Label()), @unsafe.Pointer.FromPinnedBox(name));
        Assert.AreEqual(cast, newAt.Interface(), "NewAt answers the cast's pointer");

        heap(new Label(), out ж<Label> aLabel);
        Assert.AreEqual(cast, Pack(Header(aLabel).rtype, @unsafe.Pointer.FromPinnedBox(name)), "the header store answers the cast's pointer");
    }

    [TestMethod]
    public void AFirstFieldCastToItsContainersOwnTypeIsStillTheContainer()
    {
        // Control: the prefix downcast's hit, a box of exactly the destination on the chain, is unchanged by the walk.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        Assert.AreSame(p, p.of(Point.ᏑA).Reinterpret<nint, Point>(), "the container's own box");
    }

    [TestMethod]
    public void AFirstFieldReadAsALargerTypeOfAnotherLayoutIsTheContainersPointer()
    {
        // FPair does not start with an int, so this is not a prefix downcast and the cast keeps its address route. Reads and
        // writes reach p as in Go, and so does the pointer: it is p's own place (DerivedPlaces.cs; unequal until 2026-12-22).
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        ж<nint> a = p.of(Point.ᏑA);

        ж<FPair> cast = a.Reinterpret<nint, FPair>();
        Assert.AreEqual(3L, BitConverter.DoubleToInt64Bits(cast.Value.X), "X reads A's bits");
        Assert.AreEqual(4L, BitConverter.DoubleToInt64Bits(cast.Value.Y), "Y reads B's bits");

        cast.Value.Y = 1.5;
        Assert.AreEqual((nint)BitConverter.DoubleToInt64Bits(1.5), p.Value.B, "the write reached p");

        ж<FPair> whole = p.Reinterpret<Point, FPair>();
        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new FPair()), @unsafe.Pointer.FromPinnedBox(a));
        Assert.IsTrue(cast == whole && whole == cast, "(*FPair)(unsafe.Pointer(&p.A)) == (*FPair)(unsafe.Pointer(p))");
        Assert.AreEqual(whole.GetHashCode(), cast.GetHashCode(), "one pointer hashes alike");
        Assert.IsTrue(cast.Equals(newAt.Interface()), "the cast == NewAt's pointer");
        Assert.AreEqual(whole, newAt.Interface(), "the workaround: the struct's own pointer is NewAt's");
    }

    [TestMethod]
    public void AFirstFieldInsideNoContainerOfTheDestinationsLayoutIsStillRefusedByName()
    {
        // Falsifier: Mixed starts with an int, so the cast is a prefix downcast, but Point holds no string where Mixed
        // does, and no container outward can be read as one. The walk must end in the named refusal, never a view.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        ж<nint> a = p.of(Point.ᏑA);

        PanicException cast = Assert.ThrowsException<PanicException>(() => a.Reinterpret<nint, Mixed>(), "the cast");
        StringAssert.Contains(cast.Message, "invalid prefix downcast", "the cast's own refusal");

        PanicException newAt = Assert.ThrowsException<PanicException>(
            () => reflect.NewAt(reflect.TypeOf(new Mixed()), @unsafe.Pointer.FromPinnedBox(a)), "NewAt");
        StringAssert.Contains(newAt.Message, "reflect.NewAt", "NewAt's own refusal");
    }

    [TestMethod]
    public void ADescriptorsFirstFieldReadAsItsMapTypePanicsWhereNewAtAnswers()
    {
        // Disclosed (docs/KnownIssues.md), never reached by a real idiom: no Go source takes &t.Size_ to read it as the
        // map descriptor. In Go, (*abi.MapType)(unsafe.Pointer(&t.Size_)) is t's MapType. The package's projection is keyed
        // on abi.Type, so NewAt, which steps out to t first, answers t.MapType(); the cast is keyed on the field's uintptr,
        // finds no container that holds a MapType, and panics by name. Pinned as today's answer.
        ж<abi.Type> t = abi.TypeFor<map<nint, nint>>();
        ж<abi.MapType> mt = t.MapType();
        Assert.IsNotNull(mt, "t.MapType() answers for a map descriptor");

        ж<uintptr> size = t.of(AbiTypeFields.ᏑSize_);

        PanicException cast = Assert.ThrowsException<PanicException>(() => size.Reinterpret<uintptr, abi.MapType>(),
            "PINNED, Go answers t's MapType: (*abi.MapType)(unsafe.Pointer(&t.Size_))");
        StringAssert.Contains(cast.Message, "invalid prefix downcast", "the cast's own refusal");

        reflect.Value newAt = reflect.NewAt(reflect.TypeOf(new abi.MapType()), @unsafe.Pointer.FromPinnedBox(size));
        Assert.AreEqual(mt, newAt.Interface(), "the door's answer: t's own MapType, as in Go");
    }
}
