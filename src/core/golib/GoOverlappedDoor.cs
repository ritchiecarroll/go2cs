// GoOverlappedDoor.cs - Gbtc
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

namespace go.golib;

/// <summary>
/// The door a Windows OVERLAPPED takes when Go code hands it to the kernel through a generated
/// system-call wrapper and owns the completion port itself: the program creates the port, submits
/// with an <c>*Overlapped</c> argument, and dequeues the same address with GetQueuedCompletionStatus.
/// </summary>
/// <remarks>
/// <para>
/// WHY A DOOR, AND WHY IN GOLIB. Go's heap does not move, so Go hands the kernel the address of an
/// OVERLAPPED inside its own struct and gets the same address back at the dequeue, where
/// <c>(*T)(unsafe.Pointer(ov))</c> recovers the struct (github.com/fsnotify/fsnotify's Windows backend,
/// github.com/Microsoft/go-winio). Here that struct usually holds managed references, so the CLR lays
/// it out its own way and moves it: the kernel's status write lands wherever the struct WAS
/// (WindowsIocpAsyncBufferLifetime), and the dequeued address cannot be read back as the struct
/// (WindowsIocpContainerOf). The door gives the kernel a NATIVE copy of the OVERLAPPED instead, keeps
/// the call's other pointer arguments held while the I/O is in flight, and at the dequeue turns that
/// copy's address back into the Go pointer it stands for. Converted wrappers in <c>syscall</c>,
/// <c>golang.org/x/sys/windows</c> and any mkwinsyscall-generated package reach it, so it lives in the
/// one assembly they all see. It is Windows-specific by name, unlike <see cref="GoAsyncIO"/>, which the
/// std poller uses and which stays platform-neutral; the poller's own records never come here.
/// Design and its three reads: docs/phase4/inbox, H rev 1-3, P3's reads 1-3 (2026-12-16).
/// </para>
/// <para>
/// A RECORD per OVERLAPPED, found by the pointer's own equality (two mints of <c>&amp;w.ov</c> are one
/// record; <c>&amp;ops[0].ov</c> and <c>&amp;ops[1].ov</c> are two). Records live in a
/// <see cref="ConditionalWeakTable{TKey,TValue}"/> keyed on the pointer's ROOT allocation, so a record
/// lives exactly as long as the Go value holding its OVERLAPPED: the table is an ephemeron, and a record
/// that refers to its own root does not keep it alive. An OVERLAPPED Go code drops while the kernel
/// still holds it is a bug in Go as well (Go's collector frees it too); the door is no less safe.
/// </para>
/// <para>
/// THE COUNT. A record counts the submissions whose completion will reach a dequeue or a harvest, and
/// holds the submissions' other pointer arguments until it returns to zero. A pending submission counts
/// one, and so does a success that QUEUED the operation (ReadDirectoryChangesW returns nonzero when its
/// read is queued, with STATUS_PENDING in the status word). A synchronous success counts one only when Windows will queue a packet for it (the handle is on
/// a port, FILE_SKIP_COMPLETION_PORT_ON_SUCCESS is not set, and hEvent's low bit is clear), learned from
/// the CreateIoCompletionPort and SetFileCompletionNotificationModes wrappers, which report here. A
/// failure that queued nothing counts none. A dequeue or a completed harvest takes one; the count never
/// goes below zero, because a program may both dequeue and harvest one operation (go-winio).
/// </para>
/// <para>
/// THE BLOCK. Each record owns one native OVERLAPPED for its whole life, reused by every submission, so
/// its address is the operation's kernel identity across CancelIoEx and GetOverlappedResult. The block
/// is freed when its record is collected, unless packets are still owed to it: then the block is PARKED
/// (32 bytes, nothing else retained) until those packets are dequeued, and each such dequeue answers nil
/// for the overlapped, because the Go value it stood for is gone (fsnotify's Remove; docs/Limitations.md).
/// A freed block is quarantined for the next 64 frees rather than returned to the allocator, so a packet
/// the count did not see finds a tombstone that answers nil, never a newer record at the same address.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoOverlappedDoor
{
    // Win32's ERROR_IO_PENDING and ERROR_IO_INCOMPLETE, and NTSTATUS STATUS_PENDING.
    private const int ErrorIoPending = 997;
    private const int ErrorIoIncomplete = 996;
    private const uint StatusPending = 0x103;

    // What Internal holds in a block between the copy-in and the call: no NTSTATUS has bits above 31.
    private static readonly nuint Sentinel = nuint.MaxValue;

    // Win32 handle state the door has observed: on a completion port, and skipping the packet on success.
    private const byte OnPort = 1;
    private const byte SkipOnSuccess = 2;

    private static readonly object s_gate = new();
    private static readonly ConditionalWeakTable<object, List<Record>> s_roots = new();
    private static readonly Dictionary<nuint, BlockState> s_byAddress = new();
    private static readonly ConcurrentDictionary<nuint, byte> s_handles = new();

    // Freed blocks are quarantined, not returned to the allocator, for the next QuarantineSize frees: a
    // packet still owed to one (an operation the count did not see) then finds a tombstone that answers
    // nil, never a new record that took the same address. 32 bytes each.
    private const int QuarantineSize = 64;
    private static readonly Queue<nuint> s_quarantine = new();
    private static readonly HashSet<nuint> s_tombstones = [];
    private static int s_used;

    [ThreadStatic] private static int t_lastError;
    [ThreadStatic] private static Ticket? t_ticket;

    // A ticket is written and consumed within one funnel statement; one a fault left behind would hold its record and
    // retains until this thread's next submit, so a pooled thread drops it before its next goroutine.
    private static readonly bool s_ticketReset = GoroutineThreadState.Register(static () => t_ticket = null);

    /// <summary>Records the last-error value of the system call that just returned on this thread.</summary>
    /// <remarks>Set by the Windows funnel (syscall's <c>syscalln</c>) for every call, read by the reports below.</remarks>
    public static void NoteFunnelError(int lastError) => t_lastError = lastError;

    /// <summary>True once any OVERLAPPED has taken the door in this process.</summary>
    public static bool Used => Volatile.Read(ref s_used) != 0;

    // ---- the submit -----------------------------------------------------------------------------

    /// <summary>
    /// Gives the kernel the native OVERLAPPED that stands for <paramref name="overlapped"/>, and holds
    /// <paramref name="retains"/> while the submission is in flight.
    /// </summary>
    /// <param name="overlapped">The wrapper's <c>*Overlapped</c> argument.</param>
    /// <param name="handle">The handle the I/O is submitted on (0 when the wrapper has none).</param>
    /// <param name="completionRoutine">The wrapper's completion-routine argument, or 0.</param>
    /// <param name="retains">The call's other pointer arguments.</param>
    /// <returns>The address to pass: the record's block, 0 for nil, or a native pointer's own address.</returns>
    /// <remarks>Must be followed, after the call, by <see cref="Submitted"/> on the same thread.</remarks>
    public static unsafe uintptr Submit<K>(ж<K>? overlapped, uintptr handle, uintptr completionRoutine, params object?[] retains)
    {
        t_ticket = null;

        if (overlapped is null || overlapped.IsNilPointer)
            return 0;

        if (overlapped.IsNative)
            return (uintptr)overlapped.NativeAddress;

        if ((nuint)completionRoutine != 0)
            throw new InvalidOperationException(
                "golib: an OVERLAPPED submitted with a completion routine: the routine runs with no dequeue the door can see, so the native copy could never be released (docs/Limitations.md, user-owned IOCP)");

        if (GoAsyncIO.TryGetOperationState(overlapped, out _))
            throw new InvalidOperationException(
                "golib: an OVERLAPPED the std poller owns was handed to a user wrapper: one control block cannot have two owners (docs/Limitations.md, user-owned IOCP)");

        lock (s_gate)
        {
            Record record = RecordFor(overlapped, () => new Record<K>(overlapped))!;

            if (record.State.Count > 0 && record.Handle != (nuint)handle)
                throw new InvalidOperationException(
                    "golib: an OVERLAPPED still in flight on one handle was submitted on another (docs/Limitations.md, user-owned IOCP)");

            record.Handle = (nuint)handle;
            record.CopyIn(full: record.State.Count == 0);
            t_ticket = new Ticket(record, record.State.Count, retains, token: false);

            return (uintptr)record.State.Address;
        }
    }

    /// <summary>
    /// The PostQueuedCompletionStatus form of <see cref="Submit"/>: the OVERLAPPED is a token, no I/O
    /// writes it, and every successful post queues one packet.
    /// </summary>
    public static uintptr Post<K>(ж<K>? overlapped)
    {
        t_ticket = null;

        if (overlapped is null || overlapped.IsNilPointer)
            return 0;

        if (overlapped.IsNative)
            return (uintptr)overlapped.NativeAddress;

        lock (s_gate)
        {
            Record record = RecordFor(overlapped, () => new Record<K>(overlapped))!;

            if (record.State.Count == 0)
                record.CopyIn(full: true);

            t_ticket = new Ticket(record, record.State.Count, [], token: true);

            return (uintptr)record.State.Address;
        }
    }

    /// <summary>
    /// Reports how the submission <see cref="Submit"/> or <see cref="Post"/> just prepared went, from the
    /// call's last-error value and the block's status word.
    /// </summary>
    public static unsafe void Submitted(object? overlapped)
    {
        Ticket? ticket = t_ticket;
        t_ticket = null;

        if (ticket is null || overlapped is null || !ticket.Record.Key.Equals(overlapped))
            return;

        int error = t_lastError;
        Record record = ticket.Record;

        lock (s_gate)
        {
            if (ticket.Token)
            {
                if (error == 0)
                    record.State.Count++;

                return;
            }

            nuint status = *(nuint*)record.State.Address;

            // In flight: the call returned pending, or it returned SUCCESS with the operation queued, which
            // ReadDirectoryChangesW does (fsnotify's only read). A queued success leaves kernelbase's
            // STATUS_PENDING in the status word, or the door's sentinel when nothing wrote it; with another
            // submission already in flight the word is not this call's, so a success counts whatever the
            // completion modes say. Counting one that will never complete costs a parked block; missing one
            // frees a block and its buffers under the kernel.
            if (error == ErrorIoPending || (error == 0 && (ticket.CountBefore > 0 || status == Sentinel || status == StatusPending)))
            {
                record.State.Count++;
                record.Retains.AddRange(ticket.Retains);
                return;
            }

            // Nothing was issued: the call failed before the kernel took the block (its status word is
            // still the door's sentinel, or kernelbase's STATUS_PENDING with an error that is not pending).
            if (ticket.CountBefore > 0 || status == Sentinel || status == StatusPending)
                return;

            // Completed synchronously: the kernel is done with the block and the buffers.
            uint ntstatus = (uint)status;
            record.CopyBack();

            if (PacketFollowsSynchronousCompletion(record, ntstatus))
                record.State.Count++;
        }

        GC.KeepAlive(ticket.Retains);
    }

    // Win32's rule for a call that completed before returning: a packet is queued when the handle is on a
    // port, the event's low bit does not suppress it, the status is not an error, and a success was not
    // asked to skip the port.
    private static unsafe bool PacketFollowsSynchronousCompletion(Record record, uint ntstatus)
    {
        s_handles.TryGetValue(record.Handle, out byte flags);

        if ((flags & OnPort) == 0)
            return false;

        nuint hEvent = *(nuint*)(record.State.Address + (nuint)(2 * sizeof(nuint) + 8));

        if ((hEvent & 1) != 0)
            return false;

        bool isError = ntstatus >> 30 == 3;
        bool isSuccess = ntstatus >> 31 == 0;

        return !isError && !(isSuccess && (flags & SkipOnSuccess) != 0);
    }

    // ---- the lookups ----------------------------------------------------------------------------

    /// <summary>
    /// The address a lookup (CancelIoEx, GetOverlappedResult, WSAGetOverlappedResult) passes for
    /// <paramref name="overlapped"/> on <paramref name="handle"/>: the record's block when the door holds
    /// one for that handle, else the pointer as it converts today.
    /// </summary>
    public static uintptr Lookup<K>(ж<K>? overlapped, uintptr handle)
    {
        t_ticket = null;

        if (overlapped is null || overlapped.IsNilPointer)
            return 0;

        if (TryLookup(overlapped, handle, out uintptr address))
        {
            lock (s_gate)
                t_ticket = new Ticket(RecordFor(overlapped, null)!, 0, [], token: false);

            return address;
        }

        return (uintptr)overlapped;
    }

    /// <summary>The door's block for <paramref name="overlapped"/> on <paramref name="handle"/>, when it holds one.</summary>
    /// <remarks>For the hand-owned lookups, which try the std poller's record first.</remarks>
    public static bool TryLookup(object? overlapped, uintptr handle, out uintptr address)
    {
        address = 0;

        if (!Used || overlapped is null)
            return false;

        lock (s_gate)
        {
            Record? record = RecordFor(overlapped, null);

            if (record is null || record.Handle != (nuint)handle)
                return false;

            address = (uintptr)record.State.Address;
            return true;
        }
    }

    /// <summary>
    /// Reports a harvest (GetOverlappedResult or WSAGetOverlappedResult) the converted wrapper just made
    /// through <see cref="Lookup"/>: copies the status back, and releases one submission when it completed.
    /// </summary>
    public static void Harvested(object? overlapped)
    {
        Ticket? ticket = t_ticket;
        t_ticket = null;

        if (ticket is null || overlapped is null || !ticket.Record.Key.Equals(overlapped))
            return;

        HarvestResult(overlapped, completed: t_lastError != ErrorIoIncomplete);
    }

    /// <summary>The harvest's report, for a hand-owned arm that made the call itself.</summary>
    public static void HarvestResult(object overlapped, bool completed)
    {
        lock (s_gate)
        {
            Record? record = RecordFor(overlapped, null);

            if (record is null)
                return;

            record.CopyBack();

            if (completed)
                Release(record.State, record);
        }
    }

    // ---- the dequeue ----------------------------------------------------------------------------

    /// <summary>
    /// After GetQueuedCompletionStatus (or any wrapper with a <c>**T</c> out parameter whose T begins with
    /// an OVERLAPPED): turns a dequeued block address back into the Go pointer it stands for.
    /// </summary>
    /// <param name="slot">The wrapper's out parameter.</param>
    /// <remarks>
    /// An address the door did not hand out passes through as it converts today. A parked block's address
    /// (its Go value was collected with packets still owed) answers nil and frees the block at its last packet.
    /// </remarks>
    public static void Dequeue<T>(ж<ж<T>>? slot)
    {
        // IsNull: a slot still holding a null pointer (a dequeue that timed out) reads as nil, never as a dereference.
        if (slot is null || slot.IsNilPointer || slot.IsNull || !Used)
            return;

        ж<T>? dequeued = slot.Value;

        if (dequeued is null || !dequeued.IsNative)
            return;

        lock (s_gate)
        {
            if (!s_byAddress.TryGetValue(dequeued.NativeAddress, out BlockState? state))
            {
                // A packet for a block the door already freed: its Go value is gone, so it answers nil
                // and touches no record (the address is quarantined, so no live record can hold it).
                if (s_tombstones.Contains(dequeued.NativeAddress))
                    slot.Value = ж<T>.NilBox;

                return;
            }

            state.Record.TryGetTarget(out Record? record);
            Release(state, record);

            if (record is null)
            {
                slot.Value = ж<T>.NilBox;
                return;
            }

            record.CopyBack();

            if (record.As<T>() is { } recovered)
                slot.Value = recovered;
        }
    }

    // ---- the handle observers -------------------------------------------------------------------

    /// <summary>After CreateIoCompletionPort: a handle that was associated is now on a port.</summary>
    public static void NoteAssociated(uintptr fileHandle)
    {
        nuint handle = (nuint)fileHandle;

        if (t_lastError != 0 || handle == 0 || handle == nuint.MaxValue)
            return;

        s_handles.AddOrUpdate(handle, OnPort, (_, flags) => (byte)(flags | OnPort));
    }

    /// <summary>After SetFileCompletionNotificationModes: whether a success skips the port.</summary>
    public static void NoteCompletionModes(uintptr handle, byte flags)
    {
        if (t_lastError != 0)
            return;

        bool skip = (flags & 1) != 0;
        s_handles.AddOrUpdate((nuint)handle, skip ? SkipOnSuccess : (byte)0,
            (_, old) => skip ? (byte)(old | SkipOnSuccess) : (byte)(old & ~SkipOnSuccess));
    }

    /// <summary>After CloseHandle: the value may name a different object next.</summary>
    public static void NoteClosed(uintptr handle)
    {
        if (t_lastError == 0 && !s_handles.IsEmpty)
            s_handles.TryRemove((nuint)handle, out _);
    }

    // ---- the std poller's side ------------------------------------------------------------------

    /// <summary>
    /// Called by <see cref="GoAsyncIO"/> before the std poller binds a record to <paramref name="key"/>:
    /// retires an idle door record under the same key, and refuses one still in flight.
    /// </summary>
    internal static void OnSeamBind(object key)
    {
        lock (s_gate)
        {
            Record? record = RecordFor(key, null);

            if (record is null)
                return;

            if (record.State.Count > 0)
                throw new InvalidOperationException(
                    "golib: the std poller bound an OVERLAPPED a user wrapper still has in flight: one control block cannot have two owners (docs/Limitations.md, user-owned IOCP)");

            Retire(record);
        }
    }

    // ---- records --------------------------------------------------------------------------------

    private static Record? RecordFor(object key, Func<Record>? create)
    {
        object root = key is INilPointer pointer ? pointer.ReferentObject : key;

        if (create is null)
        {
            if (!s_roots.TryGetValue(root, out List<Record>? found))
                return null;

            return Find(found, key);
        }

        List<Record> records = s_roots.GetValue(root, static _ => []);

        if (Find(records, key) is { } existing)
            return existing;

        Record created = create();
        records.Add(created);
        s_byAddress[created.State.Address] = created.State;
        Volatile.Write(ref s_used, 1);

        return created;
    }

    // The live record for key. One whose block is freed or parked has met its finalizer, and Go handed its
    // object back (runtime.SetFinalizer): it is dropped, so a lookup misses and a submit takes a new block.
    private static Record? Find(List<Record> records, object key)
    {
        for (int i = 0; i < records.Count; i++)
        {
            Record record = records[i];

            if (!record.Key.Equals(key))
                continue;

            if (record.State.Address != 0 && !record.State.Parked)
                return record;

            records.RemoveAt(i);
            return null;
        }

        return null;
    }

    private static void Release(BlockState state, Record? record)
    {
        if (state.Count > 0)
            state.Count--;

        if (state.Count == 0)
        {
            record?.Retains.Clear();

            if (state.Parked)
                FreeBlock(state);
        }
    }

    private static void Retire(Record record)
    {
        if (s_roots.TryGetValue(record.RootObject, out List<Record>? records))
            records.Remove(record);

        GC.SuppressFinalize(record);
        FreeBlock(record.State);
    }

    private static unsafe void FreeBlock(BlockState state)
    {
        if (state.Address == 0)
            return;

        s_byAddress.Remove(state.Address);
        s_tombstones.Add(state.Address);
        s_quarantine.Enqueue(state.Address);
        state.Address = 0;

        if (s_quarantine.Count > QuarantineSize)
        {
            nuint oldest = s_quarantine.Dequeue();
            s_tombstones.Remove(oldest);
            NativeMemory.Free((void*)oldest);
        }
    }

    // What a record's address entry holds: the block and its count, reachable whether or not the record is.
    internal sealed class BlockState
    {
        public nuint Address;
        public int Count;
        public bool Parked;
        public required WeakReference<Record> Record;
    }

    private sealed class Ticket(Record record, int countBefore, object?[] retains, bool token)
    {
        public Record Record { get; } = record;
        public int CountBefore { get; } = countBefore;
        public object?[] Retains { get; } = retains;
        public bool Token { get; } = token;
    }

    internal abstract class Record
    {
        protected unsafe Record(object key, object rootObject)
        {
            Key = key;
            RootObject = rootObject;
            State = new BlockState { Address = (nuint)NativeMemory.AllocZeroed((nuint)OverlappedSize), Record = new WeakReference<Record>(this) };
        }

        public object Key { get; }
        public object RootObject { get; }
        public BlockState State { get; }
        public nuint Handle;
        public readonly List<object?> Retains = [];

        public abstract void CopyIn(bool full);
        public abstract void CopyBack();

        // The Go pointer a dequeue of type *TDst stands for: the key itself, or the struct it is the first field of,
        // walked as Go's container_of reads it ((*watch)(unsafe.Pointer(ov)) when ov is &w.ov). Non-virtual, so no
        // generic virtual method reaches Native AOT (GenericVirtualMethodGuardTests); a TDst neither the key nor a
        // first-field parent of it answers null, and the slot keeps the native address, whose cast is refused by name.
        public ж<TDst>? As<TDst>()
        {
            object? current = Key;

            for (int depth = 0; current is not null && depth < 16; depth++)
            {
                if (current is ж<TDst> found)
                    return found.IsNilPointer || found.IsNative ? null : found;

                current = (current as IFirstFieldView)?.FirstFieldParent;
            }

            return null;
        }

        // Collected with its Go value. A block still owed packets is parked for them; any other is freed.
        ~Record()
        {
            lock (s_gate)
            {
                if (State.Address == 0)
                    return;

                if (State.Count > 0)
                    State.Parked = true;
                else
                    FreeBlock(State);
            }
        }
    }

    private static int OverlappedSize => 3 * IntPtr.Size + 8;

    internal sealed class Record<K>(ж<K> key) : Record(key, ((INilPointer)key).ReferentObject)
    {
        private readonly ж<K> m_key = Validate(key);

        private static ж<K> Validate(ж<K> key)
        {
            if (Unsafe.SizeOf<K>() != OverlappedSize || RuntimeHelpers.IsReferenceOrContainsReferences<K>())
                throw new InvalidOperationException($"golib: {typeof(K)} is not a Win32 OVERLAPPED image");

            return key;
        }

        // Offset, OffsetHigh and hEvent always; Internal and InternalHigh only when no submission is in
        // flight, set to the sentinel the result report reads.
        public override unsafe void CopyIn(bool full)
        {
            K value = m_key.ValueSlot;
            byte* block = (byte*)State.Address;
            byte* source = (byte*)Unsafe.AsPointer(ref value);
            int words = 2 * IntPtr.Size;

            Buffer.MemoryCopy(source + words, block + words, OverlappedSize - words, OverlappedSize - words);

            if (full)
            {
                *(nuint*)block = Sentinel;
                *((nuint*)block + 1) = 0;
            }
        }

        // Internal and InternalHigh, the words the kernel writes, back into the Go value.
        public override unsafe void CopyBack()
        {
            if (State.Address == 0)
                return;

            ref byte target = ref Unsafe.As<K, byte>(ref m_key.ValueSlot);
            nuint* block = (nuint*)State.Address;

            Unsafe.WriteUnaligned(ref target, block[0] == Sentinel ? 0 : block[0]);
            Unsafe.WriteUnaligned(ref Unsafe.Add(ref target, IntPtr.Size), block[1]);
        }
    }
}
