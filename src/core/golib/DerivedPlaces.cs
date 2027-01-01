// DerivedPlaces.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

// A POINTER MOVED WITH unsafe.Add IS A POINTER INTO THE GO VALUE IT WAS MOVED IN.
//
// `(*int)(unsafe.Add(unsafe.Pointer(&t[1]), -8))` is &t[0]. Its box is a native one, an address that keeps the box it was
// derived from (NativeDerivation), and `&t[0]`'s names the slice and an index, so the two were unequal and a map keyed by
// one missed the other. The derived pointer's place in its Go value is known: the value is held still, so the distance from
// its number is the distance in Go's layout. As a token, that place is the one a managed pointer to it answers, which decides
// equality; and the hash is the one the managed kinds take, by the element of the backing or by the variable's box.
//
// Asked only where a native pointer meets a managed one, or is hashed. A pointer to C memory was derived from nothing, and
// one read of its source says so. Two native pointers compare by address, as before.
internal static class DerivedPlaces
{
    // The Go value a native box was derived from, and that value's own number, or false for C memory.
    internal static bool TrySource(object native, out IHeldStorage held, out INilPointer source, out nuint number)
    {
        number = 0;
        source = null!;
        held = NativeDerivation.HeldSource(native)!;

        // An element of a slice over a field that is held for it (FieldHold.cs): the field's own pointer, at the held address.
        if (held is FieldHold { Pointer: INilPointer field } hold)
        {
            source = field;
            number = hold.Address;
            return true;
        }

        if (held is not IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false } box || held is not INilPointer pointer)
            return false;

