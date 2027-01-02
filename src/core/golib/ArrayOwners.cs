// ArrayOwners.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using static go.GoReflect;

namespace go.golib;

/// <summary>
/// Keeps an object alive for as long as the storage of an array in it is in use, as Go does.
/// </summary>
/// <remarks>
/// <para>
/// In Go a slice of an array field, or a pointer to one of its elements, is a pointer into the object, and keeps all of it. Here
/// an array field has storage of its own (a <c>T[]</c>), and a slice holds that and not the object around it. A program sees the
/// difference only by what tells it of the object's end: a finalizer, a cleanup or a weak pointer (J438). So each of these asks for
/// the tie when it is made: an entry from the storage to the object, which lives as long as the storage does. The entry holds
/// neither: an object and its arrays that nothing else holds die together.
/// </para>
/// <para>
/// A store into an array field or over the whole object goes into the storage that is there, so the tie outlasts it.
/// </para>
/// <para>
/// THE ELEMENTS OF ONE SLICE are one object in Go, and a cleanup can be put on each of them. The first registration ties the arrays
/// of the element it names and of the others up to <see cref="Share"/> arrays; each later one goes on where the last one stopped,
/// until all are tied. So the cost grows with the registrations and never with their number times the slice's length (J488). What
/// is left of a slice of more arrays than that, with fewer registrations, does not keep the slice.
/// </para>
/// <para>
/// AN OBJECT WHOSE ARRAYS NO PROGRAM CAN REACH is let off (<see cref="Exempt"/>): unique's canonical values, which are only ever handed out as
/// copies. There a tie can only do harm: a stack slot that still has the storage from a read inlined into the caller kept the value.
/// </para>
/// <para>
/// A PIN WOULD MAKE THE TIE HOLD THE OBJECT FOR EVER. <c>unsafe.Pointer(&amp;x.buf)</c> holds the storage still with a GC handle, which is a
/// root, for as long as the pointer lives, and the object keeps that pointer: a number made from it stays right while the object lives. So
/// the tie of such an array is loose (<see cref="Ties"/>), and is made fast again when the collector finds the object.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class ArrayOwners
{
    // The owner's Ties, which keeps the owner, or a LooseTie, which does not.
    private static readonly ConditionalWeakTable<Array, object> s_owners = new();

    private static readonly ConditionalWeakTable<object, Ties> s_ties = new();

    // How far the elements of a slice's storage are tied.
    private static readonly ConditionalWeakTable<Array, Progress> s_progress = new();

    private sealed class Progress
    {
        public int Next;
    }

    /// <summary>How many arrays one registration on an element ties of the slice's other elements.</summary>
    internal const int Share = 8192;

    private static readonly ConditionalWeakTable<object, object> s_exempt = new();

    private static readonly ConcurrentDictionary<Type, bool> s_holdsArrays = new();

    private static readonly ConcurrentDictionary<Type, GoFieldInfo[]> s_arrayFields = new();

    /// <summary>
    /// Ties the storage of every array in the object that <paramref name="pointer"/> points into to that object: a variable's box, or
    /// the storage of a slice or an array.
    /// </summary>
    public static void Tie(INilPointer pointer) => TieCounted(pointer);

    /// <summary>
    /// Says that no slice of an array in this variable, and no pointer into one, can be made outside the package that owns it. To be called ahead
    /// of the first weak pointer, cleanup or finalizer.
    /// </summary>
    public static void Exempt<T>(ж<T> pointer)
    {
        if (holdsArrays(typeof(T)))
            s_exempt.AddOrUpdate(pointer, s_exempt);
    }

    /// <summary>Whether <see cref="Exempt"/> was told of the variable that <paramref name="pointer"/> is the pointer to.</summary>
    internal static bool IsExempt(INilPointer pointer) => s_exempt.TryGetValue(pointer, out _);

    /// <summary>
    /// <see cref="Tie"/>, answering how many arrays it looked at, as each method below does: the share is counted in arrays, and so
    /// does the test (ArrayOwnersTests).
    /// </summary>
    internal static long TieCounted(INilPointer pointer)
    {
        if (IsExempt(pointer))
            return 0;

        object owner = pointer.ReferentObject;

        return owner is Array storage ? tiePlace(owner, pointer) + tieShare(storage) : tiePlace(owner, owner);
    }

    // By place and not by value: an array that has no storage yet (a field of a defined array type) gets it there, in the program's
    // own variable, through the gate that every other first use of it takes.
    private static long tiePlace(object owner, object place)
    {
        if (place is not IGoReflectBox { IsNilPointer: false } box || PointeeTypeOfValue(place) is not { } type || !holdsArrays(type))
            return 0;

        long visited = 0;

        if (KindOf(type) == GoReflect.Array)
        {
            object? array = box.ReadBoxSlotPublished();
            visited = tieArray(owner, array);

            if (array is IArray { Source: { } storage } elements and IGoReflectSequence sequence && holdsArrays(sequence.ReflectElementType))
            {
                Type element = sequence.ReflectElementType;
                bool rows = KindOf(element) == GoReflect.Array;
                int low = (int)elements.WindowLow;

                for (int i = 0; i < elements.Length; i++)
                {
                    // A row that has its storage needs no pointer of its own.
                    visited += rows && storage.GetValue(low + i) is IArray { Source: not null } row ? tieValue(owner, row, element) :
                        tiePlace(owner, sequence.ReflectElementAlias(i));
                }
            }

            return visited;
        }

        foreach (GoFieldInfo field in arrayFields(type))
        {
            visited += TryFieldAliasBox(place, field, out object? alias) ? tiePlace(owner, alias) :
                tieValue(owner, field.Read(box.ReadBoxSlot()!), field.Type);
        }

        return visited;
    }

    private static long tieValue(object owner, object? value, Type type)
    {
        if (value is null || !holdsArrays(type))
            return 0;

        if (KindOf(type) == GoReflect.Array)
            return tieArray(owner, value) + (value is IArray { Source: { } storage } ? tieElements(owner, storage) : 0);

        long visited = 0;

        foreach (GoFieldInfo field in arrayFields(type))
            visited += tieValue(owner, field.Read(value), field.Type);

        return visited;
    }

    // Ties the next share of a slice's elements to the slice's storage.
    private static long tieShare(Array storage)
    {
        if (storage.Rank != 1 || storage.GetType().GetElementType() is not { } element || !holdsArrays(element))
            return 0;

        Progress progress = s_progress.GetValue(storage, static _ => new Progress());

        if (Volatile.Read(ref progress.Next) >= storage.Length)
            return 0;

        lock (progress)
        {
            int next = progress.Next;
            long visited = 0;

            for (; next < storage.Length && visited < Share; next++)
                visited += tieValue(storage, storage.GetValue(next), element);

            Volatile.Write(ref progress.Next, next);
            return visited;
        }
    }

    private static long tieElements(object owner, Array storage)
    {
        if (storage.Rank != 1 || storage.GetType().GetElementType() is not { } element || !holdsArrays(element))
            return 0;

        long visited = 0;

        for (int i = 0; i < storage.Length; i++)
            visited += tieValue(owner, storage.GetValue(i), element);

        return visited;
    }

    // An array of length zero is left out: all of one element type share one storage, which lives as long as the process, and with
    // it would the object that was tied to it last. A slice of such an array names nothing in the object.
    private static long tieArray(object owner, object? array)
    {
        if (array is IArray { Source: { Length: > 0 } storage } elements && !ReferenceEquals(storage, owner) &&
            (ownerOf(storage) is not { } tied || !keeps(tied, owner) && !keeps(owner, tied)))
        {
            Ties ties = tiesFor(owner);
            s_owners.AddOrUpdate(storage, ties);

            if (s_ties.TryGetValue(storage, out Ties? inner))
                inner.Join(ties);

            // The tie is there before it is asked for a pin, and a pin is registered before it is asked for a tie (Pinned).
            if (!elements.ElementHoldsReferences)
                tiePins(storage, (int)elements.WindowLow);
        }

        return 1;
    }

    private static object? ownerOf(Array storage) => TiesOfStorage(storage)?.Owner;

    // Whether the one is the other, or is tied to it: the row of an array of arrays is tied to the array or to the object around it,
    // whichever a pointer named first, and stays so, since a weak pointer to the row is found by its tie.
    private static bool keeps(object? storage, object owner)
    {
        for (; storage is not null; storage = storage is Array array ? ownerOf(array) : null)
        {
            if (ReferenceEquals(storage, owner))
                return true;
        }

        return false;
    }

    private static Ties tiesFor(object owner)
    {
        if (s_ties.TryGetValue(owner, out Ties? ties))
            return ties;

        ties = s_ties.GetValue(owner, static o => new Ties(o));

        if (owner is Array storage && TiesOfStorage(storage) is { } outer)
            ties.Join(outer);

        return ties;
    }

    // The pins of the pointers to an array with this storage that have been made a number, and live.
    private static void tiePins(Array storage, int low) =>
        ManagedPointerTokens.ResolveWhere((nuint)Marshal.UnsafeAddrOfPinnedArrayElement(storage, low), box =>
        {
            if (box is IHeldPin { HeldPin: { Length: > 0 } pin } && ReferenceEquals(pin.PinnedTarget, storage))
                Pinned(storage, pin);

            return null;
        });

    /// <summary>A pointer to an array holds <paramref name="storage"/> still from now on: its tie, if it has one, becomes loose.</summary>
    internal static void Pinned(Array storage, PinnedBuffer pin)
    {
        TiesOfStorage(storage)?.Loosen(storage, pin);
    }

    /// <summary>The ties that the storage of an array in an object has one of; null where it has none. They are the same for its whole life.</summary>
    public static Ties? TiesOfStorage(Array storage) =>
        s_owners.TryGetValue(storage, out object? tie) ? tie as Ties ?? ((LooseTie)tie).Ties : null;

    /// <summary>The ties of the object that <paramref name="referent"/> is, or is the storage of an array of; null where there are none.</summary>
    public static Ties? TiesOf(object referent) =>
        referent is Array storage && TiesOfStorage(storage) is { } outer ? outer : s_ties.TryGetValue(referent, out Ties? ties) ? ties : null;

    // Does not keep the owner; finds it also between its death and its finalizers.
    private sealed class LooseTie(Ties ties)
    {
        private readonly WeakReference<Ties> m_ties = new(ties, trackResurrection: true);

        internal Ties? Ties => m_ties.TryGetTarget(out Ties? ties) ? ties : null;
    }

    // A pin that a tie is loose for. Its two weak handles are freed by hand (Free): a WeakReference has a finalizer, which can run
    // ahead of the pin's own when both died with the object, and then does not know the pin any more.
    private readonly struct LoosePin(PinnedBuffer pin)
    {
        private readonly GCHandle m_pin = GCHandle.Alloc(pin, GCHandleType.Weak);
        private readonly GCHandle m_remains = GCHandle.Alloc(pin, GCHandleType.WeakTrackResurrection);

        internal bool FreeIfGone()
        {
            if (m_remains.Target is not null)
                return false;

            Free();
            return true;
        }

        internal void Free()
        {
            m_pin.Free();
            m_remains.Free();
        }

        // A pointer that has only the array, `(*[4]byte)(x.buf[:])`, can outlive the object, and its pin with it.
        internal void ReleaseDead()
        {
            if (m_pin.Target is null)
                (m_remains.Target as PinnedBuffer)?.Dispose();
        }
    }

    /// <summary>
    /// The ties of one object, which lives as long as the object does.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The storage of an array of arrays is an owner too, of its rows, when a pointer to a row was there before one to the object around
    /// it. In Go they are one object with one life: the ties of the inner one join those of the outer one, which then hold all the state.
    /// </para>
    /// <para>
    /// While a tie is loose, a slice of the array does not keep the object, so the collector can find the object dead too early. That
    /// collection decides nothing: the pins that died with the object end, the ties become fast, and all that waits for the object's
    /// end waits for the next collection, which finds the object dead only if no slice is left. The number that was made from the
    /// pointer is right until then, and after it, for an object that only a slice of its array keeps, it may not be.
    /// </para>
    /// </remarks>
    public sealed class Ties
    {
        internal readonly object Owner;

        // Guards the state of all: two can join.
        private static readonly object s_lock = new();

        // The ties that these joined, and how many more deaths these had then.
        private Ties? m_outer;
        private int m_offset;

        // The storage of the loose ties, each with what its tie is to be made fast to. There are pins and a mourner whenever there is
        // one of these.
        private Dictionary<Array, (Ties to, LooseTie tie)>? m_loose;
        private List<LoosePin>? m_pins;
        private List<(WeakPointee weak, object target)>? m_followers;
        private Mourner? m_mourner;
        private int m_deaths;
        private bool m_decidesLater;

        internal Ties(object owner) => Owner = owner;

        // How many pins the loose ties know, those of this object and of what joined it.
        internal int PinCount
        {
            get
            {
                lock (s_lock)
                    return outermost().ties.m_pins?.Count ?? 0;
            }
        }

        private (Ties ties, int offset) outermost()
        {
            Ties ties = this;
            int offset = 0;

            for (; ties.m_outer is { } outer; ties = outer)
                offset += ties.m_offset;

            return (ties, offset);
        }

        internal void Join(Ties other)
        {
            lock (s_lock)
            {
                Ties outer = other.outermost().ties;

                if (m_outer is not null || ReferenceEquals(outer, this))
                    return;

                (m_outer, m_offset) = (outer, m_deaths - outer.m_deaths);

                if (m_loose is not null)
                {
                    foreach ((Array storage, (Ties, LooseTie) tie) in m_loose)
                        (outer.m_loose ??= new(ReferenceEqualityComparer.Instance))[storage] = tie;

                    (outer.m_pins ??= []).AddRange(m_pins!);
                    outer.m_mourner ??= new Mourner(outer);
                }

                if (m_followers is not null)
                    (outer.m_followers ??= []).AddRange(m_followers);

                (m_loose, m_pins, m_followers) = (null, null, null);
            }
        }

        // Dies with the object, and asks about that death if nobody else does.
        private sealed class Mourner(Ties ties)
        {
            private int m_deaths = ties.m_deaths;

            ~Mourner()
            {
                ties.DecidesLater(ref m_deaths);

                lock (s_lock)
                    ties.m_mourner = ties.m_loose is null ? null : new Mourner(ties);
            }
        }

        internal void Loosen(Array storage, PinnedBuffer pin)
        {
            lock (s_lock)
                outermost().ties.loosen(storage, this, pin);
        }

        private void loosen(Array storage, Ties to, PinnedBuffer pin)
        {
            m_pins ??= [];

            // Before it grows: the list is no longer than twice the pins that live.
            if (m_pins.Count == m_pins.Capacity)
                m_pins.RemoveAll(static held => held.FreeIfGone());

            m_pins.Add(new LoosePin(pin));

            m_loose ??= new(ReferenceEqualityComparer.Instance);

            if (!m_loose.ContainsKey(storage))
            {
                LooseTie tie = new(to);
                m_loose.Add(storage, (to, tie));
                s_owners.AddOrUpdate(storage, tie);
            }

            m_mourner ??= new Mourner(this);
        }

        /// <summary>
        /// Asked about an object that the collector found dead: whether a tie was loose, so that the next death decides. Each asker has a
        /// <paramref name="seen"/> of its own, which starts as <see cref="Deaths"/>. Only the first to ask about a death decides it: the
        /// program may have the object again when the others ask.
        /// </summary>
        public bool DecidesLater(ref int seen)
        {
            lock (s_lock)
            {
                (Ties ties, int offset) = outermost();

                if (seen - offset == ties.m_deaths)
                    ties.decide();

                seen = ties.m_deaths + offset;
                return ties.m_decidesLater;
            }
        }

        private void decide()
        {
            m_deaths++;
            m_decidesLater = m_loose is not null;

            if (m_decidesLater)
                settle();
            else
                end();
        }

        // A weak pointer stays nil when a finalizer brings the object back.
        private void end()
        {
            foreach ((WeakPointee weak, _) in m_followers ?? [])
                weak.End();

            m_followers = null;
        }

        private void settle()
        {
            // The pins first. Their own finalizers may come late, when a pointer that a WeakPointee gave has been made a number again.
            foreach (LoosePin pin in m_pins!)
            {
                pin.ReleaseDead();
                pin.Free();
            }

            foreach ((Array storage, (Ties ties, LooseTie loose)) in m_loose!)
            {
                // Unless the storage is another object's since.
                if (s_owners.TryGetValue(storage, out object? tie) && ReferenceEquals(tie, loose))
                    s_owners.AddOrUpdate(storage, ties);
            }

            (m_pins, m_loose) = (null, null);

            foreach ((WeakPointee weak, object target) in m_followers ?? [])
                weak.Refer(target, this);
        }

        /// <summary>How many times the collector found the object dead, as far as anyone asked.</summary>
        public int Deaths
        {
            get
            {
                lock (s_lock)
                {
                    (Ties ties, int offset) = outermost();
                    return ties.m_deaths + offset;
                }
            }
        }

        internal void Follow(WeakPointee weak, object target)
        {
            lock (s_lock)
                (outermost().ties.m_followers ??= []).Add((weak, target));
        }
    }

    /// <summary>
    /// A weak reference to what lives as long as an object: clear from the object's death on, before its finalizers, and not cleared by a
    /// death that decides nothing (<see cref="Ties"/>).
    /// </summary>
    public sealed class WeakPointee
    {
        // Made anew and not set anew: a weak reference that died with its target has been finalized, and takes no target again.
        private sealed class Reference(object target, Ties? ties)
        {
            internal readonly WeakReference<object> Target = new(target, trackResurrection: false);
            internal volatile WeakReference<Ties>? Ties = ties is null ? null : new WeakReference<Ties>(ties, trackResurrection: true);
            internal readonly int Deaths = ties?.Deaths ?? 0;
        }

        private volatile Reference m_reference;

        /// <summary>Refers to <paramref name="target"/>, which lives as long as the object of <paramref name="ties"/> where there are any.</summary>
        public WeakPointee(object target, Ties? ties) => m_reference = new Reference(target, ties);

        internal void Refer(object target, Ties ties) => m_reference = new Reference(target, ties);

        internal void End() => m_reference.Ties = null;

        /// <summary>To be called once for a reference that is kept, and not for one that lost a race.</summary>
        public void Follow(object target)
        {
            if (m_reference.Ties is { } weak && weak.TryGetTarget(out Ties? ties))
                ties.Follow(this, target);
        }

        /// <summary>What it refers to, or null.</summary>
        public object? Target
        {
            get
            {
                while (true)
                {
                    Reference reference = m_reference;

                    if (reference.Target.TryGetTarget(out object? target))
                        return target;

                    if (reference.Ties is not { } weak || !weak.TryGetTarget(out Ties? ties))
                        return null;

                    int deaths = reference.Deaths;

                    // Again with the new one, which can have died too by now.
                    if (!ties.DecidesLater(ref deaths) || ReferenceEquals(reference, m_reference))
                        return null;
                }
            }
        }
    }

    private static GoFieldInfo[] arrayFields(Type type) =>
        s_arrayFields.GetOrAdd(type, static t => System.Array.FindAll(GoFields(t), field => !field.IsInlineArray && !field.IsAlignmentCarrier && holdsArrays(field.Type)));

    // Whether a value of the type has an array in it that has storage of its own: a type without one costs a look in a table.
    private static bool holdsArrays(Type type) => s_holdsArrays.GetOrAdd(type, static t => KindOf(t) switch
    {
        GoReflect.Array => InlineArrayLength(t) == 0,
        GoReflect.Struct => t.IsValueType && arrayFields(t).Length > 0,
        _ => false
    });
}
