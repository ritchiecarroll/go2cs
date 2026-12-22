// MapCommaOkCopyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// <c>m[k, ꟷ].ΔCopy()</c>, which the converter writes for <c>v, ok := m[k]</c> where the value may be an array or a struct
/// holding one: a hit is a value of its own, and every other value comes out as the map holds it, at no cost.
/// </summary>
/// <remarks>
/// The behavioral row MapCommaOkArrayCopy holds the forms Go source reaches. These arms hold which overload the pair
/// binds, and what a read allocates.
/// </remarks>
[TestClass]
public class MapCommaOkCopyTests
{
    [ClassInitialize]
    public static void EnableCounting(TestContext _) => AllocationCounter.Enable();

    private static array<nint> Pair(nint a, nint b) => new[] { a, b }.array();

    private static map<nint, array<nint>> Pairs() => new() { [1] = Pair(1, 2) };

    [TestMethod]
    public void AHitIsACopy()
    {
        map<nint, array<nint>> m = Pairs();

        var (v, ok) = m[1, true].ΔCopy();
        v[0] = 9;

        Assert.IsTrue(ok);
        Assert.AreEqual((nint)9, v[0]);
        Assert.AreEqual((nint)1, m[1][0]);
    }

    [TestMethod]
    public void ANestedArrayIsCopiedAtEveryDepth()
    {
        map<nint, array<array<nint>>> m = new() { [1] = new[] { Pair(1, 2), Pair(3, 4) }.array() };

        var (v, _) = m[1, true].ΔCopy();
        v[1][0] = 9;

        Assert.AreEqual((nint)3, m[1][1][0]);
    }

    // One malloc for a hit on an array. A miss is a new zero, which is not copied again, and no other value costs one.
    [TestMethod]
    public void OnlyAHitOnAnArrayCostsAMalloc()
    {
        map<nint, array<nint>> arrays = Pairs();
        map<nint, nint> ints = new() { [1] = 1 };
        map<nint, @string> strings = new() { [1] = "one" };
        map<nint, slice<nint>> slices = new() { [1] = new nint[] { 1 }.slice() };

        long zero = Mallocs(() => _ = arrays[7, () => new array<nint>(2), true]);

        Assert.AreEqual(1L, Mallocs(() => _ = arrays[1, true].ΔCopy()), "a hit on an array");
        Assert.AreEqual(zero, Mallocs(() => _ = arrays[7, () => new array<nint>(2), true].ΔCopy()), "a miss");
        Assert.AreEqual(0L, Mallocs(() => _ = ints[1, true].ΔCopy()), "an int");
        Assert.AreEqual(0L, Mallocs(() => _ = strings[1, true].ΔCopy()), "a string");
        Assert.AreEqual(0L, Mallocs(() => _ = slices[1, true].ΔCopy()), "a slice, which Go shares");
    }

    private static long Mallocs(Action read)
    {
        read();
        long before = AllocationCounter.CurrentThreadCount;
        read();
        return AllocationCounter.CurrentThreadCount - before;
    }
}
