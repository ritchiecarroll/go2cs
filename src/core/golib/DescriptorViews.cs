// DescriptorViews.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Buffers.Binary;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// What a type descriptor holds, each part at the offset Go's compiler puts it: <c>internal/abi</c>'s Type and, behind it, what
/// the kind adds (a map's key, elem and hash function). internal/abi fills it in; <see cref="DescriptorViews"/> reads a
/// struct of the program's own out of it.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class DescriptorWords
{
    private readonly Dictionary<nint, object?> m_words = [];
    private byte[] m_bytes = [];
    private bool[] m_known = [];

    /// <summary>A number of <paramref name="size"/> bytes.</summary>
    public DescriptorWords Number(nint offset, int size, ulong value)
    {
        if (m_bytes.Length < offset + size)
        {
            System.Array.Resize(ref m_bytes, (int)offset + size);
            System.Array.Resize(ref m_known, (int)offset + size);
        }

        Span<byte> bytes = stackalloc byte[8];
        BinaryPrimitives.WriteUInt64LittleEndian(bytes, value);
        bytes[..size].CopyTo(m_bytes.AsSpan((int)offset));
        m_known.AsSpan((int)offset, size).Fill(true);

        return this;
    }

    /// <summary>A pointer or a func, or null for a nil one.</summary>
    public DescriptorWords Word(nint offset, object? value)
    {
        m_words[offset] = value;

        // The number of a func is not known here, so a program that reads its word as one is refused.
        return value is Delegate ? this : Number(offset, 8, value is INilPointer { IsNilPointer: false } pointer ? pointer.StableAddress() : 0);
    }

    internal bool TryNumber(nint offset, int size, out ulong value)
    {
        value = 0;

        if (offset + size > m_known.Length || m_known.AsSpan((int)offset, size).Contains(false))
            return false;

        Span<byte> bytes = stackalloc byte[8];
        bytes.Clear();
        m_bytes.AsSpan((int)offset, size).CopyTo(bytes);
        value = BinaryPrimitives.ReadUInt64LittleEndian(bytes);

        return true;
    }

    internal bool TryWord(nint offset, out object? value) => m_words.TryGetValue(offset, out value);
}

