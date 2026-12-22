// ж.ArrayIdentity.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// WHICH ARRAY A POINTER TO AN ARRAY NAMES.
//
// A Go array is its elements, and a pointer to one is their address. An array<T> is a header over a T[], so a pointer's
// box holds a header, and each `(*[4]int)(s)` makes a box of its own over one backing: compared by box, two pointers to
// one array were unequal, a map keyed by one missed the other, and `(*[4]int)(a[:]) == &a` was false. So a pointer to an
// array is identified by where its elements start: the backing and the index of element 0 in it, whichever kind of box
// holds the header (a variable, a struct's field, an element of an array of arrays, a view).
//
// THE START DOES NOT MOVE. A whole assignment copies into the array's own storage (DESIGN-array-reassign-in-place.md),
// and so does unsafe.Pointer's untyped store (TryStoreThrough). A named array fills its backing on first use, and the
// first question asked here publishes it into the box's own storage, so a map key's hash is the hash of the backing the
// variable keeps. An array with no backing at all (a header made by `default`) keeps the box's own identity.
public abstract partial class ж<T>
{
    // Whether T is a Go fixed array: array<E>, or a defined type over one. Static per T, so every other pointee pays one
    // static read, which the JIT folds away.
    private protected static class ArrayPointee
    {
        internal static bool Is
        {
            [MethodImpl(MethodImplOptions.AggressiveInlining)] get => typeof(T).IsValueType && default(T) is IArray and not ISlice;
        }
    }

    /// <summary>
    /// Where the array this pointer names starts: the backing that holds its elements and the index of element 0. False
    /// for a pointee that is no array, a nil pointer, native memory, a view with no storage of its own, and an array with
    /// no backing.
    /// </summary>
    private protected bool TryArrayStart(out IArray array, out Array backing, out nint low)
    {
        array = null!;
        backing = null!;
        low = 0;

        if (!ArrayPointee.Is || IsNilPointer || IsNative || NativeIdentity != 0 || HasNoArrayStart)
            return false;

        array = s_publishArrayBacking ? publishArrayBacking(new AnyElementArrayViewCheck(), ref ValueSlot) : (IArray)ValueSlot!;

        if (array.Source is not { } source)
            return false;

        backing = source;
        low = array.WindowLow;
        return true;
    }

    // A box whose ValueSlot is no array header in storage: reading it would refuse by name.
    private protected virtual bool HasNoArrayStart => this is IPointerNumberForwarder;

    // Equality's array arm, shared by the managed kinds, as TryNativeIdentityEquals is the native one: two pointers to
    // arrays are equal exactly when the arrays start at one element of one backing.
    private protected bool TryArrayEquals(ж<T> other, out bool equal)
    {
        equal = false;

        if (!ArrayPointee.Is || !TryArrayStart(out _, out Array mine, out nint myLow) || !other.TryArrayStart(out _, out Array theirs, out nint theirLow))
            return false;

        equal = ReferenceEquals(mine, theirs) && myLow == theirLow;
        return true;
    }

    // An array's length is part of its Go type, and array<E> does not name it: two pointers inside interfaces are of one
    // type only when the lengths agree. Typed compares never mix lengths, so only Equals(object) asks.
    private protected bool SameArrayType(ж<T> other) =>
        !ArrayPointee.Is || !TryArrayStart(out IArray one, out _, out _) || !other.TryArrayStart(out IArray two, out _, out _) || one.Length == two.Length;

    // The hash that agrees with it.
    private protected bool TryArrayHash(out int hash)
    {
        hash = 0;

        if (!ArrayPointee.Is || !TryArrayStart(out _, out Array backing, out nint low))
            return false;

        hash = System.HashCode.Combine(RuntimeHelpers.GetHashCode(backing), low);
        return true;
    }

    // The order token of the array's element 0, or 0. A box that IS the array's variable answers it as its own, so
    // `unsafe.Pointer(&a)` and `unsafe.Pointer(&a[0])` are one pointer, and so is the number of an array of strings.
    private protected nuint ArrayStartToken =>
        ArrayPointee.Is && TryArrayStart(out IArray array, out Array backing, out nint low) ? array.ElementToken(backing, low) : 0;
}

public abstract partial class ж<T> : IPointerBoxType, IArrayPointer
{
    nuint IArrayPointer.ArrayToken => IsNilPointer || NamesZeroBase ? 0 : ArrayStartToken;

    Type IPointerBoxType.PointerBoxType => this is IUnsafePointer ? GetType() : typeof(ж<T>);
}

public partial interface IArray
{
    // The order token of the element at an absolute index of the array's backing (ElemRefBox.PointerOrderToken), and the
    // record that lets a number stepped from it find the sibling element (ж.ElementStorage.cs). Answered by IArray<T>.
    internal nuint ElementToken(Array backing, nint index) => 0;

    internal void RememberElements(nuint token, Array backing) { }
}

public partial interface IArray<T>
{
    nuint IArray.ElementToken(Array backing, nint index) => ElemRefBox<T>.TokenAt(backing, index);

    void IArray.RememberElements(nuint token, Array backing) => ElemRefBox<T>.RememberStorage(token, backing as T[]);
}
