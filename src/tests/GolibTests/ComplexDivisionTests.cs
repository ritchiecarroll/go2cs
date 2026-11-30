// ComplexDivisionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go divides complex64 values through the runtime's complex128div (runtime/complex.go): Smith's algorithm in float64,
/// then the C99 Annex G corrections when both parts come out NaN, and the result narrowed to complex64. golib's own
/// operator ran Smith's algorithm in float32 with no corrections, so a nonzero value over zero was NaN+NaNi where Go
/// is infinite. Each expected value below is go run's at go1.26.11 (the behavioral row ComplexDivisionByZero prints
/// the same against go run).
/// </summary>
[TestClass]
public class ComplexDivisionTests
{
    private static void AssertParts(complex64 got, float real, float imag, string what)
    {
        Assert.AreEqual(real, got.Real, what + ": real");
        Assert.AreEqual(imag, got.Imaginary, what + ": imag");
        Assert.AreEqual(float.IsNegative(real), float.IsNegative(got.Real), what + ": real sign");
        Assert.AreEqual(float.IsNegative(imag), float.IsNegative(got.Imaginary), what + ": imag sign");
    }

    [TestMethod]
    public void Complex64OverZeroIsInfinite()
    {
        complex64 zero = default;
        AssertParts(new complex64(1, 0) / zero, float.PositiveInfinity, float.NaN, "(1+0i)/0");
        AssertParts(new complex64(0, 1) / zero, float.NaN, float.PositiveInfinity, "(0+1i)/0");
        AssertParts(new complex64(1, 1) / zero, float.PositiveInfinity, float.PositiveInfinity, "(1+1i)/0");
        AssertParts(zero / zero, float.NaN, float.NaN, "0/0");
    }

    [TestMethod]
    public void Complex64OrdinaryQuotientsFollowGo()
    {
        AssertParts(new complex64(1, 2) / new complex64(3, 4), 0.44f, 0.08f, "(1+2i)/(3+4i)");
        AssertParts(new complex64(2, 0) / new complex64(0, 2), 0f, -1f, "(2+0i)/(0+2i): +0 real, as Go");
    }
}
