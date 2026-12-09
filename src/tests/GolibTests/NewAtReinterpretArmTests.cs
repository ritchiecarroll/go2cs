// NewAtReinterpretArmTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;
using F = GolibTests.FirstFieldDefinitionViewTests;

namespace GolibTests;

/// <summary>
/// reflect.NewAt and an interface header's store read what go2cs's own <c>(*T2)(p)</c> aliases (COORD 2026-12-08, from G's
/// review of I9-NEWAT-CROSS), FIRSTFIELD's outward step included, which the cast takes on its prefix downcast's miss
/// (I9-CAST-OUTWARD-CONTAINER, CastOutwardContainerTests): the pairs a PointerExtensions.Reinterpret arm represents beyond the
/// plain storage alias read the variable, as in Go, through BOTH doors, which are one pointer family (COORD 2026-12-07).
/// A pair with no one representation stays the named refusal in both.
/// </summary>
/// <remarks>
/// G's probe (NewAtCrossProbeTests) measured all four pairs as a zero value at 714eca1605 and as the named panic at
/// 3441a7c533, while the direct Reinterpret aliased P1-P3. Go's answers: P1 41, P2 0x100000002, P3 the same pointer,
/// P4 "go". P4 has no one representation here (a string-holding struct read as a shorter one), so its refusal stands.
/// A Go CONVERSION is not an unsafe.Pointer view: reflect's Value.Convert keeps its own, narrower door.
/// </remarks>
[TestClass]
public class NewAtReinterpretArmTests
{
    private struct Named
    {
        public @string Name;
        public nint N;
    }

