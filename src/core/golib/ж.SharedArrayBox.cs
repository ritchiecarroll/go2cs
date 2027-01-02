// ж.SharedArrayBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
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
/// It is the source pointer read as another type, so it has no identity of its own: its token, allocation, referent and
/// number are the source's. Its value is a header over the source's elements, so its equality and hash are those of every
/// pointer to an array, where the array starts (ж.ArrayIdentity.cs): two conversions of one pointer are equal and are one map
/// key, and so is a pointer made another way, <c>(*[3]int)(b[:])</c>. Converting back answers the source itself
/// (<see cref="IReinterpretView"/>). The box is never nil: a nil pointer converts to the destination type's nil before one
/// is made.
/// </para>
/// </remarks>
internal sealed class SharedArrayBox<T> : ж<T>, IArrayPointer, IReinterpretView, IPointerNumberForwarder
{
    // The pointer converted: the first box of the chain that is not itself a conversion.
    private readonly object m_source;

    private T m_view;

    // Whether the source is the pointer to an array of arrays held inline in its struct, and the view was made for this pointer: its
    // elements are windows on the rows (GoInlineArrayDoor.WindowOver). The place of their storage is the field's then, and not its own.
    private readonly bool m_ofInlineRows;

    private SharedArrayBox(object source, T view, bool ofInlineRows = false)
        : base(isNull: false)
    {
        m_source = source;
        m_view = view;
        m_ofInlineRows = ofInlineRows;

        // The box only: the elements are the source's.
        AllocationCounter.Count();
    }

    /// <summary><paramref name="box"/>, not nil, as a pointer to <typeparamref name="T"/>, an array type of the same elements.</summary>
    internal static ж<T>? TryOver<TSrc>(ж<TSrc> box) =>
        TryOver(ReinterpretAliasing.UltimateRoot(box), GoArrayShape<TSrc>.Of!.Share(ref box.Value), box is SharedArrayBox<TSrc> { m_ofInlineRows: true });

    /// <summary>
    /// The pointer <paramref name="root"/> as a pointer to <typeparamref name="T"/> over <paramref name="elements"/>, or null
    /// where <typeparamref name="T"/> is not an array of those elements or declares another length, which Go's own pointer
    /// conversion never asks for.
    /// </summary>
    internal static ж<T>? TryOver(object root, in SharedElements elements, bool ofInlineRows = false) =>
        GoArrayShape<T>.Of is { } shape && elements.Backing?.GetType().GetElementType() == shape.Element &&
        (shape.DeclaredLength < 0 || shape.DeclaredLength == elements.Length)
            ? new SharedArrayBox<T>(root, shape.FromElements(elements), ofInlineRows)
            : null;

    /// <summary>The pointer to an array of arrays that <paramref name="fieldBox"/>'s struct holds inline, with <paramref name="rows"/>, windows on them.</summary>
    internal static ж<T> OfInlineRows(object fieldBox, T rows) => new SharedArrayBox<T>(fieldBox, rows, ofInlineRows: true);

    /// <summary><paramref name="pointer"/>'s place as a pointer to <paramref name="window"/>, a part of its array from the start on.</summary>
    internal static ж<T> Shorter(ж<T> pointer, T window) => pointer is SharedArrayBox<T> { m_ofInlineRows: true } rows ? OfInlineRows(rows.m_source, window) : new StandardBox<T>(window);

    /// <inheritdoc/>
    public override ref T Value => ref m_view;

    /// <inheritdoc/>
    public override ref T ValueSlot => ref m_view;

    object? IReinterpretView.ReinterpretRoot => m_source;

    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    private protected override bool NumberIsItsPlace => m_source is IFieldHolder { NumberIsItsPlace: true };

    private protected override nuint registerPlace() => ((INilPointer)m_source).Number();

    /// <inheritdoc/>
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <inheritdoc/>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    /// <inheritdoc/>
    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    private protected override object? ViewSource => m_source;

    private protected override object CopyOver(object? source, nuint address) => new SharedArrayBox<T>(source!, m_view, m_ofInlineRows);

    /// <inheritdoc/>
    public override bool Equals(ж<T>? other)
    {
        if (other is null)
            return false;

        if (ReferenceEquals(this, other))
            return true;

        if (TryNativeIdentityEquals(other, out bool place))
            return place;

        if (m_ofInlineRows && other is SharedArrayBox<T> { m_ofInlineRows: true } same)
            return PointerOrderToken == same.PointerOrderToken && SameArrayLength(same);

        return TryArrayEquals(other, out bool sameArray) ? sameArray : other is SharedArrayBox<T> view && m_source.Equals(view.m_source);
    }

    /// <inheritdoc/>
    public override int GetHashCode() => m_ofInlineRows ? PointerOrderToken.GetHashCode() : TryArrayHash(out int hash) ? hash : m_source.GetHashCode();

    private protected override object? ArrayInVariable => m_ofInlineRows ? this : null;

    bool IArrayPointer.IsPlaceExact => m_ofInlineRows;

    object? IArrayPointer.RowsIn => m_ofInlineRows ? m_source : null;

    // The number is forwarded, and the value is an array in storage all the same.
    private protected override bool HasNoArrayStart => false;
}
