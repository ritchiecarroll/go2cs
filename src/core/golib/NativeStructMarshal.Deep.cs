// NativeStructMarshal.Deep.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Reflection;
using System.Runtime.InteropServices;
using static go.GoReflect;

namespace go;

public static unsafe partial class NativeStructMarshal
{
    /// <summary>
    /// The windows funnel's form, and the linux keystone's when an argument has a pointer field: every token
    /// argument crosses as a DEEP, identity-mapped Go-layout native copy -- pointer fields included -- and every
    /// copy is decoded back after the call.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Windows hands a system DLL whatever pointer Go hands it, and Go 1.26 added callers whose pointee is
    /// reference-bearing in C#: <c>WSADuplicateSocket</c>'s <c>*WSAProtocolInfo</c> (fixed-array fields) under
    /// <c>net.FileConn</c>, and <c>SetEntriesInAcl</c>'s <c>*EXPLICIT_ACCESS</c> (a pointer field, read for
    /// <c>count</c> entries) and <c>**ACL</c> (an OUT word). The funnel refused every such token by name; this
    /// carries them, under four rules:
    /// </para>
    /// <list type="bullet">
    ///   <item><description>
    ///     COPY ONLY WHAT HAS NO ADDRESS. A pointer field whose pointee converts to a real, pinned address
    ///     (a blittable struct, a byte buffer's <c>&amp;b[0]</c>) passes that address: the callee reads and
    ///     writes the caller's own memory exactly as in Go, which overlapped I/O depends on, since it writes
    ///     the buffer after the call returns. Only a pointee that answers an order TOKEN is copied.
    ///   </description></item>
    ///   <item><description>
    ///     A COPY IS DEEP AND IDENTITY-MAPPED. Each token pointee is encoded once per call at Go's layout; a
    ///     second pointer to it (an alias, or a cycle) stores the same native address, and a pointer INTO it (a field, a
    ///     later element) the address at its Go offset. A token that names an
    ///     ELEMENT of an array or slice copies the contiguous run from that element to the end of its backing,
    ///     because a callee given <c>&amp;entries[0]</c> and a count reads <c>count</c> entries. Two fields of one
    ///     struct that has no native image are two copies: each writes back only what the callee changed in it. Where
    ///     the wider of two pointers comes second (<c>&amp;r.iov</c>, then <c>&amp;r</c>; element 2, then element 0), the
    ///     encode starts over with the wider one copied first.
    ///   </description></item>
    ///   <item><description>
    ///     EVERY COPY COMES BACK. After the call, success or failure, each field and array element the callee
    ///     changed is decoded into the storage it came from, and nothing else is written. A pointer word the callee CHANGED decodes as the address it wrote: nil for 0, the copied
    ///     box when it names a copy, and otherwise a native-address box (<see cref="NativeBox{T}"/>, the
    ///     kernel-returned kind), so an OUT word such as <c>SetEntriesInAcl</c>'s <c>newACL</c> reaches the
    ///     caller's <c>LocalFree</c> as the real address.
    ///   </description></item>
    ///   <item><description>
    ///     AN unsafe.Pointer FIELD CROSSES AS AN unsafe.Pointer ARGUMENT DOES: its number is the word, held or copied by the
    ///     same rules, so what a token in it names is copied in turn. A number with no value behind it is refused.
    ///   </description></item>
    ///   <item><description>
    ///     WHAT HAS NO NATIVE IMAGE IS REFUSED BY NAME: a string, slice, map, channel, func or interface
    ///     anywhere inside a copied pointee, a layout this class cannot prove, and a second
    ///     view of storage already copied whose offset in it is not known.
    ///   </description></item>
    /// </list>
    /// <para>
    /// PRECONDITION: the callee does not RETAIN a copied pointee past the call. Every copy is freed when the
    /// call returns, so a callee that keeps the pointer would write freed memory. That holds for every
    /// funnel call site the census found reaching here (2026-10-16: 19 live pointer arguments in auto-converted
    /// wrappers). A callee known to retain one is refused by name before any copy is made: the caller passes
    /// that check (the windows funnel keeps the list, keyed by proc name, empty today).
    /// </para>
    /// <para>
    /// PIN LIFETIME. A pointer field's pinned address (the first rule) is the box's own pin, the one every
    /// <c>uintptr(unsafe.Pointer(p))</c> takes: registered at the pin moment and held for the box's life, not
    /// released at return. That is what overlapped I/O needs, since the kernel writes the buffer after the call.
    /// <c>WSARecv</c> and <c>WSASend</c> never reach this form: they are hand-owned
    /// (<c>zsyscall_windows_wsa_impl.cs</c>), staging native WSABUFs and an OVERLAPPED whose operation pins
    /// each <c>Buf</c> until the completion is harvested, so every argument they pass is already an address.
    /// </para>
    /// </remarks>
    public static TResult CallDeep<TState, TResult>(ReadOnlySpan<nuint> args, TState state, delegate*<TState, ReadOnlySpan<nuint>, TResult> invoke)
    {
        Span<nuint> given = stackalloc nuint[args.Length];
        args.CopyTo(given);
        object? holds = golib.FieldPlaces.HoldArguments(given);

        TResult result = callDeep(given, keepUnprovable: false, state, invoke);
        GC.KeepAlive(holds);
        return result;
    }

