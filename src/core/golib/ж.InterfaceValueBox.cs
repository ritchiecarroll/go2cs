// ж.InterfaceValueBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

/// <summary>What <see cref="InterfaceValueBox{TDst}"/> asks of an <see cref="InterfaceHeaderBox{TDst}"/> whose header type it does not name.</summary>
internal interface IInterfaceHeader
{
    /// <summary>The interface variable's header, a boxed copy of the struct: read from it, or stored to it whole.</summary>
    object Header { get; set; }
}

/// <summary>
/// An interface read OUT OF a header the program built, <c>*(*any)(unsafe.Pointer(&amp;h))</c> with
/// <c>h := eface{typ: t, ptr: p}</c>: the reverse of <see cref="InterfaceHeaderBox{TDst}"/>. Decoders that keep a value as its
/// type word and its address make the interface they hand out this way (goccy/go-json, reflect2).
/// </summary>
/// <remarks>
/// The pointer follows the header: each read takes the two words the header holds then and builds the interface a whole store
/// of them builds (<see cref="InterfaceHeaderBox{TDst}.OnHeaderStore"/>), so the shapes and the refusals are that box's. An
/// interface stored through the pointer is written back to the header by <see cref="OnHeaderStore"/>, which the converter
/// calls after <c>*(*any)(unsafe.Pointer(&amp;h)) = v</c>. One stored any other way reaches the header at the pointer's next use,
/// and the conversion warns where that can happen (GO2CS2029).
/// </remarks>
internal sealed class InterfaceValueBox<TDst> : ж<TDst>, IGoReflectBox, IPointerNumberForwarder, IReinterpretView
{
    private readonly IGoReflectBox m_source;
    private readonly Func<IGoReflectBox, Type, object?> m_headerOf;   // the header box over an interface variable
    private TDst m_value = default!;
    private TDst m_handedOut = default!;

    /// <summary>
    /// A pointer to the <typeparamref name="TDst"/> whose header <paramref name="source"/> points at. The caller has asked
    /// <see cref="InterfaceHeaderBox{TDst}.AppliesTo"/> of the header's type.
    /// </summary>
    internal InterfaceValueBox(IGoReflectBox source, Func<IGoReflectBox, Type, object?> headerOf)
    {
        (m_source, m_headerOf) = (source, headerOf);
        AllocationCounter.Count();
    }

    private IInterfaceHeader HeaderOver(ж<TDst> variable) => (IInterfaceHeader)m_headerOf(variable, typeof(TDst))!;

    public override ref TDst Value
    {
        get
        {
            TDst named = Named();

            // Any number of goroutines may read, and one that is handed the same pointer as the last writes nothing.
            if (ReferenceEquals(named, m_handedOut) && ReferenceEquals(m_value, m_handedOut))
                return ref m_value;

            lock (this)
            {
                // One stored since the last access, which no statement wrote to the header.
                if (!ReferenceEquals(m_value, m_handedOut))
                {
                    OnHeaderStore();
                    named = Named();
                }

                m_handedOut = m_value = named;
            }

            return ref m_value;
        }
    }

    // The interface the header names now.
    private TDst Named()
    {
        ж<TDst> variable = new StandardBox<TDst>(default(TDst)!);
        HeaderOver(variable).Header = m_source.ReadBoxSlot()!;
        return variable.ValueSlot;
    }

    public override ref TDst ValueSlot => ref Value;

    /// <summary>Writes the words of the interface stored through this pointer to the header.</summary>
    public override void OnHeaderStore()
    {
        m_source.WriteBoxSlot(HeaderOver(new StandardBox<TDst>(m_value)).Header);
        m_handedOut = m_value;
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the value is built on demand, as the other header boxes' are.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The header variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    private protected override object? ViewSource => m_source;

    private protected override object CopyOver(object? source, nuint address) => new InterfaceValueBox<TDst>((IGoReflectBox)source!, m_headerOf);

    // `unsafe.Pointer(p)` is the header's address, and reads nothing out of the header.
    nuint IGoReflectBox.TransientSlotAddress() => m_source.TransientSlotAddress();

    nuint IGoReflectBox.NativeArgumentAddress() => m_source.NativeArgumentAddress();

    // Converted back to a pointer to the header, it is the header's own.
    object? IReinterpretView.ReinterpretRoot => m_source;

    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    public override bool Equals(ж<TDst>? other) => other is InterfaceValueBox<TDst> view && view.m_source.Equals(m_source);

    public override int GetHashCode() => m_source.GetHashCode();
}
