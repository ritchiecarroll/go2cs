// GoContentEquality.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

/// <summary>
/// The element kinds reflect.DeepEqual compares a sequence of by content alone, with Go's <c>==</c>
/// (<see cref="ArrayElementEquality{T}.Equal"/>): the scalar kinds, whose DeepEqual is their <c>==</c>.
/// </summary>
/// <remarks>
/// <para>
/// ⚠ NATIVE AOT, and why the decision lives on the VALUE's type. The kinds are named by <c>typeof(T)</c> tests, which
/// the JIT and Native AOT fold to a constant in each value-type instantiation, and they are read from
/// <see cref="IArray{T}"/>'s default member, which is compiled for exactly the sequence types the program already has.
/// reflect's DeepEqual first built its comparers at run time with MakeGenericType, MakeGenericMethod and
/// CreateDelegate, which a Native AOT image cannot do (exit 2 on a <c>[]string</c>); a closed table of instantiations
/// fixed that and rooted a slice and an array of every listed kind, nested shapes included, in every Native AOT program
/// that references reflect (about 6 MB on a win-x64 control). Dispatching through the value roots nothing new.
/// </para>
/// <para>
/// The integers, bool and golib's uintptr (whose Equals compares the nuint backing) compare bitwise. float32, float64,
/// complex64, complex128 (System.Numerics.Complex) and strings compare with their own <c>==</c>, which is Go's: NaN is
/// unequal to itself, where Double.Equals(NaN, NaN) is true. A defined element type (<c>type MyInt int</c>) is its own
/// wrapper type and is not listed: DeepEqual walks it element by element, correct and merely unaccelerated.
/// </para>
/// </remarks>
internal static class GoContentEquality<T>
{
    /// <summary>Whether DeepEqual over a sequence of <typeparamref name="T"/> is Go's <c>==</c> over its elements.</summary>
    internal static bool IsScalar =>
        typeof(T) == typeof(bool) ||
        typeof(T) == typeof(sbyte) || typeof(T) == typeof(byte) ||
        typeof(T) == typeof(short) || typeof(T) == typeof(ushort) ||
        typeof(T) == typeof(int) || typeof(T) == typeof(uint) ||
        typeof(T) == typeof(long) || typeof(T) == typeof(ulong) ||
        typeof(T) == typeof(nint) || typeof(T) == typeof(nuint) ||
        typeof(T) == typeof(uintptr) ||
        typeof(T) == typeof(float) || typeof(T) == typeof(double) ||
        typeof(T) == typeof(complex64) || typeof(T) == typeof(System.Numerics.Complex) ||
        typeof(T) == typeof(@string);
}

/// <summary>
/// reflect.DeepEqual over two equal-type spans of this sequence type, implemented by <see cref="slice{T}"/> and
/// <see cref="array{T}"/>, which know their own element type: an outer sequence knows only that its element is one of
/// them. Internal, so it adds no public surface.
/// </summary>
/// <remarks>
/// <para>
/// ⚠ NATIVE AOT: the parameters must not name <see cref="IArray{T}"/>, or any other generic interface, over the OUTER
/// sequence type. With <c>ElementsEqual(IArray&lt;slice&lt;E&gt;&gt;, IArray&lt;slice&lt;E&gt;&gt;, out bool)</c> on
/// slice&lt;E&gt; (and the array twin), every sequence type X the program held made the compiler build
/// IArray&lt;slice&lt;X&gt;&gt; and IArray&lt;array&lt;X&gt;&gt;, whose default ReflectContentEqual reaches this interface
/// again one layer deeper: two new types per layer, until ILC's scanner failed with an OverflowException in
/// LockFreeReaderHashtable.Expand on types eight sequence layers deep (i9, win-x64, c311a50961, COORD
/// 20261209T220158Z; out of memory in ILC on a 15 GB linux-x64 box). Spans of the outer element name no new generic type.
/// </para>
/// <para>
/// The span form costs size: for every slice and array type the program holds, the image carries a ReadOnlySpan
/// ToString, a boxed ReadOnlySpan type and a compiler thunk, about 245 KB of a 469 KB increase on i9's win-x64 control
/// (mstat attribution, COORD 20261209T191918Z). A smaller form must keep the constraint above.
/// </para>
/// </remarks>
internal interface IGoNestedSpanEquality<T>
{
    /// <summary>
    /// The answer, or null when this sequence's element is not a <see cref="GoContentEquality{T}.IsScalar"/> kind.
    /// </summary>
    bool? SpanEqual(ReadOnlySpan<T> x, ReadOnlySpan<T> y);
}

// An element type's IGoNestedSpanEquality, read once per element type from a boxed default value, so no call boxes.
// Null for every element type that does not implement it.
internal static class NestedElements<T>
{
    internal static readonly IGoNestedSpanEquality<T>? Equality = default(T) as IGoNestedSpanEquality<T>;
}
