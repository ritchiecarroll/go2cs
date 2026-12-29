// ж.NativeArrayBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// A pointer to a FIXED-SIZE ARRAY that lives in NATIVE memory — Go's <c>*[N]T</c> over off-heap
/// storage, the shape <c>runtime</c>'s page allocator builds when it hangs a <c>sysAlloc</c>'d
/// chunk block off <c>p.chunks[l1]</c>.
/// </summary>
/// <remarks>
/// <para>
/// This is NOT <see cref="NativeBox{T}"/> with <c>T = array&lt;E&gt;</c>, and the difference is the
/// whole reason this kind exists. <c>array&lt;E&gt;</c> is a struct whose first field is a MANAGED
/// <c>E[]</c>, while Go's <c>*[N]T</c> points at N bare contiguous elements with no header of any
/// kind. A native box of an array therefore reinterprets the first element's bytes AS an array
/// header and hands back a garbage <c>E[]</c> reference — measured as a CLR prestub null read
/// (exit 139, blank stderr) from <c>chunkOf</c> in the page allocator. There is nothing in an
/// <c>array&lt;E&gt;</c> to rebase, which is exactly what distinguishes it from
/// <c>slice&lt;E&gt;</c>: a slice IS a rebasable header, and that is why this box answers the
/// element door with one.
/// </para>
/// <para>
/// So <see cref="Value"/> REFUSES rather than fabricating an <c>array&lt;T&gt;</c> that cannot
/// exist. Consumers reach the elements through the element door — <c>at&lt;T&gt;(i)</c>, which
/// consults <see cref="TryGetNativeArrayView(Type)"/> before it touches <c>Value</c> — and that
/// door keeps `at`'s single implementation, single bounds check and single element-box
/// construction. An index past the minted length is refused by that same existing check, which is
/// what makes the length handed in at construction load-bearing rather than advisory.
/// </para>
/// <para>
/// The length comes from the MINTING SITE, because that is the only place that knows it: Go's
/// <c>*[N]T</c> carries N in its type, and the store that installs the block has the size in hand
/// (the page allocator's <c>l2Size</c>). Nothing downstream can recover it from the address.
/// </para>
/// </remarks>
// Go's `*p = arr` through a box over NATIVE memory (P5's C6), or over a field's bytes (ReinterpretedArrayBox): there is
// no array<T> there to assign into, so the store is N element stores through the box's element door. ArrayExtensions.Assign(this ж<array<T>>, …) routes here; reflect's
// WriteBoxSlot is the same store.
internal interface INativeArrayStore<T>
{
    void StoreElements(in array<T> source);
}

internal sealed class NativeArrayBox<T> : ж<array<T>>, IGoReflectBox, INativeRooted, INativeViewAnchor, INativeArrayStore<T>, IConvertedPointer
{
    // The base of the element block — never managed storage this box owns.
    private readonly nuint m_nativeAddr;

    // How many elements the block holds: the N of Go's *[N]T, supplied by the minting site. It
    // bounds every element take through this box (see the class remarks).
    private readonly nint m_length;

    // The anchor of the element view when the block is NOT C memory alone: an array field of a struct viewed over Go
    // memory (FieldRefBox.NativeArrayWindow). It is NativeSliceAnchors' zero-length array, tied there to the root the
    // window was derived from, so every view cut from this box keeps that root, its pin and its source alive, and a
    // box derived from this one keeps it through NativeDerivation.Kept. Null over C memory, which keeps nothing, as
    // before (cgo Phase 3 increment 3.1's second review, DESIGN-interior-pointer-root 4.4).
    private readonly T[]? m_anchor;

    private NativeArrayBox(nuint nativeAddress, nint length, T[]? anchor)
        : base(isNull: nativeAddress == 0)
    {
        m_nativeAddr = nativeAddress;
        m_length = length;
        m_anchor = anchor;

        // The box only. The block it names is native — never charged, because the CLR heap never
        // received it — matching NativeBox's leaf-ctor counting.
        AllocationCounter.Count();
    }

