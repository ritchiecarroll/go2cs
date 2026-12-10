// NewAtReinterpretArmNamedPointerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;
using F = GolibTests.FirstFieldDefinitionViewTests;

namespace GolibTests;

/// <summary>
/// NewAtReinterpretArmTests' header arms under a NAMED pointer type (<c>type P *T</c>): the store decides the Data word
/// against P's box type, through the same view door, and wraps the answer into P (COORD 2026-12-08, conditions 3, at
/// the trial merge with I9-EFACE-NAMEDPTR). P1-P3 read the variable; P4 and the prefix-chain miss stay the named refusal.
/// </summary>
[TestClass]
public class NewAtReinterpretArmNamedPointerTests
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

    // Stand-ins for the go2cs-gen named-pointer wrapper, the shape InterfaceHeaderNamedPointerTests reproduces.
    [GoType("ж<StateView>")]
    private sealed class stateViewPtr : IPointer<F.StateView>, INilPointer
    {
        private readonly ж<F.StateView> m_value;
        public stateViewPtr(ж<F.StateView> value) => m_value = value;
        public stateViewPtr(NilType _) => m_value = default!;
        internal static stateViewPtr NilInstance { get; } = new(nil);
        internal ж<F.StateView> Box => m_value;
        public ref F.StateView Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static F.StateView IPointer<F.StateView>.operator ~(IPointer<F.StateView> value) => value.Value;
    }

    [GoType("ж<int64>")]
    private sealed class int64Ptr : IPointer<long>, INilPointer
    {
        private readonly ж<long> m_value;
        public int64Ptr(ж<long> value) => m_value = value;
        public int64Ptr(NilType _) => m_value = default!;
        internal static int64Ptr NilInstance { get; } = new(nil);
        internal ж<long> Box => m_value;
        public ref long Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static long IPointer<long>.operator ~(IPointer<long> value) => value.Value;
    }

    [GoType("ж<Msg>")]
    private sealed class msgPtr : IPointer<F.Msg>, INilPointer
    {
        private readonly ж<F.Msg> m_value;
        public msgPtr(ж<F.Msg> value) => m_value = value;
        public msgPtr(NilType _) => m_value = default!;
        internal static msgPtr NilInstance { get; } = new(nil);
        internal ж<F.Msg> Box => m_value;
        public ref F.Msg Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static F.Msg IPointer<F.Msg>.operator ~(IPointer<F.Msg> value) => value.Value;
    }

    [GoType("ж<NameOnly>")]
    private sealed class nameOnlyPtr : IPointer<NameOnly>, INilPointer
    {
        private readonly ж<NameOnly> m_value;
        public nameOnlyPtr(ж<NameOnly> value) => m_value = value;
        public nameOnlyPtr(NilType _) => m_value = default!;
        internal static nameOnlyPtr NilInstance { get; } = new(nil);
        public ref NameOnly Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static NameOnly IPointer<NameOnly>.operator ~(IPointer<NameOnly> value) => value.Value;
    }

    [GoType("ж<Outer>")]
    private sealed class outerPtr : IPointer<Outer>, INilPointer
    {
        private readonly ж<Outer> m_value;
        public outerPtr(ж<Outer> value) => m_value = value;
        public outerPtr(NilType _) => m_value = default!;
        internal static outerPtr NilInstance { get; } = new(nil);
        public ref Outer Value => ref m_value.Value;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        static Outer IPointer<Outer>.operator ~(IPointer<Outer> value) => value.Value;
    }

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    private static object? Pack(@unsafe.Pointer rtype, @unsafe.Pointer data)
    {
        heap((object?)null, out ж<object?> box);
        HeaderStore.Store(box.Reinterpret<object?, Eface>(), new Eface { rtype = rtype, data = data });
        return box.ValueSlot;
    }

    [TestMethod]
    public void AHeaderStoredOverAStructAtANamedPointerToItsFirstFieldsDefinedTypeIsThatField()
    {
        heap(new F.Msg { st = new F.State { tag = 41 }, size = 3 }, out ж<F.Msg> m);

        var view = Pack(Header(stateViewPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(m)) as stateViewPtr;

        Assert.IsNotNull(view, "a P whose underlying type is *StateView");
        Assert.AreEqual(41L, view.Value.tag, "tag, read through m's first field");

        m.Value.st.tag = 42;
        Assert.AreEqual(42L, view.Value.tag, "an alias of m.st, not a copy");
    }

    [TestMethod]
    public void AHeaderStoredOverANarrowViewAtANamedPointerToItsRootsTypeIsTheRoot()
    {
        heap(0x100000002L, out ж<long> w);

        var v = Pack(Header(int64Ptr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(w.Reinterpret<long, int>())) as int64Ptr;

        Assert.IsNotNull(v, "a P whose underlying type is *int64");
        Assert.AreSame(w, v.Box, "P wraps the root's own box");
    }

    [TestMethod]
    public void AHeaderStoredOverAReferenceBearingFirstFieldViewAtANamedPointerToItsContainerIsTheContainer()
    {
        heap(new F.Msg { st = new F.State { tag = 7 }, size = 3 }, out ж<F.Msg> m);

        var v = Pack(Header(msgPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(m.of(F.Msg.Ꮡst))) as msgPtr;

        Assert.IsNotNull(v, "a P whose underlying type is *Msg");
        Assert.AreSame(m, v.Box, "P wraps the container's own box");
    }

    [TestMethod]
    public void AHeaderStoredOverAStringHoldingStructAtANamedPointerToAShorterOneIsStillRefusedByName()
    {
        // PIN (COORD 2026-12-08): Go reads "go". This flips only with a cure for the "no one representation" limit in
        // the reflect.NewAt KnownIssues entry, which would let the shorter struct share this one's representation. No seat
        // is filed. NewAtReinterpretArmTests' two P4 arms flip with it: the doors are one family.
        heap(new Named { Name = "go", N = 5 }, out ж<Named> s);

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => Pack(Header(nameOnlyPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(s)), "no representation as a shorter one");

        StringAssert.Contains(panic.Message, "interface header not committed", "the header's own refusal");
        StringAssert.Contains(panic.Message, "its Data word is a ", "the pointer arm's refusal, not the value arm's");
        StringAssert.Contains(panic.Message, "where the Type names " + nameof(nameOnlyPtr), "reached through the named pointer");
    }

    [TestMethod]
    public void AViewWhosePrefixChainReachesNoContainerIsRefusedByNameAtANamedPointer()
    {
        // PIN (COORD 2026-12-08): both doors follow go2cs's own cast, so this flips only if (*Outer)(unsafe.Pointer(&p.A))
        // stops panicking InvalidPrefixDowncast. Go's own rule for the cast asks that TDst be no larger than T
        // (pointers.md:3376-3377), and Outer is larger than p.A's nint, so no cure is proposed; the pin shows any change to
        // the cast in all three doors.
        heap(new Point { A = 3, B = 4 }, out ж<Point> p);
        ж<nint> a = p.of(Point.ᏑA);

        Assert.ThrowsException<PanicException>(() => a.Reinterpret<nint, Outer>(), "the premise: go2cs's own cast refuses");

        PanicException panic = Assert.ThrowsException<PanicException>(
            () => Pack(Header(outerPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(a)), "the header store");

        StringAssert.Contains(panic.Message, "interface header not committed", "the header's own refusal");
        StringAssert.Contains(panic.Message, "its Data word is a ", "the pointer arm's refusal, not the value arm's");
        StringAssert.Contains(panic.Message, "where the Type names " + nameof(outerPtr), "reached through the named pointer");
    }
}
