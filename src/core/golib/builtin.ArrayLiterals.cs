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
    /// <para>
    /// An element the literal leaves out is an array without a length where <typeparamref name="T"/> is an unnamed array
    /// (<c>[2]int</c>) and the function could not take its length along: an exported one, or a method. It takes the length of an
    /// element that is there, or the one a defined <typeparamref name="A"/> knows. With <paramref name="refuseUnsized"/>, where the
    /// literal lists elements and none has the length, it panics by name, as <see cref="GoZero{T}()"/> does.
    /// </para>
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static A ArrayToType<A, T>(array<T> literal, bool refuseUnsized = false) where A : IArray<T>, new()
    {
        A result = typeof(A) == typeof(array<T>) ? default! : new A();

        if (IsUnnamedArray<T>())
        {
            if ((ElementDims(literal) ?? ElementDims(result)) is { } dims)
                SizeElements(literal, dims, 0);
            else if (refuseUnsized && !ShortArrayZeroAllowed)
                throw UnsizedZeroRefusal<T>();
        }

        if (typeof(A) == typeof(array<T>))
            return (A)(object)literal;

        for (nint i = 0; i < literal.Length; i++)
            result[i] = literal[i];

        return result;
    }

    /// <summary>
    /// Returns <paramref name="literal"/>, a literal that leaves out a struct or a defined array holding type parameter
    /// <typeparamref name="T"/>. Panics by name where <typeparamref name="T"/> is an unnamed array, whose length C# does not know,
    /// and <paramref name="unsized"/>, as <see cref="GoZero{TZero, T1}()"/> does. Converted code calls it; a program written in C# has no use for it.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static V RefuseUnsized<T, V>(V literal, bool unsized)
    {
        if (unsized)
            UnsizedZero<T>.Check();

        return literal;
    }

    // The lengths of the elements of an array of arrays, by an element that has them all; null where none has.
    private static nint[]? ElementDims(IArray array)
    {
        for (nint i = 0; i < array.Length; i++)
        {
            if (array[i] is not IArray { Length: > 0 } element)
                continue;

            Type nested = element.GetType().GetGenericArguments()[0];

            if (!nested.IsGenericType || nested.GetGenericTypeDefinition() != typeof(array<>))
                return [element.Length];

            if (ElementDims(element) is { } dims)
                return [element.Length, .. dims];
        }

        return null;
    }

    // Gives each element of the array, at any depth, that has no length its zero value of dims.
    private static void SizeElements(IArray array, nint[] dims, int level)
    {
        for (nint i = 0; i < array.Length; i++)
        {
            IArray element = (IArray)array[i]!;

            if (element.Length == 0)
                array[i] = GoReflect.MakeSizedArray(element.GetType(), dims, level);
            else if (level + 1 < dims.Length)
                SizeElements(element, dims, level + 1);
        }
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
