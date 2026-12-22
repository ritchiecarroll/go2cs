// GoTypeArgZero.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// The Go zero value of a type known only through a type parameter, where <c>default</c> is not it: a converted struct
/// that holds a fixed-size array (or a directional channel) at any depth.
/// </summary>
/// <remarks>
/// <para>
/// The converter writes a concrete element's zero into the code (<c>new slice&lt;S&gt;(n, () =&gt; new())</c>). In
/// <c>func zeros[T any](n int) []T { return make([]T, n) }</c> it cannot: whether <c>default(T)</c> is Go's zero depends
/// on the type argument. So golib asks per closed T, where it fills storage (<c>make</c>, an array's elements, the
/// elements a literal leaves out), and so does the parameterless constructor go2cs-gen writes for a generic struct that
/// holds its type parameter by value.
/// </para>
/// <para>
/// The constructor that takes the fields does not ask: whatever it adds to a field's store, a branch that folds away
/// included, left a copy of a string field in the code (28 to 59 bytes, 2.2 to 7.2 ns a literal). The converter writes the
/// zero into the literal that leaves such a field out instead (omittedFieldZero.go), as <see cref="Of{T}"/>.
/// </para>
/// <para>
/// A bare <see cref="array{T}"/> stays as it was: its length is not in its C# type, so nothing here can build it.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoTypeArgZero
{
    /// <summary>
    /// Whether <typeparamref name="T"/>'s zero value must be built. The first three tests are intrinsics that the JIT and
    /// Native AOT fold, so only a value type that holds references, and is not a string, reads the static: a type whose
    /// zero must be built always holds a reference, its array's storage.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool IsBuilt<T>() =>
        RuntimeHelpers.IsReferenceOrContainsReferences<T>() && typeof(T).IsValueType && typeof(T) != typeof(@string) &&
        builtin.ZeroIsConstructed<T>();

    /// <summary>The zero value of a struct's field whose type names a type parameter.</summary>
    /// <typeparam name="T">The field's type.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="T"/>, short for a bare array.</returns>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T Of<T>() => IsBuilt<T>() ? builtin.GoZeroUnchecked<T>() : default!;

    /// <summary>
    /// Builds the zero value of every element nothing was stored into, each with storage of its own: all of a new
    /// backing, or the elements a literal left out. Ask <see cref="IsBuilt{T}"/> first.
    /// </summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static void Fill<T>(Span<T> elements)
    {
        for (int i = 0; i < elements.Length; i++)
        {
            if (GoElementCopy.IsUnwritten(ref elements[i]))
                elements[i] = builtin.GoZeroUnchecked<T>();
        }
    }
}

/// <summary>
/// Above zero while this thread receives for a caller that shows the program no zero value (<c>ChanCore.RecvUnseen</c>).
/// </summary>
internal static class UnseenZero
{
    // Raised and lowered in a try/finally around one receive, which may park: the goroutine keeps the thread while it does.
    [ThreadStatic] internal static int Depth;
}