        source = pointer;
        number = box.NativeArgumentAddress();
        return number != 0 && !ManagedPointerTokens.IsTaggedToken(number);
    }

    /// <summary>
    /// The number of the place a native pointer names by Go's layout, counted from the pointer it was derived from, and that
    /// pointer. False for C memory.
    /// </summary>
    internal static bool TryNumber(object native, nuint address, out INilPointer source, out nuint place)
    {
        place = 0;

        if (!TrySource(native, out _, out source, out nuint number))
            return false;

        place = unchecked(source.PointerOrderToken + (address - number));
        return true;
    }

    /// <summary>Whether <paramref name="native"/>, at <paramref name="address"/>, names the place <paramref name="managed"/> does.</summary>
    internal static bool IsPlaceOf(object native, nuint address, INilPointer managed) =>
        !managed.IsNilPointer && managed is not IGoReflectBox { NamesZeroBase: true } && TryPlace(native, address, out nuint place) &&
        (place == (ManagedPointerTokens.IsTaggedToken(address) ? GoReflect.ArrayPlaceToken(managed, 0) : PlaceOf(managed)) ||
         TryOrigin(native, address, out INilPointer source, out nuint moved) && moved != 0 && MeetInVariable(source, moved, managed, 0));

    /// <summary>
    /// Whether two pointers that both have a number of their own, and not the same, name one place. Addresses decide it alone; the
    /// number of a value with no address, a token, may meet the address of its first field, or the token of its first element.
    /// </summary>
    internal static bool IsOnePlace(object native, nuint address, object other, nuint otherAddress) =>
        (ManagedPointerTokens.IsTaggedToken(address) || ManagedPointerTokens.IsTaggedToken(otherAddress)) &&
        TryPlace(native, address, out nuint place) && TryPlace(other, otherAddress, out nuint otherPlace) && place == otherPlace;

    // A token is its own place, but in an array, whose elements have tokens of their own: `(*byte)(unsafe.Pointer(&t))` over a t
    // that holds a string is the pointer `(*byte)(unsafe.Pointer(&t.first))` is. The pointer it was made from may have been moved
    // before, `(*byte)(unsafe.Add(unsafe.Pointer(&s[1]), 24))`: the place counts from there, as unsafe.Pointer's does.
    internal static bool TryPlace(object native, nuint address, out nuint place)
    {
        place = address;

        if (ManagedPointerTokens.IsTaggedToken(address))
        {
            if (native is IConvertedPointer { ConvertedFrom: { } from })
                place = GoReflect.ArrayPlaceToken(from, unchecked(address - from.PointerOrderToken));

            return true;
        }

        if (!TrySource(native, out _, out INilPointer source, out nuint number))
            return false;

        place = unchecked(PlaceOf(source) + (address - number));
        return true;
    }

    internal static nuint PlaceOf(INilPointer pointer) => pointer is IArrayPointer { ArrayToken: var array and not 0 } ? array : GoReflect.OrderPlace(pointer);

    /// <summary>
    /// Whether the place <paramref name="moved"/> bytes from the one <paramref name="pointer"/> names is the one
    /// <paramref name="otherMoved"/> bytes from <paramref name="other"/>'s. A pointer that was moved out of its array names a
    /// place in the variable that the array is in, and an element of a slice, `&amp;s[1]` with s = t.rows[:], does not know the
    /// variable. The other pointer may: moved back by as much, it names the element (HeldArrays.cs).
    /// </summary>
    internal static bool MeetInVariable(INilPointer pointer, nuint moved, INilPointer other, nuint otherMoved) =>
        GoReflect.ArrayPlaceToken(pointer, moved) == GoReflect.ArrayPlaceToken(other, otherMoved) ||
        moved != 0 && GoReflect.ArrayPlaceToken(pointer, 0) == GoReflect.ArrayPlaceToken(other, unchecked(otherMoved - moved)) ||
        otherMoved != 0 && GoReflect.ArrayPlaceToken(pointer, unchecked(moved - otherMoved)) == GoReflect.ArrayPlaceToken(other, 0);

    // The Go pointer a native box was derived from, and the bytes it was moved from there.
    internal static bool TryOrigin(object native, nuint address, out INilPointer source, out nuint moved)
    {
        bool found = TrySource(native, out _, out source, out nuint number);

        moved = unchecked(address - number);
        return found;
    }

    /// <summary>
    /// The order token of the place a native pointer names, for <c>unsafe.Pointer</c>'s identity, which has one number for a
    /// struct and its first field, and for an array and its first element (GoReflect.ArrayPlaceToken).
    /// </summary>
    internal static bool TryToken(object native, nuint address, out nuint token)
    {
        token = 0;

        if (!TryOrigin(native, address, out INilPointer source, out nuint moved))
            return false;

        token = GoReflect.ArrayPlaceToken(source, moved);
        return true;
    }

    /// <summary>The hash of the pointer <paramref name="native"/> at <paramref name="address"/>: its managed equal's, or its address's.</summary>
    internal static int HashOf(object native, nuint address)
    {
        if (!TrySource(native, out IHeldStorage held, out INilPointer source, out _))
            return ManagedPointerTokens.IsTaggedToken(address) && native is IConvertedPointer { ConvertedFrom: { } from } ? GoReflect.ArrayPlaceHash(from, unchecked(address - from.PointerOrderToken)) : address.GetHashCode();

        // A variable's own box: every pointer into the variable hashes as the box does (FieldRefBox.SourceIdentityHash). A
        // pointer to an array is into the array's backing, wherever the array is.
        if (source is not IArrayPointer { ArrayToken: not 0 } && source.ReferentObject is IPlainHeapRoot root)
            return root.GetHashCode();

        // The array the source's storage is in. A pointer to a field, or to a field of a slice's element, may have its
        // storage held by the box it is a view of, and names the array itself.
        if ((held.TryHeldTarget(out object target, out _, out _) ? target : source.ReferentObject) is not Array { Length: > 0 } storage)
            return address.GetHashCode();

        nuint origin = (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(storage, 0);

        if (address < origin)
            return address.GetHashCode();

        // A slice's or an array's backing: the element the address is in (ElemRefBox.GetHashCode).
        nuint stride = (nuint)(Marshal.UnsafeAddrOfPinnedArrayElement(storage, 1) - Marshal.UnsafeAddrOfPinnedArrayElement(storage, 0));
        nuint element = (address - origin) / stride;

        return element < (nuint)storage.Length ? System.HashCode.Combine(RuntimeHelpers.GetHashCode(storage), (nint)element) : address.GetHashCode();
    }
}
