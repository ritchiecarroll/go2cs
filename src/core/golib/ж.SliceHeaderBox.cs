// ж.SliceHeaderBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Threading;
using go.golib;

namespace go;

/// <summary>
/// The SLICE-HEADER reinterpretation: <c>(*slice)(unsafe.Pointer(&amp;b))</c>, the shape Go's runtime
/// uses to read a <c>[]T</c>'s (array, len, cap) words — <c>bytesHash</c>, <c>printslice</c>,
/// <c>convTslice</c>'s nil test, the cgo callers walk — emitted as
/// <c>Ꮡb.Reinterpret&lt;slice&lt;T&gt;, Δsliceᴛ&gt;()</c>.
/// </summary>
/// <remarks>
/// <para>
/// golib's <see cref="slice{T}"/> is not layout-compatible with Go's three-word header (five fields
/// including a <c>T[]</c> reference and a native base against a pointer and two integers), so before
/// this box <see cref="PointerExtensions.Reinterpret{T, TDst}"/> took its ADDRESS route for the pair
/// and minted a <see cref="NativeBox{T}"/> over the PINNED managed struct — and the header's first
/// field then read back the <c>m_array</c> reference bits AS a pointer object: a type-confused
/// reference whose real runtime type is <c>System.Byte[]</c>, with <c>len</c>/<c>cap</c> reading
/// golib's low index and length. Measured on 2026-09-04 (Release, tiering off): array →
/// <c>System.Byte[]</c>, len 16, cap 8 where Go says 8 and 24, and the first dereference a native
/// SIGSEGV with empty stderr (the runtime row's <c>TestMapBuckets</c> signature). That was the wall in
/// front of the runtime row's twelve <c>bytesHash</c> rows, one frame BEFORE the hash stub it hid behind.
/// </para>
/// <para>
/// This box MATERIALIZES the header from the LIVE slice, anew when it changed (HeaderViewBox): <c>array</c> is the
/// element-0 box of the slice's backing at its low index wrapped by the pointer type's own
/// <c>FromBox</c> — a TRANSIENT address that RETAINS the element box (no pin, no provenance entry,
/// no finalizable holder; the consumer that matters, <c>runtime.memhash</c>, reads the retained box,
/// and a consumer that does arithmetic on the bare number gets one it refuses by name); a nil slice
/// gives a nil pointer and 0/0; an empty NON-nil slice gives a non-nil pointer at its backing, as Go;
/// <c>len</c>/<c>cap</c> are the slice's. The pointer object is re-minted only when the slice's
/// backing or low index moves, so a reassigned slice variable is followed through the box.
/// </para>
/// <para>
/// WRITES (the unsafeheader write-through seat, 2026-10-21). A <c>ref</c> cannot be intercepted, and the header's LAST
/// store (<c>hdr.Len = len(s)</c> in internal/unsafeheader's TestWriteThroughHeader) is followed by no access of the box
/// at all, so a materializing box could never observe the finished header. go2cs-gen's FieldAccessGenerator therefore
/// gives a HEADER-SHAPED struct's fields GET/SET accessors on <c>ж&lt;H&gt;</c> rather than <c>ref</c> ones, and the
/// setter calls <see cref="ж{T}.OnHeaderStore"/> after the store. Here that commits the header's words into the slice
/// variable whenever they name a slice Go could build (<see cref="OnHeaderStore"/> lists the five), so every step of a
/// field-by-field build reaches the variable in Go's order. Three limits, stated rather than hidden:
/// <list type="bullet">
/// <item>(L1) A store that bypasses the setter, through <c>&amp;hdr.Len</c> or a <c>ref</c> to the field, commits
/// nothing. The box compares each fresh materialization against what it last handed out and panics naming the class on
/// its NEXT access; a box never accessed again says nothing. A WHOLE store (<c>*hdr = h</c>) reaches the box as a
/// <c>ref</c> too, so the converter emits <see cref="HeaderStore"/> for it, which commits as the setter does.</item>
/// <item>(L2) An INCONSISTENT header (a nil Data with a non-zero Cap, Len above Cap, a Cap past the backing) is HELD: the
/// header reads back its own words, and the variable keeps its last consistent slice until a later store makes the header
/// consistent. Under a Cap past the backing alone it shows the elements, with the capacity that is there. Go shows the broken
/// words in the variable too. The runtime's addrRanges stores Cap before Data, and its writers stay hand-owned at the write
/// (<c>runtime/mranges_impl.cs</c>, re-basing over <see cref="slice{T}.OverNativeMemory(nuint, nint, nint)"/>).</item>
/// <item>(L3) A Data that names neither an array's element nor native memory (a heap box, a field, an order token), or an
/// element of another type where either type holds references, is refused by name at the store, never approximated.</item>
/// </list>
/// The header→slice direction is the mirror box, <see cref="HeaderSliceBox{T, TDst}"/>.
/// </para>
/// <para>
/// SCOPE. The source is exactly a box of a <c>slice&lt;X&gt;</c>, read through its untyped slot, so one box per header
/// type serves every slice type (2026-12-13, the slice-header view seat); <typeparamref name="TDst"/> is a
/// value type whose three instance fields are, in declaration order, a class implementing
/// <see cref="IUnsafePointer"/> (the <c>unsafe.Pointer</c> class; golib cannot name that assembly, so
/// the factory is resolved by reflection once per pair and pinned by a guard), then two <c>nint</c>s;
/// or a <c>uintptr</c> then two <c>nint</c>s, <c>reflect.SliceHeader</c>: the NUMBER shape, whose Data is the
/// element-0 box's pinned, registered address, the box kept (docs/phase4/DESIGN-sqlite-ccgo-ts.md, QW-8).
/// A header whose first field is a typed <c>ж&lt;…&gt;</c> (<c>notInHeapSlice</c>) is NOT admitted —
/// every corpus site that takes that view of a managed slice is a WRITER (the field-by-field family,
/// hand-owned; the whole-header family, unreached), so there is no reaching READ for it to serve. The STRING header
/// (<c>@string</c> → <c>stringStruct</c>, two fields) is its own box, <see cref="StringHeaderBox{TDst}"/>.
/// </para>
/// </remarks>
public abstract partial class ж<T>
{
    /// <summary>
    /// Called by go2cs-gen's generated field SETTER on a header-shaped struct (an <c>unsafe.Pointer</c> field, then one
    /// or two <c>int</c>s) after it stores the field. A header box commits the header's words to its source here; every
    /// other box has nothing to commit.
    /// </summary>
    public virtual void OnHeaderStore()
    {
    }

    /// <summary>
    /// Called through <see cref="golib.HeaderStore.Commit{T}"/> after a store of ONE field of a header the converter commits
    /// itself, an interface's. Only the interface header box tells it from a whole store.
    /// </summary>
    internal virtual void OnHeaderFieldStore() => OnHeaderStore();
}

