// HeldArrays.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using static go.GoReflect;

namespace go.golib;

// WHERE THE ELEMENTS OF AN ARRAY ARE, IN GO.
//
// An array in a struct or in another array is part of it in Go: `&t.rows[1].n` is t's address and an offset. Here most such
// arrays have storage of their own. ONE RULE: the place of an array's element 0 is the place of the array in the variable
// that it is in, and the place of everything in it counts on from there by Go's offsets, however deep it lies. A place is an
// order token: the number of a pointer that has no address (ж.cs), what unsafe.Pointer compares and hashes, and what a pointer
// moved with unsafe.Add is found by. The base is kept with the storage's identity (ManagedPointerTokens.PlaceOfStorage).
//
// AN ELEMENT KNOWS ONLY THE STORAGE where it was made from a slice, `&s[1]` with s = t.rows[:]. One that was made through a
// pointer to the array knows that pointer (Join). The first question about the storage settles its base, since a place has one
// number: a storage first asked about by an element that knows no variable counts from itself, for good. Such numbers are at no
// distance from the variable's. What is equal stays equal, since every pointer is compared by the innermost array it is in. A move
// out of the array finds the variable once a pointer that knows it has asked (Holder), and is refused by name until then.
//
// A ROW, AN ELEMENT AND A VARIABLE are one case: `var m [3][4]int` is a storage of rows, and what lies beside a row is found by the
// step from one element of that storage to another (Step), as it is for `&s[i]` of a slice. An array of a defined type is an array.
// The struct around an array is found from its first element, `(*T)(unsafe.Pointer(&t.a[0]))`, by the same way up (ж.Around).
//
// THE EXCEPTION IS THE NUMBER OF WHAT HAS AN ADDRESS OF ITS OWN: `uintptr(unsafe.Pointer(&t.buf[1]))` with buf a [64]byte
// is where the byte lies in memory, and not a place, because a program may leave it in memory that the kernel or C reads.
// The same goes for elements that are structs, but for those that hold an array inline (Row{ n [3]int32 }) and are in an
// array of a variable that has no address: in 1.26.12.2 those had none either, and their numbers were places. The memory they
// name is found from the number as a number field's is (FieldHold).
internal static class HeldArrays
{
    // An element that was made through `array`, a pointer to the array it is in.
    internal static object Join(object element, object array)
    {
        if (element is IHeldElement held)
            held.Join(array);

        return element;
    }

    // The place that `array`, a pointer to an array with this storage, has in the variable it is in, or 0: a pointer to an
    // array variable, whose elements are the variable, and one to an array in native memory or in a struct whose layout in Go is
    // not known.
    internal static nuint PlaceIn(object? array, Array storage) => array is IArrayPointer pointer ? pointer.PlaceInVariable(storage) : 0;

    // The place of element 0 of `storage`; `array` as in PlaceIn, or null.
    internal static nuint PlaceOfStart(object storage, object? array) =>
        storage is IAllocationIdentity ? PointerHelpers.AllocationBase(ManagedPointerTokens.AllocationIdOf(storage)) : ManagedPointerTokens.PlaceOfStorage(storage, array);

    // The program asked for the number of `array`, a pointer to an array that is in a variable: what is in the array counts on from
    // it, also where an element of a slice of it asks next, which knows the storage alone.
    internal static void Settle(object array)
    {
        // `(*[2]int)(unsafe.Pointer(&t.arr[0]))` is a window on the array that the element was made through.
        if (array is IInsideAnother { Outer: var outer })
            array = outer;

        if (array is IArrayPointer pointer && pointer.ArrayStorage is { } storage && pointer.PlaceInVariable(storage) is var place and not 0)
            ManagedPointerTokens.PlaceOfStorage(storage, array, place);
    }

    // The same for the array that `element` was made through, where it knows one.
    internal static void SettleAround(object element)
    {
        if (element is IHeldElement { MadeThrough: { } array })
            Settle(array);
    }

    // The variable or the element that a pointer's number counts from.
    internal static object RootOf(object pointer)
    {
        while (true)
        {
            object root = NativeDerivation.OutermostSource(pointer);

            if (root is not IHeldElement { CountedFrom: { } array })
                return root;

            pointer = array;
        }
    }

    // The variable that the array of `element` is in, itself or through other arrays, and the offset in it of the place `moved`
    // bytes from the element, which may be before it. `array` is the pointer to the element's array.
    internal static object VariableOf(IHeldElement element, object array, nuint moved, out nuint offset)
    {
        offset = moved;

        while (true)
        {
            object root = NativeDerivation.OutermostSource(array);

            offset = unchecked(offset + element.OffsetInArray + ManagedPointerTokens.CurrentToken(array) - ManagedPointerTokens.CurrentToken(root));

            if (root is not IHeldElement { Holder: { } outer } row)
                return root;

            (element, array) = (row, outer);
        }
    }

