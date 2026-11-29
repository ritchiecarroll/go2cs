// GoCgoCallback.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.ExceptionServices;

namespace go.golib;

/// <summary>
/// The <c>//export</c> thunk's half of cgo Phase 5 (docs/phase4/DESIGN-cgo-phase5-same-thread.md): the same-thread check,
/// the short-circuit of a C call that holds a recorded panic, the record itself, and the fatal end of a crossing that
/// fails. The converter emits the thunk; nothing else calls these.
/// </summary>
/// <remarks>
/// <para>
/// The thunk, in order: <see cref="Enter"/>; the runtime family's callback crossing (<c>runtime.syscallCallbackEnter</c>,
/// which runs <see cref="GoNativeCall.ReenterManaged"/> and moves the goroutine's status, as <c>cgocallbackg</c> does);
/// the arguments and the Go function, whose every exception goes to <see cref="Panicked"/>; then the crossing back. A
/// throw from either crossing is a go2cs defect that must not leave the <c>[UnmanagedCallersOnly]</c> frame, so it ends
/// the program by name (<see cref="CrossingFailed"/>).
/// </para>
/// <para>
/// The recorded panic is rethrown by <see cref="GoNativeCall.Exit"/> when the C call that called back returns
/// (DESIGN-native-call-seam §14, the owner's OQ-1 ruling). Generated plumbing, so tier 2 (docs/PublicSurface.md): G's
/// ruling on Phase 5 keeps it off the frozen <see cref="GoNativeCall"/> surface (COORD 20261128T234702Z).
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoCgoCallback
{
    /// <summary>
    /// An <c>//export</c> thunk begins: false when the C call that called back already holds a recorded panic, and the
    /// thunk then returns C's zero value and runs no Go code; true when the thunk goes on to cross into Go.
    /// </summary>
    /// <remarks>
    /// A thread with no goroutine identity, or a goroutine not inside a native call, is not a same-thread callback: the
    /// program ends by name. The short-circuit is answered before the crossing, so it never waits for a P
    /// (DESIGN-cgo-phase5-same-thread §9, condition 4).
    /// </remarks>
    public static bool Enter(string export)
    {
        if (SameThreadRefusal(export) is { } refusal)
            FatalReport.Fatal(refusal, userFault: false);

        Goroutine goroutine = Goroutine.Current!;

        return goroutine.m_callbackPanic is null || goroutine.m_callbackPanicDepth != goroutine.m_nativeDepth;
    }

    /// <summary>
    /// <see cref="Enter"/>'s same-thread check, as the text the program ends with, or null for a same-thread callback: the
    /// calling thread holds a goroutine that is inside a native call. Separate so a test reads the refusal without the
    /// fatal end, which exits the process.
    /// </summary>
    public static string? SameThreadRefusal(string export)
    {
        Goroutine? goroutine = Goroutine.Current;

        // TransitionDepth reads -1 with no goroutine, and -1 is odd: the null test comes first (§9's trap).
        return goroutine is null || (goroutine.m_nativeDepth & 1) == 0
            ? $"cgo callback to {export} on a thread go2cs did not enter C from (cgo Phase 5 takes same-thread callbacks only)"
            : null;
    }

    /// <summary>
    /// The Go function an <c>//export</c> thunk called threw: the exception (a panic, a runtime error, Goexit, any) is
    /// recorded for the C call that called back, and <see cref="GoNativeCall.Exit"/> rethrows it when that call returns.
    /// </summary>
    public static void Panicked(Exception exception)
    {
        Goroutine goroutine = Goroutine.Current!;

        // One slot covers nesting, so it is empty here: an inner record drained when the inner call returned.
        if (goroutine.m_callbackPanic is not null)
            FatalReport.Fatal($"go2cs: a callback panic recorded over one not yet rethrown (transition depth {goroutine.m_nativeDepth})", userFault: false);

        goroutine.m_callbackPanic = ExceptionDispatchInfo.Capture(exception);
        goroutine.m_callbackPanicDepth = goroutine.m_nativeDepth - 1;
    }

    /// <summary>
    /// The runtime family's crossing into Go or back to C threw, in an <c>//export</c> thunk: a go2cs defect, and nothing
    /// may throw past the thunk's <c>[UnmanagedCallersOnly]</c> frame, so the program ends by name.
    /// </summary>
    [DoesNotReturn]
    public static void CrossingFailed(string export, Exception exception) =>
        FatalReport.Fatal($"cgo callback to {export}: the crossing between C and Go failed: {exception.Message}", userFault: false);
}
