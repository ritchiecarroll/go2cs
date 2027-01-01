// Pointee.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// What a conversion to <c>*T</c> asks of T: facts of the type, and the few boxes that only code compiled for T can make. The
/// conversion itself (<see cref="PointerNumbers"/>) is compiled once; as a part of <see cref="ж{T}"/> it was compiled for every
/// pointer type of a program, 1,438 copies in a small one.
/// </summary>
internal abstract class Pointee(Type type, int size, bool holdsReferences, bool isArray)
{
    internal readonly Type Type = type;
    internal readonly int Size = size;
    internal readonly bool HoldsReferences = holdsReferences;

    /// <summary>A Go fixed array: array&lt;E&gt;, or a defined type over one.</summary>
    internal readonly bool IsArray = isArray;

    // Decided at the first question, by the type alone.
    private volatile int m_kind;

    private const int Known = 1, Struct = 2, BeginsInArray = 4, GoArray = 8, Word = 16, OneField = 32;

    /// <summary>golib's own array&lt;E&gt;.</summary>
    internal bool IsGoArray => (kind() & GoArray) != 0;

    internal bool IsStruct => (kind() & Struct) != 0;

    /// <summary>A struct whose first field is an array, or a struct that begins with one.</summary>
    internal bool BeginsWithArray => (kind() & BeginsInArray) != 0;

    /// <summary>One reference that a number can name, a pointer or a func, or a struct of one (PointerWordViews.cs).</summary>
    internal bool IsWord => (kind() & Word) != 0;

    /// <summary>
    /// Whether <c>(*T)(p)</c> asks first for the T around what p names (PointerExtensions.HolderOf): an array, a struct that begins
    /// with one, and a struct of one field.
    /// </summary>
    internal bool IsHolder => IsArray || (kind() & (BeginsInArray | OneField)) != 0;

    /// <summary>The bytes that a read through the pointer is sure to use (NativeBox&lt;T&gt;.s_used).</summary>
    internal nuint Used => HoldsReferences || IsStruct ? 1 : (nuint)Size;

    private int kind() => m_kind is not 0 and var known ? known : m_kind = decide();

    private int decide()
    {
        int kind = Known;

        if (Type.IsGenericType && Type.GetGenericTypeDefinition() == typeof(array<>))
            kind |= GoArray;

        if (Type.IsValueType && !Type.IsPrimitive && GoReflect.KindOf(Type) is GoReflect.Struct)
        {
            kind |= GoReflect.BeginsWithArray(Type) ? Struct | BeginsInArray : Struct;

            if (ReinterpretAliasing.FieldTypes(Type).Length == 1)
                kind |= OneField;
        }

        if (HoldsReferences && PointerWordView.WordOf(Type) is not null)
            kind |= Word;

        return kind;
    }

    private Func<object, object?>? m_accepts;

    /// <summary><see cref="IsPointer"/> as <see cref="ManagedPointerTokens.ResolveWhere(nuint, Func{object, object?})"/> asks it.</summary>
    internal Func<object, object?> Accepts => m_accepts ??= box => IsPointer(box) ? box : null;

    /// <summary>Whether <paramref name="box"/> is a <c>*T</c>.</summary>
    internal abstract bool IsPointer(object? box);

    /// <summary>A pointer to a new T of no size, or null for a T that has one.</summary>
    internal abstract object? NewZeroSize();

    /// <summary>The pointer to the T at <paramref name="address"/>, inside the memory that <paramref name="extent"/> spans.</summary>
    internal abstract object NewNative(nuint address, NativeExtent? extent, object? source, bool aliasesAnOrderToken);

    /// <summary>A pointer that reads the storage of <paramref name="root"/>, an <see cref="IReinterpretSource"/>, as a T.</summary>
    internal abstract object NewView(object root);

    /// <summary>The pointer to what <paramref name="storage"/>, a <see cref="PointerWordView"/>, answers.</summary>
    internal abstract object NewWordView(IReinterpretSource storage);

    internal object NewNative(nuint address, object? source, bool aliasesAnOrderToken = false) =>
        NewNative(address, source is null || aliasesAnOrderToken ? null : NativeDerivation.ExtentOf(source), source, aliasesAnOrderToken);
}

internal sealed class Pointee<T>() : Pointee(typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>(), ж<T>.IsArrayPointee)
{
    internal static readonly Pointee<T> Instance = new();

    internal override bool IsPointer(object? box) => box is ж<T>;

    internal override object? NewZeroSize() => GoZeroSizeFacts<T>.IsZeroSize ? new StandardBox<T>(default(T)!) : null;

    internal override object NewNative(nuint address, NativeExtent? extent, object? source, bool aliasesAnOrderToken) =>
        new NativeBox<T>(address, null, source, aliasesAnOrderToken, extent);

    internal override object NewWordView(IReinterpretSource storage) => PointerWordView.PointerTo<T>(storage);

    internal override object NewView(object root) => new FieldRefBox<T>(root, ж<T>.RootReinterpretRef);
}
