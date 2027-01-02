// FieldHoldTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>unsafe.Slice</c> over a number field of a struct that holds references, <c>unsafe.Slice((*byte)(unsafe.Pointer(&amp;st.seq)),
/// 4)</c> with a string beside <c>seq</c>: the slice shares the field and holds its object still (FieldHold.cs).
/// </summary>
/// <remarks>
/// GCHandle does not pin such an object, so the field was refused, and a field of a slice's element was viewed at an address
/// nothing held: the collector moved the array and the slice read and wrote what was there next. The converted forms are the
/// UnsafeSliceArrayPointer behavioral row.
/// </remarks>
[TestClass]
public unsafe class FieldHoldTests
{
    private struct state
    {
        internal @string name;
        internal uint seq;
        internal uint after;

        internal static ref uint Ꮡseq(ref state instance) => ref instance.seq;
    }

    private static nuint AddressOf(ж<uint> field) => (nuint)Unsafe.AsPointer(ref field.Value);

    private static void Compact()
    {
        for (int i = 0; i < 4; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    // Garbage between the objects, so that a compacting collection has somewhere to move them.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static List<ж<uint>> Fields(int count, bool elements)
    {
        List<ж<uint>> fields = [];

        for (int i = 0; i < count; i++)
        {
            _ = new byte[200 + i % 7 * 40];
            state value = new() { name = "s" + i, seq = (uint)i, after = 77 };
            ж<state> box = elements ? Ꮡ((slice<state>)new[] { default, value }, 1) : new StandardBox<state>(value);
            fields.Add(box.of(state.Ꮡseq));
        }

        return fields;
    }

    private static void HeldAndUnheld(bool elements)
    {
        List<ж<uint>> fields = Fields(200, elements);
        List<slice<byte>> slices = [];

        // Every second one is sliced: the others are the control, and must move for the test to mean anything.
        for (int i = 0; i < fields.Count; i += 2)
            slices.Add(@unsafe.Slice(fields[i].Reinterpret<uint, byte>(), 4));

        nuint[] before = fields.ConvertAll(AddressOf).ToArray();
        Compact();
        nuint[] after = fields.ConvertAll(AddressOf).ToArray();

        int heldMoved = 0, unheldMoved = 0;

        for (int i = 0; i < before.Length; i++)
        {
            if (before[i] == after[i])
                continue;

            if (i % 2 == 0)
                heldMoved++;
            else
                unheldMoved++;
        }

        Assert.AreEqual(0, heldMoved, "a field a slice holds moved");
        Assert.AreNotEqual(0, unheldMoved, "nothing moved, so the test shows nothing");

        for (int i = 0; i < slices.Count; i++)
        {
            Assert.AreEqual((byte)(2 * i), slices[i][0]);
            slices[i][3] = 1;
            Assert.AreEqual((uint)(2 * i) | 0x01000000u, fields[2 * i].Value, "a write through the slice reaches the field");
        }
    }

    [TestMethod]
    public void AFieldOfAVariableIsHeldStill() => HeldAndUnheld(elements: false);

    [TestMethod]
    public void AFieldOfAnElementIsHeldStill() => HeldAndUnheld(elements: true);

    [TestMethod]
    public void TheHoldEndsWithTheSlice()
    {
        WeakReference dropped = Dropped();
        Compact();
        Compact();
        Assert.IsFalse(dropped.IsAlive, "the pin outlived every slice, and keeps the object");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference Dropped()
    {
        ж<state> box = new StandardBox<state>(new state { name = "dropped", seq = 5 });
        slice<byte> s = @unsafe.Slice(box.of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);
        Assert.AreEqual((byte)5, s[0]);
        return new WeakReference(box);
    }

    [TestMethod]
    public void OneObjectIsPinnedOnce()
    {
        object target = new StandardBox<state>(new state { name = "once" });
        ObjectPin pin = ObjectPin.Of(target);
        Assert.AreSame(pin, ObjectPin.Of(target));
        GC.KeepAlive(pin);
    }

    // The slices of one field share one hold, through whichever box each was made, and another field or type has its own.
    [TestMethod]
    public void TheSlicesOfOneFieldShareOneHold()
    {
        ж<state> box = new StandardBox<state>(new state { name = "one", seq = 1 });
        slice<byte> first = @unsafe.Slice(box.of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);
        slice<byte> second = @unsafe.Slice(box.of(state.Ꮡseq).Reinterpret<uint, byte>(), 2);
        slice<uint> whole = @unsafe.Slice(box.of(state.Ꮡseq), 1);

        object hold = NativeSliceAnchors<byte>.Of(first)!;
        Assert.IsInstanceOfType(hold, typeof(FieldHold));
        Assert.AreSame(hold, NativeSliceAnchors<byte>.Of(second));
        Assert.AreNotSame(hold, NativeSliceAnchors<uint>.Of(whole));
        Assert.IsTrue(Ꮡ(second, 0) == Ꮡ(first, 0));
        GC.KeepAlive(box);
    }

    // `p := uintptr(unsafe.Pointer(&s[0]))` over such a field, and `p + 2` after a collection: the hold is what keeps the
    // element's array where the number says, and it answers for the number (PinnedRuns).
    [TestMethod]
    public void ANumberComputedInTheFieldIsTheField()
    {
        slice<state> all = new[] { default, new state { name = "number", seq = 0x04030201 }, default };
        slice<byte> s = @unsafe.Slice(Ꮡ(all, 1).of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);
        nuint first = NumberOf(s);
        Assert.AreEqual((byte)1, @unsafe.Pointer.To<byte>((uintptr)first).Value);

        Compact();
        ж<byte> third = @unsafe.Pointer.To<byte>((uintptr)(first + 2));
        Assert.AreEqual((byte)3, third.Value);
        Assert.IsTrue(third == Ꮡ(s, 2));
        third.Value = 9;
        Assert.AreEqual(0x04090201u, all[1].seq);
        GC.KeepAlive(s);
    }

    // The address the kernel is handed for such a slice, and one computed from it.
    [TestMethod]
    public void AnAddressComputedInTheFieldIsTheField()
    {
        slice<state> all = new[] { default, new state { name = "address", seq = 0x04030201 }, default };
        ReadAndWriteTheThirdByte(Ꮡ(all, 1));
        Assert.AreEqual(0x04090201u, all[1].seq);

        ж<state> one = new StandardBox<state>(new state { name = "variable", seq = 0x04030201 });
        ReadAndWriteTheThirdByte(one);
        Assert.AreEqual(0x04090201u, one.Value.seq);
    }

    private static void ReadAndWriteTheThirdByte(ж<state> box)
    {
        slice<byte> s = @unsafe.Slice(box.of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);
        nuint first = StableAddressOf(s);
        @unsafe.Slice(Ꮡ((slice<byte>)new byte[8], 0), 8)[0] = 1;

        Compact();
        Assert.AreEqual((byte)3, @unsafe.Pointer.To<byte>((uintptr)(first + 2)).Value);
        @unsafe.Pointer.To<byte>((uintptr)(first + 2)).Value = 9;
        GC.KeepAlive(s);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint StableAddressOf(slice<byte> s) => ((INilPointer)Ꮡ(s, 0)).StableAddress();

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint NumberOf(slice<byte> s) => ((uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0))).Value;

    // The CLR may put another field after this one than Go does, so the bytes end with the fields that lie there as in Go (`after` here),
    // also for what is made from an element of a slice of them.
    [TestMethod]
    public void TheBytesEndWithTheFieldsThatLieAsInGo()
    {
        ж<state> box = new StandardBox<state>(new state { name = "end", seq = 0x04030201, after = 9 });
        ж<byte> bytes = box.of(state.Ꮡseq).Reinterpret<uint, byte>();

        Assert.AreEqual((byte)9, @unsafe.Slice(bytes, 5)[4]);
        @unsafe.Slice(box.of(state.Ꮡseq), 2)[1] = 10;
        Assert.AreEqual(10u, box.Value.after);
        Refused(() => @unsafe.Slice(bytes, 9), "length 9 passes the end of the field ptr points into");
        Refused(() => @unsafe.Slice(box.of(state.Ꮡseq), 3), "length 3 passes the end of the field ptr points into");

        slice<byte> s = @unsafe.Slice(bytes, 4);
        Assert.IsTrue(Ꮡ(s, 0) == bytes, "&s[0] is the pointer it was made from");
        Assert.AreEqual((byte)4, @unsafe.Slice(Ꮡ(s, 2), 2)[1]);
        Assert.AreEqual((byte)10, @unsafe.Slice(Ꮡ(s, 2), 3)[2]);
        Refused(() => @unsafe.Slice(Ꮡ(s, 2), 7), "passes the end");
        Refused(() => @unsafe.Slice(Ꮡ(s, 0), 9), "passes the end");
        Refused(() => @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), 1)), 7), "passes the end");
        Assert.AreEqual((byte)3, @unsafe.Slice(@unsafe.Pointer.To<byte>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 1)), 1)), 2)[0]);
        GC.KeepAlive(box);
    }

    // The same bound for a view over a value GCHandle pins, from an element of the view.
    [TestMethod]
    public void AViewsOwnElementIsBoundedToo()
    {
        ref ulong k = ref heap(0x0807060504030201UL, out ж<ulong> Ꮡk);
        slice<byte> s = @unsafe.Slice(Ꮡk.Reinterpret<ulong, byte>(), 8);

        Assert.AreEqual((byte)8, @unsafe.Slice(Ꮡ(s, 2), 6)[5]);
        Refused(() => @unsafe.Slice(Ꮡ(s, 2), 7), "passes the end");

        // An element of an array pointer over the same bytes, which is another kind of box.
        ж<array<byte>> four = go.array<byte>.AliasPointer(Ꮡ(s, 4), 4);
        Assert.AreEqual((byte)8, @unsafe.Slice(four.at<byte>(1), 3)[2]);
        Refused(() => @unsafe.Slice(four.at<byte>(1), 4), "passes the end");
        Assert.AreEqual(0x0807060504030201UL, k);
    }

    private struct numbers
    {
        internal uint a;
        internal uint b;

        internal static ref uint Ꮡa(ref numbers instance) => ref instance.a;
        internal static ref uint Ꮡb(ref numbers instance) => ref instance.b;
    }

    private struct wrapped
    {
        internal @string name;
        internal numbers @in;

        internal static ref numbers Ꮡin(ref wrapped instance) => ref instance.@in;
    }

    // A struct of numbers inside one that holds references has Go's own layout, so a view may run through it, from any of its
    // fields, and ends with it.
    [TestMethod]
    public void TheBytesOfAPlainStructInsideRunToItsEnd()
    {
        ж<wrapped> box = new StandardBox<wrapped>(new wrapped { name = "w", @in = new numbers { a = 1, b = 2 } });
        ж<uint> a = box.of(wrapped.Ꮡin).of(numbers.Ꮡa), b = box.of(wrapped.Ꮡin).of(numbers.Ꮡb);

        slice<uint> both = @unsafe.Slice(a, 2);
        both[1] = 20;
        Assert.AreEqual(20u, box.Value.@in.b);
        Assert.IsTrue(Ꮡ(both, 0) == a);
        Assert.AreEqual((byte)20, @unsafe.Slice(a.Reinterpret<uint, byte>(), 8)[4]);
        Refused(() => @unsafe.Slice(a, 3), "length 3 passes the end of the field ptr points into");

        Assert.AreEqual(20u, @unsafe.Slice(b, 1)[0]);
        Assert.IsTrue(Ꮡ(@unsafe.Slice(b, 1), 0) == b, "an inner field's slice starts at that field");
        Refused(() => @unsafe.Slice(b, 2), "length 2 passes the end of the field ptr points into");
        GC.KeepAlive(box);
    }

    // The pinned object of an element's field is the whole backing array: a loop over it must not leave a hold for each
    // element, nor look through them.
    [TestMethod]
    public void ALoopOverElementsKeepsAFewHolds()
    {
        state[] backing = new state[50_000];
        slice<state> recs = backing;
        nuint sum = 0;

        for (int i = 0; i < backing.Length; i++)
            sum += @unsafe.Slice(Ꮡ(recs, i).of(state.Ꮡseq).Reinterpret<uint, byte>(), 4)[0];

        ObjectPin pin = ObjectPin.Of(backing);
        slice<byte> last = @unsafe.Slice(Ꮡ(recs, 7).of(state.Ꮡseq).Reinterpret<uint, byte>(), 4);
        Assert.IsTrue(pin.HoldCount is > 0 and <= ObjectPin.KeptHolds, $"{pin.HoldCount} holds are kept");
        Assert.AreEqual((nuint)0, sum + last[0]);
        GC.KeepAlive(pin);
    }

    // What holds a reference is still no memory to view.
    [TestMethod]
    public void AStructThatHoldsReferencesIsNotViewedWhole()
    {
        ж<state> box = new StandardBox<state>(new state { name = "whole" });

        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(box.Reinterpret<state, byte>(), 8));
        Assert.ThrowsException<PanicException>(() => @unsafe.Slice(box, 1));
    }

    private static void Refused(Action view, string text) =>
        StringAssert.Contains(Assert.ThrowsException<PanicException>(view).Message, text);

    // struct{ Kind uint8; Tag [3]uint8; Name string }: golib keeps the array apart, so no memory holds Go's four bytes.
    private struct tagged()
    {
        public byte Kind = 1;
        [GoArrayDims(3)] public array<byte> Tag = new([2, 3, 4]);
        public @string Name = "n";
    }

    private struct twoNumbers
    {
        public uint A;
        public uint B;
        public @string S;
    }

    [TestMethod]
    public void AnArrayViewSeesTheNumbersThatLieAsInGoInPlace()
    {
        ж<twoNumbers> box = Ꮡ(new twoNumbers { A = 1, B = 2, S = "s" });
        slice<byte> view = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(box), 0, 8, 8);

        Compact();
        view[0] = 9;
        view[4] = 7;
        box.Value.A |= 0x100;

        Assert.AreEqual(0x109u, box.Value.A);
        Assert.AreEqual(7u, box.Value.B);
        Assert.AreEqual((byte)1, view[1]);
    }

    [TestMethod]
    public void AnArrayViewPastTheFieldsThatLieAsInGoIsRefused()
    {
        ж<tagged> box = Ꮡ(new tagged());

        Assert.AreEqual((byte)1, @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(box), 0, 1, 4)[0], "the first field alone");

        PanicException panic = Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(box), 0, 4, 4));
        StringAssert.Contains(panic.Message, "passes the end of the field p points to");
        Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.LoadArray<byte>(@unsafe.Pointer.FromPinnedBox(box), 4));

        ж<twoNumbers> two = Ꮡ(new twoNumbers { A = 1, B = 2, S = "s" });
        Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromPinnedBox(two), 0, 12, 12));
    }
}
