// PointerWordViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Two unsafe views of a pointer's own storage (COORD 165611Z, the reviewer's RD9 and RD6 probes).
/// <para>
/// The WORD VIEW: <c>w := (*uintptr)(unsafe.Pointer(&amp;p))</c>, then <c>q := (**int)(unsafe.Pointer(w))</c>, is <c>&amp;p</c>
/// again in Go. A pointer slot holds a reference here and has no address, so <c>w</c> is a box over the slot's ORDER TOKEN,
/// and its reinterpret resolves the token to the box it names. A native box over the token read a nil reference instead.
/// </para>
/// <para>
/// The SLICE VIEW: <c>unsafe.Slice((**int)(unsafe.Pointer(&amp;s[0])), n)</c> over a <c>[]PT</c> with <c>type PT *int</c>. A
/// span over reference-bearing elements cannot be made, and the CLR's refusal is an ArgumentException that no recover
/// reaches, which ended the program. It is refused by name. Go aliases the elements; that stays open.
/// </para>
/// </summary>
[TestClass]
public class PointerWordViewTests
{
    // Stand-in for go2cs-gen's defined pointer type `type PT *int`: a struct whose one field is the box.
    private struct PT
    {
        internal ж<nint> m_value;
    }

    [TestMethod]
    public void APointerSlotReadAsAWordAndBackIsTheSlot()
    {
        nint n = 7, m = 8;
        ж<nint> bn = Ꮡ(n), bm = Ꮡ(m);
        ж<ж<nint>> ip = Ꮡ(bn);

        ж<uintptr> w = ip.Reinterpret<ж<nint>, uintptr>();
        ж<ж<nint>> q = w.Reinterpret<uintptr, ж<nint>>();

        Assert.AreEqual((nint)7, q.Value.Value);
        q.Value = bm;
        Assert.AreSame(bm, ip.Value, "the write through the word view reaches the slot");
    }

    [TestMethod]
    public void AnUnsafeSliceOverReferenceElementsOfAnotherTypeIsRefusedByName()
    {
        nint n = 7, m = 8;
        slice<PT> s = slice<PT>([new PT { m_value = Ꮡ(n) }, new PT { m_value = Ꮡ(m) }]);
        ж<ж<nint>> first = Ꮡ(s, 0).Reinterpret<PT, ж<nint>>();

        try
        {
            _ = @unsafe.Slice(first, 2);
            Assert.Fail("no panic");
        }
        catch (PanicException panic)
        {
            StringAssert.Contains(panic.Message, "elements that hold references are viewed only in a Go slice or array");
        }
    }

    private struct Holder
    {
        internal @string Name;
    }

    // `*(**T)(unsafe.Pointer(&u))` with `u := uintptr(unsafe.Pointer(p))`: wazero's table of functions.
    [TestMethod]
    public void AVariableThatHoldsAPointersNumberIsReadAsThePointer()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" }), b = Ꮡ(new Holder { Name = "b" });
        ж<uintptr> u = Ꮡ((uintptr)a);
        ж<ж<Holder>> p = u.Reinterpret<uintptr, ж<Holder>>();

