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

    private struct Mid
    {
        public int n;
        public array3<int> a;

        internal static ref int Ꮡn(ref Mid r) => ref r.n;
        internal static ref array3<int> Ꮡa(ref Mid r) => ref r.a;
    }

    // Its arrays are kept outside it: one beside the other in Go, two objects here.
    private struct Hull
    {
        [GoArrayDims(2)] public array<Row> rows;
        [GoArrayDims(2)] public array<Mid> tail;
        public int x;

        internal static ref array<Row> Ꮡrows(ref Hull s) => ref s.rows;
        internal static ref array<Mid> Ꮡtail(ref Hull s) => ref s.tail;
        internal static ref int Ꮡx(ref Hull s) => ref s.x;
    }

    private static @unsafe.Pointer Moved<T>(ж<T> p, nint by) => @unsafe.Add(@unsafe.Pointer.FromPinnedBox(p), by);

    private static void Same<T>(ж<T> moved, ж<T> named, string what)
    {
        Assert.IsTrue(moved == named, what);
        Assert.IsTrue(named == moved, what + ", the other way");
        Assert.AreEqual(moved.GetHashCode(), named.GetHashCode(), what + ": one hash");
    }

    [TestMethod]
    public void AnArrayFieldMovedPastItsEndIsTheNextFields()
    {
        slice<Hull> hulls = new(new Hull[2]);

        foreach (ж<Hull> hull in new[] { new StandardBox<Hull>(new Hull()), Ꮡ(hulls, 1) })
        {
            hull.Value = new Hull { rows = new array<Row>(2), tail = new array<Mid>(2) };
            ж<array<Row>> rows = hull.of(Hull.Ꮡrows);
            ж<array<Mid>> tail = hull.of(Hull.Ꮡtail);

            ж<Mid> moved = @unsafe.Pointer.To<Mid>(Moved(rows, 48));
            Same(moved, tail.at<Mid>(1), "(*mid)(unsafe.Add(&o.rows, 48)) == &o.tail[1]");
            moved.Value.n = 7;
            Assert.AreEqual(7, hull.Value.tail[1].n, "a store arrives");
            hull.Value.tail[1].n = 8;
            Assert.AreEqual(8, moved.Value.n, "a load arrives");

            Same(@unsafe.Pointer.To<int>(Moved(rows, 64)), hull.of(Hull.Ꮡx), "&o.x from &o.rows");
            Same(@unsafe.Pointer.To<Row>(Moved(tail, -16)), rows.at<Row>(1), "&o.rows[1] from &o.tail");
            Same(@unsafe.Pointer.ToArrayOf<Mid>(Moved(rows, 32), 2), tail, "&o.tail from &o.rows");
            Assert.IsTrue(Moved(hull.of(Hull.Ꮡx), -16) == @unsafe.Pointer.FromPinnedBox(tail.at<Mid>(1)), "&o.tail[1] from &o.x, as unsafe.Pointer");
        }
    }

    [TestMethod]
    public void AnArrayHeldInlineIsFoundInAnElement()
    {
        ж<Hull> hull = new StandardBox<Hull>(new Hull { rows = new array<Row>(2), tail = new array<Mid>(2) });
        ж<array<int>> inner = hull.of(Hull.Ꮡtail).at<Mid>(1).of((FieldRefFunc<Mid, array3<int>>)Mid.Ꮡa).ΔInlineArray<int>();
        ж<array<int>> moved = @unsafe.Pointer.ToArray<int>(Moved(hull, 52), 3);

        Same(moved, inner, "(*[3]int32)(unsafe.Add(&o, 52)) == &o.tail[1].a");
        moved.at<int>(1).Value = 5;
        Assert.AreEqual(5, inner.at<int>(1).Value);
    }

    [TestMethod]
    public void TheArrayOfStructsHeldInlineIsTheField()
    {
        ж<Sheet> sheet = new StandardBox<Sheet>(new Sheet());
        ж<array<Row>> rows = sheet.of((FieldRefFunc<Sheet, array2<Row>>)Sheet.Ꮡrows).ΔInlineArray<Row>();

        Same(@unsafe.Pointer.ToArrayOf<Row>(Moved(sheet, 0), 2), rows, "(*[2]row)(&o) == &o.rows");
        Same(@unsafe.Pointer.ToArrayOf<Row>(Moved(sheet.of(Sheet.Ꮡx), -32), 2), rows, "(*[2]row)(unsafe.Add(&o.x, -32)) == &o.rows");
    }
}
