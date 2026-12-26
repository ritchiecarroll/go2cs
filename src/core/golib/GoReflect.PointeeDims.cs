// GoReflect.PointeeDims.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// POINTEE DIMS -- a pointer to a slice or map of arrays keeps the array lengths of its STATIC type.
//
// Go's [N]T is one managed array<T> for every N, and a slice or map says its element's length only through an element
// or a record on its backing. One that is nil or empty has neither, so reflection behind &x could not name the length:
// `x := [][2]int(nil); json.Unmarshal(doc, &x)` built elements of length 0. Whatever put the nil there -- a
// conversion, a parameter, a result, a field, an element, a later `x = nil` -- the converter names the static type
// where the pointer enters an interface, Ꮡx.OrTypedNil(2L), and the lengths are recorded here against the box.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    // Keyed on the pointer box and weak: the lengths belong to the pointer's static type, so they hold whatever value
    // the pointee takes later, and recording them keeps nothing alive.
    private static readonly ConditionalWeakTable<object, NilContainerDims> s_pointeeDims = new();

    // Set by the first record, so a program with no such pointer never probes the table.
    private static bool s_anyPointeeDims;

    /// <summary>
    /// Records the array lengths of a live pointer's static type against its box. A box that has a record keeps it: one
    /// pointer has one type.
    /// </summary>
    /// <param name="box">The pointer, not nil.</param>
    /// <param name="dims">The array lengths along the pointee's element chain, outermost first.</param>
    /// <param name="keyDims">The array lengths of the key of the map the pointer reaches; empty for none.</param>
    internal static void RecordPointeeArrayDims(object box, ReadOnlySpan<long> dims, ReadOnlySpan<long> keyDims)
    {
        if (box is IGoArrayDimsPointer { Dims.Length: > 0 } && keyDims.IsEmpty || s_pointeeDims.TryGetValue(box, out _))
            return;

        s_pointeeDims.TryAdd(box, new NilContainerDims(nilContainerLengths(dims), nilContainerLengths(keyDims)));
        s_anyPointeeDims = true;
    }

    /// <summary>
    /// Records the array lengths of a live slice's static type on its backing, for a slice whose array lies under a
    /// second container (<c>[][][2]int</c>): its creation records none, and no element shows one.
    /// </summary>
    /// <param name="value">The slice, not nil.</param>
    /// <param name="dims">The array lengths along the element chain, outermost first.</param>
    /// <returns>The slice with the record: <paramref name="value"/>, unless its backing is the shared empty one.</returns>
    internal static slice<T> RecordNestedElemDims<T>(slice<T> value, ReadOnlySpan<long> dims)
    {
        return value.m_array is { Length: > 0 } backing && s_sliceElemDims.TryGetValue(backing, out _) ? value : WithElemDims(value, nilContainerLengths(dims)!);
    }

    /// <summary>
    /// Records the key lengths of the first map a live slice's element chain reaches on its backing, for a slice made
    /// with no record: append to a nil slice makes a new backing, and nil maps in it show no key.
    /// </summary>
    /// <param name="value">The slice, not nil.</param>
    /// <param name="keyDims">The map key's array lengths, outermost first.</param>
    /// <returns>The slice with the record: <paramref name="value"/>, unless its backing is the shared empty one.</returns>
    internal static slice<T> RecordNestedKeyDims<T>(slice<T> value, ReadOnlySpan<long> keyDims)
    {
        return value.m_array is { Length: > 0 } backing && s_sliceKeyDims.TryGetValue(backing, out _) ? value : WithElemKeyDims(value, nilContainerLengths(keyDims)!);
    }

    /// <summary>
    /// Records the array lengths of a live map's static type against its store, for a map a generic function made
    /// (<c>map[string]T{}</c>): its creation could not name them. A length recorded before stays.
    /// </summary>
    /// <param name="value">The map, not nil.</param>
    /// <param name="keyDims">The key's array lengths, outermost first; empty for none.</param>
    /// <param name="dims">The array lengths along the element chain, outermost first; empty for none.</param>
    /// <returns><paramref name="value"/>.</returns>
    internal static map<K, V> RecordMapDims<K, V>(map<K, V> value, long[] keyDims, long[] dims) where K : notnull
    {
        if (value.Store is not { } store)
            return value;

        if (keyDims.Length > 0 && !s_mapKeyDims.TryGetValue(store, out _))
            WithMapKeyDims(value, nilContainerLengths(keyDims)!);

        if (dims.Length > 0 && !s_mapElemDims.TryGetValue(store, out _))
            WithMapElemDims(value, nilContainerLengths(dims)!);

        return value;
    }

    // The lengths recorded against a pointer box, or null.
    private static NilContainerDims? pointeeDims(object? box)
    {
        return s_anyPointeeDims && box is not null && s_pointeeDims.TryGetValue(box, out NilContainerDims? recorded) ? recorded : null;
    }

    /// <summary>
    /// Whether a value of <paramref name="type"/> can hold an array whose length the value does not show: an unnamed
    /// slice, map or channel that reaches an array, or a pointer to one.
    /// </summary>
    internal static bool HidesArrayDims(Type type)
    {
        while (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
            type = type.GetGenericArguments()[0];

        if (!type.IsGenericType)
            return false;

        Type definition = type.GetGenericTypeDefinition();

        return (definition == typeof(slice<>) || definition == typeof(map<,>) || definition == typeof(channel<>)) && reachesArray(type, 0);
    }

    private static bool reachesArray(Type type, int depth)
    {
        if (!type.IsGenericType || depth > MaxLayoutDepth)
            return false;

        Type definition = type.GetGenericTypeDefinition();

        if (definition == typeof(array<>))
            return true;

        if (definition != typeof(slice<>) && definition != typeof(map<,>) && definition != typeof(channel<>) && definition != typeof(ж<>))
            return false;

        foreach (Type argument in type.GetGenericArguments())
        {
            if (reachesArray(argument, depth + 1))
                return true;
        }

        return false;
    }

    /// <summary>
    /// Refuses, by name, elements reflection made of an unnamed array type whose length is not known: they hold no
    /// storage, and a program that reads or fills them would find arrays of length 0.
    /// </summary>
    /// <param name="slice">The slice that exposes the elements.</param>
    /// <param name="from">The first element to check.</param>
    /// <param name="to">The end of the elements to check.</param>
    public static void RefuseUnsizedElements(object? slice, nint from, nint to)
    {
        if (from >= to || slice is not IArray elements || ElementType(slice.GetType()) is not { IsGenericType: true } element || element.GetGenericTypeDefinition() != typeof(array<>))
            return;

        for (nint i = from; i < to; i++)
        {
            if (elements[i] is IUnsizedArray { IsUnsized: true })
                throw RuntimeErrorPanic.UnknownGoSize("the length", element, null);
        }
    }

    /// <summary>
    /// Records a map's VALUE lengths on a map made with no static type in hand (reflect.MakeMapWithSize), the
    /// non-generic <see cref="WithMapElemDims"/>; a nil map has no store and records nothing.
    /// </summary>
    public static void RecordMapElemDims(object? map, nint[]? dims)
    {
        if (dims is { Length: > 0 } && unwrapAdapters(map) is IGoReflectMapFirstEntry { ReflectStore: { } store })
            s_mapElemDims.AddOrUpdate(store, dims);
    }
}
