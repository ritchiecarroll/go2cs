// NamedInlineArrayTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.arrays;
using go.golib;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// A field of a defined array type held inline, <c>Mac hw</c> with <c>type hw [6]byte</c>, is a go.arrays member that knows no
/// name (J525). [GoInlineArrayNamed] gives reflection the name back, at every level of an array of arrays, and the pointer
/// to the defined type over the struct's bytes has an element door.
/// </summary>
[TestClass]
public class NamedInlineArrayTests
{
    // The go2cs-gen shape of `type hw [6]byte`.
    public struct hw(array<byte> value) : IArray<byte>, IGoArrayStorage<hw, byte>
    {
        private StrongBox<array<byte>>? m_value = new(value);

        private array<byte> Value => m_value is { } held ? held.Value : (Interlocked.CompareExchange(ref m_value, new(new array<byte>(6)), null) ?? m_value).Value;

        public byte[] Source => Value.Source;
        Array? IArray.Source => Value.Source;
        public nint Length => Value.Length;
        public ref byte this[nint index] => ref Value[index];
        object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (byte)value!; }
        public Span<byte> ꓸꓸꓸ => Value.ꓸꓸꓸ;
        public Span<byte> ToSpan() => Value.ToSpan();
        public object Clone() => new hw(Value.Clone());
        IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
        IEnumerator<byte> IEnumerable<byte>.GetEnumerator() => ((IEnumerable<byte>)Value).GetEnumerator();

