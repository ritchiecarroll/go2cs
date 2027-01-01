// Goroutine.cs - Gbtc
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
// - ParkCore, Ready, Count, UserCount: INSPIRED BY src/runtime/proc.go, Go 1.26.11, funcs gopark, goready, gcount.
//   The same park and ready accounting and goroutine count.
// - the goroutine record, scopes, profile labels and the rest: original go2cs code.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Globalization;
using System.Runtime.CompilerServices;
using System.Threading;

namespace go.golib;

/// <summary>
/// A goroutine's IDENTITY, and the ROOT where the body of every Go <c>go</c> statement begins and
/// ends.
/// </summary>
/// <remarks>
/// <para>
/// Every <c>builtin.goǃ</c> overload dispatches through <see cref="Start"/>, so the root's policy is
/// stated exactly once instead of being duplicated across the arity overloads. That funnel is also
/// what makes the EXECUTOR a single method body: <see cref="Start"/> gives each goroutine its own
/// dedicated thread, so a parked goroutine can never delay a not-yet-started one.
/// </para>
/// <para>
/// <b>Reused once finished.</b> The thread is dedicated for the goroutine's whole life, and REUSED after
/// it (<see cref="GoroutineThreadPool"/>), the way Go reuses an M: a finished goroutine's thread waits
/// briefly for the next one instead of exiting, because creating a thread costs ~100 µs and does not get
/// faster with more creators. A goroutine that finds no idle thread gets a new one, exactly as before, so
/// reuse changes the cost of a <c>go</c> statement and never its capacity. Nothing of a goroutine survives
/// on its thread into the next (GoroutineThreadState, whose census GolibTests' ThreadStateCensusTests keeps
/// complete), and a goroutine that exits locked to its thread (<c>runtime.LockOSThread</c>) takes the
/// thread with it, as Go's does.
/// </para>
/// <para>
/// <b>Why not the ThreadPool.</b> Goroutines used to be <c>ThreadPool.QueueUserWorkItem</c> work
/// items. A goroutine that parks — an unbuffered rendezvous, a full buffer, a blocked select, a
/// <c>WaitGroup</c>, a sleep — blocks its thread for as long as it is parked, so on a SHARED pool
/// every parked goroutine subtracted one unit of capacity from the goroutines that had not started
/// yet. The pool answers a capacity shortfall with heuristics (hill-climbing injection at roughly
/// one thread per second, gated on ~1s of continuous starvation, fighting a ~20s idle-retirement
/// timeout), and those heuristics — not parking latency — were the whole cost: a 1000-goroutine
/// rendezvous storm drained in pool-sized waves, and <c>internal/singleflight</c>'s
/// <c>TestDoAndForgetUnsharedRace</c> spent 28.7 MINUTES climbing that ladder for work Go finishes
/// in 0.04s. A thread per goroutine makes capacity equal demand by construction: there is no queue,
/// no floor and no inference to get wrong. See <c>docs/phase4/DESIGN-cooperative-scheduler.md</c>
/// §1 for the measured ladder and §4 for the mechanisms priced against each other.
/// </para>
/// <para>
/// <b>What this is not.</b> Not an M:N scheduler. The CLR offers no stack switching, so a go2cs
/// goroutine is, and remains, a thread for its whole life — every thread-affinity invariant golib
/// relies on (the Goexit gate, <c>recover()</c>'s slots, <c>GoFrame</c>'s <c>ref struct</c> defer
/// frames, <c>procPin</c>'s shard id, the high-resolution sleep timer) holds by construction
/// because the body still runs start-to-finish on one thread. The cost is that OS threads bound
/// this model at roughly 10⁴ concurrent goroutines rather than Go's 10⁶ — a documented divergence,
/// smaller than the one it replaces.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed partial class Goroutine
{
    /// <summary>
    /// Environment variable overriding <see cref="StackReserve"/>.
    /// </summary>
    public const string StackReserveVariable = "GO2CS_GOROUTINE_STACK";

    /// <summary>
    /// Environment variable overriding <see cref="BoundedStackReserve"/>.
    /// </summary>
    public const string BoundedStackReserveVariable = "GO2CS_GOROUTINE_BOUNDED_STACK";

    // Go goroutine stacks GROW (to ~1GB on 64-bit), so deeply recursive code is legal Go, while a
    // .NET thread's stack is a FIXED reservation whose overflow is uncatchable and kills the whole
    // process. A reservation is ADDRESS SPACE, not memory — pages commit on demand — so 256MB buys
    // Go-scale headroom at no real cost: 10⁴ goroutines reserve ~2.5TB of a 64-bit process's 128TB,
    // and it is the live THREAD count, never the reserve, that bounds this model.
    //
    // Deliberately SEPARATE from the converted-test host's per-test thread reserve
    // (testing/TestExecution.cs). That one sizes ONE thread per test and answers "how deep does a
    // TEST BODY recurse"; this one is multiplied by the goroutine count and answers "how deep does a
    // GOROUTINE body recurse". The two are not required to agree and nothing should unify them — a
    // host that needs deeper test stacks must not drag every goroutine's reservation up with it, and
    // the multipliers differ by orders of magnitude. GO2CS_GOROUTINE_STACK overrides this one alone.
    private const int DefaultStackReserve = 256 * 1024 * 1024;

    private static readonly int s_stackReserve = ResolveStackReserve(StackReserveVariable, DefaultStackReserve);

    // The reservation for a goroutine the converter proved cannot recurse (GoStack.Bounded): its depth is bounded by its
    // call graph, so it needs no Go-scale headroom. Measured with ParkStorm, 100,000 goroutines parked at once on R-LAPTOP
    // (Windows x64, Release, 2026-10-26): 1 MiB 67 s, 4 MiB 66 s, 16 MiB 70 s, 64 MiB 86 s, 256 MiB 361 s to park --
    // 16 MiB costs nothing measurable over the CLR's own 1 MiB default and leaves sixteen times its headroom for a deep
    // but finite call chain. Never more than the default reservation, so an override that shrinks that one (0 included,
    // the framework default) shrinks this one too.
    private const int DefaultBoundedStackReserve = 16 * 1024 * 1024;

    private static readonly int s_boundedStackReserve = BoundedReserve(
        ResolveStackReserve(BoundedStackReserveVariable, DefaultBoundedStackReserve), s_stackReserve);

    // The live-goroutine REGISTRY. The set answers "which goroutines exist" for the consumers this
    // unblocks (runtime.NumGoroutine, the deadlock detector, Goexit option A — none of which land
    // here); the count is carried separately because ConcurrentDictionary.Count takes every lock and
    // is O(buckets), which is the wrong shape for something a program may poll.
    private static readonly ConcurrentDictionary<long, Goroutine> s_live = new();
    private static long s_nextId;
    private static int s_count;

    // How many of s_count are SYSTEM goroutines (IsSystem) -- Go's sched.ngsys, the term gcount
    // subtracts so that runtime.NumGoroutine reports user goroutines only.
    private static int s_systemCount;

    // The MAIN goroutine -- the entry RegisterMainGoroutine minted on the thread that first touched
    // golib. Held by reference so a host can run its "main" on a thread other than that one
    // (EnterAsMain): the identity is the registry entry, not the thread, and it is minted exactly
    // once per process.
    private static Goroutine? s_main;

    // The identity of the goroutine running on this thread (getg(), in Go's terms), or null on a thread running no Go code
    // (BCL callbacks, the timer service thread, the finalizer). A thread-bound goroutine is thread-affine, so this is the
    // natural root; a multiplexed one (M:N) sets it at Mount and takes it, with its other state, at Unmount (SwapLogicalState).
    [ThreadStatic]
    private static Goroutine? t_current;

    // The last exception that escaped a goroutine root on this thread, and the goroutine it escaped, marked by
    // Observed in the first pass while t_current still names it. The second pass disposes the root's scope, which
    // clears t_current, BEFORE golib's backstop reports the crash on this same thread; the report reads this pair
    // instead (Crashing). Keyed on the exception because a host may run a root inline and catch what escapes it
    // (GolibTests does), and a later report on that thread is about a different panic. A pooled thread drops the
    // pair before its next goroutine.
    [ThreadStatic]
    private static Exception? t_escaped;

    [ThreadStatic]
    private static Goroutine? t_escapedFrom;

    private static readonly bool s_escapedReset = GoroutineThreadState.Register(static () => t_escaped = null);
    private static readonly bool s_escapedFromReset = GoroutineThreadState.Register(static () => t_escapedFrom = null);

    // The containment policy, when a HOST installed one. Only ever assigned non-null, so a root
    // whose filter observed a policy can never find it gone by the time the handler runs.
    private static Action<Exception>? s_containment;

    // The panic observer, when a HOST installed one. Read once per escaping panic and never cleared.
    private static Action<PanicException>? s_panicObserver;

    private Goroutine(long id, bool isMain, System.Reflection.MethodBase? creator, CodeOffset creatorOffset, long parentId, System.Reflection.MethodBase? entry,
        System.Reflection.MethodBase? systemBasis)
    {
        Id = id;
        IsMain = isMain;
        Creator = creator;
        CreatorOffset = creatorOffset;
        ParentId = parentId;
        Entry = entry;
        IsSystem = !isMain && IsSystemCreator(systemBasis ?? entry ?? creator);
    }

    // Why this goroutine is parked, or WaitReason.Zero when it is not — Go's gp.waitreason, and the
    // WHOLE of this goroutine's park accounting. Held as an int because Volatile has no enum
    // overload; written only by this goroutine's own thread (inside Park/ParkScope.Dispose) and read
    // by any thread rendering a traceback, which is why both sides go through Volatile: a stale
    // reason would read as a goroutine parked for something it has already finished waiting on.
    //
    // ONE field, not two. The obvious shape — a State enum plus a reason beside it — can represent
    // "parked, no reason" and "running, reason chan receive", neither of which is a thing, and it
    // doubles the writes on a path that is taken every time any Go program blocks. Encoding the
    // state IN the reason (Zero means running) makes the two facts one fact, costs exactly one store
    // to park and one to unpark, and is what Go's own traceback does at the printing site:
    // goroutineheader prints the status word and OVERRIDES it with gp.waitreason.String() whenever
    // the status is _Gwaiting (runtime/traceback.go).
    //
    // The READIED bit (ReadiedFlag) rides in the same field for the same reason: "woken by its
    // waker, not yet resumed" is a fact about a PARKED goroutine, so it can only ever sit beside a
    // nonzero reason, and a separate field could say "readied" of a running goroutine. See Ready.
    private int m_waitReason;

    // Set on m_waitReason by the WAKER (Ready), cleared when the goroutine's outermost park scope
    // ends. Above every WaitReason value; Reason masks it off.
    private const int ReadiedFlag = 1 << 30;

    // The managed id of the thread running this goroutine now, 0 while none is: set where a thread
    // takes the identity (Adopt, EnterAsMain, RegisterMainGoroutine) and cleared where it gives it up.
    // The execution tracer reads it to state a running goroutine in its own M's batch.
    private int m_threadId;

    /// <summary>The managed id of the thread running this goroutine, or 0 while no thread is.</summary>
    internal int ThreadId => Volatile.Read(ref m_threadId);

    // Go's m.lockedExt as golib can see it: runtime.LockOSThread minus runtime.UnlockOSThread on this goroutine. The
    // count itself lives on the converted runtime's m, which golib cannot read; runtime's hand-owned pair mirrors each
    // change here (NoteLockOSThread). Written only by this goroutine's own thread. MainThread reads the main
    // goroutine's count before main starts: Go runs main on the startup thread when an init function locked it there.
    private int m_lockedExternal;

    /// <summary>Whether this goroutine has called runtime.LockOSThread more often than runtime.UnlockOSThread.</summary>
    internal bool LockedToThread => Volatile.Read(ref m_lockedExternal) > 0;

    /// <summary>runtime.LockOSThread on the calling goroutine (runtime's hand-owned body calls this beside Go's own).</summary>
    internal static void NoteLockOSThread()
    {
        if (t_current is { } current)
        {
            Volatile.Write(ref current.m_lockedExternal, current.m_lockedExternal + 1);

            // DESIGN-mn-pin.md 11.4: a multiplexed goroutine locking on a thread that is no carrier (it resumed off
            // its carrier after a foreign await) cannot be pinned. A reading, expected 0.
            if (current.m_multiplexed && !GoScheduler.OnCarrier)
                GoScheduler.NoteOffCarrierLock();
        }
    }

    /// <summary>runtime.UnlockOSThread on the calling goroutine; a call with no lock outstanding does nothing, as in Go.</summary>
    internal static void NoteUnlockOSThread()
    {
        if (t_current is { m_lockedExternal: > 0 } current)
            Volatile.Write(ref current.m_lockedExternal, current.m_lockedExternal - 1);
    }

    // THE MAIN-RETURN MARKS (MainExit). A returning main asks a goroutine that is running a panic's deferred calls
    // the question runtime.main's yield loop asks (proc.go:310): can it run? Parked (m_waitReason, not readied)
    // answers most of it. The rest is a goroutine blocked OUTSIDE the park accounting, m_blockedDepth:
    // - Go's _Gsyscall, a goroutine inside a system call, marked by the runtime's entersyscall family (linux, darwin)
    //   and by the windows syscall trampoline (dll_windows.cs), the two places a converted program enters the OS;
    // - a golib wait that cannot be a Park because Park would reenter what it waits on: the execution tracer's
    //   reader and stop, which hold the lock its block event takes (Go parks the reader as "trace reader (blocked)"
    //   and semacquires the stop).
    //
    // Written ONLY while this goroutine is counted in runningPanicDefers (m_panicDefersCounted), so an uncounted
    // syscall pays one thread-static read and a branch. The counted window sees every syscall that matters: the count
    // starts on this goroutine's own thread, at its panic, so a syscall that began before the goroutine was counted
    // had already returned before its panic could start.
    //
    // m_blockSequence names the block. It moves at each counted park or blocked entry, so main can tell one block that
    // lasted from two short ones in a row: a goroutine trading messages in a deferred call is making progress.
    private int m_panicDefersCounted;
    private int m_blockedDepth;
    private int m_blockSequence;

    // The native-call transition depth GoNativeCall keeps (docs/phase4/DESIGN-native-call-seam.md §12.3): even while
    // this goroutine runs managed code, odd while it is inside a native call, one more level per callback. Written only
    // on this goroutine's own thread. It lives HERE rather than in a thread-static so that it follows the goroutine and
    // not its carrier (§12.1), and a goroutine adopted by a thread another one left starts at 0.
    internal int m_nativeDepth;

    // cgo Phase 5 (DESIGN-native-call-seam §14, the owner's OQ-1 ruling): a panic an //export callback raised, caught at
    // its thunk and recorded for the C call that called back, whose transition depth is m_callbackPanicDepth.
    // GoNativeCall.Exit rethrows it when that call returns. One slot covers nesting: an inner call's record drains before
    // the panic reaches the outer thunk. Like m_nativeDepth it follows the goroutine, never its carrier.
    internal System.Runtime.ExceptionServices.ExceptionDispatchInfo? m_callbackPanic;
    internal int m_callbackPanicDepth;

    /// <summary>MainExit counts this goroutine in runningPanicDefers, or stops counting it; the marks follow.</summary>
    internal void SetPanicDefersCounted(bool counted) => Volatile.Write(ref m_panicDefersCounted, counted ? 1 : 0);

    /// <summary>
    /// What a returning <c>main</c> reads of this goroutine (MainExit): whether it is blocked, parked and not readied
    /// or blocked outside the park accounting, and which block that is.
    /// </summary>
    internal (bool Blocked, int Sequence) MainReturnSample()
    {
        int reason = Volatile.Read(ref m_waitReason);
        bool parked = reason != (int)WaitReason.Zero && (reason & ReadiedFlag) == 0;

        return (parked || Volatile.Read(ref m_blockedDepth) > 0, Volatile.Read(ref m_blockSequence));
    }

    /// <summary>
    /// The calling goroutine blocks outside the park accounting: a system call (Go's <c>entersyscall</c>, golib's
    /// half; the runtime's <c>g</c> status moves separately), or a golib wait that cannot park. A returning <c>main</c>
    /// reads it as not runnable. Pair it with <see cref="ExitBlocked"/>. Inert on a thread with no goroutine identity,
    /// and on a goroutine that is not counted in runningPanicDefers, the only goroutine main asks about.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void EnterBlocked()
    {
        if (t_current is { m_panicDefersCounted: not 0 } goroutine)
            goroutine.EnterCountedBlock();
    }

    /// <summary>The block <see cref="EnterBlocked"/> marked has ended: Go's <c>exitsyscall</c>, golib's half.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void ExitBlocked()
    {
        if (t_current is { m_blockedDepth: > 0 } goroutine)
            Volatile.Write(ref goroutine.m_blockedDepth, goroutine.m_blockedDepth - 1);
    }

    // The two marks above on a goroutine already in hand: GoNativeCall reads the current goroutine ONCE per
    // transition and does its accounting here, rather than through the statics, which would read it again.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal void EnterBlockedOn()
    {
        if (m_panicDefersCounted != 0)
            EnterCountedBlock();
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal void ExitBlockedOn()
    {
        if (m_blockedDepth > 0)
            Volatile.Write(ref m_blockedDepth, m_blockedDepth - 1);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private void EnterCountedBlock()
    {
        // The sequence moves BEFORE the depth is published, so main never reads a new block under an old name.
        if (m_blockedDepth == 0)
            Volatile.Write(ref m_blockSequence, m_blockSequence + 1);

        Volatile.Write(ref m_blockedDepth, m_blockedDepth + 1);
    }

    // The synctest bubble this goroutine belongs to (SyncTestBubble), set by its CREATOR before its
    // thread starts -- Go's newg.syncGroup = callergp.syncGroup -- and cleared when it exits. Read by
    // other goroutines (a waker readying this one), hence volatile.
    private volatile SyncTestBubble? m_bubble;

    internal SyncTestBubble? Bubble
    {
        get => m_bubble;
        set => m_bubble = value;
    }

    /// <summary>
    /// Whether this goroutine is inside a park scope, as golib accounts it -- the state
    /// <see cref="Ready"/> checks. It becomes true AFTER the runtime's g reads _Gwaiting (Park runs the
    /// transition first), so a guard waiting to ready a parker waits on THIS, not on the g's status:
    /// S1a's own arm polled the g and, in the window between the two, readied a goroutine golib did
    /// not yet count parked (a one-in-five flake, found by S1c's repeat runs).
    /// </summary>
    public bool IsParked => Volatile.Read(ref m_waitReason) != (int)WaitReason.Zero;

    // 1 while this goroutine's outermost park is counted IDLE by its bubble (a durable reason), so
    // exactly one of the waker's Ready or the scope's dispose puts it back in the running count.
    private int m_bubbleIdle;

    // 1 while this goroutine's outermost park ENTERED the runtime's transition (the hook was installed
    // when the park began). The ready and leaving halves run only then, so the three stay PAIRED: the
    // runtime installs its hooks from a module initializer, and a goroutine that parked before the
    // runtime assembly loaded and was woken after would otherwise ready or leave a g that never left
    // _Grunning. Measured: S1c's arm run alone threw "park transition leaving synctest.Run ... status
    // is 2" exactly so -- its members' first sync call loaded the runtime mid-park.
    private int m_parkTransitioned;

    // Go's gp.labels, MIRRORED onto the registry entry so a profiler can read it. The authoritative
    // per-goroutine storage is s_profileLabels below, an AsyncLocal, because Go INHERITS labels at
    // goroutine creation (proc.go: `newg.labels = mp.curg.labels`) and ExecutionContext capture at
    // thread start is that rule exactly. An AsyncLocal is readable only from the thread whose
    // context holds it, and a goroutine profile reads EVERY goroutine's labels from ONE thread — so
    // the value is mirrored here as well, seeded at Enter from the flowed AsyncLocal and rewritten
    // whenever the goroutine sets its own. Volatile on both sides: written by this goroutine's own
    // thread, read by whichever thread is taking the profile.
    //
    // Deliberately `object?`. The payload is runtime/pprof's *labelMap and golib does not interpret
    // it — knowing that type here would be a layering inversion for no gain, since the profile hands
    // the very same reference straight back.
    private object? m_profileLabels;

    // Nonzero while a SYSTEM goroutine is doing user work — Go's fingStatus&fingRunningFinalizer,
    // which is the one bit isSystemGoroutine consults to answer false for `runfinq` while it is
    // running a finalizer body. Nothing else in this runtime has that shape today; it exists here
    // rather than in the finalizer queue because the population being classified is this registry's.
    private int m_userWork;

    // The inheritance mechanism itself; see m_profileLabels for why there are two storages and why
    // this one is authoritative for the CURRENT goroutine. Its flow through golib's real spawn
    // primitive is measured by GolibTests/GoroutineExecutionContextFlowTests.
    private static readonly AsyncLocal<object?> s_profileLabels = new();

    // Monotonic, and deliberately INTERNAL: Go hides goroutine ids from programs precisely so that
    // nothing builds goroutine-local storage on them, and a converted program must inherit that
    // constraint. It exists for the thread name and the debugger.
    internal long Id { get; }

    // The main goroutine is registered like any other — it is what runtime.NumGoroutine counts and
    // what a deadlock detector must see — but it is NOT "a goroutine" for the one contract that
    // distinguishes them: runtime.Goexit means something different there (see OnGoroutine).
    internal bool IsMain { get; }

    // The function that executed the `go` statement -- Go's gp.gopc, resolved to its function -- and
    // the goroutine it ran on (gp.parentGoid). Captured on the CREATING thread at Start, by an
    // identity-located walk past golib's own launcher frames, WITHOUT file info (a per-launch PDB
    // read would price every `go` statement). Null for the main goroutine and for a thread a host
    // entered directly: Go prints no creator for goroutine 1 either.
    internal System.Reflection.MethodBase? Creator { get; }

    // The offset of the `go` statement within Creator, from the same walk (Go's gp.gopc itself,
    // before it is resolved to a line): read from the frame the walk already holds, so it adds nothing
    // to a `go` statement. The traceback resolves the IL offset to a file and line only when it prints
    // (runtime's appendCreatedBy), and prints the native one behind them, as Go prints gopc's.
    internal CodeOffset CreatorOffset { get; }

    /// <summary>
    /// Where a call stands in its method: in the IL, and in the machine code the JIT made of it.
    /// <see cref="Unknown"/> where the frame carries neither.
    /// </summary>
    internal readonly record struct CodeOffset(int IL, int Native)
    {
        internal static readonly CodeOffset Unknown = new(System.Diagnostics.StackFrame.OFFSET_UNKNOWN, System.Diagnostics.StackFrame.OFFSET_UNKNOWN);
    }

    internal long ParentId { get; }

    // Go's gp.startpc -- the function this goroutine's body BEGINS in, as distinct from Creator
    // (gp.gopc, the function that executed the `go`). Go keeps both and they answer different
    // questions: a traceback's `created by` line reads the creator, while a goroutine profile groups
    // by the stack whose bottom Go frame is the start function. Captured at the launch site, where
    // the user's delegate is still in hand -- `builtin.goǃ`'s arity rungs hand Start a CLOSURE, so
    // the closure's own Method would name the launcher's lambda rather than the goroutine's body.
    //
    // Null for the main goroutine and for a thread a host entered directly, which is Go's shape too:
    // goroutine 1 is not started by a `go` statement and has no startpc of this kind.
    internal System.Reflection.MethodBase? Entry { get; }

    // Whether a profile that reports USER goroutines should include this one -- Go's
    // `!isSystemGoroutine(gp, false)`. A system goroutine counts as user exactly while it is doing
    // user work, which in Go is the finalizer goroutine running a finalizer body and nothing else.
    internal bool CountsAsUser => !IsSystem || Volatile.Read(ref m_userWork) != 0;

    // The frames this goroutine captured on its OWN thread as it entered a forever wait (channel.Wait),
    // which are the frames a deadlock report prints for it. The CLR walks only the calling thread, so a
    // parked goroutine's stack cannot be read from the reporter's; but every goroutine a deadlock report
    // names is in a forever wait, so each captured its own before it counted as parked. A forever wait
    // never ends, so the capture never goes stale. Null for a goroutine that never entered one.
    internal System.Diagnostics.StackTrace? ForeverWaitStack { get; private set; }

    // The wait reason of that forever wait, which the report's header prints. The goroutine that reports
    // has left its park by then, and its live Reason no longer says what it waited on.
    internal WaitReason ForeverWaitReason { get; private set; }

    // Captures the calling goroutine's frames and wait reason for a deadlock report, from the frame above
    // the caller. Only a forever wait calls it, so no ordinary wait pays for a stack walk.
    internal static void CaptureForeverWaitStack(WaitReason reason)
    {
        if (t_current is { } current)
        {
            current.ForeverWaitStack = new System.Diagnostics.StackTrace(1, fNeedFileInfo: false);
            current.ForeverWaitReason = reason;
        }
    }

    // Where the goroutine stands while hand-written code waits for it, and Go's word for that wait: the top frame of a
    // stack that this runtime cannot walk from another thread (WaitIn). Null at any other time.
    internal (System.Reflection.MethodBase Function, WaitReason Reason)? WaitSite => (m_waitSite as WaitSiteRecord)?.Site;

    private sealed record WaitSiteRecord((System.Reflection.MethodBase Function, WaitReason Reason) Site);

    private volatile object? m_waitSite;

    /// <summary>
    /// Says where the calling goroutine stands until the returned scope is disposed: in <paramref name="function"/>, waiting on
    /// <paramref name="reason"/>.
    /// </summary>
    /// <remarks>
    /// For a wait in hand-written code that stands in for a Go function. A traceback of all goroutines prints that function and
    /// reason for the goroutine, as Go's does: the leak checkers read <c>testing.(*T).Run</c> in <c>[chan receive]</c> to know the
    /// goroutine of a test that waits for its subtest. It parks nothing: neither the scheduler nor the deadlock report reads it.
    /// </remarks>
    public static WaitScope WaitIn(System.Reflection.MethodBase function, WaitReason reason)
    {
        if (t_current is not { } goroutine)
            return default;

        object? previous = goroutine.m_waitSite;
        goroutine.m_waitSite = new WaitSiteRecord((function, reason));

        return new WaitScope(goroutine, previous);
    }

    /// <summary>
    /// Restores what a matching <see cref="WaitIn"/> replaced.
    /// </summary>
    public readonly struct WaitScope : IDisposable
    {
        private readonly Goroutine? m_goroutine;
        private readonly object? m_previous;

        internal WaitScope(Goroutine goroutine, object? previous)
        {
            m_goroutine = goroutine;
            m_previous = previous;
        }

        public void Dispose()
        {
            if (m_goroutine is not null)
                m_goroutine.m_waitSite = m_previous;
        }
    }

    // The function Go's traceback ends this goroutine with, which a host stands in for: testing.tRunner under a test,
    // testing.(*M).Run under the tests of the main goroutine. Null on every other goroutine.
    internal System.Reflection.MethodBase? RunsIn => m_runsIn;

    private volatile System.Reflection.MethodBase? m_runsIn;

    /// <summary>
    /// Says, until the returned scope is disposed, that the calling goroutine runs inside <paramref name="function"/>.
    /// </summary>
    /// <remarks>
    /// For a host that stands in for a Go function on a thread of its own. A traceback of all goroutines cannot walk another thread,
    /// and Go's ends a test's goroutine with <c>testing.tRunner</c> and shows <c>testing.(*M).Run</c> beneath the tests of the main
    /// one: leak checkers pass over the test framework's goroutines by those names. It changes no other answer of the runtime.
    /// </remarks>
    public static RunsInScope EnterFunction(System.Reflection.MethodBase function)
    {
        if (t_current is not { } goroutine)
            return default;

        System.Reflection.MethodBase? previous = goroutine.m_runsIn;
        goroutine.m_runsIn = function;

        return new RunsInScope(goroutine, previous);
    }

    /// <summary>
    /// Restores what a matching <see cref="EnterFunction"/> replaced.
    /// </summary>
    public readonly struct RunsInScope : IDisposable
    {
        private readonly Goroutine? m_goroutine;
        private readonly System.Reflection.MethodBase? m_previous;

        internal RunsInScope(Goroutine goroutine, System.Reflection.MethodBase? previous)
        {
            m_goroutine = goroutine;
            m_previous = previous;
        }

        public void Dispose()
        {
            if (m_goroutine is not null)
                m_goroutine.m_runsIn = m_previous;
        }
    }

    // Go's isSystemGoroutine (runtime/traceback.go): a goroutine whose start function lives in the
    // runtime package -- less runtime.main, which has no creator here and is never system. Decided
    // from the START FUNCTION (Entry), as Go decides from gp.startpc, and from the creator only where
    // no start function was recorded (a host-entered thread). Until 2026-10-01 it read the CREATOR,
    // on the reasoning that the runtime starts its own goroutines from its own functions, so the two
    // "agree by construction". They agree only while the creator's FRAME survives: the creator is
    // found by walking the launching stack, and a full-opt JIT (DOTNET_TieredCompilation=0) elides
    // a frame whose last statement is the `go` -- measured on net/http at TC0, unique's map-cleanup
    // goroutine (started inside the runtime precisely "so it's counted as a system goroutine",
    // mgc.go) read `created by sync.(*Once).doSlow`, classified USER, and TestMain's leak check
    // counted it; tiered runs those first calls unoptimized and read clean. Entry is captured from
    // the launcher's delegate, where no frame can be elided. One stated divergence: Go wraps a `go`
    // call WITH arguments in a closure of the CALLER's package (gowrap), so user code's
    // `go runtime.F(x)` is a user goroutine in Go and a system one here. What it decides: runtime.Stack(all) omits
    // these unless GOTRACEBACK asks for them, and NumGoroutine does not count them -- both exactly
    // as Go, where a leak filter over a traceback never has to name the runtime's own goroutines.
    // The finalizer-goroutine nuance (runfinq counts as user while it runs a finalizer) is not
    // modelled: the finalizer runner is a plain thread here, not a registered goroutine.
    // Two edges, stated so the next reader does not "fix" them: the main goroutine and a thread a
    // host entered directly carry no creator and are USER goroutines (Go's runtime.main exclusion);
    // and a goroutine whose start function is a golib type rather than runtime_package reads as USER
    // too -- correct by Go's rule, since Go would not have started it in the runtime either. Only a
    // goroutine whose body BEGINS in runtime's own converted or hand-owned functions is system.
    internal bool IsSystem { get; }

    internal static bool IsSystemCreator(System.Reflection.MethodBase? creator)
    {
        Type? type = creator?.DeclaringType;

        if (type is null)
            return false;

        // A closure's display class is nested in its package class; the package is the outermost type.
        while (type.DeclaringType is Type outer)
            type = outer;

        string name = type.FullName ?? type.Name;
        int packageSuffix = name.LastIndexOf("_package", StringComparison.Ordinal);

        // The same derivation runtime's goFrameName uses: `go.runtime_package` -> `runtime`.
        if (name.StartsWith("go.", StringComparison.Ordinal) && packageSuffix > 3 && name[3..packageSuffix] == "runtime")
            return true;

        // The forwarders of a runtime struct's same-package promoted methods are on `go.runtimeᴛ<Struct>ᴛpkg` from
        // 1.26.11.1, and Go names such a wrapper `runtime.*` too. The forwarder is the start function of `go s.M()`
        // for a promoted M, and the creator the walk finds when the JIT inlines a promoted method that holds a `go`
        // into it. A method of a runtime type is on the type's holder `go.runtimeᴛ<Type>`, and `go t.M()` starts
        // there. Both are read by the name's form, as the line above is.
        return RuntimePanicCheck.IsMethodClassOf(name, "go.runtime");
    }

    // Running until a park-accounting scope says otherwise — DERIVED, never stored, so it cannot
    // disagree with the reason (see m_waitReason). This is the gopark/goready accounting contract of
    // DESIGN-cooperative-scheduler.md §5.3, which wraps the existing wait primitives rather than
    // relocating any of them.
    //
    // There is no _Grunnable here and there cannot be: Go distinguishes a goroutine QUEUED on a P
    // from one executing, and under the CLR a goroutine is a thread the OS schedules — a thread
    // waiting for a core is indistinguishable from one running on it, with no P, no run queue and
    // nothing to ask. Every not-parked goroutine therefore reads Running, which is what a traceback
    // prints as [running].
    internal GoroutineState State =>
        Volatile.Read(ref m_waitReason) == (int)WaitReason.Zero ? GoroutineState.Running : GoroutineState.Parked;

    // Go's gp.waitreason. WaitReason.Zero on a running goroutine, exactly as in Go.
    internal WaitReason Reason => (WaitReason)(Volatile.Read(ref m_waitReason) & ~ReadiedFlag);

    // Parked and already readied by a waker, not yet resumed: runnable in Go's account (the execution
    // tracer's start prologue states it so).
    internal bool IsReadied => (Volatile.Read(ref m_waitReason) & ReadiedFlag) != 0;

    /// <summary>
    /// The stack size, in bytes, reserved for each goroutine's thread.
    /// </summary>
    public static int StackReserve => s_stackReserve;

    /// <summary>
    /// The stack size, in bytes, reserved for a goroutine started with <see cref="GoStack.Bounded"/>.
    /// </summary>
    public static int BoundedStackReserve => s_boundedStackReserve;

    /// <summary>
    /// The number of goroutines that currently exist, including the main goroutine.
    /// </summary>
    public static int Count => Volatile.Read(ref s_count);

    /// <summary>
    /// The number of USER goroutines -- <see cref="Count"/> less the runtime's own (<see cref="IsSystem"/>),
    /// which is what Go's <c>gcount</c> reports as <c>runtime.NumGoroutine</c>.
    /// </summary>
    /// <remarks>
    /// Two independent reads, so the difference can be transiently off by one while a goroutine is
    /// being registered -- Go's own caveat ("all these variables can be changed concurrently"), and
    /// the reason Go's body floors the result; the runtime package applies that floor, not this one.
    /// </remarks>
    public static int UserCount => Volatile.Read(ref s_count) - Volatile.Read(ref s_systemCount);

    // Whether the main goroutine has ended by runtime.Goexit, its deferred calls all run (MainGoexit.Park). Its
    // registry entry stays, since nothing unregisters main; the dead-program checks read this instead.
    private static volatile bool s_mainExited;

    /// <summary>Marks the main goroutine as ended by <c>runtime.Goexit</c>: the dead-program checks count it as blocked for good.</summary>
    internal static void MarkMainExited() => s_mainExited = true;

    /// <summary>Whether the main goroutine has ended by <c>runtime.Goexit</c>.</summary>
    internal static bool MainExited => s_mainExited;

    /// <summary>
    /// Indicates whether the calling thread is running a goroutine body rather than the main
    /// goroutine.
    /// </summary>
    /// <remarks>
    /// <c>runtime.Goexit</c> is the one Go primitive whose contract differs between the two: from a
    /// goroutine it ends that goroutine, while from the MAIN goroutine it ends <c>main</c> without
    /// returning and leaves the program running its other goroutines — a shape with no managed
    /// counterpart today, so the main-goroutine case stays gated (see the runtime package's
    /// <c>managed_impl.cs</c>). A thread with no identity at all is not a goroutine either, so the
    /// gate reads false there too — exactly as it did when this was a bare <c>[ThreadStatic]</c>
    /// flag.
    /// </remarks>
    public static bool OnGoroutine => t_current is { IsMain: false };

    /// <summary>
    /// The goroutine running on the calling thread — <c>getg()</c>, in Go's terms — or <c>null</c>
    /// on a thread that is not running Go code (a BCL callback, an IO completion, the finalizer).
    /// </summary>
    /// <remarks>
    /// <para>
    /// Exposed as an opaque IDENTITY, never as a number. <see cref="Id"/> stays internal on purpose:
    /// Go hides goroutine ids from programs precisely so nothing builds goroutine-local storage on
    /// them, and a converted program inherits that constraint. A reference is a different thing — it
    /// cannot be parsed, forged or persisted past the goroutine's life, and it is what a hand-owned
    /// implementation needs when a pair of OS calls Go keeps independent must be correlated across
    /// one goroutine's own call sequence.
    /// </para>
    /// <para>
    /// The corpus's first consumer is the Windows accept path, where <c>AcceptEx</c> stages a native
    /// buffer that <c>GetAcceptExSockaddrs</c> — a routine carrying neither handle nor overlapped —
    /// then parses (<c>syscall/windows/zsyscall_windows_wsa_impl.cs</c>;
    /// <c>docs/phase4/DESIGN-netpoll-managed-poller.md</c> §4.5). Under the dedicated-thread executor
    /// a goroutine is one thread for life, so a <c>[ThreadStatic]</c> would work today; keying on the
    /// goroutine instead makes that handoff's PREMISE explicit and survives an executor that stops
    /// making it true.
    /// </para>
    /// </remarks>
    public static Goroutine? Current => t_current;

    /// <summary>
    /// The goroutine a crash report of <paramref name="thrown"/> on the calling thread describes: the goroutine whose
    /// root it escaped, or, where it escaped none, <see cref="Current"/>.
    /// </summary>
    /// <remarks>
    /// Go's crash report names the goroutine that panicked, <c>goroutine N [running]:</c>, and ends its block with
    /// the <c>go</c> statement that started it. By the time golib's backstop runs, the escaping panic has already
    /// disposed the root's scope and <see cref="Current"/> reads <c>null</c>, so the root marks the goroutine in its
    /// first-pass filter, while the stack is still standing, and the report reads it here.
    /// </remarks>
    public static Goroutine? Crashing(Exception thrown) =>
        ReferenceEquals(thrown, t_escaped) ? t_escapedFrom : t_current;

    /// <summary>
    /// Marks the calling thread as running a goroutine body for the lifetime of the returned scope.
    /// </summary>
    /// <remarks>
    /// Used by <see cref="Start"/> itself, and by hosts that run Go code on a thread they created
    /// themselves rather than through it — the converted-test host runs each test on a dedicated
    /// thread, and that thread IS the test's goroutine in Go terms (Go's <c>tRunner</c> runs every
    /// test in one). Entering a thread that already has an identity keeps that identity and returns
    /// an inert scope, so nesting can neither mint a second goroutine for one thread nor retire the
    /// outer one early.
    /// </remarks>
    public static Scope Enter() => Enter(creator: null, parentId: 0, entry: null);

    /// <summary>
    /// Marks the calling thread as a goroutine that <paramref name="creator"/> started from
    /// <paramref name="parent"/>, for a host thread that stands in for a Go <c>go</c> statement the
    /// host itself executes.
    /// </summary>
    /// <remarks>
    /// The converted-test host runs each test on a thread it creates, where Go's
    /// <c>testing.(*T).Run</c> executes <c>go tRunner(t, f)</c>: the traceback's
    /// <c>created by</c> line names that creator and the parent's goroutine, as Go's does.
    /// <paramref name="parent"/> is read on the CREATING thread (<see cref="Current"/> there) and
    /// handed across. No IL offset is known for a creator given this way, so the position beneath
    /// the line is the unknown one. Otherwise exactly <see cref="Enter()"/>.
    /// </remarks>
    public static Scope Enter(System.Reflection.MethodBase creator, Goroutine? parent) => Enter(creator, parent?.Id ?? 0, entry: null);

    /// <summary>
    /// Marks the calling thread as running one of the RUNTIME's own goroutines — a system goroutine,
    /// in Go's terms — started by <paramref name="starter"/>.
    /// </summary>
    /// <remarks>
    /// For a thread the runtime creates directly rather than through <see cref="Start"/>, where the
    /// creator cannot be located by walking the stack because the `go` statement it stands in for is
    /// not on it. The finalizer runner is the first: Go's `createfing` executes `go runfinq()`, so
    /// both its creator and its start function are runtime functions and <see cref="IsSystem"/> is
    /// true — which is what keeps it out of <see cref="UserCount"/> and out of a traceback.
    /// </remarks>
    internal static Scope EnterSystem(System.Reflection.MethodBase starter) => Enter(starter, parentId: 0, entry: starter);

    private static Scope Enter(System.Reflection.MethodBase? creator, long parentId, System.Reflection.MethodBase? entry)
    {
        if (t_current is not null)
            return default;

        // Go's `newg.labels = mp.curg.labels`, arriving through the ExecutionContext the creating
        // thread captured at Thread.Start. Seeding the mirror HERE rather than at the set site is
        // what makes an inherited label visible to a profile: the child never calls setProfLabel,
        // so nothing else would ever write its entry.
        Goroutine goroutine = Register(isMain: false, creator, parentId, entry, s_profileLabels.Value);

        return Adopt(goroutine);
    }

    // Makes the calling thread the goroutine that `goroutine` records. A `go` statement registers its
    // goroutine on the CREATING thread (StartWithCreator) and the new thread adopts that record here,
    // so the identity, the count and the labels exist before the thread is scheduled; Enter mints and
    // then adopts, for a thread that runs Go code without a `go` statement.
    private static Scope Adopt(Goroutine goroutine)
    {
        t_current = goroutine;
        Volatile.Write(ref goroutine.m_threadId, Environment.CurrentManagedThreadId);

        // A CPU sampler joins each sample to its thread's latest labels; a thread that starts a
        // goroutine starts with the inherited ones (or none), whatever the OS thread id last carried.
        ProfileLabelEvents.Record(goroutine.m_profileLabels);

        // Named for the debugger and for a thread dump, which is where a leaked or wedged goroutine
        // is diagnosed. A host that named the thread itself keeps its own name.
        Thread.CurrentThread.Name ??= $"goroutine-{goroutine.Id.ToString(CultureInfo.InvariantCulture)}";

        return new Scope(goroutine, owned: true);
    }

    /// <summary>
    /// Marks the calling thread as running the MAIN goroutine for the lifetime of the returned scope.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The main goroutine is minted exactly once per process, by <see cref="RegisterMainGoroutine"/>
    /// on the thread that first touched golib. A host whose "main" runs on some OTHER thread -- every converted
    /// program (its generated entry point uses <see cref="MainThread"/>) and the converted-test host, which
    /// waits on the package deadline -- would otherwise run Go's <c>TestMain</c> on a thread with no identity at
    /// all (a traceback headed <c>goroutine 0</c>, an id Go never mints) while the registered main
    /// goroutine sat in the registry as a goroutine that runs no Go code: a frameless block in every
    /// <c>runtime.Stack(all)</c> dump that no program's filter can drop, which is exactly how
    /// <c>net/http</c>'s goroutine-leak check counted the host itself as a leak (2026-09-04). Go's
    /// own shape is that <c>testing.(*M).Run</c> executes ON the main goroutine and the package
    /// deadline is a timer, not a second goroutine waiting on the first.
    /// </para>
    /// <para>
    /// Adoption moves nothing in the registry: the identity IS the registry entry, held once, so the
    /// adopting thread becomes goroutine 1 and no new goroutine exists (<see cref="Count"/> is
    /// unchanged). The registering thread's own reference to the entry is left in place -- it cannot
    /// be cleared from another thread and it does not need to be, since that thread runs no Go code
    /// while the run it handed off is in flight; a host that adopts the main identity on one thread
    /// must not run Go code on the registering thread concurrently, or both would answer as
    /// goroutine 1. A thread that already carries an identity keeps it and gets an inert scope,
    /// exactly as <see cref="Enter"/> does, so nesting cannot re-label a goroutine as main.
    /// Disposing the scope clears the thread's identity and retires nothing: the main goroutine's
    /// life is the process's.
    /// </para>
    /// </remarks>
    public static Scope EnterAsMain()
    {
        if (t_current is not null)
            return default;

        // Minted by the module initializer before any code that could reach here ran; a null is a
        // broken initialization order, never a state to paper over by minting a second main.
        Goroutine main = Volatile.Read(ref s_main)
            ?? throw new InvalidOperationException("the main goroutine has not been registered; golib's module initializer registers it before any goroutine can be entered");

        t_current = main;
        Volatile.Write(ref main.m_threadId, Environment.CurrentManagedThreadId);

        return new Scope(main, owned: false);
    }

    /// <summary>
    /// Accounts for the calling goroutine being parked on <paramref name="reason"/> until the
    /// returned scope is disposed — Go's <c>gopark(reason)</c>, minus the parts that do not exist
    /// here.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's <c>gopark</c> does three jobs: publish "parked, for this reason", switch the g off its M,
    /// and run a commit callback under the publication protocol. Under a thread-affine executor the
    /// middle job does not exist, and the third stays inside each primitive's own — already
    /// adversarially hardened — park/claim discipline. What remains is the first, and it is the fact
    /// every consumer of this contract needs: how many goroutines are parked, and why. So this is
    /// deliberately ACCOUNTING ONLY. It relocates no wait, re-opens no protocol, and owes no
    /// lost-wakeup re-verification; the caller still blocks on exactly the primitive it blocked on
    /// before:
    /// </para>
    /// <code>
    /// using (Goroutine.Park(WaitReason.ChanReceive))
    ///     parked.Park.Wait();
    /// </code>
    /// <para>
    /// The <c>goready</c> side is <see cref="Ready"/>, made by the WAKER before it signals the
    /// primitive (DESIGN-gopark-goready-synctest.md, 2026-09-22). A primitive whose waker calls it
    /// must enter this scope in Go's commit order: while still holding the lock that publishes its
    /// waiter, and only then release that lock and wait. That is <c>gopark(unlockf)</c>'s contract,
    /// under which a waker can only ever find a goroutine that is already parked. A scope that ends
    /// without having been readied (a timeout, a real deadline, a primitive whose waker does not call
    /// <see cref="Ready"/>) readies ITSELF at dispose, which was the only path before the ready side
    /// existed.
    /// </para>
    /// <para>
    /// <b>Cost:</b> one volatile store to park, one to unpark, and no allocation — the scope is a
    /// <c>readonly struct</c> the <c>using</c> disposes without boxing. Both stores land on a path
    /// that has already decided to block on a kernel wait primitive, so they sit far beneath that
    /// path's own noise floor. Nothing per-<c>ж</c> and nothing per-object changes, so there is no
    /// corpus-wide byte cost.
    /// </para>
    /// <para>
    /// A thread with no goroutine identity — the timer service thread, a BCL callback, the finalizer —
    /// gets an inert scope and writes nothing. Nesting restores the ENCLOSING reason rather than
    /// clearing to <see cref="WaitReason.Zero"/>, so an inner park cannot report an outer one as
    /// having woken.
    /// </para>
    /// </remarks>
    private static ParkScope ParkCore(WaitReason reason, bool handoff) // M:N: Park is in Goroutine.Multiplexed.cs
    {
        if (t_current is not { } goroutine)
            return default;

        int previous = Volatile.Read(ref goroutine.m_waitReason);

        // Go's gopark, accounting half: the runtime's g moves _Grunning -> _Gwaiting with this reason,
        // at the OUTERMOST boundary only (an inner scope is a golib artifact around code that is not
        // blocked; Go's parked goroutine cannot park again). See ParkTransition. It runs BEFORE the
        // reason is published -- the mirror of dispose's order -- so anything that reads this
        // goroutine as parked (Ready, above all) finds its g already _Gwaiting. Measured, S1a's R2 arm
        // (2026-09-22): with the reason published first, a racing waker readied a goroutine whose g
        // was still _Grunning, and only the runtime's own check caught it.
        // The execution tracer's block, at the outermost boundary and before the reason is published,
        // so a waker's unblock is always traced after it (ExecutionTracer, Q28).
        if (previous == (int)WaitReason.Zero && ExecutionTracer.Enabled)
            ExecutionTracer.OnBlock(goroutine, reason);

        if (previous == (int)WaitReason.Zero && ParkTransition is { } parkTransition)
        {
            parkTransition(reason, true);
            Volatile.Write(ref goroutine.m_parkTransitioned, 1);
        }

        // A counted goroutine's park is a new block to a returning main (see the main-return marks), named BEFORE the
        // reason is published.
        if (previous == (int)WaitReason.Zero && goroutine.m_panicDefersCounted != 0)
            Volatile.Write(ref goroutine.m_blockSequence, goroutine.m_blockSequence + 1);

        Volatile.Write(ref goroutine.m_waitReason, (int)reason);

        // The first park on a wait the deadlock monitor checks decides, once, whether this process is checked.
        if (Volatile.Read(ref s_monitorDecided) == 0 && IsAsleepWait(reason))
            DecideDeadlockMonitor();

        // Its bubble counts it out of the running set on a durable reason (Go's changegstatus). After
        // the reason is published and with the idle mark set FIRST, so that a wake the bubble issues
        // from this very call -- this goroutine can be the bubble's root or waiter -- finds it parked
        // and marked.
        if (previous == (int)WaitReason.Zero && goroutine.m_bubble is { } bubble && SyncTestBubble.IsIdle(reason))
        {
            Volatile.Write(ref goroutine.m_bubbleIdle, 1);
            bubble.Idled();
        }

        return new ParkScope(goroutine, previous, handoff && HandOffBeforeBlocking(goroutine, previous)); // M:N
    }

    /// <summary>
    /// The runtime's park transition — Go's <c>gopark</c>/<c>ready</c> accounting half, installed
    /// by the runtime assembly at module init (golib cannot name it). Invoked with
    /// (<paramref name="reason"/>, <c>true</c>) when a goroutine's OUTERMOST <see cref="Park"/>
    /// begins and (reason, <c>false</c>) when that scope is disposed — never for a nested scope,
    /// never on a thread with no goroutine identity. The runtime moves its <c>g</c> between
    /// <c>_Grunning</c> and <c>_Gwaiting</c> with the mapped <c>waitreason</c>, which is what
    /// <c>readgstatus</c>, <c>GIsWaitingOnMutex</c> and the <c>/sync/mutex/wait/total:seconds</c>
    /// metric read (Q61, 2026-09-05: <c>TestMutexWaitTimeMetric</c> spun forever on a g that never
    /// left <c>_Grunning</c>). A <c>null</c> slot is the pre-Q61 behaviour: the reason is published,
    /// nothing else moves.
    /// </summary>
    public static Action<WaitReason, bool>? ParkTransition { get; set; }

    /// <summary>
    /// Marks <paramref name="target"/> as woken, on behalf of the goroutine (or thread) that is about
    /// to signal the primitive it is parked on. This is Go's <c>goready</c>, accounting half.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The WAKER decides when a goroutine becomes runnable, not the wakee's resumption: Go's
    /// <c>goready</c> moves the g <c>_Gwaiting → _Grunnable</c> on the waker's side, and everything
    /// that counts parked goroutines (the mutex-wait metric today, a synctest bubble's idleness next)
    /// needs the fact at that moment. Accounting it on the wakee's dispose instead leaves a window,
    /// between the signal and the woken thread running, in which the goroutine still reads parked.
    /// </para>
    /// <para>
    /// Call it BEFORE releasing the primitive, from any thread (a timer service thread that is not a
    /// goroutine included). <paramref name="target"/> is the goroutine that entered the park, captured
    /// when its waiter was created; <c>null</c> (a waiter created on a thread with no goroutine
    /// identity) is a no-op. A target that is not parked, or is already readied, is a bookkeeping
    /// defect and PANICS by name. Go throws <c>bad g->status in ready</c> for the same state, and the
    /// commit order <see cref="Park"/> requires makes it unreachable from a correct primitive.
    /// </para>
    /// </remarks>
    public static void Ready(Goroutine? target)
    {
        if (target is null)
            return;

        while (true)
        {
            int current = Volatile.Read(ref target.m_waitReason);

            if (current == (int)WaitReason.Zero || (current & ReadiedFlag) != 0)
            {
                throw new PanicException(current == (int)WaitReason.Zero
                    ? $"golib: Ready of goroutine {target.Id}, which is not parked"
                    : $"golib: Ready of goroutine {target.Id}, which is already readied ({WaitReasons.Text((WaitReason)(current & ~ReadiedFlag))})");
            }

            if (Interlocked.CompareExchange(ref target.m_waitReason, current | ReadiedFlag, current) == current)
            {
                // The deadlock monitor's epoch, and its census of wakes nothing counts (Goroutine.Deadlock.cs).
                NoteReady(current);

                // Go's goready traces the unblock on the waker's side (ExecutionTracer, Q28).
                if (ExecutionTracer.Enabled)
                    ExecutionTracer.OnUnblock(target);

                // Back in its bubble's running count at the moment it is woken, on the waker's side
                // (Go's goready -> changegstatus) -- never later, when its thread resumes.
                if (target.m_bubble is { } bubble && Interlocked.Exchange(ref target.m_bubbleIdle, 0) == 1)
                    bubble.Resumed();

                if (Volatile.Read(ref target.m_parkTransitioned) == 1)
                    ReadyTransition?.Invoke(target, (WaitReason)current);

                return;
            }
        }
    }

    /// <summary>
    /// The runtime's ready transition, installed at module init like <see cref="ParkTransition"/>:
    /// invoked on the WAKER's thread by <see cref="Ready"/> with the target goroutine and the reason it
    /// is parked on. The runtime moves the target's g <c>_Gwaiting → _Grunnable</c> (Go's
    /// <c>ready</c>, where the mutex wait time is added), reaching it through
    /// <see cref="RuntimeDescriptor"/>. The wakee's dispose then performs only the execute half.
    /// </summary>
    public static Action<Goroutine, WaitReason>? ReadyTransition { get; set; }

    /// <summary>
    /// The runtime's descriptor for this goroutine (its <c>g</c>), set by the runtime when it mints
    /// one. Opaque to golib, like <c>m_profileLabels</c>. It exists because <see cref="Ready"/> runs on
    /// the WAKER's thread and must reach the TARGET's g, and the runtime's own per-thread cache is
    /// readable only from the target's thread.
    /// </summary>
    public object? RuntimeDescriptor { get; set; }

    // The gate the runtime's managed gopark waits on (runtime park_impl.cs, S1b of
    // DESIGN-gopark-goready-synctest.md): ONE permit, released by that runtime's ready after it has
    // readied this goroutine. A permit released between gopark's commit (its unlockf) and its wait is
    // kept, so no wakeup is lost; a second release before the wait consumes the first is a double
    // ready, which Ready has already refused by name. Allocated at the first gopark, so a goroutine
    // that never parks through the runtime costs nothing.
    private SemaphoreSlim? m_parkGate;

    private SemaphoreSlim ParkGate =>
        LazyInitializer.EnsureInitialized(ref m_parkGate, static () => new SemaphoreSlim(0, 1));

    /// <summary>
    /// Blocks the calling goroutine on its own park gate until <see cref="ReleaseParkGate"/> — the
    /// wait half of the runtime's managed <c>gopark</c>. Call it inside the <see cref="Park"/> scope,
    /// after the park is committed.
    /// </summary>
    public static void WaitOnParkGate()
    {
        if (t_current is not { } goroutine)
            throw new InvalidOperationException("golib: WaitOnParkGate on a thread with no goroutine identity");

        goroutine.ParkGate.Wait();
    }

    /// <summary>
    /// Releases this goroutine from <see cref="WaitOnParkGate"/> — the signal half of the runtime's
    /// managed <c>ready</c>, called after <see cref="Ready"/>.
    /// </summary>
    public void ReleaseParkGate() => ParkGate.Release();

    /// <summary>
    /// The live goroutine with the given id, or <c>null</c> once it has exited. How the runtime's
    /// <c>ready</c> resolves a <c>g</c> to its goroutine (<c>g.goid</c> is this id), with no table
    /// of its own; ids are never reused, so a stale <c>g</c> answers <c>null</c> rather than a
    /// stranger.
    /// </summary>
    public static Goroutine? FromId(long id) => s_live.TryGetValue(id, out Goroutine? goroutine) ? goroutine : null;

    /// <summary>
    /// Sets the calling goroutine's profile labels — Go's <c>getg().labels = labels</c>.
    /// </summary>
    /// <remarks>
    /// Writes BOTH storages: the <c>AsyncLocal</c> that goroutines spawned from here will inherit,
    /// and this goroutine's registry mirror that a profile reads. The payload is opaque; see
    /// <c>m_profileLabels</c>. A thread with no goroutine identity still sets the AsyncLocal, so a
    /// label set on a host thread flows to the goroutines it starts, exactly as before this mirror
    /// existed.
    /// </remarks>
    public static void SetProfileLabels(object? labels)
    {
        s_profileLabels.Value = labels;

        if (t_current is { } goroutine)
        {
            // Shared, so a profile snapshot (exclusive) sees this set entirely before or entirely
            // after its one instant (s_profileGate).
            s_profileGate.EnterReadLock();

            try
            {
                Volatile.Write(ref goroutine.m_profileLabels, labels);
            }
            finally
            {
                s_profileGate.ExitReadLock();
            }
        }

        ProfileLabelEvents.Record(labels);
    }

    /// <summary>
    /// The calling goroutine's profile labels — Go's <c>getg().labels</c>, or <c>null</c> when it
    /// has never been labelled.
    /// </summary>
    public static object? GetProfileLabels() => s_profileLabels.Value;

    /// <summary>
    /// THIS goroutine's profile labels as another thread sees them, Go's <c>gp.labels</c> read by a
    /// traceback of <c>gp</c> (runtime.Stack's goroutine header). The calling goroutine reads its own
    /// through <see cref="GetProfileLabels"/>, which is authoritative for it; see m_profileLabels.
    /// </summary>
    internal object? ProfileLabels => Volatile.Read(ref m_profileLabels);

    /// <summary>
    /// Accounts for a SYSTEM goroutine doing user work for the lifetime of the returned scope, so a
    /// profile of user goroutines includes it.
    /// </summary>
    /// <remarks>
    /// Go's <c>fingStatus &amp; fingRunningFinalizer</c>, and the only shape that carries it:
    /// <c>isSystemGoroutine</c> answers false for <c>runfinq</c> precisely while a finalizer body is
    /// running, because that body is the user's code. Inert on a thread with no identity. Nesting is
    /// counted rather than flagged, so an inner scope cannot end an outer one early.
    /// </remarks>
    public static UserWorkScope EnterUserWork()
    {
        if (t_current is not { } goroutine)
            return default;

        Interlocked.Increment(ref goroutine.m_userWork);

        return new UserWorkScope(goroutine);
    }

    /// <summary>
    /// A point-in-time view of the goroutines a USER-goroutine profile reports — Go's
    /// <c>gcount()</c> population, plus the finalizer goroutine while it runs a finalizer body.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The ONE snapshot primitive the profile and the tracer share, rather than a second registry
    /// walk beside <see cref="Snapshot"/>. Its consumer is the hand-owned <c>runtime</c> package's
    /// <c>goroutineProfileWithLabels</c>, which <c>runtime/pprof</c> reaches through its
    /// <c>pprof_goroutineProfileWithLabels</c> linkname forwarder (A9). It is public because its FIRST
    /// consumer was <c>runtime/pprof</c>'s own hand-owned body, a different assembly from the
    /// <c>runtime</c> package that golib's <c>InternalsVisibleTo</c> reaches.
    /// </para>
    /// <para>
    /// It exposes the two facts a profile records and NOTHING ELSE — deliberately no goroutine id,
    /// which stays internal for the reason <see cref="Current"/> gives. Go's own goroutine profile
    /// records exactly a stack and a label set per goroutine, so this is complete for its purpose
    /// rather than trimmed for it.
    /// </para>
    /// <para>
    /// Not atomic, and Go's is not either once the world restarts: a goroutine created after the
    /// walk is simply absent, which is the tolerance Go documents for its own concurrent collection
    /// ("New goroutines may not be in this list, but we didn't want to know about them anyway").
    /// </para>
    /// </remarks>
    public static GoroutineProfileEntry[] ProfileSnapshot()
    {
        // ONE instant across the set and the labels: exclusive against every registration and every
        // label set (s_profileGate), so no `go` statement or label change can land between the copy
        // and the reads however long this thread is preempted there.
        s_profileGate.EnterWriteLock();

        try
        {
            Goroutine[] live = Snapshot();

            // The guard seam: between the copy of the set and the reads of the labels, the window a
            // preempted profiling thread stalls in (GoroutineProfileInstantTests).
            SnapshotSeamForGuard?.Invoke();

            List<GoroutineProfileEntry> entries = new(live.Length);

            foreach (Goroutine goroutine in live)
            {
                if (!goroutine.CountsAsUser)
                    continue;

                // The labels REFERENCE: the payload is immutable once set (Go's labelMap is), so the
                // reference read here is the goroutine's labels at the instant.
                entries.Add(new GoroutineProfileEntry(goroutine.Entry, Volatile.Read(ref goroutine.m_profileLabels)));
            }

            return [.. entries];
        }
        finally
        {
            s_profileGate.ExitWriteLock();
        }
    }

    // THE PROFILE GATE -- Go's stop-the-world, scoped to exactly what a goroutine profile reads. Go takes
    // its goroutine profile with the world stopped, and every goroutine that runs afterwards records
    // itself first (tryRecordGoroutineProfile), so the set and the labels are one instant. Here nothing
    // stops the other goroutines and each is a thread, so a profiling thread preempted between copying
    // the set and reading the labels paired an old set with new labels: runtime/pprof's
    // TestGoroutineProfileConcurrency/goroutine_launches flake.
    //
    //   SHARED: Register (the insertion into s_live together with the child's label seed) and
    //     SetProfileLabels (the mirror write). Shared holders never block each other.
    //   EXCLUSIVE: ProfileSnapshot, around the copy and the label reads -- one linearization point.
    //     Exclusive holders exclude each other, so two profiles never interleave either.
    //   OUTSIDE: exits. Unregister takes no gate: a goroutine gone before the exclusive acquire is gone
    //     (Go too, after goexit), one alive at it is included, and its labels object stays readable
    //     because the entry holds the reference.
    //
    // NO RECURSION, by construction and enforced: nothing inside a shared section reaches
    // ProfileSnapshot (Register and the mirror write call nothing that profiles), and the exclusive
    // section allocates and reads but never registers or sets labels. NoRecursion makes a violation
    // throw LockRecursionException instead of deadlocking.
    //
    // COST: one uncontended shared acquire per go statement and per label set; measured with the cut.
    private static readonly ReaderWriterLockSlim s_profileGate = new(LockRecursionPolicy.NoRecursion);

    /// <summary>
    /// The guard seam for <see cref="ProfileSnapshot"/>: invoked on the profiling thread after the set
    /// is copied and before any label is read, so a test can place another goroutine's work exactly
    /// where a preempted profiler would let it land. Null outside those tests.
    /// </summary>
    internal static Action? SnapshotSeamForGuard;

    // ---- Go's checkdead, at the shape the managed runtime can PROVE ----
    //
    // Go parks a goroutine blocked on a nil channel or in `select {}` FOREVER and reports "all goroutines
    // are asleep - deadlock!" only when nothing can run again (runtime.checkdead: no running M, no
    // pending timer). golib used to end the process 200 ms after the FIRST such block whatever else was
    // alive, which killed Go's `go serve(); select {}` main idiom and every program that leaks a
    // parked goroutine -- net/rpc's TestSendDeadlock trips it at host teardown (TRAIN K union).
    //
    // A managed goroutine can also be woken by things that are not goroutines: a timer callback, an I/O
    // completion, a signal, a host thread. So "every goroutine is parked" is NOT provable here, and a
    // detector built on it would kill a live program (a ticker worker parked on its channel beside a
    // `select {}` main). What IS provable is the FOREVER wait: nothing can ever wake a nil-channel op or
    // a `select {}`. The report is therefore Go's rule restricted to that shape: every user goroutine,
    // MAIN included, sits in a forever wait, no new goroutine appeared during the check, and no timer is
    // pending (an AfterFunc can still start one -- checkdead waits for timers too).
    // A deadlock that involves an ordinary channel or sync wait is not reported; it blocks, as it did
    // before this rule existed for every shape but the nil-channel one.

    // Waits nothing can ever end: a nil-channel receive or send, and a select with no live case.
    internal static bool IsForeverWait(WaitReason reason) =>
        reason is WaitReason.ChanReceiveNilChan or WaitReason.ChanSendNilChan or WaitReason.SelectNoCases;

    /// <summary>
    /// Whether the process is provably deadlocked: every user goroutine, the main goroutine among them,
    /// is parked in a forever wait, and no timer is pending.
    /// </summary>
    internal static bool AllGoroutinesForeverBlocked()
    {
        // The timer heap FIRST (Go's checkdead timer scan; every runtime timer, package time's among them,
        // is a GoTimer): a timer that fires after this read starts its goroutine through Register, which the
        // exclusive section below either sees whole or excludes whole, and one that fired before it counts
        // until its callback has returned.
        if (GoTimer.AnyPending)
            return false;

        Goroutine[] live;

        // Exclusive on the profile gate: Register mints the id and inserts the entry inside its SHARED
        // section, so no goroutine is ever half-registered while this snapshot is taken. The caller is a
        // parked goroutine holding no gate (NoRecursion would throw, not deadlock, if that changed).
        s_profileGate.EnterWriteLock();

        try
        {
            live = Snapshot();
        }
        finally
        {
            s_profileGate.ExitWriteLock();
        }

        List<(WaitReason Reason, bool Readied, bool IsMain)> users = new(live.Length);
        bool mainExited = s_mainExited;

        foreach (Goroutine goroutine in UserGoroutines(live))
            users.Add((goroutine.Reason, goroutine.IsReadied, ReferenceEquals(goroutine, s_main)));

        return IsProvableDeadlock(users, mainExited);
    }

    // The user goroutines of a snapshot: the ones the deadlock decision counts, and the ones a deadlock
    // report prints, in the snapshot's order. A main ended by Goexit is not running, whatever its entry
    // last recorded: it is left out (counted as blocked for good by IsProvableDeadlock), as Go's checkdead
    // finds no main among the goroutines it counts and Go's report prints no block for it.
    private static IEnumerable<Goroutine> UserGoroutines(Goroutine[] live)
    {
        bool mainExited = s_mainExited;

        foreach (Goroutine goroutine in live)
        {
            if (goroutine.CountsAsUser && !(ReferenceEquals(goroutine, s_main) && mainExited))
                yield return goroutine;
        }
    }

    /// <summary>
    /// The goroutines a deadlock report prints, in goid order: every user goroutine, main among them
    /// unless it ended by <c>runtime.Goexit</c>. Read by the hand-owned <c>runtime</c> package's renderer.
    /// </summary>
    internal static List<Goroutine> DeadlockReportGoroutines() => [.. UserGoroutines(Snapshot())];

    /// <summary>
    /// The deadlock decision itself, over each user goroutine's (wait reason, readied, is main): every one
    /// in a forever wait, and main among them.
    /// </summary>
    /// <remarks>
    /// A forever wait is absorbing: once a goroutine is in one nothing ends it, so a reason read after the
    /// snapshot cannot go stale in the direction that matters. Main must be among them: a host whose main
    /// entry is not parked (the -tests host, a test framework) is never declared deadlocked, and Go exits
    /// rather than reports once main returns. GolibTests ForeverWaitDeadlockDecisionTests pins the table,
    /// including the named residual (an ordinary channel or sync wait anywhere means no report).
    /// </remarks>
    internal static bool IsProvableDeadlock(IEnumerable<(WaitReason Reason, bool Readied, bool IsMain)> users) =>
        IsProvableDeadlock(users, mainExited: false);

    /// <summary>
    /// <see cref="IsProvableDeadlock(IEnumerable{ValueTuple{WaitReason, bool, bool}})"/>, where a main that ended by
    /// <c>runtime.Goexit</c> (<paramref name="mainExited"/>) is blocked for good: the goroutines left decide alone.
    /// </summary>
    internal static bool IsProvableDeadlock(IEnumerable<(WaitReason Reason, bool Readied, bool IsMain)> users, bool mainExited)
    {
        bool mainBlocked = mainExited;

        foreach ((WaitReason reason, bool readied, bool isMain) in users)
        {
            if (readied || !IsForeverWait(reason))
                return false;

            if (isMain)
                mainBlocked = true;
        }

        return mainBlocked;
    }

    /// <summary>
    /// Every live goroutine, ordered by the sequence in which they were created.
    /// </summary>
    /// <remarks>
    /// The order is Go's: a traceback dumps goroutines by <c>goid</c>, and the registry's ids are
    /// minted monotonically, so sorting by id reproduces creation order. Internal for the same reason
    /// <see cref="Id"/> is — Go hides goroutine identity from programs — and reachable from the
    /// hand-owned <c>runtime</c> package through golib's <c>InternalsVisibleTo</c>.
    /// </remarks>
    internal static Goroutine[] Snapshot()
    {
        Goroutine[] live = [.. s_live.Values];

        Array.Sort(live, static (left, right) => left.Id.CompareTo(right.Id));

        return live;
    }

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine.
    /// </summary>
    /// <remarks>
    /// One dedicated background thread per goroutine, reused once that goroutine has finished with it
    /// (<see cref="GoroutineThreadPool"/>) -- see the type remarks for why this is not a .NET thread pool
    /// work item. <c>IsBackground</c> is Go's exit semantics: when <c>main</c> returns the process exits
    /// regardless of how many goroutines are still live or parked, which a foreground thread would
    /// prevent. The creator's <see cref="ExecutionContext"/> is captured here and the body runs under it,
    /// exactly as a new thread's start would have flowed it -- which is what keeps a failure inside a
    /// goroutine attributable to the test that spawned it.
    /// </remarks>
    public static void Start(Action body) => Start(body, "", 0);

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine launched from the <c>go</c> site at
    /// <paramref name="callerFile"/>:<paramref name="callerLine"/>, whose creator is resolved once per site (see
    /// <see cref="CreatorOfSite"/>); <c>builtin.goǃ</c> passes its own caller's site.
    /// </summary>
    public static void Start(Action body, string callerFile, int callerLine) => Start(body, GoStack.Default, callerFile, callerLine);

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine on a <paramref name="stack"/> reservation, launched from the
    /// <c>go</c> site at <paramref name="callerFile"/>:<paramref name="callerLine"/> (see <see cref="Start(Action, string, int)"/>).
    /// </summary>
    public static void Start(Action body, GoStack stack, string callerFile, int callerLine)
    {
        // Captured HERE, on the thread executing the `go` statement -- the new thread's first frame
        // is Run, which knows nothing about who asked for it. `body` IS the goroutine's start
        // function on this overload: nothing wrapped it, so its Method names the Go function.
        (System.Reflection.MethodBase? creator, CodeOffset offset) = CreatorOfSite(callerFile, callerLine, GoFuncPair.Underlying(body).Method);
        StartWithCreator(body, creator, offset, GoFuncPair.Underlying(body).Method, stack: stack);
    }

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine whose START FUNCTION is <paramref name="entry"/>.
    /// </summary>
    /// <remarks>
    /// The `goǃ` arity rungs evaluate Go's argument-at-the-`go`-statement rule by handing this a
    /// CLOSURE (<c>() => action(arg)</c>), whose own Method is the launcher's compiler-generated
    /// lambda rather than the Go function the goroutine runs. Passing the user's delegate alongside
    /// it is what lets <see cref="Entry"/> answer Go's <c>gp.startpc</c> — the fact a goroutine
    /// profile groups by. Two delegates over one method answer one function, so a method group and a
    /// closure are interchangeable here.
    /// </remarks>
    public static void Start(Action body, Delegate entry) => Start(body, entry, "", 0);

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine whose START FUNCTION is <paramref name="entry"/>, launched from the
    /// <c>go</c> site at <paramref name="callerFile"/>:<paramref name="callerLine"/> (see <see cref="Start(Action, string, int)"/>).
    /// </summary>
    public static void Start(Action body, Delegate entry, string callerFile, int callerLine) =>
        Start(body, entry, GoStack.Default, callerFile, callerLine);

    /// <summary>
    /// Starts <paramref name="body"/> as a goroutine whose START FUNCTION is <paramref name="entry"/>, on a
    /// <paramref name="stack"/> reservation (see <see cref="Start(Action, Delegate, string, int)"/>).
    /// </summary>
    public static void Start(Action body, Delegate entry, GoStack stack, string callerFile, int callerLine)
    {
        (System.Reflection.MethodBase? creator, CodeOffset offset) = CreatorOfSite(callerFile, callerLine, GoFuncPair.Underlying(entry).Method);
        StartWithCreator(body, creator, offset, GoFuncPair.Underlying(entry).Method, stack: stack);
    }

    // The creator of a `go` statement, ONCE per site. CreatorFrame resolves a frame for every frame on the stack, so
    // calling it at every `go` made a goroutine's creation cost grow with the creator's stack depth: go-cmp's cyclic
    // Transformer test, which recurses 65,536 levels and launches a goroutine from that depth, spent 95% of its time
    // there (386 s; 20 s with the capture stubbed; Go 0.3 s -- measured 2026-10-11). A `go` site's creator never
    // changes, so it is resolved by the walk the first time the site runs and read from this cache after. The site is
    // the launcher's caller (CallerFilePath/CallerLineNumber, which the C# compiler fills in at the `goǃ` call, so
    // converted code needs no change) plus the entry delegate's method, which keeps two `go` statements on one C#
    // line apart. A caller with no site (an empty file or a line of 0) walks every time, as before.
    private static readonly ConcurrentDictionary<(string file, int line, System.Reflection.MethodBase? entry), (System.Reflection.MethodBase? method, CodeOffset offset)> s_creatorBySite = new();

    // Counts the walks CreatorOfSite performs (GolibTests reads it: one per site, never one per `go`).
    internal static long CreatorWalks;

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (System.Reflection.MethodBase? method, CodeOffset offset) CreatorOfSite(string callerFile, int callerLine, System.Reflection.MethodBase? entry)
    {
        if (callerLine <= 0 || string.IsNullOrEmpty(callerFile))
        {
            Interlocked.Increment(ref CreatorWalks);
            return CreatorFrame();
        }

        (string, int, System.Reflection.MethodBase?) site = (callerFile, callerLine, entry);

        if (s_creatorBySite.TryGetValue(site, out (System.Reflection.MethodBase? method, CodeOffset offset) cached))
            return cached;

        Interlocked.Increment(ref CreatorWalks);
        (System.Reflection.MethodBase? method, CodeOffset offset) found = CreatorFrame();
        s_creatorBySite.TryAdd(site, found);

        return found;
    }

    /// <summary>
    /// The guard seam for <see cref="Start"/>: the same launch with the creator SUPPLIED, so a test can
    /// register a goroutine as the runtime's own without a runtime function to execute the `go`.
    /// </summary>
    /// <remarks>
    /// The supplied creator is also the CLASSIFICATION basis: the body stays the recorded start
    /// function, because the profile guards identify their goroutines by it, and a test body is never
    /// a runtime function -- so classifying by it would make every guard a user goroutine.
    /// </remarks>
    internal static void StartForGuard(Action body, System.Reflection.MethodBase? creator) =>
        StartWithCreator(body, creator, CodeOffset.Unknown, GoFuncPair.Underlying(body).Method, systemBasis: creator);

    private static void StartWithCreator(Action body, System.Reflection.MethodBase? creator, CodeOffset creatorOffset, System.Reflection.MethodBase? entry,
        System.Reflection.MethodBase? systemBasis = null, GoStack stack = GoStack.Default)
    {
        long parentId = t_current?.Id ?? 0;

        // A member's child joins its bubble, counted HERE, by the creator, at the go statement (Go's
        // newproc) -- before the child's thread has run a single instruction, so a Wait issued right
        // after the go statement cannot see the bubble idle without it.
        SyncTestBubble? bubble = t_current?.m_bubble;
        bubble?.Spawned();

        // The goroutine EXISTS from here, for the same reason and at the same point: Go's newproc puts
        // the new g into allgs as _Grunnable, carrying `newg.labels = mp.curg.labels`, before the go
        // statement completes. Registering on the child's own thread instead left a started goroutine
        // out of NumGoroutine, runtime.Stack(all) and the goroutine profile until that thread was
        // scheduled -- which runtime/pprof's "goroutine launches" subtest reads as a missing child.
        // The labels are this thread's AsyncLocal, the value the child's flowed context would hold.
        Goroutine goroutine = Register(isMain: false, creator, parentId, entry, s_profileLabels.Value, creatorOffset, systemBasis);

        // Go's newproc traces the create on the creating thread (ExecutionTracer, Q28).
        if (ExecutionTracer.Enabled)
            ExecutionTracer.OnCreate(goroutine);

        // On a REUSED goroutine-sized thread (GoroutineThreadPool), not a new one. Creating a thread costs
        // ~100 µs and does not get faster with more creators (measured on a 16-thread laptop: 6-9.5k threads
        // a second from 1 creator or 100), so a program that starts goroutines by the million spent its life
        // creating threads: runtime's TestChanSendBarrier starts 10M and did not finish inside an hour, and
        // TestConcurrentReadsAfterGrowth starved beside it (2026-10-23). The body runs under this creator's
        // ExecutionContext, as a new thread's start would have flowed it, and the thread is reset before
        // the next goroutine; one that exits locked to its thread takes the thread with it, as in Go.
        try
        {
            GoroutineThreadPool.Run(() => Run(body, goroutine, bubble), stack);
        }
        catch
        {
            Unregister(goroutine);
            bubble?.SpawnFailed();
            throw;
        }
    }

    /// <summary>
    /// Installs a HOST policy that contains a non-panic exception escaping a goroutine instead of
    /// letting it terminate the process.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A converted program must NOT call this: Go's behavior for an unhandled failure in a goroutine
    /// IS process death, and that fidelity is the default here (the exception reaches golib's
    /// AppDomain backstop, which reports it and exits 2). The policy exists for a host that runs many
    /// independent Go programs in one process — the converted-test host — where killing the process
    /// discards every result it had not yet written and blanks the tail of the package's run. There,
    /// one goroutine's infrastructure failure belongs to ONE test.
    /// </para>
    /// <para>
    /// A <c>PanicException</c> (or any exception that maps to a Go runtime panic) is NEVER offered to
    /// the policy: a panic crossing a goroutine root keeps its Go-faithful fatal path even under a
    /// host, because that is what Go does and what the differential oracle must observe. The one
    /// exception is a panic made from a .NET refusal (a <see cref="NotSupportedException"/>): Go raises
    /// none there, so it is the host's failure and stays one test's.
    /// </para>
    /// </remarks>
    public static void ContainUnhandledExceptions(Action<Exception> policy)
    {
        ArgumentNullException.ThrowIfNull(policy);
        Volatile.Write(ref s_containment, policy);
    }

    /// <summary>
    /// Installs a HOST observer that is handed a PANIC escaping a goroutine root, immediately before
    /// the fatal path it is entitled to takes the process down.
    /// </summary>
    /// <remarks>
    /// <para>
    /// This contains nothing and cannot: an unrecovered panic in a goroutine kills a Go program, so
    /// it kills a converted one (see <see cref="ContainUnhandledExceptions"/> for why a host may not
    /// opt out of that). The observer runs from an exception FILTER — first pass, before any unwind —
    /// and the filter always declines, so the panic still reaches golib's AppDomain backstop with its
    /// stack intact and the intervening finally blocks unrun, byte-identical to an unobserved run.
    /// </para>
    /// <para>
    /// It exists because that fatal path is FRAMELESS by design: the backstop prints the panic VALUE
    /// and exits 2, which is Go's own report and exactly what a converted program should print. A
    /// host running many independent Go programs in one process needs more than the value — WHICH
    /// program died, WHERE it faulted, and a last chance to flush the results it has already gathered
    /// but not yet written. Without this, a goroutine panic anywhere in a converted package's test
    /// suite erased every verdict in the run and reported one line with no frame in their place.
    /// </para>
    /// </remarks>
    public static void ObserveUnhandledPanic(Action<PanicException> observer)
    {
        ArgumentNullException.ThrowIfNull(observer);
        Volatile.Write(ref s_panicObserver, observer);
    }

    /// <summary>
    /// Registers the calling thread as the MAIN goroutine.
    /// </summary>
    /// <remarks>
    /// Called once from golib's module initializer, which runs on the thread that first touches
    /// golib — <c>main</c>, in a converted program. The main goroutine is registered so that the
    /// live count includes it, as Go's does; it is not marked as "on a goroutine", so the
    /// <c>runtime.Goexit</c> gate keeps reading false there.
    /// </remarks>
    internal static void RegisterMainGoroutine()
    {
        // The main goroutine's exit is Go's runtime.main tail: a main that returns while another goroutine is
        // panicking does not exit 0 before that goroutine's report (MainExit; the `defer wg.Done(); panic(v)` race).
        MainExit.Install();

        if (t_current is not null)
            return;

        t_current = s_main = Register(isMain: true, creator: null, parentId: 0, entry: null, labels: null);
        Volatile.Write(ref s_main.m_threadId, Environment.CurrentManagedThreadId);
    }

    // The first frame above golib's own launch machinery -- the `goǃ` rungs live on `builtin`, Start
    // and this walk on Goroutine, and go2cs-gen's interceptor of a bounded `go` statement forwards to a
    // rung from a frame of its own (namespace go2cs.Interceptors) -- located by IDENTITY rather than by
    // a skip count, so a rung the JIT inlines (they are one-line bodies, exactly the shape it inlines
    // eagerly) cannot shift the answer onto the wrong function. No file info: see Creator. The frame's offsets ride along
    // (see CreatorOffset). A MethodBase, not a name: Creator is matched by identity and resolved to Go's
    // file and line through its IL offset.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Reads the frame method's identity and declaring type, which a running method keeps under any trim. A frame " +
                        "without its metadata (Native AOT) is skipped. Only Creator and CreatorOffset degrade, the traceback's 'created by' " +
                        "line and gopc; IsSystem reads systemBasis ?? entry ?? creator, and Entry is the launching delegate's method. Proof: " +
                        "GolibAotProbe's recover, re-panic, recovers:true and goroutine scenarios, same stdout on JIT and TrimMode=full.")]
    private static (System.Reflection.MethodBase? method, CodeOffset offset) CreatorFrame()
    {
        foreach (System.Diagnostics.StackFrame frame in new System.Diagnostics.StackTrace(fNeedFileInfo: false).GetFrames())
        {
            System.Reflection.MethodBase? method = frame.GetMethod();

            if (method is null)
                continue;

            Type? declaring = method.DeclaringType;

            if (declaring == typeof(Goroutine) || declaring == typeof(builtin) || declaring?.Namespace == InterceptorNamespace)
                continue;

            return (method, new CodeOffset(frame.GetILOffset(), frame.GetNativeOffset()));
        }

        return (null, CodeOffset.Unknown);
    }

    // The namespace go2cs-gen declares its interceptors in (go.lib.targets admits it as InterceptorsNamespaces).
    private const string InterceptorNamespace = "go2cs.Interceptors";

    // `labels` seeds the profile mirror INSIDE the gate's shared section, together with the insertion:
    // a goroutine a profile can see is never one whose labels it cannot (see s_profileGate).
    private static Goroutine Register(bool isMain, System.Reflection.MethodBase? creator, long parentId, System.Reflection.MethodBase? entry, object? labels,
        CodeOffset? creatorOffset = null, System.Reflection.MethodBase? systemBasis = null)
    {
        s_profileGate.EnterReadLock();

        Goroutine goroutine;

        try
        {
            goroutine = new(Interlocked.Increment(ref s_nextId), isMain, creator, creatorOffset ?? CodeOffset.Unknown, parentId, entry, systemBasis)
            {
                m_profileLabels = labels
            };

            s_live[goroutine.Id] = goroutine;
        }
        finally
        {
            s_profileGate.ExitReadLock();
        }

        // THE ORDER OF THESE THREE IS A PROOF'S PREMISE (MainGoexit.NothingLeft; J674, G's review): the count moves
        // first, the epoch after it, the system count last. A reader that takes the counts between two equal readings
        // of the epoch then never misses this goroutine: if it read the count before this line, the epoch moves after
        // its first reading and before its second. With the epoch first, a reader could take the new epoch, the old
        // count and the new epoch again, and end a program whose timer had just started this goroutine. The system
        // count last errs toward one user goroutine too many for a moment, never one too few.
        Interlocked.Increment(ref s_count);

        // A new goroutine moves the deadlock epoch, inside the `go` statement that creates it (Goroutine.Deadlock.cs).
        Interlocked.Increment(ref s_epoch);

        if (goroutine.IsSystem)
            Interlocked.Increment(ref s_systemCount);

        return goroutine;
    }

    // TEST-ONLY: a multiplexed goroutine that is in no registry, for GolibTests rows that Mount it on one thread and then
    // another (MountedThreadStateTests). It counts toward nothing and no scheduler runs it.
    internal static Goroutine NewMultiplexedForTest() =>
        new(Interlocked.Increment(ref s_nextId), isMain: false, creator: null, CodeOffset.Unknown, parentId: 0, entry: null, systemBasis: null)
        {
            m_multiplexed = true
        };

    private static void Unregister(Goroutine goroutine)
    {
        if (s_live.TryRemove(goroutine.Id, out _))
        {
            // The system count first, the count after it: nothing moves the epoch here, so UserCount (the count
            // less the system count, read in that order) must never answer one too few while a system goroutine
            // ends beside a live user goroutine. In this order it answers one too many for a moment, which only
            // makes a reader look again (MainGoexit.NothingLeft).
            if (goroutine.IsSystem)
                Interlocked.Decrement(ref s_systemCount);

            Interlocked.Decrement(ref s_count);
        }
    }

    private static int ResolveStackReserve(string variable, int defaultReserve)
    {
        string? setting = Environment.GetEnvironmentVariable(variable);

        if (string.IsNullOrWhiteSpace(setting))
            return defaultReserve;

        // 0 is meaningful and deliberately allowed: it hands Thread the framework default (~1MB),
        // which is the escape hatch for a host where reserved address space is genuinely scarce.
        if (TryParseByteSize(setting, out long bytes) && bytes >= 0 && bytes <= int.MaxValue)
            return (int)bytes;

        // Loud once, never fatal, and on stderr so it cannot contaminate a converted program's
        // compared stdout: a misspelled override that silently did nothing would be indistinguishable
        // from one that worked.
        Console.Error.WriteLine(
            $"go2cs: ignoring {variable}=\"{setting}\" — expected a byte count with an " +
            $"optional B, KiB, MiB or GiB suffix; using the default {defaultReserve / (1024 * 1024)}MiB reservation.");

        return defaultReserve;
    }

    // A bounded reservation never exceeds the default one; 0 (the framework default) in either is the smaller.
    internal static int BoundedReserve(int bounded, int defaultReserve) =>
        bounded == 0 || defaultReserve == 0 ? 0 : Math.Min(bounded, defaultReserve);

    // Go's own convention for a memory-sized environment variable (GOMEMLIMIT): a decimal byte count
    // with an optional power-of-two unit suffix.
    internal static bool TryParseByteSize(string setting, out long bytes)
    {
        // Deliberately a LOCAL, not a static field: s_stackReserve's initializer calls this, and
        // static field initializers run in TEXTUAL order — a static table declared below it would
        // still be null here, and only for the one input (an override that is actually set) that
        // reaches this far.
        // Longest match first: "KiB" must be tested before "B".
        ReadOnlySpan<(string Suffix, long Factor)> suffixes =
        [
            ("KiB", 1024L),
            ("MiB", 1024L * 1024L),
            ("GiB", 1024L * 1024L * 1024L),
            ("B", 1L)
        ];

        bytes = 0;

        ReadOnlySpan<char> value = setting.AsSpan().Trim();
        long scale = 1;

        foreach ((string suffix, long factor) in suffixes)
        {
            if (!value.EndsWith(suffix, StringComparison.Ordinal))
                continue;

            value = value[..^suffix.Length].TrimEnd();
            scale = factor;
            break;
        }

        if (!long.TryParse(value, NumberStyles.None, CultureInfo.InvariantCulture, out long count))
            return false;

        try
        {
            bytes = checked(count * scale);
        }
        catch (OverflowException)
        {
            return false;
        }

        return true;
    }

    // The goroutine ROOT itself, on the CALLING thread. Start queues it; GolibTests calls it directly,
    // because the root's policy can only be observed from a thread whose exception the caller can
    // still catch — the real path ends in an unhandled exception and a dead process by design.
    internal static void Run(Action body) => Run(body, creator: null, parentId: 0, entry: GoFuncPair.Underlying(body).Method);

    // A goroutine whose creator was in a synctest bubble (and already counted it there) joins it here.
    internal static void Run(Action body, SyncTestBubble? bubble) => Run(body, creator: null, parentId: 0, entry: GoFuncPair.Underlying(body).Method, bubble);

    internal static void Run(Action body, System.Reflection.MethodBase? creator, long parentId, System.Reflection.MethodBase? entry) =>
        Run(body, creator, parentId, entry, bubble: null);

    internal static void Run(Action body, System.Reflection.MethodBase? creator, long parentId, System.Reflection.MethodBase? entry, SyncTestBubble? bubble) =>
        Run(body, Enter(creator, parentId, entry), bubble);

    // A `go` statement's root: the goroutine was registered by its creator (StartWithCreator).
    // DebuggerNonUserCode: it calls the user's goroutine body, so Just My Code shows the body as the
    // thread's first frame (the thread is named goroutine-N by Adopt).
    [System.Diagnostics.DebuggerNonUserCode]
    private static void Run(Action body, Goroutine registered, SyncTestBubble? bubble)
    {
        Scope entered = Adopt(registered);

        if (ExecutionTracer.Enabled)
            ExecutionTracer.OnStart(registered);

        Run(body, entered, bubble);
    }

    private static void Run(Action body, Scope entered, SyncTestBubble? bubble)
    {
        using Scope scope = entered;

        if (bubble is not null && t_current is { } member)
            member.m_bubble = bubble;

        try
        {
            body();
        }
        // Clause order is load-bearing: a GoexitException is not a panic either, so it would satisfy
        // the containment filter below and be reported as a host failure. It is handled here first.
        catch (GoexitException)
        {
            // runtime.Goexit: THIS goroutine ends here. Its deferred calls have already run on the
            // way out (GoFunc.HandleFinally), recover() never saw the unwind (GoexitException is not
            // a PanicException), and no other goroutine is affected — Go's three Goexit properties,
            // all of them falling out of machinery that already existed.
        }
        catch (Exception ex) when (CanContain(ex))
        {
            // A host installed a containment policy and this is not a panic — hand it over instead
            // of letting it reach the process-killing backstop. The filter (rather than a catch and
            // rethrow) is deliberate: when nothing contains the exception, NO handler matches and the
            // runtime's unhandled path is reached with the stack intact and the intervening finally
            // blocks unrun — byte-identical to the behavior before any of this existed. A
            // PanicException never reaches a policy at all: it stays unhandled and hits golib's
            // AppDomain backstop, which reports it Go-style and exits 2, exactly as Go crashes on an
            // unrecovered panic in any goroutine.
            Volatile.Read(ref s_containment)!(ex);
        }
        catch (Exception ex) when (Observed(ex))
        {
            // Unreachable by construction: Observed always returns false, so this root catches a
            // panic no more than it did before an observer could exist. The clause is here only to
            // give the filter — which runs while the panicking stack is still standing — a place to
            // be attached.
        }

        // The goroutine ended here (a return, a Goexit, a contained host failure), so no panic of its runs
        // deferred calls any more and it must not keep a returning main waiting (MainExit). Deliberately NOT in
        // the scope's Dispose: a panic escaping to the backstop disposes the scope on its way out, BEFORE the
        // backstop starts its report (measured on net10.0), and clearing there let main exit 0 in between.
        MainExit.PanicDefersEnded(GoThreadState.Current);
    }

    private static bool CanContain(Exception ex) =>
        Volatile.Read(ref s_containment) is not null &&
        (!RuntimeErrorPanic.TryAsPanic(ex, out PanicException? panic) || panic.InnerException is NotSupportedException);

    // Hands an escaping panic to the host observer and ALWAYS declines it. Reached only after
    // CanContain has said no, which for a panic is unconditional.
    private static bool Observed(Exception ex)
    {
        // Nothing catches this exception now: it escapes the goroutine to golib's backstop, which reports it and
        // exits 2. That is Go's startpanic_m, marked HERE, in the first pass, because the second pass runs this
        // goroutine's scope Dispose before the backstop starts, and a returning main must not exit 0 between
        // them (MainExit).
        MainExit.BeginFatal(2);

        // The same second pass clears t_current before the backstop's report reads it, so the goroutine the report
        // names is recorded now, with the exception it is recorded for (Crashing).
        t_escaped = ex;
        t_escapedFrom = t_current;

        if (Volatile.Read(ref s_panicObserver) is not { } observer)
            return false;

        // Adoption also snapshots the panic's ORIGIN (RuntimeErrorPanic's documented side effect at
        // every adoption point), so a panic that passed through no defer frame at all — nothing to
        // catch it between the fault and here — still reports where it faulted rather than naming
        // this root.
        if (!RuntimeErrorPanic.TryAsPanic(ex, out PanicException? panic))
            return false;

        try
        {
            observer(panic);
        }
        catch
        {
            // An observer is a diagnostic, never a participant: whatever it does, or fails to do,
            // the panic reaches the fatal path unchanged.
        }

        return false;
    }

    /// <summary>
    /// Restores the wait reason a matching <see cref="Park"/> replaced.
    /// </summary>
    public readonly struct ParkScope : IDisposable
    {
        private readonly Goroutine? m_goroutine;
        private readonly int m_previous;
        private readonly bool m_handoff;

        internal ParkScope(Goroutine goroutine, int previous, bool handoff = false)
        {
            m_goroutine = goroutine;
            m_previous = previous;
            m_handoff = handoff;
        }

        public void Dispose()
        {
            // Inert when Park found no identity: a thread that is not a goroutine parks nothing.
            if (m_goroutine is null)
                return;

            // M:N: a thread that blocked under a hand-off takes a P back before it runs on.
            if (m_handoff)
                GoScheduler.ExitBlocked();

            int current = Volatile.Read(ref m_goroutine.m_waitReason);

            // The outermost scope ends: the runtime's g returns to _Grunning BEFORE the reason clears,
            // so an observer that reads the reason as Zero never sees the status still waiting. If a
            // waker readied it (Ready), the g is already _Grunnable and only Go's execute half is
            // left; otherwise ready and execute happen here, collapsed, as they always did.
            if (m_previous == (int)WaitReason.Zero)
            {
                // The wakee runs again: the execution tracer's start after an unblock (Q28).
                if (ExecutionTracer.Enabled)
                    ExecutionTracer.OnResume(m_goroutine);

                // A park its bubble counted idle and nobody readied (a refused commit, a timeout):
                // back in the running count now. A readied one was put back by its waker.
                if (m_goroutine.m_bubble is { } bubble && Interlocked.Exchange(ref m_goroutine.m_bubbleIdle, 0) == 1)
                    bubble.Resumed();

                if (Interlocked.Exchange(ref m_goroutine.m_parkTransitioned, 0) == 1)
                    ParkTransition?.Invoke((WaitReason)(current & ~ReadiedFlag), false);
                Volatile.Write(ref m_goroutine.m_waitReason, (int)WaitReason.Zero);
                return;
            }

            // A nested scope restores the enclosing reason and CARRIES a readied bit into it: the wake
            // landed while the inner scope was the one showing, and it belongs to the goroutine.
            Volatile.Write(ref m_goroutine.m_waitReason, m_previous | (current & ReadiedFlag));
        }
    }

    /// <summary>
    /// Ends the user-work window a matching <see cref="EnterUserWork"/> opened.
    /// </summary>
    public readonly struct UserWorkScope : IDisposable
    {
        private readonly Goroutine? m_goroutine;

        internal UserWorkScope(Goroutine goroutine)
        {
            m_goroutine = goroutine;
        }

        public void Dispose()
        {
            // Inert when EnterUserWork found no identity: a thread that is not a goroutine is not
            // in any profile's population to begin with.
            if (m_goroutine is null)
                return;

            Interlocked.Decrement(ref m_goroutine.m_userWork);
        }
    }

    /// <summary>
    /// Marks a thread golib did not create, and that carries no goroutine identity, as a goroutine for the span of
    /// one native-to-Go callback, and gives the thread back clean when the scope ends.
    /// </summary>
    /// <remarks>
    /// Go's <c>cgocallback</c> finds no <c>g</c> on such a thread, binds an extra M (<c>needAndBindM</c>), runs the
    /// callback as a goroutine on it, and gives the M back when the callback returns (<c>dropm</c>). The thread is a
    /// C library's and outlives the callback, so ending the scope does what a pooled thread's reuse does: every
    /// registered thread-static is reset (<see cref="GoroutineThreadState"/>), and a name the scope gave the thread
    /// is taken back. Otherwise exactly <see cref="Enter()"/>, including the inert scope on a thread that already has
    /// an identity (docs/phase4/DESIGN-native-call-seam.md §6.3, its 2026-11-08 block).
    /// </remarks>
    public static Scope EnterForeignCallback()
    {
        if (t_current is not null)
            return default;

        bool named = Thread.CurrentThread.Name is not null;
        Goroutine goroutine = Register(isMain: false, creator: null, parentId: 0, entry: null, s_profileLabels.Value);
        _ = Adopt(goroutine);

        return new Scope(goroutine, owned: true, dropThread: true, clearName: !named);
    }

    /// <summary>
    /// Retires the goroutine identity a matching <see cref="Enter"/> minted.
    /// </summary>
    public readonly struct Scope : IDisposable
    {
        private readonly Goroutine? m_goroutine;

        // Whether disposing retires the goroutine from the registry. Enter() minted its goroutine
        // and owns it; EnterAsMain() only lent this thread an identity that outlives the scope.
        private readonly bool m_owned;

        // Whether disposing also gives the thread back as the pool gives back a reused one, and whether the
        // name Adopt gave it goes too: Go's dropm, for a foreign thread (EnterForeignCallback).
        private readonly bool m_dropThread;
        private readonly bool m_clearName;

        internal Scope(Goroutine goroutine, bool owned, bool dropThread = false, bool clearName = false)
        {
            m_goroutine = goroutine;
            m_owned = owned;
            m_dropThread = dropThread;
            m_clearName = clearName;
        }

        public void Dispose()
        {
            // Inert when Enter() found an identity already in place: that scope minted nothing, so
            // it retires nothing. A thread that finished its goroutine must stop looking like one.
            if (m_goroutine is null)
                return;

            t_current = null;

            // Only this thread's own claim: another thread may have taken the main identity since.
            Interlocked.CompareExchange(ref m_goroutine.m_threadId, 0, Environment.CurrentManagedThreadId);

            if (m_owned)
            {
                // A member leaves its bubble as it exits (Go: -> _Gdead). Running when it exits: a
                // goroutine ends on its own thread.
                if (m_goroutine.m_bubble is { } bubble)
                {
                    m_goroutine.m_bubble = null;
                    bubble.Exited(m_goroutine);
                }

                // Go's goexit traces the destroy on the goroutine's own thread (ExecutionTracer, Q28).
                if (ExecutionTracer.Enabled)
                    ExecutionTracer.OnDestroy(m_goroutine);

                Unregister(m_goroutine);
            }

            if (m_dropThread)
            {
                GoroutineThreadState.ResetForReuse();

                if (m_clearName)
                    Thread.CurrentThread.Name = null;
            }
        }
    }
}

