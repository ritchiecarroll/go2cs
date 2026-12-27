// builtin.ArrayLiterals.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's array literal of a type parameter's own type, <c>A{1, 2}</c> with <c>A ~[2]T</c>: the elements of
    /// <paramref name="literal"/>, written as the parameter's core array type, held by an <typeparamref name="A"/>.
    /// </summary>
    /// <remarks>
    /// The literal is fresh, has no other name and is as long as the constraint says, so <see cref="array{T}"/> itself is
    /// returned as it is: <typeparamref name="A"/> alone does not know its length. A defined array type takes the elements into
    /// an array of its own. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static A ArrayToType<A, T>(array<T> literal) where A : IArray<T>, new()
    {
        if (typeof(A) == typeof(array<T>))
            return (A)(object)literal;

        A result = new();

        for (nint i = 0; i < literal.Length; i++)
            result[i] = literal[i];

        return result;
    }
}