/// <summary>
/// Keeps the element box behind a number header's <c>Data</c> alive between the read of that number and the store that
/// commits it to another header.
/// </summary>
/// <remarks>
/// <c>bh.Data = (*reflect.StringHeader)(unsafe.Pointer(s)).Data</c> passes a bare number from one header to the other.
/// Go's compiler treats that word as a pointer; here only the source header's element box names the memory, the token
/// registry holds it weakly, and the source header is dead once its Data is read, so a collection before the setter
/// commits made the number name nothing. Each number header records its element box here when it is read, and the commit
/// that settles a box releases it. The committing header's previous box stays: in <c>*a, *b = *b, *a</c> the second store
/// names it. <c>unsafe.Pointer(h.Data)</c> releases it too, since that pointer carries the box itself. A box that neither
/// settles is held, with its pinned bytes, until its goroutine ends or four more numbers wait after it. A number whose box
/// left the hold that way is remembered (<see cref="Lost"/>), and a store of it is refused by name: the value may have moved.
/// </remarks>
internal static class HeaderNumberHold
{
    // `a.Data, b.Data = c.Data, d.Data` reads the two sources and then the two targets.
    private const int Capacity = 4;

    // Oldest first, null after the last.
    [ThreadStatic]
    private static object?[]? t_held;

    // The boxes, and their pins, go with the goroutine that read them: dropped at its end, and moved with it when a
    // multiplexed goroutine parks between the read and the store and resumes on another thread.
    private static readonly bool s_heldReset = GoroutineThreadState.Register(static () =>
    {
        foreach (object? held in t_held ?? [])
            Lose(held);

        t_held = null;
    });

    private static readonly bool s_heldMounted = GoroutineThreadState.RegisterMounted(static (ref object? saved) => (saved, t_held) = (t_held, (object?[]?)saved));

    internal static void Hold(object? elementBox)
    {
        if (elementBox is null)
            return;

        object?[] held = t_held ??= new object?[Capacity];

        if (Array.IndexOf(held, elementBox) >= 0)
            return;

        int free = Array.IndexOf(held, null);

        if (free < 0)
        {
            Lose(held[0]);
            Remove(held, 0);
            free = Capacity - 1;
        }

        held[free] = elementBox;
    }

    internal static void Release(object? elementBox)
    {
        if (elementBox is not null && t_held is { } held && Array.IndexOf(held, elementBox) is >= 0 and int index)
            Remove(held, index);
    }

    private static void Remove(object?[] held, int index)
    {
        Array.Copy(held, index + 1, held, index, Capacity - index - 1);
        held[Capacity - 1] = null;
    }

    /// <summary>
    /// The held box whose array <paramref name="number"/> points into, for a Data computed from the number another header
    /// gave (<c>h2.Data = h1.Data + n</c>), and the element it names; <paramref name="misaligned"/> as
    /// <see cref="HeaderData.TryInterior(object?, nuint, nuint, out Array?, out nint, out bool)"/> reports it.
    /// </summary>
    internal static object? Around(nuint number, out Array? backing, out nint index, out bool misaligned)
    {
        foreach (object? held in t_held ?? [])
        {
            if (held is INilPointer pointer && (HeaderData.TryInterior(held, pointer.StableAddress(), number, out backing, out index, out misaligned) || misaligned))
                return held;
        }

        (backing, index, misaligned) = (null, 0, false);
        return null;
    }

    // The arrays, by the addresses they had, whose numbers a program read out of a header and no store took in time. The
    // latest one lost or refused is last; the first goes at the 257th.
    private static readonly System.Collections.Generic.List<(nuint First, nuint Last)> s_lost = new(LostCapacity);
    private const int LostCapacity = 256;
    private static volatile bool s_anyLost;

    private static void Lose(object? elementBox)
    {
        if (elementBox is not IElementRun { RunBacking: { Length: > 0 } run } element || elementBox is not INilPointer pointer ||
            pointer.StableAddress() is var number && ManagedPointerTokens.IsTaggedToken(number))
        {
            return;
        }

        nuint stride = (nuint)System.Runtime.CompilerServices.RuntimeHelpers.SizeOf(run.GetType().GetElementType()!.TypeHandle);
        nuint first = number - (nuint)element.RunIndex * stride;

        lock (s_lost)
            Remember((first, first + (nuint)run.Length * stride));
    }

    private static void Remember((nuint First, nuint Last) lost)
    {
        if (s_lost.Count == LostCapacity)
            s_lost.RemoveAt(0);

        s_lost.Add(lost);
        s_anyLost = true;
    }

    /// <summary>
    /// Whether <paramref name="number"/> is one the token registry knew and whose box is <paramref name="collected"/>, or lay
    /// in an array whose box left the hold, one of the last 256. Asked only of a number nothing resolves, which is then an
    /// address in native memory or this. Either answer is remembered: the registry says it once, and a program that
    /// recovers may store the number again.
    /// </summary>
    internal static bool Lost(nuint number, bool collected)
    {
        if (!collected && !s_anyLost)
            return false;

        lock (s_lost)
        {
            int index = s_lost.FindLastIndex(lost => lost.First <= number && number < lost.Last);

            if (index < 0 && !collected)
                return false;

            (nuint, nuint) lost = index < 0 ? (number, number + 1) : s_lost[index];

            if (index >= 0)
                s_lost.RemoveAt(index);

            Remember(lost);
            return true;
        }
    }
}

/// <summary>
/// What a slice or string header's <c>Data</c> word names, for the header boxes' commit: the inverse of the element-0
/// box their read side mints.
/// </summary>
internal static class HeaderData
{
    internal enum Kind
    {
        /// <summary>A nil pointer.</summary>
        Nil,

        /// <summary>An element of a managed array: <c>backing[index]</c>.</summary>
        Run,

        /// <summary>The zerobase, which Go gives a zero-capacity slice.</summary>
        ZeroBase,

        /// <summary>Native memory at <c>address</c>.</summary>
        Native,

        /// <summary>An address in Go's memory that no pointer keeps: the collector may have moved the value it named.</summary>
        Lost,

        /// <summary>Anything else: a heap box, a field, an element the box cannot place, an order token.</summary>
        Other
    }

    internal static Kind Resolve(object? data, out Array? backing, out nint index, out nuint address, out object? referent)
    {
        backing = null;
        index = 0;
        address = 0;
        referent = null;

        if (data is not ж<uintptr> word || word.IsNull)
            return Kind.Nil;

        // The box the pointer was minted from (FromPinnedBox, FromBox) rides along as the referent.
        return ResolveNumber(word.Value.Value, ((IUnsafePointer)data).RetainedSource, out backing, out index, out address, out referent);
    }

