// PinnedBuffer.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Threading;

namespace go.golib;

/// <summary>
/// Represents a pinned buffer that can be used as an array pointer reference.
/// </summary>
/// <remarks>
/// Buffer is allocated with a pinned handle so it can be used in unmanaged code.
/// Because buffer is pinned, it will not be moved by the garbage collector.
/// Pinned buffer class is disposable and registered with the garbage collector
/// so allocated handle will be freed when class is no longer referenced.
/// </remarks>
internal class PinnedBuffer : IArray<byte>, IDisposable
{
    private GCHandle m_handle;
    private readonly int m_len;
    private bool m_disposed;

    // Whether the pin-extent index's backfill may read this buffer's handle: Open, Backfilling while it does, Closed once
    // the release has begun. The release closes it BEFORE it frees the handle, waiting out a backfill mid-read, so the
    // backfill never reads a freed (or re-issued) handle and never enters a buffer whose release has already looked for
    // its entry (P3's re-read, item 1: a release that read the index as off, then a backfill, then the free, left the
    // entry behind). A byte, so it sits in the object's padding: a process that links no cgo package allocates the same
    // 32-byte buffer it did before the index existed (R6 holds that number).
    private byte m_state;

    // Whether the release has begun. Only a pointer that a finalizer brought back has such a pin: it died with the object.
    internal bool IsReleased => Volatile.Read(ref m_state) == Closed;

    // Whether the program made a pointer to this storage from a bare number (IHeldStorage.NamedByNumber).
    internal bool NamedByNumber;

    // The pointer the registry names this pin's address by, where a later pointer to the same element shares the pin
    // (ж.SharedPin.cs). Whoever keeps the pin then keeps that pointer, so the number answers as long as either lives.
    internal object? Registrant;

    private const byte Open = 0, Backfilling = 1, Closed = 2;

    // TEST SEAM (see Dispose). Set only by the pin-extent child test.
    internal static Action? s_testHookBeforeFree;

    // Not constructible directly: Of picks the indexed kind when a cgo package has switched the index on, so a buffer
    // made any other way could never enter the index, and a missed pin is the door's unsafe direction.
    private protected PinnedBuffer(byte[] array)
    {
        m_handle = GCHandle.Alloc(array, GCHandleType.Pinned);
        m_len = array.Length;
    }

    private protected PinnedBuffer(object? src, int len)
    {
        m_handle = src is null ? default : GCHandle.Alloc(src, GCHandleType.Pinned);
        m_len = len;
    }

    /// <summary>
    /// Pins <paramref name="array"/>. In a process where a cgo package has switched the pin-extent index on, the buffer
    /// is the indexed kind, which carries its entry; anywhere else it is this one, and the index costs it nothing.
    /// </summary>
    /// <remarks>
    /// A buffer made here just BEFORE the index is published is the plain kind, and enters only if the backfill reaches
    /// it through the exact registry. One whose box registers after the backfill's walk, or never, stays out for its life:
    /// another route into the early-pin residual, row 11 of the design's section 4.
    /// </remarks>
    internal static PinnedBuffer Of(byte[] array) =>
        PinExtents.Current is null ? new PinnedBuffer(array) : new IndexedPinnedBuffer(array);

    /// <summary>Pins <paramref name="src"/>, as <see cref="Of(byte[])"/> does.</summary>
    internal static PinnedBuffer Of(object? src, int len) =>
        PinExtents.Current is null ? new PinnedBuffer(src, len) : new IndexedPinnedBuffer(src, len);

    /// <summary>Pins <paramref name="src"/>, as <see cref="Of(byte[])"/> does.</summary>
    internal static PinnedBuffer Of(object? src, nint len) => Of(src, (int)len);

    /// <summary>
    /// Pins <paramref name="backing"/> for a Go array that is the <paramref name="length"/> elements of it from
    /// <paramref name="low"/>: <see cref="WindowPointer"/> is the address of element <paramref name="low"/>.
    /// </summary>
    /// <remarks>
    /// Only a window that starts past element 0 (array&lt;T&gt;.Alias over a re-sliced slice) is a kind of its own. Every
    /// other array takes the plain buffer, whose size R6 holds.
    /// </remarks>
    internal static PinnedBuffer OfWindow(Array backing, nint low, nint length) =>
        low == 0 ? Of(backing, length) :
        PinExtents.Current is null ? new WindowPinnedBuffer(backing, (int)low, (int)length) : new IndexedWindowPinnedBuffer(backing, (int)low, (int)length);

    /// <summary>The index in the pinned array of the first element this pin was taken for.</summary>
    internal virtual int WindowLow => 0;

    /// <summary>
    /// The address the pin was taken for: the pinned object's first byte, or element <see cref="WindowLow"/> of a pinned
    /// array. <see cref="Pointer"/> stays the pinned object's first byte, which is what an offset INTO that object is
    /// measured from.
    /// </summary>
    internal unsafe byte* WindowPointer =>
        WindowLow is var low and not 0 && PinnedTarget is Array backing ? (byte*)Marshal.UnsafeAddrOfPinnedArrayElement(backing, low) : Pointer;

