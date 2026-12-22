// ArrayWindows.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go;

// Where an array starts in its backing. Its own file, so array.cs keeps every line the docs cite.
public partial interface IArray
{
    // The index in Source of element 0: nonzero only for a window over a slice's storage (array<T>.Alias, Go's
    // `(*[N]T)(s)`) and for a defined array type wrapping one. Source is the whole backing, so every reader that turns it
    // into an address or an element identity adds this. Answered by IArray<T> below; an implementer of the bare
    // interface is a full-window array.
    internal nint WindowLow => 0;
}

public partial interface IArray<T>
{
    // A defined array type (`type A [N]T`) holds its array<T> in a member the interface does not name, so its window is
    // read from its own span: the distance from the backing's first element to the span's. Read here rather than forwarded
    // by go2cs-gen, so a wrapper compiled before the member existed answers too. A span over other memory than Source
    // (a container whose Source is a copy) falls outside the backing and answers 0, as every such container did.
    //
    // An EMPTY window at the backing's end, `(*[0]T)(s[len(s):])`, answers 0 too: Go's zero-capacity re-slice keeps the
    // operand's pointer, and one past the end is the address of whatever object comes next.
    nint IArray.WindowLow
    {
        get
        {
            if (this is array<T> array)
                return array.Source is { } whole && array.Low < whole.Length ? array.Low : 0;

            if (this is ISlice slice)
                return slice.Low;

            if (((IArray)this).Source is not T[] backing)
                return 0;

            nint distance = Unsafe.ByteOffset(ref MemoryMarshal.GetArrayDataReference(backing), ref MemoryMarshal.GetReference(ToSpan()));
            nint low = distance / Unsafe.SizeOf<T>();

            return distance >= 0 && low < backing.Length ? low : 0;
        }
    }
}

internal static class NativeSliceArrays
{
    // Go's `(*[N]T)(s)` over a slice whose elements are other memory: the bytes of an int, a struct or another element
    // type (unsafe.Slice), or C memory. An array<T> is a header over a T[], and there is no T[] here. The window was
    // cut over the slice's empty stand-in array, so the first index threw a .NET exception no recover reaches, which ended
    // the process. Refused by name, saying what to write; a zero-length array reaches no element, so it converts.
    internal static bool RefuseUnlessEmpty<T>(in slice<T> source, nint length)
    {
        if (length == 0)
            return true;

        string type = GoReflect.GoTypeName(typeof(T));

        throw new PanicException((@string)($"go2cs: (*[{length}]{type})(s): s is a view of memory that is not a Go slice or array of {type}, " +
            $"and no array can point into it here; use s[:{length}:{length}], which shares the memory, or [{length}]{type}(s), which copies it"));
    }
}
