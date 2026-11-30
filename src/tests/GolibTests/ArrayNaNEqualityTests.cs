// ArrayNaNEqualityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Numerics;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go's <c>==</c> on an array compares each element with its own type's <c>==</c>: a NaN element makes the array
/// unequal to itself and to its copy, and a map keyed by such an array never finds the key again. golib compared
/// through .NET's <c>IStructuralEquatable</c>, which answers true at once for one backing array and compares a float
/// element with <c>double.Equals</c> (NaN equal to NaN). The behavioral row ArrayNaNEquality reads the same against
/// go run; these rows read golib's own surface: the operator, <c>Equals</c>, an interface element, and a dictionary
/// keyed by the array (the map's own store). The near misses hold no NaN.
/// </summary>
[TestClass]
public class ArrayNaNEqualityTests
{
    [TestMethod]
    public void AnArrayHoldingNaNIsUnequalToItselfAndItsCopy()
    {
        array<double> a = new[] { double.NaN };
        array<double> copy = a.Clone();

        Assert.IsFalse(a == a, "a == a");
        Assert.IsFalse(a == copy, "a == copy");
        Assert.IsTrue(a != a, "a != a");
        Assert.IsFalse(a.Equals(copy), "Equals(copy)");
        Assert.IsFalse(((array<float>)new[] { float.NaN }) == (array<float>)new[] { float.NaN }, "float32");
        Assert.IsFalse(((array<Complex>)new[] { new Complex(double.NaN, 0) }) == (array<Complex>)new[] { new Complex(double.NaN, 0) }, "complex128");
        Assert.IsFalse(((array<complex64>)new[] { new complex64(0, float.NaN) }) == (array<complex64>)new[] { new complex64(0, float.NaN) }, "complex64");
    }

    [TestMethod]
    public void AnInterfaceElementHoldingNaNIsUnequal()
    {
        array<object> a = new object[] { double.NaN };
        Assert.IsFalse(a == a, "[1]any{NaN} == itself");
        Assert.IsTrue(((array<object>)new object[] { (nint)1, "x" }) == (array<object>)new object[] { (nint)1, "x" }, "near miss");
    }

    [TestMethod]
    public void ANestedArrayHoldingNaNIsUnequal()
    {
        array<array<double>> nested = new[] { (array<double>)new[] { double.NaN } };
        Assert.IsFalse(nested == nested, "nested");
    }

    [TestMethod]
    public void AMapKeyedByAnArrayHoldingNaNNeverFindsIt()
    {
        Dictionary<array<double>, int> m = new();
        array<double> key = new[] { double.NaN };
        m[key] = 1;
        m[key.Clone()] = 2;
        m[key] = 3;

        Assert.AreEqual(3, m.Count, "each assignment adds an entry");
        Assert.IsFalse(m.ContainsKey(key), "never found");
    }

    [TestMethod]
    public void ArraysWithoutNaNCompareAsBefore()
    {
        Assert.IsTrue(((array<nint>)new nint[] { 1, 2, 3 }) == (array<nint>)new nint[] { 1, 2, 3 }, "ints equal");
        Assert.IsFalse(((array<nint>)new nint[] { 1, 2, 3 }) == (array<nint>)new nint[] { 1, 2, 4 }, "ints unequal");
        Assert.IsTrue(((array<double>)new[] { 0.0 }) == (array<double>)new[] { -0.0 }, "+0 == -0");
        Assert.IsTrue(((array<double>)new[] { double.PositiveInfinity }) == (array<double>)new[] { double.PositiveInfinity }, "inf");

        Dictionary<array<double>, int> m = new() { [new[] { 0.0 }] = 1 };
        m[new[] { -0.0 }] = 2;
        Assert.AreEqual(1, m.Count, "+0 and -0 are one key");
        Assert.AreEqual(2, m[new[] { 0.0 }]);
    }
}
