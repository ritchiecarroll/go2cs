// NewAtFirstFieldTests.cs - Gbtc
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
/// reflect.NewAt over a pointer to a struct's FIRST field, read as the struct, answers the struct itself, as in Go
/// (COORD 2026-12-08, T33 I9-NEWAT-FIRSTFIELD): the field and the struct start at one address, and NewAt's type says
/// how to read what is there. No pointer to the struct itself is taken first, so the number's token table holds only
/// the field and the container is reached through the field's own link to it.
/// </summary>
/// <remarks>
/// A first field read as a struct of the same fields is the container read as that struct, the reinterpret
/// NewAtCrossPointeeTests pins, taken from the nearest container that can be read so (COORD 2026-12-08). Before the seat
/// every arm but the two controls panicked "a pointer to int read as *...": the token table had no container
/// registered, and the reinterpret refused a field's storage read as a larger struct. Go's answers are the
/// behavioral row NewAtFirstField. NewAtCrossPointeeTests' G2 arm is the found case, with the container's own pointer
/// taken first.
/// </remarks>
[TestClass]
public class NewAtFirstFieldTests
{
    private struct Point
    {
        public nint A;
        public nint B;

        internal static ref nint ᏑA(ref Point instance) => ref instance.A;
        internal static ref nint ᏑB(ref Point instance) => ref instance.B;
    }

    private struct Outer
    {
        public Point In;
        public nint Z;

        internal static ref Point ᏑIn(ref Outer instance) => ref instance.In;
    }

    private struct FPair
    {
        public double F;
        public double G;

        internal static ref double ᏑF(ref FPair instance) => ref instance.F;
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

    // The box a reinterpret view was taken over: IFirstFieldView is internal to golib, so its property is read through
    // the interface type. A view at offset 0 names its source; the source is the box the view reads.
    private static object? ViewedBox(object? view) =>
        view?.GetType().GetInterface("go.IFirstFieldView")?.GetProperty("FirstFieldParent")?.GetValue(view);

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    [TestMethod]
    public void AFirstFieldReadAsItsStructIsTheStruct()
    {
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(p.Value), @unsafe.Pointer.FromPinnedBox(p.of(Point.ᏑA)));
        Assert.AreSame(p, v.Interface(), "the container's own box");

        v.Elem().Field(1).SetInt(9);
        Assert.AreEqual((nint)9, p.Value.B, "the store reached p");
    }

