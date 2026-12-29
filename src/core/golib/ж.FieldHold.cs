// ж.FieldHold.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;
using static go.golib.FieldRefBox;

namespace go;

// A field of a struct that holds references, held still for a slice over it (FieldHold.cs).
public abstract partial class ж<T> : IFieldHolder
{
    bool IFieldHolder.RootHoldsReferences => RootHoldsReferences;

    private protected virtual bool RootHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    bool IFieldHolder.PointeeHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    object? IFieldHolder.FieldSource => FieldSource;

    bool IFieldHolder.NumberIsItsPlace => NumberIsItsPlace;

    private protected virtual object? FieldSource => null;

    unsafe void IFieldHolder.Slot(out nuint start, out nuint end)
    {
        start = (nuint)Unsafe.AsPointer(ref ValueSlot);
        end = start + (nuint)Unsafe.SizeOf<T>();
    }

    FieldHold? IFieldHolder.HoldField(object pointer, nuint wanted) => HoldField(pointer, wanted);

    // Whether uintptr(unsafe.Pointer(p)) is the pointer's place in Go's layout of the variable it is into, though its bytes
    // have an address: a number field of a value that holds references (FieldRefBox), and a pointer derived from one
    // while it was held still (NativeBox, a window or an element cut over a FieldHold). See FieldPlaces.cs.
    private protected virtual bool NumberIsItsPlace => false;

    // That number, with what it names registered under it.
    private protected virtual nuint registerPlace() => MemoryAddress(this);

    // Only a field view has one: a variable or an element with no reference in it is in storage GCHandle pins.
    private protected virtual FieldHold? HoldField(object pointer, nuint wanted = 0) => null;
}

public sealed partial class FieldRefBox<T>
{
    private protected override bool RootHoldsReferences => m_source is IFieldHolder { RootHoldsReferences: true };

    private protected override object? FieldSource => m_source;

    private protected override object? ViewSource => m_source;

    private protected override bool NumberIsItsPlace => IsHeldField;

    private protected override nuint registerPlace()
    {
        if (IsNativeRootedView)
            return unchecked(((INilPointer)m_source).Number() + (nuint)GoFieldOffsetOf(m_source, m_token));

        // A field of an element of a view: from the element's number on.
        if (NativeDerivation.ViewUnder(this) is { } view)
            return unchecked(((INilPointer)view).Number() + (PointerOrderToken - view.NativeIdentityOrZero));

        return FieldPlaces.Register(PointerOrderToken, this);
    }

    // Whether T is an array whose elements hold arrays inline and no reference.
    private static class HeldElements
    {
        internal static readonly bool HoldInlineArrays = HeldArrays.IsArrayOfInlineArrays(typeof(T), default(T) as IArray);
    }

    // An array field whose elements hold arrays inline, in a value that holds references: its number is its place too.
    private bool NamesHeldArray(out IArray array, out Array storage, out nint low)
    {
        array = null!;
        storage = null!;
        low = 0;

        return IsArrayPointee && HeldElements.HoldInlineArrays && RootHoldsReferences && OrderTokenIsExact && !IsNativeRootedView &&
               m_source is not INativeIdentity { NativeIdentityOrZero: not 0 } && TryArrayStart(out array, out storage, out low) &&
               ManagedPointerTokens.PlaceOfStorage(storage, this) != 0 && ManagedPointerTokens.CountsFromVariable(storage);
    }

    private protected override object? ArrayInVariable => this;

    private protected override nuint PlaceInVariable(Array storage) => placeInVariable(storage, OrderTokenIsExact && !IsNativeRootedView);

    private protected override FieldHold? HoldField(object pointer, nuint wanted = 0)
    {
        if (NamesHeldArray(out IArray array, out Array storage, out nint low))
            return HeldArrays.Hold(pointer, storage, low, array.Length, low);

        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() || !(RootHoldsReferences || IsInHeldArray) || NativeIdentity != 0 || NativeDerivation.ViewUnder(this) is not null || StorageKind is PointerStorage.None)
            return null;

        object target = ReferentObject;
        ObjectPin pin = ObjectPin.Of(target);
        ((IFieldHolder)this).Slot(out nuint address, out nuint end);
        nuint start = address;
        IFieldHolder? holder = null;

        // Out to the largest value around the field that holds no reference. A view on the way, `(*pair)(unsafe.Pointer(&x))`,
        // is asked as what it is a view of, which knows its own size.
        for (object? outer = m_source; outer is not null;)
        {
            if (ReinterpretAliasing.UltimateRoot(outer) is not IFieldHolder { PointeeHoldsReferences: false } plain)
            {
                holder = ReinterpretAliasing.UltimateRoot(outer) as IFieldHolder;
                break;
            }

            plain.Slot(out nuint first, out nuint last);

            if (first <= start && last >= end)
                (start, end) = (first, last);

            outer = plain.FieldSource;
        }

        // The elements of an array lie one after another, as Go's do.
        if (NativeDerivation.OutermostSource(this) is IHeldElement { HeldStorage: { } elements })
            (start, end) = HeldArrays.Extent(elements);

        if (end - address < wanted && holder is not null)
            end = FieldPlaces.EndOfRun(holder, start, end, address + wanted);

        // The referent is the object the field is in for every pointer the converter makes. It is checked, because a hold on
        // another object would let this one move under the slice.
        bool inside = target switch
        {
            Array { Length: > 0 } backing =>
                start >= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, 0) &&
                end <= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, backing.Length),
            IFieldHolder variable => Inside(variable, start, end),
            _ => false
        };

        return inside ? pin.HoldOn(pointer, target, address, start, end) : null;
    }
}
