// ReflectContentEqual.cs - Gbtc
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
// extend, so the long files those types live in keep their line numbers. The helpers are in GoContentEquality.cs.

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
        {
            IGoNestedEquality<T>? nested = NestedElements<T>.Equality;

            if (nested is null)
                return null;

            bool equal = nested.ElementsEqual(this, that, out bool answered);
            return answered ? equal : null;
        }

        return GoContentEquality<T>.IsScalar ? ArrayElementEquality<T>.Equal(ToSpan(), that.ToSpan()) : null;
    }
}

public readonly partial struct slice<T> : IGoNestedEquality<slice<T>>
{
    // DeepEqual over spans whose element is this slice type (a [][]E or an [N][]E), each pair decided as DeepEqual decides
    // two slices: nil-ness, then length, then the same initial entry of the same backing (&x[0] == &y[0], which Go takes
    // before reading any content, so a shared []float64{NaN} is equal to itself), then content. Null unless E is a
    // scalar kind.
    bool IGoNestedEquality<slice<T>>.ElementsEqual(IArray<slice<T>> outerX, IArray<slice<T>> outerY, out bool answered)
    {
        answered = GoContentEquality<T>.IsScalar;

        if (!answered)
            return false;

        ReadOnlySpan<slice<T>> x = outerX.ToSpan();
        ReadOnlySpan<slice<T>> y = outerY.ToSpan();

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

public readonly partial struct array<T> : IGoNestedEquality<array<T>>
{
    // DeepEqual over spans whose element is this array type (a [][N]E or an [M][N]E): Go's Array arm has no nil and no
    // identity shortcut, so each pair is decided by content alone. Null unless E is a scalar kind.
    bool IGoNestedEquality<array<T>>.ElementsEqual(IArray<array<T>> outerX, IArray<array<T>> outerY, out bool answered)
    {
        answered = GoContentEquality<T>.IsScalar;

        if (!answered)
            return false;

        ReadOnlySpan<array<T>> x = outerX.ToSpan();
        ReadOnlySpan<array<T>> y = outerY.ToSpan();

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
