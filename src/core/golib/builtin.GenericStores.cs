// builtin.GenericStores.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;
using go.golib;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's <c>dest = value</c> in a generic body, for a location whose type is a type parameter: <c>assign(ref p, v);</c>.
    /// </summary>
    /// <remarks>
    /// The type argument may be an array, or a struct holding one. Go then writes into the storage <paramref name="dest"/>
    /// has, and a slice or a pointer taken from it beforehand sees the new value. Any other type argument is a plain store,
    /// at no cost. Where the constraint admits no array the converter writes the plain store itself.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void assign<T>(ref T dest, in T value) => GoValueAssign.CopyInto(ref dest, value);

    /// <summary>
    /// Go's <c>*p = value</c> in a generic body: <c>assign(p, v);</c>. The pointer may view a variable of another type, a
    /// <c>*Enum</c> read as a <c>*int32</c> or a slice read as its header, whose box is told of the store
    /// (<see cref="HeaderStore"/>).
    /// </summary>
    public static void assign<T>(ж<T> p, in T value)
    {
        GoValueAssign.CopyInto(ref p.ValueSlot, value);
        p.OnHeaderStore();
    }

    /// <summary>
    /// Go's <c>a, b = b, a</c> in a generic body, for two locations whose type is a type parameter:
    /// <c>swap(ref s[i], ref s[j]);</c>. Each keeps its own storage, as <see cref="assign{T}(ref T, in T)"/> does.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void swap<T>(ref T a, ref T b) => GoValueAssign.Swap(ref a, ref b);

    /// <summary>
    /// Go's <c>*a, *b = *b, *a</c> in a generic body, as <see cref="assign{T}(ж{T}, in T)"/> stores through a pointer.
    /// </summary>
    public static void swap<T>(ж<T> a, ж<T> b)
    {
        GoValueAssign.Swap(ref a.ValueSlot, ref b.ValueSlot);
        a.OnHeaderStore();
        b.OnHeaderStore();
    }
}
