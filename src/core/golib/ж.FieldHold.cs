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

    unsafe bool IFieldHolder.SlotContains(nuint address, nuint bytes)
    {
        nuint slot = (nuint)Unsafe.AsPointer(ref ValueSlot);
        return address >= slot && address + bytes <= slot + (nuint)Unsafe.SizeOf<T>();
    }

    FieldHold? IFieldHolder.HoldField(object pointer) => HoldField(pointer);

    // Only a field view has one: a variable or an element with no reference in it is in storage GCHandle pins.
    private protected virtual FieldHold? HoldField(object pointer) => null;
}

public sealed partial class FieldRefBox<T>
{
    private protected override bool RootHoldsReferences => m_source is IFieldHolder { RootHoldsReferences: true };

    private protected override unsafe FieldHold? HoldField(object pointer)
    {
        if (RuntimeHelpers.IsReferenceOrContainsReferences<T>() || !RootHoldsReferences || NativeIdentity != 0 || StorageKind is PointerStorage.None)
            return null;

        object target = ReferentObject;
        ObjectPin pin = ObjectPin.Of(target);
        nuint address = (nuint)Unsafe.AsPointer(ref ValueSlot);
        nuint bytes = (nuint)Unsafe.SizeOf<T>();

        // The referent is the object the field is in for every pointer the converter makes. It is checked, because a hold on
        // another object would let this one move under the slice.
        bool inside = target switch
        {
            Array { Length: > 0 } backing =>
                address >= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, 0) &&
                address + bytes <= (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(backing, backing.Length),
            IFieldHolder variable => variable.SlotContains(address, bytes),
            _ => false
        };

        return inside ? new FieldHold(pointer, target, pin, address, bytes) : null;
    }
}
