//******************************************************************************************************
//  PinnedRuns.cs - Gbtc
//
//  Copyright © 2026, Grid Protection Alliance.  All Rights Reserved.
//
//  Licensed to the Grid Protection Alliance (GPA) under one or more contributor license agreements. See
//  the NOTICE file distributed with this work for additional information regarding copyright ownership.
//  The GPA licenses this file to you under the MIT License (MIT), the "License"; you may not use this
//  file except in compliance with the License. You may obtain a copy of the License at:
//
//      http://opensource.org/licenses/MIT
//
//  Unless agreed to in writing, the subject software distributed under the License is distributed on an
//  "AS-IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. Refer to the
//  License for the specific language governing permissions and limitations.
//
//  Code Modification History:
//  ----------------------------------------------------------------------------------------------------
//  12/22/2026 - P6 (go2cs fleet)
//       Generated original version of source code.
//
//******************************************************************************************************

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// The Go memory whose address a program took, for a number computed from such an address before it reached a header:
/// <c>reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&amp;b[0])) + 8, ...}</c>.
/// </summary>
/// <remarks>
/// <para>
/// The token registry answers the number the program took, and no other. A computed one was read as an address of native
/// memory, though the array it lies in could move at the next collection. Two facts are kept when an address inside an
/// array is registered. The first is the 4 MB blocks of address space the array lies in: the collector's heap takes whole blocks, so a
/// number in one is never native memory, and is refused by name when nothing answers for it. The second is the array, for
/// the last 256 taken, held weakly with the addresses it had.
/// </para>
/// <para>
/// The array answers for the number while it is alive and has not moved, and the box that answers holds it still from then
/// on. As in the registry, the array taken last owns an address that two arrays had in turn. An array older than the
/// last 256 is found through the registry while a pointer to it is alive.
/// </para>
/// </remarks>
internal static class PinnedRuns
{
    private const int Capacity = 256;
    private const int BlockShift = 22;

    private sealed class Entry(Array run)
    {
        internal readonly WeakReference<Array> Run = new(run);
        internal nuint First; // the address of element 0
        internal nuint Last;  // one past the last byte
    }

    // The entries in the order they were made, the oldest overwritten first.
    private static readonly List<Entry> s_runs = new(Capacity);
    private static int s_latest = -1;

    private static readonly ConcurrentDictionary<nuint, bool> s_blocks = new();

    /// <summary>
    /// Records the array <paramref name="box"/> answered an address of, if one is behind it. A pointer into native memory
    /// is registered too, a field of an element of a slice over it, and its block is not the collector's.
    /// </summary>
    internal static void Remember(object box)
    {
        if (RunOf(box) is not { } run)
            return;

        nuint first = AddressOf(run);

        lock (s_runs)
        {
            if (s_latest >= 0 && s_runs[s_latest] is { } latest && latest.First == first && latest.Run.TryGetTarget(out Array? same) && ReferenceEquals(same, run))
                return;

            s_latest = (s_latest + 1) % Capacity;

            if (s_latest == s_runs.Count)
                s_runs.Add(new Entry(run));
            else
                s_runs[s_latest].Run.SetTarget(run);

            Entry entry = s_runs[s_latest];
            (entry.First, entry.Last) = (first, first + (nuint)run.Length * StrideOf(run));
            AddBlocks(first, entry.Last - 1);
        }
    }

    /// <summary>Whether <paramref name="number"/> lies in the collector's heap, as far as the program's own addresses show.</summary>
    internal static bool InHeap(nuint number) => s_blocks.ContainsKey(number >> BlockShift);

    /// <summary>
    /// A box that holds still the array <paramref name="number"/> points into, naming the element it is in, or null.
    /// </summary>
    internal static object? Around(nuint number)
    {
        Array? run = null;
        nuint first = 0;

        lock (s_runs)
        {
            Entry? ending = null, inside = null;

            for (int i = 0; i < s_runs.Count && inside is null; i++)
            {
                Entry entry = s_runs[(s_latest - i + s_runs.Count) % s_runs.Count];

                if (entry.First <= number && number < entry.Last)
                    inside = entry;
                else if (number == entry.Last)
                    ending ??= entry;
            }

            if ((inside ?? ending) is { } found)
            {
                found.Run.TryGetTarget(out run);
                first = found.First;
            }
        }

        return (run is null ? null : HeldRun.At(run, first, number)) ?? ManagedPointerTokens.PinnedAround(number);
    }

    private static nuint StrideOf(Array run) => (nuint)RuntimeHelpers.SizeOf(run.GetType().GetElementType()!.TypeHandle);

    private static nuint AddressOf(Array run) => (nuint)(nint)Marshal.UnsafeAddrOfPinnedArrayElement(run, 0);

    // The array whose bytes the box names: an element's, a Go array's, or the slot of a variable.
    private static Array? RunOf(object box) =>
        box is IElementRun { RunBacking: { Length: > 0 } backing } ? backing :
        box is IHeldStorage storage && storage.TryHeldTarget(out object target, out _, out _, out _) && target is Array { Length: > 0 } held ? held : null;

    // A block is added once, and asked about without a lock.
    private static void AddBlocks(nuint first, nuint last)
    {
        for (nuint block = first >> BlockShift; block <= last >> BlockShift; block++)
        {
            if (!s_blocks.ContainsKey(block))
                s_blocks.TryAdd(block, true);
        }
    }

    /// <summary>An element of an array, which it holds still: what answers for a number no pointer of the program's names.</summary>
    internal sealed class HeldRun : IElementRun, INilPointer
    {
        private readonly PinnedBuffer m_pin;
        private readonly Array m_run;
        private readonly nint m_index;

        private HeldRun(PinnedBuffer pin, Array run, nint index) => (m_pin, m_run, m_index) = (pin, run, index);

        /// <summary>The element of <paramref name="run"/> that <paramref name="number"/> is in, or null where the array is no longer at <paramref name="first"/>.</summary>
        internal static HeldRun? At(Array run, nuint first, nuint number)
        {
            PinnedBuffer? pin = PinnedBuffer.PinOnly(run);

            if (pin is null || AddressOf(run) != first)
            {
                pin?.Dispose();
                return null;
            }

            return new HeldRun(pin, run, (nint)((number - first) / StrideOf(run)));
        }

        /// <summary>The same for the array <paramref name="box"/> names, which it holds still, or null where <paramref name="number"/> is outside it.</summary>
        internal static HeldRun? Of(object box, nuint number) =>
            RunOf(box) is { } run && AddressOf(run) is var first && first <= number && number <= first + (nuint)run.Length * StrideOf(run) ? At(run, first, number) : null;

        Array IElementRun.RunBacking => m_run;

        nint IElementRun.RunIndex => m_index;

        public bool IsNilPointer => false;

        public object ReferentObject => m_run;

        public nuint StableAddress()
        {
            nuint address = AddressOf(m_run) + (nuint)m_index * StrideOf(m_run);
            GC.KeepAlive(m_pin);
            return address;
        }
    }
}