    /// <summary>
    /// Puts the address of the field in the place of each number in <paramref name="args"/> that names a number field of a value
    /// that holds references, and says in <paramref name="anyToken"/> whether an argument is left that must cross as a copy. The
    /// caller keeps the answer alive (<see cref="GC.KeepAlive"/>) until the call has returned.
    /// </summary>
    public static object? HoldFields(Span<nuint> args, out bool anyToken)
    {
        object? holds = golib.FieldPlaces.HoldArguments(args);
        anyToken = AnyToken(args);
        return holds;
    }

    // keepUnprovable is the linux keystone's rule for an ARGUMENT this class cannot carry and cannot name a field of: a
    // token that resolves to nothing, or a layout that cannot be proven, stays a token and the kernel answers EFAULT, as
    // it does in the flat form. The windows funnel refuses both by name.
    private static TResult callDeep<TState, TResult>(ReadOnlySpan<nuint> args, bool keepUnprovable, TState state, delegate*<TState, ReadOnlySpan<nuint>, TResult> invoke)
    {
        Span<nuint> marshalled = stackalloc nuint[args.Length];
        args.CopyTo(marshalled);

        DeepCall call = new();

        try
        {
            do
            {
                call.Begin();

                for (int i = 0; i < marshalled.Length; i++)
                {
                    if (ManagedPointerTokens.IsTaggedToken(args[i]) && !(keepUnprovable && isUnprovable(args[i])))
                        marshalled[i] = call.AddressOf(args[i], $"argument {i}");
                }
            }
            while (call.StartsOver);

            call.Snapshot();
            TResult result = invoke(state, marshalled);
            call.DecodeAll();
            return result;
        }
        finally
        {
            call.FreeAll();
        }
    }

    private static bool isUnprovable(nuint token) =>
        ManagedPointerTokens.Resolve(token) is not { } box || PointeeTypeOfValue(Crossing(box)) is not { } type ||
        !HasDeepImage(type) && shapeOf(type, nilPointersAsZero: false).PointerField is null;

    /// <summary>Whether a token argument of Go type <paramref name="type"/> can cross the deep form (the guard's probe).</summary>
    internal static string? DeepRefusal(Type type) => deepRefusal(type, 0, new HashSet<Type>());

    /// <summary>
    /// The outermost value at <paramref name="box"/>'s Go address that the deep form can copy: what a token for that
    /// address is copied as.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A FIRST field's view and its struct's box are one address in Go, so they share one order token, and the token
    /// resolves to whichever was converted last: &amp;s and &amp;s.f passed together could both resolve to the narrower
    /// f, and a callee reading s from the first would read past f's copy. The token names the outermost value at that
    /// address, so that is what is copied (f lies at offset 0 inside it); a parent with no native image keeps the
    /// narrower view, which is then all the caller can have meant. A REINTERPRET view is a hop at Go offset 0 too, so
    /// <c>(*byte)(unsafe.Pointer(&amp;rdb.header))</c> widens to rdb, whose bytes a callee such as DeviceIoControl
    /// reads past the header (FieldRefBox's StorageKind, the reinterpret-of-a-first-field exception, decides when such a
    /// view crosses as a token at all).
    /// </para>
    /// <para>
    /// A WIDENED copy is the whole root, and only what the callee changed is written back: a connection whose first
    /// field is the header recvmsg blocks on keeps what another goroutine writes to its other fields meanwhile. The
    /// store goes through the narrowest view that holds every changed byte (<see cref="DeepCopy.Narrow"/>).
    /// </para>
    /// </remarks>
    internal static object WidestAtSameAddress(object box)
    {
        while (box is IFirstFieldView { FirstFieldParent: IGoReflectBox parent } &&
               PointeeTypeOfValue(parent) is { } parentType && HasDeepImage(parentType))
        {
            box = parent;
        }