/// <summary>
/// What a goroutine is doing, as the runtime accounts for it.
/// </summary>
internal enum GoroutineState
{
    /// <summary>
    /// Runnable or running — the CLR schedules the goroutine's thread.
    /// </summary>
    Running,

    /// <summary>
    /// Blocked on a Go-semantic wait (a channel operation, a semaphore, a sleep).
    /// </summary>
    Parked
}

/// <summary>
/// One goroutine, as a profile records it: the function it started in, and the profile labels it
/// carries.
/// </summary>
/// <remarks>
/// The unit of <see cref="Goroutine.ProfileSnapshot"/>. <see cref="Function"/> is Go's
/// <c>gp.startpc</c> and is <c>null</c> for a goroutine that no <c>go</c> statement started — the
/// main goroutine, and a thread a host entered directly — which a caller renders as an EMPTY stack
/// rather than inventing a frame for. <see cref="Labels"/> is Go's <c>gp.labels</c> and is opaque
/// here by design; the caller that set it is the caller that understands it.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoroutineProfileEntry
{
    internal GoroutineProfileEntry(System.Reflection.MethodBase? function, object? labels)
    {
        Function = function;
        Labels = labels;
    }

    /// <summary>
    /// The function the goroutine's body begins in — Go's <c>gp.startpc</c> — or <c>null</c>.
    /// </summary>
    public System.Reflection.MethodBase? Function { get; }

    /// <summary>
    /// The goroutine's profile labels — Go's <c>gp.labels</c> — or <c>null</c>.
    /// </summary>
    public object? Labels { get; }
}
