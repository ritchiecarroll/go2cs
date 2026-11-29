// CgoStructWindowTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Door B's reference elements (docs/phase4/DESIGN-array-pointer-doors.md 23.4 and 23.8): a slice of C memory of a C
/// struct the converter marked (<see cref="GoCgoStructAttribute"/>: cmd/cgo's struct for a C struct with a pointer
/// field). The window is cut by the view doors (<c>(*[N]E)(p)[lo:hi]</c>, <c>&amp;(*[N]E)(p)[i]</c>,
/// <c>*(*[N]E)(p)</c>) at E's Go stride; its elements are read by value and reached through their pointers.
/// </summary>
/// <remarks>
/// Before the seat every view of such an E is refused at the door ("an element that holds references cannot be viewed
/// at an address"), which is p3's slicecolsc refusal. The shapes Go accepts and the window lets through are the first
/// group; the second is every storage site of the window that has no answer in C memory, each refused by name.
/// </remarks>
[TestClass]
public unsafe class CgoStructWindowTests
{
    // Go layout of struct go2cs_probe_col { int typ; long long i64; double f64; const void *ptr; int n; }: typ at 0,
    // i64 at 8, f64 at 16, ptr at 24, n at 32; size 40.
    [GoCgoStruct]
    public struct Col
    {
        public int Typ;
        public long I64;
        public double F64;
        public @unsafe.Pointer Ptr;
        public int N;

        public static ref int ᏑTyp(ref Col s) => ref s.Typ;
        public static ref long ᏑI64(ref Col s) => ref s.I64;
        public static ref double ᏑF64(ref Col s) => ref s.F64;
        public static ref @unsafe.Pointer ᏑPtr(ref Col s) => ref s.Ptr;
        public static ref int ᏑN(ref Col s) => ref s.N;
    }

    // Go layout of struct node { int val; struct node *next; }: val at 0, next at 8; size 16.
    [GoCgoStruct]
    public struct Node
    {
        public int Val;
        public ж<Node> Next;

        public static ref int ᏑVal(ref Node s) => ref s.Val;
        public static ref ж<Node> ᏑNext(ref Node s) => ref s.Next;
    }

    // The same shape, unmarked: no converter said it is a C struct.
    public struct Plain
    {
        public int Val;
        public ж<Plain> Next;

        public static ref int ᏑVal(ref Plain s) => ref s.Val;
        public static ref ж<Plain> ᏑNext(ref Plain s) => ref s.Next;
    }

    // Marked, holding an unmarked struct whose pointer field has no image under the word rule.
    [GoCgoStruct]
    public struct Outer
    {
        public Plain Inner;
        public @unsafe.Pointer P;

        public static ref Plain ᏑInner(ref Outer s) => ref s.Inner;
        public static ref @unsafe.Pointer ᏑP(ref Outer s) => ref s.P;
    }

    private const int ColSize = 40;

    private const int NodeSize = 16;

    private static nint Zeroed(int bytes) => (nint)NativeMemory.AllocZeroed((nuint)bytes);

    // `unsafe.Pointer(n)` for a number, as the converter emits it.
    private static @unsafe.Pointer Pointer(nint address) => (@unsafe.Pointer)(uintptr)(nuint)address;

