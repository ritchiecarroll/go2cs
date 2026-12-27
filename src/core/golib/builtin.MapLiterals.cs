// builtin.MapLiterals.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's <c>M(m)</c> with <c>M ~map[K]V</c>, for a value of the parameter's core map type: <paramref name="literal"/> as an
    /// <typeparamref name="M"/> that SHARES its entries. A map literal of the parameter's own type, <c>M{"a": v}</c>, is a
    /// literal of the core type given to it. The way back is <see cref="IMap{TKey, TValue}.AsMap"/>.
    /// </summary>
    /// <remarks>
    /// <see cref="map{TKey, TValue}"/> itself is returned as it is. A defined map type is a struct whose one field is the map
    /// it is defined over, so the two have one layout. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static M MapToType<M, TKey, TValue>(map<TKey, TValue> literal) where M : IMap<TKey, TValue>, ISupportMake<M>, new() where TKey : notnull
    {
        if (typeof(M) == typeof(map<TKey, TValue>))
            return (M)(object)literal;

        return ViewAsWrapper<map<TKey, TValue>, M>(ref literal);
    }

    /// <summary>
    /// Go's <c>C(c)</c> with <c>C ~chan E</c>, for a value of the parameter's core channel type: the same channel as a
    /// <typeparamref name="C"/>. The way back is <see cref="IChannel{T}.AsChannel"/>.
    /// </summary>
    /// <remarks>
    /// As <see cref="MapToType{M, TKey, TValue}"/>. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static C ChanToType<C, T>(channel<T> value) where C : IChannel<T>, ISupportMake<C>, new()
    {
        if (typeof(C) == typeof(channel<T>))
            return (C)(object)value;

        return ViewAsWrapper<channel<T>, C>(ref value);
    }

    // The value a defined type's wrapper holds as its one field, read as the wrapper. Go gives a type parameter with a map or
    // channel core no other type argument, and a type of another shape is refused by name rather than read as what it is not.
    private static TWrapper ViewAsWrapper<TCore, TWrapper>(ref TCore value)
    {
        if (!typeof(TWrapper).IsValueType || Unsafe.SizeOf<TWrapper>() != Unsafe.SizeOf<TCore>())
            throw new System.InvalidOperationException($"{typeof(TWrapper).FullName} is not a type defined over {typeof(TCore).FullName}");

        return Unsafe.As<TCore, TWrapper>(ref value);
    }
}
