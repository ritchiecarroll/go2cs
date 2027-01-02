// ж.ElemRefBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Threading;
using go.golib;
using static go.golib.PointerHelpers;

namespace go;

/// <summary>
/// The ARRAY/SLICE-ELEMENT reference kind — a pointer to an element of managed collection storage
/// (Go's <c>&amp;s[i]</c> / <c>&amp;arr[i]</c>). One of the four kinds of <see cref="ж{T}"/>
/// under the B1 per-kind split, in the ratified two-slots-collapsed shape
/// (<c>docs/phase4/DESIGN-zh-box-b1.md</c> §5, N3's resolution, pre-gate benched).
/// </summary>
/// <remarks>
/// <para>
/// CONSTRUCTION-TIME canonicalization: the constructor classifies the source through the same
/// five arms the old per-call <c>CanonicalElement</c> walked, and collapses the three arms whose
/// indexers ARE the canonical access — a backed <see cref="slice{T}"/>, a named
/// <see cref="ISlice{T}"/> view's unwrapped shared header, and an <see cref="array{T}"/> alias
/// window — into the FAST pair (<see cref="m_backing"/>, absolute <see cref="m_index"/>), which
/// is canonical AND deref-equivalent BY THE INDEXER DEFINITIONS. The arms that cannot prove
/// deref-equivalence (a <see cref="PinnedBuffer"/>, a null-backing slice, a foreign
/// <see cref="IArray"/> — whose <c>Source</c> may materialize a copy) keep the ORIGINAL
/// collection in <see cref="m_foreign"/>: deref goes through its own indexer exactly as before
/// the split, and identity canonicalizes per call exactly as before the split. Nothing is traded
/// silently — the <c>&amp;StringData</c> equality contract and the element identity win coexist.
/// </para>
/// <para>
/// Identity ops on the fast arm read the stored pair directly — the construction-time
/// canonicalization that halved the token/hash workloads in the design's §2.2 measurement.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed partial class ElemRefBox<T> : ж<T>, IArrayPointer, IRunElements, IInteriorPointer, IElementRun, INativeRooted, INativeViewAnchor, IHeldElement, ICgoWordElement, IElementStorageAnchor, IArrayElementStep, IConvertedPointer
{
    // The FAST arm: canonical backing + ABSOLUTE index, deref-equivalent by the indexer
    // definitions of the three arms that populate it. Null when the foreign arm is in effect.
    private readonly T[]? m_backing;

    // The FOREIGN arm: the ORIGINAL collection, deref'd through its own indexer as before the
    // split; identity ops canonicalize per call. Null when the fast arm is in effect.
    private IArray? m_foreign => m_backing is null ? (IArray?)m_other : null;

    // The foreign collection, or in the fast arm the pointer to the array that this element was made through (HeldArrays.cs).
    private object? m_other;

    // That pointer where the array is in a struct or in another array, and not a variable itself.
    private object? arrayInVariable => m_backing is null || (m_facts & ElementFacts.StartsVariable) != 0 ? null : m_other;

    private readonly nint m_index;

    // What this box has learnt, in the one byte that is free beside the base's fields: a field more is 8 bytes of every element's pointer.
    private ElementFacts m_facts;

    // Set by at() through a pointer to an array of a package variable; the fields above do not lead back to it.
    internal bool IsOfPackageVariable
    {
        get => (m_facts & ElementFacts.OfPackageVariable) != 0;
        set => m_facts = value ? m_facts | ElementFacts.OfPackageVariable : m_facts & ~ElementFacts.OfPackageVariable;
    }

    private protected override bool isOfPackageVariable => IsOfPackageVariable || m_backing is not null && (m_other as IRunElements)?.IsOfPackageVariable is true;

    // The place of the storage's element 0, for an element of the fast arm.
    private nuint storagePlace()
    {
        nuint place = HeldArrays.PlaceOfStart(m_backing!, (m_facts & ElementFacts.Told) != 0 ? null : m_other);
        m_facts |= ElementFacts.Told;
        return place;
    }

    // The field-view list (ж.Views.cs): `&a[i].f` asks of() of an element box, often a fresh one per
    // expression, so the weak-table fallback paid an insert under its lock on every such box.
    internal object? m_views;

    internal override ref object? ElementViews => ref m_views;

    // The native marshals' and header boxes' run source: the fast arm's backing and absolute index. The foreign arm has
    // no contiguous backing and answers none, except a ReadOnlyStringBacking, whose shadow is its canonical storage.
    Array? IElementRun.RunBacking => (Array?)m_backing ?? (m_foreign as ReadOnlyStringBacking)?.Source;

    nint IElementRun.RunIndex => m_index;

    // Create a new indexed reference into existing heap allocated collection storage. The fast
    // arm is taken ONLY for the three arms whose indexers ARE the canonical access (the ratified
    // §5 table) — a PinnedBuffer or a foreign IArray stays on the original-deref arm even when
    // its canonical storage happens to be a T[], because deref-equivalence is unproven there.
    internal ElemRefBox(IArray array, int index)
    {
        switch (array)
        {
            // ⚠ NOT `m_array is not null` alone. A NATIVE-backed slice carries `m_array = []` as its
            // sentinel -- non-null AND empty, and `[]` is the shared Array.Empty<T>() singleton -- so
            // this arm captured that empty array as the backing: every element read threw
            // IndexOutOfRange, and every native block canonicalized onto the SAME object, giving
            // unrelated blocks one storage identity. Sound until native-backed slices existed; a trap
            // after, in the family of the ISlice : IArray one. Q58.
            case slice<T> slice when !slice.IsNativeBacked && slice.m_array is not null:
                m_backing = slice.m_array;
                m_index = FastIndex(slice.m_array, slice.Low + index);
                break;

            case ISlice<T> view when view.Slice((nint)0, view.Length) is slice<T> shared && !shared.IsNativeBacked && shared.m_array is not null:
                m_backing = shared.m_array;
                m_index = FastIndex(shared.m_array, shared.Low + index);
                break;

            case array<T> { IsMemoryWindow: false, Source: not null } arr:
                m_backing = arr.Source;
                m_index = arr.Low + index;
                break;

            case IArray<T> { IsMemoryWindow: true } memory:
                m_other = memory[..];
                m_index = index;
                break;

            // A defined array type, `type Grid [2]Row`: an array<T> that the value makes once and keeps, behind a type of its own.
            case IGoArrayStorage and IArray<T> and not array<T> when ((IArray<T>)array)[..] is { IsNativeBacked: false, m_array: not null } elements:
                m_backing = elements.m_array;
                m_index = FastIndex(elements.m_array, elements.Low + index);
                break;

            default:
                m_other = array;
                m_index = index;
                break;
        }

        // The box only — the collection is the caller's, already charged when it was created.
        // Leaf-ctor counting per the B1 split — same charge as before it.
        AllocationCounter.Count();
    }

    // An element made through `holder`, a pointer to the array where the array is in a struct or in another array.
    internal ElemRefBox(IArray array, int index, object? holder) : this(array, index)
    {
        if (m_backing is not null)
            m_other = holder;
        else if (holder is not null)
            IsOfPackageVariable = ((IRunElements)holder).IsOfPackageVariable;
    }

    // The CONCRETE-header constructors (builtin's `Ꮡ(slice<T>, i)` / `Ꮡ(array<T>, i)` overloads,
    // 2026-09-05): the same fast arm the IArray ctor takes for these two kinds, reached WITHOUT
    // boxing the header on the way in — the IArray parameter above would box it again and hand back
    // exactly the temp the concrete overload exists to remove. A slice's backing is never null (a
    // nil slice carries an empty array), so the slice arm has no fallback; an array whose Source is
    // null (a zero-valued array header) keeps the foreign arm through its boxed self, as before.
    internal ElemRefBox(slice<T> slice, int index)
    {
        // "A slice's backing is never null" (above) holds for MANAGED slices and is exactly the
        // assumption a NATIVE-backed one breaks: its backing is the shared Array.Empty<T>(), so
        // capturing it would read an empty array and hand every native block one identity. The
        // concrete Ꮡ overloads route native slices to a NativeBox before they reach here, so this is
        // defence at the predicate rather than a live path -- but a future caller is one call away,
        // and the foreign arm is already the right answer for storage the GC does not own. Q58.
        if (slice.IsNativeBacked)
        {
            m_other = slice;
            m_index = index;
        }
        else
        {
            m_backing = slice.m_array;
            m_index = FastIndex(slice.m_array, slice.Low + index);
        }

        AllocationCounter.Count();
    }

    // A slice of a ZERO-SIZE element type carries ONE shared element (GoZeroSizeFacts<T>.Storage, a
    // one-slot array) whatever its length or window, so every element index names that slot: Go's
    // &s[i] is data + i*0. The absolute index would address slot i of a one-slot array and fault on
    // the first read or conversion. A zero-size slice over a REAL backing (a slice of an array<T>)
    // keeps its index, which is in range there.
    private static nint FastIndex(T[] backing, nint absoluteIndex)
    {
        return GoZeroSizeFacts<T>.IsZeroSize && ReferenceEquals(backing, GoZeroSizeFacts<T>.Storage) ? 0 : absoluteIndex;
    }

    // The PERSISTENT element boxes of array backings (P-256 R3, COORD ruling 2026-10-22): one box per
    // (backing, absolute index), kept for the backing's life, so `&a[i]` asked by two expressions answers
    // the SAME box and the field views cached on it (m_views) are found again. Fiat's p256Table.Select
    // reads `&table[i]` sixteen times a lookup and then three field views of each, and a fresh box per
    // expression re-minted all of them every time. Equality was already (backing, index), so Go's
    // `&a[i] == &a[i]` holds either way; this changes only how many objects answer it.
    //
    // SCOPED to an element type that has had a field view (BoxShape<T>.Slotted): only there does a
    // persistent box have views to keep. Every other T keeps a fresh box per expression and pays
    // nothing. The table is weak on the backing, so a backing nobody references is collected with its
    // boxes (the box -> backing reference sits inside the value, which a ConditionalWeakTable does not
    // count as a root).
    //
    // The slots come in chunks of ElementBoxChunk, each allocated on the first address taken inside it,
    // so a big array addressed once pays one reference per chunk plus one chunk, not one reference per
    // element: a [4096] array costs 64 chunk references and one 64-slot chunk on its first `&a[i]`.
    private const int ElementBoxChunk = 64;

    /// <summary>
    /// Go's <c>&amp;a[i]</c> for an array element, index already checked: the persistent box of
    /// (backing, absolute index) when <typeparamref name="T"/> is <see cref="BoxShape{T}.Slotted"/>,
    /// a fresh box otherwise.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static ж<T> OfArrayElement(array<T> array, int index)
    {
        T[]? backing = array.IsMemoryWindow ? null : array.Source;

        // outside the scope the call site keeps the inlined fresh box it had before the table existed
        if (!BoxShape<T>.Slotted || backing is null)
            return new ElemRefBox<T>(array, index);

        return persistentArrayElement(array, backing, index);
    }

    private static ж<T> persistentArrayElement(array<T> array, T[] backing, int index)
    {
        // One table for every element type (GoBoxTables). A backing array reached under a second element
        // type (array covariance) would find the first type's chunks; it keeps a fresh box.
        if (GoBoxTables.ArrayElementBoxes.GetValue(backing, static b => new ElemRefBox<T>?[(b.Length + ElementBoxChunk - 1) / ElementBoxChunk][]) is not ElemRefBox<T>?[]?[] chunks)
            return new ElemRefBox<T>(array, index);

        int slot = (int)array.Low + index;
        int chunkIndex = slot / ElementBoxChunk;

        // one chunk per range and one box per slot: a racing mint loses the exchange and takes the winner
        ElemRefBox<T>?[] chunk = chunks[chunkIndex] ?? Interlocked.CompareExchange(ref chunks[chunkIndex], new ElemRefBox<T>?[Math.Min(ElementBoxChunk, backing.Length - chunkIndex * ElementBoxChunk)], null) ?? chunks[chunkIndex]!;
        ref ElemRefBox<T>? box = ref chunk[slot % ElementBoxChunk];

        return box ?? Interlocked.CompareExchange(ref box, new ElemRefBox<T>(array, index), null) ?? box!;
    }

    internal ElemRefBox(array<T> array, int index)
    {
        if (array.IsMemoryWindow)
        {
            m_other = array[..];
            m_index = index;
        }
        else if (array.Source is not null)
        {
            m_backing = array.Source;
            m_index = array.Low + index;
        }
        else
        {
            m_other = array;
            m_index = index;
        }

        AllocationCounter.Count();
    }

    /// <inheritdoc/>
    public override ref T Value
    {
        get
        {
            if (m_backing is not null)
                return ref m_backing[m_index];

            if (m_foreign is IArray<T> typedArray)
                return ref typedArray[(int)m_index];

            throw new PanicException($"go2cs: pointer to an element of a {m_foreign?.GetType()}, which is not an array or slice of {typeof(T)}");
        }
    }

    /// <inheritdoc/>
    public override ref T ValueSlot
    {
        get
        {
            if (m_backing is not null)
                return ref m_backing[m_index];

            if (m_foreign is IArray<T> typedArray)
                return ref typedArray[(int)m_index];

            throw new PanicException($"go2cs: pointer to an element of a {m_foreign?.GetType()}, which is not an array or slice of {typeof(T)}");
        }
    }

    // A NATIVE-backed element's identity is its ADDRESS, exactly as NativeBox's is. The canonical
    // (object, index) pair cannot serve here: the foreign source is a boxed slice HEADER, and a
    // fresh box is a fresh object, so two pointers to ONE element would compare unequal — Go says
    // `&a[i] == &a[i]`. Zero for every managed element, which keeps the canonical path unchanged. An element
    // of a foreign pointer array (NativePointerWords) is its word's address, the same fact.
    private nuint nativeElementIdentity()
    {
        unsafe
        {
            return m_foreign switch
            {
                slice<T> ns when ns.IsNativeBacked => ns.NativeElementAddress(m_index),
                INativeWordElements words => words.ElementAddress(m_index),
                _ => 0
            };
        }
    }

    // The element's native address, 0 for a managed element: array<T>.AliasPointer views native memory from it.
    internal nuint NativeElementAddress => nativeElementIdentity();

    /// <inheritdoc/>
    internal override nuint NativeIdentity => nativeElementIdentity();

    // An element of a native-backed slice that keeps no root is an element of C memory alone, and the cgo doors hand C
    // its address (cgo Phase 3 increment 3.1's second review, C2). The ANCHOR is what tells it from an element of a
    // window over Go memory, which keeps its root and stays refused (G1). An element of foreign pointer words is not
    // claimed here. IsNativeRooted stays false: FieldRefBox's native-rooted fact reads it, and an element is a field
    // view's source.
    bool INativeRooted.IsNativeRooted => false;

    bool INativeRooted.IsGenuinelyNativeRoot =>
        m_foreign is slice<T> native && native.IsNativeBacked && NativeSliceAnchors<T>.Of(native) is null;

    // What the native-backed slice this is an element of was cut over (the view doors, design 13.2).
    object? INativeViewAnchor.AnchoredRoot =>
        m_foreign is slice<T> native && native.IsNativeBacked ? NativeSliceAnchors<T>.Of(native) : null;

    private protected override bool NumberIsItsPlace => m_foreign is not null
        ? NativeDerivation.PlacedSource(((INativeViewAnchor)this).AnchoredRoot) is not null
        : HeldStorage is not null || NamesHeldArray(out _, out _, out _);

    private protected override nuint registerPlace() => m_foreign is not null
        ? FieldPlaces.RegisterDerived(this, NativeDerivation.PlacedSource(((INativeViewAnchor)this).AnchoredRoot)!)
        : FieldPlaces.Register(PointerOrderToken, this);

    // An element of a struct's array field that holds arrays inline (HeldArrays.cs).
    private bool MayBeInHeldArray => typeof(T).IsValueType && !typeof(T).IsPrimitive && !RuntimeHelpers.IsReferenceOrContainsReferences<T>() &&
                                     m_backing is not null && HeldElements.HoldInlineArrays;

    private static class HeldElements
    {
        internal static readonly bool HoldInlineArrays = HeldArrays.HoldsInlineArray(typeof(T));
        internal static readonly bool AreArraysOfThem = HeldArrays.IsArrayOfInlineArrays(typeof(T), default(T) as IArray);
    }

    // `&o.rows[1]` with rows an array of arrays whose elements hold arrays inline: its number is its element 0's.
    private bool NamesHeldArray(out IArray array, out Array storage, out nint low)
    {
        array = null!;
        storage = null!;
        low = 0;

        return IsArrayPointee && HeldElements.AreArraysOfThem && m_backing is not null && TryArrayStart(out array, out storage, out low) &&
               ManagedPointerTokens.PlaceOfStorage(storage, this) != 0 && ManagedPointerTokens.CountsFromVariable(storage);
    }

    // A number settles the storage's base, as any question about a place does.
    private Array? HeldStorage => MayBeInHeldArray && countsFromVariable() ? m_backing : null;

    // Whether the storage's places count from a variable, which does not change once it is settled.
    private bool countsFromVariable()
    {
        if ((m_facts & (ElementFacts.Counts | ElementFacts.CountsNot)) == 0)
            m_facts |= storagePlace() != 0 && ManagedPointerTokens.CountsFromVariable(m_backing!) ? ElementFacts.Counts : ElementFacts.CountsNot;

        return (m_facts & ElementFacts.Counts) != 0;
    }

    Array? IHeldElement.HeldStorage => HeldStorage;

    object? IHeldElement.Holder => holderOf(counted: false);

    object? IHeldElement.MadeThrough => m_backing is null ? null : m_other;

    // An element with parts is a struct or an array.
    bool IHeldElement.KnowsVariable(bool aroundArray) =>
        m_backing is not null && (aroundArray || typeof(T).IsValueType && !typeof(T).IsPrimitive) &&
        (arrayInVariable is not null || ManagedPointerTokens.HolderOf(m_backing, counted: false) is not null);

    object? IHeldElement.CountedFrom => holderOf(counted: true);

    private object? holderOf(bool counted) => m_backing is null || storagePlace() == 0 ? null : ManagedPointerTokens.HolderOf(m_backing, counted);

    nuint IHeldElement.OffsetInArray => m_backing is null ? 0 : unchecked(PointerOrderToken - storagePlace());

    object? IHeldElement.Step(ref nuint offset)
    {
        nint distance = (nint)offset, size = m_backing is null ? 0 : (nint)StrideOf(m_backing);
        nint step = size == 0 ? 0 : distance >= 0 ? distance / size : -((size - 1 - distance) / size);

        if (step == 0 || (nuint)(m_index + step) >= (nuint)m_backing!.Length)
            return distance >= 0 ? this : null;

        offset = (nuint)(distance - step * size);

        object sibling = s_element(m_backing, m_index + step);
        return arrayInVariable is { } array ? HeldArrays.Join(sibling, array) : sibling;
    }

    void IHeldElement.StartOf(object variable)
    {
        if (m_backing is null || m_other is not null)
            return;

        m_other = variable;
        m_facts |= ElementFacts.StartsVariable;
    }

    void IHeldElement.Join(object array)
    {
        if (m_backing is null || arrayInVariable is not null)
            return;

        m_other = array;
        m_facts &= ~(ElementFacts.Told | ElementFacts.StartsVariable);
    }

    bool? IHeldElement.IsElement(object other) =>
        s_goStrideKnown && m_backing is not null && other is ElemRefBox<T> { m_backing: { } backing } element ? ReferenceEquals(m_backing, backing) && m_index == element.m_index : null;

    // `&o.rows[1]` with rows an array of arrays.
    private protected override object? ArrayInVariable => this;

    bool IArrayPointer.IsPlaceExact => m_backing is not null && StrideOf(m_backing) is not 0;

    private protected override bool RootHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>() || HeldStorage is not null;

    private protected override FieldHold? HoldField(object pointer, nuint wanted = 0) =>
        HeldStorage is { } storage ? HeldArrays.Hold(pointer, storage, 0, storage.Length, m_index) :
        NamesHeldArray(out IArray array, out Array row, out nint low) ? HeldArrays.Hold(pointer, row, low, array.Length, low) : null;

    /// <inheritdoc/>
    // Canonical backing identity in the high bits with the element's Go BYTE offset below (absolute
    // index x Go element size), so same-storage element pointers order exactly like Go addresses and a
    // field view through one (IInteriorPointer) adds its displacement in the same units: an unscaled
    // index made &s[0].f (displacement 8) and &s[8] one number. The offset is kept to the low 32 bits,
    // the allocation-offset space every token shares, as the index was.
    //
    // A STATED COST (option 3, accepted 2026-09-30). A T[] has no field to hold an id, so its id comes
    // from the identity table (a ConditionalWeakTable). Measured against the identity-hash base
    // (Microsoft .NET 10.0.12, linux, 500k slice<nint> x &s[1]): a first token read 499-524 ns vs 38-45,
    // a repeat 152-171 ns vs 18-20, and allocation 504-509 vs 314-345 ns/element while the token-read
    // arrays live. It is paid only where an element's TOKEN is read: a pinnable element converts to its
    // real address instead. RETIREMENT PATH, if a sweep, perf leg or lane reads the cost: keep the
    // identity hash for arrays and mint a table id only for a live COLLIDER, found at Register (about 1
    // in 4622 live arrays), so a read pays one lookup in a nearly empty table.
    public override nuint PointerOrderToken
    {
        get
        {
            if (NamesZeroBase)
                return GoZeroBase.Token;

            if (nativeElementIdentity() is var addr and not 0)
                return addr;

            if (m_backing is not null)
                return tokenFrom(storagePlace(), m_backing, m_index);

            (object storage, nint element) = CanonicalPair();
            return TokenAt(storage, element);
        }
    }

    // The token of the element at an absolute index of a backing: the one an array's own pointer answers for element 0.
    // It counts from the place of element 0, which is the array's own place in its variable (HeldArrays.cs).
    internal static nuint TokenAt(object storage, nint element, object? array = null) => tokenFrom(HeldArrays.PlaceOfStart(storage, array), storage, element);

    private static nuint tokenFrom(nuint start, object storage, nint element) =>
        unchecked(start + (nuint)(uint)((nuint)element * (StrideOf(storage) is var stride and not 0 ? stride : 1)));

    // Go's distance from one element to the next, or 0 where it is not known or is none. An array does not say its length by its
    // type, so elements that are arrays are asked: all of a storage have one length.
    private static nuint StrideOf(object storage) =>
        s_goStrideKnown ? s_goStride : s_isArray && storage is T[] { Length: > 0 } rows ? ManagedPointerTokens.StrideOfStorage(storage, rows, s_strideOfArray) : 0;

    private static readonly Func<object, nuint> s_strideOfArray = static rows =>
        GoReflect.TryGoSizeOf(typeof(T), GoReflect.ArrayDimsOfValue(((T[])rows)[0]), out nuint size) ? size : 0;

    // C45-INTERIOR-REACH (a), ж.ElementStorage.cs: a registered element token remembers its backing array, so a number
    // stepped from it by Go's element stride (go-toml's danger.Stride) resolves to the sibling element it names. Only a
    // managed token over the fast arm's backing, and only where T's Go size is known: the stride is that size.
    void IElementStorageAnchor.RememberStorage(nuint token)
    {
        if (NamesZeroBase)
            return;

        // The number is one of the variable that the array is in.
        if (m_backing is not null && ManagedPointerTokens.HolderOf(m_backing) is { } array)
            FieldPlaces.RememberRoot(array);
        else
            RememberStorage(token, m_backing);
    }

    internal static void RememberStorage(nuint token, T[]? backing)
    {
        if (backing is null || !ManagedPointerTokens.IsTaggedToken(token) || StrideOf(backing) is not (var stride and not 0))
            return;

        ElementStorages.Remember(token & ~(nuint)0xFFFFFFFFu, backing, stride, s_element);
    }

    // Go's `unsafe.Add(unsafe.Pointer(&s[i]), k*size)` over a slice of arrays (ж.ElementStorage.cs, IArrayElementStep). The
    // element's own size comes from the element, since array<E> does not carry its length in its type.
    object? IArrayElementStep.StepToSibling(nuint offset, out nuint remainder)
    {
        remainder = offset;

        if (!s_isArray || m_backing is null || NamesZeroBase ||
            !GoReflect.TryGoSizeOf(typeof(T), GoReflect.ArrayDimsOfValue(m_backing[m_index]), out nuint stride) || stride == 0)
        {
            return null;
        }

        nint distance = (nint)offset, size = (nint)stride;
        nint step = distance >= 0 ? distance / size : -((size - 1 - distance) / size);
        nint index = m_index + step;

        if (step == 0 || index < 0 || index >= m_backing.Length)
            return null;

        remainder = (nuint)(distance - step * size);

        object sibling = s_element(m_backing, index);
        return arrayInVariable is { } array ? HeldArrays.Join(sibling, array) : sibling;
    }

    object? IArrayElementStep.StepInto(nuint offset, out nuint remainder)
    {
        remainder = offset;
        return s_isArray && m_backing is not null && !NamesZeroBase ? GoReflect.ElementOfArrayBox(this, offset, out remainder) : null;
    }

    private static readonly bool s_isArray = GoReflect.KindOf(typeof(T)) == GoReflect.Array;

    // The box of (backing, absolute index): the persistent box where T keeps one, so `&a[j]` and a stride to j answer one box.
    private static readonly Func<Array, nint, object> s_element = static (backing, index) => OfArrayElement(new array<T>((T[])backing), (int)index);

    internal static Func<Array, nint, object> ElementBoxes => s_element;

    Func<Array, nint, object>? IRunElements.OwnElements(Array run) => ReferenceEquals(m_backing, run) ? s_element : null;

    // Whether s_goStride is T's Go size, and T is not zero-size.
    private static readonly bool s_goStrideKnown = GoReflect.TryGoSizeOf(typeof(T), null, out nuint goSize) && goSize != 0;

    // T's Go size, the step between elements' offsets. Underivable or zero (a zero-size element) steps by
    // 1, which keeps distinct elements distinct, as the unscaled index did.
    private static readonly nuint s_goStride =
        GoReflect.TryGoSizeOf(typeof(T), null, out nuint size) && size != 0 ? size : 1;

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(CanonicalPair().Item1);

    /// <inheritdoc/>
    public override bool Equals(ж<T>? other)
    {
        if (other is null)
            return false;

        if (ReferenceEquals(this, other))
            return true;

        // Every zerobase pointer is one pointer, whichever kind names it.
        if (NamesZeroBase || other.NamesZeroBase)
            return NamesZeroBase && other.NamesZeroBase;

        // Address identity for native-backed elements (see nativeElementIdentity): two pointers over one
        // address are one pointer whichever kinds minted them (a NativeBox from Ꮡ on a native slice, a
        // native-rooted field reference, another element box), and a native element is never the same
        // pointer as a managed one.
        if (TryNativeIdentityEquals(other, out bool equal))
            return equal;

        // An element that is itself an array (`&g[1]`) is that array, whichever pointer names it (ж.ArrayIdentity.cs).
        if (IsArrayPointee && TryArrayEquals(other, out bool sameArray))
            return sameArray;

        if (other is not ElemRefBox<T> er)
            return false;

        (object storage1, nint element1) = CanonicalPair();
        (object storage2, nint element2) = er.CanonicalPair();

        return ReferenceEquals(storage1, storage2) && element1 == element2;
    }

    // This box's identity as a value (ElementAddress<T>, the element-address compare): the answer Equals gives,
    // in Equals' own order, so comparing two identities is comparing the two boxes.
    internal ElementAddress<T> Identity()
    {
        if (NamesZeroBase)
            return ElementAddress<T>.Zerobase;

        if (nativeElementIdentity() is var addr and not 0)
            return ElementAddress<T>.Native(addr);

        (object storage, nint element) = CanonicalPair();
        return ElementAddress<T>.Managed(storage, element);
    }

    /// <inheritdoc/>
    public override int GetHashCode()
    {
        if (NamesZeroBase)
            return GoZeroBase.HashCode;

        if (nativeElementIdentity() is var addr and not 0)
            return DerivedPlaces.HashOf(this, addr);

        if (IsArrayPointee && TryArrayHash(out int hash))
            return hash;

        (object storage, nint element) = CanonicalPair();
        return System.HashCode.Combine(RuntimeHelpers.GetHashCode(storage), element);
    }

    /// <inheritdoc/>
    // An element reference's storage is the canonical backing array — the same resolution
    // equality and the order token use, so two pointers to one element pin one object.
    public override object? PinnableStorage => CanonicalPair().storage;

    /// <inheritdoc/>
    // An element reference names a real address into its backing array, exactly as a field
    // reference does. Its canonical storage is expected to be non-null on every reachable path,
    // so the Unpinnable arm should be unreachable here — written the same way as FieldRefBox
    // anyway, because "expected non-null" is an argument and the shape is the measurement.
    //
    // ⚠ A REFERENCE-BEARING ELEMENT is None, not Pinnable (COORD ruling 2026-09-22). GCHandle refuses
    // to pin an array whose element type holds references, so PinOnly returned null and the address
    // was handed out UNPINNED -- measured: `unsafe.Pointer(&s[i])` over []*int and []string read as
    // untagged raw addresses at an 8-byte stride, unregistered, a dangling pointer the moment the GC
    // moves the array, and one memmove could only byte-copy (managed references, no write barrier).
    // No kernel can take such an address legitimately -- the pointee IS managed references -- so the
    // order token is the honest carrier: registered on address-take, resolvable back to this box,
    // refused on dereference by arm 2a. The criterion is the ELEMENT type, never the container:
    // FieldRefBox's repair above records why tokenising a reference-FREE pointee inside a
    // reference-bearing root broke every Windows TCP dial.
    public override PointerStorage StorageKind =>
        RuntimeHelpers.IsReferenceOrContainsReferences<T>() ? PointerStorage.None :
        PinnableStorage is null ? PointerStorage.Unpinnable : PointerStorage.Pinnable;

    /// <inheritdoc/>
    // The referent is the canonical backing storage (so `Ꮡ(buf, 0)`'s throwaway box resolves to
    // buf's own array).
    public override object ReferentObject =>
        NamesZeroBase ? GoZeroBase.Box : ((IConvertedPointer)this).ConvertedFrom is { } source ? source.ReferentObject : CanonicalPair().storage;

    // An element of a slice over the memory of a Go value names that value.
    INilPointer? IConvertedPointer.ConvertedFrom => m_foreign is null || NativeIdentity == 0 ? null : NativeDerivation.SourceOf(this);

    private protected override object CopyOver(object? source, nuint address)
    {
        if (address != 0)
            return new NativeBox<T>(address, retainedSource: source);

        ElemRefBox<T> copy = (ElemRefBox<T>)base.CopyOver(source, address);
        copy.m_views = null;

        // The array's storage knows the variable from here on, and a pointer to the array may hold it still.
        if (m_backing is not null && m_other is not null && storagePlace() != 0)
            (copy.IsOfPackageVariable, copy.m_other) = (isOfPackageVariable, null);

        return copy;
    }

    /// <inheritdoc/>
    // An element of the shared zero-size slot is Go's data + i*0 over zerobase, and the zero-capacity
    // slot is make([]T, 0)'s data word, which Go answers with zerobase too. Any other backing is an
    // allocation of its own. The zero-size test comes first: for an ordinary T the shared slot is the
    // empty array every zero-length backing shares, and an element box over THAT is not the zerobase.
    internal override bool NamesZeroBase =>
        m_backing is not null &&
        ((GoZeroSizeFacts<T>.IsZeroSize && ReferenceEquals(m_backing, GoZeroSizeFacts<T>.Storage)) ||
         ReferenceEquals(m_backing, GoZeroCapacitySlot<T>.Backing));

    /// <inheritdoc/>
    // The fast arm collapsed its source to (backing, absolute index), so it re-mints a whole-array
    // view here — Low is 0, making the stored absolute index valid relative to the view. Both
    // consumers depend on an answer: unsafe.Add re-mints an element box from this pair (a null
    // would turn pointer arithmetic into a nil pointer), and PrintPointer probes it to display an
    // out-of-range element reference (one-past-the-end, empty backing) without dereferencing.
    internal override (IArray, int)? ArrayRef =>
        m_foreign is not null ? (m_foreign, (int)m_index) :
        m_backing is not null ? (new array<T>(m_backing), (int)m_index) : null;

    // cgo .5 item 2, the void door (GoCgoArgs.PinVoidPointer): an element of managed storage of pointer boxes crosses as
    // a word mirror of the whole backing array. An element of a native window has a native address and crosses by it.
    bool ICgoWordElement.TryCgoWordMirror([NotNullWhen(true)] out GoCgoWordMirror? mirror, out nint index)
    {
        mirror = null;
        index = 0;

        if (!typeof(T).IsGenericType || typeof(T).GetGenericTypeDefinition() != typeof(ж<>) || NativeElementAddress != 0)
            return false;

        if (!TryGetElementStorage(out T[]? backing, out index) || index >= backing.Length)
            return false;

        mirror = new GoCgoWordMirror((object?[])(object)backing, mint: null);
        return true;
    }

    /// <inheritdoc/>
    internal override bool TryGetElementStorage([NotNullWhen(true)] out T[]? backing, out nint index)
    {
        if (m_backing is not null)
        {
            backing = m_backing;
            index = m_index;
            return true;
        }

        // The foreign arm re-asks per call, exactly as the pre-split walk did — a foreign
        // collection's canonical storage can still be a real T[] behind a PinnedBuffer target.
        (object storage, nint absoluteIndex) = CanonicalPair();

        if (storage is T[] typed && absoluteIndex >= 0 && absoluteIndex <= typed.Length)
        {
            backing = typed;
            index = absoluteIndex;
            return true;
        }

        backing = null;
        index = 0;
        return false;
    }

    /// <inheritdoc/>
    internal override unsafe ж<TDst>? TryPinnedReinterpret<TDst>()
    {
        if (!TryGetElementStorage(out T[]? backing, out nint absoluteIndex) ||
            absoluteIndex < 0 || absoluteIndex >= backing!.Length)
        {
            return null;
        }

        PinnedBuffer? pin = PinnedBuffer.PinOnly(backing);

        if (pin is null)
            return null;

        // The backing cannot move from here on, so these addresses are the addresses it KEEPS.
        // They must name the same byte, or the object pinned is not the one the referent lives
        // inside and the pin guarantees nothing about it.
        void* referent = Unsafe.AsPointer(ref ValueSlot);

        if (referent != Unsafe.AsPointer(ref backing[absoluteIndex]))
        {
            pin.Dispose();
            return null;
        }

        // A struct that begins with an array, over an element whose struct is not known (PointerNumbers.StartsIn): `s := h.a[:]`, then
        // `(*holder)(unsafe.Pointer(&s[0])).n`. The array's storage ends before the field n, so that field is refused by name.
        NativeExtent? extent = Pointee<TDst>.Instance.BeginsWithArray ? pin.Extent : null;

        // §4's uniform retention: a native box minted from managed storage retains its source.
        return new NativeBox<TDst>((nuint)referent, pin, retainedSource: this, false, extent ?? NativeDerivation.ExtentOf(this));
    }

    // The canonical (storage, absolute index) pair: the stored fast pair when the constructor
    // proved deref-equivalence, the per-call walk otherwise — today's cost on today's arms.
    private (object storage, nint element) CanonicalPair()
    {
        return m_backing is not null ? (m_backing, m_index) : Canonical(m_foreign!, (int)m_index);
    }

    // The five-arm canonical resolution, verbatim from the pre-split box: a re-sliced view or an
    // array<T>.Alias window names the same absolute element Go's pointer would.
    private static (object storage, nint index) Canonical(IArray array, int index)
    {
        switch (array)
        {
            case PinnedBuffer pinned:
                return (pinned.PinnedTarget ?? array, index);

            case slice<T> slice:
                // A native-backed slice has no managed backing to canonicalize onto, and its
                // `m_array = []` is the SHARED Array.Empty<T>() -- canonicalizing onto that would make
                // two element pointers into DIFFERENT native blocks compare EQUAL. Q58.
                return slice.IsNativeBacked || slice.m_array is null ? (array, index) : (slice.m_array, slice.Low + index);

            // A NAMED slice type wraps a slice<T> window it does not expose directly; its
            // full-window interface sub-slice hands back the shared header.
            case ISlice<T> view when view.Slice((nint)0, view.Length) is slice<T> shared && !shared.IsNativeBacked && shared.m_array is not null:
                return (shared.m_array, shared.Low + index);

            // An array<T> is a struct over a shared T[] — normally the WHOLE of it, but Go's
            // slice-to-array-POINTER conversion (`(*[N]T)(s)`, array<T>.Alias) makes it a WINDOW,
            // and an element pointer taken through that window must name the same absolute
            // element as one taken through the slice it aliases.
            case array<T> { IsMemoryWindow: false, Source: not null } arr:
                return (arr.Source, arr.Low + index);

            // Words in foreign native memory (NativePointerWords) have no managed storage at all: the element's
            // identity is its word's address (nativeElementIdentity), never a T[].
            case INativeWordElements:
                return (array, index);

            // A DEFINED array type over a window (`(*A)(s[1:])`) hands back the whole backing too, so its element is
            // at the window's own offset, as the array<T> arm above says.
            case IArray<T> { IsMemoryWindow: true } memory:
                return (memory[..], index);

            default:
                return array.Source is { } backing ? (backing, array.WindowLow + index) : (array, index);
        }
    }
}

