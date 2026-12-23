// GoArrayZeroByConstraintTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// The zero value of a type parameter whose constraint names one array length (<c>GoArrayZero.Of&lt;T&gt;(4)</c>): the array is
/// built for an unnamed array type argument, and every other type argument keeps its own zero. Behavioral
/// ConstraintArrayLength compares the converted forms with Go.
/// </summary>
[TestClass]
public class GoArrayZeroByConstraintTests
{
    [TestMethod]
    public void AnUnnamedArrayTakesTheLength()
    {
        array<byte> zero = GoArrayZero.Of<array<byte>>(4);
        zero[3] = 1;

        Assert.AreEqual((nint)4, len(zero));
        Assert.AreEqual((byte)0, GoArrayZero.Of<array<byte>>(4)[3], "each zero has storage of its own");
    }

    [TestMethod]
    public void ANestedArrayTakesEveryLength()
    {
        array<array<nint>> zero = GoArrayZero.Of<array<array<nint>>>(2, 3);

        Assert.AreEqual((nint)2, len(zero));
        Assert.AreEqual((nint)3, len(zero[1]));
    }

    [TestMethod]
    public void AnArrayOfLengthZeroIsSized()
    {
        array<nint> zero = GoArrayZero.Of<array<nint>>(0);

        Assert.AreEqual((nint)0, len(zero));
        Assert.IsNotNull(zero.Source);
    }

    [TestMethod]
    public void ASliceStaysNil()
    {
        Assert.IsTrue(GoArrayZero.Of<slice<nint>>(4) == nil);
        Assert.IsTrue(GoArrayZero.New<slice<nint>>(4).Value == nil);
        Assert.IsNull(GoArrayZero.DimsOf<slice<nint>>(4));
    }

    [TestMethod]
    public void ANewArrayIsSizedInItsBox()
    {
        ж<array<nint>> box = GoArrayZero.New<array<nint>>(4);
        box.Value[2] = 5;

        Assert.AreEqual((nint)4, len(box.Value));
        Assert.AreEqual((nint)5, box.Value[2]);
        CollectionAssert.AreEqual(new nint[] { 4 }, GoArrayZero.DimsOf<array<nint>>(4));
    }
}
