// GoInterfaceConversion.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;

namespace go.golib;

/// <summary>
/// Converts an interface value to another interface where a type parameter of the enclosing function is part of the pair, so
/// that no generated adapter can name it.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoInterfaceConversion
{
    /// <summary>
    /// The Go interface value <paramref name="value"/>, whose Go type has every method of <typeparamref name="TTarget"/>, as a
    /// <typeparamref name="TTarget"/>: the dynamic value is found and converted as a type assertion does it, and a nil interface
    /// stays nil.
    /// </summary>
    public static TTarget? As<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] TTarget>(object? value) where TTarget : class =>
        builtin.AdaptInterface(value, static source => source._<TTarget>());
}
