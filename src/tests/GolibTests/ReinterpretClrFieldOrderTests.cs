// ReinterpretClrFieldOrderTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A struct view over a struct whose fields correspond one to one is an ALIAS only where each pair of fields also sits at
/// the same CLR offset. The CLR lays out a reference-bearing struct automatically: object references first, then scalars,
/// then struct-typed fields. So a single-field struct over a reference (a defined pointer type <c>type PT *int</c>, a
/// <c>type UP unsafe.Pointer</c>, an embedded <c>inner{p *int}</c>) is placed AFTER a scalar beside it, while the bare
/// reference it wraps is placed BEFORE it. Go lays both out in source order, so <c>(*withIP)(unsafe.Pointer(&amp;w))</c>
/// reads <c>w.b</c> as <c>v.b</c> in Go. Here the same alias would read the box's reference as <c>v.b</c>, and a write
/// through it would store a scalar into a reference slot (COORD 163508Z, item 1, the option A seat read). Such a pair
/// cannot alias in this model, so it keeps the routes after the alias arm: the view is a box over the source's order
/// token, a whole-value read refuses by name ("dereference of a managed pointer with no address"), and a field read reaches
/// the source's own field at the same Go offset where one of that type is there (the scalar beside the reference). A pair whose fields sit at the same offsets on both sides (<c>twoPT{a, b PT}</c> over <c>twoIP{a, b *int}</c>) keeps
/// aliasing, as it matches Go.
/// </summary>
[TestClass]
public class ReinterpretClrFieldOrderTests
{
    // Stand-in for go2cs-gen's defined pointer type `type PT *int`: a struct whose one field is the box.
    private struct PT
    {
        internal ж<nint> m_value;
    }

    // Stand-in for `type UP unsafe.Pointer`: a struct whose one field is the unsafe.Pointer class.
    private struct UP
    {
        internal @unsafe.Pointer m_value;
    }

    private struct withPT
    {
        public PT a;
        public nint b;
    }

    private struct withIP
    {
        public ж<nint> a;
        public nint b;
    }

    private struct withUP
    {
        public UP a;
        public nint b;
    }

    private struct withRawUP
    {
        public @unsafe.Pointer a;
        public nint b;
    }

    private struct inner
    {
        public ж<nint> p;
    }

    private struct nested
    {
        public inner i;
        public nint b;
    }

    private struct flat
    {
        public ж<nint> p;
        public nint b;
    }

    private struct twoPT
    {
        public PT a;
        public PT b;
    }

    private struct twoIP
    {
        public ж<nint> a;
        public ж<nint> b;
    }

    private struct term
    {
        public bool tilde;
        public ж<nint> typ;
    }

    private struct other
    {
        public bool tilde;
        public ж<nint> typ;
    }

    // Stand-in for go2cs-gen's `type Other other` over a struct.
    [GoType("other")] private struct Other
    {
        internal other m_value;
    }

    // Stand-in for `type OtherIP withIP`, whose struct has another CLR field order than withPT.
    [GoType("withIP")] private struct OtherIP
    {
        internal withIP m_value;
    }

    private static string PanicText(System.Action action)
    {
        try
        {
            action();
        }
        catch (PanicException panic)
        {
            return panic.Message ?? "";
        }

        Assert.Fail("no panic: the view aliased storage whose CLR field order is not the destination's");
        return "";
    }

    private static nint OffsetOfB<T>(ref T owner, ref nint b) =>
        Unsafe.ByteOffset(ref Unsafe.As<T, byte>(ref owner), ref Unsafe.As<nint, byte>(ref b));

