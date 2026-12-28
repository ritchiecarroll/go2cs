// builtin.GenericDivisionAssign.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System.ComponentModel;
using System.Numerics;
using System.Runtime.CompilerServices;

namespace go;

// Go's compound `x /= b` and `x %= b` on a type parameter's target that is evaluated once, over quo<T> and rem<T>. The
// target is an ordinary ref argument: a `ref this` receiver, which the twins of the concrete types have, needs a struct
// constraint on T. A map element has no ref, so its twins take the map and the key.
public static partial class builtin
{
    /// <summary>Go's <c>x /= b</c> on a type parameter's target evaluated once; see <see cref="quo{T}(T, T)"/>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static void QuoAssign<T>(ref T x, T b) where T : IDivisionOperators<T, T, T> => x = quo(x, b);

    /// <summary>Go's <c>x %= b</c> on a type parameter's target evaluated once; see <see cref="rem{T}(T, T)"/>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static void RemAssign<T>(ref T x, T b) where T : IModulusOperators<T, T, T> => x = rem(x, b);

    /// <summary>Go's <c>m[key] /= b</c> on a type parameter's value with the key evaluated once; see <see cref="quo{T}(T, T)"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static void QuoAssign<TKey, T>(this IMap<TKey, T> m, TKey key, T b) where TKey : notnull where T : IDivisionOperators<T, T, T> => m[key] = quo(m[key], b);

    /// <summary>Go's <c>m[key] %= b</c> on a type parameter's value with the key evaluated once; see <see cref="rem{T}(T, T)"/>.</summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static void RemAssign<TKey, T>(this IMap<TKey, T> m, TKey key, T b) where TKey : notnull where T : IModulusOperators<T, T, T> => m[key] = rem(m[key], b);
}
