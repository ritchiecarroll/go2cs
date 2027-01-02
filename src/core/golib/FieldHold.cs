// FieldHold.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

// A NUMBER FIELD OF A STRUCT THAT HOLDS REFERENCES, HELD STILL.
//
// `unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 4)`, st a struct with a string or a slice beside seq. The field has no
// reference in it, so its bytes are Go's, but the object it is in cannot be pinned by GCHandle, which refuses an object that
// holds references. PinnedGCHandle (.NET 10) does not ask: what it cannot promise is the object's LAYOUT, and only the one
// field's own bytes are read here. So the object is held by one, for as long as a slice over the field lives.

// One object held still. Shared by every slice over it that is alive: the table keeps none of them.
internal sealed class ObjectPin
{
    private static readonly ConditionalWeakTable<object, WeakReference<ObjectPin>> s_pins = new();

    private PinnedGCHandle<object> m_handle;

    private ObjectPin(object target) => m_handle = new PinnedGCHandle<object>(target);

    ~ObjectPin() => m_handle.Dispose();

    internal static ObjectPin Of(object target)
    {
        if (s_pins.TryGetValue(target, out WeakReference<ObjectPin>? known) && known.TryGetTarget(out ObjectPin? live))
            return live;

        // Two threads may each make one: the object is held twice, and each lives as long as its slices do.
        ObjectPin fresh = new(target);
        s_pins.AddOrUpdate(target, new WeakReference<ObjectPin>(fresh));
        return fresh;
    }

    private FieldHold? m_holds;

    // How many holds the list keeps, newest first. The object of an element's field is the whole backing array, so a loop
    // over a slice of structs asks for a hold on each element: each pays for a new one, and none is kept for long.
    internal const int KeptHolds = 4;

    // The hold on the field at `address`, for a pointer of `pointer`'s own class: one for the slices of a field that is sliced
    // again and again, since a new root for each costs the collector several times what the rest of unsafe.Slice does. A
    // hold that two threads both add is there twice.
    internal FieldHold HoldOn(object pointer, object target, nuint address, nuint start, nuint end)
    {
        FieldHold? first = System.Threading.Volatile.Read(ref m_holds);
        int count = 1;

        for (FieldHold? hold = first; hold is not null; hold = hold.Next)
        {
            if (hold.Address == address && hold.Start == start && hold.End == end && hold.Pointer.GetType() == pointer.GetType())
                return hold;

            if (++count == KeptHolds)
                hold.Next = null;
        }

        FieldHold added = new(pointer, target, this, address, start, end) { Next = first };
        System.Threading.Volatile.Write(ref m_holds, added);
        PinnedRuns.Remember(added);
        return added;
    }

    internal int HoldCount
    {
        get
        {
            int count = 0;

            for (FieldHold? hold = m_holds; hold is not null; hold = hold.Next)
                count++;

            return count;
        }
    }
}

// What the slices over such a field keep (NativeSliceAnchors): a pointer to it, which `&s[0]` is, and the hold. It answers for the
// bytes of the outermost value around the field that holds no reference, and no more: that value's layout is Go's, and what
// the CLR puts after it may be another field than Go does. For `w.in.a`, `in` a struct of two numbers, it is `w.in`.
internal sealed class FieldHold(object pointer, object target, ObjectPin pin, nuint address, nuint start, nuint end) : IHeldStorage
{
    internal readonly object Pointer = pointer;
    internal readonly nuint Address = address;
    internal readonly nuint Start = start;
    internal readonly nuint End = end;
    internal FieldHold? Next;

    private readonly ObjectPin m_pin = pin;

    public nuint HeldBytesFrom(nuint address) => address >= Start && address < End ? End - address : 0;

    public NativeExtent Extent { get; } = new(start, end, isField: true);

    public bool TryHeldExtent(out nuint start, out nuint end)
    {
        (start, end) = (Start, End);
        return true;
    }

    public unsafe bool TryHeldTarget(out object held, out nuint origin, out nuint end)
    {
        held = target;
        end = End;

        // The held object's own address: it does not move, so every view of one word in it measures one offset.
        object self = target;
        origin = *(nuint*)Unsafe.AsPointer(ref self);
        GC.KeepAlive(m_pin);
        return true;
    }

    // Never: a number names this storage only while a slice holds it, and the bound is the field's.
    public bool NamedByNumber
    {
        get => false;
        set { }
    }
}

internal interface IFieldHolder
{
    // Whether the outermost value this pointer is into, a variable or an element, holds references.
    bool RootHoldsReferences { get; }

    // Whether the value this box points at holds references.
    bool PointeeHoldsReferences { get; }

    // What a field view is a view of, or null for a pointer that is none.
    object? FieldSource { get; }

    // Where the value this box points at lies.
    void Slot(out nuint start, out nuint end);

    // The hold on the field this pointer names, for `pointer`, or null when it names none that needs one. Where the field is
    // shorter than `wanted` bytes, the hold goes on over the fields behind it for as long as they lie there as in Go.
    FieldHold? HoldField(object pointer, nuint wanted = 0);

    // Whether the pointer's number is its place in the variable and not the address of its bytes (FieldPlaces.cs).
    bool NumberIsItsPlace { get; }
}
