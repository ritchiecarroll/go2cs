// array.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable UnusedMember.Global
// ReSharper disable InconsistentNaming

using System;
using System.Buffers;
using System.Collections;
using System.Collections.Generic;
using System.Linq;
using System.Runtime.CompilerServices;
using go.golib;
using static go.golib.ArrayHelpers;

namespace go;

[EditorBrowsable(EditorBrowsableState.Never)] public partial interface IArray : IEnumerable, ICloneable
{
    Array? Source { get; }

    nint Length { get; }

    object? this[nint index] { get; set; }

    // Whether an element holds a managed reference, which is what decides whether the data can be pinned
    // (GCHandle refuses such an array). A fact of the element TYPE, answered by IArray<T> below; an
    // implementer of the bare interface keeps the data-pin treatment it always had.
    bool ElementHoldsReferences => false;

    public bool IndexIsValid(nint index)
    {
        return index > -1 && index < Length;
    }
}

// The only generic sequence interface is IEnumerable<T>, so foreach and LINQ see the values. Go's range pairs come
// from builtin.range (RangePairs.cs), as they do for slice<T> and array<T>.
[EditorBrowsable(EditorBrowsableState.Never)] public partial interface IArray<T> : IArray, IEnumerable<T>, IGoReflectSequence
{
    new T[] Source { get; }

    new ref T this[nint index] { get; }

    // An UNSIGNED index into a value whose type is a type parameter, Go's `s[i]` over `S ~[]E` with a uint64 i: C#
    // finds no conversion from ulong to the nint above (CS1503). Every slice, array and named wrapper has this indexer
    // publicly, checking the full value, and it implements this member with no box. The default body is for a wrapper
    // that go2cs-gen wrote before the member existed: without one the type would not load under this golib (CP0006).
    ref T this[ulong index]
    {
        get
        {
            if (index >= (ulong)Length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, Length);

            return ref this[(nint)index];
        }
    }

    Span<T> ꓸꓸꓸ { get; }

    Span<T> ToSpan();

    // Reflect's object-form sequence operations (trim stage 3a; see IGoReflectSequence): the bodies the reflect bridge
    // closed over T with MakeGenericMethod, compiled here for every array, slice and named wrapper the program has.
    Type IGoReflectSequence.ReflectElementType => typeof(T);

    bool IArray.ElementHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    object IGoReflectSequence.ReflectWindow(nint low, nint high) => this switch
    {
        slice<T> s => s.slice(low, high),
        array<T> a => new slice<T>(a, low, high),
        ISlice<T> view => new slice<T>(view).slice(low, high),
        _ => throw new PanicException($"go2cs: SliceWindow: unsupported container {GetType()}")
    };

    object IGoReflectSequence.ReflectWindow(nint low, nint high, nint max) => this switch
    {
        slice<T> s => s.Reslice(low, high, max),
        array<T> a => a[..].Reslice(low, high, max),
        ISlice<T> view => new slice<T>(view).Reslice(low, high, max),
        _ => throw new PanicException($"go2cs: SliceWindow: unsupported container {GetType()}")
    };

    object IGoReflectSequence.ReflectElementAlias(int index) => new ElemRefBox<T>((IArray)this, index);

    object? IGoReflectSequence.ReflectFirstElement() => this[0];

    // Element 0's length, read in place: every array<E> has the same layout whatever E is (the backing
    // reference, then its low and length), so the element is read as an array<byte> and never boxed.
    nint IGoReflectSequence.ReflectFirstArrayLength() =>
        GoArrayElement<T>.IsOneDimArray && Length > 0 ? Unsafe.As<T, array<byte>>(ref this[0]).Length : -1;

    // A nested sized array's fill (GoReflect.MakeSizedArray; trim stage 3c-2a): every element built by `element`, in index
    // order, into this sequence's own backing store. The outer array's member, so it names nothing but its own element
    // type: a member that built a container of its declaring type would be an unbounded generic expansion.
    void IGoReflectSequence.ReflectFill(Func<object> element)
    {
        for (nint i = 0; i < Length; i++)
            this[i] = (T)element();
    }
}

/// <summary>
/// Reflect's object-form operations on a sequence value (<c>GoReflect.SliceWindow</c>, <c>ElementAliasBoxOfValue</c>,
/// the first-element read behind an array's dims), implemented once, generically, by <see cref="IArray{T}"/>'s default
/// members.
/// </summary>
/// <remarks>
/// Trim stage 3a (docs/PLAN-golib-full-trim.md, section 9): the bridge closed a generic helper over the element type
/// with <c>MakeGenericMethod</c>, which Native AOT cannot do for a value-type element it never compiled. A default
/// member of a generic interface is compiled for every implementing type the program has, and a generated named
/// wrapper inherits it. PUBLIC only because <see cref="IArray{T}"/> is.
/// </remarks>
[System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
public partial interface IGoReflectSequence
{
    /// <summary>The element type.</summary>
    Type ReflectElementType { get; }

    /// <summary>A <c>slice</c> window <c>[low:high]</c> sharing this sequence's backing store.</summary>
    object ReflectWindow(nint low, nint high);

    /// <summary>The full slice expression's window <c>[low:high:max]</c>, sharing this sequence's backing store.</summary>
    object ReflectWindow(nint low, nint high, nint max);

    /// <summary>An element-alias box over element <paramref name="index"/> of this (detached) sequence value.</summary>
    object ReflectElementAlias(int index);

    /// <summary>Element 0, as <see cref="object"/>.</summary>
    object? ReflectFirstElement();

    /// <summary>
    /// Element 0's length when the element type is an unnamed one-dimension array (<c>array&lt;E&gt;</c>, E not itself an
    /// array), without boxing it; -1 for any other element type or an empty sequence.
    /// </summary>
    nint ReflectFirstArrayLength();

    /// <summary>Stores <paramref name="element"/>'s result into every element, in index order.</summary>
    void ReflectFill(Func<object> element);
}

// Whether T is an unnamed one-dimension array, array<E> with E not itself an array<>: the one element type whose Go
// type needs its VALUE's length (array<byte> is the C# type of every [N]byte).
internal static class GoArrayElement<T>
{
    internal static readonly bool IsOneDimArray =
        typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>) &&
        !(typeof(T).GetGenericArguments()[0] is { IsGenericType: true } inner && inner.GetGenericTypeDefinition() == typeof(array<>));
}

