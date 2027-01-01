// PointerBoxes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

// A pointer to an array: the order token of the array's element 0, or 0 for a pointer to anything else. An array inside a
// struct keeps its elements outside the struct, so its field's own token does not say where they are.
internal interface IArrayPointer
{
    nuint ArrayToken { get; }

    // Whether what the pointer names is an array, or a struct that holds one by value (GoReflect.ArrayPlaces.cs).
    bool HoldsArrays { get; }

    // Whether the way into what the pointer names, at its first byte, enters such an array.
    bool StartsWithArray { get; }

    // The order token of the place `offset` bytes into an array whose elements hold no array, or into a struct's field that a
    // walk has been through: the common cases, with no walk. False says only that the walk decides.
    bool TryElementPlace(nuint offset, out nuint place);

    // Remembers how `view`, this pointer's pointer to the field at those bytes, reads the field, for every pointer of this type.
    void LearnArrayField(nuint start, nuint size, object view);

    // The pointer to what begins with what this pointer names: to the struct of a first field, to the array of a first
    // element. Null where the pointer knows none.
    object? StartsIn { get; }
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
