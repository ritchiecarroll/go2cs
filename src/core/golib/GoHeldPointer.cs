// GoHeldPointer.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// Keeps a pointer argument's storage in place during one call, within one expression: converted code uses it for a call
/// of a function marked <c>//go:uintptrescapes</c> where no statement can come after the call to do it, as in a
/// <c>case</c> label or the initial value of a package variable.
/// </summary>
/// <remarks>
/// <c>Until(f((uintptr)Take(p, out var kept)), kept)</c>: the storage stays where it is for as long as the pointer lives,
/// and <c>kept</c> is read after the call. Public because converted packages call it; no program should.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoHeldPointer
{
    /// <summary>Returns <paramref name="pointer"/>, and names it for <see cref="Until{TResult}"/>.</summary>
    public static TPointer Take<TPointer>(TPointer pointer, out object? kept)
    {
        kept = pointer;
        return pointer;
    }

    /// <summary>Returns <paramref name="result"/>, the result of the call that <paramref name="kept"/> had to outlive.</summary>
    public static TResult Until<TResult>(TResult result, object? kept)
    {
        GC.KeepAlive(kept);
        return result;
    }
}
