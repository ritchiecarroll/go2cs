// channel.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - ChanCore<T>.Send and ChanCore<T>.Recv: INSPIRED BY src/runtime/chan.go, Go 1.26.11, funcs chansend, chanrecv,
//   send, recv. The same order: closed, then a waiting partner, then the buffer, then park or fail.
// - select, the waiter queues, the async bridge and the rest: original go2cs code.

// ReSharper disable UnusedMemberInSuper.Global
// ReSharper disable UnusedMember.Global
// ReSharper disable InconsistentNaming
// ReSharper disable StaticMemberInGenericType

using System;
using System.ComponentModel;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;
using go.golib;

namespace go;

[EditorBrowsable(EditorBrowsableState.Never)] public interface IChannel : IEnumerable
{
    nint Capacity { get; }

    nint Length { get; }

    /// <summary>
    /// Gets a stable address-order token for the channel — what the reflection bridge reports
    /// from <c>reflect.Value.Pointer()</c>. Equal channel values (struct copies sharing one
    /// core) must yield equal tokens across boxings; <see cref="channel{T}"/> answers with the
    /// shared core's identity (the default is per-boxing identity — a generated named-channel
    /// wrapper keeps it, a recorded fidelity residual with no consumer). Both are identity tokens
    /// (<see cref="ManagedPointerTokens.IdentityBand"/>): unique, and refused as an address.
    /// </summary>
    nuint PointerOrderToken => ManagedPointerTokens.IdentityToken(this);

    /// <summary>
    /// Gets the Go DIRECTION of the channel type this value was born with, or
    /// <see cref="GoChanDir.Unstamped"/> when no source stamped one — the type-erased route the
    /// reflection bridge reads, since it holds a boxed channel and not a <c>channel&lt;T&gt;</c>.
    /// A generated named-channel wrapper keeps the default (a defined channel type is not stamped;
    /// see <see cref="GoChanDir"/>).
    /// </summary>
    GoChanDir Direction => GoChanDir.Unstamped;

    /// <summary>
    /// The unified channel-value cargo (increment D), direction chain and element dims, or
    /// <c>null</c> when unstamped. <see cref="Direction"/> is its head; this is the whole of it.
    /// </summary>
    ChanCargo? Cargo => null;

    void Send(object value);

    object Receive();

    bool Sent(object value);

    bool Received(out object value);

    void Close();

    /// <summary>
    /// Go's runtime <c>chanrecv</c>, type-erased: receives from the channel, optionally blocking.
    /// </summary>
    /// <param name="value">The received value, boxed; <c>null</c> when nothing was received.</param>
    /// <param name="ok">
    /// <c>true</c> when the value was delivered by a send, <c>false</c> for the zero value of a
    /// closed and drained channel — Go's comma-ok bit.
    /// </param>
    /// <param name="block">Whether to wait for a value.</param>
    /// <returns>Whether a receive committed — Go's <c>selected</c>.</returns>
    /// <remarks>
    /// This is the shape <c>reflect.Value.Recv</c> and <c>TryRecv</c> need and the typed surface
    /// cannot give them: the bridge holds a BOXED channel, so it reaches the operation through this
    /// interface and never through <c>channel&lt;T&gt;</c>. The default implementation composes the
    /// members every implementer already has; <see cref="channel{T}"/> overrides it to report the
    /// comma-ok bit exactly.
    /// </remarks>
    bool ChanRecv(out object value, out bool ok, bool block)
    {
        if (block)
        {
            value = Receive();
            ok = true;
            return true;
        }

        bool selected = Received(out object received);
        value = selected ? received : null!;
        ok = selected;
        return selected;
    }

    /// <summary>
    /// Go's runtime <c>chansend</c>, type-erased: sends a boxed value, optionally blocking.
    /// </summary>
    /// <param name="value">The value to send, boxed.</param>
    /// <param name="block">Whether to wait for a receiver.</param>
    /// <returns>Whether the send committed — Go's <c>selected</c>.</returns>
    bool ChanSend(object value, bool block)
    {
        if (!block)
            return Sent(value!);

        Send(value!);
        return true;
    }
}

/// <summary>
/// reflect's re-stamp of a <see cref="channel{T}"/> value with another channel type's cargo (<c>GoReflect.WithChanCargo</c>;
/// trim stage 3c-1). Implemented by <see cref="channel{T}"/> alone, exactly the values the generic helper accepted: a
/// generated named channel wrapper is returned as it is.
/// </summary>
internal interface IGoReflectChannel
{
    /// <summary>The same channel (same core) carrying <paramref name="cargo"/>.</summary>
    object ReflectWithCargo(ChanCargo? cargo);

    /// <summary>Whether this is a nil channel that names no direction.</summary>
    bool IsNilWithoutDirection { get; }
}

[EditorBrowsable(EditorBrowsableState.Never)] public interface IChannel<T> : IChannel
{
    void Send(in T value);

    bool Sent(in T value);

    bool Received(out T value);

    /// <summary>
    /// Receives a value, blocking until one is sent; a receive on a closed, drained channel returns the zero value.
    /// </summary>
    /// <remarks>
    /// The typed receive a TYPE PARAMETER reaches: Go's <c>[C ~chan E]</c> constrains <c>C</c> to <c>IChannel&lt;E&gt;</c>,
    /// and <c>&lt;-c</c> converts to <c>c.Receive()</c>. <see cref="channel{T}"/> and a generated named-channel wrapper
    /// implement it with their own public <c>Receive()</c>; this default is a fallback through the untyped
    /// <see cref="IChannel.ChanRecv"/>. A default, not abstract: a new abstract member on a public interface would
    /// break any existing implementer.
    /// </remarks>
    new T Receive()
    {
        ChanRecv(out object value, out _, block: true);
        return value is null ? builtin.GoZero<T>() : (T)value;
    }

    /// <summary>
    /// Receives a value with Go's comma-ok result: <c>ok</c> is <c>false</c> when the zero value was produced because the
    /// channel is closed and drained.
    /// </summary>
    /// <param name="_">Overload discriminator for the comma-ok form, <see cref="builtin.ꟷ"/>.</param>
    /// <remarks>The comma-ok twin of <see cref="Receive()"/>, for <c>v, ok := &lt;-c</c> on a type parameter.</remarks>
    (T val, bool ok) Receive(bool _)
    {
        ChanRecv(out object value, out bool ok, block: true);
        return (value is null ? builtin.GoZero<T>() : (T)value, ok);
    }

    /// <summary>
    /// This channel as golib's concrete <see cref="channel{T}"/>: Go's <c>(chan E)(c)</c>, and the operand of a
    /// <c>select</c>, for a value of a type parameter <c>C ~chan E</c>. It is the same channel.
    /// </summary>
    /// <remarks>
    /// A default, as <see cref="IMap{TKey, TValue}.AsMap"/> is: a generated named-channel wrapper in an assembly built before
    /// the member still loads. go2cs-gen's IChannelTypeTemplate implements it as the channel it wraps. Any other implementer
    /// holds no golib channel, so it refuses by name.
    /// </remarks>
    channel<T> AsChannel() => this is channel<T> self ? self :
        throw new InvalidOperationException($"{GetType().FullName} implements IChannel<{typeof(T).Name}> without AsChannel: it holds no golib channel to share");
}

/// <summary>
/// The timer that OWNS a timer channel — Go's <c>hchan.timer</c>, installed by package <c>time</c>
/// on the channel behind a <c>Timer</c> or <c>Ticker</c> (Go 1.23, proposal #37196).
/// </summary>
/// <remarks>
/// <para>
/// A timer channel is physically BUFFERED (capacity 1) so a tick can be produced with no receiver
/// present, but Go 1.23 PRESENTS it as unbuffered, because its owner may still revoke an
/// unreceived tick: <c>Stop</c> and <c>Reset</c> guarantee that no tick from before the call can be
/// received after it, and they honor that partly by emptying the buffer
/// (<see cref="channel{T}.DrainBuffer"/>). A <c>len</c> or <c>cap</c> that revealed a value the
/// next <c>Stop</c> may take back would contradict the guarantee, so the owner masks both.
/// </para>
/// <para>
/// <see cref="HidesBuffer"/> is asked LIVE rather than snapshotted at attach time because Go's
/// <c>GODEBUG=asynctimerchan</c> selects between the synchronous (Go 1.23) and asynchronous
/// (pre-1.23) models at every observation — <c>runtime.chanlen</c> and <c>chancap</c> re-read the
/// setting on every call.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public interface IChannelTimer
{
    /// <summary>
    /// Gets whether the channel must currently PRESENT as unbuffered: <c>cap()</c> and <c>len()</c>
    /// report 0 regardless of the physical buffer, exactly as Go's <c>chancap</c>/<c>chanlen</c>
    /// timer-channel branch does. The buffer itself is untouched — sends still fill it and receives
    /// still drain it.
    /// </summary>
    bool HidesBuffer { get; }
}

/// <summary>
/// Describes one registered case of a Go <c>select</c> statement — a pending send or receive on a
/// specific channel. Returned by the select-registration methods (<see cref="channel{T}.Receiving"/>,
/// <see cref="channel{T}.Sending"/> and their operator forms) and consumed by
/// <c>builtin.select(params SelectOp[])</c>.
/// </summary>
/// <remarks>
/// The descriptor is type-erased: the select algorithm operates on the channel's untyped core, and a
/// send case carries its (boxed) value captured at registration time — matching Go, which evaluates
/// every case's channel and send operands exactly once, before any case is chosen. A NIL channel
/// registers a descriptor with no core; the select algorithm never registers it as a waiter (a nil
/// channel's case is never ready — Go semantics).
/// </remarks>
public sealed class SelectOp
{
    internal readonly ChanCore? Core;
    internal readonly bool IsSend;
    internal readonly object? SendValue;

    internal SelectOp(ChanCore? core, bool isSend, object? sendValue)
    {
        Core = core;
        IsSend = isSend;
        SendValue = sendValue;
    }
}

/// <summary>
/// The NON-generic bridge from a channel value to a <see cref="SelectOp"/>, for a caller that holds
/// a channel only as <see cref="IChannel"/> and a BOXED case value — reflect.Select through
/// <c>GoReflect.RunSelect</c>. <see cref="channel{T}"/> already exposes <c>Sending</c>/<c>Receiving</c>
/// for the converter's own typed <c>select</c> statements; this is the same construction reached
/// non-generically, so the two paths mint identical descriptors. Internal, like <see cref="SelectOp"/>
/// itself — no new public golib surface is introduced by it (only <c>GoReflect.RunSelect</c> is public).
/// </summary>
internal interface ISelectableChannel
{
    SelectOp SelectOpFor(bool isSend, object? sendValue);
}

/// <summary>
/// The single-fire authority for one blocked <c>select</c>: every waker (a plain send, a plain
/// receive, another select's commit, or a close) must claim the select by winning the
/// <see cref="Winner"/> CAS before touching any of its waiters; exactly one claim can succeed.
/// </summary>
internal sealed class SelectState
{
    /// <summary>Case ordinal of the winning op; -1 until claimed.</summary>
    internal int Winner = -1;

    /// <summary>The park shared by all of the select's waiters — released once, by the claimant.</summary>
    internal readonly SemaphoreSlim Park;

    // M:N: a twin's select parks on a slot instead, and allocates no semaphore.
    internal readonly GoParkSlot? Slot;

    internal SelectState(GoParkSlot? slot = null)
    {
        Slot = slot;
        Park = slot is null ? new SemaphoreSlim(0, 1) : null!;
    }

    internal bool TryClaim(int opIndex)
    {
        return Interlocked.CompareExchange(ref Winner, opIndex, -1) == -1;
    }
}

/// <summary>
/// A parked channel operation (Go's <c>sudog</c> analog): either a plain blocked send/receive, or
/// one case of a blocked <c>select</c> (then <see cref="Sel"/> is non-null and all of the select's
/// waiters share its park). An AWAITED operation (<c>channel&lt;T&gt;.ReceiveAsync</c> / <c>SendAsync</c>) parks
/// like a one-case select and is <c>detached</c>: no thread and no goroutine waits on it.
/// </summary>
internal sealed class Waiter(bool isSend, SelectState? sel = null, int opIndex = -1, bool detached = false, GoParkSlot? slot = null)
{
    /// <summary>Send: the (boxed) value to deliver. Receive: the delivered value (null = zero value).</summary>
    internal object? Elem;

    /// <summary>
    /// Receive: whether the value came from a send (false = channel closed). Send: whether the value
    /// was taken by a receiver (false = channel closed — the woken sender panics).
    /// </summary>
    internal bool Ok;

