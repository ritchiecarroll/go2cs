// ж.FieldRefBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using static go2cs.Symbols;

namespace go;

/// <summary>
/// The STRUCT-FIELD reference kind — a pointer into a field of another allocation (Go's
/// <c>&amp;x.field</c>, the <c>of()</c> chains). One of the four kinds of <see cref="ж{T}"/>
/// under the B1 per-kind split (<c>docs/phase4/DESIGN-zh-box-b1.md</c> §3).
/// </summary>
/// <remarks>
/// The identity doctrine is unchanged from the pre-split box, moved here verbatim:
/// <see cref="m_token"/> carries the ORIGINAL accessor delegate when <see cref="m_accessor"/> is
/// a per-call closure wrapper (the typed <c>of(…)</c> overload), because equality must compare
/// the FIELD, not the wrapper instance — <c>&amp;x.f == &amp;x.f</c> is Go pointer identity, and
/// the address-keyed runtime semaphores in the hand-owned sync/internal-poll implementations
/// depend on it. <c>Delegate.Equals</c> compares method + target, so two conversions of the same
/// accessor method group compare equal across call sites.
/// </remarks>
/// <summary>
/// Whether a pointer's storage is NATIVE memory, recursively through an <c>of()</c> chain — the one
/// question equality needs answered across kinds without making <see cref="ж{T}.NativeAddress"/>
/// (which gates the native-word accessors) mean something new. Non-generic so a field reference can ask
/// its source, which it holds as <c>object</c>.
/// </summary>
internal interface INativeRooted
{
    bool IsNativeRooted { get; }
    bool IsGenuinelyNativeRoot => false; // true for a NativeBox over C memory alone (NativeBox's own remarks)
    /// <summary>
    /// Whether what the pointer names lies in C memory alone: a genuinely native root, or a field of one at any depth, which
    /// the cgo doors ask about by its root instead.
    /// </summary>
    bool IsInCMemory => IsGenuinelyNativeRoot;
    /// <summary>The native base address when this box IS a native root (a <see cref="NativeBox{T}"/>), else 0.</summary>
    nuint NativeRootAddress => 0;

    /// <summary>
    /// What a native root was DERIVED from (the source it retains), when its own address is an address and not an
    /// order token; else null. Read by <see cref="NativeDerivation.Token"/> only.
    /// </summary>
    object? NativeDerivedFrom => null;

    /// <summary>
    /// What a box derived from this one retains IN ITS PLACE, else null (<see cref="NativeDerivation.Kept"/>): the
    /// source of a native root that holds its source and nothing else. A pointer advanced step by step then stays one
    /// hop from what it was first derived from.
    /// </summary>
    object? NativeRetainedInItsPlace => null;

    /// <summary>
    /// A field reference's address at its GO offset when it sits ONE field hop off a native root, else 0
    /// -- the address the native field-view door views (<see cref="builtin.NativeFieldArrayPointer{T}"/>).
    /// </summary>
    nuint NativeGoFieldAddress => 0;
}

/// <summary>
/// A pointer INTO an allocation, an element or field view, whose own token already carries its Go offset
/// within that allocation. A field view taken through one builds on that token rather than on the
/// allocation's base (option 3's base alone made &amp;s[0].f and &amp;s[1].f, and &amp;o.X.f and &amp;o.Y.f, one number).
/// </summary>
internal interface IInteriorPointer
{
    nuint PointerOrderToken { get; }
}

/// <summary>
/// A field view whose order token is base plus Go offsets all the way down, asked of a view's SOURCE (held as
/// <c>object</c>) by the promoted-field identity arm, which compares order tokens only when both are exact.
/// </summary>
internal interface IExactOrderToken
{
    bool OrderTokenIsExact { get; }

    /// <summary>
    /// Whether this field view's identity is MANAGED-EXACT: every hop down to its root is a field view whose Go offset is
    /// resolved, and the root is a <see cref="IPlainHeapRoot"/>. Two such views are one Go pointer exactly when they share
    /// the root and the Go offset, which their order tokens and roots answer without walking either chain.
    /// </summary>
    bool IsManagedExact { get; }
}

/// <summary>
/// A root a field view's MANAGED-EXACT identity rests on: a non-nil heap box that does not name the zerobase, so its
/// equality is reference identity alone (<see cref="StandardBox{T}"/> and its subclasses).
/// </summary>
internal interface IPlainHeapRoot
{
    bool IsPlainHeapRoot { get; }
}

/// <summary>
/// A field view asked, as <c>object</c>, for the box it is the FIRST field of: its source when the field sits
/// at Go offset 0 in it, else <c>null</c>. Go's prefix-downcast idiom reads exactly that relation —
/// <c>(*entry[T])(unsafe.Pointer(&amp;e.node))</c> is <c>e</c> — and
/// <see cref="PointerExtensions.Reinterpret{T,TDst}"/> walks it to hand the parent back.
/// </summary>
internal interface IFirstFieldView
{
    object? FirstFieldParent { get; }

    // The accessor token the view was minted for, read without its element type: the view cache keeps a box's first view
    // in the slot itself (ж.Views.cs) and matches it on this. On this interface, which only FieldRefBox implements,
    // rather than a new one: a further interface on every view lengthened what Native AOT's casts walk.
    Delegate ViewToken { get; }

    // How this view, a pointer to a field of the struct `source` points to, reads the field (GoReflect.ArrayPlaces.cs), or null.
    ArrayFieldStep? ArrayFieldStep(object source, nuint start, nuint size);
}

