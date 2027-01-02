// ж.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using go.golib;
using static go.golib.PointerHelpers;

[assembly:InternalsVisibleTo("go.unsafe")]
[assembly:InternalsVisibleTo("GolibTests")]
[assembly:InternalsVisibleTo("go.runtime")] // runtime.Gosched delegates to golib's GoschedBackoff escalation
[assembly:InternalsVisibleTo("go.internal.sync"), InternalsVisibleTo("go.unique")] // for one use each: the hand-owned HashTrieMap (sync.Map) and unique's newCanonMap take map's own key comparer, GoEqualityComparer.ForKeys

namespace go;

/// <summary>
/// Represents a heap allocated reference to an instance of type <typeparamref name="T"/> — the
/// managed form of a Go pointer (<c>*T</c>).
/// </summary>
/// <remarks>
/// <para>
/// THE ABSTRACT BASE of the per-kind pointer model (B1, <c>docs/phase4/DESIGN-zh-box-b1.md</c>
/// §3, ratified 2026-08-26). Every DECLARED pointer position in converted code is typed
/// <c>ж&lt;T&gt;</c> and never changes; every INSTANCE is one of exactly four kinds, each a
/// subclass carrying only its own storage:
/// </para>
/// <list type="bullet">
/// <item><see cref="StandardBox{T}"/> — a heap box that IS the storage it names (UNSEALED:
/// <c>@unsafe.Pointer</c> derives from its <c>uintptr</c> instantiation, per P-F5).</item>
/// <item><see cref="FieldRefBox{T}"/> — a pointer into a field of another allocation.</item>
/// <item><see cref="ElemRefBox{T}"/> — a pointer to an element of managed collection
/// storage.</item>
/// <item><see cref="NativeBox{T}"/> — an alias of a native address (and the §4 source-retention
/// carrier).</item>
/// </list>
/// <para>
/// The base carries the TWO fields every kind owns — the structural nil mark
/// (<see cref="m_isNull"/>, set only by kind constructors under the amendment-7 contract: the
/// standard nil ctor, and a zero-address native mint) and the pin
/// (<see cref="m_pin"/> — every kind's storage can be pinned on address-take, which is what keeps
/// <see cref="EnsureStableAddress"/>/<see cref="IsPinnedAt"/> base-resident over one virtual
/// <see cref="PinnableStorage"/>). Everything else dispatches per-kind through the abstract
/// accessors, measured ≤ the pre-split branch chains on both runtimes (the banked §1/§2 benches).
/// A missed construction site is a COMPILE error (CS0144 on the abstract base), never a
/// wrong-kind box.
/// </para>
/// </remarks>
/// <summary>
/// What a box's pointer value IS — the three-way answer the pointer-to-scalar operators need,
/// which a pinnability question cannot give them.
/// </summary>
/// <remarks>
/// Two answers were conflated before this existed: "no pinnable storage" was read as "no address",
/// which is true of a standard box over a reference-bearing pointee and of the header kinds, and
/// FALSE of a field or element reference whose root merely happens to be reference-bearing. The
/// middle answer below is that class, and it is the one the merged Q44 arm turned into a token.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public enum PointerStorage
{
    /// <summary>
    /// No storage whose address means anything: the value is an order token, never an address.
    /// A standard box over a reference-bearing pointee, and the header kinds, whose value is
    /// materialized rather than resident.
    /// </summary>
    None,

    /// <summary>
    /// A real machine address that CANNOT be held still — an interior reference into an
    /// allocation with no pinnable slot. The address is correct the moment it is taken and may
    /// move afterwards; that is the standing pin-unheld hole, older than this enum and not
    /// closed by it, and it is still strictly better than handing the kernel a non-address.
    /// </summary>
    Unpinnable,

    /// <summary>
    /// A real machine address that can be pinned, and is, before it is handed out.
    /// </summary>
    Pinnable
}

[System.Diagnostics.DebuggerDisplay("{ToString(),nq}")]
[System.Diagnostics.DebuggerTypeProxy(typeof(ж<>.DebugView))]
public abstract partial class ж<T> : ICorePointer<ж<T>, T>, IEquatable<ж<T>>, INilPointer, IUntypedSlotAccess, IGoReflectBox, IAllocationIdentity, IPrintPointer, IGoEquatable, IHeldStorage, INilCopy
{
    object INilCopy.CopyOfNil() => MemberwiseClone();

    // The debugger's view (DebuggerTypeProxy): the pointee, or null for the nil pointer -- reading a nil
    // box's Value would be Go's nil dereference, which a debugger must never trigger.
    internal sealed class DebugView(ж<T> value)
    {
        public object? Value => value.IsNull ? null : value.Value;
    }

    // The ONE storage fact every kind shares: whether this box IS the nil pointer. STRUCTURAL —
    // set only at construction, by the kind ctor contracts (see the class remarks); the
    // value-peeking refinement for a standard box lives in StandardBox.IsNull.
    private protected readonly bool m_isNull;

    // Option 3b: a heap box's allocation id, minted on its first token read (StandardBox). It is declared
    // HERE, beside m_isNull, because the CLR lays out a base class's fields as one pointer-aligned block:
    // an int in the derived class costs a box 8 bytes, while here it fills m_isNull's padding for 0.
    private protected int m_id;

    // A field view's identity facts (FieldRefBox), computed once from its immutable source and field: whether it is
    // native-rooted, whether its order token is exact, and whether its identity is MANAGED-EXACT, which lets Equals
    // compare two views by root and Go offset instead of walking both chains. Declared here for the reason m_id is:
    // a byte in the derived class costs every field view 8 bytes, while here it fills the same padding for 0.
    private protected byte m_identityFacts;

    // A pin this box OWNS, kept alive for the box's lifetime and freed when the box is collected
    // (the PinnedBuffer finalizer releases the GCHandle). Serves every kind: a standard box's
    // slot, a field/element reference's canonical backing, and a reinterpret-derived native
    // box's source storage are all "an address of managed storage that must hold still".
    private protected PinnedBuffer? m_pin;

    private protected ж(bool isNull = false) => m_isNull = isNull;

    /// <summary>
    /// Gets a reference to the value this pointer names, panicking on a nil dereference
    /// (Go's <c>*p</c>).
    /// </summary>
    /// <exception cref="InvalidOperationException">Cannot get reference to value, source is not a valid array or slice pointer.</exception>
    public abstract ref T Value { get; }

    /// <summary>
    /// Gets a reference to the value slot, whatever it holds: where <see cref="Value"/> also panics for a value that is
    /// null, this panics for the nil pointer alone.
    /// </summary>
    /// <remarks>
    /// The converter writes it for a dereference <c>*p</c> whose value may legitimately be null: a value of a
    /// <em>reference</em> type (a pointer, slice, map, func, channel or interface), or one of a type parameter's type.
    /// There <c>.Value</c> would test the held value as well, and Go does not: <c>*(&amp;p)</c>, where <c>p</c> is a nil
    /// <c>*T</c>, slice or map, yields the nil value. Returns the <em>real</em> slot — reads and writes both persist.
    /// The nil pointer has no slot: it is one box for the whole process, so a store into its storage would be read back
    /// through every other nil <c>*T</c>.
    /// </remarks>
    public abstract ref T ValueSlot { get; }

