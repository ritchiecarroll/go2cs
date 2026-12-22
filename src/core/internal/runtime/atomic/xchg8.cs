// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal.runtime;

using goarch = go.@internal.goarch_package;
using @unsafe = unsafe_package;
using go.@internal;

partial class atomic_package {

//go:nosplit
internal static uint8 goXchg8(ж<uint8> addr, uint8 v) {
    // Align down to 4 bytes and use 32-bit CAS.
    var addr32 = @unsafe.Pointer.To<uint32>(@unsafe.MoveTo(@unsafe.Number(@unsafe.Pointer.FromPinnedBox(addr), out var atᴛ1), (uintptr)(atᴛ1 & ~(uintptr)3)));
    var shift = ((uintptr)((uintptr)addr & 3));
    if (goarch.BigEndian) {
        shift = (uintptr)(shift ^ 3);
    }
    shift = shift * 8;
    var word = ((uint32)v).Lsh((uint64)(shift));
    var mask = ((uint32)0xFF).Lsh((uint64)(shift));

    for (;;) {
        var old = addr32.Value; // Read the old 32-bit value
        // Clear the old 8 bits then insert the new value
        if (Cas(addr32, old, (old & ~mask) | word)) {
            // Return the old 8-bit value
            return (uint8)((old & mask).Rsh((uint64)(shift)));
        }
    }
}

} // end atomic_package
