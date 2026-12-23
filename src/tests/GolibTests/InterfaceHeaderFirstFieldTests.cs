// InterfaceHeaderFirstFieldTests.cs - Gbtc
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
/// An interface header's Data word that points at a STRUCT, stored under a Type word naming a pointer to the struct's
/// FIRST field's type, is that first field, as in Go: the two start at one address (COORD 2026-12-18, the reflect2 (i)
/// seat). reflect2's fork reaches it in <c>UnsafeStructField.Get</c>: Go's <c>reflect.Type.FieldByIndex([0, 0])</c>
/// answers a StructField whose Index is <c>[0]</c>, so the fork takes the address of the embedded struct and packs it
/// under the promoted field's pointer type, <c>packEFace(*int, &amp;o.inner)</c>, which Go reads as <c>&amp;o.inner.N</c>.
/// </summary>
/// <remarks>
/// The header resolves such a word as reflect.NewAt does (GoReflect.ResolveNewAtSource): the node of the Type's pointee
/// type at offset 0 of the source, through field and element views. Before the seat every positive arm panicked "its
/// Data word is a FieldRefBox`1 where the Type names ж`1" (or a StandardBox`1): the header asked only the pointer
/// conversion, which reads a reference-bearing struct as its first field in no case. A Type whose pointee is not the
/// node at offset 0 is refused by name as before.
/// </remarks>
[TestClass]
public class InterfaceHeaderFirstFieldTests
{
    // reflect2identity's `inner`: reference-bearing, its first field an int.
    private struct Inner
    {
        public nint N;
        public @string S;

        internal static ref nint ᏑN(ref Inner instance) => ref instance.N;
        internal static ref @string ᏑS(ref Inner instance) => ref instance.S;
    }

    // reflect2identity's `outer`: the embedded inner first.
    private struct Outer
    {
        public Inner In;
        public @string A;

        internal static ref Inner ᏑIn(ref Outer instance) => ref instance.In;
        internal static ref @string ᏑA(ref Outer instance) => ref instance.A;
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

    private static @unsafe.Pointer PointerToIntType => Header(new StandardBox<nint>(0)).rtype;

    private static @unsafe.Pointer PointerToStringType => Header(new StandardBox<@string>("")).rtype;

    [TestMethod]
    public void AStructsDataWordUnderAPointerToItsFirstFieldsTypeIsThatField()
    {
        heap(new Inner { N = 1, S = "in" }, out ж<Inner> p);

        object? v = Pack(PointerToIntType, Header(p).data);
        ж<nint> n = (ж<nint>)v!;
        Assert.AreEqual((nint)1, n.Value, "the first field's value");

        n.Value = 7;
        Assert.AreEqual((nint)7, p.Value.N, "a store through the packed pointer reaches p.N");
        Assert.AreEqual((@string)"in", p.Value.S, "and nothing else");
    }

    [TestMethod]
    public void AFieldReferenceDataWordUnderAPointerToItsFirstFieldsTypeIsThatField()
    {
        // reflect2's shape: the Data word of `&o.inner`, a field-reference box, under *int.
        heap(new Outer { In = new Inner { N = 1, S = "in" }, A = "a" }, out ж<Outer> o);

        ж<nint> n = (ж<nint>)Pack(PointerToIntType, Header(o.of(Outer.ᏑIn)).data)!;
        Assert.AreEqual((nint)1, n.Value, "o.inner.N");

        n.Value = 9;
        Assert.AreEqual((nint)9, o.Value.In.N, "a store through the packed pointer reaches o.inner.N");
    }

    [TestMethod]
    public void ANestedFirstFieldIsReachedThroughEachFirstField()
    {
        heap(new Outer { In = new Inner { N = 3, S = "in" }, A = "a" }, out ж<Outer> o);

        ж<nint> n = (ж<nint>)Pack(PointerToIntType, Header(o).data)!;
        Assert.AreEqual((nint)3, n.Value, "o.inner.N, two first fields down");

        n.Value = 4;
        Assert.AreEqual((nint)4, o.Value.In.N, "the store reached o.inner.N");
    }

    // json-iterator's shape: a struct's address under its first field's OWN type, not a pointer to it.
    [TestMethod]
    public void AStructsDataWordUnderItsFirstFieldsTypeIsThatFieldsValue()
    {
        @unsafe.Pointer intType = Header((nint)0).rtype;
        heap(new Outer { In = new Inner { N = 3, S = "in" }, A = "a" }, out ж<Outer> o);

        Assert.AreEqual((nint)3, Pack(intType, Header(o).data), "o.inner.N, two first fields down");
        Assert.AreEqual((nint)3, Pack(intType, Header(o.of(Outer.ᏑIn)).data), "and from the embedded struct's own address");

        o.Value.In.N = 4;
        Assert.AreEqual((nint)4, Pack(intType, Header(o).data), "the word names the variable: a later pack reads its new value");
    }

    [TestMethod]
    public void AValueTypeWhoseNodeIsNotAtOffsetZeroIsRefusedByName()
    {
        heap(new Outer { In = new Inner { N = 3, S = "in" }, A = "a" }, out ж<Outer> o);

        PanicException panic = Assert.ThrowsException<PanicException>(() => Pack(Header((@string)"").rtype, Header(o).data));
        StringAssert.Contains(panic.Message, "its Data word holds a Outer where the Type names string");
    }

    [TestMethod]
    public void ATypeWhoseNodeIsNotAtOffsetZeroIsRefusedByName()
    {
        heap(new Outer { In = new Inner { N = 3, S = "in" }, A = "a" }, out ж<Outer> o);

        // Strings sit at offsets 8 (inner.S) and 24 (A), never at 0: the Type names no node the Data word points at.
        PanicException panic = Assert.ThrowsException<PanicException>(() => Pack(PointerToStringType, Header(o).data));
        StringAssert.Contains(panic.Message, "interface header not committed");

        panic = Assert.ThrowsException<PanicException>(() => Pack(PointerToStringType, Header(o.of(Outer.ᏑIn)).data));
        StringAssert.Contains(panic.Message, "interface header not committed");
    }
}