    /// <summary>
    /// Go's <c>*p</c> read as a VALUE (a copy), panicking on a nil dereference. The converter emits it in place of
    /// <c>~p</c> for an rvalue dereference whose pointee is a Go struct kept out of inline arrays.
    /// </summary>
    /// <remarks>
    /// On every box but a <see cref="NativeBox{T}"/> this is <c>~p</c>. A native box over such a struct reads its
    /// bytes at Go's own field offsets into a fresh managed value (B2, 2026-11-15): the struct's arrays are managed
    /// references in go2cs, so its CLR layout is not its Go layout and the whole-value read through
    /// <see cref="Value"/> is refused by name. A copy is exact for a read, since nothing can alias it, so the
    /// decode never has to write back. Writes keep <see cref="Value"/>, and its refusals.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public T GoValue()
    {
        if (IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        return ReadGoValue();
    }

    // The value GoValue returns once the nil check has passed: the slot's, except where the box's storage is not a T
    // laid out by the CLR (NativeBox).
    private protected virtual T ReadGoValue() => ValueSlot;

    /// <inheritdoc/>
    // The dereference-guard nil question. For every non-standard kind this is exactly the
    // structural mark (their storage resolves without a null check); StandardBox refines it with
    // the value peek its own storage doctrine requires.
    public virtual bool IsNull => m_isNull;

    /// <inheritdoc/>
    // The IDENTITY nil question: whether this box IS the nil pointer (structural, never
    // value-peeking). One non-virtual read — DerefOrNull's fast path (V5's one-field fix).
    public bool IsNilPointer => m_isNull;

    // The pre-split three-term predicate (`no fieldRef && no elemRef && m_isNull`) reproduced by
    // the kind ctor contracts: FieldRefBox/ElemRefBox never set the mark, StandardBox sets it
    // from its nil ctor, NativeBox sets it for the zero address — so the base mark IS the
    // predicate on every constructible instance (amendment 7).
    internal bool IsNilStandardPointer => m_isNull;

    /// <summary>Gets a flag indicating whether this pointer aliases a NATIVE address.</summary>
    public bool IsNative => NativeAddress != 0;

    /// <summary>
    /// Gets the native address this pointer aliases, or 0 for every managed-storage kind.
    /// </summary>
    public virtual nuint NativeAddress => 0;

    // ---- the atomic pointer-word boundary (NativeBox overrides; see its doc) ----

    /// <summary>Atomically reads the pointer-sized word a NATIVE-backed box aliases (acquire semantics).</summary>
    public virtual nuint ReadPointerWord() => throw NonNativeWordAccess();

    /// <summary>Atomically exchanges the pointer-sized word a NATIVE-backed box aliases, returning the previous word.</summary>
    public virtual nuint ExchangePointerWord(nuint value) => throw NonNativeWordAccess();

    /// <summary>Atomically compare-and-swaps the pointer-sized word a NATIVE-backed box aliases.</summary>
    public virtual bool CompareExchangePointerWord(nuint old, nuint @new) => throw NonNativeWordAccess();

    // ---- element machinery (ElemRefBox overrides; base defaults are the no-element answers) ----

    // The raw (collection, index) pair for an element reference that kept its ORIGINAL
    // collection, used by the bounds-check extension; null for the fast arm and every other kind.
    internal virtual (IArray, int)? ArrayRef => null;

    // Real managed element storage behind this pointer, when it exists and deref-equivalence
    // holds (see ElemRefBox).
    internal virtual bool TryGetElementStorage([NotNullWhen(true)] out T[]? backing, out nint index)
    {
        backing = null;
        index = 0;
        return false;
    }

    // The element box's field-view slot (ж.Views.cs), a null reference for every other kind. The view lookup
    // reaches the slot through this virtual because a method of ж<T> must not name ElemRefBox<T>: that one
    // mention makes every pointer type reach array<T>, whose AliasPointer names ж<array<T>>, one nesting level
    // deeper each lap, and Native AOT expands the loop to its cut-off (IL3054) for every type a program touches.
    internal virtual ref object? ElementViews => ref Unsafe.NullRef<object?>();

    // The pinned-reinterpret arm of the Reinterpret fallback (element storage only).
    internal virtual ж<TDst>? TryPinnedReinterpret<TDst>() => null;

    // The element view of a pointer-to-array that names NATIVE memory (Go's *[N]T over off-heap
    // storage), or null for every other kind — which is every kind but one, so the default is the
    // whole answer for the corpus. Consulted by arrayView BEFORE it touches Value, because such a
    // box HAS no materializable Value: Go's *[N]T points at bare contiguous elements with no
    // header, so reading an array<T> from that address would reinterpret element bytes AS the
    // header and hand back a garbage T[] (Q58; the measured prestub null read this seam exists to
    // prevent).
    //
    // A METHOD returning null, never a field: this base is per-BOX, so instance state added here
    // is a corpus-wide byte cost on every pointer in the corpus. The address and the length live
    // on the one kind that has them.
    //
    // NON-GENERIC (trim stage 3c-1): the requested element type is an argument, so a native box refuses a mismatch
    // before it builds anything, exactly as the generic form did, and reflect's door (IGoReflectBox.ReflectElementAt)
    // reaches it without closing a generic method over a run-time type.
    internal virtual IArray? TryGetNativeArrayView(Type elementType) => null;

    // ---- minting (the of()/at() surface — unchanged signatures, kind ctors behind them) ----

    /// <summary>
    /// Gets a pointer to a field of the struct this pointer references (Go's <c>&amp;p.field</c>).
    /// </summary>
    public ж<TElem> of<TElem>(FieldRefFunc<TElem> fieldRefFunc)
    {
        // the cached view: one FieldRefBox per (box, accessor) for the box's life (ж.Views.cs)
        return nativeFieldView(viewOf(fieldRefFunc));
    }

    /// <summary>
    /// Gets a pointer to a field of the struct this pointer references, via a typed accessor
    /// (equality compares the ORIGINAL accessor — see FieldRefBox). The view is cached per
    /// (box, accessor); the per-call wrapper is resolved only on a cache miss (ж.Views.cs).
    /// </summary>
    public ж<TElem> of<TElem>(FieldRefFunc<T, TElem> fieldRefFunc)
    {
        return nativeFieldView(viewOf(fieldRefFunc));
    }

    private static class FieldRefWrappers<TElem>
    {
        public static FieldRefFunc<TElem> For(FieldRefFunc<T, TElem> fieldRefFunc)
        {
            return (FieldRefFunc<TElem>)GoBoxTables.FieldRefWrappers.GetValue(fieldRefFunc, Wrap);
        }

        // The table's factory itself, not a lambda over it: this class is instantiated per (struct, field type), a
        // converted program touches many of them before main, and a lambda costs each three more methods to compile.
        private static Delegate Wrap(Delegate accessor)
        {
            FieldRefFunc<T, TElem> fieldRefFunc = (FieldRefFunc<T, TElem>)accessor;

            return (FieldRefFunc<TElem>)getFieldRef;

            ref TElem getFieldRef(object structPtr)
            {
                // For() is the only way to this wrapper, and both For() calls build a FieldRefBox with `this`, a ж<T>, as
                // the source (repoguard's fieldRefCasts). So structPtr is a ж<T>.
                System.Diagnostics.Debug.Assert(structPtr is ж<T>, "the field-ref wrapper is only built with a ж<T> source");
                ж<T> typedPtr = Unsafe.As<ж<T>>(structPtr);

                return ref fieldRefFunc(ref typedPtr.Value);
            }
        }
    }

    /// <summary>
    /// A reference to a field of the struct this pointer references -- Go's <c>p.f</c>, read, written or passed by
    /// reference -- with no box in between. The field properties go2cs-gen emits for a struct reached through
    /// <c>unsafe.Pointer</c> read here, so the site reads as Go does: <c>buf.SubstituteNameOffset = x</c>.
    /// </summary>
    /// <remarks>
    /// A managed root answers the struct's own slot, <c>fieldRefFunc(ref Value)</c>, exactly what
    /// <c>p.Value.f</c> reaches. A NATIVE root answers the field at its GO offset (see
    /// <see cref="NativeBox{T}.FieldRef{TF}"/>): the CLR layout of a struct holding a managed reference is not
    /// Go's, so the struct's own slot would read and write the wrong bytes, and its whole-value read refuses.
    /// </remarks>
    public ref TF field<TF>(FieldRefFunc<T, TF> fieldRefFunc) =>
        ref this is NativeBox<T> native ? ref native.FieldRef(fieldRefFunc) : ref fieldRefFunc(ref Value);

    /// <summary>
    /// Gets a pointer to a field that is itself accessed through a pointer-yielding accessor.
    /// </summary>
    public ж<TElem> of<TElem>(FieldPtrFunc<T, TElem> fieldPtrFunc)
    {
        return fieldPtrFunc(ref Value);
    }

    // ---- the array-backing publish (see arrayView/publishArrayBacking below) ----

    // Per-INSTANTIATION constant: can a T value carry a LAZILY-materialized array backing that has
    // to be published into this box's storage before an element pointer is taken?
    //
    // ⚠ A reflection-BUILT constrained delegate (GetMethod + MakeGenericMethod(typeof(T)) +
    // CreateDelegate, in a static initializer) stood in for this guard until 2026-08-10, and that
    // shape is FATAL under Native AOT: the value-type generic instantiation is reachable only
    // through reflection, ILC emits no native code for it, and the first ж<> type-init of any
    // AOT-published program threw NotSupportedException (all 13 perf-suite binaries died before
    // main — d5c0c9c10). NEVER reintroduce it. The pure TYPE queries below are a different thing
    // entirely: they build no code, so ILC answers them from the type system.
    private protected static readonly bool s_publishArrayBacking = computePublishArrayBacking();

    private static bool computePublishArrayBacking()
    {
        // Only a VALUE type can lose a lazily-materialized backing to a copy — a class wrapper's
        // backing is shared by reference, so a "copy" of it is the same object.
        if (!typeof(T).IsValueType || !typeof(IArray).IsAssignableFrom(typeof(T)))
            return false;

        // golib's own array<T>/slice<T> — and every named-slice wrapper, which holds a slice<T> in
        // a NON-nullable field — keep their backing in a field that is assigned at construction.
        // Nothing about them is lazy, so there is nothing to publish and the box-touch-copy-back
        // would rewrite identical bytes.
        //
        // Excluding them is a CORRECTNESS-of-cost matter, not just tidiness: `slice<T>.Source` is
        // DEFINED to hand back a DETACHED COPY (AllocationCounter.CopyOf over the window — see
        // slice.cs and the NilType.cs note), and a windowed `array<T>`'s implicit T[] conversion
        // copies too. The unconditional box-touch-copy-back this guard replaces therefore
        // allocated and threw away a FULL COPY OF THE BACKING on every element take through a
        // ж<slice<T>> — measured at ~6x the array cost for a 64-element slice, and unnoticed
        // because it is invisible in every gate but a benchmark.
        if (typeof(ISlice).IsAssignableFrom(typeof(T)))
            return false;

        return !(typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>)); // ONE TEST, THREE SPELLINGS: s_isArrayShaped below and NativeBox<T>.s_isNamedArrayShaped spell this one; change the three together

        // What remains is exactly the shape that IS lazy: a go2cs-gen named fixed-size array
        // wrapper (`Value => m_value ??= new array<E>(N)`, TypeClass "Array") and the array-VIEW
        // wrapper over one (`type pallocBits pageBits`). Both hand back the RAW backing from
        // Source once materialized, which is what makes it usable as the identity token below.
        // A future value-type IArray that is neither lazy nor excluded here would simply take the
        // publish path and stay correct — the conservative direction.
    }

