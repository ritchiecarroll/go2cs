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
/// does not implement the interface are refused by name; a store of one word at a time commits when the two name a value,
/// through one view or two; only the two-unsafe.Pointer shape is admitted, over a non-empty interface the itab shape,
/// and over <c>any</c> the shape whose Type word is a uintptr.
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

    // A type word as a pointer to another type (goccy/go-json's emptyInterface).
    public struct TypedFirst
    {
        public ж<long> Type;
        public @unsafe.Pointer Data;
    }

    // xsync's iface: the Type word as a number.
    public struct NumberFirst
    {
        public uintptr typ;
        public @unsafe.Pointer word;
    }

    // reflect2's iface: a pointer to an itab, whose second word is the type, then the Data word.
    public struct Itab
    {
        public @unsafe.Pointer ignore;
        public @unsafe.Pointer rtype;
    }

    public struct Iface
    {
        public ж<Itab> itab;
        public @unsafe.Pointer data;
    }

    // An itab with a word more is another layout: not admitted.
    public struct LongItab
    {
        public @unsafe.Pointer ignore;
        public @unsafe.Pointer rtype;
        public uint hash;
    }

    public struct LongIface
    {
        public ж<LongItab> itab;
        public @unsafe.Pointer data;
    }

    public struct Holder
    {
        public nint n;
        public IMarker? m;
        public object? a;
    }

    public sealed class Marked(int id) : IMarker
    {
        public int Id { get; } = id;

        public void Mark() { }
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
    public void ATypeWordDeclaredUintptrIsTheWordsNumber()
    {
        ref object a = ref builtin.heap<object>((nint)5, out ж<object> Ꮡa);
        ref object b = ref builtin.heap<object>((@string)"text", out ж<object> Ꮡb);
        ж<NumberFirst> number = Ꮡa.Reinterpret<object, NumberFirst>();

        Assert.AreEqual((uintptr)Ꮡa.Reinterpret<object, Eface>().Value.rtype, number.Value.typ, "the number is the pointer word's");
        Assert.AreNotEqual(number.Value.typ, Ꮡb.Reinterpret<object, NumberFirst>().Value.typ, "another type has another number");

        HeaderStore.Store(number, Ꮡb.Reinterpret<object, NumberFirst>().Value);
        Assert.AreEqual((@string)"text", a, "a whole store commits");

        HeaderStore.Store(number, new NumberFirst());
        Assert.IsNull(a, "two zero words are the nil interface");
        Assert.AreEqual(default(uintptr), number.Value.typ, "whose Type word is 0");
    }

    [TestMethod]
    public void ANumberThatNamesNoTypeIsRefusedByName()
    {
        ref object a = ref builtin.heap<object>((nint)5, out ж<object> Ꮡa);
        ж<NumberFirst> number = Ꮡa.Reinterpret<object, NumberFirst>();
        NumberFirst words = number.Value;
        words.typ = (uintptr)(nuint)12345;

        PanicException refused = Assert.ThrowsException<PanicException>(() => HeaderStore.Store(number, words));

        StringAssert.Contains(refused.Message, "not a type descriptor");
        Assert.AreEqual((nint)5, a, "the interface keeps its value");
    }

    [TestMethod]
    public void ANumberFirstHeaderIsOfAnyAlone()
    {
        Assert.IsTrue(InterfaceHeaderBox<NumberFirst>.AppliesTo(typeof(object)));
        Assert.IsFalse(InterfaceHeaderBox<NumberFirst>.AppliesTo(typeof(error)), "Go's first word there is an itab's address");
    }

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
        Assert.IsTrue(InterfaceHeaderBox<Eface>.AppliesTo(typeof(object)));
        Assert.IsTrue(InterfaceHeaderBox<Eface>.AppliesTo(typeof(IMarker)));
        Assert.IsTrue(InterfaceHeaderBox<IfaceHeader>.AppliesTo(typeof(object)), "an empty blank array takes no storage");
        Assert.IsFalse(InterfaceHeaderBox<Padded>.Applies, "a blank that takes storage moves the words");
        Assert.IsTrue(InterfaceHeaderBox<TypedFirst>.AppliesTo(typeof(object)), "any's first word is a pointer to a type");
        Assert.IsTrue(InterfaceHeaderBox<TypedFirst>.AppliesTo(typeof(IMarker)), "go-json reads a reflect.Type's data word through it");
        Assert.IsFalse(InterfaceHeaderBox<Eface>.AppliesTo(typeof(long)), "the source must be an interface");
        Assert.IsTrue(InterfaceHeaderBox<Iface>.AppliesTo(typeof(IMarker)), "an itab is a non-empty interface's first word");
        Assert.IsFalse(InterfaceHeaderBox<Iface>.AppliesTo(typeof(object)), "and not any's, which is the type itself");
    }

    [TestMethod]
    public void AnItabOfAnotherLayoutIsRefusedByNameWhereItIsRead()
    {
        Marked marked = new(5);
        builtin.heap((IMarker?)marked, out ж<IMarker?> y);
        LongIface header = y.Reinterpret<IMarker?, LongIface>().Value;

        Assert.AreEqual(Number(Header(marked).data) != 0, Number(header.data) != 0);
        PanicException panic = Assert.ThrowsException<PanicException>(() => header.itab.Value.rtype);
        StringAssert.Contains(panic.Message, "LongItab");
    }

    [TestMethod]
    public void AHeaderReadsAsTheInterfaceItNames()
    {
        builtin.heap(Header(7L), out ж<Eface> h);
        ж<object?> face = h.Reinterpret<Eface, object?>();
        Assert.AreEqual(7L, face.Value);

        h.ValueSlot = Header(9L);
        Assert.AreEqual(9L, face.Value, "the pointer follows the header");

        h.ValueSlot = default;
        Assert.IsNull(face.Value, "a zero header is a nil interface");

        HeaderStore.Into(face).Value = 11L;
        builtin.heap((object?)null, out ж<object?> y);
        HeaderStore.Store(y.Reinterpret<object?, Eface>(), h.ValueSlot);
        Assert.AreEqual(11L, y.ValueSlot, "a store writes both words");
    }

    [TestMethod]
    public void ATypeWordIsOnePointerOfTheDeclaredType()
    {
        static ж<long> word(object? value)
        {
            builtin.heap(value, out ж<object?> y);
            return y.Reinterpret<object?, TypedFirst>().Value.Type;
        }

        Assert.AreEqual(word(3L), word(4L));
        Assert.AreNotEqual(word(3L), word(3.5));
        Assert.IsNull(word(null));
    }

    [TestMethod]
    public void ANonEmptyInterfaceReadsAnItab()
    {
        builtin.heap((IMarker?)null, out ж<IMarker?> y);
        ж<Iface> header = y.Reinterpret<IMarker?, Iface>();

        Assert.IsNull(header.Value.itab, "a nil interface has no itab");
        Assert.AreEqual((nuint)0, Number(header.Value.data));

        Marked marked = new(1);
        y.ValueSlot = marked;
        ж<Itab> itab = header.Value.itab;

        Assert.AreEqual(Number(Header(marked).rtype), Number(itab.Value.rtype), "the itab holds the type word any's header has");
        Assert.AreEqual((nuint)0, Number(itab.Value.ignore));

        // reflect2's IFaceToEFace: the itab's type and the data, packed into any.
        builtin.heap((object?)null, out ж<object?> e);
        HeaderStore.Store(e.Reinterpret<object?, Eface>(), new Eface { rtype = itab.Value.rtype, data = header.Value.data });
        Assert.AreEqual(1, ((Marked)e.ValueSlot!).Id);

        builtin.heap((IMarker?)new Marked(2), out ж<IMarker?> z);
        Assert.IsTrue(z.Reinterpret<IMarker?, Iface>().Value.itab == itab, "one itab per interface type and dynamic type");

        // The data word stored alone, `(*iface)(unsafe.Pointer(&i)).data = d` (reflect2's assertType), keeps the itab.
        Eface second = Header(new Marked(3));
        header.Value.data = second.data;
        HeaderStore.Commit(header);
        Assert.AreEqual(3, ((Marked)y.ValueSlot!).Id);

        header.Value.itab = null!;
        HeaderStore.Commit(header);
        Assert.IsNull(y.ValueSlot, "a nil itab is the nil interface");
    }

    [TestMethod]
    public void AnInterfaceReachedThroughAPointerValueReadsItsHeader()
    {
        SliceHeaderViewRegistrations.Register<Eface>();
        SliceHeaderViewRegistrations.Register<Iface>();

        builtin.heap((object?)5L, out ж<object?> x);
        ж<Eface> header = @unsafe.Pointer.To<Eface>(@unsafe.Pointer.FromBox(x));
        Assert.AreEqual(Number(Header(5L).rtype), Number(header.Value.rtype), "a pointer to the variable, carried across");
        Assert.IsTrue(header == x.Reinterpret<object?, Eface>(), "and it is the one pointer");

        HeaderStore.Store(header, Header(7L));
        Assert.AreEqual(7L, x.ValueSlot);

        // A field of a struct, by the struct's address and the field's offset: reflect2's UnsafeStructField, then IFaceToEFace.
        builtin.heap(new Holder { m = new Marked(4), a = 6L }, out ж<Holder> h);
        @unsafe.Pointer at = @unsafe.Pointer.FromBox(h);
        ж<Iface> face = @unsafe.Pointer.To<Iface>(@unsafe.Add(at, (uintptr)(nuint)8));
        Assert.AreEqual(Number(Header(new Marked(0)).rtype), Number(face.Value.itab.Value.rtype));

        ж<Eface> any = @unsafe.Pointer.To<Eface>(@unsafe.Add(at, (uintptr)(nuint)24));
        HeaderStore.Store(any, Header("s"));
        Assert.AreEqual("s", h.Value.a?.ToString());
        System.GC.KeepAlive(h);
    }

    [TestMethod]
    public void ATupleStoreThroughTwoViewsCommitsBothWords()
    {
        // `(*eface)(p).rtype, (*eface)(p).data = r, d`: both views are read, then both words stored, then both committed.
        static void StoreBoth(ж<object?> v, Eface words, bool typeFirst)
        {
            ж<Eface> first = v.Reinterpret<object?, Eface>(), second = v.Reinterpret<object?, Eface>();

            if (typeFirst)
            {
                (first.Value.rtype, second.Value.data) = (words.rtype, words.data);
            }
            else
            {
                (first.Value.data, second.Value.rtype) = (words.data, words.rtype);
            }

            HeaderStore.Commit(first);
            HeaderStore.Commit(second);
        }

        ж<long> number = new StandardBox<long>(9L);
        ж<@string> text = new StandardBox<@string>("t");

        foreach (bool typeFirst in (bool[])[true, false])
        {
            foreach (object? before in (object?[])[null, 3L, number])
            {
                builtin.heap(before, out ж<object?> v);
                StoreBoth(v, Header("s"), typeFirst);
                Assert.AreEqual("s", v.ValueSlot?.ToString());

                builtin.heap(before, out v);
                StoreBoth(v, Header(text), typeFirst);
                Assert.AreSame(text, v.ValueSlot);
            }
        }
    }
}
