// HeldArraysTests.cs - Gbtc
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
/// The numbers of an array field whose elements hold arrays inline, in a struct that holds references, and of its elements:
/// each is the struct's number and the offset in Go (HeldArrays.cs). The elements' storage has an address of its own, and the
/// numbers were counted from there.
/// </summary>
[TestClass]
public class HeldArraysTests
{
    // struct{ A [3]int32; N int32 }: 16 bytes.
    private struct Row
    {
        public array3<int> a;
        public int n;

        internal static ref array3<int> Ꮡa(ref Row r) => ref r.a;
        internal static ref int Ꮡn(ref Row r) => ref r.n;
    }

    // name at 0, rows at 16, tail at 48, num at 80, buf at 88.
    private struct Sheet
    {
        internal @string name;
        [GoArrayDims(2)] internal array<Row> rows;
        [GoArrayDims(2)] internal array<Row> tail;
        internal long num;
        [GoArrayDims(8)] internal array<byte> buf;

        internal static ref array<Row> Ꮡrows(ref Sheet s) => ref s.rows;
        internal static ref array<Row> Ꮡtail(ref Sheet s) => ref s.tail;
        internal static ref long Ꮡnum(ref Sheet s) => ref s.num;
        internal static ref array<byte> Ꮡbuf(ref Sheet s) => ref s.buf;

        internal static Sheet Zero() => new() { name = "s", rows = new array<Row>(2), tail = new array<Row>(2), buf = new array<byte>(8) };
    }

    private static ulong N<T>(ж<T> p) => (ulong)(nuint)((uintptr)p).Value;

    private static ulong N(@unsafe.Pointer p) => (ulong)(nuint)((uintptr)p).Value;

    private static @unsafe.Pointer P<T>(ж<T> p) => @unsafe.Pointer.FromPinnedBox(p);

    private static ж<int> A(ж<Row> row, int i) => row.of((FieldRefFunc<Row, array3<int>>)Row.Ꮡa).ΔInlineArray<int>().at<int>(i);

    private static void EachPlace(ж<Sheet> s, string kind)
    {
        ulong start = N(s);
        ж<array<Row>> rows = s.of(Sheet.Ꮡrows), tail = s.of(Sheet.Ꮡtail);

        void Is(ulong offset, ulong number, string what) => Assert.AreEqual(offset, unchecked(number - start), $"{kind}: {what}");

        Is(16, N(rows), "&s.rows");
        Is(16, N(P(rows)), "unsafe.Pointer(&s.rows)");
        Is(48, N(tail), "&s.tail");
        Is(80, N(s.of(Sheet.Ꮡnum)), "&s.num");

        for (int i = 0; i < 2; i++)
        {
            ulong row = 48 + 16 * (ulong)i;
            Is(row, N(tail.at<Row>(i)), $"&s.tail[{i}]");
            Is(row, N(P(tail.at<Row>(i))), $"unsafe.Pointer(&s.tail[{i}])");
            Is(row + 12, N(tail.at<Row>(i).of(Row.Ꮡn)), $"&s.tail[{i}].n");
            Is(row, N(tail.at<Row>(i).of((FieldRefFunc<Row, array3<int>>)Row.Ꮡa).ΔInlineArray<int>()), $"&s.tail[{i}].a");
            Is(row + 8, N(A(tail.at<Row>(i), 2)), $"&s.tail[{i}].a[2]");
            Is(row, N(Ꮡ(s.Value.tail[..], i)), $"&s.tail[:][{i}]");
        }

        // Moved: inside the array, to its end, and out of it both ways.
        foreach (int by in new[] { 0, 4, 28, 32, 48, 64, -16 })
        {
            Is((ulong)(16 + by), N(@unsafe.Add(P(rows), by)), $"unsafe.Add(&s.rows, {by})");
            Is((ulong)(32 + by), N(@unsafe.Add(P(rows.at<Row>(1)), by)), $"unsafe.Add(&s.rows[1], {by})");
            Is((ulong)(44 + by), N(@unsafe.Add(P(rows.at<Row>(1).of(Row.Ꮡn)), by)), $"unsafe.Add(&s.rows[1].n, {by})");
        }
    }