    // The premise, measured: the scalar beside a single-field struct over a reference is laid out FIRST, and beside the
    // bare reference SECOND. If this ever stops holding, the refusals below are refusing pairs that would alias.
    [TestMethod]
    public void TheScalarBesideAWrappedReferenceIsLaidOutFirst()
    {
        withPT pt = default;
        withIP ip = default;
        nested n = default;
        flat f = default;

        Assert.AreEqual((nint)0, OffsetOfB(ref pt, ref pt.b), "withPT.b sits before the struct-typed field");
        Assert.AreEqual((nint)System.IntPtr.Size, OffsetOfB(ref ip, ref ip.b), "withIP.b sits after the reference");
        Assert.AreEqual((nint)0, OffsetOfB(ref n, ref n.b), "nested.b sits before the struct-typed field");
        Assert.AreEqual((nint)System.IntPtr.Size, OffsetOfB(ref f, ref f.b), "flat.b sits after the reference");
    }

    [TestMethod]
    public void ADefinedPointerBesideAScalarDoesNotAliasTheBarePointer()
    {
        nint n = 7;
        ж<withPT> w = Ꮡ(new withPT { a = new PT { m_value = Ꮡ(n) }, b = 5 });

        ж<withIP> v = w.Reinterpret<withPT, withIP>();
        StringAssert.Contains(PanicText(() => _ = v.Value.b), "dereference of a managed pointer with no address");
        StringAssert.Contains(PanicText(() => v.Value.b = 6), "dereference of a managed pointer with no address");

        Assert.AreEqual((nint)5, w.Value.b, "the source's scalar is untouched");
    }

    [TestMethod]
    public void TheBarePointerBesideAScalarDoesNotAliasADefinedPointer()
    {
        nint n = 7;
        ж<withIP> w = Ꮡ(new withIP { a = Ꮡ(n), b = 5 });

        ж<withPT> v = w.Reinterpret<withIP, withPT>();
        StringAssert.Contains(PanicText(() => _ = v.Value.b), "dereference of a managed pointer with no address");
    }

    [TestMethod]
    public void ADefinedUnsafePointerBesideAScalarDoesNotAliasTheBareUnsafePointer()
    {
        ж<withUP> w = Ꮡ(new withUP { b = 5 });

        ж<withRawUP> v = w.Reinterpret<withUP, withRawUP>();
        StringAssert.Contains(PanicText(() => _ = v.Value.b), "dereference of a managed pointer with no address");
    }

    [TestMethod]
    public void ANestedReferenceStructBesideAScalarDoesNotAliasTheFlatShape()
    {
        nint n = 7;
        ж<nested> w = Ꮡ(new nested { i = new inner { p = Ꮡ(n) }, b = 5 });

        ж<flat> v = w.Reinterpret<nested, flat>();
        StringAssert.Contains(PanicText(() => _ = v.Value.b), "dereference of a managed pointer with no address");

        ж<flat> f = Ꮡ(new flat { p = Ꮡ(n), b = 5 });
        ж<nested> back = f.Reinterpret<flat, nested>();
        StringAssert.Contains(PanicText(() => _ = back.Value.b), "dereference of a managed pointer with no address");
    }

    // ONE TEXT, whichever field is read first (COORD 005734Z NIT 3a): the view is a box over the source's order token, and
    // at 41db85fbc4 a field read tested the field's own layout before the token (the reference field `a` answered "its CLR
    // layout is not its Go layout") while a scalar field answered the token's text. A field of the view that is the
    // source's own field at the same Go offset is read there, as Go reads it (ж<T>.TokenField): that cure is pinned by the
    // row DefinedPointerStorageReinterpret's "struct view scalar" arm over converted types, red with it removed. These
    // hand-written stand-ins carry no converted Go layout, so the scalar is not asserted here.
    [TestMethod]
    public void AFieldOfTheViewAnswersTheWholeValueReadsText()
    {
        nint n = 7;
        ж<withPT> w = Ꮡ(new withPT { a = new PT { m_value = Ꮡ(n) }, b = 5 });
        ж<withIP> v = w.Reinterpret<withPT, withIP>();

        const string noAddress = "dereference of a managed pointer with no address";
        StringAssert.Contains(PanicText(() => _ = v.field((ref withIP s) => ref s.a)), noAddress);
        StringAssert.Contains(PanicText(() => _ = v.of((ref withIP s) => ref s.a).Value), noAddress);
        StringAssert.Contains(PanicText(() => _ = v.Value.b), noAddress);
        Assert.AreEqual((nint)5, w.Value.b, "the source is untouched");
    }