        static array<byte> IGoArrayStorage<hw, byte>.ElementsOf(ref hw self) => self.Value;
        static hw IGoArrayStorage<hw, byte>.FromElements(array<byte> elements) => new(elements);
    }

    public struct Packet : IGoManagedLayout
    {
        public ushort Kind;
        [GoInlineArrayNamed<hw>] public array6<byte> Mac;
        [GoInlineArrayNamed<array<hw>>] public array2<array6<byte>> Tab;

        internal static ref array6<byte> ᏑMac(ref Packet p) => ref p.Mac;

        GoManagedLayout IGoManagedLayout.ManagedLayout
        {
            get
            {
                Packet probe = default;
                return new(["Kind", "Mac", "Tab"],
                    [GoManagedLayout.OffsetOf(in probe, in probe.Kind), GoManagedLayout.OffsetOf(in probe, in probe.Mac), GoManagedLayout.OffsetOf(in probe, in probe.Tab)],
                    Unsafe.SizeOf<Packet>(), GoManagedLayout.AlignmentOf<Packet>());
            }
        }
    }

    private static Packet packet() => new() { Kind = 7, Mac = new array6<byte>(1, 2, 3, 4, 5, 6), Tab = new array2<array6<byte>>(default, new array6<byte>(9, 8)) };

    [TestMethod]
    public void AFieldReadsAsItsDefinedType()
    {
        Packet value = packet();
        reflect.Value mac = reflect.ValueOf(value).Field(1);

        Assert.IsInstanceOfType(mac.Interface(), typeof(hw));
        Assert.AreEqual((byte)6, ((hw)mac.Interface())[5]);
        StringAssert.EndsWith((string)mac.Type().String(), "hw");

        hw copy = (hw)mac.Interface();
        copy[0] = 100;
        Assert.AreEqual((byte)1, value.Mac[0], "the read is a copy");
    }

    [TestMethod]
    public void AnArrayOfDefinedArraysHasThemAsElements()
    {
        reflect.Value tab = reflect.ValueOf(packet()).Field(2);
        var whole = (array<hw>)tab.Interface();

        Assert.AreEqual(2, (int)whole.Length);
        Assert.AreEqual((byte)8, whole[1][1]);
        Assert.IsInstanceOfType(tab.Index(1).Interface(), typeof(hw));
    }

    [TestMethod]
    public void AnAddressableFieldIsAPointerToItsDefinedTypeOverTheStruct()
    {
        var box = new StandardBox<Packet>(packet());
        var pointer = box.of(Packet.ᏑMac).ΔInlineArray<byte>().Reinterpret<array<byte>, hw>();

        pointer.at<byte>(2).Value = 33;
        Assert.AreEqual((byte)33, box.Value.Mac[2], "an element's pointer");

        pointer.Value[3] = 44;
        Assert.AreEqual((byte)44, box.Value.Mac[3], "an element of the pointee");

        PanicException outside = Assert.ThrowsException<PanicException>(() => pointer.at<byte>(6));
        StringAssert.Contains(outside.Message, "index out of range [6] with length 6");
    }

    public struct Frame : IGoManagedLayout
    {
        [GoInlineArrayNamed<hw>] public array6<byte> Mac;
        public ushort Kind;

        internal static ref array6<byte> ᏑMac(ref Frame f) => ref f.Mac;

        GoManagedLayout IGoManagedLayout.ManagedLayout
        {
            get
            {
                Frame probe = default;
                return new(["Mac", "Kind"],
                    [GoManagedLayout.OffsetOf(in probe, in probe.Mac), GoManagedLayout.OffsetOf(in probe, in probe.Kind)],
                    Unsafe.SizeOf<Frame>(), GoManagedLayout.AlignmentOf<Frame>());
            }
        }
    }

    // The walk for a pointer that begins at the same byte meets the field itself, whose pointer is what is being made here.
    [TestMethod]
    public void TheFirstFieldIsAPointerToItsDefinedType()
    {
        var box = new StandardBox<Frame>(new Frame { Mac = new array6<byte>(1, 2, 3, 4, 5, 6), Kind = 7 });
        ж<array<byte>> plain = box.of(Frame.ᏑMac).ΔInlineArray<byte>();
        ж<hw> pointer = plain.Reinterpret<array<byte>, hw>();

        pointer.at<byte>(2).Value = 33;
        Assert.AreEqual((byte)33, box.Value.Mac[2]);
        Assert.IsTrue(pointer == box.of(Frame.ᏑMac).ΔInlineArray<byte>().Reinterpret<array<byte>, hw>());
        Assert.IsTrue(plain.Reinterpret<array<byte>, Frame>() == box, "the struct that begins with the field");
    }

    [TestMethod]
    public void AnElementOfADefinedArrayOverBytesHasAnAddress()
    {
        slice<byte> bytes = new slice<byte>([0, 1, 2, 3, 4, 5, 6, 7]);
        var pointer = builtin.Ꮡ(bytes, 1).Reinterpret<byte, hw>();

        Assert.AreEqual((byte)3, pointer.at<byte>(2).Value);
        pointer.at<byte>(2).Value = 77;
        Assert.AreEqual((byte)77, bytes[3]);
    }

    // A struct that keeps golib's arrays, read whole out of bytes: `v := *h` with `T tab`, `type tab [2]hw`.
    public struct Kept
    {
        public uint Id;
        public array<hw> Tab = new(2, () => new hw(new array<byte>(6)));

        public Kept() {}
    }

    [TestMethod]
    public void ACopyOfAKeptStructReadsItsDefinedArrays()
    {
        slice<byte> bytes = new slice<byte>(16);

        for (int i = 0; i < bytes.Length; i++)
            bytes[i] = (byte)(i + 1);

        Kept value = builtin.Ꮡ(bytes, 0).Reinterpret<byte, Kept>().GoValue();

        Assert.AreEqual(0x04030201u, value.Id);
        Assert.AreEqual((byte)5, value.Tab[0][0]);
        Assert.AreEqual((byte)16, value.Tab[1][5], "an element of a defined array type");
    }

    [TestMethod]
    public void AnArrayOfArraysGoesInByElement()
    {
        array<array<int>> rows = new array<array<int>>([new array<int>([1, 2, 3]), new array<int>([4, 5, 6])]);
        array2<array3<int>> member = rows.ΔSelect(static e => (array3<int>)e);

        Assert.AreEqual(6, member[1][2]);
        member[1][2] = 60;
        Assert.AreEqual(6, rows[1][2], "a copy");
    }
}
