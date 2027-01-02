// ArrayPlaceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An array, its first element and a struct that begins with it are one <c>unsafe.Pointer</c> (GoReflect.ArrayPlaces.cs):
/// equal, and one key of a map. The converted forms are the ArrayPlaceIdentity behavioral row.
/// </summary>
[TestClass]
public class ArrayPlaceTests
{
    private struct first
    {
        [GoArrayDims(4)] internal array<nint> arr;
        internal nint n;

        // Named as the generated accessors are: a field's Go offset is resolved from its name.
        internal static ref array<nint> Ꮡarr(ref first v) => ref v.arr;
        internal static ref nint Ꮡn(ref first v) => ref v.n;

        internal static first Zero() => new() { arr = new array<nint>(4) };
    }

    private struct outer
    {
        internal @string s;
        internal first f;
        [GoArrayDims(2, 3)] internal array<array<int>> m;

        internal static ref first Ꮡf(ref outer v) => ref v.f;
        internal static ref array<array<int>> Ꮡm(ref outer v) => ref v.m;

        internal static outer Zero() => new() { f = first.Zero(), m = new[] { new array<int>(3), new array<int>(3) }.array() };
    }

    private static @unsafe.Pointer P<T>(ж<T> box) => @unsafe.Pointer.FromPinnedBox(box);

    private static void OnePlace(@unsafe.Pointer p, @unsafe.Pointer q, string what)
    {
        Assert.IsTrue(p == q, what);
        Assert.IsTrue(q == p, what);
        Assert.AreEqual(p.GetHashCode(), q.GetHashCode(), $"{what}: one key");
        Assert.AreEqual(1, new HashSet<@unsafe.Pointer> { p, q }.Count, what);
    }

    private static void TwoPlaces(@unsafe.Pointer p, @unsafe.Pointer q, string what)
    {
        Assert.IsFalse(p == q, what);
        Assert.AreEqual(2, new HashSet<@unsafe.Pointer> { p, q }.Count, what);
    }

    [TestMethod]
    public void AStructThatBeginsWithAnArrayIsAtItsFirstElement()
    {
        ref first x = ref heap(first.Zero(), out ж<first> Ꮡx);
        ж<array<nint>> arr = Ꮡx.of(first.Ꮡarr);

        OnePlace(P(Ꮡx), P(arr), "&x and &x.arr");
        OnePlace(P(Ꮡx), P(Ꮡ(x.arr[..], 0)), "&x and &x.arr[0]");
        OnePlace(P(arr), P(Ꮡ(x.arr[..], 0)), "&x.arr and &x.arr[0]");
        TwoPlaces(P(arr), P(Ꮡ(x.arr[..], 1)), "&x.arr and &x.arr[1]");
        TwoPlaces(P(Ꮡx), P(Ꮡx.of(first.Ꮡn)), "&x and &x.n");
    }

    [TestMethod]
    public void AMovedPointerIsTheElementItReaches()
    {
        ref outer x = ref heap(outer.Zero(), out ж<outer> Ꮡx);

        // Go's layout: the string is 16 bytes, f.arr 32, f.n 8, m 24.
        for (int i = 0; i < 4; i++)
            OnePlace(@unsafe.Add(P(Ꮡx), 16 + 8 * i), P(Ꮡ(x.f.arr[..], i)), $"&x + {16 + 8 * i}");

        for (int row = 0; row < 2; row++)
        {
            for (int i = 0; i < 3; i++)
                OnePlace(@unsafe.Add(P(Ꮡx), 56 + 12 * row + 4 * i), P(Ꮡ(x.m[row][..], i)), $"&x.m[{row}][{i}]");
        }

        OnePlace(@unsafe.Add(P(Ꮡx), 48), P(Ꮡx.of(outer.Ꮡf).of(first.Ꮡn)), "&x.f.n");
        OnePlace(@unsafe.Add(P(Ꮡx.of(outer.Ꮡm)), -40), P(Ꮡ(x.f.arr[..], 0)), "&x.m - 40");
    }

    [TestMethod]
    public void AWholeStoreLeavesThePlace()
    {
        ref outer x = ref heap(outer.Zero(), out ж<outer> Ꮡx);
        Dictionary<@unsafe.Pointer, string> names = new() { [P(Ꮡx.of(outer.Ꮡf))] = "f", [P(Ꮡx.of(outer.Ꮡm))] = "m" };

        x.f.arr.Assign(new nint[] { 1, 2, 3, 4 }.array());
        x.m.Assign(new[] { new array<int>(3), new array<int>(3) }.array());

        Assert.AreEqual("f", names[P(Ꮡ(x.f.arr[..], 0))]);
        Assert.AreEqual("m", names[P(Ꮡ(x.m[0][..], 0))]);
    }

    [TestMethod]
    public void AnElementOfASliceOfStructsIsItsArraysPlace()
    {
        slice<first> xs = new[] { first.Zero(), first.Zero(), first.Zero() };

        for (int i = 0; i < 3; i++)
        {
            OnePlace(P(Ꮡ(xs, i)), P(Ꮡ(xs[i].arr[..], 0)), $"&xs[{i}] and &xs[{i}].arr[0]");
            OnePlace(@unsafe.Add(P(Ꮡ(xs, 0)), 40 * i), P(Ꮡ(xs[i].arr[..], 0)), $"&xs[0] + {i} elements");
        }

        TwoPlaces(P(Ꮡ(xs, 0)), P(Ꮡ(xs[1].arr[..], 0)), "&xs[0] and &xs[1].arr[0]");
    }