    /// <summary>Park for a PLAIN waiter; a select waiter parks on <see cref="SelectState.Park"/> instead.</summary>
    internal readonly SemaphoreSlim Park = slot is null && sel?.Slot is null ? new SemaphoreSlim(0, 1) : null!;

    // M:N: a twin's plain waiter parks on a slot instead, and allocates no semaphore.
    internal readonly GoParkSlot? Slot = slot;

    internal readonly SelectState? Sel = sel;
    internal readonly int OpIndex = opIndex;
    internal readonly bool IsSend = isSend;

    // The goroutine parked on this waiter (Go's sudog.g). Every waiter is constructed by the goroutine
    // that is about to park on it -- chansend, chanrecv, and each case of a blocked select -- so the
    // constructing thread's identity IS the parker. Null on a thread with no goroutine identity,
    // where Ready is a no-op, and null for a DETACHED (awaited) waiter: the goroutine that created it
    // did not park, and its continuation may run on any thread.
    internal readonly Goroutine? Parker = detached ? null : Goroutine.Current;

    // Intrusive queue links — owned by the channel lock of the queue the waiter is on.
    internal Waiter? Next;
    internal Waiter? Prev;
    internal WaiterQueue? Queue;

    /// <summary>
    /// Publishes the waiter's result fields and then signals its park — the publish MUST precede the
    /// release (the woken thread reads <see cref="Elem"/>/<see cref="Ok"/> immediately after its
    /// wait returns; the semaphore release/wait pair provides the happens-before edge).
    /// </summary>
    /// <remarks>
    /// The parker is READIED before the release (Go's goready, on the waker's side), so it reads
    /// runnable from the moment it is woken rather than from the moment its thread resumes. A select
    /// is woken exactly once, by the claimant, so its goroutine is readied exactly once.
    /// </remarks>
    internal void Wake()
    {
        Goroutine.Ready(Parker);

        if ((Sel is null ? Slot : Sel.Slot) is { } parkSlot)
            parkSlot.Wake();
        else
            (Sel?.Park ?? Park).Release();
    }
}

/// <summary>
/// Intrusive FIFO of parked channel operations (Go's <c>waitq</c>). All access is guarded by the
/// owning channel core's lock.
/// </summary>
internal sealed class WaiterQueue
{
    private Waiter? m_head;
    private Waiter? m_tail;

    internal bool IsEmpty => m_head is null;

    internal void Enqueue(Waiter waiter)
    {
        waiter.Queue = this;
        waiter.Prev = m_tail;
        waiter.Next = null;

        if (m_tail is null)
            m_head = waiter;
        else
            m_tail.Next = waiter;

        m_tail = waiter;
    }

    /// <summary>
    /// Removes a waiter if it is still on this queue; a no-op when a waker already unlinked it
    /// (used by select's loser unregistration).
    /// </summary>
    internal void Remove(Waiter waiter)
    {
        if (waiter.Queue != this)
            return;

        if (waiter.Prev is null)
            m_head = waiter.Next;
        else
            waiter.Prev.Next = waiter.Next;

        if (waiter.Next is null)
            m_tail = waiter.Prev;
        else
            waiter.Next.Prev = waiter.Prev;

        waiter.Prev = waiter.Next = null;
        waiter.Queue = null;
    }

    /// <summary>
    /// Pops the first waiter this waker is entitled to wake. A plain waiter is always usable; a
    /// select waiter is usable only if the waker wins the claim CAS on its select — a lost claim
    /// means another case already fired, so the dead waiter is discarded (unlinked, never touched)
    /// and the scan continues. Every waker — plain send, plain receive, a select commit, AND close —
    /// routes through this claim discipline.
    /// </summary>
    internal Waiter? DequeueForWake()
    {
        while (true)
        {
            Waiter? waiter = m_head;

            if (waiter is null)
                return null;

            Remove(waiter);

            if (waiter.Sel is not null && !waiter.Sel.TryClaim(waiter.OpIndex))
                continue;

            return waiter;
        }
    }
}

/// <summary>
/// Type-erased channel core (Go's <c>hchan</c> analog) — the part of the channel state the
/// <c>select</c> algorithm operates on without knowing the element type.
/// </summary>
internal abstract class ChanCore
{
    private static long s_nextId;

    /// <summary>Monotonic creation id — the total order used to lock multiple channels in select.</summary>
    internal readonly long Id = Interlocked.Increment(ref s_nextId);

    /// <summary>The channel lock (hchan.lock). Never held across a park.</summary>
    internal readonly object SyncRoot = new();

    /// <summary>
    /// The synctest bubble this channel was made in, or <c>null</c> — Go's <c>hchan.synctest</c>
    /// (makechan: <c>if getg().syncGroup != nil { c.synctest = true }</c>), kept as the bubble itself
    /// so the direct-handoff check can compare bubbles as Go's does.
    /// </summary>
    internal readonly SyncTestBubble? Bubble = SyncTestBubble.Current;

    /// <summary>
    /// Go's decision at the top of chansend / chanrecv / closechan, and in send() / recv() before a
    /// direct handoff: an operation on a bubbled channel from any goroutine not in THAT bubble -- no
    /// bubble, or another one -- is a fault, and this is its text (null when the operation may run).
    /// </summary>
    /// <remarks>
    /// Go 1.26 writes every one as <c>c.bubble != nil &amp;&amp; getg().bubble != c.bubble</c> and calls
    /// <c>fatal</c> (go1.26.9 runtime/chan.go:193-195, 320-323, 418-420, 540-542, 704-707). Go 1.24
    /// panicked instead, only for a caller in NO bubble, and a handoff compared the parked goroutine's
    /// bubble. The fault ends the process, so the decision is its own member, which a test reads.
    /// </remarks>
    internal string? OutsideBubbleFault(string operation) =>
        Bubble is not null && !ReferenceEquals(SyncTestBubble.Current, Bubble)
            ? $"{operation} {(operation == "close" ? "of" : "on")} synctest channel from outside bubble"
            : null;

    /// <summary>
    /// Go's check at the top of chansend / chanrecv / closechan: fatal, with Go's text, when
    /// <see cref="OutsideBubbleFault"/> says so. Called before the channel lock is taken.
    /// </summary>
    internal void RefuseOutsideBubble(string operation)
    {
        if (OutsideBubbleFault(operation) is { } fault)
            FatalReport.Fatal(fault, userFault: true);
    }

    /// <summary>Buffer capacity; 0 = unbuffered (rendezvous).</summary>
    internal readonly int Dataqsiz;

    /// <summary>Number of buffered elements.</summary>
    internal int Qcount;

    internal bool Closed;

    internal readonly WaiterQueue Recvq = new();
    internal readonly WaiterQueue Sendq = new();

    /// <summary>
    /// The owning timer when this channel is a timer channel (Go's <c>hchan.timer</c>); null
    /// otherwise. Installed once, before the channel is published — see
    /// <see cref="channel{T}.AttachTimer"/>.
    /// </summary>
    internal IChannelTimer? Timer;

    /// <summary>
    /// Whether <c>cap()</c>/<c>len()</c> must report 0 for this channel right now — true only for a
    /// timer channel in Go 1.23's synchronous mode.
    /// </summary>
    internal bool HidesBuffer => Timer is { HidesBuffer: true };

    protected ChanCore(nint size)
    {
        Dataqsiz = (int)size;

        // FOUR objects, charged here because this constructor runs exactly once per channel core
        // whatever the derived type: the core instance itself, plus the three the field
        // initializers above allocate — SyncRoot, Recvq and Sendq. Go's makechan allocates the
        // hchan with its lock and both wait queues INSIDE that one struct; the .NET shape needs
        // four objects to hold the same state, and the count says so.
        AllocationCounter.Count(4);
    }

    /// <summary>
    /// Go's <c>timerchandrain</c>: removes every buffered element, reporting whether any were
    /// removed — the buffer half of a timer's "no tick from before this call survives it".
    /// </summary>
    internal abstract bool DrainBuffer();

    /// <summary>
    /// Attempts to commit a send under the channel lock (held by the caller): direct handoff to a
    /// parked receiver, or a buffer enqueue. Returns false if the send would block. The caller has
    /// already checked <see cref="Closed"/>.
    /// </summary>
    internal abstract bool TryCommitSendLocked(object? value);

    /// <summary>
    /// Attempts to commit a receive under the channel lock (held by the caller): a closed-and-drained
    /// channel commits the (zero, false) result, a parked sender hands off (with the buffered
    /// head-take/tail-enqueue rotation), and a non-empty buffer dequeues. Returns false if the
    /// receive would block.
    /// </summary>
    internal abstract bool TryCommitRecvLocked(out object? value, out bool ok);

    #region [ Awaited operations ]

    // An awaited operation parks as a ONE-CASE select whose case is ordinal 0: every waker (a send, a
    // receive, another select's commit, a close) already claims a select waiter by CAS before touching
    // it, so the operation completes exactly once. Cancellation is a second claimant, ordinal 1. Whoever
    // wins decides: the waker delivers and the operation happened, or the canceller unlinks the waiter
    // and the operation did not, with no value taken or given either way.
    private const int AsyncOperation = 0;
    private const int AsyncCanceled = 1;

    /// <summary>
    /// Refuses an awaited operation on a synctest bubble's channel: its waiter has no goroutine, so a
    /// bubble could neither count it idle nor check a handoff to it.
    /// </summary>
    internal Exception? RefuseAwaitedInBubble(string operation)
    {
        return Bubble is null ? null : new PanicException($"{operation} on synctest channel: an awaited channel operation has no goroutine to park");
    }

    /// <summary>
    /// Creates the detached waiter an awaited operation parks with. The caller enqueues it under the
    /// channel lock, as every park does.
    /// </summary>
    internal static Waiter NewAwaitedWaiter(bool isSend)
    {
        return new Waiter(isSend, new SelectState(), AsyncOperation, detached: true);
    }

    /// <summary>
    /// Waits, without holding a thread, until a waker or <paramref name="token"/> claims
    /// <paramref name="parked"/>; throws <see cref="OperationCanceledException"/> when the token won.
    /// </summary>
    internal async Task AwaitParked(Waiter parked, CancellationToken token)
    {
        SelectState sel = parked.Sel!;

        // SemaphoreSlim completes an awaiting waiter's task with its continuation run asynchronously, so a
        // waker's Release never runs the awaiting caller's code on the waker's own thread.
        if (token.CanBeCanceled)
        {
            using (token.Register(() => cancelParked(parked)))
                await sel.Park.WaitAsync().ConfigureAwait(false);
        }
        else
        {
            await sel.Park.WaitAsync().ConfigureAwait(false);
        }

        if (Volatile.Read(ref sel.Winner) == AsyncCanceled)
            throw new OperationCanceledException(token);
    }

    // The token's claim. Losing it means a waker claimed first and is delivering (or has delivered): the
    // operation completes. Winning it unlinks the waiter, which a waker that already popped it has done
    // (Remove is then a no-op), and releases the park the waker would have.
    private void cancelParked(Waiter parked)
    {
        SelectState sel = parked.Sel!;

        if (!sel.TryClaim(AsyncCanceled))
            return;

        lock (SyncRoot)
            parked.Queue?.Remove(parked);

        sel.Park.Release();
    }

    #endregion
}

/// <summary>
/// Typed channel core implementing Go's chansend/chanrecv/closechan over a Monitor lock, a circular
/// buffer (null when unbuffered) and intrusive parked-waiter queues.
/// </summary>
internal sealed class ChanCore<T> : ChanCore
{
    private readonly T[]? m_buf;
    private int m_sendx;
    private int m_recvx;

    // The lengths of the element when it is an unnamed array, outermost first, which `make` hands over in the cargo
    // (ChanCargo.ElemDims); null for any other element. They live here as well as on the value because a receive from
    // a closed channel needs them, and the value a receiver holds may have lost its cargo: `<-chan [2]int` and a
    // generic function's `chan T` are the same core under another channel<T>. Set once: when the channel is made, or, for
    // one that generic code made (`make(chan T)` cannot say the length), by the first value sent.
    private nint[]? m_elemDims;

    internal ChanCore(nint size, nint[]? elemDims = null) : base(size)
    {
        SetElemDims(elemDims);

        // Only the ring buffer here — the core object and its lock/queues are charged by the base
        // constructor above, which runs for every derived core.
        m_buf = size > 0 ? AllocationCounter.NewArray<T>(size) : null;
    }