        return box;
    }

    // What a pointer with no address is copied as: the outermost value at its address, or the run from the first element of
    // the array it points to. An array keeps its elements outside itself, so `&iov` of a `[2]Iovec` is `&iov[0]`.
    internal static object Crossing(object box) => FirstElement(WidestAtSameAddress(box));

    internal static object FirstElement(object box) =>
        PointeeTypeOfValue(box) is { } type && KindOf(type) == GoReflect.Array && InlineArrayLength(type) == 0 &&
        ElementOfArrayBox(box, 0, out _) is IElementRun { RunBacking: not null } element ? element : box;

    // Whether a pointer with no address crosses to native code as a copy of what it names.
    internal static bool Crosses(object box) =>
        PointeeTypeOfValue(Crossing(box)) is { } type && (shapeOf(type, nilPointersAsZero: true).Marshallable || HasDeepImage(type));

    // DeepRefusal walks the type and allocates; the widening walk asks on every ж -> uintptr of a reinterpret view, so
    // the answer, a pure function of the type, is kept per type.
    private static bool HasDeepImage(Type type) => s_hasDeepImage.GetOrAdd(type, static t => DeepRefusal(t) is null);

    private static readonly ConcurrentDictionary<Type, bool> s_hasDeepImage = new();

    // Null when every field of the type has a native image under the deep rules, else the path of the first
    // field that does not. Pointer fields are not followed here: their pointees are judged per value, when
    // the walk reaches them, which is also how a self-referencing type terminates.
    private static string? deepRefusal(Type type, int depth, HashSet<Type> active)
    {
        int kind = KindOf(type);

        // The size of an array is known from the field that holds it, and not from its type.
        if (depth > MaxDepth || depth == 0 && kind == GoReflect.Array && InlineArrayLength(type) == 0)
            return type.Name;

        switch (kind)
        {
            case GoReflect.Pointer:
                return pointerFieldElement(type) is null ? type.Name : null;
            case GoReflect.UnsafePointer:
                return null;
            case GoReflect.Array when InlineArrayLength(type) > 0:
                return Leaf.Of(type) is null ? type.Name : null;
            case GoReflect.Array:
                Type? element = ElementType(type);
                return element is null ? type.Name : deepRefusal(element, depth + 1, active) is { } inner ? "[]" + inner : null;
            case GoReflect.Struct:
                break;
            default:
                return Leaf.Of(type) is null ? type.Name : null;
        }

        if (!active.Add(type))
            return null;

        try
        {
            if (!TryGoSizeOf(type, null, out _) || GoFieldOffsets(type) is null)
                return type.Name;

            if (DefinedStructField(type) is { } valueField)
                return deepRefusal(valueField.FieldType, depth + 1, active);

            foreach (GoFieldInfo field in GoFields(type))
            {
                if (field.Path.Length != 1 || field.BoxHop[0])
                    return field.Name;

                int fieldKind = KindOf(field.Type);

                if (isReferenceKind(fieldKind) && fieldKind is not (GoReflect.Pointer or GoReflect.UnsafePointer))
                    return field.Name;

                if (fieldKind == GoReflect.Array && field.ArrayDims is not { Length: 1 })
                    return field.Name;

                if (deepRefusal(field.Type, depth + 1, active) is { } inner)
                    return field.Name + "." + inner;
            }

            return null;
        }
        finally
        {
            active.Remove(type);
        }
    }

    // The pointee type of a pointer FIELD the deep form can write back into: only a plain ж<E>, which a
    // native-address box of the same E can be stored in. A generated named-pointer wrapper is not.
    private static Type? pointerFieldElement(Type pointerType) =>
        pointerType.IsGenericType && pointerType.BaseType is not null && typeof(IGoReflectBox).IsAssignableFrom(pointerType) &&
        pointerType.IsAbstract && pointerType.GetGenericTypeDefinition() == typeof(ж<>) ? pointerType.GetGenericArguments()[0] : null;

