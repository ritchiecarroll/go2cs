// NativeExtent.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

// THE MEMORY OF THE GO VALUE A POINTER WAS DERIVED FROM.
//
// `(*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))` is &t.n in Go, the field after the array. go2cs keeps an array in storage
// of its own, also one inside a struct, so what lies past its end is another object, and before its start the runtime's own
// record of the array: a read answered whatever was there, and a write damaged it, in silence. The pointer itself is legal,
// one past the end or further: it is compared, subtracted and moved back. Only a read or a write through it is refused, by
// name (RuntimeErrorPanic.OutsideItsGoValue).
//
// Made once for each pin, at the first move, and handed from a moved pointer to the next one, so that a walk over an array
// pays two compares a step and a pointer that is kept and read again pays none (NativeBox decides at its creation).
internal sealed class NativeExtent(nuint start, nuint end, bool isField = false)
{
    // The bytes of a field (FieldHold.cs). What Go has behind it may follow here too (NativeDerivation.HoldTo).
    internal readonly bool IsField = isField;
    internal readonly nuint Start = start;
    internal readonly nuint End = end;

    internal bool Covers(nuint address, nuint bytes) => address - Start <= End - Start && End - address >= bytes;

    // What a read or a write outside is refused with.
    internal PanicException Refusal(nuint address, Type type) =>
        IsField && Covers(address, 1) ? RuntimeErrorPanic.PastItsField(type) : RuntimeErrorPanic.OutsideItsGoValue(type);
}