    /// <summary>
    /// The same answer for a header whose Data is a NUMBER (<c>reflect.StringHeader</c>, <c>reflect.SliceHeader</c>):
    /// the number goes through what the number-to-pointer conversion asks, the token registry, unless the header box
    /// itself knows the box it minted the number from (<paramref name="carried"/>). <paramref name="referent"/> is the box
    /// the answer came from, which a header that commits the word KEEPS, so the pin behind the number lives as long as
    /// the header (P3's code read, fix 2: `h2.Data = h1.Data`).
    /// </summary>
    internal static Kind ResolveNumber(nuint number, object? carried, out Array? backing, out nint index, out nuint address, out object? referent)
    {
        backing = null;
        index = 0;
        address = 0;
        referent = null;

        if (number == 0)
            return Kind.Nil;

        // The box the number was minted from when it is known; else whatever the token registry recovers for a bare
        // number, as the uintptr conversion does.
        bool collected = false;
        referent = carried ?? ManagedPointerTokens.Resolve(number, out collected);

        if (referent is null)
        {
            // A number computed from the one another header gave: an element of the array that header's box still holds.
            referent = HeaderNumberHold.Around(number, out backing, out index, out bool misaligned);

            if (referent is not null)
                return misaligned ? Kind.Other : Kind.Run;

            // One the program took itself, whose pointer is gone, or computed from one, `uintptr(unsafe.Pointer(&b[0])) + 8`:
            // the array it lies in answers, held still from now on, or nothing does. It is no address of native memory. The
            // array is asked before the numbers let go below: it may be alive and in place though its box left the hold.
            bool isGos = collected || PinnedRuns.InHeap(number);

            if (isGos && (referent = PinnedRuns.Around(number)) is not null)
            {
                backing = ((IElementRun)referent).RunBacking;
                index = ((IElementRun)referent).RunIndex;
                return ((INilPointer)referent).StableAddress() == number ? Kind.Run : Kind.Other;
            }

            if (HeaderNumberHold.Lost(number, isGos))
                return Kind.Lost;
        }

        if (referent is IElementRun { RunBacking: { } run } element)
        {
            backing = run;
            index = element.RunIndex;
            return Kind.Run;
        }

        if (referent is IGoReflectBox face)
        {
            if (face.NativeAddress != 0)
            {
                address = face.NativeAddress;
                return Kind.Native;
            }

            return face.NamesZeroBase ? Kind.ZeroBase : Kind.Other;
        }

        // A bare number nothing recovers is an address, unless it is one of golib's order tokens, which name no memory.
        if (referent is null && !ManagedPointerTokens.IsTaggedToken(number))
        {
            address = number;
            return Kind.Native;
        }

        return Kind.Other;
    }

    internal const string LostReason = "its Data is an address a Go value had, nothing kept the pointer it came from, and the value may have moved";

    /// <summary>The number <paramref name="owner"/> stands for, which <paramref name="word"/> may lie some elements from.</summary>
    internal static nuint MintNumber(object? owner, Kind kind, nuint word) =>
        owner is null ? 0 : kind == Kind.Run ? ((INilPointer)owner).StableAddress() : word;

    /// <summary>
    /// Whether the memory of <paramref name="backing"/> can be read as a slice of <paramref name="sliceType"/>, whose
    /// element type is another one. An array of references has no memory to read, and a reference no number to be read from.
    /// </summary>
    internal static bool CanViewAs(Array backing, Type sliceType) =>
        backing.GetType().GetElementType() is { } from && sliceType.GetGenericArguments()[0] is var to && from != to &&
        !NativeStructMarshal.ContainsReferences(from) && !NativeStructMarshal.ContainsReferences(to);

    /// <summary>
    /// The address of <c>backing[index]</c>, held still by <paramref name="holder"/>, a box of an element of the same array,
    /// and the bytes from there to the array's end.
    /// </summary>
    internal static bool TryAddressOf(object? holder, Array backing, nint index, out nuint address, out nuint room)
    {
        (address, room) = (0, 0);

        if (holder is not IElementRun { RunBacking: { } run } element || !ReferenceEquals(run, backing))
            return false;

        nuint start = ((INilPointer)holder).StableAddress();

        if (start == 0 || ManagedPointerTokens.IsTaggedToken(start))
            return false;

        nint stride = RuntimeHelpers.SizeOf(backing.GetType().GetElementType()!.TypeHandle);
        address = start + (nuint)((index - element.RunIndex) * stride);
        room = (nuint)((backing.Length - index) * stride);
        return true;
    }

    /// <summary>
    /// P3's code read, fix 1: a stored word INSIDE the run a header minted its number from (<c>h.Data += k</c>, the
    /// re-slice idiom) is that run's element <c>RunIndex + delta / stride</c> of the SAME managed backing: shared, and
    /// pinned by <paramref name="minted"/> while the header keeps it. The registry resolves exact keys only, so without
    /// this the word fell to <see cref="Kind.Native"/> and was read and written as native memory the collector may move.
    /// One past the end is admitted (a zero-length window). A run whose number is an order token (an element of a
    /// reference-bearing array) has no address arithmetic, and is never matched.
    /// </summary>
    internal static bool TryInterior(object? minted, nuint mintedNumber, nuint word, out Array? backing, out nint index) =>
        TryInterior(minted, mintedNumber, word, out backing, out index, out _);

    /// <summary>
    /// As above, and <paramref name="misaligned"/> reports a word INSIDE the run's bytes that is not on an element
    /// boundary (<c>Data += 1</c> over an <c>[]int32</c>): no element of the backing, and no native address either, so a
    /// header refuses it by name (P3's glance, item a) rather than reading it as native memory.
    /// </summary>
    internal static bool TryInterior(object? minted, nuint mintedNumber, nuint word, out Array? backing, out nint index, out bool misaligned)
    {
        backing = null;
        index = 0;
        misaligned = false;

        if (minted is not IElementRun { RunBacking: { } run } element || mintedNumber == 0 || word == 0 || ManagedPointerTokens.IsTaggedToken(mintedNumber))
            return false;

        Type? elementType = run.GetType().GetElementType();

        if (elementType is null)
            return false;

        int stride = System.Runtime.CompilerServices.RuntimeHelpers.SizeOf(elementType.TypeHandle);

        if (stride <= 0)
            return false;

        long delta = (long)word - (long)mintedNumber;
        long first = -(long)element.RunIndex * stride;            // the run's byte 0, relative to the minted number
        long last = ((long)run.Length - element.RunIndex) * stride; // one past its last byte

        if (delta < first || delta > last)
            return false;

        if (delta % stride != 0)
        {
            misaligned = true;
            return false;
        }

        backing = run;
        index = (nint)(element.RunIndex + delta / stride);
        return true;
    }
}

