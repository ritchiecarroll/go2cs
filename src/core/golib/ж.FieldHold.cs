// ж.FieldHold.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// A field of a struct that holds references, held still for a slice over it (FieldHold.cs).
public abstract partial class ж<T> : IFieldHolder
{
    bool IFieldHolder.RootHoldsReferences => RootHoldsReferences;

    private protected virtual bool RootHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    bool IFieldHolder.PointeeHoldsReferences => RuntimeHelpers.IsReferenceOrContainsReferences<T>();

    object? IFieldHolder.FieldSource => FieldSource;

    private protected virtual object? FieldSource => null;

    unsafe void IFieldHolder.Slot(out nuint start, out nuint end)
    {
        start = (nuint)Unsafe.AsPointer(ref ValueSlot);
        end = start + (nuint)Unsafe.SizeOf<T>();
    }

    FieldHold? IFieldHolder.HoldField(object pointer) => HoldField(pointer);

    // Only a field view has one: a variable or an element with no reference in it is in storage GCHandle pins.
    private protected virtual FieldHold? HoldField(object pointer) => null;
}

public sealed partial class FieldRefBox<T>
{
    private protected override bool RootHoldsReferences => m_source is IFieldHolder { RootHoldsReferences: true };

    private protected override object? FieldSource => m_source;

    private protected override FieldHold? HoldField(object pointer)
    {
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() || !RootHoldsReferences || NativeIdentity != 0 || StorageKind is PointerStorage.None)
            return null;

        object target = ReferentObject;
        ObjectPin pin = ObjectPin.Of(target);
        ((IFieldHolder)this).Slot(out nuint address, out nuint end);
        nuint start = address;

        // Out to the largest value around the field that holds no reference. A view on the way, `(*pair)(unsafe.Pointer(&x))`,
        // is asked as what it is a view of, which knows its own size.
        for (object? outer = m_source; outer is not null;)
        {
            if (ReinterpretAliasing.UltimateRoot(outer) is not IFieldHolder { PointeeHoldsReferences: false } plain)
                break;

            plain.Slot(out nuint first, out nuint last);

            if (first <= start && last >= end)
                (start, end) = (first, last);

            outer = plain.FieldSource;
        }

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

        static bool Inside(IFieldHolder variable, nuint start, nuint end)
        {
            variable.Slot(out nuint first, out nuint last);
            return start >= first && end <= last;
        }
    }
}
