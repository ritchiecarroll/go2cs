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

    /// <summary>
    /// Go's zero value of a type parameter whose constraint states an array type, <c>var a A</c> with <c>A ~[4]byte</c>:
    /// <paramref name="length"/> zeroed elements.
    /// </summary>
    /// <remarks>
    /// The C# type of an unnamed array has no length, so <see cref="GoZero{T}()"/> refuses its zero; here the converter
    /// states the constraint's. A defined array type knows its own, and its zero is what GoZero gives. The test folds away
    /// per closed <typeparamref name="A"/>. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static A ArrayZero<A, T>(nint length, System.Func<T>? elementFactory = null) where A : IArray<T>, new() =>
        typeof(A) != typeof(array<T>) ? GoZeroUnchecked<A>() :
        (A)(object)(elementFactory is null ? new array<T>(length) : new array<T>(length, elementFactory));
}
