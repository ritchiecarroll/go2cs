// ж.PointerExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// POINTER EXTENSIONS — the operations ON a Go pointer that are not part of the box's own state.
//
// WHAT LIVES HERE
//   Extension methods over ж<T>: reinterpreting a pointer as another pointee type (Go's
//   `(*U)(unsafe.Pointer(p))`), the nil-safe re-alias a pointer walk needs on its last step, and
//   the address-token printer behind `ж<T>.ToString()`. ж.cs itself holds the box — its storage,
//   its identity, its dereference operators.
//
//   PrintPointer is NOT the `%p` implementation, despite producing the same shape of token. Go's
//   own verbs are served by the converted `fmt`, which asks the reflection bridge for a pointer's
//   address (`reflect.Value.UnsafePointer` → INilPointer.PointerOrderToken). This one backs
//   ToString, so it is what a debugger watch window, an interpolated `$"{p}"` and any diagnostic
//   that formats a box without going through Go's fmt will show.
//
// WHY EXTENSION METHODS AND NOT INSTANCE MEMBERS
//   Because a Go nil pointer has TWO managed representations and only one of them can receive an
//   instance call. A zero-valued pointer FIELD is a plain `null` reference, never the canonical
//   nil box, so `p.Reinterpret<T, U>()` written as an instance method throws
//   NullReferenceException on exactly the value Go says is a perfectly ordinary nil pointer. As
//   extension methods these take `ж<T>? box` and answer for both representations — which is why
//   every one of them opens by testing `box is null || box.IsNilPointer` rather than either alone.
//   That is the rule for adding to this file: an operation that must tolerate a null receiver, or
//   that is about a pointer rather than about the box's internals, belongs here; anything that
//   needs ж<T>'s private fields stays on the box.
//
// THE ONE THING TO KNOW BEFORE EDITING
//   The address route and the aliasing route are NOT interchangeable, and the difference is a
//   lifetime. A `uintptr`/`void*` taken from a managed box is pinned only for the duration of the
//   statement that took it, so an address that outlives that statement names memory the collector
//   may already have moved or reused. An ALIASING pointer holds the referent, so it stays valid
//   exactly as Go's does. `Reinterpret` prefers the alias and falls back to the address only where
//   the managed model cannot represent the alias — see its remarks, and
//   docs/phase4/FINDING-managed-box-uintptr-lifetime.md for the failure the alias route fixed
//   (reflect cached an address for process lifetime, and `TypeOf(x).Kind()` began reporting
//   Invalid once that address was recycled).
//
//   That fallback is not exempt from the lifetime rule, it just cannot satisfy it by aliasing: an
//   address of managed storage is a pointer only while the storage is held still, so the derived box
//   PINS it and owns the pin (ж<T>.TryPinnedReinterpret). Where no pin can be taken the route is the
//   bare address it always was — never assume a fallback pointer is safe to retain because the
//   common case now is.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// Extension methods for <see cref="ж{T}"/> pointer references.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static partial class PointerExtensions
{
    /// <summary>
    /// Yields this pointer in the form that carries its Go TYPE into interface space — itself when
    /// it is a real box, and the canonical typed nil instance (<see cref="ж{T}.NilBox"/>) when it is
    /// a bare <c>null</c> reference.
    /// </summary>
    /// <typeparam name="T">Pointee type of the pointer.</typeparam>
    /// <param name="box">The pointer, which may be <c>null</c>.</param>
    /// <remarks>
    /// <para>
    /// Go's nil pointer inside an interface is a VALUE with a dynamic type: <c>any((*T)(nil))</c> is
    /// a non-nil interface, <c>%T</c> prints <c>*T</c>, and <c>x.(*T)</c> asserts successfully with
    /// a nil result. The managed model has two representations of a nil <c>*T</c> — a <c>null</c>
    /// reference, which carries nothing once boxed into <c>object</c>, and the canonical typed nil
    /// box, which carries everything — and Go treats them as the same pointer, so both must be
    /// accepted everywhere a pointer is accepted. The choice therefore cannot be made where nil is
    /// PRODUCED (a declared variable, a struct field, a slice element, a map miss); it is made here,
    /// at the one boundary where the difference becomes observable.
    /// </para>
    /// <para>
    /// The converter emits this at every pointer-into-<c>any</c> site (the <c>TypedNilBoxAccessor</c>
    /// symbol). A NON-empty interface target needs it not — the generated adapter null-coalesces its
    /// receiver box to the same canonical instance.
    /// </para>
    /// </remarks>
    public static ж<T> OrTypedNil<T>(this ж<T>? box)
    {
        // The canonical instance, never a fresh box — two typed nils of one type must compare
        // reference-equal wherever the comparison is an untyped object reference compare.
        return box ?? ж<T>.NilBox;
    }

    // Whether a value of T can hold an array whose length no value shows: T is a slice or map, or a pointer to
    // one. Read once per T, so a pointer to a plain array (pool.Put(&buf) in net/http) crosses for one flag read.
    private static class PointeeHidesArrayDims<T>
    {
        public static readonly bool Value = GoReflect.HidesArrayDims(typeof(T));
    }

    /// <summary>
    /// <see cref="OrTypedNil{T}(ж{T}?)"/> for a pointer whose pointee chain holds an ARRAY: a nil one
    /// crosses as the typed nil that carries the array lengths (<see cref="ж{T}.NilBoxOfDims"/>).
    /// </summary>
    /// <typeparam name="T">Pointee type of the pointer.</typeparam>
    /// <param name="box">The pointer, which may be <c>null</c>.</param>
    /// <param name="dims">The Go array dimensions of the pointer's STATIC type, outermost first.</param>
    /// <remarks>
    /// A Go array's length is part of its type and not of <c>array&lt;T&gt;</c>, and a nil pointer has no
    /// pointee to measure it from. Where nil is produced (a struct field, a slice, array or map element, a
    /// map miss, a channel receive) it is <c>default</c>, which carries nothing, so the converter passes the
    /// lengths here, at the boundary every such nil reaches: <c>var h struct{ p *[2]int8 }; any(h.p)</c>
    /// reads <c>*[2]int8</c>, as Go does, not <c>*[]int8</c>. The plain <see cref="ж{T}.NilBox"/> is replaced
    /// too, as the same dims-less nil. A real box is returned as it is. Its pointee measures itself, unless that is
    /// a slice or map, which may be nil or empty: such a box has the lengths recorded against it
    /// (<see cref="GoReflect.RecordPointeeArrayDims"/>), and a box that already carries dims keeps them. One and two lengths, every site in the standard library, take
    /// the fixed-arity overloads; more lengths ride a span the call builds on the stack. Either way a live
    /// pointer, the common case (<c>pool.Put(&amp;buf)</c> in <c>net/http</c>), crosses without allocating;
    /// only a nil copies the lengths out to find its typed nil (P2-E2-ALLOC).
    /// </remarks>
    public static ж<T> OrTypedNil<T>(this ж<T>? box, params ReadOnlySpan<long> dims)
    {
        if (box is null || ReferenceEquals(box, ж<T>.NilBox))
            return ж<T>.NilBoxOfDims(dims.ToArray());

        if (PointeeHidesArrayDims<T>.Value)
            GoReflect.RecordPointeeArrayDims(box, dims, default);

        return box;
    }

    /// <summary><see cref="OrTypedNil{T}(ж{T}?, ReadOnlySpan{long})"/> for one array length, without allocating for a live pointer.</summary>
    public static ж<T> OrTypedNil<T>(this ж<T>? box, long dim0)
    {
        if (box is null || ReferenceEquals(box, ж<T>.NilBox))
            return ж<T>.NilBoxOfDims(dim0);

        if (PointeeHidesArrayDims<T>.Value)
            GoReflect.RecordPointeeArrayDims(box, [dim0], default);

        return box;
    }

    /// <summary><see cref="OrTypedNil{T}(ж{T}?, ReadOnlySpan{long})"/> for two array lengths, without allocating for a live pointer.</summary>
    public static ж<T> OrTypedNil<T>(this ж<T>? box, long dim0, long dim1)
    {
        if (box is null || ReferenceEquals(box, ж<T>.NilBox))
            return ж<T>.NilBoxOfDims(dim0, dim1);

        if (PointeeHidesArrayDims<T>.Value)
            GoReflect.RecordPointeeArrayDims(box, [dim0, dim1], default);

        return box;
    }

    /// <summary>
    /// <see cref="OrTypedNil{T}(ж{T}?, ReadOnlySpan{long})"/> for a pointer that reaches a MAP whose key holds an array: a nil
    /// one crosses as the typed nil that carries the key's lengths as well (<see cref="ж{T}.NilBoxOfKeyDims"/>).
    /// </summary>
    /// <param name="box">The pointer, which may be <c>null</c>.</param>
    /// <param name="keyDims">The reached map key's Go array dimensions, outermost first.</param>
    /// <param name="dims">The pointer's element chain's Go array dimensions, outermost first.</param>
    /// <remarks>
    /// No standard library site has this shape (a pointer to a map with an array key). Both length lists ride
    /// spans the call builds on the stack, so a live pointer crosses without allocating and only a nil copies
    /// them out (P2-E2-ALLOC).
    /// </remarks>
    public static ж<T> OrTypedNilKeyDims<T>(this ж<T>? box, ReadOnlySpan<long> keyDims, params ReadOnlySpan<long> dims)
    {
        if (box is null || ReferenceEquals(box, ж<T>.NilBox))
            return ж<T>.NilBoxOfKeyDims(keyDims.ToArray(), dims.ToArray());

        if (PointeeHidesArrayDims<T>.Value)
            GoReflect.RecordPointeeArrayDims(box, dims, keyDims);

        return box;
    }

    /// <summary>
    /// The element <paramref name="index"/> of the array this pointer references — Go's <c>p[i]</c> on a
    /// <c>*[N]T</c>, emitted for a local bound by the native field-view door
    /// (<see cref="builtin.NativeFieldArrayPointer{T}"/>).
    /// </summary>
    /// <remarks>
    /// A native array pointer has no <c>array&lt;T&gt;</c> for <c>Value</c> to return -- it refuses by
    /// design -- so this indexes it in place, bounded by the length it was minted with. Every other box
    /// reads through <c>Value</c>, exactly as <c>p.Value[i]</c> does, with the same overloads and so the
    /// same bounds checks and panics. One type test per read; no element box (runtime's cheaprand is on
    /// the emitted population). A pointer array over FOREIGN memory reads its element's word in place
    /// (<see cref="NativePointerArrayBox{E}"/>); that test exists only for a reference-bearing
    /// <typeparamref name="T"/>, a JIT-time constant. A view of one field's bytes over a Go value that has no
    /// address reads the field's live slot (<see cref="ReinterpretedArrayBox{E}"/>); that test exists only for a
    /// reference-free <typeparamref name="T"/>, the same constant, and is one exact-type compare.
    /// </remarks>
    public static ref T ElementRef<T>(this ж<array<T>> pointer, int index)
    {
        if (pointer is NativeArrayBox<T> native)
            return ref native.ElementRef(index);

        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is ReinterpretedArrayBox<T> field)
            return ref field.ElementRef(index);

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is INativeWordArray<T> words)
            return ref words.ElementRef(index);

        return ref pointer.Value[index];
    }

    /// <inheritdoc cref="ElementRef{T}(ж{array{T}}, int)"/>
    public static ref T ElementRef<T>(this ж<array<T>> pointer, nint index)
    {
        if (pointer is NativeArrayBox<T> native)
            return ref native.ElementRef(index);

        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is ReinterpretedArrayBox<T> field)
            return ref field.ElementRef(index);

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is INativeWordArray<T> words)
            return ref words.ElementRef(index);

        return ref pointer.Value[index];
    }

    /// <inheritdoc cref="ElementRef{T}(ж{array{T}}, int)"/>
    public static ref T ElementRef<T>(this ж<array<T>> pointer, ulong index)
    {
        if (pointer is NativeArrayBox<T> native)
            return ref native.ElementRef(index);

        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is ReinterpretedArrayBox<T> field)
            return ref field.ElementRef(index);

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && pointer is INativeWordArray<T> words)
        {
            // An UNSIGNED index is checked at its full value before any narrowing, as array<T>'s ulong indexer does.
            if (index >= (ulong)words.Length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, words.Length);

            return ref words.ElementRef((nint)index);
        }

        return ref pointer.Value[index];
    }

    /// <summary>
    /// Reinterprets a pointer as a pointer to <typeparamref name="TDst"/> — Go's
    /// <c>(*TDst)(unsafe.Pointer(p))</c>.
    /// </summary>
    /// <typeparam name="T">Pointee type of the source pointer.</typeparam>
    /// <typeparam name="TDst">Pointee type of the derived pointer.</typeparam>
    /// <param name="box">Source pointer, which may be <c>null</c>.</param>
    /// <remarks>
    /// <para>
    /// Where the reinterpret is <em>representable</em> in the managed model (see
    /// <see cref="ReinterpretAliasesStorage{T,TDst}"/>) the result ALIASES the source's storage and
    /// therefore keeps its pointee ALIVE and stays valid across garbage collection, exactly as Go's
    /// does — Go's collector tracks a pointer obtained through <c>unsafe.Pointer</c> as a real
    /// reference. That is the property the raw-address route cannot provide: the <c>uintptr</c>/
    /// <c>void*</c> operators pin only for the duration of their own statement, so an address that
    /// escapes them belongs to a box the collector is free to move or reclaim, and a derived pointer
    /// holding one reads whatever later occupies that memory — silently, and only after enough
    /// allocation churn to recycle it. <c>reflect</c> caches exactly such a pointer for process
    /// lifetime (<c>toRType</c> → <c>canonType</c>), and once the address was recycled
    /// <c>TypeOf(x).Kind()</c> began reporting <c>Invalid</c> mid-process. See
    /// <c>docs/phase4/FINDING-managed-box-uintptr-lifetime.md</c>.
    /// </para>
    /// <para>
    /// A <c>null</c> reference and a nil box are the same Go nil pointer, and both reinterpret to the
    /// derived type's nil — Go's <c>(*TDst)(unsafe.Pointer((*T)(nil))) == nil</c>. (An extension
    /// method, rather than an instance method, is what lets the <c>null</c> representation be
    /// tolerated at all — a zero-valued pointer field is a plain <c>null</c>, and an instance call on
    /// it throws where Go yields nil.)
    /// </para>
    /// <para>
    /// A box aliasing NATIVE memory keeps the address model: there the address IS the meaning, and
    /// that is the only thing correct for those call sites. A reinterpret the managed model cannot
    /// represent falls back to the same address route — i.e. to the behavior that predates this
    /// method, never to something newly wrong — except that where the source's storage CAN be held
    /// still, the derived box now pins it for its own lifetime rather than inheriting an address
    /// that was pinned only for the statement that took it (see
    /// <see cref="ж{T}.TryPinnedReinterpret{TDst}"/>).
    /// </para>
    /// </remarks>
    public static ж<TDst> Reinterpret<T, TDst>(this ж<T>? box)
    {
        // Both nil representations — a null reference and a nil box — yield the derived type's nil.
        if (box is null || box.IsNilPointer)
            return ж<TDst>.NilBox;

        // A native-backed box IS its address; reinterpreting it keeps aliasing that address. Except where the "address" is a
        // managed ORDER TOKEN: the box is a view minted over a reference-bearing pointee that has no address (the
        // unpinnable class at the end of this method), and no memory answers to the number. Reinterpreting it again is
        // the number conversion of that token, which resolves it to the box it names -- `(**int)(unsafe.Pointer(w))` with
        // `w := (*uintptr)(unsafe.Pointer(&p))` is `&p` again, as in Go -- where a native box over the token read a nil
        // reference (COORD 165611Z, the reviewer's RD9 word view).
        if (box.IsNative)
        {
            if (ManagedPointerTokens.IsTaggedToken(box.NativeAddress))
                return ж<TDst>.FromNumber(new uintptr(box.NativeAddress), NativeDerivation.Kept(box));

            // Made from a pointer to what a TDst begins with: `b := (*[16]byte)(unsafe.Pointer(&t.a[0]))`, `(*more)(unsafe.Pointer(b))`.
            if (HolderOf<TDst>(box) is { } native)
                return native;

            // The word there is a pointer's number or a func's word, where TDst is one (PointerWordViews.cs).
            if (NumberAsPointer<T, TDst>.Applies && PointerWordView.OverMemory(box.NativeAddress, NativeDerivation.Kept(box), typeof(TDst)) is { } word)
                return PointerWordView.PointerTo<TDst>(word);

            return new NativeBox<TDst>(box.NativeAddress, retainedSource: NativeDerivation.Kept(box));
        }

        // The arms that ALIAS the source -- a chain-root re-view, the storage alias, a prefix projection, a first-field
        // definition, a prefix downcast to a first-field parent -- in this order, shared with reflect.NewAt and an interface
        // header's store (AliasOnlyReinterpret). On the prefix downcast's miss below, the cast and both doors then take
        // FIRSTFIELD's outward step, each first-field container read as the destination (I9-CAST-OUTWARD-CONTAINER). The
        // cast's step takes only the first two arms; the others are never reached by a real idiom (see OutwardContainerOf).
        if (AliasingReinterpret<T, TDst>(box) is { } aliased)
            return aliased;

        // A pointer to an array read as a pointer to another array type of the same elements, `(*[3]int)(&b)`: the two C#
        // forms are not one layout, so the pointer made here holds a value of the other form over the same elements and
        // answers the source's identity (SharedArrayBox). Not one of the arms reflect.NewAt shares: a `[2]int` and a `[3]int`
        // are one C# type, and only the converter's own site knows that the two lengths agree.
        if (SharedArrayPair<T, TDst>.Applies && SharedArrayBox<TDst>.TryOver(box) is { } shared)
            return shared;

        // A variable of type unsafe.Pointer that holds the word of a map, a channel, a func or a one-pointer struct, read as
        // that type: `*(*map[K]V)(unsafe.Pointer(&word))`. unsafe.Pointer.To answers the same where the pointer is carried.
        if (UnsafePointerElement<T>.Is && GoReflect.BoxOfWordSlot(box, typeof(TDst)) is ж<TDst> held)
            return held;

        // The prefix downcast's MISS: a first-field view whose offset-0 chain reaches no box of the destination type. A
        // container on the chain that can be READ as the destination is Go's answer -- `(*Vec)(unsafe.Pointer(&p.A))` with p a
        // Point{A, B} is p read as a Vec -- so the nearest one, outward, answers, as reflect.NewAt and an interface header's
        // store answer. With none, there is no such object behind the view, and the address route below would read past the
        // header, so it panics by name.
        if (PrefixChain<T, TDst>.Value && box is IFirstFieldView)
            return (ж<TDst>?)outwardContainerOf(box, ж<TDst>.NilBox, PrefixProjection<TDst>.OfContainer) ??
                throw RuntimeErrorPanic.InvalidPrefixDowncast(GoReflect.GoTypeName(typeof(TDst)), GoReflect.GoTypeName(typeof(T)));

        // A Go slice HEADER read over a golib slice<X> — `(*slice)(unsafe.Pointer(&b))`, emitted as
        // Reinterpret<slice<X>, Δsliceᴛ>(). Not an aliasing pair (five fields and a T[] against a pointer
        // and two integers) and not pinnable, so the address route below minted a NativeBox over the
        // PINNED managed struct whose first field read back the backing array's reference AS a pointer
        // (measured 2026-09-04: a type-confused System.Byte[], a native SIGSEGV on the first dereference).
        // The header box materializes Go's (array, len, cap) from the live slice instead; see its remarks
        // for the write direction and its limits.
        if ((SliceHeaderViews.IsSliceType(typeof(T)) || SliceHeaderViews.DefinedSlice<T>.Value) && SliceHeaderBox<TDst>.Applies)
            return SliceHeaderBox<TDst>.Mint(box);

        // Its string half, `(*unsafeheader.String)(unsafe.Pointer(&s))`: Go's (Data, Len) over a @string window, which the
        // address route below refused by name. Gated on the static source type, so the JIT folds it out of every other pair.
        if (typeof(T) == typeof(@string) && StringHeaderBox<TDst>.Applies)
            return StringHeaderBox<TDst>.Mint((ж<@string>)(object)box);

        // An INTERFACE's (Type, Data) header, `(*eface)(unsafe.Pointer(&i))` (protobuf's protoreflect, reflect2): one
        // object reference here, so the address route refused it. Materialized from the live interface, and a whole store
        // commits back (InterfaceHeaderBox). Gated on the static source type, so the JIT folds it out of every value type's
        // reinterpret.
        if (!typeof(T).IsValueType && HeaderShape<TDst>.Of is { } read && read.AppliesTo(typeof(T)))
            return InterfaceHeaderBox<TDst>.Mint(box, typeof(T));

        // The other way, an interface read out of a header the program built: `*(*any)(unsafe.Pointer(&eface{t, p}))`.
        // Every reference type is one TDst to the compiler, so what stands here is in a native program for each T: it names no
        // box of T.
        if (!typeof(TDst).IsValueType && HeaderShape<T>.Of is { } built && built.AppliesTo(typeof(TDst)))
            return box is IHeaderView { Variable: ж<TDst> variable } ? variable : new InterfaceValueBox<TDst>(box, built);

        // The same two words read over a reflect.Value, whose first two words are Go's (Type, Data) too,
        // `(*iface)(unsafe.Pointer(&v)).ptr` (segmentio/encoding's json): ValueHeaderBox. The compiler answers the first question
        // for each T, so only reflect.Value's casts name that box.
        if (default(T) is IReflectValueWords && HeaderShape<TDst>.Of is { IsBare: true })
            return new ValueHeaderBox<T, TDst>(box);

        // A SLICE read through the string header's two words, `*(*str)(unsafe.Pointer(&b))` (zeebo/xxh3), and a []byte read AS
        // a string, `*(*string)(unsafe.Pointer(&b))`: Go's slice header begins with the string header, so both read the
        // slice's (data, len). Read-only views; see SliceStringHeaderBox and SliceAsStringBox (C45).
        if (SliceStringHeaderBox<T, TDst>.Applies)
            return SliceStringHeaderBox<T, TDst>.Mint(box);

        if (typeof(TDst) == typeof(@string) && SliceAsStringBox<T>.Applies)
            return (ж<TDst>)(object)SliceAsStringBox<T>.Mint(box);

        // The MIRROR: a Go slice built FROM a header — `*(*[]T)(unsafe.Pointer(&sl))` over a
        // notInHeapSlice the runtime has just filled with a NATIVE base and (len, cap), emitted as
        // Reinterpret<notInHeapSlice, slice<X>>(). The address route below would read a golib slice<X>
        // struct out of a three-word header (the same type confusion the other way round); the box
        // minted here re-bases a native-backed slice<X> over the header's address instead. Its sites
        // are the page allocator's summary levels and chunk index and a span's heap-bits window
        // (increment 7 of the runtime row, 2026-09-05); see its remarks for the two shapes it refuses.
        if (HeaderSliceBox<T, TDst>.Applies)
            return HeaderSliceBox<T, TDst>.Mint(box);

        // Every other header, `*(*string)(unsafe.Pointer(&h))` over a reflect.StringHeader or a struct the program declares:
        // the address route read the header's words as golib's own string or slice struct (HeaderValueBox).
        if (typeof(TDst).IsValueType && HeaderValueBox<TDst>.IsTarget && HeaderValueBox<TDst>.TryMint(box, typeof(T)) is { } headerValue)
            return headerValue;

        // A slice variable read as a slice of elements of another size, `*(*[]byte)(unsafe.Pointer(&runes))`. Not an alias: the
        // same words count other elements, so what the variable may hold is not what the pointer may store (SliceElementViewBox).
        if (typeof(TDst).IsValueType && SliceElementViewBox<TDst>.IsTarget && SliceElementViewBox<TDst>.TryMint(box) is { } elements)
            return elements;

        // A variable that holds a pointer's number read as the pointer, `*(**T)(unsafe.Pointer(&u))` (PointerWordViews.cs), or
        // eight bytes of a buffer that hold it. And a func read back out of a machine word, `*(*func())(unsafe.Pointer(&lparam))`,
        // the inbound half of Go's closure-through-an-lParam idiom (runtime's `callback`).
        if (NumberAsPointer<T, TDst>.Applies &&
            (PointerWordView.RootFor(box, typeof(TDst), Unsafe.SizeOf<TDst>(), readsReferences: true) ??
             (box.TryPinnedReinterpret<uintptr>() is { } words ? PointerWordView.RootFor(words, typeof(TDst), Unsafe.SizeOf<TDst>(), readsReferences: true) : null)) is { } number)
        {
            return PointerWordView.PointerTo<TDst>(number);
        }

        // A func variable read as a func of another type, `*(*func(int) uintptr)(unsafe.Pointer(&f))` (FuncViewBox).
        if (!typeof(TDst).IsValueType && FuncViewBox<TDst>.IsTarget && FuncViewBox<TDst>.TryMint(box) is { } func)
            return func;

        // Not representable as an alias, so the derived pointer has to name the source's storage by
        // ADDRESS — which is only a pointer at all while that storage is held still. Pin it for the
        // derived box's lifetime where it can be pinned (see TryPinnedReinterpret, which also says why
        // that is the array/slice-element reference and nothing else). Where it cannot, keep the
        // pre-existing raw-address behavior — never something newly wrong.
        if (box.TryPinnedReinterpret<TDst>() is { } pinned)
            return pinned;

        ж<TDst> derived = (ж<TDst>)(uintptr)box;

        // THE UNPINNABLE CLASS — remember the source, because nothing else can recover it.
        //
        // The address route's own recovery seam is the provenance record: the uintptr operator
        // calls ManagedPointerTokens.RegisterPinned, and a boundary wrapper resolves the scalar
        // back to the box (the certchain hand-own does exactly that for its opaque extra-policy
        // pointer). That seam VALIDATES ON READ — "alive AND still pinned there" — so it answers
        // MISS for a source whose storage cannot be pinned at all, which is precisely the
        // reference-bearing pointee: no m_slot, so PinnableStorage is null, so no pin, so
        // IsPinnedAt is false and Resolve returns null. Measured, with a reference-free control
        // resolving on the same run: docs/phase4/BOARD-next-validation-candidates.md, the
        // SHARE_INFO_2 entry.
        //
        // For that class the scalar is not merely unrecoverable, it is not an address a moment
        // later either — so a hand-owned wrapper handed this pointer has, today, nothing at all to
        // read. Remembering the source against the DERIVED BOX closes that with no change any
        // existing consumer can observe: the numeric value is byte for byte what it was, the box
        // kind is what it was, and only a caller that asks by name (ReinterpretSource) sees
        // anything new. It also gives the derived pointer the referent-liveness Go's own collector
        // gives a pointer obtained through unsafe.Pointer.
        //
        // NARROW BY DESTINATION, deliberately. A reference-BEARING destination is Go's
        // prefix-downcast idiom — reflect's (*structType)(unsafe.Pointer(t)) over an abi.Type,
        // which is unpinnable too and is HOT — and it neither needs nor wants this: nothing hands
        // that pointer to native code. A reference-FREE destination is the boundary idiom,
        // `(*byte)(unsafe.Pointer(&record))`, whose whole purpose is to cross into a syscall. The
        // corpus census at the time of writing is ~30 such sites, all in syscall/os/net boundary
        // code and all cold.
        if (RemembersReinterpretSource<T, TDst>.Value && box.PinnableStorage is null)
            ManagedPointerTokens.RememberReinterpretSource(derived, box);

        return derived;
    }

    private static class NumberAsPointer<T, TDst>
    {
        internal static readonly bool Applies = !RuntimeHelpers.IsReferenceOrContainsReferences<T>() && PointerWordView.WordOf(typeof(TDst)) is not null;
    }

    /// <summary>
    /// The pointer to the <typeparamref name="TDst"/> that begins with what <paramref name="box"/> names, or null:
    /// <c>(*holder)(unsafe.Pointer(&amp;h.w))</c> and <c>(*holder)(unsafe.Pointer(&amp;h.a[0]))</c> are <c>h</c>.
    /// </summary>
    /// <remarks>
    /// Asked for an array and for two kinds of struct, which the rest of the cast answers otherwise. A struct of one field is of
    /// the field's size, so the cast answered a view of the field, which reads the same memory and is not equal to h. An array's
    /// elements are in storage of their own, so the cast read a struct that begins with one out of the elements, and its other
    /// fields out of whatever comes after them; an array has no other pointer out of its first element's first field. The gate
    /// is the destination's, so the JIT folds this out of every other cast.
    /// </remarks>
    internal static ж<TDst>? HolderOf<TDst>(object box) =>
        HasHolder<TDst>.Value ? (ж<TDst>?)holderAt(box, ж<TDst>.NilBox) : null;

    /// <summary>
    /// <see cref="HolderOf{TDst}"/> for the pointer a number named, <paramref name="resolved"/>, which is asked for every struct:
    /// with no type on the other side of the cast, none of the cast's own answers for a first field is reached.
    /// </summary>
    internal static object? HolderByNumber(nuint number, object resolved, IReinterpretSource nil) =>
        IsHolder(nil.PointeeType) ? ManagedPointerTokens.ResolveWhere(number, resolved, box => holderAt(box, nil)) : null;

    /// <summary>The same for the pointer <paramref name="box"/>, whose number it is.</summary>
    internal static object? HolderByNumber(object box, IReinterpretSource nil) =>
        IsHolder(nil.PointeeType) ? holderAt(box, nil) : null;

    /// <summary>Whether a number can name a <paramref name="type"/> that begins with what another pointer names: an array or a struct.</summary>
    internal static bool IsHolder(Type type) => HolderKind.Of(type).ByNumber;

    /// <summary>Whether <typeparamref name="T"/> is a struct whose first byte is in an array with storage of its own.</summary>
    internal static bool BeginsWithArray<T>() => HasHolder<T>.BeginsWithArray;

    private static class HasHolder<T>
    {
        internal static readonly bool BeginsWithArray = HolderKind.Of(typeof(T)).BeginsWithArray;

        internal static readonly bool Value = HolderKind.Of(typeof(T)).ByCast;
    }

    private readonly record struct HolderKind(bool ByCast, bool ByNumber, bool BeginsWithArray, bool IsArray)
    {
        private static readonly ConcurrentDictionary<Type, HolderKind> s_kinds = new();

        internal static HolderKind Of(Type type) => s_kinds.GetOrAdd(type, static type =>
        {
            bool isArray = type.IsValueType && typeof(IArray).IsAssignableFrom(type) && !typeof(ISlice).IsAssignableFrom(type);
            bool isStruct = type.IsValueType && GoReflect.KindOf(type) == GoReflect.Struct;
            bool beginsWithArray = isStruct && GoReflect.StartsWithArray(type);

            return new HolderKind(beginsWithArray || isArray || isStruct && ReinterpretAliasing.FieldTypes(type).Length == 1, isArray || isStruct, beginsWithArray, isArray);
        });
    }

    // Outward from one address to the same address, until a pointer of the type asked for, which nil, its nil pointer, says. What
    // stands here and below is not generic: there would be a copy of it for each pointer type of the program.
    //
    // An array that a struct holds in its own bytes has no pointer of its named type before the cast that makes one,
    // `x.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, addr>()` for `&x.Src`. The walk would make that same cast to answer it,
    // without end.
    private static object? holderAt(object box, IReinterpretSource nil)
    {
        Type target = nil.PointeeType;
        HolderKind kind = HolderKind.Of(target);

        if (ReinterpretAliasing.UltimateRoot(box) is not IArrayPointer start || kind.IsArray && NativeDerivation.IsInlineFieldOf(start, target))
            return null;

        start = NativeDerivation.SourceAtSamePlace(start) as IArrayPointer ?? start;
        object? outermost = null;

        for (object? outer = start.StartsIn; outer is not null; outer = (outer as IArrayPointer)?.StartsIn)
        {
            if (sameType(outer, nil))
                return outer;

            outermost = outer;
        }

        // `(*[4]byte)(unsafe.Pointer(&x.f))` is a common way to read x.f's bytes, so the walks below are not for an unnamed array.
        if (outermost is null || kind.IsArray && target.IsGenericType)
            return null;

        // A promoted field's pointer names the outer struct and not the embedded one: `(*head)(unsafe.Pointer(&e.magic[0]))`.
        if (GoReflect.StartOfType(outermost, target) is { } found && sameType(found, nil))
            return found;

        // None of the type: the array itself is read as the struct, as `(*head)(unsafe.Pointer(&m[1]))` reads it for &m[1][0].
        return kind.BeginsWithArray ? outwardContainerOf(start, nil, null) : null;
    }

    private static bool sameType(object pointer, IReinterpretSource nil) =>
        pointer is IPointerBoxType { PointerBoxType: var type } && type == ((IPointerBoxType)nil).PointerBoxType;

    private static class UnsafePointerElement<T>
    {
        internal static readonly bool Is = typeof(IUnsafePointer).IsAssignableFrom(typeof(T));
    }

    /// <summary>
    /// <see cref="Reinterpret{T,TDst}"/>'s ALIASING arms, in its order, for a non-nil managed box:
    /// the result shares the source's storage or IS a box Go's cast names (the chain's root, a first-field parent,
    /// a package's projection). <c>null</c> when none applies, the prefix downcast's miss included, which the cast itself
    /// then refuses by name. One body for the cast and for the doors that must reach what it aliases.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static ж<TDst>? AliasingReinterpret<T, TDst>(ж<T> box)
    {
        // A struct out of a pointer to what it begins with, `(*holder)(unsafe.Pointer(&h.w)) == h`: HolderOf.
        if (HolderOf<TDst>(box) is { } holder)
            return holder;

        // A reinterpret OF a reinterpret view re-views the chain's ROOT, the first box in it that is not itself a reinterpret
        // view, so a chain of conversions is one view over one box: `(*T)((*U)((*V)(p)))` back to p's type is p itself, and
        // any other target the root's storage can hold is a fresh view over the root. A view over the view aliased the right
        // storage but compared unequal to a standard box or element reference it came from, and a narrowed view refused a
        // widening its root holds ("invalid prefix downcast"). When the root cannot alias as TDst, the view-over-view below
        // still aliases through the intermediate view.
        //
        // Every step is non-generic in the ROOT's type: a walk through IReinterpretView, a type test, and the root's own
        // answers through IReinterpretSource. A generic virtual method here (the former IReinterpretRoot.AliasAs<TDst>)
        // needs one body per box type times every TDst under Native AOT and stalled ILC's method-body folding
        // (GenericVirtualMethodGuardTests).
        if (box is IReinterpretView { ReinterpretRoot: not null })
        {
            object root = ReinterpretAliasing.UltimateRoot(box);

            if (root is ж<TDst> same)
                return same;

            if (root is IReinterpretSource source &&
                ReinterpretAliasing.HoldsForRoot(source, typeof(TDst), Unsafe.SizeOf<TDst>(), RuntimeHelpers.IsReferenceOrContainsReferences<TDst>()))
                return new FieldRefBox<TDst>(root, ж<TDst>.RootReinterpretRef);
        }

        if (ReinterpretAliasesStorage<T, TDst>.Value)
        {
            // Alias the SAME managed storage. Routing through ValueSlot (rather than a cached ref)
            // is what makes this GC-safe: the ref is recomputed on each access from a live object
            // reference, so a collection that moves the box is invisible here. ValueSlot also
            // composes through the field-ref and array-element reference kinds, so a reinterpret of
            // `&s.f` or `&a[i]` aliases the real storage rather than a copy.
            return new FieldRefBox<TDst>(box, ж<T>.ReinterpretRef<TDst>);
        }

        // Go's PREFIX-DOWNCAST idiom over a descriptor its owning package can PROJECT —
        // `(*SwissMapType)(unsafe.Pointer(abi.TypeOf(m)))`, emitted Reinterpret<abi.Type, SwissMapType>().
        // In Go the larger allocation is really behind the header; here a synthetic ж<abi.Type> holds
        // only the header, so aliasing is unrepresentable (ReinterpretAliasesStorage rightly refuses the
        // pair: the destination does not fit) and the address route below read past the box — the
        // order token of a reference-bearing pointee, refused on first dereference by arm 2a. The
        // owning package already builds the ONE faithful answer for that downcast (abi's cached
        // Type.MapType() projection), so the reinterpret returns that same object: `mt` from a raw
        // downcast and `t.MapType()` are then one pointer, as they are in Go. A projection that answers
        // nil (a descriptor of another kind) falls through to the routes below unchanged.
        if (PrefixProjection<T, TDst>.Project is { } project && project(box) is { } projected)
            return projected;

        // Go's PREFIX UPCAST to a type that is its first field's type BY DEFINITION -- protobuf's
        // `(*messageState)(unsafe.Pointer(m))` on every ProtoReflect(), where m's first field is a MessageState and
        // `type messageState MessageState`. In Go both name the same bytes at offset 0. Here the first field is reached as
        // the view Go's `&m.state` is (the struct's own field-box table), and that view is re-viewed as TDst, which the
        // definition makes a single-field wrapper over the field's type, so the alias holds. The view's offset-0 chain
        // leads back to the box, so the reverse cast returns it (the PrefixChain arm below). Only the definition relation
        // qualifies (DefinitionIdentity): a destination merely LAYOUT-identical to the first field keeps the routes below.
        // Gated on a static pair, so the JIT folds it out of every other reinterpret. unsafe.Pointer.To<TDst> answers the
        // same view through FirstFieldDefinitionOf, where the source's type is known only at run time.
        if (FirstFieldDefinition<T, TDst>.Field is { } firstField &&
            FirstFieldDefinitionView<TDst>(firstField, FirstFieldDefinition<T, TDst>.Fields!, box) is { } definitionView)
        {
            return definitionView;
        }

        // Go's PREFIX-DOWNCAST over a FIRST-FIELD VIEW — unique's canonMap stores every node as `&e.node` or
        // `&i.node` and casts it back, `(*entry[T])(unsafe.Pointer(n))`. In Go the larger object is behind the
        // pointer, and here it is too: the view's source is the parent box, at Go offset 0. Hand that box back
        // (walking out through nested views that each sit at offset 0), so the downcast IS the parent pointer
        // and a write through either is seen through the other. Nothing is allocated or pinned: the parent
        // already exists and keeps its own storage and lifetime. A view whose offset-0 chain reaches no box of
        // the destination type, where the destination embeds the source as its first field, has no such object
        // behind it: this answers null, and the cast panics on it by name (the address route would read past the header). A box that is
        // NOT a view keeps the routes below exactly as before (internal/abi's synthesized descriptors among them).
        // The arm is gated on the static PrefixChain pair, so the JIT folds it out of every other reinterpret.
        if (PrefixChain<T, TDst>.Value && box is IFirstFieldView view && FirstFieldParentOf<TDst>(view) is { } parent)
            return parent;

        // A pointer to a type descriptor read as a struct of the program's own that repeats Go's layout of it (DescriptorViews).
        return (ж<TDst>?)DescriptorViews.ViewOf(ReinterpretAliasing.UltimateRoot(box), ж<TDst>.NilBox);
    }

    /// <summary>
    /// The unsafe.Pointer view door's reinterpret (GoReflect.TryConvertPointer, which reflect.NewAt and an interface header's
    /// store take): what <c>(*TDst)(unsafe.Pointer(p))</c> ALIASES and nothing else -- never the address route, a header
    /// box or the prefix downcast's panic. A pair whose storage aliases keeps the whole cast, as that door always took it;
    /// a native source keeps that door's refusal of every other pair. <c>null</c> refuses.
    /// </summary>
    internal static ж<TDst>? AliasOnlyReinterpret<T, TDst>(ж<T> box)
    {
        if (ReinterpretAliasesStorage<T, TDst>.Value)
            return box.Reinterpret<T, TDst>();

        if (box is null || box.IsNilPointer || box.IsNative)
            return null;

        return AliasingReinterpret<T, TDst>(box);
    }

    /// <summary>
    /// Whether a non-representable reinterpret from <typeparamref name="T"/> to
    /// <typeparamref name="TDst"/> should REMEMBER its source box against the derived pointer.
    /// Cached per type pair.
    /// </summary>
    /// <remarks>
    /// A reference-bearing source is the class whose address the provenance record cannot serve; a
    /// reference-free destination is the class that is about to be handed to native code. Both
    /// together are the boundary idiom this exists for, and they exclude the prefix-downcast
    /// idiom — see the call site.
    /// </remarks>
    /// <summary>
    /// Go's <c>(*TDst)(p)</c> for two struct types the converter knows cannot ALIAS in C#: identical ignoring tags,
    /// but differing in the tags of a nested unnamed type held through a reference, which C# lifts to two classes.
    /// </summary>
    /// <remarks>
    /// The conversion is valid Go and most of what follows it is exact here: a nil source gives the derived type's
    /// nil, the result compares and hashes as a reinterpret view of <paramref name="box"/>, and converting it back
    /// gives <paramref name="box"/> itself. Only a read or a write through it needs Go's aliased memory, and that
    /// refuses by name (a plain "go2cs: pointer conversion" panic, never a runtime.Error) rather than copying, which is
    /// what the converter emitted before. The converter prints a warning naming the site and the two classes.
    /// </remarks>
    public static ж<TDst> ReinterpretUnaliased<T, TDst>(this ж<T>? box)
    {
        if (box is null || box.IsNilPointer)
            return ж<TDst>.NilBox;

        if (box is IReinterpretView { ReinterpretRoot: not null } && ReinterpretAliasing.UltimateRoot(box) is ж<TDst> same)
            return same;

        return new FieldRefBox<TDst>(box, ж<T>.UnaliasedRef<TDst>);
    }

    /// <summary>
    /// Go's <c>(*[][M]E)(unsafe.Pointer(&amp;s))</c> where s is a <c>[][N]E</c>: one C# type, two Go types. The elements
    /// are arrays of N with storage of their own and no view of them at M exists, so the pointer refuses every read
    /// and write by name. A nil pointer converts to nil, and a slice with no elements has none to misread.
    /// </summary>
    public static ж<T> ReinterpretOtherLengths<T>(this ж<T>? box) where T : ISlice
    {
        if (box is null || box.IsNilPointer)
            return ж<T>.NilBox;

        return box.Value is { Capacity: > 0 } ? new RefusedArrayBox<T>(box) : box;
    }

    internal static class RemembersReinterpretSource<T, TDst>
    {
        internal static readonly bool Value =
            RuntimeHelpers.IsReferenceOrContainsReferences<T>() &&
            !RuntimeHelpers.IsReferenceOrContainsReferences<TDst>();
    }

    // The parent a first-field view's offset-0 chain reaches, when one of them is a box of the destination
    // type: `&e.node` answers `e`; `&p.second.node` answers the `p.second` view, never `p`.
    private static ж<TDst>? FirstFieldParentOf<TDst>(IFirstFieldView view)
    {
        for (object? parent = view.FirstFieldParent; parent is not null; parent = (parent as IFirstFieldView)?.FirstFieldParent)
        {
            if (parent is ж<TDst> found)
                return found;
        }

        return null;
    }

    // The prefix downcast's OUTWARD step, taken on its miss: the nearest first-field container, outward, that can be read as
    // the destination, by the two arms AliasingReinterpret takes for a box -- its chain's root re-viewed, or its own storage
    // aliased. Asked through IReinterpretSource, because a container's type is known only at run time: no MakeGenericMethod,
    // which Native AOT cannot close over a value type. null when no container qualifies, and the cast then panics by name.
    // Out of line, so the cast's body carries only the call, on the branch that panicked before (I9-CAST-OUTWARD-CONTAINER,
    // COORD 2026-12-08). GoReflect.TryConvertPointer, the door reflect.NewAt and an interface header's store take, walks the
    // same chain. Of the later arms it takes the projection alone (`&t.Size_` as *abi.MapType; PrefixProjection<TDst>).
    private static object? outwardContainerOf(IArrayPointer view, IReinterpretSource nil, Func<object, object?>? project)
    {
        for (object? container = view.StartsIn; container is not null; container = (container as IArrayPointer)?.StartsIn)
        {
            object root = ReinterpretAliasing.UltimateRoot(container);

            if (sameType(root, nil))
                return root;

            if (holds(root))
                return nil.ViewOver(root);

            if (!ReferenceEquals(root, container) && holds(container))
                return nil.ViewOver(container);

            if (project?.Invoke(root) is { } projected)
                return projected;
        }

        return null;

        bool holds(object storage) => storage is IReinterpretSource source &&
            ReinterpretAliasing.HoldsForRoot(source, nil.PointeeType, nil.PointeeSize, nil.PointeeContainsReferences);
    }

    /// <summary>
    /// The walk of <see cref="PrefixChain{T, TDst}"/>, here so that it is compiled once (GenericSharedCodeTests).
    /// </summary>
    private static class PrefixChain
    {
        internal static bool Reaches(Type source, Type destination)
        {
            // A struct's first Go field is inline at offset 0; a pointer embed (a ж<X> box) is not, so the chain stops there.
            // A primitive reads back as its own single field (Int32's m_value), so a field of the type it sits in ends it too.
            Type current = destination;

            for (int depth = 0; depth < 16 && current != source && current.IsValueType; depth++)
            {
                if (GoReflect.GoFields(current) is not [var first, ..] || first.Type == current)
                    return false;

                // The first field may be the source's type BY DEFINITION too, the reverse of the FirstFieldDefinition arm:
                // `(*message)(unsafe.Pointer(ms))` where message's first field is a MessageState and ms a *messageState.
                if (first.Type == source || DefinitionIdentity.Same(first.Type, source))
                    return true;

                current = first.Type;
            }

            return false;
        }
    }

    /// <summary>
    /// Whether <typeparamref name="TDst"/> is a Go struct whose offset-0 FIRST-field chain reaches
    /// <typeparamref name="T"/>: the prefix-embed shape, <c>type entry struct { node; ... }</c>, and its nesting
    /// (<c>type pair struct { first entry; ... }</c> reaches <c>node</c> too). Only such a pair can be Go's prefix
    /// downcast, so only it pays the view check; a static readonly bool lets the tier-1 JIT drop the arm for every
    /// other pair.
    /// </summary>
    internal static class PrefixChain<T, TDst>
    {
        internal static readonly bool Value = PrefixChain.Reaches(typeof(T), typeof(TDst));
    }

    /// <summary>
    /// For a struct <typeparamref name="T"/> whose FIRST Go field has a type that is <typeparamref name="TDst"/> by
    /// DEFINITION (<see cref="DefinitionIdentity"/>), that field's Go name and the struct's field-box table; otherwise
    /// null. Exactly the pairs Go reads as a prefix upcast through a defined type, protobuf's
    /// <c>(*messageState)(unsafe.Pointer(m))</c>. The same type (no definition between them) is not such a pair.
    /// </summary>
    internal static class FirstFieldDefinition<T, TDst>
    {
        internal static readonly string? Field;

        internal static readonly IGoFieldBoxSource? Fields;

        static FirstFieldDefinition()
        {
            if (!typeof(T).IsValueType || !typeof(TDst).IsValueType || typeof(T) == typeof(TDst) || default(T) is not IGoFieldBoxSource fields)
                return;

            // A blank first field has no name the field-box table answers by (its Go name `_` repeats).
            if (GoReflect.GoFields(typeof(T)) is not [var first, ..] || first.Name == "_" || !DefinitionIdentity.Same(first.Type, typeof(TDst)))
                return;

            Field = first.Name;
            Fields = fields;
        }
    }

    // The view a prefix upcast through a defined type names: the struct box's first field (`field`, found by the struct's
    // field-box table `fields`) re-viewed as TDst, which the definition makes a single-field wrapper over the field's type,
    // so the alias holds; null where it does not. The ONE body for both doors: Reinterpret<T, TDst>, with the struct's
    // type known statically (FirstFieldDefinition), and unsafe.Pointer.To<TDst>, with it known only at run time
    // (FirstFieldDefinitionOf).
    private static ж<TDst>? FirstFieldDefinitionView<TDst>(string field, IGoFieldBoxSource fields, object box)
    {
        if (fields.FieldBox(field, box) is IReinterpretSource fieldView &&
            ReinterpretAliasing.HoldsForRoot(fieldView, typeof(TDst), Unsafe.SizeOf<TDst>(), RuntimeHelpers.IsReferenceOrContainsReferences<TDst>()))
        {
            return new FieldRefBox<TDst>(fieldView, ж<TDst>.RootReinterpretRef);
        }

        return null;
    }

    /// <summary>
    /// Go's prefix upcast through a defined type for a pointer VALUE: <c>unsafe.Pointer.To&lt;TDst&gt;</c> over a pointer
    /// that names the managed struct box <paramref name="box"/> at offset 0, protobuf's MessageStateOf,
    /// <c>(*messageState)(unsafe.Pointer(p))</c> with p a protoimpl.Pointer. The view
    /// <see cref="Reinterpret{T, TDst}"/> answers for the same pair, or null where the box's first Go field is not
    /// <typeparamref name="TDst"/> by definition.
    /// </summary>
    /// <remarks>
    /// To knows only TDst, so the struct's type is read off the box and the pair's answer is cached per type pair
    /// (<see cref="FirstFieldDefinitionByType"/>). Nothing here is a generic virtual method: under Native AOT the
    /// only instantiation is over TDst, which the To call site already closed. The test on TDst is the JIT's constant,
    /// so the To calls over a number, a byte or a word never reach the cache.
    /// </remarks>
    internal static ж<TDst>? FirstFieldDefinitionOf<TDst>(object box)
    {
        if (!typeof(TDst).IsValueType || typeof(TDst).IsPrimitive || typeof(TDst).IsEnum || box is not IReinterpretSource source ||
            FirstFieldDefinitionByType.Of(source.PointeeType, typeof(TDst)) is not { } entry)
        {
            return null;
        }

        return FirstFieldDefinitionView<TDst>(entry.Field, entry.Fields, box);
    }

    /// <summary>
    /// <see cref="FirstFieldDefinition{T, TDst}"/> keyed by the struct's and the target's run-time types, for
    /// <see cref="FirstFieldDefinitionOf{TDst}"/>. One non-generic table keyed by the pair, never a table per TDst: a
    /// static table on a generic class is a new instantiation of its whole method set for every type argument a program
    /// reaches, which Native AOT compiles under its own names (PointerBoxStaticTableTests).
    /// </summary>
    internal static class FirstFieldDefinitionByType
    {
        internal sealed record Entry(string Field, IGoFieldBoxSource Fields);

        private static readonly ConcurrentDictionary<(Type Struct, Type Dst), Entry?> s_entries = new();

        internal static Entry? Of(Type structType, Type dst) => s_entries.GetOrAdd((structType, dst), static key => Compute(key.Struct, key.Dst));

        // FirstFieldDefinition's test, read off the run-time types. The table is the struct's zero value, the source
        // GoReflect's field-box lookup takes (GoTypeOps.Uninitialized): a struct's IGoFieldBoxSource answers from the parent
        // box it is handed, never from the instance it is called on, and a zero value keeps nothing of any message alive.
        private static Entry? Compute(Type structType, Type dst)
        {
            if (!structType.IsValueType || structType == dst)
                return null;

            if (GoReflect.GoFields(structType) is not [var first, ..] || first.Name == "_" || !DefinitionIdentity.Same(first.Type, dst))
                return null;

            return GoTypeOps.Uninitialized(structType) is IGoFieldBoxSource fields ? new Entry(first.Name, fields) : null;
        }
    }

    /// <summary>
    /// Whether reinterpreting a <c>ж&lt;<typeparamref name="T"/>&gt;</c> as a
    /// <c>ж&lt;<typeparamref name="TDst"/>&gt;</c> may ALIAS the source's managed storage, rather
    /// than falling back to the raw-address route. Cached per type pair.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's rule for <c>(*TDst)(unsafe.Pointer(p))</c> is that <c>TDst</c> is no larger than
    /// <c>T</c> and the two share an equivalent memory layout. That rule cannot simply be inherited,
    /// because a go2cs surrogate's C# layout is NOT its Go layout: a Go <c>[2]byte</c> is 2 bytes but
    /// <c>array&lt;byte&gt;</c> is a single reference to a backing store, a Go <c>string</c> is 16
    /// bytes but <c>@string</c> is 8, a Go <c>[]byte</c> is 24 but <c>slice&lt;byte&gt;</c> is 32. So
    /// a reinterpret that is perfectly VALID in Go can be an oversized, reference-fabricating
    /// <c>Unsafe.As</c> here — and a fabricated managed reference is a CLR type-safety break (an
    /// access violation, or silent heap corruption on a write), which is strictly worse than the
    /// wrong-but-contained read the address route produces.
    /// </para>
    /// <para>
    /// The alias is therefore taken only where it is demonstrably safe:
    /// </para>
    /// <list type="number">
    /// <item>both pointees are VALUE types — a reference-typed pointee's slot holds an object
    /// reference, and punning one against data is exactly the fabrication case above;</item>
    /// <item>the destination FITS in the source, so the read stays inside the source's storage and
    /// never runs off the value slot into the box's own private fields; and</item>
    /// <item>either neither type contains managed references — so no reference can be fabricated
    /// whatever the field correspondence turns out to be — or the two are layout-compatible in the
    /// senses go2cs actually generates: the same type, a single-field wrapper over the other (Go's
    /// struct-embedding idiom, <c>type rtype struct { t abi.Type }</c>, and the generated named-type
    /// wrappers), or an identical recursive field-type sequence.</item>
    /// </list>
    /// <para>
    /// What this deliberately EXCLUDES is Go's prefix-downcast idiom — allocating a larger struct,
    /// handing out a pointer to its embedded header, and casting back
    /// (<c>(*structType)(unsafe.Pointer(t))</c> where <c>t</c> is a <c>*abi.Type</c>). In Go the
    /// larger allocation is really there; in the managed model a <c>ж&lt;abi.Type&gt;</c> holds only
    /// an <c>abi.Type</c>, so there is nothing behind it to downcast to. Those sites keep the address
    /// route and remain the raw-metal class recorded in
    /// <c>docs/phase4/FINDING-managed-box-uintptr-lifetime.md</c>.
    /// </para>
    /// </remarks>
    internal static class ReinterpretAliasesStorage<T, TDst>
    {
        internal static readonly bool Value = ReinterpretAliasing.Holds(
            typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>(),
            typeof(TDst), Unsafe.SizeOf<TDst>(), RuntimeHelpers.IsReferenceOrContainsReferences<TDst>());
    }

    /// <summary>
    /// Nil-safe re-alias accessor: returns a reference to the pointed-to value, or to a shared
    /// default(<typeparamref name="T"/>) slot when <paramref name="box"/> is a nil pointer
    /// (a <c>null</c> reference or a nil standard pointer).
    /// </summary>
    /// <typeparam name="T">Pointed-to type.</typeparam>
    /// <param name="box">Pointer reference, which may be <c>null</c>.</param>
    /// <returns>
    /// A <c>ref</c> to the value of <paramref name="box"/>, or to a shared default slot when it is nil.
    /// </returns>
    /// <remarks>
    /// <para>
    /// Converted code re-aliases a deref'd pointer parameter after repointing its box, e.g.
    /// <c>Ꮡp = p.next; p = ref Ꮡp.DerefOrNil();</c>, when the parameter is walked to a nil terminator
    /// (<c>for p != nil { …; p = p.next }</c>). On the final step the box becomes nil, and the plain
    /// <see cref="ж{T}.Value"/> getter would throw a nil-pointer dereference before the loop guard is
    /// re-checked. This accessor instead yields a <c>ref</c> to a throwaway default slot — never read
    /// while the box is nil (the <c>Ꮡp != nil</c> guard excludes it), so the value is harmless.
    /// </para>
    /// <para>
    /// This is <em>not</em> a substitute for a genuine dereference: reading or writing <c>*p</c> on a
    /// nil pointer (emitted as <c>~Ꮡp</c> / <c>Ꮡp.Value</c>) still panics, preserving Go semantics. Only
    /// the re-alias — which captures a reference without reading it — uses the nil-safe form. As an
    /// extension method it tolerates a <c>null</c> receiver (a nil pointer field is a <c>null</c>
    /// reference, not a nil box).
    /// </para>
    /// </remarks>
    public static ref T DerefOrNil<T>(this ж<T>? box)
    {
        if (box is null || box.IsNilStandardPointer)
            return ref NilSlot<T>.Slot;

        // ValueSlot, not Value: the nil pointer is already handled above, and a real box whose
        // reference-typed value is null has a REAL slot — the re-alias must alias that slot so a
        // subsequent write through it persists (Value's value-peeking nil check would instead panic
        // on exactly the captured-pointer-local shape this accessor exists for).
        return ref box.ValueSlot;
    }

    // Per-T shared default slot returned by ref for a nil pointer. Never read while the pointer is
    // nil (the converted loop guard excludes it), so the shared mutable storage is benign.
    private static class NilSlot<T>
    {
        public static T Slot = default!;
    }

    /// <summary>
    /// Nil-DEFERRING deref accessor: returns a reference to the pointed-to value, or a <em>null</em>
    /// reference when <paramref name="box"/> is a nil pointer — so establishing the reference never
    /// throws, and the nil-pointer panic is raised by the first read or write THROUGH it.
    /// </summary>
    /// <typeparam name="T">Pointed-to type.</typeparam>
    /// <param name="box">Pointer reference, which may be <c>null</c>.</param>
    /// <returns>
    /// A <c>ref</c> to the value of <paramref name="box"/>, or <see cref="Unsafe.NullRef{T}"/> when
    /// it is nil.
    /// </returns>
    /// <remarks>
    /// <para>
    /// This is what makes a POINTER RECEIVER behave as Go's does. Go permits calling a method through
    /// a nil <c>*T</c>: the method runs, and the panic happens only where the body actually
    /// dereferences the pointee — which is why <c>os</c>'s fifteen nil-tolerant <c>*File</c> methods
    /// return <c>ErrInvalid</c> rather than panicking (each delegates its guard to
    /// <c>f.checkValid</c>, reached through the BOX, before it ever touches a field). A method's entry
    /// alias <c>ref var f = ref Ꮡf.Value;</c> instead dereferences at ENTRY, so a nil receiver panicked
    /// before the body could run at all.
    /// </para>
    /// <para>
    /// The distinction from <see cref="DerefOrNil{T}"/> is the whole point and the two are NOT
    /// interchangeable: <c>DerefOrNil</c> hands back a shared throwaway slot, so a deref that Go says
    /// must panic instead reads <c>default(T)</c> — silently wrong, tolerable only where the converted
    /// guard provably excludes the read (the nil-terminated pointer walk it exists for). This one binds
    /// a null reference, which is legal to HOLD and faults on USE: the first field read, field write,
    /// or whole-struct copy raises <see cref="NullReferenceException"/>, which
    /// <see cref="RuntimeErrorPanic.TryAsPanic"/> maps to Go's
    /// <c>runtime error: invalid memory address or nil pointer dereference</c> — recoverable, and
    /// printed verbatim. So the panic is neither lost nor moved earlier: it lands exactly where Go's
    /// does, AFTER any side effect the body performs first.
    /// </para>
    /// <para>
    /// A non-nil box takes <see cref="ж{T}.ValueSlot"/>, not <see cref="ж{T}.Value"/>, for the reason
    /// <c>DerefOrNil</c> does: a real box whose reference-typed value is null (a heap-boxed pointer,
    /// slice, map, interface or func — <c>*(&amp;p)</c> in Go, which yields nil without dereferencing)
    /// has a REAL slot, and the alias must be that slot so a write through it persists. The nil
    /// POINTER is already handled above, so nothing that should panic reaches here.
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ref T DerefOrNull<T>(this ж<T>? box)
    {
        if (box is null || box.IsNilStandardPointer)
            return ref Unsafe.NullRef<T>();

        return ref box.ValueSlot;
    }

    /// <summary>
    /// Go's <c>&amp;*p</c>: the pointer itself, after the nil check Go's indirection makes.
    /// </summary>
    /// <typeparam name="T">Pointee type.</typeparam>
    /// <param name="p">Pointer the Go expression dereferences without reading.</param>
    /// <returns><paramref name="p"/>, the same box.</returns>
    /// <remarks>
    /// <para>
    /// The address of the variable a pointer indirection denotes is the pointer, so <c>&amp;*p</c> yields
    /// <c>p</c>; and Go still evaluates <c>*p</c>, so a nil <c>p</c> panics with
    /// <c>runtime error: invalid memory address or nil pointer dereference</c> at that expression, whether
    /// or not anything is read through the result. The converter emits this for the form, where it used to
    /// emit <c>Ꮡ(~p)</c>, a NEW box over a copy of the pointee, which lost every write through the result.
    /// </para>
    /// <para>
    /// The nil question is the dereference operator's own (<see cref="ж{T}.IsNilPointer"/>), plus the null
    /// reference, the other managed spelling of a Go nil pointer: an extension and not an instance member so
    /// that a null <c>p</c> takes Go's panic here rather than a <see cref="NullReferenceException"/> on the
    /// way in. Named as Go's compiler names the operation it lowers <c>&amp;*p</c> to (NilCheck: panics if
    /// the pointer is nil, returns it unmodified).
    /// </para>
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never), MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ж<T> nilcheck<T>(this ж<T>? p)
    {
        if (p is null || p.IsNilPointer)
            throw RuntimeErrorPanic.NilPointerDereference();

        return p;
    }

    /// <summary>
    /// Renders a pointer as a hexadecimal address token — the shape Go prints for <c>%p</c> — or
    /// <c>"&lt;nil&gt;"</c> for the nil pointer. This is what <see cref="ж{T}.ToString"/> returns;
    /// Go's own <c>%p</c>/<c>%v</c> are served by the converted <c>fmt</c> through the reflection
    /// bridge, not by this.
    /// </summary>
    /// <typeparam name="T">Pointee type.</typeparam>
    /// <param name="ptr">Pointer to render; a <c>null</c> reference reads as nil.</param>
    /// <returns>Address token in the form <c>0x…</c>, or <c>"&lt;nil&gt;"</c>.</returns>
    /// <remarks>
    /// The token is a DISPLAY value, not an address anything may act on — see the
    /// <see cref="PrintPointer(object)"/> overload it delegates to. The nil test goes through
    /// <c>ж&lt;T&gt;</c>'s <c>==</c> operator rather than a member access, which is what lets a
    /// <c>null</c> receiver (the other managed spelling of a Go nil pointer) answer
    /// <c>"&lt;nil&gt;"</c> instead of throwing.
    /// </remarks>
    public static string PrintPointer<T>(this ж<T> ptr)
    {
        if (ptr == nil)
            return "<nil>";

        // An array/slice-element reference can sit outside its backing store's valid range —
        // e.g. a pointer at the zero index of an EMPTY backing (unsafe.StringData semantics) —
        // where reading Value would throw. Display only needs an address-like token, so print
        // the backing store's identity instead of dereferencing the element.
        if (ptr.ArrayRef is var (array, index) && !array.IndexIsValid(index))
            return array.PrintPointer();

        return ptr.Value.PrintPointer();
    }

    /// <summary>
    /// Renders any managed object's current heap address as a hexadecimal token, for DISPLAY only,
    /// or <c>"&lt;nil&gt;"</c> for a null reference.
    /// </summary>
    /// <param name="instance">Object whose address to render; may be <c>null</c>.</param>
    /// <returns>Address token in the form <c>0x…</c>, or <c>"&lt;nil&gt;"</c>.</returns>
    /// <remarks>
    /// <para>
    /// This is the bottom of the pointer-printing path: the <c>ж&lt;T&gt;</c> overload above reduces a
    /// pointer to whichever object IS its storage and asks this for the token. Because the caller is
    /// a diagnostic, printing SOMETHING address-shaped is the whole requirement; nothing may treat
    /// the result as an address.
    /// </para>
    /// <para>
    /// It genuinely is not one for longer than this call: <c>__makeref</c> hands out the object
    /// reference the GC is free to move at the very next collection, so two prints of one object can
    /// legitimately differ and a printed token can name memory something else now occupies. A
    /// pointer that must stay valid is aliased (see <see cref="Reinterpret{T,TDst}"/>) or pinned,
    /// never printed and re-read.
    /// </para>
    /// <para>
    /// The <c>catch</c> is deliberately total. A display helper must not be able to fail a program:
    /// the reference-peeking trick is not defined for every object shape, and a diagnostic that
    /// throws while formatting a panic message would replace the diagnosis with its own crash.
    /// </para>
    /// </remarks>
    public static unsafe string PrintPointer(this object? instance)
    {
        if (instance is null)
            return "<nil>";

        try
        {
            // Do not attempt to use this pointer, its address is unfixed
            // and being accessed for display purposes only. The GC will
            // move this pointer location at will.
            TypedReference reference = __makeref(instance);
            nint ptr = **(nint**)&reference;
            return $"0x{ptr:x}";
        }
        catch
        {
            return "<nil>";
        }
    }
}