[Serializable]
[System.Diagnostics.DebuggerDisplay("len = {Length}")]
[System.Diagnostics.DebuggerTypeProxy(typeof(array<>.DebugView))]
public readonly partial struct array<T> : IArray<T>, IList<T>, IReadOnlyList<T>, IEquatable<IArray>, IEquatable<array<T>>, IGoZeroShaped, IGoEquatable, IGoValueAssign<array<T>>, IUnsizedArray, IGoArrayStorage<array<T>, T>
{
    // A default array (no constructor ran) has no backing at all, where every array the conversion builds has one,
    // even an empty [0]T. Reflection reads that as "no length was recorded" rather than as length 0.
    bool IUnsizedArray.IsUnsized => m_array is null;

    // The debugger's view (DebuggerTypeProxy): the array's elements. Built only when a debugger expands one.
    internal sealed class DebugView(array<T> value)
    {
        [System.Diagnostics.DebuggerBrowsable(System.Diagnostics.DebuggerBrowsableState.RootHidden)]
        public T[] Items => value.ToSpan().ToArray();
    }

    internal readonly T[] m_array;

    // The WINDOW this array occupies inside m_array. Every ordinary construction spans the whole
    // backing (m_low = 0, m_length = m_array.Length) — the window exists ONLY so that Go's two
    // array-POINTER conversions can ALIAS existing storage instead of snapshotting it: the slice
    // form `(*[N]T)(s)` (see Alias) and the element-pointer form `(*[N]T)(unsafe.Pointer(&s[i]))`
    // (see AliasPointer). Reads and writes therefore go through m_low/m_length, never through
    // m_array's own bounds.
    private readonly int m_low;
    private readonly int m_length;

    public array()
    {
        m_array = [];
        m_length = 0;
    }

    // Inlined by order, all three length constructors: Native AOT sizes an inlinee on its IL before the element test below
    // folds, so left to itself it made each `new array<T>(n)` a call (0.3 to 0.5 ns; G, 2026-12-22). See slice<T>'s getters.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public array(int length)
    {
        m_array = AllocationCounter.NewArray<T>(length);
        m_length = length;

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(m_array);
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public array(nint length)
    {
        m_array = AllocationCounter.NewArray<T>(length);
        m_length = (int)length;

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(m_array);
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public array(ulong length)
    {
        m_array = AllocationCounter.NewArray<T>(length);
        m_length = (int)length;

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(m_array);
    }

    // Fixed-size array whose ELEMENT zero value must itself be constructed, because default(T)
    // is not usable storage: a nested fixed array (`[2][4]byte` -> array<array<byte>>, whose
    // inner length exists only in the Go type, never in array<T>) or a struct whose own zero
    // value needs construction. The converter supplies the factory since only it knows the
    // element's shape; every other element type keeps the plain length ctors' fill of default(T).
    //
    // Mirrors the int/nint/ulong length overloads above: a Go array length can be a NAMED integer
    // constant (`quant [nQuantIndex][blockSize]byte` - image/jpeg), which reaches this ctor as its
    // wrapper's underlying nint rather than an int (CS1503 against an int-only overload).
    public array(nint length, Func<T> elementFactory)
    {
        m_array = AllocationCounter.NewArray<T>(length);
        m_length = (int)length;

        for (nint i = 0; i < length; i++)
            m_array[i] = elementFactory();
    }

    public array(int length, Func<T> elementFactory) : this((nint)length, elementFactory)
    {
    }

    public array(ulong length, Func<T> elementFactory) : this((nint)length, elementFactory)
    {
    }

    public array(T[]? array)
    {
        m_array = array ?? [];
        m_length = m_array.Length;
    }

    // Go 1.20 slice-to-array VALUE conversion (`[4]byte(s)`): copies exactly 'length' elements,
    // panicking like Go when the slice is too short. The POINTER form (`(*[4]byte)(s)`, Go 1.17)
    // is a different conversion with different semantics and takes Alias below.
    public array(slice<T> source, nint length)
    {
        checkArrayConversionLength(source.Length, length);

        // Go's `[N]T(s)` copies the elements: one that owns array storage is copied on its own, so the array and the
        // slice share no inner array.
        m_array = AllocationCounter.CopyOf<T>(source.SpanOf(length));
        GoElementCopy.CloneElements<T>(m_array);
        m_length = (int)length;
    }

    // Private window constructor — see m_low/m_length and Alias.
    private array(T[] backing, int low, int length)
    {
        m_array = backing;
        m_low = low;
        m_length = length;
    }

    static array<T> IGoArrayStorage<array<T>, T>.ElementsOf(ref array<T> self) => self;

    static array<T> IGoArrayStorage<array<T>, T>.FromElements(array<T> elements) => elements;

    // This array's window with its element type hidden, and back (GoArrayShape).
    internal SharedElements Share() => new(m_array, m_low, m_length);

    internal static array<T> OverShared(in SharedElements shared) => new((T[])shared.Backing!, shared.Low, shared.Length);

    /// <summary>
    /// Go's slice-to-array-POINTER conversion, <c>(*[N]T)(s)</c> (Go 1.17): an array that ALIASES
    /// the slice's own backing storage rather than a snapshot of it.
    /// </summary>
    /// <param name="source">Slice whose storage the array addresses.</param>
    /// <param name="length">Go array length <c>N</c>; the slice must be at least this long.</param>
    /// <returns>An <c>array&lt;T&gt;</c> window over <paramref name="source"/>'s first
    /// <paramref name="length"/> elements.</returns>
    /// <remarks>
    /// <para>
    /// The distinction from the <c>array(slice&lt;T&gt;, nint)</c> constructor is Go's, not an
    /// implementation detail: <c>[N]T(s)</c> yields a VALUE (a copy) while <c>(*[N]T)(s)</c> yields
    /// a POINTER INTO <c>s</c> — "the slice and array share their underlying array" (Go spec,
    /// Conversions from slice to array or array pointer). A copy behind the pointer form is not a
    /// performance detail but a silent wrong answer: every write through the pointer is discarded.
    /// image/png's encoder is the corpus witness — its <c>cbTCA8</c> row loop converts each 4-byte
    /// destination window with <c>d := (*[4]byte)(dst)</c> and writes the un-premultiplied pixel
    /// through <c>d</c>, so against a copy it emitted an all-zero image for every non-opaque RGBA
    /// source (TestWriteRGBA).
    /// </para>
    /// <para>
    /// A window never escapes into an ordinary array: <see cref="Clone"/> (Go's by-value array copy)
    /// materializes the window's own storage, so the copy is a full, offset-free array again.
    /// </para>
    /// </remarks>
    public static array<T> Alias(slice<T> source, nint length)
    {
        checkArrayConversionLength(source.Length, length);

        // A nil/zero slice with length 0 has no backing to window — the empty array is the whole
        // of what the conversion can address. A native-backed slice has none either: the array is over its memory.
        if (source.IsNativeBacked && length > 0 && !RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return OverMemory(source.NativeElementAddress(0), (int)length, NativeSliceAnchors<T>.Of(source));

        return source.m_array is null || source.IsNativeBacked && NativeSliceArrays.RefuseUnlessEmpty(source, length)
            ? new array<T>([], 0, 0)
            : new array<T>(source.m_array, (int)source.Low, (int)length);
    }

    /// <summary>
    /// The array of a conversion <c>(*[N]T)(s)</c> that is only read where it stands, as <c>(*[8]byte)(b)[i]</c> is.
    /// </summary>
    /// <param name="source">Slice whose first <paramref name="length"/> elements the array holds.</param>
    /// <param name="length">Go array length <c>N</c>; the slice must be at least this long.</param>
    /// <returns><see cref="Alias"/>'s window, which copies nothing, or a copy where the slice is a view of other memory and
    /// has no array to share. A read cannot tell the two apart; a write could, so the converter emits
    /// <see cref="Alias"/> for one.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)] public static array<T> Read(slice<T> source, nint length) =>
        source.IsNativeBacked ? new array<T>(source, length) : Alias(source, length);

    /// <summary>
    /// Go's slice-to-array-POINTER conversion, <c>(*[N]T)(s)</c>, as a POINTER: the aliasing window of
    /// <see cref="Alias"/> behind a box, or Go's nil pointer when <paramref name="source"/> is a nil slice.
    /// </summary>
    /// <param name="source">Slice whose storage the array addresses.</param>
    /// <param name="length">Go array length <c>N</c>; the slice must be at least this long.</param>
    /// <returns>A pointer to the window, or nil for a nil slice.</returns>
    /// <remarks>
    /// "If the slice is nil, the result is a nil pointer" is Go's rule, and only <c>N == 0</c> can reach it: a nil
    /// slice has length 0, so any longer target panics on the length check first. Boxing <see cref="Alias"/>'s empty
    /// array made <c>(*[0]T)(nilSlice) == nil</c> false, silently. The converter emits this member for the
    /// <c>N == 0</c> pointer form only, so <paramref name="source"/> is evaluated once; every other length keeps
    /// <c>Ꮡ(array&lt;T&gt;.Alias(s, N))</c>. A non-nil empty slice still converts to a non-nil pointer.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<array<T>> AliasPointer(slice<T> source, nint length)
    {
        checkArrayConversionLength(source.Length, length);

        return source.IsNil ? builtin.nil : builtin.Ꮡ(Alias(source, length));
    }

    /// <summary>
    /// <see cref="AliasPointer(slice{T}, nint)"/> for a DEFINED array target, <c>(*A)(s)</c> where <c>A</c> is a
    /// named <c>[N]T</c>: <paramref name="wrap"/> converts the window to <typeparamref name="TArray"/> without a
    /// copy, as the defined type's own conversion from <c>array&lt;T&gt;</c> does.
    /// </summary>
    /// <typeparam name="TArray">The defined array type.</typeparam>
    /// <param name="source">Slice whose storage the array addresses.</param>
    /// <param name="length">Go array length <c>N</c>; the slice must be at least this long.</param>
    /// <param name="wrap">The defined type's conversion from <c>array&lt;T&gt;</c>.</param>
    /// <returns>A pointer to the wrapped window, or nil for a nil slice.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<TArray> AliasPointer<TArray>(slice<T> source, nint length, Func<array<T>, TArray> wrap)
    {
        checkArrayConversionLength(source.Length, length);

        return source.IsNil ? builtin.nil : builtin.Ꮡ(wrap(Alias(source, length)));
    }

    /// <summary>
    /// Go's element-pointer-to-array reinterpret, <c>(*[N]T)(unsafe.Pointer(p))</c> where <c>p</c>
    /// is a <c>*T</c>: an array pointer that ALIASES the storage <paramref name="element"/> is an
    /// element of, rather than a snapshot of it.
    /// </summary>
    /// <param name="element">Pointer to the element the array starts at.</param>
    /// <param name="length">Go array length <c>N</c>.</param>
    /// <returns>A pointer to an <c>array&lt;T&gt;</c> window that begins at
    /// <paramref name="element"/>, when it addresses managed array/slice storage; otherwise a
    /// pointer over its raw address.</returns>
    /// <remarks>
    /// <para>
    /// This is the same aliasing requirement <see cref="Alias"/> answers for the slice form, reached
    /// from a POINTER instead: Go's array is a view of the bytes at <c>p</c>, so a write through it
    /// must land in the caller's buffer. os's <c>TestReadStdin</c> is the corpus witness — its
    /// <c>poll.ReadConsole</c> fake fills internal/poll's read buffer with
    /// <c>copy((*[10000]uint16)(unsafe.Pointer(buf))[:n:n], s16)</c>, and against a snapshot every
    /// one of the test's 462 subtests read back zeros.
    /// </para>
    /// <para>
    /// <paramref name="length"/> is CLAMPED to the storage that actually exists from the element.
    /// Go's <c>N</c> in this idiom is a promise ("at least this many"), not a length — the huge
    /// constants it is spelled with (<c>10000</c>, <c>1&lt;&lt;16</c>, <c>0xffff</c>) never describe
    /// a real allocation, and the result is always immediately re-sliced to the real count. Honoring
    /// <c>N</c> literally would put the window's own bounds past its backing store, where a
    /// full-slice expression is an <c>ArgumentException</c> rather than the window Go asks for; a
    /// clamped window addresses exactly the storage that is there, so an overrun surfaces as a
    /// Go-style index panic instead of the silent corruption the same overrun is in Go.
    /// </para>
    /// <para>
    /// A pointer with no managed element storage behind it — a heap box, a struct field, a native
    /// address — keeps the raw-address route: no <c>T[]</c> exists to window, and an
    /// <c>array&lt;T&gt;</c> can neither view native memory nor be fabricated from a scalar's bytes.
    /// That is the raw-metal fork, unchanged here.
    /// </para>
    /// </remarks>
    public static ж<array<T>> AliasPointer(ж<T>? element, nint length) => AliasPointer(element, length, outer: 0);

    /// <summary>
    /// <see cref="AliasPointer(ж{T}, nint)"/> where the converter knows that <paramref name="element"/> is an element of an
    /// array inside an array or a slice, <c>(*[6]float32)(unsafe.Pointer(&amp;m[0][0]))</c> with <c>m</c> a
    /// <c>[2][3]float32</c>. Go's N then counts on into the next inner array, whose storage is another one here, so a window
    /// clamped to this one would read as an array shorter than its type. That pointer refuses by name
    /// (<see cref="RefusedArrayBox{T}"/>). An N larger than everything in <c>m</c> is the promise of a buffer above, and is
    /// clamped as there.
    /// </summary>
    /// <param name="element">The element the pointer starts at.</param>
    /// <param name="length">Go's N.</param>
    /// <param name="outer">How many arrays the array or slice around the element's own array holds.</param>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<array<T>> AliasPointer(ж<T>? element, nint length, nint outer)
    {
        if (length >= 0 && element is not null && element.TryGetElementStorage(out T[]? backing, out nint index))
        {
            nint available = backing.Length - index;

            if (length > available && length <= outer * backing.Length)
                return new RefusedArrayBox<array<T>>(element, length);

            return windowBox(backing, index, length < available ? length : available, PointerNumbers.StartsIn(element));
        }

        // An element in NATIVE memory -- a native box, or an element of a native window such as an array field of a
        // struct viewed over pinned bytes (`&buf.PathBuffer[0]`) -- is the base of a native block: the array is
        // the native kind over its address, with Go's N, since nothing here knows how far the block extends. The
        // raw route would build an array view no native memory can back, which the reverse conversion refuses.
        if (length >= 0 && element is not null && nativeElementAddress(element) is var address and not 0)
            return builtin.NativeArrayPointer<T>(address, length, NativeDerivation.Kept(element));

        // A field of an element of an array held inline, `(*[2]uint32)(unsafe.Pointer(&h.rows[1].X))`: it lies in that memory too.
        if (length >= 0 && element is { StorageKind: PointerStorage.Pinnable } && NativeDerivation.ViewUnder(element) is { } view)
            return builtin.NativeArrayPointer<T>(ж<T>.MemoryAddress(element), length, NativeDerivation.Kept(view));

        return (ж<array<T>>)(uintptr)element!;
    }

    /// <summary>
    /// The pointer to <paramref name="length"/> elements where <paramref name="p"/>'s array starts: Go's
    /// <c>(*[2]int)(unsafe.Pointer(&amp;a))</c>, <c>a</c> a <c>[4]int</c>.
    /// </summary>
    /// <param name="p">What the conversion to <c>array&lt;T&gt;</c> answered.</param>
    /// <param name="length">Go's N.</param>
    /// <param name="inner">The lengths of the arrays inside, outermost first; empty when T is no unnamed array.</param>
    /// <param name="source">What Go's unsafe.Pointer carried, or null.</param>
    /// <remarks>
    /// The two pointer types are one C# type, so the conversion found <c>&amp;a</c> itself, with <c>a</c>'s length: <c>p[:]</c> had
    /// 4 elements, and <c>*p = [2]int{5, 6}</c> zeroed the other two. A window over the same storage is the same place
    /// (ж.ArrayIdentity.cs). It is clamped to the storage there is, as <see cref="AliasPointer(ж{T}, nint)"/>'s is, and so is
    /// one over memory that is no <c>T[]</c> (<see cref="NativeArrayBox{T}.OfLength"/>).
    /// <para>
    /// An array of arrays holds each inner array as storage of its own, so no pointer can be made whose inner arrays have
    /// another length, nor one array of N past the end of an inner array. Those refuse every read and write by name
    /// (<see cref="RefusedArrayBox{T}"/>).
    /// </para>
    /// </remarks>
    internal static ж<array<T>> PointerOfLength(ж<array<T>> p, nint length, ReadOnlySpan<long> inner = default, object? source = null)
    {
        if (!p.TryArrayStart(out IArray array, out Array start, out nint low) || start is not T[] backing)
            return p is NativeArrayBox<T> memory ? memory.OfLength(length) : p;

        if (!ArrayLengths.InnerAre(new SharedElements(backing, (int)low, (int)array.Length), inner))
            return new RefusedArrayBox<array<T>>(p, [length, .. inner]);

        nint available = backing.Length - low;

        // Go's memory goes on into the next inner array. An N past the end of the outer one too is no length but the promise
        // of a buffer, and is clamped.
        if (length > available)
        {
            if (source is not null and not ж<array<T>> && GoReflect.PointeeArrayDims(source) is { Length: > 1 } dims && length <= product(dims))
                return new RefusedArrayBox<array<T>>(source, [length, .. inner]);

            if (ReinterpretAliasing.UltimateRoot(p) is ж<array<T>> row && row.TryGetElementStorage(out array<T>[]? rows, out nint first) &&
                length <= (rows.Length - first) * available)
            {
                return new RefusedArrayBox<array<T>>(row, [length, .. inner]);
            }
        }

        nint window = Math.Min(length, available);

        return window == array.Length ? p :
               p is SharedArrayBox<array<T>> ? SharedArrayBox<array<T>>.Shorter(p, new array<T>(backing, (int)low, (int)window)) :
               windowBox(backing, low, window, p is IInsideAnother { Outer: var outer } ? outer : p);
    }

    // The pointer to `length` elements of `backing` from `low`. Where the element there is the first one of an array, `outer` is the
    // pointer to that array (PointerNumbers.StartsIn), and the new pointer keeps it: for
    // `p := (*[2]int64)(unsafe.Pointer(&t.a[0]))`, `(*more)(unsafe.Pointer(p))` is t. A pointer to the same array is that pointer.
    private static ж<array<T>> windowBox(T[] backing, nint low, nint length, object? outer)
    {
        array<T> window = new(backing, (int)low, (int)length);

        return outer is null ? new StandardBox<array<T>>(window) :
               outer is ж<array<T>> whole && whole.TryArrayStart(out IArray array, out _, out _) && array.Length == length ? whole :
               new StandardBox<array<T>>.InsideAnother(window, outer);
    }

    private static nuint nativeElementAddress(ж<T> element) =>
        element.NativeAddress is var address and not 0 ? address :
        element is ElemRefBox<T> run ? run.NativeElementAddress :
        PointerWordView.MemoryOf(element);

    public array(Span<T> source)
    {
        m_array = AllocationCounter.CopyOf((ReadOnlySpan<T>)source);
        m_length = m_array.Length;
    }

    public array(ReadOnlySpan<T> source)
    {
        m_array = AllocationCounter.CopyOf(source);
        m_length = m_array.Length;
    }

    public array(Memory<T> source)
    {
        m_array = AllocationCounter.CopyOf((ReadOnlySpan<T>)source.Span);
        m_length = m_array.Length;
    }

    public array(ReadOnlyMemory<T> source)
    {
        m_array = AllocationCounter.CopyOf(source.Span);
        m_length = m_array.Length;
    }

    // Source intentionally stays the RAW backing reference: a null result is the discriminator
    // for a never-constructed zero value (see the generated struct constructors, which use it to
    // keep an array field's `= new(N)` initializer when the incoming argument is a zero value).
    // For an ALIAS window it is likewise the raw storage — the identity every address question is
    // asked about — so a consumer walking elements through it must add Low (ж<T>.CanonicalElement
    // does; everything else in the corpus holds a full-window array, where Low is 0).
    public T[] Source => m_low < 0 ? throw NoBacking() : m_array;

    /// <summary>
    /// Gets the offset of this array's first element inside <see cref="Source"/> — nonzero only for
    /// an <see cref="Alias"/> window over a slice's storage.
    /// </summary>
    public nint Low => m_low;

    // Null-safe view of the backing store: `default(array<T>)` runs no constructor, so m_array is
    // null; treat that zero value as an EMPTY array for all reads (length, index, enumerate,
    // print, compare) instead of throwing NRE — mirroring @string's null-safe zero value. (Go's
    // true zero `[N]T` has N zeroed elements, but the declared length only exists where a
    // constructor or field initializer ran; empty is the closest zero-value behavior a bare
    // `default` can have, and any index into it panics Go-style rather than crashing the host.)
    private T[] Backing => m_low < 0 ? throw NoBacking() : m_array ?? [];

    public Span<T> ꓸꓸꓸ => ToSpan(); // Spread operator

    public nint Length => m_length;

    // Returning by-ref value allows array to be a struct instead of a class and still allow read and write
    // Allows for implicit index support: https://docs.microsoft.com/en-us/dotnet/csharp/language-reference/proposals/csharp-8.0/ranges#implicit-index-support
    // The int and nint indexers inline (P-256 R2): the check and the load are what Go compiles an array
    // index to, and a call per element was what fiat's limb loops paid.
    public ref T this[int index]
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get
        {
            if ((uint)index >= (uint)m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            return ref ElementAt(m_array, m_low, index);
        }
    }

    public ref T this[nint index]
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get
        {
            if ((nuint)index >= (uint)m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            return ref ElementAt(m_array, m_low, (int)index);
        }
    }

    // An UNSIGNED index is checked here, before any narrowing: `(nint)index` of a value at or above
    // 2^63 reads negative and would report Go's signed text ([-1]) where Go reports the unsigned value
    // with the length (goPanicIndexU, boundsError.signed false). The converter emits every unsigned
    // array index bare onto this overload, so the one unsigned compare is the whole bounds check
    // (past it, index < m_length <= int.MaxValue), as in slice<T>.
    public ref T this[ulong index]
    {
        get
        {
            if (index >= (ulong)m_length)
                throw RuntimeErrorPanic.IndexOutOfRange(index, m_length);

            return ref ElementAt(m_array, m_low, (int)index);
        }
    }

    public slice<T> this[Range range] => Slice2(range.Start.GetOffset(m_length), range.End.GetOffset(m_length));

    // Go's 2-index a[low:high] over an array: high is checked against the array's LENGTH, then low against high,
    // both unsigned, so a negative bound fails the first check that reads it (goPanicSliceAlen, goPanicSliceB).
    // An array has no capacity beyond its length, which is why Go says "with length 3" where a slice says
    // "with capacity". The Range indexer and the sentinel-free .slice(low) / .slice(low, high) reach here.
    internal slice<T> Slice2(nint low, nint high)
    {
        if ((nuint)high > (nuint)m_length || (nuint)low > (nuint)high)
            throw RuntimeErrorPanic.LengthSliceBoundsOutOfRange(low, high, m_length);

        return Slice((int)low, (int)(high - low));
    }

    public slice<T> Slice(int start, int length)
    {
        // Capacity stops at the ARRAY's end, never the backing store's: Go's `a[:]` on a `[4]byte`
        // has cap 4. Identical to the previous unbounded form for every full-window array (there
        // the array IS the backing); it is an Alias window that would otherwise report the rest of
        // the slice it aliases as spare capacity.
        return new slice<T>(m_array, m_low, start, length, m_length);
    }

    public slice<T> Slice(nint start, nint length)
    {
        return Slice((int)start, (int)length);
    }

    public int IndexOf(in T item)
    {
        if (m_low < 0)
            return Array.IndexOf(ToArray(), item);

        int index = Array.IndexOf(Backing, item, m_low, m_length);
        return index >= 0 ? index - m_low : -1;
    }

    public bool Contains(in T item)
    {
        return IndexOf(item) >= 0;
    }

    // The window's own storage — the RAW backing whenever this array spans all of it, which every
    // ordinary construction does (so the structural paths below keep their exact previous behavior
    // and allocate nothing); only an Alias window materializes its elements.
    private T[] WindowArray
    {
        get
        {
            if (m_low < 0)
                return ToArray();

            T[] backing = Backing;
            return m_low == 0 && m_length == backing.Length ? backing : AllocationCounter.CopyOf<T>(backing.AsSpan(m_low, m_length));
        }
    }

    public void CopyTo(T[] array, int arrayIndex)
    {
        ToSpan().CopyTo(array.AsSpan(arrayIndex));
    }

    public T[] ToArray()
    {
        return AllocationCounter.CopyOf<T>(ToSpan());
    }

    public Span<T> ToSpan()
    {
        return SpanOf(m_array, m_low, m_length);
    }

    // Whether a by-value copy of this array must RE-COPY each element, decided once per T. An
    // element that is itself an array wrapper, or a struct carrying array fields, is a struct over a
    // shared T[] backing that a shallow element copy would leave aliased; a SLICE element is not —
    // see the reasoning at the use site in Clone below, which is the definition of record. Shared by
    // Clone and the range snapshot so the two can never drift into disagreeing about what a Go array
    // copy copies.
    private static readonly bool s_elementNeedsDeepCopy =
        (typeof(IArray).IsAssignableFrom(typeof(T)) && !typeof(ISlice).IsAssignableFrom(typeof(T))) ||
        typeof(IGoValueClone).IsAssignableFrom(typeof(T));

    // Whether ArrayExtensions.Assign walks the elements, assigning each one in place through IGoValueAssign<T> (a nested
    // array, a named array, a value-clone struct), decided once per T. Such an element owns a backing of its own, which a
    // span copy would REPLACE with the source's: an element pointer taken beforehand (`p := &a[1]`) would keep the old
    // inner backing. An element without it copies by value (a span copy), or, if it needs a deep copy that it cannot
    // take in place, keeps Clone's deep copy.
    private static readonly bool s_elementAssignsInPlace = typeof(IGoValueAssign<T>).IsAssignableFrom(typeof(T));

    internal static bool ElementNeedsDeepCopy => s_elementNeedsDeepCopy;

    internal static bool ElementAssignsInPlace => s_elementAssignsInPlace;

    // The window's start inside m_array, for Assign's overlap test (two windows over ONE backing, P5's C4).
    internal int WindowLow => m_low;

    // IGoValueAssign: `var d = this; d.Assign(source); return d;`. The copy shares this array's backing, so the elements
    // land there; a null-backed copy takes the clone, which the caller's write-back installs.
    array<T> IGoValueAssign<array<T>>.AssignedFrom(in array<T> source)
    {
        array<T> target = this;
        target.Assign(source);
        return target;
    }

    // The elements change places through the two backings, which stay where they are. An element that owns storage itself, a
    // backing that is not there yet, and two windows of one backing keep the caller's copy.
    bool IGoValueAssign<array<T>>.TryExchange(in array<T> other)
    {
        if (s_elementNeedsDeepCopy || m_array is null || other.m_array is null || m_length != other.m_length || ReferenceEquals(m_array, other.m_array))
            return false;

        Span<T> mine = ToSpan();
        Span<T> theirs = other.ToSpan();

        for (int i = 0; i < mine.Length && i < theirs.Length; i++)
            (mine[i], theirs[i]) = (theirs[i], mine[i]);

        return true;
    }

    public array<T> Clone()
    {
        // A copy of an array no site gave a length has none either (IUnsizedArray): an empty backing here would record
        // length 0, and an assertion or reflection would answer from it.
        if (m_array is null)
            return this;

        // ToSpan().ToArray() rather than Backing.Clone(): a Go array copy is of the ARRAY, and an
        // Alias window's array is its window, not the slice storage behind it — so the copy is a
        // full, offset-free array again.
        T[] copy = AllocationCounter.CopyOf<T>(ToSpan());

        // Go array copy semantics are DEEP for nested arrays: assigning a [2][3]int copies the
        // inner arrays too. An element that is itself an array wrapper (array<T> or a generated
        // named-array wrapper — both implement IArray) is a struct over a shared T[] backing, so
        // the shallow element copy above would leave every nested backing aliased; re-clone each
        // element through its ICloneable surface, which returns the properly-wrapped clone for
        // unboxing back to T (recursing through deeper nestings). The typeof test is a JIT-time
        // constant, so non-nested element types keep the single shallow copy with no per-element
        // work.
        //
        // A STRUCT element carrying array fields (IGoValueClone — see GoValueCloneAttribute) has
        // exactly the same problem one level down: Go's `[2]digest` copy copies both digests'
        // arrays inline, while the shallow element copy shares their backing. It clones through
        // the same ICloneable surface.
        //
        // A SLICE element is excluded, and the exclusion is load-bearing in BOTH directions.
        // Semantically: Go's `[8]Bits` copy (math/big's bitsList, `type Bits []int`) copies eight
        // slice HEADERS and leaves the backing shared — exactly what the shallow element copy above
        // already did — so re-cloning would be wrong even if it worked. Mechanically it does NOT
        // work: `ISlice<T>` derives from `IArray<T>`, so a named-slice wrapper passes the IArray
        // test, while its generated `Clone()` forwards to the UNDERLYING `slice<T>`'s
        // `ICloneable.Clone()`, which hands back a boxed `slice<T>` — and the `(T)` cast below is
        // then `slice<int>` to `ΔBits`: InvalidCastException. Latent until something first cloned
        // an array whose element is a slice; the range-expression snapshot is that first caller,
        // and math/big's TestFloatAdd/TestFloatMul are the rows that met it.
        if (s_elementNeedsDeepCopy)
        {
            for (int i = 0; i < copy.Length; i++)
                copy[i] = (T)((ICloneable)copy[i]!).Clone();
        }

        return new array<T>(copy);
    }

    /// <summary>
    /// Go by-value copy under the UNIFORM member name generated code uses
    /// (<c>go2cs.Symbols.ValueCloneMethod</c>) — an alias of <see cref="Clone"/>.
    /// </summary>
    /// <remarks>
    /// A generated struct clone (see <see cref="GoValueCloneAttribute"/>) copies each of its
    /// clone-needing fields with ONE call form. A nested struct field declares this name itself; the
    /// array kinds — this type and the generated named-array / array-view wrappers — alias it here so
    /// the generated body needs no per-field branch. Copy SITES keep the public <c>Clone()</c>.
    /// </remarks>
    public array<T> ΔClone()
    {
        return Clone();
    }

    /// <summary>
    /// Gets a NEW array of this one's Go LENGTH whose elements are all the Go zero value — the
    /// shaped zero <see cref="builtin.GoZero{T}"/> hands back for a built-in like <c>clear</c>.
    /// </summary>
    /// <remarks>
    /// The Go length of a fixed-size array lives only in the instance ([4]int32 and [8]int32 are
    /// both <c>array&lt;int32&gt;</c>), so <c>default</c> would leave a LENGTH-ZERO array behind.
    /// The fill recurses through <see cref="builtin.GoZero{T}"/> so a NESTED shape
    /// (<c>[2][3]int32</c>) keeps its inner lengths too; the check is a per-T constant, so a plain
    /// element type allocates the zeroed backing and stops.
    /// </remarks>
    object IGoZeroShaped.GoZeroLike()
    {
        array<T> zero = new((nint)m_length);

        if (!builtin.ZeroIsDefault<T>())
        {
            for (int i = 0; i < m_length; i++)
                zero.m_array[i] = builtin.GoZero(this[i]);
        }

        return zero;
    }

    /// <summary>
    /// Gets an allocation-free enumerator over the array's VALUES: <c>foreach (var v in a)</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's <c>for i, v := range a</c> is <c>foreach (var (i, v) in range(a))</c>: the pairs come from
    /// <see cref="builtin.range{T}(array{T})"/> and its <see cref="RangeEnumerator"/>, as a slice's do
    /// (docs/PLAN-collection-expressions.md, ruled 2026-11-05). Both are concrete structs, which <c>foreach</c>
    /// binds by pattern, so a loop allocates nothing.
    /// </para>
    /// <para>
    /// The enumerators read the array's LIVE backing — they do not snapshot. Go's <c>range</c> over an
    /// array VALUE does iterate a copy, but that copy is the range EXPRESSION's, taken once before the
    /// loop, and the converter emits it as the same explicit <see cref="Clone"/> every other Go array
    /// value-copy site takes (see visitRangeStmt's array-snapshot arm). Snapshotting here instead would
    /// be wrong in both directions: it would copy for <c>range p</c> over a POINTER-to-array and for
    /// <c>for i := range a</c>, where Go copies nothing.
    /// </para>
    /// </remarks>
    public Enumerator GetEnumerator()
    {
        return new Enumerator(this);
    }

    /// <summary>
    /// Allocation-free enumerator over an <see cref="array{T}"/>'s values.
    /// </summary>
    [Serializable]
    public struct Enumerator : IEnumerator<T>
    {
        private RangeEnumerator m_pairs;

        internal Enumerator(array<T> array)
        {
            m_pairs = new RangeEnumerator(array);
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
    /// What <see cref="builtin.range{T}(array{T})"/> returns: the array's (index, value) pairs, Go's
    /// <c>range a</c>, for <c>foreach (var (i, v) in range(a))</c>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public readonly struct RangeOver
    {
        private readonly array<T> m_array;

        internal RangeOver(array<T> array)
        {
            m_array = array;
        }

        public RangeEnumerator GetEnumerator() => new(m_array);
    }

    /// <summary>
    /// Allocation-free (index, value) enumerator over an <see cref="array{T}"/>: the loop
    /// <c>foreach (var (i, v) in range(a))</c> drives.
    /// </summary>
    /// <remarks>
    /// Mutable struct by design — the <c>foreach</c> pattern copies it into a local and drives that
    /// copy, which is how the loop stays allocation-free. It implements <see cref="IEnumerator{T}"/> so
    /// interface-typed consumers still bind; those paths box the struct.
    /// </remarks>
    [Serializable]
    [EditorBrowsable(EditorBrowsableState.Never)] public struct RangeEnumerator : IEnumerator<(nint, T)>
    {
        private readonly T[]? m_backing;
        private readonly nint m_low; // of a memory window, the complement of its address (RangeElement)
        private readonly nint m_length;
        private nint m_current;

        internal RangeEnumerator(array<T> array)
        {
            // `default(array<T>)` ran no constructor: its backing is null and its length is 0.
            m_backing = array.m_array;
            m_low = array.IsMemoryWindow ? ~(nint)array.MemoryAddress : array.m_low;
            m_length = array.m_length;
            m_current = -1;
        }

        public readonly (nint, T) Current => (m_current, RangeElement(m_backing, m_low, m_current));

        readonly object? IEnumerator.Current => Current;

        public bool MoveNext()
        {
            if (m_current >= m_length)
                return false;

            m_current++;
            return m_current < m_length;
        }

        void IEnumerator.Reset()
        {
            m_current = -1;
        }

        public readonly void Dispose()
        {
        }
    }

    /// <summary>
    /// Go's range-expression COPY of this array — the snapshot a <c>for i, v := range a</c> over an
    /// array VALUE iterates — as an enumerable that allocates NOTHING on the managed heap.
    /// </summary>
    /// <remarks>
    /// <para>
    /// <b>Why this is not <see cref="Clone"/>.</b> Both take Go's copy, and semantically the range
    /// site could have used <c>Clone()</c> — it did first. But a Go array copy lives INLINE, on the
    /// stack when the destination is a local, so Go charges it zero mallocs and zero
    /// <c>TotalAlloc</c>; <c>Clone()</c> charges a real managed array through
    /// <see cref="AllocationCounter"/>, which is the correct accounting for a copy that OUTLIVES the
    /// statement (an assignment, a return, a field) and the wrong accounting for one that cannot.
    /// Emitting the counted form at the range site would have made every allocation assertion around
    /// a range over an array value disagree with Go's own numbers — golib's counter is documented as
    /// the structural MIRROR of <c>runtime.MemStats.Mallocs</c>, and a mirror that charges what Go
    /// does not is wrong by construction, whether or not a row observes it today.
    /// </para>
    /// <para>
    /// <b>How the copy is free.</b> The snapshot's lifetime is exactly the loop — the tuple yields
    /// elements BY VALUE, so nothing the body keeps can point into it — which is the one shape a
    /// pooled buffer fits. <see cref="SnapshotEnumerator"/> rents from
    /// <see cref="ArrayPool{T}.Shared"/> and returns the buffer in <c>Dispose</c>, which C#'s
    /// <c>foreach</c> calls in a <c>finally</c>, so <c>break</c>, <c>return</c> and an exception all
    /// release it. Steady state is zero managed allocations, so BOTH instruments stay quiet: the
    /// object counter has nothing to charge, and <c>GC.GetTotalAllocatedBytes</c> — which the
    /// converted <c>runtime.ReadMemStats</c> reads and which no counter could hide from — sees no
    /// bytes. The instruments are untouched; the allocation simply stops happening.
    /// </para>
    /// <para>
    /// <b>Stated cost, three residuals.</b> (1) The FIRST rent of a given size class allocates, once
    /// per pool bucket per process — invisible to a warmed <c>AllocsPerRun</c>, visible once in a
    /// cumulative byte total. (2) An array longer than <see cref="ArrayPool{T}.Shared"/>'s largest
    /// bucket allocates per rent and is dropped on return; that is Go's behaviour too, which moves
    /// an array of that size off the stack. (3) An element type that needs a DEEP copy
    /// (<c>s_elementNeedsDeepCopy</c> — a nested array, or a struct carrying one) still allocates per
    /// element, because a nested <c>array&lt;T&gt;</c>'s own backing is a heap object in this model
    /// and Go's inline copy has no managed equivalent. That residual is unreachable from the corpus's
    /// allocation-asserting rows and is named rather than hidden.
    /// </para>
    /// </remarks>
    public RangeSnapshot ΔRangeSnapshot()
    {
        return new RangeSnapshot(this);
    }

    /// <summary>
    /// The enumerable half of <see cref="ΔRangeSnapshot"/> — it holds only the SOURCE window, so
    /// producing it is free and the buffer is rented no earlier than the loop that consumes it.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public readonly struct RangeSnapshot
    {
        private readonly T[]? m_backing;
        private readonly int m_low;
        private readonly int m_length;

        internal RangeSnapshot(array<T> array)
        {
            m_backing = array.m_array;
            m_low = array.m_low;
            m_length = array.m_length;
        }

        public SnapshotEnumerator GetEnumerator()
        {
            return new SnapshotEnumerator(m_backing, m_low, m_length);
        }
    }

    /// <summary>
    /// Allocation-free (index, value) enumerator over a POOLED copy of an array's elements.
    /// </summary>
    /// <remarks>
    /// The rented buffer is owned by exactly one enumerator instance and released by its
    /// <c>Dispose</c>. C#'s <c>foreach</c> creates one copy of this struct and disposes that copy, so
    /// the ownership is single by construction on the only path the converter emits; a caller that
    /// copies the struct and disposes both halves would return one buffer twice, which is why nothing
    /// but <c>foreach</c> should drive it. Disposing twice is harmless (the field is cleared first);
    /// disposing two COPIES is not.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public struct SnapshotEnumerator : IEnumerator<(nint, T)>
    {
        private T[]? m_buffer;
        private readonly nint m_length;
        private nint m_current;

        internal SnapshotEnumerator(T[]? backing, int low, int length)
        {
            m_length = length;
            m_current = -1;

            if (length == 0)
            {
                // Nothing to snapshot, so nothing to rent — `for range` over a zero-length or
                // zero-VALUE array is a zero-iteration loop and must not touch the pool.
                m_buffer = null;
                return;
            }

            T[] buffer = ArrayPool<T>.Shared.Rent(length);

            ((ReadOnlySpan<T>)SpanOf(backing, low, length)).CopyTo(buffer);

            // The same deep element copy Clone takes, for the same reason and under the same
            // per-T decision: a nested array element is a struct over shared backing, so a shallow
            // element copy would let a write through the loop variable reach the source array.
            if (s_elementNeedsDeepCopy)
            {
                for (int i = 0; i < length; i++)
                    buffer[i] = (T)((ICloneable)buffer[i]!).Clone();
            }

            m_buffer = buffer;
        }

        public readonly (nint, T) Current => (m_current, m_buffer![m_current]);

        readonly object? IEnumerator.Current => Current;

        public bool MoveNext()
        {
            if (m_current >= m_length)
                return false;

            m_current++;
            return m_current < m_length;
        }

        void IEnumerator.Reset()
        {
            m_current = -1;
        }

        public void Dispose()
        {
            T[]? buffer = m_buffer;

            if (buffer is null)
                return;

            // Cleared first, so a second Dispose on THIS instance is a no-op rather than a second
            // Return of the same buffer.
            m_buffer = null;

            // A reference-bearing element type must not keep its objects alive through the pool;
            // an unmanaged one skips the clear, which is the whole point of the discriminant.
            ArrayPool<T>.Shared.Return(buffer, RuntimeHelpers.IsReferenceOrContainsReferences<T>());
        }
    }

    public override string ToString()
    {
        return $"[{string.Join(" ", ((IEnumerable<T>)this).Take(200))}{(Length > 200 ? " ..." : "")}]";
    }

    public override int GetHashCode()
    {
        // Structural (content-based) hash to match the structural Equals below: Go arrays are
        // comparable VALUES — a `map[[2]int]V` key must be found again by an equal array with
        // different backing storage (e.g. the defensive `.Clone()` a stored key takes). The
        // previous `m_array.GetHashCode()` hashed the backing REFERENCE, so every structural-
        // equal key missed. Every element, with Go's map rules (ArrayElementEquality.Hash): .NET's
        // IStructuralEquatable hashed only the last eight elements and boxed each.
        return ArrayElementEquality<T>.Hash(ToSpan());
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

    // Go's == on two arrays of one element type compares the elements with that type's own ==
    // (ArrayElementEquality): a NaN element is unequal to itself, so an array holding one is unequal
    // to itself and to its copy, and a map keyed by it never finds the key again. .NET's
    // IStructuralEquatable, used here before, answered true for one backing array before reading an
    // element and compared a float element with double.Equals (NaN equal to NaN). An element that
    // is itself an array compares through its own Equals, so nested arrays follow the same rule.
    // A comparand of another element type keeps the structural compare (each element as object).
    public bool Equals(IArray? other)
    {
        if (other is IArray<T> typed)
            return Equals(typed);

        IStructuralEquatable equatable = WindowArray;
        return equatable.Equals(otherWindow(other), EqualityComparer<object>.Default);
    }

    public bool Equals(IArray<T>? other)
    {
        return other switch
        {
            null => false,
            array<T> array => Equals(array),
            _ => ArrayElementEquality<T>.Equal(ToSpan(), other.ToSpan())
        };
    }

    public bool Equals(array<T> other)
    {
        // Two lengths come from generic code only: apart, so that this stays small enough to inline.
        return m_length == other.m_length ? ArrayElementEquality<T>.Equal(ToSpan(), other.ToSpan()) : EqualsUnsizedZero(m_array, m_low, m_length, other.m_array, other.m_low, other.m_length);
    }

    // Go compares two arrays of one type, so of one length. Where just one side is empty, it is the zero value of a type
    // argument whose length generic code does not have (`x == A{}`, `o == Option[T]{}`), and the other side has it: that
    // one is compared with the zero of its own shape, by Go's == (-0.0 is one).
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static bool EqualsUnsizedZero(T[]? array, int low, int length, T[]? other, int otherLow, int otherLength)
    {
        if (length != 0 && otherLength != 0)
            return false;

        array<T> sized = length == 0 ? new array<T>(other!, otherLow, otherLength) : new array<T>(array!, low, length);
        return ArrayElementEquality<T>.Equal(sized.ToSpan(), ((array<T>)((IGoZeroShaped)sized).GoZeroLike()).ToSpan());
    }

    // The comparand's own elements: Source is the RAW backing, which for an Alias window is wider
    // than the array it stands for (see Low).
    private static Array? otherWindow(IArray? other)
    {
        return other switch
        {
            null => null,
            array<T> arr => arr.WindowArray,
            _ => other.Source
        };
    }

    #region [ Operators ]

    // Enable implicit conversions between array<T> and T[]
    public static implicit operator array<T>(T[] value)
    {
        return new array<T>(value);
    }

    public static implicit operator array<T>(Span<T> value)
    {
        return new array<T>(value);
    }

    public static implicit operator array<T>(ReadOnlySpan<T> value)
    {
        return new array<T>(value);
    }

    public static implicit operator array<T>(Memory<T> value)
    {
        return new array<T>(value);
    }

    public static implicit operator array<T>(ReadOnlyMemory<T> value)
    {
        return new array<T>(value);
    }

    public static implicit operator T[](array<T> value)
    {
        return value.WindowArray;
    }

    // array<T> to array<T> comparisons
    // Go's == through an interface (builtin.AreEqual): this type's own operator, explicitly, so no member is added. Two dynamic
    // types can differ in the length alone, [0]int and [2]int, and are not equal then.
    bool IGoEquatable.GoEquals(object? other) => other is array<T> value && m_length == value.m_length && this == value;

    public static bool operator ==(array<T> a, array<T> b)
    {
        return a.Equals(b);
    }

    public static bool operator !=(array<T> a, array<T> b)
    {
        return !(a == b);
    }

    // Slice<T> to IArray comparisons
    public static bool operator ==(IArray a, array<T> b)
    {
        return b.Equals(a);
    }

    public static bool operator !=(IArray a, array<T> b)
    {
        return !(a == b);
    }

    public static bool operator ==(array<T> a, IArray b)
    {
        return a.Equals(b);
    }

    public static bool operator !=(array<T> a, IArray b)
    {
        return !(a == b);
    }

    // array<T> to nil comparisons
    public static bool operator ==(array<T> array, NilType _)
    {
        return array.Length == 0;
    }

    public static bool operator !=(array<T> array, NilType nil)
    {
        return !(array == nil);
    }

    public static bool operator ==(NilType nil, array<T> array)
    {
        return array == nil;
    }

    public static bool operator !=(NilType nil, array<T> array)
    {
        return array != nil;
    }

    public static implicit operator array<T>(NilType _)
    {
        return default;
    }

    #endregion

    #region [ Interface Implementations ]

    object ICloneable.Clone()
    {
        // Returns the boxed array<T> wrapper (not the raw T[]): the deep-clone element pass in
        // Clone() above — and the generated named-array wrappers — unbox this result back to the
        // element type, which requires the exact wrapped form. Clone() reads through Backing,
        // so the zero-value (null m_array) case stays null-safe here too.
        return Clone();
    }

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
            if (index < 0 || index >= Length)
                throw new ArgumentOutOfRangeException(nameof(index));

            this[index] = value;
        }
    }

    int IList<T>.IndexOf(T item)
    {
        return IndexOf(item);
    }

    void IList<T>.Insert(int index, T item)
    {
        throw new NotSupportedException();
    }

    void IList<T>.RemoveAt(int index)
    {
        throw new NotSupportedException();
    }

    int IReadOnlyCollection<T>.Count => (int)Length;

    T IReadOnlyList<T>.this[int index] => this[index];

    bool ICollection<T>.IsReadOnly => false;

    int ICollection<T>.Count => (int)Length;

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
        return WindowArray.AsEnumerable().GetEnumerator();
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        return WindowArray.GetEnumerator();
    }

    #endregion
}

[EditorBrowsable(EditorBrowsableState.Never)] public static class ArrayExtensions
{
    /// <summary>
    /// Go's value copy of a type parameter's value, inside a generic body: a copy of its own when the type argument
    /// owns array storage, else the value itself.
    /// </summary>
    /// <remarks>
    /// Go copies an array, or a struct holding one, at every value transfer. Concrete code takes that copy with the
    /// value's own strongly-typed <c>Clone()</c>, but a generic body is compiled once for every type argument, so it
    /// cannot name one: <c>return m[k].ΔCopy();</c> clones exactly the type arguments that own array storage
    /// (<see cref="array{T}.ElementNeedsDeepCopy"/>). The test is a per-T constant, so an <c>int</c> or <c>string</c>
    /// instantiation reads the value as it is. Named apart from <c>ΔClone</c>, so a struct whose generated
    /// <c>ΔClone</c> is missing still fails to compile rather than binding here.
    /// <para>
    /// The first test is <see cref="RuntimeHelpers.IsReferenceOrContainsReferences{T}"/>, an intrinsic both the JIT and
    /// Native AOT fold at compile time: a type argument holding no reference (an <c>int</c>, a struct of numbers) owns no
    /// array storage, and the call compiles to the value itself. The static <c>ElementNeedsDeepCopy</c> that follows is
    /// folded by tiered JIT but read at run time by AOT, so it is only reached by a value type that holds references
    /// and is not a string (a reference type, and <see cref="@string"/>, fold away as well).
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T ΔCopy<T>(this T value)
    {
        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>() || !typeof(T).IsValueType || typeof(T) == typeof(@string))
            return value;

        return golib.GoValueAssign.Copy(value);
    }

    /// <summary>
    /// Go's comma-ok map read as a value of its own, <c>var (v, ok) = m[k, ꟷ].ΔCopy();</c>: written where the value is an
    /// array, a struct holding one, or a type parameter's, so that a write to <c>v</c> stays out of the map. A miss is a new
    /// zero already.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static (T, bool) ΔCopy<T>(this (T value, bool ok) read)
    {
        // The one-value ΔCopy's tests, asked before ok so that a pair they decide returns with no branch on it.
        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>() || !typeof(T).IsValueType || typeof(T) == typeof(@string) ||
            !global::go.array<T>.ElementNeedsDeepCopy || !read.ok)
            return read;

        return (golib.GoValueAssign.Copy(read.value), true);
    }

    /// <summary>
    /// The receiver Go saves when a method value is taken through a type parameter (<c>f := t.M</c>): the value's copy
    /// (<see cref="ΔCopy{T}"/>), after the nil dereference panic Go raises there when the type argument is an interface
    /// and the value holds none.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T ΔReceiver<T>(this T value)
    {
        if (typeof(T).IsInterface && value is null)
            throw RuntimeErrorPanic.NilPointerDereference();

        return value.ΔCopy();
    }

    // Go's `a = b` on an EXISTING array location (a variable, a field, an element, *p) copies b's elements INTO a's own
    // storage, so a slice, an element pointer, a pin or a number taken from a beforehand still names a afterwards
    // (docs/phase4/DESIGN-array-reassign-in-place.md). The converter emits `a.Assign(b)` there, where it emitted the
    // swap `a = b.Clone()`, which left everything taken from a on the old backing. A declaration, an argument, a
    // return, a map value and a send keep the clone: each is new storage in Go too.
    //
    // `ref this`, so the location is evaluated once, and so a destination with no backing can take the value instead:
    // default(array<T>), a struct whose field initializers never ran, has none, and nothing can alias storage that does
    // not exist.
    //
    // The lengths are equal by Go's type rules, but not always here (P5's C1): a null-backed source reads length 0, and
    // AliasPointer clamps a window to the storage that exists. So the copy is min(len(dest), len(source)) elements, and
    // the rest of the destination is CLEARED, since Go's source is zeros there; a destination shorter than its source
    // copies its own length. A host ArgumentException out of Span.CopyTo is never reachable.
    public static void Assign<T>(ref this array<T> dest, in array<T> source)
    {
        if (dest.m_array is null)
        {
            dest = source.Clone();
            return;
        }

        Span<T> target = dest.ToSpan();
        ReadOnlySpan<T> from = source.ToSpan();

        if (from.Length > target.Length)
            from = from[..target.Length];

        if (global::go.array<T>.ElementAssignsInPlace)
        {
            assignElements(dest, source, target, from);
            return;
        }

        if (global::go.array<T>.ElementNeedsDeepCopy)
        {
            // A deep element that cannot take an in-place copy keeps Clone's deep copy (today's behavior for it).
            source.Clone().ToSpan()[..from.Length].CopyTo(target);
        }
        else
        {
            // Span.CopyTo is a memmove: a self-assignment, or a source window that overlaps the destination's, copies as
            // Go's value copy does (the right side read whole first). It allocates nothing, as Go's assignment does not.
            from.CopyTo(target);
        }

        if (from.Length < target.Length)
            target[from.Length..].Clear();
    }

    // The per-element walk (P5's C3, C4): each element is assigned in place through IGoValueAssign<T>, so an inner backing
    // stays where it is, and the returned value is written back, which carries what a boxed copy does not share (a
    // backing installed where there was none, a struct's by-value fields). One box per element; no delegate built by
    // reflection (the Native AOT note above ж<T>'s s_publishArrayBacking). Two windows over ONE backing at different
    // offsets (`*p = *q` with p := (*[2][2]int)(s[1:]), q := (*[2][2]int)(s)) overlap: when the destination starts above
    // the source the walk runs from the top down, so no element is read after it was overwritten. The rest of a longer
    // destination is assigned from the zero value, in place, never dropped.
    private static void assignElements<T>(in array<T> dest, in array<T> source, Span<T> target, ReadOnlySpan<T> from)
    {
        bool topDown = ReferenceEquals(dest.m_array, source.m_array) && dest.WindowLow > source.WindowLow;

        if (topDown)
        {
            for (int i = from.Length - 1; i >= 0; i--)
                target[i] = ((IGoValueAssign<T>)target[i]!).AssignedFrom(from[i]);
        }
        else
        {
            for (int i = 0; i < from.Length; i++)
                target[i] = ((IGoValueAssign<T>)target[i]!).AssignedFrom(from[i]);
        }

        for (int i = from.Length; i < target.Length; i++)
            target[i] = ((IGoValueAssign<T>)target[i]!).AssignedFrom(default!);
    }

    // Go's `*p = source` through a pointer to an array (P5's C6). On a box over managed storage it is
    // `p.Value.Assign(source)`. A box over NATIVE memory (libc's heap, a syscall buffer) has no array<T> to hand out by ref
    // (NativeArrayBox.Value throws by design), so it stores N elements to the address through its element door, the loop
    // reflect's store already runs. The converter emits `p.Assign(R)` for `*p = R` when p points to an unnamed array.
    public static void Assign<T>(this ж<array<T>> p, in array<T> source)
    {
        if (p is INativeArrayStore<T> native)
        {
            native.StoreElements(source);
            return;
        }

        p.Value.Assign(source);

        // The two words of an interface, `*(*[2]unsafe.Pointer)(unsafe.Pointer(&i)) = words`, are committed to it (InterfaceWordsBox).
        if (!typeof(T).IsValueType)
            p.OnHeaderStore();
    }

    // array initializer from C# array
    public static array<T> array<T>(this T[] array)
    {
        return new array<T>(array);
    }

    // array initializer from a C# array that is SHORT of the Go array's declared length - the
    // `[8]byte{1, 2}` composite-literal form, where Go zero-fills the omitted elements. Emitted
    // by the converter only when the literal supplies fewer elements than the declared length,
    // so a full literal keeps the plain `.array()` projection.
    //
    // The padded copy is built HERE rather than in an `array<T>(T[], int)` constructor on purpose:
    // such a constructor is ambiguous with the `array(slice<T>, nint)` slice-to-array CONVERSION
    // ctor for a call like `new array<byte>(s, 4)` (CS0121 - `slice<T>` is the exact match on the
    // source but `int` is the exact match on the length, so neither overload is better;
    // NamedPointerReinterpret's `sliceToArray` hit exactly this). Keeping the padding out of the
    // constructor set leaves array<T>'s ctor overloads untouched.
    public static array<T> array<T>(this T[] array, int length)
    {
        T[] padded = AllocationCounter.NewArray<T>(length);

        // An over-long source cannot arise from a valid Go literal (the compiler rejects an index
        // past the declared length), so it is truncated rather than checked.
        array.AsSpan(0, Math.Min(array.Length, length)).CopyTo(padded);

        // `[3]T{x}` in generic code: the elements the literal leaves out, a sparse one's gaps included.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(padded);

        return new array<T>(padded);
    }

    // The same padding for a SHORT literal whose ELEMENT zero value must itself be constructed,
    // because default(T) is not usable storage - a nested fixed array (`[2][3]uint8{}`, whose inner
    // length exists only in the Go type) or a struct whose own zero value needs construction. This
    // is the composite-literal twin of the `array(nint, Func<T>)` constructor, and it exists for the
    // same reason the padding above does: the length overload alone fixed the OUTER dimension while
    // filling it with default(T), so `[2][3]uint8{}` was 2 long with two ZERO-length elements -
    // `len(x[0])` reported 0 where Go says 3, and the first indexed write into one panicked. The
    // declared form (`var x [2][3]uint8`) routes through the zero-value construction ladder instead
    // and was always right, so the two spellings of one Go type disagreed.
    //
    // The converter supplies the factory, since only it knows the element's shape, and only when
    // the element needs one - every other element type keeps the two-argument padding above.
    public static array<T> array<T>(this T[] array, int length, Func<T> elementFactory)
    {
        T[] padded = AllocationCounter.NewArray<T>(length);
        int written = Math.Min(array.Length, length);

        array.AsSpan(0, written).CopyTo(padded);

        // Only the ZERO-FILLED tail is constructed: the literal's own elements are already whatever
        // it wrote, and re-running the factory over them would discard them.
        for (int i = written; i < length; i++)
            padded[i] = elementFactory();

        return new array<T>(padded);
    }

    // Same padding for the SparseArray projection of an INDEX-KEYED literal whose highest key
    // falls short of the declared length (`[8]byte{i: 1}` with a non-literal constant index):
    // SparseArray's own Count is `max index + 1`, which is the literal's extent, not the array's.
    public static array<T> array<T>(this IEnumerable<T> source, int length)
    {
        // Enumerable.ToArray's own result is charged by the door; its discarded growth buffers are
        // BCL-internal and uncharged.
        return AllocationCounter.Materialize(source).array(length);
    }

    // …and the needy-element form of that projection. This one is NOT the T[] overload's story with
    // a different receiver: a sparse literal's zero values are its GAPS, which can sit anywhere, not
    // only in a tail — `[4][3]uint8{1: {…}}` needs indices 0, 2 and 3 constructed. Enumerating a
    // SparseArray yields `default!` for a gap, indistinguishable afterwards from an element the
    // literal genuinely wrote, so the set positions are asked for directly instead.
    public static array<T> array<T>(this SparseArray<T> source, int length, Func<T> elementFactory)
    {
        T[] padded = AllocationCounter.NewArray<T>(length);

        for (int i = 0; i < length; i++)
            padded[i] = source.TryGetItem(i, out T value) ? value : elementFactory();

        return new array<T>(padded);
    }

    // The general enumerable form, for a needy-element projection whose source is not a
    // SparseArray. Every position past the source's own extent is constructed.
    public static array<T> array<T>(this IEnumerable<T> source, int length, Func<T> elementFactory)
    {
        return AllocationCounter.Materialize(source).array(length, elementFactory);
    }

    // array initializer from Span
    public static array<T> array<T>(this Span<T> source)
    {
        return new array<T>(source);
    }

    // array initializer from an enumerable
    public static array<T> array<T>(this IEnumerable<T> source)
    {
        // As above: the materialized array is charged, its BCL-internal growth buffers are not.
        T[] elements = AllocationCounter.Materialize(source);

        // The gaps of `[3]T{2: x}` in generic code.
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() && GoTypeArgZero.IsBuilt<T>())
            GoTypeArgZero.Fill<T>(elements);

        return new array<T>(elements);
    }
}
