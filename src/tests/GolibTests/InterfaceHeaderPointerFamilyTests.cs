// InterfaceHeaderPointerFamilyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;
using abi = go.@internal.abi_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;

namespace GolibTests;

/// <summary>
/// An interface header's Data word and reflect's pointers are one pointer family, as they are in Go (COORD ruling
/// 2026-12-07, the eface pointer-family seat): a Data word read off <c>(*eface)(unsafe.Pointer(&amp;i))</c> is a
/// pointer <c>reflect.NewAt</c> reads and writes through, a pointer reflect hands out (<c>Value.UnsafePointer</c>) is
/// a Data word the header takes back, and a nil Data word under a pointer Type word is that pointer type's nil.
/// </summary>
/// <remarks>
/// reflect2's fork allocates through reflect and reads and writes through the words it unpacks, so each arm is a
/// shape it reaches. Every arm is a RELATION (the same variable, the same box, the same type), so it holds under
/// whichever descriptor provider registered first. Go's answers are the behavioral row InterfaceHeaderPointerFamily.
/// </remarks>
[TestClass]
public class InterfaceHeaderPointerFamilyTests
{
    private struct Pair
    {
        public nint A;
        internal @string b;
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
    public void NewAtReadsTheVariableAHeaderDataWordNames()
    {
        heap(new map<@string, nint> { ["a"] = 1 }, out ж<map<@string, nint>> m);
        heap((nint)42, out ж<nint> n);
        heap(slice<nint>([1, 2]), out ж<slice<nint>> s);
        heap(new Pair { A = 3, b = "x" }, out ж<Pair> p);

        reflect.Value mv = reflect.NewAt(reflect.TypeOf(m.Value), Header(m).data).Elem();
        Assert.AreEqual((nint)1, mv.Len(), "map: the variable's one entry");
        Assert.AreEqual(1L, mv.MapIndex(reflect.ValueOf((@string)"a")).Int(), "map: m[\"a\"]");

        Assert.AreEqual(42L, reflect.NewAt(reflect.TypeOf(n.Value), Header(n).data).Elem().Int(), "int");
        Assert.AreEqual(2L, reflect.NewAt(reflect.TypeOf(s.Value), Header(s).data).Elem().Index(1).Int(), "slice: s[1]");
        Assert.AreEqual(3L, reflect.NewAt(reflect.TypeOf(p.Value), Header(p).data).Elem().Field(0).Int(), "struct: p.A");
    }

    [TestMethod]
    public void NewAtWritesThroughAHeaderDataWordIntoTheVariable()
    {
        heap(new map<@string, nint> { ["a"] = 1 }, out ж<map<@string, nint>> m);
        heap((nint)42, out ж<nint> n);
        heap(slice<nint>([1, 2]), out ж<slice<nint>> s);

        reflect.NewAt(reflect.TypeOf(m.Value), Header(m).data).Elem().SetMapIndex(reflect.ValueOf((@string)"b"), reflect.ValueOf((nint)2));
        Assert.AreEqual((nint)2, m.Value["b"], "map: the store reached m");

        reflect.NewAt(reflect.TypeOf(n.Value), Header(n).data).Elem().SetInt(7);
        Assert.AreEqual((nint)7, n.Value, "int: the store reached n");

        reflect.NewAt(reflect.TypeOf(s.Value), Header(s).data).Elem().Index(1).SetInt(9);
        Assert.AreEqual((nint)9, s.Value[1], "slice: the store reached s's backing array");
    }

    [TestMethod]
    public void NewAtReadsWhatReflectNewsDataWordNames()
    {
        reflect.Type mt = reflect.TypeOf(new map<@string, nint>());
        reflect.Value v = reflect.New(mt);
        v.Elem().Set(reflect.ValueOf(new map<@string, nint> { ["a"] = 1 }));

        reflect.Value back = reflect.NewAt(mt, Header(v.Interface()).data).Elem();
        Assert.AreEqual(1L, back.MapIndex(reflect.ValueOf((@string)"a")).Int(), "the map reflect.New allocated");
    }

    [TestMethod]
    public void TheHeaderTakesAValueUnsafePointerAsItsDataWord()
    {
        heap((nint)7, out ж<nint> n);
        @unsafe.Pointer intPtr = Header(n).rtype;

        Assert.AreSame(n, Pack(intPtr, reflect.ValueOf(n).UnsafePointer()), "Value.UnsafePointer of &n packs back to &n");

        reflect.Value v = reflect.New(reflect.TypeOf(n.Value));
        v.Elem().SetInt(5);
        Assert.AreSame(v.Interface(), Pack(intPtr, v.UnsafePointer()), "reflect.New's pointer packs back to itself");

        heap(new Pair { A = 3 }, out ж<Pair> p);
        Assert.AreSame(p, Pack(Header(p).rtype, reflect.ValueOf(p).Elem().Addr().UnsafePointer()), "Elem().Addr() of &p packs back to &p");
    }

    [TestMethod]
    public void ANilDataWordUnderAPointerTypeIsThatPointerTypesNil()
    {
        heap((nint)7, out ж<nint> n);
        heap(new Pair(), out ж<Pair> p);

        object? v = Pack(Header(n).rtype, default);
        Assert.AreEqual("*int", reflect.TypeOf(v).String().ToString(), "TypeOf the packed *int");
        Assert.IsTrue(v is ж<nint> q && q == nil, "a nil *int");

        object? w = Pack(Header(p).rtype, default);
        Assert.AreEqual(reflect.TypeOf(p).String().ToString(), reflect.TypeOf(w).String().ToString(), "TypeOf the packed *Pair is TypeOf(&p)");
        Assert.IsTrue(w is ж<Pair> r && r == nil, "a nil *Pair");
    }

    [TestMethod]
    public void ATypeWordPacksAsTheDataOfAReflectType()
    {
        // Asserted through golib's type assertion, as converted code does: reflect.Type holds a *rtype through its adapter.
        // Row C reads REFLECT's words: a reflect.Type's Data points at the type's abi descriptor, which is the Type word of
        // a value of that type. Under a stand-in descriptor provider those are not abi descriptors at all, so the relation
        // is not this row's to assert there; it says so rather than passing.
        if (Header((nint)42).rtype.RetainedSource is not ж<abi.Type>)
            Assert.Inconclusive("a stand-in descriptor provider registered first (InterfaceHeaderBoxTests); row C reads internal/abi's descriptors");

        @unsafe.Pointer rtypeWord = Header(reflect.TypeOf((nint)0)).rtype;

        Assert.AreEqual("int", Pack(rtypeWord, Header((nint)42).rtype)._<reflect.Type>().String().ToString());

        heap((nint)7, out ж<nint> n);
        Assert.AreEqual("*int", Pack(rtypeWord, Header(n).rtype)._<reflect.Type>().String().ToString());

        reflect.Type m = Pack(rtypeWord, Header(new map<@string, nint>()).rtype)._<reflect.Type>();
        Assert.AreEqual("map[string]int", m.String().ToString());
        Assert.AreEqual(reflect.Map, m.Kind(), "Kind");
        Assert.AreEqual("string", m.Key().String().ToString(), "Key");
    }
}