    // Two structs with the field-box table go2cs-gen writes, so that the walk's pointers are the ones converted code makes.
    private struct learned : IGoFieldBoxSource
    {
        internal nint n;
        [GoArrayDims(4)] internal array<nint> arr;
        [GoArrayDims(2)] internal array<byte> tail;

        internal static ref nint Ꮡn(ref learned v) => ref v.n;
        internal static ref array<nint> Ꮡarr(ref learned v) => ref v.arr;
        internal static ref array<byte> Ꮡtail(ref learned v) => ref v.tail;

        readonly object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "n" => ((ж<learned>)parentBox).of<nint>(Ꮡn),
            "arr" => ((ж<learned>)parentBox).of<array<nint>>(Ꮡarr),
            "tail" => ((ж<learned>)parentBox).of<array<byte>>(Ꮡtail),
            _ => null
        };

        internal static learned Zero() => new() { arr = new array<nint>(4), tail = new array<byte>(2) };
    }

    private struct holder : IGoFieldBoxSource
    {
        internal learned inner;
        [GoArrayDims(2, 3)] internal array<array<int>> m;

        internal static ref learned Ꮡinner(ref holder v) => ref v.inner;
        internal static ref array<array<int>> Ꮡm(ref holder v) => ref v.m;

        readonly object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "inner" => ((ж<holder>)parentBox).of<learned>(Ꮡinner),
            "m" => ((ж<holder>)parentBox).of<array<array<int>>>(Ꮡm),
            _ => null
        };

        internal static holder Zero() => new() { inner = learned.Zero(), m = new[] { new array<int>(3), new array<int>(3) }.array() };
    }

    private static bool Answers<T>(ж<T> box, nuint offset) => ((IArrayPointer)box).Arrays!.TryElementPlace((IArrayPointer)box, offset, out _);

    // The walk is asked once for a type's field; every later pointer of the type reads the field itself, each its own variable's.
    [TestMethod]
    public void AFieldIsWalkedToOnce()
    {
        ref learned x = ref heap(learned.Zero(), out ж<learned> Ꮡx);
        ref learned y = ref heap(learned.Zero(), out ж<learned> Ꮡy);

        // Go's layout: n 8 bytes, arr 32, tail 2.
        for (int round = 0; round < 3; round++)
        {
            for (int i = 0; i < 4; i++)
            {
                OnePlace(@unsafe.Add(P(Ꮡx), 8 + 8 * i), P(Ꮡ(x.arr[..], i)), $"round {round}: &x.arr[{i}]");
                OnePlace(@unsafe.Add(P(Ꮡy), 8 + 8 * i), P(Ꮡ(y.arr[..], i)), $"round {round}: &y.arr[{i}]");
                TwoPlaces(@unsafe.Add(P(Ꮡx), 8 + 8 * i), P(Ꮡ(y.arr[..], i)), $"round {round}: &x.arr[{i}] and &y.arr[{i}]");
            }

            Assert.IsTrue(Answers(Ꮡx, 8) && Answers(Ꮡy, 39), "arr is known");
            Assert.AreEqual(round > 0, Answers(Ꮡx, 40), "tail is known once it is asked for");
            Assert.IsFalse(Answers(Ꮡx, 0), "n is no array");

            OnePlace(@unsafe.Add(P(Ꮡx), 41), P(Ꮡ(x.tail[..], 1)), $"round {round}: &x.tail[1]");
            TwoPlaces(P(Ꮡx), P(Ꮡ(x.arr[..], 0)), "&x and &x.arr[0]");
        }

        x.arr.Assign(new nint[] { 1, 2, 3, 4 }.array());
        OnePlace(@unsafe.Add(P(Ꮡx), 16), P(Ꮡ(x.arr[..], 1)), "after a whole store");
        Assert.IsFalse(Answers(new StandardBox<learned>(default(NilType)), 8), "nil has no place");
    }

    [TestMethod]
    public void AFieldInsideAFieldIsWalkedToOnce()
    {
        ref holder x = ref heap(holder.Zero(), out ж<holder> Ꮡx);
        ref holder y = ref heap(holder.Zero(), out ж<holder> Ꮡy);

        for (int round = 0; round < 3; round++)
        {
            OnePlace(@unsafe.Add(P(Ꮡx), 8), P(Ꮡ(x.inner.arr[..], 0)), $"round {round}: &x.inner.arr[0]");
            OnePlace(@unsafe.Add(P(Ꮡy), 24), P(Ꮡ(y.inner.arr[..], 2)), $"round {round}: &y.inner.arr[2]");
            OnePlace(@unsafe.Add(P(Ꮡx.of<learned>(holder.Ꮡinner)), 24), P(Ꮡ(x.inner.arr[..], 2)), $"round {round}: from &x.inner");

            // inner takes 48 bytes.
            for (int i = 0; i < 6; i++)
                OnePlace(@unsafe.Add(P(Ꮡy), 48 + 4 * i), P(Ꮡ(y.m[i / 3][..], i % 3)), $"round {round}: &y.m[{i / 3}][{i % 3}]");
        }

        Assert.IsTrue(Answers(Ꮡx, 8) && Answers(Ꮡy, 24), "inner.arr is known");
    }
}
