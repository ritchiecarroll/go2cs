// GoReflect.ArrayPlaces.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// ONE PLACE FOR AN ARRAY AND ITS FIRST ELEMENT, AS AN unsafe.Pointer.
//
// In Go, a struct whose first field is an array, that field and the array's first element are one address, and element i is
// i elements further. Here an array's elements are in storage of their own, outside the struct or the array around it, so the
// two have two order tokens: the field's counts from the struct, the element's from the elements. `unsafe.Pointer(&x.arr) ==
// unsafe.Pointer(&x.arr[0])` was false, and a map keyed by one missed the other (issue 71).
//
// unsafe.Pointer's equality and hash ask for the place here. It is found by walking Go's layout down from what the pointer
// names, by the pointer's offset: each time the walk enters an array, the place counts from that array's elements. So a
// pointer to an element, which knows only the elements, and a pointer to anything around the array give one answer. Every
// other place keeps its order token. An array held inline in its struct (go.arrays) is part of the struct and is not entered.
//
// THE ELEMENTS DO NOT MOVE. A whole assignment to an array, or to a struct that holds one, copies into the array's own
// storage (DESIGN-array-reassign-in-place.md), so the hash of a map key stays what it was.
//
// ONLY THE FIRST QUESTION WALKS. The walk asks a type's facts by name, which costs hundreds of nanoseconds, and a map keyed
// by struct pointers asks on every lookup. So ж<T> remembers, for each field that holds such an array, how the field is read
// (ArrayFieldStep). The answer itself is not remembered: it names the elements of one variable.
public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<Type, bool> s_holdsArrays = new();
    private static readonly ConcurrentDictionary<Type, ArrayField[]> s_arrayFields = new();

    // A struct's field that is or holds such an array, and the bytes it takes in Go.
    private readonly record struct ArrayField(nuint Start, nuint Size, GoFieldInfo Field);

    /// <summary>Whether a value of Go type <paramref name="type"/> is, or holds by value, an array whose elements are outside it.</summary>
    internal static bool HoldsArrays(Type type)
    {
        return s_holdsArrays.GetOrAdd(type, static t => KindOf(t) switch
        {
            Array => InlineArrayLength(t) <= 0,
            Struct => System.Array.Exists(GoFields(t), static field => System.Array.IndexOf(field.BoxHop, true) < 0 && HoldsArrays(field.Type)),
            _ => false
        });
    }

    /// <summary>Whether the first byte of a value of Go type <paramref name="type"/> is in such an array.</summary>
    internal static bool StartsWithArray(Type type) =>
        KindOf(type) == Struct ? arrayFieldAt(type, 0) is { } first && StartsWithArray(first.Field.Type) : HoldsArrays(type);

    /// <summary>Whether the first field of a struct type is an array, or a struct that begins with one, wherever its elements are.</summary>
    internal static bool BeginsWithArray(Type type)
    {
        if (KindOf(type) != Struct)
            return KindOf(type) == Array;

        if (GoFieldOffsets(type) is not { } offsets)
            return true;

        GoFieldInfo[] fields = GoFields(type);
        return System.Array.Exists(fields, field => offsets[System.Array.IndexOf(fields, field)] == 0 && BeginsWithArray(field.Type));
    }

    /// <summary>The size of an element of the array type <paramref name="type"/>, or 0 where an element holds an array or takes no bytes.</summary>
    internal static nuint PlainElementSize(Type type) =>
        KindOf(type) == Array && HoldsArrays(type) && ElementType(type) is { } element && !HoldsArrays(element) && TryGoSizeOf(element, null, out nuint size) ? size : 0;

    /// <summary>The order token of the place <paramref name="moved"/> bytes from the one <paramref name="pointer"/> names.</summary>
    internal static nuint ArrayPlaceToken(INilPointer pointer, nuint moved)
    {
        nuint number = pointer.PointerOrderToken;

        // A field of an element of a view that was cut over a Go value, whose token is an address: the value's own pointer knows
        // where it is.
        if (!ManagedPointerTokens.IsTaggedToken(number) && NativeDerivation.ViewUnder(pointer) is { } view)
        {
            if (NativeDerivation.TryOrigin(view, out INilPointer origin, out nuint within))
                return ArrayPlaceToken(origin, unchecked(within + (number - view.NativeIdentityOrZero) + moved));

            number = unchecked(NativeDerivation.PlaceOf(view) + (number - view.NativeIdentityOrZero));
        }

        number = unchecked(number + moved);

        if (pointer.IsNilPointer || pointer is not IArrayPointer face)
            return number;

        if (moved == 0 && !face.StartsWithArray)
            return number;

        if (face.HoldsArrays && tryArrayPlace(pointer, moved, out nuint place))
            return place;

        if (moved == 0)
            return number;

        // Out of what the pointer names: another field of the variable it is in, or another element of the slice.
        if (ManagedPointerTokens.CarriedAt(pointer, number, out nuint offset) is IArrayPointer { HoldsArrays: true } whole && !ReferenceEquals(whole, pointer))
            return tryArrayPlace(whole, offset, out place) ? place : ArrayPlaceToken((INilPointer)whole, offset);

        if (!face.HoldsArrays)
            return number;

        if ((pointer as IArrayElementStep)?.StepToSibling(moved, out nuint inside) is INilPointer row)
            return ArrayPlaceToken(row, inside);

        (pointer as IElementStorageAnchor)?.RememberStorage(pointer.PointerOrderToken);

        return ElementStorages.Element(number, out inside) is IArrayPointer { HoldsArrays: true } element && tryArrayPlace(element, inside, out place) ? place : number;
    }

    // A pointer's place by Go's layout: its order token, but for a field of an element of a view that was cut over a Go value,
    // `&o.rows[1].n` with rows held inline in o. The element is an address there, and so is what the field's token counts from.
    internal static nuint OrderPlace(INilPointer pointer)
    {
        nuint token = pointer.PointerOrderToken;

        return !ManagedPointerTokens.IsTaggedToken(token) && NativeDerivation.ViewUnder(pointer) is { } view
            ? unchecked(NativeDerivation.PlaceOf(view) + (token - view.NativeIdentityOrZero))
            : token;
    }

    /// <summary>
    /// The order token of the place <paramref name="number"/> names, a token that <paramref name="carried"/>'s variable was
    /// moved to, or <paramref name="number"/> itself.
    /// </summary>
    internal static nuint ArrayPlaceOfNumber(object carried, nuint number) =>
        ManagedPointerTokens.CarriedAt(carried, number, out nuint offset) is INilPointer root ? ArrayPlaceToken(root, offset) : number;

    // The place `offset` bytes into what `box` names, where the way there enters an array.
    private static bool tryArrayPlace(object box, nuint offset, out nuint place)
    {
        place = 0;
        bool entered = false;

        if (box is IArrayPointer named && named.TryElementPlace(offset, out place))
            return true;

        if (boxPointeeType(box) is not { } type)
            return false;

        for (int depth = 0; depth <= MaxLayoutDepth && HoldsArrays(type); depth++)
        {
            if (KindOf(type) == Struct)
            {
                if (arrayFieldAt(type, offset) is not { } at)
                    return entered;

                object view = FieldAliasBox(box, at.Field);
                (box as IArrayPointer)?.LearnArrayField(at.Start, at.Size, view);
                box = view;
                offset -= at.Start;
                type = at.Field.Type;
                continue;
            }

            if (box is IArrayPointer array && array.TryElementPlace(offset, out nuint last))
            {
                place = last;
                return true;
            }

            if (box is not IArrayPointer { ArrayToken: var start and not 0 } || ElementOfArrayBox(box, offset, out nuint inside) is not { } element)
                return entered;

            place = unchecked(start + offset);
            entered = true;
            box = element;
            offset = inside;
            type = ElementType(type)!;
        }

        return entered;
    }

    /// <summary>
    /// The hash of a pointer to the place <paramref name="moved"/> bytes from the one <paramref name="pointer"/> names: that of
    /// the element or the variable that the place is in, whichever pointer it is counted from (<see cref="ArrayPlaceToken"/>).
    /// </summary>
    internal static int ArrayPlaceHash(INilPointer pointer, nuint moved)
    {
        if (moved == 0 && pointer is not IArrayPointer { StartsWithArray: true })
            return pointer.GetHashCode();

        object box = NativeDerivation.OutermostSource(pointer);
        nuint number = unchecked(pointer.PointerOrderToken + moved);
        nuint offset = unchecked(number - ((INilPointer)box).PointerOrderToken);

        // An element knows its array alone, so a move from it is to another element.
        if ((box as IArrayElementStep)?.StepToSibling(offset, out nuint inside) is { } row)
        {
            (box, offset) = (row, inside);
        }
        else if (box is IElementStorageAnchor anchor)
        {
            anchor.RememberStorage(((INilPointer)box).PointerOrderToken);

            if (ElementStorages.Element(number, out inside) is { } element)
                (box, offset) = (element, inside);
        }

        // From there down into the arrays, as tryArrayPlace goes.
        Type? type = boxPointeeType(box);

        for (int depth = 0; depth <= MaxLayoutDepth && type is not null && HoldsArrays(type); depth++)
        {
            if (KindOf(type) == Struct)
            {
                if (arrayFieldAt(type, offset) is not { } at)
                    break;

                box = FieldAliasBox(box, at.Field);
                offset -= at.Start;
                type = at.Field.Type;
            }
            else
            {
                if (ElementOfArrayBox(box, offset, out inside) is not { } element)
                    break;

                (box, offset) = (element, inside);
                type = ElementType(type);
            }
        }

        return box.GetHashCode();
    }

    // The field that holds an array and the byte `offset` bytes into a struct.
    private static ArrayField? arrayFieldAt(Type type, nuint offset)
    {
        foreach (ArrayField at in s_arrayFields.GetOrAdd(type, static t => readArrayFields(t)))
        {
            if (offset >= at.Start && offset - at.Start < at.Size)
                return at;
        }

        return null;
    }

    private static ArrayField[] readArrayFields(Type type)
    {
        if (GoFieldOffsets(type) is not { } offsets)
            return [];

        GoFieldInfo[] fields = GoFields(type);
        List<ArrayField> found = [];

        for (int i = 0; i < fields.Length; i++)
        {
            GoFieldInfo field = fields[i];

            // A zero-size field contains no byte.
            if (System.Array.IndexOf(field.BoxHop, true) < 0 && HoldsArrays(field.Type) &&
                TryGoSizeOf(field.Type, KindOf(field.Type) == Array ? field.ArrayDims : null, out nuint size) && size != 0)
                found.Add(new ArrayField((nuint)offsets[i], size, field));
        }

        return [.. found];
    }
}