    /// <summary>One native copy: a box's pointee, or a run of elements of one backing array.</summary>
    private sealed class DeepCopy
    {
        public required Type Type { get; init; }
        public required nint Buffer { get; set; }
        public required nuint Stride { get; init; }
        public required string Where { get; init; }

        // The Go address of the first byte: the source's order token, an allocation's base plus the offset in it.
        public required nuint Place { get; init; }

        // Whether that offset is known.
        public required bool Exact { get; init; }

        // The source: a box (Count == 1), or the box of an element, its backing array and the run's first index.
        public object? Box { get; init; }

        // The first-field view the token resolved to, when Box is the struct it was widened to; else Box itself.
        public object? Narrow { get; init; }

        public Array? Backing { get; init; }
        public int Start { get; init; }
        public int Count { get; init; } = 1;

        public nuint Size => Stride * (nuint)Count;

        // The pointers into this copy that the call was given, each at its offset: a store that one of them holds is made
        // through it.
        public List<(object Box, nuint Offset, nuint Size)>? Views { get; set; }

        // The bytes the callee was given: the second half of the allocation at Buffer (DeepCall.Snapshot).
        public byte* Given => (byte*)Buffer + Size;

        // Whether the callee changed any byte before `start` or after the `length` bytes there.
        public bool ChangedOutside(nuint start, nuint length) => changed((byte*)Buffer, Given, start) || Changed(0, start + length);

        // Whether the callee changed any byte of record `index` from `from` on.
        public bool Changed(int index, nuint from = 0) => from < Stride && changed((byte*)Buffer + (nuint)index * Stride + from, Given + (nuint)index * Stride + from, Stride - from);
    }

    private static bool changed(byte* now, byte* given, nuint size) =>
        !new ReadOnlySpan<byte>(now, checked((int)size)).SequenceEqual(new ReadOnlySpan<byte>(given, checked((int)size)));

    // The struct that `view` is the first field of, when it is a plain view of that field: the field has the view's own
    // type. A reinterpret view answers null, since a store through it would name another type.
    private static object? structOfFirstField(object view)
    {
        if (view is not IFirstFieldView { FirstFieldParent: IGoReflectBox parent } || PointeeTypeOfValue(view) is not { } type ||
            KindOf(type) != GoReflect.Struct || PointeeTypeOfValue(parent) is not { } parentType || GoFieldOffsets(parentType) is not { } offsets)
        {
            return null;
        }

        GoFieldInfo[] fields = GoFields(parentType);

        for (int i = 0; i < fields.Length && offsets[i] == 0; i++)
        {
            if (fields[i].Type == type)
                return parent;
        }

        return null;
    }

    /// <summary>A pointer word the encode wrote: where it lives in native memory and what it held.</summary>
    private readonly record struct WordSlot(nuint Written);

    /// <summary>The per-call state: the identity map, the copies in encode order, and every word written.</summary>
    private sealed class DeepCall
    {
        // The copies by the allocation they were taken from, the high half of an order token, which every view of one
        // allocation shares.
        private readonly Dictionary<nuint, List<DeepCopy>> m_byAllocation = new();
        private readonly List<DeepCopy> m_copies = new();

        // A native word's address -> the value the encode wrote there, so the decode can tell a word the
        // callee changed from one it left alone.
        private readonly Dictionary<nint, nuint> m_words = new();

        // The pointers found to be wider than one already copied, widest last found: they are copied first.
        private readonly List<(object Box, string Where)> m_wider = new();

        /// <summary>Whether a pointer turned out to hold storage already copied, so the encode has to start over.</summary>
        public bool StartsOver { get; private set; }

        /// <summary>Starts the encode, or starts it over with the wider pointers copied first.</summary>
        public void Begin()
        {
            StartsOver = false;

            if (m_wider.Count == 0)
                return;

            FreeAll();
            m_byAllocation.Clear();
            m_words.Clear();

            // All of them have their place before the first is encoded, since one can point into another.
            List<DeepCopy> reserved = new();

            for (int i = m_wider.Count - 1; i >= 0; i--)
            {
                (object box, string where) = m_wider[i];
                DeepCopy shape = shapeOf(box, box, where);

                if (holding(shape, out _) is null)
                    reserved.Add(allocate(shape));
            }

            foreach (DeepCopy copy in reserved)
                encode(copy);
        }

