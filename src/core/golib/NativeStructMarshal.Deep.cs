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
using go.golib;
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
    ///     second pointer to it (an alias, or a cycle) stores the same native address. A token that names an
    ///     ELEMENT of an array or slice copies the contiguous run from that element to the end of its backing,
    ///     because a callee given <c>&amp;entries[0]</c> and a count reads <c>count</c> entries.
    ///   </description></item>
    ///   <item><description>
    ///     EVERY COPY COMES BACK. After the call, success or failure, each field and array element the callee
    ///     changed is decoded into the storage it came from, and nothing else is written. A pointer word the callee CHANGED decodes as the address it wrote: nil for 0, the copied
    ///     box when it names a copy, and otherwise a native-address box (<see cref="NativeBox{T}"/>, the
    ///     kernel-returned kind), so an OUT word such as <c>SetEntriesInAcl</c>'s <c>newACL</c> reaches the
    ///     caller's <c>LocalFree</c> as the real address.
    ///   </description></item>
    ///   <item><description>
    ///     AN unsafe.Pointer FIELD CROSSES AS THE ARGUMENT <c>uintptr(p)</c> WOULD: the pinned address of the storage it
    ///     was minted over, the number it carries when it was minted over none (a mapping, C memory), and a copy where
    ///     the storage has no address. SIOCETHTOOL's <c>ifreq</c> is one: its data field names the record the kernel fills.
    ///   </description></item>
    ///   <item><description>
    ///     WHAT HAS NO NATIVE IMAGE IS REFUSED BY NAME: a string, slice, map, channel, func or interface anywhere
    ///     inside a copied pointee, an unsafe.Pointer over a func, a layout this class cannot prove, and a box that is
    ///     another VIEW (a field view beside its struct's box, either order) of storage already copied.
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
    public static TResult CallDeep<TState, TResult>(ReadOnlySpan<nuint> args, TState state, delegate*<TState, ReadOnlySpan<nuint>, TResult> invoke) =>
        callDeep(args, keepUnprovable: false, state, invoke);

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
            for (int i = 0; i < marshalled.Length; i++)
            {
                if (!ManagedPointerTokens.IsTaggedToken(marshalled[i]) || keepUnprovable && isUnprovable(marshalled[i]))
                    continue;

                marshalled[i] = call.AddressOf(marshalled[i], $"argument {i}");
            }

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
        ManagedPointerTokens.Resolve(token) is not { } box || PointeeTypeOfValue(WidestAtSameAddress(box)) is not { } type ||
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

    // DeepRefusal walks the type and allocates; the widening walk asks on every ж -> uintptr of a reinterpret view, so
    // the answer, a pure function of the type, is kept per type.
    private static bool HasDeepImage(Type type) => s_hasDeepImage.GetOrAdd(type, static t => DeepRefusal(t) is null);

    private static readonly ConcurrentDictionary<Type, bool> s_hasDeepImage = new();

    // Null when every field of the type has a native image under the deep rules, else the path of the first
    // field that does not. Pointer fields are not followed here: their pointees are judged per value, when
    // the walk reaches them, which is also how a self-referencing type terminates.
    private static string? deepRefusal(Type type, int depth, HashSet<Type> active)
    {
        if (depth > MaxDepth)
            return type.Name;

        int kind = KindOf(type);

        switch (kind)
        {
            case GoReflect.Pointer:
                return pointerFieldElement(type) is null ? type.Name : null;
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

            foreach (GoFieldInfo field in GoFields(type))
            {
                if (field.Path.Length != 1 || field.BoxHop[0])
                    return field.Name;

                int fieldKind = KindOf(field.Type);

                // unsafe.Pointer names no type here; what it was minted over is judged per value.
                if (fieldKind == GoReflect.UnsafePointer)
                    continue;

                if (isReferenceKind(fieldKind) && fieldKind != GoReflect.Pointer)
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
        public required nint Buffer { get; init; }
        public required nuint Stride { get; init; }
        public required string Where { get; init; }

        // Exactly one of the two sources: a box (Count == 1), or a backing array and the run's first index.
        public object? Box { get; init; }

        // The first-field view the token resolved to, when Box is the struct it was widened to; else Box itself.
        public object? Narrow { get; init; }

        public Array? Backing { get; init; }
        public int Start { get; init; }
        public int Count { get; init; } = 1;

        public nuint Size => Stride * (nuint)Count;

        // The bytes the callee was given: the second half of the allocation at Buffer (DeepCall.Snapshot).
        public byte* Given => (byte*)Buffer + Size;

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
        private readonly Dictionary<object, DeepCopy> m_byBox = new(ReferenceEqualityComparer.Instance);
        private readonly Dictionary<Array, DeepCopy> m_byBacking = new(ReferenceEqualityComparer.Instance);

        // The storage each copy was taken from (ManagedPointerTokens.AllocationIdOf, which every view of one
        // allocation shares), so a second box that is a VIEW of storage already copied is caught: two
        // independent copies of one storage would come back last-writer-wins.
        private readonly Dictionary<ulong, DeepCopy> m_byAllocation = new();
        private readonly List<DeepCopy> m_copies = new();

        // A native word's address -> the value the encode wrote there, so the decode can tell a word the
        // callee changed from one it left alone.
        private readonly Dictionary<nint, nuint> m_words = new();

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

            object narrow = box;
            box = WidestAtSameAddress(box);

            if (m_byBox.TryGetValue(box, out DeepCopy? known))
                return (nuint)known.Buffer;

            if (box is IElementRun run)
            {
                if (run.RunBacking is not { } backing)
                {
                    throw panic($"syscall: {where} points to an element of a collection with no contiguous " +
                                "backing array, so the run of elements a native callee reads from it has no copy");
                }

                return addressInRun(box, backing, (int)run.RunIndex, where);
            }

            if (PointeeTypeOfValue(box) is not { } type)
                throw panic($"syscall: {where} is a managed pointer token whose pointee type cannot be read");

            refuseUnlessDeep(type, where);

            ulong allocation = ManagedPointerTokens.AllocationIdOf(box);
            refuseViewAlias(allocation, where);

            nuint stride = (nuint)GoSizeOf(type);
            DeepCopy copy = allocate(new DeepCopy { Type = type, Buffer = 0, Stride = stride, Where = where, Box = box, Narrow = narrow }, stride);
            m_byBox[box] = copy;
            m_byAllocation[allocation] = copy;

            object? value = ReadPointerSlot(box);
            encodeValue(value, type, (byte*)copy.Buffer);

            return (nuint)copy.Buffer;
        }

        private nuint addressInRun(object box, Array backing, int index, string where)
        {
            if (m_byBacking.TryGetValue(backing, out DeepCopy? run))
            {
                // An alias into a run already copied: the same native element.
                if (index >= run.Start && index < run.Start + run.Count)
                    return (nuint)run.Buffer + (nuint)(index - run.Start) * run.Stride;

                throw panic($"syscall: {where} points to element {index} of an array whose run from element " +
                            $"{run.Start} is already being passed; an earlier element cannot join it");
            }

            Type type = backing.GetType().GetElementType()!;
            refuseUnlessDeep(type, where);

            ulong allocation = ManagedPointerTokens.AllocationIdOf(box);
            refuseViewAlias(allocation, where);

            nuint stride = (nuint)GoSizeOf(type);
            int count = backing.Length - index;
            DeepCopy copy = allocate(new DeepCopy { Type = type, Buffer = 0, Stride = stride, Where = where, Backing = backing, Start = index, Count = count }, stride * (nuint)count);

            m_byBacking[backing] = copy;
            m_byBox[box] = copy;
            m_byAllocation[allocation] = copy;

            for (int i = 0; i < count; i++)
                encodeValue(backing.GetValue(index + i), type, (byte*)copy.Buffer + (nuint)i * stride);

            return (nuint)copy.Buffer;
        }

        // A box that is a different VIEW of storage already copied (a field view beside its struct's own box,
        // either order, or two field views of one struct): refused by name rather than copied twice.
        private void refuseViewAlias(ulong allocation, string where)
        {
            if (m_byAllocation.TryGetValue(allocation, out DeepCopy? earlier))
            {
                throw panic($"syscall: {where} aliases {earlier.Where}'s storage (a field or element view of " +
                            "the same Go value), so the two cannot be copied to native memory independently");
            }
        }

        private static void refuseUnlessDeep(Type type, string where)
        {
            if (DeepRefusal(type) is { } field)
            {
                throw panic($"syscall: {where} points to a Go {type.Name} whose field {field} has no native " +
                            "image (a string, slice, map, channel, func or interface, or a layout that cannot " +
                            "be proven), so it cannot be passed to native code");
            }
        }

        private DeepCopy allocate(DeepCopy shape, nuint size)
        {
            nuint bytes = size == 0 ? 1 : size * 2;
            nint buffer = (nint)NativeMemory.AlignedAlloc(bytes, 16);
            NativeMemory.Clear((void*)buffer, bytes);

            DeepCopy copy = new()
            {
                Type = shape.Type, Buffer = buffer, Stride = shape.Stride, Where = shape.Where,
                Box = shape.Box, Narrow = shape.Narrow, Backing = shape.Backing, Start = shape.Start, Count = shape.Count
            };

            m_copies.Add(copy);
            return copy;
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
                default:
                    Leaf.Of(type)!.Write(value!, at);
                    break;
            }
        }

        private void encodeStruct(object structValue, Type type, byte* destination)
        {
            GoFieldInfo[] fields = GoFields(type);
            nint[] offsets = GoFieldOffsets(type)!;

            for (int i = 0; i < fields.Length; i++)
            {
                GoFieldInfo field = fields[i];
                object? value = readField(field, structValue);

                if (KindOf(field.Type) == GoReflect.UnsafePointer)
                {
                    encodeUnsafePointer(value, $"the unsafe.Pointer in field {field.Name} of a Go {type.Name}", destination + offsets[i]);
                    continue;
                }

                encodeValue(value, field.Type, destination + offsets[i]);
            }
        }

        // A pointer word: 0 for nil, the pinned address for a pointee that has one, and the copy's buffer for
        // a token pointee (recursively, through the identity map).
        private void encodeWord(object? pointer, byte* at)
        {
            nuint word = 0;

            if (pointer is IGoReflectBox { IsNilPointer: false } box)
            {
                word = box.NativeArgumentAddress();

                if (ManagedPointerTokens.IsTaggedToken(word))
                    word = AddressOf(word, "a pointer field");
            }

            *(nuint*)at = word;
            m_words[(nint)at] = word;
        }

        // An unsafe.Pointer word: 0 for nil, and otherwise what a pointer word holds, asked of the storage the pointer was
        // minted over. A FromBox mint's own number is a transient address, so it is never the one written.
        private void encodeUnsafePointer(object? pointer, string where, byte* at)
        {
            nuint word = 0;

            if (!IsNilGoValue(pointer))
            {
                word = numberOf(pointer!);

                if (GoFuncCookie.IsCookie(word))
                    throw panic($"syscall: {where} names a Go func, which has no native image");

                if (ManagedPointerTokens.IsTaggedToken(word))
                    word = AddressOf(word, where);
            }

            *(nuint*)at = word;
            m_words[(nint)at] = word;
        }

        private static nuint numberOf(object value)
        {
            // `type P unsafe.Pointer` holds the pointer in its wrapper.
            object pointer = value is IUnsafePointer ? value : TryUnwrapWrapperValue(value, out object? inner) ? inner! : value;
            nuint number = (nuint)((ж<uintptr>)pointer).Value;

            if (ManagedPointerTokens.IsTaggedToken(number) || GoFuncCookie.IsCookie(number))
                return number;

            // A pointer moved by unsafe.Add carries the native box of where it arrived, whose address is the number.
            return ((IUnsafePointer)pointer).RetainedSource is IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false } source
                ? source.NativeArgumentAddress()
                : number;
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

                object box = narrowestHolding(copy);
                object? value = ReadPointerSlot(box);

                if (decodeValue(ref value, PointeeTypeOfValue(box)!, now, copy.Given))
                    WritePointerSlot(box, value);
            }
        }

        // The store below is of a whole value, read and written back in one step, so it is made through the smallest
        // struct at the copy's address that holds every changed byte: the header itself, and not the connection it is in.
        private static object narrowestHolding(DeepCopy copy)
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

            return narrowest;
        }

        // Decodes into `value` what the callee changed, and answers whether it changed anything: a struct is decoded into
        // its boxed copy in place, for the caller to store; an array through its own storage.
        private bool decodeValue(ref object? value, Type type, byte* at, byte* given)
        {
            bool any = false;

            switch (KindOf(type))
            {
                case GoReflect.Struct:
                    GoFieldInfo[] fields = GoFields(type);
                    nint[] offsets = GoFieldOffsets(type)!;

                    for (int i = 0; i < fields.Length; i++)
                    {
                        GoFieldInfo field = fields[i];

                        if (field.IsAlignmentCarrier)
                            continue;

                        FieldInfo member = field.Path[0];

                        if (KindOf(field.Type) == GoReflect.UnsafePointer)
                        {
                            if (!changed(at + offsets[i], given + offsets[i], (nuint)sizeof(nuint)))
                                continue;

                            member.SetValue(value, decodeUnsafePointer(field.Type, at + offsets[i]));
                            any = true;
                            continue;
                        }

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
                case GoReflect.Pointer:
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

                if (copy.Box is { } box && now == (nuint)copy.Buffer)
                    return box;

                throw panic($"syscall: native code left a pointer word naming the inside of a Go {copy.Type.Name} " +
                            "copy, which is freed when the call returns");
            }

            return NewNativeBox(pointerFieldElement(pointerType)!, now);
        }

        // An unsafe.Pointer the callee wrote is the address it wrote. One that names this call's copies would dangle, and
        // one that names Go memory has no box to carry, so each is refused by name.
        private object? decodeUnsafePointer(Type type, byte* at)
        {
            nuint now = *(nuint*)at;

            if (m_copies.Exists(copy => now >= (nuint)copy.Buffer && now < (nuint)copy.Buffer + copy.Size) || GoPointerWords.NamesGoMemory(now))
                throw panic("syscall: native code left an unsafe.Pointer field naming Go memory the call was given, which has no Go pointer to come back as");

            return CgoPointerWords.DecodeWord(type, at, overGoMemory: false);
        }

        public void FreeAll()
        {
            foreach (DeepCopy copy in m_copies)
                NativeMemory.AlignedFree((void*)copy.Buffer);

            m_copies.Clear();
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