    /// <summary>Records the element array's lengths, when the element is an unnamed array and nothing has yet.</summary>
    internal void SetElemDims(nint[]? elemDims)
    {
        if (elemDims is { Length: > 0 } && typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>))
            m_elemDims ??= elemDims;
    }

    /// <summary>
    /// What a receive from this channel yields once it is closed and drained: the element type's Go ZERO value. An
    /// array element takes its lengths from <c>make</c> or from the first value sent, a needy struct is constructed
    /// (<see cref="builtin.GoZero{T}()"/>). An array whose length nothing said (the channel was made in generic code,
    /// closed, and never sent to) refuses by name, as GoZero does, unless the caller shows the program no value
    /// (<see cref="RecvUnseen"/>).
    /// </summary>
    /// <remarks>
    /// The refusal is here, where only a closed channel comes, and not in the receives: a test there, folded away for every
    /// other element type, still moved the inlined code of a comma-ok receive (about 2.7 ns of 38 on a chan any).
    /// </remarks>
    internal T ClosedZero() =>
        m_elemDims is not null ? (T)GoReflect.MakeSizedArray(typeof(T), m_elemDims, 0) :
        builtin.IsUnnamedArray<T>() && UnseenZero.Depth == 0 && !builtin.ShortArrayZeroAllowed ? throw builtin.UnsizedZeroRefusal<T>() :
        builtin.GoZeroUnchecked<T>();

    /// <summary>
    /// <see cref="Recv"/> for a caller that shows the program no value when nothing was delivered: a range over the channel,
    /// which ends there, a probe for a value, and reflect, which builds the zero of its own type. It never refuses.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal bool RecvUnseen(out T value, out bool ok, bool block) =>
        builtin.IsUnnamedArray<T>() ? RecvUnseenArray(out value, out ok, block) : Recv(out value, out ok, block);

    [MethodImpl(MethodImplOptions.NoInlining)]
    private bool RecvUnseenArray(out T value, out bool ok, bool block)
    {
        UnseenZero.Depth++;

        try
        {
            return Recv(out value, out ok, block);
        }
        finally
        {
            UnseenZero.Depth--;
        }
    }

    // A per-T constant test, so a send of any other element type costs nothing here.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private void learnElemDims(in T value)
    {
        if (builtin.IsUnnamedArray<T>() && m_elemDims is null)
            SetElemDims(GoGrowthFacts<T>.ValueDims(value));
    }

    /// <summary>
    /// Go's chansend. Blocking mode parks until the value is delivered (panicking on wake if the
    /// channel closed while parked); non-blocking mode returns false when the send would block.
    /// Sends on a closed channel always panic, even when the channel is full.
    /// </summary>
    internal bool Send(in T value, bool block)
    {
        RefuseOutsideBubble("send");
        learnElemDims(value);

        Monitor.Enter(SyncRoot);

        if (Closed)
        {
            Monitor.Exit(SyncRoot);
            throw RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.Send);
        }

        Waiter? receiver = Recvq.DequeueForWake();

        if (receiver is not null)
        {
            // Direct handoff to a parked receiver — the rendezvous. Unlock first (Go's send()
            // unlockf), then publish value+ok and signal.
            Monitor.Exit(SyncRoot);

            if (OutsideBubbleFault("send") is { } fault)
                FatalReport.Fatal(fault, userFault: true);

            receiver.Elem = value;
            receiver.Ok = true;
            receiver.Wake();
            return true;
        }

        if (Qcount < Dataqsiz)
        {
            m_buf![m_sendx] = value;

            if (++m_sendx == Dataqsiz)
                m_sendx = 0;

            Qcount++;
            Monitor.Exit(SyncRoot);
            return true;
        }

        if (!block)
        {
            Monitor.Exit(SyncRoot);
            return false;
        }

        // Park: enqueue as a sender, enter the park, release the channel lock, THEN wait — the lock is
        // never held across the wait. A receiver (or close) publishes into the waiter before signaling.
        // The park is entered UNDER the lock that publishes the waiter (Go's gopark(chanparkcommit):
        // the g is waiting before unlockf releases the channel lock), so a waker can only ever find a
        // parked goroutine to ready.
        // Two objects: the waiter and the SemaphoreSlim its field initializer allocates to park on.
        // Go's equivalent is one sudog, taken from a per-P free list rather than freshly allocated.
        AllocationCounter.Count(2);
        Waiter parked = new(isSend: true) { Elem = value };
        Sendq.Enqueue(parked);

        // A bubbled channel parks as Go's "chan send (durable)", which its bubble counts idle.
        using (Goroutine.Park(Bubble is null ? WaitReason.ChanSend : WaitReason.SynctestChanSend))
        {
            Monitor.Exit(SyncRoot);
            parked.Park.Wait();
        }

        if (!parked.Ok)
            throw RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.SendWoken);

        return true;
    }

    /// <summary>
    /// Go's chanrecv. Returns true when the receive committed (with <paramref name="ok"/> false for
    /// the closed-and-drained zero value); non-blocking mode returns false when the receive would
    /// block. A closed channel drains its buffered values first — only then yields (zero, false).
    /// </summary>
    internal bool Recv(out T value, out bool ok, bool block)
    {
        RefuseOutsideBubble("receive");

        Monitor.Enter(SyncRoot);

        if (Closed && Qcount == 0)
        {
            Monitor.Exit(SyncRoot);
            value = ClosedZero();
            ok = false;
            return true;
        }

        Waiter? sender = Sendq.DequeueForWake();

        if (sender is not null)
        {
            // Go's recv(): a handoff from outside the channel's bubble is fatal, after its unlockf.
            if (OutsideBubbleFault("receive") is { } fault)
            {
                Monitor.Exit(SyncRoot);
                FatalReport.Fatal(fault, userFault: true);
            }

            if (Dataqsiz == 0)
            {
                // Rendezvous: take the parked sender's value directly.
                Monitor.Exit(SyncRoot);
                value = sender.Elem is null ? default! : (T)sender.Elem;
            }
            else
            {
                // Buffer full with parked senders: take the buffer HEAD, slot the parked sender's
                // value at the TAIL (Go's chanrecv rotation — FIFO order is preserved).
                value = m_buf![m_recvx];
                m_buf[m_recvx] = sender.Elem is null ? default! : (T)sender.Elem;

                if (++m_recvx == Dataqsiz)
                    m_recvx = 0;

                m_sendx = m_recvx; // buffer stays full
                Monitor.Exit(SyncRoot);
            }

            sender.Elem = null;
            sender.Ok = true;
            sender.Wake();
            ok = true;
            return true;
        }

        if (Qcount > 0)
        {
            value = m_buf![m_recvx];
            m_buf[m_recvx] = default!;

            if (++m_recvx == Dataqsiz)
                m_recvx = 0;

            Qcount--;
            Monitor.Exit(SyncRoot);
            ok = true;
            return true;
        }

        if (!block)
        {
            Monitor.Exit(SyncRoot);
            value = default!;
            ok = false;
            return false;
        }

        // As on the send side: the waiter plus its park semaphore, and the park entered under the lock.
        AllocationCounter.Count(2);
        Waiter parked = new(isSend: false);
        Recvq.Enqueue(parked);

        // A bubbled channel parks as Go's "chan receive (durable)", which its bubble counts idle.
        using (Goroutine.Park(Bubble is null ? WaitReason.ChanReceive : WaitReason.SynctestChanReceive))
        {
            Monitor.Exit(SyncRoot);
            parked.Park.Wait();
        }

        // Woken by a send, Elem is the value; woken by close, it is null and the receive yields the element type's
        // Go ZERO value, which for a needy struct must be constructed (builtin.GoZero), exactly as the arm above for
        // a channel that was already closed. The zero must not depend on whether this receive parked first.
        value = parked.Elem is null ? ClosedZero() : (T)parked.Elem;
        ok = parked.Ok;
        return true;
    }

    /// <summary>
    /// Go's closechan: marks the channel closed and wakes every parked waiter — receivers with
    /// (zero, false), senders with a failed delivery (they panic on their own thread). Select
    /// waiters are woken only when the claim CAS is won; a waiter whose claim is lost is never
    /// touched (its select already fired another case).
    /// </summary>
    internal void Close()
    {
        // Go 1.26's closechan check, after the nil check and before the lock (chan.go:418-420).
        RefuseOutsideBubble("close");

        Monitor.Enter(SyncRoot);

        if (Closed)
        {
            Monitor.Exit(SyncRoot);
            throw RuntimeErrorPanic.CloseOfClosedChannel();
        }

        Closed = true;

        List<Waiter>? wake = null;
        Waiter? waiter;

        while ((waiter = Recvq.DequeueForWake()) is not null)
            (wake ??= []).Add(waiter);

        while ((waiter = Sendq.DequeueForWake()) is not null)
            (wake ??= []).Add(waiter);

        Monitor.Exit(SyncRoot);

        if (wake is null)
            return;

        foreach (Waiter claimed in wake)
        {
            claimed.Elem = null;
            claimed.Ok = false;
            claimed.Wake();
        }
    }

    /// <summary>
    /// Go's <c>timerchandrain</c>. Parked SENDERS are deliberately not serviced: a timer channel is
    /// only ever filled by the non-blocking send in <c>time.sendTime</c>, so it can have none, and
    /// waking one here would deliver the very value this call exists to revoke. Parked RECEIVERS
    /// are irrelevant — a receiver can only be parked on an EMPTY buffer.
    /// </summary>
    /// <remarks>
    /// Go states that precondition in a comment; this ENFORCES it, because <c>DrainBuffer</c> is
    /// reachable from hand-written C# where <c>runtime.timerchandrain</c> is not. Emptying the
    /// buffer under a parked sender would break the invariant
    /// <c>a parked sender implies a full buffer</c> that <c>TryCommitRecvLocked</c>'s hand-off
    /// branch rests on, and the next receive would then hand back a fabricated zero value while
    /// swallowing the sender's — silent corruption in exchange for a saved branch.
    /// </remarks>
    internal override bool DrainBuffer()
    {
        lock (SyncRoot)
        {
            if (!Sendq.IsEmpty)
                throw new PanicException("drain of a channel with a blocked sender");

            if (Qcount == 0)
                return false;

            while (Qcount > 0)
            {
                m_buf![m_recvx] = default!;

                if (++m_recvx == Dataqsiz)
                    m_recvx = 0;

                Qcount--;
            }

            return true;
        }
    }

    internal override bool TryCommitSendLocked(object? value)
    {
        if (value is not null)
            learnElemDims((T)value);

        Waiter? receiver = Recvq.DequeueForWake();

        if (receiver is not null)
        {
            // Go's send(), reached from selectgo: a handoff from outside the channel's bubble is fatal.
            // The select's locks are still held; the process ends here, so nothing waits on them.
            if (OutsideBubbleFault("send") is { } fault)
                FatalReport.Fatal(fault, userFault: true);

            receiver.Elem = value;
            receiver.Ok = true;
            receiver.Wake();
            return true;
        }

        if (Qcount < Dataqsiz)
        {
            m_buf![m_sendx] = value is null ? default! : (T)value;

            if (++m_sendx == Dataqsiz)
                m_sendx = 0;

            Qcount++;
            return true;
        }

        return false;
    }

    internal override bool TryCommitRecvLocked(out object? value, out bool ok)
    {
        if (Closed && Qcount == 0)
        {
            value = null;
            ok = false;
            return true;
        }

        Waiter? sender = Sendq.DequeueForWake();

        if (sender is not null)
        {
            // Go's recv(), reached from selectgo (fatal with the locks held, as above).
            if (OutsideBubbleFault("receive") is { } fault)
                FatalReport.Fatal(fault, userFault: true);

            if (Dataqsiz == 0)
            {
                value = sender.Elem;
            }
            else
            {
                value = m_buf![m_recvx];
                m_buf[m_recvx] = sender.Elem is null ? default! : (T)sender.Elem;

                if (++m_recvx == Dataqsiz)
                    m_recvx = 0;

                m_sendx = m_recvx;
            }

            sender.Elem = null;
            sender.Ok = true;
            sender.Wake();
            ok = true;
            return true;
        }

        if (Qcount > 0)
        {
            value = m_buf![m_recvx];
            m_buf[m_recvx] = default!;

            if (++m_recvx == Dataqsiz)
                m_recvx = 0;

            Qcount--;
            ok = true;
            return true;
        }

        value = null;
        ok = false;
        return false;
    }

    /// <summary>
    /// Go's chanrecv for an AWAITING caller: completes at once when the receive can commit, otherwise
    /// parks a detached waiter in the same receive queue a blocked goroutine waits in, so delivery
    /// order and the close rules are the channel's own. Every failure arrives through the task.
    /// </summary>
    internal Task<(T value, bool ok)> RecvAsync(CancellationToken token)
    {
        if (RefuseAwaitedInBubble("receive") is { } refused)
            return Task.FromException<(T, bool)>(refused);

        if (token.IsCancellationRequested)
            return Task.FromCanceled<(T, bool)>(token);

        // The typed non-blocking receive first: no boxing on the common ready path.
        if (RecvUnseen(out T value, out bool ok, block: false))
            return builtin.IsUnnamedArray<T>() && !ok ? ClosedZeroTask() : Task.FromResult((value, ok));

        Waiter parked;

        lock (SyncRoot)
        {
            // Again under the lock that publishes the waiter: a send or a close may have landed since.
            if (TryCommitRecvLocked(out object? committed, out bool committedOk))
            {
                // As Recv: a closed, drained channel yields the element type's Go zero value.
                return committedOk ? Task.FromResult((committed is null ? default! : (T)committed, true)) : ClosedZeroTask();
            }

            parked = NewAwaitedWaiter(isSend: false);
            Recvq.Enqueue(parked);
        }

        return awaitRecv(parked, token);
    }

    // A receive that found the channel closed, whose refusal (ClosedZero) arrives through the task as every failure does.
    private Task<(T value, bool ok)> ClosedZeroTask()
    {
        try
        {
            return Task.FromResult((ClosedZero(), false));
        }
        catch (PanicException refusal)
        {
            return Task.FromException<(T, bool)>(refusal);
        }
    }

    private async Task<(T value, bool ok)> awaitRecv(Waiter parked, CancellationToken token)
    {
        await AwaitParked(parked, token).ConfigureAwait(false);

        // As Recv's parked arm: woken by close, Elem is null and the receive yields the Go zero value.
        T value = parked.Elem is null ? ClosedZero() : (T)parked.Elem;
        return (value, parked.Ok);
    }

    /// <summary>
    /// Go's chansend for an AWAITING caller: completes at once when the send can commit, otherwise
    /// parks a detached waiter in the channel's send queue. A send on a closed channel panics, through
    /// the task, whether the channel was closed before the call or while it waited.
    /// </summary>
    internal Task SendAsync(T value, CancellationToken token)
    {
        if (RefuseAwaitedInBubble("send") is { } refused)
            return Task.FromException(refused);

        if (token.IsCancellationRequested)
            return Task.FromCanceled(token);

        try
        {
            if (Send(value, block: false))
                return Task.CompletedTask;
        }
        catch (PanicException ex)
        {
            return Task.FromException(ex);
        }

        Waiter parked;

        lock (SyncRoot)
        {
            // Again under the lock that publishes the waiter: a receiver may have parked since.
            if (Closed)
                return Task.FromException(RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.Send));

            if (TryCommitSendLocked(value))
                return Task.CompletedTask;

            parked = NewAwaitedWaiter(isSend: true);
            parked.Elem = value;
            Sendq.Enqueue(parked);
        }

        return awaitSend(parked, token);
    }

    // M:N: Go's chansend for a hidden TWIN. The ready path is Send's own, with no allocation; a send
    // that must wait parks a waiter whose wake is a GoParkSlot, and the twin awaits the slot, which gives
    // its carrier back instead of blocking it.
    internal GoTask SendTwin(T value)
    {
        if (Send(value, block: false))
            return default;

        return SendTwinSlow(value);
    }

    private async GoTask SendTwinSlow(T value)
    {
        GoParkSlot slot = new();
        Waiter parked;
        Goroutine.ParkScope scope;

        lock (SyncRoot)
        {
            // Again under the lock that publishes the waiter: a receiver may have parked since.
            if (Closed)
                throw RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.Send);

            if (TryCommitSendLocked(value))
                return;

            parked = new Waiter(isSend: true, slot: slot) { Elem = value };
            Sendq.Enqueue(parked);

            // As Send: the park is entered under the lock that publishes the waiter.
            scope = Goroutine.ParkTwin(Bubble is null ? WaitReason.ChanSend : WaitReason.SynctestChanSend);
        }

        await slot;
        scope.Dispose();

        if (!parked.Ok)
            throw RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.SendWoken);
    }

    // M:N: Go's chanrecv for a hidden TWIN; see SendTwin. unseen: RecvUnseen's caller, a range, which shows the program no
    // value when the channel is closed and drained.
    internal GoTask<(T value, bool ok)> RecvTwin(bool unseen = false)
    {
        if (unseen ? RecvUnseen(out T value, out bool ok, block: false) : Recv(out value, out ok, block: false))
            return new GoTask<(T value, bool ok)>((value, ok));

        return RecvTwinSlow(unseen);
    }

    private async GoTask<(T value, bool ok)> RecvTwinSlow(bool unseen)
    {
        GoParkSlot slot = new();
        Waiter parked;
        Goroutine.ParkScope scope;

        lock (SyncRoot)
        {
            // Again under the lock that publishes the waiter: a send or a close may have landed since.
            if (TryCommitRecvLocked(out object? committed, out bool committedOk))
            {
                T received = committedOk ? (committed is null ? default! : (T)committed) : unseen ? default! : ClosedZero();
                return (received, committedOk);
            }

            parked = new Waiter(isSend: false, slot: slot);
            Recvq.Enqueue(parked);
            scope = Goroutine.ParkTwin(Bubble is null ? WaitReason.ChanReceive : WaitReason.SynctestChanReceive);
        }

        await slot;
        scope.Dispose();

        // As Recv's parked arm: woken by close, Elem is null and the receive yields the Go zero value.
        return (parked.Elem is not null ? (T)parked.Elem : unseen && !parked.Ok ? default! : ClosedZero(), parked.Ok);
    }

    private async Task awaitSend(Waiter parked, CancellationToken token)
    {
        await AwaitParked(parked, token).ConfigureAwait(false);

        if (!parked.Ok)
            throw RuntimeErrorPanic.SendOnClosedChannel(PanicFaultKind.SendWoken);
    }
}

