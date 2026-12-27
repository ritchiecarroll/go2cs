// ж.SharedPin.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.golib;

namespace go;

// ONE PIN FOR ONE ELEMENT.
//
// `uintptr(unsafe.Pointer(&b[0]))` in a loop makes a new pointer each time, and each took a pin of its own (a GC handle and a
// finalizer) and an entry in the number registry, about 2 µs for Go's nothing (gorilla/websocket's maskBytes: once per word).
// Where a live pointer to the same element is registered at the address and holds the array still, a new one takes that
// pin over and registers nothing: the number is the same, and it names the pointer registered already. What a number taken
// says about its address is still noted (GoHeapNumbers).
//
// LIFETIME. Every pointer that shares the pin keeps it, and the pin keeps the registered pointer (PinnedBuffer.Registrant), so
// the array stays where it is, and the number answers, while any of them lives. When none does, the collector takes them and
// the pin's finalizer frees the handle, as before: the registry holds its box weakly, so nothing here outlives the array.
public abstract partial class ж<T>
{
    // Whether this is the box of an array's or a slice's element. Asked of the box, never as `is ElemRefBox<T>`: naming that
    // type in ж<T> closes a cycle that Native AOT expands without end (PointerBoxGenericCycleTests; ElementViews is the same).
    internal virtual bool IsElementBox => false;

    // What is noted on a pin is this pointer's alone (NamedByNumber), so one that others share is replaced by one of its own.
    private PinnedBuffer ownPin()
    {
        if (m_pin!.Registrant is not null && PinnableStorage is { } storage && PinnedBuffer.PinOnly(storage) is { } own)
            m_pin = own;

        return m_pin!;
    }

    private unsafe bool trySharePin(out nuint address)
    {
        address = 0;

        if (m_pin is not null)
        {
            // Asked again (unsafe.Add asks a pointer it just made): the pin it shares keeps the registered pointer.
            if (m_pin.Registrant is null || ReferenceEquals(m_pin.Registrant, this))
                return false;

            fixed (void* here = &ValueSlot)
                address = (nuint)here;

            GoHeapNumbers.NoteNumber(address, this);
            return true;
        }

        if (!IsElementBox || PinnableStorage is not { } storage)
            return false;

        fixed (void* here = &ValueSlot)
        {
            // Two live objects are never at one address, so a box pinned here names this array. The test of the storage
            // refuses one whose pin holds something else still.
            if (ManagedPointerTokens.LatestAt((nuint)here) is not ж<T> { IsElementBox: true } registered || registered.m_pin is not { Length: 0, NamedByNumber: false } pin ||
                !ReferenceEquals(pin.PinnedTarget, storage) || !registered.IsPinnedAt((nuint)here))
                return false;

            pin.Registrant ??= registered;
            m_pin = pin;
            address = (nuint)here;
            GoHeapNumbers.NoteNumber(address, this);
            return true;
        }
    }
}

public sealed partial class ElemRefBox<T>
{
    internal override bool IsElementBox => true;
}
