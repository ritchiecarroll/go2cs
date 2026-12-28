// ArrayHelpers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The methods of <see cref="array{T}"/> that never use T, here so that each is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class ArrayHelpers
{
    // The elements of an array of arrays with these lengths (PointerOfLength).
    internal static nint product(nint[] dims)
    {
        nint count = 1;

        foreach (nint dim in dims)
            count *= dim;

        return count;
    }

    internal static void checkArrayConversionLength(nint sourceLength, nint length)
    {
        // A PANIC, not an IndexOutOfRangeException: Go's `[N]T(s)` on a short slice is a
        // recoverable runtime panic, and only a PanicException is both visible to `recover()` and
        // excluded from a host containment policy (see the note on slice<T>'s windowing ctors).
        // The message text is unchanged — it was already Go's.
        if (sourceLength < length)
            throw RuntimeErrorPanic.ArrayConversionLength(sourceLength, length);
    }
}