    // A field pair of two CLASSES (ж<nint> beside unsafe.Pointer, or a defined pointer's box beside uintptr's number) has
    // no fields to compare, and the rule answers "not compatible" without measuring a class's offsets: measuring one threw
    // from the alias rule's type initializer and ended the program (RD9's word view). What the fix pins is only that the
    // view answers -- Go's value or a named panic -- never the CLR's type-load failure.
    [TestMethod]
    public void AFieldPairOfTwoClassesAnswersRatherThanEndingTheProgram()
    {
        nint n = 7;
        ж<withIP> w = Ꮡ(new withIP { a = Ꮡ(n), b = 5 });
        ж<withRawUP> v = w.Reinterpret<withIP, withRawUP>();
        string read;

        try
        {
            read = v.Value.b.ToString();
        }
        catch (PanicException panic)
        {
            read = "panic";
            Assert.IsFalse(string.IsNullOrEmpty(panic.Message));
        }

        Assert.IsTrue(read is "5" or "panic", read);

        ж<PT> pt = Ꮡ(new PT { m_value = Ꮡ(n) });
        ж<uintptr> word = pt.Reinterpret<PT, uintptr>();
        Assert.IsFalse(string.IsNullOrEmpty(PanicText(() => _ = word.Value)));
    }

    // Kept: every field of both sides sits at the same CLR offset, so the alias is Go's.
    [TestMethod]
    public void TwoDefinedPointersStillAliasTwoBarePointers()
    {
        nint n = 7, m = 8, k = 9;
        ж<nint> pn = Ꮡ(n), pm = Ꮡ(m), pk = Ꮡ(k);
        ж<twoPT> w = Ꮡ(new twoPT { a = new PT { m_value = pn }, b = new PT { m_value = pm } });

        ж<twoIP> v = w.Reinterpret<twoPT, twoIP>();
        Assert.IsTrue(v.Value.a == pn, "v.a reads w.a");
        Assert.IsTrue(v.Value.b == pm, "v.b reads w.b");

        v.Value.b = pk;
        Assert.IsTrue(w.Value.b.m_value == pk, "a write through v.b is seen through w.b");
    }

    // golang.org/x/tools reads its own term as a go/types.Term, a type defined over another struct of the same fields.
    [TestMethod]
    public void ATypeDefinedOverAStructOfTheSameFieldsAliases()
    {
        nint n = 7, m = 8;
        ж<nint> pn = Ꮡ(n), pm = Ꮡ(m);
        ж<term> t = Ꮡ(new term { tilde = true, typ = pn });

        ж<Other> v = t.Reinterpret<term, Other>();
        Assert.IsTrue(v.Value.m_value.tilde);
        Assert.IsTrue(v.Value.m_value.typ == pn, "the view reads the source's pointer");

        v.Value.m_value.typ = pm;
        Assert.IsTrue(t.Value.typ == pm, "a write through the view is seen through the source");

        ж<term> back = Ꮡ(new Other { m_value = new other { typ = pm } }).Reinterpret<Other, term>();
        Assert.IsTrue(back.Value.typ == pm, "and the other way");
    }

    // The struct a defined type holds is compared field by field as any other: another CLR field order is refused.
    [TestMethod]
    public void ATypeDefinedOverAStructOfAnotherFieldOrderDoesNotAlias()
    {
        nint n = 7;
        ж<withPT> w = Ꮡ(new withPT { a = new PT { m_value = Ꮡ(n) }, b = 5 });

        StringAssert.Contains(PanicText(() => _ = w.Reinterpret<withPT, OtherIP>().Value.m_value.b), "dereference of a managed pointer with no address");
    }
}