/// <summary>
/// Per-thread STACK of pending receive commits carrying each select's committed RECEIVE result
/// from <c>builtin.select</c>/<c>trySelect</c> to the winning case's guard
/// (<c>case N when ch.ꟷᐳ(out v):</c>), which pops its own frame. A stack — not a single slot —
/// because the guard's out-argument TARGET expression is evaluated BEFORE the guard call, and
/// legal Go can run another select there (<c>case a[f()] = &lt;-ch:</c> where <c>f()</c> selects):
/// the inner select pushes and pops its own frame, so the outer select's committed value survives.
/// ONLY receive commits push frames (a send-case win pushes nothing — and must not touch the
/// stack, or it would destroy an outer frame mid-nest); the winning guard pops exactly the frame
/// whose channel core matches its own, so frames cannot be delivered to the wrong channel.
/// </summary>
/// <remarks>
/// <para>
/// Known residual (accepted, per the channels-redesign verification rounds): a panic or exception
/// unwinding between a select's commit (frame pushed) and the winning guard's consume (frame
/// popped) strands the frame on this thread's stack — and a select statement retried in a
/// panic/recover loop grows the stack WITHOUT BOUND, each stranded frame pinning its boxed
/// value — an accepted, benign memory residual. Frames are never MIS-consumed: every consume matches the top frame by
/// channel core, so a strand can never deliver its value to the wrong channel. A strand below the
/// top is inert (later selects stack and consume above it). A strand created ABOVE a live frame —
/// a panic recovered between an INNER select's commit and consume, inside an outer guard's target
/// expression — blocks the outer frame's consume: the outer guard's core match refuses the strand
/// and the outer select fires zero cases, abandoning the committed value exactly as the panic
/// abandoned the communication; wrong-value delivery remains impossible. Debug builds emit a
/// depth-growth warning (never a process-killing assert), the observable signature of stranding.
/// </para>
/// <para>
/// The stack must NEVER be capped: live depth is DYNAMIC, not textual — a single textual select
/// whose guard out-target expression RECURSES (each level committing a receive before the outer
/// consume) holds one live frame per recursion level, so live depth equals recursion depth and a
/// depth cap silently drops LIVE outer frames (the DeepSelectRecursion guard is the
/// counter-example that falsified an attempted depth-64 cap: 100-level recursion lost every
/// frame beyond the cap, zero-case-firing 36 selects with no assert — the empty-stack consume
/// branch is also the legitimate probe path). Live frames are inherently bounded by the call
/// stack; only STRANDS accumulate beyond it, and those are a benign memory residual.
/// </para>
/// </remarks>
internal static class SelectPending
{
    private struct Frame
    {
        internal ChanCore Core;
        internal object? Value;
        internal bool Ok;
    }

    private const int DepthWarnThreshold = 8;

    [ThreadStatic] private static Stack<Frame>? t_frames;

    /// <summary>Drops this thread's pending frames before a pooled thread runs its next goroutine.</summary>
    internal static void ResetThread() => t_frames = null;

    // M:N: exchanges this thread's pending frames with a goroutine's saved ones (Goroutine.Mount / Unmount).
    internal static void SwapMounted(ref object? saved)
    {
        object? mine = t_frames;
        t_frames = (Stack<Frame>?)saved;
        saved = mine;
    }

    /// <summary>Pushes a committed receive (called by the select runtime, exactly once per recv win).</summary>
    internal static void Push(ChanCore core, object? value, bool ok)
    {
        Stack<Frame> frames = t_frames ??= new Stack<Frame>();

        frames.Push(new Frame { Core = core, Value = value, Ok = ok });

        // Debug-only growth warning (power-of-two gate to avoid spam): legitimate nesting depth is
        // the number of selects currently mid-guard on this thread — reaching 8+ almost certainly
        // means frames are being stranded by exceptions between commit and consume (see remarks).
        if (frames.Count >= DepthWarnThreshold && (frames.Count & (frames.Count - 1)) == 0)
            Debug.WriteLine($"go2cs WARNING: select pending-frame depth reached {frames.Count} on thread {Environment.CurrentManagedThreadId} — frames may have been stranded by exceptions unwinding between a select commit and its winning guard");
    }

    /// <summary>
    /// Pops the pending receive for the winning guard's channel: consumes the TOP frame iff its
    /// core matches <paramref name="core"/> — an inner select's frames are balanced (pushed and
    /// popped within the guard's target-expression evaluation), so the matching frame is always on
    /// top when the winning guard runs. A mismatched top is a select-discipline violation
    /// (debug-asserted); in release the guard falls back to its non-blocking probe.
    /// </summary>
    internal static bool TryConsume(ChanCore? core, out object? value, out bool ok)
    {
        Stack<Frame>? frames = t_frames;

        if (core is null || frames is null || frames.Count == 0)
        {
            value = null;
            ok = false;
            return false;
        }

        Frame top = frames.Peek();

        if (!ReferenceEquals(top.Core, core))
        {
            Debug.Assert(false, "select pending frame does not match the winning guard's channel");
            value = null;
            ok = false;
            return false;
        }

        frames.Pop();
        value = top.Value;
        ok = top.Ok;
        return true;
    }
}

/// <summary>
/// The Go selectgo algorithm over <see cref="SelectOp"/> descriptors: nil channels are partitioned
/// out, all distinct cores are locked in Id order, a uniformly-random poll pass commits exactly one
/// ready op under the held locks, and otherwise one SelectState-linked waiter per case is parked
/// until a waker claims exactly one of them.
/// </summary>
internal static class SelectRuntime
{
    /// <summary>Blocking select: returns the ordinal of the single case that fired.</summary>
    internal static int Run(SelectOp[] ops)
    {
        int liveCount = CountLive(ops);

        if (liveCount == 0)
        {
            // select{} or every case on a nil channel: blocks forever — the standing
            // nil-channel deadlock-grace path (matches plain send/receive on nil).
            if (!channel.Wait(CancellationToken.None, reason: WaitReason.SelectNoCases))
                FatalReport.Deadlock(FatalError.DeadLock());

            return -1; // unreachable
        }

        bool allSynctest = AllCasesBubbled(ops);

        ChanCore[] lockOrder = BuildLockOrder(ops);
        int[] pollOrder = BuildPollOrder(ops, liveCount);

        LockAll(lockOrder);

        int committed = PollPassLocked(ops, pollOrder, lockOrder, ops.Length == 1 ? PanicFaultKind.Send : PanicFaultKind.Select);

        if (committed >= 0)
            return committed;

        // Nothing ready — park one waiter per live case, all sharing one SelectState.
        // The shared select state plus its completion semaphore.
        AllocationCounter.Count(2);
        SelectState sel = new();
        Waiter?[] waiters = AllocationCounter.NewArray<Waiter?>(ops.Length);

        // In pollOrder, never source order: several cases on ONE channel queue their waiters there in
        // this order, and the counterpart that arrives takes the head, so source order would hand case
        // 0 every parked select. Go enqueues in lockorder, which for one channel's cases derives from
        // its shuffled pollorder. pollOrder holds the live cases only.
        foreach (int i in pollOrder)
        {
            SelectOp op = ops[i];
            ChanCore core = op.Core!;

            // Waiter plus its park semaphore, once per live case — Go parks one sudog per case too.
            AllocationCounter.Count(2);
            Waiter waiter = new(op.IsSend, sel, i);

            if (op.IsSend)
            {
                waiter.Elem = op.SendValue;
                core.Sendq.Enqueue(waiter);
            }
            else
            {
                core.Recvq.Enqueue(waiter);
            }

            waiters[i] = waiter;
        }

        // Park = park, unlock, THEN wait. The park is entered while every case's channel lock is still
        // held (Go's selparkcommit unlocks only after the g is waiting), so a claimant can only ever
        // ready a parked goroutine. A waker that claimed us between the unlock and this wait has
        // already released the semaphore, so the wait returns immediately — no lost wakeup.
        // Go: a bubble member whose every (non-nil) case is a bubbled channel parks as "select
        // (durable)", which its bubble counts idle.
        using (Goroutine.Park(allSynctest && SyncTestBubble.Current is not null ? WaitReason.SynctestSelect : WaitReason.Select))
        {
            UnlockAll(lockOrder);
            sel.Park.Wait();
        }

        int winner = Volatile.Read(ref sel.Winner);

        // Re-lock and unregister the losing waiters. A waiter a waker already unlinked (the winner,
        // or a loser discarded on a failed claim) is a Remove no-op.
        LockAll(lockOrder);

        for (int i = 0; i < waiters.Length; i++)
        {
            Waiter? waiter = waiters[i];

            if (waiter is not null && i != winner)
                waiter.Queue?.Remove(waiter);
        }

        UnlockAll(lockOrder);

        Waiter won = waiters[winner]!;

        if (won.IsSend)
        {
            // A send-case win pushes no pending frame — and must not touch the stack: an OUTER
            // select's committed frame may be in flight when this select runs nested inside the
            // outer guard's target expression.
            if (!won.Ok)
                throw RuntimeErrorPanic.SendOnClosedChannel(ops.Length == 1 ? PanicFaultKind.SendWoken : PanicFaultKind.Select);
        }
        else
        {
            SelectPending.Push(ops[winner].Core!, won.Elem, won.Ok);
        }

        return winner;
    }

