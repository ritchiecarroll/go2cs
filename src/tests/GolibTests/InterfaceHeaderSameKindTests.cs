// InterfaceHeaderSameKindTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;

namespace GolibTests;

/// <summary>
/// An interface header's Data word that points at a value of the Type's own KIND is that value under the Type, as in Go,
/// which reads the memory there: gopher-lua keeps the numbers a Lua program computes in a <c>[]float64</c> and stores the
/// address of one beside the Type word of <c>type LNumber float64</c>.
/// </summary>
/// <remarks>
/// Before, a store of the Data word ALONE was held, since a float64 is no LNumber, and the interface kept its old value
/// without a message: every such number read 0. A store of the whole header was refused by name.
/// </remarks>
[TestClass]
public class InterfaceHeaderSameKindTests
{
    [GoType("num:float64")]
    private readonly struct Number(double value)
    {
        private readonly double m_value = value;
        internal double Raw => m_value;
    }

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    // `(*eface)(unsafe.Pointer(&v)).data = data`, as the converter emits it.
    private static object? WithData(object? v, @unsafe.Pointer data)
    {
        heap(v, out ж<object?> box);
        ж<Eface> header = box.Reinterpret<object?, Eface>();
        header.Value.data = data;
        HeaderStore.Commit(header);
        return box.ValueSlot;
    }

    [TestMethod]
    public void ADataWordStoredAloneIsReadUnderTheDefinedType()
    {
        slice<double> page = new([144D, 2584D]);

        Assert.AreEqual(144D, ((Number)WithData(new Number(0D), @unsafe.Pointer.FromPinnedBox(Ꮡ(page, 0)))!).Raw);
        Assert.AreEqual(2584D, ((Number)WithData(new Number(0D), @unsafe.Pointer.FromPinnedBox(Ꮡ(page, 1)))!).Raw);
    }

    [TestMethod]
    public void AndUnderThePlainType()
    {
        heap(new Number(1.5D), out ж<Number> n);
        Assert.AreEqual(1.5D, WithData(0D, @unsafe.Pointer.FromPinnedBox(n)));
    }

    [TestMethod]
    public void AWholeHeaderIsReadTheSame()
    {
        heap(7.25D, out ж<double> d);
        Assert.AreEqual(7.25D, ((Number)Whole(new Number(0D), @unsafe.Pointer.FromPinnedBox(d))!).Raw);
    }

    [TestMethod]
    public void ANumberOfAnotherKindAndTheSameSizeGivesItsBits()
    {
        heap(BitConverter.DoubleToInt64Bits(2.5D), out ж<long> n);
        heap(2.5F, out ж<float> f);

        Assert.AreEqual(2.5D, ((Number)WithData(new Number(0D), @unsafe.Pointer.FromPinnedBox(n))!).Raw, "int64 under number");
        Assert.AreEqual(2.5D, WithData(0D, @unsafe.Pointer.FromPinnedBox(n)), "int64 under float64");
        Assert.AreEqual(BitConverter.SingleToUInt32Bits(2.5F), WithData(0U, @unsafe.Pointer.FromPinnedBox(f)), "float32 under uint32");
        Assert.AreEqual(2.5D, ((Number)Whole(new Number(0D), @unsafe.Pointer.FromPinnedBox(n))!).Raw, "the header written whole");
    }

    [TestMethod]
    public void AnElementReachedByAStepIsThatElement()
    {
        slice<double> page = new([1D, 2D, 3D]);
        @unsafe.Pointer second = (@unsafe.Pointer)@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(page, 0)), 8);

        Assert.AreEqual(2D, ((Number)WithData(new Number(0D), second)!).Raw);
    }

    private struct Pair
    {
        public double A;
        public double B;
    }

    [TestMethod]
    public void AValueThatDoesNotFitIsRefusedByName()
    {
        heap(3, out ж<int> small);
        heap(new Pair { A = 1D, B = 2D }, out ж<Pair> pair);
        heap((@string)"text", out ж<@string> text);

        foreach (@unsafe.Pointer data in new[] { @unsafe.Pointer.FromPinnedBox(small), @unsafe.Pointer.FromPinnedBox(pair), @unsafe.Pointer.FromPinnedBox(text) })
        {
            PanicException panic = Assert.ThrowsException<PanicException>(() => Whole(new Number(0D), data));
            StringAssert.Contains(panic.Message, "interface header not committed");
        }
    }

    [TestMethod]
    public void ASecondStoreOfAWordThatDoesNotFitIsRefusedByName()
    {
        // The first is held for the Type word that may follow. A program that keeps the header's pointer and stores the Data
        // word alone for each value stops at its second value, and does not go on with the old one.
        heap(3, out ж<int> first);
        heap(4, out ж<int> second);
        heap((object?)new Number(7D), out ж<object?> box);
        ж<Eface> header = box.Reinterpret<object?, Eface>();

        header.Value.data = @unsafe.Pointer.FromPinnedBox(first);
        HeaderStore.Commit(header);
        header.Value.data = @unsafe.Pointer.FromPinnedBox(second);

        PanicException panic = Assert.ThrowsException<PanicException>(() => HeaderStore.Commit(header));
        StringAssert.Contains(panic.Message, "its Data word holds a Int32 where the Type names Number");
    }

    [TestMethod]
    public void ADataStoredTwiceBesideANilTypeIsHeld()
    {
        // `var i any; e.data = d1; e.data = d2; e.rtype = t`: the interface is nil until the Type arrives, as in Go.
        heap(3, out ж<int> first);
        heap(4, out ж<int> second);
        heap((object?)null, out ж<object?> box);
        ж<Eface> header = box.Reinterpret<object?, Eface>();

        header.Value.data = @unsafe.Pointer.FromPinnedBox(first);
        HeaderStore.Commit(header);
        header.Value.data = @unsafe.Pointer.FromPinnedBox(second);
        HeaderStore.Commit(header);
        Assert.IsNull(box.ValueSlot);

        header.Value.rtype = Header(0).rtype;
        HeaderStore.Commit(header);
        Assert.AreEqual(4, box.ValueSlot);
    }

    [TestMethod]
    public void ATypeStoredAfterADataThatDoesNotFitStillCompletesIt()
    {
        heap(3, out ж<int> n);
        heap((object?)new Number(7D), out ж<object?> box);
        ж<Eface> header = box.Reinterpret<object?, Eface>();

        header.Value.data = @unsafe.Pointer.FromPinnedBox(n);
        HeaderStore.Commit(header);
        header.Value.rtype = Header(0).rtype;
        HeaderStore.Commit(header);

        Assert.AreEqual(3, box.ValueSlot);
    }

    // `*(*eface)(unsafe.Pointer(&i)) = eface{typeOf(like), data}`.
    private static object? Whole(object like, @unsafe.Pointer data)
    {
        heap((object?)null, out ж<object?> box);
        HeaderStore.Store(box.Reinterpret<object?, Eface>(), new Eface { rtype = Header(like).rtype, data = data });
        return box.ValueSlot;
    }
}
