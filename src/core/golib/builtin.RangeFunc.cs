// builtin.RangeFunc.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.ComponentModel;
using go.golib;

namespace go;

public static partial class builtin
{
    /// <summary>
    /// Enumerates over a yield function, for a loop whose <paramref name="loop"/> tells the function a panic in its
    /// body from a <c>break</c>.
    /// </summary>
    /// <param name="enumerator">Yield function.</param>
    /// <param name="loop">The loop, which the converter makes and names in its exception filter.</param>
    /// <returns>Enumerable range of values.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static IEnumerable<object> range(Action<Func<bool>> enumerator, RangeFuncLoop loop)
    {
        return new YieldFunctionEnumerable<object>(yield => enumerator(() => yield(null!)), loop);
    }

    /// <inheritdoc cref="range(Action{Func{bool}}, RangeFuncLoop)"/>
    /// <typeparam name="T">Type of enumeration.</typeparam>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static IEnumerable<T> range<T>(Action<Func<T, bool>> enumerator, RangeFuncLoop loop)
    {
        return new YieldFunctionEnumerable<T>(enumerator, loop);
    }

    /// <inheritdoc cref="range(Action{Func{bool}}, RangeFuncLoop)"/>
    /// <typeparam name="T1">First enumeration type.</typeparam>
    /// <typeparam name="T2">Second enumeration type.</typeparam>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static IEnumerable<(T1, T2)> range<T1, T2>(Action<Func<T1, T2, bool>> enumerator, RangeFuncLoop loop)
    {
        return new YieldFunctionEnumerable<(T1, T2)>(yield => enumerator((k, v) => yield((k, v))), loop);
    }
}