        // What keeps the fields still that pointer words in the copies name.
        private object? m_holds;

        /// <summary>
        /// The native address a token stands for in this call: its copy's buffer (created on first sight),
        /// offset for an element inside a copied run.
        /// </summary>
        public nuint AddressOf(nuint token, string where)
        {
            if (ManagedPointerTokens.Resolve(token) is not { } box)
            {
                throw panic($"syscall: {where} is a managed pointer token that no longer resolves to a live " +
                            "value, so it has no native image to pass");
            }

            if (StartsOver)
                return 0;

            DeepCopy shape = shapeOf(Crossing(box), box, where);

            if (holding(shape, out nuint offset) is { } copied)
            {
                if (shape.Backing is null && shape.Size < copied.Size)
                    (copied.Views ??= new()).Add((shape.Box!, offset, shape.Size));

                return (nuint)copied.Buffer + offset;
            }

            if (StartsOver)
                return 0;

            DeepCopy copy = allocate(shape);
            encode(copy);

            return (nuint)copy.Buffer;
        }

        // What a pointer is copied as, with no memory yet: the box's own value, or the run from an element to the end of
        // its backing.
        private static DeepCopy shapeOf(object box, object narrow, string where)
        {
            if (box is IElementRun run)
            {
                if (run.RunBacking is not { } backing)
                {
                    throw panic($"syscall: {where} points to an element of a collection with no contiguous " +
                                "backing array, so the run of elements a native callee reads from it has no copy");
                }

                Type element = backing.GetType().GetElementType()!;
                refuseUnlessDeep(element, where);

                return new DeepCopy
                {
                    Type = element, Buffer = 0, Stride = (nuint)GoSizeOf(element), Where = where, Place = placeOf(box), Exact = true,
                    Box = box, Backing = backing, Start = (int)run.RunIndex, Count = backing.Length - (int)run.RunIndex
                };
            }

            if (PointeeTypeOfValue(box) is not { } type)
                throw panic($"syscall: {where} is a managed pointer token whose pointee type cannot be read");

            refuseUnlessDeep(type, where);

            return new DeepCopy
            {
                Type = type, Buffer = 0, Stride = (nuint)GoSizeOf(type), Where = where, Place = placeOf(box),
                Exact = box is not IExactOrderToken { OrderTokenIsExact: false }, Box = box, Narrow = narrow
            };
        }

        // An array's own pointer and its first element are one address, the backing's. A field view keeps its place in the
        // struct, which is what the struct's copy holds.
        private static nuint placeOf(object box) =>
            box is not IFirstFieldView && box is golib.IArrayPointer { ArrayToken: var array and not 0 } ? array : ((INilPointer)box).PointerOrderToken;

        private static nuint allocationOf(nuint place) => place & ~(nuint)0xFFFF_FFFFu;

        // The copy that holds `shape` and the offset of `shape` in it, or null where nothing of it is copied yet. A copy that
        // `shape` holds in turn was made too early: the encode starts over.
        private DeepCopy? holding(DeepCopy shape, out nuint offset)
        {
            offset = 0;

            if (!m_byAllocation.TryGetValue(allocationOf(shape.Place), out List<DeepCopy>? copies))
                return null;

            nuint end = shape.Place + shape.Size;

            foreach (DeepCopy copy in copies)
            {
                nuint copyEnd = copy.Place + copy.Size;

                if (ReferenceEquals(copy.Box, shape.Box))
                    return copy;

                if (copy.Exact && shape.Exact)
                {
                    if (shape.Place >= copy.Place && end <= copyEnd)
                    {
                        offset = shape.Place - copy.Place;
                        return copy;
                    }

                    if (end <= copy.Place || shape.Place >= copyEnd)
                        continue;

                    if (shape.Place <= copy.Place && end >= copyEnd && !m_wider.Exists(wider => ReferenceEquals(wider.Box, shape.Box)))
                    {
                        m_wider.Add((shape.Box!, shape.Where));
                        StartsOver = true;
                        return null;
                    }
                }

                throw panic($"syscall: {shape.Where} aliases {copy.Where}'s storage (a field or element view of " +
                            "the same Go value), so the two cannot be copied to native memory independently");
            }

            return null;
        }