/// <summary>
/// A package-registered PROJECTION for Go's prefix-downcast idiom from <typeparamref name="T"/> to
/// <typeparamref name="TDst"/>: <see cref="PointerExtensions.Reinterpret{T,TDst}"/> consults it before
/// the address route, and returns its answer when it answers one.
/// </summary>
/// <remarks>
/// Only the package that owns both types knows the faithful answer (golib cannot name abi's types),
/// so the owner registers it — once, from a module initializer, before any of its descriptors can
/// exist. The projection must answer the SAME box for the same source on every call (pointer identity
/// is Go-observable) and <c>null</c> for a source it does not describe, which leaves the reinterpret
/// exactly as it was. Unregistered pairs cost one static read.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class PrefixProjection<T, TDst>
{
    public static Func<ж<T>, ж<TDst>?>? Project;
}

/// <summary>
/// The projections of <see cref="PrefixProjection{T,TDst}"/> for one destination, asked of a box whose pointee type is known
/// at run time only: the container a first field's address steps out to (<c>(*abi.MapType)(unsafe.Pointer(&amp;t.Size_))</c>).
/// The package that registers the typed projection registers this one with it; null for a box it does not describe.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class PrefixProjection<TDst>
{
    public static Func<object, ж<TDst>?>? OfContainer;
}

