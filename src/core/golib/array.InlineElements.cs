// array.InlineElements.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go;

public readonly partial struct array<T>
{
    /// <summary>
    /// The array of <paramref name="select"/>'s values of the elements. The converter writes it where an array of arrays goes into
    /// one held inline, <c>h.M = m.ΔSelect(static e => (array4&lt;int32&gt;)e)</c>: the elements there are inline arrays themselves. The
    /// way back is the member's own <c>ΔSelect</c>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public array<U> ΔSelect<U>(Func<T, U> select)
    {
        U[] selected = AllocationCounter.NewArray<U>(Length);

        for (int i = 0; i < selected.Length; i++)
            selected[i] = select(this[i]);

        return new array<U>(selected);
    }
}
