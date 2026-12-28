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
    private static readonly bool s_publishArrayBacking = computePublishArrayBacking();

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

        return ((ElemRefBox<Telem>)at<Telem>(index)).Identity();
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

        return ((ElemRefBox<Telem>)at<Telem>(index)).Identity();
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
        if (m_pin is not null)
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

        if (m_pin is null)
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

            m_pin ??= PinnedBuffer.OfWindow(arr.Source, arr.WindowLow, arr.Length);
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

        if (!array.IndexIsValid(index))
            throw RuntimeErrorPanic.IndexOutOfRange(index, array.Length);

        object element = GoReflect.ElementAliasAt((IGoReflectSequence)array, index);

        if (ArrayInVariable is { } held)
            HeldArrays.Join(element, held);

        return element is IGoReflectBox box ? box.InMemory() : element;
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
        if (carried is null && !s_isArrayShaped && !Q44RegistryCensus.Enabled && ManagedPointerTokens.IsNeverRegistered((nuint)value.Value))
            return new NativeBox<T>((nuint)value.Value);

        return FromNumber(value, carried, 0, null, bare);
    }

    // DOOR C'S NATIVE ARM (docs/phase4/DESIGN-array-pointer-doors.md 20, D5). unsafe.Pointer.ToArray<E> passes the N of
    // `(*[N]E)(p)` and the opener that builds the window; every other caller passes none, and this is the method above.
    // Every arm runs in its own order and answers as it does without a length: the same-type alias (1), the zero base,
    // the order token (2a, through the interior-alias step), the reinterpret, and token arithmetic (3), which still
    // refuses. The opener replaces only what stood at arm 5: the refusal of an array view over a number no Go value
    // owns (resolved null), and the fall-through to a NativeBox<array<E>> over a PINNED real address of another pointee
    // (arm 2b), a box whose Value reads element bytes as an array header. A tagged number never reaches it: a token
    // names no user memory and is not an address to open a window over. The opener cuts a window only over C memory or
    // over Go storage a box holds still for all N elements, anchored on that box, and answers null otherwise; the
    // conversion then runs on exactly as it does without a length. An address inside a Go value that nothing holds
    // still (a field of a struct that holds a reference, which cannot be pinned) is no window: the collector may move
    // the value, and a window over its old address would read and write whatever is there now.
    internal static unsafe ж<T> FromNumber(uintptr value, object? carried, nint arrayLength, Func<nuint, nint, object?, object?, ж<T>?>? arrayOpener, bool bare = false)
    {
        // Moved out of the array it was made from, into the field, the row or the element beside it; or to an array around it, of
        // which no address says where its elements are.
        bool outside = false;

        if (carried is NativeBox<byte> moved && (IsArrayPointee || moved.IsOutside<T>((nuint)value.Value)))
        {
            if (resolveBeside(moved, (nuint)value.Value) is { } beside)
                return beside;

            outside = moved.IsOutside<byte>((nuint)value.Value);
        }

        // A pointer to MANAGED storage has no address to have been converted from: what a
        // reflect projection handed out was an order token (see ManagedPointerTokens). Recover
        // the box that token named, so the result aliases the very storage the reflect Value
        // did — instead of a native box over a number that is not an address.
        // ONE resolve, its result classified rather than re-queried: the Q44 §10.5 census needs to
        // distinguish "resolved to another pointee type" from "did not resolve", and calling Resolve
        // twice could answer differently across a collection.
        // Another object that lies where such a pointer was moved to, which no variable is known around, is not what is beside the
        // array in Go. It was read and written in silence.
        object? resolved = outside ? null : ManagedPointerTokens.Resolve((nuint)value.Value);

        // A NUMBER NO POINTER ANSWERS: one that carries nothing, in user memory, that resolved to nothing. Every arm below that
        // is not the fall-through asks for a resolved box, an order token (its tag is a bit no user address has) or an array
        // pointee, so this is the fall-through, reached at once. It is memory no Go value owns, or a number the program computed
        // inside Go memory, whose box then keeps what holds that memory still.
        if (resolved is null && carried is null && value.Value != 0 && !ManagedPointerTokens.NamesNoUserMemory((nuint)value.Value))
        {
            // The table a program reads by such numbers, one after another.
            if (bare && arrayOpener is null && !s_isArrayShaped && !Q44RegistryCensus.Enabled && PinnedRuns.NamedAt((nuint)value.Value) is { } named)
                return NativeBox<T>.InNamedStorage((nuint)value.Value, named);

            carried = PinnedRuns.SourceOf((nuint)value.Value, out NativeExtent? past);

            // At the end of an array: the pointer that unsafe.Add moves there from the array, which is not read or written.
            if (past is not null)
                return FromNumber(value, NativeBox<byte>.AtTheEndOf(past, carried!), arrayLength, arrayOpener, bare);

            if (arrayOpener is null && !s_isArrayShaped && !Q44RegistryCensus.Enabled && carried is not NativeBox<byte>)
            {
                if (carried is null)
                    return new NativeBox<T>((nuint)value.Value);

                if (bare && carried is IHeldStorage { NamedByNumber: false } run)
                    run.NamedByNumber = true;

                if (bare)
                    PinnedRuns.Named((nuint)value.Value, carried);

                return new NativeBox<T>((nuint)value.Value, retainedSource: NativeDerivation.Kept(carried));
            }
        }

        // A NUMBER THE PROGRAM COMPUTED INSIDE GO MEMORY, `uintptr(unsafe.Pointer(&s[0])) + 16`: as if the pointer carried the
        // box that holds that memory still, which unsafe.Add's result does (PinnedRuns.cs).
        if (bare && carried is IHeldStorage computed)
            computed.NamedByNumber = true;

        // The program's own number (`bare`), not one golib took from a Go pointer: see IHeldStorage.NamedByNumber.
        if (bare && resolved is IHeldStorage storage)
            storage.NamedByNumber = true;

        if (resolved is ж<T> aliased)
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm1();

            return aliased;
        }

        // ONE NUMBER, TWO GO OBJECTS (G2). A container and its field 0 or element 0 share the number, and the box
        // registered there last may be the inner value's: `(*S)(p)` after a reflect-minted `&s.A` resolves the field
        // box. A live registrant that the number still names and whose pointee type IS T is the alias, as above.
        if (resolved is not null &&
            ManagedPointerTokens.ResolveWhere((nuint)value.Value, resolved, static box => box as ж<T>, acceptByTypeAlone: true) is ж<T> shared)
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm1();

            if (bare)
                ((IHeldStorage)shared).NamedByNumber = true;

            return shared;
        }

        // The zerobase's address, read back as a pointer to a zero-size type: a zerobase pointer of
        // that type, exactly what converting one to a number and back is in Go. The box answers the
        // zerobase's identity (GoZeroBase), and a zero-size value has nothing to read or write.
        if (GoZeroSizeFacts<T>.IsZeroSize && GoZeroBase.Is(resolved))
            return new StandardBox<T>(default(T)!);

        // ARM 2 (§10.3): the token named a LIVE box whose pointee type is not T. COUNTED FIRST and
        // unconditionally, so the census still reports every arrival at this arm -- including the 2a
        // subset the line below now diverts. An instrument that stops counting the cases a fix
        // handles cannot show the fix working.
        if (Q44RegistryCensus.Enabled && resolved is not null)
            Q44RegistryCensus.Arm2(typeof(T), resolved,
                                   ManagedPointerTokens.CurrentToken(resolved) == (nuint)value.Value);

        // ARM 2a, CLASSIFIED HERE AND ANSWERED AT THE DEREFERENCE (2026-09-20). The number IS a live
        // box's own ORDER TOKEN and that box's pointee type is not T: a REFERENCE-BEARING pointee
        // registered an order token rather than an address (the forward operator's
        // PointerStorage.None arm below), so NO MEMORY ANSWERS TO THIS NUMBER.
        //
        // ⚠ A REFUSAL STOOD HERE FOR ONE MEASUREMENT AND WAS WITHDRAWN, with the measurement kept so
        // nobody rebuilds it. Refusing the CONVERSION took SEVEN GolibTests red against an empty base
        // -- PointerTokenConversionTests' "loud form" row, four ReinterpretSourceRetentionTests, and
        // one each in RuntimeHashFamilyTests and SliceHeaderReinterpretTests -- because the native box
        // OVER THE TOKEN is load-bearing and deliberate: its address IS the token, which is how
        // PointerExtensions.Reinterpret's unpinnable class (ж.PointerExtensions.cs:185) and the
        // boundary wrappers recover the source. The design had already ruled on exactly this, in as
        // many words at RuntimeHashFamilyTests.cs:182 -- "a dereference is the row-level fault the
        // design chose, never a number". So the conversion is ADMITTED, the fact travels IN THE BOX,
        // and the fault lands where the charter puts it.
        //
        // WHAT THE FLAG BUYS is the failure MODE, which is the whole of the fix: the dereference was
        // an UNCATCHABLE AccessViolation on an unmapped page and is now a caught panic that names
        // itself. Go's own `setField` -- `*(*V)(unsafe.Add(unsafe.Pointer(&in), offset))` at
        // reflect/all_test.go:1409, called at OFFSET 0 over `struct{_, a, _ func()}`
        // (all_test.go:1510) -- is that write, and it ended reflect's test host at TestIsZero with 195
        // tests started and no verdict for any of them.
        //
        // The arithmetic refusal below cannot cover this BY CONSTRUCTION: IsTokenArithmetic requires
        // `allocationBase != number`, and at offset 0 the number IS the base.
        //
        // SCOPED BY IsOrderTokenAt, which tests three facts rather than "resolved to another pointee
        // type": the offset-0 sites over PINNED storage (arm 2b, a REAL address through the
        // provenance route) and the native-backed kinds are NOT flagged and dereference exactly as
        // they do today. A flag drawn one step wider would refuse real reads, and nothing else in the
        // tree would notice -- the rows would still report and the packages would still pass.
        //
        // The model question -- a Go-layout byte offset into CLR-auto-laid-out storage -- is NOT
        // answered here, exactly as the arithmetic twin does not answer it. It stays open, and says
        // so out loud instead of corrupting memory.
        bool aliasesAnOrderToken = resolved is INilPointer tokenBox &&
                                   tokenBox.IsOrderTokenAt((nuint)value.Value);

        // THE INTERIOR-ALIAS STEP (seat (c), M4; GoReflect.InteriorAlias.cs), at offset 0. Taken ONLY
        // where the flag above is set -- a box that today would refuse its first dereference -- so no
        // conversion that works today reaches it. It answers a real alias only where the base's Go
        // layout puts a T-typed node exactly at this offset (`*(*V)(unsafe.Pointer(&s))` over a
        // struct whose first field IS a V); any other shape keeps the flagged carrier unchanged.
        if (aliasesAnOrderToken && resolveInterior(resolved!, 0, fromArm3: false) is { } prefix)
            return prefix;

        // THE INTERFACE-WORDS STEP (C45-INTERIOR-REACH, wall W6; ж.InterfaceWordsBox.cs), at offset 0. go-toml's
        // MakeTypeID reads a reflect.Type variable as [2]unsafe.Pointer; an interface box's token has no memory
        // behind it, so the words are materialized from the live interface, read only. Taken only where the flag
        // above is set and the box's pointee is an interface type; every other carrier is unchanged.
        // Asked through the non-generic door, so that no conversion to another pointee builds the box (AOT size).
        if (aliasesAnOrderToken && InterfaceWordsViews.TryMint(typeof(T), resolved!) is ж<T> words)
            return words;

        // THE REINTERPRET STEP, at offset 0: the view the DIRECT conversion builds. Go's
        // `(*int)(unsafe.Pointer(&r.op))` over `op opcode` is Reinterpret<opcode, nint>, an alias of the
        // field's storage; `(*int)(unsafe.Pointer(v.UnsafeAddr()))`, the same pointer through reflect's
        // number, arrived here and fell through to a native box over the token, whose first dereference
        // panics (gojq's code tests; BOARD 2026-11-07). Taken only where the number IS the resolved box's
        // own order token -- reflect hands out that token for a reference-free pointee too, which the flag
        // above does not cover -- and only where the same rule that decides the direct form holds
        // (ReinterpretAliasing.HoldsForRoot, over the same root). A pinned real address (arm 2b) is not
        // the box's token and keeps its native box; a pair the direct form refuses keeps today's carrier.
        // A REAL ADDRESS is excluded first, keyed on the NUMBER: every managed order token carries the tag and
        // no real address does, so a native box AND a view whose token is a native address (a field of an
        // element over native storage, whose own NativeAddress reads 0) keep the native-address route below.
        // The NativeAddress clause stays beside it, the box-kind half of the same exclusion.
        if (ManagedPointerTokens.IsTaggedToken((nuint)value.Value) &&
            resolved is IGoReflectBox { NativeAddress: 0 } && ManagedPointerTokens.CurrentToken(resolved) == (nuint)value.Value &&
            ReinterpretAliasing.UltimateRoot(resolved) is IReinterpretSource root &&
            ReinterpretAliasing.HoldsForRoot(root, typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>()))
        {
            return root as ж<T> ?? new FieldRefBox<T>(root, RootReinterpretRef);
        }

        // THE VARIABLE AROUND IT. The number is a variable's and its first field's, an array's and its first element's, and only
        // the inner one was registered: `(*T)(unsafe.Add(unsafe.Pointer(&t.b), -8))` after `uintptr(unsafe.Pointer(&t.a))`. The
        // pointer that was moved knows the variable, and so does the table of the variables that numbers were made in.
        if (resolved is not null && ManagedPointerTokens.IsTaggedToken((nuint)value.Value) && (resolveCarried(carried, (nuint)value.Value) ?? resolveElementSibling((nuint)value.Value)) is { } around)
            return around;

        // THE REFUSAL. A number inside a LIVE token's own 4 GiB block, that is not that token, is
        // a token somebody did arithmetic on — `unsafe.Add(unsafe.Pointer(&v), offset)` over storage
        // that has no address. Answering a native box over it is not "best effort": the write that
        // follows lands on an unmapped page and takes the process down UNCATCHABLY, which is how
        // reflect's TestIsZero went from 388 verdicts to 167 — not more broken, just no longer alive
        // to report. Refusing by name restores the failure MODE the tree had before the token arm
        // existed (a caught panic the arm recovers from) without pretending the underlying model
        // question is answered: a Go-layout byte offset into CLR-auto-laid-out storage still has no
        // meaning, and now says so out loud instead of corrupting memory.
        bool heldField = false;

        if (ManagedPointerTokens.IsTokenArithmetic((nuint)value.Value))
        {
            if (Q44RegistryCensus.Enabled)
                Q44RegistryCensus.Arm3();

            // The same interior-alias step, at the offset the arithmetic added. Before it this line
            // refused unconditionally; it still refuses, by the same name, for every offset that does
            // not land exactly on a T-typed node of the base's Go layout.
            // The walk starts at every live Go object the base number names: the one registered there last may be
            // the container's field 0 or element 0, from which no walk reaches the container's other fields (G2).
            if (ManagedPointerTokens.ResolveArithmeticBase((nuint)value.Value, out nuint offset) is { } arithmeticBase &&
                ManagedPointerTokens.ResolveWhere((nuint)value.Value - offset, arithmeticBase, box => resolveInterior(box, offset, fromArm3: true)) is ж<T> interior)
            {
                return interior;
            }

            // THE ELEMENT-STRIDE STEP (C45-INTERIOR-REACH (a); ж.ElementStorage.cs). The walk above goes DOWN one
            // Go object and never across to a sibling, so `base + k*stride` from an element token of a
            // reference-bearing element type refused here. The token's allocation id maps back to the
            // element storage it was minted over, and the element the stride names answers it.
            if (resolveElementSibling((nuint)value.Value) is { } sibling)
                return sibling;

            if (resolveCarried(carried, (nuint)value.Value) is { } own)
                return own;

            heldField = viewHeldField(ref value, ref carried, ref resolved);

            // Nobody did arithmetic where the number is that of a live pointer to a field or an element, `(*byte)(unsafe.Pointer(&t.m))`
            // over a struct m that holds a string. Such a pointer has a place but no bytes to read, as one to t has (arm 2a).
            if (!heldField && (carried ?? resolved) is INilPointer { IsNilPointer: false } place && place.PointerOrderToken == (nuint)value.Value)
                return new NativeBox<T>((nuint)value.Value, retainedSource: place, aliasesAnOrderToken: true);

            if (!heldField)
                throw RuntimeErrorPanic.UnsafePointerArithmeticWithoutAddress();
        }

        // A number the table no longer answers, though the pointer keeps the object it names.
        if (resolved is null && resolveCarried(carried, (nuint)value.Value) is { } kept)
            return kept;


        // The same element-stride step for a number that resolved to nothing and is not arithmetic on a LIVE box:
        // a stride that lands on element 0 (the allocation base itself) or on an element no box was minted for.
        // A number no element storage names keeps the arms below, unchanged.
        if (resolved is null && ManagedPointerTokens.IsTaggedToken((nuint)value.Value) &&
            resolveElementSibling((nuint)value.Value) is { } strided)
        {
            return strided;
        }

        // The bytes of a number field of a value that holds references, by its number: `(*byte)(unsafe.Pointer(p + 4))`, p the
        // uintptr of &t.n. The number is the field's place and no address (NumberIsItsPlace), so the field is held still and
        // the view is cut over its own bytes, from its address on.
        if (!heldField && !aliasesAnOrderToken)
            viewHeldField(ref value, ref carried, ref resolved);

        // ⚠ CLASSIFIED FROM THE RESOLVE ALREADY PERFORMED, never a second call. This line read
        // `ManagedPointerTokens.Resolve(...) is null` until 2026-09-08, and that made the census
        // NOT OBSERVATION-ONLY: `Resolve` EVICTS — a dead weak entry is TryRemove'd and the count
        // reassigned — so enabling the census mutated the registry at moments the uninstrumented
        // program never would. i9 measured the consequence: the banked `os` row flipped PASS -> FAIL
        // with the env gate as the ONLY variable, twice, in both directions. Reaching this line
        // already means `resolved` was not a `ж<T>` and the arithmetic refusal did not fire, so
        // `resolved is null` IS arm 4 — the same verdict, from a value already in hand, with the
        // census performing exactly the calls the census-off path performs.
        if (Q44RegistryCensus.Enabled && resolved is null)
            Q44RegistryCensus.Arm4();

        // ARM 5 — THE SAFETY FLOOR, and it is the one arm here that refuses a SHAPE rather than a
        // number (q100; docs/phase4/DESIGN-native-array-view.md §4, whose §4 amendment block says
        // why this is PROVENANCE-tested and not type-tested).
        //
        // `array<E>` is a MANAGED struct whose first field is an `E[]` reference, and a native box
        // materializes its value with `Unsafe.AsRef<T>((void*)addr)` — so composing the two
        // REINTERPRETS whatever bytes live at that address AS A MANAGED REFERENCE and dereferences
        // it. Measured in GolibTests against golib directly: zeroed memory reads `Length = 0`, a
        // SILENT WRONG ANSWER, and memory filled with 0xAB reads `Length = -1414812757` — the data
        // bytes themselves. It fabricated a managed reference out of content and returned a number
        // instead of faulting, by luck. That is a type-safety hole, not a wrong result.
        //
        // ⚠ THE DISCRIMINATOR IS THE ADDRESS'S PROVENANCE, NEVER A TEST ON T, and that is why this
        // arm sits HERE rather than at the `array<E>` end. A floor keyed on T alone was ratified and
        // then WITHDRAWN AS SPECIFIED on lane R's measured disproof — 6 of 609 behavioral tests red,
        // because pinned-managed round-trips, pointer-shaped T and container shapes over pinned
        // storage are all Go-legal and all arrive at this same operator; Go's own
        // `*(*[2]uintptr)(p)` over pinned managed storage is one of them. What separates them is
        // whether the address carries a PROVENANCE RECORD, and FIRING at this line means it carries
        // none. That record is what docs/phase4/DESIGN-pointer-provenance.md (RATIFIED, landed)
        // supplies, and this floor was not implementable before it existed.
        //
        // ⚠ REACHING this line does NOT mean that, and the distinction is load-bearing rather than
        // pedantic. THREE things above divert control: arm 1 RETURNS the recovered box, and the two
        // refusals — arm 2a's order-token refusal and the token-arithmetic one — THROW. The census
        // calls themselves are `if (Q44RegistryCensus.Enabled && …)` COUNTERS: they divert nothing,
        // and on the production path, with the census off, they do not execute at all.
        //
        // ⚠ THIS PARAGRAPH SAID "arms 2 and 4 divert nothing" AND IT IS NOW HALF FALSE — corrected
        // here rather than left to read as the design (2026-09-20, the arm 2a refusal). Arm 2 is no
        // longer only a counter: its 2a SUBSET (the number IS a live box's order token, a
        // reference-bearing pointee with no address) now throws before this line, because the write
        // that followed the native box was the uncatchable fault that ended reflect's test host.
        // What still arrives HERE with `resolved` NON-null is arm 2b — an address resolving to a
        // LIVE box of another pointee type through the PINNED-provenance route, a real address — and
        // what lets it through is the `resolved is null` conjunct in the condition below.
        //
        // ⚠ WHICH IS WHY THE CONDITION IS NOT SIMPLIFIED TO `if (s_isArrayShaped)`. That conjunct
        // looks redundant only to a reader who believes reaching implies firing — and the edit it
        // invites IS the type-tested floor that was ratified and then WITHDRAWN AS SPECIFIED at
        // 6 of 609 behavioral tests red. NativeArrayViewFloorTests arm 3 is the regression test that
        // would catch it, a unit-level proxy for that tier rather than a measurement of it. This
        // paragraph replaces a sentence that asserted the opposite (C2's second-lane read; the
        // comment was the one place a maintainer would look before making exactly that edit).
        //
        // It CURES NOTHING, and is not meant to: by the design's §1.5 liveness audit no live path on
        // the roster reaches these sites, so nothing that works today starts failing. What it buys is
        // that the NEXT arrival — and Phase 4 manufactures arrivals — announces itself HERE instead
        // of as a plausible panic several layers away. The netpoll recv cost a full misattribution,
        // through a design, a ratification and four documents, for exactly that reason.
        //
        // ⚠ TWO BOUNDS, stated rather than left to be found.
        //
        // ONE — the WEAK-ENTRY bound: a pinned address's provenance record is a weak entry that dies
        // with its box. A program that stashes a uintptr, drops every reference to the box and
        // converts back later would reach this arm and be refused — but that program is one Go
        // itself declares invalid, a uintptr not keeping its referent alive.
        //
        // TWO — the NO-PROVENANCE bound, which is the one the condition actually draws: this refuses
        // the no-provenance class, NOT "fabricated array views" in general. An address that resolves
        // to a LIVE box of a different pointee type, at an `array<U>` pointee, still falls through to
        // `NativeBox` UNREFUSED. That is by design and consistent with "It CURES NOTHING" above;
        // NativeArrayViewFloorTests arm 3 exercises that shape but asserts `IsNotNull` only, so the
        // bound is a stated property and not an accident of the arms. Widening to cover it would be
        // a different cut with its own measurement, not a tightening of this one.
        //
        // ⚠ THAT BOUND NARROWED ON 2026-09-20 and the sentence above is kept rather than rewritten,
        // because it still describes what THIS condition draws. What changed is upstream: the arm 2a
        // refusal now takes the ORDER-TOKEN half of "resolves to a LIVE box of a different pointee
        // type" before it can arrive. The half that still arrives — and that the sentence above is
        // now about — is arm 2b, the PINNED-provenance half, which is exactly the shape
        // NativeArrayViewFloorTests arm 3 drives: a fixed array pins its DATA address, so the number
        // is the pinned address and never the box's order token.
        //
        // `array.cs`'s AliasPointer needs no change of its own: its documented raw-metal fallback is
        // `return (ж<array<T>>)(uintptr)element!`, which funnels through this operator.
        //
        // NOT THE NUMBER 0 (2026-11-14). `(*[N]T)(unsafe.Pointer(nil))` is a nil pointer in Go and touches no
        // memory, but 0 has no provenance record either, so this line refused it through both doors until the
        // conjunct below (NativeArrayViewFloorTests.ANilPointerAtAnArrayPointeeIsANilPointer, red before it).
        // The fall-through answers a null native box, as it does for every other pointee.
        if (arrayOpener is not null && value.Value != 0 && !aliasesAnOrderToken && !ManagedPointerTokens.NamesNoUserMemory((nuint)value.Value))
        {
            // The opener answers null where no window may be cut: Go storage nothing holds still at this address,
            // or fewer bytes of it than the window needs. The conversion then answers what To answers, below.
            if (arrayOpener((nuint)value.Value, arrayLength, resolved, carried) is { } window)
            {
                if (KeptArrayDoorCensus.Enabled)
                    KeptArrayDoorCensus.NativeArm(resolved is null, (nuint)value.Value, typeof(T));

                return window;
            }
        }

        if (resolved is null && value.Value != 0 && s_isArrayShaped)
            throw RuntimeErrorPanic.NativeArrayViewWithoutElementStorage(typeof(T));

        // The fall-through, carrying arm 2a's verdict IN THE BOX. `aliasesAnOrderToken` is false for
        // every other arrival, so an ordinary native pointer's dereference gains a branch on a
        // readonly field and NOTHING ELSE -- no registry lookup, no resolve, no work the census-off
        // path did not already do. The knowledge was computed once, at the one place that had the
        // resolved box in hand; making the accessor re-derive it would put a token lookup on every
        // native read in the corpus.
        //
        // What the pointer CARRIED is kept here and only here, and only where the resolve kept nothing: a number that
        // missed the registry (an interior address of Go memory: only a box's own address is registered) used to
        // mint a box with no source and no pin under a pointer still in use.
        if (s_isStruct && (carried ?? resolved) is IGoReflectBox inside && aroundAt(inside, (nuint)value.Value) is { } whole)
            return whole;

        if (resolved is null && carried is NativeBox<byte> mover && mover.Onward<T>((nuint)value.Value) is { } onward)
            return onward;

        return new NativeBox<T>((nuint)value.Value, retainedSource: NativeDerivation.KeptResolved(resolved, aliasesAnOrderToken) ?? NativeDerivation.Kept(carried), aliasesAnOrderToken: aliasesAnOrderToken);
    }

    // The element-stride step's one call shape: the element the number's stride names, then the interior walk for
    // any remainder inside that element (a field of the k-th element), or null where no element storage names it.
    private static ж<T>? resolveElementSibling(nuint number)
    {
        if (ElementStorages.Element(number, out nuint remainder) is not { } element)
            return null;

        if (remainder == 0 && element is ж<T> exact)
            return exact;

        return resolveInterior(element, remainder, fromArm3: true);
    }

    // The interior-alias step's one call shape, shared by both refusal arms: walk, record the path
    // shape when the census is on, and answer the alias box or null (today's refusal stands).
    /// <summary>
    /// The field at Go offset <paramref name="offset"/> of the Go object an ORDER TOKEN names, as a box of
    /// <typeparamref name="T"/>: the object's own field there, where one of this type sits at that offset (the interior
    /// walk the token-arithmetic arm of FromNumber takes), else null. A token names no memory, so this is the only answer a
    /// field of a view over it has (FieldRefBox.NativeFieldAt): `(*withIP)(unsafe.Pointer(&w)).b` over a `withPT` w, whose
    /// reference field has no address, reads w.b, as Go does (COORD 005734Z NIT 3a, the A-reviewer's RD7).
    /// </summary>
    internal static ж<T>? TokenField(nuint token, nuint offset) =>
        ManagedPointerTokens.ResolveWhere(token, box => resolveInterior(box, offset, fromArm3: false)) as ж<T>;

    private static ж<T>? resolveCarried(object? carried, nuint number) =>
        ManagedPointerTokens.CarriedAt(carried, number, out nuint offset) is { } root ? root as ж<T> is { } itself && offset == 0 ? itself : resolveInterior(root, offset, fromArm3: true) : null;

    // `(*Mid)(unsafe.Add(unsafe.Pointer(&o.Rows), 48))` is &o.Tail[1] where Tail lies after Rows. Rows has storage of its own, and
    // the address is past its end, but the pointer to the field knows the variable that the field is in: the pointer is the one
    // that the same move from &o answers. An element knows its array alone, so a move from &o.Rows[0] finds nothing here.
    private static ж<T>? resolveBeside(NativeBox<byte> moved, nuint address)
    {
        if (!DerivedPlaces.TryNumber(moved, address, out INilPointer source, out nuint number))
            return null;

        return resolveCarried(source, number) ?? (ManagedPointerTokens.IsTaggedToken(number) ? resolveElementSibling(number) : null);
    }

    /// <summary>
    /// The struct around an array, by a pointer to an element: `(*T)(unsafe.Pointer(&amp;t.a[0]))` is &amp;t where a is t's first field.
    /// Null for a T that is no struct, or none that starts there, and where the array's variable is not known.
    /// </summary>
    internal static ж<T>? Around(object pointer) =>
        s_isStruct && KnowsVariable(pointer) ? resolveCarried(pointer, ((INilPointer)pointer).PointerOrderToken) : null;

    // The same, by the pointer or by one that was moved from it.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static ж<T>? aroundAt(IGoReflectBox pointer, nuint address) =>
        pointer is NativeBox<byte> moved && NativeDerivation.SourceOf(moved) is { } source ? KnowsVariable(source) ? resolveBeside(moved, address) : null :
        pointer.NativeArgumentAddress() == address ? Around(pointer) : null;

    private static bool KnowsVariable(object pointer) => NativeDerivation.OutermostSource(pointer) is IHeldElement element && element.KnowsVariable(s_beginsWithArray);

    private static readonly bool s_isStruct = typeof(T).IsValueType && !typeof(T).IsPrimitive && GoReflect.KindOf(typeof(T)) is GoReflect.Struct;
    private static readonly bool s_beginsWithArray = s_isStruct && GoReflect.BeginsWithArray(typeof(T));

    private static ж<T>? resolveInterior(object baseBox, nuint offset, bool fromArm3)
    {
        object? alias = GoReflect.ResolveInteriorAlias(baseBox, offset, typeof(T), out string shape, out object? scalarTerminal);

        // THE SIZE-EQUAL PUN (C45-INTERIOR-REACH (b); GoReflect.InteriorAlias.cs header, owner ruling 2026-12-10). The
        // walk refused a scalar node at offset 0 as a type mismatch: answer it through the reinterpret view the DIRECT
        // conversion builds, only where neither side holds a reference, the sizes are equal, and the direct form's rule
        // holds over the same root. `type MyInt int64` read through *int64 is the case; int32 asked as int64 (size) and
        // a pointer slot asked as int64 (references) keep the refusal.
        //
        // SIDES THAT HOLD REFERENCES (2026-12-22, protobuf): the same, where the direct form's rule holds (`type Blob []byte`
        // read through *[]byte, []Enum through *[]int32), and a pointer variable read as a pointer of another type, whose
        // storage is a holder (PointerWordViews.cs).
        if (alias is null && scalarTerminal is not null &&
            PointerWordView.RootFor(scalarTerminal, typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>()) is { } root)
        {
            alias = root as ж<T> ?? new FieldRefBox<T>(root, RootReinterpretRef);
            shape += " (size-equal pun)";
        }

        // THE SLICE-HEADER VIEW (2026-12-13, json-iterator's reflect2). The walk refused a slice node as a type mismatch: a
        // slice field of a struct, or the slice the base box itself holds, read as a pointer to a header struct, as
        // `(*sliceHeader)(ptr).Data == nil` in reflect2's UnsafeIsNil. The node's box answers through the same header box
        // the direct conversion builds; a node that is not a slice, and a pointee no compilation registered as a slice header
        // (SliceHeaderViewRegistrations, which go2cs-gen calls), keep the refusal. Not generic, so the header box is compiled
        // only for the registered header types under Native AOT.
        if (alias is null && scalarTerminal is not null && SliceHeaderViews.TryMint(typeof(T), scalarTerminal) is ж<T> header)
        {
            alias = header;
            shape += " (slice header view)";
        }

        if (Q44RegistryCensus.Enabled)
            Q44RegistryCensus.Interior(baseBox, typeof(T), fromArm3, shape, alias is not null);

        return alias as ж<T>;
    }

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
