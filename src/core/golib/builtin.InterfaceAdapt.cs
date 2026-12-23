// builtin.InterfaceAdapt.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// A Go conversion between two interfaces whose C# declarations do not inherit one another (`var l Reader1 = r` where
// Reader1 has io.Reader's methods without embedding it) is emitted through the generated `SᴠT` adapter, as
// `SᴠT.ᐧFrom(r)`, which lands here. Two Go rules the adapter's constructor alone broke:
//
//  - a nil interface converts to a nil interface. `new SᴠT(null)` was a non-nil adapter around nothing, so `l == nil`
//    read false where Go reads true. Only a C# null is nil here: a nil *T held in the source is a non-nil interface in
//    Go, its C# carrier is a non-null box, and it is adapted like any other value.
//  - the dynamic value is unchanged by the conversion, so converting back must find it. A plain cast of the adapter to
//    the original interface threw InvalidCastException, and wrapping again nested one adapter per hop.
//
// The walk is LEVEL BY LEVEL, outermost first, and returns the first value that already is a TTarget: an adapter chain
// can hold a level that is the target while the level under it is not (a func value's `FᴠHandler` value adapter IS the
// http.Handler; the delegate it wraps is not), so stopping only at the innermost value would lose it. Only interface
// adapters are walked; a value adapter is a Go dynamic value in its own right, and a shell over a nil func (a null
// Value) ends the walk at the shell.
public static partial class builtin
{
    /// <summary>
    /// Converts the Go interface value <paramref name="value"/> to the interface <typeparamref name="TTarget"/>, which
    /// its C# type does not inherit: nil stays nil, a level of its adapter chain that already is a
    /// <typeparamref name="TTarget"/> is returned as it is, and anything else is wrapped by <paramref name="adapt"/>.
    /// </summary>
    /// <typeparam name="TSource">Static interface type of <paramref name="value"/>.</typeparam>
    /// <typeparam name="TTarget">Target interface type.</typeparam>
    /// <param name="value">Source interface value.</param>
    /// <param name="adapt">Creates the adapter for a value no level of which is a <typeparamref name="TTarget"/>.</param>
    /// <returns><paramref name="value"/> as a <typeparamref name="TTarget"/>, or <c>null</c> for a nil interface.</returns>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static TTarget? AdaptInterface<TSource, TTarget>(TSource? value, Func<TSource, TTarget> adapt) where TTarget : class
    {
        if (value is null)
            return null;

        object level = value;

        while (true)
        {
            if (level is TTarget target)
                return target;

            if (level is IInterfaceAdapter { Value: { } inner })
                level = inner;
            else
                return adapt(value);
        }
    }

    /// <summary>
    /// Converts the Go interface value <paramref name="value"/> to the interface <typeparamref name="TTarget"/> where no
    /// generated adapter can name the pair, since a type parameter of the enclosing function is part of it: nil stays
    /// nil, and the dynamic value is found and converted as a type assertion does it.
    /// </summary>
    /// <typeparam name="TTarget">Target interface type.</typeparam>
    /// <param name="value">Source interface value, whose Go type has every method of <typeparamref name="TTarget"/>.</param>
    /// <returns><paramref name="value"/> as a <typeparamref name="TTarget"/>, or <c>null</c> for a nil interface.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static TTarget? ConvertInterface<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] TTarget>(object? value) where TTarget : class
    {
        return AdaptInterface(value, static source => source._<TTarget>());
    }

    /// <summary>
    /// Returns the interface value <paramref name="value"/>, or panics when it is nil, as Go does where a method is
    /// selected from it. The converter emits it where nothing else reads the interface at that point: the receiver a
    /// <c>defer</c> or <c>go</c> statement keeps for its lambda, and a method value whose result is discarded.
    /// </summary>
    /// <typeparam name="T">Interface type.</typeparam>
    /// <param name="value">Interface value.</param>
    /// <returns><paramref name="value"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    // No class constraint: the binary-compatibility guard pairs this overload with nonnil(ref T), which has none (CP0021).
    public static T nonnil<T>(T value)
    {
        return value is null ? throw RuntimeErrorPanic.NilPointerDereference() : value;
    }
}