    // The array backing this box has PUBLISHED into its own storage, or null while it has
    // published none. Written ONLY under `lock (this)`; read with acquire semantics on the fast
    // path. It serves two purposes at once: `null` is the once-only gate (every thread serializes
    // until the first publish lands), and a DIFFERENT backing is the reassignment detector (if
    // `*p = someOtherArray` installs a fresh still-lazy wrapper, the next element take publishes
    // again rather than trusting a stale "ready" flag).
    private object? m_publishedArrayBacking;

    // Is a T exactly ONE object reference? Every wrapper the publish serves today is: go2cs-gen's named array holds
    // one holder field, and the array-view wrapper holds one such wrapper. Then the publish can store the holder
    // with a compare-and-swap on the slot itself (publishArrayBacking). A reference fills a whole aligned word, so a
    // struct of that size that holds a reference holds nothing else. Two type queries, no code built (the rule at
    // s_publishArrayBacking), and asked only where that flag is set.
    private static readonly bool s_arrayHolderIsOneWord = Unsafe.SizeOf<T>() == IntPtr.Size && RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    /// <summary>
    /// Gets a view of the array or slice this pointer references, with any lazily-materialized
    /// backing already published into this box's own storage.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A go2cs-gen named fixed-size array wrapper allocates its backing on FIRST TOUCH
    /// (<c>Value => m_value ??= new array&lt;E&gt;(N)</c>), and golib can only reach that getter
    /// by BOXING the wrapper — <see cref="ж{T}"/> is deliberately unconstrained in
    /// <typeparamref name="T"/>. So the backing materializes on a private copy and has to be
    /// copied back, or the real storage stays virgin and every write through the returned element
    /// pointer is silently dropped (the pallocBits lesson at the box-element seam, 47ddd5a50).
    /// </para>
    /// <para>
    /// That box-touch-copy-back is a read-modify-write of shared mutable state, and until
    /// 2026-08-30 it ran with NO synchronization: two threads reaching a still-lazy wrapper each
    /// allocated their own backing, and the second copy-back silently discarded the first — along
    /// with every element already written into it. The element pointers already handed out kept
    /// naming the orphan, so their writes landed where nothing would ever read them again
    /// (measured: <c>crypto/internal/boring/bcache</c>'s concurrent section lost entries in ~28%
    /// of runs). The same unsynchronized copy-back could also be observed HALF DONE — the wrapper
    /// is several words wide — surfacing as a spurious IndexOutOfRangeException out of the bounds
    /// check below.
    /// </para>
    /// <para>
    /// The publish is therefore gated per BOX, which is the only durable unit here: the by-value
    /// copy cannot be, and constraining <typeparamref name="T"/> is not available. The fast path
    /// stays lock-free — one acquire read, one type test, one reference compare — so an
    /// already-published box pays no lock, and the slow path runs at most once per box (twice
    /// only if the pointed-to value is REASSIGNED to a different array).
    /// </para>
    /// <para>
    /// The element type is a CHECK, not a type parameter (trim stage 3c-1): <see cref="at{Telem}(nint)"/> passes
    /// <see cref="TypedArrayViewCheck{Telem}"/>, the same <c>is IArray&lt;Telem&gt;</c> test as before, specialized per
    /// <c>Telem</c> because the check is a struct; reflect's element door passes <see cref="RuntimeArrayViewCheck"/> for an
    /// element type it knows only at run time. One publish, two callers.
    /// </para>
    /// </remarks>
    private IArray arrayView<TCheck>(TCheck check) where TCheck : struct, IArrayViewCheck
    {
        // A pointer-to-array over NATIVE memory supplies its own view, and must be asked FIRST:
        // every path below reads Value, which for such a box would read element bytes as an
        // array<T> header. Null for every other kind, so nothing else changes shape here.
        if (TryGetNativeArrayView(check.ElementType) is { } nativeView)
            return nativeView;

        if (!s_publishArrayBacking)
        {
            // Nothing behind this T is lazy (see computePublishArrayBacking), so the view IS the
            // storage's view and no publish — and no Source probe — is owed. A non-IArray T is
            // simply the wrong receiver, and reports the same error it always did.
            return Value is IArray storageView && check.Accepts(storageView) ? storageView : throw notAnArrayOrSlice();
        }

        // FAST PATH — a backing has already been published, and the view just boxed shares it, so
        // the copy-back would rewrite identical bytes. Lock-free by construction: while
        // m_publishedArrayBacking is still null EVERY thread takes the lock, which is exactly the
        // cold-start window the race lives in.
        // ACQUIRE: pairs with the release write in publishArrayBacking, so observing a published
        // backing also means observing the copy-back that installed it.
        object? published = Volatile.Read(ref m_publishedArrayBacking);

        // IArray.Source is the same backing reference IArray<Telem>.Source returns (array<T> hands back m_array to both;
        // every generated wrapper's non-generic Source forwards to its underlying's), so the identity token is unchanged.
        if (published is not null && Value is IArray view && check.Accepts(view) && ReferenceEquals(view.Source, published))
            return view;

        // The storage reference is resolved BEFORE the publish takes its lock: for a field or element
        // reference that walk runs through the parent box, and the lock guards the publish, not the walk.
        return publishArrayBacking(check, ref Value);
    }

    // The at-most-once publish. Kept out of line so arrayView stays small enough to inline.
    //
    // `value` is the box's own storage, resolved by the caller: the element door passes Value, which panics on
    // a nil pointer as Go's &p[i] does, and the pin paths pass ValueSlot after their own nil test
    // (pinnedArrayData).
    //
    // The lock serializes the publishes of THIS box. It does not cover the storage: the wrapper's own getter
    // fills the same slot with no lock (a compare-and-swap of its one holder field, go2cs-gen's materializeValue),
    // and a second box over the same storage (an element reference is minted per take) holds its own lock. So the
    // store into the slot is a compare-and-swap too, against the empty slot, and a publish that finds another
    // holder there adopts it. Until 2026-11-15 the store was a plain write of the whole wrapper: a first use that
    // landed between this publish's read and its write had its holder replaced, and every element written through
    // it was lost without a panic (NamedArrayHolderPublishRaceTests: 47,334 of 200,000 arrays at the element door).
    [MethodImpl(MethodImplOptions.NoInlining)]
    private IArray publishArrayBacking<TCheck>(TCheck check, ref T value) where TCheck : struct, IArrayViewCheck
    {
        lock (this)
        {
            while (true)
            {
                if (value is not IArray view || !check.Accepts(view))
                    throw notAnArrayOrSlice();

                // A window on memory that is no T[], a row of an array of arrays held inline in its struct (GoInlineArrayDoor.WindowOver),
                // has its storage: there is none to publish.
                if (view.IsMemoryWindow)
                    return view;

                // Materializes the lazy backing on the boxed copy, and hands back the RAW backing
                // reference — the identity token the fast path compares against. (Only the lazy
                // wrappers reach here; everything whose Source is defined to copy was excluded by
                // computePublishArrayBacking, so this neither allocates nor detaches.)
                object? backing = view.Source;

                if (!ReferenceEquals(backing, m_publishedArrayBacking))
                {
                    if (s_arrayHolderIsOneWord)
                    {
                        // The copy's holder: the one the slot held when it was read, or the one the line above
                        // just filled. It goes into the slot only where the slot is still empty.
                        T filled = (T)(object)view;
                        object? holder = Unsafe.As<T, object?>(ref filled);
                        object? found = Interlocked.CompareExchange(ref Unsafe.As<T, object?>(ref value), holder, null);

                        // Another holder got there between the read and the swap: read the slot again and
                        // publish that one. The copy's own backing was reachable from nowhere else.
                        if (found is not null && !ReferenceEquals(found, holder))
                            continue;
                    }
                    else
                    {
                        // A wrapper of another shape (none exists today): copy the whole wrapper back over the
                        // real storage, as before.
                        value = (T)(object)view;
                    }

                    // RELEASE: the store above must be visible to any thread that later observes
                    // this write on the lock-free fast path.
                    Volatile.Write(ref m_publishedArrayBacking, backing);
                }

                // The view we just published, not a fresh copy of it — the element box then names the
                // published backing by construction rather than by a re-read that could race.
                return view;
            }
        }
    }

    /// <summary>
    /// Gets a pointer to the element at <paramref name="index"/> of the array or slice this
    /// pointer references (Go's <c>&amp;p[i]</c> through a pointer-to-collection).
    /// </summary>
    public ж<Telem> at<Telem>(nint index)
    {
        // An array of more elements than one span holds, over native memory (Go's *[1<<48]byte over a mapped file), has
        // no view of the whole: its element is taken at its address. The type test is a constant for any other T.
        if (typeof(T) == typeof(array<Telem>) && (object)this is NativeArrayBox<Telem> { IsWiderThanASpan: true } wide)
            return wide.WideElement(index);

        IArray<Telem> array = (IArray<Telem>)arrayView(new TypedArrayViewCheck<Telem>());

        // Go's &p[i] through a pointer-to-array panics with runtime.boundsError, which recover() sees;
        // a raw IndexOutOfRangeException escaped it.
        if (!array.IndexIsValid(index))
            throw RuntimeErrorPanic.IndexOutOfRange(index, array.Length);

        // A native struct window (a marked C struct over C memory) has no ref into its bytes: element i is a native
        // box at its address, as builtin.Ꮡ answers for the window.
        if (array is slice<Telem> { IsNativeStructWindow: true } window)
            return builtin.Ꮡ(window, index);

        if (index > int.MaxValue)
            return builtin.FarElement(array, index);

        return elementBox(array, (int)index);
    }

