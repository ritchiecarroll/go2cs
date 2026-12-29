// InlineArrayReflectionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.arrays;
using go.golib;
using fmt = go.fmt_package;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An array held inline in its struct (a <c>go.arrays</c> member) is a Go array value everywhere else: reflection reads it
/// as golib's array of its elements, copied, and addresses it as a <c>*[N]T</c> over the struct's own bytes; a whole array
/// is stored into it; and <c>unsafe.Slice</c> of one of its elements reaches the same bytes.
/// </summary>
[TestClass]
public class InlineArrayReflectionTests
{
    public struct Packet : IGoManagedLayout
    {
        public ushort Kind;
        public array6<byte> Mac;
        public array2<uint> Seq;

        internal static ref array6<byte> ᏑMac(ref Packet p) => ref p.Mac;
        internal static ref array2<uint> ᏑSeq(ref Packet p) => ref p.Seq;

        GoManagedLayout IGoManagedLayout.ManagedLayout
        {
            get
            {
                Packet probe = default;
                return new(["Kind", "Mac", "Seq"],
                    [GoManagedLayout.OffsetOf(in probe, in probe.Kind), GoManagedLayout.OffsetOf(in probe, in probe.Mac), GoManagedLayout.OffsetOf(in probe, in probe.Seq)],
                    Unsafe.SizeOf<Packet>(), GoManagedLayout.AlignmentOf<Packet>());
            }
        }
    }

    // The string makes the whole struct one that cannot be held still.
    public struct Capture
    {
        public @string Name;
        public Packet Pkt;

        internal static ref Packet ᏑPkt(ref Capture c) => ref c.Pkt;
    }

    public struct Grid
    {
        public array2<array3<int>> M;

        internal static ref array2<array3<int>> ᏑM(ref Grid g) => ref g.M;
    }

    // Go's offsets: the string to 16, then the grid.
    public struct Report
    {
        public @string Name;
        public Grid G;

        internal static ref Grid ᏑG(ref Report r) => ref r.G;
    }

    public struct Cell
    {
        public array2<long> V;

        internal static ref array2<long> ᏑV(ref Cell c) => ref c.V;
    }

    public struct Shelf
    {
        public long N;
        public array3<Cell> Cells;

        internal static ref array3<Cell> ᏑCells(ref Shelf s) => ref s.Cells;
    }

    private static Packet packet() => new() { Kind = 7, Mac = new array6<byte>(1, 2, 3, 4, 5, 6), Seq = new array2<uint>(8, 9) };

    private static T valueOf<T>(reflect.Value v) => (T)v.Interface();

    [TestMethod]
    public void AFieldReadsAsGolibsArrayCopied()
    {
        Packet value = packet();
        reflect.Value v = reflect.ValueOf(value);
        reflect.Value mac = v.Field(1);

        Assert.AreEqual("[6]uint8", (string)mac.Type().String());
        Assert.IsTrue(mac.Type() == reflect.TypeOf(new array<byte>(6)), "the type every [6]byte has");
        Assert.AreEqual((nint)6, mac.Len());
        Assert.AreEqual(3UL, (ulong)mac.Index(2).Uint());
        Assert.IsFalse(mac.CanAddr());

        array<byte> copy = valueOf<array<byte>>(mac);
        copy[0] = 100;
        Assert.AreEqual((byte)1, value.Mac[0], "the array a Value holds is a copy");
        Assert.AreEqual("{7 [1 2 3 4 5 6] [8 9]}", (string)go.fmt_package.Sprintf("%v", value));
    }

    [TestMethod]
    public void AnAddressableFieldIsTheStructsOwnBytes()
    {
        var box = new StandardBox<Packet>(packet());
        reflect.Value e = reflect.ValueOf(box).Elem();

        e.Field(1).Index(0).SetUint(100);
        Assert.AreEqual((byte)100, box.Value.Mac[0], "an element set");

        e.Field(2).Set(reflect.ValueOf(new array<uint>([10, 11])));
        Assert.AreEqual(11u, box.Value.Seq[1], "a whole array set");

        slice<byte> bytes = e.Field(1).Bytes();
        bytes[5] = 66;
        Assert.AreEqual((byte)66, box.Value.Mac[5], "Bytes shares the array");

        e.Field(2).Slice(1, 2).Index(0).SetUint(12);
        Assert.AreEqual(12u, box.Value.Seq[1], "Slice shares the array");

        // Go's `v.Addr().Interface().(*[6]byte)`.
        var pointer = e.Field(1).Addr().Interface()._<ж<array<byte>>>([6]);
        builtin.copy(pointer.slice(), new slice<byte>([21, 22]));
        Assert.AreEqual((byte)22, box.Value.Mac[1], "the pointer shares the array");
        Assert.IsTrue(e.Field(1).Index(1).Addr().Interface()._<ж<byte>>() == pointer.at<byte>(1), "one element, one address");
    }

