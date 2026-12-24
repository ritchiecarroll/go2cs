// ж.NilChanBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System.ComponentModel;

namespace go;

/// <summary>
/// A nil pointer to a channel that carries the channel's direction, as <see cref="IGoArrayDimsPointer"/> carries an
/// array's lengths: <c>channel&lt;T&gt;</c> is one managed type for <c>chan T</c>, <c>chan&lt;- T</c> and
/// <c>&lt;-chan T</c>, and there is no channel behind a nil pointer to ask.
/// </summary>
internal interface IGoChanPointer
{
    /// <summary>The cargo of the channel type, outermost direction first.</summary>
    ChanCargo Cargo { get; }
}

/// <summary>A nil <see cref="StandardBox{T}"/> with the cargo of the channel type it points at.</summary>
/// <typeparam name="T">Pointee type: a golib <c>channel&lt;E&gt;</c>, or a pointer that reaches one.</typeparam>
internal sealed class NilChanBox<T>(ChanCargo cargo) : StandardBox<T>(nil), IGoChanPointer
{
    /// <inheritdoc />
    public ChanCargo Cargo => cargo;
}

public abstract partial class ж<T>
{
    /// <summary>
    /// The canonical typed nil for a pointer to a channel with a direction, what <c>(*chan&lt;- E)(nil)</c> is: one
    /// instance for each <typeparamref name="T"/> and cargo, for <see cref="NilBoxOfDims"/>'s reason.
    /// </summary>
    /// <param name="cargo">The channel type's cargo; without one the plain typed nil answers.</param>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<T> NilBoxOfChan(ChanCargo? cargo)
    {
        if (cargo is null)
            return NilBox;

        string key = $"{string.Join(',', cargo.DirChain ?? [])}|{string.Join(',', cargo.ElemDims ?? [])}|{string.Join(',', cargo.KeyDims ?? [])}";

        return (ж<T>)GoBoxTables.NilChanBoxes.GetOrAdd((typeof(T), key), static (_, cargo) => new NilChanBox<T>(cargo), cargo);
    }
}
