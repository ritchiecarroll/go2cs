// fused_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009, 2010, 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - expArm64, exp2Arm64, expMultiArm64: DERIVED FROM src/math/exp_arm64.s, Go 1.26.12, assembly routines archExp and
//   archExp2. Ported instruction for instruction.
// - logArm64 and its constants, hypotArm64: DERIVED FROM src/math/log.go and src/math/hypot.go, Go 1.26.12, with the
//   operations fused where Go's compiler fuses them for arm64.
// - Log, Exp2, Hypot: original go2cs code; their comments are Go's.

// math.Exp, Exp2, Log and Hypot in an arm64 process.
//
// A fused multiply-add computes x*y+z with one rounding. Go's arm64 assembly for Exp and Exp2 is written with it, and Go's
// compiler puts it into Log and Hypot, so the last digit is another one than with two roundings: Hypot(2, 5) is
// 5.385164807134504 there and 5.385164807134505 on amd64. These bodies fuse the same operations as Go does.
//
// They are chosen by the PROCESS, not by the build: Windows on Arm64 runs the windows/amd64 build of this package. That is why
// Log, Exp2 and Hypot are hand-owned (manualConversionFuncs) and not only the arch* members, which each build declares
// for itself.
//
// Go's compiler fuses in other functions of this package too (Sin, Pow, Cbrt, ...). Those keep two roundings; see
// docs/Limitations.md.
//
// Hand-owned (no fused_impl.go exists, so a reconvert never regenerates this file).
[module: go.GoManualConversion]

namespace go;

using ArmBase = System.Runtime.Intrinsics.Arm.ArmBase;

partial class math_package
{
    // Log returns the natural logarithm of x.
    //
    // Special cases are:
    //
    //	Log(+Inf) = +Inf
    //	Log(0) = -Inf
    //	Log(x < 0) = NaN
    //	Log(NaN) = NaN
    public static float64 Log(float64 x) => ArmBase.Arm64.IsSupported ? logArm64(x) : haveArchLog ? archLog(x) : log(x);

    // Exp2 returns 2**x, the base-2 exponential of x.
    //
    // Special cases are the same as [Exp].
    public static float64 Exp2(float64 x) => ArmBase.Arm64.IsSupported ? exp2Arm64(x) : haveArchExp2 ? archExp2(x) : exp2(x);

    // Hypot returns [Sqrt](p*p + q*q), taking care to avoid
    // unnecessary overflow and underflow.
    //
    // Special cases are:
    //
    //	Hypot(±Inf, q) = +Inf
    //	Hypot(p, ±Inf) = +Inf
    //	Hypot(NaN, q) = NaN
    //	Hypot(p, NaN) = NaN
    public static float64 Hypot(float64 p, float64 q) => ArmBase.Arm64.IsSupported ? hypotArm64(p, q) : haveArchHypot ? archHypot(p, q) : hypot(p, q);

    // The M:N twins of Log, Exp2 and Hypot. go2cs-gen writes one for every public function of a converted file and none for a
    // hand-owned one, and code compiled against an earlier go.math names these. They are what it wrote: none of the three
    // can park, so each returns a finished GoTask, and the mark keeps go2cs-gen from awaiting it.
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [golib.GoParkForwarder]
    public static golib.GoTask<float64> Logꞏtwin(float64 x) => new(Log(x));

    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [golib.GoParkForwarder]
    public static golib.GoTask<float64> Exp2ꞏtwin(float64 x) => new(Exp2(x));

    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [golib.GoParkForwarder]
    public static golib.GoTask<float64> Hypotꞏtwin(float64 p, float64 q) => new(Hypot(p, q));

    private const double Arm64Ln2Hi = 6.93147180369123816490e-01;
    private const double Arm64Ln2Lo = 1.90821492927058770002e-10;

    internal static double expArm64(double x)
    {
        const double Log2e = 1.44269504088896338700e+00;

        if (double.IsNaN(x))
            return x;

        if (x > 7.09782712893383973096e+02)
            return double.PositiveInfinity;

        if (x < -7.45133219101941108420e+02)
            return 0;

        // |x| < 2**-28
        if (System.Math.Abs(x) < 3.7252902984619140625e-09)
            return 1 + x;

        // argument reduction, x = k*ln2 + r, |r| <= 0.5*ln2
        long n = (long)System.Math.FusedMultiplyAdd(Log2e, x, x < 0 ? -0.5 : 0.5);
        double k = n;

        return expMultiArm64(System.Math.FusedMultiplyAdd(-k, Arm64Ln2Hi, x), k * Arm64Ln2Lo, n);
    }