    // M:N: Run for a hidden TWIN. Everything up to the park is Run's own and synchronous, so the
    // channel locks are never held across an await; a select that must wait parks its waiters on one
    // GoParkSlot and the twin awaits it, which gives its carrier back instead of blocking it.
    internal static GoTask<int> RunTwin(SelectOp[] ops)
    {
        int liveCount = CountLive(ops);

        // select{} or every case on a nil channel blocks forever: the thread path, which hands the P away.
        if (liveCount == 0)
            return new GoTask<int>(Run(ops));

        bool allSynctest = AllCasesBubbled(ops);

        ChanCore[] lockOrder = BuildLockOrder(ops);
        int[] pollOrder = BuildPollOrder(ops, liveCount);

        LockAll(lockOrder);

        int committed = PollPassLocked(ops, pollOrder, lockOrder, ops.Length == 1 ? PanicFaultKind.Send : PanicFaultKind.Select);

        if (committed >= 0)
            return new GoTask<int>(committed);

        GoParkSlot slot = new();
        SelectState sel = new(slot);
        Waiter?[] waiters = AllocationCounter.NewArray<Waiter?>(ops.Length);

        foreach (int i in pollOrder)
        {
            SelectOp op = ops[i];
            ChanCore core = op.Core!;
            Waiter waiter = new(op.IsSend, sel, i);

            if (op.IsSend)
            {
                waiter.Elem = op.SendValue;
                core.Sendq.Enqueue(waiter);
            }
            else
            {
                core.Recvq.Enqueue(waiter);
            }

            waiters[i] = waiter;
        }

        // As Run: the park is entered while every case's channel lock is still held.
        Goroutine.ParkScope scope = Goroutine.ParkTwin(allSynctest && SyncTestBubble.Current is not null ? WaitReason.SynctestSelect : WaitReason.Select);
        UnlockAll(lockOrder);

        return RunTwinParked(ops, lockOrder, sel, waiters, slot, scope);
    }

    private static async GoTask<int> RunTwinParked(SelectOp[] ops, ChanCore[] lockOrder, SelectState sel, Waiter?[] waiters, GoParkSlot slot, Goroutine.ParkScope scope)
    {
        await slot;
        scope.Dispose();

        int winner = Volatile.Read(ref sel.Winner);

        // As Run: re-lock and unregister the losing waiters.
        LockAll(lockOrder);

        for (int i = 0; i < waiters.Length; i++)
        {
            Waiter? waiter = waiters[i];

            if (waiter is not null && i != winner)
                waiter.Queue?.Remove(waiter);
        }

        UnlockAll(lockOrder);

        Waiter won = waiters[winner]!;

        if (won.IsSend)
        {
            if (!won.Ok)
                throw RuntimeErrorPanic.SendOnClosedChannel(ops.Length == 1 ? PanicFaultKind.SendWoken : PanicFaultKind.Select);
        }
        else
        {
            // Pushed on the carrier that resumed the twin, into the mounted goroutine's own frames; the
            // winning case's guard pops it in the same step.
            SelectPending.Push(ops[winner].Core!, won.Elem, won.Ok);
        }

        return winner;
    }

    /// <summary>
    /// Non-blocking select (the <c>default:</c> form): the same poll pass as <see cref="Run"/> —
    /// uniformly-random single commit under the held locks — but never parks; returns -1 (the
    /// default sentinel) when no case is ready.
    /// </summary>
    internal static int TryRun(SelectOp[] ops)
    {
        int liveCount = CountLive(ops);

        if (liveCount == 0)
            return -1;

        // Go's selectgo checks before polling, with or without a default clause.
        AllCasesBubbled(ops);

        ChanCore[] lockOrder = BuildLockOrder(ops);
        int[] pollOrder = BuildPollOrder(ops, liveCount);

        LockAll(lockOrder);

        int committed = PollPassLocked(ops, pollOrder, lockOrder, ops.Length == 1 ? PanicFaultKind.SelectOneSend : PanicFaultKind.Select);

        if (committed >= 0)
            return committed;

        UnlockAll(lockOrder);
        return -1;
    }

    // Commits exactly one ready op scanning in pollOrder; returns its ordinal (having released all
    // locks) or -1 with the locks still held. A send case on a closed channel panics — Go panics
    // there even when the select has a default clause.
    private static int PollPassLocked(SelectOp[] ops, int[] pollOrder, ChanCore[] lockOrder, PanicFaultKind sendKind)
    {
        foreach (int i in pollOrder)
        {
            SelectOp op = ops[i];
            ChanCore core = op.Core!;

            if (op.IsSend)
            {
                if (core.Closed)
                {
                    UnlockAll(lockOrder);
                    throw RuntimeErrorPanic.SendOnClosedChannel(sendKind);
                }

                bool sent;

                // A commit may panic (a handoff across synctest bubbles), or .NET refuse it, which recover() catches
                // too: every lock is released before it escapes, as for the closed-channel panic above.
                try
                {
                    sent = core.TryCommitSendLocked(op.SendValue);
                }
                catch
                {
                    UnlockAll(lockOrder);
                    throw;
                }

                if (sent)
                {
                    UnlockAll(lockOrder);
                    return i; // a send-case win pushes no pending frame (and must not touch the stack)
                }
            }
            else
            {
                bool received;
                object? value;
                bool ok;

                try
                {
                    received = core.TryCommitRecvLocked(out value, out ok);
                }
                catch
                {
                    UnlockAll(lockOrder);
                    throw;
                }

                if (received)
                {
                    SelectPending.Push(core, value, ok);
                    UnlockAll(lockOrder);
                    return i;
                }
            }
        }

        return -1;
    }

    // Go's selectgo, before any lock: a case on a bubbled channel from a goroutine not in its bubble
    // is fatal ("select on synctest channel from outside bubble"; go1.26.9 runtime/select.go:179-183,
    // a panic for a caller in no bubble at 1.24); returns whether EVERY non-nil case is on a bubbled
    // channel. Nil cases are omitted from both questions, as Go omits them from its poll and lock
    // orders (COORD's addition 3): Server.Shutdown's select over a bubbled channel and
    // context.Background().Done() -- a nil channel -- still parks as "select (durable)".
    private static bool AllCasesBubbled(SelectOp[] ops)
    {
        bool all = true;

        foreach (SelectOp op in ops)
        {
            if (op.Core is not { } core)
                continue;

            if (core.Bubble is not null)
            {
                if (core.OutsideBubbleFault("select") is { } fault)
                    FatalReport.Fatal(fault, userFault: true);
            }
            else
            {
                all = false;
            }
        }

        return all;
    }

    private static int CountLive(SelectOp[] ops)
    {
        int liveCount = 0;

        foreach (SelectOp op in ops)
        {
            if (op.Core is not null)
                liveCount++;
        }

        return liveCount;
    }

    // Distinct cores in Id order — the total lock order. A select may list the same channel more
    // than once (send and receive cases on one channel), so cores are deduplicated.
    private static ChanCore[] BuildLockOrder(SelectOp[] ops)
    {
        List<ChanCore> cores = new(ops.Length);

        foreach (SelectOp op in ops)
        {
            if (op.Core is not null && !cores.Contains(op.Core))
                cores.Add(op.Core);
        }

        ChanCore[] lockOrder = cores.ToArray();
        Array.Sort(lockOrder, static (x, y) => x.Id.CompareTo(y.Id));
        return lockOrder;
    }

    // Fisher-Yates shuffle of the live case ordinals (Random.Shared is backed by a per-thread
    // generator) — Go picks uniformly at random among ready cases.
    private static int[] BuildPollOrder(SelectOp[] ops, int liveCount)
    {
        int[] pollOrder = new int[liveCount];
        int next = 0;

        for (int i = 0; i < ops.Length; i++)
        {
            if (ops[i].Core is not null)
                pollOrder[next++] = i;
        }

        for (int i = liveCount - 1; i > 0; i--)
        {
            int j = Random.Shared.Next(i + 1);
            (pollOrder[i], pollOrder[j]) = (pollOrder[j], pollOrder[i]);
        }

        return pollOrder;
    }

    private static void LockAll(ChanCore[] lockOrder)
    {
        foreach (ChanCore core in lockOrder)
            Monitor.Enter(core.SyncRoot);
    }

    private static void UnlockAll(ChanCore[] lockOrder)
    {
        for (int i = lockOrder.Length - 1; i >= 0; i--)
            Monitor.Exit(lockOrder[i].SyncRoot);
    }
}

/// <summary>
/// Represents a concurrency primitive that operates like a Go channel.
/// </summary>
/// <typeparam name="T">Target type for channel.</typeparam>
[System.Diagnostics.DebuggerDisplay("len = {Length}, cap = {Capacity}, closed = {IsClosed}")]
[System.Diagnostics.DebuggerTypeProxy(typeof(channel<>.DebugView))]
public struct channel<T> : IChannel<T>, IEnumerable<T>, ISupportMake<channel<T>>, ISelectableChannel, IGoReflectChannel, IGoEquatable
{
    // The debugger's view (DebuggerTypeProxy): Go's len and cap of the buffer, and whether it is closed.
    // Read without the channel's lock: a debugger's read must never wait on a goroutine it has stopped.
    internal sealed class DebugView(channel<T> value)
    {
        public nint Length => value.Length;

        public nint Capacity => value.Capacity;

        public bool Closed => value.IsClosed;
    }

    // The entire channel state lives in the heap core so struct copies share one channel (Go
    // channel values are references) and the zero value (all-null) is the NIL channel.
    private readonly ChanCore<T>? m_core;

    // The Go DIRECTION of the type this value was born with, when a source stamped one — cargo the
    // managed type cannot hold, since `chan T`, `chan<- T` and `<-chan T` all emit as one
    // channel<T>. It rides on the STRUCT and not on the core because direction belongs to the Go
    // TYPE rather than to the channel object: two values of different directions may share one
    // core, and the NIL channel of a directional type has no core at all yet still has a direction.
    // Deliberately OUTSIDE equality — Go compares channels by identity, so ==, Equals and the hash
    // all read the core alone (see the operators at the end of this type).
    private readonly ChanCargo? m_cargo;   // increment D: chain + elem dims in the byte enum's old slot

    /// <summary>
    /// Creates a new channel.
    /// </summary>
    /// <param name="size">
    /// Buffer capacity: 0 creates an unbuffered (rendezvous) channel; a positive value creates a
    /// buffered channel of that capacity — matching Go's <c>make(chan T[, size])</c>.
    /// </param>
    public channel(nint size)
    {
        // Go's makechan panics with runtime.plainError("makechan: size out of range"), which recover()
        // sees; the CLR's ArgumentOutOfRangeException and OverflowException here escaped it
        // (TestRuntimePanicWithRuntimeError).
        checkMakeChanSize(size);

        m_core = new ChanCore<T>(size);
    }