/// <summary>
/// A reinterpret view: the box it re-reads as another type, or null for any other view. Non-generic, so Reinterpret walks a chain
/// to its root without knowing any type in it.
/// </summary>
internal interface IReinterpretView
{
    object? ReinterpretRoot { get; }
}

/// <summary>
/// A box's answers about its own pointee, asked by Reinterpret of a chain's ROOT, whose type it does not know. Every member is
/// NON-generic: a generic method here would be a generic virtual method on every ж&lt;T&gt; (GenericVirtualMethodGuardTests).
/// </summary>
internal interface IReinterpretSource
{
    Type PointeeType { get; }

    int PointeeSize { get; }

    bool PointeeContainsReferences { get; }

    /// <summary>The pointee's storage as bytes, recomputed from the live box on each access (GC-safe, as ValueSlot is).</summary>
    ref byte RawSlot { get; }

    /// <summary>The real managed element array behind the box and the pointee's index in it, as the box's own
    /// TryGetElementStorage answers it; false for every box that is not an element of one (ReinterpretWindow).</summary>
    bool TryGetElementArray([NotNullWhen(true)] out Array? backing, out nint index);

    /// <summary><paramref name="root"/>'s own storage read as this box's pointee type (PointerWordView).</summary>
    object ViewOver(object root);
}

