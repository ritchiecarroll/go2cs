// GoElementCopy.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// The element moves behind Go's <c>copy</c> and <c>append</c>, which copy each element's VALUE.
/// </summary>
/// <remarks>
/// <para>
/// An element that owns array storage (an <see cref="array{T}"/>, a generated named array, a
/// <see cref="GoValueCloneAttribute"/> struct: <see cref="array{T}.ElementNeedsDeepCopy"/>) is a
/// struct over storage of its own, so a span copy of the elements moves that storage along and
/// leaves two slices holding ONE inner array: after <c>copy(dst, src)</c>, <c>src[0][1] = 9</c>
/// changed <c>dst</c> too. Every other element type is a span copy here, as before: the tests are
/// per-T constants, so the JIT keeps one memmove and nothing else.
/// </para>
/// <para>
/// Two moves, as in Go. <see cref="CopyInto{T}"/> writes into storage that already holds elements
/// (<c>copy</c>, an <c>append</c> within capacity): each element is assigned in place, so a slice
/// or pointer taken from a destination element beforehand still names it afterwards.
/// <see cref="StoreInto{T}"/> is the same for elements that are copies already (append's element
/// list), and <see cref="ZeroInPlace{T}"/> for <c>clear</c>.
/// <see cref="CloneInto{T}"/> fills new storage (append's growth and its first backing): each
/// element is a copy of its own, one counted malloc per element that owns an array, where Go's
/// memmove has none.
/// </para>
/// </remarks>
internal static class GoElementCopy
{
    /// <summary>
    /// Go's <c>copy</c> of <paramref name="from"/> into <paramref name="to"/>'s existing elements,
    /// which may overlap it (Go permits overlap in copy). The lengths are equal.
    /// </summary>
    internal static void CopyInto<T>(ReadOnlySpan<T> from, Span<T> to)
    {
        if (!array<T>.ElementNeedsDeepCopy)
        {
            // A memmove, as Go's copy is: overlap transfers correctly.
            from.CopyTo(to);
            return;
        }

        // Two windows over one storage, the destination above the source (`copy(s[1:], s)`): the walk
        // runs from the top down, so no element is read after it was overwritten.
        bool topDown = from.Overlaps(to, out int offset) && offset > 0;

        if (topDown)
        {
            for (int i = from.Length - 1; i >= 0; i--)
                to[i] = CopyOf(to[i], from[i]);
        }
        else
        {
            for (int i = 0; i < from.Length; i++)
                to[i] = CopyOf(to[i], from[i]);
        }
    }

    /// <summary>
    /// Whether an element of type <typeparamref name="T"/> owns array storage, which a store into an existing slot must
    /// keep. The first three tests are intrinsics the JIT and Native AOT fold, so only a value type that holds references
    /// and is not a string reads the static (as <c>ΔCopy</c> tests it).
    /// </summary>
    // Inlined by order: left to itself, Native AOT called it on every append (int 6.7 to 7.1 ns; i9, 2026-12-22).
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool ElementOwnsStorage<T>() =>
        RuntimeHelpers.IsReferenceOrContainsReferences<T>() && typeof(T).IsValueType && typeof(T) != typeof(@string) &&
        array<T>.ElementNeedsDeepCopy;

    /// <summary>
    /// Go's store of <paramref name="from"/>'s elements into <paramref name="to"/>'s existing ones, where each is a value
    /// of its own already (the converter passes append's element list copied). Each lands in its slot's own storage, so
    /// what was taken from the slot beforehand names the new element. A slot that holds no storage takes the element as
    /// it is: nothing can name storage that does not exist, and a second copy would cost a malloc. The lengths are equal.
    /// </summary>
    internal static void StoreInto<T>(ReadOnlySpan<T> from, Span<T> to)
    {
        if (!ElementOwnsStorage<T>() || !array<T>.ElementAssignsInPlace)
        {
            from.CopyTo(to);
            return;
        }

        // A caller's span over the destination's own backing is no list of copies: it takes copy()'s ordered walk.
        if (from.Overlaps(to))
        {
            CopyInto(from, to);
            return;
        }

        for (int i = 0; i < from.Length; i++)
            to[i] = IsUnwritten(ref to[i]) ? from[i] : ((IGoValueAssign<T>)to[i]!).AssignedFrom(from[i]);
    }

