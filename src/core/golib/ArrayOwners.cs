// ArrayOwners.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using static go.GoReflect;

namespace go.golib;

/// <summary>
/// Keeps an object alive for as long as the storage of an array in it is in use, as Go does.
/// </summary>
/// <remarks>
/// <para>
/// In Go a slice of an array field, or a pointer to one of its elements, is a pointer into the object, and keeps all of it. Here
/// an array field has storage of its own (a <c>T[]</c>), and a slice holds that and not the object around it. A program sees the
/// difference only by what tells it of the object's end: a finalizer, a cleanup or a weak pointer (J438). So each of these asks for
/// the tie when it is made: an entry from the storage to the object, which lives as long as the storage does. The entry holds
/// neither: an object and its arrays that nothing else holds die together.
/// </para>
/// <para>
/// A store into an array field or over the whole object goes into the storage that is there, so the tie outlasts it.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class ArrayOwners
{
    private static readonly ConditionalWeakTable<Array, object> s_owners = new();

    private static readonly ConcurrentDictionary<Type, bool> s_holdsArrays = new();

    private static readonly ConcurrentDictionary<Type, GoFieldInfo[]> s_arrayFields = new();

    /// <summary>
    /// Ties the storage of every array in the object that <paramref name="pointer"/> points into to that object: a variable's box, or
    /// the storage of a slice or an array.
    /// </summary>
    public static void Tie(INilPointer pointer)
    {
        object owner = pointer.ReferentObject;

        if (owner is Array storage)
        {
            tieElements(owner, storage);
            tiePlace(owner, pointer);
            return;
        }

        tiePlace(owner, owner);
    }

    // By place and not by value: an array that has no storage yet (a field of a defined array type) gets it there, in the program's
    // own variable, through the gate that every other first use of it takes.
    private static void tiePlace(object owner, object place)
    {
        if (place is not IGoReflectBox { IsNilPointer: false } box || PointeeTypeOfValue(place) is not { } type || !holdsArrays(type))
            return;

        if (KindOf(type) == GoReflect.Array)
        {
            object? array = box.ReadBoxSlotPublished();
            tieArray(owner, array);

            if (array is IArray { Source: not null } elements and IGoReflectSequence sequence && holdsArrays(sequence.ReflectElementType))
            {
                for (int i = 0; i < elements.Length; i++)
                    tiePlace(owner, sequence.ReflectElementAlias(i));
            }

            return;
        }

        foreach (GoFieldInfo field in arrayFields(type))
        {
            if (TryFieldAliasBox(place, field, out object? alias))
                tiePlace(owner, alias);
            else
                tieValue(owner, field.Read(box.ReadBoxSlot()!), field.Type);
        }
    }

    private static void tieValue(object owner, object? value, Type type)
    {
        if (value is null || !holdsArrays(type))
            return;

        if (KindOf(type) == GoReflect.Array)
        {
            tieArray(owner, value);

            if (value is IArray { Source: { } storage })
                tieElements(owner, storage);

            return;
        }

        foreach (GoFieldInfo field in arrayFields(type))
            tieValue(owner, field.Read(value), field.Type);
    }

    private static void tieElements(object owner, Array storage)
    {
        if (storage.Rank != 1 || storage.GetType().GetElementType() is not { } element || !holdsArrays(element))
            return;

        for (int i = 0; i < storage.Length; i++)
            tieValue(owner, storage.GetValue(i), element);
    }

    // An array of length zero is left out: all of one element type share one storage, which lives as long as the process, and with
    // it would the object that was tied to it last. A slice of such an array names nothing in the object.
    private static void tieArray(object owner, object? array)
    {
        if (array is IArray { Source: { Length: > 0 } storage } && !ReferenceEquals(storage, owner))
            s_owners.AddOrUpdate(storage, owner);
    }

    private static GoFieldInfo[] arrayFields(Type type) =>
        s_arrayFields.GetOrAdd(type, static t => System.Array.FindAll(GoFields(t), field => !field.IsInlineArray && !field.IsAlignmentCarrier && holdsArrays(field.Type)));

    // Whether a value of the type has an array in it that has storage of its own: a type without one costs a look in a table.
    private static bool holdsArrays(Type type) => s_holdsArrays.GetOrAdd(type, static t => KindOf(t) switch
    {
        GoReflect.Array => InlineArrayLength(t) == 0,
        GoReflect.Struct => t.IsValueType && arrayFields(t).Length > 0,
        _ => false
    });
}
