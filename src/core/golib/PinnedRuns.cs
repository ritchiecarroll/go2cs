// PinnedRuns.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;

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
/// the last 256 taken, held weakly with the addresses it had. One of <see cref="BufferSize"/> bytes or more that is alive when
/// its turn is over is kept beside them, up to 4,096: a buffer the system filled with pointers into itself, whose address the
/// program took once and whose words it reads long after.
/// </para>
/// <para>
/// The array answers for the number while it is alive and has not moved, and the box that answers holds it still from then
/// on. As in the registry, the array taken last owns an address that two arrays had in turn. An array older than these
/// is found through the registry while a pointer to it is alive.
/// </para>
/// </remarks>
internal static class PinnedRuns
{
    private const int Capacity = 256;
    private const int BufferCapacity = 4096;
    private const int BufferSize = 64;
    private const int BlockShift = 22;

    // One of the last arrays taken. It is written again for a later array, under the lock: a converted C library takes the address
    // of a new variable at every other call, and a WeakReference costs a handle of the collector's and a finalizer.
    private sealed class Slot
    {
        private readonly WeakReference<Array> m_run = new(null!);
        private readonly WeakReference<object> m_source = new(null!);
        private Func<Array, nint, object>? m_element;

        internal nuint First; // the address of element 0
        internal nuint Last;  // one past the last byte

        internal bool IsOf(Array run, nuint address) =>
            First == address && m_run.TryGetTarget(out Array? same) && ReferenceEquals(same, run) && (m_element is not null || m_source.TryGetTarget(out _));

        internal void Set(Array run, nuint first, object source, Func<Array, nint, object>? element)
        {
            m_run.SetTarget(run);
            m_source.SetTarget(source);
            (First, Last, m_element) = (first, first + (nuint)run.Length * StrideOf(run), element);
        }

        internal bool TryRun([NotNullWhen(true)] out Array? run) => m_run.TryGetTarget(out run);

        /// <summary>Whether the array is alive and large enough to hold a pointer into itself beside what it points at.</summary>
        internal bool IsBuffer => Last - First >= BufferSize && m_run.TryGetTarget(out _);

        /// <summary>Whether the array is alive, at the address it had.</summary>
        internal bool IsThere => m_run.TryGetTarget(out Array? run) && AddressOf(run) == First;

        /// <summary>The array's generation, or -1 where it is gone or has moved.</summary>
        internal int Age => m_run.TryGetTarget(out Array? run) && AddressOf(run) == First ? GC.GetGeneration(run) : -1;

        /// <summary>Whether both had one array at one address.</summary>
        internal bool IsSameAs(Slot other) => First == other.First && Last == other.Last && other.m_run.TryGetTarget(out Array? run) && IsOf(run, First);

        /// <summary>The array as it was taken, which outlives the slot, or null where it is gone.</summary>
        internal Entry? Kept() =>
            m_run.TryGetTarget(out Array? run) ? new Entry(run, First, m_source.TryGetTarget(out object? source) ? source : null, m_element) : null;
    }

    private sealed class Entry(Array run, nuint first, object? source, Func<Array, nint, object>? element, PinnedBuffer? lasting = null)
    {
        // The hold on the array of a package variable, which Go never moves nor frees, and the box that answers for it.
        private readonly PinnedBuffer? m_lasting = lasting;
        private object? m_answer;

        internal readonly WeakReference<Array> Run = new(run);
        internal readonly nuint First = first; // the address of element 0
        internal readonly nuint Last = first + (nuint)run.Length * StrideOf(run); // one past the last byte

        // The box a pointer computed from an address in the array is derived from: the variable's own box, or an element's.
        private readonly WeakReference<object> m_source = new(source!);

        /// <summary>Whether the array is held still for as long as the program runs.</summary>
        internal bool IsLasting => m_lasting is not null;

        // Whether that box holds the array where it was, which it does from then on for as long as it lives. Written after the
        // box and read before it.
        private bool m_held;

        // Whether a pointer at a number in the array keeps that box itself and asks it for no extent (Named).
        private bool m_named;

        /// <summary>The box, where it is <see cref="Name"/>d and alive.</summary>
        internal object? NamedSource() => Volatile.Read(ref m_named) && m_source.TryGetTarget(out object? kept) ? kept : null;

        internal void Name(object source)
        {
            if (m_source.TryGetTarget(out object? kept) && ReferenceEquals(kept, source))
                Volatile.Write(ref m_named, true);
        }

        internal bool Holds(nuint number) => First <= number && number < Last;