    // The element keeps the pointer to an array that is in a struct or in another array (HeldArrays.cs).
    private ж<Telem> elementBox<Telem>(IArray<Telem> array, int index)
    {
        ElemRefBox<Telem> element = IsArrayPointee && ArrayInVariable is { } held ? new ElemRefBox<Telem>(array, index, held) :
            new ElemRefBox<Telem>(array, index) { IsOfPackageVariable = IsArrayPointee && isOfPackageVariable };

        if (index == 0 && IsArrayPointee && typeof(Telem).IsValueType && !typeof(Telem).IsPrimitive)
            ((IHeldElement)element).StartOf(this);

        return ж<Telem>.IsArrayPointee ? ж<Telem>.PlaceInMemory(element) : element;
    }

    /// <summary>
    /// <see cref="at{Telem}(nint)"/> for an UNSIGNED index, checked at its full value before any narrowing
    /// (goPanicIndexU): the converter emits a uint/uint32/uint64/uintptr index bare onto this overload,
    /// where a <c>(nint)</c> cast read an index at or above 2^63 as negative.
    /// </summary>
    // The int form completes Ꮡ(x, i)'s int/nint/ulong set, so a literal or a small-integer index keeps binding
    // exactly with the ulong overload beside it.
    public ж<Telem> at<Telem>(int index) => at<Telem>((nint)index);

    public ж<Telem> at<Telem>(ulong index)
    {
        // As the signed form: no view of the whole exists.
        if (typeof(T) == typeof(array<Telem>) && (object)this is NativeArrayBox<Telem> { IsWiderThanASpan: true } wide)
            return index < (ulong)wide.Length ? wide.WideElement((nint)index) : throw RuntimeErrorPanic.IndexOutOfRange(index, wide.Length);

        IArray<Telem> array = (IArray<Telem>)arrayView(new TypedArrayViewCheck<Telem>());

        if (index >= (ulong)array.Length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, array.Length);

        if (array is slice<Telem> { IsNativeStructWindow: true } window)
            return builtin.Ꮡ(window, (nint)index);

        if (index > int.MaxValue)
            return builtin.FarElement(array, (nint)index);

        return elementBox(array, (int)index);
    }

    /// <summary>
    /// Go's <c>&amp;p[i]</c> through a pointer to an array, as an operand of <c>==</c> or <c>!=</c>: the identity of
    /// element <paramref name="index"/> (<see cref="ElementAddress{T}"/>, builtin's <c>Ꮡelem</c>), with
    /// <see cref="at{Telem}(nint)"/>'s index check.
    /// </summary>
    /// <remarks>
    /// Allocation-free when this box holds an <see cref="array{T}"/> of <typeparamref name="Telem"/> directly: the
    /// header is read in place, and nothing about it is lazy (see computePublishArrayBacking). Every other
    /// receiver (a native array view, a named array wrapper whose backing is published lazily) takes
    /// <see cref="at{Telem}(nint)"/>'s element box and answers its identity, which is the same answer.
    /// </remarks>
    public ElementAddress<Telem> Ꮡelem<Telem>(nint index)
    {
        if (typeof(T) == typeof(array<Telem>) && (object)this is not NativeArrayBox<Telem> && TryGetNativeArrayView(typeof(Telem)) is null)
        {
            array<Telem> storage = Unsafe.As<T, array<Telem>>(ref Value);

            if ((nuint)index >= (nuint)storage.Length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, storage.Length);

            return ElementAddress<Telem>.OfArray(storage, index);
        }

        return ElementAddress<Telem>.OfPointer(at<Telem>(index));
    }

    /// <inheritdoc cref="Ꮡelem{Telem}(nint)"/>
    public ElementAddress<Telem> Ꮡelem<Telem>(int index) => Ꮡelem<Telem>((nint)index);

    /// <inheritdoc cref="Ꮡelem{Telem}(nint)"/>
    public ElementAddress<Telem> Ꮡelem<Telem>(ulong index)
    {
        if (typeof(T) == typeof(array<Telem>) && (object)this is not NativeArrayBox<Telem> && TryGetNativeArrayView(typeof(Telem)) is null)
        {
            array<Telem> storage = Unsafe.As<T, array<Telem>>(ref Value);

            if (index >= (ulong)storage.Length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, storage.Length);

            return ElementAddress<Telem>.OfArray(storage, (nint)index);
        }

        return ElementAddress<Telem>.OfPointer(at<Telem>(index));
    }

    public ж<TElem> at<TElem>(FieldRefFunc<T, array<TElem>> fieldRefFunc, int index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<array<TElem>> fieldRefFunc, int index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<T, slice<TElem>> fieldRefFunc, int index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<slice<TElem>> fieldRefFunc, int index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, array<TElem>> fieldPtrFunc, int index) => of(fieldPtrFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, slice<TElem>> fieldPtrFunc, int index) => of(fieldPtrFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<T, array<TElem>> fieldRefFunc, ulong index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<array<TElem>> fieldRefFunc, ulong index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<T, slice<TElem>> fieldRefFunc, ulong index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<slice<TElem>> fieldRefFunc, ulong index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, array<TElem>> fieldPtrFunc, ulong index) => of(fieldPtrFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, slice<TElem>> fieldPtrFunc, ulong index) => of(fieldPtrFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<T, array<TElem>> fieldRefFunc, nint index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<array<TElem>> fieldRefFunc, nint index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<T, slice<TElem>> fieldRefFunc, nint index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldRefFunc<slice<TElem>> fieldRefFunc, nint index) => of(fieldRefFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, array<TElem>> fieldPtrFunc, nint index) => of(fieldPtrFunc).at<TElem>(index);

    public ж<TElem> at<TElem>(FieldPtrFunc<T, slice<TElem>> fieldPtrFunc, nint index) => of(fieldPtrFunc).at<TElem>(index);

    /// <summary>
    /// The pointer's Go text: its <c>Error()</c>, else its <c>String()</c>, chosen by method kind across the
    /// whole <c>*T</c> method set (value and pointer receivers alike), as fmt's <c>%v</c> chooses; otherwise
    /// its address.
    /// </summary>
    /// <remarks>
    /// See <see cref="GoMethodText"/>. Go's <c>print</c>/<c>println</c> prints the ADDRESS of a pointer
    /// whatever its methods, so <c>builtin</c>'s printer reads <c>PrintPointer</c> directly.
    /// </remarks>
    public override string ToString()
    {
        return GoMethodText.OfPointer(this) ?? this.PrintPointer();
    }

    string IPrintPointer.PrintPointer() => this.PrintPointer();

    // ---- identity (abstract per-kind; the doctrine lives on each kind's override) ----

    /// <inheritdoc/>
    /// <remarks>
    /// Per-kind, with one rule shared by all: Go pointer comparison is by IDENTITY — the same
    /// storage location — never by the pointed-to value. Virtual beyond the kinds for one derived
    /// class and one reason: <c>unsafe.Pointer</c>'s VALUE is the address, so two of them over
    /// one address are ONE Go pointer; overriding here makes <c>==</c>, <c>Equals(object)</c> and
    /// a map-key lookup all answer through the one rule.
    /// </remarks>
    public abstract bool Equals(ж<T>? other);

    /// <inheritdoc/>
    /// <remarks>
    /// An interface adapter over this pointer answers equal to it, so the pointer answers equal to the adapter: a .NET
    /// collection asks whichever of the two it holds. Their hash codes already agree (an adapter's is its box's).
    /// </remarks>
    public override bool Equals(object? obj)
    {
        return obj is ж<T> other ? Equals(other) && (!IsArrayPointee || SameArrayLength(other)) :
            obj is IInterfaceAdapter or IжAdapter && GoEqualityComparer.RootOf(obj) is ж<T> root && Equals(root);
    }

    /// <inheritdoc/>
    public abstract override int GetHashCode();

    /// <inheritdoc/>
    /// <remarks>
    /// A stable, order-consistent address token (see <see cref="INilPointer.PointerOrderToken"/>):
    /// nil → 0; a native alias → its real address; an element reference → canonical storage
    /// identity + absolute index; a field reference → allocation base + Go field offset; a heap
    /// box → its own allocation base. Equal pointers always produce equal tokens.
    /// </remarks>
    public abstract nuint PointerOrderToken { get; }

    // The allocation this pointer's token names. A heap box is its own allocation (StandardBox keeps
    // the id in m_id); element and field references name their storage's; any other kind asks the table.
    internal virtual ulong AllocationId => ManagedPointerTokens.IdentityOf(this);

    ulong IAllocationIdentity.AllocationId => AllocationId;

    /// <inheritdoc/>
    /// <remarks>
    /// The object whose lifetime is the referenced Go allocation: an element reference → the
    /// canonical backing storage; a field reference → its source allocation, recursively; a heap
    /// box (and a native alias, which names no managed allocation) → the box itself.
    /// </remarks>
    public virtual object ReferentObject => this;