/// <summary>
/// The length-element aliasing window a pointer's referent starts — what makes `unsafe.Slice(&amp;s[i], n)`
/// alias the original backing store (crypto/subtle's xorBytes). Only an <see cref="ElemRefBox{T}"/> over REAL
/// managed element storage has one; every other box kind answers false.
/// </summary>
/// <remarks>
/// A generic METHOD on a NON-generic class, deliberately, and never a member of the ж&lt;T&gt; family. Under Native AOT
/// with golib rooted whole (TrimMode=partial), every member gets a reflection-invoke stub that constructs the types in
/// its signature, and an instance member is pulled in for every ж&lt;X&gt; the program constructs. As a ж&lt;T&gt; virtual this
/// member closed a generic cycle: <c>array&lt;T&gt;.AliasPointer</c> constructs ж&lt;array&lt;X&gt;&gt;, this member's signature
/// then constructs slice&lt;array&lt;X&gt;&gt;, and slice's implicit conversion constructs array&lt;array&lt;X&gt;&gt; — one nesting level
/// per turn, until ILC cuts it off. That was 2,196 cutoff methods and 31.5 s of IlcCompile for a consumer holding only
/// an array&lt;int&gt;, and a PerfTlsHandshake publish that had not finished after 14 h. Here the method is instantiated
/// only for the T a call site names.
/// </remarks>
internal static class ElementWindow
{
    internal static bool TryGet<T>(ж<T> ptr, int length, out slice<T> window)
    {
        window = default;

        if (ptr is not ElemRefBox<T> box || length < 0)
            return false;

        if (!box.TryGetElementStorage(out T[]? backing, out nint absoluteIndex))
            return false;

        // Only REAL managed element storage can be aliased; bounds exactly as before the split.
        if (absoluteIndex < 0 || absoluteIndex + length > backing!.Length)
            return false;

        window = new slice<T>(backing, absoluteIndex, absoluteIndex + length, absoluteIndex + length);

        return true;
    }
}

