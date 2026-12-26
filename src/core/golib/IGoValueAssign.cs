// IGoValueAssign.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// Go's whole assignment INTO an existing location, for a value that owns array storage: an
/// <see cref="array{T}"/>, a generated named-array wrapper, or a generated
/// <see cref="GoValueCloneAttribute"/> struct.
/// </summary>
/// <remarks>
/// <para>
/// In Go an array variable IS its storage, so <c>a = b</c> copies <c>b</c>'s elements into it, and a
/// slice, an element pointer or an address taken from <c>a</c> beforehand still names <c>a</c>
/// afterwards (docs/phase4/DESIGN-array-reassign-in-place.md). The emitted array is a struct over a
/// shared backing, so the in-place copy writes that backing and leaves the struct itself in place.
/// </para>
/// <para>
/// This member is for a caller that holds the value only as <typeparamref name="TSelf"/>: the
/// per-element walk in <see cref="ArrayExtensions.Assign{T}(ref array{T}, in array{T})"/>, where a
/// generic element cannot take a <c>ref this</c> call, and reflect's store through a pointer box.
/// The cast to this interface boxes a COPY of the receiver; the copy shares the receiver's
/// backings, so an in-place write lands, and the returned value is what the caller writes back into
/// the location. The write-back is what carries the parts that are not shared: a backing installed
/// where there was none, and a struct's by-value fields (P5's C3).
/// </para>
/// <para>
/// A new interface rather than a member of <see cref="IGoValueClone"/>: an abstract member added to
/// a published interface breaks every implementer outside this assembly (ApiCompat CP0006).
/// </para>
/// </remarks>
/// <typeparam name="TSelf">The implementing value type.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoValueAssign<TSelf>
{
    /// <summary>
    /// Copies <paramref name="source"/> into this value's own storage and returns this value, for
    /// the caller to store back into the location it came from.
    /// </summary>
    TSelf AssignedFrom(in TSelf source);

    /// <summary>
    /// Exchanges this value's elements with <paramref name="other"/>'s, each in its own storage and with no storage
    /// allocated; false where this type, or this pair, cannot, and the caller copies one value aside.
    /// </summary>
    // A default body, so an implementer compiled before it existed keeps the copy.
    bool TryExchange(in TSelf other) => false;
}

/// <summary>
/// The in-place assignment of one location, for generated code that knows the location's type only
/// as a type argument (a <see cref="GoValueCloneAttribute"/> struct's array and struct fields).
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoValueAssign
{
    /// <summary>
    /// Go's <c>dest = source</c> into <paramref name="dest"/>'s own storage. The interface constraint
    /// makes the call a constrained call on the location itself, so nothing is boxed.
    /// </summary>
    public static void Into<T>(ref T dest, in T source) where T : IGoValueAssign<T> => dest = dest.AssignedFrom(source);

    /// <summary>
    /// Go's copy of a value known only as a type argument: the value itself, or its clone where
    /// <typeparamref name="T"/> owns array storage (an array, a named array, a
    /// <see cref="GoValueCloneAttribute"/> struct). A generic struct's type-parameter field takes it, and so
    /// does a type assertion. The test is a per-T constant, so every other T pays nothing.
    /// </summary>
    public static T Copy<T>(in T value) =>
        System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() && typeof(T).IsValueType &&
        global::go.array<T>.ElementNeedsDeepCopy ? (T)((System.ICloneable)value!).Clone() : value;

    /// <summary>
    /// Go's <c>dest = source</c> for a location known only as a type argument (a generic struct's
    /// type-parameter field, and the stores of a generic body, <c>*p = v</c>, <c>s[i] = v</c>): in place where
    /// <typeparamref name="T"/> can take it, as <see cref="Into{T}"/> does, a copy of its own where it owns array
    /// storage otherwise, and a plain assignment for every other T.
    /// </summary>
    /// <remarks>The first tests are ΔCopy's (array.cs), which the JIT and Native AOT both fold: such a T pays nothing.</remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void CopyInto<T>(ref T dest, in T source)
    {
        if (!GoElementCopy.ElementOwnsStorage<T>())
            dest = source;
        else
            CopyArraysInto(ref dest, source);
    }

    /// <summary>
    /// Go's <c>a, b = b, a</c> for two locations known only as a type argument: the values trade places, and where
    /// <typeparamref name="T"/> owns array storage each location keeps its own, so that a slice or a pointer taken from
    /// one before the swap still names that one after it (<see cref="GoElementCopy.Swap{T}"/>).
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void Swap<T>(ref T a, ref T b)
    {
        if (!GoElementCopy.ElementOwnsStorage<T>())
            (a, b) = (b, a);
        else
            GoElementCopy.Swap(ref a, ref b);
    }

    private static void CopyArraysInto<T>(ref T dest, in T source) =>
        dest = global::go.array<T>.ElementAssignsInPlace ? ((IGoValueAssign<T>)dest!).AssignedFrom(source) : Copy(source);
}