    // A string beside the array: the object is held still as unsafe.Slice holds one (FieldHold.cs).
    [TestMethod]
    public void AFieldBesideAReferenceIsTheStructsOwnBytesToo()
    {
        var box = new StandardBox<Capture>(new Capture { Name = "c", Pkt = packet() });
        reflect.Value pkt = reflect.ValueOf(box).Elem().Field(1);

        pkt.Field(1).Index(1).SetUint(33);
        Assert.AreEqual((byte)33, box.Value.Pkt.Mac[1]);

        pkt.Field(2).Set(reflect.Zero(pkt.Field(2).Type()));
        Assert.AreEqual(0u, box.Value.Pkt.Seq[0]);

        var seq = pkt.Field(2).Index(1).Addr().Interface()._<ж<uint>>();
        slice<byte> bytes = pkt.Field(1).Bytes();
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
        seq.Value = 6;
        bytes[2] = 44;
        Assert.AreEqual(6u, box.Value.Pkt.Seq[1], "an element's address is held");
        Assert.AreEqual((byte)44, box.Value.Pkt.Mac[2], "and a slice of the array");
        Assert.IsTrue(seq == pkt.Field(2).Index(1).Addr().Interface()._<ж<uint>>(), "two addresses of one element are one pointer");
        Assert.IsFalse(seq == pkt.Field(2).Index(0).Addr().Interface()._<ж<uint>>());
        Assert.AreEqual("&{c {7 [1 33 44 4 5 6] [0 6]}}", (string)go.fmt_package.Sprintf("%v", box));
    }

    [TestMethod]
    public void AnArrayOfArraysIsReadWholeAndWrittenInPlace()
    {
        Grid value = default;
        value.M[1] = new array3<int>(3, 4, 5);

        reflect.Value m = reflect.ValueOf(value).Field(0);
        Assert.AreEqual("[2][3]int32", (string)m.Type().String());
        Assert.AreEqual("[[0 0 0] [3 4 5]]", (string)go.fmt_package.Sprintf("%v", m.Interface()));
        Assert.AreEqual(4L, (long)m.Index(1).Index(1).Int());

        // Through a pointer to the struct: each row is a window on its place there.
        StandardBox<Grid> box = new(value);
        m = reflect.ValueOf(box).Elem().Field(0);

        m.Index(1).Index(2).SetInt(60);
        Assert.AreEqual(60, box.Value.M[1][2]);

        box.Value.M[0][0] = 70;
        Compact();
        Assert.AreEqual(70L, m.Index(0).Index(0).Int());

        // A whole row, and the whole array, go into the struct; what was taken from it before sees them.
        reflect.Value row = m.Index(0);
        m.Index(0).Set(m.Index(1));
        Assert.AreEqual(60, box.Value.M[0][2]);
        Assert.AreEqual(60L, row.Index(2).Int());

        m.SetZero();
        Assert.AreEqual(0, box.Value.M[1][2]);
        Assert.AreEqual(0L, row.Index(2).Int());

        static void Compact()
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    // `*(*int32)(unsafe.Add(unsafe.Pointer(&r), 32)) = 9` with r a struct that holds a reference too: the element is found by its offset.
    [TestMethod]
    public void AnElementOfAnArrayOfArraysIsFoundByItsOffsetInTheStructAroundIt()
    {
        var box = new StandardBox<Report>(new Report { Name = "r" });

        @unsafe.Pointer.To<int>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(box), 16 + 12 + 4)).Value = 9;
        Assert.AreEqual(9, box.Value.G.M[1][1]);