public abstract partial class ж<T> : IReinterpretSource
{
    Type IReinterpretSource.PointeeType => typeof(T);

    int IReinterpretSource.PointeeSize => Unsafe.SizeOf<T>();

    bool IReinterpretSource.PointeeContainsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    ref byte IReinterpretSource.RawSlot => ref Unsafe.As<T, byte>(ref ValueSlot);

    bool IReinterpretSource.TryGetElementArray([NotNullWhen(true)] out Array? backing, out nint index)
    {
        bool found = TryGetElementStorage(out T[]? typed, out index);
        backing = typed;
        return found;
    }

    object IReinterpretSource.ViewOver(object root) => new FieldRefBox<T>(root, RootReinterpretRef);

    // The accessor of a reinterpret view over a chain's ROOT (PointerExtensions.Reinterpret): the root's own storage read as T,
    // through IReinterpretSource, so it needs no type argument for the root's pointee. Static, so two such views of one root
    // compare equal, as ReinterpretRef's do.
    internal static ref T RootReinterpretRef(object source) => ref Unsafe.As<byte, T>(ref ((IReinterpretSource)source).RawSlot);
}

/// <summary>
/// The ONE definition of when a reinterpret may alias managed storage, for both callers: ReinterpretAliasesStorage&lt;T, TDst&gt;
/// (both types known) and Reinterpret of a chain's root (the root's type known only as a Type).
/// </summary>
internal static class ReinterpretAliasing
{
    private static readonly ConcurrentDictionary<(Type Root, Type Dst), bool> s_rootAliases = new();