    [TestMethod]
    public void EachNumberIsTheVariablesAndTheOffset()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        EachPlace(Ꮡx, "variable");
        EachPlace(Ꮡx, "variable, again");
        slice<Sheet> s = new[] { Sheet.Zero(), Sheet.Zero() };
        EachPlace(Ꮡ(s, 1), "element");
        Assert.AreEqual("s", (string)x.name);
    }

    [TestMethod]
    public void TheNumberNamesTheMemory()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        ж<array<Row>> rows = Ꮡx.of(Sheet.Ꮡrows);

        ж<T> At<T>(uintptr number) => @unsafe.Pointer.To<T>((@unsafe.Pointer)number);

        At<int>((uintptr)rows + (uintptr)28).Value = 1; // rows[1].n
        At<int>((uintptr)rows.at<Row>(0) + (uintptr)20).Value = 2; // rows[1].a[1]
        At<int>((uintptr)rows.at<Row>(1) + (uintptr)16).Value = 3; // tail[0].a[0]
        At<Row>((uintptr)Ꮡx + (uintptr)64).Value.n = 4; // tail[1].n
        @unsafe.Pointer.To<int>(@unsafe.Add(P(rows), 44)).Value = 5; // tail[0].n
        @unsafe.Pointer.To<int>(@unsafe.Add(P(rows.at<Row>(1)), 40)).Value = 6; // tail[1].a[2]
        @unsafe.Pointer.To<long>(@unsafe.Add(P(rows), 64)).Value = 7; // num

        Assert.AreEqual(1, x.rows[1].n);
        Assert.AreEqual(2, x.rows[1].a[1]);
        Assert.AreEqual(3, x.tail[0].a[0]);
        Assert.AreEqual(4, x.tail[1].n);
        Assert.AreEqual(5, x.tail[0].n);
        Assert.AreEqual(6, x.tail[1].a[2]);
        Assert.AreEqual(7L, x.num);
    }

    [TestMethod]
    public void OnePointerIsOneNumberAndOneKey()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        ж<array<Row>> tail = Ꮡx.of(Sheet.Ꮡtail);
        @unsafe.Pointer moved = @unsafe.Add(P(Ꮡx.of(Sheet.Ꮡrows)), 48), element = P(tail.at<Row>(1));

        Assert.IsTrue(moved == element);
        Assert.AreEqual(moved.GetHashCode(), element.GetHashCode());
        Assert.AreEqual(N(moved), N(element));
        Assert.AreEqual(N(tail), N(tail.at<Row>(0)));
        Assert.IsTrue((ж<Row>)(uintptr)tail.at<Row>(1) == tail.at<Row>(1));
        Assert.IsTrue((ж<Row>)(uintptr)tail.at<Row>(1) == Ꮡ(x.tail[..], 1));
    }

    // The door to the kernel and to C hands over the elements' own memory, and unsafe.Slice cuts over it.
    [TestMethod]
    public unsafe void TheMemoryIsHandedOver()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        x.tail[1].n = 8;
        ж<array<Row>> tail = Ꮡx.of(Sheet.Ꮡtail);

        foreach (uintptr number in new[] { (uintptr)tail.at<Row>(1).of(Row.Ꮡn), (uintptr)tail + (uintptr)28, (uintptr)tail.at<Row>(0) + (uintptr)28, (uintptr)Ꮡx + (uintptr)76 })
        {
            object? hold = FieldPlaces.HoldAt((nuint)number.Value, out nuint address);
            Assert.IsNotNull(hold);
            Assert.AreEqual(8, *(int*)address);
            System.GC.KeepAlive(hold);
        }

        Assert.AreEqual(8, @unsafe.Slice(@unsafe.Pointer.To<int>(P(tail)), 8)[7]);
        Assert.AreEqual(8, @unsafe.Slice(@unsafe.Pointer.To<int>(P(tail.at<Row>(0))), 8)[7]);
        Assert.AreEqual(8, @unsafe.Slice(tail.at<Row>(0).of(Row.Ꮡn), 5)[4]);
        fixed (Row* rows = &x.tail[0])
            Assert.AreEqual((nuint)rows, (nuint)(void*)tail.at<Row>(0));
    }

    // Where the first number is asked of an element that no field is known for, the elements keep their addresses.
    [TestMethod]
    public void AnElementThatGaveItsAddressKeepsIt()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        slice<Row> s = x.tail[..];
        ulong first = N(Ꮡ(s, 0));
        ж<array<Row>> tail = Ꮡx.of(Sheet.Ꮡtail);

        Assert.AreEqual(first + 16, N(tail.at<Row>(1)));
        Assert.AreEqual(first + 28, N(tail.at<Row>(1).of(Row.Ꮡn)));
        Assert.AreEqual(first, N(Ꮡ(s, 0)));
        Assert.AreEqual(48ul, N(tail) - N(Ꮡx));
    }

    // An array of plain elements keeps its address (issue 72): a program may leave it in memory that the kernel or C reads.
    [TestMethod]
    public unsafe void AnArrayOfPlainElementsKeepsItsAddress()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        ж<array<byte>> buf = Ꮡx.of(Sheet.Ꮡbuf);

        x.buf[1] = 9;
        Assert.AreEqual((byte)9, *(byte*)(N(buf) + 1));
        Assert.AreEqual(N(buf) + 1, N(buf.at<byte>(1)));
    }
}