        /// <summary>Whether this entry still answers for <paramref name="run"/>, at <paramref name="address"/>.</summary>
        internal bool IsOf(Array run, nuint address) =>
            First == address && Run.TryGetTarget(out Array? same) && ReferenceEquals(same, run) && (element is not null || m_source.TryGetTarget(out _));

        /// <summary>A box that holds the array still at the address it had, or null where the array is gone or has moved.</summary>
        internal object? Source()
        {
            bool held = Volatile.Read(ref m_held);

            if (m_source.TryGetTarget(out object? kept) && (held || IsHeldHere(kept)))
            {
                if (!held)
                    Volatile.Write(ref m_held, true);

                return kept;
            }

            if (element is null || !Run.TryGetTarget(out Array? run))
                return null;

            // The box pins the array when it is asked for its address, and the array is where it was from then on, or is not.
            object made = element(run, 0);

            if (!IsHeldHere(made))
                return null;

            Volatile.Write(ref m_named, false);
            m_source.SetTarget(made);

            if (m_lasting is not null)
                m_answer = made;

            Volatile.Write(ref m_held, true);
            return made;
        }

        // A box holds its storage still from the first time its address is asked for. A hold on a number field of an element that
        // holds references (FieldHold) has the array still from the start, and names it by the object's own address.
        private bool IsHeldHere(object box) =>
            box is FieldHold hold ? hold.TryHeldTarget(out object target, out _, out _) && Run.TryGetTarget(out Array? run) && ReferenceEquals(target, run) && AddressOf(run) == First :
            box is IHeldStorage held && (held.TryHeldTarget(out _, out nuint origin, out _) ||
            ((IGoReflectBox)box).NativeArgumentAddress() != 0 && held.TryHeldTarget(out _, out origin, out _)) && origin == First;
    }

    // In the order they were taken, the oldest overwritten first.
    private static readonly List<Slot> s_runs = new(Capacity);
    private static int s_latest = -1;

    // The buffers that left that list alive, in no order, and by the hash of the address the place of the last one there.
    private static readonly List<Slot> s_buffers = [];
    private static int s_latestBuffer = -1;
    private static readonly short[] s_bufferPlaces = new short[BufferCapacity];

    // The last holds on fields, held weakly.
    private static readonly WeakReference<FieldHold>?[] s_holds = new WeakReference<FieldHold>?[64];
    private static int s_latestHold = -1;

    // The arrays of package variables, in the order of their addresses, each held still for good from the first time an address
    // in it was taken: its number is right for as long as the program runs, as Go's is.
    private static readonly List<Entry> s_lasting = [];

    // The entry found last for a page of 4 KB, so that a program that computes one address after another in an array finds it at
    // once, and for a line of 64 bytes, so that one that reads many small tables in turn does (modernc's sqlite).
    private const int PageCount = 256, PageShift = 12;
    private const int LineCount = 4096, LineShift = 6;
    private static readonly Entry?[] s_pages = new Entry?[PageCount];
    private static readonly Entry?[] s_lines = new Entry?[LineCount];

    // A bit for each 4 MB block of a 48 bit address space, in leaves made when first needed: a program that keeps its data in
    // C memory asks at every pointer it makes from a number, and that memory can lie between two blocks of the collector's.
    private const int LeafShift = 14;
    private static readonly ulong[]?[] s_blocks = new ulong[]?[1 << 48 - BlockShift - LeafShift];

    /// <summary>
    /// Records the array <paramref name="box"/> answered an address of, if one is behind it. A pointer into native memory
    /// is registered too, a field of an element of a slice over it, and its block is not the collector's.
    /// </summary>
    internal static void Remember(object box)
    {
        if (RunOf(box) is not { } run)
            return;

        nuint first = AddressOf(run);

        // The line holds the array where a number in it was asked for before, as in a loop over a table.
        if (LineOf(first) is { } line && line.IsOf(run, first))
            return;

        bool lasts = (box as IRunElements)?.IsOfPackageVariable is true;

        lock (s_runs)
        {
            if (lasts && Lasting(run, box) is { } held)
            {
                LineOf(first) = held;
                return;
            }

            if (s_latest >= 0 && s_runs[s_latest].IsOf(run, first))
                return;

            s_latest = (s_latest + 1) % Capacity;

            if (s_latest == s_runs.Count)
                s_runs.Add(new Slot());
            else if (s_runs[s_latest].IsBuffer)
                s_runs[s_latest] = KeepBuffer(s_runs[s_latest]);

            Slot slot = s_runs[s_latest];

            slot.Set(run, first, SourceFor(box, run), (box as IRunElements)?.ElementsOf(run));
            AddBlocks(first, slot.Last - 1);
        }
    }

