// slice.InPlaceElements.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.golib;

namespace go;

// The writes reflect makes over a slice's elements through no element type of its own: Swapper's swap and Value.Clear.
// Go moves the bytes, so an element that is an array, or a struct holding one, keeps its storage and a pointer or a slice
// taken from it beforehand names what lands there. The object-form indexer replaced that storage.
public partial interface IGoReflectSlice
{
    /// <summary>Swaps elements <paramref name="i"/> and <paramref name="j"/> in place; false where this slice cannot, and the caller moves the values.</summary>
    // Members with a default body, as ReflectWithElemDims: a published go.lib carries this interface without them, and
    // an implementer compiled before they existed does what it did, the caller's own move. ISlice<T> implements both.
    bool ReflectSwap(nint i, nint j) => false;

    /// <summary>Zeroes every element in place; false where this slice cannot, and the caller stores the zero value.</summary>
    bool ReflectClear() => false;
}

public partial interface ISlice<T>
{
    // A slice of C memory of a C struct that holds a pointer word lends no ref to an element (slice<T>.IsNativeStructWindow),
    // so its elements move by value, as the caller moves them.
    bool IGoReflectSlice.ReflectSwap(nint i, nint j)
    {
        if (this is slice<T> { IsNativeStructWindow: true })
            return false;

        GoElementCopy.Swap(ref this[i], ref this[j]);
        return true;
    }

    bool IGoReflectSlice.ReflectClear()
    {
        if (this is slice<T> { IsNativeStructWindow: true })
            return false;

        builtin.clear(this);
        return true;
    }
}