    // Go's makechan size predicate (runtime/chan.go), plus the one bound Go does not have. Go rejects a
    // negative size, and a buffer whose byte size (elem.Size_ * size) overflows or exceeds
    // maxAlloc - hchanSize (1<<48 less the 96-byte hchan on amd64): plainError "makechan: size out of
    // range". A size Go ACCEPTS but a managed ring buffer cannot hold (more than Array.MaxLength
    // elements; a zero-size element has no memory bound in Go at all) is a NAMED, recoverable panic:
    // ChanCore keeps an int-sized buffer, and widening it is not worth a platform bound. The element's
    // Go size is read only above 65536 elements: below that, passing 1<<48 would need an element over
    // 4 GiB, which no managed value can be. A type whose Go size is not derivable (an array whose
    // length the managed type does not carry) takes only the managed bound.
    private static void checkMakeChanSize(nint size)
    {
        if (size < 0)
            throw RuntimeErrorPanic.MakeChanSizeOutOfRange();

        if (size <= 65536)
            return;

        if (GoReflect.TryGoSizeOf(typeof(T), null, out nuint elemSize) && elemSize != 0 &&
            (ulong)size > (MakeChanMaxAlloc - MakeChanHchanSize) / elemSize)
            throw RuntimeErrorPanic.MakeChanSizeOutOfRange();

        if (size > Array.MaxLength)
            throw RuntimeErrorPanic.MakeChanSizeBeyondManagedBuffer(size);
    }

    private const ulong MakeChanMaxAlloc = 1UL << 48;

    private const ulong MakeChanHchanSize = 96;

    /// <summary>
    /// Creates a new channel of a DIRECTIONAL Go channel type — <c>make(chan&lt;- T[, size])</c>
    /// or <c>make(&lt;-chan T[, size])</c>.
    /// </summary>
    /// <param name="size">Buffer capacity, exactly as <see cref="channel{T}(nint)"/>.</param>
    /// <param name="direction">The Go direction of the type being made.</param>
    /// <remarks>
    /// The direction is carried for the reflection bridge only; every channel OPERATION stays
    /// unrestricted here, because Go's own type checker already refused the illegal ones in the
    /// source the converter read. Taking it as a SECOND parameter is load-bearing: a
    /// single-parameter enum overload would make the corpus-wide <c>new channel&lt;T&gt;(0)</c>
    /// ambiguous, since C# converts the literal 0 to any enum type — so the make form always
    /// spells both.
    /// </remarks>
    public channel(nint size, GoChanDir direction)
    {
        checkMakeChanSize(size);

        m_core = new ChanCore<T>(size);
        m_cargo = ChanCargo.Of(direction);
    }

    // The NIL channel of a directional type: the zero VALUE of `chan<- T` / `<-chan T`, which is
    // still a value whose Go type has a direction. It is what a struct field's initializer and a
    // `new(chan<- T)` take, and it is the reason the direction cannot live on the core.
    private channel(GoChanDir direction, NilType _)
    {
        m_core = null;
        m_cargo = ChanCargo.Of(direction);
    }

    /// <summary>
    /// Gets the NIL send-only channel — the zero value of Go's <c>chan&lt;- T</c>, carrying the
    /// direction its type has.
    /// </summary>
    public static channel<T> SendOnly => new(GoChanDir.Send, nil);

    /// <summary>
    /// Gets the NIL receive-only channel — the zero value of Go's <c>&lt;-chan T</c>, carrying the
    /// direction its type has.
    /// </summary>
    public static channel<T> RecvOnly => new(GoChanDir.Recv, nil);

    // A live channel value re-stamped with a directional Go type — the SAME core (so Go's identity
    // and every operation survive), a different direction. It is what a live-copy NARROWING emits
    // (`var s <-chan T = ch`): the converter renders the bidirectional source and wraps it here, so
    // the reflection bridge reads the narrowed direction off the value instead of the bidirectional
    // one the source was born with. The construction-shaped positions (make/zero/new/nil-cast)
    // stamp at birth through the other constructors; this is the one position where the value
    // already exists and only its TYPE narrows.
    /// <summary>
    /// Returns this channel value re-stamped with the given directional Go type — the same core,
    /// a different <see cref="Direction"/>. The live-copy narrowing carrier. Only the head changes: a
    /// <c>chan (&lt;-chan int)</c> narrows to <c>&lt;-chan (&lt;-chan int)</c>, and an array element keeps its length.
    /// </summary>
    public channel<T> WithDirection(GoChanDir direction)
    {
        return new channel<T>(m_core, ChanCargo.WithHead(m_cargo, direction));
    }

    /// <summary>
    /// Returns this channel value narrowed to Go's receive-only <c>&lt;-chan T</c>: the converter's spelling of
    /// <c>WithDirection(GoChanDir.Recv)</c>. (<see cref="RecvOnly"/> is the NIL receive-only channel, so the
    /// narrowing reads <c>As</c>.)
    /// </summary>
    public channel<T> AsRecvOnly() => WithDirection(GoChanDir.Recv);

    /// <summary>
    /// Returns this channel value narrowed to Go's send-only <c>chan&lt;- T</c>: the converter's spelling of
    /// <c>WithDirection(GoChanDir.Send)</c>. (<see cref="SendOnly"/> is the NIL send-only channel, so the
    /// narrowing reads <c>As</c>.)
    /// </summary>
    public channel<T> AsSendOnly() => WithDirection(GoChanDir.Send);

    /// <summary>
    /// Gets the Go direction of this value's channel type, or <see cref="GoChanDir.Unstamped"/>
    /// when no source stamped one — which the reflection bridge reports as bidirectional.
    /// </summary>
    public GoChanDir Direction => m_cargo?.Head ?? GoChanDir.Unstamped;

    /// <summary>
    /// Whether this value's Go type has the direction <paramref name="want"/>: the test a type assertion or a type switch
    /// arm to an unnamed channel type makes once the managed type has matched, since <c>chan T</c>, <c>&lt;-chan T</c> and
    /// <c>chan&lt;- T</c> are one <c>channel&lt;T&gt;</c>. An unstamped value is bidirectional. For a target whose
    /// element is itself a channel, see <see cref="HasDirections"/>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public bool HasDirection(GoChanDir want) => ChanCargo.HasHead(m_cargo, want);

    /// <summary>
    /// Whether this value's Go type has the direction chain <paramref name="want"/>, outermost first: the test for a
    /// target whose element is a channel, <c>chan (&lt;-chan int)</c> against <c>chan chan int</c>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public bool HasDirections(params GoChanDir[] want) => ChanCargo.HasChain(m_cargo, want);

    /// <summary>
    /// Whether this value's Go type has the direction chain <paramref name="want"/> and its element the array lengths
    /// <paramref name="dims"/> and <paramref name="keyDims"/>: the test for a target such as <c>&lt;-chan [2]int</c>.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public bool HasDirections(ReadOnlySpan<GoChanDir> want, ReadOnlySpan<nint> dims = default, ReadOnlySpan<nint> keyDims = default) =>
        ChanCargo.HasChain(m_cargo, want) && GoReflect.AssertedDimsAgree(this, dims, keyDims);

    /// <summary>The unified channel-value cargo (increment D), or <c>null</c> when unstamped.</summary>
    public ChanCargo? Cargo => m_cargo;

    private channel(ChanCore<T>? core, ChanCargo? cargo)
    {
        m_core = core;
        m_cargo = cargo;
    }

    /// <summary>
    /// Creates a channel carrying the unified cargo, the <c>make</c> position of a channel whose
    /// element is itself a channel or an array (increment D). A scalar direction still takes the
    /// <see cref="GoChanDir"/> constructor, byte for byte as before.
    /// </summary>
    public channel(nint size, ChanCargo? cargo)
    {
        // This make form had no size check at all: a negative size built a core with a negative
        // buffer size where Go panics.
        checkMakeChanSize(size);

        m_core = new ChanCore<T>(size, cargo?.ElemDims);
        m_cargo = cargo;
    }

    /// <summary>The NIL channel of a Go channel type carrying the unified cargo: a zero var, a field zero, a nil conversion.</summary>
    public static channel<T> Nil(ChanCargo? cargo) => new((ChanCore<T>?)null, cargo);

    /// <summary>The same core with a different cargo, the live-copy narrowing carrier, cargo-wide.</summary>
    public channel<T> WithCargo(ChanCargo? cargo)
    {
        // reflect.MakeChan makes the channel first and stamps it here.
        m_core?.SetElemDims(cargo?.ElemDims);

        return new channel<T>(m_core, cargo);
    }

    // reflect.Value.Convert's re-stamp between channel types (GoReflect.WithChanCargo; trim stage 3c-1), compiled for every
    // channel type the program has.
    object IGoReflectChannel.ReflectWithCargo(ChanCargo? cargo) => WithCargo(cargo);

    bool IGoReflectChannel.IsNilWithoutDirection => m_core is null && m_cargo?.DirChain is null;

    /// <summary>
    /// Gets the capacity of the channel (0 for an unbuffered or nil channel) — Go's <c>cap()</c>.
    /// A synchronous TIMER channel reports 0 despite its physical buffer (see
    /// <see cref="IChannelTimer"/>).
    /// </summary>
    public nint Capacity => m_core is null || m_core.HidesBuffer ? 0 : m_core.Dataqsiz;

    /// <summary>
    /// Gets the count of buffered items in the channel — Go's <c>len()</c> (0 for an unbuffered or
    /// nil channel). A synchronous TIMER channel reports 0 whatever its buffer holds (see
    /// <see cref="IChannelTimer"/>).
    /// </summary>
    public nint Length => m_core is null || m_core.HidesBuffer ? 0 : m_core.Qcount;

    /// <summary>
    /// Gets a flag that determines if the channel is unbuffered.
    /// </summary>
    /// <remarks>
    /// This is the channel's PHYSICAL shape — whether a send can complete with no receiver present
    /// — so a synchronous timer channel reports <c>false</c> even though its <see cref="Capacity"/>
    /// is masked to 0. Go exposes no such property (only <c>cap()</c>), and conflating the two
    /// would have a timer channel claim rendezvous behavior it does not have.
    /// </remarks>
    public bool IsUnbuffered => m_core is null || m_core.Dataqsiz == 0;

    /// <summary>
    /// Gets the channel's stable address-order token (see <see cref="IChannel.PointerOrderToken"/>):
    /// the shared core's identity, so every struct copy and every boxing of one channel reports
    /// the same token (a nil channel reports 0) — the property that makes ordering channels by
    /// <c>reflect.Value.Pointer()</c> self-consistent, exactly like Go addresses.
    /// </summary>
    public nuint PointerOrderToken => m_core is null ? 0 : ManagedPointerTokens.IdentityToken(m_core);

    /// <summary>
    /// Gets a flag that determines if the channel is closed.
    /// </summary>
    /// <remarks>
    /// A NIL channel is the struct's ZERO value, so the core is null. Go treats a nil channel as
    /// never closed and never ready — it is not an error to ASK about one (os/exec's Start polls
    /// context.Background().Done(), which IS a nil channel).
    /// </remarks>
    public bool IsClosed => m_core is not null && m_core.Closed;

    /// <summary>
    /// Gets the select-case descriptor registering a RECEIVE on this channel with
    /// <c>builtin.select</c>. A nil channel registers a never-ready descriptor.
    /// </summary>
    public SelectOp Receiving => new(m_core, isSend: false, sendValue: null);

    // The non-generic ISelectableChannel bridge (reflect.Select via GoReflect.RunSelect): the SAME
    // SelectOp construction as Sending/Receiving above, reached without T in hand. The boxed
    // sendValue rides the descriptor exactly as Sending's typed value does (SelectOp.SendValue is
    // object?, so the engine handles both identically); a nil channel (null m_core) mints a
    // never-ready descriptor, matching Sending/Receiving.
    SelectOp ISelectableChannel.SelectOpFor(bool isSend, object? sendValue) => new(m_core, isSend, sendValue);

    /// <summary>
    /// Closes the channel.
    /// </summary>
    public void Close()
    {
        if (m_core is null)
            throw RuntimeErrorPanic.CloseOfNilChannel();

        m_core.Close();
    }