/// <summary>
/// The door the number conversion asks before it builds a slice-header view (<see cref="ж{T}.FromNumber"/>'s interior
/// step and <c>unsafe.Pointer.To</c>'s carried source): a pointer to a slice read as a pointer to a header struct, where
/// the slice is reached through a field of a struct, an interface's data word, or a pointer carried across, and not by
/// the direct conversion of a slice variable's address.
/// </summary>
/// <remarks>
/// <para>
/// reflect2 (json-iterator's reflection layer) reads every slice this way: <c>(*sliceHeader)(ptr).Data == nil</c> in
/// <c>UnsafeIsNil</c>, where <c>ptr</c> is a field's address or an interface's data word. The direct conversion,
/// <c>Reinterpret&lt;slice&lt;X&gt;, H&gt;</c>, already answered the header; these three entrances refused by name, or read the
/// managed slice struct as native memory.
/// </para>
/// <para>
/// AOT SIZE (2026-12-13). The number conversion is compiled for every pointee type a program converts to, so it must
/// not name the header box. A first cut asked a generic door gated on the pointee's size: the JIT folds that gate, but
/// Native AOT's scanner still compiled <see cref="SliceHeaderBox{TDst}"/> for every pointee, +9,983,200 B on the
/// json-iterator probe (217,296,800 to 227,280,000). So this door is not generic, as <see cref="InterfaceWordsViews"/>
/// is not. It looks the pointee type up among the header types registered through
/// <see cref="SliceHeaderViewRegistrations"/>: go2cs-gen registers each struct a package reads fields of through a
/// pointer (its <c>GoFieldAccess</c> records) whose shape is a slice header's, deferred to the first miss
/// (<see cref="GoDeferredRegistrations"/>). A header type no compilation registered keeps the answer it had: the
/// refusal, or the native read.
/// </para>
/// </remarks>
internal static class SliceHeaderViews
{
    // H -> the header box's mint over a slice box and its slice<X> type, answering a ж<H>.
    private static readonly ConcurrentDictionary<Type, Func<IGoReflectBox, Type, bool, object>> s_mints = new();

    // H -> its shape, and the interface header box's mint over an interface variable's box and its type, answering a ж<H>. The
    // shape says which interface types read as H.
    private static readonly ConcurrentDictionary<Type, (InterfaceHeaderShape Shape, Func<IGoReflectBox, Type, object> Mint)> s_interfaceMints = new();

    /// <summary>
    /// Registers the header view for <typeparamref name="H"/>, a slice header's shape or an interface header's. Idempotent;
    /// a type of any other shape is not registered.
    /// </summary>
    internal static void Register<H>()
    {
        if (HeaderShape<H>.Of is { } shape)
            s_interfaceMints.TryAdd(typeof(H), (shape, static (box, face) => InterfaceHeaderBox<H>.Mint(box, face)));

        if (SliceHeaderBox<H>.Applies)
            s_mints.TryAdd(typeof(H), static (box, sliceType, readOnly) => SliceHeaderBox<H>.MintOver(box, sliceType, readOnly));
    }

    /// <summary>
    /// The header view of the slice or interface variable <paramref name="source"/> names, as a pointer to <paramref name="target"/>; or null
    /// where the source is not a live box of a slice or an interface type, or no compilation registered the target as a header of it.
    /// </summary>
    /// <remarks>
    /// The source is tested by its POINTEE TYPE, the X of its <c>ж&lt;X&gt;</c>, never by the value its slot holds: a pointer
    /// to an interface variable holding a slice (<c>(*sliceHeader)(unsafe.Pointer(&amp;vs))</c> with <c>vs any</c>) is not a
    /// pointer to a slice, and Go reads the interface's two words there, not the slice's three: that source answers an interface
    /// header (<see cref="InterfaceHeaderBox{TDst}"/>), and no slice header. Testing the type also reads
    /// nothing out of a box that is not a slice's. A source that is an interface's data word over a slice, a copy of the
    /// slice the interface holds (<see cref="InterfaceHeaders.IsSliceDataWordCopy"/>), gets a header whose stores are refused
    /// by name.
    /// </remarks>
    internal static object? TryMint(Type target, object? source)
    {
        if (!target.IsValueType || target.IsPrimitive || target.IsEnum)
            return null;

        // The source before the registry: a slice source is the rare case, and a registry miss runs the deferred
        // registrations that can name the target.
        if (source is not IGoReflectBox { IsNilPointer: false } box || source is not INilPointer || source is not IAllocationIdentity ||
            PointeeOf(source.GetType()) is not { } sliceType)
        {
            return null;
        }

        if (sliceType == typeof(object) || sliceType.IsInterface)
        {
            return (s_interfaceMints.TryGetValue(target, out (InterfaceHeaderShape Shape, Func<IGoReflectBox, Type, object> Mint) face) ||
                    GoDeferredRegistrations.SliceHeaderViews.RunFor(target) && s_interfaceMints.TryGetValue(target, out face)) &&
                   face.Shape.AppliesTo(sliceType)
                ? face.Mint(box, sliceType)
                : null;
        }

        if (GoReflect.SliceTypeUnder(sliceType) is null)
            return null;

        return s_mints.TryGetValue(target, out Func<IGoReflectBox, Type, bool, object>? mint) ||
               GoDeferredRegistrations.SliceHeaderViews.RunFor(target) && s_mints.TryGetValue(target, out mint)
            ? mint(box, sliceType, InterfaceHeaders.IsSliceDataWordCopy(source))
            : null;
    }

    /// <summary>
    /// The interface <typeparamref name="TFace"/> that a header of the program's own names, as a pointer to it
    /// (<see cref="InterfaceValueBox{TDst}"/>), for a <paramref name="source"/> that points at one; or null where it points at
    /// no such header, or no compilation registered the header's type.
    /// </summary>
    internal static ж<TFace>? TryMintInterface<TFace>(object? source)
    {
        if (source is not IGoReflectBox { IsNilPointer: false } box || source is not INilPointer || source is not IAllocationIdentity ||
            PointeeOf(source.GetType()) is not { IsValueType: true, IsPrimitive: false, IsEnum: false } header)
        {
            return null;
        }

        if (source is IHeaderView { Variable: ж<TFace> variable })
            return variable;

        return (s_interfaceMints.TryGetValue(header, out (InterfaceHeaderShape Shape, Func<IGoReflectBox, Type, object> Mint) built) ||
                GoDeferredRegistrations.SliceHeaderViews.RunFor(header) && s_interfaceMints.TryGetValue(header, out built)) &&
               built.Shape.AppliesTo(typeof(TFace))
            ? new InterfaceValueBox<TFace>(box, built.Shape)
            : null;
    }

