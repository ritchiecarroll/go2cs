// PointerFieldWordTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading.Tasks;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The word of a slice or a string, and a pointer variable read as a pointer of another type (PointerWordViews.cs): what the
/// behavioral row PointerFieldWords cannot show, because Go does it and go2cs refuses it by name.
/// </summary>
[TestClass]
public class PointerFieldWordTests
{
    private struct number { internal int value; }

    private struct word { internal @unsafe.Pointer p; }

    private struct wide { internal long value; }

    // Go's layout: n at 0, e at 8, all at 16, text at 40, any at 56.
    private struct message
    {
        internal long n;
        internal ж<number> e;
        internal slice<ж<number>> all;
        internal @string text;
        internal object any;
    }

    private static ж<message> New() => new StandardBox<message>(new message { text = "abc", any = 1 });

    private static ж<T> Field<T>(ж<message> m, nint offset) => @unsafe.Pointer.To<T>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(m), offset));

    private static void Refused(string text, Action access) => StringAssert.Contains(Assert.ThrowsException<PanicException>(access).Message, text);

    [TestMethod]
    public void AStoreIsWrittenBackWhenItSaysSo()
    {
        ж<message> m = New();
        ж<ж<int>> field = Field<ж<int>>(m, 8);

        Assert.IsTrue(field.ValueSlot is null);
        HeaderStore.StoreSlot(field, new StandardBox<int>(5));
        Assert.AreEqual(5, m.Value.e.Value.value);

        m.Value.e = new StandardBox<number>(new number { value = 6 });
        Assert.AreEqual(6, field.ValueSlot.Value);
        field.ValueSlot.Value = 7;
        Assert.AreEqual(7, m.Value.e.Value.value);

        // One pointer, however it was made.
        Assert.IsTrue(field == Field<ж<int>>(m, 8));
        Assert.AreEqual(field.GetHashCode(), Field<ж<int>>(m, 8).GetHashCode());
        Assert.IsTrue(field.ValueSlot == Field<ж<int>>(m, 8).ValueSlot);
    }

    [TestMethod]
    public void AStoreThatDoesNotSaySoIsRefusedAtTheNextAccess()
    {
        ж<message> m = New();
        ж<ж<int>> field = Field<ж<int>>(m, 8);

        field.ValueSlot = new StandardBox<int>(5);
        Refused("cannot reach the variable", () => _ = field.ValueSlot);
        Assert.IsTrue(m.Value.e is null);

        ж<slice<word>> all = Field<slice<word>>(m, 16);
        all.ValueSlot = new word[1];
        Refused("cannot reach the variable", () => _ = all.ValueSlot);
    }

    [TestMethod]
    public void AnElementStoredThroughTheSliceIsRefusedAtTheNextLoad()
    {
        ж<message> m = New();
        m.Value.all = new ж<number>[] { new StandardBox<number>(new number { value = 1 }), null! };

        slice<word> read = Field<slice<word>>(m, 16).ValueSlot;
        Assert.AreEqual(1, @unsafe.Pointer.To<number>(read[0].p).Value.value);
        Assert.IsTrue(read[1].p is null || read[1].p.IsNull);

        read[1] = read[0];
        Refused("element 1 was stored through it", () => _ = Field<slice<word>>(m, 16).ValueSlot);
        Assert.IsTrue(m.Value.all[1] is null);

        // The variable's own store makes it right again.
        m.Value.all[1] = m.Value.all[0];
        Assert.AreEqual(1, @unsafe.Pointer.To<number>(Field<slice<word>>(m, 16).ValueSlot[1].p).Value.value);
    }

    // A word that names a value of another type cannot be put in the slice.
    [TestMethod]
    public void AnAppendedWordOfAnotherTypeIsRefused()
    {
        ж<message> m = New();
        ж<slice<word>> all = Field<slice<word>>(m, 16);

        Refused("is not a pointer to a", () => HeaderStore.StoreSlot(all, append(all.ValueSlot, new word { p = @unsafe.Pointer.FromPinnedBox(New()) })));
        Refused("is not a pointer to a", () => HeaderStore.AppendSlot(all, new word(), new word { p = @unsafe.Pointer.FromPinnedBox(New()) }));
        Assert.AreEqual((nint)0, m.Value.all.Length);

        HeaderStore.AppendSlot(all, new word(), new word { p = @unsafe.Pointer.FromPinnedBox(new StandardBox<number>(new number { value = 3 })) });
        Assert.AreEqual(3, m.Value.all[1].Value.value);

        // Over a plain slice it is the append.
        ref slice<word> variable = ref heap(new slice<word>(), out ж<slice<word>> plain);
        HeaderStore.AppendSlot(plain, new word(), new word());
        Assert.AreEqual((nint)2, variable.Length);
    }

    [TestMethod]
    public void TypesOfAnotherSizeOrKindStayRefused()
    {
        ж<message> m = New();

        Assert.ThrowsException<PanicException>(() => Field<ж<long>>(m, 8).ValueSlot);
        Assert.ThrowsException<PanicException>(() => Field<ж<byte>>(m, 8).ValueSlot);
        Assert.ThrowsException<PanicException>(() => Field<slice<long>>(m, 16).ValueSlot);
        Assert.ThrowsException<PanicException>(() => Field<ж<wide>>(m, 8).ValueSlot);
    }

    // Go's layout: b at 0, h at 2, i at 4, f at 8, two at 16, small at 32, tail at 36, s at 40.
    private struct numbers
    {
        internal bool b;
        internal short h;
        internal int i;
        internal double f;
        internal pair two;
        internal int small, tail;
        internal @string s;
    }

    private struct pair { internal long x, y; }

    // A word of numbers is read from the variable, which has no address where the struct holds a reference.
    [TestMethod]
    public void AWordOfNumbersIsTheNumbers()
    {
        ж<numbers> n = new StandardBox<numbers>(new numbers { b = true, h = 2, i = 3, f = 1.5, two = new pair { x = 4, y = 5 }, small = 6, tail = 7, s = "s" });
        nuint Word(nint offset) => ((uintptr)@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(n), offset)))).Value;

        Assert.AreEqual((nuint)0x3_0002_0001, Word(0));
        Assert.AreEqual((nuint)BitConverter.DoubleToUInt64Bits(1.5), Word(8));
        Assert.AreEqual((nuint)4, Word(16));
        Assert.AreEqual((nuint)5, Word(24));
        Assert.AreEqual((nuint)0x7_0000_0006, Word(32));

        n.Value.two.y = 8;
        GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
        Assert.AreEqual((nuint)8, Word(24));

        // A number keeps no referent.
        Assert.IsNull(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(n))).RetainedSource);
    }

    [TestMethod]
    public void AWordPastTheVariableIsRefused()
    {
        ж<int> four = new StandardBox<int>(1);
        Refused("nothing holds still", () => @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(four))));

        // Half of a number, and the bytes before a pointer.
        ж<message> m = New();
        Refused("nothing holds still", () => @unsafe.Pointer.LoadWord(Field<@unsafe.Pointer>(m, 4)));
        Refused("no address", () => @unsafe.Pointer.LoadWord(Field<@unsafe.Pointer>(m, 60)));
    }

    [TestMethod]
    public void TheWordOfASliceOrAStringIsReadAndNotStored()
    {
        ж<message> m = New();
        ж<@unsafe.Pointer> all = Field<@unsafe.Pointer>(m, 16), text = Field<@unsafe.Pointer>(m, 40);

        Assert.IsTrue(@unsafe.Pointer.LoadWord(all).IsNull);
        Assert.AreEqual((byte)'a', @unsafe.Pointer.To<byte>(@unsafe.Pointer.LoadWord(text)).Value);

        m.Value.all = new ж<number>[] { null!, null! };
        @unsafe.Pointer first = @unsafe.Pointer.LoadWord(all);
        Assert.IsFalse(first.IsNull);
        Assert.IsTrue(first == @unsafe.Pointer.FromPinnedBox(Ꮡ(m.Value.all, 0)));

        // The same word is no change; any other would leave the length behind.
        @unsafe.Pointer.StoreWord(all, first);
        Refused("cannot be stored alone", () => @unsafe.Pointer.StoreWord(all, null));
        Refused("cannot be stored alone", () => @unsafe.Pointer.StoreWord(text, first));
        Assert.AreEqual((nint)2, m.Value.all.Length);
        Assert.AreEqual((@string)"abc", m.Value.text);
    }

    // The type word of an interface: Go's *itab or *_type, of which go2cs answers the nil test and equality.
    [TestMethod]
    public void TheTypeWordOfAnInterfaceIsComparedAndNotReadOrStored()
    {
        ж<message> m = New();
        ж<@unsafe.Pointer> any = Field<@unsafe.Pointer>(m, 56);
        @unsafe.Pointer number = @unsafe.Pointer.LoadWord(any);

        Assert.IsFalse(number.IsNull);
        m.Value.any = 2;
        Assert.IsTrue(number == @unsafe.Pointer.LoadWord(any));

        Refused("can be compared and not read", () => @unsafe.Pointer.To<byte>(number));
        Refused("cannot be stored alone", () => @unsafe.Pointer.StoreWord(any, null));
        Refused("cannot be stored alone", () => @unsafe.Pointer.StoreWord(any, @unsafe.Pointer.FromPinnedBox(m)));
        Assert.AreEqual(2, m.Value.any);
        @unsafe.Pointer.StoreWord(any, number);

        m.Value.any = "x";
        Assert.IsFalse(number == @unsafe.Pointer.LoadWord(any));
        m.Value.any = null!;
        Assert.IsTrue(@unsafe.Pointer.LoadWord(any).IsNull);
    }

    // Two goroutines that marshal one message read the same slice at once.
    [TestMethod]
    public void ReadersOfOneSliceDoNotDisturbEachOther()
    {
        for (int round = 0; round < 50; round++)
        {
            ж<message> m = New();
            ж<number>[] items = new ж<number>[200];

            for (int i = 0; i < items.Length; i++)
                items[i] = new StandardBox<number>(new number { value = i });

            m.Value.all = items;

            Parallel.For(0, 8, _ =>
            {
                slice<word> read = Field<slice<word>>(m, 16).ValueSlot;

                for (nint i = 0; i < read.Length; i++)
                    Assert.AreEqual((int)i, @unsafe.Pointer.To<number>(read[i].p).Value.value);
            });
        }
    }
}