/// <summary>
/// A pointer to a type descriptor read as a pointer to a struct of the program's own that repeats Go's layout of it:
/// <c>(*mapIface)(unsafe.Pointer(&amp;m)).typ.hasher</c> takes a map's hash function so (dolthub/maphash, cockroachdb/swiss).
/// </summary>
/// <remarks>
/// The struct is filled in once for each descriptor and type, from <see cref="DescriptorWords"/>. A struct with a field that
/// this runtime has no value for is no view, and the pointer panics by name on a read as it did. In Go a descriptor lies in memory that a
/// program cannot write, so nothing is ever carried back.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class DescriptorViews
{
    private static Func<object, DescriptorWords?>? s_wordsOf;
    private static readonly ConcurrentDictionary<(object Descriptor, Type Read), object?> s_views = new();

    /// <summary>internal/abi's registration: the words of a descriptor, null for any other box.</summary>
    public static void Register(Func<object, DescriptorWords?> wordsOf) => s_wordsOf = wordsOf;

    /// <summary>The pointer <paramref name="descriptor"/> as one of the type of <paramref name="nil"/>, or null where it is no view.</summary>
    internal static object? ViewOf(object descriptor, IReinterpretSource nil) =>
        wordsOf(descriptor, nil.PointeeType) is { } words ? nil.ViewOver(words) : null;

    private static object? wordsOf(object descriptor, Type read)
    {
        if (s_wordsOf is null || !read.IsValueType)
            return null;

        if (s_views.TryGetValue((descriptor, read), out object? known))
            return known;

        // Only a descriptor is kept in the table: each lives as long as the program.
        return s_wordsOf(descriptor) is { } words
            ? s_views.GetOrAdd((descriptor, read), TryRead(words, 0, read, null, out object? value) ? new View(descriptor, value!) : null)
            : null;
    }

    /// <summary>Go's hash function of a map key: the hash of the <paramref name="key"/> at <paramref name="pointer"/>, spread over all bits.</summary>
    public static nuint HashAt(Type key, object? pointer, nuint seed)
    {
        ulong hash = (uint)GoEqualityComparer.InterfacePartHash(ValueAt(key, pointer));

        hash = (hash ^ seed) * 0x9E3779B97F4A7C15;
        hash = (hash ^ hash >> 32) * 0xD6E8FEB86659FD93;

        return (nuint)(hash ^ hash >> 32);
    }

    /// <summary>Whether the two values of <paramref name="type"/> at the pointers are equal, a descriptor's own <c>equal</c>.</summary>
    public static bool EqualAt(Type type, object? left, object? right) => GoEqualityComparer.RootsEqual(ValueAt(type, left), ValueAt(type, right));

    private static object? ValueAt(Type type, object? pointer)
    {
        if (PointerWords.IsNil(pointer))
            throw RuntimeErrorPanic.NilPointerDereference();

        object box = GoTypeOps.AtWord(type, ((ж<uintptr>)pointer!).Value.Value, ((IUnsafePointer)pointer).RetainedSource);

        return ((IGoReflectPointer)box).ReadReflectSlot();
    }

    private static bool TryRead(DescriptorWords words, nint offset, Type type, nint[]? dims, out object? value)
    {
        value = null;

        if (typeof(Delegate).IsAssignableFrom(type))
        {
            if (!words.TryWord(offset, out object? func) || func is not (null or Delegate))
                return false;

            value = GoFuncViews.As((Delegate?)func, type);
            return true;
        }

        if (type.IsClass)
            return words.TryWord(offset, out object? pointer) && pointer is null or INilPointer && TryPointer(pointer, type, out value);

        switch (GoReflect.KindOf(type))
        {
            case var kind and >= GoReflect.Int and <= GoReflect.Uintptr:
                int size = (int)GoReflect.GoSizeOf(type);
                return words.TryNumber(offset, size, out ulong number) && GoReflect.TryConvertTo(NumberOf(kind, number), type, out value);

            case GoReflect.Array:
                return TryArray(words, offset, type, dims, out value);

            case GoReflect.Struct:
                return TryStruct(words, offset, type, out value);

            default:
                return false;
        }
    }

    private static bool TryPointer(object? pointer, Type type, out object? value)
    {
        value = null;

        if (pointer is null)
            return true;

        if (typeof(IUnsafePointer).IsAssignableFrom(type))
            value = PointerWords.Of(pointer);
        else if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
            value = HeaderPointer.FactoryOf(type)!(pointer);

        return value is not null;
    }

    private static object NumberOf(nint kind, ulong number) => kind switch
    {
        GoReflect.Int => (nint)number,
        GoReflect.Int8 => (sbyte)number,
        GoReflect.Int16 => (short)number,
        GoReflect.Int32 => (int)number,
        GoReflect.Int64 => (long)number,
        GoReflect.Uint => (nuint)number,
        GoReflect.Uint8 => (byte)number,
        GoReflect.Uint16 => (ushort)number,
        GoReflect.Uint32 => (uint)number,
        GoReflect.Uint64 => number,
        _ => new uintptr((nuint)number)
    };

    private static bool TryArray(DescriptorWords words, nint offset, Type type, nint[]? dims, out object? value)
    {
        value = GoReflect.ZeroValueOf(type, dims);

        if (value is not IArray array || GoReflect.ElementType(type) is not { } element)
            return false;

        nint[]? inner = dims is { Length: > 1 } ? dims[1..] : null;
        nint stride = GoReflect.GoSizeOf(element, inner);

        for (nint i = 0; i < array.Length; i++)
        {
            if (stride <= 0 || !TryRead(words, offset + i * stride, element, inner, out object? item))
                return false;

            array[i] = item;
        }

        return true;
    }

    private static bool TryStruct(DescriptorWords words, nint offset, Type type, out object? value)
    {
        value = GoReflect.DefaultValueOf(type);

        if (value is null || GoReflect.GoFieldOffsets(type) is not { } offsets)
            return false;

        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(type);

        if (fields.Length != offsets.Length)
            return false;

        for (int i = 0; i < fields.Length; i++)
        {
            GoReflect.GoFieldInfo field = fields[i];

            if (field.IsInlineArray || field.IsTwin || field.IsAlignmentCarrier || System.Array.IndexOf(field.BoxHop, true) >= 0 ||
                !TryRead(words, offset + offsets[i], field.Type, field.ArrayDims, out object? held))
                return false;

            Store(value, field.Path, held);
        }

        return true;
    }

    // A type defined over a struct holds the struct in one field of its own, which the path passes through.
    private static void Store(object target, ReadOnlySpan<FieldInfo> path, object? value)
    {
        if (path.Length > 1)
        {
            object inner = path[0].GetValue(target)!;
            Store(inner, path[1..], value);
            value = inner;
        }

        path[0].SetValue(target, value);
    }

    // The struct, boxed, as the storage of a pointer whose identity is the descriptor's.
    private sealed class View(object descriptor, object value) : INilPointer, IInteriorPointer, IAllocationIdentity, IReinterpretView, IReinterpretSource
    {
        // A boxed value's data: its type pointer comes first, then the value.
        private sealed class RawData
        {
            internal byte First;
        }

        object IReinterpretView.ReinterpretRoot => descriptor;

        public bool IsNilPointer => false;

        public nuint PointerOrderToken => ((INilPointer)descriptor).PointerOrderToken;

        public object ReferentObject => ((INilPointer)descriptor).ReferentObject;

        public ulong AllocationId => ((IAllocationIdentity)descriptor).AllocationId;

        Type IReinterpretSource.PointeeType => value.GetType();

        int IReinterpretSource.PointeeSize => RuntimeHelpers.SizeOf(value.GetType().TypeHandle);

        // A view of this view is one of the descriptor.
        bool IReinterpretSource.PointeeContainsReferences => true;

        ref byte IReinterpretSource.RawSlot => ref Unsafe.As<RawData>(value).First;

        bool IReinterpretSource.TryGetElementArray([NotNullWhen(true)] out System.Array? backing, out nint index)
        {
            (backing, index) = (null, 0);
            return false;
        }

        object IReinterpretSource.ViewOver(object root) =>
            throw new PanicException((@string)"go2cs: a view of a type descriptor has no pointee of its own");

        public override bool Equals(object? obj) => obj is View other && descriptor.Equals(other.Descriptor);

        public override int GetHashCode() => descriptor.GetHashCode();

        private object Descriptor => descriptor;
    }
}
