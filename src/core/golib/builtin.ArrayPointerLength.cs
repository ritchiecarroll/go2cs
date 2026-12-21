// builtin.ArrayPointerLength.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System.ComponentModel;

namespace go;

// ---------------------------------------------------------------------------------------------
// LEN AND CAP OF AN EVALUATED ARRAY POINTER — `len(f(), 3)` / `cap(<-ch, 3)`.
//
// Go's length and capacity of a `*[N]T` are the constant N, and the operand is not evaluated, so
// the converter emits `3`. The spec's carve-out is an operand that calls or receives: Go does
// evaluate `f()` and `<-ch`, once, and still answers N, also when the pointer is nil. These
// overloads take the evaluated pointer and the length the converter knows, so the call keeps its
// side effect and a nil result gives N instead of a nil dereference. They are emission helpers, not
// user API, so they stay hidden from the public surface.
// ---------------------------------------------------------------------------------------------

public static partial class builtin
{
    /// <summary>
    /// Gets the length of the array a pointer points to, for an operand Go evaluates: <c>len(f())</c> or
    /// <c>len(&lt;-ch)</c> on a pointer to an array calls or receives, and the length is the array type's, so a nil
    /// pointer answers it too.
    /// </summary>
    /// <typeparam name="TPointer">Type of the evaluated pointer.</typeparam>
    /// <param name="pointer">The evaluated pointer, which may be nil.</param>
    /// <param name="length">The length of the pointer's array type.</param>
    /// <returns>The <paramref name="length"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static nint len<TPointer>(TPointer pointer, nint length)
    {
        return length;
    }

    /// <summary>
    /// Gets the capacity of the array a pointer points to, for an operand Go evaluates: <c>cap(f())</c> or
    /// <c>cap(&lt;-ch)</c> on a pointer to an array calls or receives, and the capacity is the array type's length, so
    /// a nil pointer answers it too.
    /// </summary>
    /// <typeparam name="TPointer">Type of the evaluated pointer.</typeparam>
    /// <param name="pointer">The evaluated pointer, which may be nil.</param>
    /// <param name="capacity">The length of the pointer's array type.</param>
    /// <returns>The <paramref name="capacity"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static nint cap<TPointer>(TPointer pointer, nint capacity)
    {
        return capacity;
    }
}
