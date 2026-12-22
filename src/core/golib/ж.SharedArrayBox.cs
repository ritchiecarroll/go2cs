// ж.SharedArrayBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using go.golib;

namespace go;

/// <summary>
/// A pointer to an array converted to a pointer to another array type of the same elements: Go's
/// <c>(*[3]int)(&amp;b)</c> and <c>(*sib)(&amp;b)</c> with <c>type arr [3]int</c>, <c>type sib [3]int</c> and <c>b</c> an
/// <c>arr</c>, and <c>(*arr)(&amp;a)</c> with <c>a</c> a <c>[3]int</c>.
/// </summary>
/// <remarks>
/// <para>
/// It holds a value of the destination type over the source's own elements (<see cref="IGoArrayStorage{TSelf, E}"/>). A Go
/// array's elements never move once they exist (an assignment to the array copies into them,
/// docs/phase4/DESIGN-array-reassign-in-place.md), so what either pointer writes the other reads.
/// </para>
/// <para>
/// Like every pointer to an array it is compared and hashed by where the elements start (ж.ArrayIdentity.cs). What is the
/// source's own: its number and token, so <c>unsafe.Pointer(p) == unsafe.Pointer(&amp;x.f)</c> for a converted
/// <c>&amp;x.f</c>; its allocation and referent, so a weak pointer, a cleanup or a finalizer made from <c>p</c> follows the
/// variable and not this box; and a conversion back, which answers the source itself (<see cref="IReinterpretView"/>).
/// The box is never nil: a nil pointer converts to the destination type's nil before one is made.
/// </para>
/// </remarks>
internal sealed class SharedArrayBox<T> : ж<T>, IReinterpretView, IPointerNumberForwarder
{
    // The pointer converted: the first box of the chain that is not itself a conversion.
    private readonly object m_source;

    private T m_view;

    private SharedArrayBox(object source, T view)
        : base(isNull: false)
    {
        m_source = source;
        m_view = view;

        // The box only: the elements are the source's.
        AllocationCounter.Count();
    }

    /// <summary><paramref name="box"/>, not nil, as a pointer to <typeparamref name="T"/>, an array type of the same elements.</summary>
    internal static ж<T>? TryOver<TSrc>(ж<TSrc> box) =>
        TryOver(ReinterpretAliasing.UltimateRoot(box), GoArrayShape<TSrc>.Of!.Share(ref box.Value));

    /// <summary>
    /// The pointer <paramref name="root"/> as a pointer to <typeparamref name="T"/> over <paramref name="elements"/>, or null
    /// where <typeparamref name="T"/> is not an array of those elements or declares another length, which Go's own pointer
    /// conversion never asks for.
    /// </summary>
    internal static ж<T>? TryOver(object root, in SharedElements elements) =>
        GoArrayShape<T>.Of is { } shape && elements.Backing?.GetType().GetElementType() == shape.Element &&
        (shape.DeclaredLength < 0 || shape.DeclaredLength == elements.Length)
            ? new SharedArrayBox<T>(root, shape.Over(elements))
            : null;

    /// <inheritdoc/>
    public override ref T Value => ref m_view;

    /// <inheritdoc/>
    public override ref T ValueSlot => ref m_view;

    object? IReinterpretView.ReinterpretRoot => m_source;

    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <inheritdoc/>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    /// <inheritdoc/>
    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    // m_view is a header in storage, unlike the other forwarding boxes' pointee.
    private protected override bool HasNoArrayStart => false;

    /// <inheritdoc/>
    public override bool Equals(ж<T>? other)
    {
        if (ReferenceEquals(this, other))
            return true;

        return other is not null && TryArrayEquals(other, out bool sameArray) && sameArray;
    }

    /// <inheritdoc/>
    public override int GetHashCode() => TryArrayHash(out int hash) ? hash : m_source.GetHashCode();
}
