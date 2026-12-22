// builtin.MapLiterals.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Go's map literal of a type parameter's own type, <c>M{"a": v}</c> with <c>M ~map[K]V</c>: the entries of
    /// <paramref name="literal"/>, written as the parameter's core map type, held by an <typeparamref name="M"/>.
    /// </summary>
    /// <remarks>
    /// The literal is fresh and has no other name, so <see cref="map{TKey, TValue}"/> itself is returned as it is. A
    /// defined map type takes the entries into a map of its own. Converted code calls it; a program written in C# has no use for it.
    /// </remarks>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static M MapToType<M, TKey, TValue>(map<TKey, TValue> literal) where M : IMap<TKey, TValue>, ISupportMake<M>, new() where TKey : notnull
    {
        if (typeof(M) == typeof(map<TKey, TValue>))
            return (M)(object)literal;

        M result = make<M>(literal.Count);

        foreach (KeyValuePair<TKey, TValue> entry in (IDictionary<TKey, TValue>)literal)
            result[entry.Key] = entry.Value;

        return result;
    }
}
