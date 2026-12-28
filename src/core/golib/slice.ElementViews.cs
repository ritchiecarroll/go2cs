// slice.ElementViews.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// Where a slice's elements are: the array and the window on it, counted in the slice's own elements, or the address of
// element 0 in memory that is no array's, with the root that memory is held by.
internal readonly record struct SliceStorage(Array? Array, nint Low, nint Length, nint Capacity, int ElementSize, bool HasGoSize, nuint Address, object? Root);

// A slice read as a slice of another element type, `*(*[]byte)(unsafe.Pointer(&runes))`. Go reads the same three words: the
// data pointer, the length and the capacity stay the numbers they are, so five runes are read as five bytes, the first five
// of the twenty, and the five runes are there again when those bytes are read as runes (fzf keeps a line's runes so).
public partial interface IGoReflectSlice
{
    /// <summary>Where this slice's elements are.</summary>
    internal SliceStorage ReflectStorage() => default;

    /// <summary>The slice of this slice type's element with the data pointer, length and capacity of <paramref name="source"/>, or null where an element of either has another size in Go.</summary>
    internal object? ReflectViewOf(IGoReflectSlice source) => null;
}

public partial interface ISlice<T>
{
    SliceStorage IGoReflectSlice.ReflectStorage()
    {
        // A defined slice type is a struct around the slice.
        slice<T> s = this is slice<T> raw ? raw : new slice<T>(this);
        int size = Unsafe.SizeOf<T>();

        return s.IsNativeBacked
            ? new SliceStorage(null, 0, s.Length, s.Capacity, size, true, s.NativeElementAddressUnchecked(0), NativeSliceAnchors<T>.Of(s))
            : new SliceStorage(s.m_array, s.Low, s.Length, s.Capacity, size, !GoLayoutFacts<T>.SizeDiverges, 0, null);
    }

    object? IGoReflectSlice.ReflectViewOf(IGoReflectSlice source)
    {
        SliceStorage from = source.ReflectStorage();
        int size = Unsafe.SizeOf<T>();

        if (GoLayoutFacts<T>.SizeDiverges || !from.HasGoSize)
            return null;

        // The array the elements are in, and the bytes ahead of them. A window on memory that an element's pointer holds still
        // was cut below, or by unsafe.Slice: it is in that element's array.
        Array? array = from.Array;
        nint start = from.Low * from.ElementSize;

        if (from.Address != 0 && from.Root is IReinterpretSource root && root.TryGetElementArray(out array, out _))
            start = (nint)from.Address - (nint)StartOf(array);

        // The array itself, read as an array of T, as slice<T>.AliasOfElement reads one. A T is no wider than what the array
        // was made of (the array's own type says it, for the array may be read as another one already), so every index the
        // array has is inside it, and the window must be within those indexes: it is, for a slice that starts its array.
        if (array is not null && start >= 0 && size <= RuntimeHelpers.SizeOf(array.GetType().GetElementType()!.TypeHandle) && start % size == 0 && start / size + from.Capacity <= array.Length)
            return new slice<T>(Unsafe.As<T[]>(array), start / size, start / size + from.Length, start / size + from.Capacity);

        if (from.Address != 0)
            return slice<T>.OverNativeMemory(from.Address, from.Length, from.Capacity, NativeSliceAnchors<T>.For(from.Root));

        if (array is null)
            return default(slice<T>);

        // Any other window is one on the elements' memory, held still by the pointer to the first of them. Its end may lie
        // past the array's, `[]byte` of 8 read as `[]uint32` of 8, as in Go, where the program cuts it before use.
        object first = source.ReflectElementZero();

        return slice<T>.OverNativeMemory(((INilPointer)first).StableAddress(), from.Length, from.Capacity, NativeSliceAnchors<T>.For(first));

        static unsafe nuint StartOf(Array held) => (nuint)Unsafe.AsPointer(ref MemoryMarshal.GetArrayDataReference(held));
    }
}
