// InterfaceHeaderBoxTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An interface's (Type, Data) header read and written through <c>(*eface)(unsafe.Pointer(&amp;i))</c>: protobuf's
/// protoreflect (typeOf, valueOfIface, getIface) and reflect2 (COORD ruling 2026-12-06, option 1).
/// </summary>
/// <remarks>
/// golib is below internal/abi, so these tests register a stand-in descriptor provider. Registration is first-wins:
/// when abi's real provider came first, the same assertions hold under it, since every one is a RELATION (one word per
/// type, distinct types differ, a round trip returns what went in), never a particular descriptor. The stand-in names a
/// value's Go dynamic type as abi's does (GoReflect.GoDynamicTypeOf): a pointer is ж&lt;T&gt;, never the box class that
/// holds it, so a test that packs under a pointer's Type word passes whichever provider came first. Criteria: the Type
/// word identity across value and pointer kinds and nil; a pointer round trips to the same box and a value to a copy;
/// a whole store commits; a field store is refused by name on the next access (L1); an unminted word and a value that
/// does not implement the interface are refused by name; a store of one word at a time commits when the two name a value; only the two-unsafe.Pointer shape is admitted.
/// </remarks>
[TestClass]
public class InterfaceHeaderBoxTests
{
    public sealed class Descriptor(Type clr)
    {
        internal Type Clr { get; } = clr;
    }

    private static readonly ConcurrentDictionary<Type, ж<Descriptor>> s_descriptors = new();

    [ClassInitialize]
    public static void RegisterStandInProvider(TestContext _)
    {
        InterfaceHeaders.Register(
            static value => s_descriptors.GetOrAdd(GoReflect.GoDynamicTypeOf(value), static t => new StandardBox<Descriptor>(new Descriptor(t))),
            static descriptor => (descriptor as ж<Descriptor>)?.Value.Clr,
            static descriptor => descriptor is ж<Descriptor> { Value.Clr: { } clr } && GoReflect.GoIsDirectIface(clr) ? GoReflect.ZeroValueOf(clr) : null);
    }

    // reflect2's eface: two unsafe.Pointer words.
    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    // protoreflect's ifaceHeader: an EMPTY blank array, then the two words.
    public struct IfaceHeader
    {
        internal array<object> _ = new(0);
        public @unsafe.Pointer Type;
        public @unsafe.Pointer Data;

        public IfaceHeader() { }
    }

    // A blank that takes storage moves the words: not admitted.
    public struct Padded
    {
        internal array<nuint> _ = new(1);
        public @unsafe.Pointer Type;
        public @unsafe.Pointer Data;

        public Padded() { }
    }

    // Go's own typed shape (abi.EmptyInterface): not admitted.
    public struct TypedFirst
    {
        public ж<long> Type;
        public @unsafe.Pointer Data;
    }

    public interface IMarker
    {
        void Mark();
    }