    // The hold on the storage, for a pointer to the array or to an element of it, at `address`. Its elements lie as Go's do.
    internal static FieldHold Hold(object pointer, Array storage, nint low, nint length, nint index)
    {
        ObjectPin pin = ObjectPin.Of(storage);

        return pin.HoldOn(pointer, storage, addressOf(storage, index), addressOf(storage, low), addressOf(storage, low + length));
    }

    // The pointer to an element of the array that `held` points to, or that is in no other value (ж<T>.ReflectElementAt).
    internal static object ElementAt(IArray array, nint index, object? held, object? variable)
    {
        if (!array.IndexIsValid(index))
            throw RuntimeErrorPanic.IndexOutOfRange(index, array.Length);

        object element = GoReflect.ElementAliasAt((IGoReflectSequence)array, index);

        if (held is not null)
            Join(element, held);
        else if (index == 0 && variable is not null && element is IHeldElement first)
            first.StartOf(variable);

        return element is IGoReflectBox box ? box.InMemory() : element;
    }

    // Where all of a storage that is held still lies.
    internal static (nuint Start, nuint End) Extent(Array storage) => (addressOf(storage, 0), addressOf(storage, storage.Length));

    private static nuint addressOf(Array storage, nint index) => (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(storage, (int)index);

    // Whether an array type's elements hold arrays inline and no reference. `none` is an array of that type.
    internal static bool IsArrayOfInlineArrays(Type type, IArray? none) => none is { ElementHoldsReferences: false } && HoldsInlineArray(ElementType(type));

    // Whether a type is a struct that holds an array inline, itself or in a struct in it.
    internal static bool HoldsInlineArray(Type? type) =>
        type is { IsValueType: true, IsPrimitive: false } && KindOf(type) == Struct &&
        System.Array.Exists(GoFields(type), static field => field.IsInlineArray || HoldsInlineArray(field.Type));
}

/// <summary>
/// A pointer to an array, for as long as the variable that the array is in lives. The record of the array's storage keeps it, and may
/// not keep the variable: a pointer whose address a program took, `&amp;x.buf`, holds the storage still, and the variable has that pointer.
/// </summary>
internal sealed class HeldArrayPointer(object array)
{
    private DependentHandle m_pointer = new(((INilPointer)HeldArrays.RootOf(array)).ReferentObject, array);

    internal object? Pointer
    {
        get
        {
            object? pointer = m_pointer.Dependent;
            GC.KeepAlive(this);
            return pointer;
        }
    }

    ~HeldArrayPointer() => m_pointer.Dispose();
}

/// <summary>What an element's pointer has learnt (<c>ElemRefBox</c>).</summary>
[Flags]
internal enum ElementFacts : byte
{
    /// <summary>It was made through a pointer to an array of a package variable.</summary>
    OfPackageVariable = 1,

    /// <summary>It has told the storage which variable it is in. One pointer tells it once.</summary>
    Told = 2,

    /// <summary>The storage's places count from a variable.</summary>
    Counts = 4,

    /// <summary>They count from the storage itself.</summary>
    CountsNot = 8,

    /// <summary>It is the first element of an array that is a variable itself, and keeps the pointer to that (StartOf).</summary>
    StartsVariable = 16
}

/// <summary>An element of a storage that a field may hold (<see cref="HeldArrays"/>).</summary>
internal interface IHeldElement
{
    // The pointer to the array that the element was made through, where it knows one.
    object? MadeThrough { get; }

    // The storage, where its elements have an address and their numbers are places all the same.
    Array? HeldStorage { get; }

    // The pointer to the array in the variable it is part of, or null where that is not known.
    object? Holder { get; }

    // Whether there is one, for a struct that may be around the array (`aroundArray`: it begins with one) or a part of the element.
    // It gives the storage no number, which a storage that nobody asks about does not need.
    bool KnowsVariable(bool aroundArray);

    // The same, where the storage's places count from that variable and not from itself.
    object? CountedFrom { get; }

    // The bytes from the array's element 0 to this one.
    nuint OffsetInArray { get; }

    // The element that the place `offset` bytes from this one is in, and the offset in it. Where that is past either end of the
    // storage: this one with an offset past its own end, or null.
    object? Step(ref nuint offset);

    void Join(object array);

    // This is the first element of `variable`, a pointer to an array that is no part of another value. They are at one address:
    // `(*[2]row)(unsafe.Pointer(&v[0].n))` is v (PointerNumbers.StartsIn).
    void StartOf(object variable);

    // Whether `other` is a pointer to this element too, told by the storage and the index alone; null where those do not tell.
    bool? IsElement(object other);
}