    private static void AssertRefused(Action action, string text)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(action);
        StringAssert.Contains(panic.Message, text);
    }

    // Three records as go2cs_probe_col_fill writes them: typ i, i64 100*i, f64 i + 0.5, ptr at name, n = len(name).
    private static nint FilledCols(nint name, int nameLength)
    {
        nint cols = Zeroed(3 * ColSize);

        for (int i = 0; i < 3; i++)
        {
            byte* at = (byte*)cols + i * ColSize;
            *(int*)at = i + 1;
            *(long*)(at + 8) = 100L * (i + 1);
            *(double*)(at + 16) = i + 1.5;
            *(nint*)(at + 24) = name;
            *(int*)(at + 32) = nameLength;
        }

        return cols;
    }

    private static nint CName(string text)
    {
        nint name = Zeroed(text.Length + 1);

        for (int i = 0; i < text.Length; i++)
            ((byte*)name)[i] = (byte)text[i];

        return name;
    }

    // ---- let through: what Go accepts ----

    [TestMethod]
    public void AViewOverCMemoryReadsEachFieldThroughTheElementAtGosStride()
    {
        nint name = CName("col");
        nint cols = FilledCols(name, 3);

        try
        {
            slice<Col> w = @unsafe.Pointer.View<Col>(Pointer(cols), 0, 3, 3);

            Assert.AreEqual(3, (int)len(w));

            for (int i = 0; i < 3; i++)
            {
                ж<Col> e = Ꮡ(w, i);

                Assert.AreEqual(i + 1, e.field(Col.ᏑTyp), "typ, through &cols[i]");
                Assert.AreEqual(100L * (i + 1), e.field(Col.ᏑI64));
                Assert.AreEqual(i + 1.5, e.field(Col.ᏑF64));
                Assert.AreEqual((nuint)name, (nuint)(uintptr)@unsafe.Pointer.LoadWord(e.cgoWordField(Col.ᏑPtr)), "ptr, by the word rule");
                Assert.AreEqual(3, e.field(Col.ᏑN));
            }
        }
        finally
        {
            NativeMemory.Free((void*)cols);
            NativeMemory.Free((void*)name);
        }
    }

    // unsafe.Slice((*E)(p), n), as go-sqlite3 and the converter's own unsafe.Slice spell the view: the same window.
    [TestMethod]
    public void UnsafeSliceOverCMemoryIsTheSameWindow()
    {
        nint name = CName("col");
        nint cols = FilledCols(name, 3);

        try
        {
            slice<Col> w = @unsafe.Slice(@unsafe.Pointer.To<Col>(Pointer(cols)), 3);

            Assert.AreEqual(3, (int)len(w));
            Assert.AreEqual((nuint)cols + 2 * ColSize, ((NativeBox<Col>)Ꮡ(w, 2)).NativeAddress, "&s[2] at Go's stride");
            Assert.AreEqual(3, Ꮡ(w, 2).field(Col.ᏑTyp));
            Assert.AreEqual(3, Ꮡ(w, 1).GoValue().N, "s[1] by value");
            Assert.AreEqual((nuint)name, (nuint)(uintptr)Ꮡ(w, 1).GoValue().Ptr, "its pointer word, decoded");
            AssertRefused(() => _ = w[0], "s[i] over a slice of C memory");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
            NativeMemory.Free((void*)name);
        }
    }

    [TestMethod]
    public void TheElementDoorAndTheViewNameTheSameAddress()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            ж<Col> e = @unsafe.Pointer.Element<Col>(Pointer(cols), 2, 3);

            Assert.AreEqual(3, e.field(Col.ᏑTyp), "&(*[3]col)(p)[2]");
            Assert.AreEqual((nuint)cols + 2 * ColSize, ((NativeBox<Col>)e).NativeAddress);
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }

    [TestMethod]
    public void AScalarStoreAndAPointerWordStoreReachCMemoryAndAReadAfterAWriteSeesThem()
    {
        nint cols = FilledCols(0, 0);
        nint other = CName("xy");

        try
        {
            slice<Col> w = @unsafe.Pointer.View<Col>(Pointer(cols), 0, 3, 3);

            Ꮡ(w, 1).field(Col.ᏑI64) = 77;
            @unsafe.Pointer.StoreWord(Ꮡ(w, 1).cgoWordField(Col.ᏑPtr), Pointer(other));

            Assert.AreEqual(77L, *(long*)((byte*)cols + ColSize + 8), "the scalar store is in C memory");
            Assert.AreEqual(other, *(nint*)((byte*)cols + ColSize + 24), "the word store is in C memory");

            Col value = w.Source[1];

            Assert.AreEqual(77L, value.I64, "a read by value after the write sees it");
            Assert.AreEqual((nuint)other, (nuint)(uintptr)value.Ptr);
        }
        finally
        {
            NativeMemory.Free((void*)cols);
            NativeMemory.Free((void*)other);
        }
    }

    [TestMethod]
    public void AReadByValueDecodesAtGosOffsetsAndAPointerWordAsCMemory()
    {
        nint second = Zeroed(NodeSize);
        nint nodes = Zeroed(2 * NodeSize);

        try
        {
            *(int*)second = 9;
            *(int*)nodes = 1;
            *(nint*)((byte*)nodes + 8) = second;

            slice<Node> w = @unsafe.Pointer.View<Node>(Pointer(nodes), 0, 2, 2);
            Node first = Ꮡ(w, 0).GoValue();

            Assert.AreEqual(1, first.Val, "*(&nodes[0]) by value");
            Assert.IsInstanceOfType(first.Next, typeof(NativeBox<Node>), "a C-memory word decodes as a native box over it");
            Assert.AreEqual(9, first.Next.field(Node.ᏑVal));
            Assert.IsNull(Ꮡ(w, 1).GoValue().Next, "a zero word decodes as nil");
        }
        finally
        {
            NativeMemory.Free((void*)nodes);
            NativeMemory.Free((void*)second);
        }
    }

    [TestMethod]
    public void RangeByValueCopyOutAndAnAppendThatGrowsReadTheElements()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            slice<Col> w = @unsafe.Pointer.View<Col>(Pointer(cols), 0, 3, 3);
            int sum = 0;

            foreach (Col c in w)
                sum += c.Typ;

            Assert.AreEqual(6, sum, "for _, c := range w");

            slice<Col> dst = new(3);
            Assert.AreEqual(3, (int)copy(dst, w), "copy(dst, w)");
            Assert.AreEqual(300L, dst[2].I64);

            slice<Col> grown = append(w, new Col { Typ = 4 });
            Assert.AreEqual(4, (int)len(grown), "append beyond capacity moves the elements to Go memory");
            Assert.AreEqual(2, grown[1].Typ);
            Assert.AreEqual(4, grown[3].Typ);

            Col[] loaded = @unsafe.Pointer.LoadArray<Col>(Pointer(cols), 3).Source;
            Assert.AreEqual(3, loaded[2].Typ, "*(*[3]col)(p) is a copy");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }

    // ---- refused by name: what has no answer in C memory ----

    [TestMethod]
    public void TheIndexerIsRefusedByName()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            slice<Col> w = @unsafe.Pointer.View<Col>(Pointer(cols), 0, 3, 3);

            AssertRefused(() => _ = w[0], "s[i] over a slice of C memory");
            AssertRefused(() => @unsafe.Pointer.ElementRef<Col>(Pointer(cols), 0, 3).Typ = 1, "a managed reference");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }

    [TestMethod]
    public void CopyIntoClearAndAppendWithinCapacityAreRefusedByName()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            slice<Col> w = @unsafe.Pointer.View<Col>(Pointer(cols), 0, 2, 3);
            slice<Col> src = new(2);

            AssertRefused(() => copy(w, src), "copy into over a slice of C memory");
            AssertRefused(() => clear(w), "clear over a slice of C memory");
            AssertRefused(() => append(w, new Col()), "append within capacity over a slice of C memory");
            AssertRefused(() => @unsafe.Pointer.StoreArray<Col>(Pointer(cols), 3, new array<Col>(3)), "copy into over a slice of C memory");
            Assert.AreEqual(1, *(int*)cols, "nothing was written");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }

    [TestMethod]
    public void AWholeElementStoreIsRefusedByName()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            ж<Col> e = @unsafe.Pointer.Element<Col>(Pointer(cols), 0, 3);

            AssertRefused(() => e.Value = new Col(), "a managed reference");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }

    [TestMethod]
    public void AGoPointerStoredOrReadInAPointerWordIsRefusedThroughTheBoxAndByValueAlike()
    {
        nint nodes = Zeroed(NodeSize);
        slice<byte> buffer = new(16);

        try
        {
            slice<Node> w = @unsafe.Pointer.View<Node>(Pointer(nodes), 0, 1, 1);
            ж<Node> goNode = new StandardBox<Node>(new Node());

            Assert.ThrowsException<PanicException>(() => Ꮡ(w, 0).cgoPointerField(Node.ᏑNext, goNode), "a Go pointer stored in C memory");

            *(nuint*)((byte*)nodes + 8) = (nuint)(uintptr)@unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 0));

            AssertRefused(() => Ꮡ(w, 0).cgoPointerField(Node.ᏑNext), "a Go pointer read out of C memory is refused");
            AssertRefused(() => Ꮡ(w, 0).GoValue(), "a Go pointer read out of C memory is refused");
            AssertRefused(() => _ = w.Source, "a Go pointer read out of C memory is refused");
        }
        finally
        {
            NativeMemory.Free((void*)nodes);
            GC.KeepAlive(buffer);
        }
    }

    [TestMethod]
    public void AnUnmarkedStructAndAMarkedStructHoldingAnUnmarkedShapeAreRefusedAtTheDoor()
    {
        nint memory = Zeroed(64);

        try
        {
            AssertRefused(() => @unsafe.Pointer.View<Plain>(Pointer(memory), 0, 1, 1), "an element that holds references cannot be viewed at an address");
            AssertRefused(() => @unsafe.Pointer.View<Outer>(Pointer(memory), 0, 1, 1), "cannot be viewed in C memory");
        }
        finally
        {
            NativeMemory.Free((void*)memory);
        }
    }

    [TestMethod]
    public void AViewOverGoMemoryIsRefusedByName()
    {
        slice<byte> buffer = new(64);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 0));

        AssertRefused(() => @unsafe.Pointer.View<Node>(p, 0, 1, 1), "p does not point to C memory");
        GC.KeepAlive(buffer);
    }

    // ---- door C: `cols := (*[3]col)(p)`, kept, then indexed (p3's slicecolsc) ----

    [TestMethod]
    public void AKeptArrayPointerOverCMemoryReachesItsElementsThroughTheirBoxes()
    {
        nint name = CName("col");
        nint cols = FilledCols(name, 3);

        try
        {
            ж<array<Col>> kept = @unsafe.Pointer.ToArray<Col>(Pointer(cols), 3);

            for (int i = 0; i < 3; i++)
            {
                ж<Col> e = kept.at<Col>(i);

                Assert.AreEqual(i + 1, e.field(Col.ᏑTyp), "cols[i].typ, through the element's box");
                Assert.AreEqual((nuint)cols + (nuint)(i * ColSize), ((NativeBox<Col>)e).NativeAddress, "at Go's stride");
                Assert.AreEqual(i + 1.5, e.GoValue().F64, "cols[i] by value");
            }

            kept.at<Col>(2).field(Col.ᏑN) = 9;
            Assert.AreEqual(9, *(int*)((byte*)cols + 2 * ColSize + 32), "a scalar store through the box is in C memory");
            Assert.AreEqual(3, (int)len(kept.slice()), "cols[:] is the window");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
            NativeMemory.Free((void*)name);
        }
    }

    [TestMethod]
    public void AKeptArrayPointerOverCMemoryRefusesARefAndAWholeStoreByName()
    {
        nint cols = FilledCols(0, 0);

        try
        {
            ж<array<Col>> kept = @unsafe.Pointer.ToArray<Col>(Pointer(cols), 3);

            AssertRefused(() => kept.ElementRef(0).Typ = 1, "p[i] over a slice of C memory");
            AssertRefused(() => kept.at<Col>(0).Value = new Col(), "a managed reference");
            Assert.AreEqual(1, *(int*)cols, "nothing was written");
        }
        finally
        {
            NativeMemory.Free((void*)cols);
        }
    }
}
