// PullSeq.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;

namespace go.golib;

// The sequence function of a C# iterator stands for the iterator, as Go's func value stands for its literal.
internal interface IPullSeq
{
    Delegate Iterator { get; }
}

/// <summary>
/// What is common to the two forms of a pull sequence.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class PullSeq
{
    /// <summary>
    /// The delegate whose method is the function <paramref name="fn"/> names: <see cref="GoFuncPair.Underlying"/>, and
    /// through the sequence function of a C# iterator to the iterator.
    /// </summary>
    public static Delegate Function(Delegate fn)
    {
        Delegate underlying = GoFuncPair.Underlying(fn);

        return underlying.Target is IPullSeq sequence ? sequence.Iterator : underlying;
    }
}

/// <summary>
/// An iterator function converted to a C# iterator: <see cref="Push"/> is the Go sequence function over it, and a
/// <c>foreach</c> over that sequence enumerates <see cref="Body"/> itself.
/// </summary>
/// <typeparam name="V">Type of value.</typeparam>
/// <param name="body">The C# iterator.</param>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class PullSeq<V>(Func<IEnumerable<V>> body) : IPullSeq
{
    Delegate IPullSeq.Iterator => Body;

    /// <summary>
    /// The C# iterator.
    /// </summary>
    public Func<IEnumerable<V>> Body { get; } = body;

    /// <summary>
    /// Calls <paramref name="yield"/> with each value until it answers <c>false</c>.
    /// </summary>
    /// <param name="yield">Go's yield function.</param>
    public void Push(Func<V, bool> yield)
    {
        foreach (V value in Body())
        {
            if (!yield(value))
                return;
        }
    }
}

/// <summary>
/// The two-value form of <see cref="PullSeq{V}"/>.
/// </summary>
/// <typeparam name="K">Type of first value.</typeparam>
/// <typeparam name="V">Type of second value.</typeparam>
/// <param name="body">The C# iterator.</param>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class PullSeq2<K, V>(Func<IEnumerable<(K, V)>> body) : IPullSeq
{
    Delegate IPullSeq.Iterator => Body;

    /// <inheritdoc cref="PullSeq{V}.Body"/>
    public Func<IEnumerable<(K, V)>> Body { get; } = body;

    /// <inheritdoc cref="PullSeq{V}.Push"/>
    public void Push(Func<K, V, bool> yield)
    {
        foreach ((K key, V value) in Body())
        {
            if (!yield(key, value))
                return;
        }
    }
}