    // The X of a ж<X> box type, as InterfaceWordsBox and InterfaceHeaderBox read it.
    internal static Type? PointeeOf(Type box)
    {
        for (Type? type = box; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    /// <summary>
    /// A golib <c>slice&lt;X&gt;</c>; a defined slice type is <see cref="GoReflect.SliceTypeUnder"/>'s. Asked BEFORE the
    /// box's shape, here rather than on the box, so a pair whose source is not a slice never runs the box's constructor
    /// (which reads the header type's field metadata).
    /// </summary>
    internal static bool IsSliceType(Type type) => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(slice<>);

    /// <summary>Whether <typeparamref name="T"/> is a defined slice type, <c>type Tags []string</c>, whose header the box reads too.</summary>
    internal static class DefinedSlice<T>
    {
        internal static readonly bool Value = !IsSliceType(typeof(T)) && GoReflect.SliceTypeUnder(typeof(T)) is not null;
    }
}

internal sealed class SliceHeaderBox<TDst> : HeaderViewBox<TDst>, IHeaderDataCarrier, IHeaderView, IHeaderCommit
{
    // ---- the shape, resolved once per header type ----

    private static readonly FieldInfo[]? s_fields;      // [0] pointer, [1] len, [2] cap — declaration order
    private static readonly MethodInfo? s_fromBox;      // <pointer type>.FromBoxObject(object box) → pointer object

    /// <summary>
    /// Whether <typeparamref name="TDst"/> is a header shape this box serves. The SOURCE is not part of the test: it is a
    /// <c>slice&lt;X&gt;</c> box, checked before the box is asked (<see cref="SliceHeaderViews.IsSliceType"/>), so one box serves
    /// every slice type and nothing here is compiled per slice type.
    /// </summary>
    internal static readonly bool Applies;

    // Whether the header's Data is a uintptr (reflect.SliceHeader) rather than the unsafe.Pointer class.
    private static readonly bool s_dataIsNumber;

    // The header's pointer type is unsafe.Pointer, the one IUnsafePointer (no generated type implements it), in an
    // assembly golib cannot reference; its FromBoxObject is found by name. The dependency keeps that method in a
    // trimmed publish (trim stage 1, docs/PLAN-golib-full-trim.md). The trimmer reads its type name as a
    // documentation ID, so the nested type is unsafe_package.Pointer, not unsafe_package+Pointer.
    [System.Diagnostics.CodeAnalysis.DynamicDependency("FromBoxObject", "go.unsafe_package.Pointer", "go.unsafe")]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "pointerType is unsafe.Pointer, whose FromBoxObject the DynamicDependency on this constructor keeps.")]
    static SliceHeaderBox()
    {
        Type header = typeof(TDst);

        if (!header.IsValueType || header.IsPrimitive || header.IsEnum)
            return;

        // Declaration order is GoFieldMetadata's order (no metadata token under Native AOT; see there).
        FieldInfo[] fields = GoFieldMetadata.InstanceFields(header);

        if (fields.Length != 3)
            return;

        Type pointerType = fields[0].FieldType;

        // reflect.SliceHeader's Data is a NUMBER (uintptr), not the unsafe.Pointer class: the header reads the number
        // of the slice's element 0 through that element box's pin-only hold, as &b[0] does, and keeps the box so
        // unsafe.Pointer(h.Data) can carry it (docs/phase4/DESIGN-sqlite-ccgo-ts.md, QW-8; a slice's elements are Go
        // heap memory, so route (H) only).
        bool number = pointerType == typeof(uintptr);

        if (!number && (!pointerType.IsClass || !typeof(IUnsafePointer).IsAssignableFrom(pointerType)))
            return;

        if (fields[1].FieldType != typeof(nint) || fields[2].FieldType != typeof(nint))
            return;

        // The pointer type's own retaining factory for a box known only as an object:
        // `public static <Pointer> FromBoxObject(object box)` (unsafe.Pointer's untyped twin of FromBox<X>; trim stage
        // 3c-2a, so nothing here closes a generic method over the element). Resolved by name because the marker interface
        // is empty and golib cannot reference the assembly that defines the class; the contract is pinned by
        // SliceHeaderReinterpretTests. The number shape needs none.
        MethodInfo? fromBox = null;

        if (!number)
        {
            fromBox = pointerType.GetMethod("FromBoxObject", BindingFlags.Public | BindingFlags.Static, [typeof(object)]);

            if (fromBox is null || !pointerType.IsAssignableFrom(fromBox.ReturnType))
                return;
        }

        s_fields = fields;
        s_fromBox = fromBox;
        s_dataIsNumber = number;
        Applies = true;
    }

    /// <summary>
    /// The direct conversion's mint, <c>Reinterpret&lt;slice&lt;X&gt;, H&gt;</c>, after <see cref="SliceHeaderViews.IsSliceType"/>
    /// (or <see cref="SliceHeaderViews.DefinedSlice{T}"/>) and <see cref="Applies"/>.
    /// </summary>
    internal static ж<TDst> Mint<T>(ж<T> source)
    {
        return new SliceHeaderBox<TDst>(source, typeof(T), readOnly: false);
    }

    /// <summary>
    /// The number conversion's mint (<see cref="SliceHeaderViews"/>): the header over the box of a <paramref name="sliceType"/>
    /// known only as an object (a field's alias box, an interface's data box, a slice variable's own box). A
    /// <paramref name="readOnly"/> header is over an interface's data word, a copy of the slice the interface holds, and
    /// refuses every store by name.
    /// </summary>
    internal static ж<TDst> MintOver(IGoReflectBox source, Type sliceType, bool readOnly)
    {
        return new SliceHeaderBox<TDst>(source, sliceType, readOnly);
    }

    // ---- the instance ----

    private readonly IGoReflectBox m_source;   // the slice variable's box: read and written through its untyped slot
    private readonly Type? m_definedType;      // the variable's own type where it is a defined slice type, `type Tags []string`
    private readonly Type m_sliceType;         // its slice<X>, for the commit's nil slice and the refusals' names
    private readonly object m_nilSlice;        // that slice type's nil value
    private readonly bool m_readOnly;          // over an interface's data word: a copy, so a store is refused by name
    private TDst m_handedOut = default!; // what that header held when it was handed out
    private bool m_materialized;
    private object? m_pointer;          // the cached pointer object, minted for (m_pointerBacking, m_pointerLow, cap == 0); for the number shape, the element-0 box itself
    private nuint m_number;              // the number shape's Data word now
    private nuint m_mintNumber;          // the number m_pointer (an element box) was minted for, or 0
    private bool m_wordFromStore;        // m_number is a word the program STORED (kept while the slice's window is unchanged)
    private object? m_pointerBacking;
    private nint m_pointerLow = -1;
    private bool m_pointerZeroCapacity;  // a cap-0 slice names the zerobase, so cap 0 is part of the key
    private bool m_wordsGiven;           // a pointer to the variable's length or capacity was made from this header
    private bool m_held;                 // L2: the header holds inconsistent words the slice does not show
    private (object? backing, nint low, nint len, nint cap) m_over; // the slice's words when the header was built, or held

