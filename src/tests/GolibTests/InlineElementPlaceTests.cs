// InlineElementPlaceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go;
using go.arrays;
using go.golib;
using static go.builtin;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The place of a field of an element of an array held inline, <c>&amp;o.rows[1].a</c>, for unsafe.Pointer's identity
/// (GoReflect.OrderPlace): the one of the element, and of the variable moved by the distance. The element is an address
/// there, and the field's order token counted from the address, so each of these was unequal and missed in a map.
/// </summary>
[TestClass]
public class InlineElementPlaceTests
{
    private struct Row
    {
        public array3<int> a;
        public int n;

        internal static ref array3<int> Ꮡa(ref Row r) => ref r.a;
        internal static ref int Ꮡn(ref Row r) => ref r.n;
    }

    private struct Sheet
    {
        public array2<Row> rows;
        public int x;

        internal static ref array2<Row> Ꮡrows(ref Sheet s) => ref s.rows;
        internal static ref int Ꮡx(ref Sheet s) => ref s.x;
    }

    private static ж<Row> RowOf(ж<Sheet> sheet, int index) =>
        sheet.of((FieldRefFunc<Sheet, array2<Row>>)Sheet.Ꮡrows).ΔInlineArray<Row>().at<Row>(index);

    private static ж<array3<int>> ArrayOf(ж<Row> row) => row.of((FieldRefFunc<Row, array3<int>>)Row.Ꮡa);

    private static void AreOne(@unsafe.Pointer left, @unsafe.Pointer right, string what)
    {
        Assert.IsTrue(left == right, what);
        Assert.IsTrue(right == left, what + ", the other way");
        Assert.AreEqual(left.GetHashCode(), right.GetHashCode(), what + ": one hash");
    }

    [TestMethod]
    public void TheArrayAnElementBeginsWithIsAtTheElement()
    {
        ж<Sheet> sheet = new StandardBox<Sheet>(new Sheet());
        ж<Row> first = RowOf(sheet, 0), second = RowOf(sheet, 1);

        AreOne(@unsafe.Pointer.FromPinnedBox(sheet), @unsafe.Pointer.FromPinnedBox(ArrayOf(first)), "&o == &o.rows[0].a");
        AreOne(@unsafe.Pointer.FromPinnedBox(second), @unsafe.Pointer.FromPinnedBox(ArrayOf(second)), "&o.rows[1] == &o.rows[1].a");

        AreOne(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(sheet), 16), @unsafe.Pointer.FromPinnedBox(ArrayOf(second).ΔInlineArray<int>().at<int>(0)),
            "unsafe.Add(&o, 16) == &o.rows[1].a[0]");

        AreOne(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(second), 12), @unsafe.Pointer.FromPinnedBox(second.of((FieldRefFunc<Row, int>)Row.Ꮡn)),
            "unsafe.Add(&o.rows[1], 12) == &o.rows[1].n");

        Assert.IsFalse(@unsafe.Pointer.FromPinnedBox(first) == @unsafe.Pointer.FromPinnedBox(ArrayOf(second)), "&o.rows[0] != &o.rows[1].a");
        Assert.IsFalse(@unsafe.Pointer.FromPinnedBox(second) == @unsafe.Pointer.FromPinnedBox(second.of((FieldRefFunc<Row, int>)Row.Ꮡn)), "&o.rows[1] != &o.rows[1].n");
    }

    [TestMethod]
    public void AnElementReadAsItsStructIsTheStruct()
    {
        ж<Sheet> sheet = new StandardBox<Sheet>(new Sheet());
        ж<Row> second = RowOf(sheet, 1);
        ж<Row> cast = ArrayOf(second).ΔInlineArray<int>().at<int>(0).Reinterpret<int, Row>();

        Assert.IsTrue(cast == second);
        AreOne(@unsafe.Pointer.FromPinnedBox(cast), @unsafe.Pointer.FromPinnedBox(second), "(*row)(&o.rows[1].a[0]) == &o.rows[1]");

        slice<Row> rows = new(new Row[2]);
        cast = ArrayOf(Ꮡ(rows, 1)).ΔInlineArray<int>().at<int>(0).Reinterpret<int, Row>();

        Assert.IsTrue(cast == Ꮡ(rows, 1), "in a slice");
        Assert.AreEqual(cast.GetHashCode(), Ꮡ(rows, 1).GetHashCode(), "in a slice: one hash");
    }

    [TestMethod]
    public void AFieldReadAsAnotherTypeHashesAsAMovedPointerDoes()
    {
        ж<Sheet> sheet = new StandardBox<Sheet>(new Sheet());
        ж<Row> second = RowOf(sheet, 1);
        ж<uint> read = ArrayOf(second).ΔInlineArray<int>().at<int>(2).Reinterpret<int, uint>();
        ж<uint> moved = @unsafe.Pointer.To<uint>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(second), 8));

        Assert.IsTrue(read == moved);
        Assert.AreEqual(read.GetHashCode(), moved.GetHashCode());
    }
}