        private void encode(DeepCopy copy)
        {
            if (copy.Backing is not { } backing)
            {
                encodeValue(ReadPointerSlot(copy.Box!), copy.Type, (byte*)copy.Buffer);
                return;
            }

            for (int i = 0; i < copy.Count; i++)
                encodeValue(backing.GetValue(copy.Start + i), copy.Type, (byte*)copy.Buffer + (nuint)i * copy.Stride);
        }

        private static void refuseUnlessDeep(Type type, string where)
        {
            if (!HasDeepImage(type) && DeepRefusal(type) is { } field)
            {
                throw panic($"syscall: {where} points to a Go {type.Name} whose field {field} has no native " +
                            "image (a string, slice, map, channel, func or interface, or a layout that cannot " +
                            "be proven), so it cannot be passed to native code");
            }
        }

        private DeepCopy allocate(DeepCopy shape)
        {
            nuint bytes = shape.Size == 0 ? 1 : shape.Size * 2;
            nint buffer = (nint)NativeMemory.AlignedAlloc(bytes, 16);
            NativeMemory.Clear((void*)buffer, bytes);

            shape.Buffer = buffer;
            m_copies.Add(shape);

            nuint allocation = allocationOf(shape.Place);

            if (!m_byAllocation.TryGetValue(allocation, out List<DeepCopy>? copies))
                m_byAllocation[allocation] = copies = new();

            copies.Add(shape);
            return shape;
        }

        // ---- encode ----

        private void encodeValue(object? value, Type type, byte* at)
        {
            switch (KindOf(type))
            {
                case GoReflect.Struct:
                    encodeStruct(value!, type, at);
                    break;
                case GoReflect.Array when InlineArrayLength(type) > 0:
                    Leaf.Of(type)!.Write(value!, at);
                    break;
                case GoReflect.Array:
                    Type element = ElementType(type)!;
                    nuint stride = (nuint)GoSizeOf(element);
                    IArray array = (IArray)value!;

                    for (nint index = 0; index < array.Length; index++)
                        encodeValue(array[index], element, at + (nuint)index * stride);

                    break;
                case GoReflect.Pointer:
                    encodeWord(value, at);
                    break;
                case GoReflect.UnsafePointer:
                    encodeNumber(golib.CgoPointerWords.NumberOf(value), at);
                    break;
                default:
                    Leaf.Of(type)!.Write(value!, at);
                    break;
            }
        }

        private void encodeStruct(object structValue, Type type, byte* destination)
        {
            if (DefinedStructField(type) is { } valueField)
            {
                encodeStruct(valueField.GetValue(structValue)!, valueField.FieldType, destination);
                return;
            }

            GoFieldInfo[] fields = GoFields(type);
            nint[] offsets = GoFieldOffsets(type)!;

            for (int i = 0; i < fields.Length; i++)
            {
                GoFieldInfo field = fields[i];
                encodeValue(readField(field, structValue), field.Type, destination + offsets[i]);
            }
        }

        // A pointer word: 0 for nil, the pinned address for a pointee that has one, and the copy's buffer for
        // a token pointee (recursively, through the identity map).
        private void encodeWord(object? pointer, byte* at)
        {
            nuint word = 0;

            if (pointer is IGoReflectBox { IsNilPointer: false } box)
            {
                // A number field beside a reference is held where it is until the call has returned: the callee reads or
                // writes through this word.
                if (golib.FieldPlaces.HoldOf(box) is { } hold)
                {
                    m_holds = m_holds is null ? hold : (m_holds, hold);
                    word = hold.Address;
                }
                else
                {
                    word = box.NativeArgumentAddress();

                    if (ManagedPointerTokens.IsTaggedToken(word))
                        word = AddressOf(word, "a pointer field");
                }
            }

            *(nuint*)at = word;
            m_words[(nint)at] = word;
        }

