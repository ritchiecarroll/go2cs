// NativeSliceArrays.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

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
