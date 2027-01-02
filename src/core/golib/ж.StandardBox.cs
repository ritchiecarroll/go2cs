// ж.StandardBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;
using static go.golib.PointerHelpers;

namespace go;

/// <summary>
/// The STANDARD pointer kind — a heap box that IS the storage it names (Go's <c>&amp;x</c> /
/// <c>new(T)</c> allocation). One of the four kinds of <see cref="ж{T}"/> under the B1 per-kind
/// split (<c>docs/phase4/DESIGN-zh-box-b1.md</c> §3); the other three are
/// <see cref="FieldRefBox{T}"/>, <see cref="ElemRefBox{T}"/> and <see cref="NativeBox{T}"/>.
/// </summary>
/// <remarks>
/// <para>
/// UNSEALED by P-F5's resolution: <c>@unsafe.Pointer</c> derives from
/// <c>StandardBox&lt;uintptr&gt;</c> — its value IS an address, so it is standard-kind storage
/// with address-identity overrides. Every OTHER kind seals.
/// </para>
/// <para>
/// The storage doctrine is unchanged from the pre-split box, moved here verbatim: a managed
/// <typeparamref name="T"/> lives inline in <see cref="m_val"/> (one object); an unmanaged
/// <typeparamref name="T"/> lives in the eager one-element pinnable <see cref="m_slot"/> (two
/// objects — the box plus the slot, and the counter charges exactly that), because Go's
/// <c>uintptr(unsafe.Pointer(&amp;x))</c> names an address that must stay valid while native code
/// uses it, and only a reference-free array can be pinned. The slot is eager and never migrated:
/// <c>heap()</c> hands out a <c>ref</c> alias to it before any address is taken.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public class StandardBox<T> : ж<T>, IPlainHeapRoot, IElementStorageAnchor
{
    // A managed T lives here (reference-containing layouts cannot be pinned, and no syscall can
    // meaningfully take their address, so no slot exists for them).
    private T m_val = default!;

    // PINNABLE storage for an unmanaged T — the ONE authority for the value when it exists (never
    // a mirror of m_val). See the storage doctrine in the class remarks.
    private readonly T[]? m_slot;

    /// <summary>
    /// Creates a new pointer to a heap allocated instance of type <typeparamref name="T"/>.
    /// </summary>
    /// <param name="value">Source value for the heap allocated reference.</param>
    /// <remarks>
    /// <paramref name="value"/> is taken BY VALUE, never <c>in</c>, and cleared once the box holds it. With
    /// <c>in</c>, an rvalue argument (<c>new StandardBox&lt;X&gt;(&lt;call&gt;)</c>) was spilled into a hidden local
    /// of the CALLER and passed by address. Where this constructor is not inlined (a large caller frame, measured
    /// at default inlining: <c>lea rdx, [rsp+0x20]; call StandardBox`1[__Canon]:.ctor(byref)</c>), that local is
    /// reported live for the caller's whole frame and keeps the value alive after the box drops it. Guarded by
    /// GolibTests' BoxConstructorRvalueRootingTests; heap and Ꮡ carry the same rule.
    /// </remarks>
    public StandardBox(T value)
    {
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
        {
            // One object: this box. A managed T lives in m_val, a field of the box itself.
            m_val = value;
            AllocationCounter.Count();
        }
        else
        {
            // TWO objects for Go's ONE malloc — the box, plus the one-element pinnable slot whose
            // eager allocation cannot be deferred (heap() aliases it before any address-take).
            // Leaf-ctor counting per the B1 split: the abstract base charges nothing, so every box
            // is counted exactly once, with the same per-kind charges as before the split.
            m_slot = [value];
            AllocationCounter.Count(2);
        }

        // The box holds the value now; drop the parameter's own copy (see remarks).
        value = default!;
    }

    /// <summary>
    /// Creates a new nil pointer box.
    /// </summary>
    public StandardBox(NilType _) : base(isNull: true)
    {
        m_val = default!;

        // Counted, even though Go's nil pointer is a word and allocates nothing: this constructor
        // really does hand the CLR heap an object, and the counter's contract is what the heap
        // received.
        AllocationCounter.Count();
    }

    // Creates a box that HOLDS value but is nonetheless the nil pointer. Needed by unsafe.Pointer,
    // whose value IS its address: `unsafe.Pointer(uintptr(0))` must compare equal to nil yet still
    // round-trip back out as 0. Protected — an ordinary box is nil or holds a value, never both.
    // `in` kept (unlike the public value constructor): only unsafe.Pointer chains here, with a uintptr, which holds no reference, so a spilled rvalue roots nothing.
    protected StandardBox(in T value, bool isNull) : base(isNull)
    {
        // Same two shapes, and the same charge, as the public value constructor above.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>())
        {
            m_val = value;
            AllocationCounter.Count();
        }
        else
        {
            m_slot = [value];
            AllocationCounter.Count(2);
        }
    }

    /// <inheritdoc/>
    public override ref T Value
    {
        get
        {
            // IsNull's own expression, read here as fields: a virtual IsNull call on every `p.Value` was half the
            // cost of a field access under Native AOT and TC0, where nothing devirtualizes it (1.26.10.2 seat #35).
            // IsNull is sealed below, so the two cannot drift apart.
            if (m_isNull || (s_valueCanBeNull && HeldValueIsNull))
                throw RuntimeErrorPanic.NilPointerDereference();

            // The pinnable slot IS the storage when it exists — never a mirror of m_val, so there
            // is only ever one authority to read or write.
            return ref m_slot is null ? ref m_val! : ref MemoryMarshal.GetArrayDataReference(m_slot);
        }
    }

    /// <inheritdoc/>
    // The pinnable slot is asked first: a pointer to a number pays nothing for the nil pointer's test.
    public override ref T ValueSlot =>
        ref m_slot is not null ? ref MemoryMarshal.GetArrayDataReference(m_slot) : ref m_isNull ? ref nilPointerSlot() : ref m_val!;

    // The value-peeking IsNull, standard-kind only (see the base's doc): a real heap box whose
    // reference-typed value is null answers nil for DEREFERENCE guards. s_valueCanBeNull folds at
    // JIT time per instantiation, exactly as before the split. Sealed: Value tests this same expression inline.
    public sealed override bool IsNull => m_isNull || (s_valueCanBeNull && HeldValueIsNull);

    // The held value, read from whichever slot actually holds it (a ж<Nullable<T>> keeps its value
    // in the pinnable slot, so peeking m_val alone answered for the wrong storage).
    private bool HeldValueIsNull => (m_slot is null ? m_val : m_slot[0]) is null;

    private static readonly bool s_valueCanBeNull =
        !typeof(T).IsValueType || Nullable.GetUnderlyingType(typeof(T)) is not null;

    /// <inheritdoc/>
    // A standard heap box IS the storage it addresses — its own identity, never the held value's
    // (a token derived from the pointee would change when the pointee is assigned, which is not
    // something an address does). Offset 0 within itself, which is also why `&s` and
    // `&s.firstField` token alike — as Go's addresses do.
    public override nuint PointerOrderToken =>
        IsNilPointer ? 0 : NamesZeroBase ? GoZeroBase.Token :
        IsArrayPointee && ArrayStartToken is var start and not 0 ? start :
        AllocationBase(AllocationId);

    // An array of strings answers its element 0's token, so a number stepped from it by Go's element size names a sibling.
    void IElementStorageAnchor.RememberStorage(nuint token)
    {
        if (IsArrayPointee && !NamesZeroBase && TryArrayStart(out IArray array, out Array backing, out _))
            array.RememberElements(token, backing);
    }

    internal override ulong AllocationId
    {
        get
        {
            int id = System.Threading.Volatile.Read(ref m_id);

            if (id != 0)
                return (ulong)(uint)id;

            int fresh = (int)ManagedPointerTokens.NextIdentity();
            int prior = System.Threading.Interlocked.CompareExchange(ref m_id, fresh, 0);
            return (ulong)(uint)(prior != 0 ? prior : fresh);
        }
    }

    /// <inheritdoc/>
    // A ZERO-SIZE heap allocation is Go's zerobase: mallocgc(0) answers &zerobase for every one of
    // them, so two news of struct{} are one pointer (GoZeroBase). Nil is never the zerobase.
    internal override bool NamesZeroBase => GoZeroSizeFacts<T>.IsZeroSize && !m_isNull;

    /// <inheritdoc/>
    // The zerobase's referent is the zerobase, which runtime treats as outside every heap span. An array is its elements, so
    // `&a` names what `&a[0]` names, and `(*[4]int)(s)`, a box for each conversion, what s does (ж.ArrayIdentity.cs).
    public override object ReferentObject =>
        NamesZeroBase ? GoZeroBase.Box : IsArrayPointee && TryArrayStart(out _, out Array backing, out _) ? backing : this;

    // A field view's MANAGED-EXACT root (IPlainHeapRoot): non-nil, and not the zerobase, whose distinct boxes are one
    // pointer while their ids differ. What remains compares by identity alone (Equals below), in every subclass.
    bool IPlainHeapRoot.IsPlainHeapRoot => !m_isNull && !NamesZeroBase;

    /// <inheritdoc/>
    public override bool Equals(ж<T>? other)
    {
        if (other is null)
            return m_isNull;

        if (ReferenceEquals(this, other))
            return true;

        // Two variables' boxes of one class are two variables, unless both are nil: the rule below for the pair nearly every
        // `==` on pointers compares, with no virtual call, in a method small enough to be compiled into its caller's loop. An
        // array's box may hold a header over another's elements, and a zero-size value's the zerobase, so they take the long
        // way.
        if (!IsArrayPointee && other.GetType() == GetType() && !GoZeroSizeFacts<T>.IsZeroSize)
            return m_isNull && other.IsNilPointer;

        return equalsAnyBox(other);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private bool equalsAnyBox(ж<T> other)
    {
        // A nil pointer compares equal only to another nil pointer — STRUCTURAL nil only: a real
        // heap box whose held reference-typed value is null is a NON-nil pointer holding a nil
        // value, and two such distinct boxes are distinct addresses in Go.
        if (m_isNull || other.IsNilPointer)
            return m_isNull && other.IsNilPointer;

        // Every zerobase pointer is one pointer, whichever kind names it.
        if (NamesZeroBase || other.NamesZeroBase)
            return NamesZeroBase && other.NamesZeroBase;

        // Go pointer comparison is by identity — the same storage location — never by the
        // pointed-to value (which would be wrong, and unsound: self-referential structs recurse).
        // Reference equality already answered false above; a standard box equals no other box, with two exceptions. A pointer
        // moved within a Go value may have come back to its start (DerivedPlaces.cs), and a pointer to an array is the
        // array's elements, and any box may hold a header over them (ж.ArrayIdentity.cs).
        if (TryNativeIdentityEquals(other, out bool place))
            return place;

        return IsArrayPointee && TryArrayEquals(other, out bool sameArray) && sameArray;
    }

    /// <inheritdoc/>
    // Whether T has a size is asked first: it saves nearly every pointer the virtual NamesZeroBase.
    public override int GetHashCode() => IsNilPointer ? 0 : GoZeroSizeFacts<T>.IsZeroSize && NamesZeroBase ? GoZeroBase.HashCode : IsArrayPointee && TryArrayHash(out int hash) ? hash : RuntimeHelpers.GetHashCode(this);

    /// <inheritdoc/>
    // The pinnable value slot, when T admits one — what EnsureStableAddress pins on address-take.
    public override object? PinnableStorage => m_slot;

    /// <inheritdoc/>
    // The slot is both the address and the pin: with one, the value lives in a pinnable
    // buffer; without one, it lives in m_val, a field of this box object, and its address is
    // a movable heap interior that SUB-Q42's witness measured going stale. That absence is a
    // genuine None — this is the kind the token arm was written for and it is unchanged.
    public override PointerStorage StorageKind =>
        m_slot is null ? PointerStorage.None : PointerStorage.Pinnable;

    // FieldInfo access for the contracts IL builder (ж.Contracts.cs) — the fields the split moved
    // here from the old single-class box; the builder targets THIS type now.

    // ValueSlot of the nil pointer, which has none. Kept out of the property so that the property stays small.
    private static ref T nilPointerSlot() => throw RuntimeErrorPanic.NilPointerDereference();

    /// <summary>
    /// A pointer to an array that starts where another Go value does, and that keeps the pointer to it:
    /// <c>(*[1]int64)(unsafe.Pointer(&amp;t.a[0]))</c>, which converted to <c>t</c>'s type is <c>t</c> (<see cref="PointerNumbers.StartsIn"/>).
    /// </summary>
    internal sealed class InsideAnother(T window, object outer) : StandardBox<T>(window), IInsideAnother
    {
        object IInsideAnother.Outer => outer;

        // The elements are those of the array that outer names, and count from the variable that array is in.
        private protected override object? ArrayInVariable => PointerNumbers.InVariable(outer);
    }
}

/// <summary>
/// A heap box that is a HANDLE rather than an allocation: its identity is its own even when
/// <typeparamref name="T"/> is zero-size, so it never names <see cref="GoZeroBase"/>.
/// </summary>
/// <remarks>
/// runtime's <c>*Func</c> is the case: <c>Func</c> is zero-size in Go, but a <c>*Func</c> points into
/// the pclntab at the function it describes, never at zerobase, so two functions' <c>*Func</c> are two
/// pointers. A plain <see cref="StandardBox{T}"/> of <c>Func</c> would be the zerobase, and every
/// <c>FuncForPC</c> answer would compare equal to every other.
/// </remarks>
/// <typeparam name="T">Pointee type.</typeparam>
internal sealed class HandleBox<T> : StandardBox<T>
{
    // `in` kept: its only callers (runtime's frameFunc and FuncForPC) pass `new Func()`, a struct holding no reference, so a spilled rvalue roots nothing.
    internal HandleBox(in T value) : base(value)
    {
    }

    internal override bool NamesZeroBase => false;
}

/// <summary>
/// The box of a PACKAGE-LEVEL variable: a <see cref="StandardBox{T}"/> in every respect, which also
/// answers Go's non-heap question.
/// </summary>
/// <remarks>
/// <para>
/// Go keeps a package-level variable outside every heap span, and a few runtime answers turn on that.
/// Converted code boxes a global exactly as it boxes a heap value (the converter's package-level
/// declaration, <c>internal static ж&lt;T&gt; ᏑX = new StaticBox&lt;T&gt;(…)</c>, eager or inside a
/// <c>[GoLazy]</c> holder), so this class is the only way golib can tell them apart.
/// </para>
/// <para>
/// Measured against Go 1.26's runtime, five questions branch on heap-ness. Only one is observable here:
/// synctest's association (<c>getOrSetBubbleSpecial</c>, runtime/synctest.go, answers Unbubbled for a
/// package variable; <c>SyncTestAssociations</c>). The other four come out as Go's without asking,
/// because a static box is rooted for the life of the process: a cleanup (<c>AddCleanup</c>) or finalizer
/// (<c>SetFinalizer</c>) on a global never runs, a weak pointer to one never clears (<c>weak.Make</c>'s
/// immortal handle), and pinning one has nothing to hold (<c>Pinner</c>).
/// </para>
/// <para>
/// A field view of a package-level box answers through its source (<see cref="FieldRefBox{T}"/>), as Go's
/// field of a global is outside the heap too. An array ELEMENT view does not: it holds the array's backing,
/// not the box it came from, so an element of a global array reads as heap storage (a stated limit).
/// </para>
/// </remarks>
/// <typeparam name="T">Pointee type.</typeparam>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class StaticBox<T> : StandardBox<T>, IPackageLevelStorage
{
    /// <summary>
    /// Creates the box of a package-level variable of type <typeparamref name="T"/>.
    /// </summary>
    /// <param name="value">The variable's initial value.</param>
    // `in` kept: package-level boxes are built in a static constructor, whose frame returns at once, so a spilled rvalue cannot outlive it.
    public StaticBox(in T value) : base(value)
    {
    }

    bool IPackageLevelStorage.IsPackageLevel => true;

    private protected override bool isOfPackageVariable => true;
}

/// <summary>
/// A pointer that can say whether it addresses package-level storage: a <see cref="StaticBox{T}"/>, or a
/// view whose source is one.
/// </summary>
internal interface IPackageLevelStorage
{
    bool IsPackageLevel { get; }
}

/// <summary>
/// Go's non-heap question for a converted pointer.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class PackageLevelStorage
{
    /// <summary>
    /// True when <paramref name="pointer"/> addresses a package-level variable, or a field of one: the
    /// storage Go keeps outside every heap span.
    /// </summary>
    public static bool Holds(object? pointer) => pointer is IPackageLevelStorage { IsPackageLevel: true };
}
