// MapHelpers.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

namespace go.golib;

/// <summary>
/// The methods of <see cref="map{TKey, TValue}"/> that never use its types, here so that each is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class MapHelpers
{
    // Go's per-table limit, maxTableCapacity.
    internal const int GoMaxTableCapacity = 1024;

    // The slots of a group.
    internal const int GroupSlots = 8;

    // A mark's table state: a map past 896 entries holds only full-size tables.
    internal static (int tables, int capacity) decodeMark(int mark)
    {
        int full = growthLeft(GoMaxTableCapacity);

        return mark <= full ? (1, mark * GroupSlots / 7) : (mark / full, GoMaxTableCapacity);
    }

    // Go's resetGrowthLeft: a one-group table fills all but one slot, a larger one 7 slots of each 8.
    internal static int growthLeft(int capacity) =>
        capacity <= GroupSlots ? capacity - 1 : capacity * 7 / GroupSlots;

    internal static long alignUpPow2(long n) =>
        n <= 1 ? 1 : 1L << (64 - System.Numerics.BitOperations.LeadingZeroCount((ulong)(n - 1)));

    internal static (long size, long align, bool pointers) slotField(System.Type type)
    {
        long size = GoReflect.GoSizeOf(type);

        // abi.SwissMapMaxKeyBytes and SwissMapMaxElemBytes: a larger key or elem is stored indirect.
        if (size > 128)
            return (8, 8, true);

        return (size, System.Math.Max(1, (long)GoReflect.GoAlignOf(type)), GoReflect.GoPtrBytesOf(type) > 0);
    }

    internal static long alignUp(long n, long align) => align <= 1 ? n : (n + align - 1) / align * align;

    // A key or value as Go's fmt prints a nil one (ToString).
    internal static string render<T>(T value)
    {
        return value?.ToString() ?? "<nil>";
    }
}