    /// <summary>
    /// Whether this pointer is <see cref="GoZeroBase"/>, the one address Go answers for every zero-byte
    /// allocation. Only a heap box of a zero-size type and an element reference over the shared
    /// zero-size or zero-capacity slot say yes; every other kind names its own storage. When it is true
    /// the pointer's equality, hash, order token, referent and address are all the zerobase's.
    /// </summary>
    internal virtual bool NamesZeroBase => false;

    // The address this box converts to (nil -> 0, native -> its address, fixed array -> its pinned data, value slot ->
    // its stable address, all registered) -- exposed non-generically so unsafe.Pointer's box-retaining constructor can
    // hold the box it names beside that number (increment E3 root 4). It is the number `uintptr(p)` answers for every
    // pointer but one: a number field of a value that holds references answers its place there (NumberIsItsPlace).
    nuint INilPointer.StableAddress() => MemoryAddress(this);

    nuint INilPointer.Number() => (nuint)(uintptr)this;

    // ---- pinning (base-resident over the one virtual storage answer) ----

    /// <inheritdoc/>
    /// <remarks>
    /// The managed storage whose address IS this pointer's meaning, when such storage exists:
    /// a standard box's pinnable slot, a field reference's container allocation (recursively),
    /// an element reference's canonical backing. Null when nothing pinnable exists (a managed-T
    /// standard box, a native alias).
    /// </remarks>
    public virtual object? PinnableStorage => null;

    /// <summary>
    /// Whether this box's pointer VALUE is a machine address at all, and if so whether that
    /// address can be held still — the question the pointer-to-scalar operators actually ask.
    /// </summary>
    /// <remarks>
    /// DELIBERATELY ABSTRACT, and that is the repair. Both operators used to ask
    /// <see cref="PinnableStorage"/> — "can this be held still?" — and read the answer as "is
    /// there an address here?". Those are different questions and the difference is a whole class:
    /// a field or element reference rooted in a REFERENCE-BEARING allocation answers null to the
    /// first (its root has no pinnable slot, and the answer recurses) while naming a perfectly real
    /// interior address. Under the merged Q44 arm every such pointer became an order token, and the
    /// kernel refused it: WSAEFAULT on every Windows TCP dial, through
    /// `жfd.of(netФD.жpfd).of(poll.FD.жSysfd).Reinterpret&lt;ΔHandle, byte&gt;()` at the
    /// SO_UPDATE_CONNECT_CONTEXT that ends netFD.connect — a reference-free pointee whose address
    /// was correct before the merge. A silent one rode with it in the Windows `os` layer.
    ///
    /// Abstract rather than virtual so a NEW box kind cannot inherit an answer to the wrong
    /// question the way the header boxes did: it must state its own, or the assembly does not
    /// compile. That is the difference between a rule and a reminder.
    /// </remarks>
    public abstract PointerStorage StorageKind { get; }

    // Hold the storage still for as long as this box lives — the address-take contract: whatever
    // receives the address may still be using it after the statement that produced it returns.
    private void EnsureStableAddress()
    {
        if (m_pin is { IsReleased: false })
            return;

        if (PinnableStorage is { } storage)
            m_pin = PinnedBuffer.PinOnly(storage);
    }

    /// <inheritdoc/>
    /// <remarks>
    /// Validate-on-read for the provenance record: alive is already established by the caller
    /// (the weak entry resolved); "still pinned THERE" is re-derived from the same computation
    /// that registered it. No pin, no claim — and a box whose storage moved or was re-pinned
    /// elsewhere answers false, which fails MISS-wards by design.
    /// </remarks>
    public unsafe bool IsPinnedAt(nuint address)
    {
        PinnedBuffer? pin = m_pin;

        if (pin is null || NativeAddress != 0)
            return false;

        // A fixed-array buffer's provenance entry records the pinned DATA address
        // (pinnedArrayData, a window's own element 0): another allocation than the value slot, so
        // the pin answers for its own storage first. Without this arm those entries register but never resolve,
        // and the keystone tether is blind to exactly the buffer arguments (pipe2's `*[2]int32`,
        // readlinkat's `*[N]byte`) whose mid-syscall unpinning the record exists to prevent.
        // Pin-only holds are zero-length by construction and never take this arm; a [0]T's, whose array has no element, does.
        // Such a pin holds the array's elements, never the slot of the array value itself, which can move: a number read
        // there (unsafe.Pointer.FromBoxObject over `&s[i]` of a [][2]int) is not the pointer Go has, and counting it pinned
        // made `p + 8` read the value's own fields.
        if (pin.PinnedTarget is { } target && (pin.Length > 0 || target is Array { Length: 0 }))
            return (nuint)pin.WindowPointer == address;

        fixed (void* ptr = &this.ValueSlot)
            return (nuint)ptr == address;
    }

    // IHeldStorage, for the array-pointer view doors' V2. Two facts, each of which must hold or the answer is 0: this
    // box is pinned AT `address` (IsPinnedAt, the registry's own validate-on-read), and it holds storage still that
    // the address is in (TryHeldExtent).
    nuint IHeldStorage.HeldBytesFrom(nuint address) =>
        IsPinnedAt(address) && heldExtent(out nuint start, out nuint end) && address >= start && address < end ? end - address : 0;

    bool IHeldStorage.NamedByNumber
    {
        get => m_pin is { NamedByNumber: true };
        set
        {
            if (m_pin is not null)
                ownPin().NamedByNumber = value;
        }
    }

    NativeExtent? IHeldStorage.Extent => m_pin?.Extent;

    bool IHeldStorage.TryHeldExtent(out nuint start, out nuint end) => heldExtent(out start, out end);

    unsafe bool IHeldStorage.TryHeldTarget(out object target, out nuint origin, out nuint end)
    {
        (target, origin, end) = (null!, 0, 0);

        if (!heldExtent(out _, out _) || m_pin is not { PinnedTarget: Array pinned } pin)
            return false;

        (target, origin) = (pinned, (nuint)pin.Pointer);
        end = (nuint)(nint)System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(pinned, pinned.Length);
        return true;
    }

    // The storage this box holds still. Three facts, each of which must hold: this box owns a pin (m_pin, set at the
    // address-take and never cleared, released by its finalizer once the box is unreachable); the pinned object is
    // a managed array (the value slot, an element array, or the root's slot for a field or element view), whose
    // data ends at a known address; and the pinned object is the storage the value has NOW. The pinned object does
    // not move while the pin is held, so the two addresses read here are the ones a window over them will use.
    private unsafe bool heldExtent(out nuint start, out nuint end)
    {
        start = 0;
        end = 0;

        PinnedBuffer? pin = m_pin;

        if (pin is null || NativeAddress != 0 || pin.PinnedTarget is not Array target)
            return false;

        nuint first = (nuint)pin.WindowPointer; // the array's own start, inside the pinned object for a window
        int elements;

        // A Go array's box pins the array's elements and records the array's length; a pin-only hold records 0.
        if (pin.Length > 0)
        {
            // The pin is made once (pinnedArrayData) and holds the elements the array had then. A whole
            // assignment gives the array new ones (`a = b` is emitted `a = b.Clone()`), and the pin still holds the
            // old: a window over them would read what the variable no longer is and lose every write (the review of
            // 2026-11-15, fix 1). So they must be the array's own now. (No Go shape moves a window: that half is for a new caller.)
            if (ValueSlot is not IArray current || !ReferenceEquals(current.Source, target) || current.WindowLow != pin.WindowLow)
                return false;

            elements = (int)Math.Min(pin.WindowLow + pin.Length, target.Length);
            end = (nuint)(nint)System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(target, elements);
        }
        else
        {
            // A pin-only hold is of the object this box's own slot is in.
            elements = target.Length;
            end = (nuint)(nint)System.Runtime.InteropServices.Marshal.UnsafeAddrOfPinnedArrayElement(target, elements);

            fixed (void* slot = &this.ValueSlot)
            {
                if ((nuint)slot < first || (nuint)slot >= end)
                {
                    end = 0;
                    return false;
                }
            }
        }

        start = first;
        return true;
    }

    /// <inheritdoc/>
    /// <remarks>
    /// THREE facts, and none of them is redundant.
    ///
    /// <see cref="NativeAddress"/> first, because the two NATIVE kinds answer
    /// <see cref="PointerStorage.None"/> too — "no MANAGED storage to name" — while their
    /// <see cref="PointerOrderToken"/> IS a real machine address (ж.NativeArrayBox.cs:143,
    /// ж.NativeBox.cs:92). Both of the other conjuncts therefore hold for a native-backed box at its
    /// own address, and reflect's pointer projection registers exactly that number
    /// (reflect/value_impl.cs:1287, unsafe.cs:580) — so without this test the refusal below would
    /// take real native addresses with it, which is the failure the enum's own retirement condition
    /// names.
    ///
    /// <see cref="StorageKind"/> second, because it is the fact the forward conversion decided ON:
    /// the token is registered on the <see cref="PointerStorage.None"/> arm and nowhere else, so
    /// this is the same question read back rather than a second rule that can drift from it.
    ///
    /// <see cref="PointerOrderToken"/> third, and it is what keeps the answer at OFFSET 0: a number
    /// that resolved to this box WITHOUT being its token came through the pinned-provenance route
    /// and is a real address (Q44 §10.3 arm 2b), which must keep the answer it has today.
    /// </remarks>
    public bool IsOrderTokenAt(nuint number)
    {
        return NativeAddress == 0 && StorageKind is PointerStorage.None && PointerOrderToken == number;
    }