public abstract partial class ж<T>
{
    // Decided once for each pointee, and only for one that holds a reference, as every array does.
    private static class ArrayPlaces
    {
        // The fields a walk has passed through, at most one for each field that holds an array.
        internal static ArrayFieldStep? Learned;

        internal static readonly bool Holds = GoReflect.HoldsArrays(typeof(T));
        internal static readonly bool AtStart = Holds && GoReflect.StartsWithArray(typeof(T));
        internal static readonly nuint PlainSize = Holds ? GoReflect.PlainElementSize(typeof(T)) : 0;
    }

    bool IArrayPointer.HoldsArrays => typeof(T).IsValueType && RuntimeHelpers.IsReferenceOrContainsReferences<T>() && ArrayPlaces.Holds;

    bool IArrayPointer.StartsWithArray => typeof(T).IsValueType && RuntimeHelpers.IsReferenceOrContainsReferences<T>() && ArrayPlaces.AtStart;

    bool IArrayPointer.TryElementPlace(nuint offset, out nuint place)
    {
        place = 0;

        if (NamesZeroBase || IsNilPointer)
            return false;

        if (ArrayPlaces.PlainSize != 0)
            return TryArrayStart(out IArray array, out System.Array backing, out nint low) && placeIn(array, backing, low, offset, ArrayInVariable, out place);

        for (ArrayFieldStep? step = System.Threading.Volatile.Read(ref ArrayPlaces.Learned); step is not null; step = step.Next)
        {
            if (offset >= step.Start && offset - step.Start < step.Size)
                return !IsNative && NativeIdentity == 0 && !HasNoArrayStart && step.TryPlace(this, viewsHead(), offset - step.Start, out place);
        }

        return false;
    }

