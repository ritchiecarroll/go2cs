// SliceHelpers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The methods of <see cref="slice{T}"/> that never use T, here so that each is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class SliceHelpers
{
    // A native window whose base is a number this runtime MINTED (bit 63: caller or order token,
    // synthetic PC) names no memory, and reading it faults: fatally on Windows, where linux catches
    // it as a nil dereference. Refused as linux answers, at every read funnel of a native window. See
    // ManagedPointerTokens.NamesNoUserMemory for the class and the threshold. NativeElementAddress
    // does not ask: forming a pointer is not a read, and Go does not fault on it either.
    internal static void RefuseNoUserMemory(nuint nativeBase)
    {
        if (ManagedPointerTokens.NamesNoUserMemory(nativeBase))
            throw RuntimeErrorPanic.NilPointerDereference();
    }

    // A count no span holds is refused by name where the span is asked for: narrowed, 2^32 + k would be k elements,
    // silently. Only a native window can be that long.
    internal static nint SpanLength(nint count) =>
        GoSliceLimit.LongerThanAnySpan(count) ? throw RuntimeErrorPanic.NativeSliceBeyondManagedSpan(count) : count;

    // Go's nextslicecap (runtime/slice.go): double below 256 elements of capacity, then step by
    // (newcap + 3*256) / 4, a smooth transition toward x1.25; a need past double the old capacity takes
    // the need itself.
    internal static nint NextSliceCap(nint newLen, nint oldCap)
    {
        nint newcap = oldCap;
        nint doublecap = newcap + newcap;

        if (newLen > doublecap)
            return newLen;

        const nint threshold = 256;

        if (oldCap < threshold)
            return doublecap;

        while (true)
        {
            newcap += (newcap + 3 * threshold) >> 2;

            // Also true when newcap overflowed, since newLen is positive.
            if ((nuint)newcap >= (nuint)newLen)
                break;
        }

        return newcap <= 0 ? newLen : newcap;
    }
}

/// <summary>
/// The capacity of a <see cref="stackAppend{T}"/> for an element size, here so that it is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class StackAppendHelpers
{
    // The bytes Go reserves: the default of base.Debug.VariableMakeThreshold (cmd/compile/internal/base/flag.go).
    private const nuint StoreBytes = 32;

    internal static nint CapacityFor(nuint size) =>
        size == 0 || size > StoreBytes ? 0 : (nint)(StoreBytes / size);
}