    private struct NameOnly
    {
        public @string Name;
    }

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
    }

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
    public void AStructReadAsItsFirstFieldsDefinedTypeIsThatField()
    {
        // protobuf's (*messageState)(unsafe.Pointer(m)): m's first field is a MessageState, and messageState is defined
        // over it. Field(1) is read, not stored: Go forbids a store to an unexported field through reflect.
        heap(new F.Msg { st = new F.State { tag = 41 }, size = 3 }, out ж<F.Msg> m);

        Assert.AreEqual(41L, m.Reinterpret<F.Msg, F.StateView>().Value.tag, "the premise: the direct reinterpret aliases");

        reflect.Value v = reflect.NewAt(reflect.TypeOf(new F.StateView()), @unsafe.Pointer.FromPinnedBox(m)).Elem();
        Assert.AreEqual(41L, v.Field(1).Int(), "tag, read through m's first field");

        m.Value.st.tag = 42;
        Assert.AreEqual(42L, v.Field(1).Int(), "an alias of m.st, not a copy");
    }

    [TestMethod]
    public void ANarrowViewReadAtItsRootsTypeIsTheRoot()
    {
        heap(0x100000002L, out ж<long> w);
        ж<int> narrow = w.Reinterpret<long, int>();

        Assert.AreEqual(0x100000002L, narrow.Reinterpret<int, long>().Value, "the premise: the direct widen re-views the root");

        reflect.Value v = reflect.NewAt(reflect.TypeOf(0L), @unsafe.Pointer.FromPinnedBox(narrow));
        Assert.AreSame(w, v.Interface(), "the root's own box");
        Assert.AreEqual(0x100000002L, v.Elem().Int());
    }

    [TestMethod]
    public void AReferenceBearingFirstFieldViewReadAsItsContainerIsTheContainer()
    {
        // State holds a reference, so the pointer's number is an order token, not an address.
        heap(new F.Msg { st = new F.State { tag = 7 }, size = 3 }, out ж<F.Msg> m);
        ж<F.State> first = m.of(F.Msg.Ꮡst);

        Assert.AreSame(m, first.Reinterpret<F.State, F.Msg>(), "the premise: the direct downcast is the container");

        reflect.Value v = reflect.NewAt(reflect.TypeOf(m.Value), @unsafe.Pointer.FromPinnedBox(first));
        Assert.AreSame(m, v.Interface(), "the container's own box");
        Assert.AreEqual(3L, v.Elem().Field(1).Int(), "size");
    }

    [TestMethod]
    public void AStringHoldingStructReadAsAShorterOneIsStillRefusedByName()
    {
        // Control: no Reinterpret arm aliases this pair, so NewAt refuses rather than reading a zero. Go reads "go".
        heap(new Named { Name = "go", N = 5 }, out ж<Named> s);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.NewAt(reflect.TypeOf(new NameOnly()), @unsafe.Pointer.FromPinnedBox(s)),
            "a string-holding struct has no representation as a shorter one");

        StringAssert.Contains(panic.Message, "reflect.NewAt", "the refusal names its door");
        StringAssert.Contains(panic.Message, "read as *", "the refusal names both Go types");
    }

    [TestMethod]
    public void AViewWhosePrefixChainReachesNoContainerIsRefusedByNameInBothDoors()
    {
        // Falsifier: &p.A where p is a lone point, read as an outer whose first field is a point. The direct cast PANICS
        // (no outer stands behind p), and neither door may answer a view or throw anything but its own named refusal.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        ж<nint> a = p.of(Point.ᏑA);
        heap(new Outer(), out ж<Outer> anOuter);

        Assert.ThrowsException<PanicException>(() => a.Reinterpret<nint, Outer>(), "the premise: the direct downcast panics");

        PanicException newAt = Assert.ThrowsException<PanicException>(
            () => reflect.NewAt(reflect.TypeOf(new Outer()), @unsafe.Pointer.FromPinnedBox(a)), "NewAt");
        StringAssert.Contains(newAt.Message, "reflect.NewAt", "NewAt's own refusal");

        PanicException header = Assert.ThrowsException<PanicException>(
            () => Pack(Header(anOuter).rtype, @unsafe.Pointer.FromPinnedBox(a)), "the header store");
        StringAssert.Contains(header.Message, "interface header not committed", "the header's own refusal");
    }

    [TestMethod]
    public void AHeaderStoredOverAStructReadAsItsFirstFieldsDefinedTypeIsThatField()
    {
        heap(new F.Msg { st = new F.State { tag = 41 }, size = 3 }, out ж<F.Msg> m);
        heap(new F.StateView(), out ж<F.StateView> typeOf);

        var view = Pack(Header(typeOf).rtype, @unsafe.Pointer.FromPinnedBox(m)) as ж<F.StateView>;

        Assert.IsNotNull(view, "a *StateView");
        Assert.AreEqual(41L, view.Value.tag, "tag, read through m's first field");

        m.Value.st.tag = 42;
        Assert.AreEqual(42L, view.Value.tag, "an alias of m.st, not a copy");
    }

    [TestMethod]
    public void AHeaderStoredOverANarrowViewAtItsRootsTypeIsTheRoot()
    {
        heap(0x100000002L, out ж<long> w);
        heap(0L, out ж<long> typeOf);

        Assert.AreSame(w, Pack(Header(typeOf).rtype, @unsafe.Pointer.FromPinnedBox(w.Reinterpret<long, int>())), "the root's own box");
    }

    [TestMethod]
    public void AHeaderStoredOverAReferenceBearingFirstFieldViewAtItsContainersTypeIsTheContainer()
    {
        heap(new F.Msg { st = new F.State { tag = 7 }, size = 3 }, out ж<F.Msg> m);
        heap(new F.Msg(), out ж<F.Msg> typeOf);

        Assert.AreSame(m, Pack(Header(typeOf).rtype, @unsafe.Pointer.FromPinnedBox(m.of(F.Msg.Ꮡst))), "the container's own box");
    }

    [TestMethod]
    public void AHeaderStoredOverAStringHoldingStructAsAShorterOneIsStillRefusedByName()
    {
        heap(new Named { Name = "go", N = 5 }, out ж<Named> s);
        heap(new NameOnly(), out ж<NameOnly> typeOf);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => Pack(Header(typeOf).rtype, @unsafe.Pointer.FromPinnedBox(s)), "no representation as a shorter one");

        StringAssert.Contains(panic.Message, "interface header not committed", "the header's own refusal");
    }

    [TestMethod]
    public void AValueConvertBetweenPointersDoesNotTakeTheUnsafeViewsReach()
    {
        // Go: reflect.Value.Convert panics "value of type *Msg cannot be converted to type *StateView" -- a conversion is
        // not an unsafe.Pointer cast, so the first-field-definition reach NewAt now has must not leak into it.
        heap(new F.Msg { st = new F.State { tag = 41 }, size = 3 }, out ж<F.Msg> m);
        heap(new F.StateView(), out ж<F.StateView> typeOf);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.ValueOf(m).Convert(reflect.TypeOf(typeOf)), "Convert(*Msg -> *StateView)");

        StringAssert.Contains(panic.Message, "cannot be converted", "Go's text");
    }

    [TestMethod]
    public void AValueConvertBetweenPointersOfOneStorageIsRefusedAsInGo()
    {
        // Go: reflect.Value.Convert panics "value of type *int cannot be converted to type *float64" -- the pointee types
        // have different underlying types, so convertOp has no rule for the pair. go2cs's typed-pointer door aliases any
        // pair of one storage; reflect asks convertOp first (I9-VALUECONVERT-PTR-OVERREACH, COORD 2026-12-08).
        heap((nint)1, out ж<nint> n);
        heap(0.0, out ж<double> typeOf);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => reflect.ValueOf(n).Convert(reflect.TypeOf(typeOf)), "Convert(*int -> *float64)");

        StringAssert.Contains(panic.Message, "cannot be converted", "Go's text");
    }
}