    // Keeps the slot among the buffers and answers one to write over: the oldest there, a new one, or the slot itself where the
    // same array is kept already. Under the lock.
    private static Slot KeepBuffer(Slot slot)
    {
        ref short place = ref s_bufferPlaces[(int)((slot.First >> 4) * 0x9E3779B1u >> 12) & BufferCapacity - 1];

        if (place < s_buffers.Count && s_buffers[place].IsSameAs(slot))
            return slot;

        if (s_buffers.Count < BufferCapacity)
        {
            place = (short)s_buffers.Count;
            s_buffers.Add(slot);
            return new Slot();
        }

        // The youngest of the next few, or the first that is gone, so that a buffer in use outlasts many that are not.
        int youngest = 0, age = int.MaxValue;

        for (int i = 0; i < 16 && age > 0; i++)
        {
            s_latestBuffer = (s_latestBuffer + 1) % BufferCapacity;

            if (s_buffers[s_latestBuffer].Age is var next && next < age)
                (youngest, age) = (s_latestBuffer, next);
        }

        Slot gone = s_buffers[youngest];
        s_buffers[youngest] = slot;
        place = (short)youngest;
        return gone;
    }

    /// <summary>
    /// The address of the array <paramref name="element"/> is in, which is held still from here on for as long as the program runs:
    /// the bytes of a string in a package variable, whose number a program takes once and reads from ever after.
    /// </summary>
    internal static nuint HoldForGood(ж<byte> element)
    {
        Array run = RunOf(element)!;
        nuint first = AddressOf(run);

        if (LineOf(first) is { IsLasting: true } line && line.IsOf(run, first))
            return first;

        lock (s_runs)
            return (LineOf(first) = Lasting(run, element))?.First ?? throw new InvalidOperationException("the bytes of a string cannot be held still");
    }

    /// <summary>Whether <paramref name="number"/> is in, or at the end of, an array that is held still for as long as the program runs.</summary>
    internal static bool IsHeldForGood(nuint number)
    {
        if (!InHeap(number))
            return false;

        lock (s_runs)
            return LastingAt(number) is not null;
    }

    // The entry of a package variable's array, made the first time, or null where the array cannot be held. Under the lock.
    private static Entry? Lasting(Array run, object box)
    {
        nuint first = AddressOf(run);
        int place = LastingBefore(first);

        if (place >= 0 && s_lasting[place].IsOf(run, first))
            return s_lasting[place];

        if (PinnedBuffer.PinOnly(run) is not { } pin)
            return null;

        // Held from here on, wherever it was when it was asked above.
        first = AddressOf(run);
        Entry entry = new(run, first, SourceFor(box, run), (box as IRunElements)?.ElementsOf(run), pin);
        s_lasting.Insert(LastingBefore(first) + 1, entry);
        AddBlocks(first, entry.Last - 1);
        return entry;
    }

    // The one of them the number is in or at the end of, or null. Under the lock.
    private static Entry? LastingAt(nuint number) =>
        LastingBefore(number) is >= 0 and int place && s_lasting[place] is var entry && number <= entry.Last ? entry : null;

    // The last of them that starts at or before the number, or -1. Under the lock.
    private static int LastingBefore(nuint number)
    {
        int low = 0, high = s_lasting.Count;

        while (low < high)
        {
            int middle = (low + high) / 2;

            if (s_lasting[middle].First <= number)
                low = middle + 1;
            else
                high = middle;
        }

        return low - 1;
    }

    // The variable's own box where the array is a variable's storage, which lives as long as the variable does. Any other box
    // answers while it lives, and an element's is made again after that.
    private static object SourceFor(object box, Array run) =>
        box is INilPointer { ReferentObject: INilPointer variable } && ReferenceEquals(variable.PinnableStorage, run) ? variable : box;

    private static ref Entry? PageOf(nuint number) => ref s_pages[(int)(number >> PageShift) & PageCount - 1];

    private static ref Entry? LineOf(nuint number) => ref s_lines[(int)(number >> LineShift) & LineCount - 1];

    /// <summary>
    /// The box a pointer at <paramref name="number"/>, a number the program computed, is derived from: one that holds still the
    /// Go memory the number is in. Null for a number that is not in the collector's heap, as far as the program's own addresses
    /// show.
    /// </summary>
    /// <param name="number">The number.</param>
    /// <param name="past">
    /// The addresses of that memory where the number is at its end: a pointer in Go, and in a struct the next field's, but what
    /// is there in the heap is no memory of the program's. Null for a number in the memory.
    /// </param>
    /// <exception cref="PanicException">The number is in the heap and nothing the program took an address of is there now.</exception>
    internal static object? SourceOf(nuint number, out NativeExtent? past)
    {
        past = null;
        return InHeap(number) ? SourceInRange(number, refuse: true, out past) : null;
    }

