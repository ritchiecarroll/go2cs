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

    // An exported generic function and a method of a generic type cannot take the element's length along, so the literal
    // arrives with the elements it leaves out as arrays of length 0.
    [TestMethod]
    public void AnElementLeftOutTakesTheLengthOfOneThatIsThere()
    {
        array<array<nint>> first = ArrayToType<array<array<nint>>, array<nint>>(new array<nint>[] { new nint[] { 1, 2 }.array() }.array(3));

        Assert.AreEqual((nint)2, len(first[2]));
        Assert.AreEqual((nint)0, first[1][1]);
        first[1][1] = 5;
        Assert.AreEqual((nint)0, first[2][1], "each element has storage of its own");
        Assert.AreEqual((nint)2, first[0][1]);

        array<array<nint>> last = ArrayToType<array<array<nint>>, array<nint>>(new go.golib.SparseArray<array<nint>> { [1] = new nint[] { 1, 2 }.array() }.array(2));

        Assert.AreEqual((nint)2, len(last[0]));
    }

    [TestMethod]
    public void AnElementLeftOutInsideAnotherTakesItsLengthToo()
    {
        array<nint> x = new nint[] { 1, 2 }.array();
        array<array<array<nint>>> grid = ArrayToType<array<array<array<nint>>>, array<array<nint>>>(
            new array<array<nint>>[] { new array<nint>[] { x }.array(3) }.array(2, () => new array<nint>[] { }.array(3)));

        for (nint i = 0; i < 2; i++)
        {
            Assert.AreEqual((nint)3, len(grid[i]));

            for (nint j = 0; j < 3; j++)
                Assert.AreEqual((nint)2, len(grid[i][j]), $"[{i}][{j}]");
        }

        Assert.AreEqual((nint)2, grid[0][0][1]);
    }

    [TestMethod]
    public void ALiteralWithNoLengthInItIsRefusedByName()
    {
        // `A{{}, {}}` with A ~[2][2]T and T = [2]int, in a method: none of the elements has T's length.
        PanicException refusal = Assert.ThrowsException<PanicException>(() => ArrayToType<array<array<array<nint>>>, array<array<nint>>>(
            new array<array<nint>>[] { new array<nint>[] { }.array(2) }.array(2), refuseUnsized: true));

        StringAssert.StartsWith(refusal.Message, "go2cs: the zero value of a type parameter whose type argument is an array has no length in C#");

        array<array<@string>> text = ArrayToType<array<array<@string>>, array<@string>>(new array<@string>[] { new @string[] { }.array(2) }.array(2, () => new(2)), refuseUnsized: true);

        Assert.AreEqual((nint)2, len(text[1]), "a type argument that is no array is not refused");
        Assert.ThrowsException<PanicException>(() => RefuseUnsized<array<nint>, nint>(1, true));
        Assert.AreEqual((nint)1, RefuseUnsized<array<nint>, nint>(1, false));
        Assert.AreEqual((nint)1, RefuseUnsized<nint, nint>(1, true));
    }

    [TestMethod]
    public void AnEmptyLiteralHasNoLengthToTake()
    {
        array<array<nint>> empty = ArrayToType<array<array<nint>>, array<nint>>(new array<nint>[] { }.array(2));

        Assert.AreEqual((nint)2, len(empty));
        Assert.AreEqual((nint)0, len(empty[1]), "KnownIssues.md: the zero value of a type parameter whose type argument is an array");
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
