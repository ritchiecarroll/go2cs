// ArrayUnsizedZeroEqualityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// The zero value of a type argument that is an array has length 0 where generic code does not know its length. Go compares
/// two arrays of one length only, so in a typed comparison the empty side is that zero, and the other side is compared with
/// the zero of its own shape. In an interface the lengths belong to the dynamic types, and <c>[0]int</c> is not
/// <c>[2]int</c>. The behavioral row ArrayZeroComparison reads the same against go run.
/// </summary>
[TestClass]
public class ArrayUnsizedZeroEqualityTests
{
    private static array<T> Of<T>(params T[] elements) => elements;

    private static void Zero<T>(array<T> value, string name)
    {
        array<T> unsized = new(0);

        Assert.IsTrue(value == unsized, $"{name} == zero");
        Assert.IsTrue(unsized == value, $"zero == {name}");
        Assert.IsFalse(value != unsized, $"{name} != zero");
        Assert.IsTrue(builtin.AreEqual<array<T>>(value, unsized), $"AreEqual of {name}");
        Assert.IsTrue(EqualityComparer<array<T>>.Default.Equals(value, unsized), $"comparer of {name}");
        Assert.IsTrue(Of(value) == Of(unsized), $"{name} as an element");
    }

    private static void NotZero<T>(array<T> value, string name)
    {
        array<T> unsized = new(0);

        Assert.IsFalse(value == unsized, $"{name} == zero");
        Assert.IsFalse(unsized == value, $"zero == {name}");
        Assert.IsFalse(Of(value) == Of(unsized), $"{name} as an element");
    }

    [TestMethod]
    public void AZeroArrayEqualsTheZeroWithoutALength()
    {
        Zero(Of<nint>(0, 0), "[2]int{}");
        Zero(Of(0.0, -0.0), "[2]float64{0, -0.0}");
        Zero(Of<object>(null!, null!), "[2]any{}");
        Zero(Of(Of<nint>(0, 0, 0), Of<nint>(0, 0, 0)), "[2][3]int{}");
        Zero(Of<@string>("", default), "[2]string{}");
        Zero(Of<nint>(), "[0]int{}");
    }

    [TestMethod]
    public void AnyOtherArrayDoesNot()
    {
        NotZero(Of<nint>(0, 1), "[2]int{0, 1}");
        NotZero(Of(double.NaN), "[1]float64{NaN}");
        NotZero(Of<object>((nint)0), "[1]any{0}");
        NotZero(Of(Of<nint>(0, 0, 0), Of<nint>(0, 0, 1)), "[2][3]int{1: {2: 1}}");
        NotZero(Of<@string>("", "x"), "[2]string{1: \"x\"}");
    }

    [TestMethod]
    public void TwoLengthsThatAreBothThereAreNotEqual()
    {
        Assert.IsFalse(Of<nint>(0) == Of<nint>(0, 0));
    }

    [TestMethod]
    public void InAnInterfaceTheLengthIsPartOfTheType()
    {
        object two = Of<nint>(0, 0), none = Of<nint>();

        Assert.IsFalse(builtin.AreEqual(two, none), "any([2]int{}) == any([0]int{})");
        Assert.IsFalse(builtin.AreEqual(none, two), "any([0]int{}) == any([2]int{})");
        Assert.IsTrue(builtin.AreEqual(two, (object)Of<nint>(0, 0)), "any([2]int{}) == any([2]int{})");
        Assert.IsFalse(Of(two) == Of(none), "[1]any");
    }
}
