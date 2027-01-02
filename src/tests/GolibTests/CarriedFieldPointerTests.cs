// CarriedFieldPointerTests.cs - Gbtc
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
/// <c>(*T)(p)</c> with p an unsafe.Pointer variable that names a number field of a struct with references: the collector moves the struct, and
/// the pointer goes with it. It was the address of the field at the time of the conversion, which nothing held still, so a write after a
/// collection went to other memory. The converted forms are the CarriedPointerToField behavioral row.
/// </summary>
[TestClass]
public class CarriedFieldPointerTests
{
    private struct One
    {
        public int V;
    }

    private struct Two
    {
        public uint A, B;
    }

    private struct Four
    {
        public ulong A, B, C, D;
    }

    // The CLR has the eight-byte field first, so what follows Num in Go, Rate, is not behind it here.
    private struct Record
    {
        public @string Name;
        public int Num;
        public double Rate;
        public uint Lo, Hi;

        internal static ref int ᏑNum(ref Record r) => ref r.Num;
        internal static ref double ᏑRate(ref Record r) => ref r.Rate;
        internal static ref uint ᏑLo(ref Record r) => ref r.Lo;
    }

    private static @unsafe.Pointer P<T>(ж<T> p) => @unsafe.Pointer.FromPinnedBox(p);

    private static void Compact()
    {
        for (int i = 0; i < 4; i++)
        {
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    // Garbage between the structs, so that a compacting collection has somewhere to move them. The third of each is the control, which no
    // pointer is made into: a pointer to more than one field, or to an array, holds its struct where it is.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static List<(ж<Record>, ж<T>, ж<Record>)> Make<T>(Func<ж<Record>, ж<T>> convert)
    {
        List<(ж<Record>, ж<T>, ж<Record>)> made = [];

        for (int i = 0; i < 100; i++)
        {
            _ = new byte[200 + i % 7 * 40];
            Record value = new() { Name = "r" + i };
            ж<Record> record = i % 2 == 0 ? new StandardBox<Record>(value) : Ꮡ((slice<Record>)new[] { default, value }, 1);
            made.Add((record, convert(record), new StandardBox<Record>(value)));
        }

        return made;
    }

    private static unsafe void Follows<T>(Func<ж<Record>, ж<T>> convert, Action<ж<T>, int> store, Func<Record, int> read)
    {
        List<(ж<Record>, ж<T>, ж<Record>)> made = Make(convert);
        nuint[] before = made.ConvertAll(static entry => (nuint)Unsafe.AsPointer(ref entry.Item3.Value)).ToArray();
        Compact();

        int moved = 0, lost = 0;

        for (int i = 0; i < made.Count; i++)
        {
            (ж<Record> record, ж<T> pointer, ж<Record> control) = made[i];
            moved += (nuint)Unsafe.AsPointer(ref control.Value) == before[i] ? 0 : 1;
            store(pointer, i + 1);
            lost += read(record.Value) == i + 1 ? 0 : 1;
        }

        Assert.AreNotEqual(0, moved, "nothing moved, so the test shows nothing");
        Assert.AreEqual(0, lost, $"stores lost, of {made.Count}");
    }

    [TestMethod]
    public void ANumberReadAsAnother() =>
        Follows(static r => @unsafe.Pointer.To<uint>(P(r.of(Record.ᏑNum))), static (p, n) => p.Value = (uint)n, static r => r.Num);

    [TestMethod]
    public void TheBytesOfANumber() =>
        Follows(static r => @unsafe.Pointer.To<byte>(P(r.of(Record.ᏑNum))), static (p, n) => p.Value = (byte)n, static r => r.Num);

    [TestMethod]
    public void AStructOfAsManyBytes() =>
        Follows(static r => @unsafe.Pointer.To<One>(P(r.of(Record.ᏑNum))), static (p, n) => p.Value = new One { V = n }, static r => r.Num);

    [TestMethod]
    public void AStructFromAPointerMovedByNothing() =>
        Follows(static r => @unsafe.Pointer.To<One>(@unsafe.Add(P(r.of(Record.ᏑNum)), 0)), static (p, n) => p.Value = new One { V = n }, static r => r.Num);

    [TestMethod]
    public void AnArrayOfItsBytes() =>
        Follows(static r => @unsafe.Pointer.ToArray<byte>(P(r.of(Record.ᏑNum)), 4), static (p, n) => p.Value[0] = (byte)n, static r => r.Num);

    // The field and the one behind it, which lies there as in Go.
    [TestMethod]
    public void TwoFieldsReadAsOneNumber() =>
        Follows(static r => @unsafe.Pointer.To<ulong>(P(r.of(Record.ᏑLo))), static (p, n) => p.Value = (ulong)n << 32, static r => (int)r.Hi);

    [TestMethod]
    public void TwoFieldsReadAsOneStruct() =>
        Follows(static r => @unsafe.Pointer.To<Two>(P(r.of(Record.ᏑLo))), static (p, n) => p.Value = new Two { B = (uint)n }, static r => (int)r.Hi);

    // The pointer is the field's own.
    [TestMethod]
    public void TheConvertedPointerIsTheFields()
    {
        ж<Record> record = new StandardBox<Record>(new Record { Name = "r" });
        ж<int> field = record.of(Record.ᏑNum);

        Assert.AreEqual(P(field), P(@unsafe.Pointer.To<One>(P(field))));
        Assert.AreEqual(P(field), P(@unsafe.Pointer.To<uint>(P(field))));
        Assert.AreSame(field, @unsafe.Pointer.To<int>(P(@unsafe.Pointer.To<byte>(P(field)))));
    }

    // Two more bytes than the field: in Go they are the next field's, and here they are others. It read and wrote those, without a word.
    [TestMethod]
    public void PastTheFieldIsRefusedWhereTheNextOneIsElsewhere()
    {
        ж<Record> record = new StandardBox<Record>(new Record { Name = "r", Num = 1, Rate = 2, Lo = 3, Hi = 4 });
        @unsafe.Pointer hi = @unsafe.Add(P(record.of(Record.ᏑLo)), 4);

        foreach (Action use in (Action[])[() => @unsafe.Pointer.To<ulong>(hi).Value = 0, () => _ = @unsafe.Pointer.To<ulong>(hi).Value])
        {
            PanicException panic = Assert.ThrowsException<PanicException>(use);
            StringAssert.Contains(panic.Message, "outside the field");
        }

        Assert.AreEqual(1, record.Value.Num);
        Assert.AreEqual(4u, record.Value.Hi);
    }

    // What the program uses of it may be its first fields only, a header before data.
    [TestMethod]
    public void TheFirstFieldsOfALongerStructAreRight() =>
        Follows(static r => @unsafe.Pointer.To<Four>(P(r.of(Record.ᏑLo))), static (p, n) => p.Value.A = (ulong)n << 32, static r => (int)r.Hi);
}
