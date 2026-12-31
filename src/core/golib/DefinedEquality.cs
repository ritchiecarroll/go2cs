// DefinedEquality.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// Go's <c>==</c>, and a hash that agrees with it, for a defined string, bool or channel type (<c>type Name string</c>),
/// and for a channel itself. go2cs-gen writes an <c>==</c> for such a type and no <c>Equals</c> or <c>GetHashCode</c>, so
/// .NET's own answered for a map's keys, an array's elements and a struct's fields: right, and by reflection, at ten times
/// the cost of a plain string.
/// </summary>
/// <remarks>
/// <para>
/// The type is a struct of one field, so its value is read in place as the string, bool or channel it holds, and no type
/// gets a member for it. A type that declares its own <see cref="IEquatable{T}"/> keeps it: the numbers, pointers and
/// structs that go2cs-gen writes do, and a hand-written type may.
/// </para>
/// <para>
/// golib asks this of every type it compares, some hundreds in a program, so a Native AOT program pays for each word here
/// once for each of them. Hence methods and no generic class, no static field, and one interface to ask for.
/// The compilers know the answers as they compile, and no question makes a box.
/// </para>
/// </remarks>
internal static class DefinedEquality
{
    /// <summary>Whether this class compares and hashes <typeparamref name="T"/>.</summary>
    // Of the defined basic types (IGoBasicValue) the numeric ones have their own equality; a string and a bool are told
    // apart by size. A channel's fields are references whatever its element is. A defined channel type that keeps its value
    // in another form (GoTwin.Chan) has another size, and .NET's equality.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool Applies<T>() =>
        typeof(T).IsValueType &&
        (typeof(IGoBasicValue).IsAssignableFrom(typeof(T)) && (Unsafe.SizeOf<T>() == Unsafe.SizeOf<@string>() || Unsafe.SizeOf<T>() == 1) ||
         typeof(IChannel).IsAssignableFrom(typeof(T)) && Unsafe.SizeOf<T>() == Unsafe.SizeOf<channel<byte>>()) &&
        !typeof(IEquatable<T>).IsAssignableFrom(typeof(T));

    /// <summary>Go's <c>==</c> on two values of a type for which <see cref="Applies{T}"/> is true.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool Equal<T>(T left, T right)
    {
        if (Unsafe.SizeOf<T>() == 1)
            return Unsafe.As<T, byte>(ref left) == Unsafe.As<T, byte>(ref right);

        if (typeof(IGoBasicValue).IsAssignableFrom(typeof(T)))
            return Unsafe.As<T, @string>(ref left).Equals(Unsafe.As<T, @string>(ref right));

        // Only which channel it is counts, and that is asked the same way for every element type.
        return Unsafe.As<T, channel<byte>>(ref left) == Unsafe.As<T, channel<byte>>(ref right);
    }

    /// <summary>The hash of a value of a type for which <see cref="Applies{T}"/> is true.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static int Hash<T>(T value)
    {
        if (Unsafe.SizeOf<T>() == 1)
            return Unsafe.As<T, byte>(ref value);

        if (typeof(IGoBasicValue).IsAssignableFrom(typeof(T)))
            return Unsafe.As<T, @string>(ref value).GetHashCode();

        return Unsafe.As<T, channel<byte>>(ref value).GetHashCode();
    }
}

/// <summary>The comparer of a map whose key is of a type that <see cref="DefinedEquality"/> compares.</summary>
internal sealed class DefinedKeyComparer<T> : IEqualityComparer<T>
{
    public bool Equals(T? left, T? right) => DefinedEquality.Equal(left!, right!);

    public int GetHashCode(T value) => DefinedEquality.Hash(value);
}
