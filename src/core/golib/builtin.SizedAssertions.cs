// builtin.SizedAssertions.cs - Gbtc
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

// Type assertion to a type that holds an unnamed ARRAY: `x.([4]int)`, `b, ok := x.([][16]byte)` and `case [][3]int:`,
// emitted as `x._<array<nint>>(4)`, `x._<slice<array<byte>>>(ᐧ, 16)` and `ᴛ._<slice<array<nint>>>(out var v, 3)`.
//
// A Go array's length is part of its type, and array<T> carries it as a constructor argument, so the C# type test alone
// matched any length. These forms take the asserted type's lengths, outermost first along its element chain, and the
// lengths of the map key that chain reaches as `keyDims`. GoReflect.AssertedDims.cs decides whether the value agrees.
//
// A failed assertion leaves the zero value of the asserted type, which for an array is one of that length.
//
// The asserted type is a golib container or pointer, never an interface, a func or the string, so of TryTypeAssert's
// tiers only the exact type test applies, after the adapters are unwrapped. An assertion to a type parameter passes its
// companion's lengths (`x._<T>(ᐧ, Tᴀ.Dims)`), which are none for an argument that is no array: that is the plain assert.
public static partial class builtin
{
    /// <summary>
    /// Type asserts <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, params ReadOnlySpan<nint> dims) =>
        dims.IsEmpty && AssertHit(target, out T hit) ? hit :
        SizedAssert(target, default, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), null);

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as
    /// <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>; a failure names that source type.
    /// </summary>
    /// <typeparam name="TSource">Static interface type of <paramref name="target"/>.</typeparam>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<TSource, [DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this TSource target, params ReadOnlySpan<nint> dims) =>
        SizedAssert(target, default, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), null);

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns>Tuple of the value, or the zero value of the asserted length, and success boolean.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static (T, bool) _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, bool _, params ReadOnlySpan<nint> dims) =>
        dims.IsEmpty ? UnsizedAssert(target, out T value) ? (value, true) : (value, false) : target._<T>(_, default, dims);

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="value">The value, if successful; otherwise the zero value of the asserted length.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><c>true</c> if type assertion was successful; otherwise, <c>false</c>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static bool _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, out T value, params ReadOnlySpan<nint> dims) =>
        dims.IsEmpty ? UnsizedAssert(target, out value) : target._<T>(out value, default, dims);

    /// <summary>
    /// Type asserts <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="keyDims">The asserted type's map key array lengths.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, ReadOnlySpan<nint> keyDims, params ReadOnlySpan<nint> dims) =>
        SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as
    /// <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>; a failure names that source type.
    /// </summary>
    /// <typeparam name="TSource">Static interface type of <paramref name="target"/>.</typeparam>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="keyDims">The asserted type's map key array lengths.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<TSource, [DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this TSource target, ReadOnlySpan<nint> keyDims, params ReadOnlySpan<nint> dims) =>
        SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <param name="keyDims">The asserted type's map key array lengths.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns>Tuple of the value, or the zero value of the asserted length, and success boolean.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static (T, bool) _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, bool _, ReadOnlySpan<nint> keyDims, params ReadOnlySpan<nint> dims) =>
        SizedAssert(target, keyDims, dims, out T value) ? (value, true) : (SizedZero<T>(dims), false);

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> as <typeparamref name="T"/>, whose Go array lengths are <paramref name="dims"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="value">The value, if successful; otherwise the zero value of the asserted length.</param>
    /// <param name="keyDims">The asserted type's map key array lengths.</param>
    /// <param name="dims">The asserted type's array lengths, outermost first.</param>
    /// <returns><c>true</c> if type assertion was successful; otherwise, <c>false</c>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static bool _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, out T value, ReadOnlySpan<nint> keyDims, params ReadOnlySpan<nint> dims)
    {
        if (SizedAssert(target, keyDims, dims, out value))
            return true;

        value = SizedZero<T>(dims);
        return false;
    }

    // The assertion of generic code, `x._<T>(ᐧ, [])`: no lengths are given, which the compiler sees where the call is written, so
    // it answers in place, as the plain forms do. A value that reflect built over a defined interface type is no T and refuses.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static bool UnsizedAssert<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(object? target, out T value)
    {
        if (AssertHit(target, out value) || TryTypeAssert(target, out value))
            return true;

        value = GoZeroUnchecked<T>();
        return false;
    }

    private static bool SizedAssert<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(object? target, ReadOnlySpan<nint> keyDims, ReadOnlySpan<nint> dims, out T value)
    {
        // A type parameter's companion states no lengths when its argument is no array.
        if (dims.Length == 0 && keyDims.Length == 0)
            return AssertHit(target, out value) || TryTypeAssert(target, out value);

        while (target is IInterfaceAdapter { Value: { } inner })
            target = inner;

        target = NamedTypeValue.Taken(target);

        // A value of a type that reflect built over a defined interface type (TryTypeAssert).
        if (target is NamedTypeValue named)
        {
            value = default!;

            return named.Refuted is null && SizedAssert(named.Value, keyDims, dims, out value) ? throw named.Undecided() : false;
        }

        // An array no site sized (a receive from a closed `chan [3]int`, the T of a generic body) has no length to
        // compare, and it is the zero value: it agrees, and takes the asserted length here.
        if (target is T && target is IUnsizedArray { IsUnsized: true })
        {
            value = SizedZero<T>(dims);
            return true;
        }

        // One array of plain elements, the common case, is its own answer.
        if (target is T typed && (target is IArray array and not ISlice && dims.Length == 1 && keyDims.Length == 0
                ? array.Length == dims[0]
                : GoReflect.AssertedDimsAgree(target, dims, keyDims)))
        {
            value = AssertedCopy(typed);
            return true;
        }

        if (target is not null && AssertFacts<T>.HoldsAnonymous && GoReflect.AssertedDimsAgree(target, dims, keyDims))
            GoReflect.PanicOnOtherLift(target.GetType(), typeof(T));

        value = default!;
        return false;
    }

    // Only an array's zero has a length; any other asserted type's zero is a nil slice, pointer, map or channel.
    private static T SizedZero<T>(ReadOnlySpan<nint> dims) =>
        dims.Length > 0 && typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>)
            ? (T)GoReflect.MakeSizedArray(typeof(T), dims.ToArray(), 0)
            : GoZeroUnchecked<T>();
}