    // Returns a stable native pointer to the first element of this box's Go fixed array, which for a window
    // (`(*[N]T)(s[1:])`) is past the backing's first byte, pinning the backing for the box's lifetime (idempotent; a
    // concurrent first touch can at worst allocate one extra handle that the finalizer frees).
    // Whether T is a Go fixed array (array<E>, or a defined `type A [N]E` wrapper) whose element E holds a
    // managed reference. Per T and static, so the pointer conversion pays one static read for it, the
    // PrefixChain gate's posture. A reference-type T (any) asks the array it holds instead.
    private static class FixedArrayElements
    {
        internal static readonly bool HoldReferences = typeof(T).IsValueType && default(T) is IArray { ElementHoldsReferences: true };
    }

    //
    // `arr` is what the caller read from ValueSlot, and for a value-type T that is a boxed COPY. A named array
    // nothing has used yet fills its backing on first use (computePublishArrayBacking names the shape), so
    // reading the copy's Source filled a backing of the copy's own: the pin held an array the variable never
    // reads, and a write at the address handed out was lost without a panic. Such a T publishes first, through
    // the gate the element door uses (publishArrayBacking), and the pin is of the backing that gate put in the
    // box's own storage. Any other T has no lazy backing and pins what it was given.
    private unsafe void* pinnedArrayData(IArray arr)
    {
        // Such a window lies where its root holds it.
        if (arr.IsMemoryWindow && GoArrayShape<T>.Of?.PointerToMemory(ref ValueSlot) is { NativeAddress: var address and not 0 })
            return (void*)address;

        if (m_pin is null or { IsReleased: true })
        {
            if (s_publishArrayBacking)
                arr = publishArrayBacking(new AnyElementArrayViewCheck(), ref ValueSlot);

            // An array with NO storage is a zero value someone built as default(T) rather than as its Go zero (a
            // length-0 array<E> where Go holds [N]E). There is nothing to pin, and GCHandle would throw an
            // InvalidOperationException that Go's recover cannot catch, ending the process. Go never reaches this, so
            // it is refused BY NAME as a go2cs limitation: a plain panic carrying a Go string, not a runtime.Error.
            if (arr.Source is null)
            {
                throw new PanicException((@string)"go2cs: address of a fixed-size array with no storage: " +
                    "the array was built as default rather than as its Go zero value");
            }

            PinnedBuffer pin = m_pin = PinnedBuffer.OfWindow(arr.Source, arr.WindowLow, arr.Length);

            // Registered first: of a pin and a tie made at once, one sees the other (ArrayOwners).
            ManagedPointerTokens.RegisterPinned((nuint)pin.WindowPointer, this);
            ArrayOwners.Pinned(arr.Source, pin);
            return pin.WindowPointer;
        }

        return m_pin.WindowPointer;
    }

    // ---- untyped slot access (the bare-unsafe.Pointer store/load-through seam — I5) ----
    //
    // One body serves all four kinds because ValueSlot already dispatches per kind. Explicit
    // implementations: the interface is the internal recovery seam for unsafe.Pointer's retained
    // referent, never a surface converted code calls.

    bool IUntypedSlotAccess.TryStoreThrough(object? value)
    {
        // A nil pointer cannot be stored through (Go faults; the caller owns the loud form).
        if (IsNilPointer)
            return false;

        switch (value)
        {
            case T typed:
                // An array is stored INTO, as Go's whole assignment is: its backing is its identity (ж.ArrayIdentity.cs).
                ValueSlot = s_assignsInPlace ? ((IGoValueAssign<T>)ValueSlot!).AssignedFrom(typed) : typed;
                return true;

            // Storing the nil pointer form: a reference-typed slot (a *T location holding a
            // pointer/map/func/…) takes null; a value-typed slot refuses, and the caller's
            // candidate ladder supplies the value-form nil (e.g. a zero uintptr) instead.
            case null when !typeof(T).IsValueType:
                ValueSlot = default!;
                return true;

            default:
                return false;
        }
    }

    bool IUntypedSlotAccess.TryStoreOneWord(object? carried, nuint word)
    {
        if (IsNilPointer)
            return false;

        if (word == 0)
        {
            ValueSlot = default!;
            return true;
        }

        // Any other word a T takes here is a pointer, a map, a channel or a func, and each of them is a reference. The compiler
        // answers this for each T, and the rest is in no program for a T without one.
        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return false;

        // The word of every allocation of no bytes, `unsafe.Pointer(reflect.New(t).Pointer())` with t a struct{}: one number
        // for all of them, so it names no box, and the variable takes a new one of its own type.
        if (word == (nuint)GoZeroBase.Address && InterfaceHeaders.ZeroSizePointer(typeof(T)) is T empty)
        {
            ValueSlot = empty;
            return true;
        }

        if (InterfaceHeaders.OneWordValueOf(carried, word) is not { } value || InterfaceHeaders.OneWordValueAs(value, typeof(T)) is not T typed)
            return false;

        ValueSlot = typed;
        return true;
    }

    bool IUntypedSlotAccess.TryLoadThrough(out object? value)
    {
        if (IsNilPointer)
        {
            value = null;
            return false;
        }

        value = ValueSlot;
        return true;
    }

    int IUntypedSlotAccess.CopyPlainBytes(Span<byte> bytes)
    {
        if (IsNilPointer || RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return 0;

        ReadOnlySpan<byte> slot = MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, byte>(ref ValueSlot), Unsafe.SizeOf<T>());
        int count = Math.Min(slot.Length, bytes.Length);
        slot[..count].CopyTo(bytes);
        return count;
    }

    // ---- reflect's object-form slot pair (GoReflect.ReadPointerSlot / WritePointerSlot; trim stage 3a) ----
    //
    // The same bodies the reflect bridge closed over T with MakeGenericMethod; as members of the box they are compiled
    // for every ж<T> the program has, which Native AOT requires. A nil pointer reads as the zero value (GoReflect.ReadPointerSlot).

    object? IGoReflectBox.ReadBoxSlot() => IsNilPointer ? default(T) : ValueSlot;

    // The pointee for reflect's pointer conversion between two names of one array type (GoReflect.TryConvertPointer):
    // a named array's lazily filled backing is published into this box's own storage first, through the gate the
    // element door and the pin paths use, so the conversion's result and the variable share one holder.
    object? IGoReflectBox.ReadBoxSlotPublished() =>
        s_publishArrayBacking && !IsNilPointer ? publishArrayBacking(new AnyElementArrayViewCheck(), ref ValueSlot) : ((IGoReflectBox)this).ReadBoxSlot();

    SharedElements? IGoReflectBox.ShareArrayElements() =>
        IsNilPointer || IsNative ? null : GoArrayShape<T>.Of?.Share(ref Value);

    bool IGoReflectBox.NamesZeroBase => NamesZeroBase;

    // unsafe.Pointer.FromBox's managed-box number (trim stage 3c-2a): the address of ValueSlot, pinned only for this call,
    // exactly the `fixed` FromBox took over its typed box. Transient by the same caveat as every unsafe.Pointer number.
    unsafe nuint IGoReflectBox.TransientSlotAddress()
    {
        fixed (T* slot = &ValueSlot)
            return (nuint)slot;
    }

    // The deep funnel's pointer-field word (NativeStructMarshal.CallDeep): the same conversion a syscall argument takes.
    nuint IGoReflectBox.NativeArgumentAddress() => MemoryAddress(this);

    object IGoReflectBox.InMemory() => IsArrayPointee ? PlaceInMemory(this) : this;

    // The pointer to an array that is a window on memory, a row of an array of arrays held inline in its struct, is the pointer to that memory,
    // as `&x.m[1]` makes it from the struct. For an array pointee.
    internal static ж<T> PlaceInMemory(ж<T> pointer) =>
        !pointer.IsNilPointer && GoArrayShape<T>.Of?.PointerToMemory(ref pointer.ValueSlot) is { } memory ? memory : pointer;

