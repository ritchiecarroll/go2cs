// GoNativeCall.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.ExceptionServices;

namespace go.golib;

/// <summary>How a native call is expected to behave, for the scheduler's handoff (Go's entersyscall forms).</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public enum NativeCallHint
{
    /// <summary>Go's <c>entersyscall</c>: the call may block; a long one has its P retaken.</summary>
    MayBlock,

    /// <summary>Go's <c>entersyscallblock</c>: the call is known to block; its P is handed off at once.</summary>
    Blocks
}

/// <summary>
/// The one native-call transition seam: Go's <c>entersyscall</c> / <c>exitsyscall</c>, and <c>cgocallbackg</c>'s pair
/// for a callback, for every native call converted code makes (docs/phase4/DESIGN-native-call-seam.md).
/// </summary>
/// <remarks>
/// <para>
/// <b>Advanced: also the consumer contract.</b> C# that blocks in its own native call brackets it with
/// <see cref="Enter"/> and <see cref="Exit"/> (docs/KnownIssues.md, the M:N section), so the M:N scheduler sees the block.
/// Hidden from completion, and frozen (PublicSurface.golib.txt, [mn-frozen]): a change needs a recorded decision.
/// </para>
/// <para>
/// <b>Who calls it.</b> A native-call funnel's bottom (or the runtime's entersyscall family, for a funnel whose Go
/// original goes through it) calls <see cref="Enter"/> immediately before the native call and <see cref="Exit"/> in a
/// <c>finally</c> after it. A native-to-managed entry point calls <see cref="ReenterManaged"/> before any Go code runs
/// and <see cref="ReturnToNative"/> in a <c>finally</c> before control returns. A call that cannot block and cannot
/// call back (Go's <c>RawSyscall</c> class, every <c>[SuppressGCTransition]</c> binding) never calls it (§7.1).
/// </para>
/// <para>
/// <b>errno.</b> The caller reads the error the call left (a <c>SetLastError</c> stub, <c>GetLastSystemError</c>)
/// BETWEEN the native return and <see cref="Exit"/>. Exit is free to run managed code, and under M:N to wait for a P
/// (§4.3).
/// </para>
/// <para>
/// <b>Exactly once per transition.</b> Each goroutine keeps one depth: even while it runs managed code, odd while it
/// is inside a native call. <see cref="Enter"/> and <see cref="ReenterManaged"/> add one, <see cref="Exit"/> and
/// <see cref="ReturnToNative"/> subtract one, and each refuses the parity it does not expect. So a transition entered
/// twice (a funnel and the runtime family both entering) fails by name instead of double-counting (COORD, Q2). The
/// depth lives on the goroutine, never in a thread-static (§12.1), and a thread with no goroutine identity is inert.
/// </para>
/// <para>
/// <b>Under today's 1:1 model</b> there is no P to release, so a transition does golib's blocked accounting
/// (the marks <see cref="Goroutine.EnterBlocked"/> / <see cref="Goroutine.ExitBlocked"/> make, which it COMPOSES over:
/// those also mark the execution tracer's waits, which are not native calls) and nothing else. It reads the current
/// goroutine once per transition.
/// </para>
/// <para>
/// <b>Under the M:N scheduler</b> (GO2CS_MN=1), a multiplexed goroutine that enters with <see cref="NativeCallHint.Blocks"/>
/// hands its P off at once, as Go's <c>entersyscallblock</c> does, and the matching <see cref="Exit"/> takes one back
/// before Go code runs on. <see cref="NativeCallHint.MayBlock"/> keeps the P, and the scheduler's monitor retakes it from a
/// call that lasts two of its ticks (DESIGN-mn-n5-invisible-blocking.md 3b).
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoNativeCall
{
    /// <summary>The calling goroutine enters a native call: Go's <c>entersyscall</c>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void Enter(NativeCallHint hint = NativeCallHint.MayBlock)
    {
        if (Goroutine.Current is not { } goroutine)
            return;

        if ((goroutine.m_nativeDepth & 1) != 0)
            throw OutOfOrder(goroutine, nameof(Enter), "already inside a native call");

        goroutine.m_nativeDepth++;
        goroutine.EnterBlockedOn();

        // M:N (N5 3b): a call known to block gives its P away now. GoScheduler.Enabled is a static readonly, so with the
        // scheduler off this branch is gone.
        if (GoScheduler.Enabled && hint == NativeCallHint.Blocks && goroutine.IsMultiplexed && GoScheduler.EnterBlocked())
            goroutine.m_nativeHandedOff = true;
    }

    /// <summary>The native call <see cref="Enter"/> opened has returned: Go's <c>exitsyscall</c>.</summary>
    /// <remarks>
    /// It may throw (DESIGN-native-call-seam §14, the owner's OQ-1 ruling): when an <c>//export</c> callback of this call
    /// panicked, <see cref="CallbackPanicked"/> recorded the panic, and it is rethrown here with its original trace, after
    /// the depth and P bookkeeping, so the goroutine is left as a returning call leaves it.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void Exit()
    {
        if (Goroutine.Current is not { } goroutine)
            return;

        if ((goroutine.m_nativeDepth & 1) == 0)
            throw OutOfOrder(goroutine, nameof(Exit), "not inside a native call");

        goroutine.m_nativeDepth--;
        goroutine.ExitBlockedOn();

        // The P a Blocks call gave away is taken back before Go code runs on.
        if (GoScheduler.Enabled && goroutine.m_nativeHandedOff)
        {
            goroutine.m_nativeHandedOff = false;
            GoScheduler.ExitBlocked();
        }

        // Last, after the bookkeeping (§14): a callback of this call that panicked rethrows here.
        if (goroutine.m_callbackPanic is not null)
            DrainCallbackPanic(goroutine);
    }

    /// <summary>Native code calls back into Go: <c>cgocallbackg</c>'s <c>exitsyscall</c>.</summary>
    public static void ReenterManaged()
    {
        if (Goroutine.Current is not { } goroutine)
            return;

        if ((goroutine.m_nativeDepth & 1) == 0)
            throw OutOfOrder(goroutine, nameof(ReenterManaged), "not inside a native call");

        goroutine.m_nativeDepth++;
        goroutine.ExitBlockedOn();

        // M:N (N5 3b, F1): the callback runs Go code, so it takes back the P a Blocks call gave away, as cgocallbackg's
        // exitsyscall does. The flag is cleared here, so the outer Exit takes nothing; the callback's ReturnToNative is
        // the MayBlock form (reentersyscall is entersyscall), and the rest of the outer call holds this P until the
        // monitor retakes it. Each EnterBlocked meets exactly one ExitBlocked, at any nesting depth.
        if (GoScheduler.Enabled && goroutine.m_nativeHandedOff)
        {
            goroutine.m_nativeHandedOff = false;
            GoScheduler.ExitBlocked();
        }
    }

    /// <summary>The callback <see cref="ReenterManaged"/> opened returns to native code: <c>cgocallbackg</c>'s <c>reentersyscall</c>.</summary>
    public static void ReturnToNative()
    {
        if (Goroutine.Current is not { } goroutine)
            return;

        if ((goroutine.m_nativeDepth & 1) != 0 || goroutine.m_nativeDepth == 0)
            throw OutOfOrder(goroutine, nameof(ReturnToNative), "not inside a callback from a native call");

        goroutine.m_nativeDepth--;
        goroutine.EnterBlockedOn();
    }

    /// <summary>
    /// An <c>//export</c> callback's thunk begins (cgo Phase 5): false when the C call that called back already holds a
    /// recorded panic, and the thunk then returns C's zero value and runs no Go code; true when the thunk goes on to
    /// cross into Go, through the runtime family's callback crossing (<c>runtime.syscallCallbackEnter</c>, which calls
    /// <see cref="ReenterManaged"/> and moves the goroutine's status, as Go's <c>cgocallbackg</c> does).
    /// </summary>
    /// <remarks>
    /// A thread with no goroutine identity, or a goroutine not inside a native call, is not a same-thread callback: the
    /// program ends by name. The short-circuit is answered before the crossing, so it never waits for a P
    /// (DESIGN-cgo-phase5-same-thread §9, condition 4).
    /// </remarks>
    public static bool EnterCallback(string export)
    {
        Goroutine? goroutine = Goroutine.Current;

        // TransitionDepth reads -1 with no goroutine, and -1 is odd: the null test comes first (§9's trap).
        if (goroutine is null || (goroutine.m_nativeDepth & 1) == 0)
            FatalReport.Fatal($"cgo callback to {export} on a thread go2cs did not enter C from (cgo Phase 5 takes same-thread callbacks only)", userFault: false);

        return goroutine.m_callbackPanic is null || goroutine.m_callbackPanicDepth != goroutine.m_nativeDepth;
    }

    /// <summary>
    /// The Go function an <c>//export</c> thunk called threw: the exception (a panic, a runtime error, Goexit, any) is
    /// recorded for the C call that called back, and <see cref="Exit"/> rethrows it when that call returns.
    /// </summary>
    public static void CallbackPanicked(Exception exception)
    {
        Goroutine goroutine = Goroutine.Current!;

        // One slot covers nesting, so it is empty here: an inner record drained when the inner call returned.
        if (goroutine.m_callbackPanic is not null)
            FatalReport.Fatal($"go2cs: a callback panic recorded over one not yet rethrown (transition depth {goroutine.m_nativeDepth})", userFault: false);

        goroutine.m_callbackPanic = ExceptionDispatchInfo.Capture(exception);
        goroutine.m_callbackPanicDepth = goroutine.m_nativeDepth - 1;
    }

    /// <summary>
    /// An <c>//export</c> thunk's return to C failed (the runtime family's crossing back refused, which is a go2cs
    /// defect): nothing may throw past the thunk's <c>[UnmanagedCallersOnly]</c> frame, so the program ends by name.
    /// </summary>
    [DoesNotReturn]
    public static void CallbackReturnFailed(Exception exception) =>
        FatalReport.Fatal(exception.Message, userFault: false);

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void DrainCallbackPanic(Goroutine goroutine)
    {
        // Only the call the panic belongs to rethrows it: the call at the depth Exit just closed.
        if (goroutine.m_callbackPanicDepth != goroutine.m_nativeDepth + 1)
            return;

        ExceptionDispatchInfo panic = goroutine.m_callbackPanic!;

        goroutine.m_callbackPanic = null;
        panic.Throw();
    }

    /// <summary>The calling goroutine's transition depth (§12.3), or -1 on a thread with no goroutine identity.</summary>
    public static int TransitionDepth => Goroutine.Current is { } goroutine ? goroutine.m_nativeDepth : -1;

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static PanicException OutOfOrder(Goroutine goroutine, string operation, string state) =>
        new($"go2cs: GoNativeCall.{operation} on goroutine {goroutine.Id}, which is {state} (transition depth {goroutine.m_nativeDepth})");
}