    /// <summary>
    /// Installs <paramref name="timer"/> as this channel's owning timer — Go's
    /// <c>c.timer = &amp;t.timer</c> in <c>runtime.newTimer</c>.
    /// </summary>
    /// <param name="timer">Owning timer.</param>
    /// <remarks>
    /// Must be called before the channel is handed to anyone else and before the timer is armed:
    /// Go treats <c>hchan.timer</c> as immutable ("set after make(chan) but before any channel
    /// operations") and reads it without the channel lock. Attaching twice, or to a channel with no
    /// buffer, is the caller's bug — Go throws on the latter too.
    /// </remarks>
    /// <remarks>
    /// The field is deliberately NOT volatile, and that is safe only because of the order above:
    /// the write happens while the channel is still private to its creator, and the creator then
    /// publishes it through a lock (package <c>time</c> arms the timer under its heap lock before
    /// storing the channel in the <c>Timer</c>/<c>Ticker</c>), so the release/acquire pair carries
    /// the write. Generalizing this hook to attach an owner AFTER a channel is in use would need a
    /// fence here.
    /// </remarks>
    public void AttachTimer(IChannelTimer timer)
    {
        ArgumentNullException.ThrowIfNull(timer);

        if (m_core is null)
            throw new PanicException("invalid timer channel: nil channel");

        if (m_core.Dataqsiz == 0)
            throw new PanicException("invalid timer channel: no capacity");

        if (m_core.Timer is not null)
            throw new PanicException("invalid timer channel: timer already attached");

        m_core.Timer = timer;
    }

    /// <summary>
    /// Removes every buffered value, reporting whether any were removed — Go's
    /// <c>timerchandrain</c>.
    /// </summary>
    /// <returns><c>true</c> if at least one buffered value was discarded.</returns>
    /// <remarks>
    /// This REVOKES values already accepted by the channel, so it is only sound for a channel whose
    /// producer owns it exclusively — the timer channel behind a <c>Timer</c>/<c>Ticker</c>, whose
    /// <c>Stop</c>/<c>Reset</c> must leave no tick from before the call receivable after it. A nil
    /// channel has nothing to drain and reports <c>false</c>.
    /// </remarks>
    public bool DrainBuffer()
    {
        return m_core is not null && m_core.DrainBuffer();
    }

    /// <summary>
    /// Attempt to send an item to channel.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <returns>
    /// <c>true</c> if value was sent; otherwise,
    /// <c>false</c> as send would have blocked.
    /// </returns>
    /// <remarks>
    /// This method will not block. A send on a CLOSED channel panics (Go semantics — even when the
    /// channel is full); a NIL channel is never ready.
    /// </remarks>
    public bool TrySend(in T value)
    {
        return m_core is not null && m_core.Send(value, block: false);
    }

    /// <summary>
    /// Sends an item to channel.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <remarks>
    /// Blocks the current thread until the value is delivered: an unbuffered channel waits for a
    /// receiver (rendezvous), a full buffered channel waits for space.
    /// </remarks>
    public void Send(in T value)
    {
        // Sending to a nil channel blocks forever
        if (m_core is null)
        {
            if (channel.Wait(CancellationToken.None, reason: WaitReason.ChanSendNilChan))
                return;

            FatalReport.Deadlock(FatalError.DeadLock());
            return;
        }

        m_core.Send(value, block: true);
    }

    /// <summary>
    /// Sends an item to channel.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <remarks>
    /// <para>
    /// Blocks the current thread until the value is delivered (see <see cref="Send(in T)"/>).
    /// </para>
    /// <para>
    /// Defines a Go style channel Send operation.
    /// </para>
    /// </remarks>
    public void ᐸꟷ(in T value)
    {
        Send(value);
    }

    // M:N: the hidden twins of Send and Receive, which a twin awaits. A send or receive that must
    // wait gives its carrier back instead of blocking it. A nil channel blocks forever, so it takes the
    // thread path.
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public GoTask Sendꞏtwin(T value)
    {
        if (m_core is null)
        {
            Send(value);
            return default;
        }

        return m_core.SendTwin(value);
    }

    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public GoTask<T> Receiveꞏtwin()
    {
        if (m_core is null)
            return new GoTask<T>(Receive());

        GoTask<(T value, bool ok)> pending = m_core.RecvTwin();

        return pending.IsCompletedSuccessfully ? new GoTask<T>(pending.Result.value) : ReceiveTwinSlow(pending);
    }

    private static async GoTask<T> ReceiveTwinSlow(GoTask<(T value, bool ok)> pending)
    {
        return (await pending).value;
    }

    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public GoTask<(T value, bool ok)> Receiveꞏtwin(bool _)
    {
        if (m_core is null)
        {
            (T val, bool ok) = Receive(_);
            return new GoTask<(T value, bool ok)>((val, ok));
        }

        // The converter always hands ꟷ, false. The twin of a range hands true (TwinGenerator.Lowering.cs).
        return m_core.RecvTwin(unseen: _);
    }

    // The hidden twin of the send operator method, which a generated twin awaits (B2).
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public GoTask ᐸꟷꞏtwin(T value)
    {
        return Sendꞏtwin(value);
    }

    /// <summary>
    /// Gets the select-case descriptor registering a SEND of <paramref name="value"/> on this
    /// channel with <c>builtin.select</c>.
    /// </summary>
    /// <param name="value">Value to send (captured now — Go evaluates send operands before choosing a case).</param>
    /// <returns>Send-case descriptor.</returns>
    public SelectOp Sending(in T value)
    {
        return new SelectOp(m_core, isSend: true, sendValue: value);
    }

    /// <summary>
    /// Gets the select-case descriptor registering a SEND of <paramref name="value"/> on this
    /// channel with <c>builtin.select</c>.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꓸꓸꓸ"/>.</param>
    /// <returns>Send-case descriptor.</returns>
    /// <remarks>
    /// Defines a Go style channel <see cref="Sending"/> select registration.
    /// </remarks>
    public SelectOp ᐸꟷ(in T value, NilType _)
    {
        return Sending(value);
    }

    /// <summary>
    /// Attempts to send a value to the channel without blocking.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <returns><c>true</c> if a value was sent; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// Defines a Go style channel non-blocking <see cref="Sent"/> operation — the guard emitted for
    /// a <c>select</c> send case that has a <c>default:</c> clause. Mirrors the receive side's
    /// <see cref="ꟷᐳ(out T)"/>.
    /// </remarks>
    public bool ᐸꟷ(in T value, bool _)
    {
        return Sent(value);
    }

    void IChannel.Send(object value)
    {
        Send((T)value);
    }

    /// <summary>
    /// Attempts to send a value to the channel without blocking.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <returns><c>true</c> if a value was sent; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// <para>
    /// The send-side mirror of <see cref="Received(out T)"/>: this both PROBES readiness and, when
    /// ready, performs the send. A <c>select</c> send case that has a <c>default:</c> clause lowers
    /// to a guarded <c>case ᐧ when ch.Sent(value):</c> label, and the guard is the only place the
    /// operation can happen — a guard that merely asked whether the channel was ready would take
    /// the case and never deliver the value.
    /// </para>
    /// <para>
    /// Deferring to <see cref="TrySend(in T)"/> keeps ONE non-blocking send implementation, so Go's
    /// rules fall out by construction: a CLOSED channel panics (a closed FULL channel is not
    /// send-ready, yet Go still panics rather than taking the <c>default:</c>), and a NIL channel
    /// is never ready, so its case is never chosen.
    /// </para>
    /// </remarks>
    public bool Sent(in T value)
    {
        return TrySend(value);
    }

    /// <summary>
    /// Attempts to remove an item from channel.
    /// </summary>
    /// <param name="value">Returned value.</param>
    /// <returns>
    /// <c>true</c> if value was received; otherwise,
    /// <c>false</c> as receive would have blocked.
    /// </returns>
    /// <remarks>
    /// This method will not block. A closed channel drains its buffered values first, then reports
    /// <c>false</c> once empty (use <see cref="Received(out T)"/> for the guard form that reports
    /// the closed zero-value receive as taken).
    /// </remarks>
    public bool TryReceive(out T value)
    {
        if (m_core is null)
        {
            value = default!;
            return false;
        }

        return m_core.RecvUnseen(out value, out bool ok, block: false) && ok;
    }

    /// <summary>
    /// Removes an item from channel.
    /// </summary>
    /// <remarks>
    /// If the channel is empty, method will block the current thread until a value is sent to the
    /// channel; a receive on a closed empty channel returns the zero value.
    /// </remarks>
    /// <returns>Value received.</returns>
    public T Receive()
    {
        // Receiving from a nil channel blocks forever
        if (m_core is null)
        {
            if (channel.Wait(CancellationToken.None, reason: WaitReason.ChanReceiveNilChan))
                return default!;

            FatalReport.Deadlock(FatalError.DeadLock());
            return default!;
        }

        m_core.Recv(out T value, out _, block: true);
        return value;
    }

    /// <summary>
    /// Removes an item from channel.
    /// </summary>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <returns>
    /// Received value and boolean result reporting whether the communication succeeded which is
    /// <c>true</c> if the value received was delivered by a successful send operation; otherwise,
    /// <c>false</c> if a zero value was generated because the channel is closed AND drained — a
    /// closed channel yields its remaining buffered values with <c>ok == true</c> first (Go's
    /// drain-before-zero comma-ok semantics).
    /// </returns>
    /// <remarks>
    /// <para>
    /// If the channel is empty, method will block the current thread until a value is sent to the channel.
    /// </para>
    /// <para>
    /// Defines a Go style channel <see cref="channel{T}.Receive()"/> operation.
    /// </para>
    /// </remarks>
    public (T val, bool ok) Receive(bool _)
    {
        // Receiving from a nil channel blocks forever
        if (m_core is null)
        {
            if (channel.Wait(CancellationToken.None, reason: WaitReason.ChanReceiveNilChan))
                return (default!, false);

            FatalReport.Deadlock(FatalError.DeadLock());
            return (default!, false);
        }

        m_core.Recv(out T value, out bool ok, block: true);
        return (value, ok);
    }

    /// <summary>
    /// Receives a value without blocking the calling thread: the awaitable form of <see cref="Receive()"/>,
    /// for a C# caller that must not block (a UI thread, a request handler).
    /// </summary>
    /// <param name="cancellationToken">Ends the wait; a canceled receive took no value.</param>
    /// <returns>
    /// A task for the value received; a receive on a closed, drained channel completes with the zero value.
    /// </returns>
    /// <remarks>
    /// <para>
    /// The same channel operation as <see cref="Receive()"/>, not a wrapper around it: a pending receive
    /// waits in the channel's own receive queue, beside any blocked goroutine, so Go's rules hold
    /// unchanged. An unbuffered channel is a rendezvous, waiters are served first in, first out, a closed
    /// channel drains its buffer before it reads as the zero value, and a nil channel never becomes ready.
    /// No thread waits: the task completes when a sender, a close or the token claims the waiter.
    /// </para>
    /// <para>
    /// Cancellation is all or nothing. Whichever of a waker and the token claims the waiter first
    /// decides, so a canceled receive took no value, and a receive that took one is never reported
    /// canceled. A token canceled before the call performs no receive at all.
    /// </para>
    /// <para>
    /// On a channel made inside a <c>testing/synctest</c> bubble the task faults with a
    /// <see cref="PanicException"/>: a bubble tracks its goroutines' parks, and an awaited operation has none.
    /// </para>
    /// </remarks>
    public Task<T> ReceiveAsync(CancellationToken cancellationToken = default)
    {
        Task<(T val, bool ok)> received = ReceiveAsync(true, cancellationToken);

        return received.IsCompletedSuccessfully ? Task.FromResult(received.Result.val) : valueOf(received);

        static async Task<T> valueOf(Task<(T val, bool ok)> task)
        {
            return (await task.ConfigureAwait(false)).val;
        }
    }

    /// <summary>
    /// Receives a value without blocking the calling thread, with Go's comma-ok result: the awaitable
    /// form of <see cref="Receive(bool)"/>.
    /// </summary>
    /// <param name="_">Overload discriminator for the comma-ok result, <see cref="ꟷ"/>.</param>
    /// <param name="cancellationToken">Ends the wait; a canceled receive took no value.</param>
    /// <returns>
    /// A task for the value received and whether a send delivered it: <c>(zero, false)</c> once the channel
    /// is closed and drained.
    /// </returns>
    /// <remarks>See <see cref="ReceiveAsync(CancellationToken)"/>, which this is with the comma-ok result.</remarks>
    public Task<(T val, bool ok)> ReceiveAsync(bool _, CancellationToken cancellationToken = default)
    {
        // Receiving from a nil channel blocks forever: only the token ends it.
        if (m_core is null)
            return nilChannelWait<(T val, bool ok)>(cancellationToken);

        return m_core.RecvAsync(cancellationToken);
    }