    void IGoReflectBox.WriteBoxSlot(object? value)
    {
        if (IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        // reflect's `*p = x` (Value.Elem().Set) for a pointee that owns array storage (an array, a named array, a
        // value-clone struct) is Go's whole assignment INTO the pointee, so a slice taken from it beforehand sees the new
        // elements: the in-place copy, written back (IGoValueAssign; DESIGN-array-reassign-in-place.md §8 N2). Any other
        // pointee is stored as before.
        if (s_assignsInPlace)
        {
            ValueSlot = ((IGoValueAssign<T>)ValueSlot!).AssignedFrom((T)value!);
            return;
        }

        ValueSlot = (T)value!;

        // A header laid over a slice, a string or an interface, or one of its fields, or a pointer variable read as another type.
        OnHeaderStore();
    }

    // Whether WriteBoxSlot stores through IGoValueAssign<T>, decided once per T (a type test, no code built).
    private static readonly bool s_assignsInPlace = typeof(IGoValueAssign<T>).IsAssignableFrom(typeof(T));

    // reflect's window over an array that is not golib's (GoReflect.ArrayWindowOfBox).
    IArray? IGoReflectBox.ArrayWindow(Type elementType) => TryGetNativeArrayView(elementType);

    // reflect's element door (GoReflect.ElementAliasBoxOfBox; trim stage 3c-1): at<Telem>'s body for an element type
    // known only at run time. The same view and publish (arrayView), the same bounds panic, and the same ElemRefBox over
    // the published view, built by the view's own sequence face, which is compiled for every array and slice type.
    object IGoReflectBox.ReflectElementAt(nint index, Type elementType)
    {
        IArray array = arrayView(new RuntimeArrayViewCheck(elementType));
        return HeldArrays.ElementAt(array, index, ArrayInVariable, IsArrayPointee && !elementType.IsPrimitive ? this : null);
    }

    // ---- the dereference operator and equality operators ----

    /// <summary>
    /// Dereferences the pointer (Go's <c>*p</c>), panicking on nil.
    /// </summary>
    public static T operator ~(ж<T> value)
    {
        if (value.IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        // A slice variable read as a slice of elements of another size. The size test is a constant of the compiled code, so
        // only the pointers to values as large as a slice ask.
        if (MayBeSlice && value is SliceElementViewBox<T> elements)
            return elements.Read();

        return value.ValueSlot;
    }

    private static bool MayBeSlice
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => typeof(T).IsValueType && RuntimeHelpers.IsReferenceOrContainsReferences<T>() && Unsafe.SizeOf<T>() == Unsafe.SizeOf<slice<byte>>();
    }

    static T IPointer<T>.operator ~(IPointer<T> value)
    {
        if (value is INilPointer nilable ? nilable.IsNilPointer : value.IsNull)
            throw RuntimeErrorPanic.NilPointerDereference();

        return value is ж<T> box ? ~box : value.Value;
    }

    // Go's == through an interface (builtin.AreEqual): this type's own operator, explicitly, so no member is added.
    bool IGoEquatable.GoEquals(object? other) => other is ж<T> value && this == value && (!IsArrayPointee || SameArrayLength(value));

    public static bool operator ==(ж<T>? value1, ж<T>? value2)
    {
        return value1 is null ? value2 is null || value2.m_isNull : value1.Equals(value2);
    }

    public static bool operator !=(ж<T>? value1, ж<T>? value2)
    {
        return !(value1 == value2);
    }

    public static bool operator ==(ж<T>? value, NilType _)
    {
        return value is null || value.m_isNull;
    }

    public static bool operator !=(ж<T>? value, NilType nil)
    {
        return !(value == nil);
    }

    public static bool operator ==(NilType nil, ж<T>? value)
    {
        return value == nil;
    }

    public static bool operator !=(NilType nil, ж<T>? value)
    {
        return value != nil;
    }

    /// <summary>
    /// The canonical typed nil instance for this pointer type — what a Go nil <c>*T</c> is when
    /// its dynamic type must survive (interface packing, canonical-nil marshalling).
    /// </summary>
    public static ж<T> NilBox { get; } = new StandardBox<T>(nil);

    // The box is its own core pointer (ICorePointer): `(*T)(p)` with p a ж<T> is p, and `P(q)` with P = *T is q.
    ж<T> ICorePointer<ж<T>, T>.Box => this;

    static ж<T> ICorePointer<ж<T>, T>.FromBox(ж<T> box) => box;

    public static implicit operator ж<T>(NilType _)
    {
        // The canonical instance, not a fresh box — see NilBox.
        return NilBox;
    }

    // The reinterpreting ref accessor for PointerExtensions.Reinterpret, as a static method
    // rather than a lambda so that two reinterprets of one box compare EQUAL: field-ref equality
    // compares the source object and the field identity delegate, and Delegate.Equals compares
    // method + target — equal across call sites for the same static method. Go requires
    // `(*U)(unsafe.Pointer(p)) == (*U)(unsafe.Pointer(p))`.
    internal static ref TDst ReinterpretRef<TDst>(object source)
    {
        return ref Unsafe.As<T, TDst>(ref ((ж<T>)source).ValueSlot);
    }

    // The accessor of PointerExtensions.ReinterpretUnaliased: a reinterpret view that refuses every read and
    // write by name. Static for the reason ReinterpretRef is, so two such views of one box compare equal.
    // Go never panics here -- the refusal is a go2cs limitation -- so it is a plain panic carrying a Go string,
    // not a runtime.Error: a recovering handler must not print it as Go's own behaviour.
    internal static ref TDst UnaliasedRef<TDst>(object source)
    {
        throw new PanicException((@string)$"go2cs: pointer conversion (*{GoReflect.GoTypeName(typeof(TDst))})(*{GoReflect.GoTypeName(typeof(T))}): " +
            "their nested unnamed struct is two C# classes, which cannot alias");
    }

    // Per-INSTANTIATION constant: is T golib's own `array<E>`? A pure TYPE query, exactly like
    // s_publishArrayBacking above and subject to the same rule stated there — it builds no code, so
    // ILC answers it from the type system and nothing reflection-BUILT is reintroduced.
    //
    // It exists for the SAFETY FLOOR in the uintptr operator below (q100;
    // docs/phase4/DESIGN-native-array-view.md §4 as amended). Computed once per instantiation
    // because the operator is on a hot path and the answer cannot change.
    private static readonly bool s_isArrayShaped =
        typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>); // ONE TEST, THREE SPELLINGS: the line above the lazy-shape comment (search "s_isArrayShaped below") and NativeBox<T>.s_isNamedArrayShaped spell this one; change the three together

    // ---- the address conversions (the uintptr/void* seam; kind tests are virtual reads) ----

    // EXPLICIT by design: reinterpreting a raw address as a pointer is the runtime-unsafe
    // reinterpret seam — never something to happen silently. The result ALIASES the address —
    // it must never box a COPY of the pointed-at value (a copy silently discards the address:
    // pointer arithmetic then walks the GC heap, and handing the pointer back to a native API
    // frees GC memory — STATUS_HEAP_CORRUPTION). Aliasing keeps `uintptr(unsafe.Pointer(p))`
    // an exact round-trip, as Go requires.
    public static explicit operator ж<T>(uintptr value)
    {
        return FromNumber(value, carried: null, bare: false);
    }

    // The number conversion's body, shared with unsafe.Pointer.To<T> (Go's `(*T)(p)` for an unsafe.Pointer VALUE;
    // docs/phase4/DESIGN-interior-pointer-root.md 4.1). `carried` is what the unsafe.Pointer carried, or null for a
    // bare number. It is read at ONE place, the fall-through at the end: where the conversion would mint a native
    // box that keeps nothing, the box keeps what the pointer carried (NativeDerivation.Kept: nothing for C memory
    // alone). Every arm above the fall-through answers exactly as it does for a bare number, so the operator is
    // this method with nothing carried, and one conversion still mints one box.
    internal static ж<T> FromNumber(uintptr value, object? carried, bool bare = false)
    {
        // MEMORY NO GO VALUE OWNS, the usual case of a converted C library: a number that carries nothing and lies outside
        // every address of Go's that the program took. Every arm of the method below that is not its fall-through asks for a
        // box registered at the number, an order token, Go memory or an array pointee, so this is the fall-through, reached at once.
        if (carried is null && !s_isArrayShaped && !(PointerWordView.Fits<T>() && Pointee<T>.Instance.IsWord) && !Q44RegistryCensus.Enabled && ManagedPointerTokens.IsNeverRegistered((nuint)value.Value))
            return new NativeBox<T>((nuint)value.Value);

        return FromNumber(value, carried, 0, null, bare);
    }

    // As above, with the N of `(*[N]E)(p)` and what opens the window over N elements (PointerNumbers.FromNumber).
    internal static ж<T> FromNumber(uintptr value, object? carried, nint arrayLength, Func<nuint, nint, object?, object?, ж<T>?>? arrayOpener, bool bare = false) =>
        Unsafe.As<ж<T>>(PointerNumbers.FromNumber((nuint)value.Value, carried, arrayLength, arrayOpener, bare, Pointee<T>.Instance));

    /// <summary>
    /// Go's <c>uintptr(unsafe.Pointer(p))</c>: the address of what the pointer names, or its order token.
    /// </summary>
    /// <remarks>
    /// A program compares, subtracts and hashes these numbers, so the numbers of one variable's parts must be one Go
    /// variable's: a number field beside a string answers the variable's token plus the field's Go offset
    /// (<see cref="NumberIsItsPlace"/>), never the machine address, which the collector may change and which lies at the
    /// CLR's distance from the other fields. Code that needs the memory itself asks <c>StableAddress</c>, or converts the
    /// pointer to <c>void*</c>; a number that reaches the kernel or C is turned back into the field's address there
    /// (<see cref="golib.FieldPlaces"/>).
    /// </remarks>
    public static implicit operator uintptr(ж<T> value) =>
        value is not null && value.NumberIsItsPlace ? (uintptr)value.registerPlace() : (uintptr)MemoryAddress(value);

