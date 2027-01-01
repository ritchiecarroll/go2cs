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
// variable keeps. An array with no backing at all (a header made by `default`) keeps the box's own identity, and its hash
// would change at its first assignment. No Go program makes a pointer to one: every array the converter emits has storage.
//
// AND ITS LENGTH, IN AN INTERFACE. *[2]int and *[4]int are two Go types and one C# type, ж<array<nint>>. Two pointers of them
// never meet in a typed `==`, which Go does not compile, so the typed compare does not ask. They do meet in an interface,
// where Go answers false for two types, so Equals(object) and GoEquals ask for equal lengths (SameArrayLength).
public abstract partial class ж<T>
{
    // Whether T is a Go fixed array: array<E>, or a defined type over one. Written out, and asked before each call of the
    // methods below, so that every other pointee pays nothing: the compiler decides a type test of a value type's own box,
    // in Native AOT too, where a static readonly field per T is a class check and a load.
    internal static bool IsArrayPointee
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => typeof(T).IsValueType && (object?)default(T) is IArray && !((object?)default(T) is ISlice);
    }

    /// <summary>
    /// Where the array this pointer names starts: the backing that holds its elements and the index of element 0. False
    /// for a pointee that is no array, a nil pointer, native memory, a view with no storage of its own, and an array with
    /// no backing.
    /// </summary>
    internal bool TryArrayStart(out IArray array, out Array backing, out nint low)
    {
        array = null!;
        backing = null!;
        low = 0;

        if (!IsArrayPointee || IsNilPointer || IsNative || NativeIdentity != 0 || HasNoArrayStart)
            return false;

        array = s_publishArrayBacking ? publishArrayBacking(new AnyElementArrayViewCheck(), ref ValueSlot) : (IArray)ValueSlot!;

        if (array.IsMemoryWindow || array.Source is not { } source)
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

        if (!IsArrayPointee || !TryArrayStart(out _, out Array mine, out nint myLow) || !other.TryArrayStart(out _, out Array theirs, out nint theirLow))
            return false;

        equal = ReferenceEquals(mine, theirs) && myLow == theirLow;
        return true;
    }

    // The N of the *[N]E this pointer is, or -1 where the box does not know it (a nil pointer with no length of its own, a
    // raw native box), which matches any.
    private protected virtual nint PointeeArrayLength => TryArrayStart(out IArray array, out _, out _) ? array.Length : -1;

    private protected bool SameArrayLength(ж<T> other)
    {
        if (!IsArrayPointee)
            return true;

        nint mine = PointeeArrayLength, theirs = other.PointeeArrayLength;
        return mine == theirs || mine < 0 || theirs < 0;
    }

    // The hash that agrees with it.
    private protected bool TryArrayHash(out int hash)
    {
        hash = 0;

        if (!IsArrayPointee || !TryArrayStart(out _, out Array backing, out nint low))
            return false;

        hash = System.HashCode.Combine(RuntimeHelpers.GetHashCode(backing), low);
        return true;
    }

    // The order token of the array's element 0, or 0. A box that IS the array's variable answers it as its own, so
    // `unsafe.Pointer(&a)` and `unsafe.Pointer(&a[0])` are one pointer, and so is the number of an array of strings.
    private protected nuint ArrayStartToken =>
        IsArrayPointee && TryArrayStart(out IArray array, out Array backing, out nint low) ? array.ElementToken(backing, low, ArrayInVariable) : 0;

    // This pointer, where it is one to an array in a struct or in another array: its elements' places count from it (HeldArrays.cs).
    private protected virtual object? ArrayInVariable => null;

    // The order token that such a pointer has, where the way to the array is known by Go's layout.
    private protected nuint placeInVariable(Array storage, bool exact) =>
        IsArrayPointee && exact && NativeIdentity == 0 && TryArrayStart(out _, out Array backing, out nint low) && low == 0 && ReferenceEquals(backing, storage) &&
        PointerOrderToken is var place && ManagedPointerTokens.IsTaggedToken(place) ? place : 0;

    private protected virtual nuint PlaceInVariable(Array storage) => 0;
}

public abstract partial class ж<T> : IPointerBoxType, IArrayPointer, IRunElements
{
    Func<Array, nint, object>? IRunElements.ElementsOf(Array run) => elementsOf(run);

    bool IRunElements.IsOfPackageVariable => isOfPackageVariable;

    private protected virtual bool isOfPackageVariable => false;

    // A pointer to an array: the array's own elements, where run is its backing.
    private protected virtual Func<Array, nint, object>? elementsOf(Array run) =>
        IsArrayPointee && !NamesZeroBase && TryArrayStart(out IArray array, out Array backing, out _) && ReferenceEquals(backing, run) ? array.ElementBoxes : null;

    nuint IArrayPointer.ArrayToken => IsNilPointer || NamesZeroBase ? 0 : ArrayStartToken;

    Array? IArrayPointer.ArrayStorage => IsArrayPointee && !NamesZeroBase && TryArrayStart(out _, out Array backing, out _) ? backing : null;

    nuint IArrayPointer.PlaceInVariable(Array storage) => PlaceInVariable(storage);

    Type IPointerBoxType.PointerBoxType => this is IUnsafePointer ? GetType() : typeof(ж<T>);
}

public partial interface IArray
{
    // The order token of the element at an absolute index of the array's backing (ElemRefBox.PointerOrderToken), and the
    // record that lets a number stepped from it find the sibling element (ж.ElementStorage.cs). Answered by IArray<T>. `array` is
    // the pointer to the array in its variable, where one is known.
    internal nuint ElementToken(Array backing, nint index, object? array = null) => 0;

    internal void RememberElements(nuint token, Array backing) { }

    // What makes the box of an element of this array's backing (IRunElements).
    internal Func<Array, nint, object>? ElementBoxes => null;
}

public partial interface IArray<T>
{
    nuint IArray.ElementToken(Array backing, nint index, object? array) => ElemRefBox<T>.TokenAt(backing, index, array);

    void IArray.RememberElements(nuint token, Array backing) => ElemRefBox<T>.RememberStorage(token, backing as T[]);

    Func<Array, nint, object>? IArray.ElementBoxes => ElemRefBox<T>.ElementBoxes;
}
