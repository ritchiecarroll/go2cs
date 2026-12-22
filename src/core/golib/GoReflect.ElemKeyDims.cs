// GoReflect.ElemKeyDims.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;

namespace go;

// ---------------------------------------------------------------------------------------------
// ELEMENT-CHAIN MAP KEY DIMS (P1-FIELD-ELEM-MAPKEY-DIMS) -- a slice, array, channel or pointer has no key of its own,
// so its descriptor's key slot holds the key lengths of the first map its element chain reaches, and abi.Elem hands
// them down until that map consumes them. A struct FIELD of such a type carries them off its record; this file is
// the VALUE route's half: the creation records and the reader abi.TypeOf asks, so a value names the descriptor its
// field names. The map's own records (s_mapKeyDims, WithMapKeyDims) live in GoReflect.TypeLayout.cs.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    // A slice's ELEMENT-CHAIN MAP KEY lengths (`[]map[[2]int]bool`, `[][]map[[5]int]bool`), recorded where the slice
    // is CREATED, keyed on its backing: the WithElemDims twin for the key of the first map the element chain
    // reaches. A slice has no key of its own, so its descriptor's key slot holds that map's (abi Elem hands it down
    // until the map consumes it), and a struct FIELD of the type carries it off its record. An empty slice has no
    // map to read the key from, so without the record its value named a different descriptor than the field.
    private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, nint[]> s_sliceKeyDims = new();

    /// <summary>
    /// Records the key lengths of the first map a freshly created slice's element chain reaches, and answers the
    /// slice: <c>GoReflect.WithElemKeyDims(new map&lt;array&lt;nint&gt;, bool&gt;[]{}.slice(), 2)</c>.
    /// </summary>
    public static slice<T> WithElemKeyDims<T>(slice<T> s, params nint[] dims)
    {
        if (dims is null || dims.Length == 0)
            return s;

        T[]? backing = s.m_array;

        // A nil slice has no backing to key on, the boundary WithElemDims keeps.
        if (backing is null)
            return s;

        if (s.Length == 0 && (s.IsNativeBacked || ReferenceEquals(backing, System.Array.Empty<T>())))
        {
            s = new slice<T>(new T[0]);
            backing = s.m_array;
        }

        if (backing is not null)
            s_sliceKeyDims.AddOrUpdate(backing, dims);

        return s;
    }

    private static readonly ConcurrentDictionary<Type, bool> s_elemChainReachesArrayKey = new();

    /// <summary>
    /// Whether <paramref name="type"/>, an unnamed slice, array, channel or pointer, reaches through its element chain
    /// of unnamed slices, arrays, channels and pointers a map whose key is an unnamed array: the types whose
    /// descriptor carries key dims a field records (the converter's elementChainMapKey). A named type stops the
    /// walk, as it does there, since a named element answers its own key.
    /// </summary>
    public static bool ElemChainReachesArrayKeyedMap(Type? type)
    {
        if (type is null || !type.IsGenericType)
            return false;

        return s_elemChainReachesArrayKey.GetOrAdd(type, static t =>
        {
            Type current = t;

            for (int depth = 0; depth <= MaxLayoutDepth && current.IsGenericType; depth++)
            {
                Type definition = current.GetGenericTypeDefinition();
                Type[] arguments = current.GetGenericArguments();

                if (definition == typeof(map<,>))
                    return depth > 0 && arguments[0].IsGenericType && arguments[0].GetGenericTypeDefinition() == typeof(array<>);

                if (definition != typeof(slice<>) && definition != typeof(array<>) && definition != typeof(channel<>) && definition != typeof(ж<>))
                    return false;

                current = arguments[0];
            }

            return false;
        });
    }

    /// <summary>
    /// The key lengths of the first map a live slice, array, channel or pointer value's element chain reaches, or
    /// <c>null</c>: a slice's record first, a channel's cargo, then the first element that answers (a pointer's
    /// pointee) down to that map's own record or entry. Asked only for a type
    /// <see cref="ElemChainReachesArrayKeyedMap"/> accepts. A nil value, an empty array or slice with no record, and
    /// one whose maps are all nil have nothing to read.
    /// </summary>
    public static nint[]? ElemChainKeyDims(object? value) => elemChainKeyDims(value, 0);

    private static nint[]? elemChainKeyDims(object? value, int depth)
    {
        object? box = unwrapAdapters(value);

        if (box is null || depth > MaxLayoutDepth)
            return null;

        // The Go dynamic type, not the CLR one: a heap box is a subclass of the ж<T> the walk names.
        Type type = GoDynamicTypeOf(box);

        if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(map<,>))
            return depth > 0 ? MapKeyArrayDims(box) : null;

        if (!ElemChainReachesArrayKeyedMap(type))
            return null;

        if (box is ISliceBacking { Backing: { } backing } && s_sliceKeyDims.TryGetValue(backing, out nint[]? recorded))
            return recorded;

        if (box is IChannel channel)
            return channel.Cargo?.KeyDims;

        // The first element that answers, not element 0 alone: a nil map in front of a made one has nothing to read,
        // and Go names the same type whichever element is nil.
        if (box is IArray sequence)
        {
            for (nint i = 0; i < sequence.Length; i++)
            {
                if (elemChainKeyDims(sequence[i], depth + 1) is { } found)
                    return found;
            }

            return null;
        }

        if (box is INilPointer { IsNilPointer: true } || !TryPointerBoxElement(box.GetType(), out _))
            return null;

        return elemChainKeyDims(ReadPointerSlot(box), depth + 1);
    }

    /// <summary>
    /// Records a map's KEY lengths on a map made with no static type in hand (reflect.MakeMapWithSize), the
    /// non-generic <see cref="WithMapKeyDims"/>; a nil map has no store and records nothing.
    /// </summary>
    public static void RecordMapKeyDims(object? map, nint[]? dims)
    {
        if (dims is { Length: > 0 } && unwrapAdapters(map) is IGoReflectMapFirstEntry { ReflectStore: { } store })
            s_mapKeyDims.AddOrUpdate(store, dims);
    }

    /// <summary>
    /// Records a map's VALUE lengths on such a map, the non-generic <see cref="WithMapElemDims"/>: a map made empty has
    /// no entry to measure them from, so its type read <c>map[string][]int</c> for a <c>map[string][2]int</c>.
    /// </summary>
    public static void RecordMapElemDims(object? map, nint[]? dims)
    {
        if (dims is { Length: > 0 } && unwrapAdapters(map) is IGoReflectMapFirstEntry { ReflectStore: { } store })
            s_mapElemDims.AddOrUpdate(store, dims);
    }
}