        // The word of an unsafe.Pointer, by its number, as an argument's: a number field stays where it is until the call has
        // returned, and a token gives way to the copy of what it names.
        private void encodeNumber(nuint number, byte* at)
        {
            Span<nuint> word = [number];

            if (golib.FieldPlaces.HoldArguments(word) is { } hold)
                m_holds = m_holds is null ? hold : (m_holds, hold);

            if (ManagedPointerTokens.IsTaggedToken(word[0]))
                word[0] = AddressOf(word[0], "an unsafe.Pointer field");

            *(nuint*)at = word[0];
            m_words[(nint)at] = word[0];
        }

        // ---- decode ----

        // Taken once every argument is encoded, just before the call.
        public void Snapshot()
        {
            foreach (DeepCopy copy in m_copies)
                Buffer.MemoryCopy((void*)copy.Buffer, copy.Given, copy.Size, copy.Size);
        }

        // Only what the callee changed is written back, field by field and element by element: a run reaches the end of
        // its backing and a first field's copy is its whole struct, which is more than the callee was told of, and another
        // goroutine can be writing there while the call blocks. A slice of Iovec shared by several readers, each with
        // its own element, is one; a connection whose first field is its message header is the other.
        public void DecodeAll()
        {
            foreach (DeepCopy copy in m_copies)
            {
                byte* now = (byte*)copy.Buffer;

                if (copy.Backing is { } backing)
                {
                    for (int i = 0; i < copy.Count; i++)
                    {
                        if (!copy.Changed(i))
                            continue;

                        nuint offset = (nuint)i * copy.Stride;
                        object? element = backing.GetValue(copy.Start + i);

                        if (decodeValue(ref element, copy.Type, now + offset, copy.Given + offset))
                            backing.SetValue(element, copy.Start + i);
                    }

                    continue;
                }

                if (!copy.Changed(0))
                    continue;

                (object box, nuint at) = narrowestHolding(copy);
                object? value = ReadPointerSlot(box);

                if (decodeValue(ref value, PointeeTypeOfValue(box)!, now + at, copy.Given + at))
                    WritePointerSlot(box, value);
            }
        }

        // The store below is of a whole value, read and written back in one step, so it is made through the smallest
        // struct at the copy's address that holds every changed byte: the header itself, and not the connection it is in.
        // Where that is the whole copy, one of the pointers into it that the call was given can still hold them all.
        private static (object Box, nuint Offset) narrowestHolding(DeepCopy copy)
        {
            object narrowest = copy.Box!;
            object? view = copy.Narrow;

            // The views from the one the token resolved to outward. One that is no plain first field ends the run of
            // views found so far, and the search starts again outside it.
            while (view is not null && !ReferenceEquals(view, copy.Box))
            {
                object? parent = structOfFirstField(view);

                if (parent is null)
                    narrowest = copy.Box!;
                else if (ReferenceEquals(narrowest, copy.Box) && !copy.Changed(0, (nuint)GoSizeOf(PointeeTypeOfValue(view)!)))
                    narrowest = view;

                view = parent ?? (view as IFirstFieldView)?.FirstFieldParent;
            }

            if (!ReferenceEquals(narrowest, copy.Box) || copy.Views is null)
                return (narrowest, 0);

            nuint offset = 0, size = copy.Size;

            foreach ((object box, nuint start, nuint length) in copy.Views)
            {
                if (length < size && !copy.ChangedOutside(start, length))
                    (narrowest, offset, size) = (box, start, length);
            }

            return (narrowest, offset);
        }

