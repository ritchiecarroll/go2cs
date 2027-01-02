// HeldArraysTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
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

    // Where the first number is asked of an element that no field is known for, the array and its elements keep their addresses.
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
        Assert.AreEqual(first, N(tail));
    }

    // struct{ Rows [2]Row; Tail [2][2]Row }: no field of it is a reference in Go. Tail at 32, 96 bytes in all.
    private struct Nested
    {
        [GoArrayDims(2)] internal array<Row> rows;
        [GoArrayDims(2, 2)] internal array<array<Row>> tail;

        internal static ref array<Row> Ꮡrows(ref Nested s) => ref s.rows;
        internal static ref array<array<Row>> Ꮡtail(ref Nested s) => ref s.tail;

        internal static Nested Zero() => new() { rows = new array<Row>(2), tail = new array<array<Row>>([new array<Row>(2), new array<Row>(2)]) };
    }

    // Every place of a variable by Go's offset, by every way to it: moved there from every other place, there and back, and as a
    // number, whichever is asked first.
    [TestMethod]
    public void EveryPlaceIsTheVariablesAndTheOffsetWhicheverIsAskedFirst()
    {
        (string, long, Func<ж<Nested>, @unsafe.Pointer>)[] places =
        [
            ("&o", 0, static o => P(o)),
            ("&o.rows", 0, static o => P(o.of(Nested.Ꮡrows))),
            ("&o.rows[1]", 16, static o => P(o.of(Nested.Ꮡrows).at<Row>(1))),
            ("&o.rows[1].a[2]", 24, static o => P(A(o.of(Nested.Ꮡrows).at<Row>(1), 2))),
            ("&o.tail", 32, static o => P(o.of(Nested.Ꮡtail))),
            ("&o.tail[1]", 64, static o => P(o.of(Nested.Ꮡtail).at<array<Row>>(1))),
            ("&o.tail[0][1]", 48, static o => P(o.of(Nested.Ꮡtail).at<array<Row>>(0).at<Row>(1))),
            ("&o.tail[1][1].n", 92, static o => P(o.of(Nested.Ꮡtail).at<array<Row>>(1).at<Row>(1).of(Row.Ꮡn))),
        ];

        Random random = new(1);

        for (int round = 0; round < 300; round++)
        {
            (string from, long a, Func<ж<Nested>, @unsafe.Pointer> p) = places[random.Next(places.Length)];
            (string to, long b, Func<ж<Nested>, @unsafe.Pointer> q) = places[random.Next(places.Length)];
            string what = $"round {round}: {from} to {to}";
            ж<Nested> o = Ꮡ(new Nested[] { Nested.Zero(), Nested.Zero() }.slice(), round % 2);

            Action[] asks =
            [
                () => Assert.IsTrue(@unsafe.Add(p(o), (nint)(b - a)) == q(o), what),
                () => Assert.IsTrue(@unsafe.Add(@unsafe.Add(p(o), (nint)(b - a)), (nint)(a - b)) == p(o), what + " and back"),
                () => Assert.AreEqual(b - a, unchecked((long)(N(q(o)) - N(p(o)))), what + " by number"),
                () => Assert.AreEqual(@unsafe.Add(p(o), (nint)(b - a)).GetHashCode(), q(o).GetHashCode(), what + ", the hash"),
                () => Assert.IsFalse(a != b && p(o) == q(o) && (a, b) is not (0, 0), what + ", unequal")
            ];

            random.Shuffle(asks);

            foreach (Action ask in asks)
                ask();
        }
    }

    // An element of a slice does not know the variable. Moved out of its array it is the place there all the same.
    [TestMethod]
    public void AnElementOfASliceIsMovedOutOfItsArray()
    {
        ref Sheet x = ref heap(Sheet.Zero(), out ж<Sheet> Ꮡx);
        slice<Row> s = x.tail[..];
        @unsafe.Pointer moved = @unsafe.Add(P(Ꮡ(s, 1)), -48);

        Assert.IsTrue(moved == P(Ꮡx.of(Sheet.Ꮡrows)));
        Assert.IsTrue(P(Ꮡx.of(Sheet.Ꮡrows)) == moved);
        Assert.IsTrue(@unsafe.Add(moved, 48) == P(Ꮡ(s, 1)));
        Assert.IsFalse(moved == P(Ꮡx.of(Sheet.Ꮡrows).at<Row>(1)));
        Assert.IsTrue(@unsafe.Add(P(Ꮡ(s, 1)), 16) == P(Ꮡx.of(Sheet.Ꮡnum)));
    }

    // struct{ Nums [3]int64; Name string }
    private struct Titled
    {
        [GoArrayDims(3)] internal array<long> nums;
        internal @string name;

        internal static ref array<long> Ꮡnums(ref Titled t) => ref t.nums;

        internal static Titled Zero() => new() { nums = new array<long>(3) };
    }

    // `(*T)(unsafe.Pointer(&t.nums[0]))` is &t, and so is a pointer moved to element 0 or made from its number. It was a pointer to
    // the element's memory, where no string is, and another key in a map.
    [TestMethod]
    public void TheFirstElementReadAsTheStructAroundItIsTheVariable()
    {
        foreach (ж<Titled> t in new[] { Ꮡ(Titled.Zero()), Ꮡ(new Titled[] { Titled.Zero(), Titled.Zero() }.slice(), 1) })
        {
            ж<array<long>> nums = t.of((FieldRefFunc<Titled, array<long>>)Titled.Ꮡnums);

            ж<Titled>[] made =
            [
                nums.at<long>(0).Reinterpret<long, Titled>(),
                @unsafe.Pointer.To<Titled>(P(nums.at<long>(0))),
                @unsafe.Pointer.To<Titled>(@unsafe.Add(P(nums.at<long>(2)), -16)),
                @unsafe.Pointer.To<Titled>((uintptr)nums.at<long>(0))
            ];

            for (int i = 0; i < made.Length; i++)
            {
                Assert.IsTrue(made[i] == t, $"{i}");
                Assert.AreEqual(t.GetHashCode(), made[i].GetHashCode(), $"{i}");
                made[i].Value.name = $"{i}";
                Assert.AreEqual((@string)$"{i}", t.Value.name);
            }

            Assert.IsFalse(nums.at<long>(1).Reinterpret<long, Titled>() == t);
        }
    }

    // struct{ F int16; G [3]int16 }, struct{ Grid [2][3]Leaf } and struct{ Name string; Cells [2]Cell }
    private struct Leaf
    {
        public short f;
        public array3<short> g;
    }

    private struct Cell
    {
        public array2<array3<Leaf>> grid;

        internal static ref array2<array3<Leaf>> Ꮡgrid(ref Cell c) => ref c.grid;
    }

    private struct Board
    {
        internal @string name;
        [GoArrayDims(2)] internal array<Cell> cells;

        internal static ref array<Cell> Ꮡcells(ref Board b) => ref b.cells;
    }

    // `(*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(b)) + n))`: the way from the number goes through an inline array of arrays,
    // which reflection has no pointer for. It panicked with reflection's words, or with an exception of .NET.
    [TestMethod]
    public void ANumberLeadsThroughAnInlineArrayOfArrays()
    {
        ж<Board> board = Ꮡ(new Board { name = "b", cells = new array<Cell>(2) });
        ж<Cell> cell = board.of((FieldRefFunc<Board, array<Cell>>)Board.Ꮡcells).at<Cell>(1);
        ж<Leaf> leaf = cell.of((FieldRefFunc<Cell, array2<array3<Leaf>>>)Cell.Ꮡgrid).ΔInlineArray<array3<Leaf>>().at<array3<Leaf>>(1).ΔInlineArray<Leaf>().at<Leaf>(2);
        leaf.Value.f = 5;
        leaf.Value.g[1] = 7;

        const int at = 16 + 48 + 24 + 16; // name, cells[0], grid[0] and two leaves
        nuint number = ((uintptr)board).Value;

        Assert.AreEqual((short)5, @unsafe.Pointer.To<short>((uintptr)(number + at)).Value);
        Assert.AreEqual((short)7, @unsafe.Pointer.To<short>((uintptr)(number + at + 4)).Value);
        Assert.IsTrue(@unsafe.Pointer.To<Leaf>((uintptr)(number + at)) == leaf);
        Assert.IsTrue(@unsafe.Pointer.To<Leaf>(@unsafe.Add(P(cell), 40)) == leaf);

        @unsafe.Pointer.To<short>((uintptr)(number + at + 4)).Value = 9;
        Assert.AreEqual((short)9, leaf.Value.g[1]);
    }

    // `*(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), 40))` with `var m [3][4]int`, and the same out of an element of a slice. Nothing
    // asked for a place before, so no table knows the rows: the way is from the element that the pointer was made from.
    [TestMethod]
    public void ARowIsLeftForTheOneBesideIt()
    {
        ж<array<array<nint>>> m = Ꮡ(new array<array<nint>>(3, () => new array<nint>(4)));

        for (int i = 0; i < 12; i++)
            m.at<array<nint>>(i / 4).at<nint>(i % 4).Value = i;

        Assert.AreEqual((nint)5, @unsafe.Pointer.To<nint>(@unsafe.Add(P(m.at<array<nint>>(0).at<nint>(0)), 40)).Value);
        Assert.AreEqual((nint)3, @unsafe.Pointer.To<nint>(@unsafe.Add(P(m.at<array<nint>>(2).at<nint>(1)), -48)).Value);
        Assert.IsTrue(@unsafe.Pointer.To<nint>(@unsafe.Add(P(m.at<array<nint>>(1).at<nint>(3)), 8)) == m.at<array<nint>>(2).at<nint>(0));
        Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.To<nint>(@unsafe.Add(P(m.at<array<nint>>(0).at<nint>(0)), 96)).Value);

        slice<Sheet> sheets = new([Sheet.Zero(), Sheet.Zero()]);
        sheets[1].buf[2] = 7;
        ж<byte> last = Ꮡ(sheets, 0).of((FieldRefFunc<Sheet, array<byte>>)Sheet.Ꮡbuf).at<byte>(7);

        Assert.AreEqual((byte)7, @unsafe.Pointer.To<byte>(@unsafe.Add(P(last), 1 + 88 + 2)).Value);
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

    // The record of where a storage's elements are has a pointer to the array, and one whose address is taken holds the storage still.
    [TestMethod]
    public void AnArrayWhosePlaceWasAskedIsCollected()
    {
        WeakReference storage = placedAndPinned();

        for (int i = 0; i < 10 && storage.IsAlive; i++)
        {
            GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true);
            GC.WaitForPendingFinalizers();
        }

        Assert.IsFalse(storage.IsAlive);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static WeakReference placedAndPinned()
    {
        ж<Sheet> s = Ꮡ(Sheet.Zero());
        ж<array<byte>> buf = s.of((FieldRefFunc<Sheet, array<byte>>)Sheet.Ꮡbuf);
        ж<byte> second = buf.at<byte>(1);

        Assert.IsTrue(@unsafe.Add(P(second), -1) == P(buf));
        Assert.AreNotEqual(0UL, N(buf));
        Assert.AreNotEqual(0UL, N(second));
        Assert.AreEqual(second, (ж<byte>)KeptPointers.Restore(KeptPointers.Keep(second)));

        return new WeakReference(buf.Value.Source);
    }
}
