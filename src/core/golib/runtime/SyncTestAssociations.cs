// SyncTestAssociations.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - Associate, Disassociate, IsAssociated: INSPIRED BY src/runtime/synctest.go, Go 1.26.12, funcs getOrSetBubbleSpecial,
//   synctest_associate, synctest_disassociate, synctest_isAssociated. The same three answers over a managed weak table.
// - the table: original go2cs code.

using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// Which synctest bubble a pointer is associated with: the record Go's runtime keeps on the heap object, as a
/// <c>_KindSpecialBubble</c> special at the pointer's offset in its span.
/// </summary>
/// <remarks>
/// <para>
/// <b>Keyed by the allocation and the place in it</b>, as Go's is by span and offset. <see cref="INilPointer.ReferentObject"/>
/// is the object whose lifetime is the Go allocation, and <see cref="INilPointer.PointerOrderToken"/> is its number plus the Go
/// offset. Both are the same for every pointer to one variable, whichever box holds it. A copy of the variable is another
/// place and starts with no record, as in Go.
/// </para>
/// <para>
/// <b>Lives as long as the allocation, and no longer.</b> The table is weak in its key. A record is two numbers and never the
/// pointer: a pointer that was converted to <c>unsafe.Pointer</c> holds its storage pinned, and a record that held such a
/// pointer into a slice's array would keep the array for the life of the process.
/// </para>
/// <para>
/// <b>Outlives its bubble.</b> The record holds the bubble's number, as Go's does, not the bubble. A later bubble that uses the
/// variable is told <see cref="OtherBubble"/>, also when the first one has ended.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class SyncTestAssociations
{
    /// <summary>Go's <c>bubbleAssocUnbubbled</c>: not associated with any bubble.</summary>
    public const int Unbubbled = 0;

    /// <summary>Go's <c>bubbleAssocCurrentBubble</c>: associated with the bubble that asks.</summary>
    public const int CurrentBubble = 1;

    /// <summary>Go's <c>bubbleAssocOtherBubble</c>: associated with a different bubble.</summary>
    public const int OtherBubble = 2;

    // One allocation's records: the place in it to the bubble's number. Read and written under a lock on the object.
    private sealed class Records : Dictionary<nuint, long>;

    private static readonly ConditionalWeakTable<object, Records> s_records = new();

    // The allocation p points into, or null where Go has no heap span: nil, a package-level variable, C memory and the
    // zero-size base. Go answers Unbubbled there ("This is probably a package var").
    private static object? AllocationOf(INilPointer? p)
    {
        if (p is null || p.IsNilPointer || PackageLevelStorage.Holds(p) || p is INativeRooted { IsInCMemory: true })
            return null;

        object allocation = p.ReferentObject;
        return ReferenceEquals(allocation, GoZeroBase.Box) ? null : allocation;
    }

    /// <summary>
    /// Associates <paramref name="p"/> with <paramref name="bubble"/> if it has no association, and answers the one it has now.
    /// </summary>
    public static int Associate(INilPointer? p, SyncTestBubble bubble)
    {
        if (AllocationOf(p) is not { } allocation)
            return Unbubbled;

        Records records = s_records.GetOrCreateValue(allocation);

        lock (records)
        {
            if (records.TryGetValue(p!.PointerOrderToken, out long id))
                return id == bubble.Id ? CurrentBubble : OtherBubble;

            records.Add(p.PointerOrderToken, bubble.Id);
            return CurrentBubble;
        }
    }

    /// <summary>Removes the association <paramref name="p"/> has, if any.</summary>
    public static void Disassociate(INilPointer? p)
    {
        if (AllocationOf(p) is not { } allocation || !s_records.TryGetValue(allocation, out Records? records))
            return;

        lock (records)
        {
            records.Remove(p!.PointerOrderToken);
        }
    }

    /// <summary>Whether <paramref name="p"/> is associated with <paramref name="bubble"/>.</summary>
    public static bool IsAssociated(INilPointer? p, SyncTestBubble bubble)
    {
        if (AllocationOf(p) is not { } allocation || !s_records.TryGetValue(allocation, out Records? records))
            return false;

        lock (records)
        {
            return records.TryGetValue(p!.PointerOrderToken, out long id) && id == bubble.Id;
        }
    }
}