    private SliceHeaderBox(IGoReflectBox source, Type sliceType, bool readOnly)
    {
        m_source = source;
        m_sliceType = GoReflect.SliceTypeUnder(sliceType) ?? sliceType;
        m_definedType = m_sliceType == sliceType ? null : sliceType;
        m_nilSlice = GoReflect.DefaultValueOf(m_sliceType)!;
        m_readOnly = readOnly;
        AllocationCounter.Count();
    }

    // The slice variable's value, through its own face (ISlice<T>'s default members, trim stage 3c-2a): no generic method
    // is closed over the element. A variable of a defined slice type holds a wrapper around that slice.
    private IGoReflectSlice current()
    {
        object value = m_source.ReadBoxSlot()!;

        while (m_definedType is not null && value.GetType() != m_sliceType && GoReflect.TryUnwrapWrapperValue(value, out object? under))
            value = under;

        return (IGoReflectSlice)value;
    }

    private void write(object slice)
    {
        if (m_definedType is not null)
        {
            if (!GoReflect.TryConvertTo(slice, m_definedType, out object? defined) || defined is null)
                throw new PanicException($"slice header not committed: a {typeof(TDst).Name} stored over a {GoReflect.GoTypeName(m_definedType)} cannot be converted to that type");

            slice = defined;
        }

        m_source.WriteBoxSlot(slice);
    }

    IGoReflectBox IHeaderView.Variable => m_source;

    void IHeaderCommit.CommitField() => OnHeaderFieldStore();

    // &h.Len and &h.Cap name the variable's own words, so a store through them needs no commit. A header that holds words the
    // variable does not show, and one over a copy, keep a pointer to the header's own field.
    object? IHeaderView.WordAt(Delegate field)
    {
        if (m_readOnly || m_held || HeaderPending.HoldsOther(this) || FieldRefBox.FieldNameOf(field) is not { } name)
            return null;

        SliceWordBox? word = name == s_fields![1].Name ? SliceWordBox.Of(m_source, 1) : name == s_fields[2].Name ? SliceWordBox.Of(m_source, 2) : null;
        m_wordsGiven |= word is not null;
        return word;
    }

    private IGoReflectSlice nilSlice => (IGoReflectSlice)m_nilSlice;

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // NEVER an address, stated here rather than inherited from a pinnability question. The value
    // is materialized on demand, so `fixed` would hand out the address of a temporary that the
    // next Build replaces — the address route over a header box has a recorded native
    // crash behind it. This kind must stay tokenised and now says so in its own file.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The header is the slice variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    // One slice variable, one header pointer: by its box, or by the variable's order token, since the number conversion
    // mints a new alias box for a field each time it reaches it.
    public override bool Equals(ж<TDst>? other)
    {
        return other is SliceHeaderBox<TDst> header && (ReferenceEquals(header.m_source, m_source) || header.PointerOrderToken == PointerOrderToken);
    }

    public override int GetHashCode()
    {
        return PointerOrderToken.GetHashCode();
    }

    /// <inheritdoc/>
    public nuint HeaderDataWord(out object? carried)
    {
        object data = s_fields![0].GetValue(Value)!;

        if (!s_dataIsNumber)
        {
            // The unsafe.Pointer shape: its pointer object already carries its box.
            carried = (data as IUnsafePointer)?.RetainedSource;
            return data is ж<uintptr> { IsNull: false } word ? word.Value.Value : 0;
        }

        nuint number = ((uintptr)data).Value;

        // The kept box carries an exact word, and a word inside the run it pins.
        carried = number != 0 && m_pointer is not null && (number == m_mintNumber || HeaderData.TryInterior(m_pointer, m_mintNumber, number, out _, out _)) ? m_pointer : null;
        HeaderNumberHold.Release(carried);
        return number;
    }

    /// <summary>
    /// Commits the header's words to the slice variable when they name a slice Go could build, and holds them (L2) when
    /// they do not yet:
    /// <list type="bullet">
    /// <item>a nil Data with Len and Cap 0 is the nil slice;</item>
    /// <item>Data at element i of a backing <c>X[]</c> of the slice's own element type, with
    /// <c>0 &lt;= Len &lt;= Cap &lt;= len(backing) - i</c>, is that backing's <c>[i:i+Len:i+Cap]</c>, SHARING it as Go's
    /// alias does;</item>
    /// <item>Data at an element of a backing of ANOTHER element type, neither type holding a reference, is the slice over
    /// that array's memory, which the element's box holds still: it shares the array, and its Cap ends where the array
    /// does;</item>
    /// <item>the zerobase with Len and Cap 0 is an empty non-nil slice;</item>
    /// <item>a native Data is the slice over that memory (an unmanaged element type only, as
    /// <see cref="slice{T}.OverNativeMemory(nuint, nint, nint)"/> requires).</item>
    /// </list>
    /// Any other Data is refused by name (L3), and so is every store through a header over an interface's data word: that
    /// word is a copy of the slice the interface holds, so a commit would never reach the interface.
    /// </summary>
    public override void OnHeaderStore()
    {
        Stale();

        if (m_readOnly)
        {
            m_materialized = false;
            m_held = false;

            throw new PanicException($"slice header not committed: a {typeof(TDst).Name} over the data word of an interface holding a {GoReflect.GoTypeName(m_sliceType)} reads a copy of the slice the interface holds, so a store through it would never reach the interface (go2cs; the view is read only)");
        }

        object boxed = m_value!;
        object? data = s_fields![0].GetValue(boxed);
        nint len = (nint)s_fields[1].GetValue(boxed)!;
        nint cap = (nint)s_fields[2].GetValue(boxed)!;

        // A number Data resolves through the registry, or through the element box this header minted it from.
        nuint word = s_dataIsNumber ? ((uintptr)data!).Value : 0;
        object? carried = s_dataIsNumber && word != 0 && m_pointer is not null && word == m_mintNumber ? m_pointer : null;
        Array? backing;
        nint index;
        nuint address;

        HeaderData.Kind kind;
        address = 0;
        object? owner = carried;
        bool misaligned = false;

        // What the number shape keeps once the word commits, and the number that box was minted for.
        object? keep = carried;
        nuint keepMint = carried is null ? 0 : m_mintNumber;

        // Fix 1: a word inside the run this header minted from is that backing's element, managed and shared.
        if (s_dataIsNumber && carried is null && HeaderData.TryInterior(m_pointer, m_mintNumber, word, out backing, out index, out misaligned))
        {
            kind = HeaderData.Kind.Run;
            keep = m_pointer;
            keepMint = m_mintNumber;
        }
        else if (s_dataIsNumber)
        {
            // P3's glance, item a: inside the run's bytes but off an element boundary is no element and no native
            // address, so it is refused by name below.
            if (misaligned)
                throw Refusal(data!, "its Data lies inside the slice's backing but not on an element boundary");

            // Item b: the box the registry answered with owns the memory, and a native rebuild keeps it.
            kind = HeaderData.ResolveNumber(word, carried, out backing, out index, out address, out object? referent);
            owner = carried ?? referent;
            keep = owner;
            keepMint = HeaderData.MintNumber(owner, kind, word);
        }
        else
        {
            kind = HeaderData.Resolve(data, out backing, out index, out address, out owner);
        }

        // An array's address is its element 0's: the array reflect.New(reflect.ArrayOf(n, t)) made, or a whole `&arr`.
        if (kind == HeaderData.Kind.Other && owner is IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } && GoReflect.ElementType(m_sliceType) is { } elementType &&
            GoReflect.ResolveNewAtSource(owner, s_dataIsNumber ? word : ((ж<uintptr>)data!).Value.Value, elementType) is IElementRun { RunBacking: { } first } start)
        {
            kind = HeaderData.Kind.Run;
            backing = first;
            index = start.RunIndex;
        }