    /// <summary>
    /// The same answer at once, for a number the program computed: the box that holds still the array the last number in the same
    /// 64 bytes was in, where <see cref="Named"/> noted it.
    /// </summary>
    internal static object? NamedAt(nuint number) => LineOf(number) is { } line && line.Holds(number) ? line.NamedSource() : null;

    /// <summary>
    /// Notes that a pointer at a computed <paramref name="number"/> keeps <paramref name="source"/>, which holds still the array the
    /// number is in, and that nothing more is asked of it: it is what a derived pointer keeps, and it answers no extent.
    /// </summary>
    internal static void Named(nuint number, object source)
    {
        if (LineOf(number) is { } line && line.Holds(number) && ReferenceEquals(NativeDerivation.Kept(source), source) && NativeDerivation.ExtentOf(source) is null)
            line.Name(source);
    }

    /// <summary>
    /// A pointer at <paramref name="number"/> that keeps what it is derived from, for the identity of an <c>unsafe.Pointer</c> that
    /// is a computed number, or null where nothing answers for it.
    /// </summary>
    internal static object? PlaceOf(nuint number) =>
        InHeap(number) && SourceInRange(number, refuse: false, out _) is { } source ? new NativeBox<byte>(number, retainedSource: source) : null;

    private static object? SourceInRange(nuint number, bool refuse, out NativeExtent? past)
    {
        past = null;

        if (LineOf(number) is { } line && line.Holds(number) && line.Source() is { } known)
            return known;

        if (PageOf(number) is { } page && page.Holds(number) && page.Source() is { } near)
        {
            LineOf(number) = page;
            return near;
        }

        Entry? ending = null, inside = null;

        lock (s_runs)
        {
            Entry? lasting = LastingAt(number);

            if (lasting?.Holds(number) is true)
                inside = lasting;
            else if (Latest(number, out bool atEnd) is var found && atEnd)
                ending = found?.Kept() ?? lasting;
            else
                inside = found?.Kept();
        }

        if (inside?.Source() is { } source)
        {
            PageOf(number) = LineOf(number) = inside;
            return source;
        }

        if (HoldAt(number) is { } hold)
            return hold;

        // An array older than the last 256, found by a pointer that is alive and holds it still.
        if (ManagedPointerTokens.PinnedBoxAround(number) is { } box)
        {
            if (RunOf(box) is { } run && new Entry(run, AddressOf(run), SourceFor(box, run), (box as IRunElements)?.ElementsOf(run)) is var older && older.Holds(number))
                PageOf(number) = LineOf(number) = older;

            if (TryExtent(box, out nuint first, out nuint last) && number == last)
                past = new NativeExtent(first, last);

            return box;
        }

        if (ending?.Source() is { } before)
        {
            past = new NativeExtent(ending.First, ending.Last);
            return before;
        }

        // One a slice or a string header gave, or computed from it.
        return HeaderNumberHold.Around(number, out _, out _, out _) ?? (refuse ? throw RuntimeErrorPanic.NumberInsideTheHeap(number) : null);
    }

    /// <summary>
    /// Notes the hold on a number field of a struct that holds references, which slices over the field keep: the struct is in
    /// no array, or its array cannot be pinned, so its box does not answer for a number in the field.
    /// </summary>
    internal static void Remember(FieldHold hold)
    {
        lock (s_holds)
        {
            s_latestHold = (s_latestHold + 1) % s_holds.Length;

            if (s_holds[s_latestHold] is { } place)
                place.SetTarget(hold);
            else
                s_holds[s_latestHold] = new WeakReference<FieldHold>(hold);
        }
    }

    private static FieldHold? HoldAt(nuint number)
    {
        lock (s_holds)
        {
            foreach (WeakReference<FieldHold>? place in s_holds)
            {
                if (place is not null && place.TryGetTarget(out FieldHold? hold) && hold.HeldBytesFrom(number) != 0)
                    return hold;
            }
        }

        return null;
    }