    internal static double exp2Arm64(double x)
    {
        if (double.IsNaN(x))
            return x;

        if (x > 1.0239999999999999e+03)
            return double.PositiveInfinity;

        if (x < -1.0740e+03)
            return 0;

        // argument reduction; x = r*lg(e) + k with |r| <= ln(2)/2
        long k = (long)(x < 0 ? x - 0.5 : x + 0.5);
        double t = x - k;

        return expMultiArm64(t * Arm64Ln2Hi, -(t * Arm64Ln2Lo), k);
    }

    // e**(hi - lo) * 2**k, the part that the two assembly routines share.
    private static double expMultiArm64(double hi, double lo, long k)
    {
        const double P1 = 1.66666666666666657415e-01;  // 0x3FC55555; 0x55555555
        const double P2 = -2.77777777770155933842e-03; // 0xBF66C16C; 0x16BEBD93
        const double P3 = 6.61375632143793436117e-05;  // 0x3F11566A; 0xAF25DE2C
        const double P4 = -1.65339022054652515390e-06; // 0xBEBBBD41; 0xC5D26BF1
        const double P5 = 4.13813679705723846039e-08;  // 0x3E663769; 0x72BEA4D0

        double r = hi - lo;
        double t = r * r;
        double c = System.Math.FusedMultiplyAdd(t, P5, P4);
        c = System.Math.FusedMultiplyAdd(t, c, P3);
        c = System.Math.FusedMultiplyAdd(t, c, P2);
        c = System.Math.FusedMultiplyAdd(t, c, P1);
        c = System.Math.FusedMultiplyAdd(-t, c, r);

        double y = 1 - (lo - r * c / (2 - c) - hi);

        // Ldexp(y, k), without its checks for Inf, NaN and zero
        long bits = System.BitConverter.DoubleToInt64Bits(y);
        long exponent = (bits >> 52) + k;
        double m = 1;

        if (exponent < 1)
        {
            // denormal
            exponent += 52;
            m = 2.220446049250313080847263336181640625e-16; // 2**-52
        }

        return m * System.BitConverter.Int64BitsToDouble(exponent << 52 | bits & 0x000FFFFFFFFFFFFF);
    }

    internal static double logArm64(double x)
    {
        const double L1 = 6.666666666666735130e-01; // 3FE55555 55555593
        const double L2 = 3.999999999940941908e-01; // 3FD99999 9997FA04
        const double L3 = 2.857142874366239149e-01; // 3FD24924 94229359
        const double L4 = 2.222219843214978396e-01; // 3FCC71C5 1D8E78AF
        const double L5 = 1.818357216161805012e-01; // 3FC74664 96CB03DE
        const double L6 = 1.531383769920937332e-01; // 3FC39A09 D078C69F
        const double L7 = 1.479819860511658591e-01; // 3FC2F112 DF3E5244

        // special cases
        if (double.IsNaN(x) || double.IsPositiveInfinity(x))
            return x;

        if (x < 0)
            return NaN();

        if (x == 0)
            return double.NegativeInfinity;

        // reduce
        var (f1, ki) = Frexp(x);

        if (f1 < 7.07106781186547524401e-01) // Sqrt2/2
        {
            f1 *= 2;
            ki--;
        }

        double f = f1 - 1;
        double k = ki;

        // compute
        double s = f / (2 + f);
        double s2 = s * s;
        double s4 = s2 * s2;
        double t1 = System.Math.FusedMultiplyAdd(s4, L7, L5);
        t1 = System.Math.FusedMultiplyAdd(s4, t1, L3);
        t1 = System.Math.FusedMultiplyAdd(s4, t1, L1);
        double t2 = System.Math.FusedMultiplyAdd(s4, L6, L4);
        t2 = s4 * System.Math.FusedMultiplyAdd(s4, t2, L2);
        double R = System.Math.FusedMultiplyAdd(s2, t1, t2);

        // hfsq := 0.5 * f * f is fused into both its uses
        double half = 0.5 * f;
        double sum = System.Math.FusedMultiplyAdd(s, System.Math.FusedMultiplyAdd(half, f, R), k * Arm64Ln2Lo);

        return System.Math.FusedMultiplyAdd(k, Arm64Ln2Hi, -(System.Math.FusedMultiplyAdd(half, f, -sum) - f));
    }

    internal static double hypotArm64(double p, double q)
    {
        p = System.Math.Abs(p);
        q = System.Math.Abs(q);

        // special cases
        if (double.IsPositiveInfinity(p) || double.IsPositiveInfinity(q))
            return double.PositiveInfinity;

        if (double.IsNaN(p) || double.IsNaN(q))
            return NaN();

        if (p < q)
            (p, q) = (q, p);

        if (p == 0)
            return 0;

        q /= p;

        return p * System.Math.Sqrt(System.Math.FusedMultiplyAdd(q, q, 1));
    }
}