        bool shape = 0 <= len && len <= cap;
        object? rebuilt = null;

        switch (kind)
        {
            case HeaderData.Kind.Nil:
                if (len == 0 && cap == 0)
                    rebuilt = m_nilSlice;
                break;

            case HeaderData.Kind.Run:
                object? holder = s_dataIsNumber ? keep : (data as IUnsafePointer)?.RetainedSource;

                // Another element type, fsnotify's `sh.Data = uintptr(unsafe.Pointer(&raw.FileName))` over a []uint16 with the
                // name in a []byte: the array's memory, viewed in place and held still by the box the slice keeps.
                if (HeaderData.CanViewAs(backing!, m_sliceType) && HeaderData.TryAddressOf(holder, backing!, index, out nuint at, out nuint room))
                {
                    if (shape && (nuint)cap <= room / (nuint)RuntimeHelpers.SizeOf(m_sliceType.GetGenericArguments()[0].TypeHandle))
                        rebuilt = nilSlice.ReflectOverNativeMemory(at, len, cap, holder);
                }
                else if (shape && cap <= backing!.Length - index)
                    rebuilt = nilSlice.ReflectRebase(backing!, index, index + len, index + cap) ?? throw Refusal(data!, $"its Data names an element of a {backing.GetType().Name}");
                else if (nilSlice.ReflectRebase(backing!, 0, 0, 0) is null)
                    throw Refusal(data!, $"its Data names an element of a {backing!.GetType().Name}");
                else if (shape && len <= backing!.Length - index)
                    write(nilSlice.ReflectRebase(backing, index, index + len, backing.Length)!); // the elements are all there; the header keeps its Cap, for a Data stored after it
                break;

            case HeaderData.Kind.ZeroBase:
                if (len == 0 && cap == 0)
                    rebuilt = nilSlice.ReflectRebase(((IElementRun)nilSlice.ReflectElementZero()).RunBacking!, 0, 0, 0);
                break;

            case HeaderData.Kind.Native:
                if (shape)
                    rebuilt = nilSlice.ReflectOverNativeMemory(address, len, cap, NativeDerivation.Kept(s_dataIsNumber ? owner : data is IUnsafePointer pointer ? pointer.RetainedSource : data));
                break;

            case HeaderData.Kind.Lost:
                throw Refusal(data!, HeaderData.LostReason);

            default:
                throw Refusal(data!, "its Data names neither an element of the slice's own element type nor native memory");
        }

        if (rebuilt is null)
        {
            // L2: hold the words; the variable keeps its last consistent slice.
            HeaderPending.Hold(this);
            m_held = true;
            m_over = current().ReflectDescribe();
            m_handedOut = m_value;

            // The held Data is a stored word too, so its box is kept until the store that completes the header.
            if (s_dataIsNumber && keep is not null)
            {
                m_pointer = keep;
                m_mintNumber = keepMint;
            }

            return;
        }

        write(rebuilt);
        m_held = false;

        // The header already holds these words, and its Data object is the pointer the variable now names, so the next
        // access reuses it rather than minting another.
        (object? newBacking, nint newLow, _, nint newCap) = ((IGoReflectSlice)rebuilt).ReflectDescribe();

        // The number shape keeps the stored word, as Go's header does, with the box behind it: a header built Data first
        // (`h.Data = p; h.Len = n; h.Cap = n`) has Cap 0 after its first store, and the slice committed then has no element
        // to read the number from again.
        if (s_dataIsNumber)
        {
            HeaderNumberHold.Release(keep);
            m_number = word;
            m_pointer = keep;
            m_mintNumber = keepMint;
            m_wordFromStore = true;
        }
        else
        {
            m_pointer = data;
        }

        m_pointerBacking = newBacking;
        m_pointerLow = newLow;
        m_pointerZeroCapacity = newCap == 0;
        m_handedOut = m_value;

