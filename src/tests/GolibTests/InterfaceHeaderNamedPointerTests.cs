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
    private sealed class pairPtr : IPointer<Pair>, INilPointer
    {
        private readonly ж<Pair> m_value;

        public pairPtr(ж<Pair> value) => m_value = value;

        public pairPtr(NilType _) => m_value = default!;

        internal static pairPtr NilInstance { get; } = new(nil);

        internal ж<Pair> Box => m_value;

        public ref Pair Value => ref m_value.Value;

        public bool IsNull => m_value is null || m_value.IsNull;

        public bool IsNilPointer => m_value is null || m_value.IsNilPointer;

        static Pair IPointer<Pair>.operator ~(IPointer<Pair> value) => value.Value;
    }

    // A named-pointer wrapper that hands out no box: no `m_value` field, so the wrapper unwrap finds nothing. No go2cs-gen
    // wrapper has this shape; it stands for a hand-written type the header must refuse rather than read as nil.
    [GoType("ж<Pair>")]
    private sealed class boxlessPairPtr : IPointer<Pair>, INilPointer
    {
        private readonly ж<Pair> m_box;

        public boxlessPairPtr(ж<Pair> value) => m_box = value;

        public boxlessPairPtr(NilType _) => m_box = default!;

        internal static boxlessPairPtr NilInstance { get; } = new(nil);

        public ref Pair Value => ref m_box.Value;

        public bool IsNull => m_box is null || m_box.IsNull;

        public bool IsNilPointer => m_box is null || m_box.IsNilPointer;

        static Pair IPointer<Pair>.operator ~(IPointer<Pair> value) => value.Value;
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
