// PointerBoxes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

// A pointer to an array, or to a struct that holds one. An array inside a struct keeps its elements outside the struct, so its
// field's own token does not say where they are.
//
// A box class implements the first four and no more. Each is compiled once for every pointer type of a program, and what stands below
// them once.
internal interface IArrayPointer
{
    // What the pointee's type says of its arrays, or null where it is none and holds none by value (PointeeArrays.cs).
    PointeeArrays? Arrays { get; }

    // For a pointer to an array: the array, the storage of its elements, the index of element 0 there, and this pointer where the
    // array is in a struct or in another array. False for any other pointer, and where no storage is known.
    bool TryElements(out IArray array, out Array storage, out nint low, out object? inVariable);

    // For a pointer to a struct whose fields are read where they stand: what its box keeps of its fields' pointers.
    bool TryFieldViews(out object? views);

    // The order token of a pointer to an array that is in a struct or in another array, where `storage` holds its elements; 0
    // where the elements' place is not that token (HeldArrays.cs).
    nuint PlaceInVariable(Array storage) =>
        TryElements(out _, out Array backing, out nint low, out object? inVariable) && inVariable is not null && low == 0 && ReferenceEquals(backing, storage) &&
        (this is IExactOrderToken field ? field.OrderTokenIsExact && this is not INativeRooted { IsNativeRooted: true } : IsPlaceExact) &&
        this is INativeIdentity { NativeIdentityOrZero: 0 } and INilPointer { PointerOrderToken: var place } && ManagedPointerTokens.IsTaggedToken(place) ? place : 0;

    // Whether the way to the array is known by Go's layout, for a pointer that is no view of a field.
    bool IsPlaceExact => false;

    // For a pointer to an array of arrays that is made of windows on them (InlineRows): the pointer to where they lie, which has its identity.
    object? RowsIn => null;

    // The order token of the array's element 0, or 0 for a pointer to anything else.
    nuint ArrayToken => TryElements(out IArray array, out Array storage, out nint low, out object? inVariable) ? array.ElementToken(storage, low, inVariable) : 0;

    // The storage of that array, or null.
    Array? ArrayStorage => TryElements(out _, out Array storage, out _, out _) ? storage : null;

    // Whether what the pointer names is an array, or a struct that holds one by value (GoReflect.ArrayPlaces.cs).
    bool HoldsArrays => Arrays is not null;

    // Whether the way into what the pointer names, at its first byte, enters such an array.
    bool StartsWithArray => Arrays is { AtStart: true };
}

// A pointer that names a Go value by a number, `(*byte)(unsafe.Pointer(p))`, or an element of a slice or an array over its memory,
// whose box is one conversion's: the pointer to that value, p, or null where the number is no Go value's.
internal interface IConvertedPointer
{
    INilPointer? ConvertedFrom { get; }
}

// The Go pointer type a box holds a pointer of, whichever class the box is: `*[4]int` for a variable's, a field's and an
// element's box alike. An unsafe.Pointer is a box of uintptr and no *uintptr.
internal interface IPointerBoxType
{
    Type PointerBoxType { get; }
}

internal static class PointerBoxes
{
    // Go's `==` on two interface values that hold pointers in boxes of two classes. The interface compare matched the boxes'
    // classes, so `any(&x.arr) == any((*[4]int)(x.arr[:]))` was false though the pointers are equal, and a map[any] keyed
    // by one missed the other. Asked only once the classes differ, so a match pays nothing.
    internal static bool OnePointer(object left, object right) =>
        left is IPointerBoxType one && right is IPointerBoxType other && one.PointerBoxType == other.PointerBoxType && left.Equals(right);
}