    void IArrayPointer.LearnArrayField(nuint start, nuint size, object view)
    {
        // Every array is a reference. The compiler answers this for each T, and the rest is in no program for a T without one.
        if (!RuntimeHelpers.IsReferenceOrContainsReferences<T>())
            return;

        if ((view as IFirstFieldView)?.ArrayFieldStep(this, start, size) is not { } step)
            return;

        ArrayFieldStep? head;

        do
        {
            head = System.Threading.Volatile.Read(ref ArrayPlaces.Learned);

            for (ArrayFieldStep? known = head; known is not null; known = known.Next)
            {
                if (known.Start == start)
                    return;
            }

            step.Next = head;
        }
        while (System.Threading.Interlocked.CompareExchange(ref ArrayPlaces.Learned, step, head) != head);
    }

    // Whether a field of this type is read where it stands (TryPlaceAt): an array of elements that hold no array. A defined
    // array type is not, since its first use fills its backing through the field's own pointer.
    internal static bool PlacedAtSlot => ArrayPlaces.PlainSize != 0 && !s_publishArrayBacking;

    // The place `offset` bytes into the array at `slot`, a field's storage: TryElementPlace without the field's pointer. The
    // first question about the storage needs that pointer, since the places count from its variable (HeldArrays.cs).
    internal static bool TryPlaceAt(ref T slot, nuint offset, out nuint place)
    {
        place = 0;

        if ((IArray)slot! is not { Source: { } backing } array || offset / ArrayPlaces.PlainSize >= (nuint)array.Length ||
            ManagedPointerTokens.KnownPlaceOfStorage(backing) is not (var start and not 0))
        {
            return false;
        }

        place = unchecked(start + (nuint)array.WindowLow * ArrayPlaces.PlainSize + offset);
        return true;
    }

