// ArrayElementEquality.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Numerics;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// Go's <c>==</c> on two arrays of one element type: equal lengths and every element pair equal under the element
/// type's own <c>==</c>. A float or complex element follows IEEE (NaN is unequal to itself, +0 equals -0), an
/// interface element follows Go's interface <c>==</c> (<see cref="builtin.AreEqual(object?, object?)"/>, which panics
/// for an uncomparable dynamic type as Go does), and a pointer element holds its two nils equal
/// (<see cref="PointerNilIdentity{T}"/>). Every other element type compares with its own equality: a generated
/// struct's or named type's, which is Go's, and a nested array's, which is this one.
/// </summary>
/// <remarks>
/// <para>
/// This replaces .NET's <c>IStructuralEquatable</c> for <see cref="array{T}"/>'s equality, which was wrong twice for Go:
/// it answers true at once when both sides are one backing array, before looking at any element, so <c>a == a</c> held
/// for an array holding a NaN; and it compared a float element with <c>double.Equals</c>, which reports NaN equal to
/// NaN. Map keys inherit the fix: a map keyed by an array (or by a struct holding one) finds a key through this
/// equality, so a key holding a NaN is never found again and each assignment adds an entry, as in Go.
/// </para>
/// <para>
/// The rule is chosen once per element type (JIT-time constants for a value type). An element type with no float,
/// complex, interface or pointer rule of its own keeps .NET's span comparison, which compares bitwise-equatable
/// elements (integers, bool, char) vectorized: an array of those pays nothing for the float rules.
/// </para>
/// </remarks>
internal static class ArrayElementEquality<T>
{
    private static readonly bool s_interface = typeof(T).IsInterface || typeof(T) == typeof(object);

    // An element whose equality is its bits: the integer kinds, bool and char. A float is not one (+0 equals -0,
    // and NaN is not equal to itself), and neither is a struct (padding, and fields with their own rules).
    private static readonly bool s_bitwise =
        typeof(T) == typeof(byte) || typeof(T) == typeof(sbyte) || typeof(T) == typeof(short) || typeof(T) == typeof(ushort) ||
        typeof(T) == typeof(int) || typeof(T) == typeof(uint) || typeof(T) == typeof(long) || typeof(T) == typeof(ulong) ||
        typeof(T) == typeof(nint) || typeof(T) == typeof(nuint) || typeof(T) == typeof(char) || typeof(T) == typeof(bool);

    /// <summary>
    /// The hash of an array's elements, consistent with <see cref="Equal"/>: every element, so keys that differ anywhere
    /// spread (.NET's IStructuralEquatable hashed only the last eight elements, boxing each, so a <c>map[[16]byte]V</c>
    /// whose keys differ early held one chain). Integer, bool and char elements hash as one run of bytes; a pointer
    /// element hashes its two nils alike; an interface element hashes its unwrapped dynamic value and refuses one Go
    /// cannot hash, as Go's map does ("hash of unhashable type []int"); any other element hashes with its own hash.
    /// </summary>
    internal static int Hash(ReadOnlySpan<T> span)
    {
        System.HashCode hash = default;

        if (s_bitwise)
        {
            hash.AddBytes(MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, byte>(ref MemoryMarshal.GetReference(span)), span.Length * Unsafe.SizeOf<T>()));
            return hash.ToHashCode();
        }

        if (PointerNilIdentity<T>.IsPointerType)
        {
            foreach (T element in span)
                hash.Add(PointerNilIdentity<T>.IsNil(element) ? 0 : EqualityComparer<T>.Default.GetHashCode(element!));

            return hash.ToHashCode();
        }

        if (s_interface)
        {
            foreach (T element in span)
                hash.Add(GoEqualityComparer.InterfacePartHash(element));

            return hash.ToHashCode();
        }

        // HashCode.Of is the element's own hash, but for a NaN.
        foreach (T element in span)
            hash.Add(go.golib.HashCode.Of(element));