    /// <summary>
    /// The single creation door: a pointer to <paramref name="length"/> contiguous <typeparamref name="T"/>
    /// at <paramref name="nativeAddress"/>. A zero address is the nil pointer, as everywhere else
    /// (<c>(*[N]T)(unsafe.Pointer(uintptr(0))) == nil</c>); a negative length is a caller defect and
    /// is refused by name rather than clamped.
    /// </summary>
    internal static ж<array<T>> Over(nuint nativeAddress, nint length, object? retainedSource = null)
    {
        if (length < 0)
            throw new PanicException($"native-backed array: negative length {length}");

        return nativeAddress == 0 ? ж<array<T>>.NilBox : new NativeArrayBox<T>(nativeAddress, length, NativeSliceAnchors<T>.For(retainedSource));
    }

    // A window over C memory alone is a genuinely native root; one that keeps a root is not, so the cgo doors refuse
    // what is derived from it. IsNativeRooted stays false: FieldRefBox's native-rooted fact reads it, and this box is
    // never a field view's source.
    bool INativeRooted.IsNativeRooted => false;

    bool INativeRooted.IsGenuinelyNativeRoot => m_anchor is null;

    // What this window was cut over (the view doors, design 13.2).
    object? INativeViewAnchor.AnchoredRoot => NativeSliceAnchors<T>.OfAnchor(m_anchor);

    private protected override bool NumberIsItsPlace => m_anchor is not null && NativeDerivation.HeldFieldOf(NativeSliceAnchors<T>.OfAnchor(m_anchor)) is not null;

    private protected override nuint registerPlace() => FieldPlaces.RegisterDerived(this, NativeDerivation.HeldFieldOf(NativeSliceAnchors<T>.OfAnchor(m_anchor))!);

    /// <summary>
    /// The element view, and the only honest way through this box. A <c>slice&lt;T&gt;</c> over the
    /// same block is already an <see cref="IArray{T}"/> (<c>ISlice&lt;T&gt; : IArray&lt;T&gt;</c>),
    /// so the element door needs no second native array implementation — it reuses the one creation
    /// door golib already has for native-backed windows, refusals included (a managed-reference
    /// element type is refused there, by name).
    /// </summary>
    internal override IArray? TryGetNativeArrayView(Type elementType)
    {
        // The block holds T. A request for any other element type is not this box's to answer, and
        // falling through is right: the caller then meets the ordinary not-an-array-or-slice error
        // rather than a window over bytes that mean something else.
        if (elementType != typeof(T))
            return null;

        if (IsNilPointer)
            return null;

        // A T that holds a reference reaches this kind only as a marked C struct over C memory (NativeArrayPointer's
        // CgoStructWindow arm): its view is golib's native struct window, at Go's stride, whose elements are read by
        // value and reached through their boxes (slice<T>.IsNativeStructWindow).
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return slice<T>.OverNativeStructMemory(m_nativeAddr, m_length, m_length, m_anchor);

        return slice<T>.OverNativeMemory(m_nativeAddr, m_length, m_length, m_anchor);
    }

    /// <inheritdoc/>
    // No array<T> header lies at this address (see the class remarks). The one answered here is this box's own, over the
    // memory (ArrayMemory.cs): reads and stores of elements reach it.
    public override ref array<T> Value => ref whole();

    /// <inheritdoc/>
    public override ref array<T> ValueSlot => ref whole();

    private array<T> m_whole;   // what Value hands out
    private array<T> m_made;    // m_whole as this box made it
    private volatile bool m_isMade;

    // go2cs stores an array element by element, `p.Assign(v)`. C# code that stores a whole array through the ref replaces the
    // header instead, and the elements it gave reach the memory at the next use of the pointer.
    private ref array<T> whole()
    {
        if (!m_isMade)
            make();

        if (!m_whole.IsSameWindow(m_made))
        {
            array<T> stored = m_whole;
            m_whole = m_made;
            StoreElements(stored);
        }

        return ref m_whole;
    }

    // Goroutines that only read through one pointer may come here together.
    private void make()
    {
        if (IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() || m_length > int.MaxValue || IsWiderThanASpan)
            throw noMaterializableArray();

        lock (this)
        {
            if (m_isMade)
                return;

            m_whole = m_made = array<T>.OverMemory(m_nativeAddr, (int)m_length, NativeSliceAnchors<T>.OfAnchor(m_anchor));
            m_isMade = true;
        }
    }

