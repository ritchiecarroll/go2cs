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
    private struct stateViewPtr : IPointer<F.StateView>, ICorePointer<stateViewPtr, F.StateView>, INilPointer, System.IEquatable<stateViewPtr>
    {
        private readonly ж<F.StateView> m_value;
        public stateViewPtr(ж<F.StateView> value) => m_value = value;
        public stateViewPtr(NilType _) => m_value = default!;
        internal static stateViewPtr NilInstance => default;
        public bool Equals(stateViewPtr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is stateViewPtr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(stateViewPtr left, stateViewPtr right) => left.m_value == right.m_value;
        public static bool operator !=(stateViewPtr left, stateViewPtr right) => !(left == right);
        public static bool operator ==(stateViewPtr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(stateViewPtr value, NilType _) => !(value == nil);
        public static implicit operator stateViewPtr(ж<F.StateView> value) => new(value);
        public static implicit operator ж<F.StateView>(stateViewPtr value) => value.m_value;
        public ref F.StateView Value => ref (m_value ?? global::go.ж<F.StateView>.NilBox).Value;
        public ref F.StateView ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<F.StateView>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<F.StateView>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<F.StateView>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<F.StateView>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<F.StateView>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<F.StateView>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<F.StateView>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<F.StateView>.NilBox)).WriteReflectSlot(value);
        static F.StateView IPointer<F.StateView>.operator ~(IPointer<F.StateView> value) => value.Value;
        ж<F.StateView> ICorePointer<stateViewPtr, F.StateView>.Box => m_value;
        static stateViewPtr ICorePointer<stateViewPtr, F.StateView>.FromBox(ж<F.StateView> box) => new(box);
        internal ж<F.StateView> Box => m_value;
    }

    [GoType("ж<int64>")]
    private struct int64Ptr : IPointer<long>, ICorePointer<int64Ptr, long>, INilPointer, System.IEquatable<int64Ptr>
    {
        private readonly ж<long> m_value;
        public int64Ptr(ж<long> value) => m_value = value;
        public int64Ptr(NilType _) => m_value = default!;
        internal static int64Ptr NilInstance => default;
        public bool Equals(int64Ptr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is int64Ptr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(int64Ptr left, int64Ptr right) => left.m_value == right.m_value;
        public static bool operator !=(int64Ptr left, int64Ptr right) => !(left == right);
        public static bool operator ==(int64Ptr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(int64Ptr value, NilType _) => !(value == nil);
        public static implicit operator int64Ptr(ж<long> value) => new(value);
        public static implicit operator ж<long>(int64Ptr value) => value.m_value;
        public ref long Value => ref (m_value ?? global::go.ж<long>.NilBox).Value;
        public ref long ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<long>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<long>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<long>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<long>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<long>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<long>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<long>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<long>.NilBox)).WriteReflectSlot(value);
        static long IPointer<long>.operator ~(IPointer<long> value) => value.Value;
        ж<long> ICorePointer<int64Ptr, long>.Box => m_value;
        static int64Ptr ICorePointer<int64Ptr, long>.FromBox(ж<long> box) => new(box);
        internal ж<long> Box => m_value;
    }

    [GoType("ж<Msg>")]
    private struct msgPtr : IPointer<F.Msg>, ICorePointer<msgPtr, F.Msg>, INilPointer, System.IEquatable<msgPtr>
    {
        private readonly ж<F.Msg> m_value;
        public msgPtr(ж<F.Msg> value) => m_value = value;
        public msgPtr(NilType _) => m_value = default!;
        internal static msgPtr NilInstance => default;
        public bool Equals(msgPtr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is msgPtr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(msgPtr left, msgPtr right) => left.m_value == right.m_value;
        public static bool operator !=(msgPtr left, msgPtr right) => !(left == right);
        public static bool operator ==(msgPtr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(msgPtr value, NilType _) => !(value == nil);
        public static implicit operator msgPtr(ж<F.Msg> value) => new(value);
        public static implicit operator ж<F.Msg>(msgPtr value) => value.m_value;
        public ref F.Msg Value => ref (m_value ?? global::go.ж<F.Msg>.NilBox).Value;
        public ref F.Msg ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<F.Msg>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<F.Msg>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<F.Msg>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<F.Msg>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<F.Msg>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<F.Msg>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<F.Msg>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<F.Msg>.NilBox)).WriteReflectSlot(value);
        static F.Msg IPointer<F.Msg>.operator ~(IPointer<F.Msg> value) => value.Value;
        ж<F.Msg> ICorePointer<msgPtr, F.Msg>.Box => m_value;
        static msgPtr ICorePointer<msgPtr, F.Msg>.FromBox(ж<F.Msg> box) => new(box);
        internal ж<F.Msg> Box => m_value;
    }

    [GoType("ж<NameOnly>")]
    private struct nameOnlyPtr : IPointer<NameOnly>, ICorePointer<nameOnlyPtr, NameOnly>, INilPointer, System.IEquatable<nameOnlyPtr>
    {
        private readonly ж<NameOnly> m_value;
        public nameOnlyPtr(ж<NameOnly> value) => m_value = value;
        public nameOnlyPtr(NilType _) => m_value = default!;
        internal static nameOnlyPtr NilInstance => default;
        public bool Equals(nameOnlyPtr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is nameOnlyPtr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(nameOnlyPtr left, nameOnlyPtr right) => left.m_value == right.m_value;
        public static bool operator !=(nameOnlyPtr left, nameOnlyPtr right) => !(left == right);
        public static bool operator ==(nameOnlyPtr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(nameOnlyPtr value, NilType _) => !(value == nil);
        public static implicit operator nameOnlyPtr(ж<NameOnly> value) => new(value);
        public static implicit operator ж<NameOnly>(nameOnlyPtr value) => value.m_value;
        public ref NameOnly Value => ref (m_value ?? global::go.ж<NameOnly>.NilBox).Value;
        public ref NameOnly ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<NameOnly>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<NameOnly>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<NameOnly>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<NameOnly>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<NameOnly>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<NameOnly>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<NameOnly>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<NameOnly>.NilBox)).WriteReflectSlot(value);
        static NameOnly IPointer<NameOnly>.operator ~(IPointer<NameOnly> value) => value.Value;
        ж<NameOnly> ICorePointer<nameOnlyPtr, NameOnly>.Box => m_value;
        static nameOnlyPtr ICorePointer<nameOnlyPtr, NameOnly>.FromBox(ж<NameOnly> box) => new(box);
    }

    [GoType("ж<Outer>")]
    private struct outerPtr : IPointer<Outer>, ICorePointer<outerPtr, Outer>, INilPointer, System.IEquatable<outerPtr>
    {
        private readonly ж<Outer> m_value;
        public outerPtr(ж<Outer> value) => m_value = value;
        public outerPtr(NilType _) => m_value = default!;
        internal static outerPtr NilInstance => default;
        public bool Equals(outerPtr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is outerPtr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(outerPtr left, outerPtr right) => left.m_value == right.m_value;
        public static bool operator !=(outerPtr left, outerPtr right) => !(left == right);
        public static bool operator ==(outerPtr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(outerPtr value, NilType _) => !(value == nil);
        public static implicit operator outerPtr(ж<Outer> value) => new(value);
        public static implicit operator ж<Outer>(outerPtr value) => value.m_value;
        public ref Outer Value => ref (m_value ?? global::go.ж<Outer>.NilBox).Value;
        public ref Outer ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<Outer>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<Outer>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<Outer>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<Outer>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<Outer>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<Outer>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<Outer>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<Outer>.NilBox)).WriteReflectSlot(value);
        static Outer IPointer<Outer>.operator ~(IPointer<Outer> value) => value.Value;
        ж<Outer> ICorePointer<outerPtr, Outer>.Box => m_value;
        static outerPtr ICorePointer<outerPtr, Outer>.FromBox(ж<Outer> box) => new(box);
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

        object? viewValue = Pack(Header(stateViewPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(m));

        Assert.IsInstanceOfType(viewValue, typeof(stateViewPtr), "a P whose underlying type is *StateView");
        var view = (stateViewPtr)viewValue!;
        Assert.AreEqual(41L, view.Value.tag, "tag, read through m's first field");

        m.Value.st.tag = 42;
        Assert.AreEqual(42L, view.Value.tag, "an alias of m.st, not a copy");
    }

    [TestMethod]
    public void AHeaderStoredOverANarrowViewAtANamedPointerToItsRootsTypeIsTheRoot()
    {
        heap(0x100000002L, out ж<long> w);

        object? vValue = Pack(Header(int64Ptr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(w.Reinterpret<long, int>()));

        Assert.IsInstanceOfType(vValue, typeof(int64Ptr), "a P whose underlying type is *int64");
        var v = (int64Ptr)vValue!;
        Assert.AreSame(w, v.Box, "P wraps the root's own box");
    }

    [TestMethod]
    public void AHeaderStoredOverAReferenceBearingFirstFieldViewAtANamedPointerToItsContainerIsTheContainer()
    {
        heap(new F.Msg { st = new F.State { tag = 7 }, size = 3 }, out ж<F.Msg> m);

        object? vValue = Pack(Header(msgPtr.NilInstance).rtype, @unsafe.Pointer.FromPinnedBox(m.of(F.Msg.Ꮡst)));

        Assert.IsInstanceOfType(vValue, typeof(msgPtr), "a P whose underlying type is *Msg");
        var v = (msgPtr)vValue!;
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
        // (pointers.md:3702-3703), and Outer is larger than p.A's nint, so no cure is proposed; the pin shows any change to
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