/// <summary>
/// The window of <c>unsafe.Slice((*B)(unsafe.Pointer(&amp;s[i]), n)</c>, B another element type of the same size: in Go the
/// result shares s's array. The cast is a reinterpret view of the element (PointerExtensions.Reinterpret's alias arm), and
/// <see cref="ElementWindow"/> takes only an element box of T itself, so unsafe.Slice read the n elements into a fresh array:
/// reads were exact, and a write through either side was not seen through the other. Here the view's chain ROOT is an element
/// of a real managed array of A, and where the layout rule lets an A be read as a T (ReinterpretAliasing, the rule the view
/// itself was made under) and the two are ONE size, the array is read as a T[] at the root's index, as slice.AliasOfElement
/// reads one. A pair the rule refuses, or a root that is not an element, keeps unsafe.Slice's routes after this one. A
/// generic method on a non-generic class for the reason ElementWindow is one.
/// </summary>
internal static class ReinterpretWindow
{
    internal static bool TryGet<T>(ж<T> ptr, int length, out slice<T> window)
    {
        window = default;

        // Both element types must be value types. An array whose element type is a reference type is read and written
        // through the CLR's covariance checks, which compare against the array's ACTUAL element type, so a value-type
        // array read as one throws ArrayTypeMismatchException at the first access: `(**int)(unsafe.Pointer(&s[0]))`
        // over a []PT with `type PT *int` (PT is a struct over its box) keeps the refusal after this arm
        // (PointerWordViewTests.AnUnsafeSliceOverReferenceElementsOfAnotherTypeIsRefusedByName).
        if (length < 0 || !typeof(T).IsValueType || ptr is not IReinterpretView { ReinterpretRoot: not null })
            return false;

        return ReinterpretAliasing.UltimateRoot(ptr) is IReinterpretSource root && TryGetFrom(root, length, out window);
    }

    // The window from the element box `root` is: the view's own root above, or element 0 of an array its pointer names
    // (`(*int8)(unsafe.Pointer(&a))`, a a [8]byte; unsafe.Slice's ArrayWindow).
    internal static bool TryGetFrom<T>(IReinterpretSource root, int length, out slice<T> window)
    {
        window = default;

        if (length < 0 || !typeof(T).IsValueType || !root.PointeeType.IsValueType ||
            root.PointeeSize != Unsafe.SizeOf<T>() ||
            !ReinterpretAliasing.HoldsForRoot(root, typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>()) ||
            !root.TryGetElementArray(out Array? backing, out nint absoluteIndex))
        {
            return false;
        }

        if (absoluteIndex < 0 || absoluteIndex + length > backing.Length)
            return false;

        T[] typed = Unsafe.As<T[]>(backing);
        window = new slice<T>(typed, absoluteIndex, absoluteIndex + length, absoluteIndex + length);

        return true;
    }
}
