// array.Slicing.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;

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
        _ => throw new InvalidOperationException($"IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low) => this switch
    {
        array<T> a => a.slice(low),
        slice<T> s => s.slice(low),
        ISlice<T> view => new slice<T>(view).slice(low),
        _ => throw new InvalidOperationException($"IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low, nint high) => this switch
    {
        array<T> a => a.slice(low, high),
        slice<T> s => s.slice(low, high),
        ISlice<T> view => new slice<T>(view).slice(low, high),
        _ => throw new InvalidOperationException($"IArray<T> slice: unsupported container {GetType()}")
    };

    slice<T> slice(nint low, nint high, nint max) => this switch
    {
        array<T> a => a.slice(low, high, max),
        slice<T> s => s.slice(low, high, max),
        ISlice<T> view => new slice<T>(view).slice(low, high, max),
        _ => throw new InvalidOperationException($"IArray<T> slice: unsupported container {GetType()}")
    };
}