    internal static bool Holds(Type src, int srcSize, bool srcRefs, Type dst, int dstSize, bool dstRefs) =>
        dst.IsValueType
            ? src.IsValueType ? dstSize <= srcSize && ((!srcRefs && !dstRefs) || LayoutCompatible(src, dst)) : WrapsReference(dst, src)
            : src.IsValueType && WrapsReference(src, dst);

    // A REFERENCE-typed pointee read as a single-field struct over that same reference type: `(*Pointer)(&up)` with
    // `type Pointer unsafe.Pointer`, unsafe.Pointer being a class here (NamedUnsafePointerReverseAndNil), and `(*PT)(&ip)`
    // with `type PT *int`, PT being a struct over ж<nint>. The struct's whole layout is the one object reference the source
    // slot holds, so the view aliases the slot exactly as Go's does, and the collector sees the same reference through
    // both. The MIRROR holds for the same reason: the single-field struct read as the reference it wraps, `(**int)(&pt)`,
    // and a one-field struct of one, `(**int)(&holder{p PT})`. DefinedPointerStorageReinterpret's holder and reflect NewAt
    // arms are its pin: each reds when the mirror arm answers false. Any other pair with a reference-typed side is not a layout this model can alias,
    // and keeps the routes after the alias arm, where the address route refuses it by name.
    private static bool WrapsReference(Type wrapper, Type reference) =>
        UnwrapSingleField(wrapper) == reference;

