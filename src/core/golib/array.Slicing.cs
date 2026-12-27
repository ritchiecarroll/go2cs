// array.Slicing.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using go.golib;

namespace go;

// Go's a[low:high], a[low:] and a[low:high:max] over a value whose type is a type parameter with an array core type
// (`func F[A ~[N]E](a A) { s := a[1:] }`, A constrained to IArray<E>): the slice shares the array's storage, as it
// does for a plain array variable. The converter emits the Range indexer for constant bounds and .slice(...) for the
// others; without these members the indexer did not compile (CS1503) and .slice bound the IEnumerable<T> extension,
// which slices a COPY, so a write through the slice never reached the array. array<T>, slice<T> and every generated
// named-array wrapper implement them with their own public members (the wrappers' templates in go2cs-gen declare all
// four); the default bodies serve an implementer that does not, and refuse by name a container they cannot slice in
// place rather than slice a copy. In their own file so array.cs keeps its line numbers, which docs notes cite.
public partial interface IArray<T>
{
    slice<T> this[Range range] => this switch
    {
        array<T> a => a[range],
        slice<T> s => s[range],
        ISlice<T> view => new slice<T>(view)[range],
        _ => throw new PanicException($"go2cs: IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low) => this switch
    {
        array<T> a => a.slice(low),
        slice<T> s => s.slice(low),
        ISlice<T> view => new slice<T>(view).slice(low),
        _ => throw new PanicException($"go2cs: IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low, nint high) => this switch
    {
        array<T> a => a.slice(low, high),
        slice<T> s => s.slice(low, high),
        ISlice<T> view => new slice<T>(view).slice(low, high),
        _ => throw new PanicException($"go2cs: IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low, nint high, nint max) => this switch
    {
        array<T> a => a.slice(low, high, max),
        slice<T> s => s.slice(low, high, max),
        ISlice<T> view => new slice<T>(view).slice(low, high, max),
        _ => throw new PanicException($"go2cs: IArray<T> slice: unsupported container {GetType()}")
    };

    // The three forms for an unsigned bound: SliceBound keeps the number Go's panic names, over the array's length or
    // the slice's capacity.
    slice<T> slice(SliceBound low)
    {
        if (low.PastInt)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, Length, Length);

        return slice(low.Value);
    }

    slice<T> slice(SliceBound low, SliceBound high)
    {
        if (low.PastInt | high.PastInt)
            throw this is ISlice s ? RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, s.Capacity) : RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, Length);

        return slice(low.Value, high.Value);
    }

    slice<T> slice(SliceBound low, SliceBound high, SliceBound max)
    {
        if (low.PastInt | high.PastInt | max.PastInt)
            throw this is ISlice s ? RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, max, s.Capacity) : RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, max, Length);

        return slice(low.Value, high.Value, max.Value);
    }
}
