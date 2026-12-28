// slice.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - NextSliceCap: DERIVED FROM src/runtime/slice.go, Go 1.26.11, func nextslicecap. Statement by statement.
// - slice<T> and the rest of the file: original go2cs code.

// ReSharper disable CheckNamespace
// ReSharper disable UnusedMember.Global
// ReSharper disable UnusedMemberInSuper.Global
// ReSharper disable InconsistentNaming

using System;
using System.Collections;
using System.Collections.Generic;
using System.Linq;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// The BACKING STORE of a slice, reachable without knowing its element type.
//
// `IArray.Source` cannot serve this purpose: it materializes a DETACHED COPY (see slice<T>.Source),
// so it answers a fresh object on every read and is useless as an identity. This interface answers
// the real array — the identity two slices share when one is a reslice of the other — and exists
// for exactly one consumer: GoReflect's element-dimension side table, which records an element
// array's LENGTH at the site that still knows it statically, because a slice with no elements
// cannot be asked for it afterwards. It is internal: nothing outside golib may take the backing.
internal interface ISliceBacking
{
    Array? Backing { get; }
}

[EditorBrowsable(EditorBrowsableState.Never)] public interface ISlice : IArray
{
    /// <summary>
    /// Gets a flag indicating whether this slice is the NIL slice — structurally, the same question
    /// <c>slice&lt;T&gt;.operator ==(slice&lt;T&gt;, NilType)</c> answers.
    /// </summary>
    /// <remarks>
    /// Exists because a C# TYPE PARAMETER can use no user-defined operator. A generic Go body that
    /// tests <c>s == nil</c> through a constrained type parameter (<c>slices.Clone[S ~[]E]</c> at
    /// go1.24) has no <c>operator ==</c> to bind, so the converter emits this member instead — and
    /// ONLY for a type-parameter operand; every concrete site keeps the operator it already uses.
    ///
    /// It is a BOOL on purpose. <see cref="ISliceBacking"/> answers the same question exactly and is
    /// internal by design ("nothing outside golib may take the backing"), so the nil question is
    /// surfaced without surfacing the array. Neither of the two members that LOOK like they already
    /// answer it does: <see cref="IArray.Source"/> materializes a detached COPY (allocating, and
    /// empty rather than null for a nil slice), and <c>Equals</c> is structural CONTENT equality
    /// where <c>operator ==</c> is header identity — an empty non-nil slice is the case that
    /// separates them, and it must read false here.
    /// </remarks>
    bool IsNil { get; }

    nint Low { get; }

    nint High { get; }

    nint Capacity { get; }

    nint Available { get; }

    ISlice? Append(object[] elems);
}

[EditorBrowsable(EditorBrowsableState.Never)] public partial interface ISlice<T> : IArray<T>, ISlice, IGoReflectSlice
{
    // The slice's spread as a variadic pack carrying the slice (Go's f(s...) hands f the slice itself). It hides
    // IArray<T>'s Span spread, so a spread reached through a constraint (`func F[S ~[]E, E any](s S) { g(s...) }`)
    // carries the header too.
    new variadic<T> ꓸꓸꓸ { get; }

    ISlice<T> Append(params T[] elems);

    new ISlice<T> this[Range range] { get; }

    ISlice<T> Slice(int start, int length);

    ISlice<T> Slice(nint start, nint length);

    // reflect.Value.Grow's body (trim stage 3a; see IGoReflectSlice), compiled for every slice type the program has.
    // Returns this same value when its spare capacity already suffices: Go reallocates only past the capacity, and an
    // early reallocation would detach a caller still holding the old backing store.
    object IGoReflectSlice.ReflectGrow(nint extra)
    {
        slice<T> s = this is slice<T> raw ? raw : new slice<T>(this);
        nint length = s.Length;

        if (length + extra <= s.Capacity)
            return this;

        // Go's Value.Grow reaches growslice here (reflect_growslice asks for the old length plus extra), so the
        // capacity is append's own, and the malloc is charged as growslice's is.
        // An unnamed array element is sized by value: an element of the slice, else the length the slice
        // recorded at its creation (a slice that has neither grows unrounded, and is recorded as such).
        nint[]? elemDims = null;

        if (GoGrowthFacts<T>.SizedByValue)
            elemDims = length > 0 ? GoGrowthFacts<T>.ValueDims(s[0]) : GoReflect.SliceElemArrayDims(s);

        nint capacity = slice<T>.GrowCapacity(s, length + extra, elemDims);
        T[] backing = AllocationCounter.NewArray<T>(capacity);

        // Block copy, not an element loop: encoding/gob's decUint8Slice grows buffers past internal/saferio's 10 MiB
        // chunk, where a per-element ref indexer walk is orders of magnitude slower than the memmove a Span copy is. An
        // element that owns array storage is then copied on its own (GoElementCopy.CloneInto), so the old backing and the
        // new one share no inner array.
        GoElementCopy.CloneInto<T>(s.ToSpan(), backing.AsSpan(0, (int)length));

        // The new tail is Go's zero value of the element, which for an unnamed array is an array OF ITS LENGTH:
        // default(array<E>) has length 0, and SetLen or extendSlice exposes the tail. encoding/gob's decodeArrayHelper
        // grows, SetLens to the capacity and decodes into Index(i), where a [4]int32 element of length 0 decodes nothing
        // and its own growth path panics on an unaddressable Set (slice-array-addr-dims M3, 2026-12-07). The grown slice
        // keeps the record too, for a slice grown from empty, which has no element to observe.
        if (elemDims is { Length: > 0 })
        {
            for (nint i = length; i < capacity; i++)
                backing[i] = (T)GoReflect.MakeSizedArray(typeof(T), elemDims, 0);

            return GoReflect.WithElemDims(new slice<T>(backing, 0, length), elemDims);
        }

        return new slice<T>(backing, 0, length);
    }

    // The []byte aliasing this slice's storage (GoReflect.TryByteSliceView; trim stage 3c-1), or null when the element is
    // not one byte under another Go name: GoReflect.ByteAliasableElement is the whole safety argument for the alias.
    slice<byte>? IGoReflectSlice.ReflectByteView()
    {
        if (!GoReflect.ByteAliasableElement<T>.Value)
            return null;

        // A defined SLICE type over a defined byte element reaches its window through the shared-backing view ctor.
        slice<T> source = this is slice<T> raw ? raw : new slice<T>(this);

        return slice<byte>.AliasOfElement(in source);
    }

    // Go's (*[N]T)(s) (GoReflect.AliasSliceAsArrayPointer; trim stage 3c-1): an array<T> of length N over this slice's
    // backing store.
    // The record behind reflect.MakeSlice (IGoReflectSlice.ReflectWithElemDims). A raw slice records through
    // GoReflect.WithElemDims, which substitutes a fresh backing for the shared empty one, so the answer can be a NEW slice.
    // A named wrapper SHARES its inner slice<T>'s backing, and SliceElemArrayDims reads a wrapper's record through that
    // inner slice, so the record goes on the shared backing and the wrapper itself is answered. An empty wrapper over the
    // shared empty backing cannot take a record without being rebuilt: WithElemDims then records on a substitute nothing
    // holds, and that wrapper stays unrecorded, as before.
    object IGoReflectSlice.ReflectWithElemDims(nint[] dims)
    {
        if (this is slice<T> raw)
            return GoReflect.WithElemDims(raw, dims);

        GoReflect.WithElemDims(new slice<T>(this), dims);
        return this;
    }

    object IGoReflectSlice.ReflectAliasAsArray(nint length) => array<T>.Alias(this is slice<T> raw ? raw : new slice<T>(this), length);

    // reflect.Value.SetBytes's re-spelling (GoReflect.TryByteSliceAs; trim stage 3c-2a): `bytes` as a slice of this slice
    // type's element, ALIASING the same storage, or null when the element is not one byte under another Go name. Reached
    // through a zero value of the destination slice type, so it reads nothing of this value.
    object? IGoReflectSlice.ReflectByteSliceAs(slice<byte> bytes)
    {
        if (typeof(T) == typeof(byte))
            return bytes;

        if (!GoReflect.ByteAliasableElement<T>.Value)
            return null;

        return slice<T>.AliasOfElement(in bytes);
    }

    // The slice-header box's identity words for this slice (SliceHeaderBox.Describe; trim stage 3c-2a): backing array
    // (null for a nil slice), low, len, cap, without allocating.
    (object? backing, nint low, nint len, nint cap) IGoReflectSlice.ReflectDescribe()
    {
        slice<T> source = this is slice<T> raw ? raw : new slice<T>(this);
        return (source.m_array, source.Low, source.Length, source.Capacity);
    }

    // The slice-header box's array word (SliceHeaderBox.ElementZero; trim stage 3c-2a): the element-0 box at the low index,
    // or, for a zero-capacity slice that names no element, the per-element-type zerobase element (see there).
    object IGoReflectSlice.ReflectElementZero()
    {
        // A defined slice type is a struct around the slice.
        slice<T> s = this is slice<T> raw ? raw : new slice<T>(this);

        return s.Capacity == 0 ? GoZeroCapacityElement<T>.Element : new ElemRefBox<T>(s, 0);
    }

    // The header-slice box's rebuild (HeaderSliceBox.Rebase; trim stage 3c-2a): a slice of this slice type's element over
    // native memory, through golib's single creation door. Reached through a zero value of the slice type.
    object IGoReflectSlice.ReflectOverNativeMemory(nuint address, nint len, nint cap, object? root) =>
        slice<T>.OverNativeMemory(address, len, cap, NativeSliceAnchors<T>.For(root));

    // The member as go.lib 1.26.10.3 published it. It stays so the published surface loses nothing (the binary-compat
    // guard's CP0002). It answers as it always did, with no root; golib's own callers pass the root to the member above.
    object IGoReflectSlice.ReflectOverNativeMemory(nuint address, nint len, nint cap) =>
        ((IGoReflectSlice)this).ReflectOverNativeMemory(address, len, cap, root: null);

    // The slice-header box's commit (SliceHeaderBox.OnHeaderStore): a slice of this slice type's element over
    // backing[low:high:max], SHARING the backing, or null when the backing is not exactly this element's array. Exactly,
    // because array covariance would admit a string[] as an object[]. Reached through a zero value of the slice type.
    object? IGoReflectSlice.ReflectRebase(Array backing, nint low, nint high, nint max) =>
        backing.GetType() == typeof(T[]) ? (object)new slice<T>((T[])backing, low, high, max) : null;
}

/// <summary>
/// reflect's object-form operations on a slice value (<c>GoReflect.GrowSlice</c>, <c>TryByteSliceView</c>,
/// <c>AliasSliceAsArrayPointer</c>), implemented once, generically, by <see cref="ISlice{T}"/>'s default members (trim
/// stages 3a and 3c-1; see <see cref="IGoReflectSequence"/>).
/// </summary>
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public partial interface IGoReflectSlice
{
    /// <summary>A slice with room for <paramref name="extra"/> more elements past its length; this value when it has it.</summary>
    object ReflectGrow(nint extra);

    /// <summary>The <c>[]byte</c> aliasing this slice's storage, or null when its element is not a one-byte Go type.</summary>
    slice<byte>? ReflectByteView();

    /// <summary>An array of length <paramref name="length"/> aliasing this slice's backing store.</summary>
    object ReflectAliasAsArray(nint length);

    /// <summary><paramref name="bytes"/> as a slice of this slice type's element, aliasing them; null when the element is not one byte.</summary>
    object? ReflectByteSliceAs(slice<byte> bytes);

    /// <summary>This slice's identity words: backing array (null for nil), low, len, cap.</summary>
    (object? backing, nint low, nint len, nint cap) ReflectDescribe();

    /// <summary>The element-0 box at this slice's low index, or the zerobase element for a zero-capacity slice.</summary>
    object ReflectElementZero();

    /// <summary>A slice of this slice type's element over <paramref name="len"/>/<paramref name="cap"/> elements of native memory.</summary>
    object ReflectOverNativeMemory(nuint address, nint len, nint cap);

    /// <summary>The same slice, keeping <paramref name="root"/> alive for as long as the slice is.</summary>
    // `root` is the box whose storage the address names, as NativeDerivation.Kept answers it: the slice keeps it alive
    // (cgo Phase 3 increment 3.1's second review, DESIGN-interior-pointer-root 4.5). Null is C memory alone.
    //
    // A second member with a default body, not a fourth parameter on the first: go.lib 1.26.10.3 published the
    // three-argument member, and a parameter added to it, optional or not, is a different signature to every compiled
    // caller and implementer (the guard read CP0002 and CP0006 on exactly that). The default is what an implementer
    // compiled before this member existed did: it keeps nothing. ISlice<T> implements both.
    object ReflectOverNativeMemory(nuint address, nint len, nint cap, object? root) => ReflectOverNativeMemory(address, len, cap);

    /// <summary>A slice of this slice type's element over <paramref name="backing"/>[low:high:max], sharing it; null when the backing is not this element's array.</summary>
    object? ReflectRebase(Array backing, nint low, nint high, nint max);

    /// <summary>This slice with its element array dims recorded (<c>GoReflect.WithElemDims</c>); this value where no record can be made.</summary>
    // reflect.MakeSlice's record of the element length its type carries (slice-array-addr-dims M3, 2026-12-07), so a slice
    // made with no element in hand still answers TypeOf(s).Elem().Len(). A member with a default body, as
    // ReflectOverNativeMemory's four-argument form: a published go.lib carries this interface without it, and the default is
    // what an implementer compiled before it existed does: it records nothing. ISlice<T> implements it.
    object ReflectWithElemDims(nint[] dims) => this;
}

// A ref struct option exists for slices that would be restricted to stack-only usage, however, this prevents
// struct from being boxed and/or stored on the heap. The issue with that is that the struct is not allowed to
// be stored in a field of another non-ref struct or an array, or boxed. This is a problem for slices since they
// are often stored in arrays or other structures in Go code. The ref struct option is not used for the standard
// slice here for this reason. In order to make use of a ref struct option, stack-to-heap escape analysis would
// need to determine if the struct is stored in a field of another struct or array, or boxed, and then disallow
// the ref struct option. The Go based go2cs converter already detects heap escapes, so this could be a viable
// option in the future, at least for slices that are private and used with internal package functions only.

