// GoContentEquality.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// reflect.DeepEqual's span arms (src/core/reflect/deepequal_impl.cs, tryScalarSliceEqual and tryNestedSequenceEqual):
// a slice of one scalar element kind, and one level down, a sequence whose element is a raw slice<E> or array<E> of
// one, compared by content without a reflect.Value per element. Kept in this file, as parts of the partial types they
// extend, so the long files those types live in keep their line numbers.

public partial interface IGoReflectSequence
{
    /// <summary>
    /// reflect.DeepEqual over this sequence and <paramref name="other"/>, a sequence of the same Go type whose length,
    /// nil-ness and backing the caller has already compared, decided by content alone: true or false when the elements
    /// are of a scalar kind (or, with <paramref name="elementsAreSequences"/>, are raw slices or arrays of one), and null
    /// for any other element type, which DeepEqual then walks.
    /// </summary>
    /// <remarks>
    /// A default member, so an implementer outside golib keeps compiling and answers null, the walk it always had.
    /// <see cref="IArray{T}"/> answers for every array, slice and named wrapper.
    /// </remarks>
    bool? ReflectContentEqual(object other, bool elementsAreSequences) => null;
}

public partial interface IArray<T>
{
    // Decided here, on the value's own type, so Native AOT has code for every sequence type the program holds and roots
    // no other (see GoContentEquality). A null leaves the decision to DeepEqual's walk.
    bool? IGoReflectSequence.ReflectContentEqual(object other, bool elementsAreSequences)
    {
        if (other is not IArray<T> that)
            return null;

        if (elementsAreSequences)
            return NestedElements<T>.Equality?.SpanEqual(ToSpan(), that.ToSpan());

        return GoContentEquality<T>.IsScalar ? ArrayElementEquality<T>.Equal(ToSpan(), that.ToSpan()) : null;
    }
}

public readonly partial struct slice<T> : IGoNestedSpanEquality<slice<T>>
{
    // DeepEqual over spans whose element is this slice type (a [][]E or an [N][]E), each pair decided as DeepEqual decides
    // two slices: nil-ness, then length, then the same initial entry of the same backing (&x[0] == &y[0], which Go takes
    // before reading any content, so a shared []float64{NaN} is equal to itself), then content. Null unless E is a
    // scalar kind.
    bool? IGoNestedSpanEquality<slice<T>>.SpanEqual(ReadOnlySpan<slice<T>> x, ReadOnlySpan<slice<T>> y)
    {
        if (!GoContentEquality<T>.IsScalar)
            return null;

        if (x.Length != y.Length)
            return false;

        for (int i = 0; i < x.Length; i++)
        {
            if (x[i].IsNil != y[i].IsNil || x[i].Length != y[i].Length)
                return false;

            ReadOnlySpan<T> xs = x[i].ToSpan();
            ReadOnlySpan<T> ys = y[i].ToSpan();

            if (xs.IsEmpty || Unsafe.AreSame(ref MemoryMarshal.GetReference(xs), ref MemoryMarshal.GetReference(ys)))
                continue;

            if (!ArrayElementEquality<T>.Equal(xs, ys))
                return false;
        }

        return true;
    }
}

public readonly partial struct array<T> : IGoNestedSpanEquality<array<T>>
{
    // DeepEqual over spans whose element is this array type (a [][N]E or an [M][N]E): Go's Array arm has no nil and no
    // identity shortcut, so each pair is decided by content alone. Null unless E is a scalar kind.
    bool? IGoNestedSpanEquality<array<T>>.SpanEqual(ReadOnlySpan<array<T>> x, ReadOnlySpan<array<T>> y)
    {
        if (!GoContentEquality<T>.IsScalar)
            return null;

        if (x.Length != y.Length)
            return false;

        for (int i = 0; i < x.Length; i++)
        {
            if (!ArrayElementEquality<T>.Equal(x[i].ToSpan(), y[i].ToSpan()))
                return false;
        }

        return true;
    }
}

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
