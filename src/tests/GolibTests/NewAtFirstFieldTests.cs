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
/// Before the seat the first five arms panicked "a pointer to int read as *...": the token table had no container
/// registered, and the reinterpret refused an int's storage read as a two-field struct. Go's answers are the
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
        heap(new FPair { F = 1.5, G = 2 }, out ж<FPair> s);

        reflect.Value v = reflect.NewAt(reflect.TypeOf((ulong)0), @unsafe.Pointer.FromPinnedBox(s.of(FPair.ᏑF))).Elem();
        Assert.AreEqual(0x3FF8000000000000UL, v.Uint(), "the bits of 1.5");

        v.SetUint(0x4000000000000000UL);
        Assert.AreEqual(2.0, s.Value.F, "the store reached s.F");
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
