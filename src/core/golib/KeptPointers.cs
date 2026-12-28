// KeptPointers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.ComponentModel;

namespace go.golib;

// A POINTER KEPT FOR THE LIFE OF ITS OBJECT, by a table that must not make that life longer: weak.Make's, and SetFinalizer's.
//
// Such a table is a ConditionalWeakTable, whose value may refer to its key. But a pointer whose address was taken,
// `uintptr(unsafe.Pointer(&s[0]))`, holds the storage of s still with a GC handle for as long as the pointer lives, and a handle
// is a root: a table that kept that pointer kept s for ever. The program may take the address after the table has the pointer, too.
// So the table keeps one that nobody else has and that holds nothing, and hands out a copy of it, an equal pointer.

/// <summary>What <c>weak</c> and <c>runtime</c> keep of a pointer for as long as the object that it points into lives.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class KeptPointers
{
    /// <summary>
    /// The object that all pointers to one place have in common, whichever expression made each, and which lives as long as the Go
    /// object does once <see cref="ArrayOwners.Tie"/> has tied it to the object. It is the storage of an array for a pointer to the
    /// array or to an element (<c>&amp;x.rows[1]</c> and <c>(*row)(x.rows[1][:])</c> are one pointer), else
    /// <see cref="INilPointer.ReferentObject"/>. A variable that <see cref="ArrayOwners.Exempt"/> lets off is its own: nobody has a pointer
    /// into its array, and a stack slot that still has the array must not keep it.
    /// </summary>
    public static object KeyOf(INilPointer pointer)
    {
        if (ArrayOwners.IsExempt(pointer))
            return pointer;

        while (pointer is IConvertedPointer { ConvertedFrom: { } source })
            pointer = source;

        return pointer is IArrayPointer { ArrayStorage: { } storage } ? storage : pointer.ReferentObject;
    }

    /// <summary>What a table keeps of <paramref name="pointer"/>: the pointer itself where it cannot hold its key still.</summary>
    public static object Keep(object pointer)
    {
        if (pointer is not IKeptPointer box || pointer is not INilPointer { IsNilPointer: false } named || ReferenceEquals(named.ReferentObject, pointer))
            return pointer;

        // Only an array is held still by a pointer into it, or an object by the hold on one of its number fields (FieldHold.cs).
        object? held = pointer is IConvertedPointer ? NativeDerivation.HeldSource(pointer) : null;

        if (KeyOf(named) is not Array && held is not FieldHold)
            return pointer;

        int hash = pointer.GetHashCode();

        if (pointer is not IConvertedPointer { ConvertedFrom: not null })
            return new KeptPointer(box.CopyOver(null, 0), box.ViewSource is { } viewed ? Keep(viewed) : null, hash);

        nuint address = ((INativeIdentity)pointer).NativeIdentityOrZero;

        return DerivedPlaces.TrySource(pointer, out _, out INilPointer source, out nuint number)
            ? new KeptPointer(box.CopyOver(null, address), Keep(source), hash) { IsMemory = true, IsField = held is FieldHold, Offset = unchecked(address - number), Place = unchecked(DerivedPlaces.PlaceOf(source) + (address - number)) }
            : pointer;
    }

    /// <summary>The pointer that <see cref="Keep"/> was given, or one equal to it.</summary>
    public static object Restore(object kept) => kept is KeptPointer pointer ? pointer.Restore() : kept;

    /// <summary>Compares pointers, kept ones among them, as Go does.</summary>
    public static IEqualityComparer<object> Comparer { get; } = new PointerComparer();

    private sealed class PointerComparer : IEqualityComparer<object>
    {
        // Made again, a pointer to memory holds its object and is registered at its number, so it is compared by its place.
        public new bool Equals(object? x, object? y)
        {
            if (x is null || y is null || ReferenceEquals(x, y))
                return ReferenceEquals(x, y);

            return (x is KeptPointer { IsMemory: true } || y is KeptPointer { IsMemory: true }) && tryPlace(x, out nuint place) && tryPlace(y, out nuint other)
                ? place == other
                : Restore(x).Equals(Restore(y));
        }

        private static bool tryPlace(object pointer, out nuint place)
        {
            if (pointer is KeptPointer kept)
            {
                place = kept.Place;
                return kept.IsMemory;
            }

            if (((INativeIdentity)pointer).NativeIdentityOrZero is var address and not 0)
                return DerivedPlaces.TryPlace(pointer, address, out place);

            place = DerivedPlaces.PlaceOf((INilPointer)pointer);
            return true;
        }

        public int GetHashCode(object pointer) => pointer.GetHashCode();
    }
}

// A pointer that a table can keep: the parts it is made again from.
internal interface IKeptPointer
{
    // The pointer that this one is a view of, `&x` for `&x.f`.
    object? ViewSource { get; }

    // This pointer again as a view of `source`, or, for one that names memory, at `address` in what `source` holds still. It
    // holds nothing itself.
    object CopyOver(object? source, nuint address);
}

internal sealed class KeptPointer(object box, object? source, int hash)
{
    // Whether the pointer names memory of the source, at Offset from its start, and whether the source is a number field that
    // only a hold keeps still.
    internal bool IsMemory { get; init; }

    internal bool IsField { private get; init; }

    internal nuint Offset { private get; init; }

    // Where it points (DerivedPlaces.PlaceOf), for one that names memory.
    internal nuint Place { get; init; }

    internal object Restore()
    {
        object? from = source is null ? null : KeptPointers.Restore(source);
        nuint address = 0;

        if (IsMemory && IsField)
        {
            FieldHold hold = ((IFieldHolder)from!).HoldField(from)!;
            (from, address) = (hold, unchecked(hold.Address + Offset));
        }
        else if (IsMemory)
        {
            address = unchecked(((IGoReflectBox)from!).NativeArgumentAddress() + Offset);
        }

        return ((IKeptPointer)box).CopyOver(from, address);
    }

    public override int GetHashCode() => hash;
}
