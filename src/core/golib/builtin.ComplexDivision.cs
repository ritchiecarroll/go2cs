// builtin.ComplexDivision.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - quo(complex128, complex128) and inf2one: DERIVED FROM src/runtime/complex.go, Go 1.26.11, funcs complex128div,
//   inf2one. Statement by statement.
// - QuoAssign and the rest of the file: original go2cs code.

// ReSharper disable InconsistentNaming

using System.Runtime.CompilerServices;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's <c>a / b</c> on complex128: the runtime's <c>complex128div</c>, which the Go compiler calls for every
    /// complex division that is not a constant.
    /// </summary>
    /// <remarks>
    /// <para>
    /// complex128 is <see cref="System.Numerics.Complex"/>, whose own division takes Smith's algorithm on the other
    /// branch when the divisor's parts have equal magnitude, and has no correction for a NaN result. Go corrects one to
    /// infinities and zeros as C99 Annex G.5.1 does: <c>(1+0i)/0</c> is <c>(+Inf+NaNi)</c> in Go and <c>(NaN+NaNi)</c>
    /// through the .NET operator. This is a line-for-line port of Go's runtime/complex.go.
    /// </para>
    /// <para>
    /// The converter emits <c>quo</c> for every non-constant complex128 division, a named complex128 type through its
    /// underlying value. complex64 divides through this method from its own operator, as the Go compiler converts a
    /// complex64 division to complex128 and back.
    /// </para>
    /// </remarks>
    public static complex128 quo(complex128 n, complex128 m)
    {
        double e, f; // complex(e, f) = n/m

        // Algorithm for robust complex division as described in
        // Robert L. Smith: Algorithm 116: Complex division. Commun. ACM 5(8): 435 (1962).
        if (double.Abs(m.Real) >= double.Abs(m.Imaginary))
        {
            double ratio = m.Imaginary / m.Real;
            double denom = m.Real + ratio * m.Imaginary;
            e = (n.Real + n.Imaginary * ratio) / denom;
            f = (n.Imaginary - n.Real * ratio) / denom;
        }
        else
        {
            double ratio = m.Real / m.Imaginary;
            double denom = m.Imaginary + ratio * m.Real;
            e = (n.Real * ratio + n.Imaginary) / denom;
            f = (n.Imaginary * ratio - n.Real) / denom;
        }

        if (double.IsNaN(e) && double.IsNaN(f))
        {
            // Correct final result to infinities and zeros if applicable.
            // Matches C99: ISO/IEC 9899:1999 - G.5.1  Multiplicative operators.
            double a = n.Real, b = n.Imaginary;
            double c = m.Real, d = m.Imaginary;

            if (m == complex128.Zero && (!double.IsNaN(a) || !double.IsNaN(b)))
            {
                e = double.CopySign(double.PositiveInfinity, c) * a;
                f = double.CopySign(double.PositiveInfinity, c) * b;
            }
            else if ((double.IsInfinity(a) || double.IsInfinity(b)) && double.IsFinite(c) && double.IsFinite(d))
            {
                a = inf2one(a);
                b = inf2one(b);
                e = double.PositiveInfinity * (a * c + b * d);
                f = double.PositiveInfinity * (b * c - a * d);
            }
            else if ((double.IsInfinity(c) || double.IsInfinity(d)) && double.IsFinite(a) && double.IsFinite(b))
            {
                c = inf2one(c);
                d = inf2one(d);
                e = 0 * (a * c + b * d);
                f = 0 * (b * c - a * d);
            }
        }

        return new complex128(e, f);

        // inf2one returns a signed 1 if f is an infinity and a signed 0 otherwise.
        // The sign of the result is the sign of f.
        static double inf2one(double f) => double.CopySign(double.IsInfinity(f) ? 1.0D : 0.0D, f);
    }

    /// <summary>Go's <c>x /= b</c> on a complex128 target evaluated once; see <see cref="quo(complex128, complex128)"/>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static void QuoAssign(ref this complex128 x, complex128 b) => x = quo(x, b);

    /// <summary>Go's <c>m[key] /= b</c> on complex128 values, with the key evaluated once; see <see cref="quo(complex128, complex128)"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static void QuoAssign<TKey>(this IMap<TKey, complex128> m, TKey key, complex128 b) where TKey : notnull => m[key] = quo(m[key], b);
}
