// log_asm_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - archLog and its constants: DERIVED FROM src/math/log_amd64.s, Go 1.26.12, assembly routine archLog. Ported instruction
//   for instruction.

// math.archLog's body at amd64, where Go writes it in assembly (log_asm.go, `//go:build amd64 || s390x`: haveArchLog
// is true, and archLog is the bodyless partial in log_asm.cs).
//
// The assembly is the algorithm of Go's portable log and has its bits, except where it reads the exponent from the bits of x
// and portable log calls Frexp: for a denormal the assembly's result is another number (Log(5e-324) is -709.09 and the portable
// one -744.44). A program reads what Go gives it, so this is the assembly's.
//
// WHY HERE AND NOT FLAT (S3 site 9, M2's wall). The body sat in the flat math_impl.cs, which every build
// compiles. At linux/arm64 Go selects log_stub.go instead (haveArchLog false, and an archLog that panics, never
// called), which the converter emits as linux-arm64/log_stub.cs. So the flat body was a second definition:
// CS0111 archLog, which stopped math, and with it every project above it, at that flavour. This file's principal
// is log_asm.cs, which only the amd64 targets emit, so the hand-own router keeps it in amd64/.
//
// Hand-owned (no log_asm_impl.go exists, so a reconvert never regenerates this file).
[module: go.GoManualConversion]

namespace go;

partial class math_package
{
    internal static partial float64 archLog(float64 x)
    {
        const double HSqrt2 = 7.07106781186547524401e-01; // sqrt(2)/2
        const double Ln2Hi = 6.93147180369123816490e-01;  // 0x3fe62e42fee00000
        const double Ln2Lo = 1.90821492927058770002e-10;  // 0x3dea39ef35793c76
        const double L1 = 6.666666666666735130e-01;       // 0x3FE5555555555593
        const double L2 = 3.999999999940941908e-01;       // 0x3FD999999997FA04
        const double L3 = 2.857142874366239149e-01;       // 0x3FD2492494229359
        const double L4 = 2.222219843214978396e-01;       // 0x3FCC71C51D8E78AF
        const double L5 = 1.818357216161805012e-01;       // 0x3FC7466496CB03DE
        const double L6 = 1.531383769920937332e-01;       // 0x3FC39A09D078C69F
        const double L7 = 1.479819860511658591e-01;       // 0x3FC2F112DF3E5244

        long bits = System.BitConverter.DoubleToInt64Bits(x);

        if ((bits & long.MaxValue) == 0)
            return double.NegativeInfinity;

        // A negative number, and a NaN with the sign bit.
        if (bits < 0)
            return System.BitConverter.Int64BitsToDouble(0x7FF8000000000001);

        if (bits >= 0x7FF0000000000000)
            return x;

        // f1, ki := math.Frexp(x); k := float64(ki)
        double f1 = System.BitConverter.Int64BitsToDouble(bits & 0x000FFFFFFFFFFFFF | 0x3FE0000000000000);
        double k = (int)(bits >> 52) - 0x3FE;

        if (!(HSqrt2 < f1))
        {
            k -= 1;
            f1 *= 2;
        }

        double f = f1 - 1;
        double s = f / (2 + f);
        double s2 = s * s;
        double s4 = s2 * s2;
        double t1 = s2 * (L1 + s4 * (L3 + s4 * (L5 + s4 * L7)));
        double t2 = s4 * (L2 + s4 * (L4 + s4 * L6));
        double R = t1 + t2;
        double hfsq = 0.5 * f * f;

        return k * Ln2Hi - (hfsq - (s * (hfsq + R) + k * Ln2Lo) - f);
    }
}
