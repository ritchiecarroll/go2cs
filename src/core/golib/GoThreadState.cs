// GoThreadState.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Runtime.ExceptionServices;

namespace go;

/// <summary>
/// One thread's panic and defer state: the panic slots <see cref="GoFuncRoot"/> exposes and the panic
/// sequences <see cref="GoFrame.Run"/> keeps for runtime's captureCallers, held in ONE per-thread object.
/// </summary>
/// <remarks>
/// <para>
/// WHY ONE HOLDER. Every deferring <see cref="GoFrame.Run"/> reads and writes this state, on the normal
/// return too: the claim, the handled and recoverable panics (saved and restored), and the sequence depth.
/// As five <c>ThreadLocal&lt;T&gt;</c> slots plus a <c>[ThreadStatic]</c> depth, each access paid its own
/// thread-local lookup, and <c>ThreadLocal.Value</c> is by far the costlier kind; the depth alone measured
/// about 2.3 ns per deferring call on <c>mu.Lock(); defer mu.Unlock()</c>, Go's commonest idiom. Here a
/// Run fetches the holder once and works on plain fields.
/// </para>
/// <para>
/// PER THREAD, exactly as the <c>ThreadLocal</c> slots were: a goroutine is a thread, a coroutine's body
/// runs on its own coro thread with its own holder, and a pooled thread's next goroutine starts clean
/// (<see cref="ResetThread"/>, from <see cref="GoFuncRoot.ResetThread"/>). A caller may keep the holder in
/// a local across calls it makes: synchronous code never changes threads under it.
/// </para>
/// </remarks>
internal sealed class GoThreadState
{
    [ThreadStatic] private static GoThreadState? t_current;

    /// <summary>This thread's holder, created on first use.</summary>
    internal static GoThreadState Current
    {
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        get => t_current ?? Create();
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static GoThreadState Create() => t_current = new GoThreadState();

    // M:N: exchanges this thread's holder with a goroutine's saved one (Goroutine.Mount / Unmount).
    internal static void SwapMounted(ref GoThreadState? saved) => (saved, t_current) = (t_current, saved);

    // The panic slots (see GoFuncRoot for what each one means).
    internal PanicException? CapturedPanic;
    internal PanicException? HandledPanic;
    internal PanicException? UnclaimedPanic;
    internal ExceptionDispatchInfo? InFlightForeign;
    internal PanicException? RecoverablePanic;

    // Set just before a deferred call whose callee calls recover() runs, and taken (read and cleared) by that
    // callee's first line: Go's "called directly by the deferred function" rule (GoFrame.TakeDeferredCall).
    internal bool DeferredCallPending;

    // The function that defer named, while DeferredCallPending is set: no other function may take the mark.
    internal Delegate? DeferredCallee;

    // Set by GoFrame.Capture when a deferring frame's catch takes a Goexit the MAIN goroutine raised, and taken by that
    // frame's Run, which raises it again once its deferred calls have run (docs/DESIGN-goexit-main.md).
    internal bool MainGoexitCaught;

    // The panic sequences (see GoFrame): how many deferring Runs are live on this thread, and the entries a
    // panic writes, allocated on the first panic and reused.
    internal int SequenceDepth;
    internal GoFrame.Sequence[]? Sequences;

    // Whether this goroutine counts in Go's runningPanicDefers (golib.MainExit): set when a panic starts running
    // its deferred calls, cleared once no panic is in flight on the thread, when the goroutine ends, or when its
    // fatal report begins.
    internal bool RunningPanicDefers;

    // This OS thread's ThreadCpuTime token, taken the first time a panic counts it (MainExit) and kept: a token names
    // the THREAD, so a pooled thread's next goroutine reuses it. 0 until then, and where the OS has no seam.
    internal long CpuTimeToken;
    internal bool CpuTimeTokenTaken;

    /// <summary>Clears this thread's state before a pooled thread runs its next goroutine; a thread with no holder has nothing to clear.</summary>
    internal static void ResetThread() { if (t_current is { } state) state.Reset(); }

    private void Reset()
    {
        CapturedPanic = null;
        HandledPanic = null;
        UnclaimedPanic = null;
        InFlightForeign = null;
        RecoverablePanic = null;
        DeferredCallPending = false;
        DeferredCallee = null;
        MainGoexitCaught = false;
        SequenceDepth = 0;

        if (Sequences is { } entries)
            Array.Clear(entries);
    }
}
