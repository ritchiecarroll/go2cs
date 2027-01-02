// math_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

namespace go;

partial class math_package
{
    // math's Exp/Log/Hypot/Floor/Ceil/Trunc/Max/Min are assembly-optimized on amd64/arm64/s390x/etc.,
    // so the converter emitted the arch* variants as bodyless partials — throwing stubs. Go ships
    // pure-Go fallbacks (exp/log/hypot/max/min, used on non-asm platforms); these
    // supply the equivalent managed bodies by delegating to them, so the family RUNS on the managed
    // target. Living in an _impl.cs companion (never emitted by the converter) makes this durable by
    // construction: a -stdlib reconvert regenerates the pristine *_asm.cs stubs and these bodies remain.
    //
    // ONLY THE MEMBERS EVERY BUILD DECLARES BODYLESS ARE HERE. Go's exp_asm.go, floor_asm.go and dim_asm.go
    // cover amd64 and arm64 alike, so their partials are flat and so are these bodies. archLog and archHypot
    // are assembly only at amd64. At linux/arm64 Go's own log_stub.go and hypot_noasm.go body them, so their
    // bodies live in amd64/log_asm_impl.cs and amd64/hypot_asm_impl.cs (S3 site 9). arm64's own assembly
    // member, archExp2, is bodied in linux-arm64/exp2_asm_impl.cs.
    // archExp is in exp_asm_impl.cs: Go's amd64 assembly is another algorithm than exp, with other last bits.
    //
    // ONE INSTRUCTION EACH. Go's compiler writes a call of math.Sqrt, Floor, Ceil, Trunc, RoundToEven and FMA as one
    // machine instruction (cmd/compile/internal/ssagen/intrinsics.go) and never runs their Go bodies. .NET's methods of
    // System.Math are the same instructions. A Go body gives the same numbers and another NaN: math.Sqrt(-1) has the bits
    // fff8000000000000 from SQRTSD and 7ff8000000000001 from the body, and the instructions quiet a signaling NaN.
    // sqrt, FMA and RoundToEven have bodies in Go, so the converter leaves them out by manualConversionFuncs.

    internal static float64 sqrt(float64 x) => System.Math.Sqrt(x);

    // FMA is x * y + z with one rounding.
    public static float64 FMA(float64 x, float64 y, float64 z) => System.Math.FusedMultiplyAdd(x, y, z);

    // RoundToEven is the nearest integer, and the even one of two that are as near.
    public static float64 RoundToEven(float64 x) => System.Math.Round(x, System.MidpointRounding.ToEven);

    // The M:N twins of FMA and RoundToEven, by hand for the reason that fused_impl.cs gives for Log, Exp2 and Hypot.
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [golib.GoParkForwarder]
    public static golib.GoTask<float64> FMAꞏtwin(float64 x, float64 y, float64 z) => new(FMA(x, y, z));

    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    [golib.GoParkForwarder]
    public static golib.GoTask<float64> RoundToEvenꞏtwin(float64 x) => new(RoundToEven(x));

    internal static partial float64 archFloor(float64 x) => System.Math.Floor(x);

    internal static partial float64 archCeil(float64 x) => System.Math.Ceiling(x);

    internal static partial float64 archTrunc(float64 x) => System.Math.Truncate(x);

    internal static partial float64 archMax(float64 x, float64 y) => max(x, y);

    internal static partial float64 archMin(float64 x, float64 y) => min(x, y);
}
