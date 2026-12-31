// builtin.BoxAndClear.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Runtime.CompilerServices;
using go.golib;

namespace go;

public static partial class builtin
{
    // Ꮡ for a target that is a copy in the frame of Ꮡ's caller (BoxShape.PassedByReference): a store through a reference is not
    // dropped. Without it Go's TestUserArenaClearsPointerBits failed on Windows (J512): the header of new([8 << 20]byte) stayed in
    // the test's frame, and kept the array's storage and, by ArrayOwners, the object.
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static ж<T> BoxAndClear<T>(ref T target)
    {
        // The array that is memory of another kind, as in Ꮡ: heap comes here without passing it.
        if (go.ж<T>.IsArrayPointee && GoArrayShape<T>.Of?.PointerToMemory(ref target) is { } memory)
        {
            target = default!;
            return memory;
        }

        ж<T> box = BoxShape<T>.Slotted ? new SlottedStandardBox<T>(target) : new StandardBox<T>(target);
        target = default!;

        GoMemProfile.Charge<T>(box, 1, GoAllocEntry.NewObject);
        return box;
    }
}
