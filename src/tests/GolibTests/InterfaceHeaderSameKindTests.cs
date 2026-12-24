// InterfaceHeaderSameKindTests.cs - Gbtc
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
        heap((object?)null, out ж<object?> box);
        HeaderStore.Store(box.Reinterpret<object?, Eface>(), new Eface { rtype = Header(new Number(0D)).rtype, data = @unsafe.Pointer.FromPinnedBox(d) });
        Assert.AreEqual(7.25D, ((Number)box.ValueSlot!).Raw);
    }

    [TestMethod]
    public void AValueOfAnotherKindIsStillRefusedByName()
    {
        heap((nint)3, out ж<nint> n);
        heap((object?)null, out ж<object?> box);

        PanicException panic = Assert.ThrowsException<PanicException>(() => HeaderStore.Store(box.Reinterpret<object?, Eface>(),
            new Eface { rtype = Header(new Number(0D)).rtype, data = @unsafe.Pointer.FromPinnedBox(n) }));

        StringAssert.Contains(panic.Message, "interface header not committed");
    }
}