[EditorBrowsable(EditorBrowsableState.Never)] public sealed partial class FieldRefBox<T> : ж<T>, INativeRooted, IInteriorPointer, IExactOrderToken, IFirstFieldView, IReinterpretView, IPackageLevelStorage
{
    private readonly object m_source;
    private readonly FieldRefFunc<T> m_accessor;
    private readonly Delegate m_token;

    // Whether m_source is a native root: NativeFieldAt's first test, decided once here instead of as an interface type
    // test after every of(). It cannot change: m_source is readonly, and only NativeBox answers a nonzero
    // NativeRootAddress, from a readonly field (repoguard's fieldRefCasts pins both).
    private readonly bool m_nativeSource;

    // The field-view cache's slot on a VIEW (ж.Views.cs): a chain's inner hop
    // (`Ꮡc.of(Conn.Ꮡin).of(halfConn.ᏑMutex)`) caches here at the slot's cost rather than the weak
    // table's — 8 B per distinct (box, field) pair, since a view exists only because an of() happened.
    // The field views cached on this view (ж.Views.cs): null, one FieldRefBox of any element type, or a ViewEntry list.
    internal object? m_views;

    // The accessor token this view was minted for: what a cached view is matched on (ж.Views.cs).
    internal Delegate ViewToken => m_token;

    Delegate IFirstFieldView.ViewToken => m_token;

    // Only a typed accessor's wrapper reads the field of any box of its struct (ж<T>.FieldRefWrappers).
    ArrayFieldStep? IFirstFieldView.ArrayFieldStep(object source, nuint start, nuint size) =>
        ReferenceEquals(m_source, source) && !ReferenceEquals(m_token, m_accessor) ? new ArrayFieldStep<T>(m_accessor, m_token, start, size) : null;

    // Create a new reference to a field in a heap allocated struct. fieldIdentity carries the
    // original accessor delegate when fieldRefFunc is a per-call closure wrapper (see the typed
    // `of(...)` overload) so pointer equality compares the FIELD, not the wrapper instance.
    internal FieldRefBox(object source, FieldRefFunc<T> fieldRefFunc, Delegate? fieldIdentity = null)
    {
        m_source = source;
        m_accessor = fieldRefFunc;
        m_token = fieldIdentity ?? fieldRefFunc;
        m_nativeSource = source is INativeRooted { NativeRootAddress: not 0 };

        // The box only. The accessor delegate is the caller's (typically a compiler-cached
        // static), and any per-call closure wrapper is charged where it is minted. Leaf-ctor
        // counting per the B1 split — same charge as before it.
        AllocationCounter.Count();
    }

    /// <inheritdoc/>
    public override ref T Value => ref m_accessor(m_source);

    /// <inheritdoc/>
    public override ref T ValueSlot => ref m_accessor(m_source);

    /// <inheritdoc/>
    // A pointer variable viewed as a pointer of another type writes the store back (PointerWordViews.cs).
    // A field of a slice, string or interface header is the header's to commit, as the generated field setter does.
    public override void OnHeaderStore()
    {
        if (m_source is golib.PointerWordView view)
            view.Commit();
        else
            (m_source as IHeaderCommit)?.CommitField();
    }

    // A field reference resolves through Value without a null check — the base's IsNull default
    // (m_isNull, always false for this kind) is exactly the pre-split predicate's answer.

    /// <inheritdoc/>
    // The source identity is resolved through an `of()` chain (SameSource), so the documented
    // invariant holds at every depth: equal pointers produce equal tokens. The offset added is
    // the field's within its IMMEDIATE parent, which is what keeps alignment composing correctly
    // down a nested chain.
    public override nuint PointerOrderToken =>
        m_pointerOrderToken != 0 ? m_pointerOrderToken :
        m_pointerOrderToken = unchecked(SourceBase(m_source) + GoFieldDisplacement(m_source, m_token));

    // Where this field's displacement is counted from: an element or field view's own token, which
    // already carries its Go offset within the allocation, else the allocation's base. Option 3 gave
    // every view the allocation's base, so &s[0].f and &s[1].f, and &o.X.f and &o.Y.f, shared a number.
    private static nuint SourceBase(object source) =>
        source is IInteriorPointer interior && interior.PointerOrderToken is var token and not 0 ? token :
        source is golib.IArrayPointer { ArrayToken: var start and not 0 } ? start :
        AllocationBase(ManagedPointerTokens.AllocationIdOf(source));

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(m_source);

    // The token above, computed once per view. It is a pure function of this view's immutable source
    // identity and field, and a view is cached per (box, accessor), so a repeated conversion of the same
    // field (a reference-bearing field answers its token on every ж -> uintptr) reads it back instead of
    // re-resolving the field's name and Go offset, which allocates. A token is never 0 (AllocationBase sets
    // bit 63), so 0 means "not yet computed"; a racing first read computes the same value twice, harmlessly.
    private nuint m_pointerOrderToken;

    /// <summary>
    /// The field slot's REAL address when this reference's root is native memory, else 0.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A field of a struct the program placed in NATIVE memory (<c>persistentalloc</c>, <c>sysAlloc</c>,
    /// an mmap'd block) has a genuine machine address that nothing can move, and Go's own contract for
    /// such a pointer is ADDRESS identity: <c>unsafe.Pointer</c> round-tripped through <c>uintptr</c>
    /// and back is the same pointer. The <c>uintptr</c> conversion already answers that address (the
    /// operator's `fixed` fallback reads the slot, which for a native root IS the native address);
    /// EQUALITY did not, because each kind compared only against its own kind.
    /// </para>
    /// <para>
    /// MEASURED, runtime row 2026-09-22: <c>lfnodeValidate</c> does
    /// <c>lfstackUnpack(lfstackPack(node, ^uintptr(0))) != node</c>. `node` is <c>&amp;n.LFNode</c> over a
    /// persistentalloc'd MyNode (this kind); the unpacked pointer is a <see cref="NativeBox{T}"/> over the
    /// same address. Same address, different kind, so `!=` read TRUE and Go's FATAL
    /// <c>throw("bad lfnode address")</c> ended the test host after 186 of 10,891 results.
    /// </para>
    /// <para>
    /// This is identity ONLY. <see cref="ж{T}.NativeAddress"/> is deliberately NOT overridden: it gates
    /// the native-word accessors (<c>ReadPointerWord</c>) and <c>unsafe.Add</c>'s byte-stepping arm,
    /// which stay this kind's own. A managed-rooted field reference answers 0 and keeps the source+token
    /// comparison below, unchanged.
    /// </para>
    /// </remarks>
    internal unsafe nuint NativeSlotAddress =>
        !TargetsSharedZeroSizeSlot && IsNativeRootedView ? (nuint)Unsafe.AsPointer(ref ValueSlot) : 0;

    /// <inheritdoc/>
    internal override nuint NativeIdentity => NativeSlotAddress;

    // A Go ZERO-SIZE field's ref target is not its storage: a readonly zero-size field laid out at Go's
    // offset answers golib's shared per-type slot (GoZeroSizeSlot, A17), so the TARGET's address names no
    // field at all. Identity stays (source, field): NativeSlotAddress answers 0 above, and StorageKind None
    // below makes ж -> uintptr hand out the order token (source base + Go field offset). &x.f != &y.f for
    // distinct x and y, as in Go (C2's Z2 field-stays-distinct rule).
    //
    // The test is the TARGET, not the TYPE. This kind also carries golib's aliasing REINTERPRET VIEW
    // (`(*SID)(unsafe.Pointer(&b[0]))` -- Windows' variable-length SID over a byte buffer, Go's opaque
    // zero-size struct), whose target IS the buffer's storage and whose uintptr is that address. Keying
    // on the zero-size TYPE tokenised the view, and the syscall door refused CopySid at argument 1 --
    // os/user's TestLookupGroup family and internal/syscall/windows' TestRunAtLowIntegrity, regressed at
    // the TRAIN I union. Only a ref that lands ON the shared slot is a zero-size FIELD. It costs no
    // instance state: GoZeroSizeFacts<T>.IsZeroSize is a static readonly per T, so every other type
    // folds the whole test away at JIT time.
    private bool TargetsSharedZeroSizeSlot =>
        GoZeroSizeFacts<T>.IsZeroSize && Unsafe.AreSame(ref ValueSlot, ref GoZeroSizeSlot<T>.Ref);

    /// <inheritdoc/>
    public override bool Equals(ж<T>? other)
    {
        if (other is null)
            return false;

        if (ReferenceEquals(this, other))
            return true;

        // A field that is an array (`&x.arr`), or a view of one, is that array, whichever pointer names it
        // (ж.ArrayIdentity.cs).
        if (IsArrayPointee && TryArrayEquals(other, out bool sameArray))
            return sameArray;

        // Two MANAGED-EXACT views (IsManagedExact) are one Go pointer exactly when they share a root and a Go offset. Their
        // order tokens are the root's id over the Go offset, cached per view, so unequal tokens answer at once; equal tokens
        // are confirmed by the root itself, since the id space is finite. Every arm below answers the same for such a pair:
        // neither is native (the native arm sees two zeros), a root's equality is its identity (so different roots are
        // different sources all the way down), and one root at one Go offset is what the token, name, reinterpret and
        // SameGoAddress arms each conclude. Against any other kind such a view is unequal, as the native arm and the kind
        // test below answer. The arms below are the rule; this is their answer without the walk, which TypeScript's checker
        // measured at hundreds of nanoseconds per compare (a *Type is a field promoted through five embedded structs, C51).
        // A native pointer derived from the root may name the field too (DerivedPlaces.cs), so the native arm is asked.
        if (IsManagedExact)
        {
            if (other is not FieldRefBox<T> view)
                return equalsAMovedPointer(other);

            if (view.IsManagedExact)
                return PointerOrderToken == view.PointerOrderToken && ReferenceEquals(ReferentObject, view.ReferentObject);
        }

        // A native-rooted field reference IS its address (see NativeSlotAddress): compare by it, against
        // every kind that can name the same machine address (a NativeBox, another native field reference,
        // an element box over a native slice or array view), and never equal to a managed pointer.
        if (TryNativeIdentityEquals(other, out bool equal))
            return equal;

        // Pointer into a struct field: same source object and field accessor. The comparison uses
        // the field IDENTITY token — the original accessor delegate — never the stored ref
        // function (comparing per-call wrappers made every distinct `&x.field` box unequal).
        if (other is not FieldRefBox<T> fr)
            return false;

        // The same Go address reached through DIFFERENT sources: converted code's flat promoted `&o.X` is one view over
        // `o`, the nested `&o.Inner.X` (and reflect's FieldByName("X").Addr(), which builds the nested chain) a view over
        // `o`'s view of Inner. Go says they are one pointer.
        if (!SameSource(m_source, fr.m_source))
            return SameGoAddress(fr);

        if (m_token.Equals(fr.m_token))
            return true;

        // Two REINTERPRET views of one source are one Go address: each is its source's own storage at offset 0, whatever
        // accessor spelled it -- ReinterpretRef<TDst> for a direct `(*U)(p)`, RootReinterpretRef for a chain re-viewed at
        // its root, UnaliasedRef for a pair that cannot alias (its reads refuse; its address does not change). Go's `==` on
        // pointers is address equality, so no field offset is needed, and SameGoAddress below would need an EXACT order
        // token the source may not have (a field whose Go offset cannot be resolved).
        if (IsReinterpretAccessor(m_token) && IsReinterpretAccessor(fr.m_token))
            return true;

        // The same field reached by the OTHER construction path: converted code's `&s.A` carries go2cs-gen's
        // generated `ᏑA` accessor, reflect's `Field(i).Addr()` carries GoReflect's `goref_A`. Over the same
        // source they are one Go pointer, so compare by the Go field NAME each token spells -- the key
        // PointerOrderToken already resolves both spellings by, which is why their uintptrs always agreed
        // while == answered false and a map keyed by one missed the other (box-equality census, 2026-09-29).
        // "Same declaring type" holds by construction: both tokens are resolved against the one source's pointee.
        // (A PROMOTED field reached two ways has two SOURCES, a flat view over the outer box and a nested chain;
        // the different-sources arm above, SameGoAddress, answers it.)
        if (FieldNameOf(m_token) is { } name && name == FieldNameOf(fr.m_token))
            return true;

        // Two DIFFERENT fields of one source sit at one Go offset only when one is zero-size; Go's comparison then may
        // answer either way, and the address it compares answers equal (SameGoAddress).
        return SameGoAddress(fr);
    }

    // Apart, so that the compare of two views does not carry it.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool equalsAMovedPointer(ж<T> other) => TryNativeIdentityEquals(other, out bool place) && place;

    /// <inheritdoc/>
    // Consistent with Equals on both arms: a native-rooted reference hashes by the address it compares
    // by (NativeBox hashes the same number), every other one by its source identity.
    public override int GetHashCode() =>
        NativeSlotAddress is var address and not 0 ? golib.DerivedPlaces.HashOf(this, address) : IsArrayPointee && TryArrayHash(out int hash) ? hash : SourceIdentityHash(m_source);

    /// <inheritdoc/>
    bool INativeRooted.IsNativeRooted => IsNativeRootedView;

    bool INativeRooted.IsInCMemory => m_source is INativeRooted { IsInCMemory: true };

    // A field of a package-level variable is package-level storage too (Go: outside every heap span).
    bool IPackageLevelStorage.IsPackageLevel => m_source is IPackageLevelStorage { IsPackageLevel: true };

    // The field at its GO offset off a NATIVE root, one hop -- never NativeSlotAddress, which is the CLR
    // slot: a struct carrying a managed reference is laid out automatically, and darwin's converted
    // RawSockaddrInet4 keeps Port at CLR offset 0 where libc wrote it at 2. The offset is the struct's Go
    // layout (GoReflect.GoFieldOffsets, the same pass the order token's displacement reads); a layout that
    // cannot be known answers 0, so the caller keeps its own route and nothing is viewed at a guess.
    //
    // The order matters for cost: the native-root test comes FIRST, so a managed root -- every root the door
    // declines, runtime's cheaprand among them -- pays one interface test and nothing else. A native root
    // pays one memoized lookup per call (GoFieldOffsetOf), never the name read and slice that resolve it.
    nuint INativeRooted.NativeGoFieldAddress =>
        m_source is INativeRooted { NativeRootAddress: var root and not 0 } &&
        GoFieldOffsetOf(m_source, m_token) is var offset and >= 0
            ? root + (nuint)offset
            : 0;

    // An ARRAY field of a struct that lives in NATIVE memory -- `&buf.PathBuffer[0]` over
    // `buf := (*MountPointReparseBuffer)(unsafe.Pointer(&b[0]))`, whose box is a NativeBox over the pinned
    // bytes -- is a native window at the field's GO offset, with the field's declared length. Without it the
    // element door (arrayView) read Value, the struct at the CLR's layout, and took the bytes under the field
    // as an array<E> HEADER: a zeroed buffer read as a null array of length 0 (os createMountPoint's
    // "index out of range [0] with length 0"), a filled one as a fabricated reference. A managed root, a
    // field that is not an array, and a layout that cannot be known answer null, so arrayView keeps its
    // route; a reference-bearing element answers null from the shadow kind, which keeps it too.
    internal override IArray? TryGetNativeArrayView(Type elementType) =>
        NativeArrayWindow() is { } window ? window.TryGetNativeArrayView(elementType) : null;

    // The box ж.of hands out for a field of a struct in NATIVE memory, null for any other root: the native window
    // above for an array field whose Go length is known, else a NativeBox at the field's Go address. So every hop
    // of a native chain is itself native and addresses Go's layout, never the CLR slot.
    internal ж<T>? NativeFieldBox() => m_nativeSource ? NativeFieldAt(m_source, m_token) : null;

    // A view whose source is NATIVE is one ж.of kept because its field had no known Go offset: its CLR slot is not where
    // the field's bytes are. The `**C.T` door (GoCgoArgs.LoadPointer, StorePointer; cgo 3.2 part 1c) refuses it with
    // this, 1a's RequireGoFieldOffset text.
    internal PanicException NoKnownGoOffset() =>
        go.golib.RuntimeErrorPanic.NativeStructLayoutMismatch(PointeeTypeOf(m_source) ?? typeof(T), $"field {FieldNameOf(m_token)} has no known Go offset");

    /// <summary>
    /// The field <paramref name="token"/> names, of the struct a NATIVE root <paramref name="source"/> addresses: a native
    /// box at the field's GO offset, or for an array field whose Go length is known, the native window over it. Null when
    /// <paramref name="source"/> is not a native root or the field's Go layout cannot be known, so the caller keeps its
    /// own route and nothing is viewed at a guess.
    /// </summary>
    /// <remarks>
    /// The one door two callers share (Change A, d17cd3c66e): a field view's own <see cref="NativeFieldBox"/>, with its source
    /// and token, and <c>ж&lt;T&gt;.of</c> on a <see cref="NativeBox{T}"/> root, with the root and the ORIGINAL accessor,
    /// before the view cache is consulted at all (ж.Views.cs). <paramref name="token"/> must be the accessor the field's
    /// name is read off (FieldNameOf), never a per-call wrapper. The derived box retains
    /// <see cref="NativeDerivation.Kept"/> of the root, as every native hop does.
    /// </remarks>
    internal static ж<T>? NativeFieldAt(object source, Delegate token)
    {
        if (source is not INativeRooted { NativeRootAddress: var root and not 0 } || GoFieldOffsetOf(source, token) is not (var offset and >= 0))
            return null;

        nuint address = root + (nuint)offset;

        // An ORDER-TOKEN root (a view of storage that holds a reference, which has no address) has no memory at
        // root + offset either. Its field is the named object's own field at that Go offset, where one of this type sits
        // there; else a box over the number that refuses by name when read. A box over the bare number read as the nil
        // pointer (`&v.b`, where Go reads v.b; COORD 005734Z NIT 3a).
        if (ManagedPointerTokens.IsTaggedToken(root))
            return OfDeclaredLength(source, token, ж<T>.TokenField(root, (nuint)offset)) ??
                   new NativeBox<T>(address, retainedSource: NativeDerivation.Kept(source), aliasesAnOrderToken: true);

        return NativeArrayWindowAt(source, token, address) ?? new NativeBox<T>(address, retainedSource: NativeDerivation.Kept(source));
    }

    // An array field of the view is Go's [N]X, and the named object's field at that offset may be another length:
    // `(*K4)(unsafe.Pointer(&k3))` reads K3's [3]byte as K4's [4]byte. Both are array<X> here, so the interior walk takes
    // it, and the view read 3 elements where Go reads 4. A field whose length differs from the view's declared one, at
    // any level of a many-dimensional array ([2][3]byte read as [2][4]byte reads row 1 from byte 3 here, byte 4 in Go),
    // answers null, so the field refuses by name as the whole-value read `*v` does. A length the declaration does not
    // state keeps the walk's answer.
    private static ж<T>? OfDeclaredLength(object source, Delegate token, ж<T>? field)
    {
        if (field is null || NativeArrayField.Element is null || GoArrayDimsOf(source, token) is not { } dims)
            return field;

        object? level = field.Value;

        foreach (nint declared in dims)
        {
            if (level is not IArray held)
                return field;

            if (held.Length != declared)
                return null;

            // Every element of one level has the same length; the first stands for them all.
            if (held.Length == 0)
                return field;

            level = held[0];
        }

        return field;
    }

    private ж<T>? NativeArrayWindow() =>
        ((INativeRooted)this).NativeGoFieldAddress is var address and not 0 ? NativeArrayWindowAt(m_source, m_token, address) : null;

    private static ж<T>? NativeArrayWindowAt(object source, Delegate token, nuint address)
    {
        if (NativeArrayField.Element is not { } element)
            return null;

        nint length = GoArrayLengthOf(source, token);

        // The window is X's registered door (NativeArrayOpeners), compiled only for an [N]X field some compilation
        // declares, never a generic method closed by reflection (Native AOT has no code for one over a value type).
        // T is array<X>, so the window IS a ж<T>.
        return length >= 0 ? (ж<T>)NativeArrayOpeners.OpenArray(element, address, length, NativeDerivation.Kept(source)) : null;
    }

    // X for an array field type T = array<X>, else null: a pure type query, decided once per T.
    private static class NativeArrayField
    {
        internal static readonly Type? Element =
            typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>) ? typeof(T).GetGenericArguments()[0] : null;
    }

    // A directly declared array field's Go length (its [N]), read from the struct's Go fields: -1 when the
    // field is promoted, not an array, or not one-dimensional, so the caller keeps its route.
    private static nint GoArrayLengthOf(object source, Delegate fieldId) =>
        GoArrayDimsOf(source, fieldId) is { Length: 1 } dims ? dims[0] : -1;

    // The declared Go lengths of a directly declared array field, outermost first, or null.
    private static nint[]? GoArrayDimsOf(object source, Delegate fieldId)
    {
        if (PointeeTypeOf(source) is not { } structType || FieldNameOf(fieldId) is not { } fieldName)
            return null;

        return s_goArrayDims.GetOrAdd((structType, fieldName), static key =>
        {
            GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(key.Item1);
            int index = IndexOfAccessorField(fields, fields.Length, key.Item2);

            return index >= 0 && fields[index].Path.Length == 1 && fields[index].ArrayDims is { Length: > 0 } dims ? dims : null;
        });
    }

    private static readonly ConcurrentDictionary<(Type, string), nint[]?> s_goArrayDims = new();

    // A field's Go offset per accessor, memoized beside the displacement above and on the same terms: an
    // entry records the source type it was resolved for, so it is exact on a match and re-resolved on a
    // mismatch. Resolving reads the field's name off the delegate and slices it, which allocates; the door
    // asks on every call. -1 is "no Go layout", and it is cached too.
    internal static nint GoFieldOffsetOf(object source, Delegate fieldId)
    {
        Type sourceType = source.GetType();

        if (GoBoxTables.GoOffsetsByAccessor.TryGetValue(fieldId, out GoBoxTables.FieldGoOffset? cached) && ReferenceEquals(cached.SourceType, sourceType))
            return cached.Value;

        nint offset = IsReinterpretAccessor(fieldId) ? 0 :
            PointeeTypeOf(source) is { } structType && FieldNameOf(fieldId) is { } fieldName
                ? s_goFieldDisplacements.GetOrAdd((structType, fieldName), static key => ResolveGoFieldOffset(key.Item1, key.Item2))
                : -1;

        GoBoxTables.GoOffsetsByAccessor.AddOrUpdate(fieldId, new GoBoxTables.FieldGoOffset(sourceType, offset));

        return offset;
    }

    /// <inheritdoc/>
    // A field reference's storage is its container's, recursively: `Ꮡo.of(Ꮡin).of(Ꮡv)` hangs off
    // a per-access intermediate box whose own storage is the outer allocation's.
    public override object? PinnableStorage =>
        m_source is INilPointer parent ? parent.PinnableStorage : m_source as Array;

    /// <inheritdoc/>
    // THE REPAIR. A field reference ALWAYS names a real interior address — that is what it is —
    // and only its PINNABILITY depends on the root. PinnableStorage recurses to the parent, so a
    // root with no pinnable slot answers null all the way down; reading that null as "no address"
    // tokenised `жfd.of(жpfd).of(жSysfd)` and the kernel refused it on every Windows TCP dial.
    // The pointee there is reference-FREE and its address was correct before the merge; the root
    // being reference-bearing is a fact about the container, not about whether an address exists.
    //
    // The one exception is the FIELD's own type, mirroring ElemRefBox (ruling 2026-09-22): a field
    // that itself holds managed references answers None, so ж -> uintptr hands out an order token,
    // never its raw address. The CLR lays such a struct out automatically and the address is
    // unpinned, so a native writer given it writes its own layout over object references: os's
    // `unix.Fstatat(parent, n, &fs.sys, ...)` had the kernel write 144 bytes of `struct stat` over
    // a reference-bearing syscall.Stat_t (every Root Stat/Lstat read size 1000 and mode p---------).
    // A token is refused by the kernel (EFAULT) and carried by the linux keystone's marshal. The
    // repair above is untouched: the TCP dial's Sysfd is reference-free and keeps its address.
    //
    // THE SECOND EXCEPTION, a REINTERPRET of a first field (COORD, G design OK 2026-10-17). Go's
    // `(*byte)(unsafe.Pointer(&rdb.header))` names rdb's own address through its first field, and os_windows_test.go's
    // createDirLink hands it to DeviceIoControl with a length that runs PAST the header into `detail [16384]byte`. That
    // root is reference-bearing here (detail is an array<byte>), so the bytes after the header's raw address are the
    // CLR's image of the struct, not Go's, and windows refused the buffer (ERROR_INVALID_REPARSE_DATA, os TestRootMulti*).
    // So a reinterpret view that widens at Go offset 0 to a MANAGED root whose CLR layout is provably not Go's
    // (GoReflect.ClrLayoutMismatch) yet has a deep native image answers None: ж -> uintptr hands out its order token,
    // which is its root's own number (the reinterpret hop and the first field both sit at Go offset 0, so
    // uintptr(&rdb.header) == uintptr(&rdb) as in Go), and the windows funnel's deep form copies the whole root at Go's
    // layout and decodes it back (NativeStructMarshal.WidestAtSameAddress).
    // Managed reads through the view are untouched; only the number handed out changes. Kept narrow on purpose: a DIRECT
    // field pointer crosses as its raw address, whatever its number is (an overlapped word is written by the kernel after the call returns, so it must
    // stay the caller's memory, never a copy freed at return), as does a root with no native image (the Sysfd repair) and
    // a reference-free root, whose CLR layout is Go's.
    public override PointerStorage StorageKind =>
        RuntimeHelpers.IsReferenceOrContainsReferences<T>() || TargetsSharedZeroSizeSlot || CrossesAsItsRoot ? PointerStorage.None :
        PinnableStorage is null ? PointerStorage.Unpinnable : PointerStorage.Pinnable;

    // The second exception above. The accessor test comes first, so every other field view pays one delegate read.
    private bool CrossesAsItsRoot =>
        IsReinterpretAccessor(m_token) &&
        NativeStructMarshal.WidestAtSameAddress(this) is var root && !ReferenceEquals(root, this) &&
        root is not INativeRooted { IsNativeRooted: true } &&
        PointeeTypeOf(root) is { } rootType && GoReflect.ClrLayoutMismatch(rootType) is not null;

    /// <inheritdoc/>
    // Recurse: the source of a nested field ref is a per-call intermediate box, never an
    // allocation of its own. The chain is finite — each `of` wraps a strictly outer pointer.
    public override object ReferentObject =>
        m_source is INilPointer parent ? parent.ReferentObject : m_source;

    // ---- the promoted-field identity arm (COORD 2026-10-12) ----

    // Two managed-rooted field views of ONE root allocation at ONE Go offset are one Go pointer: the same allocation
    // (ReferentObject resolves an of() chain to its root) and the same order token (allocation base plus the Go offset,
    // composed down the chain). The root itself is asked and not its number: the numbers start again after 2^29
    // allocations, so two live variables can hold one (J455; GolibTests PointerNumberReuseTests). T is the same by construction (Equals(ж<T>)), and a pointer of another type at that
    // offset is another Go type, never compared equal. Both tokens must be EXACT -- every hop's offset resolved from the
    // Go layout -- since an unresolved hop falls to a hash displacement that could agree by accident. A native-rooted view
    // keeps its address comparison above. Two zero-size fields at one offset compare equal here, which Go allows: "Pointers
    // to distinct zero-size variables may or may not be equal" (The Go Programming Language Specification, Comparison
    // operators).
    private bool SameGoAddress(FieldRefBox<T> other) =>
        NativeSlotAddress == 0 && other.NativeSlotAddress == 0 &&
        OrderTokenIsExact && other.OrderTokenIsExact &&
        PointerOrderToken == other.PointerOrderToken &&
        ReferenceEquals(ReferentObject, other.ReferentObject);

    // Whether this view's order token is base plus Go offsets all the way down: its own field's offset resolved, and its
    // source's token exact in turn (a root box's base is; an element view's index times the Go stride is).
    bool IExactOrderToken.OrderTokenIsExact => OrderTokenIsExact;

    bool IExactOrderToken.IsManagedExact => IsManagedExact;

    // The source this view is the first field of: the field's Go offset in its source is 0. An offset the Go
    // layout cannot resolve (-1) is not 0, so an unknown layout never claims a parent.
    object? IFirstFieldView.FirstFieldParent => GoFieldOffsetOf(m_source, m_token) == 0 ? m_source : null;

    private bool OrderTokenIsExact => (IdentityFacts & FactExact) != 0;

    private bool IsNativeRootedView => (IdentityFacts & FactNativeRooted) != 0;

    private bool IsManagedExact => (IdentityFacts & FactManagedExact) != 0;

    // The identity facts, computed on first use and kept in m_identityFacts (ж.cs). Each is a pure function of this view's
    // source and field, both immutable, and of its source's own facts, so a chain computes each hop once rather than
    // re-walking every hop below it on every compare. A racing first read computes the same byte twice, harmlessly.
    private const byte FactsKnown = 1, FactNativeRooted = 2, FactExact = 4, FactManagedExact = 8, FactHeldField = 16, FactHeldKnown = 32;

    private byte IdentityFacts => m_identityFacts != 0 ? m_identityFacts : m_identityFacts = ComputeIdentityFacts();

    // Whether the field's number is its place, asked where a number is made and not by a compare, which would pay for it on
    // every new view. A racing read that loses this answer computes it again.
    private bool IsHeldField
    {
        get
        {
            byte facts = IdentityFacts;

            if ((facts & FactHeldKnown) == 0)
                m_identityFacts = facts |= (byte)(FactHeldKnown | (NamesHeldField() ? FactHeldField : 0));

            return (facts & FactHeldField) != 0;
        }
    }

    private byte ComputeIdentityFacts()
    {
        byte facts = FactsKnown;

        // Native memory, recursively through an of() chain (INativeRooted).
        bool nativeRooted = m_source is INativeRooted { IsNativeRooted: true };

        // Base plus Go offsets all the way down: this field's offset resolved, and its source's token exact in turn (a root
        // box's base is; an element view's index times the Go stride is).
        bool exact = GoFieldOffsetOf(m_source, m_token) >= 0 && (m_source is not IExactOrderToken source || source.OrderTokenIsExact);

        if (nativeRooted)
            facts |= FactNativeRooted;

        if (exact)
            facts |= FactExact;

        if (!nativeRooted && exact && m_source switch
            {
                IExactOrderToken view => view.IsManagedExact,
                IPlainHeapRoot root => root.IsPlainHeapRoot,
                _ => false
            })
        {
            facts |= FactManagedExact;
        }

        return facts;
    }

    // A field with no reference in it, of a variable or an element that holds one: its number is its place there
    // (FieldPlaces.cs). So is that of a field of a view cut over such a field while it was held still.
    private bool NamesHeldField() =>
        OrderTokenIsExact && (IsNativeRootedView
            ? m_source is golib.IFieldHolder { NumberIsItsPlace: true }
            : !RuntimeHelpers.IsReferenceOrContainsReferences<T>() && RootHoldsReferences && StorageKind is not PointerStorage.None &&
              m_source is not INativeIdentity { NativeIdentityOrZero: not 0 });

    // ---- identity helpers (unchanged bodies, relocated with their sole consumer) ----

    private static bool SameSource(object source1, object source2)
    {
        return ReferenceEquals(source1, source2) ||
               (source1 is INilPointer && source2 is INilPointer && source1.Equals(source2));
    }

    private static int SourceIdentityHash(object source)
    {
        return source is INilPointer parent ? parent.GetHashCode() : RuntimeHelpers.GetHashCode(source);
    }

    // The displacement a field view adds to its source's allocation base, cached by the accessor delegate
    // (the view's identity token). A view is cached per (box, accessor), so every FRESH box pays its
    // view's first token, and resolving it by name costs a Type[] (PointeeTypeOf's generic-argument
    // read) and a sliced name string (FieldNameOf) each time. The answer is a pure function of the
    // source box's TYPE and the accessor, so an entry that records the source type it was resolved for
    // is exact on a match and re-resolves on a mismatch -- no assumption about which boxes an accessor
    // serves. Weak on the delegate: an accessor built per call leaves nothing behind.
    private static nuint GoFieldDisplacement(object source, Delegate fieldId)
    {
        Type sourceType = source.GetType();

        if (GoBoxTables.DisplacementsByAccessor.TryGetValue(fieldId, out GoBoxTables.FieldDisplacement? cached) && ReferenceEquals(cached.SourceType, sourceType))
            return cached.Value;

        nuint displacement = ResolveGoFieldDisplacement(source, fieldId);
        GoBoxTables.DisplacementsByAccessor.AddOrUpdate(fieldId, new GoBoxTables.FieldDisplacement(sourceType, displacement));

        return displacement;
    }

    private static nuint ResolveGoFieldDisplacement(object source, Delegate fieldId)
    {
        if (IsReinterpretAccessor(fieldId))
            return 0;

        Type? structType = PointeeTypeOf(source);
        string? fieldName = FieldNameOf(fieldId);

        if (structType is not null && fieldName is not null &&
            s_goFieldDisplacements.GetOrAdd((structType, fieldName), static key => ResolveGoFieldOffset(key.Item1, key.Item2)) is { } offset && offset >= 0)
        {
            return (nuint)offset;
        }

        return unchecked((nuint)(uint)fieldId.GetHashCode());
    }

    private static readonly ConcurrentDictionary<(Type, string), nint> s_goFieldDisplacements = new();

    // The field's Go offset in structType: a field of its own, else a field PROMOTED through VALUE embeds, by Go's rule --
    // the shallowest depth that has the name wins, and it must hold exactly one (an ambiguous name selects nothing). A
    // promotion through an embedded POINTER is not followed: it names storage in another allocation, and the converter
    // roots those views at the pointer. Without the promoted arm, converted code's flat `&o.X` (`Ꮡo.of(Outer.ᏑX)`) had no
    // offset and fell to a hash displacement, so its order token could not agree with the nested `&o.Inner.X`'s.
    private static nint ResolveGoFieldOffset(Type structType, string fieldName)
    {
        List<(Type type, nint baseOffset)> level = [(structType, 0)];

        for (int depth = 0; depth < 16 && level.Count > 0; depth++)
        {
            List<(Type type, nint baseOffset)> next = [];
            nint found = -1;
            int matches = 0;

            foreach ((Type type, nint baseOffset) in level)
            {
                if (GoReflect.GoFieldOffsets(type) is not { } offsets)
                    continue;

                GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(type);
                int index = IndexOfAccessorField(fields, offsets.Length, fieldName);

                for (int i = 0; i < fields.Length && i < offsets.Length; i++)
                {
                    if (i == index)
                    {
                        found = baseOffset + offsets[i];
                        matches++;
                    }
                    else if (fields[i].Embedded && fields[i].Type.IsValueType)
                    {
                        next.Add((fields[i].Type, baseOffset + offsets[i]));
                    }
                }
            }

            if (matches > 0)
                return matches == 1 ? found : -1;

            level = next;
        }

        return -1;
    }

    // The Go field an accessor's name stands for, -1 when there is none. The accessor has the name of the C# member, which
    // is Δ-led where the converter renamed the field (`ᏑΔT` for the field T of `Own[T any]`, `ᏑΔNode` for the field Node of
    // Node), and also where Go's own name starts with Δ. The Go fields have their Go names, so the name as it is comes first.
    private static int IndexOfAccessorField(GoReflect.GoFieldInfo[] fields, int count, string accessorName)
    {
        int index = indexOf(accessorName);

        return index < 0 && accessorName.StartsWith(ShadowVarMarker, StringComparison.Ordinal) ? indexOf(accessorName[ShadowVarMarker.Length..]) : index;

        int indexOf(string goName)
        {
            for (int i = 0; i < fields.Length && i < count; i++)
            {
                if (fields[i].Name == goName)
                    return i;
            }

            return -1;
        }
    }

    // The type a source box points AT: `ж<S>` → S — the shared base-chain walk, so it answers for
    // every constructed box including the per-kind subclasses.
    private static Type? PointeeTypeOf(object source)
    {
        return GoReflect.TryBoxPointee(source.GetType(), out Type? pointee) ? pointee : null;
    }

    // The Go field name behind an accessor delegate, in either spelling the two construction paths
    // produce (go2cs-gen's TypeGenerator and GoReflect.buildFieldAccessor) — a contract between
    // siblings, not a guess about arbitrary delegates.
    private const char PointerFieldAccessorPrefix = 'Ꮡ';

    internal static string? FieldNameOf(Delegate fieldId)
    {
        string name = fieldId.Method.Name;

        if (name.StartsWith(GoReflect.FieldAccessorPrefix, StringComparison.Ordinal))
            return name[GoReflect.FieldAccessorPrefix.Length..];

        return name.Length > 1 && name[0] == PointerFieldAccessorPrefix ? name[1..] : null;
    }

    // A REINTERPRET view -- Reinterpret's aliasing kind, whose accessor is ж<TSource>.ReinterpretRef<T> -- is its source's
    // own storage read as another type: `(*U)(unsafe.Pointer(p))` is p's address, so the hop is Go offset 0 whatever the
    // two types are. Counting it so gives the view its source's order token (one Go address, one number) and lets a
    // reinterpret of a first field widen to its struct (IFirstFieldView). Every other view resolves its field by name.
    // The box this view re-reads as T when it is a REINTERPRET view, else null. Reinterpret re-views it rather than this
    // view, so a chain of pointer conversions stays one view over one box (PointerExtensions.Reinterpret).
    internal object? ReinterpretRoot => IsReinterpretAccessor(m_token) ? m_source : null;

    object? IReinterpretView.ReinterpretRoot => ReinterpretRoot;

    // ReinterpretUnaliased's accessor refuses every read, so such a view names no array that can be asked for its start.
    private protected override bool HasNoArrayStart => m_token.Method.Name == nameof(ж<byte>.UnaliasedRef);

    // ReinterpretUnaliased's refusing accessor is a reinterpret view too: same address, same root.
    private static bool IsReinterpretAccessor(Delegate fieldId) =>
        fieldId.Method is { Name: nameof(ж<byte>.ReinterpretRef) or nameof(ж<byte>.RootReinterpretRef) or nameof(ж<byte>.UnaliasedRef), DeclaringType: { IsGenericType: true } owner } &&
        owner.GetGenericTypeDefinition() == typeof(ж<>);
}