    private PanicException noMaterializableArray() =>
        new((@string)($"go2cs: a *[{m_length}]{GoReflect.GoTypeName(typeof(T))} over memory that does not start a Go array of its own " +
            "has no array<T> to dereference, so p[i], *p and a range over p are refused; " +
            "slice the pointer, p[:], and use the slice, which shares the memory"));

    // reflect's read of the pointee, `*p` (Value.Elem, then Interface, Index or Len on the array): Go's by-value copy of
    // the array, element by element from the block. The slot itself still refuses (see Value).
    object? IGoReflectBox.ReadBoxSlot()
    {
        if (IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        // A native struct window's elements are decoded, never referenced.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return new array<T>(slice<T>.OverNativeStructMemory(m_nativeAddr, m_length, m_length, m_anchor).NativeStructValues());

        array<T> copy = new(m_length);

        for (nint i = 0; i < m_length; i++)
            copy[i] = ElementRef(i);

        return copy;
    }

    // reflect's store of the pointee, `*p = arr` (Value.Elem().Set): Go's array assignment, N element stores into the
    // block, each through p[i]'s element door, exactly as `p[i] = arr[i]` for every i.
    void IGoReflectBox.WriteBoxSlot(object? value) => StoreElements((array<T>)value!);

    // `*p = source` (ArrayExtensions.Assign over this box, and reflect's store above): min(N, len(source)) element stores,
    // then the zero value for the rest, as ArrayExtensions.Assign does for a managed array (P5's C1). The source's own
    // length never decides how far the block is written.
    public void StoreElements(in array<T> source)
    {
        if (IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        nint count = Math.Min(m_length, source.Length);

        for (nint i = 0; i < count; i++)
            ElementRef(i) = source[i];

        for (nint i = count; i < m_length; i++)
            ElementRef(i) = default!;
    }

    /// <inheritdoc/>
    public override nuint NativeAddress => m_nativeAddr;

    /// <inheritdoc/>
    // Native memory is not managed storage at all, so this answers exactly as NativeBox does --
    // they are the same fact, and splitting two native-address kinds across two members is the
    // conflation the enum exists to prevent. The ground is UNREACHABILITY, not the enum's summary:
    // `NativeAddress` is m_nativeAddr and the ctor makes IsNull true exactly when that address is
    // 0, so the two early returns in `operator uintptr` and `operator void*` -- the NativeAddress
    // test first, the IsNull test second -- partition every box of this kind and both return long
    // before either operator reads StorageKind. It is stated rather than inherited because the
    // abstract member exists precisely so a kind cannot stay silent, and None is the honest word
    // for "no MANAGED storage to name".
    //
    // RETIREMENT CONDITION, because this answer is safe by reachability rather than by fit (C1's
    // ruling, 2026-09-07): PointerOrderToken here IS the native address. If either early return
    // ever lapses, the None arm registers a REAL machine address into the token space and hands
    // it back as a token -- after which IsTokenArithmetic could refuse correct native arithmetic
    // on it. So a change to those guards is a change to this member: re-derive the answer here
    // rather than assuming it still holds. The honest-fit problem is PRE-EXISTING and shared with
    // NativeBox -- no enum member is true of a native address that is off-heap and therefore
    // immovable -- and retiring it is its own increment with its own record, not this line's.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The element count this box was minted with.</summary>
    internal nint Length => m_length;

    /// <summary>
    /// The pointer to <paramref name="length"/> elements where this block starts: Go's <c>(*[2]int32)(p)</c>, p reflect's pointer to
    /// a <c>[8]int32</c> held inline in a struct. In a Go value it ends where the value does.
    /// </summary>
    internal ж<array<T>> OfLength(nint length)
    {
        if (length == m_length || IsNilPointer)
            return this;

        object? kept = NativeSliceAnchors<T>.OfAnchor(m_anchor);

        if (length > m_length && NativeDerivation.HeldSource(kept) is { } origin && origin.TryHeldExtent(out _, out nuint end))
            length = Math.Clamp((nint)((end - m_nativeAddr) / (nuint)Unsafe.SizeOf<T>()), m_length, length);

        return Over(m_nativeAddr, length, kept);
    }

    /// <summary>
    /// Whether the block has more elements than one span can hold: Go's <c>*[0xFFFFFFFFFFFF]byte</c> over a mapped file,
    /// whose length is a bound and not the size of the mapping. An element box's index is an Int32, so <c>&amp;p[i]</c> is
    /// taken through <see cref="WideElement"/>.
    /// </summary>
    internal bool IsWiderThanASpan => GoSliceLimit.ExceedsManagedSpan<T>(m_length);

    /// <summary>
    /// Go's <c>&amp;p[i]</c> where <see cref="IsWiderThanASpan"/>: the element box over a window that starts at the element
    /// and is as long as the block's rest. The window keeps this box's root, as the view of the whole does.
    /// </summary>
    internal ж<T> WideElement(nint index)
    {
        if (index < 0 || index >= m_length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

        nint room = m_length - index;

        return new ElemRefBox<T>(slice<T>.OverNativeMemory(m_nativeAddr + (nuint)index * (nuint)Unsafe.SizeOf<T>(), room, room, m_anchor), 0);
    }

    /// <summary>
    /// The element at <paramref name="index"/>, in place in the native block -- the read
    /// <see cref="PointerExtensions.ElementRef{T}(ж{array{T}}, nint)"/> takes for Go's <c>p[i]</c>, where
    /// <see cref="Value"/> refuses. Bounded by the minted length and panicking with Go's message, as
    /// <c>array&lt;T&gt;</c>'s own indexer does. Only a reference-free <typeparamref name="T"/> reaches this
    /// kind (<see cref="builtin.NativeArrayPointer{T}"/> routes the rest to <see cref="ShadowArrayBox{T}"/>).
    /// </summary>
    internal unsafe ref T ElementRef(nint index)
    {
        if (index < 0 || index >= m_length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

        // A marked C struct over C memory has no ref into its bytes (its CLR layout is not C's): the converter reaches
        // its elements through their boxes (at<T>), and a ref is refused by name, as the struct window's indexer is.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            throw slice<T>.StructWindowRefusal("p[i]");

        return ref Unsafe.AsRef<T>((void*)(m_nativeAddr + (nuint)index * (nuint)Unsafe.SizeOf<T>()));
    }

    /// <inheritdoc cref="ElementRef(nint)"/>
    // An UNSIGNED index is checked before any narrowing, as array<T>'s ulong indexer does.
    internal ref T ElementRef(ulong index)
    {
        if (index >= (ulong)m_length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

        return ref ElementRef((nint)index);
    }

    /// <inheritdoc/>
    // Two boxes over one address are the same Go pointer, as for every native-backed kind.
    public override nuint PointerOrderToken => IsNilPointer ? 0 : m_nativeAddr;

    /// <inheritdoc/>
    public override object ReferentObject => ((IConvertedPointer)this).ConvertedFrom is { } source ? source.ReferentObject : this;

    INilPointer? IConvertedPointer.ConvertedFrom => m_anchor is null ? null : NativeDerivation.SourceOf(this);

    private protected override object CopyOver(object? source, nuint address) => Over(address, m_length, source);

    /// <inheritdoc/>
    public override bool Equals(ж<array<T>>? other)
    {
        if (other is null)
            return IsNilPointer;

        if (ReferenceEquals(this, other))
            return true;

        // One native address is one Go pointer, whichever kind names it (another array view, a NativeBox, an
        // element box over a native slice of arrays).
        if (TryNativeIdentityEquals(other, out bool equal))
            return equal;

        return IsNilPointer && other.IsNilPointer;
    }

    /// <inheritdoc/>
    internal override nuint NativeIdentity => IsNilPointer ? 0 : m_nativeAddr;

    /// <inheritdoc/>
    public override int GetHashCode() => IsNilPointer ? 0 : DerivedPlaces.HashOf(this, m_nativeAddr);

    private protected override nint PointeeArrayLength => m_length;
}