    internal static bool HoldsForRoot(IReinterpretSource root, Type dst, int dstSize, bool dstRefs) =>
        s_rootAliases.GetOrAdd((root.PointeeType, dst),
            static (key, state) => Holds(key.Root, state.root.PointeeSize, state.root.PointeeContainsReferences, key.Dst, state.dstSize, state.dstRefs),
            (root, dstSize, dstRefs));

    // Two pointee types of one underlying storage: a defined type and its underlying type (`type Enum int32`, int32), or two
    // defined over one. Two structs that only look alike are not: a **A read as a **B stays the loud native box over the token
    // (PointerTokenConversionTests, DESIGN-managed-pointer-token.md).
    internal static bool SameStorage(Type a, Type b) =>
        a.IsValueType && b.IsValueType && UnwrapSingleField(a) == UnwrapSingleField(b) && RuntimeHelpers.SizeOf(a.TypeHandle) == RuntimeHelpers.SizeOf(b.TypeHandle);

    // The type itself, or what it is a struct of one field over, at any depth.
    internal static Type SoleField(Type type) => UnwrapSingleField(type);

    // The first box of a reinterpret chain that is not itself a reinterpret view. Finite: each view's root was built before it.
    internal static object UltimateRoot(object box)
    {
        object root = box;

        while (root is IReinterpretView { ReinterpretRoot: { } next })
            root = next;

