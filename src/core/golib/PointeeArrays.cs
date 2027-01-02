// PointeeArrays.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading;

namespace go.golib;

// What the type of a pointee says of its arrays: one object for each type that is an array or holds one by value, made at the first
// question (GoReflect.ArrayPlaces.cs). It is a class of its own, and no part of ж<T>, whose members are compiled once for every
// pointer type of a program.
internal sealed class PointeeArrays
{
    // Whether the first byte of a value is in such an array.
    internal readonly bool AtStart;

    // For an array of elements that hold no array: the size of one.
    private readonly nuint m_plainSize;

    // The fields a walk has passed through, at most one for each field that holds an array.
    private ArrayFieldStep? m_learned;

    private PointeeArrays(Type type)
    {
        AtStart = GoReflect.StartsWithArray(type);
        m_plainSize = GoReflect.PlainElementSize(type);
    }

    internal bool IsPlain => m_plainSize != 0;

    internal static PointeeArrays? Of(Type type) => GoReflect.HoldsArrays(type) ? new PointeeArrays(type) : null;

    // The order token of the place `offset` bytes into an array whose elements hold no array, or into a struct's field that a
    // walk has been through: the common cases, with no walk. False says only that the walk decides.
    internal bool TryElementPlace(IArrayPointer pointer, nuint offset, out nuint place)
    {
        place = 0;

        if (m_plainSize != 0)
        {
            if (!pointer.TryElements(out IArray array, out Array storage, out nint low, out object? inVariable) || offset / m_plainSize >= (nuint)array.Length)
                return false;

            place = unchecked(array.ElementToken(storage, low, inVariable) + offset);
            return true;
        }

        for (ArrayFieldStep? step = Volatile.Read(ref m_learned); step is not null; step = step.Next)
        {
            if (offset >= step.Start && offset - step.Start < step.Size)
                return pointer.TryFieldViews(out object? views) && step.TryPlace(pointer, views, offset - step.Start, out place);
        }

        return false;
    }

    // Remembers how `view`, the pointer to the field at those bytes of what `source` points to, reads the field, for every pointer
    // to this type.
    internal void Learn(object source, nuint start, nuint size, object view)
    {
        if ((view as IFirstFieldView)?.ArrayFieldStep(source, start, size) is not { } step)
            return;

        ArrayFieldStep? head;

        do
        {
            head = Volatile.Read(ref m_learned);

            for (ArrayFieldStep? known = head; known is not null; known = known.Next)
            {
                if (known.Start == start)
                    return;
            }

            step.Next = head;
        }
        while (Interlocked.CompareExchange(ref m_learned, step, head) != head);
    }

    // The place `offset` bytes into `array`, a field's value, without the field's pointer. The first question about the storage needs
    // that pointer, since the places count from its variable (HeldArrays.cs).
    internal bool TryPlaceIn(IArray array, nuint offset, out nuint place)
    {
        place = 0;

        if (array.IsMemoryWindow || array.Source is not { } storage || offset / m_plainSize >= (nuint)array.Length ||
            ManagedPointerTokens.KnownPlaceOfStorage(storage) is not (var start and not 0))
        {
            return false;
        }

        place = unchecked(start + (nuint)array.WindowLow * m_plainSize + offset);
        return true;
    }
}

// How a field that holds an array is read: the field's bytes in Go, and the token of its accessor, which finds the field's pointer where
// the box of the struct has made it.
internal class ArrayFieldStep(Delegate token, nuint start, nuint size)
{
    internal readonly nuint Start = start;
    internal readonly nuint Size = size;
    internal ArrayFieldStep? Next;

    // The place `offset` bytes into the field of the struct `source` points to. `views` is what the box keeps of its views.
    internal virtual bool TryPlace(object source, object? views, nuint offset, out nuint place)
    {
        place = 0;
        return FieldViewCache.Kept(views, token) is IArrayPointer { Arrays: { } arrays } field && arrays.TryElementPlace(field, offset, out place);
    }
}

// The field is an array. A defined array type is not read in place, since its first use fills its backing through the field's own
// pointer. The accessor takes the struct's box as an object (ж<T>.FieldRefWrappers), so no class is made for each pair of a struct
// and a field type.
internal sealed class ArrayInFieldStep<TArray>(FieldRefFunc<TArray> accessor, Delegate token, nuint start, nuint size, bool readInPlace) : ArrayFieldStep(token, start, size)
{
    private readonly PointeeArrays? m_arrays = readInPlace ? PointeeArrays.Of(typeof(TArray)) : null;

    internal override bool TryPlace(object source, object? views, nuint offset, out nuint place) =>
        m_arrays is null || !m_arrays.IsPlain ? base.TryPlace(source, views, offset, out place) : m_arrays.TryPlaceIn((IArray)accessor(source)!, offset, out place);
}
