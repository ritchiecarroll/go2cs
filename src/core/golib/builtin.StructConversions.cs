// builtin.StructConversions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Runtime.CompilerServices;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's conversion between two struct types of identical fields, <c>A[int](b)</c>, for a pair no C# type can declare
    /// a conversion operator for: two instantiations of unrelated generic types, or types written in a type parameter.
    /// </summary>
    /// <typeparam name="TSource">Struct type of <paramref name="value"/>.</typeparam>
    /// <typeparam name="T">Struct type of the result, whose fields are those of <typeparamref name="TSource"/>.</typeparam>
    /// <param name="value">Struct value to convert.</param>
    /// <returns>The fields of <paramref name="value"/> as a <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// The result is the operand's storage read as the other type, under the rule the pointer form of the conversion
    /// already keeps, <c>(*A[int])(&amp;b)</c>: the two C# structs hold the same field types at the same offsets
    /// (ReinterpretAliasesStorage). A pair that does not is refused by name rather than read wrong. An
    /// <c>array</c> field is shared with the operand, as in a conversion operator's result: the converter clones the
    /// result where it is stored.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T structcast<TSource, T>(TSource value) where TSource : struct where T : struct
    {
        if (!PointerExtensions.ReinterpretAliasesStorage<TSource, T>.Value)
            throw new NotSupportedException($"conversion of {GoReflect.GoTypeName(typeof(TSource))} to {GoReflect.GoTypeName(typeof(T))}: the two C# structs do not hold their fields alike");

        return Unsafe.As<TSource, T>(ref value);
    }
}