        ж<array<int>> row = @unsafe.Pointer.ToArray<int>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(box), 16 + 12), 3);
        row.Value[2] = 7;
        Assert.AreEqual(7, box.Value.G.M[1][2]);
        Assert.AreEqual(9, row.Value[1]);
    }

    // `(*[2]int64)(unsafe.Add(unsafe.Pointer(&s), 24))` after fmt went over s: the pointer that fmt made to the element there holds no memory.
    [TestMethod]
    public void APointerToAnArrayInAnElementReadsAfterAPrint()
    {
        var box = new StandardBox<Shelf>(new Shelf { N = 1 });

        Assert.AreEqual("&{N:1 Cells:[{V:[0 0]} {V:[0 0]} {V:[0 0]}]}", fmt.Sprintf("%+v"u8, box).ToString());

        ж<array<long>> v = @unsafe.Pointer.ToArray<long>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(box), 24), 2);
        v.at<long>(1).Value = 8;
        Assert.AreEqual(8, box.Value.Cells[1].V[1]);

        // More elements than the struct has from there on: no window, as before.
        Assert.ThrowsException<PanicException>(() => _ = @unsafe.Pointer.ToArray<long>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(box), 24), 5).at<long>(4).Value);
        GC.KeepAlive(box);
    }

    // `p := (*[4]byte)(unsafe.Pointer(v.UnsafeAddr()))`, v reflect's value of a [6]byte in the struct.
    [TestMethod]
    public void AReflectedArraysPointerTakesTheLengthItIsConvertedTo()
    {
        var box = new StandardBox<Packet>(packet());
        reflect.Value mac = reflect.ValueOf(box).Elem().Field(1);

        ж<array<byte>> p = @unsafe.Pointer.ToArray<byte>(mac.UnsafeAddrPointer(), 4);
        Assert.AreEqual((nint)4, builtin.len(p.Value));
        Assert.AreEqual((nint)4, builtin.cap(p.slice()));
        Assert.IsTrue(p.Value.Clone() == @unsafe.Pointer.LoadArray<byte>(mac.UnsafeAddrPointer(), 4));

        @unsafe.Pointer.StoreArray(mac.UnsafeAddrPointer(), 2, new array<byte>([70, 71]));
        Assert.AreEqual(70, box.Value.Mac[0]);
        Assert.AreEqual(71, p.Value[1]);

        // Mac starts at 2 of 16 bytes: a longer array ends where the struct does.
        Assert.AreEqual((nint)10, builtin.len(@unsafe.Pointer.ToArray<byte>(mac.UnsafeAddrPointer(), 10).Value));
        Assert.AreEqual((nint)14, builtin.len(@unsafe.Pointer.ToArray<byte>(mac.UnsafeAddrPointer(), 1000).Value));
        GC.KeepAlive(box);
    }

    [TestMethod]
    public void AWholeArrayStoredIntoTheFieldIsCopiedIn()
    {
        var array = new array<uint>([4, 5]);
        Packet value = default;
        value.Seq = array;
        array[0] = 9;

        Assert.AreEqual(4u, value.Seq[0]);
        Assert.AreEqual(5u, value.Seq[1]);
        Assert.IsTrue(value.Seq.ΔCopy() == new array<uint>([4, 5]));
    }

    // Go's `&x.f` and `&x.f[i]`.
    [TestMethod]
    public void AFieldsAddressIsAPointerToItsElements()
    {
        var box = new StandardBox<Packet>(packet());
        ж<array<uint>> seq = box.of((FieldRefFunc<Packet, array2<uint>>)Packet.ᏑSeq).ΔInlineArray<uint>();

        seq.at<uint>(1).Value = 90;
        Assert.AreEqual(90u, box.Value.Seq[1]);
        Assert.AreEqual((nint)2, builtin.len(seq.slice()));
        Assert.IsTrue(seq == box.of((FieldRefFunc<Packet, array2<uint>>)Packet.ᏑSeq).ΔInlineArray<uint>(), "&x.f == &x.f");
    }

    // golang.org/x/sys/unix: string(unsafe.Slice((*byte)(unsafe.Pointer(&pp.Path[0])), n)), with Path a [108]int8.
    [TestMethod]
    public void UnsafeSliceOfAnElementReadAsAnotherTypeStartsAtTheElement()
    {
        var box = new StandardBox<Packet>(packet());
        ж<array<byte>> mac = box.of((FieldRefFunc<Packet, array6<byte>>)Packet.ᏑMac).ΔInlineArray<byte>();

        slice<sbyte> window = @unsafe.Slice(mac.at<byte>(2).Reinterpret<byte, sbyte>(), 3);
        Assert.AreEqual((sbyte)3, window[0]);
        window[2] = -1;
        Assert.AreEqual((byte)255, box.Value.Mac[4], "the slice shares the array");
    }

    // golang.org/x/sys/unix: `copy(sa.raw.Service_name[:], sa.ServiceName)`, raw beside the string. The slice is held while the
    // objects around it move, and an element of a slice of such structs is held too.
    [TestMethod]
    public void AnArrayBesideAReferenceStaysUnderItsSlice()
    {
        List<(ж<Capture>, slice<byte>)> all = [];

        for (int i = 0; i < 200; i++)
        {
            _ = new byte[200 + i % 7 * 40];
            var value = new Capture { Name = "name" };
            ж<Capture> box = i % 2 == 0 ? new StandardBox<Capture>(value) : builtin.Ꮡ((slice<Capture>)new[] { default, value }, 1);
            slice<byte> mac = box.of((FieldRefFunc<Capture, Packet>)Capture.ᏑPkt).of((FieldRefFunc<Packet, array6<byte>>)Packet.ᏑMac).ΔInlineSlice<byte>();
            Assert.AreEqual((nint)4, builtin.copy(mac, value.Name));
            all.Add((box, mac));
        }

        for (int i = 0; i < 3; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }

        foreach ((ж<Capture> box, slice<byte> mac) in all)
        {
            mac[5] = 9;
            CollectionAssert.AreEqual(new byte[] { (byte)'n', (byte)'a', (byte)'m', (byte)'e', 0, 9 }, box.Value.Pkt.Mac.ΔCopy().ToSpan().ToArray());
            Assert.AreEqual("name", (string)box.Value.Name);
        }
    }
}