    private static bool placeIn(IArray array, System.Array backing, nint low, nuint offset, object? pointer, out nuint place)
    {
        place = 0;

        if (offset / ArrayPlaces.PlainSize >= (nuint)array.Length)
            return false;

        place = unchecked(array.ElementToken(backing, low, pointer) + offset);
        return true;
    }
}

// How ж<T> reads one of T's fields that holds an array: the field's bytes in Go, and what reads it from a pointer to the struct.
internal abstract class ArrayFieldStep(nuint start, nuint size)
{
    internal readonly nuint Start = start;
    internal readonly nuint Size = size;
    internal ArrayFieldStep? Next;

    // The place `offset` bytes into the field of the struct `source` points to. `views` is what the box keeps of its views.
    internal abstract bool TryPlace(object source, object? views, nuint offset, out nuint place);
}

// The field's type is the one type parameter: the accessor takes the struct's box as an object (ж<T>.FieldRefWrappers), so no
// class is made for each pair of a struct and a field type.
internal sealed class ArrayFieldStep<TElem>(FieldRefFunc<TElem> accessor, Delegate token, nuint start, nuint size) : ArrayFieldStep(start, size)
{
    internal override bool TryPlace(object source, object? views, nuint offset, out nuint place)
    {
        if (ж<TElem>.PlacedAtSlot)
            return ж<TElem>.TryPlaceAt(ref accessor(source), offset, out place);

        // A struct, or an array that is not read in place: its own pointer goes on, if the box has made it.
        return FieldViewCache.TryPlaceInView<TElem>(views, token, offset, out place);
    }
}