    private NativeExtent? m_extent;

    /// <summary>The pinned array's memory, for a pointer derived from what was pinned (IHeldStorage.Extent), or null.</summary>
    internal NativeExtent? Extent
    {
        get
        {
            if (NamedByNumber)
                return null;

            return m_extent ?? make();

            NativeExtent? make() => PinnedTarget is Array target
                ? m_extent = new NativeExtent((nuint)Marshal.UnsafeAddrOfPinnedArrayElement(target, 0), (nuint)Marshal.UnsafeAddrOfPinnedArrayElement(target, target.Length))
                : null;
        }
    }

    ~PinnedBuffer()
    {
        Dispose(false);
    }

    public void Dispose()
    {
        Dispose(true);
        GC.SuppressFinalize(this);
    }

    protected virtual void Dispose(bool disposing)
    {
        if (m_disposed)
            return;

        // Closed first: no backfill reads the handle from here on, and none is still reading it. A release that finds the
        // buffer already Closed lost a race with another release and returns: only the one that closed it frees the handle
        // (two explicit releases on two threads both passed m_disposed before, and the loser's free threw).
        SpinWait spin = default;
        byte prior;

        while ((prior = Interlocked.CompareExchange(ref m_state, Closed, Open)) == Backfilling)
            spin.SpinOnce();

        if (prior == Closed)
            return;

        // Out of the index BEFORE the pin is released: from here on the extent's bytes may move. Asked AFTER closing, so a
        // backfill that entered this buffer (after the index was published) is seen here, and none can enter it later.
        LeaveIndex();

        // TEST SEAM: what runs between the index read above and the free below. The pin-extent child switches the index
        // on here, which is the race P3's re-read named, made deterministic. Null everywhere else: one static read.
        s_testHookBeforeFree?.Invoke();

        if (m_handle.IsAllocated)
            m_handle.Free();

        m_disposed = true;
    }

    /// <summary>
    /// Pins <paramref name="storage"/> for the returned buffer's lifetime and nothing more, or
    /// returns <c>null</c> when the runtime refuses to pin it.
    /// </summary>
    /// <param name="storage">Managed object to hold still.</param>
    /// <remarks>
    /// <para>
    /// The result is a PIN OWNER rather than a view: its length is zero, because the caller's
    /// interest is that the object's address stop moving, not the bytes behind it. Everything a
    /// buffer offers over its contents — the indexer, the span, the enumerator — is therefore empty
    /// here, and only <see cref="Pointer"/> and the pin's own lifetime are meaningful.
    /// </para>
    /// <para>
    /// <c>GCHandle</c> pins only blittable objects and throws <see cref="ArgumentException"/> for
    /// anything else, which for a caller asking "can this be held still?" is an answer rather than a
    /// failure — hence the <c>null</c> instead of the throw. A caller that cannot get a pin keeps
    /// whatever it did before pinning was available.
    /// </para>
    /// </remarks>
    internal static PinnedBuffer? PinOnly(object storage)
    {
        try
        {
            return Of(storage, 0);
        }
        catch (ArgumentException)
        {
            return null;
        }
    }

    public unsafe byte* Pointer => (byte*)m_handle.AddrOfPinnedObject();

    /// <summary>
    /// The index's backfill, for a pin taken before a cgo package switched the index on: enters this buffer's extent,
    /// keyed by its handle, unless it is already in or already released. Idempotent. The indexed kind enters at
    /// construction instead, and its override does nothing.
    /// </summary>
    internal virtual void EnterIndex() => PinExtents.Current?.EnterBackfilled(this);

    // Out of the index, before the pin is released. Here only a backfilled buffer can be in it, and a process with no
    // index pays one read of it.
    private protected virtual void LeaveIndex() => PinExtents.Current?.LeaveBackfilled(this);

    // The backfill's claim on the handle: false once the release has closed the buffer, and while it holds, the release
    // waits before it frees the handle. Ended by EndBackfill.
    internal bool TryBeginBackfill() => Interlocked.CompareExchange(ref m_state, Backfilling, Open) == Open;

    internal void EndBackfill() => Volatile.Write(ref m_state, Open);

    internal nint HandleKey => GCHandle.ToIntPtr(m_handle);

    /// <summary>
    /// The extent [start, end) of the pinned OBJECT's data, and not this buffer's own length (a pin-only hold is length 0),
    /// or false when the buffer pins nothing.
    /// </summary>
    /// <remarks>
    /// It reads the handle with no lock of its own, and no release can free the handle under it (P3's review, item 4,
    /// and its re-read, item 1). The indexed kind calls it only from its own constructor, before anything else can see
    /// the buffer. The backfill calls it only inside TryBeginBackfill / EndBackfill, and a release closes the buffer,
    /// waiting out that claim, before it frees the handle.
    /// </remarks>
    internal bool TryExtent(out nuint start, out nuint end)
    {
        Debug.Assert(m_state != Closed, "the handle of a buffer whose release has begun was read");
        start = end = 0;

        if (!m_handle.IsAllocated || m_handle.Target is not { } target)
            return false;

        start = (nuint)m_handle.AddrOfPinnedObject();
        nuint length = PinExtents.ExtentOf(target, m_len);
        end = start + length;
        return start != 0 && length != 0;
    }

