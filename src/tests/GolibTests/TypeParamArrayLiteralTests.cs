// TypeParamArrayLiteralTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// builtin.ArrayToType<A, T>, which an array literal of a type parameter's own type converts to. The defined-array instances
// need go2cs-gen's wrapper, so the behavioral project TypeParamArrayLit covers them.
[TestClass]
public class TypeParamArrayLiteralTests
{
    [TestMethod]
    public void AnArrayInstanceTakesTheLiteralWithItsLength()
    {
        array<nint> result = ArrayToType<array<nint>, nint>(new nint[] { 1 }.array(3));

        Assert.AreEqual((nint)3, len(result), "the constraint's length, not the number of elements");
        Assert.AreEqual((nint)1, result[0]);
        Assert.AreEqual((nint)0, result[2]);
    }

    // builtin.ArrayZero<A, T>, the zero of a type parameter whose constraint states an array type (TypeParamArrayConstraint).
    [TestMethod]
    public void AnArrayInstancesZeroHasTheStatedLength()
    {
        array<nint> zero = ArrayZero<array<nint>, nint>(3);
        zero[2] = 5;

        Assert.AreEqual((nint)3, len(zero));
        Assert.AreEqual((nint)0, ArrayZero<array<nint>, nint>(3)[2], "each zero has storage of its own");
        Assert.AreEqual((nint)0, len(ArrayZero<array<nint>, nint>(0)));
    }

    [TestMethod]
    public void ANestedArrayInstancesZeroBuildsItsElements()
    {
        array<array<nint>> zero = ArrayZero<array<array<nint>>, array<nint>>(2, () => new array<nint>(3));
        zero[0][1] = 7;

        Assert.AreEqual((nint)3, len(zero[1]));
        Assert.AreEqual((nint)0, zero[1][1], "the elements share nothing");
    }
}