    [TestMethod]
    public void AFirstFieldsDataWordReadAsItsStructIsTheStruct()
    {
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(p.Value), Header(p.of(Point.ᏑA)).data);
        Assert.AreSame(p, v.Interface(), "the container's own box");
    }

    [TestMethod]
    public void ANestedFirstFieldReadAsTheInnerStructIsTheInnerField()
    {
        heap(new Outer { In = new Point { A = 5, B = 6 }, Z = 7 }, out ж<Outer> o);
        ж<Point> inner = o.of(Outer.ᏑIn);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(inner.Value), @unsafe.Pointer.FromPinnedBox(inner.of(Point.ᏑA)));
        Assert.AreSame(inner, v.Interface(), "the inner field's box");

        v.Elem().Field(1).SetInt(9);
        Assert.AreEqual((nint)9, o.Value.In.B, "the store reached o.In");
    }

    [TestMethod]
    public void ANestedFirstFieldReadAsTheOuterStructIsTheOuterStruct()
    {
        heap(new Outer { In = new Point { A = 5, B = 6 }, Z = 7 }, out ж<Outer> o);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(o.Value), @unsafe.Pointer.FromPinnedBox(o.of(Outer.ᏑIn).of(Point.ᏑA)));
        Assert.AreSame(o, v.Interface(), "the outer container's own box");

        v.Elem().Field(1).SetInt(8);
        Assert.AreEqual((nint)8, o.Value.Z, "the store reached o");
    }

    [TestMethod]
    public void AFloatFirstFieldReadAsItsStructIsTheStruct()
    {
        heap(new FPair { F = 1.5, G = 2 }, out ж<FPair> s);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(s.Value), @unsafe.Pointer.FromPinnedBox(s.of(FPair.ᏑF)));
        Assert.AreSame(s, v.Interface(), "the container's own box");
    }

    [TestMethod]
    public void AFloatFirstFieldReadAsUint64IsStillTheFieldViewed()
    {
        // Control: a same-size read of the first field is the field, viewed, not the container (exact type only).
        // Falsifier for the container reinterpret: the field's own conversion succeeds, so the view is the field's,
        // never the container's (an FPair read as a uint64 would be a view whose source is s).
        heap(new FPair { F = 1.5, G = 2 }, out ж<FPair> s);
        ж<double> f = s.of(FPair.ᏑF);

        reflect.Value p = reflect.NewAt(reflect.TypeOf((ulong)0), @unsafe.Pointer.FromPinnedBox(f));
        Assert.AreSame(f, ViewedBox(p.Interface()), "a view over the field's own box");

        reflect.Value v = p.Elem();
        Assert.AreEqual(0x3FF8000000000000UL, v.Uint(), "the bits of 1.5");

        v.SetUint(0x4000000000000000UL);
        Assert.AreEqual(2.0, s.Value.F, "the store reached s.F");
    }

    [TestMethod]
    public void AFirstFieldReadAsAStructOfTheSameFieldsIsTheStructViewed()
    {
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new Vec()), @unsafe.Pointer.FromPinnedBox(p.of(Point.ᏑA)));
        Assert.AreSame(p, ViewedBox(v.Interface()), "a view over the container's box");
        Assert.AreEqual(3L, v.Elem().Field(0).Int(), "X over A");
        Assert.AreEqual(4L, v.Elem().Field(1).Int(), "Y over B");

        v.Elem().Field(1).SetInt(9);
        Assert.AreEqual((nint)9, p.Value.B, "the store reached p");
    }

    [TestMethod]
    public void ANestedFirstFieldReadAsAnOuterOfTheSameFieldsIsTheOuterViewed()
    {
        // The inner struct is too small to read as an OVec, so the walk goes on outward to o.
        heap(new Outer { In = new Point { A = 5, B = 6 }, Z = 7 }, out ж<Outer> o);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new OVec()), @unsafe.Pointer.FromPinnedBox(o.of(Outer.ᏑIn).of(Point.ᏑA))).Elem();
        Assert.AreEqual(6L, v.Field(0).Field(1).Int(), "V.Y over In.B");
        Assert.AreEqual(7L, v.Field(1).Int(), "W over Z");

        v.Field(1).SetInt(8);
        Assert.AreEqual((nint)8, o.Value.Z, "the store reached o");
    }

    [TestMethod]
    public void AStringFirstFieldReadAsItsStructIsTheStruct()
    {
        // A struct holding a string has no address: the pointer's number is the field's order token.
        heap(new Named { Name = "go", N = 5 }, out ж<Named> n);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(n.Value), @unsafe.Pointer.FromPinnedBox(n.of(Named.ᏑName)));
        Assert.AreSame(n, v.Interface(), "the container's own box");
    }

    [TestMethod]
    public void AStringFirstFieldReadAsAStructOfTheSameFieldsIsTheStructViewed()
    {
        heap(new Named { Name = "go", N = 5 }, out ж<Named> n);

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new Label()), @unsafe.Pointer.FromPinnedBox(n.of(Named.ᏑName))).Elem();
        Assert.AreEqual("go", v.Field(0).String().ToString(), "Text over Name");

        v.Field(1).SetInt(6);
        Assert.AreEqual((nint)6, n.Value.N, "the store reached n");
    }

    [TestMethod]
    public void ASecondFieldReadAsItsStructIsStillRefusedByName()
    {
        // Control: the second field does not start the struct, so no container is at its address.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.NewAt(reflect.TypeOf(p.Value), @unsafe.Pointer.FromPinnedBox(p.of(Point.ᏑB))),
            "the second field's storage has no struct representation: NewAt refuses rather than reading a zero");

        StringAssert.Contains(panic.Message, "reflect.NewAt", "the refusal names its door");
        StringAssert.Contains(panic.Message, "a pointer to int read as *", "the refusal names both Go types");
    }
}