    // The array taken last that the number is in, or, where it is in none, the one it is at the end of. Under the lock.
    private static Slot? Latest(nuint number, out bool atEnd)
    {
        Slot? ending = null;
        atEnd = false;

        for (int i = 0; i < s_runs.Count; i++)
        {
            Slot slot = s_runs[(s_latest - i + s_runs.Count) % s_runs.Count];

            if (slot.First <= number && number < slot.Last)
                return slot;

            if (number == slot.Last)
                ending ??= slot;
        }

        foreach (Slot slot in s_buffers)
        {
            if (slot.First > number || number > slot.Last || !slot.IsThere)
                continue;

            if (number < slot.Last)
                return slot;

            ending ??= slot;
        }

        atEnd = true;
        return ending;
    }

    /// <summary>
    /// <see cref="Remember"/> for the number of a <paramref name="pointer"/> that is an address, where it was made from Go memory: a struct
    /// laid over a buffer, <c>raw := (*info)(unsafe.Pointer(&amp;buf[8]))</c>, and <c>uintptr(unsafe.Pointer(&amp;raw.Name))</c>.
    /// Its box holds the buffer still, and the registry has no record of it. C memory has nothing to remember.
    /// </summary>
    internal static void RememberSource(object pointer)
    {
        if (NativeDerivation.HeldSource(pointer) is { } held)
            Remember(held);

        GC.KeepAlive(pointer);
    }

    /// <summary>Whether <paramref name="number"/> lies in the collector's heap, as far as the program's own addresses show.</summary>
    internal static bool InHeap(nuint number)
    {
        nuint block = number >> BlockShift, leaf = block >> LeafShift;
        ulong[]?[] leaves = s_blocks;

        return leaf < (nuint)leaves.Length && Volatile.Read(ref leaves[(int)leaf]) is { } bits &&
               (Volatile.Read(ref bits[(int)(block >> 6) & bits.Length - 1]) >> (int)(block & 63) & 1) != 0;
    }

    /// <summary>
    /// A box that holds still the array <paramref name="number"/> points into, naming the element it is in, or null.
    /// </summary>
    internal static object? Around(nuint number)
    {
        Array? run = null;
        nuint first = 0;

        lock (s_runs)
        {
            Entry? lasting = LastingAt(number);

            if (lasting?.Holds(number) is not true && Latest(number, out _) is { } found && found.TryRun(out run))
                first = found.First;
            else if (lasting is not null && lasting.Run.TryGetTarget(out run))
                first = lasting.First;
        }

        return (run is null ? null : HeldRun.At(run, first, number)) ?? ManagedPointerTokens.PinnedAround(number);
    }

    private static nuint StrideOf(Array run) => (nuint)RuntimeHelpers.SizeOf(run.GetType().GetElementType()!.TypeHandle);

    private static nuint AddressOf(Array run) => (nuint)(nint)Marshal.UnsafeAddrOfPinnedArrayElement(run, 0);

    // The array whose bytes the box names: an element's, a Go array's, or the slot of a variable.
    private static Array? RunOf(object box) =>
        // A pointer to a row, `&m[1]` of a [][3]int16, is an element of the rows' storage, and its number is the row's own.
        box is IArrayPointer { ArrayStorage: { Length: > 0 } elements } ? elements :
        box is IElementRun { RunBacking: { Length: > 0 } backing } ? backing :
        box is IHeldStorage storage && storage.TryHeldTarget(out object target, out _, out _) && target is Array { Length: > 0 } held ? held :
        box is INilPointer { PinnableStorage: Array { Length: > 0 } storageOf } ? storageOf : null;

    /// <summary>The addresses of the array <paramref name="box"/> names, the second one past its last byte, or false where it names none.</summary>
    internal static bool TryExtent(object box, out nuint first, out nuint last)
    {
        (first, last) = (0, 0);

        if (RunOf(box) is not { } run)
            return false;

        first = AddressOf(run);
        last = first + (nuint)run.Length * StrideOf(run);
        return true;
    }

    // Under the lock; asked about without one.
    private static void AddBlocks(nuint first, nuint last)
    {
        for (nuint block = first >> BlockShift; block <= last >> BlockShift; block++)
        {
            ulong[] bits = s_blocks[(int)(block >> LeafShift)] ??= new ulong[1 << LeafShift - 6];
            ref ulong word = ref bits[(int)(block >> 6) & bits.Length - 1];
            Volatile.Write(ref word, word | 1UL << (int)(block & 63));
        }

        // A number outside every such block is told by two compares (ManagedPointerTokens.IsNeverRegistered).
        ManagedPointerTokens.CoverAddress(first >> BlockShift << BlockShift);
        ManagedPointerTokens.CoverAddress(((last >> BlockShift) + 1 << BlockShift) - 1);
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