    private static Eface Header(object? value)
    {
        builtin.heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    private static nuint Number(@unsafe.Pointer word) => word.IsNull ? 0 : word.Value.Value;

    [TestMethod]
    public void TheTypeWordIsOnePerDynamicType()
    {
        Eface a = Header(1L), b = Header(2L), c = Header(1), d = Header(new StandardBox<long>(1L));

        Assert.IsTrue(a.rtype == b.rtype, "one type, one word");
        Assert.AreEqual(Number(a.rtype), Number(b.rtype), "and one number");
        Assert.AreNotEqual(Number(a.rtype), Number(c.rtype), "int64 and int differ");
        Assert.AreNotEqual(Number(a.rtype), Number(d.rtype), "a value kind and a pointer kind differ");
        Assert.AreNotEqual((nuint)0, Number(a.rtype));
    }

    [TestMethod]
    public void ANilInterfaceReadsNilWords()
    {
        Eface h = Header(null);

        Assert.AreEqual((nuint)0, Number(h.rtype));
        Assert.AreEqual((nuint)0, Number(h.data));
    }

    [TestMethod]
    public void APointerRoundTripsToTheSameBox_AndAValueToACopy()
    {
        ж<long> pointer = new StandardBox<long>(5L);

        builtin.heap((object?)null, out ж<object?> y);
        HeaderStore.Store(y.Reinterpret<object?, Eface>(), Header(pointer));
        Assert.AreSame(pointer, y.ValueSlot, "a pointer's Data is the pointer itself");

        HeaderStore.Store(y.Reinterpret<object?, Eface>(), Header(42L));
        Assert.AreEqual(42L, y.ValueSlot, "a value's Data names a copy of it");

        HeaderStore.Store(y.Reinterpret<object?, Eface>(), Header(null));
        Assert.IsNull(y.ValueSlot, "a nil Type commits a nil interface");
    }

    [TestMethod]
    public void TheProtobufShapeReadsAndCommitsAsTheEfaceShapeDoes()
    {
        builtin.heap((object?)"s", out ж<object?> x);
        IfaceHeader h = x.Reinterpret<object?, IfaceHeader>().Value;

        builtin.heap((object?)null, out ж<object?> y);
        HeaderStore.Store(y.Reinterpret<object?, IfaceHeader>(), h);
        Assert.AreEqual("s", y.ValueSlot?.ToString());
    }

    [TestMethod]
    public void AnUncommittedFieldStoreIsRefusedByNameOnTheNextAccess()
    {
        Eface h = Header(3L);

        builtin.heap((object?)null, out ж<object?> y);
        ж<Eface> header = y.Reinterpret<object?, Eface>();
        header.Value.rtype = h.rtype;

        PanicException panic = Assert.ThrowsException<PanicException>(() => header.Value);
        StringAssert.Contains(panic.Message, "through a field's address");
        Assert.IsNull(y.ValueSlot, "the field store never reached the interface");
    }

    // The converter's emission of `e.rtype = r` and `e.data = d`: the store, then the commit.
    private static void StoreType(ж<Eface> header, @unsafe.Pointer word)
    {
        header.Value.rtype = word;
        HeaderStore.Commit(header);
    }

    private static void StoreData(ж<Eface> header, @unsafe.Pointer word)
    {
        header.Value.data = word;
        HeaderStore.Commit(header);
    }

    [TestMethod]
    public void FieldStoresCommitInEitherOrder()
    {
        Eface number = Header(3L), text = Header("s");
        ж<long> pointer = new StandardBox<long>(5L);
        Eface pointed = Header(pointer);

        builtin.heap((object?)null, out ж<object?> y);
        ж<Eface> header = y.Reinterpret<object?, Eface>();

        StoreType(header, number.rtype);
        Assert.IsNull(y.ValueSlot, "a value's Type alone names no value yet");
        Assert.AreEqual(Number(number.rtype), Number(header.Value.rtype), "the header reads back the word it holds");
        StoreData(header, number.data);
        Assert.AreEqual(3L, y.ValueSlot);

        StoreData(header, text.data);
        Assert.AreEqual(3L, y.ValueSlot, "the other type's Data alone changes nothing");
        StoreType(header, text.rtype);
        Assert.AreEqual("s", y.ValueSlot?.ToString());

        StoreType(header, pointed.rtype);
        StoreData(header, pointed.data);
        Assert.AreSame(pointer, y.ValueSlot);

        StoreType(header, nil);
        Assert.IsNull(y.ValueSlot, "a nil Type commits a nil interface");
    }

    [TestMethod]
    public void AFreshInterfaceTakesDataBeforeType()
    {
        Eface number = Header(3L);
        builtin.heap((object?)null, out ж<object?> y);
        ж<Eface> header = y.Reinterpret<object?, Eface>();

        StoreData(header, number.data);
        Assert.IsNull(y.ValueSlot);
        StoreType(header, number.rtype);
        Assert.AreEqual(3L, y.ValueSlot);
    }

    [TestMethod]
    public void TwoFieldStoresThatNameNoValueAreRefusedByName()
    {
        builtin.heap((object?)null, out ж<object?> y);
        ж<Eface> header = y.Reinterpret<object?, Eface>();

        StoreType(header, Header(3L).rtype);
        PanicException value = Assert.ThrowsException<PanicException>(() => StoreData(header, Header("s").data));
        StringAssert.Contains(value.Message, "interface header not committed");

        // A pointer's Type beside a nil Data is a value, its nil pointer, and still the first word of the pair.
        StoreType(header, Header(new StandardBox<long>(5L)).rtype);
        Assert.IsTrue(y.ValueSlot is ж<long> { IsNilPointer: true });
        PanicException pointer = Assert.ThrowsException<PanicException>(() => StoreData(header, Header(new StandardBox<@string>("s")).data));
        StringAssert.Contains(pointer.Message, "interface header not committed");
    }

    [TestMethod]
    public void AnAssignmentToTheInterfaceOverwritesAHeldHeader()
    {
        builtin.heap((object?)null, out ж<object?> y);
        ж<Eface> header = y.Reinterpret<object?, Eface>();

        StoreType(header, Header(3L).rtype);
        y.ValueSlot = "s";
        Assert.AreEqual(Number(Header("t").rtype), Number(header.Value.rtype), "the interface's own words win");
    }

    [TestMethod]
    public void AnUnmintedTypeWordIsRefusedByName()
    {
        Eface h = Header(3L);
        h.rtype = @unsafe.Pointer.FromBoxObject(new StandardBox<long>(9L));

        builtin.heap((object?)null, out ж<object?> y);
        PanicException panic = Assert.ThrowsException<PanicException>(() => HeaderStore.Store(y.Reinterpret<object?, Eface>(), h));
        StringAssert.Contains(panic.Message, "Type word");
    }

    [TestMethod]
    public void AValueThatDoesNotImplementTheInterfaceIsRefusedByName()
    {
        builtin.heap((IMarker?)null, out ж<IMarker?> y);
        PanicException panic = Assert.ThrowsException<PanicException>(() => HeaderStore.Store(y.Reinterpret<IMarker?, Eface>(), Header(3L)));
        StringAssert.Contains(panic.Message, "does not implement");
    }

    [TestMethod]
    public void OnlyTheTwoPointerShapeIsAdmitted()
    {
        Assert.IsTrue(InterfaceHeaderBox<object?, Eface>.Applies);
        Assert.IsTrue(InterfaceHeaderBox<object?, IfaceHeader>.Applies, "an empty blank array takes no storage");
        Assert.IsFalse(InterfaceHeaderBox<object?, Padded>.Applies, "a blank that takes storage moves the words");
        Assert.IsFalse(InterfaceHeaderBox<object?, TypedFirst>.Applies, "Go's typed first word is not this shape");
        Assert.IsFalse(InterfaceHeaderBox<long, Eface>.Applies, "the source must be an interface");
    }
}
