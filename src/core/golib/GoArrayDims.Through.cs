// GoArrayDims.Through.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

/// <summary>
/// The companion of a slice, pointer or channel type over a type whose companion is <typeparamref name="TDims"/>: it is not an
/// array, and the lengths on its chain are the element's. A generic function supplies it for <c>[]T</c>, <c>*T</c> and <c>chan T</c>.
/// </summary>
/// <typeparam name="TDims">The element's companion.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct ᴀelem<TDims> : IGoArrayDims where TDims : IGoArrayDims
{
    /// <inheritdoc/>
    public static nint[] Dims => [];

    /// <inheritdoc/>
    public static nint[] ChainDims => TDims.ChainDims is { Length: > 0 } chain ? chain : TDims.Dims;

    /// <inheritdoc/>
    public static nint[] KeyDims => TDims.KeyDims;
}

/// <summary>
/// <see cref="ᴀelem{TDims}"/> for a map type, <c>map[K]T</c>: the first map on its chain is itself, so the value's own key
/// lengths have no place.
/// </summary>
/// <typeparam name="TDims">The value type's companion.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct ᴀvalue<TDims> : IGoArrayDims where TDims : IGoArrayDims
{
    /// <inheritdoc/>
    public static nint[] Dims => [];

    /// <inheritdoc/>
    public static nint[] ChainDims => ᴀelem<TDims>.ChainDims;
}
