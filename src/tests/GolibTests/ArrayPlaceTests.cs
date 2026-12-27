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
}