        return hash.ToHashCode();
    }

    internal static bool Equal(ReadOnlySpan<T> left, ReadOnlySpan<T> right)
    {
        if (left.Length != right.Length)
            return false;

        if (typeof(T) == typeof(double))
            return ArrayElementEquality.EqualFloat64(Reinterpret<double>(left), Reinterpret<double>(right));

        if (typeof(T) == typeof(float))
            return ArrayElementEquality.EqualFloat32(Reinterpret<float>(left), Reinterpret<float>(right));

        if (typeof(T) == typeof(Complex))
            return ArrayElementEquality.EqualComplex128(Reinterpret<Complex>(left), Reinterpret<Complex>(right));

        if (typeof(T) == typeof(complex64))
            return ArrayElementEquality.EqualComplex64(Reinterpret<complex64>(left), Reinterpret<complex64>(right));

        if (PointerNilIdentity<T>.IsPointerType)
        {
            for (int i = 0; i < left.Length; i++)
            {
                bool leftNil = PointerNilIdentity<T>.IsNil(left[i]), rightNil = PointerNilIdentity<T>.IsNil(right[i]);

                if (leftNil || rightNil ? !(leftNil && rightNil) : !EqualityComparer<T>.Default.Equals(left[i], right[i]))
                    return false;
            }

            return true;
        }

        if (s_interface)
        {
            for (int i = 0; i < left.Length; i++)
            {
                if (!ArrayElementEquality.InterfaceEqual(left[i], right[i]))
                    return false;
            }

            return true;
        }

        if (DefinedEquality.Applies<T>())
        {
            for (int i = 0; i < left.Length; i++)
            {
                if (!DefinedEquality.Equal(left[i], right[i]))
                    return false;
            }

            return true;
        }

        return left.SequenceEqual(right);
    }

    // The span's elements as the type they are: T is that type here, checked by the caller's typeof test.
    private static ReadOnlySpan<TElement> Reinterpret<TElement>(ReadOnlySpan<T> span) =>
        MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, TElement>(ref MemoryMarshal.GetReference(span)), span.Length);
}

/// <summary>
/// The loops of <see cref="ArrayElementEquality{T}"/> over one known element type, here so that each is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class ArrayElementEquality
{
    // Go's interface == on two elements. The dynamic types Go code holds most (int, int32, int64, bool, string) are
    // never an adapter and never NaN, so a pair of one of them compares directly; every other pair, a mixed one
    // included, takes builtin.AreEqual's full rule (adapters, the dynamic-type match, the uncomparable-type panic).
    internal static bool InterfaceEqual(object? left, object? right) => (left, right) switch
    {
        (nint x, nint y) => x == y,
        (@string x, @string y) => x == y,
        (int x, int y) => x == y,
        (long x, long y) => x == y,
        (bool x, bool y) => x == y,
        _ => builtin.AreEqual(left, right)
    };

    internal static bool EqualFloat64(ReadOnlySpan<double> left, ReadOnlySpan<double> right)
    {
        for (int i = 0; i < left.Length; i++)
        {
            if (left[i] != right[i])
                return false;
        }

        return true;
    }

    internal static bool EqualFloat32(ReadOnlySpan<float> left, ReadOnlySpan<float> right)
    {
        for (int i = 0; i < left.Length; i++)
        {
            if (left[i] != right[i])
                return false;
        }

        return true;
    }

    internal static bool EqualComplex128(ReadOnlySpan<Complex> left, ReadOnlySpan<Complex> right)
    {
        for (int i = 0; i < left.Length; i++)
        {
            if (left[i] != right[i])
                return false;
        }

        return true;
    }

    internal static bool EqualComplex64(ReadOnlySpan<complex64> left, ReadOnlySpan<complex64> right)
    {
        for (int i = 0; i < left.Length; i++)
        {
            if (left[i] != right[i])
                return false;
        }

        return true;
    }
}