    /// <summary>
    /// Sends a value without blocking the calling thread: the awaitable form of <see cref="Send(in T)"/>.
    /// </summary>
    /// <param name="value">Value to send.</param>
    /// <param name="cancellationToken">Ends the wait; a canceled send delivered nothing.</param>
    /// <returns>
    /// A task that completes once the value is delivered: on an unbuffered channel when a receiver takes
    /// it, on a buffered one when it is in the buffer.
    /// </returns>
    /// <remarks>
    /// The same channel operation as <see cref="Send(in T)"/>, in the channel's own send queue (see
    /// <see cref="ReceiveAsync(CancellationToken)"/> for the rules and for cancellation). A send on a closed
    /// channel panics as in Go, through the task, whether the channel was closed before the call or while
    /// the send waited.
    /// </remarks>
    public Task SendAsync(T value, CancellationToken cancellationToken = default)
    {
        // Sending to a nil channel blocks forever: only the token ends it.
        if (m_core is null)
            return nilChannelWait<bool>(cancellationToken);

        return m_core.SendAsync(value, cancellationToken);
    }

    // A nil channel's operation never completes; a cancelable token ends it as canceled.
    private static async Task<TResult> nilChannelWait<TResult>(CancellationToken token)
    {
        await Task.Delay(Timeout.Infinite, token).ConfigureAwait(false);
        return default!;
    }

    /// <summary>
    /// Attempts to receive a value from the channel — the guard emitted for a <c>select</c>
    /// receive case.
    /// </summary>
    /// <param name="value">Output parameter for received value.</param>
    /// <returns><c>true</c> if a value was received; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// When a <c>select</c>/<c>trySelect</c> committed a receive on this channel on this thread,
    /// the pending frame is popped here (matched by channel core — an inner select nested in the
    /// guard's target expression pushes and pops its own frames, so this channel's frame is on top
    /// when the winning guard runs). Otherwise this is a non-blocking probe: an OPEN empty channel
    /// is NOT ready, while a CLOSED drained channel IS ready with the zero value (Go semantics).
    /// </remarks>
    public bool Received(out T value)
    {
        if (SelectPending.TryConsume(m_core, out object? pending, out _))
        {
            value = pending is null ? m_core!.ClosedZero() : (T)pending;
            return true;
        }

        if (m_core is null)
        {
            value = default!;
            return false;
        }

        return m_core.Recv(out value, out _, block: false);
    }

    /// <summary>
    /// Attempts to receive a value from the channel and boolean flag indicating if the value was
    /// delivered by a send — the guard emitted for a comma-ok <c>select</c> receive case.
    /// </summary>
    /// <param name="value">Output parameter for received value.</param>
    /// <param name="ok">
    /// <c>true</c> if the value was delivered by a send; <c>false</c> for the zero value of a
    /// closed AND drained channel (buffered values drain with <c>ok == true</c> first).
    /// </param>
    /// <returns><c>true</c> if a receive committed; otherwise, <c>false</c>.</returns>
    public bool Received(out T value, out bool ok)
    {
        if (SelectPending.TryConsume(m_core, out object? pending, out ok))
        {
            value = pending is null ? m_core!.ClosedZero() : (T)pending;
            return true;
        }

        if (m_core is null)
        {
            value = default!;
            ok = false;
            return false;
        }

        return m_core.Recv(out value, out ok, block: false);
    }

    /// <summary>
    /// Attempts to receive a value from the channel.
    /// </summary>
    /// <param name="value">Output parameter for received value.</param>
    /// <returns><c>true</c> if a value was received; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// Defines a Go style channel Receive operation.
    /// </remarks>
    /// <seealso cref="ᐸꟷ{T}(channel{T})"/>.
    public bool ꟷᐳ(out T value)
    {
        return Received(out value);
    }

    /// <summary>
    /// Attempts to receive a value from the channel and boolean flag indicating if
    /// the value was delivered by a send.
    /// </summary>
    /// <param name="value">Output parameter for received value.</param>
    /// <param name="ok">Boolean flag indicating if the value was delivered by a send.</param>
    /// <returns><c>true</c> if a receive committed; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// Defines a Go style channel Receive operation.
    /// </remarks>
    /// <seealso cref="ᐸꟷ{T}(channel{T})"/>.
    public bool ꟷᐳ(out T value, out bool ok)
    {
        return Received(out value, out ok);
    }

    object IChannel.Receive()
    {
        return Receive()!;
    }

    bool IChannel.Sent(object value)
    {
        return Sent((T)value);
    }

    bool IChannel.Received(out object value)
    {
        if (Received(out T receivedValue))
        {
            value = receivedValue!;
            return true;
        }

        value = null!;
        return false;
    }

    // The typed-channel forms of Go's runtime chanrecv/chansend, which is what makes the comma-ok
    // bit exact for the reflection bridge: the interface's default implementation has to compose
    // Receive()/Received() and cannot tell a closed channel's zero value from a delivered one.
    // Blocking on a NIL channel is Go's "blocks forever", which Receive(bool) already honors
    // (golib's deadlock detector is the managed answer to Go's fatal all-goroutines-asleep); a
    // NON-blocking receive on one is simply never ready.
    bool IChannel.ChanRecv(out object value, out bool ok, bool block)
    {
        // Not Receive: reflect knows the element's length from its own type, and sizes a closed channel's zero itself.
        if (block && m_core is not null)
        {
            m_core.RecvUnseen(out T received, out ok, block: true);
            value = received!;
            return true;
        }

        if (block)
        {
            (T never, ok) = Receive(true);
            value = never!;
            return true;
        }

        if (m_core is null)
        {
            value = null!;
            ok = false;
            return false;
        }

        bool selected = m_core.RecvUnseen(out T v, out ok, block: false);
        value = selected ? v! : null!;
        return selected;
    }

    bool IChannel.ChanSend(object value, bool block)
    {
        if (!block)
            return TrySend((T)value!);

        Send((T)value!);
        return true;
    }

    /// <summary>
    /// Returns an enumerator that iterates through the collection — Go's <c>for range ch</c>:
    /// blocks for each value and terminates when the channel is closed and drained.
    /// </summary>
    /// <returns>An enumerator that can be used to iterate through the collection.</returns>
    public IEnumerator<T> GetEnumerator()
    {
        // Ranging over a nil channel blocks forever
        if (m_core is null)
        {
            if (channel.Wait(CancellationToken.None, reason: WaitReason.ChanReceiveNilChan))
                yield break;

            FatalReport.Deadlock(FatalError.DeadLock());
            yield break;
        }

        while (m_core.RecvUnseen(out T value, out bool ok, block: true) && ok)
            yield return value;
    }

    IEnumerator IEnumerable.GetEnumerator()
    {
        return GetEnumerator();
    }

    // Stylistic support for channel send operation: "ch <- 12" becomes "ch <<= 12"
    // This option is not used by default since it incurs an unnecessary assignment
    // since "ch <<= 12" is equivalent to "ch = ch << 12"
    public static channel<T> operator <<(channel<T> source, T value)
    {
        source.Send(value);
        return source;
    }

    // From Go spec: Two channel values are equal if they were created by the same call to make or if both have value nil.
    // Go's == through an interface (builtin.AreEqual) compares the DYNAMIC TYPE first, and chan T, <-chan T and chan<- T
    // are three types that emit as this one: so here, and only here, the carried directions must agree as well. The
    // typed operator below stays identity alone, as Go's `r == c` over a <-chan int and a chan int is. The hash is left
    // to the core: values this calls unequal may share one, which a map tolerates.
    bool IGoEquatable.GoEquals(object? other) =>
        other is channel<T> value && this == value &&
        (ChanCargo.SameDirections(m_cargo?.DirChain, value.m_cargo?.DirChain) || m_cargo is { DirectionUnknown: true } || value.m_cargo is { DirectionUnknown: true });

    public static bool operator ==(channel<T> left, channel<T> right)
    {
        return ReferenceEquals(left.m_core, right.m_core);
    }

    // Equals/GetHashCode restate that spec rule for the boxed and dictionary-keyed routes
    // (GoEqualityComparer, reflect.DeepEqual, a channel used as a map key), which reach a struct
    // through ValueType and would otherwise compare every FIELD — sweeping in m_direction, which is
    // type cargo and not identity. Two nil channels of different Go directions are still the same
    // channel value, and a narrowed view is still the channel it narrowed.
    public override bool Equals(object? obj)
    {
        return obj is channel<T> other && this == other;
    }

    public override int GetHashCode()
    {
        return m_core is null ? 0 : System.Runtime.CompilerServices.RuntimeHelpers.GetHashCode(m_core);
    }

    // What Go's %v prints for a channel: its address, the same token reflect's Pointer() answers for it
    // (so fmt and anything formatting through ToString agree), and <nil> for the nil channel. The
    // debugger shows len, cap and closed instead (DebuggerDisplay).
    public override string ToString()
    {
        return m_core is null ? "<nil>" : $"0x{PointerOrderToken:x}";
    }

    public static bool operator !=(channel<T> left, channel<T> right)
    {
        return !(left == right);
    }

    // Enable comparisons between nil and channel struct
    public static bool operator ==(channel<T> value, NilType nil)
    {
        return value == default(channel<T>);
    }

    public static bool operator !=(channel<T> value, NilType nil)
    {
        return !(value == nil);
    }

    public static bool operator ==(NilType nil, channel<T> value)
    {
        return value == nil;
    }

    public static bool operator !=(NilType nil, channel<T> value)
    {
        return value != nil;
    }

    public static implicit operator channel<T>(NilType nil)
    {
        return default;
    }

    /// <inheritdoc />
    public static channel<T> Make(nint p1 = 0, nint p2 = -1)
    {
        return new channel<T>(p1);
    }
}

[EditorBrowsable(EditorBrowsableState.Never)] public static class channel
{
    public const int DeadLockDetectionTimeout = 200;

    /// <summary>
    /// Blocks an operation on a nil channel (or a <c>select</c> with no live case): FOREVER for an
    /// uncancelable token, returning <c>false</c> only once the process is provably deadlocked (the
    /// caller reports it); <c>true</c> only if a cancelable <paramref name="token"/> was canceled first.
    /// <paramref name="timeout"/> is the period between deadlock checks.
    /// </summary>
    /// <remarks>
    /// <paramref name="reason"/> is the park accounting a traceback reads while the grace elapses.
    /// Go has a distinct wait reason for each of these shapes — <c>chan receive (nil chan)</c>,
    /// <c>chan send (nil chan)</c>, <c>select (no cases)</c> — and a goroutine that is about to be
    /// declared deadlocked is exactly the one a dump is being taken to diagnose, so the caller names
    /// which. It is optional only so the parameter can be added without disturbing the existing
    /// <paramref name="timeout"/> default; every in-tree caller passes one.
    /// </remarks>
    public static bool Wait(CancellationToken token, int timeout = DeadLockDetectionTimeout, WaitReason reason = WaitReason.Zero)
    {
        // Inside a synctest bubble a nil-channel op or `select {}` blocks FOREVER, durably, as Go's
        // does: the bubble counts the member idle and its Run reports "deadlock: all goroutines in
        // bubble are blocked" (a recoverable panic in the root) -- the deadlock-grace fatal below would
        // instead end the process from a member. Nothing ever releases the gate: the bubble wakes only
        // its root or its Wait caller, and neither parks here.
        if (!token.CanBeCanceled && SyncTestBubble.Current is not null &&
            reason is WaitReason.ChanReceiveNilChan or WaitReason.ChanSendNilChan or WaitReason.SelectNoCases)
        {
            using (Goroutine.Park(reason))
                Goroutine.WaitOnParkGate();

            return false;
        }

        // A forever wait captures its goroutine's frames on its own thread BEFORE it counts as parked, so
        // no poller can find every goroutine blocked while one of them has no frames to report.
        if (!token.CanBeCanceled && Goroutine.IsForeverWait(reason))
            Goroutine.CaptureForeverWaitStack(reason);

        using (Goroutine.Park(reason))
        {
            // A FOREVER wait parks forever, as Go's does, and reports the deadlock only when Go's
            // checkdead would and the managed runtime can prove it: every user goroutine, main included,
            // in a forever wait, and no timer pending (Goroutine.AllGoroutinesForeverBlocked). Checked
            // every `timeout`, so a main goroutine blocked alone still reports after the first period.
            // The thread is a background thread: when main returns, the process exits around it.
            if (!token.CanBeCanceled && Goroutine.IsForeverWait(reason))
            {
                while (true)
                {
                    Thread.Sleep(timeout);

                    if (Goroutine.AllGoroutinesForeverBlocked())
                        return false;
                }
            }

            // Plain timed wait — every nil-channel op funnels here, so no per-call throwaway
            // SemaphoreSlim. An uncancelable token with no forever reason is a sleep.
            if (!token.CanBeCanceled)
            {
                Thread.Sleep(timeout);
                return false;
            }

            return token.WaitHandle.WaitOne(timeout);
        }
    }
}
