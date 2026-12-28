// ж.InterfaceHeaderBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using go.golib;
using static go.golib.InterfaceHeaderBox;
using static go.golib.InterfaceHeaderShape;

namespace go;

/// <summary>
/// The INTERFACE-HEADER reinterpretation: <c>(*eface)(unsafe.Pointer(&amp;i))</c> over an interface variable, Go's
/// (Type, Data) view of it, emitted as <c>Ꮡi.Reinterpret&lt;any, eface&gt;()</c>. protobuf's protoreflect reads it
/// (<c>typeOf</c>, <c>valueOfIface</c>) and writes it whole (<c>getIface</c>); reflect2 reads it, and its go2cs fork
/// writes it whole (COORD ruling 2026-12-06, option 1).
/// </summary>
/// <remarks>
/// <para>
/// An interface here is one object reference, not Go's two words, so the address route refused the pair ("its CLR
/// layout is not its Go layout"). This box MATERIALIZES the header from the live interface, anew when it changed (HeaderViewBox), as the
/// slice and string header boxes do:
/// </para>
/// <list type="bullet">
/// <item>TYPE is an <c>unsafe.Pointer</c> to the canonical <c>*abi.Type</c> of the dynamic type, the descriptor
/// <c>reflect.TypeOf</c> hands out, so one type has one word and reflect2's <c>unpackEFace(x).rtype ==
/// unpackEFace(reflect.TypeOf(x)).data</c> holds. golib is below <c>internal/abi</c>, which registers the descriptor
/// provider (<see cref="InterfaceHeaders.Register"/>); a nil interface reads nil.</item>
/// <item>DATA of a Go POINTER is the pointer itself, the box. A named pointer type (<c>type P *T</c>), which go2cs emits
/// as a generated struct over the <c>ж&lt;T&gt;</c>, is a pointer too: its Data is the box the struct holds, nil
/// for P's nil, so <c>unpackEFace(P(p)).data == unsafe.Pointer(p)</c> as in Go (COORD 2026-12-08). Every other dynamic
/// type reads a pointer to a fresh box holding a copy of the value. That box is new on each read, so such a Data word has no stable identity, where Go's
/// is stable per interface value. A map, chan, func or one-pointer struct, a DIRECT interface type in Go, reads this
/// way too: its Go word is the value itself, which golib's reference types cannot be an unsafe.Pointer to. The word of
/// a map, chan or func still has the one NUMBER Go's has (<see cref="InterfaceWordCopy"/>).</item>
/// </list>
/// <para>
/// WRITES commit through <see cref="OnHeaderStore"/>: a WHOLE store, <c>*(*eface)(unsafe.Pointer(&amp;i)) = h</c>,
/// which the converter emits as <see cref="HeaderStore.Store{T}"/>. The interface becomes the value the two words name:
/// nil for a nil Type; for a pointer type, the box Data carries (nil Data, that type's nil pointer), wrapped into the
/// class of a named pointer type, whose nil is that type's canonical nil instance; otherwise a copy of
/// the value Data's box holds. A Data word that carries no box, the number reflect hands out (<c>Value.UnsafePointer</c>),
/// names the box that number resolves to, as reflect.NewAt resolves it, so the header and reflect are one pointer family
/// (COORD 2026-12-07). A Data word that points at a struct, under a pointer to the type of the node at the struct's
/// offset 0 (its first field), names that node, as reflect.NewAt resolves it (COORD 2026-12-18). A Data whose value is of
/// the Type's own kind, a float64 beside <c>type LNumber float64</c>, is that value under the Type (gopher-lua,
/// 2026-12-24), and a number of another kind and the same size gives its bits. A word this runtime did not mint, a Data
/// whose value is not of the Type, and a value that does not implement a non-empty source interface are refused by name.
/// </para>
/// <para>
/// A FIELD store (<c>e.rtype = r; e.data = d</c>, reflect2's packEFace) commits too: the converter follows it with
/// <see cref="HeaderStore.Commit{T}"/> wherever the pointer's struct is one its package views an interface through
/// (2026-12-21). One word at a time passes through headers no interface value has: a Type whose Data is still nil, or
/// still the old value's. A header one store left that way is HELD, as the slice header's L2: the header reads back its
/// own words, the interface keeps its last value, and the store of the other word commits the two. If that store leaves
/// words that name no value, it is refused by name, and so is a second store of the same word before the other's. A header
/// never completed changes nothing in the interface, where Go would read the memory at the word as the Type. A store
/// through a field's ADDRESS (<c>p := &amp;e.data; *p = d</c>) is still L1: the box refuses by name on its next access,
/// and says nothing when it is never touched again. A tuple assignment through two views,
/// <c>(*eface)(p).rtype, (*eface)(p).data = r, d</c>, reads both headers before either store: the second commit takes
/// the word it did not store from the first view, or from the interface that view has changed.
/// </para>
/// <para>
/// THE ITAB HEADER (2026-12-22, reflect2's IFaceToEFace, UnsafeIFaceType.UnsafeIsNil and assertType). A NON-EMPTY interface's first word in Go is an
/// <c>*itab</c>, whose second word is the type. A header declared that way, <c>struct{ itab *itab; data unsafe.Pointer }</c>
/// with <c>itab struct{ inter, rtype unsafe.Pointer }</c>, reads a pointer to an itab holding the same type word: nil for a
/// nil interface, and one pointer per (interface type, dynamic type), as in Go. Its first field, Go's <c>*interfacetype</c>, reads nil: golib has no such descriptor. A store takes the type from
/// the itab stored.
/// </para>
/// <para>
/// SCOPE. The source is a variable of <c>any</c> or an interface type, known by its box and that type, so the header is
/// compiled once per header type. <typeparamref name="TDst"/> is a value type with
/// exactly two non-blank instance fields, in declaration order Type then Data: both the <c>unsafe.Pointer</c> class; or,
/// over a non-empty interface only, a pointer to a struct of exactly two <c>unsafe.Pointer</c> fields and an <c>unsafe.Pointer</c>;
/// or, over <c>any</c> only, a <c>uintptr</c> and an <c>unsafe.Pointer</c> (puzpuzpuz/xsync's <c>iface</c>): the Type word's number;
/// or a pointer to another type and an <c>unsafe.Pointer</c> (goccy/go-json's <c>typ *runtime.Type</c>), whose first word is one
/// pointer per descriptor, to compare, keep and store. Over a non-empty interface, where Go has an itab, it is the type
/// too, as an <c>unsafe.Pointer</c> first word is, and an itab's field read through it panics by name.
/// A blank field is admitted only when it is an EMPTY array (protobuf's <c>_ [0]any</c>), so the two words sit at Go
/// offsets 0 and 8. The standard library's own typed shapes (abi.EmptyInterface, runtime's eface: a <c>*abi.Type</c> first word) are
/// not admitted, and nothing in the standard library reaches this box.
/// </para>
/// </remarks>
internal sealed class InterfaceHeaderBox<TDst> : HeaderViewBox<TDst>, IHeaderView, IHeaderCommit
{
    void IHeaderCommit.CommitField() => OnHeaderFieldStore();

