// ж.SliceWordBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// A pointer to the length or the capacity of a slice variable, Go's second and third word of it: <c>&amp;h.Len</c> of a header
/// laid over the slice, or <c>(*int)(unsafe.Add(unsafe.Pointer(&amp;b), 8))</c>.
/// </summary>
/// <remarks>
/// golib's slice keeps both as integers of its own, so the pointer names them in the variable: a store through it is a store to
/// the slice, with nothing to commit afterwards. A header box gives its fields as copies (<see cref="SliceHeaderBox{TDst}"/>),
/// and a store through a pointer to one was lost. The slice's data word is a reference here and has no such pointer.
/// </remarks>
internal sealed class SliceWordBox : ж<nint>
{
    private const nuint WordSize = 8;

    private readonly object m_slice; // the slice variable's box
    private readonly int m_word;     // 1 its length, 2 its capacity

    private SliceWordBox(object slice, int word)
    {
        (m_slice, m_word) = (slice, word);
        AllocationCounter.Count();
    }

    /// <summary>
    /// The pointer to word <paramref name="word"/> of the slice variable <paramref name="box"/> names, or null for the data word
    /// and for a variable that is no slice in managed storage.
    /// </summary>
    internal static SliceWordBox? Of(object box, int word) =>
        word is 1 or 2 && box is IReinterpretSource source and INilPointer { IsNilPointer: false } and IGoReflectBox { NativeAddress: 0 } && KeepsWords(source.PointeeType, source.PointeeSize)
            ? new SliceWordBox(box, word)
            : null;

    // A slice, or a defined slice type, whose one field is the slice.
    private static bool KeepsWords(Type type, int size) =>
        type.IsValueType && GoReflect.SliceTypeUnder(type) is not null && size == Unsafe.SizeOf<slice<byte>>();

    public override ref nint Value => ref slice<byte>.WordOf(ref Unsafe.As<byte, slice<byte>>(ref ((IReinterpretSource)m_slice).RawSlot), m_word);

    public override ref nint ValueSlot => ref Value;

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // The variable holds a reference, so nothing holds it still.
    public override PointerStorage StorageKind => PointerStorage.None;

    public override nuint PointerOrderToken => unchecked(((INilPointer)m_slice).PointerOrderToken + (nuint)m_word * WordSize);

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_slice).ReferentObject;

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(m_slice);

    public override bool Equals(ж<nint>? other) => other is SliceWordBox word && word.m_word == m_word && word.m_slice.Equals(m_slice);

    public override int GetHashCode() => System.HashCode.Combine(m_slice, m_word);
}
