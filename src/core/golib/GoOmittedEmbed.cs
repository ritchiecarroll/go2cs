// GoOmittedEmbed.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// go2cs-gen's test for an omitted value-embed argument. It lives here, not on <c>builtin</c>, because no converted
/// file names it: the generator writes the call fully qualified, so <c>using static go.builtin</c> need not bring it
/// into scope.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoOmittedEmbed
{
    /// <summary>
    /// Whether every byte of <paramref name="value"/> is zero, that is, whether it is C#'s <c>default</c> of
    /// <typeparamref name="T"/>, every reference null.
    /// </summary>
    /// <typeparam name="T">A converted struct.</typeparam>
    /// <param name="value">The value an argument brought.</param>
    /// <returns><c>true</c> when <paramref name="value"/> is <c>default(T)</c>.</returns>
    /// <remarks>
    /// <para>
    /// go2cs-gen's field-wise struct constructor asks this of a VALUE EMBED's argument. A keyed composite literal that
    /// leaves the embed out (Go's <c>embeds{N: 1}</c>) calls the constructor without that argument, which arrives as
    /// <c>default(T)</c>, and for an embed holding a fixed-size array at any depth that is not Go's zero value: the
    /// array has no backing, so it reads length 0 and its first index panics. A constructed value of such a type always
    /// holds a non-null reference (the array's backing), so an all-zero value is one nobody constructed, and the
    /// constructor builds Go's zero in its place, as its NilType and parameterless forms do. An embed whose Go zero
    /// value is all zero bytes is unchanged by that: rebuilding it gives the same bytes.
    /// </para>
    /// <para>
    /// It asks the same of a field that a type parameter's constraint makes an array (<c>[T ~[4]byte]</c>), whose
    /// <typeparamref name="T"/> C# does not know to be a struct.
    /// </para>
    /// <para>
    /// The parameter stays a plain <typeparamref name="T"/>, where a nullable one would tell an omitted argument
    /// apart by type: changing a public constructor's parameter type is a binary break for every compiled caller.
    /// </para>
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static bool IsDefaultValue<T>(in T value) =>
        MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, byte>(ref Unsafe.AsRef(in value)), Unsafe.SizeOf<T>()).IndexOfAnyExcept((byte)0) < 0;
}