    // The caller has asked it whether the header reads the variable's type (InterfaceHeaderShape.AppliesTo).
    private static InterfaceHeaderShape Shape => HeaderShape<TDst>.Of!;

    /// <summary>The header of the variable <paramref name="source"/> names, whose type is the interface <paramref name="face"/> (<see cref="InterfaceHeaderShape.AppliesTo"/>).</summary>
    internal static ж<TDst> Mint(IGoReflectBox source, Type face) => new InterfaceHeaderBox<TDst>(source, face);

    IGoReflectBox IHeaderView.Variable => m_source;

    private readonly IGoReflectBox m_source;  // the interface variable's box, read and written through its untyped slot
    private readonly Type m_face;             // that variable's type
    private TDst m_handedOut = default!;
    private bool m_materialized;
    private bool m_held;         // the header holds words a field store left naming no value, which the interface does not show
    private bool m_typeStored;   // the words field stores have written since a pair of them last named a value
    private bool m_dataStored;
    private object? m_storedOver; // the interface's value after the last field store
    private object? m_read;       // the interface's value the header was last materialized from, or committed

    private InterfaceHeaderBox(IGoReflectBox source, Type face)
    {
        m_source = source;
        m_face = face;
        AllocationCounter.Count();
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the value is materialized on demand, as the other header boxes' is.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The header is the interface variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    // One interface variable, one header pointer: by its box, or by the variable's order token, since the number conversion
    // mints a new alias box for a field each time it reaches it.
    public override bool Equals(ж<TDst>? other) =>
        other is InterfaceHeaderBox<TDst> header && (ReferenceEquals(header.m_source, m_source) || header.PointerOrderToken == PointerOrderToken);

    public override int GetHashCode() => PointerOrderToken.GetHashCode();

    /// <summary>
    /// Commits the header's two words to the interface variable (see the remarks): nil for a nil Type; a pointer type's
    /// box from Data, wrapped for a named pointer type; otherwise a copy of the value Data's box holds. Anything else is
    /// refused by name.
    /// </summary>
    public override void OnHeaderStore()
    {
        object boxed = m_value!;

        if (Commit(m_source, m_face, Shape.TypeWordOf(Shape.TypeField(boxed)), Shape.DataWordOf(Shape.DataField(boxed))) is { } reason)
            throw Refusal(reason);

        Release();
        m_read = m_source.ReadBoxSlot();
        m_handedOut = m_value;
        Stale();
    }

    /// <summary>
    /// The commit after a store of ONE word, <c>e.rtype = r</c>: as <see cref="OnHeaderStore"/> where the two words name a
    /// value. Where they do not, the header is held until the other word is stored, and refused by name once both have been.
    /// </summary>
    internal override void OnHeaderFieldStore()
    {
        object boxed = m_value!, handedOut = m_handedOut!;
        object? typeField = Shape.TypeField(boxed), dataWord = Shape.DataField(boxed);
        object? typeHandedOut = Shape.TypeField(handedOut);
        bool typeStored = Shape.TypeIsNumber ? !Equals(typeField, typeHandedOut) : !ReferenceEquals(typeField, typeHandedOut);
        bool dataStored = !ReferenceEquals(dataWord, Shape.DataField(handedOut));

        // A tuple assignment through two views reads both before it stores through either, so the word this view did not
        // store may be the other view's: it is read again, as the one header in Go's memory would give it.
        if (typeStored != dataStored && (HeaderPending.HoldsOther(this) || !ReferenceEquals(m_source.ReadBoxSlot(), m_read)))
        {
            m_value = m_handedOut;
            Stale();
            Refresh();
            boxed = m_value!;

            if (typeStored)
            {
                Shape.SetTypeField(boxed, typeField);
                dataWord = Shape.DataField(boxed);
            }
            else
            {
                Shape.SetDataField(boxed, dataWord);
                typeField = Shape.TypeField(boxed);
            }

            m_value = (TDst)boxed;
        }

        object? typeWord = Shape.TypeWordOf(typeField);
        dataWord = Shape.DataWordOf(dataWord);
        bool again = (dataStored && m_dataStored || typeStored && m_typeStored) && m_held && !IsNilWord(typeWord) && !IsNilWord(dataWord);
        m_typeStored |= typeStored;
        m_dataStored |= dataStored;

        // A Data stored ahead of its Type sits beside a nil Type, which names the nil interface and would drop the Data.
        bool dataFirst = !m_typeStored && IsNilWord(typeWord) && !IsNilWord(dataWord);
        string? reason = dataFirst ? "its Type word is nil" : Commit(m_source, m_face, typeWord, dataWord);

        bool pair = m_typeStored && m_dataStored;

        // One word stored again beside another value's word: no value came of the first store, and a program that keeps the
        // header's pointer and stores one word for each value it makes has read the old value since. Beside a nil word there
        // was nothing to read, in Go either.
        if (reason is not null && (pair || again))
            throw Refusal(reason);

        // One word that names a value beside the other, a pointer Type beside a nil Data, commits and still counts as the
        // first of a pair, so a second word that names none is refused rather than held.
        if (pair)
            Release();

        // Where the words name no value yet they stay in the header, and the interface keeps its last value.
        m_held = reason is not null;
        m_storedOver = m_read = m_source.ReadBoxSlot();
        m_handedOut = m_value;
        Stale();

        // The next view of the interface, `(*eface)(unsafe.Pointer(&i)).data = d`, takes the held words over.
        if (m_held)
            HeaderPending.Hold(this);
        else
            HeaderPending.Release(this);
    }

    private void Release()
    {
        m_held = false;
        m_typeStored = false;
        m_dataStored = false;
        m_storedOver = null;
        HeaderPending.Release(this);
    }

    // The words another view of the same interface was given and the interface does not show (HeaderPending).
    private void TakeOver(InterfaceHeaderBox<TDst> box)
    {
        (m_value, m_handedOut, m_materialized) = (box.m_value, box.m_handedOut, box.m_materialized);
        (m_held, m_typeStored, m_dataStored, m_storedOver) = (box.m_held, box.m_typeStored, box.m_dataStored, box.m_storedOver);
        m_read = box.m_read;

        // The other view starts again from the interface, or takes the words back.
        (box.m_materialized, box.m_held, box.m_typeStored, box.m_dataStored, box.m_storedOver) = (false, false, false, false, null);
        box.Stale();
    }

    private void RefuseLostStore()
    {
        if (m_materialized && !EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut))
            throw new PanicException($"interface header written through a reinterpretation: a {typeof(TDst).Name} built over an interface had a word stored where nothing commits it, so the interface keeps its old value: through a field's address, in a for clause, beside an assignment to the interface, or in a package that is only handed the header's pointer (store to the field in a statement of its own where that pointer is made, or write the header whole there)");
    }

    // The words are those of the interface value read last, and no other view of the variable holds words for this one.
    protected override bool IsCurrent() =>
        ReferenceEquals(m_source.ReadBoxSlot(), m_read) && !HeaderPending.HoldsOther(this) && EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut);

    protected override void Build()
    {
        RefuseLostStore();

        if (HeaderPending.Take(this) is { } earlier)
        {
            TakeOver(earlier);
            RefuseLostStore();
        }

        // ReadBoxSlot reads the slot: an interface variable holding nil is a real slot, which Value refuses as a nil dereference.
        object? value = m_read = m_source.ReadBoxSlot();

        // A held header shows its own words until the variable moves under it: then the variable's words win, as a direct
        // assignment to a Go interface overwrites its header.
        if ((m_typeStored || m_dataStored) && !ReferenceEquals(value, m_storedOver))
            Release();

        if (m_held)
            return;

        m_value = m_handedOut = (TDst)Shape.Fill(default(TDst)!, value, m_face);
        m_materialized = true;
    }

    private PanicException Refusal(string reason)
    {
        m_materialized = false;
        Release();
        Stale();

        return Shape.Refusal(m_face, reason);
    }
}