    /// <summary>
    /// Go's <c>clear</c> of elements whose zero value must be built (<see cref="builtin.GoZero{T}(T)"/>): each is zeroed
    /// in its own storage where it owns one, else replaced by its zero value.
    /// </summary>
    internal static void ZeroInPlace<T>(Span<T> elements)
    {
        for (int i = 0; i < elements.Length; i++)
        {
            T zero = builtin.GoZero(elements[i]);
            elements[i] = ElementOwnsStorage<T>() ? CopyOf(elements[i], zero) : zero;
        }
    }

    /// <summary>
    /// Go's <c>a, b = b, a</c> of two elements of one slice. Elements that own array storage exchange their values and
    /// keep their storage. An array of plain elements exchanges them one by one and allocates nothing (TryExchange); any
    /// other owner costs one copy, to hold a's value. Every other element type is a plain exchange.
    /// </summary>
    internal static void Swap<T>(ref T a, ref T b)
    {
        if (!ElementOwnsStorage<T>() || !array<T>.ElementAssignsInPlace)
        {
            (a, b) = (b, a);
            return;
        }

        if (Unsafe.AreSame(ref a, ref b) || ((IGoValueAssign<T>)a!).TryExchange(b))
            return;

        T held = Clone(a);
        a = CopyOf(a, b);
        b = CopyOf(b, held);
    }

    /// <summary>
    /// Whether the zero value of <typeparamref name="T"/> must be built, a per-T constant; never for a reference type.
    /// </summary>
    internal static bool ZeroIsBuilt<T>() => typeof(T).IsValueType && !builtin.ZeroIsDefault<T>();

    /// <summary>
    /// Go's zeroing of the storage <c>append</c> allocates past the elements it moves in, for an element whose zero value
    /// must be built (<see cref="builtin.GoZero{T}(T)"/>): each slot nothing was stored into gets a zero of its own, shaped
    /// like <paramref name="like"/>, so a slice re-sliced into that capacity has whole arrays there. The caller asks
    /// <see cref="ZeroIsBuilt{T}"/> first, so no other element type computes the arguments.
    /// </summary>
    internal static void ZeroSpare<T>(Span<T> spare, T like)
    {
        // An array that is itself unwritten has no length to give.
        if (GoGrowthFacts<T>.SizedByValue && IsUnwritten(ref like))
            return;

        for (int i = 0; i < spare.Length; i++)
        {
            if (IsUnwritten(ref spare[i]))
                spare[i] = builtin.GoZero(like);
        }
    }

    // Whether a slot is all zero bits, as spare capacity nothing was stored into is: it then holds no storage.
    internal static bool IsUnwritten<T>(ref T slot) =>
        !MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, byte>(ref slot), Unsafe.SizeOf<T>()).ContainsAnyExcept((byte)0);

    /// <summary>
    /// Go's element copy into NEW storage: <paramref name="to"/> holds nothing anyone else can see,
    /// and must end holding no storage <paramref name="from"/> holds. The lengths are equal.
    /// </summary>
    internal static void CloneInto<T>(ReadOnlySpan<T> from, Span<T> to)
    {
        from.CopyTo(to);
        CloneElements(to);
    }

    /// <summary>
    /// Elements just copied into new storage by a span copy, each made a copy of its own where it owns
    /// array storage; nothing for any other element type.
    /// </summary>
    internal static void CloneElements<T>(Span<T> copied)
    {
        if (!array<T>.ElementNeedsDeepCopy)
            return;

        for (int i = 0; i < copied.Length; i++)
            copied[i] = Clone(copied[i]);
    }

    // One element written into an existing slot: in place where the element can take it (IGoValueAssign,
    // as ArrayExtensions.Assign walks a nested array), which keeps the slot's own storage and returns the
    // value to write back; else a copy of its own (array<T>.Clone's per-element copy).
    private static T CopyOf<T>(T slot, in T source)
    {
        if (array<T>.ElementAssignsInPlace)
            return ((IGoValueAssign<T>)slot!).AssignedFrom(source);

        return Clone(source);
    }

    // The per-element copy array<T>.Clone takes: through ICloneable, which every array kind and every
    // GoValueClone struct implements, and which recurses through deeper nestings.
    private static T Clone<T>(T element) => (T)((ICloneable)element!).Clone();
}
