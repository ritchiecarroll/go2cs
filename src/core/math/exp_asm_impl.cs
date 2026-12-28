// exp_asm_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - expAmd64 and its constants: DERIVED FROM src/math/exp_amd64.s, Go 1.26.12, assembly routine archExp. Go took the
//   method from Naoki Shibata's SLEEF, which Go's file describes as public domain. Ported instruction for instruction.
// - archExp: original go2cs code.

// math.Exp's body where Go writes it in assembly (exp_asm.go: amd64 and arm64).
//
// On amd64 Go's assembly is not the algorithm of the portable exp. Both are accurate, and their results differ in the last
// bit for many arguments, so a program that prints or hashes one read another number than Go, in math.Exp and in what is
// built on it: Pow, Sinh, Cosh, Tanh, Erf, Gamma, rand.ExpFloat64. expAmd64 gives the assembly's bits.
//
// The assembly takes a fused multiply-add where the processor has AVX and FMA, and separate operations where it does not,
// and the two differ in the last bit as well. expAmd64 asks the same question of the processor it runs on.
//
// arm64's assembly is the portable algorithm with fused operations; its body is in fused_impl.cs.
//
// Hand-owned (no exp_asm_impl.go exists, so a reconvert never regenerates this file).
[module: go.GoManualConversion]

namespace go;

using Avx = System.Runtime.Intrinsics.X86.Avx;
using Fma = System.Runtime.Intrinsics.X86.Fma;
using ArmBase = System.Runtime.Intrinsics.Arm.ArmBase;
using X86Base = System.Runtime.Intrinsics.X86.X86Base;

partial class math_package
{
    internal static partial float64 archExp(float64 x) => X86Base.IsSupported ? expAmd64(x, Fma.IsSupported && Avx.IsSupported) : ArmBase.Arm64.IsSupported ? expArm64(x) : exp(x);

    private const double ExpLog2E = 1.4426950408889634073599246810018920;
    private const double ExpLn2Upper = 0.69314718055966295651160180568695068359375;
    private const double ExpLn2Lower = 0.28235290563031577122588448175013436025525412068e-12;
    private const double ExpOverflow = 7.09782712893384e+02;

    // The Taylor coefficients 1/8! to 1/2! and 1, as the assembly's exprodata holds them.
    private const double ExpC8 = 2.4801587301587301587e-5;
    private const double ExpC7 = 1.9841269841269841270e-4;
    private const double ExpC6 = 1.3888888888888888889e-3;
    private const double ExpC5 = 8.3333333333333333333e-3;
    private const double ExpC4 = 4.1666666666666666667e-2;
    private const double ExpC3 = 1.6666666666666666667e-1;

    internal static double expAmd64(double x, bool useFma)
    {
        if (double.IsNaN(x) || double.IsPositiveInfinity(x))
            return x;

        if (double.IsNegativeInfinity(x))
            return 0;

        if (x > ExpOverflow)
            return double.PositiveInfinity;

        // CVTSD2SL: to the nearest int32, ties to even, and int.MinValue for what does not fit.
        double rounded = System.Math.Round(x * ExpLog2E, System.MidpointRounding.ToEven);
        int exponent = rounded > int.MinValue ? (int)rounded : int.MinValue;
        double k = exponent;
        double sum;

        // Reduce the argument, evaluate the series for x/16, and square the result four times, less one each time.
        if (useFma)
        {
            x = System.Math.FusedMultiplyAdd(-ExpLn2Upper, k, x);
            x = System.Math.FusedMultiplyAdd(-ExpLn2Lower, k, x);
            x *= 0.0625;

            sum = System.Math.FusedMultiplyAdd(ExpC8, x, ExpC7);
            sum = System.Math.FusedMultiplyAdd(sum, x, ExpC6);
            sum = System.Math.FusedMultiplyAdd(sum, x, ExpC5);
            sum = System.Math.FusedMultiplyAdd(sum, x, ExpC4);
            sum = System.Math.FusedMultiplyAdd(sum, x, ExpC3);
            sum = System.Math.FusedMultiplyAdd(sum, x, 0.5);
            sum = System.Math.FusedMultiplyAdd(sum, x, 1.0);

            x *= sum;
            x *= x + 2.0;
            x *= x + 2.0;
            x *= x + 2.0;
            x = System.Math.FusedMultiplyAdd(x + 2.0, x, 1.0);
        }
        else
        {
            x -= k * ExpLn2Upper;
            x -= k * ExpLn2Lower;
            x *= 0.0625;

            sum = ExpC8 * x + ExpC7;
            sum = sum * x + ExpC6;
            sum = sum * x + ExpC5;
            sum = sum * x + ExpC4;
            sum = sum * x + ExpC3;
            sum = sum * x + 0.5;
            sum = sum * x + 1.0;

            x *= sum;
            x *= x + 2.0;
            x *= x + 2.0;
            x *= x + 2.0;
            x *= x + 2.0;
            x += 1.0;
        }

        // x * 2**exponent
        int biased = unchecked(exponent + 0x3FF);

        if (biased >= 0x7FF)
            return double.PositiveInfinity;

        if (biased > 0)
            return x * System.BitConverter.Int64BitsToDouble((long)biased << 52);

        if (biased < -52)
            return 0;

        // A denormal result, in two steps.
        return x * System.BitConverter.Int64BitsToDouble((long)(biased + 0x3FE) << 52) * System.BitConverter.Int64BitsToDouble(1L << 52);
    }
}
