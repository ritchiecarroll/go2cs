// HeldArrays.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using static go.GoReflect;

namespace go.golib;

// THE NUMBER OF AN ARRAY FIELD WHOSE ELEMENTS HOLD ARRAYS, AND OF ITS ELEMENTS.
//
// `Rows [2]Row` in a struct that holds references has storage of its own, outside the struct. While Row held its own arrays by
// reference, that storage had no address, and the number of &t.Rows was its place in t (FieldPlaces.cs), as Go lays t out. A
// Row that holds its arrays inline has no reference in it, so the storage has an address, which is at no distance from the
// struct's number: `uintptr(unsafe.Pointer(&t.Rows)) - uintptr(unsafe.Pointer(&t))` was the difference of two unrelated
// numbers. So the number of such a field stays its place, and so do those of its elements and of what is in them. The memory
// they name is found from the number as a number field's is (FieldHold).
//
// AN ELEMENT KNOWS ONLY THE STORAGE, `&s[1]` with s = t.Rows[:]. The first pointer to an element that is made through the
// field notes the field here. The first number that is asked of the storage settles the question for every pointer into it:
// where no field was noted by then, the numbers are addresses from then on, since a pointer has one number.
//
// An array of plain elements, `buf [64]byte`, is not one of these: its number was always its address, and a program may
// leave it in memory that the kernel or C reads.
internal static class HeldArrays
{
    // The field that holds a storage, and the order token of its element 0; no field where the numbers are addresses.
    private sealed class Holder(INilPointer? field, nuint start)
    {
        internal readonly INilPointer? Field = field;
        internal readonly nuint Start = start;
    }

    private static readonly ConditionalWeakTable<Array, Holder> s_holders = new();
    private static readonly Holder s_none = new(null, 0);

    internal static void Note(Array storage, INilPointer field, nuint start) => s_holders.TryAdd(storage, new Holder(field, start));

    // Whether the numbers of the pointers into `storage` are places in the variable that holds it, as known so far.
    internal static bool IsHeld(Array storage) => s_holders.TryGetValue(storage, out Holder? holder) && holder.Field is not null;

    // The same, settled: asked where a number is made.
    internal static bool Settle(Array storage) => s_holders.GetValue(storage, static _ => s_none).Field is not null;

    // The field, and the place of the element or the part of one whose order token is `token`.
    internal static INilPointer? FieldOf(Array storage, nuint token, out nuint place)
    {
        place = token;

        if (!s_holders.TryGetValue(storage, out Holder? holder) || holder.Field is not { } field)
            return null;

        place = unchecked(field.Number() + (token - holder.Start));
        return field;
    }

    // The hold on the storage, for a pointer to the array or to an element of it, at `address`. Its elements lie as Go's do.
    internal static FieldHold Hold(object pointer, Array storage, nint low, nint length, nint index)
    {
        ObjectPin pin = ObjectPin.Of(storage);

        return pin.HoldOn(pointer, storage, addressOf(storage, index), addressOf(storage, low), addressOf(storage, low + length));
    }

    // Where all of a storage that is held still lies.
    internal static (nuint Start, nuint End) Extent(Array storage) => (addressOf(storage, 0), addressOf(storage, storage.Length));

    private static nuint addressOf(Array storage, nint index) => (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(storage, (int)index);

    // Whether a type is a struct that holds an array inline, itself or in a struct in it.
    internal static bool HoldsInlineArray(Type? type) =>
        type is { IsValueType: true, IsPrimitive: false } && KindOf(type) == Struct &&
        System.Array.Exists(GoFields(type), static field => field.IsInlineArray || HoldsInlineArray(field.Type));
}

/// <summary>An element of a storage that a field may hold (<see cref="HeldArrays"/>).</summary>
internal interface IHeldElement
{
    Array? HeldStorage { get; }
}