        return root;
    }

    // Layout compatibility, limited to the correspondences the converter actually generates —
    // it is never a general claim about two arbitrary C# structs.
    private static bool LayoutCompatible(Type src, Type dst, HashSet<(Type, Type)>? comparedElements = null, bool sameLength = false)
    {
        if (src == dst)
            return true;

        // Two Go fixed arrays, [n]A read as [m]B: the types do not say whether n is m, so only a field pair whose
        // declared lengths agree (SameArrayLength) brings them here as compatible.
        if (IsFixedArray(src) && IsFixedArray(dst) && !sameLength)
            return false;

        // Go's array is its elements and its string is a header: `*(*string)(unsafe.Pointer(&a))` with a [16]byte is no view of
        // the elements, though golib's two structs have the same fields.
        if (IsFixedArray(src) != IsFixedArray(dst) && HeaderValues.IsTarget(IsFixedArray(src) ? dst : src))
            return false;

        if (src.IsSZArray && dst.IsSZArray)
            return ElementsCompatible(src.GetElementType()!, dst.GetElementType()!, comparedElements ?? []);

        if (MapOf(src) is { } srcMap && MapOf(dst) is { } dstMap)
            return MapsCompatible(srcMap, dstMap, comparedElements ?? []);

        // Go's struct-embedding idiom and the generated named-type wrappers: one side is a
        // (possibly nested) single-field wrapper over the other, so the wrapped field starts at
        // offset 0 and carries the whole layout.
        Type srcShape = UnwrapSingleField(src), dstShape = UnwrapSingleField(dst);

        if (srcShape == dst || dstShape == src)
            return true;

        // A type defined over a struct (go/types' `type Term term`), or a struct of one struct, has the layout of the struct it
        // holds, which may be the other side's shape by its fields: golang.org/x/tools reads its own term as a types.Term.
        // So has a type defined over a slice: `type Names []Name` and a []string.
        if ((srcShape != src || dstShape != dst) && GoReflect.KindOf(srcShape) is var kind && kind == GoReflect.KindOf(dstShape) && (kind == GoReflect.Struct || kind == GoReflect.Slice))
            return LayoutCompatible(srcShape, dstShape, comparedElements);

        // Otherwise require the same fields in the same order, all the way down — two spellings
        // of one shape (the `(*view)(unsafe.Pointer(h))` struct-pun) — each pair at the same CLR
        // offset. The CLR lays out a reference-bearing struct automatically (object references,
        // then scalars, then struct-typed fields), so a single-field struct over a reference — a
        // defined pointer type, `type UP unsafe.Pointer`, an embedded `inner{p *int}` — is placed
        // after a scalar beside it while the bare reference it wraps is placed before it, and the
        // two declaration orders agree where the storage does not. Go's layout follows the
        // declaration, so such a pair cannot alias here: it keeps the routes after the alias arm,
        // where the dereference refuses by name (ReinterpretClrFieldOrderTests).
        Type[] srcFields = FieldTypes(src), dstFields = FieldTypes(dst);

        // No fields on either side (a class, a primitive, an empty struct) is no shape to compare, and the offsets
        // below are measured only over a value type's own fields.
        if (srcFields.Length != dstFields.Length || srcFields.Length == 0)
            return false;

        nint[] srcOffsets = ClrOffsets(src), dstOffsets = ClrOffsets(dst);

        for (int i = 0; i < srcFields.Length; i++)
        {
            if (srcOffsets[i] != dstOffsets[i])
                return false;

            bool? lengths = GoReflect.KindOf(srcFields[i]) == GoReflect.Array && GoReflect.KindOf(dstFields[i]) == GoReflect.Array
                ? SameArrayLength(src, dst, i)
                : null;

            // Asked of two fields of ONE array type as well: a [3]byte and a [4]byte field are both an array<byte>.
            if (lengths == false)
                return false;

            if (srcFields[i] != dstFields[i] && !SameBits(srcFields[i], dstFields[i]) && !LayoutCompatible(srcFields[i], dstFields[i], comparedElements, sameLength || lengths == true))
                return false;
        }

        return true;
    }

