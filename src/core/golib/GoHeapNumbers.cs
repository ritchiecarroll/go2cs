// GoHeapNumbers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Concurrent;
using System.Threading;

namespace go.golib;

// WHERE THE NUMBERS OF GO VALUES THAT HOLD REFERENCES HAVE BEEN.
//
// `p := uintptr(unsafe.Pointer(&ptrs[0]))`, ptrs a []*int, is an address the collector may move the elements away from at any
// time, and nothing records it: such storage has no pin and no token on this route. Converted back, it looked like C memory,
// and unsafe.Slice((**int)(unsafe.Pointer(p)), 3) read .NET references as C's words and wrote words over them. The next
// collection ended the process with an internal CLR error, which no recover reaches.
//
// The address says nothing later, but the block of the heap it is in does: the collector keeps its memory in ranges of its
// own, which C never allocates from. So the block is noted when the number is made, and a view of pointer elements at a
// number in such a block is refused by name. One entry for each block of 4 MB the program took such a number in.
internal static class GoHeapNumbers
{
    private const int BlockBits = 22;

    private static readonly ConcurrentDictionary<nuint, byte> s_blocks = new();
    private static nuint s_latest;

    internal static void Note(nuint address)
    {
        nuint block = address >> BlockBits;

        if (Volatile.Read(ref s_latest) == block)
            return;

        s_blocks.TryAdd(block, 0);
        Volatile.Write(ref s_latest, block);
    }

    internal static bool Has(nuint address) => s_blocks.ContainsKey(address >> BlockBits);
}