[Serializable]
[System.Diagnostics.DebuggerDisplay("len = {Length}, cap = {Capacity}")]
[System.Diagnostics.DebuggerTypeProxy(typeof(slice<>.DebugView))]
[CollectionBuilder(typeof(SliceBuilder), nameof(SliceBuilder.Create))]
public readonly partial struct slice<T> : ISlice<T>, IList<T>, IReadOnlyList<T>, IEquatable<ISlice>, IEquatable<IArray>, ISupportMake<slice<T>>, ISliceWrap<slice<T>, T>, IByteSeq<slice<T>, T>, ISliceBacking
{
    // The debugger's view (DebuggerTypeProxy): Go's len and cap, and the elements of the len window --
    // never the backing array around it. Built only when a debugger expands a slice.
    internal sealed class DebugView(slice<T> value)
    {
        public nint Length => value.Length;

        public nint Capacity => value.Capacity;

        [System.Diagnostics.DebuggerBrowsable(System.Diagnostics.DebuggerBrowsableState.RootHidden)]
        public T[] Items => value.ToSpan().ToArray();
    }

    // The real backing store, answered WITHOUT copying — `Source` materializes a detached copy and
    // so cannot serve as an identity. Explicitly implemented and internal: this adds no public
    // surface, and its only consumer is GoReflect's element-dimension side table.
    Array? ISliceBacking.Backing => m_array;

    /// <summary>Gets a flag indicating whether this is the NIL slice.</summary>
    /// <remarks>
    /// The SAME condition <c>operator ==(slice&lt;T&gt;, NilType)</c> tests, written once here and
    /// deferred to by that operator, so the two can never disagree about what nil means.
    /// </remarks>
    public bool IsNil => m_array is null;

    internal readonly T[] m_array;
    private readonly nint m_low;
    private readonly nint m_length;
    private readonly nint m_capacity; // cap(s), relative to m_low — can end before the backing array does

    // The NATIVE backing (DESIGN-native-backed-slice.md, ratified 2026-08-22): 0 = managed (every
    // path that existed before), else the base address of native memory this slice ALIASES — the
    // ж<T> dual-mode precedent applied to the slice header. m_low/m_length/m_capacity keep their
    // exact meanings as ELEMENT offsets against the base; m_array stays a non-null empty array so
    // `== nil` remains false and the nil checks are untouched. Only unmanaged T may carry a native
    // base — enforced by OverNativeMemory, the single creation door — so a managed reference can
    // never be read from or written to kernel-owned bytes (the SiginfoChild corruption class as a
    // constructor precondition).
    private readonly nuint m_nativeBase;

    // The length (1) or the capacity (2) of `variable`, in place (SliceWordBox). Every slice<T> has one layout, a reference and
    // four integers, so the caller reads any slice variable as this T's.
    internal static ref nint WordOf(ref slice<T> variable, int word) =>
        ref Unsafe.AsRef(in word == 1 ? ref variable.m_length : ref variable.m_capacity);

    internal bool IsNativeBacked => m_nativeBase != 0;

    private unsafe void* NativeElementPointer(nint index) =>
        (void*)(m_nativeBase + (nuint)(m_low + index) * NativeStride.Bytes);

    // ---- THE NATIVE STRUCT WINDOW (docs/phase4/DESIGN-array-pointer-doors.md 23.4 and 23.8, door B's reference elements) ----
    //
    // A native backing of a T that holds a reference: a C struct the converter marked (GoCgoStructAttribute: a struct
    // cmd/cgo declared, with a pointer or unsafe.Pointer field), in C memory. Such a T's CLR layout is not C's, so no ref
    // T can alias the bytes, and no Span<T> can be laid over them. OverNativeStructMemory is its one creation door, and
    // since OverNativeMemory refuses every T that holds a reference, a native base and such a T together mean this
    // window, decided per T by a folded JIT constant.
    //
    // Every storage site of the slice answers it one of two ways, never with a ref, a span, or Unsafe.SizeOf<T>:
    //
    //   by value (a fresh decode, NativeStructMarshal.DecodeCgoValue)     a refusal by name
    //     range, both enumerators                                         the three indexers (NativeElementRef)
    //     IndexOf, Contains                                               ToSpan, and the spread and copy forms over it
    //     Source, ToArray, CopyTo                                         append within capacity, both forms
    //     append beyond capacity (the old elements, into Go memory)       builtin copy and clear into the window
    //     a window spread into append, copy out of the window (builtin)   pinning (buffer), as for every native backing
    //
    // and by address: NativeElementPointer strides by T's GO size, so &s[i] (builtin.Ꮡ, ElementAddressUnchecked, the
    // element doors) is a native box at element i, whose scalar fields are refs into C memory (NativeBox.FieldRef) and
    // whose pointer fields read and write by the accessor's word rule (ж<T>.cgoPointerField, unsafe.Pointer.LoadWord and
    // StoreWord). The converter emits every access that starts at an index of such a T through that box. The window
    // covers what the view cut, never the array type's N, which is a bound.
    internal bool IsNativeStructWindow => m_nativeBase != 0 && System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    // The element stride of a native backing: T's size, which is Go's for an unmanaged T (OverNativeMemory refuses one
    // whose sizes diverge), and Go's size of the C struct for a native struct window.
    private static class NativeStride
    {
        internal static readonly nuint Bytes = System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>()
            ? (nuint)GoReflect.GoSizeOf(typeof(T))
            : (nuint)System.Runtime.CompilerServices.Unsafe.SizeOf<T>();
    }

    // The refusal of a ref, a span or a write over a native struct window, by name.
    internal static PanicException StructWindowRefusal(string what) =>
        new((@string)$"go2cs: {what} over a slice of C memory of {GoReflect.GoTypeName(typeof(T))}: a C struct that holds a pointer word has no reference into C memory, so its elements are read by value and reached through their pointers (&s[i])");

    // Element `absoluteIndex` of a native struct window at `nativeBase`, read by value.
    private static unsafe T NativeStructValueAt(nuint nativeBase, nint absoluteIndex)
    {
        RefuseNoUserMemory(nativeBase);
        return (T)NativeStructMarshal.DecodeCgoValue(typeof(T), (byte*)(nativeBase + (nuint)absoluteIndex * NativeStride.Bytes));
    }

    // The window's elements read by value, into a fresh array.
    internal T[] NativeStructValues()
    {
        T[] values = AllocationCounter.NewArray<T>((int)SpanLength(m_length));

        for (nint i = 0; i < m_length; i++)
            values[i] = NativeStructValueAt(m_nativeBase, m_low + i);

        return values;
    }

    // The address of element `index`, for the pointer builders (builtin.Ꮡ, unsafe.SliceData):
    // bounds-checked with Go's own panic so a derived pointer can never name memory outside the
    // window it was derived from.
    internal unsafe nuint NativeElementAddress(nint index)
    {
        if (index < 0 || index >= m_length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

        return (nuint)NativeElementPointer(index);
    }

    // The same address WITHOUT the length check, for builtin.ElementAddressUnchecked alone: Go's
    // unsafe.SliceData is `&s[:1][0]`, the window's first element even when len(s) is 0 and cap(s) is not.
    internal unsafe nuint NativeElementAddressUnchecked(nint index) => (nuint)NativeElementPointer(index);

    // Every native window is cut here: the door, Reslice, and append in place. It may be longer than any span (a mapped
    // file of several GB): len, cap, an index, a reslice, a range and a pointer to an element work in 64 bits, and what
    // needs a span takes it from SpanOf, which refuses a longer one by name.
    private slice(nuint nativeBase, nint low, nint high, nint max, T[]? anchor = null)
    {
        m_array = anchor ?? [];
        m_nativeBase = nativeBase;
        m_low = low;
        m_length = high - low;
        m_capacity = max - low;
    }

    /// <summary>
    /// The single creation door for a native-backed slice: a window ALIASING <paramref name="length"/>
    /// elements of unmanaged memory at <paramref name="baseAddress"/>. Writes reach the memory, element
    /// addresses are the real ones, and lifetime is the mapping's own — exactly Go's contract for a
    /// slice built over native storage, hazards included.
    /// </summary>
    // The two-word form is Go's `unsafe.Slice` meaning (cap = len) and the arity every existing
    // caller binds; kept as a forwarding overload so a sibling seat cut against it merges at the
    // union without a fix-up (the widened-door rule, ruled 2026-09-05). RETIREMENT CONDITION: a
    // grep-proven zero two-word callers across golib, the corpus and GolibTests, in a later cut —
    // never the one that widened the door. The three-word form below is the primary; Q58's
    // native-backed array<T> reads it too.
    internal static slice<T> OverNativeMemory(nuint baseAddress, nint length) => OverNativeMemory(baseAddress, length, length);

    /// <summary>
    /// The same door with Go's third word: a window of <paramref name="length"/> elements over a
    /// backing that extends to <paramref name="capacity"/> elements — the (array, len, cap) a runtime
    /// slice header carries, so a slice re-based over reserved memory keeps room to grow in place
    /// exactly as Go's <c>append</c> within capacity does (increment 7 of the runtime row, 2026-09-05:
    /// <c>addrRanges</c> grows its native array by doubling and the page allocator's summary levels
    /// are minted at their full extent).
    /// </summary>
    internal static slice<T> OverNativeMemory(nuint baseAddress, nint length, nint capacity, T[]? anchor = null)
    {
        if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
        {
            // A list with no elements and no room for one has no memory to alias, whatever its address: a C structure's
            // count of 0 beside a pointer that is not nil. Go's slice of it is empty and not nil.
            if (baseAddress != 0 && length == 0 && capacity == 0)
                return new slice<T>(new array<T>(0));

            throw new PanicException($"native-backed slice: element type {typeof(T).Name} contains managed references and cannot alias native memory");
        }

        // A native view strides by the C# size, and Go laid the memory out by Go's: refuse a type whose two
        // sizes differ (a Go zero-size field without the arc's explicit layout) rather than read and write
        // past Go's elements (A17: 16-byte atomicScavChunkData over an 8-byte Go stride). See GoLayoutFacts.
        if (GoLayoutFacts<T>.SizeDiverges)
            throw new PanicException($"native-backed slice: element type {typeof(T).Name} is {System.Runtime.CompilerServices.Unsafe.SizeOf<T>()} bytes in C# but smaller in Go (a Go zero-size field without Go's explicit layout), so a native stride would not be Go's");

        if (baseAddress == 0 || length < 0)
            throw new PanicException("native-backed slice: nil base or negative length");

        if (capacity < length)
            throw new PanicException($"native-backed slice: capacity {capacity} is smaller than length {length}");

        return new slice<T>(baseAddress, 0, length, capacity, anchor);
    }

    /// <summary>
    /// The creation door of a native struct window: <paramref name="length"/> elements of a C struct the converter marked
    /// (<see cref="golib.GoCgoStructAttribute"/>) at <paramref name="baseAddress"/>, with room for
    /// <paramref name="capacity"/>, at Go's stride. A T outside the class is refused by name.
    /// </summary>
    internal static slice<T> OverNativeStructMemory(nuint baseAddress, nint length, nint capacity, T[]? anchor = null)
    {
        if (!System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return OverNativeMemory(baseAddress, length, capacity, anchor);

        if (NativeStructMarshal.CgoValueDecodeRefusal(typeof(T)) is { } reason)
            throw new PanicException((@string)$"native-backed slice: element type {GoReflect.GoTypeName(typeof(T))} holds managed references and cannot alias native memory: {reason}");

        if (baseAddress == 0 || length < 0)
            throw new PanicException("native-backed slice: nil base or negative length");

        if (capacity < length)
            throw new PanicException($"native-backed slice: capacity {capacity} is smaller than length {length}");

        return new slice<T>(baseAddress, 0, length, capacity, anchor);
    }

    public slice()
    {
        m_array = [];
        m_low = m_length = m_capacity = 0;
    }

    public slice(T[]? array)
    {
        // Go converts a nil source to a nil slice, never a fault: `[]T(nil)` (e.g. the
        // `append([]string(nil), …)` copy idiom) is the nil slice.
        if (array is null)
        {
            this = default;
            m_array = null!;    // the nil slice is the one state where m_array is null (see IsNil)
            return;
        }

        m_array = array;
        m_low = 0;
        m_length = array.Length;
        m_capacity = array.Length;
    }

    public slice(Span<T> source)
    {
        m_array = AllocationCounter.CopyOf<T>(source);
        m_low = 0;
        m_length = m_array.Length;
        m_capacity = m_array.Length;
    }

    public slice(ReadOnlySpan<T> source)
    {
        m_array = AllocationCounter.CopyOf(source);
        m_low = 0;
        m_length = m_array.Length;
        m_capacity = m_array.Length;
    }

    public slice(Memory<T> source)
    {
        m_array = AllocationCounter.CopyOf<T>(source.Span);
        m_low = 0;
        m_length = m_array.Length;
        m_capacity = m_array.Length;
    }

    public slice(ReadOnlyMemory<T> source)
    {
        m_array = AllocationCounter.CopyOf(source.Span);
        m_low = 0;
        m_length = m_array.Length;
        m_capacity = m_array.Length;
    }

    // A slice of an array shares its elements, also of one that is a window over part of a longer backing: `(*[8]byte)(b[40:])`
    // behind a pointer (array<T>.Alias). Its conversion to T[] copies such a window, and a write through the slice was lost.
    public slice(array<T> array) => this = array.Slice2(0, array.Length);

    /// <summary>
    /// A <c>slice&lt;T&gt;</c> ALIASING <paramref name="source"/>'s backing storage, with the
    /// element type re-spelled from <typeparamref name="TSrc"/> to <typeparamref name="T"/>. The
    /// window (low / length / capacity) carries across unchanged, so the result is the SAME Go
    /// slice under a different element NAME — a write through either side is visible in the other.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This exists for exactly one Go relation, and it is not a general reinterpret: Go's
    /// <c>reflect.Value.Bytes</c>/<c>SetBytes</c> accept any slice whose element KIND is
    /// <c>Uint8</c> — <c>[]byte</c>, <c>[]renamedByte</c>, <c>type S []Uint8</c> — and reach the
    /// storage by re-typing the slice HEADER, never by copying. A copy would silently break every
    /// writer of a core reflect API, so a caller that needs a <c>[]byte</c> over a
    /// <c>[]DefinedByte</c> needs an alias or nothing.
    /// </para>
    /// <para>
    /// <b>Precondition, enforced by the caller and never here:</b> the two element types must be
    /// ONE representation under two names — both value types, both free of managed references, and
    /// both exactly one byte wide. <see cref="GoReflect.TryByteSliceView"/> is that caller and
    /// gates on precisely those facts (the same three the blessed
    /// <c>ReinterpretAliasesStorage</c> gate asks of a pointee pair). Under them the two backing
    /// objects are byte-for-byte the same shape and differ only in their method table, and every
    /// access golib makes through a <c>slice&lt;T&gt;</c> — element load/store, <c>ToSpan</c>,
    /// <c>CopyTo</c> — addresses the data from the STATIC element type and the array's own length
    /// field, never from that method table (<c>Span&lt;T&gt;</c>'s array constructor skips its
    /// covariance check outright for a value-typed T). What the pun does NOT survive is a runtime
    /// type test on the array OBJECT — <c>Array.Copy</c>'s element-type check,
    /// <c>backing is byte[]</c>, <c>backing.GetType()</c> — so nothing may reach one through the
    /// result, which is why this is an internal bridge primitive and not a public conversion.
    /// </para>
    /// </remarks>
    internal static slice<T> AliasOfElement<TSrc>(in slice<TSrc> source)
    {
        // A nil slice re-spells as the nil slice: there is no storage to alias, and Go's own
        // header re-typing carries the nil data pointer across in exactly this way.
        if (source.m_array is null)
            return default;

        // A native window is re-spelled by carrying the BASE across — the bytes are the same bytes
        // under a different element name, which is exactly what this alias means (and the element
        // types are one-byte-wide by the caller's own precondition).
        if (source.m_nativeBase != 0)
            return new slice<T>(source.m_nativeBase, source.m_low, source.m_low + source.m_length, source.m_low + source.m_capacity, NativeSliceAnchors<T>.For(NativeSliceAnchors<TSrc>.Of(source)));

        T[] aliased = Unsafe.As<T[]>(source.m_array);

        return new slice<T>(aliased, source.m_low, source.m_low + source.m_length, source.m_low + source.m_capacity);
    }

    /// <summary>
    /// <paramref name="source"/>, a slice of elements of <paramref name="from"/> bytes read through this layout, as the slice of
    /// elements of <paramref name="to"/> bytes over the same array that Go reads from the same words. False where the array
    /// has no such slice; <see cref="SliceElementViewBox{TDst}"/> says when.
    /// </summary>
    internal static bool TryReadElementsAs(in slice<T> source, int from, int to, Type element, out slice<T> view)
    {
        view = default;

        if (source.m_array is null)
            return true;

        if (source.m_nativeBase != 0)
            return false;

        Array array = source.m_array;

        // A larger element: only an array that was made with elements as large holds it. The array's own type says so.
        if (to > from && array.GetType().GetElementType() is var made && made != element && SliceElements.SizeOf(made!) < to)
            return false;

        nint low = source.m_low;

        if (low != 0)
        {
            (nint place, nint rest) = Math.DivRem(low * from, to);

            // An empty slice at the end of its array has no element to read, wherever it is.
            if (source.m_capacity == 0)
                place = 0;
            else if (rest != 0 || place + source.m_capacity > array.Length)
                return false;

            low = place;
        }

        view = new slice<T>(source.m_array, low, low + source.m_length, low + source.m_capacity, false);
        return true;
    }

    /// <summary>
    /// Creates a slice over an existing slice VIEW (an <see cref="ISlice{T}"/>-boxed value — a
    /// constrained type parameter or a named-slice wrapper), SHARING its backing storage: a
    /// boxed <see cref="slice{T}"/> unwraps directly; any other implementer is reconstructed
    /// from its source array and window so writes through either view remain visible to both
    /// (Go's aliasing for `S ~[]E` values passed where `[]E` is expected).
    /// </summary>
    /// <param name="view">Slice view to share.</param>
    public slice(ISlice<T> view)
    {
        if (view is slice<T> other)
        {
            this = other;
            return;
        }

        // The full-window interface sub-slice of a golib implementer returns a BOXED slice<T>
        // over the same backing (a named-slice wrapper routes through its wrapped window) —
        // unbox it to share. `Source` cannot be used here: it materializes a detached copy.
        if (view.Slice((nint)0, view.Length) is slice<T> shared)
        {
            this = shared;
            return;
        }

        // Foreign implementer: a detached copy is the only option.
        m_array = AllocationCounter.CopyOf<T>(view.ToSpan());
        m_low = 0;
        m_length = m_array.Length;
        m_capacity = m_array.Length;
    }

    /// <summary>
    /// Creates a slice from a read-only byte-sequence view - the `[]byte(s)` conversion of a
    /// `string | []byte` union-constrained value (time format_rfc3339 parseUint). Matches Go
    /// exactly per instantiation: a boxed slice SHARES its backing (Go `[]byte([]byte)` is the
    /// same slice), while an @string (or foreign) sequence materializes a COPY (Go
    /// `[]byte(string)` copies).
    /// </summary>
    /// <param name="seq">Byte-sequence view.</param>
    public slice(IByteSeq<T> seq)
    {
        if (seq is slice<T> other)
        {
            this = other;
            return;
        }

        // `ꓸꓸꓸ` is the sequence's own window as a span, so this is ONE interface call and one
        // vectorized copy — the same shape ByteSeqExtensions.ToSlice already uses for the
        // constrained-generic route; these constructors are the boxed-interface route to the same
        // conversion. The element loop it replaces paid an interface dispatch and a bounds check
        // per element. The allocation count is unchanged: still exactly one charged copy.
        T[] copy = AllocationCounter.CopyOf<T>(seq.ꓸꓸꓸ);

        m_array = copy;
        m_low = 0;
        m_length = copy.Length;
        m_capacity = copy.Length;
    }

    // Every out-of-bounds throw in the two windowing constructors below raises Go's OWN
    // slice-bounds PANIC (RuntimeErrorPanic.SliceBoundsOutOfRange), not a .NET argument exception.
    // The distinction is behavioral, not cosmetic: a PanicException is recoverable by `recover()`
    // and is never contained by a host policy (Goroutine.CanContain excludes panics), so an
    // out-of-bounds window crashes Go-style with a Go-shaped message. A plain ArgumentException
    // satisfied the containment filter, so a converted test host swallowed it and recorded it on
    // the TestExecution — and when the dying goroutine was the one another goroutine awaited, the
    // record never flushed and the whole package deadline burned with NO output at all. 17 of
    // crypto/tls's 53 measured divergences presented that way (10 as an infrastructure-error line,
    // 7 as silent hangs) where Go would have failed loudly in milliseconds.
    public slice(T[]? array, nint low = 0, nint high = -1)
    {
        // Slicing a nil source is legal in Go while the indices stay within its zero
        // length/capacity (`nil[0:0]` is the nil slice); beyond that Go panics.
        if (array is null)
        {
            if (low != 0 || high > 0)
                throw RuntimeErrorPanic.SliceBoundsOutOfRange(low, high == -1 ? 0 : high, 0);

            this = default;
            m_array = null!;    // the nil slice is the one state where m_array is null (see IsNil)
            return;
        }

        if (high == -1)
            high = array.Length;

        // A C# array stands for a Go ARRAY, whose bound is its length (goPanicSliceAlen, then goPanicSliceB).
        if ((nuint)high > (nuint)array.Length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, array.Length);

        nint length = high - low;

        m_array = array;
        m_low = low;
        m_length = length;
        m_capacity = array.Length - low;
    }

    public slice(array<T> array, nint low = 0, nint high = -1) => this = array.Slice2(low, high == -1 ? array.Length : high);

    // Full-slice-expression view (Go s[low:high:max] over an existing backing array): max bounds the
    // CAPACITY (cap = max - low), which can end before the backing array does. The view SHARES the array.
    public slice(T[]? array, nint low, nint high, nint max)
    {
        // Same nil-source rule as above: legal while every index stays at zero.
        if (array is null)
        {
            if (low != 0 || high > 0 || max > 0)
                throw RuntimeErrorPanic.SliceBoundsOutOfRange(low, high, max, 0);

            this = default;
            m_array = null!;    // the nil slice is the one state where m_array is null (see IsNil)
            return;
        }

        if (low < 0)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, max, array.Length);

        // A ZERO-SIZE element type has no backing to bound against — its array is the shared
        // zerobase placeholder (GoZeroSizeFacts) whose length says nothing about the slice — so the
        // `max > array.Length` arm is dropped there. The Go bound it stands in for, `max <= cap(s)`,
        // is enforced by the caller that HAS a capacity: Reslice checks it against m_capacity, and
        // the array/@string slice extensions check it against their own window before reaching here.
        if (high < low || max < high || (max > array.Length && !GoZeroSizeFacts<T>.IsZeroSize))
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, max, array.Length);

        m_array = array;
        m_low = low;
        m_length = high - low;
        m_capacity = max - low;
    }

    // The window [low:high:max] of a managed backing whose bounds the caller has ALREADY proved (Window, after Go's checks
    // and within a live slice's capacity): the fields alone. The checked constructor above is 152 IL bytes, over the JIT's
    // inline limit without a trusted profile, so Window's call to it stayed a call. The unused flag only keeps this
    // overload apart from that one.
    private slice(T[] array, nint low, nint high, nint max, bool _)
    {
        m_array = array;
        m_low = low;
        m_length = high - low;
        m_capacity = max - low;
    }

    // `make([]T, len, cap)` with the capacity written: Go panics for a negative one, and -1 is the constructor below's
    // mark for "none given". That mark is the default VALUE a caller's assembly carries, so it stays for packages already
    // compiled against it, and an explicit capacity binds here (C# prefers the overload with no default to fill in).
    [EditorBrowsable(EditorBrowsableState.Never)] public slice(nint length, nint capacity) : this(length, WrittenCapacity(length, capacity), 0) { }

    // A length Go refuses is refused first, by the constructor this feeds (makeslice's order).
    private static nint WrittenCapacity(nint length, nint capacity) =>
        capacity < 0 && length >= 0
            ? throw RuntimeErrorPanic.MakeSliceRefused(length, nint.MinValue, GoZeroSizeFacts<T>.IsZeroSize ? 0 : Unsafe.SizeOf<T>())
            : capacity;

    public slice(nint length, nint capacity = -1, nint low = 0)
    {
        // This is the `make([]T, len[, cap])` path: Go panics RECOVERABLY for a negative or
        // over-allocatable length/capacity ("runtime error: makeslice: len/cap out of range");
        // the .NET ArgumentOutOfRange/OverflowException raised here before could not be caught
        // by recover(). .NET's heap ceiling for a T[] is Array.MaxLength.
        //
        // ZERO-SIZE ELEMENTS HAVE NO CEILING, because they have nothing to allocate: Go's makeslice
        // multiplies the element size by the capacity and compares THAT against maxAlloc, so a
        // `make([]struct{}, math.MaxInt)` computes 0 bytes and succeeds. The Array.MaxLength tests
        // below are golib's allocation ceiling standing in for Go's memory ceiling, and applying
        // them to a type that allocates nothing invented a panic Go does not have (slices'
        // TestRepeat and TestConcat_too_large both die on their OWN `make([]struct{}, MaxInt)`
        // before reaching the function under test). Only Go's own len/cap rules apply here.
        if (GoZeroSizeFacts<T>.IsZeroSize)
        {
            if (length < 0)
                throw RuntimeErrorPanic.MakeSliceLenOutOfRange();

            if (low < 0)
                throw new ArgumentOutOfRangeException(nameof(low), "Value is less than zero.");

            if (capacity == -1)
                capacity = length;
            else if (capacity < length)
                throw RuntimeErrorPanic.MakeSliceCapOutOfRange();

            // The shared zerobase element stands in for the backing: non-null, so `== nil` is false
            // exactly as for any other `make`d slice, and never indexed — every window bound is
            // checked against m_length/m_capacity, which is all a zero-size slice has.
            m_array = GoZeroSizeFacts<T>.Storage;
            m_low = low;
            m_length = length;
            m_capacity = capacity - low;
            return;
        }

        if (length < 0 || length > Array.MaxLength)
            throw RuntimeErrorPanic.MakeSliceRefused(length, capacity, Unsafe.SizeOf<T>());

        if (capacity > Array.MaxLength)
            throw RuntimeErrorPanic.MakeSliceCapOutOfRange();

        if (low < 0)
            throw new ArgumentOutOfRangeException(nameof(low), "Value is less than zero.");

        if (capacity == -1)
            capacity = length;
        else if (capacity < length)
            throw RuntimeErrorPanic.MakeSliceCapOutOfRange();

        m_array = AllocationCounter.NewArray<T>(capacity);
        m_low = low;
        m_length = length;
        m_capacity = capacity - low;

        // `make([]T, len, cap)`: a Go allocation (GoMemProfile).
        GoMemProfile.Charge<T>(m_array, capacity, GoAllocEntry.MakeSlice);

        // `make([]T, n)` in generic code, where only the type argument says that an element's zero must be built. The
        // factory constructor below comes through here too, and finds its elements built.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(m_array);
    }

    // A `make([]T, len[, cap])` whose ELEMENT zero value must itself be constructed, because
    // default(T) is not usable storage: a fixed-size array element (`[][hashSize]int` ->
    // slice<array<int>>, whose inner length exists only in the Go type, never in array<T>) or a
    // struct whose own zero value needs construction. The converter supplies the factory since
    // only it knows the element's shape; every other element type keeps the plain length ctor's
    // fill of default(T). Mirrors array<T>'s element-factory constructor.
    //
    // The WHOLE backing is filled, not just the first 'length' elements: Go zeroes the full
    // allocation, so the capacity beyond the length is already valid storage once a re-slice or
    // append exposes it.
    [EditorBrowsable(EditorBrowsableState.Never)] public slice(nint length, Func<T> elementFactory, nint capacity)
        : this(length, elementFactory, WrittenCapacity(length, capacity), 0) { }

    public slice(nint length, Func<T> elementFactory, nint capacity = -1, nint low = 0)
        : this(length, capacity, low)
    {
        // The factory builds the same zero the constructor above has just built.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            return;

        for (int i = 0; i < m_array.Length; i++)
            m_array[i] = elementFactory();
    }

    public T[] Source => IsNativeStructWindow ? NativeStructValues() : AllocationCounter.CopyOf<T>(ToSpan());

    // Spread operator: Go's `f(s...)`. The pack carries this slice header whole, so a variadic callee's
    // `.slice()` prologue receives the caller's slice itself, as Go passes it (see variadicPack.cs).
    public variadic<T> ꓸꓸꓸ => new(this);

    // IArray<T>'s spread member stays a span (an ARRAY is never spread in Go; generic code over the
    // constraint reads it as elements). Only slice<T>'s own spread carries the header.
    Span<T> IArray<T>.ꓸꓸꓸ => ToSpan();

    // Pinning is a MANAGED-storage concept: native memory does not move, so a native-backed slice
    // has nothing to pin and no PinnedBuffer to offer. Callers that want its address use the
    // element pointers (Ꮡ / SliceData), which answer the real one.
    internal PinnedBuffer buffer => m_nativeBase != 0
        ? throw new PanicException("native-backed slice: pinning is meaningless for native memory — take an element address instead")
        : PinnedBuffer.Of(m_array, Length);

    public nint Low => m_low;

    public nint High => m_low + m_length;

    // ReSharper disable once ConvertToAutoPropertyWithPrivateSetter
    public nint Length => m_length;

    public nint Capacity => m_capacity;

    public nint Available => m_capacity - m_length;

    // Returning by-ref value allows slice to be a struct instead of a class and still allow read and write
    // Allows for implicit index support: https://docs.microsoft.com/en-us/dotnet/csharp/language-reference/proposals/csharp-8.0/ranges#implicit-index-support
    public ref T this[int index]
    {
        // AggressiveInlining on all three getters is for Native AOT. ILC sizes an inlinee on its IL BEFORE the
        // zero-size gate folds, so the gate's IL alone pushed this body past the inline budget, and every element
        // read stayed a call: Sieve 491 -> 249 ms and MatMul 1108 -> 400 ms with it (R-LAPTOP, default ISA, 21 ABAB
        // rounds), and bigmod's addMulVVW loses its 4 calls per iteration. The JIT already inlines the getters.
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get
        {
            if (index < 0 || index >= m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            // The managed path is the FIRST and only inline statement — measured: putting the
            // native branch (and its `unsafe` block) inline here cost PerfSieve +30% (110.5 →
            // 145.9/144.2 ms, two runs), because the method stopped being an inlinable array
            // access. The rare branch moves behind a NoInlining helper so the hot path JITs
            // exactly as it did before this arc. The zero-size gate is a folded per-T constant,
            // so it disappears entirely from every ordinary element type's codegen.
            if (GoZeroSizeFacts<T>.IsZeroSize)
                return ref ZeroSizeElementRef();

            if (m_nativeBase == 0)
                return ref m_array[m_low + index];

            return ref NativeElementRef(index);
        }
    }

    // The native element access, kept OUT of the indexers' inlinable bodies (see the measurement
    // above). Native-backed slices are rare by construction — one creation door, reached only
    // through unsafe.Slice over a native pointer — so the call costs nothing that matters.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private unsafe ref T NativeElementRef(nint index)
    {
        if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            throw StructWindowRefusal("s[i]");

        RefuseNoUserMemory(m_nativeBase);
        return ref Unsafe.AsRef<T>(NativeElementPointer(index));
    }

    // A native window whose base is a number this runtime MINTED (bit 63: caller or order token,
    // synthetic PC) names no memory, and reading it faults: fatally on Windows, where linux catches
    // it as a nil dereference. Refused as linux answers, at every read funnel of a native window. See
    // ManagedPointerTokens.NamesNoUserMemory for the class and the threshold. NativeElementAddress
    // does not ask: forming a pointer is not a read, and Go does not fault on it either.
    private static void RefuseNoUserMemory(nuint nativeBase)
    {
        if (ManagedPointerTokens.NamesNoUserMemory(nativeBase))
            throw RuntimeErrorPanic.NilPointerDereference();
    }

    // Every element of a zero-size slice IS the same element: Go computes `&s[i]` as
    // `data + i*0`, so each index names the one address the slice was built over — the runtime's
    // global `zerobase` for a `make`d one. Answering the single shared slot is that, exactly, and it
    // is what lets a slice whose length exceeds any array's still be indexed within its bounds. The
    // Go bounds check has already run in the caller; this only supplies the storage.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static ref T ZeroSizeElementRef() => ref GoZeroSizeFacts<T>.Storage[0];

    public ref T this[nint index]
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)] // see the int overload: the AOT inline budget
        get
        {
            if (index < 0 || index >= m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            // Managed path first and inline (the int overload documents the measurement); the
            // native element IS the memory at the computed address, so reads observe the kernel's
            // writes and writes reach its pages (unmanaged T by construction, see OverNativeMemory).
            if (GoZeroSizeFacts<T>.IsZeroSize)
                return ref ZeroSizeElementRef();

            if (m_nativeBase == 0)
                return ref m_array[m_low + index];

            return ref NativeElementRef(index);
        }
    }

    // An UNSIGNED index is checked here, before any narrowing: `(nint)index` of a value at or above
    // 2^63 reads negative and would report Go's signed text ([-1]) where Go reports the unsigned value
    // with the length (goPanicIndexU, boundsError.signed false). The converter emits every unsigned
    // slice index bare onto this overload, so it is the nint overload's body with ONE unsigned compare
    // as the whole bounds check (past it, index < m_length <= nint.MaxValue) -- not a call through
    // the nint overload, which would check twice on the hot path.
    public ref T this[ulong index]
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)] // see the int overload: the AOT inline budget
        get
        {
            if (index >= (ulong)m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            if (GoZeroSizeFacts<T>.IsZeroSize)
                return ref ZeroSizeElementRef();

            if (m_nativeBase == 0)
                return ref m_array[m_low + (nint)index];

            return ref NativeElementRef((nint)index);
        }
    }

    // Go reslice expression s[low:high]: bounds are RELATIVE to this slice (which may itself be an
    // offset view over its backing array), a from-end index resolves against the slice LENGTH
    // (s[low..] == Go s[low:], high = len(s)), and the result SHARES the backing array — writes
    // through the sub-slice are visible through the original and vice versa. Go reslicing never copies.
    public slice<T> this[Range range]
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get
        {
            nint low = range.Start.IsFromEnd ? m_length - range.Start.Value : range.Start.Value;
            nint high = range.End.IsFromEnd ? m_length - range.End.Value : range.End.Value;
            return Reslice(low, high);
        }
    }

    public slice<T> Slice(int start, int length)
    {
        return Reslice(start, start + length);
    }

    public slice<T> Slice(nint start, nint length)
    {
        return Reslice(start, start + length);
    }

    // Go's 2-index s[low:high] (and s[low:], with high = len(s)): high is checked against the CAPACITY, then low
    // against high, both unsigned, so a negative bound fails the first check that reads it (goPanicSliceAcap,
    // goPanicSliceB). The capacity is kept. Every 2-index form reaches here: the Range indexer and the
    // sentinel-free .slice(low) / .slice(low, high) (S-c R1-A).
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal slice<T> Reslice(nint low, nint high)
    {
        if ((nuint)high > (nuint)m_capacity || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.SliceBoundsOutOfRange(low, high, m_capacity);

        return Window(low, high, m_capacity);
    }

    // Core of every Go slice expression over a slice: bounds are RELATIVE to this slice and checked
    // like Go (0 <= low <= high <= max <= cap(s)); the result is a shared view over the same backing
    // array with length high - low and capacity max - low. Reslicing a NIL slice (legal only at
    // 0:0:0 — the capacity bound excludes everything else) yields the nil slice: Go's result shares
    // the source's (nil) backing pointer, and `nil[0:0] == nil` is observably true. The old
    // `m_array ?? []` fallback laundered the nil backing into a fresh empty array, silently turning
    // a nil slice non-nil.
    internal slice<T> Reslice(nint low, nint high, nint max)
    {
        if (low < 0 || high < low || max < high || max > m_capacity)
            throw RuntimeErrorPanic.SliceBoundsOutOfRange(low, high, max, m_capacity);

        return Window(low, high, max);
    }

    // The window [low:high:max] of this slice, relative to it, once a caller above has made Go's checks.
    //
    // A managed backing is the only inline statement, so this body stays under the JIT's 128-byte inline limit for a call
    // site without a trusted profile, and a hot reslice inlines whether or not the JIT trusts the loop's on-stack-
    // replacement profile. With every arm inline it was 146 IL bytes and inlined only with a trusted profile: PerfString
    // read 2x slower whenever it did not (docs/phase4/DATA-pgo-window-inline.md). The other arms are WindowRare's.
    private slice<T> Window(nint low, nint high, nint max)
    {
        if (GoZeroSizeFacts<T>.IsZeroSize || m_nativeBase != 0 || m_array is null)
            return WindowRare(m_array, m_nativeBase, m_low + low, m_low + high, m_low + max);

        return new slice<T>(m_array, m_low + low, m_low + high, m_low + max, false);
    }

    // Window's arms other than a managed backing, over ABSOLUTE bounds. STATIC, and given the fields by value: as an
    // instance method the call passes the slice by reference, and that alone cost the inlined fast path its speed (the
    // same record), although the arm it reaches is cold.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static slice<T> WindowRare(T[]? array, nuint nativeBase, nint low, nint high, nint max)
    {
        // Zero-size backing: the Go bound check above is the WHOLE check — there is no storage whose
        // extent could disagree with it — so the window is rebuilt directly. Going through the
        // array-taking constructor would have measured the shared zerobase placeholder's length
        // instead of the slice's capacity. The nil slice stays nil, as below.
        if (GoZeroSizeFacts<T>.IsZeroSize)
            return array is null ? default : new slice<T>(GoZeroSizeFacts<T>.Storage, low, high, max);

        // Native backing: same window arithmetic over the same base — reslicing never copies, so
        // the result aliases the identical memory and Ꮡ over it names the offset addresses.
        if (nativeBase != 0)
            return new slice<T>(nativeBase, low, high, max, array);

        // A nil slice resliced (legal only at 0:0:0) is the nil slice.
        return default;
    }

    /// <summary>
    /// Reports whether this slice's window <c>[0, len)</c> and <paramref name="other"/>'s share any
    /// element storage — Go's <c>slices.overlaps</c> and <c>crypto/internal/alias.AnyOverlap</c>,
    /// answered STRUCTURALLY (canonical backing identity + absolute index-range intersection) rather
    /// than by ordering element addresses.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go writes both predicates as <c>uintptr(unsafe.Pointer(&amp;x[0])) &lt;= uintptr(unsafe.Pointer(&amp;y[len(y)-1]))
    /// &amp;&amp; …</c>, and the converter emits that literally as four <c>(uintptr)Ꮡ(…)</c> takes. Each take
    /// pins its backing through a finalizable holder on a box that is garbage the instant the take
    /// returns, so the pin is released by the FINALIZER, not by the next take — and a collection landing
    /// between two takes relocates an operand whose earlier pin has already been finalized, leaving the
    /// ordering to compare two heap layouts. Measured (2026-09-03, Release, tiering off, 4 cores, 16
    /// threads): the mirrored predicate tore five threads on ONE collection 17 s in, the converted
    /// <c>alias.AnyOverlap</c> answered TRUE for two distinct fresh arrays 9 s in, and the converted GCM
    /// <c>Open</c> raised <c>crypto/aes: invalid buffer overlap</c> 27 s in — the panic that killed the
    /// banked net/http row on two host classes. Backing identity and index ranges cannot tear.
    /// </para>
    /// <para>
    /// Arms: a zero-length side names no memory (Go ignores everything beyond the length); a zero-size
    /// element type never overlaps (Go's <c>elemSize == 0</c> early-out — load-bearing here, because
    /// every zero-size slice shares ONE static backing, <see cref="GoZeroSizeFacts{T}.Storage"/>); two
    /// native-backed windows compare their address ranges exactly; a managed window and a native one
    /// live in different spaces and never overlap; two managed windows overlap iff they share the
    /// canonical backing array and their absolute index ranges intersect.
    /// </para>
    /// </remarks>
    public bool Overlaps(slice<T> other)
    {
        if (m_length <= 0 || other.m_length <= 0)
            return false;

        if (GoZeroSizeFacts<T>.IsZeroSize)
            return false;

        if (m_nativeBase != 0 || other.m_nativeBase != 0)
        {
            if (m_nativeBase == 0 || other.m_nativeBase == 0)
                return false;

            nuint size = NativeStride.Bytes;
            nuint thisStart = m_nativeBase + (nuint)m_low * size;
            nuint thisEnd = thisStart + (nuint)m_length * size;
            nuint otherStart = other.m_nativeBase + (nuint)other.m_low * size;
            nuint otherEnd = otherStart + (nuint)other.m_length * size;

            return thisStart < otherEnd && otherStart < thisEnd;
        }

        if (m_array is null || !ReferenceEquals(m_array, other.m_array))
            return false;

        nint thisLow = m_low, thisHigh = m_low + m_length;
        nint otherLow = other.m_low, otherHigh = other.m_low + other.m_length;

        return thisLow < otherHigh && otherLow < thisHigh;
    }

    public nint IndexOf(in T item)
    {
        // A zero-size type has exactly ONE value, so every element of a non-empty slice equals the
        // item and the first index is the answer. Walking a backing that does not exist would be
        // both wrong and unbounded.
        if (GoZeroSizeFacts<T>.IsZeroSize)
            return m_length > 0 ? 0 : -1;

        if (IsNativeStructWindow)
        {
            EqualityComparer<T> comparer = EqualityComparer<T>.Default;

            for (nint i = 0; i < m_length; i++)
            {
                if (comparer.Equals(NativeStructValueAt(m_nativeBase, m_low + i), item))
                    return i;
            }

            return -1;
        }

        if (m_nativeBase != 0)
        {
            EqualityComparer<T> comparer = EqualityComparer<T>.Default;

            for (nint i = 0; i < m_length; i++)
            {
                if (comparer.Equals(NativeElementRef(i), item))
                    return i;
            }

            return -1;
        }

        int index = Array.IndexOf(m_array, item, (int)m_low, (int)m_length);
        return index >= 0 ? index - m_low : -1;
    }

    public bool Contains(in T item)
    {
        return IndexOf(item) >= 0;
    }

    public void CopyTo(T[] array, int arrayIndex)
    {
        if (IsNativeStructWindow)
        {
            NativeStructValues().CopyTo(array.AsSpan(arrayIndex));
            return;
        }

        ToSpan().CopyTo(array.AsSpan(arrayIndex));
    }

    public T[] ToArray()
    {
        return Source;
    }

    public Span<T> ToSpan() => SpanOf(m_length);

    /// <summary>
    /// The span over the first <paramref name="count"/> elements, which a caller has checked against the length. Every span
    /// over a slice is made here. A bulk operation asks for the elements it moves and not for the whole slice, so it works
    /// on a native window longer than any span as long as what it moves fits in one.
    /// </summary>
    internal Span<T> SpanOf(nint count)
    {
        // A zero-size slice has no storage a span could view, and its LENGTH is a Go `int` — 64-bit —
        // while Span<T>.Length is int32. Both facts are handled here rather than pushed onto callers:
        // the window is materialized as real storage (every element is the zero value, which for a
        // fieldless type is the only value there is, so a fresh array is indistinguishable from an
        // alias), and a length no span can express raises Go's own recoverable panic rather than
        // silently truncating to a shorter one — a shorter span would make `append` produce a slice of
        // the wrong LENGTH, which is the one thing about a zero-size slice that IS observable.
        // golib's bulk operations over such a slice — copy, clear, append — never arrive here: each
        // answers from length arithmetic alone, which is what Go's own zero-size paths do.
        if (GoZeroSizeFacts<T>.IsZeroSize)
            return ZeroSizeSpan(count);

        // The design's §2.4 unification point: pay the backing discriminant ONCE per bulk
        // operation, then run flat. A native window's span is the mapping itself. A native struct window has no span:
        // its bytes are not a T's.
        if (m_nativeBase != 0)
        {
            if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                throw StructWindowRefusal("a span");

            // An EMPTY window reads nothing (Go does not fault on it), so only a non-empty one asks.
            if (count > 0)
                RefuseNoUserMemory(m_nativeBase);

            unsafe
            {
                return new Span<T>(NativeElementPointer(0), (int)SpanLength(count));
            }
        }

        return new Span<T>(m_array, (int)m_low, (int)count);
    }

    // A count no span holds is refused by name where the span is asked for: narrowed, 2^32 + k would be k elements,
    // silently. Only a native window can be that long.
    private static nint SpanLength(nint count) =>
        GoSliceLimit.LongerThanAnySpan(count) ? throw RuntimeErrorPanic.NativeSliceBeyondManagedSpan(count) : count;

    /// <summary>
    /// <c>copy</c> of the first <paramref name="count"/> elements between two native windows, with 64-bit lengths. The two
    /// may overlap.
    /// </summary>
    internal static unsafe void MoveNative(in slice<T> dst, in slice<T> src, nint count)
    {
        RefuseNoUserMemory(dst.m_nativeBase);
        RefuseNoUserMemory(src.m_nativeBase);

        long bytes = checked(count * (long)Unsafe.SizeOf<T>());
        Buffer.MemoryCopy(src.NativeElementPointer(0), dst.NativeElementPointer(0), bytes, bytes);
    }

    /// <summary>Zeroes a native window from element <paramref name="from"/> on, with a 64-bit length.</summary>
    internal unsafe void ClearNative(nint from)
    {
        RefuseNoUserMemory(m_nativeBase);
        NativeMemory.Clear(NativeElementPointer(from), checked((nuint)(m_length - from) * (nuint)Unsafe.SizeOf<T>()));
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static Span<T> ZeroSizeSpan(nint count)
    {
        if (count == 0)
            return Span<T>.Empty;

        if (count > Array.MaxLength)
            throw new PanicException($"runtime error: zero-size slice of length {count} exceeds the {Array.MaxLength}-element ceiling a managed span can address");

        return new Span<T>(AllocationCounter.NewArray<T>((int)count));
    }

    public slice<T> Append(T[] elems)
    {
        return Append(this, elems);
    }

    public slice<T> Clone()
    {
        return this; // a slice is a view over its backing array; copying the header is Go's s2 := s
    }

    /// <summary>
    /// Gets an allocation-free enumerator over the slice's VALUES, the element type a collection expression
    /// <c>[1, 2, 3]</c> builds a slice from: <c>foreach (var v in s)</c>.
    /// </summary>
    /// <remarks>
    /// Go's <c>for i, v := range s</c> is <c>foreach (var (i, v) in range(s))</c>: the pairs come from
    /// <see cref="builtin.range{T}(slice{T})"/>, whose <see cref="RangeEnumerator"/> is the same allocation-free
    /// struct this enumerator is (docs/PLAN-collection-expressions.md, ruled 2026-11-05). Both are concrete
    /// structs because C#'s <c>foreach</c> binds <c>GetEnumerator</c> by pattern before any interface, so a loop
    /// enumerates with zero heap traffic.
    /// </remarks>
    public Enumerator GetEnumerator()
    {
        return new Enumerator(this);
    }

    /// <summary>
    /// Allocation-free enumerator over a <see cref="slice{T}"/>'s values.
    /// </summary>
    /// <remarks>
    /// Mutable struct by design: the <c>foreach</c> pattern copies it into a local and drives that copy. It reads
    /// the same window and the same backing as <see cref="RangeEnumerator"/>, which yields the index beside it.
    /// </remarks>
    [Serializable]
    public struct Enumerator : IEnumerator<T>
    {
        private RangeEnumerator m_pairs;

        internal Enumerator(slice<T> slice)
        {
            m_pairs = new RangeEnumerator(slice);
        }

        public readonly T Current => m_pairs.Current.Item2;

        readonly object? IEnumerator.Current => Current;

        public bool MoveNext() => m_pairs.MoveNext();

        void IEnumerator.Reset()
        {
            IEnumerator pairs = m_pairs;
            pairs.Reset();
            m_pairs = (RangeEnumerator)pairs;
        }

        public readonly void Dispose()
        {
        }
    }

    /// <summary>
    /// What <see cref="builtin.range{T}(slice{T})"/> returns: the slice's (index, value) pairs, Go's
    /// <c>range s</c>, for <c>foreach (var (i, v) in range(s))</c>. The slice header is copied once, when the loop
    /// starts, so the loop reads the length Go reads once; the elements are read live, as Go's are.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public readonly struct RangeOver
    {
        private readonly slice<T> m_slice;

        internal RangeOver(slice<T> slice)
        {
            m_slice = slice;
        }

        public RangeEnumerator GetEnumerator() => new(m_slice);
    }

    /// <summary>
    /// Allocation-free (index, value) enumerator over a <see cref="slice{T}"/>: the loop
    /// <c>foreach (var (i, v) in range(s))</c> drives.
    /// </summary>
    /// <remarks>
    /// Mutable struct by design — the <c>foreach</c> pattern copies it into a local and drives that
    /// copy, which is how the loop stays allocation-free. It implements
    /// <see cref="IEnumerator{T}"/> so interface-typed consumers still bind; those paths box the struct.
    /// </remarks>
    [Serializable]
    [EditorBrowsable(EditorBrowsableState.Never)] public struct RangeEnumerator : IEnumerator<(nint, T)>
    {
        private readonly T[] m_array;
        private readonly nuint m_nativeBase; // 0 = managed backing; else the aliased memory's base
        private readonly nint m_start;
        private readonly nint m_end;
        private nint m_current;

        internal RangeEnumerator(slice<T> slice)
        {
            // A nil slice (null m_array) enumerates as zero elements — Go's `range nil` — via the
            // zero start/end window; the backing array is never indexed.
            m_array = slice.m_array;
            m_nativeBase = slice.m_nativeBase;
            m_start = slice.m_low;
            m_end = m_start + slice.m_length;
            m_current = m_start - 1;
        }

        // The window offsets are element indices against whichever backing the slice carries, so
        // ranging a native-backed slice reads the mapping — the same discriminant the indexer uses
        // (design §2.3's table row for range).
        public readonly (nint, T) Current
        {
            get
            {
                // A zero-size element is the same value at every index (see ZeroSizeElementRef), and
                // its slice has no backing to read — `for range make([]struct{}, n)` is a counted
                // loop in Go and is one here.
                if (GoZeroSizeFacts<T>.IsZeroSize)
                    return (m_current - m_start, GoZeroSizeFacts<T>.Storage[0]);

                if (m_nativeBase != 0)
                {
                    // A native struct window's element is read by value (see NativeStructValueAt).
                    if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                        return (m_current - m_start, NativeStructValueAt(m_nativeBase, m_current));

                    unsafe
                    {
                        RefuseNoUserMemory(m_nativeBase);
                        return (m_current - m_start,
                            Unsafe.Read<T>((void*)(m_nativeBase + (nuint)m_current * (nuint)Unsafe.SizeOf<T>())));
                    }
                }

                return (m_current - m_start, m_array[m_current]);
            }
        }

        readonly object? IEnumerator.Current => Current;

        public bool MoveNext()
        {
            if (m_current >= m_end)
                return false;

            m_current++;
            return m_current < m_end;
        }

        void IEnumerator.Reset()
        {
            m_current = m_start - 1;
        }

        public readonly void Dispose()
        {
        }
    }

    public override string ToString()
    {
        return $"[{string.Join(" ", (IEnumerable<T>)Reslice(0, Math.Min(Length, 20)))}{(Length > 20 ? " ..." : "")}]";
    }

    public override int GetHashCode()
    {
        // Backing identity: the managed array's, or the native base's — one or the other is always
        // the thing two headers share when they name the same storage.
        return (m_nativeBase != 0 ? m_nativeBase.GetHashCode() : m_array.GetHashCode()) ^ (int)m_low ^ (int)m_length;
    }

    public override bool Equals(object? obj)
    {
        return obj switch
        {
            slice<T> slice => Equals(slice),
            array<T> array => Equals(array),
            ISlice<T> slice => Equals(slice),
            IArray<T> array => Equals(array),
            ISlice slice => Equals(slice),
            IArray array => Equals(array),
            _ => false
        };
    }

    public bool Equals(ISlice? other)
    {
        IStructuralEquatable equatable = Source;
        return equatable.Equals(other?.Source, EqualityComparer<object[]>.Default);
    }

    public bool Equals(ISlice<T>? other)
    {
        IStructuralEquatable equatable = Source;
        return equatable.Equals(other?.Source, EqualityComparer<T[]>.Default);
    }

    public bool Equals(slice<T> other)
    {
        IStructuralEquatable equatable = Source;
        return equatable.Equals(other.Source, EqualityComparer<T[]>.Default);
    }

    public bool Equals(IArray? other)
    {
        IStructuralEquatable equatable = Source;
        return equatable.Equals(other?.Source, EqualityComparer<object[]>.Default);
    }

    public bool Equals(IArray<T>? other)
    {
        IStructuralEquatable equatable = Source;
        return equatable.Equals(other?.Source, EqualityComparer<T[]>.Default);
    }

    #region [ Operators ]

    // Enable implicit conversions between slice<T> and T[]
    public static implicit operator slice<T>(T[] value)
    {
        return new slice<T>(value);
    }

    public static implicit operator slice<T>(Span<T> value)
    {
        return new slice<T>(value);
    }

    public static implicit operator slice<T>(ReadOnlySpan<T> value)
    {
        return new slice<T>(value);
    }

    public static implicit operator slice<T>(Memory<T> value)
    {
        return new slice<T>(value);
    }

    public static implicit operator slice<T>(ReadOnlyMemory<T> value)
    {
        return new slice<T>(value);
    }

    // A detached copy, charged through the door Source itself uses.
    public static implicit operator T[](slice<T> value)
    {
        return AllocationCounter.CopyOf<T>(value.ToSpan());
    }

    // Enable implicit conversions between slice<T> and array<T>
    public static implicit operator slice<T>(array<T> value)
    {
        return new slice<T>(value);
    }

    // A copy of the elements, so an element that owns array storage is copied on its own, as array<T>'s conversion
    // constructor copies it.
    public static implicit operator array<T>(slice<T> value)
    {
        T[] copy = AllocationCounter.CopyOf<T>(value.ToSpan());
        GoElementCopy.CloneElements<T>(copy);

        return new array<T>(copy);
    }

    // slice<T> to slice<T> comparisons — HEADER identity (same backing array reference, window and
    // capacity), matching Go's slice header. Go forbids comparing two slices, so the only converted
    // code that binds this operator is the nil comparison `s == nil`, emitted as `s == default!`
    // (the nil literal renders `default!` in value contexts): header identity against the default
    // header (null, 0, 0, 0) is exactly Go's nil test, TRUE only for a genuinely nil slice — a
    // zero-length view over a real array (`s[:0]`, `[]byte{}`, `[]byte("")`) stays non-nil, which
    // Go distinguishes observably (bytes TestTrim/TestClone). Structural content equality remains
    // on the Equals overloads for C#-side collection use.
    public static bool operator ==(slice<T> a, slice<T> b)
    {
        // The native base joins the header comparison: two native windows are the same slice when
        // they name the same base and window, and a native-backed slice is never == a managed one
        // (nor == nil, whose base is 0 with an empty backing — the nil test stays exact).
        return a.m_nativeBase == b.m_nativeBase && (a.m_nativeBase != 0 || ReferenceEquals(a.m_array, b.m_array)) &&
               a.m_low == b.m_low && a.m_length == b.m_length && a.m_capacity == b.m_capacity;
    }

    public static bool operator !=(slice<T> a, slice<T> b)
    {
        return !(a == b);
    }

    // slice<T> to ISlice comparisons
    public static bool operator ==(ISlice? a, slice<T> b)
    {
        return a?.Equals(b) ?? false;
    }

    public static bool operator !=(ISlice? a, slice<T> b)
    {
        return !(a == b);
    }

    public static bool operator ==(slice<T> a, ISlice? b)
    {
        return a.Equals(b);
    }

    public static bool operator !=(slice<T> a, ISlice? b)
    {
        return !(a == b);
    }

    // slice<T> to nil comparisons — REPRESENTATION nilness: a nil slice is exactly the default
    // header (null backing array). Go distinguishes nil from a non-nil empty slice (`[]byte{}`,
    // `make([]T, 0)`, `s[:0]` — all non-nil with a real backing array), and the previous
    // `Length == 0 && Capacity == 0` test misclassified every zero-length zero-capacity view
    // (`s[len(s):]` of a full slice, an empty literal) as nil. Every golib construction path
    // maintains the invariant nil ⟺ m_array is null — see the nil-vs-empty identity enumeration
    // in docs/ConversionStrategies-Reference.md.
    public static bool operator ==(slice<T> slice, NilType _)
    {
        // Deferred to IsNil so the operator and the interface member cannot drift apart: the
        // converter binds the operator at a concrete site and the member at a type-parameter one,
        // and the two must answer identically or the same Go source means different things.
        return slice.IsNil;
    }

    public static bool operator !=(slice<T> slice, NilType nil)
    {
        return !(slice == nil);
    }

    public static bool operator ==(NilType nil, slice<T> slice)
    {
        return slice == nil;
    }

    public static bool operator !=(NilType nil, slice<T> slice)
    {
        return slice != nil;
    }

    public static implicit operator slice<T>(NilType _)
    {
        return default;
    }

    #endregion

    #region [ Interface Implementations ]

    object ICloneable.Clone()
    {
        return MemberwiseClone();
    }

    ISlice ISlice.Append(object[] elems)
    {
        // The Cast/ToArray materialization is this method's own allocation, distinct from whatever
        // Append then allocates to grow; the LINQ iterator behind it is BCL-internal and uncharged.
        return Append(AllocationCounter.Materialize(elems.Cast<T>()));
    }

    ISlice<T> ISlice<T>.Append(params T[] elems)
    {
        return Append(elems);
    }

    ISlice<T> ISlice<T>.this[Range range] => this[range];

    // IByteSeq<slice<T>, T> — models Go's `string | []byte` union constraint. Length implicitly
    // implements IByteSeq.Length, and the public slice<T> range indexer implicitly implements the
    // self-referential IByteSeq<slice<T>, T>.this[Range] — so a generic body's sub-slice stays a
    // slice<T> instead of boxing into the interface. Only the element indexers need an explicit
    // form, to expose slice<T>'s `ref T` indexer as the interface's by-value read. The spread is
    // explicit too: the interface's is read-only (see IByteSeq<T>.ꓸꓸꓸ), while slice<T>'s own public
    // spread stays the writable Span<T> a Go []byte is.
    T IByteSeq<T>.this[nint index] => this[index];

    T IByteSeq<T>.this[ulong index] => this[index];

    ReadOnlySpan<T> IByteSeq<T>.ꓸꓸꓸ => ToSpan();

    // The sentinel-free sub-slice of a `string | []byte` body (IByteSeq<TSelf, T>.slice). Explicit: C# forbids a
    // member named like its enclosing type, so slice<T>'s own `.slice(…)` is the SliceExtensions pair.
    slice<T> IByteSeq<slice<T>, T>.slice(nint low) => Reslice(low, m_length);

    slice<T> IByteSeq<slice<T>, T>.slice(nint low, nint high) => Reslice(low, high);

    // The union member a slice IS (IByteSeq<T>.TryGetSlice): `[]byte(s)` returns this same window, sharing the backing.
    bool IByteSeq<T>.TryGetSlice(out slice<T> window)
    {
        window = this;
        return true;
    }

    bool IByteSeq<T>.TryGetString(out @string value)
    {
        value = default;
        return false;
    }

    ISlice<T> ISlice<T>.Slice(int start, int length) => Slice(start, length);

    ISlice<T> ISlice<T>.Slice(nint start, nint length) => Slice(start, length);

    Array IArray.Source => Source;

    object? IArray.this[nint index]
    {
        get => this[index];
        set => this[index] = (T)value!;
    }

    T IList<T>.this[int index]
    {
        get => this[index];
        set
        {
            if (index < 0 || index >= m_length)
                throw new ArgumentOutOfRangeException(nameof(index));

            // The IList<T> setter reaches the same storage the Go indexer does — a native window
            // writes the mapping (design §2.3).
            this[(nint)index] = value;
        }
    }

    int IList<T>.IndexOf(T item)
    {
        return (int)SpanLength(IndexOf(item));
    }

    void IList<T>.Insert(int index, T item)
    {
        throw new NotSupportedException();
    }

    void IList<T>.RemoveAt(int index)
    {
        throw new NotSupportedException();
    }

    int IReadOnlyCollection<T>.Count => (int)SpanLength(m_length);

    T IReadOnlyList<T>.this[int index] => this[index]; // the ref indexer is already m_low-relative

    bool ICollection<T>.IsReadOnly => false;

    int ICollection<T>.Count => (int)SpanLength(m_length);

    void ICollection<T>.Add(T item)
    {
        throw new NotSupportedException();
    }

    bool ICollection<T>.Contains(T item)
    {
        return Contains(item);
    }

    void ICollection<T>.Clear()
    {
        throw new NotSupportedException();
    }

    bool ICollection<T>.Remove(T item)
    {
        throw new NotSupportedException();
    }

    IEnumerator<T> IEnumerable<T>.GetEnumerator()
    {
        return new SliceEnumerator(this);
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        return new SliceEnumerator(this);
    }

    [Serializable]
    private sealed class SliceEnumerator : IEnumerator<T>
    {
        private readonly T[] m_array;
        private readonly nuint m_nativeBase; // 0 = managed backing (see the struct RangeEnumerator)
        private readonly nint m_start;
        private readonly nint m_end;
        private nint m_current;

        internal SliceEnumerator(slice<T> slice)
        {
            // A nil slice (null m_array) enumerates as zero elements — Go's `range nil` — via the
            // zero start/end window; the backing array is never indexed. (Non-nil ⟺ m_array is
            // present, so the old corrupt-state guard here had no remaining reachable case.)
            m_array = slice.m_array;
            m_nativeBase = slice.m_nativeBase;
            m_start = slice.m_low;
            m_end = m_start + slice.m_length;
            m_current = m_start - 1;
        }

        public bool MoveNext()
        {
            if (m_current >= m_end)
                return false;

            m_current++;
            return m_current < m_end;
        }

        public T Current
        {
            get
            {
                if (m_current < m_start)
                    throw new InvalidOperationException("slice enumeration not started.");

                if (m_current >= m_end)
                    throw new InvalidOperationException("slice enumeration has ended.");

                // Zero-size elements: the shared value, never a backing read (see the struct
                // RangeEnumerator's Current).
                if (GoZeroSizeFacts<T>.IsZeroSize)
                    return GoZeroSizeFacts<T>.Storage[0];

                if (m_nativeBase != 0)
                {
                    if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                        return NativeStructValueAt(m_nativeBase, m_current);

                    unsafe
                    {
                        RefuseNoUserMemory(m_nativeBase);
                        return Unsafe.Read<T>((void*)(m_nativeBase + (nuint)m_current * (nuint)Unsafe.SizeOf<T>()));
                    }
                }

                return m_array[m_current];
            }
        }

        object? IEnumerator.Current => Current;

        void IEnumerator.Reset()
        {
            m_current = m_start - 1;
        }

        public void Dispose()
        {
        }
    }

    #endregion

    /// <inheritdoc />
    /// <summary>
    /// Wraps an existing slice as itself — the <see cref="ISliceWrap{TSelf, T}"/> identity for
    /// the base slice type (named-slice wrappers wrap the window in their own type instead).
    /// </summary>
    /// <param name="source">Slice window to wrap.</param>
    /// <returns>The same window.</returns>
    public static slice<T> Wrap(in slice<T> source)
    {
        return source;
    }

    // p2 is -1 where make<T> was given no capacity, so this names the constructor that reads it so.
    public static slice<T> Make(nint p1 = 0, nint p2 = -1)
    {
        return new slice<T>(p1, p2, 0);
    }

    public static slice<T> From<TSource>(TSource[]? array)
    {
        if (array is null)
            return new slice<T>(Array.Empty<T>());

        if (array is T[] baseTypeArray)
            return new slice<T>(baseTypeArray);

        baseTypeArray = AllocationCounter.NewArray<T>(array.Length);

        for (int i = 0; i < array.Length; i++)
            baseTypeArray[i] = (T)TypeExtensions.ConvertToType((IConvertible)array[i]!);

        return baseTypeArray;
    }

    // ReadOnlySpan, not Span: this body only READS elems (Length, CopyTo, elems[0]), and the wider
    // parameter is what lets the constrained `append` over a ReadOnlySpan reach it directly instead
    // of materializing an array to get here. A Span argument converts implicitly, so every existing
    // caller binds unchanged — and widening the EXISTING overload rather than adding one beside it
    // is deliberate: two params-span overloads would put an ambiguity (CS0121) in front of every
    // collection-expression call site in the corpus, which is a bad trade for a parameter type.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static slice<T> Append(in slice<T> slice, params ReadOnlySpan<T> elems)
    {
        // The hot arm, inline: a managed backing with room for the new elements, which Go appends in place. The full body
        // below carries the zero-size, nil, native-backing and growth arms, so no JIT inlines it without a trusted
        // profile, and Native AOT has none: there a hot append loop paid a call per append. This arm writes exactly what
        // the full body's within-capacity arm writes, so every other case (an empty append, an element that owns array
        // storage) goes there unchanged.
        if (!GoZeroSizeFacts<T>.IsZeroSize && !GoElementCopy.ElementOwnsStorage<T>() && slice.m_nativeBase == 0 && slice.m_array is not null &&
            elems.Length != 0 && elems.Length <= slice.Available)
        {
            T[] array = slice.m_array;
            nint high = slice.High;

            if (elems.Length == 1)
                array[high] = elems[0];
            else
                elems.CopyTo(new Span<T>(array, (int)high, elems.Length));

            return new slice<T>(array, slice.m_low, high + elems.Length, slice.m_low + slice.m_capacity, false);
        }

        return Append(slice, elems, elemsAreCopies: true);
    }

    /// <summary>
    /// Go's <c>append(s, t...)</c> with a spread whose elements are another slice's (a window, a named slice, a variadic
    /// pack): each element that owns array storage is copied as it lands, where append's element LIST arrives already
    /// copied (the converter passes <c>x.Clone()</c>).
    /// </summary>
    internal static slice<T> AppendSpread(in slice<T> slice, ReadOnlySpan<T> elems)
    {
        return Append(slice, elems, elemsAreCopies: false);
    }

    // elemsAreCopies: the elements are values of their own: new storage takes them as they are, and an existing slot copies
    // each into its own (GoElementCopy.StoreInto). Otherwise they are another slice's, and an element that owns array storage
    // would carry it along and leave two slices holding one inner array: within capacity each is copied INTO its slot
    // (GoElementCopy.CopyInto, as copy() writes), and into new storage each is copied on its own (CloneInto). The old
    // elements a growth moves are always copied on their own: the old slice still holds them. For any other element
    // type both are the span copies they were (per-T constants the JIT folds).
    private static slice<T> Append(in slice<T> slice, ReadOnlySpan<T> elems, bool elemsAreCopies)
    {
        // Go's append with nothing to add returns s ITSELF (no growth is needed, so the same
        // header comes back): nil stays nil and a non-nil empty stays that same non-nil empty —
        // `append([]byte{}, b...)` with an empty b (bytes.Clone) must return the non-nil literal,
        // never launder identity through a fresh allocation.
        if (elems.Length == 0)
            return slice;

        T[] newArray;

        // Appending zero-size elements moves no bytes — Go's own growslice special-cases
        // `et.Size_ == 0` to bump the length and return the same (zerobase) data pointer — so the
        // whole operation is the length/capacity arithmetic. Doing it here rather than falling
        // through keeps a `make([]struct{}, n)` slice from ever needing storage it has no reason to
        // own. Go's zero-size growslice returns cap = len, so a grown zero-size slice has exactly
        // its new length as capacity.
        if (GoZeroSizeFacts<T>.IsZeroSize)
        {
            nint zeroSizeLength = slice.m_length + elems.Length;

            // Within capacity: the same window, one longer — the in-place arm, with no place to write.
            if (slice != nil && elems.Length <= slice.Available)
                return new slice<T>(GoZeroSizeFacts<T>.Storage, slice.m_low, slice.m_low + zeroSizeLength, slice.m_low + slice.m_capacity);

            // Nil source or beyond capacity: Go reallocates and DETACHES, so the result starts at
            // offset 0 exactly as the backed path's fresh array does.
            return new slice<T>(GoZeroSizeFacts<T>.Storage, 0, zeroSizeLength, zeroSizeLength);
        }

        // A nil slice grows through growslice like any other: the first backing is the size class of
        // what was appended (append([]byte(nil), 1) has cap 8), not the exact length.
        if (slice == nil)
        {
            nint firstCapacity = GrowCapacity(slice, elems.Length, AppendedElemDims(elems));
            newArray = AllocationCounter.NewArray<T>(firstCapacity);
            GoMemProfile.Charge<T>(newArray, firstCapacity, GoAllocEntry.GrowSlice);
            MoveIn(elems, newArray, elemsAreCopies);
            return new slice<T>(newArray, 0, elems.Length);
        }

        if (elems.Length <= slice.Available)
        {
            // Within capacity: Go appends IN PLACE into the shared backing — the writes are
            // visible to every slice sharing it — and the result is the same view, one longer.
            // A native backing appends into the mapping itself: the capacity window over native
            // memory is storage like any other (design §2.3).
            if (slice.m_nativeBase != 0)
            {
                // A native struct window takes no write: the elements would land in bytes that are not a T's.
                if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                    throw StructWindowRefusal("append within capacity");

                unsafe
                {
                    elems.CopyTo(new Span<T>(slice.NativeElementPointer(slice.m_length), elems.Length));
                }

                return new slice<T>(slice.m_nativeBase, slice.m_low, slice.High + elems.Length, slice.m_low + slice.m_capacity, slice.m_array);
            }

            // Single-element append is the dominant Go idiom — store directly instead of span-copying.
            if (!elemsAreCopies)
                GoElementCopy.CopyInto(elems, new Span<T>(slice.m_array, (int)slice.High, elems.Length));
            else if (elems.Length == 1 && !GoElementCopy.ElementOwnsStorage<T>())
                slice.m_array[slice.High] = elems[0];
            else
                GoElementCopy.StoreInto(elems, new Span<T>(slice.m_array, (int)slice.High, elems.Length));

            return new slice<T>(slice.m_array, slice.m_low, slice.High + elems.Length, slice.m_low + slice.m_capacity);
        }

        // Beyond capacity: reallocate and DETACH from the original backing, like Go — and for a
        // native backing this is the design's §2.3 answer verbatim: the new backing is MANAGED,
        // writes through the grown slice stop reaching the mapping, and the original slice still
        // aliases it. The mapping plays the role of "the old array" in Go's own spec.
        nint newCapacity = GrowCapacity(slice, slice.Length + elems.Length, AppendedElemDims(elems));
        newArray = AllocationCounter.NewArray<T>(newCapacity);
        GoMemProfile.Charge<T>(newArray, newCapacity, GoAllocEntry.GrowSlice);

        // A native struct window's old elements move into the Go memory by value.
        GoElementCopy.CloneInto<T>(slice.IsNativeStructWindow ? slice.NativeStructValues() : slice.ToSpan(), newArray.AsSpan(0, (int)slice.Length));
        MoveIn(elems, newArray.AsSpan((int)slice.Length), elemsAreCopies);

        return new slice<T>(newArray, 0, slice.Length + elems.Length);
    }

    // Appended elements into new storage: as they are when they are copies already, else each copied on its own. What the
    // storage holds past them is spare capacity, zero as Go's is.
    private static void MoveIn(ReadOnlySpan<T> elems, Span<T> destination, bool elemsAreCopies)
    {
        if (GoElementCopy.ZeroIsBuilt<T>())
            GoElementCopy.ZeroSpare(destination[elems.Length..], elems[0]);

        if (elemsAreCopies)
            elems.CopyTo(destination);
        else
            GoElementCopy.CloneInto(elems, destination);
    }

    // A slice-typed spread operand's elements appended to slice: the window arm of the ISlice<T> form below, and
    // the whole of builtin.appendꓸꓸꓸ's exact slice<T> overload, which reaches it with no box.
    internal static slice<T> AppendWindow(in slice<T> slice, in slice<T> window)
    {
        // Zero-size elements move no bytes, and their windows are the one place a LENGTH can
        // legitimately exceed every span (`make([]struct{}, math.MaxInt)` is legal Go —
        // slices' own TestConcat_too_large drives exactly these through Concat's Grow): route
        // by arithmetic before any span form, mirroring the span core's own zero-size arm.
        if (GoZeroSizeFacts<T>.IsZeroSize)
        {
            nint zeroAdded = window.m_length;

            if (zeroAdded == 0)
                return slice;

            nint zeroLength = slice.m_length + zeroAdded;

            if (slice != nil && zeroAdded <= slice.Available)
                return new slice<T>(GoZeroSizeFacts<T>.Storage, slice.m_low, slice.m_low + zeroLength, slice.m_low + slice.m_capacity);

            // Go's zero-size growslice: cap = len, which also holds for the giant lengths only
            // zero-size elements can reach.
            return new slice<T>(GoZeroSizeFacts<T>.Storage, 0, zeroLength, zeroLength);
        }

        // A native struct window spread into append is read by value (append copies its elements).
        if (window.IsNativeStructWindow)
            return AppendSpread(slice, window.NativeStructValues());

        if (!GoSliceLimit.LongerThanAnySpan(window.m_length))
            return AppendSpread(slice, window.ToSpan());

        // A native window longer than any span fits within the capacity of another native window alone. No managed
        // backing holds it, and Go's growslice answers a request it cannot meet with this panic.
        if (slice.m_nativeBase == 0 || window.m_length > slice.Available)
            throw RuntimeErrorPanic.GrowSliceLenOutOfRange();

        slice<T> longer = slice.Reslice(0, slice.m_length + window.m_length);
        MoveNative(longer.Reslice(slice.m_length, longer.m_length), window, window.m_length);
        return longer;
    }

    // The SLICE-SHAPED SPREAD route (the Span int32-ceiling arc): `append(s, t...)` arrives with
    // the operand AS THE SLICE IT IS instead of projected through `.ꓸꓸꓸ` to a Span at the call
    // boundary. The window's own span still serves the copy wherever a span can express it — a
    // managed backing is int-bounded by T[] by construction — so the allocation count and the
    // in-place/grow behavior are byte-identical to the span core; what changes is the boundary:
    // lengths stay nint end to end, and a window no span can express (a native backing past the
    // int ceiling) meets Go's own `len out of range` panic from the growth arithmetic instead of
    // an ArgumentOutOfRange from span construction. A FOREIGN ISlice<T> (a named-slice wrapper
    // reaching here through the boxed interface) has no zero-copy window to lend and is copied
    // element-by-element through its ref indexer — grow-once, allocation-exact, nint-indexed.
    public static slice<T> Append(in slice<T> slice, ISlice<T>? elems)
    {
        if (elems is null)
            return slice;

        if (elems is slice<T> window)
            return AppendWindow(slice, window);

        // A named-slice wrapper (or any foreign ISlice<T>): its own spread property is the same
        // zero-copy window projection the call boundary used to make — one interface call, now
        // inside the core, where the slice-shaped fast path above no longer pays it. Managed
        // backings are int-bounded by construction, so the span expresses every wrapper window
        // and the allocation count is byte-identical to the old boundary's.
        return AppendSpread(slice, (ReadOnlySpan<T>)elems.ꓸꓸꓸ);
    }

    // REC-C §B (docs/phase4/DESIGN-slice-idiom-allocations.md), Go's EXTENDSLICE:
    // `append(x, make([]T, n)...)` grows x by n zero elements without materialising the make --
    // Go's compiler recognises the shape and never allocates it, which is why slices.Grow can say
    // "this expression allocates only once". The converter emits `appendꓸꓸꓸ(x, makeꓸꓸꓸ<T>(n))`
    // for it, landing here.
    //
    // Every arm mirrors what `Append(x, <n zeroes>)` does, so the rewrite moves no cap() and no
    // aliasing: the zero-size arm is Append(ISlice)'s (cap = len, Go's zero-size growslice), a nil x
    // grows through GrowCapacity as the span core's does, the in-place arm writes the n elements of the
    // SHARED backing -- to zero, as Go clears them (the region beyond len may hold stale values from an
    // earlier, longer window) -- and the growing arm takes GrowCapacity and detaches, as the span core
    // does. The one thing that differs is the make's own backing, which no longer exists.
    //
    // An element whose zero value must be built gets one in every new slot. A generic body (slices.Grow, slices.Insert)
    // names no array length, so an unnamed array's comes from the slice: from an element, else from its record. A nil
    // slice has neither, and its elements stay default(array<E>), of length 0.
    internal static slice<T> AppendZeroed(in slice<T> slice, nint count)
    {
        if (count == 0)
            return slice;

        if (GoZeroSizeFacts<T>.IsZeroSize)
        {
            nint zeroLength = slice.m_length + count;

            if (slice != nil && count <= slice.Available)
                return new slice<T>(GoZeroSizeFacts<T>.Storage, slice.m_low, slice.m_low + zeroLength, slice.m_low + slice.m_capacity);

            return new slice<T>(GoZeroSizeFacts<T>.Storage, 0, zeroLength, zeroLength);
        }

        T[] newArray;

        if (slice == nil)
        {
            nint firstCapacity = GrowCapacity(slice, count);
            newArray = AllocationCounter.NewArray<T>(firstCapacity);
            GoMemProfile.Charge<T>(newArray, firstCapacity, GoAllocEntry.GrowSlice);

            if (GoElementCopy.ZeroIsBuilt<T>())
                GoElementCopy.ZeroSpare<T>(newArray, default!);

            return new slice<T>(newArray, 0, count);
        }

        if (count <= slice.Available)
        {
            if (slice.m_nativeBase != 0)
            {
                if (System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>())
                    throw StructWindowRefusal("append within capacity");

                slice<T> grown = new(slice.m_nativeBase, slice.m_low, slice.High + count, slice.m_low + slice.m_capacity, slice.m_array);
                grown.ClearNative(slice.m_length);
                return grown;
            }

            Span<T> cleared = new(slice.m_array, (int)slice.High, (int)count);

            if (GoElementCopy.ZeroIsBuilt<T>())
                GoElementCopy.ZeroSpare(cleared, ElementLike(slice, out _));

            builtin.clear(cleared);

            return new slice<T>(slice.m_array, slice.m_low, slice.High + count, slice.m_low + slice.m_capacity);
        }

        T like = ElementLike(slice, out nint[]? elemDims);
        nint newCapacity = GrowCapacity(slice, slice.Length + count, elemDims);
        newArray = AllocationCounter.NewArray<T>(newCapacity);
        GoMemProfile.Charge<T>(newArray, newCapacity, GoAllocEntry.GrowSlice);

        // A struct window's elements are decoded out of C memory (NativeStructValues), never spanned.
        GoElementCopy.CloneInto<T>(slice.IsNativeStructWindow ? slice.NativeStructValues() : slice.ToSpan(), newArray.AsSpan(0, (int)slice.Length));

        if (GoElementCopy.ZeroIsBuilt<T>())
            GoElementCopy.ZeroSpare(newArray.AsSpan((int)slice.Length), like);

        return new slice<T>(newArray, 0, slice.Length + count);
    }

    // An element of the slice's shape, and its array dims: an unnamed array's length is no part of T. Default, and null
    // dims, for any other element type and for a slice that does not know the length.
    private static T ElementLike(in slice<T> slice, out nint[]? dims)
    {
        dims = null;

        if (!GoGrowthFacts<T>.SizedByValue)
            return default!;

        if (slice.Length > 0)
        {
            dims = GoGrowthFacts<T>.ValueDims(slice[0]);
            return slice[0];
        }

        dims = GoReflect.SliceElemArrayDims(slice);
        return dims is { Length: > 0 } ? (T)GoReflect.MakeSizedArray(typeof(T), dims, 0) : default!;
    }

    public static slice<T> Append(in slice<T> slice, params T[] elems)
    {
        return Append(slice, elems.AsSpan());
    }

    // Go's growslice for an element type with storage: nextslicecap, then the allocator's size class for
    // the element's Go size (GoGrowthFacts<T>.RoundUpCapacity), so cap() reads exactly what Go's would after
    // any growth. A grown length no managed T[] can hold is Go's own recoverable "growslice: len out of
    // range" (CENSUS-golib-int32-narrowings E1), and one that fits clamps the capacity to that ceiling (Go
    // would over-allocate past it; here that capacity does not exist), so an append that fits never escapes
    // as the CLR's OutOfMemoryException.
    //
    // elemDims is the array dims of an appended element when T is an unnamed array (GoGrowthFacts<T>.SizedByValue):
    // array<E> is one C# type for every [N]E, so the Go size comes from the value, never from T. Growth appends
    // at least one element, and every array<E> value carries its length. AppendZeroed has none to read and takes the
    // slice's own (ElementLike).
    internal static nint GrowCapacity(in slice<T> slice, nint neededLength, nint[]? elemDims)
    {
        // Unsigned: a length past int's own end reads negative, which is Go's test.
        if ((nuint)neededLength > (nuint)Array.MaxLength)
            throw RuntimeErrorPanic.GrowSliceLenOutOfRange();

        nint newCap = GoGrowthFacts<T>.RoundUpCapacity(neededLength, NextSliceCap(neededLength, slice.Capacity), elemDims);

        return Math.Min(newCap, Array.MaxLength);
    }

    // The growth capacity for a caller with no element to read (an unnamed array element then grows unrounded,
    // and is recorded as such).
    internal static nint GrowCapacity(in slice<T> slice, nint neededLength) => GrowCapacity(slice, neededLength, null);

    // The dims GrowCapacity reads for an unnamed array element: those of the first appended element.
    private static nint[]? AppendedElemDims(ReadOnlySpan<T> elems) =>
        GoGrowthFacts<T>.SizedByValue ? GoGrowthFacts<T>.ValueDims(elems[0]) : null;

    // Go's nextslicecap (runtime/slice.go): double below 256 elements of capacity, then step by
    // (newcap + 3*256) / 4, a smooth transition toward x1.25; a need past double the old capacity takes
    // the need itself.
    private static nint NextSliceCap(nint newLen, nint oldCap)
    {
        nint newcap = oldCap;
        nint doublecap = newcap + newcap;

        if (newLen > doublecap)
            return newLen;

        const nint threshold = 256;

        if (oldCap < threshold)
            return doublecap;

        while (true)
        {
            newcap += (newcap + 3 * threshold) >> 2;

            // Also true when newcap overflowed, since newLen is positive.
            if ((nuint)newcap >= (nuint)newLen)
                break;
        }

        return newcap <= 0 ? newLen : newcap;
    }
}

[EditorBrowsable(EditorBrowsableState.Never)] public static partial class SliceExtensions
{
    // slice of a slice helper function — bounds are RELATIVE to the slice (Go semantics; the source
    // slice may itself be an offset view over its backing array), and the result SHARES the backing array:
    //      s = s[:]     => s = s.slice()
    //      s = s[2:]    => s = s.slice(2)
    //      s = s[3:5]   => s = s.slice(3, 5)
    //      s = s[:4]    => s = s.slice(0, 4)   // Go's omitted low IS 0
    //      s = s[1:3:5] => s = s.slice(1, 3, 5) // Full slice expression
    //
    // Every arity is EXPLICIT and no bound is a sentinel (S-c R1-A, docs/phase4/DESIGN-slice-bounds-r1a.md). The
    // optional-parameter form this family replaced read -1 as "omitted", so a RUNTIME -1 in `s[neg:2:5]` silently
    // became `s[0:2:5]` where Go panics `[-1::]`. Now every nint value is a bound: a negative one panics as Go's does,
    // and a bound past int32 is checked at its full value.
    public static slice<T> slice<T>(this in slice<T> slice)
    {
        return slice.Reslice(0, slice.Length, slice.Capacity);
    }

    public static slice<T> slice<T>(this in slice<T> slice, nint low)
    {
        return slice.Reslice(low, slice.Length);
    }

    public static slice<T> slice<T>(this in slice<T> slice, nint low, nint high)
    {
        return slice.Reslice(low, high);
    }

    public static slice<T> slice<T>(this in slice<T> slice, nint low, nint high, nint max)
    {
        return slice.Reslice(low, high, max);
    }

    // slice of a C# array helper function — Go slicing always produces a SHARED view over the array
    // (never a copy); max (the full-slice-expression bound) restricts capacity below the array's end.
    // A C# array stands for a Go ARRAY, so every bound is checked against its LENGTH.
    public static slice<T> slice<T>(this T[] array)
    {
        return new slice<T>(array, 0, array.Length, array.Length);
    }

    public static slice<T> slice<T>(this T[] array, nint low)
    {
        return array.slice(low, array.Length);
    }

    public static slice<T> slice<T>(this T[] array, nint low, nint high)
    {
        if ((nuint)high > (nuint)array.Length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, array.Length);

        return new slice<T>(array, low, high, array.Length);
    }

    public static slice<T> slice<T>(this T[] array, nint low, nint high, nint max)
    {
        if (low < 0 || high < low || max < high || max > array.Length)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, max, array.Length);

        return new slice<T>(array, low, high, max);
    }

    // slice from a Span helper function — in practice the one emission for a VARIADIC parameter's
    // incoming pack: the converter renders `func f(xs ...T)` as `params ꓸꓸꓸT xsʗp` over a Span<T>
    // and opens the body with `var xs = xsʗp.slice();` (visitFuncDecl / convFuncLit).
    //
    // NIL-NESS CROSSES THIS BOUNDARY, and used to be lost here. Go's zero-argument variadic call
    // materializes the NIL slice, not an empty one — `func cSeq(o ...uintptr) …; cSeq()` gives
    // `o == nil` — and Go code reads that difference back (`o == nil`, and reflect.DeepEqual, which
    // separates nil from empty; unique/clone_test does exactly this). The copy below laundered it:
    // ReadOnlySpan<T>.ToArray() answers Array.Empty<T>() for an empty span, and a NON-NULL backing
    // array is precisely what makes a slice<T> non-nil, so every zero-argument variadic call — and
    // every spread of a nil slice — produced `[]T{}` where Go produces nil.
    //
    // The discriminant is the span's DATA REFERENCE, which is null exactly when Go's slice header's
    // data pointer is nil. That is not a new rule: it is the same one slice<T> itself uses
    // (`m_array is null` ⟺ nil), read one level down. Measured across every shape that reaches here:
    //
    //   zero-argument variadic call      -> null ref   (Roslyn passes default(Span<T>))   Go: nil
    //   spread of a nil slice            -> null ref   (ToSpan of a null backing)         Go: nil
    //   spread of []T{} / make([]T, 0)   -> real ref   (Array.Empty<T> is an object)      Go: non-nil
    //   spread of x[:0] or x[2:2]        -> real ref   (interior of a real array)         Go: non-nil
    //   any non-empty pack               -> real ref                                      Go: non-nil
    //
    // Roslyn's choice of default(Span<T>) for an empty params pack is not language-guaranteed, but
    // the failure mode if it ever changes is a graceful one: the pack would carry a real reference
    // and answer non-nil — today's pre-fix behavior — never a crash and never a nil where Go has
    // storage. The spread half does not depend on the compiler at all; it is golib's own ToSpan.
    //
    // ⚠ One documented gap, from ToSpan rather than from here: a ZERO-SIZE element type (`[]struct{}`)
    // spans as Span<T>.Empty when the length is 0, which has a null reference, so an empty NON-nil
    // slice of a zero-size type reads as nil across a spread. Nothing in the corpus observes it.
    public static slice<T> slice<T>(this Span<T> source)
    {
        // Route the nil case through slice<T>'s own re-slicer rather than the copy: it already
        // answers Go's `nil[0:0] == nil` and panics on any bound that leaves the nil header.
        if (IsNilSpan(source))
            return default(slice<T>).slice();

        return AllocationCounter.CopyOf<T>(source).slice();
    }

    public static slice<T> slice<T>(this Span<T> source, nint low)
    {
        if (IsNilSpan(source))
            return default(slice<T>).slice(low);

        return AllocationCounter.CopyOf<T>(source).slice(low);
    }

    public static slice<T> slice<T>(this Span<T> source, nint low, nint high)
    {
        if (IsNilSpan(source))
            return default(slice<T>).slice(low, high);

        return AllocationCounter.CopyOf<T>(source).slice(low, high);
    }

    public static slice<T> slice<T>(this Span<T> source, nint low, nint high, nint max)
    {
        if (IsNilSpan(source))
            return default(slice<T>).slice(low, high, max);

        return AllocationCounter.CopyOf<T>(source).slice(low, high, max);
    }

    private static bool IsNilSpan<T>(Span<T> source) => source.Length == 0 && Unsafe.IsNullRef(ref MemoryMarshal.GetReference(source));

    // slice of an enumerable helper function. Enumerable.ToArray's result is charged; its discarded growth buffers
    // are BCL-internal.
    public static slice<T> slice<T>(this IEnumerable<T> source)
    {
        T[] elements = AllocationCounter.Materialize(source);

        // The gaps of `[]T{2: x}` in generic code.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(elements);

        return elements.slice();
    }

    public static slice<T> slice<T>(this IEnumerable<T> source, nint low)
    {
        return AllocationCounter.Materialize(source).slice(low);
    }

    public static slice<T> slice<T>(this IEnumerable<T> source, nint low, nint high)
    {
        return AllocationCounter.Materialize(source).slice(low, high);
    }

    public static slice<T> slice<T>(this IEnumerable<T> source, nint low, nint high, nint max)
    {
        return AllocationCounter.Materialize(source).slice(low, high, max);
    }

    // slice of an INDEX-KEYED slice literal whose element's zero value has to be constructed: `[][2]int{2: {1, 2}}` has
    // `[2]int` zeros at 0 and 1. Enumerating a SparseArray yields `default!` for a gap, so the set positions are asked
    // for directly, as the array form does (ArrayExtensions.array(SparseArray, int, Func)).
    public static slice<T> slice<T>(this SparseArray<T> source, Func<T> elementFactory)
    {
        return source.array(source.Count, elementFactory).slice();
    }

    // slice of a Go array helper function — bounds are RELATIVE to the array's own WINDOW, and the
    // window is what bounds them. Every ordinary array spans the whole of its backing store, where
    // that is exactly the T[] overload above; an ALIAS window (array<T>.Alias for `(*[N]T)(s)`,
    // array<T>.AliasPointer for `(*[N]T)(unsafe.Pointer(&s[i]))`) starts at Low, so slicing it
    // through the raw backing addressed the SOURCE's elements rather than the array's — `p[1:3]` of
    // a window over `buf[1:]` yielded buf[1:3] instead of buf[2:4]. The Range indexer already
    // resolved through the window (array<T>.Slice); this is the explicit-bounds path, which the
    // `(*[N]T)(unsafe.Pointer(p))[:n:n]` idiom reaches.
    public static slice<T> slice<T>(this array<T> array)
    {
        return array.slice(0, array.Length, array.Length);
    }

    public static slice<T> slice<T>(this array<T> array, nint low, nint high, nint max)
    {
        nint offset = array.Low;

        if (array.IsMemoryWindow)
            return array[..].Reslice(low, high, max);

        if (offset == 0 && array.Length == array.m_array.Length)
            return array.m_array.slice(low, high, max);

        if (low < 0 || high < low || max < high || max > array.Length)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, max, array.Length);

        return new slice<T>(array.m_array, offset + low, offset + high, offset + max);
    }

    // Go's 2-index a[low:] and a[low:high] over an array (a pointer-to-array dereferences to this) with NO sentinel,
    // checked against the array's LENGTH (goPanicSliceAlen, then goPanicSliceB); see the slice<T> pair above.
    public static slice<T> slice<T>(this array<T> array, nint low)
    {
        return array.Slice2(low, array.Length);
    }

    public static slice<T> slice<T>(this array<T> array, nint low, nint high)
    {
        return array.Slice2(low, high);
    }

    // Go's slice of a POINTER-TO-ARRAY, `p[low:high:max]` with p a `*[N]T`, which Go dereferences for
    // the expression: the converter emits these for an anonymous array's box (`p.slice(…)`), every
    // form a call. A box over NATIVE memory answers its element window (TryGetNativeArrayView) and is
    // sliced there, because it has no array<T> to dereference -- Go's *[N]T over native bytes points at
    // bare elements with no header, and its Value refuses by name: os's createMountPoint,
    // `(*[0xffff]uint16)(unsafe.Pointer(&buf.PathBuffer[0]))[:n:n]` over a reparse buffer viewed through
    // unsafe.Pointer. The window's bounds are the array's LENGTH and its panics the array's texts
    // ("with length"), exactly the checks of the array<T> overloads above. Every other box is
    // dereferenced as `(~p)` was, so a managed array keeps its route, its checks and its nil panic.
    // A box whose elements are native WORDS (a foreign pointer array, NativePointerArrayBox) is sliced by
    // reading the words the slice spans, and no more: [low, max), or [low, high) for the 2-index and 1-index
    // forms, whose capacity is then high - low (see that class's remarks).
    public static slice<T> slice<T>(this ж<array<T>> pointer)
    {
        if (tryNativeArrayView(pointer, out slice<T> view, out INativeWordArray<T>? words))
            return words?.Window(0, words.Length, words.Length) ?? view;

        return (~pointer)[..];
    }

    public static slice<T> slice<T>(this ж<array<T>> pointer, nint low)
    {
        if (tryNativeArrayView(pointer, out slice<T> view, out INativeWordArray<T>? words))
            return words is null ? nativeArraySlice2(view, low, view.Length) : nativeWordSlice2(words, low, words.Length);

        return (~pointer).slice(low);
    }

    public static slice<T> slice<T>(this ж<array<T>> pointer, nint low, nint high)
    {
        if (tryNativeArrayView(pointer, out slice<T> view, out INativeWordArray<T>? words))
            return words is null ? nativeArraySlice2(view, low, high) : nativeWordSlice2(words, low, high);

        return (~pointer).slice(low, high);
    }

    public static slice<T> slice<T>(this ж<array<T>> pointer, nint low, nint high, nint max)
    {
        if (tryNativeArrayView(pointer, out slice<T> view, out INativeWordArray<T>? words))
        {
            if (words is not null)
                return words.Window(low, high, max);

            if (low < 0 || high < low || max < high || max > view.Length)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, max, view.Length);

            return view.slice(low, high, max);
        }

        return (~pointer).slice(low, high, max);
    }

    // The native window of a pointer-to-array; false for every box that is not over native memory (one virtual
    // call answering null). A nil pointer answers false too, so it meets the dereference's nil panic. A view of
    // native WORDS answers through `words`, with `view` unset.
    private static bool tryNativeArrayView<T>(ж<array<T>> pointer, out slice<T> view, out INativeWordArray<T>? words)
    {
        switch (pointer?.TryGetNativeArrayView(typeof(T)))
        {
            case slice<T> native:
                view = native;
                words = null;
                return true;

            case INativeWordArray<T> nativeWords:
                view = default;
                words = nativeWords;
                return true;

            default:
                view = default;
                words = null;
                return false;
        }
    }

    // nativeArraySlice2's checks, over a view of native words.
    private static slice<T> nativeWordSlice2<T>(INativeWordArray<T> words, nint low, nint high)
    {
        if ((nuint)high > (nuint)words.Length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, words.Length);

        return words.Window(low, high, high);
    }

    // array<T>.Slice2's checks over a native window: high against the array's length, then low against high,
    // both unsigned, with the array's text.
    private static slice<T> nativeArraySlice2<T>(slice<T> view, nint low, nint high)
    {
        if ((nuint)high > (nuint)view.Length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, view.Length);

        return view.slice(low, high);
    }

    // Go's 2-index slice of a string LITERAL, which converted code holds as a `"..."u8` span: s[low:] and
    // s[low:high], checked against the literal's length, so an out-of-range bound is Go's panic rather than the
    // span's ArgumentOutOfRangeException.
    public static ReadOnlySpan<byte> slice(this ReadOnlySpan<byte> source, nint low)
    {
        return source.slice(low, source.Length);
    }

    public static ReadOnlySpan<byte> slice(this ReadOnlySpan<byte> source, nint low, nint high)
    {
        if ((nuint)high > (nuint)source.Length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, source.Length);

        return source.Slice((int)low, (int)(high - low));
    }

    // slice of a Go string helper function — bounds are relative to the string's own WINDOW, for the
    // same reason the array<T> overload above bounds them by the array's (see @string.SliceBounds).
    // The 1- and 2-index forms are @string's own instance methods, which return a string; these are the
    // remaining arities, which view the bytes.
    public static ReadOnlySpan<byte> slice(this @string source)
    {
        return source.SliceBounds(0, source.Length, source.Length);
    }

    public static ReadOnlySpan<byte> slice(this @string source, nint low, nint high, nint max)
    {
        return source.SliceBounds(low, high, max);
    }
}
