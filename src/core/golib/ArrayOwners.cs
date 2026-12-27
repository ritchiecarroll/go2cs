// ArrayOwners.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Threading;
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
/// <para>
/// THE ELEMENTS OF ONE SLICE are one object in Go, and a cleanup can be put on each of them. The first registration ties the arrays
/// of the element it names and of the others up to <see cref="Share"/> arrays; each later one goes on where the last one stopped,
/// until all are tied. So the cost grows with the registrations and never with their number times the slice's length (J488). What
/// is left of a slice of more arrays than that, with fewer registrations, does not keep the slice.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class ArrayOwners
{
    private static readonly ConditionalWeakTable<Array, object> s_owners = new();

    // How far the elements of a slice's storage are tied.
    private static readonly ConditionalWeakTable<Array, Progress> s_progress = new();

    private sealed class Progress
    {
        public int Next;
    }

    /// <summary>How many arrays one registration on an element ties of the slice's other elements.</summary>
    internal const int Share = 1024;

    // The arrays that this thread looked at to tie, for the share and for the test that counts them (ArrayOwnersTests).
    [ThreadStatic] internal static long t_visited;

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
            tiePlace(owner, pointer);
            tieShare(storage);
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

            if (array is IArray { Source: { } storage } elements and IGoReflectSequence sequence && holdsArrays(sequence.ReflectElementType))
            {
                Type element = sequence.ReflectElementType;
                bool rows = KindOf(element) == GoReflect.Array;
                int low = (int)elements.WindowLow;

                for (int i = 0; i < elements.Length; i++)
                {
                    // A row that has its storage needs no pointer of its own.
                    if (rows && storage.GetValue(low + i) is IArray { Source: not null } row)
                        tieValue(owner, row, element);
                    else
                        tiePlace(owner, sequence.ReflectElementAlias(i));
                }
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

    // Ties the next share of a slice's elements to the slice's storage.
    private static void tieShare(Array storage)
    {
        if (storage.Rank != 1 || storage.GetType().GetElementType() is not { } element || !holdsArrays(element))
            return;

        Progress progress = s_progress.GetValue(storage, static _ => new Progress());

        if (Volatile.Read(ref progress.Next) >= storage.Length)
            return;

        lock (progress)
        {
            int next = progress.Next;

            for (long end = t_visited + Share; next < storage.Length && t_visited < end; next++)
                tieValue(storage, storage.GetValue(next), element);

            Volatile.Write(ref progress.Next, next);
        }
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
        t_visited++;

        if (array is not IArray { Source: { Length: > 0 } storage } || ReferenceEquals(storage, owner))
            return;

        if (!s_owners.TryGetValue(storage, out object? tied) || !ReferenceEquals(tied, owner))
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