        // Decodes into `value` what the callee changed, and answers whether it changed anything: a struct is decoded into
        // its boxed copy in place, for the caller to store; an array through its own storage.
        private bool decodeValue(ref object? value, Type type, byte* at, byte* given)
        {
            bool any = false;

            switch (KindOf(type))
            {
                case GoReflect.Struct when DefinedStructField(type) is { } valueField:
                    object? defined = valueField.GetValue(value);

                    if (!decodeValue(ref defined, valueField.FieldType, at, given))
                        return false;

                    valueField.SetValue(value, defined);
                    return true;
                case GoReflect.Struct:
                    GoFieldInfo[] fields = GoFields(type);
                    nint[] offsets = GoFieldOffsets(type)!;

                    for (int i = 0; i < fields.Length; i++)
                    {
                        GoFieldInfo field = fields[i];

                        if (field.IsAlignmentCarrier)
                            continue;

                        FieldInfo member = field.Path[0];
                        object? held = member.GetValue(value);

                        if (!decodeValue(ref held, field.Type, at + offsets[i], given + offsets[i]))
                            continue;

                        member.SetValue(value, held);
                        any = true;
                    }

                    return any;
                case GoReflect.Array when InlineArrayLength(type) > 0:
                    return decodeInline(ref value, Leaf.Of(type)!, at, given);
                case GoReflect.Array:
                    Type element = ElementType(type)!;
                    nuint stride = (nuint)GoSizeOf(element);
                    IArray array = (IArray)value!;

                    for (nint index = 0; index < array.Length; index++)
                    {
                        nuint offset = (nuint)index * stride;

                        if (!changed(at + offset, given + offset, stride))
                            continue;

                        object? item = array[index];

                        if (!decodeValue(ref item, element, at + offset, given + offset))
                            continue;

                        array[index] = item;
                        any = true;
                    }

                    return any;
                case GoReflect.Pointer or GoReflect.UnsafePointer:
                    if (!changed(at, given, (nuint)sizeof(nuint)))
                        return false;

                    value = decodeWord(value, type, at);
                    return true;
                default:
                    Leaf leaf = Leaf.Of(type)!;

                    if (!changed(at, given, (nuint)leaf.Size))
                        return false;

                    value = leaf.Read(at);
                    return true;
            }
        }

        // An array the converter holds inline is one block of bytes: the bytes the callee changed, over the ones there now.
        private static bool decodeInline(ref object? value, Leaf leaf, byte* at, byte* given)
        {
            if (!changed(at, given, (nuint)leaf.Size))
                return false;

            byte* merged = (byte*)NativeMemory.Alloc((nuint)leaf.Size);

            try
            {
                leaf.Write(value!, merged);

                for (nint i = 0; i < leaf.Size; i++)
                {
                    if (at[i] != given[i])
                        merged[i] = at[i];
                }

                value = leaf.Read(merged);
                return true;
            }
            finally
            {
                NativeMemory.Free(merged);
            }
        }

        private object? decodeWord(object? pointer, Type pointerType, byte* at)
        {
            nuint now = *(nuint*)at;

            // Unchanged: the managed pointer still names what the word was built from (a copied pointee comes
            // back through its own copy's decode).
            if (m_words.TryGetValue((nint)at, out nuint written) && written == now)
                return pointer;

            if (now == 0)
                return null;

            // The callee pointed the word at one of this call's copies. The start of a box's copy is that box;
            // anywhere else in a copy (an element of a run, an interior field) is memory freed at return, so a
            // native box over it would dangle: refused by name rather than decoded.
            foreach (DeepCopy copy in m_copies)
            {
                if (now < (nuint)copy.Buffer || now >= (nuint)copy.Buffer + copy.Size)
                    continue;

                if (copy is { Backing: null, Box: { } box } && now == (nuint)copy.Buffer)
                    return pointerFieldElement(pointerType) is null ? golib.CgoPointerWords.UnsafePointerOf(pointerType, ((INilPointer)box).StableAddress()) : box;

                throw panic($"syscall: native code left a pointer word naming the inside of a Go {copy.Type.Name} " +
                            "copy, which is freed when the call returns");
            }

            return pointerFieldElement(pointerType) is { } element ? NewNativeBox(element, now) : golib.CgoPointerWords.UnsafePointerOf(pointerType, now);
        }

        public void FreeAll()
        {
            foreach (DeepCopy copy in m_copies)
                NativeMemory.AlignedFree((void*)copy.Buffer);

            m_copies.Clear();
            GC.KeepAlive(m_holds);
        }
    }

    // A native-address box over an element type known only at run time (the kernel-returned kind), from the element's
    // type operations: a closed generic method made at run time has no Native AOT code (1.26.10.2 seat #18).
    private static object NewNativeBox(Type element, nuint address) => GoTypeOps.Of(element).NewNativeBox(address);
}

/// <summary>
/// An element pointer's backing array and absolute index, when it has one (the fast arm of
/// <see cref="ElemRefBox{T}"/>): what the deep marshal, and the shared one behind the darwin libc funnel and
/// the linux keystone, copy a contiguous run from.
/// </summary>
internal interface IElementRun
{
    Array? RunBacking { get; }

    nint RunIndex { get; }
}
