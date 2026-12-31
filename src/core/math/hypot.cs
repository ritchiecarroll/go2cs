// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

partial class math_package {

/*
	Hypot -- sqrt(p*p + q*q), but overflows only if the result does.
*/
// go2cs generated this placeholder — func Hypot is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

internal static float64 hypot(float64 p, float64 q) {
    (p, q) = (Abs(p), Abs(q));
    // special cases
    switch (ᐧ) {
    case {} when IsInf(p, 1) || IsInf(q, 1): {
        return Inf(1);
    }
    case {} when IsNaN(p) || IsNaN(q): {
        return NaN();
    }}
    if (p < q) {
        (p, q) = (q, p);
    }
    if (p == 0D) {
        return 0D;
    }
    q = q / p;
    return p * Sqrt(1D + q * q);
}

} // end math_package
