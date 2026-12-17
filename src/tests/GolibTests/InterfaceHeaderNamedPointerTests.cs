// InterfaceHeaderNamedPointerTests.cs - Gbtc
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

namespace GolibTests;

/// <summary>
/// A named pointer type (<c>type P *pair</c>) in an interface header: its Data word is the pointer itself, the pointee's
/// box or nil, exactly as for <c>*pair</c> (COORD dispatch 2026-12-08, I9-EFACE-NAMEDPTR). go2cs emits such a type as a
/// generated wrapper class over a <c>ж&lt;pair&gt;</c>, so the header commit wraps the Data word's box into that class
/// and the unpack hands out the box the wrapper holds, never a box around the wrapper.
/// </summary>
/// <remarks>
/// Every arm is a RELATION (the same box, the same wrapper type), so it holds under whichever descriptor provider
/// registered first. Go's answers are the behavioral row InterfaceHeaderNamedPointer.
/// </remarks>
[TestClass]
public class InterfaceHeaderNamedPointerTests
{
    private struct Pair
    {
        public nint A;
        internal @string b;
    }

    // A stand-in for the go2cs-gen named-pointer wrapper, the same shape NamedPointerAssignabilityTests reproduces: a
    // [GoType("ж<...>")] class with a private `m_value` box, a constructor over the box and a NilType constructor.
    [GoType("ж<Pair>")]
    private struct pairPtr : IPointer<Pair>, ICorePointer<pairPtr, Pair>, INilPointer, System.IEquatable<pairPtr>
    {
        private readonly ж<Pair> m_value;
        public pairPtr(ж<Pair> value) => m_value = value;
        public pairPtr(NilType _) => m_value = default!;
        internal static pairPtr NilInstance => default;
        public bool Equals(pairPtr other) => m_value == other.m_value;
        public override bool Equals(object? obj) => obj is pairPtr other && m_value == other.m_value;
        public override int GetHashCode() => m_value?.GetHashCode() ?? 0;
        public static bool operator ==(pairPtr left, pairPtr right) => left.m_value == right.m_value;
        public static bool operator !=(pairPtr left, pairPtr right) => !(left == right);
        public static bool operator ==(pairPtr value, NilType _) => value.m_value is null || value.m_value.IsNilPointer;
        public static bool operator !=(pairPtr value, NilType _) => !(value == nil);
        public static implicit operator pairPtr(ж<Pair> value) => new(value);
        public static implicit operator ж<Pair>(pairPtr value) => value.m_value;
        public ref Pair Value => ref (m_value ?? global::go.ж<Pair>.NilBox).Value;
        public ref Pair ValueSlot => ref m_value.ValueSlot;
        public bool IsNull => m_value is null || m_value.IsNull;
        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_value ?? global::go.ж<Pair>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_value ?? global::go.ж<Pair>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_value ?? global::go.ж<Pair>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_value ?? global::go.ж<Pair>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_value ?? global::go.ж<Pair>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_value ?? global::go.ж<Pair>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_value ?? global::go.ж<Pair>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_value ?? global::go.ж<Pair>.NilBox)).WriteReflectSlot(value);
        static Pair IPointer<Pair>.operator ~(IPointer<Pair> value) => value.Value;
        ж<Pair> ICorePointer<pairPtr, Pair>.Box => m_value;
        static pairPtr ICorePointer<pairPtr, Pair>.FromBox(ж<Pair> box) => new(box);
        internal ж<Pair> Box => m_value;
    }

    // A named-pointer wrapper that hands out no box: no `m_value` field, so the wrapper unwrap finds nothing. No go2cs-gen
    // wrapper has this shape; it stands for a hand-written type the header must refuse rather than read as nil.
    [GoType("ж<Pair>")]
    private struct boxlessPairPtr : IPointer<Pair>, ICorePointer<boxlessPairPtr, Pair>, INilPointer, System.IEquatable<boxlessPairPtr>
    {
        private readonly ж<Pair> m_box;
        public boxlessPairPtr(ж<Pair> value) => m_box = value;
        public boxlessPairPtr(NilType _) => m_box = default!;
        internal static boxlessPairPtr NilInstance => default;
        public bool Equals(boxlessPairPtr other) => m_box == other.m_box;
        public override bool Equals(object? obj) => obj is boxlessPairPtr other && m_box == other.m_box;
        public override int GetHashCode() => m_box?.GetHashCode() ?? 0;
        public static bool operator ==(boxlessPairPtr left, boxlessPairPtr right) => left.m_box == right.m_box;
        public static bool operator !=(boxlessPairPtr left, boxlessPairPtr right) => !(left == right);
        public static bool operator ==(boxlessPairPtr value, NilType _) => value.m_box is null || value.m_box.IsNilPointer;
        public static bool operator !=(boxlessPairPtr value, NilType _) => !(value == nil);
        public static implicit operator boxlessPairPtr(ж<Pair> value) => new(value);
        public static implicit operator ж<Pair>(boxlessPairPtr value) => value.m_box;
        public ref Pair Value => ref (m_box ?? global::go.ж<Pair>.NilBox).Value;
        public ref Pair ValueSlot => ref m_box.ValueSlot;
        public bool IsNull => m_box is null || m_box.IsNull;
        public bool IsNilPointer => m_box is null || m_box.IsNilPointer;
        nuint INilPointer.PointerOrderToken => (m_box ?? global::go.ж<Pair>.NilBox).PointerOrderToken;
        object INilPointer.ReferentObject => (m_box ?? global::go.ж<Pair>.NilBox).ReferentObject;
        nuint INilPointer.StableAddress() => ((INilPointer)(m_box ?? global::go.ж<Pair>.NilBox)).StableAddress();
        object? INilPointer.PinnableStorage => (m_box ?? global::go.ж<Pair>.NilBox).PinnableStorage;
        bool INilPointer.IsPinnedAt(nuint address) => (m_box ?? global::go.ж<Pair>.NilBox).IsPinnedAt(address);
        bool INilPointer.IsOrderTokenAt(nuint number) => (m_box ?? global::go.ж<Pair>.NilBox).IsOrderTokenAt(number);
        object? IGoReflectPointer.ReadReflectSlot() => ((IGoReflectPointer)(m_box ?? global::go.ж<Pair>.NilBox)).ReadReflectSlot();
        void IGoReflectPointer.WriteReflectSlot(object? value) => ((IGoReflectPointer)(m_box ?? global::go.ж<Pair>.NilBox)).WriteReflectSlot(value);
        static Pair IPointer<Pair>.operator ~(IPointer<Pair> value) => value.Value;
        ж<Pair> ICorePointer<boxlessPairPtr, Pair>.Box => m_box;
        static boxlessPairPtr ICorePointer<boxlessPairPtr, Pair>.FromBox(ж<Pair> box) => new(box);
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
    public void ANilDataWordUnderANamedPointerTypeIsThatTypesNil()
    {
        object? v = Pack(Header(pairPtr.NilInstance).rtype, default);

        Assert.IsInstanceOfType(v, typeof(pairPtr), "the packed value is the named pointer type, not *Pair");
        Assert.IsTrue(((pairPtr)v!).IsNilPointer, "a nil P");
    }

    [TestMethod]
    public void ALiveDataWordUnderANamedPointerTypeWrapsThePointeesBox()
    {
        heap(new Pair { A = 3, b = "x" }, out ж<Pair> p);

        object? v = Pack(Header(pairPtr.NilInstance).rtype, Header(p).data);

        Assert.IsInstanceOfType(v, typeof(pairPtr), "the packed value is the named pointer type, not *Pair");
        pairPtr q = (pairPtr)v!;
        Assert.AreSame(p, q.Box, "(*Pair)(q) == &p: the wrapper holds the Data word's box");
        Assert.AreEqual((nint)3, q.Value.A, "q.A");

        q.Value.A = 8;
        Assert.AreEqual((nint)8, p.Value.A, "a write through q reaches p");
    }

    [TestMethod]
    public void TheDataWordOfANamedPointerIsTheBoxItWraps()
    {
        heap(new Pair { A = 3, b = "x" }, out ж<Pair> p);

        Eface live = Header(new pairPtr(p));
        Assert.AreSame(p, live.data.RetainedSource, "unpackEFace(P(&p)).data carries &p's own box");
        Assert.IsTrue(live.data == Header(p).data, "unpackEFace(P(&p)).data == unsafe.Pointer(&p)");

        Assert.IsTrue(Header(pairPtr.NilInstance).data == nil, "unpackEFace(P(nil)).data == nil");
    }

    [TestMethod]
    public void ALiveNamedPointerWhoseWrapperHandsOutNoBoxIsRefusedByName()
    {
        heap(new Pair { A = 3, b = "x" }, out ж<Pair> p);

        PanicException refusal = Assert.ThrowsException<PanicException>(() => Header(new boxlessPairPtr(p)),
            "a live named pointer whose box cannot be read must not unpack as Data nil");
        StringAssert.Contains(refusal.Message, nameof(boxlessPairPtr), "the refusal names the type");
        StringAssert.Contains(refusal.Message, "hands out no pointer box", "the refusal names the reason");

        Assert.IsTrue(Header(boxlessPairPtr.NilInstance).data == nil, "that type's nil still unpacks as Data nil");
    }
}