    // Two values of one size with no reference in them, an int32 and a uint32: whatever is read is some value of the type.
    private static bool SameBits(Type src, Type dst) =>
        src.IsValueType && dst.IsValueType && RuntimeHelpers.SizeOf(src.TypeHandle) == RuntimeHelpers.SizeOf(dst.TypeHandle) &&
        !NativeStructMarshal.ContainsReferences(src) && !NativeStructMarshal.ContainsReferences(dst);

    private static bool IsFixedArray(Type type) => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(array<>);

    // Whether the i-th fields (FieldTypes' order) of two structs, both Go arrays, have one length at every level, or null
    // where a declaration does not say. A defined array type (`type Key [3]byte`) is a wrapper that declares its own.
    private static bool? SameArrayLength(Type src, Type dst, int i)
    {
        nint[]? srcDims = dims(src), dstDims = dims(dst);

        return srcDims is null || dstDims is null ? null : srcDims.AsSpan().SequenceEqual(dstDims);

        [UnconditionalSuppressMessage("Trimming", "IL2070",
            Justification = "Reinterpreted Go struct surrogates are referenced by the converted code that reinterprets them.")]
        nint[]? dims(Type owner) =>
            GoReflect.KindOf(owner) == GoReflect.Array
                ? GoReflect.DeclaredArrayDims(owner)
                : GoReflect.FieldArrayDims(owner, owner.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)[i]);
    }

    // Two backing arrays, A[] read as B[]: Go's `*(*[]B)(unsafe.Pointer(&as))`, with A and B two structs of the same fields
    // (Kubernetes' conversion-gen), or a defined type and its underlying type ([]Str, []string). Go's two slices share one
    // array, so they share it here. That is sound for VALUE-TYPE elements of one size and one layout: the CLR checks an
    // array's element type only where the element is a reference, and the collector reads the array's own type, whose
    // references sit at the same offsets. An element that IS a reference ([]*A as []*B) would be an object of the wrong
    // type to every reader, so that pair keeps the routes after the alias arm and refuses by name.
    //
    // A type that holds a slice of itself (`type A struct{ Kids []A }`) meets its own pair again on the way down. Every
    // step of the comparison is a conjunction, so a pair already being compared adds nothing and answers true: any
    // difference there is still found where the pair was first met.
    private static bool ElementsCompatible(Type src, Type dst, HashSet<(Type, Type)> compared)
    {
        if (src == dst || !compared.Add((src, dst)))
            return true;

        if (!src.IsValueType || !dst.IsValueType || RuntimeHelpers.SizeOf(src.TypeHandle) != RuntimeHelpers.SizeOf(dst.TypeHandle))
            return false;

        return SameBits(src, dst) || LayoutCompatible(src, dst, compared);
    }

    // Two maps whose keys are one shape and whose elements are: Go has one table for both, and here each type has a store of
    // its own, linked to the other's (LinkedMapStores), so the slot that holds the map is all they share.
    private static bool MapsCompatible(Type src, Type dst, HashSet<(Type, Type)> compared)
    {
        if (src == dst)
            return true;

        Type[] from = src.GetGenericArguments(), to = dst.GetGenericArguments();

        if (!ElementsCompatible(from[0], to[0], compared) || !ElementsCompatible(from[1], to[1], compared))
            return false;

        LinkedMapStores.InUse = true;
        return true;
    }

    // The map a type is, or is a struct of one field over: `type ResourceList map[Name]Quantity`.
    private static Type? MapOf(Type type)
    {
        while (!IsMap(type))
        {
            if (FieldTypes(type) is not [var field])
                return null;

            type = field;
        }

        return type;
    }

    private static bool IsMap(Type type) => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(map<,>);

    private static readonly ConcurrentDictionary<Type, nint[]> s_clrOffsets = new();

    // Each instance field's managed CLR offset, in FieldTypes' order: the address TypedReference gives the field, less the
    // boxed zero's first byte, read while the box is fixed so neither can move between the two reads (GoImage.measure).
    private static nint[] ClrOffsets(Type type) => s_clrOffsets.GetOrAdd(type, static key => MeasureClrOffsets(key));

    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Reinterpreted Go struct surrogates are referenced by the converted code that reinterprets them.")]
    [UnconditionalSuppressMessage("Trimming", "IL2067",
        Justification = "A value type's zero needs no constructor: GetUninitializedObject runs none.")]
    private static unsafe nint[] MeasureClrOffsets(Type type)
    {
        FieldInfo[] fields = type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);
        nint[] offsets = new nint[fields.Length];
        object zero = RuntimeHelpers.GetUninitializedObject(type);

        fixed (byte* data = &Unsafe.As<RawBox>(zero).Data)
        {
            for (int i = 0; i < fields.Length; i++)
            {
                TypedReference reference = TypedReference.MakeTypedReference(zero, [fields[i]]);
                offsets[i] = *(nint*)&reference - (nint)data;
            }
        }

        return offsets;
    }

    // The first byte of a boxed value type's data (CoreLib's RuntimeHelpers.GetRawData): a box is its type pointer followed
    // by the value.
    private sealed class RawBox
    {
        public byte Data;
    }

    private static Type UnwrapSingleField(Type type)
    {
        // Bounded: each hop strictly descends into a field's type, and a struct cannot contain
        // itself, so the chain terminates.
        for (Type[] fields = FieldTypes(type); fields.Length == 1; fields = FieldTypes(type))
            type = fields[0];

        return type;
    }

    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Reinterpreted Go struct surrogates are referenced by the converted code that reinterprets them.")]
    internal static Type[] FieldTypes(Type type)
    {
        if (!type.IsValueType || type.IsPrimitive || type.IsEnum)
            return [];

        FieldInfo[] fields = type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);
        Type[] fieldTypes = new Type[fields.Length];

        // A layout-twin field counts as the generic struct it stores, not as its cell (GoReflect.TwinFields.cs).
        for (int i = 0; i < fields.Length; i++)
            fieldTypes[i] = GoReflect.GoFieldTypeOf(fields[i]);

        return fieldTypes;
    }
}

/// <summary>
/// Go TYPE IDENTITY of two structs' underlying types, as the converter writes defined types: <c>type d s</c> is go2cs-gen's
/// wrapper <c>[GoType("s")] struct d { s m_value; }</c>, so two types are the same struct by definition when following
/// <c>m_value</c> through such wrappers brings both to one struct (<c>type d s</c> and <c>s</c>; <c>type e d</c>; two
/// types defined over one struct). The relation the first-field reinterpret arms key on (COORD ruling, 2026-12-06):
/// never a layout comparison, so a struct that merely has the same fields is not related.
/// </summary>
internal static class DefinitionIdentity
{
    private static readonly ConcurrentDictionary<(Type, Type), bool> s_same = new();

    /// <summary>Whether <paramref name="left"/> and <paramref name="right"/> are DIFFERENT types over one struct by definition.</summary>
    internal static bool Same(Type left, Type right) =>
        left != right && left.IsValueType && right.IsValueType &&
        s_same.GetOrAdd((left, right), static key => Underlying(key.Item1) == Underlying(key.Item2));

    // The struct beneath a chain of defined-type wrappers, or the type itself. Bounded: each hop descends into a field's
    // type, and a struct cannot contain itself.
    private static Type Underlying(Type type)
    {
        for (int depth = 0; depth < 16 && DefinedOver(type) is { } next; depth++)
            type = next;

        return type;
    }

    // The type a defined-type wrapper is defined over, read exactly as GoReflect.GoFields reads it: a single private
    // m_value under a [GoType("<definition>")] that names a type (not "dyn"). The field is read by its Go name and type
    // through GoReflect's one door, so a cycle-closing named slice or chan, whose m_value is a layout twin (the cell
    // ᵂm_value), is defined over the slice or channel the cell stores, as the plain wrapper is over its field's type.
    [UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "Reinterpreted Go struct surrogates are referenced by the converted code that reinterprets them.")]
    internal static Type? DefinedOver(Type type)
    {
        if (!type.IsValueType || type.IsPrimitive || type.IsEnum)
            return null;

        FieldInfo[] fields = type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);

        return fields is [var valueField] && GoReflect.GoFieldNameOf(valueField) == "m_value" &&
               GoReflect.GoFieldTypeOf(valueField) is { IsValueType: true } valueType &&
               type.GetCustomAttributes(typeof(GoTypeAttribute), false) is [GoTypeAttribute { Definition.Length: > 0 } definition] &&
               definition.Definition != "dyn"
            ? valueType
            : null;
    }
}