        Assert.IsTrue(p.Value.Equals(a));
        u.Value = (uintptr)b;
        Assert.IsTrue(p.Value.Equals(b), "the view follows the variable");
        HeaderStore.StoreSlot(p, a);
        Assert.AreEqual((uintptr)a, u.Value, "a store leaves the pointer's number in the variable");
        HeaderStore.StoreSlot(p, null!);
        Assert.AreEqual(default, u.Value);
        Assert.IsNull(p.ValueSlot);
        Assert.IsTrue(p.Reinterpret<ж<Holder>, uintptr>().Equals(u), "converted back, it is the variable's own pointer");
    }

    [TestMethod]
    public void AStoreTheViewIsNotToldOfIsRefusedAtTheNextAccess()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" });
        ж<uintptr> u = Ꮡ(default(uintptr));
        ж<ж<Holder>> p = u.Reinterpret<uintptr, ж<Holder>>();
        p.ValueSlot = a;

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => p.ValueSlot).Message, "store it whole, *p = v");
    }

    // unsafe.Slice over numbers is a slice of the pointers they name, and it ends with the storage that holds the numbers.
    [TestMethod]
    public void ASliceOverNumbersHoldsThePointersTheyName()
    {
        NativeArrayOpeners.RegisterPointerArray<Holder>(); // what go2cs-gen writes where a package spells []*Holder over an address
        ж<Holder> a = Ꮡ(new Holder { Name = "a" }), b = Ꮡ(new Holder { Name = "b" });
        slice<uintptr> numbers = new[] { default, (uintptr)a, (uintptr)b };
        ж<ж<Holder>> second = Ꮡ(numbers, 1).Reinterpret<uintptr, ж<Holder>>();

        slice<ж<Holder>> pointers = @unsafe.Slice(second, 2);
        Assert.AreEqual((nint)2, pointers.Length);
        Assert.IsTrue(pointers[0].Equals(a) && pointers[1].Equals(b));
        pointers[1].Value.Name = "bb";
        Assert.IsTrue(b.Value.Name == "bb");

        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => @unsafe.Slice(second, 3)).Message, "passes the end of the Go array");
    }

    // The pointer is the variable's: its number, and what it converts back to.
    [TestMethod]
    public void AViewOfANumberHasTheVariablesNumber()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" });
        slice<uintptr> numbers = new[] { default, (uintptr)a };

        foreach (ж<uintptr> u in new[] { Ꮡ((uintptr)a), Ꮡ(numbers, 1) })
        {
            ж<ж<Holder>> p = u.Reinterpret<uintptr, ж<Holder>>(), q = @unsafe.Pointer.To<ж<Holder>>((uintptr)u);
            Assert.AreEqual((uintptr)u, (uintptr)p);
            Assert.AreEqual((uintptr)@unsafe.Pointer.FromBox(u), (uintptr)@unsafe.Pointer.FromBox(p));
            Assert.IsTrue(p.Equals(q) && q.Equals(p) && p.GetHashCode() == q.GetHashCode());
            Assert.IsTrue(q.Value.Equals(a));
        }
    }

    private struct OnePointer
    {
        internal ж<Holder> P;

        internal static ref ж<Holder> ᏑP(ref OnePointer one) => ref one.P;
    }

    private struct Nested
    {
        internal OnePointer One;
    }

    // `(*struct{ p *T })(unsafe.Pointer(&u))`, whose stores the converter announces; it announces none into a deeper struct.
    [TestMethod]
    public void AStructOfOnePointerIsReadFromTheNumber()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" }), b = Ꮡ(new Holder { Name = "b" });
        ж<uintptr> u = Ꮡ((uintptr)a);
        ж<OnePointer> p = u.Reinterpret<uintptr, OnePointer>();

        Assert.IsTrue(p.Value.P.Equals(a));
        HeaderStore.StoreSlot(p, new OnePointer { P = b });
        Assert.AreEqual((uintptr)b, u.Value);
        p.ValueSlot.P = a;
        p.OnHeaderStore();
        Assert.AreEqual((uintptr)a, u.Value);
        Assert.ThrowsException<PanicException>(() => u.Reinterpret<uintptr, Nested>().Value);
    }

    // `&n.next`, n a *struct{ next *T } over a word of a slice, a variable or C memory: the word's own address, whichever it is.
    [TestMethod]
    public unsafe void TheFieldOfAStructOfOnePointerIsTheWord()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" }), b = Ꮡ(new Holder { Name = "b" });
        slice<uintptr> numbers = new uintptr[2];
        nuint* words = (nuint*)NativeMemory.AllocZeroed(2, (nuint)sizeof(nuint));

        try
        {
            foreach (ж<uintptr> word in new[] { Ꮡ(numbers, 1), Ꮡ((uintptr)0), new NativeBox<uintptr>((nuint)(words + 1)) })
            {
                word.Value = (uintptr)a;
                ж<OnePointer> n = word.Reinterpret<uintptr, OnePointer>();
                ж<ж<Holder>> next = n.of(OnePointer.ᏑP);

                Assert.AreEqual((uintptr)word, (uintptr)next);
                Assert.AreEqual((uintptr)@unsafe.Pointer.FromBox(word), (uintptr)@unsafe.Pointer.FromBox(next));
                Assert.IsTrue(next == word.Reinterpret<uintptr, ж<Holder>>() && word.Reinterpret<uintptr, ж<Holder>>() == next);
                Assert.AreEqual((uintptr)a, @unsafe.Pointer.To<uintptr>(@unsafe.Pointer.FromBox(next)).Value);

                Assert.IsTrue(n.Reinterpret<OnePointer, ж<Holder>>() == next && @unsafe.Pointer.To<ж<Holder>>(@unsafe.Pointer.FromBox(n)) == next, "(**T)(unsafe.Pointer(n))");
                Assert.IsTrue(next.Value.Equals(a));
                HeaderStore.StoreSlot(next, b);
                Assert.AreEqual((uintptr)b, word.Value);
                Assert.IsTrue(n.Value.P.Equals(b));
            }

            *words = 77;
            ж<ж<Holder>> second = new NativeBox<uintptr>((nuint)(words + 1)).Reinterpret<uintptr, OnePointer>().of(OnePointer.ᏑP);
            Assert.AreEqual((uintptr)77, @unsafe.Pointer.To<uintptr>(@unsafe.Add(@unsafe.Pointer.FromBox(second), -8)).Value, "the word before it");

            words[1] = unchecked((nuint)0x0102030405060708);
            Assert.AreEqual((byte)8, second.Reinterpret<ж<Holder>, byte>().Value, "its bytes");
            Assert.AreEqual(0x05060708u, @unsafe.Pointer.To<uint>(@unsafe.Pointer.FromBox(second)).Value);
            @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Pointer.FromBox(second)), 8)[1] = 9;
            Assert.AreEqual(0x0102030405060908, (long)words[1]);
        }
        finally
        {
            NativeMemory.Free(words);
        }

        System.GC.KeepAlive((a, b));
    }

    // `unsafe.Pointer(&n.next) == unsafe.Add(p, 0)`, n laid over a word of a []byte or of a []uintptr at p.
    [TestMethod]
    public void AWordOfABufferIsOnePointerHoweverItIsReached()
    {
        slice<byte> bytes = new byte[64];
        slice<uintptr> numbers = new uintptr[8];

        foreach (@unsafe.Pointer start in new[] { @unsafe.Pointer.FromBox(Ꮡ(bytes, 32)), @unsafe.Pointer.FromBox(Ꮡ(numbers, 2)) })
        {
            ж<OnePointer> n = @unsafe.Pointer.To<OnePointer>(start);

            foreach (@unsafe.Pointer same in new[] { @unsafe.Pointer.FromBox(n), @unsafe.Pointer.FromBox(n.of(OnePointer.ᏑP)) })
            {
                foreach (@unsafe.Pointer moved in new[] { start, @unsafe.Add(start, 0), @unsafe.Add(@unsafe.Add(start, 8), -8) })
                {
                    Assert.IsTrue(same.Equals(moved) && moved.Equals(same));
                    Assert.AreEqual(moved.GetHashCode(), same.GetHashCode(), "a map's key");
                }

                Assert.IsFalse(same.Equals(@unsafe.Add(start, 8)));
            }
        }
    }

    private struct OneNumber
    {
        internal uintptr W;

        internal static ref uintptr ᏑW(ref OneNumber one) => ref one.W;
    }

    // `(*holder)(unsafe.Pointer(&h.w)) == h`.
    [TestMethod]
    public void TheStructOfAnOnlyFieldIsTheStruct()
    {
        ж<OneNumber> h = Ꮡ(new OneNumber { W = 5 });
        ж<uintptr> w = h.of(OneNumber.ᏑW);

        Assert.AreSame(h, w.Reinterpret<uintptr, OneNumber>());
        Assert.AreSame(h, w.Reinterpret<uintptr, ulong>().Reinterpret<ulong, OneNumber>());
    }

    // A func's word in a variable, stored and read. A word that names no func is refused where it is read, and may be stored over.
    [TestMethod]
    public void AVariableThatHoldsAFuncsWordIsReadAsTheFunc()
    {
        Func<nint, nint> triple = static n => 3 * n;
        ж<uintptr> u = Ꮡ((uintptr)12345);
        ж<Func<nint, nint>> p = u.Reinterpret<uintptr, Func<nint, nint>>();

        Assert.ThrowsException<PanicException>(() => p.ValueSlot);
        HeaderStore.StoreSlot(p, triple);
        Assert.AreEqual((uintptr)GoFuncCookie.Of(triple), u.Value);
        Assert.AreEqual((nint)15, p.ValueSlot(5));
        HeaderStore.StoreSlot(p, null!);
        Assert.AreEqual(default, u.Value);
    }

    // C memory: the word there is the number, of a Go pointer or of a place in C memory, or a func's word.
    [TestMethod]
    public unsafe void AWordOfCMemoryIsReadAsThePointerItNames()
    {
        ж<Holder> a = Ꮡ(new Holder { Name = "a" });
        nuint* words = (nuint*)NativeMemory.AllocZeroed(4, (nuint)sizeof(nuint));

        try
        {
            nuint address = (nuint)words;
            words[0] = ((uintptr)a).Value;
            words[1] = address + (nuint)(2 * sizeof(nuint));
            words[2] = 41;

            ж<ж<Holder>> first = @unsafe.Pointer.To<ж<Holder>>((uintptr)address);
            Assert.IsTrue(first.Value.Equals(a));
            Assert.AreEqual(address, ((uintptr)first).Value);

            ж<ж<long>> second = @unsafe.Pointer.To<ж<long>>((uintptr)(address + (nuint)sizeof(nuint)));
            second.Value.Value++;
            Assert.AreEqual((nuint)42, words[2]);

            ж<Func<nint, nint>> func = @unsafe.Pointer.To<Func<nint, nint>>((uintptr)(address + (nuint)(3 * sizeof(nuint))));
            Assert.IsNull(func.ValueSlot);
            HeaderStore.StoreSlot(func, static n => 2 * n);
            Assert.AreEqual((nint)8, func.ValueSlot(4));
            Assert.AreNotEqual((nuint)0, words[3]);
        }
        finally
        {
            NativeMemory.Free(words);
        }

        System.GC.KeepAlive(a);
    }
}