    // The pinned storage object itself (normally the byte[] the buffer wraps). PinnedBuffer is a
    // per-access VIEW — e.g. @string.buffer creates a fresh one per unsafe.StringData call — so
    // pointer identity (ж equality/hashing) must compare this canonical target, not the view.
    internal object? PinnedTarget => m_handle.IsAllocated ? m_handle.Target : null;

    public nint Length => m_len;

    public Span<byte> ꓸꓸꓸ => ToSpan();

    // A detached copy, charged like every other IArray.Source (slice<T>.Source, array<T>.ToArray).
    public byte[] Source => AllocationCounter.CopyOf<byte>(ToSpan());

    Array IArray.Source => Source;

    public unsafe ref byte this[nint index]
    {
        get
        {
            if (index < 0 || index >= m_len)
                throw new IndexOutOfRangeException();

            return ref Pointer[index];
        }
    }

    // IArray implementation allows PinnedBuffer to be used as
    // an indexed array pointer reference, see ptr constructor:
    // ж(IArray array, int index)
    unsafe object? IArray.this[nint index]
    {
        get => this[index];
        set
        {
            if (index < 0 || index >= m_len)
                throw new IndexOutOfRangeException();

            Pointer[index] = value switch
            {
                byte val => val,
                NilType => 0,
                null => 0,
                _ => throw new ArgumentException("Invalid value type.")
            };
        }
    }

    public slice<byte> this[Range range] => ToSpan()[range];

    public slice<byte> Slice(int start, int length) => ToSpan().Slice(start, length);

    public slice<byte> Slice(nint start, nint length) => ToSpan().Slice((int)start, (int)length);

    public unsafe Span<byte> ToSpan()
    {
        return new Span<byte>(Pointer, m_len);
    }

    public IEnumerator<(nint, byte)> GetEnumerator()
    {
        byte[] array = Source;
        nint index = 0;

        foreach (byte item in array)
            yield return (index++, item);
    }

    IEnumerator<byte> IEnumerable<byte>.GetEnumerator()
    {
        return ((IEnumerable<byte>)Source).GetEnumerator();
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        return Source.GetEnumerator();
    }

    public object Clone()
    {
        // Re-pin the target rather than copying the handle struct: two buffers over one handle
        // slot would both finalize it, and the second Free lands on whatever the runtime re-issued
        // the slot to — GC handle-table corruption. A pinned object cannot move, so the fresh pin
        // answers the same address.
        return Of(PinnedTarget, m_len);
    }

    public static implicit operator PinnedBuffer(byte[] array)
    {
        return Of(array);
    }

    public static implicit operator Span<byte>(PinnedBuffer buffer)
    {
        return buffer.ToSpan();
    }

    public static unsafe implicit operator byte*(PinnedBuffer buffer)
    {
        return buffer.Pointer;
    }

    public static implicit operator PinnedBuffer(@string src)
    {
        return Of(src, src.Length);
    }
}

/// <summary>
/// A pin made while the pin-extent index is on: it enters the index at construction and carries its entry, so it leaves
/// without a lookup. Only <see cref="PinnedBuffer.Of(byte[])"/> makes one, so a process that never switches the index on
/// never allocates the extra field.
/// </summary>
internal class IndexedPinnedBuffer : PinnedBuffer
{
    // The entry, or s_none when the pin holds no bytes or has left.
    private object? m_extent;
    private static readonly object s_none = new();

    internal IndexedPinnedBuffer(byte[] array) : base(array) => Enter();

    internal IndexedPinnedBuffer(object? src, int len) : base(src, len) => Enter();

    private void Enter()
    {
        object? extent = null;

        if (PinExtents.Current is { } index && TryExtent(out nuint start, out nuint end))
            extent = index.Add(this, start, end);

        m_extent = extent ?? s_none;
    }

    // Entered at construction, so the backfill has nothing to do.
    internal override void EnterIndex() { }

    private protected override void LeaveIndex()
    {
        object? extent = Interlocked.Exchange(ref m_extent, s_none);

        if (extent is not null && extent != s_none)
            PinExtents.Current?.Remove(extent);
    }
}

/// <summary>The pin of an array window that starts past its backing's first element (<see cref="PinnedBuffer.OfWindow"/>).</summary>
internal sealed class WindowPinnedBuffer(Array backing, int low, int length) : PinnedBuffer(backing, length)
{
    internal override int WindowLow => low;
}

/// <summary><see cref="WindowPinnedBuffer"/> where the pin-extent index is on. The entry is the whole pinned object.</summary>
internal sealed class IndexedWindowPinnedBuffer(Array backing, int low, int length) : IndexedPinnedBuffer(backing, length)
{
    internal override int WindowLow => low;
}