    // Where the memory is (INilPointer.StableAddress), or the order token of a pointee that has no address.
    internal static unsafe nuint MemoryAddress(ж<T>? value)
    {
        // A native-backed pointer round-trips to the EXACT address it aliases — it is not
        // managed storage, so there is nothing to pin and no copy to take.
        if (value is not null && value.NativeAddress != 0)
        {
            // C memory alone has no source to remember, and most pointers with an address are to C memory.
            if (value is not NativeBox<T> { RetainedSource: null })
                PinnedRuns.RememberSource(value);

            return value.NativeAddress;
        }

        // A NIL pointer's address is 0, matching Go (`uintptr(unsafe.Pointer(nil)) == 0`) — and
        // the syscall wrappers legitimately pass nil pointers whose numeric address is simply 0.
        //
        // The STRUCTURAL nil question, never the value-peeking IsNull (2026-10-16). A standard heap
        // box holding a null reference or a null Nullable<T> is `&p` with p nil: the address of the
        // variable, which Go reports as non-zero and which does not change when p is assigned. The
        // peek answered 0 there and the box's number afterward. It dated from 4eb4d14de0, when a
        // reference-typed pointee had no address to report; the token arm below now reports one for
        // every such box, and the deep funnel carries reference-bearing out words through this
        // operator (IGoReflectBox.NativeArgumentAddress). For the same reason the reads below go
        // through ValueSlot, not Value: StandardBox.Value panics on its own value peek.
        if (value is null || value.IsNilPointer)
            return default;

        // Every zerobase pointer is ONE address, the zerobase's own (GoZeroBase): Go's
        // uintptr(unsafe.Pointer(new(struct{}))) is &zerobase for every such allocation.
        if (value.NamesZeroBase)
            return (nuint)GoZeroBase.Address.Value;

        // A view with no storage of its own (a field's bytes viewed as an array over a Go value that has no
        // address) answers the number of the field it views, minted by the field's own conversion. Asked before
        // the slot is read, which such a box refuses by name.
        if (value is IPointerNumberForwarder forwarder)
            return forwarder.ForwardedNumber();

        // A pointer to a Go fixed array (`unsafe.Pointer(&arr)`): the native address must reference the
        // array's DATA (element 0), pinned so a syscall can fill it in and the managed reads afterward
        // observe the result — not the transient address of the `array<T>` struct wrapper. Slices keep
        // header semantics (`&s` is the slice header in Go), so they fall through to the value-slot path.
        //
        // REGISTERED like every other pinned conversion (the os/exec heap-corruption arc,
        // 2026-08-26): this path returned the data address WITHOUT the RegisterPinned record the
        // ratified provenance design requires of the pin moment — so the reverse conversion read
        // these addresses as "genuinely native", and the keystone tether (which re-roots a
        // syscall argument's box by resolving its address) could not see fixed-array BUFFER
        // arguments at all. The pin still lives on the box, the box still dies at JIT retirement,
        // and a blocking read(2) into such a buffer then lands the kernel's write on recycled
        // heap — HeapVerify caught exactly that shape (a range-smashed victim under pipe-buffer
        // load) once the other corridors were closed. Recording the address is what makes the
        // tether's Resolve, and the provenance record itself, honest for case 1.
        //
        // Only for an element that holds no managed reference: GCHandle refuses to pin any other array
        // ("Object contains references"), which threw for unique's canonMap hashing a `[3]string` key
        // through unsafe.Pointer(&key). Such an array has no data to pin, so it takes the reference-bearing
        // token arm below, as any other reference-bearing pointee does.
        if (value.ValueSlot is IArray arr && arr is not ISlice && !(typeof(T).IsValueType ? FixedArrayElements.HoldReferences : arr.ElementHoldsReferences))
        {
            uintptr dataAddr = (uintptr)value.pinnedArrayData(arr);
            ManagedPointerTokens.RegisterPinned((nuint)dataAddr.Value, value);
            return (nuint)dataAddr.Value;
        }

        // A REFERENCE-BEARING pointee has no pinnable slot (StandardBox keeps it in m_val, a field of
        // this box object), so there is no storage to hold still and `fixed` would hand out the
        // address of a movable heap object — the number SUB-Q42's witness measured going stale. Its
        // stable, resolvable number is the box's own order token, the same value reflect projects for
        // `%p` (value_impl.cs) and MintOpaque registers: registered here, `(ж<T>)(uintptr)` recovers
        // this very box through ManagedPointerTokens.Resolve's order-token arm (ж.cs:612–622,
        // ж.PointerTokens.cs:327) for exactly as long as something else keeps the box alive — the
        // record's own weak-lifetime rule. docs/phase4/DESIGN-managed-pointer-token.md (Q44).
        if (value.StorageKind is PointerStorage.None)
        {
            nuint token = value.PointerOrderToken;

            if (s_isArrayShaped)
                HeldArrays.Settle(value);

            FieldPlaces.NoteWhole(token, value);
            ManagedPointerTokens.Register(token, value);
            return token;
        }

        // Another pointer to this element is registered and holds it still: share its pin (ж.SharedPin.cs).
        if (value.trySharePin(out nuint shared))
            return (uintptr)shared;

        // Hold the storage still BEFORE reading its address: `fixed` pins only for its own
        // statement, and the address outlives that statement by definition.
        value.EnsureStableAddress();

        fixed (void* ptr = &value.ValueSlot)
        {
            // The PROVENANCE record (DESIGN-pointer-provenance.md, RATIFIED): the pin is the one
            // guarantee the resolve-side validate-on-read leans on.
            //
            // AND IT IS REACHED ON THE UNPINNABLE PATH TOO, deliberately. EnsureStableAddress
            // pins only when PinnableStorage is non-null, so for PointerStorage.Unpinnable this
            // records "the box was at this address" about an address nothing is holding. That is
            // harmless rather than sloppy: Resolve validates on READ (alive AND still pinned
            // there), so a stale entry answers MISS, which is the same answer the caller got
            // before this record existed. It is also exactly what the code did before the token
            // arm was added — removing it here would be a SECOND undeclared change inside a
            // repair, and the pin-unheld hole it hints at is its own arc with its own guard.
            ManagedPointerTokens.RegisterPinned((nuint)ptr, value);
            return (nuint)ptr;
        }
    }

    public static unsafe implicit operator ж<T>(void* value)
    {
        // The same resolve as the uintptr operator: a token this family handed out through
        // `operator void*` (the Q44 reference-bearing arm) comes back as its box, never as a
        // native box over the token — the in-operator was the one door the token arm left
        // asymmetric (found 2026-09-05 while rooting the PointerCastSliceRange row).
        return (ж<T>)(uintptr)(nuint)value;
    }

    public static unsafe implicit operator void*(ж<T> value)
    {
        if (value is not null && value.NativeAddress != 0)
            return (void*)value.NativeAddress;

        // Structural, as in the uintptr operator above.
        if (value is null || value.IsNilPointer)
            return null;

        // The zerobase's one address, as in the uintptr operator above.
        if (value.NamesZeroBase)
            return (void*)GoZeroBase.Address;

        // The number of the field a storage-less view views, as in the uintptr operator above.
        if (value is IPointerNumberForwarder forwarder)
            return (void*)forwarder.ForwardedNumber();

        // A pointer to a Go fixed array resolves to the pinned address of the array data — see the
        // uintptr operator above for the full rationale, including why the address is REGISTERED
        // (the provenance record and the keystone tether must see buffer addresses too).
        if (value.ValueSlot is IArray arr && arr is not ISlice)
        {
            void* dataAddr = value.pinnedArrayData(arr);
            ManagedPointerTokens.RegisterPinned((nuint)dataAddr, value);
            return dataAddr;
        }

        // The same reference-bearing arm as the uintptr operator above (Q44): the token, not a
        // field address, is what a native call could later hand back to `(ж<T>)(void*)`.
        if (value.StorageKind is PointerStorage.None)
        {
            nuint token = value.PointerOrderToken;
            ManagedPointerTokens.Register(token, value);
            return (void*)token;
        }

        if (value.trySharePin(out nuint shared))
            return (void*)shared;

        value.EnsureStableAddress();

        fixed (T* ptr = &value.ValueSlot)
        {
            // Reached on the UNPINNABLE path too, for the reason spelled at the uintptr twin:
            // the entry is stale by construction there, Resolve validates on read and answers
            // MISS, and dropping it would be a second undeclared change inside a repair.
            ManagedPointerTokens.RegisterPinned((nuint)ptr, value);
            return ptr;
        }
    }

    /// <summary>
    /// The machine address this pointer IS when its storage is native memory, else 0 (managed storage, and nil). Not
    /// <see cref="NativeAddress"/>, which gates the native-word accessors and stays each kind's own: a native element
    /// box and a native-rooted field reference answer here and not there.
    /// </summary>
    internal virtual nuint NativeIdentity => 0;

    // Equality's native arm, shared by every kind that can name native memory: one native address is one Go pointer,
    // whichever kinds minted the two boxes, and a native pointer never equals a managed one. Answers whether either
    // pointer is native; when neither is, the kind's own rule decides.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private protected bool TryNativeIdentityEquals(ж<T> other, out bool equal)
    {
        nuint address = NativeIdentity;
        nuint otherAddress = other.NativeIdentity;
        equal = false;

        // Two managed pointers, the common pair, are settled here.
        return (address | otherAddress) != 0 && nativeIdentityEquals(other, address, otherAddress, out equal);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool nativeIdentityEquals(ж<T> other, nuint address, nuint otherAddress, out bool equal)
    {
        equal = address == otherAddress ||
            (address == 0 ? DerivedPlaces.IsPlaceOf(other, otherAddress, this) :
             otherAddress == 0 ? DerivedPlaces.IsPlaceOf(this, address, other) : DerivedPlaces.IsOnePlace(this, address, other, otherAddress));

        return true;
    }
}