        // A slice with Cap 0 does not say what Data was given, so the next view of it asks this box.
        if (newCap == 0 && kind != HeaderData.Kind.Nil)
            HeaderPending.Hold(this);
        else
            HeaderPending.Release(this);
    }

    // L3. The store is dropped rather than held: the next access re-reads the variable, which the store never reached.
    private PanicException Refusal(object data, string reason)
    {
        m_materialized = false;
        Unhold();

        return new PanicException($"slice header not committed: a {typeof(TDst).Name} stored over a {GoReflect.GoTypeName(m_sliceType)} names no slice the managed runtime can build, because {reason} ({data.GetType().Name})");
    }

    // The variable's words win again. The box kept for a held number is not the variable's, so the next read mints one.
    private void Unhold()
    {
        if (m_held && s_dataIsNumber)
        {
            m_pointer = null;
            m_wordFromStore = false;
        }

        m_held = false;
        HeaderPending.Release(this);
    }

    // The words another view of the same variable was given and the variable does not show (HeaderPending).
    private void TakeOver(SliceHeaderBox<TDst> box)
    {
        (m_value, m_handedOut, m_materialized) = (box.m_value, box.m_handedOut, box.m_materialized);
        (m_pointer, m_number, m_mintNumber, m_wordFromStore) = (box.m_pointer, box.m_number, box.m_mintNumber, box.m_wordFromStore);
        (m_pointerBacking, m_pointerLow, m_pointerZeroCapacity) = (box.m_pointerBacking, box.m_pointerLow, box.m_pointerZeroCapacity);
        (m_held, m_over) = (box.m_held, box.m_over);

        // The other view starts again from the variable, or takes the words back.
        (box.m_pointer, box.m_pointerLow, box.m_wordFromStore, box.m_held, box.m_materialized) = (null, -1, false, false, false);
        box.Stale();
    }

    private void RefuseLostStore()
    {
        if (m_materialized && !EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut))
            throw new PanicException($"slice header written through a reinterpretation: a {typeof(TDst).Name} built over a {GoReflect.GoTypeName(m_sliceType)} was assigned through the header without its generated setter, so the write landed on a detached copy and was never committed to the managed slice (a store through &hdr.field or a ref to the field; see SliceHeaderBox, limit L1)");
    }

    protected override bool IsCurrent() =>
        current().ReflectDescribe() == m_over && (m_readOnly || !HeaderPending.HoldsOther(this)) && EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut);

    protected override void HandedOut()
    {
        if (s_dataIsNumber && !m_held)
            HeaderNumberHold.Hold(m_pointer);
    }

    protected override void Build()
    {
        RefuseLostStore();

        if (!m_readOnly && HeaderPending.Take(this) is { } earlier)
        {
            TakeOver(earlier);
            RefuseLostStore();
        }

        IGoReflectSlice slice = current();
        (object? backing, nint low, nint len, nint cap) = slice.ReflectDescribe();

        // A held header shows its own words until the variable moves under it: then the variable's words win, as a
        // direct assignment to a Go slice overwrites its header.
        if (m_held)
        {
            if ((backing, low, len, cap) == m_over)
                return;

            // A store through &h.Len, or an assignment to the variable? The first would complete the header, the second drop it.
            if (m_wordsGiven && ReferenceEquals(backing, m_over.backing) && low == m_over.low)
            {
                Unhold();
                throw new PanicException($"slice header not committed: a {typeof(TDst).Name} over a {GoReflect.GoTypeName(m_sliceType)} was half stored through the header and half through a pointer to its length or capacity (store all three words one way)");
            }

            Unhold();
        }

        if (m_pointer is null && !m_wordFromStore || !ReferenceEquals(backing, m_pointerBacking) || low != m_pointerLow || (cap == 0) != m_pointerZeroCapacity)
        {
            object? elementZero = backing is null ? null : slice.ReflectElementZero();

            if (s_dataIsNumber)
            {
                // The element box's own uintptr answer: pinned where the storage is pinnable, registered either way. The
                // box is kept, so the pin lives while this header does, and FromHeaderData can carry it.
                m_pointer = elementZero;
                m_number = elementZero is null ? 0 : ((INilPointer)elementZero).StableAddress();
                m_mintNumber = m_number;
                m_wordFromStore = false;
            }
            else
            {
                m_pointer = s_fromBox!.Invoke(null, [elementZero]);
            }

            m_pointerBacking = backing;
            m_pointerLow = low;
            m_pointerZeroCapacity = cap == 0;
            HeaderPending.Release(this);
        }

        object boxed = default(TDst)!;
        s_fields![0].SetValue(boxed, s_dataIsNumber ? (uintptr)m_number : m_pointer);
        s_fields[1].SetValue(boxed, len);
        s_fields[2].SetValue(boxed, cap);

        m_value = (TDst)boxed;
        m_handedOut = m_value;
        m_materialized = true;
        m_over = (backing, low, len, cap);
    }
}

/// <summary>
/// Keeps the header boxes whose words the variable does not show yet, so that the next store through ANOTHER view of the
/// same variable starts from them.
/// </summary>
/// <remarks>
/// <c>(*reflect.StringHeader)(unsafe.Pointer(&amp;s)).Data = d</c> and then <c>.Len = n</c> make two views. Go's stores go
/// to one header in memory; here each view is its own box, and between the two stores the words are the first box's alone:
/// they are held (limit L2), or the variable is an empty slice or string, whose window does not say what Data was given.
/// Such a box is recorded here, and the next view of the variable takes its words over (<see cref="Take{TBox}"/>). A
/// goroutine keeps the last sixteen, until the header is complete, the variable is assigned, or the goroutine ends.
/// </remarks>
internal static class HeaderPending
{
    private sealed class Ring
    {
        public readonly object?[] Boxes = new object?[16];
        public int Next;
    }

    [ThreadStatic]
    private static Ring? t_pending;

    // The boxes, and their pins, go with the goroutine that stored through them: dropped at its end, and moved with it
    // when a multiplexed goroutine parks between the two stores and resumes on another thread.
    private static readonly bool s_pendingReset = GoroutineThreadState.Register(static () => t_pending = null);
    private static readonly bool s_pendingMounted = GoroutineThreadState.RegisterMounted(static (ref object? saved) => (saved, t_pending) = (t_pending, (Ring?)saved));

    internal static void Hold(object box)
    {
        Ring ring = t_pending ??= new Ring();

        if (IndexOf(ring, box) >= 0)
            return;

        ring.Boxes[ring.Next] = box;
        ring.Next = (ring.Next + 1) % ring.Boxes.Length;
    }

    internal static void Release(object box)
    {
        if (t_pending is { } ring && IndexOf(ring, box) is >= 0 and int index)
            ring.Boxes[index] = null;
    }

    /// <summary>
    /// The recorded box of the variable <paramref name="view"/> is a view of, if it is another box than
    /// <paramref name="view"/>, which is recorded in its place; otherwise null.
    /// </summary>
    internal static TBox? Take<TBox>(TBox view) where TBox : class
    {
        if (t_pending is not { } ring)
            return null;

        for (int i = 0; i < ring.Boxes.Length; i++)
        {
            // Two header boxes are equal when they view one variable, as Go's pointers are.
            if (ring.Boxes[i] is not TBox box || ReferenceEquals(box, view) || !box.Equals(view))
                continue;

            ring.Boxes[i] = view;
            return box;
        }

        return null;
    }

    /// <summary>Whether another view of the variable <paramref name="view"/> is a view of holds words the variable does not show.</summary>
    // Every read of a header asks this, so it makes no closure.
    internal static bool HoldsOther<TBox>(TBox view) where TBox : class
    {
        if (t_pending is not { } ring)
            return false;

        foreach (object? held in ring.Boxes)
        {
            if (held is TBox box && !ReferenceEquals(box, view) && box.Equals(view))
                return true;
        }

        return false;
    }

    // By reference: a box's own Equals answers for the variable, and two views of one variable are two boxes here.
    private static int IndexOf(Ring ring, object box)
    {
        for (int i = 0; i < ring.Boxes.Length; i++)
        {
            if (ReferenceEquals(ring.Boxes[i], box))
                return i;
        }

        return -1;
    }
}
