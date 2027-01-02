// managed_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from or inspired by Go, whose notices they carry (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - LockOSThread, UnlockOSThread, lockOSThread, unlockOSThread: DERIVED FROM src/runtime/proc.go, Go 1.26.11, funcs
//   LockOSThread, UnlockOSThread, lockOSThread, unlockOSThread. Go's bodies, each telling golib's goroutine of the
//   change.
// - timeHistogram.record: DERIVED FROM src/runtime/histogram.go, Go 1.26.11, method timeHistogram.record. Go's body
//   and comments.
// - writeErrData: DERIVED FROM src/runtime/runtime.go, Go 1.26.11, func writeErrData. Go's body, writing through
//   golib's standard error.
// - Gosched, stopTheWorld, startTheWorld, gcount: INSPIRED BY src/runtime/proc.go, Go 1.26.11, funcs Gosched,
//   stopTheWorld, startTheWorld, gcount. The same contract on managed primitives, with no scheduler to stop.
// - GOMAXPROCS, SetDefaultGOMAXPROCS, NumCgoCall, NumGoroutine, totalMutexWaitTimeNanos: INSPIRED BY
//   src/runtime/debug.go, Go 1.26.11, funcs GOMAXPROCS, SetDefaultGOMAXPROCS, NumCgoCall, NumGoroutine,
//   totalMutexWaitTimeNanos. The same answers from the managed runtime's own counts.
// - GC: INSPIRED BY src/runtime/mgc.go, Go 1.26.11, func GC. A full collection through the CLR's collector, with Go's
//   cycle bookkeeping.
// - metricsLock, metricsUnlock, readMetricsLocked: INSPIRED BY src/runtime/metrics.go, Go 1.26.11, funcs metricsLock,
//   metricsUnlock, readMetricsLocked. The same locking and reads over managed metric sources.
// - ReadMemStats, flushallmcaches, consistentHeapStats.read: INSPIRED BY src/runtime/mstats.go, Go 1.26.11, funcs
//   ReadMemStats, flushallmcaches; method consistentHeapStats.read. MemStats filled from the CLR's heap counters.
// - goroutineProfileWithLabels, Stack: INSPIRED BY src/runtime/mprof.go, Go 1.26.11, funcs
//   goroutineProfileWithLabels, Stack. The same profile and stack text, rendered from managed stack frames.
// - runtime_debug_WriteHeapDump: INSPIRED BY src/runtime/heapdump.go, Go 1.26.11, func runtime_debug_WriteHeapDump. A
//   minimal heap dump in Go's format.
// - shrinkstack: INSPIRED BY src/runtime/stack.go, Go 1.26.11, func shrinkstack. A refusal where there is no
//   goroutine stack to shrink.
// - spanOf: INSPIRED BY src/runtime/mheap.go, Go 1.26.11, func spanOf. The answer for a heap with no spans.
// - Goexit: INSPIRED BY src/runtime/panic.go, Go 1.26.11, func Goexit. The same exit of the goroutine after its
//   deferred calls, through golib.
// - Callers: INSPIRED BY src/runtime/extern.go, Go 1.26.11, func Callers. The same program counters, from managed
//   stack frames mapped to Go positions.
// - callers: INSPIRED BY src/runtime/traceback.go, Go 1.26.11, func callers. The same, for the runtime's own callers.
// - Frames.Next, FuncForPC, Func.Name, Func.Entry, Func.FileLine: INSPIRED BY src/runtime/symtab.go, Go 1.26.11, func
//   FuncForPC; methods Frames.Next, Func.Name, Func.Entry, Func.FileLine. The same frames and names, resolved through
//   go2cs's position maps and portable PDBs.
// - rawstring: INSPIRED BY src/runtime/string.go, Go 1.26.11, func rawstring. The same allocation, as a managed byte
//   array.
// - efaceHash, ifaceHash: INSPIRED BY src/runtime/alg.go, Go 1.26.11, funcs efaceHash, ifaceHash. The same hashes
//   over the dynamic managed value.
// - the crash and fatal tracebacks, the GOMAXPROCS and CPU-stats machinery, the print sink, the GC cycle driver, the
//   sysmon tick, the frame resolver and position-map reader, the panic splicer, and the Go* probes: original go2cs
//   code. The managed runtime's own machinery.

// The runtime package's PROCESS-CONTROL surface, reimplemented on managed primitives.
//
// Everything here is a public runtime API whose Go body drives machinery that does not exist
// under the CLR — stopTheWorld/startTheWorld, gcStart and the mark/sweep engine, mcall(gosched_m),
// and the g/m/p stack walk. Converted faithfully they compile, then die on the first getg() or
// mcall() assembly stub: sync's TestPool died in debug.SetGCPercent, TestOnceXGC in runtime.GC →
// gcStart → acquirem → getg, TestParallelReaders in GOMAXPROCS → stopTheWorldGC → semacquire →
// getg, and runtime.Gosched → mcall took the whole test host down mid-run.
//
// The fork this takes is the one sync's Mutex/notifyList established (docs/Baseline-vs-
// FullConversion.md, "Hand-owning a package to make it OPERATIONAL"): where a Go mechanism has no
// managed counterpart but its PUBLIC CONTRACT does, reimplement the CONTRACT at the API boundary
// and never emulate the mechanism. The alternative — synthesizing a fake g/m so the converted
// scheduler can walk it — buys nothing: the code underneath would still need a real run queue, a
// real heap, and real stacks. Everything below these entry points stays auto-converted and simply
// becomes unreachable.
//
// The converter drops the auto forms of exactly these declarations (manualConversionFuncs
// ["runtime"] in go2cs/manualTypeOperations.go), leaving a placeholder comment at each site.
//
// Honest divergences, stated once:
//   - GOMAXPROCS is a real GET/SET of a remembered value but does NOT cap parallelism: a goroutine
//     is a managed thread and the CLR schedules it. The universal test idiom
//     `defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(n))` is exactly right; a program that measures
//     actual parallelism against it is capability-divergent.
//   - Stack() walks the MANAGED stack and renders it in GO'S SHAPE (`<pkg>.<Func>()` + a
//     tab-indented `<file>:<line>`), because a traceback is observable output that Go programs and
//     Go's own tests grep by package-qualified function name. Frames that already unwound are
//     recovered for the case that matters: while a panic is in flight, golib's snapshot of the
//     panic's origin is appended below the live frames — where Go's traceback also shows them,
//     since a deferred call runs on top of gopanic. Frames that are not converted Go code (golib,
//     the BCL, the test host) keep their .NET names rather than being given invented Go ones. Go's
//     `+0x<offset>` PC delta is the call's offset in the machine code the JIT made.
//   - Stack(all=true) enumerates EVERY live goroutine — golib's registry, in goid order, as Go
//     dumps them — with a truthful header per goroutine: the id the registry minted, and the wait
//     reason the park accounting recorded (Go's own waitReasonStrings; see golib's WaitReason).
//     The CALLING goroutine's block carries real frames; every other goroutine's carries ONE line
//     saying its stack is unavailable, because the CLR has no supported cross-thread stack walk and
//     inventing frames for an unwalked stack is the one thing a traceback must not do. Capturing a
//     goroutine's own stack AT PARK TIME is Stage B of docs/phase4/DESIGN-cooperative-scheduler.md,
//     held behind the synthetic-PC registry that would symbolize it. Two further honest limits:
//     `running` covers Go's _Grunnable as well as _Grunning (no P, no run queue, nothing to ask),
//     and Go's ` (scan)` / `, N minutes` / `, locked to thread` header decorations are omitted
//     rather than invented.
//   - ReadMemStats fills the fields the CLR genuinely measures and leaves the allocator-internal
//     ones (Mallocs/Frees/HeapObjects/BySize) zero rather than inventing numbers. The per-GC pause
//     history, LastGC, PauseTotalNs and NumGC come from golib's GcPauseRecorder (one gen2 recorder,
//     one ring, one snapshot shared with runtime/debug.readGCStats); HeapReleased is
//     max(0, committedHighWater - currentCommitted). Both are docs/phase4/DESIGN-readmemstats-
//     surface.md, ratified 2026-08-21 — read the recorder's own header for the mechanism, the
//     measured boundaries and the GO2CS_GC_PAUSE_HISTORY=0 escape hatch. HeapSys is the
//     committed bytes and the released ones, as in Go, so HeapIdle >= HeapReleased holds; and Sys is the
//     sum Go documents, HeapSys + StackSys + MSpanSys + MCacheSys + BuckHashSys + GCSys + OtherSys, whose
//     other terms are Go's own counters of what the converted runtime took from the system beside the
//     heap (0 in most programs). runtime/metrics.Read reports the heap from
//     the same reading (ManagedHeap). GCCPUFraction stays ZERO
//     for the same rule: the adjacent CLR quantity, PauseTimePercentage, is pause time as a share of
//     wall time since the last GC, where Go's field is GC's share of the program's available CPU
//     since it started — a number in the right range and of the wrong kind.
//   - Goexit is exact for the GOROUTINE case (defers run, recover() sees nil, no other goroutine is
//     affected) and GATED for the main goroutine, whose "main ends but the program keeps running"
//     shape has no managed counterpart yet — docs/phase4/DESIGN-goexit.md option C.
//   - gcount — and therefore NumGoroutine, /sched/goroutines, and the goroutine profile's size and
//     count — reports golib's live goroutine registry. It COUNTS UP EARLY-BY-ONE AND DECAYS LATE.
//     Measured against Go on the same program: with eight goroutines blocked on a channel it reads 8
//     where Go reads 9, and immediately after the WaitGroup releases them it reads 9 where Go reads
//     1. Go's own caveat — "all these variables can be changed concurrently, so the result can be
//     inconsistent" — covers the climb; the DECAY LAG is ours, because a goroutine's registry slot is
//     retired after its body returns rather than at the instant it does. Stated in those terms rather
//     than as "approximate" because the DIRECTION is what matters to consumers: a leak check sampling
//     during teardown reads a stale HIGH count, which reads as a leak rather than as a miscount.
//     Not repaired: no consumer's guard needs prompt decay today (net/http/httputil's leak check
//     passes against these values at its `<= 4` threshold), so a timing fix would be speculative
//     machinery. It is a board item whose trigger is the first flaky leak check, or the first
//     consumer that needs prompt decay.
//   - LockOSThread/UnlockOSThread carry GO'S WHOLE BODY, and the split is worth stating exactly.
//     The BINDING they exist to provide — "this goroutine will not be migrated to another OS
//     thread" — holds BY CONSTRUCTION here, since go2cs runs each goroutine on its own managed
//     thread; that half is a no-op and always was. The ACCOUNTING is NOT: `m.lockedExt`,
//     `m.lockedInt` and the `m.lockedg`/`g.lockedm` back-links are state Go's own suite reads back
//     through `runtime.LockOSCounts`, and until 2026-09-13 these four bodies were empty, so the
//     counters read 0,0 where Go reads 1,0. ⚠ This bullet claimed the WHOLE pair was a no-op by
//     construction, which conflated the two halves and is why the gap survived: the binding was
//     the reason given, and the accounting was never separately checked.
//   - Callers()/callers()/Frames.Next() walk the MANAGED stack projected to GO-LOGICAL frames:
//     only converted Go declarations and function literals count — adapter shells (IGoAdapter) and
//     go2cs-gen forwarders are dispatch plumbing Go has no frame for, and golib/the BCL/the test
//     host are not Go code. RELATIVE depths between two Callers calls on one goroutine therefore
//     match Go's logical model (io's multiReader flatten tests assert exactly this). A host method
//     marked GoStackRoot reports the Go frame it stands in for (the test host's testing.tRunner),
//     and a goroutine's walk ends at runtime.goexit as Go's does; the main goroutine's runtime.main
//     root is modeled while the packages initialize and under main.main. PC values are opaque
//     process-lifetime tokens, never addresses; Frame.Function is the Go spelling (goFrameName);
//     Frame.File/Line name the GO position the conversion recorded for that frame, and the
//     converted `.cs` position where it recorded none (goFramePosition). FuncForPC
//     and Frame.Func stayed unimplemented/nil while a *Func had no managed referent; that
//     premise EXPIRED when ManagedPointerTokens landed, and FuncForPC/Func.Name are managed
//     below as of 2026-08-29, joined by Func.Entry/Func.FileLine as of 2026-09-02. Frame.Func stayed
//     nil until 2026-09-28 (census A2, D3): Frames.Next now sets it for every Go frame, interned per
//     function, with Frame.startLine beside it (see Frames.Next). getcallersp
//     itself remains an honest stub: a caller's stack pointer has no managed answer, so the
//     chain is severed HERE, at the API boundary that does (the methodName precedent).
//     runtime.Caller stays AUTO-converted and works through the same walk, because the funnel it
//     calls — the lower-case `callers` — is hand-owned here too, so it reads the same positions a
//     traceback does. The POSITION MAP is what supplies them: one `[assembly: GoPositionMap]`
//     record per converted file, emitted into that file, carrying the Go file's identity AND its
//     C#-line → Go-line table together. The pair is INDIVISIBLE by construction (coordinator
//     ruling, 2026-08-21) — a Go file paired with a C# line is a position in NEITHER tree — so a
//     frame either has a record and reports a Go position that exists, or has none and reports the
//     converted `.cs` position, which is what golib, the BCL, the hand-owned test host and every
//     whole-file hand-own do. Nothing composes one half from the other. `log`'s TestAll pins
//     `(63|65)` in log_test.go and now reads them, because the conversion recorded them.
//
// Hand-owned: there is no managed_impl.go, so a -stdlib reconvert never regenerates this file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using go.golib;
// The plain namespace using is what brings internal/runtime/atomic's [GoRecv] extension methods
// (Int64.Load and friends) into scope — an alias alone does not participate in extension lookup.
using go.@internal;
using go.@internal.runtime;
using abi = go.@internal.abi_package;
using profilerecord = go.@internal.profilerecord_package;
using label = go.@internal.runtime.pprof.label_package;
using @unsafe = go.unsafe_package;

[module: go.GoManualConversion]

namespace go;

using static runtime_package;

partial class runtime_package
{
    // ⟨OQ-1⟩ as ratified: the GC pause recorder is ALWAYS ON, armed from this package's initializer.
    // The two alternatives were rejected on correctness rather than cost — arming on the first
    // ReadMemStats would make NumGC LESS true than it is today (either reporting 0 when the CLR has
    // really collected N times, or claiming a ring it cannot fill), and arming only under the test
    // host would make a measurement surface answer differently under test than in production, which
    // is the one shape a measurement surface must never have. Its measured price is one finalizer
    // run and one GetGCMemoryInfo call per gen2 collection, which is below the noise floor of a
    // 1.25-1.64 ms collection (docs/phase4/DESIGN-readmemstats-surface.md §7.1.3).
    //
    // runtime/debug arms it from its own module initializer too: either assembly can be the first a
    // program touches, and GcPauseRecorder.Arm is idempotent.
    [ModuleInitializer]
    internal static void ᴛArmGcPauseRecorder()
    {
        GcPauseRecorder.Arm();
    }

    // The traceback half of Go's crash report for a panic nobody recovered. golib composes the
    // report (go.golib.CrashReport) because it is the only assembly both the Phase-4 test host and
    // every converted program share, but it cannot spell a Go frame name or map a converted .cs
    // line back to its Go position — that is this file's machinery. So the dependency inverts
    // exactly as the divide-by-zero panic VALUE does in panicvalues_impl.cs: golib declares the
    // hook, the runtime package fills it here. See docs/phase4/DESIGN-crash-report.md.
    [ModuleInitializer]
    internal static void ᴛRegisterCrashTraceback()
    {
        CrashReport.TracebackRenderer = crashTraceback;
    }

    // Exactly the block debug.Stack() produces, from the same appendGoFrames: the header Go writes
    // above a traceback, then one `<pkg>.<Func>()` line per frame with its tab-indented Go position
    // beneath. A crash renders nothing new — runtime/debug's TestStack already compares these very
    // frames against Go's own expectations, frame for frame.
    private static string crashTraceback(PanicException panic, Exception thrown)
    {
        // PanicTrace is the ORIGIN, snapshotted at the first catch, and is the right answer
        // whenever the panic passed through a deferred sequence: re-raising a stored instance
        // resets Exception.StackTrace to the re-raise point, and a synthesized runtime-error panic
        // was never thrown at all. A panic no frame ever caught — a panic() in a function with no
        // defer, which is what runtime/debug_test.TestMain does — has no snapshot, and there the
        // exception that actually travelled still carries the throw site.
        StackTrace stack = panic.PanicTrace ?? new StackTrace(thrown, fNeedFileInfo: false);
        StringBuilder trace = new();

        // The crashing goroutine's own header, as runtime.Stack writes it (Go's goroutineheader), and under its frames the
        // `go` statement that started it (printcreatedby; none for main). A thread with no goroutine identity keeps the
        // header it always printed.
        Goroutine? crashing = Goroutine.Crashing(thrown);

        if (crashing is null)
            trace.Append("goroutine 1 [running]:\n");
        else
            appendGoroutineHeader(trace, crashing);

        // A panic a deferred call raised while an older one was handled: its own frames, then Go's `panic(...)`, above
        // the older panic's, which PanicTrace already holds (crashChainPrefix). Any other panic prints as it always has.
        List<(string name, string file, int line, bool inlined, int offset)>? prefix = crashChainPrefix(panic);

        // The whole traceback where golib recorded every stretch of it (crashExtendedSite). Otherwise the origin's frames,
        // and under them the frames below its first deferring frame, where the crash can still see them (crashTail). Above
        // that frame a chain's panic was caught once more, when its deferred function caught its own panic first; the
        // nil-func thunk, like a panic the frame raised itself, was not.
        int caughtAbove = prefix is not null && panic.SiteIsTheDeferredCall ? 1 : 0;
        StackFrame[] frames = crashExtendedSite(panic, thrown) ??
            (crashTail(panic, thrown, stack, caughtAbove) is { } below ? [.. stack.GetFrames(), .. below] : stack.GetFrames());

        // The program's own C# frames print too, here and nowhere else (J564; see hostFrameName).
        if (prefix is not null)
        {
            prefix.AddRange(collectGoFrames(frames, panic, host: true));
            printGoFrames(trace, prefix);
        }
        else
        {
            printGoFrames(trace, collectGoFrames(frames, panic, host: true));
        }

        if (crashing is not null)
            appendCreatedBy(trace, crashing);

        return trace.ToString();
    }

    // EVERY DEFERRING FRAME (#59). A panic that goes from one deferring function to the next is caught and raised again at
    // each, and golib records the stretch between the two (PanicException.ExtendSite), as runtime.Callers needs. So the
    // site runs from the throw to the outermost deferring function, and the exception that reached the crash carries the
    // rest, from that function down to the goroutine's root. Where a deferred call raised the panic and nothing further
    // out defers, the site ends at that call, and the rest starts at the deferring function. Returns the two together, or
    // null. ReRaisedBy is set only
    // when the last Run to raise the panic owned its site, and ExtendSite adds a stretch only when the re-raise it read
    // starts at that owner, so a stretch that is not known leaves the older report: a frame may be missing, none is wrong.
    // A chain's frames are the oldest panic's (the one the deferred calls were raised beneath), which PanicTrace starts.
    private static StackFrame[]? crashExtendedSite(PanicException panic, Exception thrown)
    {
        if (!ReferenceEquals(panic, thrown) || panic.ReRaisedBy == 0)
            return null;

        PanicException oldest = panic;

        for (int links = 0; oldest.SiteEndsAtRun && oldest.Beneath is { } beneath && links < 64; links++)
            oldest = beneath;

        if (oldest.SiteOwner != panic.SiteOwner || !ReferenceEquals(oldest.SiteTrace, panic.PanicTrace))
            return null;

        StackFrame[] site = oldest.SiteFrames();

        if (site.Length == 0)
            return null;

        if (!oldest.SiteEndsAtRun)
            return framesBelow(thrown, site[^1].GetMethod()) is { } below ? [.. site, .. below] : null;

        // A deferred call raised the oldest panic and no deferring function stands further out to move the site on: the
        // site ends at that call, and the deferring function and its callers are in the last re-raise. The call is judged
        // as for a splice.
        return spliceableSite(oldest, printed: true) is not null && framesFromRaiser(thrown) is { } rest ? [.. site, .. rest] : null;
    }

    // The frames of the last re-raise from the function whose Run made it, that function listed once: its finally, as
    // ExtendSite keeps it, and then its callers. Null when the re-raised trace has no Go frame.
    private static StackFrame[]? framesFromRaiser(Exception thrown)
    {
        StackFrame[] reRaised = new StackTrace(thrown, fNeedFileInfo: false).GetFrames();
        int first = 0;

        while (first < reRaised.Length && reRaised[first].GetMethod() is { } golibFrame && !isGoSourceFrame(golibFrame))
            first++;

        if (first == reRaised.Length || reRaised[first].GetMethod() is not { } raiser)
            return null;

        int below = first + 1;

        while (below < reRaised.Length && reRaised[below].GetMethod() == raiser)
            below++;

        return [reRaised[first], .. reRaised[below..]];
    }

    // THE FRAMES BELOW THE FIRST DEFERRING FRAME (COORD 2026-10-24, S1). PanicTrace runs from the throw to the panic's
    // FIRST catching frame, and that frame's Run re-raises the stored instance, which restarts its trace. The exception
    // that reached the crash still carries the LAST stretch, from its last re-raise down. When that re-raise was the first
    // catcher's own, the two stretches meet at that frame and together are Go's whole traceback: this returns the frames
    // below it, or null. It is the first catcher's only when nothing below that frame caught the panic before the crash
    // adopted it (Catches: the caughtAbove catches above the frame, then the frame's own and the crash's). This answers
    // where the site was not owned (a catcher whose Run registered nothing to own it); crashExtendedSite answers the rest.
    private static StackFrame[]? crashTail(PanicException panic, Exception thrown, StackTrace origin, int caughtAbove)
    {
        if (!ReferenceEquals(panic, thrown) || panic.Catches != caughtAbove + 2 || panic.PanicTrace is null || origin.FrameCount == 0)
            return null;

        if (origin.GetFrame(origin.FrameCount - 1)?.GetMethod() is not { } catcher || !isGoSourceFrame(catcher))
            return null;

        return framesBelow(thrown, catcher);
    }

    // The frames of the last re-raise below the function that made it, or null when the re-raised trace's first Go frame is
    // not catcher. The re-raised trace names the catcher twice, its finally and then the frame itself at IL offset 0, so
    // the frame is matched by method: no other activation of that method can sit below it uncounted, because an emitted
    // function that defers catches in every activation.
    private static StackFrame[]? framesBelow(Exception thrown, System.Reflection.MethodBase? catcher)
    {
        if (catcher is null)
            return null;

        StackFrame[] reRaised = new StackTrace(thrown, fNeedFileInfo: false).GetFrames();
        int below = 0;

        // The re-raise's own golib frames (GoFrame.Run), then the catcher's frames.
        while (below < reRaised.Length && reRaised[below].GetMethod() is { } raiser && !isGoSourceFrame(raiser))
            below++;

        if (below == reRaised.Length || reRaised[below].GetMethod() != catcher)
            return null;

        while (below < reRaised.Length && reRaised[below].GetMethod() == catcher)
            below++;

        return reRaised[below..];
    }

    // GO'S CHAIN IN A CRASH (C2, 2026-10-24). A panic raised by a deferred call while an older panic was being handled
    // inherits the older one's PanicTrace (InheritThrowSite, which runtime.Stack reads), so a crash printed the older
    // panic's frames alone and lost the deferred call's. Go prints the newer panic's frames, then the gopanic that ran
    // the deferred call as `panic(...)`, then the older panic's. This returns the lines to put above the older panic's
    // frames, or null. Every newer link must pass splicePanic's own rules (spliceableSite: it ends at the Run, and only
    // the deferred delegate that caught first, or the nil-func thunk), and the whole chain must be owned by ONE Run
    // activation on one thread, the ownership splicePanic checks against the Run it walks. Any link that fails leaves the
    // report exactly as it was: a frame may still be missing, but none is wrong. Go's printer hides the runtime fault
    // frames (panicmem, sigpanic, panicdivide, panicwrap) in a crash, so only the `panic` lines are added.
    private static List<(string name, string file, int line, bool inlined, int offset)>? crashChainPrefix(PanicException panic)
    {
        if (panic.Beneath is null || panic.SiteOwner == 0 || panic.SiteOwnerThread is null)
            return null;

        long owner = panic.SiteOwner;
        object thread = panic.SiteOwnerThread;
        List<(string name, string file, int line, bool inlined, int offset)> prefix = [];
        HashSet<PanicException> visited = new(ReferenceEqualityComparer.Instance);
        PanicException link = panic;

        while (link.Beneath is { } beneath)
        {
            if (!visited.Add(link) || link.SiteOwner != owner || !ReferenceEquals(link.SiteOwnerThread, thread) || !link.SiteEndsAtRun)
                return null;

            if (spliceableSite(link) is not { } accepted)
                return null;

            prefix.AddRange(collectGoFrames(accepted.site, link, host: true));

            // The link ends at the Run, so the Run is the last of its raw frames: the call whose place the line names.
            prefix.Add(("panic", rootFrameFile("runtime/panic.go"), GopanicCallsDeferredLine, false,
                accepted.raw is [.., StackFrame run] ? run.GetNativeOffset() : 0));
            link = beneath;
        }

        // The bottom link is the panic whose frames PanicTrace holds: owned by the same activation, or nothing is added.
        if (!visited.Add(link) || link.SiteOwner != owner || !ReferenceEquals(link.SiteOwnerThread, thread))
            return null;

        return prefix;
    }

    /// <summary>
    /// The crash traceback runtime installs into golib's CrashReport, for GolibTests' CrashReportTests: a guard cannot
    /// rely on which renderer another test left installed.
    /// </summary>
    public static string GoCrashTraceback(PanicException panic, Exception thrown) => crashTraceback(panic, thrown);

    // The traceback half of Go's report for a FATAL error — runtime.throw and runtime.fatal, the
    // path no recover() can see. Registered into golib for the same inverted-dependency reason the
    // crash traceback is, and beside it deliberately: golib composes the report and owns the
    // `fatal error:` line, this file owns the goroutine blocks, and neither can move the other's.
    // docs/phase4/DESIGN-fatal-path.md.
    [ModuleInitializer]
    internal static void ᴛRegisterFatalTraceback()
    {
        FatalReport.TracebackRenderer = fatalTraceback;
        FatalReport.DeadlockRenderer = deadlockTraceback;
    }

    // The goroutine blocks of Go's deadlock report (checkdead, runtime/proc.go): every user goroutine in
    // goid order, each a header with its wait reason, its frames, and the `go` statement that started it,
    // one blank line between blocks. Go reports from the scheduler, so no goroutine is the current one:
    // every block is a parked goroutine, and its frames are the ones it captured on its own thread as it
    // entered its forever wait (Goroutine.ForeverWaitStack), because the CLR cannot walk another thread.
    // A goroutine with no capture prints what renderStack prints for any foreign stack.
    // System goroutines are left out, as a user-fault fatal leaves them out of Go's.
    private static string deadlockTraceback()
    {
        StringBuilder trace = new();
        bool partial = false;

        foreach (Goroutine goroutine in Goroutine.DeadlockReportGoroutines())
        {
            if (trace.Length > 0)
                trace.Append('\n');

            // A forever wait prints the reason it captured; an ordinary wait (the deadlock monitor's report) its live one,
            // which cannot change: every goroutine in the report is asleep.
            appendGoroutineHeader(trace, goroutine, WaitReasons.Text(goroutine.ForeverWaitStack is null ? goroutine.Reason : goroutine.ForeverWaitReason));

            if (goroutine.ForeverWaitStack is StackTrace stack)
                printGoFrames(trace, collectGoFrames(stack.GetFrames(), site: null, atCalls: true));
            else
                partial = appendForeignFrames(trace, goroutine);

            appendCreatedBy(trace, goroutine);
        }

        if (partial)
            trace.Append(PartialStacksNote);

        return trace.ToString();
    }

    private static readonly RuntimeMethodHandle s_fatalTracebackMethodHandle =
        typeof(runtime_package).GetMethod(
            nameof(fatalTraceback),
            System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static,
            binder: null,
            [typeof(bool)],
            modifiers: null)!.MethodHandle;

    // Go's fatal dump: the failing goroutine's real frames, then EVERY other goroutine — five
    // headers on the probe's own row at the corpus pin, not one (DESIGN-fatal-path.md §1). It is
    // the same renderStack the panic side and runtime.Stack use; what this method owns is which
    // frames it starts from and which goroutines it is allowed to show.
    //
    // THE BOUNDARY. callerFrames anchors on this method's own frame, so the frames above it are
    // golib's fatal plumbing (FatalReport.Format, FatalReport.Fatal, and whatever delegate stub the
    // runtime put between them) and then the converted function that raised the fatal. Everything
    // up to and including the LAST FatalReport frame is dropped, by TYPE IDENTITY rather than by a
    // name or a count: the first frame rendered is therefore runtime.throw / runtime.fatal itself,
    // which is exactly the frame Go's own traceback begins at, because Go starts its walk from
    // fatalthrow's getcallerpc() — the return address inside throw. Dropping to the LAST such frame
    // rather than skipping while-they-match is what makes a delegate-invoke stub between them
    // harmless.
    //
    // THE SYSTEM-GOROUTINE AXIS is Go's throwType, read here because GOTRACEBACK is read here.
    // Go's gotraceback raises the level for a throwTypeRuntime crash — "the runtime is crashing due
    // to a runtime error, so print system goroutines and runtime frames" — while a throwTypeUser
    // fatal leaves it alone. So a throw shows them unconditionally and a fatal shows them only
    // under GOTRACEBACK=system or crash.
    //
    // The runtime-FRAME half of that same Go sentence is NOT implemented: this renderer has no
    // frame filter, so a `fatal` prints the runtime frames a `throw` does. Stated rather than
    // silently approximated — it costs a user-fault dump some noise and can never hide a frame.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static string fatalTraceback(bool userFault)
    {
        List<StackFrame> above = new(callerFrames(s_fatalTracebackMethodHandle));
        int start = 0;

        for (int i = 0; i < above.Count; i++)
        {
            if (above[i].GetMethod()?.DeclaringType == typeof(FatalReport))
                start = i + 1;
        }

        List<StackFrame> frames = above.GetRange(start, above.Count - start);

        return renderStack(frames, all: true, showSystem: !userFault || s_tracebackShowsSystem);
    }

    // GOMAXPROCS' remembered setting. Go's starts at NumCPU.
    private static nint s_gomaxprocs = Environment.ProcessorCount;

    // GOMAXPROCS sets the maximum number of CPUs that can be executing simultaneously and returns
    // the previous setting. If n < 1, it does not change the current setting.
    public static nint GOMAXPROCS(nint n)
    {
        nint previous = Volatile.Read(ref s_gomaxprocs);

        if (n < 1)
            return previous;

        // Go marks the setting custom before its equal-value return, so a program that sets GOMAXPROCS to
        // the value it already has has still set it: SetDefaultGOMAXPROCS then resets it, and the default no
        // longer follows the CPUs on its own.
        sched.customGOMAXPROCS = true;

        // Wait for sysmon to complete running defaultGOMAXPROCS (s_computeMaxProcsLock, below).
        lock (s_computeMaxProcsLock) { }

        if (n == previous)
            return previous;

        setGOMAXPROCS(n, custom: true);

        return previous;
    }

    // SetDefaultGOMAXPROCS updates the GOMAXPROCS setting to the runtime default, as described by
    // GOMAXPROCS, ignoring the GOMAXPROCS environment variable. Go's body sets newprocs for the
    // converted startTheWorldWithSema, which never runs here, so the setting did not move; this is Go's
    // body over the managed setting.
    public static void SetDefaultGOMAXPROCS()
    {
        nint procs = defaultGOMAXPROCS(0);

        if (!sched.customGOMAXPROCS && procs == Volatile.Read(ref s_gomaxprocs))
        {
            // Nothing to do if we're already using automatic GOMAXPROCS and the limit is unchanged.
            return;
        }

        setGOMAXPROCS(procs, custom: false);
    }

    // The setting's one writer, GOMAXPROCS and SetDefaultGOMAXPROCS alike.
    private static void setGOMAXPROCS(nint n, bool custom)
    {
        // Go changes the P count inside stopTheWorldGC(stwGOMAXPROCS); the pause is recorded the
        // same way (the stop-the-world contract, stopTheWorld below).
        worldStop stw = stopTheWorldGC(stwGOMAXPROCS);

        storeGOMAXPROCS(n, custom);

        startTheWorldGC(stw);
    }

    // What startTheWorld does with newprocs, with the world stopped.
    private static void storeGOMAXPROCS(nint n, bool custom)
    {
        lock (s_cpuStatsLock)
        {
            Volatile.Write(ref s_gomaxprocs, n);

            // procresize's time bookkeeping, verbatim (proc.go): sched.totaltime integrates gomaxprocs over time, and
            // cpuStats.accumulate reads it and the gomaxprocs global to compute /cpu/classes/total. The resize itself is
            // the M:N scheduler's P count, below (GoScheduler.SetProcs; a remembered value with the scheduler off).
            int64 now = nanotime();
            if (sched.procresizetime != 0)
                sched.totaltime += (int64)gomaxprocs * (now - sched.procresizetime);
            sched.procresizetime = now;
            gomaxprocs = (int32)n;
        }

        sched.customGOMAXPROCS = custom;
        GoScheduler.SetProcs((int)n);
    }

    // THE AUTOMATIC UPDATE (W-gmp-e). Go's sysmon, at most once a second, recomputes defaultGOMAXPROCS
    // while the setting is not custom, and when the value changed it wakes a helper goroutine that stops
    // the world and sets it (proc.go: sysmon, sysmonUpdateGOMAXPROCS, updateMaxProcsGoroutine). So a
    // program follows a change of its CPU affinity or of its cgroup's CPU limit without being restarted.
    // The converted bodies never run here (sysmon and runtime.main are the runtime bootstrap), so the
    // managed sysmon tick (Sysmon, below) carries the arm, and the helper is a thread-pool work item.
    // Their state takes managed names beside the converted ones, which stay in proc.cs unreached.
    //
    // Go's synchronization, kept: sysmon holds computeMaxProcsLock while it reads defaultGOMAXPROCS and
    // skips when the setting is custom; GOMAXPROCS(n) marks the setting custom, then takes and releases
    // the lock, so a read in flight finishes first; the helper re-checks custom once the world is
    // stopped. An explicit GOMAXPROCS therefore always wins over an update. SetDefaultGOMAXPROCS takes no
    // part, as in Go. defaultGOMAXPROCS reads the CALLING thread's affinity (sched_getaffinity(0) on
    // linux), and Go's sysmon is the thread that calls it; so is this one.
    //
    // GODEBUG=updatemaxprocs=0 turns it off, as debug.updatemaxprocs does in Go.
    private static readonly object s_computeMaxProcsLock = new();

    // updateMaxProcsG.idle: 1 while the helper waits to be woken. 0 before the update is enabled, while an
    // update is pending, and for good once the helper has returned (below).
    private static int s_updateMaxProcsIdle;
    private static nint s_updateMaxProcsProcs;
    private static int64 s_lastgomaxprocs;

    // defaultGOMAXPROCSUpdateEnable, from the runtime's start-up (startGOMAXPROCS). Go calls it from
    // runtime.main before any package init, so the non-default increment for updatemaxprocs=0 reaches no
    // registered counter and Go's /godebug/non-default-behavior/updatemaxprocs:events reads 0; the call
    // sits in the same place here and reads the same.
    private static void gomaxprocsUpdateEnable()
    {
        if (debug.updatemaxprocs == 0)
        {
            updatemaxprocs.IncNonDefault();
            return;
        }

        // Go's helper goroutine marks itself idle before its first park.
        Volatile.Write(ref s_updateMaxProcsIdle, 1);
    }

    // sysmon's arm: "Check if we need to update GOMAXPROCS at most once per second."
    private static void sysmonCheckGOMAXPROCS(int64 now)
    {
        if (debug.updatemaxprocs != 0 && s_lastgomaxprocs + 1000000000 <= now)
        {
            sysmonGOMAXPROCSUpdate();
            s_lastgomaxprocs = now;
        }
    }

    // sysmonUpdateGOMAXPROCS, verbatim but for the helper's wakeup: a thread-pool work item where Go
    // injects the parked helper goroutine.
    private static void sysmonGOMAXPROCSUpdate()
    {
        nint procs, curr;

        lock (s_computeMaxProcsLock)
        {
            // No update if GOMAXPROCS was set manually.
            if (sched.customGOMAXPROCS)
                return;

            curr = Volatile.Read(ref s_gomaxprocs);
            procs = defaultGOMAXPROCS(0);
        }

        if (procs == curr)
            return;

        // If the helper is not idle, a previous update is still pending.
        if (Interlocked.CompareExchange(ref s_updateMaxProcsIdle, 0, 1) != 1)
            return;

        Volatile.Write(ref s_updateMaxProcsProcs, procs);

        ThreadPool.UnsafeQueueUserWorkItem(static _ => updateMaxProcs(), null);
    }

    // One wakeup of updateMaxProcsGoroutine. When the setting turned custom between sysmon's read and the
    // stop, Go's helper RETURNS: its goroutine ends without marking itself idle again, so no later update
    // is ever made, even after SetDefaultGOMAXPROCS. That is Go's rule, so it is kept: idle stays 0.
    private static void updateMaxProcs()
    {
        worldStop stw = stopTheWorldGC(stwGOMAXPROCS);

        // Still OK to update?
        if (sched.customGOMAXPROCS)
        {
            startTheWorldGC(stw);
            return;
        }

        storeGOMAXPROCS(Volatile.Read(ref s_updateMaxProcsProcs), custom: false);

        startTheWorldGC(stw);

        Volatile.Write(ref s_updateMaxProcsIdle, 1);
    }

    // osinit's and schedinit's GOMAXPROCS steps, which the converted osinit and schedinit (never run here)
    // would take: goenvs_impl.cs's module initializer calls this after parsedebugvars and gcinit, schedinit's
    // order. NumCPU is getCPUCount(), the CPUs the operating system lets the process run on, read once as
    // osinit reads it: not .NET's Environment.ProcessorCount, which also applies DOTNET_PROCESSOR_COUNT
    // and a cgroup quota, neither of which Go's NumCPU reads. On linux, defaultGOMAXPROCSInit opens the
    // process's CPU cgroup, so defaultGOMAXPROCS lowers the default to the cgroup's CPU limit as Go's does
    // (debug.containermaxprocs, on by default); elsewhere it is empty.
    internal static void startGOMAXPROCS()
    {
        numCPUStartup = getCPUCount();
        defaultGOMAXPROCSInit();
        initialGOMAXPROCS();
        gomaxprocsUpdateEnable();
    }

    // schedinit's starting value, verbatim: GOMAXPROCS when a positive number (custom), else Go's default for NumCPU.
    private static void initialGOMAXPROCS()
    {
        int32 procs;
        var (n, err) = @internal.strconv_package.ParseInt(gogetenv(gomaxprocsˢ), 10, 32);

        if (err == nil && n > 0)
        {
            procs = (int32)n;
            sched.customGOMAXPROCS = true;
        }
        else
        {
            procs = defaultGOMAXPROCS(numCPUStartup);
            sched.customGOMAXPROCS = false;
        }

        lock (s_cpuStatsLock)
        {
            Volatile.Write(ref s_gomaxprocs, procs);
            gomaxprocs = procs;
        }
        GoScheduler.SetProcs(procs); // the M:N scheduler's P count starts from it, as Go's Ps do
    }

    // TEST SEAM (goenvs_impl.cs's pattern): the starting value over a given environment, as a process started
    // with it would compute it. The caller restores by passing back what GoStartEnvironment returned.
    public static void GoStartGOMAXPROCS(string[] environment)
    {
        GoParseDebugVarsAtStart(environment);
        initialGOMAXPROCS();
    }

    // TEST SEAM (malloc_impl.cs's pattern: GolibTests is outside the InternalsVisibleTo grant): the value
    // Go's rule gives GOMAXPROCS when nothing set it, defaultGOMAXPROCS(0), which SetDefaultGOMAXPROCS restores.
    public static nint GoDefaultGOMAXPROCSProbe() => defaultGOMAXPROCS(0);

    // THE /cpu/classes ACCOUNTING. Go writes work.cpuStats only at gcMarkTermination
    // (accumulateGCPauseTime, then accumulate, then sched.idleTime reset), which the managed host
    // never runs, so every /cpu/classes metric and ReadCPUStats read 0. This feeds Go's own state
    // from the CLR and leaves accumulate, accumulateGCPauseTime and cpuStatsAggregate.compute
    // auto-converted:
    //   - total: sched.totaltime/procresizetime, kept by GOMAXPROCS above and started below.
    //   - GC pause: the interval's GC.GetTotalPauseDuration delta, times gomaxprocs, through
    //     accumulateGCPauseTime (Go multiplies each pause by maxprocs the same way).
    //   - idle: the interval's total, less the pause CPU, less the process CPU spent outside the
    //     pauses, floored at 0. Go counts Ps sitting in _Pidle; with no Ps, the CPU the process did
    //     not use is that time. User is accumulate's remainder, so every identity holds.
    // The mark classes stay 0: runtime.GC() runs blocking CLR collections, which mark inside their
    // pause, and a background CLR gen2's mark time is not separately measurable. The scavenge
    // classes stay 0: there is no scavenger.
    //
    // WHEN (COORD ruling, ledger 2026-09-27 00:35): a LAZY CATCH-UP at the read point rather than a
    // callback per collection. Go's values change only when a GC cycle completes; a Go cycle is a
    // CLR gen2 (GcPauseRecorder's definition), so a reader accounts the interval since the last
    // accounting only when the gen2 count has advanced. readMetricsManaged runs it before the
    // metrics are computed, and runtime.GC() ends with it. No completed cycle, no change: the cost
    // on that path is one CollectionCount read.
    private static readonly object s_cpuStatsLock = new();
    private static int s_cpuStatsGen2;
    private static long s_cpuStatsPauseNs;
    private static long s_cpuStatsProcessNs;
    private static int64 s_cpuStatsTotal;

    [ModuleInitializer]
    internal static void ᴛStartCPUStats()
    {
        lock (s_cpuStatsLock)
        {
            // Go's schedinit calls procresize, which is where procresizetime first gets a value.
            sched.procresizetime = nanotime();
            s_cpuStatsGen2 = System.GC.CollectionCount(System.GC.MaxGeneration);
            s_cpuStatsPauseNs = System.GC.GetTotalPauseDuration().Ticks * 100;
            s_cpuStatsProcessNs = Environment.CpuUsage.TotalTime.Ticks * 100;
        }
    }

    internal static void catchUpCPUStats()
    {
        if (System.GC.CollectionCount(System.GC.MaxGeneration) == Volatile.Read(ref s_cpuStatsGen2))
            return;

        lock (s_cpuStatsLock)
        {
            int gen2 = System.GC.CollectionCount(System.GC.MaxGeneration);

            if (gen2 == s_cpuStatsGen2)
                return;

            int64 now = nanotime();
            long pauseNs = System.GC.GetTotalPauseDuration().Ticks * 100;
            long processNs = Environment.CpuUsage.TotalTime.Ticks * 100;
            int64 total = sched.totaltime + (now - sched.procresizetime) * (int64)gomaxprocs;

            int64 pause = pauseNs - s_cpuStatsPauseNs;
            int64 pauseCPU = pause * (int64)gomaxprocs;
            int64 busy = Math.Max(0L, processNs - s_cpuStatsProcessNs - pause);
            int64 idle = Math.Max(0L, total - s_cpuStatsTotal - pauseCPU - busy);

            ref cpuStats stats = ref work.cpuStats;
            stats.accumulateGCPauseTime(pause, gomaxprocs);
            Ꮡsched.of(schedt.ᏑidleTime).Store(idle);
            stats.accumulate(now, false);
            Ꮡsched.of(schedt.ᏑidleTime).Store(0);

            s_cpuStatsTotal = total;
            s_cpuStatsPauseNs = pauseNs;
            s_cpuStatsProcessNs = processNs;
            Volatile.Write(ref s_cpuStatsGen2, gen2);
        }
    }

    /// <summary>
    /// GolibTests' probe for the /cpu/classes accounting (RuntimeCPUStatsTests): reads work.cpuStats,
    /// the snapshot runtime/metrics and the ReadCPUStats export report, plus the Go global gomaxprocs.
    /// Order: GCAssist, GCDedicated, GCIdle, GCPause, GCTotal, ScavengeAssist, ScavengeBg,
    /// ScavengeTotal, Idle, User, Total (all cpu-ns), then gomaxprocs.
    /// </summary>
    public static long[] GoCPUStatsProbe()
    {
        cpuStats s = work.cpuStats;

        return [s.GCAssistTime, s.GCDedicatedTime, s.GCIdleTime, s.GCPauseTime, s.GCTotalTime,
            s.ScavengeAssistTime, s.ScavengeBgTime, s.ScavengeTotalTime, s.IdleTime, s.UserTime,
            s.TotalTime, gomaxprocs];
    }

    // Gosched yields the processor, allowing other goroutines to run. It does not suspend the
    // current goroutine, so execution resumes automatically.
    public static void Gosched()
    {
        // A bare Thread.Yield honored the "give someone else a turn, then carry on" contract on
        // Windows but not on Linux, where it lowers to sched_yield(2) and CFS leaves CPU-bound
        // yielders effectively in place — a strict handoff ring (sync/atomic's CAS-concurrent
        // test) starved for 45+ minutes there against 183 s on the same hardware under Windows.
        // GoschedBackoff keeps the contract by measuring each yield and escalating consecutive
        // provably-inert ones to a 1 ms sleep, which leaves the run queue so a starved goroutine's
        // thread can actually run (board finding 2026-08-21, ratified).
        golib.GoschedBackoff.Yield();
    }

    // registerPoolCleanup is where sync's //go:linkname runtime_registerPoolCleanup crosses into this
    // assembly. The symbol that linkname names, sync_runtime_registerPoolCleanup (mgc.cs), is
    // `internal` under the exported-ness rule, and a cross-assembly forwarder cannot reach an internal
    // target — the same constraint blockUntilEmptyFinalizerQueue documents in mfinal.cs. So sync calls
    // this shim, which hands the cleanup to the converted registration unchanged, and then arms the
    // per-collection cadence below, so the cleanup ages sync.Pool at every collection as Go's does.
    public static void registerPoolCleanup(Action cleanup)
    {
        sync_runtime_registerPoolCleanup(cleanup);
        PoolCleanupCadence.Arm();
    }

    // PER-COLLECTION POOL AGING. Go's gcStart runs clearpools() at the start of EVERY cycle, automatic
    // ones included, so a pooled object nobody takes back is dropped after two cycles. gcCycleLocked
    // below runs the cleanup only for runtime.GC() and the periodic tick, and a busy program reaches
    // neither: every CLR gen2 collection resets the tick's clock (noteGCEnd), so its pools never aged.
    // TypeScript's converted compiler suite measured the cost: pooled emit contexts kept every node
    // graph they had built, about 150 MB per pass over its 454 test configurations, without bound.
    //
    // The mechanism is golib.BoringCaches' sentinel pattern with one change. An unrooted finalizable
    // object is finalized by the first collection that condemns its generation, and its finalizer runs
    // the cleanup on the CLR finalizer thread. BoringCaches re-registers ONE sentinel, which survives
    // into gen2 and so fires once per gen2 collection; that cadence was measured and refuted here (14
    // gen2 cleanups in a 189 s TypeScript run left the growth unchanged, because a busy pool's items
    // ride its victim cache from one gen2 to the next). So each firing allocates a FRESH sentinel,
    // which starts in gen0 and is condemned by the next collection of any generation: one firing per
    // CLR collection, under workstation (concurrent or not) and server GC alike, because every CLR
    // collection collects gen0 and the CLR keeps one finalizer thread in every mode. A background gen2
    // that runs while ephemeral collections come and go fires for the ephemeral ones, which is the
    // same count CollectionCount(0) reports. A firing that lands while the finalizer thread is busy
    // folds into the next one; Pool only promises that an item MAY vanish, never when.
    //
    // Three rules keep this Go's clearpools and nothing more:
    //   - GOGC=off with no memory limit means Go runs NO automatic cycle, so no aging happens except
    //     runtime.GC()'s (sync's TestPool disables the collector to control exactly that). The test
    //     reads the same pacer state gcTrigger.test() reads.
    //   - It never waits for s_gcCycleLock. runtime.GC() holds that lock across its finalizer drain,
    //     so a waiting finalizer thread would deadlock it; a cycle in progress runs the cleanup
    //     itself, so a busy lock means the collection is already served. This is what makes one
    //     runtime.GC() one aging: it runs the cleanup once and then collects twice, and the sentinels
    //     those two collections condemn are finalized by its own drains (WaitForPendingFinalizers,
    //     then GcPauseRecorder.Drain), under the lock, so they skip. Without it the victim cache Go
    //     keeps for one cycle is gone after one call (GolibTests' OneRuntimeGCIsOneAging).
    //   - A collection gcCycleLocked already served is skipped (s_servedThrough, BoringCaches'
    //     s_clearedThrough pattern keyed on CollectionCount(0)), so a firing for one of its
    //     collections that lands after the lock is released does not age the pools again. Today
    //     the drains above leave no such firing, so this is the second of two guards and removing it
    //     alone reds no test; it keeps the rule true if the cycle's drains are ever reordered.
    //
    // Cost per collection: one small allocation and, when the collector is on, one poolCleanup, which
    // takes sync's allPoolsMu and walks the pools that held a shard array in the last two cycles
    // (oldPools then allPools): O(pools used in two cycles), with no per-item work, since aging swaps
    // whole shard arrays.
    private static partial class PoolCleanupCadence
    {
        private static int s_armed;
        private static long s_servedThrough;
        private static long s_agings;
        private static long s_failures;

        // How many cleanups this cadence has run, and how many threw. The finalizer swallows a failure (below), so a
        // cleanup that throws every time would leave the pools unaged with nothing to show for it but the memory
        // growth; the second count makes that visible. Agings over CollectionCount(0) is the delivery ratio: how many
        // collections the one finalizer thread served. runtime.GC()'s own cleanup is not counted here.
        internal static long Agings => Interlocked.Read(ref s_agings);

        internal static long Failures => Interlocked.Read(ref s_failures);

        internal static void Arm()
        {
            if (Interlocked.Exchange(ref s_armed, 1) != 0)
                return;

            Interlocked.Exchange(ref s_servedThrough, System.GC.CollectionCount(0));
            _ = new Sentinel();
        }

        // gcCycleLocked's own cleanup has served every collection up to now.
        internal static void NoteServed() => Interlocked.Exchange(ref s_servedThrough, System.GC.CollectionCount(0));

        private static void AgeForCollection()
        {
            // gcTrigger.test()'s condition for an automatic cycle: GOGC=off with no memory limit runs none.
            if (ᏑgcController.of(gcControllerState.ᏑgcPercent).Load() < 0 &&
                ᏑgcController.of(gcControllerState.ᏑmemoryLimit).Load() == long.MaxValue)
                return;

            if (!Monitor.TryEnter(s_gcCycleLock))
                return;

            try
            {
                long count = System.GC.CollectionCount(0);

                if (count <= Interlocked.Read(ref s_servedThrough))
                    return;

                Interlocked.Exchange(ref s_servedThrough, count);

                if (poolcleanup != default!)
                {
                    poolcleanup();
                    Interlocked.Increment(ref s_agings);
                }
            }
            finally
            {
                Monitor.Exit(s_gcCycleLock);
            }
        }

        private sealed class Sentinel
        {
            ~Sentinel()
            {
                // A finalizer that throws ends the process, and the cleanup is the pool's code, so a
                // failure costs one aging rather than the program.
                try
                {
                    AgeForCollection();
                }
                catch
                {
                    Interlocked.Increment(ref s_failures);
                }

                // A NEW object, never GC.ReRegisterForFinalize(this) as BoringCaches does: this object has
                // survived the collection that condemned it (finalization keeps it reachable), so it is promoted,
                // and re-registered it would fire only when its older generation is collected, at last once per
                // gen2. A fresh one starts in gen0 and fires at the next collection (GolibTests'
                // AnAbandonedItemIsReleasedByGen0CollectionsAlone reds on the re-registered form).
                if (!Environment.HasShutdownStarted)
                    _ = new Sentinel();
            }
        }
    }

    // godebugRegisterMetric is where internal/godebug's //go:linkname registerMetric crosses into
    // this assembly (the registerPoolCleanup pattern above). The symbol that linkname names,
    // godebug_registerMetric (metrics.cs), is `internal` under the exported-ness rule, so the
    // hand-owned godebug calls this shim, which hands the registration to the converted
    // implementation unchanged — it swaps the metric's compute0 placeholder for the real counter
    // read, and runtime/metrics.Read reports it from then on.
    public static void godebugRegisterMetric(@string name, Func<uint64> read) => godebug_registerMetric(name, read);

    // godebugSetNewIncNonDefault is internal/godebug's //go:linkname setNewIncNonDefault, the same
    // crossing: Go's godebug registers its counter factory from init, and the runtime's own GODEBUG
    // settings (panicnil, asynctimerchan, ...) count their non-default events through it
    // (godebugInc.IncNonDefault). Without the registration every such increment was dropped on the
    // floor — Go's documented behavior only for "calls before internal/godebug registers itself".
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void godebugSetNewIncNonDefault(Func<@string, Action> newIncNonDefault) => godebug_setNewIncNonDefault(newIncNonDefault);

    // godebugSetUpdate is internal/godebug's //go:linkname setUpdate, the same crossing: Go's godebug
    // registers its update(def, env) from init, the runtime calls it at once with the startup
    // $GODEBUG, and godebugNotify calls it again on every os.Setenv/Unsetenv of GODEBUG
    // (syscall_runtimeSetenv). That is how Value sees a GODEBUG os.Setenv writes, and the only
    // place an Immutable setting (fips140) is held at its first value.
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static void godebugSetUpdate(Action<@string, @string> update) => godebug_setUpdate(update);

    // syscallRuntimeSetenv / syscallRuntimeUnsetenv are syscall's runtimeSetenv/runtimeUnsetenv, the
    // same crossing. The environment itself needs no mirroring (syscall reads the live process
    // environment), but the runtime's HALF of the call does: when the key is GODEBUG it reparses the
    // runtime's atomic debug settings, which is how `t.Setenv("GODEBUG", "panicnil=1")` reaches
    // debug.panicnil. A no-op in syscall left every such setting at its startup value.
    public static void syscallRuntimeSetenv(@string key, @string value) => syscall_runtimeSetenv(key, value);

    public static void syscallRuntimeUnsetenv(@string key) => syscall_runtimeUnsetenv(key);

    // syscallGetpagesize is syscall.Getpagesize, the same crossing: Go provides it from the runtime
    // (runtime.go's `//go:linkname syscall_Getpagesize syscall.Getpagesize`, which returns
    // physPageSize, the page size osinit read). syscall_impl.cs answered a constant 4096 instead,
    // which is wrong on Apple silicon (16384) and would hide a flavour whose physPageSize was never
    // set; each flavour's os_<goos>_impl.cs now sets it, so the runtime's value is the answer.
    public static nint syscallGetpagesize() => syscall_Getpagesize();

    // TEST SEAM (A15): Go's export_test.go `var ForceGCPeriod = &forcegcperiod`, which
    // runtime's TestPeriodicGC writes. GolibTests is outside runtime's InternalsVisibleTo grant.
    public static ref int64 GoForceGCPeriod => ref forcegcperiod;

    // TEST SEAMS (sync.Pool aging): the per-collection cadence's two counters (PoolCleanupCadence.Agings and
    // .Failures, beside registerPoolCleanup). GolibTests is outside runtime's InternalsVisibleTo grant.
    public static long GoPoolCleanupAgings => PoolCleanupCadence.Agings;

    public static long GoPoolCleanupFailures => PoolCleanupCadence.Failures;

    // TEST SEAMS (print fidelity): the runtime's print backlog, and a goroutine writebuf capture
    // around a body -- the two places Go's print lands. GolibTests is outside runtime's
    // InternalsVisibleTo grant.
    public static byte[] GoPrintBacklog()
    {
        printlock();

        try
        {
            byte[] copy = new byte[(int)len(printBacklog)];

            for (int i = 0; i < copy.Length; i++)
                copy[i] = printBacklog[i];

            return copy;
        }
        finally
        {
            printunlock();
        }
    }

    public static byte[] GoCaptureWritebuf(Action body)
    {
        var gp = getg();
        gp.Value.writebuf = new slice<byte>(0, 4096);

        try
        {
            body();
            return (~gp).writebuf.ToSpan().ToArray();
        }
        finally
        {
            gp.Value.writebuf = default!;
        }
    }

    // ---- PRINT FIDELITY (ruling 2026-09-30: R1 with S1, S2 and S3) ----------------------------------
    //
    // Go's print and println are the RUNTIME's printer: gc lowers them to printlock, one printX per
    // argument, and printunlock, and every byte goes through gwrite, which keeps the print backlog a
    // crash dump carries (recordForPanic) and honours a goroutine's writebuf capture (DumpDebugLog,
    // runtime.Stack's). A converted print binds golib's builtin.print instead, so golib now hands its
    // formatted bytes to the sink registered here and the runtime's printer is again the one path.
    [ModuleInitializer]
    internal static void ᴛRegisterPrintSink()
    {
        builtin.PrintSink = new RuntimePrintSink();
    }

    private sealed class RuntimePrintSink : builtin.IPrintSink
    {
        // gwrite takes a Go slice, and it only reads it (into the print backlog, a writebuf, and
        // writeErr), so each chunk is copied into one reused per-thread buffer: handing bytes to the
        // printer allocates nothing, as Go's gwrite does not.
        [ThreadStatic]
        private static byte[]? t_chunk;

        public void Lock() => printlock();

        public void Unlock() => printunlock();

        public void Write(ReadOnlySpan<byte> bytes)
        {
            byte[] chunk = t_chunk ??= new byte[512];

            while (bytes.Length > 0)
            {
                int n = Math.Min(bytes.Length, chunk.Length);

                // A cut inside a string's bytes backs off to a rune start (not a UTF-8 continuation
                // byte), so a writer that decodes each write as text never sees half a rune.
                if (n < bytes.Length)
                {
                    int cut = n;

                    while (cut > 0 && (bytes[cut] & 0xC0) == 0x80)
                        cut--;

                    if (cut > 0)
                        n = cut;
                }

                bytes[..n].CopyTo(chunk);
                gwrite(new slice<byte>(chunk, 0, n));
                bytes = bytes[n..];
            }
        }
    }

    // bytes(s) (print.go), S3: a COPY of the string's bytes. Go reinterprets the string header as a
    // slice header, which the managed model refuses; printstring, and through it printbool, printnl
    // and printint's sign, reach it, and gwrite only reads what it is given.
    internal static slice<byte> bytes(@string s) => new slice<byte>(s.ToSpan().ToArray());

    // writeErrData (runtime.go, every GOOS), S1: standard error through golib's managed writer
    // (builtin.WriteStandardError, S2's rule: raw bytes to the process's stderr, or text to a
    // Console.Error a host replaced). It was write(2, ...), which on windows is write1 -> stdcall ->
    // asmcgocall, a door with no body; the print path now reaches it, so it is managed everywhere.
    // When crashing, Go also copies the bytes to debug.SetCrashOutput's descriptor; that copy goes
    // through a non-owning SafeFileHandle, as the minimal heap dump writes (it closes nothing).
    internal static void writeErrData(ж<byte> Ꮡdata, int32 n)
    {
        slice<byte> b = @unsafe.Slice(Ꮡdata, n);

        builtin.WriteStandardError(b.ToSpan());

        var gp = getg();

        if (gp != nil && (~(~gp).m).dying > 0 || gp == nil && Ꮡpanicking.Load() > 0)
        {
            uintptr fd = ᏑcrashFD.Load();

            if (fd != ~(uintptr)0)
                writeCrashCopy(fd, b.ToSpan());
        }
    }

    private static void writeCrashCopy(uintptr fd, ReadOnlySpan<byte> bytes)
    {
        try
        {
            using global::Microsoft.Win32.SafeHandles.SafeFileHandle handle = new((nint)(nuint)fd, ownsHandle: false);
            using global::System.IO.FileStream stream = new(handle, global::System.IO.FileAccess.Write, bufferSize: 0);
            stream.Write(bytes);
        }
        catch (Exception ex) when (ex is global::System.IO.IOException or UnauthorizedAccessException or ArgumentException or NotSupportedException or ObjectDisposedException)
        {
        }
    }

    // GC runs a garbage collection and blocks the caller until the garbage collection is complete.
    public static void GC()
    {
        gcCycle(forced: true);
    }

    // ONE CYCLE AT A TIME (A15). Go's gcStart takes work.startSema, so two cycles never overlap; the
    // periodic tick below is a second source of cycles, and poolcleanup and the pause pair must not
    // run twice at once. The application's runtime.GC() waits its turn, as Go's does; the tick never
    // waits (Sysmon.Tick). A finalizer that calls runtime.GC() while another cycle waits for the
    // finalizer queue waits at most that cycle's drain budget, since the wait is bounded.
    private static readonly object s_gcCycleLock = new();

    private static void gcCycle(bool forced)
    {
        lock (s_gcCycleLock)
            gcCycleLocked(forced);
    }

    // runtime.GC()'s body, shared with the periodic GC. `forced` is Go's distinction between a cycle
    // the application asked for and one the runtime started: only the first counts in NumForcedGC.
    private static void gcCycleLocked(bool forced)
    {
        // Go's gcStart runs clearpools() at the START of every cycle, and that is what ages
        // sync.Pool's victim cache — without it a Pool never releases what it cached. Both of
        // clearpools' cache arms are wired here (Go 1.25 removed the third, unique's; see below).
        // This is the aging for runtime.GC() and the periodic tick; every other collection ages the
        // pools through PoolCleanupCadence (beside registerPoolCleanup above), which skips the
        // collections this cycle makes.
        if (poolcleanup != default!)
            poolcleanup();

        // The boringcrypto caches, the third arm — and the one that used to be missing, because
        // Go clears it with `atomicstorep(p, nil)` stores into registered ADDRESSES and the
        // registered word (an atomic.Pointer[cacheTable[K,V]], whose managed slot holds a
        // reference) is not pinnable, so its address recovers nothing. golib.BoringCaches carries
        // the reasoning in full; the short of it is that a registration is a clear DELEGATE here —
        // the same currency the two arms above already use — so this runs the very Clear that Go's
        // own comment says the runtime performs at each collection.
        //
        // Called DIRECTLY rather than left to the registry's per-collection sentinel: Go's GC() is
        // documented to complete a full cycle, and bcache's suite reads the registered cache on the
        // statement after runtime.GC() returns. The converted clearpools() in mgc.cs keeps its
        // faithful boringCaches walk and is simply inert — nothing registers a raw pointer into it
        // any more, which is the point rather than a defect.
        golib.BoringCaches.ClearAll();

        // unique's map cleanup WAS clearpools' second arm through Go 1.24: a NON-BLOCKING send on
        // uniqueMapCleanup that woke the goroutine unique_runtime_registerUniqueMapCleanup parked,
        // which evicted every intern-map entry whose weak pointer had gone nil. Go 1.25 deletes the
        // channel, the registration and this arm (go1.25.14's mgc.go names none of them). unique
        // now evicts through runtime.AddCleanup, and its drainMaps waits on
        // unique_runtime_blockUntilEmptyCleanupQueue (mcleanup.cs), so the cleanup queue drained
        // below carries the eviction, and nothing here is owed to unique.
        //
        // Why the 1.24 arm was wired, kept as the reason the replacement path matters: `unique`'s own
        // suite calls drainMaps(), which runs runtime.GC() and then BLOCKS until the cleanup has run.
        // With the arm missing, every TestHandle subtest deadlocked, taking the whole test host to its
        // package timeout and erasing the verdicts of the rows that had nothing to do with it.

        // Go's GC() is documented to complete a full cycle, and callers (sync's pool/oncefunc
        // tests among them) rely on finalizers having RUN by the time it returns. The second
        // collect reclaims what the finalizers released, matching the state a completed Go cycle
        // leaves behind.
        //
        // The blocking collection is the cycle's stopped-world phase, so it takes the pair Go's
        // mark termination takes (stwGCMarkTerm, a GC pause in /sched/pauses).
        worldStop stw = stopTheWorldGC(stwGCMarkTerm);
        System.GC.Collect(System.GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);

        // The pause of this collection is the CLR's own number, as it is for every other one
        // (catchUpGCPauses, at the end of this method). Only with the recorder off does this stop stand in for it.
        if (GcPauseRecorder.Enabled)
        {
            releaseWorldsema();
            semrelease(Ꮡgcsema);
        }
        else
            startTheWorldGC(stw);

        System.GC.WaitForPendingFinalizers();

        // The CLR wait above only drains the CLR's OWN finalizer queue, and a GoFinalizerSentinel's
        // `~` does nothing there but HAND the Go finalizer to the runner thread (mfinal.cs's
        // GoFinalizerQueue — the `fing` analogue; its header says why the body must not run inline).
        // So this second wait is what actually makes the sentence above true.
        //
        // It is BOUNDED, and the bound is the point rather than a hedge: Go's runtime.GC() waits for
        // no finalizer body at all, so a finalizer that blocks until its CALLER does something is
        // legal Go — runtime/pprof's TestGoroutineCounts registers exactly that (`close(fingReady)`
        // then `<-c`, with `c` closed only at the end of the test) and used to deadlock here. The
        // budget is a safety net sized for the slowest legitimate host, never a performance
        // assumption: a well-behaved finalizer completes in microseconds, and a PARKED one is
        // recognized so later collections do not re-pay the budget (GoFinalizerQueue.WaitForIdle).
        GoFinalizerQueue.WaitForIdle(GoFinalizerQueue.DrainBudgetMs);

        System.GC.Collect(System.GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);

        // The cleanup at the head of this cycle served both collections above, so the per-collection
        // cadence must not age the pools again for them (PoolCleanupCadence; one runtime.GC() is one
        // aging, as in Go).
        PoolCleanupCadence.NoteServed();

        // The heap profile's cycle for this collection, in Go's order: mark termination's
        // mProf_NextCycle and mProf_Flush, the sweep's frees, then the mProf_PostSweep that Go's GC()
        // calls once sweeping is done (mprof_impl.cs, class M piece M2).
        memProfileCycle(requested: true);

        // §3.4's mitigation. The pause recorder's sentinel is woken by the FINALIZER thread, so a
        // ReadMemStats landing in the gap between a collection completing and its finalizer running
        // would see NumGC one short. Go's GC() is documented to complete a full cycle and its tests
        // rely on the world being quiet when it returns, so this is exactly the boundary where the
        // lag must be closed: wait the finalizer out and observe directly. Observe() is idempotent
        // per collection, so the direct call cannot double-record what the finalizer already took,
        // and vice versa. The counter is Go's NumForcedGC — "GC cycles that were forced by the
        // application calling the GC function" — which is a fact about the PROGRAM, so it is counted
        // whether or not the recorder is armed.
        GcPauseRecorder.Drain();

        if (forced)
            GcPauseRecorder.NoteForcedGC();

        // Go's cycle ends in gcMarkTermination, which is where work.cpuStats is written.
        catchUpCPUStats();
        catchUpGCPauses();

        // And where memstats.last_gc_nanotime is written: the time the periodic GC measures from.
        noteGCEnd();

        // A sysmon whose start failed at load is retried here (Sysmon.EnsureStarted).
        Sysmon.EnsureStarted();
    }

    // THE PERIODIC GC (A15, owner ruling 2026-09-29): sysmon's forced-GC arm. Go's sysmon checks
    // gcTrigger{kind: gcTriggerTime, now: now}.test() on every loop and, when it holds, wakes
    // forcegchelper, which starts a gcTriggerTime cycle. test() holds when GOGC is not off, a GC has
    // run at least once, and more than forcegcperiod (2 minutes) has passed since the last one. So
    // every Go program collects at least every 2 minutes, and runtime's TestPeriodicGC sets
    // forcegcperiod to 0 to watch it happen.
    //
    // Here a managed timer plays sysmon: every tick it asks the CONVERTED test() -- Go's rule
    // verbatim, including the gcPercent < 0 arm -- and runs runtime.GC()'s body with forced: false.
    // Its inputs are kept as Go keeps them: memstats.enablegc is set by the first tick (Go's
    // gcenable, "now that runtime is initialized, GC is okay"), and memstats.last_gc_nanotime is
    // written at the end of every cycle and whenever the CLR has run a gen2 collection of its own
    // since the last tick, so a collection the CLR started also resets the 2 minutes, as any Go GC
    // cycle does.
    //
    // COST: the tick is 100 ms, so 10 wakeups a second of one background thread, each a gen2 count
    // read, a nanotime and test(); at the default forcegcperiod the only GC it starts is one every 2
    // minutes of GC silence. Go's sysmon wakes every 20 us to 10 ms. Measured on linux (A15, a 4-vCPU
    // cloud VM): the tick body averages 36 us cold on its own thread, 0.36 ms of CPU a second, and a
    // bare 100 ms sleeper's wakeups cost that VM about 0.75 ms a second, so about 1.1 ms of CPU a
    // second in all; a whole-process idle comparison (3 runs an arm, 20 s windows) read a noisier
    // +3.7 ms a second. The tick stops at process exit: no cycle starts once ProcessExit has run, and
    // the loop ends at its next wakeup.
    [ModuleInitializer]
    internal static void ᴛStartSysmonTick() => Sysmon.Start();

    // The tick's own state, in its own class so that starting it at module load touches none of the
    // runtime package's statics; the first tick does that, on the sysmon thread.
    private static partial class Sysmon
    {
        private const int TickMs = 100;

        private static volatile bool s_stopped;
        private static int s_started;
        internal static int LastGen2Count;

        // A DEDICATED THREAD, as Go's sysmon is its own M, and not a thread-pool timer: measured on
        // linux, a 100 ms System.Threading.Timer cost about 0.5 ms of process CPU per tick (the pool
        // worker spins before it sleeps again), where the tick's own body is under 1 us.
        internal static void Start()
        {
            AppDomain.CurrentDomain.ProcessExit += static (_, _) => s_stopped = true;

            EnsureStarted();
        }

        // A thread start can FAIL -- under a low RLIMIT_NOFILE the CLR's thread start needs a
        // descriptor and throws OutOfMemoryException (GolibTests' LinuxDescriptorLimitTests) -- and a
        // throw from a module initializer would make the runtime assembly unloadable. So a failed
        // start leaves the tick unstarted, and the next GC cycle tries again.
        internal static void EnsureStarted()
        {
            if (Volatile.Read(ref s_started) != 0 || Interlocked.Exchange(ref s_started, 1) != 0)
                return;

            try
            {
                new Thread(Loop) { IsBackground = true, Name = "go2cs sysmon" }.Start();
            }
            catch (Exception ex) when (ex is OutOfMemoryException or ThreadStartException)
            {
                Volatile.Write(ref s_started, 0);
            }
        }

        private static void Loop()
        {
            Thread.Sleep(TickMs);

            // Go's gcenable, reached once the runtime is up; here the first tick.
            memstats.enablegc = true;

            while (!s_stopped)
            {
                Tick();
                Thread.Sleep(TickMs);
            }
        }

        private static void Tick()
        {
            sysmonCheckGOMAXPROCS(nanotime());

            if (System.GC.CollectionCount(2) != Volatile.Read(ref LastGen2Count))
                noteGCEnd();

            catchUpGCPauses();

            if (!new gcTrigger(kind: gcTriggerTime, now: nanotime()).test())
                return;

            // Never wait for a cycle the application is running: that cycle resets the clock.
            if (!Monitor.TryEnter(s_gcCycleLock))
                return;

            try
            {
                if (!s_stopped)
                    gcCycleLocked(forced: false);
            }
            finally
            {
                Monitor.Exit(s_gcCycleLock);
            }
        }
    }

    // Go's mark termination writes memstats.last_gc_nanotime; here the end of every cycle does, and
    // so does the tick when the CLR has run a gen2 collection since the last one it saw.
    private static void noteGCEnd()
    {
        Volatile.Write(ref Sysmon.LastGen2Count, System.GC.CollectionCount(2));
        Interlocked.Exchange(ref memstats.last_gc_nanotime, (uint64)nanotime());
    }

    // metricsLock/metricsUnlock protect the runtime metrics table (initMetrics' map and the agg
    // scratch state) for readMetrics (behind runtime/metrics.Read) and readMetricNames (behind
    // the runtime/metrics_test push). Go's bodies acquire metricsSema — a runtime sleeping
    // semaphore whose acquire path is getg() → sudog → gopark, none of which exists under the
    // CLR — with handoff enabled because metrics operations are long. The contract is mutual
    // exclusion with waiter handoff, and SemaphoreSlim is the CLR's spelling of exactly that.
    // Everything the lock protects stays auto-converted.
    //
    // The HOLDER is recorded, as worldsema's is below, so a panic inside the region releases the
    // lock (releaseStoppedWorldOnPanic): the 2026-09-26 park came from this lock, when
    // readMetricsLocked threw while holding it and the next reader waited for ever. Lock and unlock
    // therefore run on one goroutine, which every Go caller does (each is a single function body).
    private static readonly SemaphoreSlim s_metricsSema = new(1, 1);
    private static long s_metricsSemaHolder;

    // The holder of worldsema or metricsSema is a GOROUTINE, keyed by its id. It was the managed thread id,
    // exact while every goroutine had a thread of its own; goroutine threads are now reused (golib's
    // GoroutineThreadPool), and a thread id would let the thread's NEXT goroutine match a holder that never
    // released (G's review, 2026-10-23). A thread running no goroutine (a host's own) keys by its managed
    // thread id, negated so the two spaces cannot meet; 0 is "not held".
    private static long semaHolderKey() =>
        Goroutine.Current is { } goroutine ? goroutine.Id : -(long)Environment.CurrentManagedThreadId;

    internal static void metricsLock()
    {
        s_metricsSema.Wait();
        Volatile.Write(ref s_metricsSemaHolder, semaHolderKey());
    }

    // Releases only what the calling goroutine still holds: after a panic released it, a later
    // unlock on the unwinding path is a no-op rather than a second release.
    internal static void metricsUnlock()
    {
        long me = semaHolderKey();

        if (Interlocked.CompareExchange(ref s_metricsSemaHolder, 0, me) == me)
            s_metricsSema.Release();
    }

    // ---- STOP THE WORLD: the contract model (owner ruling, ledger 2026-09-28 00:40) --------------
    //
    // stopTheWorld (proc.go) takes worldsema and records a /sched/pauses stopping sample;
    // startTheWorld records the total sample and releases worldsema with handoff. That is Go's
    // contract minus the stop itself: other goroutines are NOT suspended, since the CLR cannot do it
    // safely (a real goroutine barrier was ruled too invasive). A caller that reads state it expects
    // the world to hold still reads it live, and each region the runtime reaches is managed:
    // flushallmcaches is a no-op without Ps, the debug log is managed memory (debuglog_impl.cs),
    // readMetricsLocked crosses through runtime/metrics (below), StartTrace starts golib's managed
    // tracer inside the pair (<goos>/trace_impl.cs), and the regions with no managed form refuse
    // BEFORE the world is stopped (doAllThreadsSyscall on linux).
    //
    // Go's stopTheWorldWithSema stops every P and its startTheWorldWithSema restarts them; both
    // record the pause into sched's four timeHistograms. There are no Ps here (m.p is nil by
    // construction), so the stop is the acquisition itself: startedStopping and finishedStopping
    // bracket it, stoppingCPUTime is 0. m.preemptoff and the STW trace events are not kept.
    //
    // THE LEAK. A region that throws while holding worldsema left it held for every later caller
    // (2026-09-26: the runtime row's host parked in TestDebugLogInterleaving). Go fatals there
    // ("panic during preemptoff"). The managed host's safety net is releaseStoppedWorldOnPanic,
    // registered as golib's RuntimeErrorPanic.PanicObserved: when a Go frame's panic filter sees an
    // exception on the goroutine that holds worldsema (or metricsSema), the permit is released.
    // startTheWorld releases only by CAS on the recorded holder, so there is never a double release.
    // stopTheWorldGC/startTheWorldGC stay converted: gcsema around this pair.
    private static long s_worldsemaHolder;

    [ModuleInitializer]
    internal static void ᴛRegisterStoppedWorldRelease()
    {
        RuntimeErrorPanic.PanicObserved = releaseStoppedWorldOnPanic;
    }

    private static void releaseStoppedWorldOnPanic()
    {
        long me = semaHolderKey();

        // Reverse acquisition order: a region that holds both took worldsema first (ReadMetricsSlow).
        if (Volatile.Read(ref s_metricsSemaHolder) == me && Interlocked.CompareExchange(ref s_metricsSemaHolder, 0, me) == me)
            s_metricsSema.Release();

        if (Volatile.Read(ref s_worldsemaHolder) == me && Interlocked.CompareExchange(ref s_worldsemaHolder, 0, me) == me)
            semrelease1(Ꮡworldsema, true, 0);
    }

    internal static worldStop stopTheWorld(stwReason reason)
    {
        semacquire(Ꮡworldsema);
        Volatile.Write(ref s_worldsemaHolder, semaHolderKey());

        int64 start = nanotime();
        int64 finished = nanotime();

        if (reason.isGC())
            StwPauses.StoppingGC.record(finished - start);
        else
            StwPauses.StoppingOther.record(finished - start);

        return new worldStop(reason: reason, startedStopping: start, finishedStopping: finished, stoppingCPUTime: 0);
    }

    internal static void startTheWorld(worldStop w)
    {
        int64 total = nanotime() - w.startedStopping;

        if (w.reason.isGC())
            StwPauses.TotalGC.record(total);
        else
            StwPauses.TotalOther.record(total);

        releaseWorldsema();
    }

    // startTheWorld's second half, on its own for runtime.GC, whose pause is recorded another way.
    private static void releaseWorldsema()
    {
        long me = semaHolderKey();

        if (Interlocked.CompareExchange(ref s_worldsemaHolder, 0, me) == me)
            semrelease1(Ꮡworldsema, true, 0);
    }

    // sched's four stop-the-world timeHistograms, each with its cells' words boxed ONCE. The
    // converted timeHistogram.record (histogram.cs) takes a fresh element box per sample
    // (`Ꮡ(h.counts, i).Add(1)`), and atomic's Uint64.Add a fresh box of the word under it, while
    // ReadMemStats, which now stops the world, is held to zero allocations per call (GolibTests'
    // ReadMemStatsPerCallAllocation). So each cell's word address is taken once (WordAddress) and
    // the sample added through Xadd64. The bucket arithmetic is record's, verbatim. The class
    // initializer runs once, on the first stop.
    private static class StwPauses
    {
        internal static readonly PauseHistogram StoppingGC = new(Ꮡsched.of(schedt.ᏑstwStoppingTimeGC));
        internal static readonly PauseHistogram StoppingOther = new(Ꮡsched.of(schedt.ᏑstwStoppingTimeOther));
        internal static readonly PauseHistogram TotalGC = new(Ꮡsched.of(schedt.ᏑstwTotalTimeGC));
        internal static readonly PauseHistogram TotalOther = new(Ꮡsched.of(schedt.ᏑstwTotalTimeOther));
    }

    // The pauses of the full collections, in /gc/pauses:seconds and /sched/pauses/total/gc:seconds (one
    // histogram in Go): what golib's recorder saw since the last call, the same pauses whose sum is
    // MemStats.PauseTotalNs. Called wherever a reader or the ring could otherwise miss one: before the
    // metrics are read, at the end of runtime.GC, and from sysmon's tick.
    private static readonly uint64[] s_gcPauses = new uint64[2 * GcPauseRecorder.RingLength];
    private static long s_gcPausesCycle;

    private static void catchUpGCPauses()
    {
        lock (s_gcPauses)
        {
            int count = GcPauseRecorder.ReadPausesSince(ref s_gcPausesCycle, s_gcPauses);

            for (int i = 0; i < count; i++)
                StwPauses.TotalGC.record((int64)s_gcPauses[i]);
        }
    }

    private sealed class PauseHistogram
    {
        private readonly ж<uint64> m_underflow;
        private readonly ж<uint64> m_overflow;
        private readonly ж<uint64>[] m_counts;

        internal PauseHistogram(ж<timeHistogram> h)
        {
            m_underflow = h.of(timeHistogram.Ꮡunderflow).WordAddress();
            m_overflow = h.of(timeHistogram.Ꮡoverflow).WordAddress();
            m_counts = new ж<uint64>[(int)len(h.Value.counts)];

            for (int i = 0; i < m_counts.Length; i++)
                m_counts[i] = Ꮡ(h.Value.counts, i).WordAddress();
        }

        internal void record(int64 duration)
        {
            if (duration < 0)
            {
                atomic_package.Xadd64(m_underflow, 1);
                return;
            }

            nuint bucketBit;
            nuint bucket;
            nint l = sys_package.Len64((uint64)duration);

            if (l < timeHistMinBucketBits)
            {
                bucketBit = timeHistMinBucketBits;
                bucket = 0;
            }
            else
            {
                bucketBit = (nuint)l;
                bucket = bucketBit - (nuint)timeHistMinBucketBits + 1;
            }

            if (bucket >= timeHistNumBuckets)
            {
                atomic_package.Xadd64(m_overflow, 1);
                return;
            }

            nuint subBucket = (nuint)(duration >> (int)(bucketBit - 1 - (nuint)timeHistSubBucketBits)) % (nuint)timeHistNumSubBuckets;
            atomic_package.Xadd64(m_counts[(int)(bucket * (nuint)timeHistNumSubBuckets + subBucket)], 1);
        }
    }

    // flushallmcaches (mstats.go) flushes every P's mcache. There are no Ps, so there is nothing
    // to flush: ReadMemStatsSlow, ReadMetricsSlow and readmemstats_m reach it inside their stopped
    // world, and the converted body indexed allp out of range there while holding worldsema.
    internal static void flushallmcaches()
    {
    }

    // goroutineProfileWithLabels (mprof.go), behind runtime.GoroutineProfile (ruling Q3) and, through
    // the pprof_goroutineProfileWithLabels linkname forwarder, runtime/pprof's goroutine profile (A9).
    // Go's concurrent collector answers an empty slice with (gcount(), false) without stopping the
    // world; otherwise it takes goroutineProfile.sema and the world, counts, and returns (n, false)
    // when the slice is too short, WITHOUT writing to it (runtime.GoroutineProfile's contract).
    // Otherwise it records every goroutine's stack. Go's saveg walks each traceback through
    // sys.GetCallerSP/GetCallerPC, which stay throwing by ruling, so the records come from golib's
    // goroutine registry instead. Design: the 2026-09-04 Q27 section of
    // BOARD-next-validation-candidates.md.
    //
    //   THE POPULATION is Go's. Goroutine.ProfileSnapshot() returns the goroutines gcount() counts
    //   (user goroutines) plus the finalizer goroutine while it runs a finalizer body, Go's own
    //   special case (isSystemGoroutine answers false for runfinq while fingRunningFinalizer is set,
    //   and the collector adds one to n for it).
    //
    //   THE STACK is one frame: the goroutine's START FUNCTION, Go's gp.startpc, as a GoSyntheticPC
    //   token that CallersFrames resolves to an import-path-qualified Go name. The managed runtime
    //   cannot walk a foreign thread's stack (runtime.Stack(all) states the same limit), but it can
    //   state the bottom Go frame of the traceback saveg would have recorded. So this is an
    //   INCOMPLETE stack, not an invented one. A goroutine with no start function (the main
    //   goroutine, or a thread a host entered directly) reports an EMPTY stack.
    //
    //   THE LABELS are the pointers the goroutines set: runtime_setProfLabel writes golib's slot and
    //   this hands the value straight back. For a reference-bearing labelMap that value is the box's
    //   registered order TOKEN (Q44), which a collection cannot make stale. Why the labels were once
    //   withheld, and what re-entering them measured, is in git history at
    //   runtime/pprof/pprof_impl.cs, the body's home until A9.
    //
    // The snapshot is taken inside the stopped world and the records are written after it restarts,
    // as Go writes all but its own goroutine after startTheWorld. Other goroutines are not suspended
    // here, so a goroutine created after the snapshot is absent, which is the tolerance Go documents
    // for its concurrent collection: "New goroutines may not be in this list, but we didn't want to
    // know about them anyway."
    internal static (nint n, bool ok) goroutineProfileWithLabels(slice<profilerecord.StackRecord> p, slice<@unsafe.Pointer> labels)
    {
        // Go's guard: a labels slice whose length does not match p is dropped.
        bool writeLabels = labels != nil && len(labels) == len(p);

        if (len(p) == 0)
            return ((nint)gcount(false), false);

        semacquire(ᏑgoroutineProfile.of(goroutineProfileᴛ1.Ꮡsema));

        try
        {
            GoroutineProfileEntry[] snapshot;
            worldStop stw = stopTheWorld(stwGoroutineProfile);

            try
            {
                snapshot = Goroutine.ProfileSnapshot();
            }
            finally
            {
                startTheWorld(stw);
            }

            nint n = snapshot.Length;

            if (n > len(p))
                return (n, false);

            for (nint i = 0; i < n; i++)
            {
                GoroutineProfileEntry entry = snapshot[(int)i];

                p[i] = new profilerecord.StackRecord(
                    Stack: entry.Function is null
                        ? default!
                        : new uintptr[] { (uintptr)GoSyntheticPC.Of(entry.Function) }.slice());

                if (writeLabels)
                    labels[i] = (entry.Labels as @unsafe.Pointer)!;
            }

            return (n, true);
        }
        finally
        {
            semrelease(ᏑgoroutineProfile.of(goroutineProfileᴛ1.Ꮡsema));
        }
    }

    // runtime/debug.WriteHeapDump (heapdump.go), ruling Q4 (a): the pair, and a well-formed MINIMAL
    // dump: the header, the params record and the EOF tag, no objects. Go's dump walks its own heap
    // arenas, spans and goroutine stacks; the managed model has none of them (the CLR owns the
    // heap), so the dump is truthful and empty rather than invented. The params record says what
    // this host can say: pointer byte order and size, no Go arena (0, 0), GOARCH, the Go release the
    // corpus was converted from, numCPUStartup (ncpu before Go 1.25). TestSchedPauseMetrics asserts the pause accounting, not the
    // contents. runtime/debug's own WriteHeapDump forwards here (WriteHeapDumpManaged).
    internal static void runtime_debug_WriteHeapDump(uintptr fd)
    {
        worldStop stw = stopTheWorld(stwWriteHeapDump);
        writeMinimalHeapDump(fd);
        startTheWorld(stw);
    }

    // The public crossing runtime/debug's hand-owned WriteHeapDump calls (the readMetricsManaged
    // pattern: the //go:linkname push has no cross-assembly form).
    public static void WriteHeapDumpManaged(uintptr fd) => runtime_debug_WriteHeapDump(fd);

    private static void writeMinimalHeapDump(uintptr fd)
    {
        List<byte> dump = new(64);

        dump.AddRange("go1.7 heap dump\n"u8);
        uvarint((uint64)tagParams);
        uvarint(BitConverter.IsLittleEndian ? 0UL : 1UL);
        uvarint((uint64)global::go.@internal.goarch_package.PtrSize);
        uvarint(0);
        uvarint(0);
        // The running program's architecture, runtime.GOARCH. Go writes goarch.GOARCH, which in a Go binary is the
        // same value. Here internal/goarch stays the converted target's "amd64", while the darwin and windows flavours'
        // runtime.GOARCH reads the process (goarch_<goos>_impl.cs), so an arm64 host's dump says "arm64", as Go's does.
        str(GOARCH);
        str(buildVersion);
        uvarint((uint64)numCPUStartup);
        uvarint((uint64)tagEOF);

        // THE WRITE IS MANAGED, on every target. It used to go through runtime.write, which is a
        // working syscall on linux and darwin but, on the windows flavor, write1 -> stdcall ->
        // asmcgocall: an assembly door with no body, so every windows WriteHeapDump threw
        // NotImplementedException (GolibTests' WriteHeapDump arm, TRAIN I battery). A non-owning
        // SafeFileHandle over the caller's fd -- a Windows HANDLE there, a descriptor elsewhere --
        // written through an unbuffered FileStream serves a file and a pipe alike, and closes
        // nothing: the fd stays the caller's.
        //
        // ONE STATED DIVERGENCE, unix only: for a SEEKABLE descriptor .NET writes positionally
        // (pwrite) from the descriptor's current offset and does not move that offset, where Go's
        // write(2) advances it. The dump lands where Go's would; only a later write through the same
        // descriptor would start at the old offset. Go's own callers stat or close the file after the
        // dump and never write again (runtime/debug's heapdump tests, TestSchedPauseMetrics).
        //
        // dwrite's contract: a write error is not reported, so a failed write ends the dump silently.
        try
        {
            using global::Microsoft.Win32.SafeHandles.SafeFileHandle handle = new((nint)fd, ownsHandle: false);
            using global::System.IO.FileStream stream = new(handle, global::System.IO.FileAccess.Write, bufferSize: 0);

            stream.Write(global::System.Runtime.InteropServices.CollectionsMarshal.AsSpan(dump));
        }
        catch (Exception ex) when (ex is global::System.IO.IOException or UnauthorizedAccessException or ArgumentException or NotSupportedException or ObjectDisposedException)
        {
        }

        // dumpint: Go's uvarint encoding.
        void uvarint(uint64 v)
        {
            for (; v >= 0x80; v >>= 7)
                dump.Add((byte)(v | 0x80));

            dump.Add((byte)v);
        }

        // dumpstr: the length, then the bytes.
        void str(@string s)
        {
            uvarint((uint64)len(s));

            for (nint i = 0; i < len(s); i++)
                dump.Add(s[i]);
        }
    }

    // ---- THE GC PACER'S KNOBS: GOGC and GOMEMLIMIT -------------------------------------------
    //
    // gcinit's pacer half (mgc.go): Go initializes gcController from the environment in schedinit,
    // after goenvs, and every reader of GOGC and GOMEMLIMIT -- runtime/debug's SetGCPercent and
    // SetMemoryLimit, the /gc/gogc:percent and /gc/gomemlimit:bytes metrics, the pacer's heap goal
    // -- reads gcController.gcPercent and memoryLimit from then on. The managed host never runs
    // schedinit, so both stayed 0.
    //
    // THE ORDER. goenvs_impl.cs's module initializer is schedinit's slot here, and it calls
    // gcinitController after it fills envs and runs parsedebugvars (schedinit's goenvs, parsedebugvars,
    // gcinit): Go's own order, since readGOGC and readGOMEMLIMIT read through gogetenv, which throws
    // "getenv before env init" on a nil environment. It sits outside parsedebugvars' try/catch because
    // its only failure is a Go fatal (the malformed-GOMEMLIMIT throw below). It is ONE
    // initializer, not a second one, because C# leaves the order between two module initializers
    // unspecified. It is eager, not lazy on first use, because Go's values exist before any Go code
    // runs: a reader that never touches a knob (a metrics exporter) still reads GOGC. A malformed
    // GOMEMLIMIT throws there, as Go's gcinit does at startup.
    internal static void gcinitController() => ᏑgcController.init(readGOGC(), readGOMEMLIMIT());

    // runtime/debug's setGCPercent and setMemoryLimit ARE runtime's (mgcpacer.go pushes them with
    // //go:linkname): the heap lock, the controller's setter, gcControllerCommit, and for a negative
    // percent gcWaitOnMark, which returns at once with no mark phase running. The push has no
    // cross-assembly form, so runtime/debug's hand-owned stubs call these public crossings (the
    // WriteHeapDumpManaged pattern) and runtime keeps the one value.
    public static int32 SetGCPercentManaged(int32 @in) => setGCPercent(@in);

    public static int64 SetMemoryLimitManaged(int64 @in) => setMemoryLimit(@in);

    // shrinkstack (stack.go) REFUSES BY NAME. Go's body copies a goroutine's stack into a smaller
    // one. A goroutine here is a CLR thread with no Go stack (g.stack.lo is 0), so the converted
    // body's first check threw "missing stack in shrinkstack", and a throw exits the process: the
    // runtime row lost every test after TestSystemstackFramePointerAdjust. Its other callers
    // (newstack, scanstack) are Go-scheduler and GC-mark paths the managed host does not run, and
    // would have thrown at the same check.
    internal static void shrinkstack(ж<g> Ꮡgp) =>
        throw new PanicException("runtime: shrinkstack: goroutines are CLR threads with no Go stack to shrink");

    // spanOf (mheap.go) ANSWERS NIL, which is Go's own answer for an address no heap span contains.
    // Here that is every address: the managed model allocates on the CLR heap and never creates a Go
    // heap arena, so mheap_.arenas[0] is nil and the converted body died indexing it (amd64 folds the
    // L1 nil check away). Its callers already treat nil as "not a Go heap object": findObject returns
    // 0, the bulk write barriers fall back to the module bitmaps, and the arena checks answer "not in a
    // user arena chunk". Coordinator ruling 2026-09-28 22:01.
    internal static ж<mspan> spanOf(uintptr p) => default!;

    // GoSpanOfProbe is the GolibTests seam for spanOf (GolibTests is outside the InternalsVisibleTo
    // grant): true when spanOf answers nil for p.
    public static bool GoSpanOfProbe(uintptr p) => spanOf(p) == nil;

    // NumCgoCall returns the number of cgo calls made by the current process. Go's body walks the
    // scheduler's `allm` thread list summing per-m counters — a list the managed model never
    // populates (the walk nil-derefs where Go always has at least m0). The managed model makes no
    // cgo calls at all, so zero is the true count, not an approximation. Reached by the
    // /cgo/go-to-c-calls:calls metric's compute closure on every metrics.Read.
    public static int64 NumCgoCall()
    {
        return 0;
    }

    // NumGoroutine returns the number of goroutines that currently exist. Go's body (gcount) derives
    // that by subtraction over scheduler state — allglen, less sched.gFree.n, less sched.ngsys, less
    // each P's gFree.n — none of which the managed model populates, so every term was zero and
    // gcount's own `if n < 1 { n = 1 }` floor reported a constant 1 for every program ever run. The
    // managed model has the real count: golib's Goroutine registry maintains it as goroutines are
    // created and retired, including the main goroutine, which is what Go counts too.
    //
    // Go's staleness caveat carries over unchanged and for the same reason — "all these variables
    // can be changed concurrently, so the result can be inconsistent" — since a goroutine may be
    // created or may exit between the read and the caller's use of it. What does NOT carry over is
    // gcount's floor: the registry cannot report less than the caller's own goroutine, so there is
    // no nonsense to clamp.
    //
    // USER goroutines only, as Go's gcount subtracts sched.ngsys: the runtime's own goroutines (the
    // unique map-cleanup goroutine is the measured one) are registered like any other but are not
    // what a program means by "goroutines that currently exist". Go's floor returns with the
    // subtraction -- two reads that can be transiently inconsistent, exactly Go's caveat.
    public static nint NumGoroutine()
    {
        nint n = Goroutine.UserCount;

        return n < 1 ? 1 : n;
    }

    // gcount is the body NumGoroutine above used to call, and the one THREE other consumers still
    // reach directly: metrics_impl.cs's /sched/goroutines compute, and mprof.cs's goroutine-profile
    // size and count. Go 1.26 added includeSys (proc.go): the metrics total counts the runtime's own
    // goroutines too (gcount(true)), the profiles do not (gcount(false)), so the registry answers
    // Count or UserCount. Hand-owning NumGoroutine alone left all three on the auto body's clamped
    // constant 1, so a program could report a true count through the public API and a fabricated one
    // through its own metrics and profiles in the same breath.
    //
    // Same registry, same answer, no second source of truth — which is why this is done here rather
    // than repeated at each call site.
    //
    // What does NOT carry over is the auto body's `if n < 1 { n = 1 }` floor. Go needs it because its
    // subtraction over concurrently-changing scheduler state can transiently go negative; the registry
    // cannot report fewer goroutines than the caller's own, so there is no nonsense to clamp and a
    // floor could only hide a real zero if one ever arose. The count's measured divergence — early by
    // one climbing, late to decay — is in this file's Honest-divergences ledger.
    internal static int32 gcount(bool includeSys)
    {
        int n = includeSys ? Goroutine.Count : Goroutine.UserCount;

        return n < 1 ? 1 : n;
    }

    // totalMutexWaitTimeNanos sums the mutex wait time observed by the runtime. Go's body loads
    // two global counters and then walks the same `allm` list as NumCgoCall for per-m
    // lock-profile wait times — the walk nil-derefs here, and the per-m profiles it would sum
    // never exist. The managed body keeps the two REAL counter loads and drops only the walk.
    // Reached by the /sync/mutex/wait/total:seconds metric's compute closure.
    internal static int64 totalMutexWaitTimeNanos()
    {
        var total = Ꮡsched.of(schedt.ᏑtotalMutexWaitTime).Load();

        total += Ꮡsched.of(schedt.ᏑtotalRuntimeLockWaitTime).Load();

        return total;
    }

} partial class runtimeᴛconsistentHeapStats {

    // consistentHeapStats.read takes a globally consistent snapshot of the heap-stats deltas. Go's
    // body disables preemption (acquirem → getg) to hold `allp` stable, then merges every P's
    // delta buffer under a generation rotation. The managed model has no Ps and nothing ever
    // writes a heapStatsDelta — the CLR allocator does not populate Go's allocator bookkeeping —
    // so the faithful snapshot is the ZERO delta: the same honest zero ReadMemStats reports for
    // the identical Mallocs/Frees/HeapObjects fields (see its comment above), never an invented
    // number. Reached from heapStatsAggregate.compute for every heap-dependent metric.
    internal static void read(this ж<consistentHeapStats> Ꮡm, ж<heapStatsDelta> Ꮡout)
    {
        Ꮡout.Value = new heapStatsDelta(nil);
    }

} partial class runtime_package {

    // readMetricsManaged is the managed crossing for runtime/metrics.Read — the shim
    // runtime/metrics/sample.cs's hand-owned Read calls instead of the linkname-pushed
    // readMetrics (the registerPoolCleanup pattern above: a public shim where a cross-assembly
    // crossing cannot take its Go form). Go's crossing hands this package the RAW ADDRESS of the
    // caller's []Sample backing store and readMetricsLocked reconstructs a []metricSample over it
    // — an address-reinterpret no managed pointer can alias, so the reconstructed slice read
    // garbage. This shim carries the same data as plain managed values instead: names in;
    // computed (kind, scalar, pointer) out, index-aligned. The BATCH semantics of
    // readMetricsLocked are preserved exactly — one metricsLock hold, one defensive agg clear,
    // then per-sample ensure+compute in order — and everything of substance (initMetrics' table,
    // the compute closures, the stat aggregates) stays auto-converted.
    //
    // A HISTOGRAM crosses as its two slices, not as its address. Go's metricValue.pointer holds the
    // address of the runtime's own metricFloat64Histogram, and runtime/metrics' Value.Float64Histogram
    // casts it to *Float64Histogram: a different type with the same layout. The managed pointer model
    // refuses that reinterpret (arm 2a), and runtime cannot name runtime/metrics' type (metrics
    // references runtime, not the reverse), so the runtime hands over counts and buckets and
    // runtime/metrics/sample.cs builds its own Float64Histogram over the same two slices. Histograms
    // are the only kind that sets metricValue.pointer (float64HistOrInit is its one writer).
    //
    // THE HEAP'S METRICS are the numbers ReadMemStats reports (⟨OQ-4⟩ of DESIGN-readmemstats-surface.md;
    // its consumer is Prometheus' client, whose default collector reads the heap here). Go's compute
    // functions read a statAggregate, which nothing fills from .NET's heap, so the reader puts a
    // ManagedHeap into it, and the functions stay Go's own. Go's own structures under the aggregate
    // (consistentHeapStats, gcController) stay at zero on purpose: readmemstats_m reads those too, and
    // TestReadMemStats compares it with a count over Go's spans, of which there are none.
    public static void readMetricsManaged(slice<@string> names, slice<nint> kinds, slice<uint64> scalars, slice<slice<uint64>> histCounts, slice<slice<float64>> histBuckets) =>
        readMetricsManaged(readManagedHeap(), names, kinds, scalars, histCounts, histBuckets);

    // With the heap read by the caller: metrics.Read reads it before it allocates anything of its own, so a
    // program that calls ReadMemStats and then metrics.Read does not find Read's own slices in the heap.
    public static void readMetricsManaged(ManagedHeap heap, slice<@string> names, slice<nint> kinds, slice<uint64> scalars, slice<slice<uint64>> histCounts, slice<slice<float64>> histBuckets)
    {
        metricsLock();

        // Ensure the map is initialized.
        initMetrics();

        // Account any GC cycle completed since the last reading (catchUpCPUStats above).
        catchUpCPUStats();
        catchUpGCPauses();

        readMetricsBatchLocked(heap, true, names, kinds, scalars, histCounts, histBuckets);

        metricsUnlock();
    }

    // readMetricsLocked's batch, over plain managed values: one defensive agg clear, then
    // per-sample ensure+compute in order. metricsLock must be held and initMetrics called.
    private static void readMetricsBatchLocked(ManagedHeap heap, bool heapTaken, slice<@string> names, slice<nint> kinds, slice<uint64> scalars, slice<slice<uint64>> histCounts, slice<slice<float64>> histBuckets)
    {
        // Clear agg defensively.
        agg = new statAggregate(nil);

        for (nint i = 0; i < len(names); i++)
        {
            ref var data = ref heap<metricData>(out var Ꮡdata);
            (data, var ok) = metrics[names[i], ꟷ];

            if (!ok)
            {
                kinds[i] = (nint)metricKindBad;
                continue;
            }

            // Ensure we have all the stats we need. agg is populated lazily.
            Ꮡagg.ensure(Ꮡdata.of(metricData.Ꮡdeps));

            if (heapTaken)
                heap.FillIn(ref agg);

            // Compute the value based on the stats we have.
            ref var value = ref heap<metricValue>(out var Ꮡvalue);
            value = new metricValue(nil);
            data.compute(Ꮡagg, Ꮡvalue);

            // Two values that Go does not take from the aggregate's heap: the live bytes come straight from
            // gcController, and the threads are counted only for a program that asks, since that costs a
            // call to the system.
            if (heapTaken)
            {
                if (names[i] == "/gc/heap/live:bytes")
                    value.scalar = heap.Live;
                else if (names[i] == "/sched/threads/total:threads")
                    value.scalar = (uint64)processThreadCount();
            }

            kinds[i] = (nint)value.kind;
            scalars[i] = value.scalar;

            if (value.kind == metricKindFloat64Histogram)
            {
                ж<metricFloat64Histogram> hist = (ж<metricFloat64Histogram>)(uintptr)value.pointer;
                histCounts[i] = hist.Value.counts;
                histBuckets[i] = hist.Value.buckets;
            }
        }
    }

    // The threads of this process, for /sched/threads/total:threads and ThreadCreateProfile. Go counts the
    // threads its runtime made; here they are the CLR's, the collector's and the compiler's among them, as
    // they are the garbage collector's workers in Go. Linux names each thread in a directory (about 20 us);
    // elsewhere .NET asks the system for its process table (milliseconds on Windows).
    private static int processThreadCount()
    {
        if (OperatingSystem.IsLinux())
        {
            int count = 0;

            foreach (string _ in System.IO.Directory.EnumerateDirectories("/proc/self/task"))
                count++;

            return count;
        }

        using var self = System.Diagnostics.Process.GetCurrentProcess();

        return self.Threads.Count;
    }

    // threadCreateProfileInternal (mprof.go), behind ThreadCreateProfile and runtime/pprof's threadcreate
    // profile. Go walks the list of its Ms and gives each one's creation stack; here the threads are the
    // CLR's, and none has one, so each record is the empty one Go gives a thread it knows no creator of.
    internal static (nint n, bool ok) threadCreateProfileInternal(nint size, Action<profilerecord.StackRecord> copyFn)
    {
        nint n = processThreadCount();

        if (n > size)
            return (n, false);

        for (nint i = 0; i < n; i++)
            copyFn(new profilerecord.StackRecord(Stack: new slice<uintptr>(32)));

        return (n, true);
    }

    // readMetricsLocked (metrics.go), the REVERSED crossing (ruling 2026-09-28 02:10, Q2). Its one
    // caller here is ReadMetricsSlow (export_test.go, TestReadMetrics), which hands it the RAW
    // ADDRESS of the caller's []runtime/metrics.Sample backing store, a type this package cannot
    // name (runtime/metrics references runtime, not the reverse); Go reinterprets that address as a
    // []metricSample, which the managed pointer model refuses (arm 2a), and that refusal threw while
    // metricsSema was held. runtime/metrics registers MetricSamplesCrossing at its module
    // initialization: given the address and the length, it reads the samples' names, runs this
    // package's batch, and writes the values back into the caller's samples, exactly as its Read
    // does over readMetricsManaged. A caller that holds such an address has loaded runtime/metrics.
    public delegate void ReadMetricsBatch(slice<@string> names, slice<nint> kinds, slice<uint64> scalars, slice<slice<uint64>> histCounts, slice<slice<float64>> histBuckets);

    public static Action<@unsafe.Pointer, nint, ReadMetricsBatch>? MetricSamplesCrossing { get; set; }

    internal static void readMetricsLocked(@unsafe.Pointer samplesp, nint n, nint c)
    {
        Action<@unsafe.Pointer, nint, ReadMetricsBatch> crossing = MetricSamplesCrossing ??
            throw new PanicException("runtime: readMetricsLocked: the samples' address names runtime/metrics.Sample values, and runtime/metrics has not registered its crossing");

        // No reading of .NET's heap here: this caller compares the metrics with readmemstats_m, which reads
        // Go's own structures.
        crossing(samplesp, n, static (names, kinds, scalars, histCounts, histBuckets) =>
            readMetricsBatchLocked(default, false, names, kinds, scalars, histCounts, histBuckets));
    }

    // Goexit terminates the goroutine that calls it. No other goroutine is affected. Goexit runs
    // all deferred calls before terminating the goroutine. Because Goexit is not a panic, any
    // recover calls in those deferred functions will return nil.
    public static void Goexit()
    {
        // Calling Goexit from the MAIN goroutine terminates main without returning while the program keeps
        // running its other goroutines, and dies with "no goroutines (main called runtime.Goexit) - deadlock!"
        // once none can run. The exception carries the mark: every deferring frame on main's stack catches it
        // and runs its deferred calls (GoFrame), and past the outermost one golib parks the main thread until
        // the other goroutines are done (golib.MainGoexit). docs/DESIGN-goexit-main.md.
        if (Goroutine.Current is { IsMain: true })
            throw new GoexitException(fromMain: true);

        // A thread with no goroutine identity at all (a host thread that never ran Go code) is no goroutine for
        // Goexit to end; Go has no such state.
        if (!Goroutine.OnGoroutine)
        {
            throw new PanicException(
                "go2cs: runtime.Goexit on a thread that runs no goroutine is not supported: Goexit ends the calling " +
                "goroutine, and this thread has none.");
        }

        // The goroutine case: unwind. GoFunc's finally-based defer machinery runs this goroutine's
        // deferred calls on the way out, recover() cannot observe the unwind (GoexitException is
        // deliberately not a PanicException), and the goroutine root swallows it — Go's three
        // documented Goexit properties, each falling out of machinery that already existed.
        throw new GoexitException();
    }

    // GOTRACEBACK's system/crash levels, read once as Go's setTraceback reads the variable at
    // startup: at level 2 and above the runtime's own goroutines join the traceback.
    private static readonly bool s_tracebackShowsSystem =
        Environment.GetEnvironmentVariable("GOTRACEBACK") is "system" or "crash";

    // The frames go2cs prints where Go prints another goroutine's. The CLR walks only the calling thread's stack, so
    // what is printed is what the registry KNOWS to be on it, and nothing else, innermost first:
    //   - the function a hand-written wait stands in, where that wait says so (Goroutine.WaitIn);
    //   - the function the goroutine started in (Goroutine.Entry, Go's gp.startpc): the last frame of Go's own
    //     traceback, at the position of its first statement. The goroutine profile answers with the same function;
    //   - for the main goroutine, main.main;
    //   - where none of these is known, Go's own name for code outside Go's text, runtime._ExternalCode (a thread that a
    //     host entered).
    // That is a subset of Go's answer, not an invention. The calls between are missing, and the note at the end of the
    // report says so (PartialStacksNote).
    //
    // The form is Go's, `<func>(...)` over a tab-indented position, because programs take a traceback apart. Until
    // 2026-12-26 this was one sentence in square brackets, chosen so that nobody could take it for a frame, and
    // go.uber.org/goleak's parser panicked on it: a converted test that asks for leaks failed even where none was.
    //
    // Stage B of docs/phase4/DESIGN-cooperative-scheduler.md replaces it with the parking goroutine's OWN stack,
    // captured at park time.
    //
    // Answers true: the block is partial.
    private static bool appendForeignFrames(StringBuilder trace, Goroutine goroutine)
    {
        CallerFrameRecord? entry = goroutine.Entry is { } started ? methodFrameRecord(startedFunction(started), methodValue: false) : null;
        string? site = goroutine.WaitSite is { } wait ? goFrameName(wait.Function, null) : null;

        // What a test host stands in for, beneath the calls: testing.tRunner under a test, testing.(*M).Run under the tests of main.
        string? host = goroutine.RunsIn is { } runsIn ? stackRootOf(runsIn)?.Function ?? goFrameName(runsIn, null) : null;

        if (site is not null)
            frame(site, null);

        if (entry is not null)
            frame(entry.Function, entry);

        if (host is not null)
        {
            // Go's main goroutine waits for a test from inside testing.runTests, which is run by tRunner too.
            if (goroutine.IsMain && site is not null)
                frame("testing.tRunner", null);

            frame(host, null);
        }

        if (entry is null && goroutine.IsMain)
            frame("main.main", null);
        else if (entry is null && site is null && host is null)
            frame("runtime._ExternalCode", null);

        return true;

        // Where no position can be named, Go's spelling for an unknown one, as beneath `created by`.
        void frame(string name, CallerFrameRecord? at)
        {
            trace.Append(name).Append("(...)\n\t");
            trace.Append(at is { File.Length: > 0 } ? $"{at.File}:{at.Line}" : "?:0").Append('\n');
        }
    }

    // The Go function a goroutine's entry stands for. `go f(x, 2)`, `go v.M()` with M on a value and `go i.M()` start a
    // method of the converter's or of go2cs-gen's: a lambda that holds the arguments, a class that answers for the
    // interface, a forwarder. Each ends in ONE call, to the function the statement names, or to the next such method. A
    // function literal carries its Go name and is the function itself. Under Native AOT there is no IL to read, and the
    // entry is the answer.
    private static System.Reflection.MethodBase startedFunction(System.Reflection.MethodBase entry)
    {
        for (int step = 0; step < 4 && isMadeForCall(entry) && calledLast(entry) is { } called; step++)
            entry = called;

        return entry;

        static bool isMadeForCall(System.Reflection.MethodBase method) =>
            method.Name.StartsWith('<')
                ? goFuncLiteral(method) is null && goImportPathOf(method.DeclaringType) is not null
                : method.DeclaringType is { } declaring && (typeof(IGoAdapter).IsAssignableFrom(declaring) || goImportPathOf(declaring) is not null && !isGoSourceFrame(method));

        static System.Reflection.MethodBase? calledLast(System.Reflection.MethodBase method)
        {
            if (callSiteOffsets(method) is not [.., int last] sites || calleeAt(method, last) is not { } called)
                return null;

            // A method expression, `go T.M(v)`, is called through a delegate made on the spot: ldftn, newobj, Invoke.
            if (!typeof(Delegate).IsAssignableFrom(called.DeclaringType))
                return called;

            int load = sites is [int made, _] ? made - 6 : -1;
            byte[]? il = method.GetMethodBody()?.GetILAsByteArray();

            return load >= 0 && il is not null && il[load] == 0xFE && il[load + 1] == 0x06 ? calleeAt(method, load) : null;
        }
    }

    // The last line of a report with a partial block, in a paragraph of its own: the parsers skip a paragraph that does
    // not open with a header, and a filter that cuts each block after its first line reads an empty one. Two things in its
    // text are for programs. It has no "goroutine" with a space after it, which they count (runtime's TestNumGoroutine).
    // And it has a parenthesis: goleak reads on to the next header after a block without a `created by` line (the main
    // goroutine's), and panics on a line without one.
    private const string PartialStacksNote =
        "\n[go2cs: every stack after the first is partial (it shows the functions known to be on it, not the calls in progress)]\n";

    // Stack formats a stack trace of the calling goroutine into buf and returns the number of
    // bytes written to buf.
    //
    // NoInlining, for the reason the Callers family three hundred lines below already states: the
    // CLR's StackTrace does not report inlined frames. Until 2026-09-04 this method was the ONE
    // traceback entry point without the attribute, and it walked with `skipFrames: 1` — a COUNT that
    // assumes this method owns frame 0. When the JIT inlined it into its caller, frame 0 was the
    // caller and the skip removed THAT, so the rendered block began one frame deep. Measured on the
    // banked net/http row at its configuration of record (Release, tiered on; two preserved records,
    // trains 20 and 22): the main goroutine's block began at `net/http_test.goroutineLeaked()`, the
    // `interestingGoroutines()` frame above it missing — which is the one frame Go's own
    // goroutine-leak filter (main_test.go's interestingGoroutines: keep-unless-contains over the
    // whole block) reads to drop the main goroutine, so the host counted itself as a leaked
    // goroutine and TestMain exited 1 while the comparison record read 1,345/1,345 both sides.
    //
    // Two halves, because the attribute alone would leave the count: the attribute guarantees this
    // method HAS a frame, and callerFrames locates that frame by IDENTITY (the frame whose method is
    // this one) and starts the walk one above it — so the boundary is where this method's frame is,
    // never where a count assumed it to be.
    // DynamicSecurityMethod: the CLR never implicitly tail-calls this method, so its caller keeps the frame the
    // walk starts from (golib's DynamicSecurityMethodAttribute).
    [MethodImpl(MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod]
    public static nint Stack(slice<byte> buf, bool all)
    {
        // GOTRACEBACK decides the system-goroutine axis here; the FATAL path decides it from Go's
        // throwType as well (fatalTraceback), which is why renderStack takes the answer rather than
        // reading the variable itself.
        // Go stops the world to walk every goroutine (stwAllGoroutinesStack), and only then.
        worldStop stw = all ? stopTheWorld(stwAllGoroutinesStack) : default;
        string rendered = renderStack(callerFrames(s_stackMethodHandle), all, s_tracebackShowsSystem);

        if (all)
            startTheWorld(stw);

        // The note is no frame, so it is not a whole line here: a program that reads the text by lines and takes each
        // one that is no header for a function with its position below (ginkgo's progress report) stops at it, as at
        // the end of the text. The crash report, which a person reads, ends it as a line.
        if (rendered.EndsWith(PartialStacksNote, StringComparison.Ordinal))
            rendered = rendered[..^1];

        byte[] encoded = Encoding.UTF8.GetBytes(rendered);
        nint count = Math.Min((nint)encoded.Length, len(buf));

        for (nint i = 0; i < count; i++)
            buf[i] = encoded[i];

        return count;
    }

    // The goroutine BLOCKS of a traceback, shared by runtime.Stack and by the fatal report: the
    // calling goroutine's header and frames, the in-flight panic's snapshot beneath them, and under
    // `all` one block per other live goroutine. Extracted rather than duplicated for the reason the
    // semaphore hoist records one package over — two branches of one rule drift apart, and a
    // traceback that renders one way for a panic and another way for a fatal is a divergence nobody
    // would find until an operator read both.
    private static string renderStack(IEnumerable<StackFrame> frames, bool all, bool showSystem)
    {
        StringBuilder trace = new();

        // The CALLING goroutine, always first and always with real frames — Go dumps the current
        // goroutine ahead of the rest, and this is the one stack the CLR can walk.
        Goroutine? current = Goroutine.Current;

        // Go keeps a panicking goroutine's frames on the stack until the panic completes, so a debug.Stack() taken inside a
        // deferred function shows them where they stand: the deferred call, `panic(...)`, the frames the panic was raised in,
        // then the deferring function (splicePanicLines).
        PanicException? inFlight = GoFuncRoot.InFlightPanic;

        appendGoroutineHeader(trace, current);
        printGoFrames(trace, collectLiveFrames([.. frames], ref inFlight));

        // A panic whose place on the stack golib could not prove (splicePanic's rules): its frames follow the live ones,
        // under a line of their own, rather than stand where they may not belong.
        if (inFlight?.PanicTrace is StackTrace panicSite && panicSite.FrameCount > 0)
        {
            // `Message`, not `State.ToString()`: a panic value renders ONE way in this runtime, and
            // that way is Go's preprintpanics rule (an error prints its Error(), a Stringer its
            // String()). Reading the state directly here printed an address for every error panic.
            trace.Append("panic: ").Append(inFlight.Message).Append('\n');
            appendGoFrames(trace, panicSite, inFlight);
        }

        // Go ends the calling goroutine's block, like every other, with the `go` statement that started
        // it (traceback1's printcreatedby): the line a child reads to name its parent.
        if (current is not null)
            appendCreatedBy(trace, current);

        if (all)
        {
            bool partial = false;

            // Every OTHER live goroutine, in goid order, as Go dumps them: one blank-line-separated
            // block each, carrying a real header — the id the registry minted and the wait reason
            // the park accounting recorded — and the frames that are known (appendForeignFrames).
            //
            // The HEADER is the half this runtime can now answer truthfully, and it is the half Go's
            // own consumers read: `runtime/pprof`'s awaitBlockedGoroutine matches on the bracketed
            // word, and `runtime`'s TestNumGoroutine counts "goroutine " occurrences against
            // NumGoroutine(). Both were unanswerable while this printed one literal header.
            foreach (Goroutine goroutine in Goroutine.Snapshot())
            {
                if (ReferenceEquals(goroutine, current))
                    continue;

                // Go's tracebackothers skips isSystemGoroutine(gp, false) unless the traceback level
                // is at least 2 (GOTRACEBACK=system or crash): the runtime's own goroutines are not
                // part of a program's traceback, which is why no leak filter over runtime.Stack ever
                // has to name them -- net/http's counted the unique map-cleanup goroutine as a leak
                // for as long as this runtime rendered it (2026-09-04).
                if (goroutine.IsSystem && !showSystem)
                    continue;

                trace.Append('\n');
                appendGoroutineHeader(trace, goroutine);
                partial = appendForeignFrames(trace, goroutine);
                appendCreatedBy(trace, goroutine);
            }

            if (partial)
                trace.Append(PartialStacksNote);
        }

        return trace.ToString();
    }

    // Go's printcreatedby1 (runtime/traceback.go): `created by <func> in goroutine <parentGoid>`, then
    // the `go` statement's position on a tab-indented line -- the one part of a foreign goroutine's
    // block this runtime CAN state truthfully, because the registry records the creator at launch
    // (Goroutine.Creator). The first line is what a leak filter reads: net/http's
    // interestingGoroutines drops blocks by `created by testing.RunTests`, `created by runtime.gc`.
    // The second is what runtime's parseTraceback requires under it. Absent for the main goroutine
    // and for a host-entered thread, exactly as Go prints none for goroutine 1.
    //
    // The position is resolved HERE, at print time, from the IL offset captured at the `go`
    // statement (Goroutine.CreatorOffset), through the same PDB reader and the same Go position
    // map every frame line reads (goCreatorPosition). Where no position can be named (no portable
    // PDB beside the assembly or embedded, as under native AOT) the line is Go's own spelling for an
    // unknown PC, `?:0` (funcline1), rather than omitted: a created-by with no line beneath it is a
    // malformed block to Go's parser.
    private static void appendCreatedBy(StringBuilder trace, Goroutine goroutine)
    {
        if (goroutine.Creator is not System.Reflection.MethodBase creator)
            return;

        trace.Append("created by ").Append(goFrameName(creator, null));

        if (goroutine.ParentId != 0)
            trace.Append(" in goroutine ").Append(goroutine.ParentId);

        (string file, int line) = goCreatorPosition(creator, goroutine.CreatorOffset.IL);

        trace.Append('\n');
        appendPosition(trace, file, line, line > 0 ? goroutine.CreatorOffset.Native : 0);
    }

    // The `go` statement's position: the sequence point at or before the captured IL offset in the
    // creator's portable PDB, mapped to Go by the frame lines' own lookup (goSourcePosition).
    //
    // PRECISION LIMIT, the one every frame line already has: in optimized JIT code a non-leaf frame's
    // IL offset can read 0 where the JIT kept no mapping for the call site, and then the line named is
    // the creator's FIRST statement rather than the `go` statement. StackTrace(true) reads the same
    // offset and names the same line, so this adds no error of its own.
    //
    // A creator with no captured offset (one a host supplied: the test host's testing.(*T).Run, the
    // finalizer's starter) names no `go` statement at all, so its position is the unknown one too,
    // not the creator's first line.
    private static (string file, int line) goCreatorPosition(System.Reflection.MethodBase creator, int ilOffset)
    {
        if (ilOffset < 0)
            return ("?", 0);

        (string? csFile, int csLine) = methodSourcePosition(creator, ilOffset);

        if (csFile is null || csLine <= 0)
            return ("?", 0);

        return goSourcePosition(creator, csFile, csLine);
    }

    // Go's goroutineheader (runtime/traceback.go): `goroutine <goid> [<status>]:`, where the status
    // word is the g's status EXCEPT while it is _Gwaiting, when Go substitutes gp.waitreason.String().
    // That substitution is the whole shape here — a parked goroutine prints its reason, everything
    // else prints `running`.
    //
    // Three of Go's header decorations are omitted rather than invented: ` (scan)` (no GC of ours to
    // be scanned by), `, N minutes` (nothing records when a park began), and `, locked to thread`
    // (not printed: LockOSThread keeps Go's lock count, but the header does not read it; the docs say
    // the same, ConversionStrategies-Reference/manual-conversions.md, runtime.Stack).
    //
    // A goroutine with no identity — Stack called on a host thread that never ran Go code — has no
    // goid to print, and Go has no such state at all. It reports id 0, which is not a goid Go's
    // monotonic allocator ever mints, rather than borrowing another goroutine's number.
    // status, when given, replaces the live state: the deadlock report prints the reason each goroutine
    // recorded as it entered its forever wait.
    private static void appendGoroutineHeader(StringBuilder trace, Goroutine? goroutine, string? status = null)
    {
        long id = goroutine is null ? 0 : goroutine.Id;

        // "running" covers Go's _Grunnable too, and cannot be split from it: Go distinguishes a
        // goroutine QUEUED on a P from one executing, and under the CLR a thread waiting for a core
        // is indistinguishable from one running on it. Stated rather than approximated.
        status ??= goroutine switch
        {
            { WaitSite: { } site } => WaitReasons.Text(site.Reason),
            { State: GoroutineState.Parked } => WaitReasons.Text(goroutine.Reason),
            _ => "running"
        };

        trace.Append("goroutine ").Append(id).Append(" [").Append(status);
        appendGoroutineLabels(trace, goroutine);
        trace.Append("]:\n");
    }

    // Go 1.26's goroutineheader tail (go1.26.9 traceback.go:1279-1290): with GODEBUG tracebacklabels=1
    // (default 0), a goroutine carrying pprof labels prints ` labels:{"k": "v", ...}` before the `]:`, in
    // label.Set's order (runtime/pprof sorts by key), each key and value through printquoted. The labels
    // are the pointer runtime_setProfLabel stores: the CALLER's own from golib's AsyncLocal, which is
    // authoritative for it, and another goroutine's from its slot.
    private static void appendGoroutineLabels(StringBuilder trace, Goroutine? goroutine)
    {
        if (goroutine is null || Ꮡdebug.of(debugᴛ1.Ꮡtracebacklabels).Load() != 1)
            return;

        object? stored = ReferenceEquals(goroutine, Goroutine.Current) ? Goroutine.GetProfileLabels() : goroutine.ProfileLabels;

        if (stored is not @unsafe.Pointer labelsPointer || labelsPointer == nil)
            return;

        slice<label.Label> labels = ((ж<label.Set>)(uintptr)labelsPointer).Value.List;

        if (len(labels) == 0)
            return;

        trace.Append(" labels:{");

        for (nint i = 0; i < len(labels); i++)
        {
            appendQuoted(trace, labels[i].Key);
            trace.Append(": ");
            appendQuoted(trace, labels[i].Value);

            if (i < len(labels) - 1)
                trace.Append(", ");
        }

        trace.Append('}');
    }

    // Go's printquoted (go1.26.9 print.go:212-246), into a builder: printable ASCII as is; \n, \r, \t,
    // \\ and \" escaped; any other rune below 127 as \xHH, below 0x10000 as \uHHHH, else \UHHHHHHHH,
    // lower-case hex. Go's `for _, r := range s` yields U+FFFD for each invalid byte, ONE byte at a time,
    // which golib's @string enumerator reproduces (.NET's Rune.DecodeFromUtf8 would consume a maximal
    // invalid subpart instead: E2 82 41 is two U+FFFD and an A in Go, one U+FFFD and an A there). Each
    // U+FFFD prints as the \ufffd escape.
    private static void appendQuoted(StringBuilder trace, @string s)
    {
        trace.Append('"');

        foreach ((nint _, rune runeValue) in s)
        {
            int r = runeValue;

            switch (r)
            {
                case '\n': trace.Append("\\n"); continue;
                case '\r': trace.Append("\\r"); continue;
                case '\t': trace.Append("\\t"); continue;
                case '\\' or '"': trace.Append('\\').Append((char)r); continue;
            }

            if (r is >= ' ' and <= '~')
                trace.Append((char)r);
            else if (r < 127)
                trace.Append("\\x").Append(r.ToString("x2"));
            else if (r < 0x1_0000)
                trace.Append("\\u").Append(r.ToString("x4"));
            else
                trace.Append("\\U").Append(r.ToString("x8"));
        }

        trace.Append('"');
    }

    // Renders frames the way Go's traceback does — `<pkg>.<Func>()` on one line, a tab-indented
    // `<file>:<line>` beneath it — rather than the CLR's `at <Namespace>.<Type>.<Method>(...) in
    // <file>:line <n>`. This is observable output: Go programs (and Go's own tests) grep a traceback
    // for `<pkg>.<Func>`, which the CLR form never contains because a converted package's frames
    // live on a `<pkg>_package` class inside namespace `go`.
    // The calling goroutine's frames ABOVE the anchor method itself, located by identity. Every
    // anchor is NoInlining, so its frame is always present; if the search ever fails anyway, the
    // fallback keeps the OLD count-based boundary (skip frame 0) rather than rendering the anchor's
    // own frame — a frame too many is the shape Go's readers tolerate, a frame too few is the shape
    // that broke net/http.
    //
    // The anchor is a PARAMETER rather than this file's one Stack handle because there are now two
    // entry points into the walk — Stack, and the fatal path's renderer — and each owns a different
    // boundary. Hard-coding Stack's handle here would silently give the second entry point the
    // fallback branch, i.e. a count, which is exactly the failure the identity boundary replaced.
    private static readonly RuntimeMethodHandle s_stackMethodHandle =
        typeof(runtime_package).GetMethod(nameof(Stack), [typeof(slice<byte>), typeof(bool)])!.MethodHandle;

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static IEnumerable<StackFrame> callerFrames(RuntimeMethodHandle anchor)
    {
        StackFrame[] frames = new StackTrace(skipFrames: 0, fNeedFileInfo: false).GetFrames();
        int boundary = -1;

        for (int i = 0; i < frames.Length; i++)
        {
            System.Reflection.MethodBase? method = frames[i].GetMethod();

            if (method is not null && method.MethodHandle == anchor)
            {
                boundary = i;
                break;
            }
        }

        // boundary == -1 cannot happen while the anchor is NoInlining (its frame is on this stack,
        // one above callerFrames' own); the fallback skips exactly the frames a count of 1 used to.
        int first = boundary >= 0 ? boundary + 1 : 1;

        for (int i = first; i < frames.Length; i++)
            yield return frames[i];
    }

    private static void appendGoFrames(StringBuilder trace, StackTrace stack, PanicException? site = null) =>
        appendGoFrames(trace, stack.GetFrames(), site);

    // The live frames of the calling goroutine as the lines Go prints, with each running panic's frames where Go's stack
    // holds them. The Run frames pair with golib's sequences as captureCallers pairs them. inFlight is set to null when its
    // frames were placed, and is left for the caller to print otherwise.
    private static List<(string name, string file, int line, bool inlined, int offset)> collectLiveFrames(StackFrame[] live, ref PanicException? inFlight)
    {
        List<(string name, string file, int line, bool inlined, int offset)> printed = [];
        int start = 0, sequencesMet = 0;

        for (int i = 0; i < live.Length; i++)
        {
            if (live[i].GetMethod() != GoFrame.RunMethod ||
                GoFrame.SequenceFromTop(sequencesMet++) is not ({ } panic, long activation) || GoFrame.SplicesRefused ||
                splicePanicLines(panic, activation, live, i, out int below) is not { } spliced)
                continue;

            printed.AddRange(collectGoFrames(live[start..i], site: null, asCallers: true, above: start > 0 ? live[start - 1] : null));
            printed.AddRange(spliced);
            start = below;

            if (ReferenceEquals(panic, inFlight))
                inFlight = null;
        }

        printed.AddRange(collectGoFrames(live[start..], site: null, asCallers: true, above: start > 0 ? live[start - 1] : null));
        return printed;
    }

    // splicePanic for a printed stack: the lines from the gopanic that runs the deferred call to the deferring function, and in
    // below the index of the live frame that follows it, or null when a link is refused. Go's printer hides the runtime frames
    // between `panic(...)` and the site, so a panic raised through one that is not modelled is placed as well.
    private static List<(string name, string file, int line, bool inlined, int offset)>? splicePanicLines(PanicException panic, long activation, StackFrame[] live, int runIndex, out int below)
    {
        below = runIndex + 1;

        while (below < live.Length && !(live[below].GetMethod() is { } liveMethod && isGoSourceFrame(liveMethod)))
            below++;

        if (below == live.Length)
            return null;

        System.Reflection.MethodBase? owner = live[below++].GetMethod();
        List<(string name, string file, int line, bool inlined, int offset)> lines = [];
        HashSet<PanicException> visited = new(ReferenceEqualityComparer.Instance);

        for (PanicException? link = panic; link is not null; link = link.Beneath)
        {
            if (!visited.Add(link) || link.SiteOwner != activation || !ReferenceEquals(link.SiteOwnerThread, GoFrame.ThreadToken) ||
                spliceableSite(link, printed: true) is not { } accepted)
                return null;

            lines.Add(("panic", rootFrameFile("runtime/panic.go"), GopanicCallsDeferredLine, false, live[runIndex].GetNativeOffset()));
            lines.AddRange(collectGoFrames(accepted.raw, link, asCallers: true));

            if (!link.SiteEndsAtRun)
                return accepted.site.Count > 0 && accepted.site[^1].GetMethod() == owner ? lines : null;
        }

        // Every link was raised by a deferred call, so the deferring function is only live.
        below--;
        return lines;
    }

    // The frames printed are the frames runtime.Callers counts (captureCallers' rule): Go frames, and
    // a GoStackRoot host method as the Go frame it stands in for. Everything else on the CLR stack —
    // golib, the BCL, the test host's own frames — has no Go frame, and printing it broke Go's own
    // traceback readers: runtime's parseTraceback requires a tab-indented source line under every
    // function line, and `System.Threading.ExecutionContext.RunInternal()` has none. runtime.goexit
    // is not printed: Go's showframe hides runtime frames, and the walk's goexit tail is Callers-only.
    // `site` is the panic whose trace `frames` is, when it is one: an explicit panic raised inside Go functions the JIT
    // inlined into the faulting frame (the trace's first frame) prints their frames above it, as Go records them
    // (inlinedPanicFrames, shared with splicePanic so a crash report and runtime.Callers agree).
    private static void appendGoFrames(StringBuilder trace, IEnumerable<StackFrame> frames, PanicException? site = null) =>
        printGoFrames(trace, collectGoFrames(frames, site));

    // appendGoFrames' first half: one trace's Go frames as the lines it prints. The crash traceback joins several
    // (crashChainPrefix) and prints them once, so Go's elision counts the whole traceback, as Go's does.
    // atCalls says every frame is stopped at a call, as a capture taken above a wait is: no frame faulted. Such a
    // frame's IL offset can fall short of its call (see goCallOffset), and is moved to it.
    // asCallers positions each frame as runtime.Callers does for the same stack: every frame but one that faulted is at the
    // call it made, which the frame above it names; above is the frame above the first of them.
    // host keeps the frames of the program's own C# as well (hostFrameName), which only the crash traceback asks for.
    private static List<(string name, string file, int line, bool inlined, int offset)> collectGoFrames(IEnumerable<StackFrame> frames, PanicException? site, bool atCalls = false, bool asCallers = false, StackFrame? above = null, bool host = false)
    {
        System.Reflection.MethodBase? callee = above?.GetMethod();
        List<(string name, string file, int line, bool inlined, int offset)> printed = [];
        bool calledGo = false;
        bool first = true;

        foreach (StackFrame frame in frames)
        {
            System.Reflection.MethodBase? method = frame.GetMethod();
            System.Reflection.MethodBase? called = callee;
            callee = method;
            bool faulting = first;
            first = false;

            // An attribute may be of an assembly that is not beside the program, a package used at compile time only,
            // and .NET resolves every attribute of a method to find one. Such a method is the program's own C#: no
            // converted function carries one. Asking it anything more would lose the whole report.
            bool hidden = false;
            bool readable = method is not null && attributesResolve(method, out hidden);

            if (faulting && site?.FaultKind == PanicFaultKind.Explicit && readable && isGoSourceFrame(method!) &&
                inlinedPanicFrames(method!, frame.GetILOffset()) is { } inlined)
            {
                foreach ((System.Reflection.MethodBase inlinedMethod, int ilOffset) in inlined)
                {
                    (string inlinedFile, int inlinedLine) = goILPosition(inlinedMethod, ilOffset);
                    printed.Add((goFrameName(inlinedMethod, ilOffset, out _), inlinedFile, inlinedLine, true, 0));
                }

                calledGo = true;
            }

            // A [StackTraceHidden] linkname forwarder has no Go frame (isGoSourceFrame skips it for
            // Callers by the same predicate), and StackTrace.GetFrames() still returns it.
            if (method is null)
            {
                // Native AOT keeps no method for a frame nothing reflects on, which the program's own C# is; the stack
                // trace data still names it, and there is no IL to find a line by.
                if (host && hostFrameName(frame) is { } named)
                    printed.Add((named, string.Empty, 0, true, 0));

                continue;
            }

            if (hidden)
                continue;

            bool calledGoBelow = calledGo;

            // A method-expression WRAPPER (GoWrapperAttribute) prints only where Go's traceback keeps
            // one: when it is the first Go frame of the block, i.e. the wrapper itself faulted (a nil
            // receiver: Go's sigpanic or panicwrap). A wrapper that called a Go function is elided, as
            // Go's elideWrapperCalling rules and as the Callers walk does.
            if (readable && method.IsDefined(typeof(GoWrapperAttribute), inherit: false))
            {
                if (calledGo)
                    continue;
            }
            else if (readable && (isGoSourceFrame(method) || !calledGo && site?.FaultKind == PanicFaultKind.Explicit && isRecordedThunk(method)))
            {
                // The second is the wrapper of `defer panic(v)`, which raised the panic itself (isDeferredPanicThunk).
                calledGo = true;
            }
            else
            {
                if (readable && stackRootOf(method) is GoStackRootAttribute root)
                {
                    printed.Add((root.Function, rootFrameFile(root.File), root.Line, false, frame.GetNativeOffset()));
                }
                else if (host && hostFrameName(method) is { } named)
                {
                    // The C# file and line, as .NET's own trace reads them: the last sequence point at or before the
                    // frame's IL offset. No symbols, or no IL offset (Native AOT), and the name stands alone.
                    (string? csFile, int csLine) = frame.GetILOffset() is >= 0 and int ilOffset ? methodSourcePosition(method, ilOffset) : (null, 0);
                    printed.Add((named, csFile ?? string.Empty, csFile is null ? 0 : csLine, true, 0));
                }

                continue;
            }

            string frameName = goFrameName(method, frame);

            // A method value's `-fm` wrapper (goMethodValueName) is Go's autogenerated function too,
            // elided by the same rule when it called a Go function.
            if (calledGoBelow && frameName.EndsWith("-fm", StringComparison.Ordinal))
                continue;

            (string file, int line) = asCallers
                ? callerPosition(internCallerFrame(method, frame, returnAddress: site is null || !faulting, callee: called))
                : atCalls
                    ? goILPosition(method, goCallOffset(method, frame.GetILOffset()))
                    : goFramePosition(method, frame);
            printed.Add((frameName, file, line, false, frame.GetNativeOffset()));
        }

        return printed;
    }

    private static (string file, int line) callerPosition(uintptr pc) =>
        callerFrameRecord(pc) is { } record ? (record.File, (int)record.Line) : (string.Empty, 0);

    // appendGoFrames' second half: prints the lines, with Go's elision.
    private static void printGoFrames(StringBuilder trace, List<(string name, string file, int line, bool inlined, int offset)> printed)
    {
        // Go's elision (traceback1): a stack deeper than tracebackInnerFrames + tracebackOuterFrames
        // prints its innermost and outermost frames and one line counting the ones between.
        int inner = (int)tracebackInnerFrames, outer = (int)tracebackOuterFrames;
        int elided = printed.Count - inner - outer;

        for (int i = 0; i < printed.Count; i++)
        {
            if (elided > 0 && i == inner)
            {
                trace.Append("...").Append(elided).Append(" frames elided...\n");
                i += elided - 1;
                continue;
            }

            // Go prints an inlined frame's call as `(...)`: its arguments are not on the stack.
            (string name, string file, int line, bool inlined, int offset) = printed[i];
            trace.Append(name).Append(inlined ? "(...)\n" : "()\n");

            if (!string.IsNullOrEmpty(file))
                appendPosition(trace, file, line, offset);
        }
    }

    // A position's line, `\t<file>:<line> +0x<offset>`. The offset is the call's in its function's machine code, as Go's
    // is, and so another number than Go's; readers of a traceback take the line apart at ` +0x`. Go prints none for an
    // inlined frame, and neither does this for a frame whose offset is not known.
    private static void appendPosition(StringBuilder trace, string file, int line, int offset)
    {
        trace.Append('\t').Append(file).Append(':').Append(line);

        if (offset > 0)
            trace.Append(" +0x").Append(offset.ToString("x"));

        trace.Append('\n');
    }

    // `go.sync_test_package.onceFuncPanic` -> `sync_test.onceFuncPanic`;
    // `go.runtime.debug_package.Stack`     -> `runtime/debug.Stack` (Go names a package by its
    //                                         import path, and the namespace mirrors it);
    // `go.log.slog_internal_test_package.TestCallDepth` -> `log/slog.TestCallDepth` (an internal
    //                                         test file is compiled INTO the package under test —
    //                                         see the suffix rule below);
    // a closure's compiler-generated `<Outer>b__N` on a nested display class -> `<pkg>.Outer.funcN`,
    // Go's own spelling for a function literal — the counter suffix (`1`, `2.1`) read from the
    // file's recorded GoPositionMap funcLits map when the conversion recorded one (see
    // goFuncLiteralSuffix), and derived from the compiler-generated name only as the fallback.
    // A frame that is not converted Go code (golib, the
    // BCL, the test host) keeps its .NET name — inventing a Go name for it would be a lie.
    private static string goFrameName(System.Reflection.MethodBase method, StackFrame? frame) => goFrameName(method, frame, out _);

    // The PRINT name (Frame.Function, the traceback) and, in `symbol`, the SYMBOL name runtime/pprof
    // symbolizes by (runtime_FrameSymbolName) -- one derivation, two spellings. They differ only where Go's
    // funcNameForPrint decorates: a generic function prints as fn[...], while pprof reads the raw symbol,
    // which in Go carries the GC-shape arguments and here, with no shapes to recover, is the undecorated name.
    private static string goFrameName(System.Reflection.MethodBase method, StackFrame? frame, out string symbol) =>
        goTwinFrameName(method, frame?.GetILOffset() ?? StackFrame.OFFSET_UNKNOWN, out symbol);

    // The same, for a frame known only by its IL offset (a captured pc resolving lazily; see
    // CallerFrameRecord). OFFSET_UNKNOWN names a method with no instruction at all.
    //
    // `unbound` says the method is read as a func VALUE with no receiver bound: a method expression, or the func
    // reflect reads from a method table.
    private static string goFrameName(System.Reflection.MethodBase method, int ilOffset, out string symbol, bool unbound = false)
    {
        Type? declaring = method.DeclaringType;

        if (declaring is null)
            return symbol = method.Name;

        // An UNBOUND func over a forwarder of a struct's own promoted-method class is Go's wrapper for the
        // promoted method's expression, named for the EMBEDDING struct in that struct's package
        // (goPromotedWrapperPackage): the rest of this derivation reads the forwarder as a member of that
        // package class, which it was through 1.26.10.3.
        //
        // A promoted method VALUE (`(&t).Write` where Write is promoted from an embedded bytes.Buffer)
        // binds to go2cs-gen's forwarder; Go names that function value by the method it promotes
        // (`bytes.(*Buffer).Write`, to which the method-value `-fm` is added as for any other bound
        // method). Function values only: a forwarder's FRAME keeps the name it has today.
        if (unbound && ilOffset < 0 && goPromotedWrapperPackage(method) is Type wrapperPackage)
            declaring = wrapperPackage;
        else if (ilOffset < 0 && goPromotedForwardTarget(method) is System.Reflection.MethodBase promoted)
            return goFrameName(promoted, StackFrame.OFFSET_UNKNOWN, out symbol);

        if (goImportPathOf(declaring) is not string importPath)
            return symbol = $"{declaring.FullName ?? declaring.Name}.{method.Name}";

        // A range-over-func loop body kept as a foreach runs in this method; Go gives it a function of its own.
        if (ilOffset >= 0 && goKeptRangeBodyName(method, ilOffset) is string rangeBody)
            return symbol = $"{importPath}.{rangeBody}";

        // A method-expression WRAPPER (GoWrapperAttribute) is named as Go names its autogenerated
        // wrapper: the expression, in the package that declares the receiver type.
        if (method.GetCustomAttributes(typeof(GoWrapperAttribute), inherit: false) is [GoWrapperAttribute wrapper])
            return symbol = $"{wrapper.PackagePath ?? importPath}.{wrapper.GoName}";

        // Go's `main` is emitted as C#'s entry point `Main` (a Go function that is itself named `Main`
        // is shadowed to `ΔMain`), so a receiver-less `Main` in a package class is Go's `main`.
        string name = goTwinLiteralName(method) ?? goFunctionName(method);

        // An sstring twin's canonical value delegate is a lambda carrying the Go name of the function
        // it stands for (GoTwinForwarderAttribute), so a func VALUE's *Func names that function
        // rather than a `.cctor` literal. Its declaring type is the closure class nested in the
        // package class, which the `_package` search above already reads through.
        if (method.GetCustomAttributes(typeof(GoTwinForwarderAttribute), inherit: false) is [GoTwinForwarderAttribute { GoName: { } goName }])
            name = goName;

        // A function literal is emitted as a compiler-generated method (`<Outer>b__X_Y` for a lambda, `<Outer>g__name|X_Y`
        // for a local function), and Go names it `Outer.funcN`, a nested one `Outer.funcN.M`, one in a method
        // `(*T).M.funcN`, one in the second `func init` `init.1.funcN`, one in a package var's initializer `init.funcN`.
        // The converter writes that name on every literal it emits (GoFuncAttribute, without the package), so it is read
        // FIRST: no PDB, no `<Outer>` parse, the same under Native AOT. A twin's literal reads its stub's (goFuncLiteral).
        if (name.Length > 0 && name[0] == '<' && goFuncLiteral(method) is string goFunc)
            return symbol = $"{importPath}.{goFunc}";

        // FALLBACK, for a literal frame without the attribute: an older artifact, a hand-written lambda. The counter is
        // Go's per-enclosing-function, source-order one starting at 1, which the conversion also RECORDS in the file's
        // GoPositionMap funcLits map: the frame's C# line maps through the record's line table to its Go line, and the
        // innermost recorded literal span containing that line names the frame. That path needs the PDB, and its
        // `<Outer>` text cannot say which receiver type an outer method belongs to. Roslyn's own X_Y numbering is a
        // closure-GROUP index plus a per-group index that matches Go's counter only by coincidence (measured: two sibling
        // literals answered func0/func1 for Go's func1/func2, and a nested literal cannot be represented at all), so the
        // derived ordinal below is kept only for a frame no record names either.
        //
        // A literal in a package-level var initializer is a lambda in the package class's static constructor; its N below
        // is Roslyn's 0-based ordinal + 1, where Go numbers those literals in initialization order, as the attribute does.
        if (name.Length > 0 && name[0] == '<')
        {
            int close = name.IndexOf('>');

            if (close > 1)
            {
                // A VALUE-receiver method value is emitted as a lambda over a copy of its receiver; Go
                // names that function its autogenerated `-fm` wrapper (GoPositionMapAttribute.MethodValues).
                if (goMethodValueName(method, ilOffset) is string methodValue)
                    return symbol = methodValue + "-fm";

                string outer = name[1..close];
                string? recorded = ilOffset < 0 ? goFuncLiteralSuffix(method) : goFuncLiteralSuffix(method, ilOffset);

                // Written inside a multi-line statement, the literal or method value resolves to the
                // statement's first line; its own record is read by its place in the statement.
                if (recorded is null && goStatementSiblingName(method, outer) is var (siblingSuffix, siblingMethodValue))
                {
                    if (siblingMethodValue is not null)
                        return symbol = siblingMethodValue + "-fm";

                    recorded = siblingSuffix;
                }

                // M:N (A2). A literal written in a twin is the literal of the function the twin was
                // generated from: Go has one function there.
                if (outer.EndsWith(TwinSuffix, StringComparison.Ordinal))
                    outer = outer[..^TwinSuffix.Length];

                // The outer function's Go name: package initialization's (goInitFrameName) or, for the
                // entry point, Go's `main` (goLiteralOuterName); any other outer keeps its own name. A literal
                // inside a suffix-form body is named for the body (`<Walk⁔>b__N_M`), so its outer is the Go
                // method without the suffix; the lookups above keep the raw spelling.
                string goOuter = goInitFrameName(goEnclosingMethod(method, outer), glyphGoName(goLiteralOuterName(method, outer)));

                if (recorded is not null)
                {
                    name = $"{goOuter}.func{recorded}";
                }
                else
                {
                    int lastUnderscore = name.LastIndexOf('_');
                    string ordinal = lastUnderscore >= 0 && lastUnderscore + 1 < name.Length ? name[(lastUnderscore + 1)..] : "1";

                    if (outer == ".cctor" && int.TryParse(ordinal, out int zeroBased))
                        ordinal = (zeroBased + 1).ToString();

                    name = $"{goOuter}.func{ordinal}";
                }
            }
        }
        else
        {
            name = goInitFrameName(method, name);
        }

        // Go's traceback names a METHOD frame with its receiver TYPE between the package and the
        // method, which the flat `<pkg>.<name>` form drops.
        string printName;

        if (goReceiverName(method) is string receiver)
            printName = name = $"{receiver}.{name}";
        // A generic FUNCTION prints as `fn[...]` (funcNameForPrint). A method's C# type parameters are
        // its receiver type's, which the receiver's own `T[...]` already spells, and a function literal
        // keeps the name its enclosing function gave it.
        //
        // Named residual (census of the committed corpus, 2026-09-29): a C# generic method whose Go function
        // is NOT generic prints a [...] Go does not. The only ones are hand-owned helpers typed generically
        // for the host: unsafe's Add, Sizeof, Slice, SliceData and String (compiler builtins in Go, never a
        // frame) and sync/atomic's LoadPointer and StorePointer. Every converted Go generic function (145)
        // emits as a C# generic method, and no converted non-generic one does.
        else if (method.IsGenericMethod && method.Name[0] != '<')
            printName = $"{name}[...]";
        else
            printName = name;

        symbol = $"{importPath}.{name}";

        return $"{importPath}.{printName}";
    }

    // The Go name of the kept range-over-func loop body that the frame's instruction stands in, or null. A declared
    // function answers its own loops' bodies; a function literal's method, the bodies recorded under its name. Any other
    // compiler-generated method (a thunk, a method value) holds none. No symbol file is read unless a record of the
    // assembly lists a kept body.
    private static string? goKeptRangeBodyName(System.Reflection.MethodBase method, int ilOffset)
    {
        if (!goHasKeptRangeBodies(method))
            return null;

        string holder = "";

        // M:N: a twin literal's frame is its state machine's MoveNext, named for its stub.
        if (method.Name[0] == '<' || goTwinLiteralName(method) is not null)
        {
            if (goFuncLiteral(method) is not string literal)
                return null;

            holder = literal;
        }

        (string? csFile, int csLine) = methodSourcePosition(method, ilOffset);

        if (csFile is null || csLine <= 0 || goPositionMapRecord(method, goSourcePath(csFile)) is not { HasRangeBodies: true } record)
            return null;

        int goLine = record.GoLineFor(csLine);

        return goLine <= 0 ? null : record.KeptRangeBodyFor(goLine, holder);
    }

    private static readonly Dictionary<System.Reflection.Assembly, bool> s_keptRangeBodies = new();

    private static bool goHasKeptRangeBodies(System.Reflection.MethodBase method)
    {
        System.Reflection.Assembly assembly = method.DeclaringType?.Assembly ?? method.Module.Assembly;

        lock (s_positionMapLock)
        {
            if (s_keptRangeBodies.TryGetValue(assembly, out bool has))
                return has;

            if (!s_positionMaps.TryGetValue(assembly, out Dictionary<string, GoPositionMapRecord>? records))
                s_positionMaps[assembly] = records = readGoPositionMaps(assembly);

            foreach (GoPositionMapRecord record in records.Values)
                has |= record.HasRangeBodies;

            return s_keptRangeBodies[assembly] = has;
        }
    }

    // A converted function's Go name. The converter emits Go's `main` as C#'s entry point `Main` (in any
    // package, receiver-less functions only) and shadows a Go function that is itself named `Main` to
    // `ΔMain`, so a static, parameterless, non-extension `Main` is Go's `main`, which every frame,
    // FuncForPC and function-literal name in package main spells. Any other name is read without the converter's
    // Δ rename marker (`ΔInvoke`, `ΔMain`), or from the [GoName] stamp of a function Go itself names with one.
    private static string goFunctionName(System.Reflection.MethodBase method) =>
        method.Name == "Main" && method.IsStatic && method.GetParameters().Length == 0 &&
        !method.IsDefined(typeof(System.Runtime.CompilerServices.ExtensionAttribute), inherit: false)
            ? "main"
            : GoNameAttribute.GoNameOf(method, glyphMethodGoName(method));

    // A Go method in the suffix form (the converter's GlyphMethodSuffix, owner ruling 2026-11-21) has its BODY as a plain
    // static `<name>⁔` in the package class, its receiver the first parameter, and the Go-named extension method in its
    // holder is a [StackTraceHidden] forwarder to it. The body's frame is the method's: its name is the spelling without
    // the trailing ⁔, and its receiver is read from parameter 0 (goReceiverName). U+2054 is connector punctuation, which a
    // Go identifier cannot spell (Go's letter is a Unicode L* code point or `_`), so the suffix alone is the discriminator.
    private const string GlyphMethodSuffix = "\u2054";

    private static string? glyphMethodGoName(System.Reflection.MethodBase method) =>
        method.IsStatic && method.Name.Length > GlyphMethodSuffix.Length && method.Name.EndsWith(GlyphMethodSuffix, StringComparison.Ordinal)
            ? method.Name[..^GlyphMethodSuffix.Length]
            : null;

    // A name with a suffix-form body's trailing ⁔ removed: the Go name a literal's outer body reads as.
    private static string glyphGoName(string name) =>
        name.Length > GlyphMethodSuffix.Length && name.EndsWith(GlyphMethodSuffix, StringComparison.Ordinal) ? name[..^GlyphMethodSuffix.Length] : name;

    private static bool isGlyphMethodBody(System.Reflection.MethodBase method) =>
        glyphMethodGoName(method) is not null && method.GetParameters().Length > 0;

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, (string? Suffix, string? MethodValue)?> s_statementSiblingNames = new();

    // The Go name of a function literal or value-receiver method value written INSIDE a multi-line Go
    // statement, or null. The record's line table has one entry per STATEMENT, so every lambda inside
    // go-cmp's `tests := []struct{...}{ {func() {}, ...}, {(myType{}).valueMethod, ...} }` resolves to the
    // statement's first Go line, where no literal or method-value entry sits, and fell to Roslyn's
    // ordinal (`func0`). The record still holds each item on its own line, so the statement's lambdas --
    // every `<Outer>b__` of the package class that resolves to the same statement, in C# source order --
    // pair with the literals and method values that start inside the statement's Go span, in Go line
    // order. Only when both lists have the SAME count, no two items share a Go line, and a method value's
    // lambda calls a method of the recorded name; anything else answers null and keeps today's name.
    private static (string? Suffix, string? MethodValue)? goStatementSiblingName(System.Reflection.MethodBase lambda, string outer) =>
        s_statementSiblingNames.GetOrAdd(lambda, method => statementSiblingName(method, outer));

    private static (string? Suffix, string? MethodValue)? statementSiblingName(System.Reflection.MethodBase lambda, string outer)
    {
        (string? csFile, int csLine, _) = methodSourceStart(lambda);

        if (csFile is null || csLine <= 0 || goPositionMapRecord(lambda, goSourcePath(csFile)) is not GoPositionMapRecord record)
            return null;

        (int start, int end) = record.StatementGoSpan(csLine);

        if (start <= 0 || record.StatementItems(start, end) is not { Count: > 0 } items)
            return null;

        // The class the outer function is declared in: a method's lambdas are nested in its holder.
        Type? packageClass = goTopLevelClassOf(lambda.DeclaringType);

        if (packageClass is null)
            return null;

        const System.Reflection.BindingFlags anyMember = System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Instance |
            System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

        string prefix = "<" + outer + ">b__";
        List<(int Line, int Column, System.Reflection.MethodBase Method)> siblings = [];
        Stack<Type> pending = new(packageClass.GetNestedTypes(anyMember));

        while (pending.Count > 0)
        {
            Type nested = pending.Pop();

            foreach (Type inner in nested.GetNestedTypes(anyMember))
                pending.Push(inner);

            foreach (System.Reflection.MethodInfo candidate in nested.GetMethods(anyMember))
            {
                if (!candidate.Name.StartsWith(prefix, StringComparison.Ordinal) ||
                    candidate.IsDefined(typeof(GoWrapperAttribute), inherit: false) ||
                    candidate.IsDefined(typeof(GoTwinForwarderAttribute), inherit: false))
                    continue;

                (string? file, int line, int column) = methodSourceStart(candidate);

                if (file is null || !string.Equals(file, csFile, StringComparison.OrdinalIgnoreCase) || record.GoLineFor(line) != start)
                    continue;

                siblings.Add((line, column, candidate));
            }
        }

        if (siblings.Count != items.Count)
            return null;

        siblings.Sort((left, right) => left.Line != right.Line ? left.Line.CompareTo(right.Line) : left.Column.CompareTo(right.Column));

        int index = siblings.FindIndex(sibling => sibling.Method.MetadataToken == lambda.MetadataToken && sibling.Method.Module == lambda.Module);

        if (index < 0)
            return null;

        (_, string? suffix, string? methodValue) = items[index];

        if (suffix is not null)
            return (suffix, null);

        string methodName = methodValue![(methodValue.LastIndexOf('.') + 1)..];

        foreach (System.Reflection.MethodBase callee in callees(lambda))
        {
            if (goCalleeName(callee) == methodName)
                return (null, methodValue);
        }

        return null;
    }

    // The recorded `pkg.Recv.Method` a compiler-generated lambda stands for when it is a value-receiver
    // METHOD VALUE, or null. Two facts must agree: the frame's Go line carries a method-value entry in
    // the file's record, and the lambda's body makes exactly ONE call, to a method of that name (a
    // promoted method's lambda calls the embedding type's forwarder, so the method NAME is compared, not
    // the receiver). The one shape it cannot tell apart is a literal on the same line whose whole body
    // is a call to the same method -- disclosed, since Go names that literal `Outer.funcN`.
    private static string? goMethodValueName(System.Reflection.MethodBase lambda, int ilOffset)
    {
        (string? csFile, int csLine) = ilOffset < 0 ? methodSourcePosition(lambda) : methodSourcePosition(lambda, ilOffset);

        if (csFile is null || csLine <= 0 || goPositionMapRecord(lambda, goSourcePath(csFile)) is not GoPositionMapRecord record)
            return null;

        int goLine = record.GoLineFor(csLine);

        if (goLine <= 0 || record.MethodValuesFor(goLine) is not string[] names || singleCallee(lambda) is not System.Reflection.MethodBase callee)
            return null;

        string calleeName = goCalleeName(callee);

        foreach (string name in names)
        {
            int dot = name.LastIndexOf('.');

            if (dot > 0 && name.AsSpan(dot + 1).SequenceEqual(calleeName))
                return name;
        }

        return null;
    }

    // The target of a method's only call-like instruction, or null when it makes none or more than one,
    // or the target cannot be resolved (a calli, no IL body).
    private static System.Reflection.MethodBase? singleCallee(System.Reflection.MethodBase method) =>
        callSiteOffsets(method) is [int offset] ? calleeAt(method, offset) : null;

    // The targets of every call-like instruction the method makes that resolve, in IL order.
    private static List<System.Reflection.MethodBase> callees(System.Reflection.MethodBase method)
    {
        List<System.Reflection.MethodBase> targets = [];

        if (callSiteOffsets(method) is int[] offsets)
        {
            foreach (int offset in offsets)
            {
                if (calleeAt(method, offset) is System.Reflection.MethodBase target)
                    targets.Add(target);
            }
        }

        return targets;
    }

    // The package class of the struct whose promoted-method class declares `method`, or null when the method
    // is not a forwarder of one. go2cs-gen writes the forwarders of the methods a struct promotes from embeds
    // of its own package into a class of that struct's own (`<pkg>ᴛ<Struct>ᴛpkg`, marked [GoPromotedHost]).
    // A forwarder there is the ONE function Go's compiler emits for the promoted method's expression
    // (`(*outer).Ptr`), and the function the struct's method table holds, so an unbound func over it is named
    // as Go names that wrapper: for the embedding struct, in its package (`main.(*outer).Ptr`), at
    // <autogenerated>:1. The class is not a package class, so the name cannot be read from it.
    private static Type? goPromotedWrapperPackage(System.Reflection.MethodBase method) =>
        method.DeclaringType?.GetCustomAttributes(typeof(GoPromotedHostAttribute), inherit: false) is [GoPromotedHostAttribute host]
            ? host.Struct.DeclaringType
            : null;

    // The method a go2cs-gen PROMOTED-METHOD forwarder forwards to, or null. go2cs-gen emits each method
    // an embedded field promotes as a forwarder on a generated class (`<pkg>ᴛ<Type>ᴛxpkg` for a foreign
    // embedded type) whose body calls the embedded value's method of the SAME name. That class is not
    // converted Go, so the runtime has no Go name for it; Go names a promoted method VALUE by the method
    // it promotes. A forwarder over a forwarder (a promotion two embeddings deep) resolves to the end.
    private static System.Reflection.MethodBase? goPromotedForwardTarget(System.Reflection.MethodBase method)
    {
        for (int depth = 0; depth < 8; depth++)
        {
            if (method.DeclaringType?.GetCustomAttributes(typeof(System.CodeDom.Compiler.GeneratedCodeAttribute), inherit: false)
                is not [System.CodeDom.Compiler.GeneratedCodeAttribute { Tool: "go2cs-gen" }])
                return depth == 0 ? null : method;

            string name = goCalleeName(method);
            System.Reflection.MethodBase? next = null;

            foreach (System.Reflection.MethodBase callee in callees(method))
            {
                if (goCalleeName(callee) == name)
                {
                    next = callee;
                    break;
                }
            }

            if (next is null)
                return null;

            method = next;
        }

        return null;
    }

    // The target of the call-like instruction at a call-site offset, or null when it cannot be resolved.
    private static System.Reflection.MethodBase? calleeAt(System.Reflection.MethodBase method, int offset)
    {
        try
        {
            byte[]? il = method.GetMethodBody()?.GetILAsByteArray();

            if (il is null)
                return null;

            int operand = il[offset] == 0xFE ? offset + 2 : offset + 1;

            if (operand + 4 > il.Length)
                return null;

            Type[]? typeArguments = method.DeclaringType is { IsGenericType: true } declaring ? declaring.GetGenericArguments() : null;
            Type[]? methodArguments = method.IsGenericMethod ? method.GetGenericArguments() : null;

            return method.Module.ResolveMethod(BitConverter.ToInt32(il, operand), typeArguments, methodArguments);
        }
        catch (Exception)
        {
            return null;
        }
    }

    // A function literal's OUTER name, read from Roslyn's `<Outer>` prefix: the enclosing C# method's
    // name, which for Go's `main` is `Main` (see goFunctionName). Only the package's own entry point
    // is renamed; a method that happens to be named `Main` keeps it.
    private static string goLiteralOuterName(System.Reflection.MethodBase literal, string outer)
    {
        if (outer != "Main")
            return outer;

        Type? packageClass = goTopLevelClassOf(literal.DeclaringType);

        const System.Reflection.BindingFlags anyStatic = System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

        return packageClass?.GetMethod("Main", anyStatic, Type.EmptyTypes) is { } main ? goFunctionName(main) : outer;
    }

    // The top-level class a converted Go declaration stands under: its package class, or for a method and
    // the function literals inside one the holder of the method's receiver type ([GoMethodHost], the class
    // `<pkg>ᴛ<Type>` beside the package class). Null outside converted Go code (golib, the BCL).
    private static Type? goTopLevelClassOf(Type? declaring)
    {
        while (declaring?.DeclaringType is not null)
            declaring = declaring.DeclaringType;

        return declaring is not null && (declaring.Name.EndsWith("_package", StringComparison.Ordinal) || GoMethodHostAttribute.IsHost(declaring)) ? declaring : null;
    }

    // The package class a converted Go declaration belongs to: goTopLevelClassOf, read through a method
    // holder to the package class of its receiver type. Go names a method by that package.
    private static Type? goPackageClassOf(Type? declaring) =>
        goTopLevelClassOf(declaring) is Type topLevel ? GoMethodHostAttribute.PackageClassOf(topLevel) : null;

    // The Go import path of a converted Go type's package -- the package class itself, a struct or
    // interface nested in it, a function literal's display class, or a type's method holder -- or null for
    // a type outside any Go package class (golib, the BCL).
    private static string? goImportPathOf(Type declaring)
    {
        // A closure class is nested in the class of its function, and a method's class is the holder of
        // its receiver type, so the package class is found by walking out and reading through a holder.
        Type? packageClass = goPackageClassOf(declaring);
        string typeName = (packageClass ?? declaring).FullName ?? declaring.Name;

        // LastIndexOf, not IndexOf: a Go package whose own name ends in `_package` would produce
        // `go.x_package_package`, and the FIRST match would truncate the import path.
        int packageSuffix = typeName.LastIndexOf("_package", StringComparison.Ordinal);

        if (!typeName.StartsWith("go.", StringComparison.Ordinal) || packageSuffix < 0)
            return null;

        // "go.runtime.debug_package" -> "runtime/debug"
        string importPath = typeName[3..packageSuffix].Replace('.', '/');

        // ...unless the package class carries its VERBATIM import path (GoPackageAttribute.ImportPath),
        // which the converter stamps exactly where the line above cannot reproduce it: a '.' inside a
        // segment (`example.com/x`), a major-version directory, a name that differs from its directory.
        // The stamp is final, test variants included (each is stamped with the path Go gives it), so
        // the internal-test suffix rule below does not apply to it.
        bool stamped = go.GoReflect.GoPackageImportPathOf(packageClass) is { } verbatim && (importPath = verbatim) is not null;

        // An INTERNAL test file (`package slog`, in logger_test.go) is compiled INTO the package
        // under test, so Go names its frames with that package's own import path and NO suffix at
        // all. The `-tests` pipeline cannot compile it into the production class — it emits a
        // separate `<pkg>_internal_test_package` (testConversion.go's `production.Name +
        // "_internal_test" + PackageSuffix`) — and that token is a go2cs emission detail rather
        // than anything Go ever spells, so it is stripped back off here.
        //
        // An EXTERNAL test file (`package slog_test`) is a genuinely separate Go package and Go
        // KEEPS its `_test`. The two suffixes are therefore deliberately NOT symmetric, and the
        // tempting generalization — strip any trailing `_test` — is wrong in a way a banked row
        // already measures: runtime/debug's own TestStack greps a rendered traceback for
        // `runtime/debug_test.(*T).ptrmethod`.
        //
        // Measured against the go1.23.12 toolchain rather than reasoned about:
        //     internal (`package callerprobe`)      -> callerprobe.TestInternalCallerName
        //     external (`package callerprobe_test`) -> callerprobe_test.TestExternalCallerName
        //
        // DESIGN-position-map.md §8 records that the two suffix rules retire from the FILE half
        // (which is RECORDED, so there is nothing to derive) but "remain necessary and unchanged
        // for the FUNCTION half" — this is that rule, which the file-half arc never actually
        // landed here. Without it log/slog's logger_test.go reads
        // `log/slog_internal_test.TestCallDepth` where it asserts `log/slog.TestCallDepth`, and the
        // leak is systemic rather than slog-specific: every package whose suite inspects caller
        // info shows it. Guarded by GolibTests/CallerFrameTestVariantNamingTests, which pins all
        // three shapes so neither rule can be "fixed" into the other.
        //
        // Known edge, stated rather than guarded: a Go package genuinely NAMED `<x>_internal_test`
        // would emit the same class name and be stripped wrongly. It is not resolvable at this
        // layer — the emission spells both cases identically — and the durable fix would be for the
        // converter to RECORD the package identity the way the file half is recorded (§11.1). No
        // such package exists in GOROOT, and the shape is pathological in user code, so the
        // derivation stands as the design ruled it (§8: "goImportPath stays").
        const string internalTestSuffix = "_internal_test";

        if (!stamped &&
            importPath.Length > internalTestSuffix.Length &&
            importPath.EndsWith(internalTestSuffix, StringComparison.Ordinal))
        {
            importPath = importPath[..^internalTestSuffix.Length];
        }

        return importPath;
    }

    // Package initialization, named as Go names it. A package-level var initializer runs in the
    // package class's static constructor, which Go names `init`, or, where Go's dependency order needs it,
    // in a method of its own, `initᴛname`, which is Go's `init` too. The package's init functions are
    // methods `init`, `initΔ1`, `initΔ2`, ..., numbered in the order Go's compiler sees them -- files
    // in filename order, then declaration order -- and Go names them `init.0`, `init.1`, `init.2`, ...
    // (measured, Go 1.24.13, a three-file probe: the InitFrameNames behavioral guard). In the standard
    // library they are [GoInit] (module-initializer) methods; outside it they are plain methods that
    // the package's generated ᴛᴛinit calls (goIsPlainInitFunction). Only those two kinds are renamed,
    // so a Go METHOD named `init` keeps its name, and the converter's import hooks (`initᴛᴛimport…`)
    // never match.
    private static string goInitFrameName(System.Reflection.MethodBase? method, string name)
    {
        if (name == ".cctor" || isOrderedInitializer(name))
            return "init";

        if (method is null || !(method.IsDefined(typeof(ModuleInitializerAttribute), inherit: false) || goIsPlainInitFunction(method)))
            return name;

        if (name == "init")
            return "init.0";

        const string renamedInit = "initΔ";

        if (name.StartsWith(renamedInit, StringComparison.Ordinal) && name.Length > renamedInit.Length && !name.AsSpan(renamedInit.Length).ContainsAnyExceptInRange('0', '9'))
            return "init." + name[renamedInit.Length..];

        return name;
    }

    // The method an ordered package variable is initialized in (initOrderOperations.go: `initᴛ` and the variable's name).
    // The import hooks have the marker twice (`initᴛᴛimport…`).
    private static bool isOrderedInitializer(string name) =>
        name.StartsWith("init\u1D1B", StringComparison.Ordinal) && !name.StartsWith("init\u1D1B\u1D1B", StringComparison.Ordinal);

    // An init function of a package outside the standard library: a static, parameterless void method
    // of a package class (`*_package`) that declares the generated `ᴛᴛinit`, which calls it. Go reserves
    // `init` at package scope, so no other package-level function is spelled that way; a package class
    // without `ᴛᴛinit` (the standard library, or a package converted before it) is never matched.
    private static bool goIsPlainInitFunction(System.Reflection.MethodBase method)
    {
        if (!method.IsStatic || method is not System.Reflection.MethodInfo { ReturnType: Type returnType } || returnType != typeof(void) || method.GetParameters().Length != 0)
            return false;

        Type? declaringType = method.DeclaringType;

        return declaringType is not null &&
               declaringType.Name.EndsWith("_package", StringComparison.Ordinal) &&
               declaringType.GetMethod("\u1D1B\u1D1Binit", System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.Static, Type.EmptyTypes) is not null;
    }

    // The method a compiler-generated literal is declared in: a lambda lives on a closure class
    // (`<>c`, `<>c__DisplayClassN_M`) nested in the package class, a local function on the package
    // class itself; either way the enclosing method is the package class's static method of that name.
    // An init function takes no parameters, so a parameterless lookup is the only one that matters.
    private static System.Reflection.MethodBase? goEnclosingMethod(System.Reflection.MethodBase literal, string outer)
    {
        if (outer == ".cctor")
            return null;

        for (Type? type = literal.DeclaringType; type is not null; type = type.DeclaringType)
        {
            if (type.Name.StartsWith('<'))
                continue;

            return type.GetMethod(outer, System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic, Type.EmptyTypes);
        }

        return null;
    }

    // Spells a function-literal frame's recorded Go counter suffix (`1`, `2.1`), or null when the
    // conversion recorded none — no PDB path, no record for the file, no Go line for the frame's
    // C# line, or no recorded literal span containing that Go line. The caller falls back to the
    // Roslyn-derived ordinal in every null case, so an unrecorded frame answers exactly what it
    // always did. Both facts consumed here — the Go line and the literal spans — come from the ONE
    // GoPositionMap record, the same indivisibility the position half rests on.
    //
    // A frame in an OUTER literal stopped on the very line a nested literal starts on (Go's
    // `marker(func() {`, the caller mid-call) sits in both spans by line. The method's FIRST statement
    // decides: it lies inside the method's own literal and before the nested one, so the span must
    // contain it too (FuncLiteralFor's entry line). Measured: runtime TestRuntimeLockMetricsAndProfile's
    // `fn` frame at metrics_test.go:1192 read func4.1.1, its nested literal's name, where Go says func4.1.
    // Known edge, stated rather than guarded: line granularity still cannot split two literals that
    // share their FIRST line as well.
    //
    // The frame's C# line is read at its IL OFFSET through this file's own PDB reader (the one reader:
    // methodSourcePosition), never from a StackFrame's file info, so no capture has to ask the CLR to
    // symbolize.
    private static string? goFuncLiteralSuffix(System.Reflection.MethodBase method, int ilOffset)
    {
        (string? csFile, int csLine) = methodSourcePosition(method, ilOffset);

        if (csFile is null || csLine <= 0)
            return null;

        GoPositionMapRecord? record = goPositionMapRecord(method, goSourcePath(csFile));

        if (record is null)
            return null;

        int goLine = record.GoLineFor(csLine);

        if (goLine <= 0)
            return null;

        (string? entryFile, int entryCsLine) = methodSourcePosition(method);
        int entryGoLine = entryFile == csFile && entryCsLine > 0 ? record.GoLineFor(entryCsLine) : 0;

        return record.FuncLiteralFor(goLine, entryGoLine);
    }

    // The same suffix for a method with NO live frame: a synthetic PC (a CPU profile's sampled method,
    // a goroutine's start PC) names a function, never an instruction, so the C# line the record is
    // read against is the method's FIRST sequence point in its portable PDB, which lies inside the
    // literal's own span exactly as any frame in its body does. The PDB is the source a StackFrame
    // reads too; where none is found (no PDB beside the assembly and none embedded) the caller keeps
    // the derived fallback, the same answer a frame with no file information gets.
    private static string? goFuncLiteralSuffix(System.Reflection.MethodBase method)
    {
        (string? csFile, int csLine) = methodSourcePosition(method);

        if (csFile is null || csLine <= 0)
            return null;

        GoPositionMapRecord? record = goPositionMapRecord(method, goSourcePath(csFile));

        if (record is null)
            return null;

        int goLine = record.GoLineFor(csLine);

        return goLine <= 0 ? null : record.FuncLiteralFor(goLine);
    }

    private static readonly object s_pdbLock = new();
    private static readonly Dictionary<System.Reflection.Assembly, System.Reflection.Metadata.MetadataReaderProvider?> s_pdbs = new();

    // THE ONE DOOR to a symbol file, and the instrument on it: every assembly whose PDB this runtime has
    // tried to open, by simple name, in order. Reading a position is the ONLY reason to pass through --
    // a capture (runtime.Callers, a panic's site trace) never does -- and GolibTests' LazyCallersTests
    // reads this list to assert exactly that, deterministically, where a timing could not.
    private static readonly List<string> s_symbolFileOpens = new();

    private static System.Reflection.Metadata.MetadataReaderProvider? symbolReader(System.Reflection.Assembly assembly)
    {
        lock (s_pdbLock)
        {
            if (!s_pdbs.TryGetValue(assembly, out System.Reflection.Metadata.MetadataReaderProvider? provider))
            {
                provider = openPortablePdb(assembly);
                s_pdbs[assembly] = provider;
                s_symbolFileOpens.Add(assembly.GetName().Name ?? string.Empty);
            }

            return provider;
        }
    }

    private static string[] symbolFileOpens()
    {
        lock (s_pdbLock)
            return s_symbolFileOpens.ToArray();
    }

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, int[]?> s_sequencePointOffsets = new();

    // The IL offsets at which a method's non-hidden sequence points (its statements) start, ascending,
    // or null when its PDB cannot be read. Read once per method; see returnSiteILOffset.
    private static int[]? sequencePointOffsets(System.Reflection.MethodBase method) =>
        s_sequencePointOffsets.GetOrAdd(method, static m =>
        {
            System.Reflection.Metadata.MetadataReaderProvider? provider = symbolReader(m.Module.Assembly);

            if (provider is null)
                return null;

            try
            {
                lock (s_pdbLock)
                {
                    System.Reflection.Metadata.MetadataReader pdb = provider.GetMetadataReader();
                    var definition = System.Reflection.Metadata.Ecma335.MetadataTokens.MethodDefinitionHandle(m.MetadataToken);
                    List<int> offsets = [];

                    foreach (System.Reflection.Metadata.SequencePoint point in pdb.GetMethodDebugInformation(definition.ToDebugInformationHandle()).GetSequencePoints())
                    {
                        if (!point.IsHidden)
                            offsets.Add(point.Offset);
                    }

                    offsets.Sort();
                    return offsets.ToArray();
                }
            }
            catch (Exception)
            {
                return null;
            }
        });

    // A method's FIRST non-hidden sequence point, with its column: the source order of two lambdas that
    // start on one line.
    private static (string? file, int line, int column) methodSourceStart(System.Reflection.MethodBase method)
    {
        System.Reflection.Metadata.MetadataReaderProvider? provider = symbolReader(method.Module.Assembly);

        if (provider is null)
            return (null, 0, 0);

        try
        {
            lock (s_pdbLock)
            {
                System.Reflection.Metadata.MetadataReader pdb = provider.GetMetadataReader();
                var definition = System.Reflection.Metadata.Ecma335.MetadataTokens.MethodDefinitionHandle(method.MetadataToken);
                System.Reflection.Metadata.MethodDebugInformation information = pdb.GetMethodDebugInformation(definition.ToDebugInformationHandle());

                foreach (System.Reflection.Metadata.SequencePoint point in information.GetSequencePoints())
                {
                    if (!point.IsHidden)
                        return (pdb.GetString(pdb.GetDocument(point.Document).Name), point.StartLine, point.StartColumn);
                }
            }
        }
        catch (Exception)
        {
            // An unreadable PDB names no position.
        }

        return (null, 0, 0);
    }

    // A method's first non-hidden sequence point (document name, line), or (null, 0). Given an IL
    // offset (not StackFrame.OFFSET_UNKNOWN), the last non-hidden sequence point at or before it
    // instead -- the lookup StackTrace(true) makes for a live frame -- falling back to the first.
    private static (string? file, int line) methodSourcePosition(System.Reflection.MethodBase method, int ilOffset = StackFrame.OFFSET_UNKNOWN)
    {
        System.Reflection.Metadata.MetadataReaderProvider? provider = symbolReader(method.Module.Assembly);

        if (provider is null)
            return (null, 0);

        try
        {
            lock (s_pdbLock)
            {
                System.Reflection.Metadata.MetadataReader pdb = provider.GetMetadataReader();
                var definition = System.Reflection.Metadata.Ecma335.MetadataTokens.MethodDefinitionHandle(method.MetadataToken);
                System.Reflection.Metadata.MethodDebugInformation information = pdb.GetMethodDebugInformation(definition.ToDebugInformationHandle());

                System.Reflection.Metadata.SequencePoint? found = null;

                foreach (System.Reflection.Metadata.SequencePoint point in information.GetSequencePoints())
                {
                    if (point.IsHidden)
                        continue;

                    if (found is not null && (ilOffset < 0 || point.Offset > ilOffset))
                        break;

                    found = point;
                }

                if (found is System.Reflection.Metadata.SequencePoint at)
                    return (pdb.GetString(pdb.GetDocument(at.Document).Name), at.StartLine);
            }
        }
        catch (Exception)
        {
            // An unreadable PDB names no position.
        }

        return (null, 0);
    }

    // The assembly's portable PDB: embedded in the image, or `<name>.pdb` beside the assembly, or
    // beside the application for a single-file host, whose bundled assemblies have no location. A build with no
    // RuntimeIdentifier leaves the Windows assembly's PDB there while the platform's own assembly runs from
    // runtimes/<rid>/, so one with another id is not read: its lines belong to other functions.
    private static System.Reflection.Metadata.MetadataReaderProvider? openPortablePdb(System.Reflection.Assembly assembly)
    {
        try
        {
            System.Guid? id = null; // the assembly's PDB id, where its image can be read

            #pragma warning disable IL3000 // Location is empty for a bundled assembly, which the fallback below covers.
            string location = assembly.Location;
            #pragma warning restore IL3000

            if (location.Length > 0 && System.IO.File.Exists(location))
            {
                using var pe = new System.Reflection.PortableExecutable.PEReader(System.IO.File.OpenRead(location));

                foreach (System.Reflection.PortableExecutable.DebugDirectoryEntry entry in pe.ReadDebugDirectory())
                {
                    if (entry.Type == System.Reflection.PortableExecutable.DebugDirectoryEntryType.EmbeddedPortablePdb)
                        return pe.ReadEmbeddedPortablePdbDebugDirectoryData(entry);

                    if (entry.Type == System.Reflection.PortableExecutable.DebugDirectoryEntryType.CodeView)
                        id = pe.ReadCodeViewDebugDirectoryData(entry).Guid;
                }

                if (pe.TryOpenAssociatedPortablePdb(location, path => System.IO.File.Exists(path) ? System.IO.File.OpenRead(path) : null, out System.Reflection.Metadata.MetadataReaderProvider? associated, out _))
                    return associated;
            }

            string? name = assembly.GetName().Name;

            if (name is not null)
            {
                string beside = System.IO.Path.Combine(AppContext.BaseDirectory, name + ".pdb");

                if (System.IO.File.Exists(beside))
                {
                    var symbols = System.Reflection.Metadata.MetadataReaderProvider.FromPortablePdbStream(System.IO.File.OpenRead(beside));

                    if (id is null || symbols.GetMetadataReader().DebugMetadataHeader is { } header &&
                        new System.Reflection.Metadata.BlobContentId(header.Id).Guid == id)
                    {
                        return symbols;
                    }

                    symbols.Dispose();
                }
            }
        }
        catch (Exception)
        {
            // No readable PDB: the derived fallback names the literal.
        }

        return null;
    }

    // Spells the receiver qualifier of a converted Go method frame, or null when the frame is not a
    // method. Measured against a Go control on this box: a pointer receiver renders
    // `main.(*T).ptrmethod`, a value receiver `main.T.method`, and a generic receiver
    // `main.G[...].gmethod` — Go prints the LITERAL `[...]`, never the instantiated argument.
    //
    // Observable, not cosmetic, for the same reason the path separator is: runtime/debug's own
    // TestStack greps a rendered traceback for `runtime/debug_test.(*T).ptrmethod`, and the flat
    // form answers `runtime/debug_test.ptrmethod`.
    //
    // A converted Go method is a C# EXTENSION method on the package class whose FIRST parameter is
    // the receiver — `this ref T` for a pointer receiver (the [GoRecv] form), `this T` for a value
    // one, and RecvGenerator's boxed `this ж<T>` overload for the pointer form reached through a
    // pointer value. That `this` is the whole discriminator: a package-level Go func is a plain
    // static method and keeps its bare `<pkg>.<name>`, exactly as Go renders one.
    private static string? goReceiverName(System.Reflection.MethodBase method)
    {
        if (!method.IsDefined(typeof(System.Runtime.CompilerServices.ExtensionAttribute), inherit: false) && !isGlyphMethodBody(method))
            return null;

        System.Reflection.ParameterInfo[] parameters = method.GetParameters();

        if (parameters.Length == 0)
            return null;

        Type receiver = parameters[0].ParameterType;
        bool pointer = false;

        if (receiver.IsByRef)
        {
            // `this ref T` — Go's pointer receiver, lowered to a by-reference parameter.
            pointer = true;
            receiver = receiver.GetElementType() ?? receiver;
        }
        else if (pointerReferent(receiver) is Type referent)
        {
            // `this ж<T>` — the same Go pointer receiver reached through a heap box. IPointer<T>
            // rather than ж<T> itself so a generated named-pointer wrapper answers the same way.
            pointer = true;
            receiver = referent;
        }

        string name = goTypeName(receiver);

        return pointer ? $"(*{name})" : name;
    }

    // A converted type's Go name as a frame spells it: without the converter's Δ rename marker, and a generic
    // type's CLR arity, after a backtick (G`1), as Go's G[...].
    private static string goTypeName(Type type)
    {
        int arity = type.Name.IndexOf('`');

        return arity < 0 ? GoNameAttribute.GoNameOf(type) : GoNameAttribute.GoNameOf(type, type.Name[..arity]) + "[...]";
    }

    // The T of an IPointer<T>, or null when the type is not a pointer box.
    private static Type? pointerReferent(Type type)
    {
        if (!type.IsGenericType)
            return null;

        foreach (Type contract in type.GetInterfaces())
        {
            if (contract.IsGenericType && contract.GetGenericTypeDefinition() == typeof(IPointer<>))
                return contract.GetGenericArguments()[0];
        }

        return null;
    }

    // Spells a frame's source path the way Go spells one. Go records source paths with FORWARD
    // slashes on every platform — on Windows `runtime.Caller` answers
    // `C:/Program Files/Go/src/runtime/proc.go`, never the host's native separator — while the
    // CLR hands back whatever the PDB holds, which on Windows is backslash-separated. The
    // difference is observable, not cosmetic: a Go program can read the string, and Go's own
    // suites match patterns against it (`flag`'s TestDefineAfterSet asserts
    // `.*/flag_test.go:.*`), so reporting the host separator diverges from Go on a value the
    // program under test inspects. Converted `path/filepath` accepts either separator on
    // Windows, exactly as Go's does, so normalizing costs no consumer anything.
    private static string goSourcePath(string? file)
    {
        return string.IsNullOrEmpty(file) ? string.Empty : file.Replace('\\', '/');
    }

    // ---------------------------------------------------------------------------------------------
    // The POSITION MAP: a frame's GO position, when the conversion recorded one.
    //
    // The converter emits one [assembly: GoPositionMap] record per converted file, carrying that
    // file's Go identity AND its C#-line to Go-line table. Both halves come from the one record,
    // which is what makes the pair INDIVISIBLE (coordinator ruling, 2026-08-21): a Go file paired
    // with a C# line is a position in NEITHER tree, so a frame either has a record and reports a Go
    // position that exists, or has none and reports the honest converted .cs position it always did.
    // Nothing here composes a file from one source and a line from another.
    //
    // A frame with no record is not a failure and not a gap to be filled in: golib, the BCL and the
    // hand-owned test host are not converted Go code, and a whole-file hand-own is C# that was
    // WRITTEN rather than converted, so no line of it corresponds to a line of Go. Each keeps its
    // .cs position for exactly the reason goFrameName keeps its .NET name for them.
    // ---------------------------------------------------------------------------------------------

    private static readonly object s_positionMapLock = new();
    private static readonly Dictionary<System.Reflection.Assembly, Dictionary<string, GoPositionMapRecord>> s_positionMaps = new();

    // goFramePosition spells one frame's source position: the Go one the conversion recorded, or the
    // converted C# one when it recorded none. The single funnel both consumers read, so a traceback
    // and a runtime.Caller on the same frame can never disagree about where it is.
    //
    // THE ONE READER. The C# position is read at the frame's IL offset through methodSourcePosition --
    // this file's portable-PDB reader -- and never from the StackFrame's own file info, so no stack
    // capture here asks the CLR to symbolize (every `new StackTrace` in this file and in golib passes
    // fNeedFileInfo: false). The CLR resolves file info for EVERY frame at capture, opening each
    // assembly's PDB, which made runtime.Callers a symbolization where Go's is a pc capture; see
    // CallerFrameRecord. The lookup is the CLR's own (the last non-hidden sequence point at or before
    // the offset); a frame with no IL offset has no position, as it had none there.
    private static (string file, int line) goFramePosition(System.Reflection.MethodBase method, StackFrame frame) =>
        goILPosition(method, frame.GetILOffset());

    // The IL offset of the call a frame stopped at is the first call at or after the offset the CLR reports. The
    // CLR can report an earlier offset, the last point before the call where the evaluation stack was empty: in
    // `ᐸꟷ(c);` that is the `ldloc c` the C# compiler leaves in the PREVIOUS statement's sequence point, so the
    // frame read the line above its call. Only for a frame known to be at a call: a faulting frame is not at one.
    private static int goCallOffset(System.Reflection.MethodBase method, int ilOffset)
    {
        if (ilOffset < 0 || callSiteOffsets(method) is not { Length: > 0 } calls)
            return ilOffset;

        int index = Array.BinarySearch(calls, ilOffset);

        if (index >= 0)
            return ilOffset;

        index = ~index;

        return index < calls.Length ? calls[index] : ilOffset;
    }

    private static (string file, int line) goILPosition(System.Reflection.MethodBase method, int ilOffset)
    {
        (string? csFile, int csLine) = ilOffset >= 0 ? methodSourcePosition(method, ilOffset) : (null, 0);

        return goSourcePosition(method, csFile, csLine, goCallLineDelta(method, csFile, csLine, ilOffset));
    }

    // THE CALL'S OWN LINE inside a multi-line statement. Go answers a caller's line with the line of the
    // call's own `(`; a frame inside a C# statement reports the statement's sequence point, so the map
    // alone answers the statement's first line for every call in it. The record's per-call table
    // (GoPositionMapAttribute.Calls) names, for a statement with calls on later lines, each such call by
    // its callee, its ordinal among the statement's calls to that name and their total, in evaluation
    // order. Here the frame's call (the instruction at ilOffset) is named by its target, and the
    // statement's same-name calls are counted in its IL, from the statement's sequence point to the next
    // one: the call's ordinal is its place among them. Only an entry whose ordinal AND total match
    // answers, so a statement the emission split or hoisted, whose IL counts differently, keeps its
    // statement line rather than naming another call's. 0 whenever anything is missing: no record, no
    // entry for the statement, an offset that is not a call, no IL (Native AOT).
    private static int goCallLineDelta(System.Reflection.MethodBase method, string? csFile, int csLine, int ilOffset)
    {
        if (ilOffset < 0 || csLine <= 0)
            return 0;

        string csPath = goSourcePath(csFile);

        if (csPath.Length == 0 || goPositionMapRecord(method, csPath) is not { } record || !record.HasCallsAt(csLine))
            return 0;

        if (callSiteOffsets(method) is not { } calls || Array.BinarySearch(calls, ilOffset) < 0)
            return 0;

        if (sequencePointOffsets(method) is not { Length: > 0 } statements || callTarget(method, ilOffset) is not { } target)
            return 0;

        int index = Array.BinarySearch(statements, ilOffset);

        if (index < 0)
            index = ~index - 1;

        if (index < 0)
            return 0;

        int start = statements[index];
        int end = index + 1 < statements.Length ? statements[index + 1] : int.MaxValue;
        string name = goCalleeName(interceptedMethod(target));
        int ordinal = 0, total = 0;

        foreach (int call in calls)
        {
            if (call < start || call >= end || callTarget(method, call) is not { } other || goCalleeName(interceptedMethod(other)) != name)
                continue;

            total++;

            if (call <= ilOffset)
                ordinal++;
        }

        return record.CallLineDelta(csLine, name, ordinal, total) ?? 0;
    }

    // The method a go2cs-gen literal interceptor stands in for, or target itself for any other method. Where a call passes a
    // literal to an `any` parameter (`entry("one", 1)`), the C# compiler calls LiteralInterceptorGenerator's method in its
    // place, `ˢI0`, which hands the call on as the last thing it does: `return main_package.entry(d, vʗp);`.
    private static System.Reflection.MethodBase interceptedMethod(System.Reflection.MethodBase target) =>
        target.Name.StartsWith("ˢI", StringComparison.Ordinal) && target.DeclaringType is { Namespace: "go2cs.Interceptors" } &&
        callSiteOffsets(target) is { Length: > 0 } calls && callTarget(target, calls[^1]) is { } intercepted ? intercepted : target;

    // The Go name a call target is recorded under: its method name less the converter's `@` keyword
    // escape (never in metadata) and `Δ` collision or reserved-word prefix. A function or method the Go
    // source names with a leading `Δ` carries that name in a [GoName] stamp, which is read instead.
    private static string goCalleeName(System.Reflection.MethodBase target) =>
        target.Name.StartsWith('Δ') && target.GetCustomAttributes(typeof(GoNameAttribute), inherit: false) is [GoNameAttribute stamp]
            ? stamp.Name
            : target.Name.TrimStart('Δ');

    // The mapping itself, from a C# position however it was read: a live frame's file info, or a PDB
    // sequence point read at print time (goCreatorPosition). callDelta is the place of the frame's call in its statement
    // (goCallLineDelta).
    private static (string file, int line) goSourcePosition(System.Reflection.MethodBase method, string? csFile, int csLine, int callDelta = 0)
    {
        string csPath = goSourcePath(csFile);

        if (csPath.Length == 0)
            return (csPath, csLine);

        GoPositionMapRecord? record = goPositionMapRecord(method, csPath);

        if (record is null)
            return isGeneratedFile(csPath) ? ("<autogenerated>", 1) : (csPath, csLine);

        int goLine = record.GoLineFor(csLine);

        // Below the file's first mapped construct there is no Go line to name, and half a position
        // is the one answer this design does not give.
        if (goLine <= 0)
            return (csPath, csLine);

        return record.ReportedPosition(csPath, goLine + callDelta);
    }

    // A file no Go source stands behind: go2cs-gen's output, and the converter's package_init.cs and package_info.cs.
    // Go answers `<autogenerated>:1` for a function its compiler makes, and the path would be one on the machine that
    // built the program.
    private static bool isGeneratedFile(string csPath) =>
        csPath.EndsWith(".g.cs", StringComparison.Ordinal) ||
        csPath.EndsWith("/package_init.cs", StringComparison.Ordinal) ||
        csPath.EndsWith("/package_info.cs", StringComparison.Ordinal);

    // goPositionMapRecord finds the record describing the file a frame's PDB names, reading the
    // frame's own assembly once and caching the result. Only a program that actually inspects frames
    // ever pays for this, and it pays once per assembly.
    private static GoPositionMapRecord? goPositionMapRecord(System.Reflection.MethodBase method, string csPath)
    {
        System.Reflection.Assembly? assembly = method.DeclaringType?.Assembly ?? method.Module.Assembly;

        if (assembly is null)
            return null;

        Dictionary<string, GoPositionMapRecord>? records;

        lock (s_positionMapLock)
        {
            if (!s_positionMaps.TryGetValue(assembly, out records))
            {
                records = readGoPositionMaps(assembly);
                s_positionMaps[assembly] = records;
            }
        }

        int separator = csPath.LastIndexOf('/');
        string csFile = separator < 0 ? csPath : csPath[(separator + 1)..];

        return records.TryGetValue(csFile, out GoPositionMapRecord? record) ? record : null;
    }

    // readGoPositionMaps materializes one assembly's records, keyed by the emitted file name the PDB
    // will report. Reflection failure is answered with an empty map rather than an exception: a
    // traceback is diagnostic output, and it must not be the thing that takes a program down.
    private static Dictionary<string, GoPositionMapRecord> readGoPositionMaps(System.Reflection.Assembly assembly)
    {
        Dictionary<string, GoPositionMapRecord> records = new(StringComparer.OrdinalIgnoreCase);

        try
        {
            foreach (object attribute in assembly.GetCustomAttributes(typeof(GoPositionMapAttribute), false))
            {
                if (attribute is GoPositionMapAttribute map && map.CsFile.Length > 0)
                    records[map.CsFile] = new GoPositionMapRecord(map.GoFile, map.Table, map.FuncLits, map.MethodValues, map.Calls, map.Thunks, map.Closures, map.LineComments, map.RangeBodies);
            }
        }
        catch (Exception)
        {
            // An assembly whose attributes cannot be read simply has no Go positions.
        }

        return records;
    }

    // resolveRecordedGoFile roots a recorded Go source identity (see GoPositionMapRecord.ResolveGoFile):
    // a bare file name against the C# file's directory, a module form against the link-time module cache
    // when there is one, a GOROOT-relative form against linkRoot's src directory when there is a link-time
    // root, a main-module form as its -trimpath string, an absolute path verbatim.
    private static string resolveRecordedGoFile(string goFile, string csPath, string linkRoot) =>
        resolveRecordedGoFile(goFile, csPath, linkRoot, s_linkTimeModuleCache);

    private static string resolveRecordedGoFile(string goFile, string csPath, string linkRoot, string linkModuleCache)
    {
        if (goFile.Length == 0 || GoPositionMapRecord.isRootedGoPath(goFile))
            return goFile;

        // <module>@/<file>: a -recurse MAIN-module source, recorded with an EMPTY version so the converted output
        // names no directory of the converting machine. It is reported as `go build -trimpath` bakes it,
        // <module>/<file>: never rooted, since it lives in neither GOROOT nor the module cache.
        if (goFile.IndexOf("@/", StringComparison.Ordinal) is > 0 and var marker)
            return string.Concat(goFile.AsSpan(0, marker), goFile.AsSpan(marker + 1));

        // <module>@<version>/<file>: a module-cache source in cmd/go's -trimpath form. No standard-library
        // path holds an '@', so the form is never confused with the GOROOT-relative one.
        if (goFile.IndexOf('@') is > 0 and var at && goFile.IndexOf('/', at) is > 0 and var slash)
        {
            string cache = linkModuleCache.Replace('\\', '/').TrimEnd('/');

            return cache.Length == 0 ? goFile :
                string.Concat(cache, "/", escapeModuleCachePath(goFile.AsSpan(0, slash)), goFile.AsSpan(slash));
        }

        if (goFile.IndexOf('/') < 0)
        {
            int separator = csPath.LastIndexOf('/');
            return separator > 0 ? string.Concat(csPath.AsSpan(0, separator + 1), goFile) : goFile;
        }

        string root = linkRoot.Replace('\\', '/').TrimEnd('/');
        return root.Length > 0 ? string.Concat(root, "/src/", goFile) : goFile;
    }

    /// <summary>
    /// GolibTests' probe (CallerFrameTestVariantNamingTests): how a recorded Go source identity is
    /// rooted for a frame of <paramref name="csPath"/> under the link-time root <paramref name="linkRoot"/>.
    /// </summary>
    public static string GoResolveRecordedFileProbe(string goFile, string csPath, string linkRoot) =>
        resolveRecordedGoFile(goFile, csPath, linkRoot);

    /// <summary>
    /// GolibTests' probe: as above, with the link-time module cache <paramref name="linkModuleCache"/> a module record roots against.
    /// </summary>
    public static string GoResolveRecordedFileProbe(string goFile, string csPath, string linkRoot, string linkModuleCache) =>
        resolveRecordedGoFile(goFile, csPath, linkRoot, linkModuleCache);

    // The link-time module cache a module record roots against: the -tests pipeline hands the host the
    // cache `go test` built from (GoDefaultModuleCacheVariable, read by goenvs_impl.cs's initializer), as
    // it hands the link-time GOROOT. Empty for a converted program run outside the pipeline, which then
    // answers the recorded -trimpath form, as a Go binary built with -trimpath does.
    private static string s_linkTimeModuleCache = "";

    // escapeModuleCachePath spells <module>@<version> as the module cache stores it: each upper-case
    // letter as '!' and its lower case (golang.org/x/mod/module's EscapePath and EscapeVersion).
    private static string escapeModuleCachePath(ReadOnlySpan<char> moduleAtVersion)
    {
        System.Text.StringBuilder escaped = new(moduleAtVersion.Length + 8);

        foreach (char c in moduleAtVersion)
        {
            if (c is >= 'A' and <= 'Z')
                escaped.Append('!').Append((char)(c + ('a' - 'A')));
            else
                escaped.Append(c);
        }

        return escaped.ToString();
    }

    // THE MODULE UNDER TEST'S STAGED COPY. A -recurse module's records resolve, under the link-time module
    // cache, to the absolute Go source the converter read, the module-cache file. `go test` runs the package IN that directory, so a Go test's
    // working directory and its Caller's directory agree. The test host runs it in a staged COPY of the
    // module instead (testing's TestHost, PackageAncestry.TryStageModule), so the host registers
    // module root -> copy here, and a frame of the module under test names the file its test's working
    // directory holds: logrus's TestNestedLoggingReportsCorrectCaller compares the two strings.
    //
    // Only the test host registers one, so a converted PROGRAM's frames are unchanged. A dependency
    // module sits under its own root and is unchanged, as Go names it in the cache too. A record resolved
    // BEFORE registration keeps the cache path, because the resolution is cached per record
    // (GoPositionMapRecord.ResolveGoFile) and per call site; measured 2026-10-06, no banked module row
    // and none of ten other module versions reads a caller path or the working directory at init.
    //
    // Both ends are held forward-slashed with no trailing separator, the form every recorded path has.
    // The entry is immutable and the property answers a value tuple, so a caller that saves the previous
    // value and restores it holds a copy, never a reference to state a later run replaces.
    private sealed record ModuleSourceRemapEntry(string From, string To);

    private static ModuleSourceRemapEntry? s_moduleSourceRemap;

    /// <summary>
    /// The module root whose recorded frames are answered under a staged copy, and that copy, or null
    /// for none (every process that is not a test host). Set by testing's TestHost after it stages a
    /// module, and restored when its run ends.
    /// </summary>
    public static (string From, string To)? GoModuleSourceRemap
    {
        get => Volatile.Read(ref s_moduleSourceRemap) is { } entry ? (entry.From, entry.To) : null;
        set => Volatile.Write(ref s_moduleSourceRemap, normalizeModuleSourceRemap(value));
    }

    private static ModuleSourceRemapEntry? normalizeModuleSourceRemap((string From, string To)? remap)
    {
        if (remap is not { } pair || string.IsNullOrWhiteSpace(pair.From) || string.IsNullOrWhiteSpace(pair.To))
            return null;

        string from = pair.From.Replace('\\', '/').TrimEnd('/');
        string to = pair.To.Replace('\\', '/').TrimEnd('/');

        return from.Length == 0 || to.Length == 0 ? null : new ModuleSourceRemapEntry(from, to);
    }

    // remapModuleSource answers a resolved Go file under the staged copy when it lies under the module
    // root, at a path boundary; every other file as it is. Case-insensitively on Windows, where one
    // directory is legitimately spelled several ways (the converter's sameDirectory).
    private static string remapModuleSource(string goFile, (string From, string To)? remap)
    {
        if (remap is not { } pair || goFile.Length <= pair.From.Length || goFile[pair.From.Length] != '/')
            return goFile;

        StringComparison comparison = OperatingSystem.IsWindows() ? StringComparison.OrdinalIgnoreCase : StringComparison.Ordinal;

        return goFile.StartsWith(pair.From, comparison) ? string.Concat(pair.To, goFile.AsSpan(pair.From.Length)) : goFile;
    }

    /// <summary>
    /// GolibTests' probe (ModuleSourceRemapTests): how a resolved Go file is answered under the remap
    /// <paramref name="moduleRoot"/> -> <paramref name="stagedRoot"/>, without touching the process's own.
    /// </summary>
    public static string GoRemapModuleSourceProbe(string goFile, string moduleRoot, string stagedRoot) =>
        remapModuleSource(goFile, normalizeModuleSourceRemap((moduleRoot, stagedRoot)) is { } entry ? (entry.From, entry.To) : null);

    // One converted file's recorded position map.
    private sealed class GoPositionMapRecord(string goFile, string table, string funcLits = "", string methodValues = "", string calls = "", string thunks = "",
        string closures = "", string lineComments = "", string rangeBodies = "")
    {
        // HasRangeBodies is false for a record without kept loop bodies, so a frame of such a file is never read for one.
        public bool HasRangeBodies => rangeBodies.Length > 0;

        // KeptRangeBodyFor answers the Go name of the innermost kept loop body of `holder`'s method whose lines contain
        // goLine, or null (GoPositionMapAttribute.RangeBodies). A malformed entry is passed over.
        public string? KeptRangeBodyFor(int goLine, string holder)
        {
            string? best = null;
            int bestStart = 0;

            foreach (string entry in rangeBodies.Split(';', StringSplitOptions.RemoveEmptyEntries))
            {
                string[] parts = entry.Split(':');
                int dash = parts[0].IndexOf('-');

                if (parts.Length < 2 || dash <= 0 || !int.TryParse(parts[0].AsSpan(0, dash), out int start) ||
                    !int.TryParse(parts[0].AsSpan(dash + 1), out int end) || goLine < start || goLine > end ||
                    start < bestStart || (parts.Length > 2 ? parts[2] : "") != holder)
                {
                    continue;
                }

                best = parts[1];
                bestStart = start;
            }

            return best;
        }

        private Dictionary<int, string[]>? m_methodValues;

        private HashSet<(int line, int column)>? m_thunks;

        private HashSet<(int line, int column)>? m_closures;

        // HasThunks is false for a record without a thunk list, so a lambda of such a file is never read for one.
        public bool HasThunks => thunks.Length > 0;

        // HasClosures is false for a record without a deferred-closure list, so a lambda of such a file is never read for one.
        public bool HasClosures => closures.Length > 0;

        // IsThunkSite answers whether a lambda whose first sequence point is (line, column) is a go/defer thunk
        // (GoPositionMapAttribute.Thunks). A malformed entry drops the whole list: every lambda of the file then
        // stays a frame, today's answer, rather than one being elided that Go shows.
        public bool IsThunkSite(int line, int column) => (m_thunks ??= decodeSites(thunks)).Contains((line, column));

        // IsDeferredClosureSite answers whether a lambda whose first sequence point is (line, column) is a Go func literal
        // handed straight to defer (GoPositionMapAttribute.Closures). A malformed entry drops the whole list: every
        // panic such a closure raises then keeps the refusal, today's answer, rather than one splicing a frame Go does
        // not show.
        public bool IsDeferredClosureSite(int line, int column) => (m_closures ??= decodeSites(closures)).Contains((line, column));

        // A `<csLine>:<column>` list, comma-joined; empty when any entry is malformed.
        private static HashSet<(int line, int column)> decodeSites(string encoded)
        {
            HashSet<(int, int)> decoded = [];

            foreach (string entry in encoded.Split(',', StringSplitOptions.RemoveEmptyEntries))
            {
                int colon = entry.IndexOf(':');

                if (colon <= 0 || !int.TryParse(entry.AsSpan(0, colon), out int site) || site <= 0 ||
                    !int.TryParse(entry.AsSpan(colon + 1), out int at) || at <= 0)
                {
                    decoded.Clear();
                    break;
                }

                decoded.Add((site, at));
            }

            return decoded;
        }

        // One later-line call of a statement (GoPositionMapAttribute.Calls).
        private readonly record struct CallLine(string Name, int Ordinal, int Total, int Delta);

        private Dictionary<int, CallLine[]>? m_calls;

        // HasCalls is false for a record without a per-call table, so every frame of such a file pays
        // nothing beyond this test.
        public bool HasCalls => calls.Length > 0;

        // CallLineDelta answers the Go line, less the statement's, of the call recorded for the statement
        // whose sequence point starts on csLine (statementLine) under the callee `name` at `ordinal` of `total` same-name
        // calls, or null when no entry matches (a statement without later-line calls, a call on the
        // statement's own line, a count the IL disagrees with). A malformed entry drops the whole table:
        // the frame then keeps its statement's line, today's answer, rather than a plausible-but-wrong one.
        public int? CallLineDelta(int csLine, string name, int ordinal, int total)
        {
            if (!decodedCalls().TryGetValue(statementLine(csLine), out CallLine[]? recorded))
                return null;

            foreach (CallLine call in recorded)
            {
                if (call.Ordinal == ordinal && call.Total == total && call.Name == name)
                    return call.Delta;
            }

            return null;
        }

        // HasCallsAt answers whether the statement whose sequence point starts on csLine has a recorded
        // later-line call, so a frame anywhere else never reads its IL for one.
        public bool HasCallsAt(int csLine) => HasCalls && decodedCalls().ContainsKey(statementLine(csLine));

        // The line the Go statement emitted around csLine is mapped at, which keys its calls. It is csLine itself, or
        // a line above it where the emission puts a declaration ahead of the statement: a func literal's captured
        // variable (`var pʗ1 = p;`) takes the statement's map entry, and the statement itself stands below it. Each
        // of the two C# statements counts its own calls, and a count short of the Go statement's total matches
        // no entry, so a call that moved ahead of the statement does not take another's line.
        private int statementLine(int csLine)
        {
            int index = mappedIndex(csLine);
            return index < 0 ? csLine : m_csLines![index];
        }

        private Dictionary<int, CallLine[]> decodedCalls()
        {
            if (m_calls is null)
            {
                Dictionary<int, CallLine[]> decoded = new();

                foreach (string group in calls.Split(';', StringSplitOptions.RemoveEmptyEntries))
                {
                    int equals = group.IndexOf('=');

                    if (equals <= 0 || !int.TryParse(group.AsSpan(0, equals), out int line) || line <= 0)
                    {
                        decoded.Clear();
                        break;
                    }

                    List<CallLine> entries = [];

                    foreach (string entry in group[(equals + 1)..].Split(','))
                    {
                        string[] parts = entry.Split('/');

                        if (parts.Length != 4 || parts[0].Length == 0 ||
                            !int.TryParse(parts[1], out int entryOrdinal) || !int.TryParse(parts[2], out int entryTotal) ||
                            !int.TryParse(parts[3], out int delta) || entryOrdinal <= 0 || entryTotal < entryOrdinal)
                        {
                            entries.Clear();
                            break;
                        }

                        entries.Add(new CallLine(parts[0], entryOrdinal, entryTotal, delta));
                    }

                    if (entries.Count == 0)
                    {
                        decoded.Clear();
                        break;
                    }

                    decoded[line] = entries.ToArray();
                }

                Interlocked.CompareExchange(ref m_calls, decoded, null);
            }

            return m_calls;
        }

        // MethodValuesFor answers the `pkg.Recv.Method` names of the value-receiver method values taken on
        // goLine (GoPositionMapAttribute.MethodValues), or null when none is recorded there. A malformed
        // entry drops the whole map, as a malformed literal map does: the frame then keeps its literal
        // name rather than a plausible-but-wrong method-value one.
        public string[]? MethodValuesFor(int goLine)
        {
            if (m_methodValues is null)
            {
                Dictionary<int, List<string>> decoded = new();

                foreach (string entry in methodValues.Split(';', StringSplitOptions.RemoveEmptyEntries))
                {
                    int equals = entry.IndexOf('=');

                    if (equals <= 0 || equals == entry.Length - 1 || !int.TryParse(entry.AsSpan(0, equals), out int line) || line <= 0)
                    {
                        decoded.Clear();
                        break;
                    }

                    if (!decoded.TryGetValue(line, out List<string>? names))
                        decoded[line] = names = new();

                    names.Add(entry[(equals + 1)..]);
                }

                Dictionary<int, string[]> table = new();

                foreach ((int line, List<string> names) in decoded)
                    table[line] = names.ToArray();

                Interlocked.CompareExchange(ref m_methodValues, table, null);
            }

            return m_methodValues.TryGetValue(goLine, out string[]? found) ? found : null;
        }

        private int[]? m_csLines;
        private int[]? m_goLines;
        private int[]? m_litStarts;
        private int[]? m_litEnds;
        private string[]? m_litSuffixes;
        private string? m_resolvedGoFile;

        // ResolveGoFile spells the recorded identity as the absolute path Go answers, without a
        // machine-specific path having been baked into a committed artifact. Each recorded form is
        // rooted at run time:
        //   - a bare file name, which the converter writes when the Go source sits BESIDE the C# it
        //     emitted, against the C# file's own compile-time directory;
        //   - the GOROOT-relative form of a standard-library source (`runtime/extern.go`, always
        //     carrying a separator), against the LINK-TIME root's src directory, defaultGOROOT, which
        //     the -tests pipeline hands the host (goenvs_impl.cs): default `go test` and `go build`
        //     bake that absolute path, so runtime.Caller, Frame.File and the traceback answer it too,
        //     and a program that opens its own source through them (the re-exec child of
        //     TestTracebackSystem) finds the file. Never the ambient GOROOT: Go's frames do not move
        //     with it (runtime/debug's TestStack runs its child with `GOROOT=` and expects the same
        //     frames), and it can name another Go install whose files do not match the recorded lines.
        //     With no link-time root, the recorded form is answered as recorded, which is Go's
        //     -trimpath form;
        //   - the -trimpath form of a module-cache source (`github.com/x/y@v1.2.3/z.go`), against the
        //     link-time module cache the -tests pipeline hands the host, with the cache's case escaping
        //     re-applied: the absolute path `go test` prints. With none, the recorded form, as -trimpath;
        //   - an already-absolute path, verbatim.
        // A file of the module under test is then answered under its staged copy when the test host
        // has registered one (GoModuleSourceRemap).
        public string ResolveGoFile(string csPath)
        {
            return m_resolvedGoFile ??= remapModuleSource(resolveRecordedGoFile(goFile, csPath, defaultGOROOT.ToString()), GoModuleSourceRemap);
        }

        // One stretch of the Go file between two line comments (GoPositionMapAttribute.LineComments).
        private readonly record struct LineCommentSpan(int RecordLine, int File, int GoLine);

        private (LineCommentSpan[] Spans, string[] Files)? m_lineComments;

        // ReportedPosition answers the file and the line Go reports for a line of this record. They are the record's file and
        // that line itself, except in a file whose line comments name a file or go back.
        public (string file, int line) ReportedPosition(string csPath, int recordLine)
        {
            if (lineComments.Length == 0)
                return (ResolveGoFile(csPath), recordLine);

            (LineCommentSpan[] spans, string[] files) = m_lineComments ??= decodeLineComments();
            int index = Array.FindLastIndex(spans, span => span.RecordLine <= recordLine);

            // Without its list the record's line is no line of any file.
            if (index < 0)
                return (ResolveGoFile(csPath), 0);

            LineCommentSpan found = spans[index];
            string file = found.File == 0 ? ResolveGoFile(csPath) : files[found.File].Length == 0 ? "??" : files[found.File];

            return (file, found.GoLine + recordLine - found.RecordLine);
        }

        // The spans, empty when an entry is malformed, and the files by their number (0 is unused).
        private (LineCommentSpan[], string[]) decodeLineComments()
        {
            string[] lines = lineComments.Split('\n');
            List<LineCommentSpan> spans = [];

            foreach (string entry in lines[0].Split(','))
            {
                int equals = entry.IndexOf('='), colon = entry.IndexOf(':');

                if (equals <= 0 || colon <= equals || !int.TryParse(entry.AsSpan(0, equals), out int recordLine) ||
                    !int.TryParse(entry.AsSpan(equals + 1, colon - equals - 1), out int file) || file < 0 || file >= lines.Length ||
                    !int.TryParse(entry.AsSpan(colon + 1), out int goLine))
                {
                    return ([], lines);
                }

                spans.Add(new LineCommentSpan(recordLine, file, goLine));
            }

            return (spans.ToArray(), lines);
        }

        // GoLineFor answers the Go line the given emitted C# line was converted for — a PREDECESSOR
        // search, so a line inside a multi-line emission answers the Go statement it was emitted for,
        // which is the same model Go's own pclntab uses. A line above the file's first mapped
        // construct has no Go line and answers 0.
        public int GoLineFor(int csLine)
        {
            int index = mappedIndex(csLine);
            return index < 0 ? 0 : m_goLines![index];
        }

        // The index of the last mapped line at or above csLine, or -1.
        private int mappedIndex(int csLine)
        {
            decode();

            int[] csLines = m_csLines!;

            if (csLines.Length == 0 || csLine < csLines[0])
                return -1;

            int low = 0;
            int high = csLines.Length - 1;

            while (low < high)
            {
                int middle = (low + high + 1) / 2;

                if (csLines[middle] <= csLine)
                    low = middle;
                else
                    high = middle - 1;
            }

            return low;
        }

        // decode reads the delta stream described by GoPositionMapAttribute. A byte with its high bit
        // set packs one record; a 0x00 byte introduces the varint form; no other value below 0x80 is
        // ever emitted, so anything else means the stream is corrupt and the rest of it is dropped
        // rather than mis-read into plausible line numbers.
        private void decode()
        {
            if (m_csLines is not null)
                return;

            List<int> csLines = new();
            List<int> goLines = new();

            try
            {
                byte[] buffer = Convert.FromBase64String(table);
                int index = 0;
                int csLine = 0;
                int goLine = 0;

                while (index < buffer.Length)
                {
                    byte marker = buffer[index++];
                    ulong advance;
                    ulong zigzag;

                    if ((marker & 0x80) != 0)
                    {
                        advance = (ulong)((marker >> 4) & 0x07);
                        zigzag = (ulong)(marker & 0x0F);
                    }
                    else if (marker == 0x00)
                    {
                        advance = readVarint(buffer, ref index);
                        zigzag = readVarint(buffer, ref index);
                    }
                    else
                    {
                        break;
                    }

                    csLine += (int)advance + 1;
                    goLine += (int)((long)(zigzag >> 1) ^ -(long)(zigzag & 1));

                    csLines.Add(csLine);
                    goLines.Add(goLine);
                }
            }
            catch (Exception)
            {
                // A table that will not decode leaves the file unmapped — its frames report the .cs
                // position, exactly as an unrecorded file does.
                csLines.Clear();
                goLines.Clear();
            }

            m_goLines = goLines.ToArray();
            m_csLines = csLines.ToArray();
        }

        private static ulong readVarint(byte[] buffer, ref int index)
        {
            ulong value = 0;
            int shift = 0;

            while (index < buffer.Length)
            {
                byte current = buffer[index++];
                value |= (ulong)(current & 0x7F) << shift;

                if ((current & 0x80) == 0)
                    return value;

                shift += 7;
            }

            return value;
        }

        // FuncLiteralFor answers the recorded counter suffix (`1`, `2.1`) of the function literal
        // whose Go source span contains goLine — the INNERMOST such span, so a frame in a nested
        // literal answers the nested literal's name — or null when no recorded span contains it.
        // Innermost is the largest start line among the containing spans (spans nest lexically),
        // with the smaller end winning a shared start; a full tie keeps the first recorded entry.
        // entryGoLine (the frame's method's first statement, 0 for none) narrows the spans first.
        public string? FuncLiteralFor(int goLine, int entryGoLine = 0)
        {
            int best = innermostFuncLiteral(goLine, entryGoLine);

            return best < 0 ? null : m_litSuffixes![best];
        }

        // StatementGoSpan answers the Go lines [start, end) of the statement the given C# line was
        // emitted for: start is GoLineFor's answer, end the next mapped Go line beyond it (int.MaxValue
        // for the file's last statement). A multi-line Go statement -- a table of composite literals --
        // is ONE entry in the line table, so everything written inside it answers its first line.
        public (int Start, int End) StatementGoSpan(int csLine)
        {
            decode();

            int[] csLines = m_csLines!;
            int[] goLines = m_goLines!;
            int start = GoLineFor(csLine);

            if (start <= 0)
                return (0, 0);

            int index = Array.FindLastIndex(csLines, line => line <= csLine);

            for (int next = index + 1; next < goLines.Length; next++)
            {
                if (goLines[next] > start)
                    return (start, goLines[next]);
            }

            return (start, int.MaxValue);
        }

        // StatementItems answers the function literals (their recorded suffix) and value-receiver method
        // values (their recorded name) that START on a Go line in [start, end), in Go line order, or null
        // when two of them share a line (their order is not recoverable from lines alone) or a map is
        // malformed. A nested literal (`2.1`) is not an item of the statement: it belongs to its enclosing
        // literal.
        public List<(int Line, string? Suffix, string? MethodValue)>? StatementItems(int start, int end)
        {
            decodeFuncLits();
            _ = MethodValuesFor(0);

            List<(int Line, string? Suffix, string? MethodValue)> items = [];

            for (int i = 0; i < m_litStarts!.Length; i++)
            {
                if (m_litStarts[i] >= start && m_litStarts[i] < end && !m_litSuffixes![i].Contains('.'))
                    items.Add((m_litStarts[i], m_litSuffixes[i], null));
            }

            foreach ((int line, string[] names) in m_methodValues!)
            {
                if (line < start || line >= end)
                    continue;

                foreach (string name in names)
                    items.Add((line, null, name));
            }

            items.Sort((left, right) => left.Line.CompareTo(right.Line));

            for (int i = 1; i < items.Count; i++)
            {
                if (items[i].Line == items[i - 1].Line)
                    return null;
            }

            return items;
        }

        // FuncLiteralStartFor answers the Go line of the `func` keyword of the innermost recorded
        // function literal containing goLine (a literal's span starts at lit.Pos()), or 0.
        public int FuncLiteralStartFor(int goLine)
        {
            int best = innermostFuncLiteral(goLine);

            return best < 0 ? 0 : m_litStarts![best];
        }

        // entryGoLine, when positive, is the Go line of the frame's METHOD's first statement: a span must
        // contain it too. That splits the tie line granularity alone cannot: an outer literal stopped on
        // the line a nested literal starts on. Both spans contain the frame's line, but only the outer
        // one contains the outer method's first statement. When no span contains both, the frame line
        // alone decides, as before.
        private int innermostFuncLiteral(int goLine, int entryGoLine = 0)
        {
            decodeFuncLits();

            int[] starts = m_litStarts!;
            int[] ends = m_litEnds!;
            int best = -1;

            for (int i = 0; i < starts.Length; i++)
            {
                if (goLine < starts[i] || goLine > ends[i])
                    continue;

                if (entryGoLine > 0 && (entryGoLine < starts[i] || entryGoLine > ends[i]))
                    continue;

                if (best < 0 || starts[i] > starts[best] || (starts[i] == starts[best] && ends[i] < ends[best]))
                    best = i;
            }

            if (best < 0 && entryGoLine > 0)
                return innermostFuncLiteral(goLine);

            return best;
        }

        // FunctionStartFor answers the Go line of the `func` keyword of the named function whose FIRST
        // sequence point is at csLine: the converter marks every function declaration's signature line
        // with the declaration's position (visitFuncDecl's sentinel at funcDecl.Pos(), which is the
        // `func` keyword, so a multi-line parameter list still answers the keyword's line), and nothing
        // it emits between the signature and the first statement carries a marker. So the entry at or
        // before csLine is that declaration's, unless csLine is a statement that carries its OWN entry,
        // in which case the declaration's is the one before it. 0 when the record has no such entry.
        public int FunctionStartFor(int csLine)
        {
            decode();

            int[] csLines = m_csLines!;

            if (csLines.Length == 0 || csLine < csLines[0])
                return 0;

            int low = 0;
            int high = csLines.Length - 1;

            while (low < high)
            {
                int middle = (low + high + 1) / 2;

                if (csLines[middle] <= csLine)
                    low = middle;
                else
                    high = middle - 1;
            }

            if (csLines[low] == csLine)
                return low > 0 ? m_goLines![low - 1] : 0;

            return m_goLines![low];
        }

        // decodeFuncLits parses the funcLits map — `<startLine>-<endLine>:<suffix>` entries,
        // semicolon-joined, suffix a dotted counter (`1`, `1.2`). Anything malformed drops the
        // WHOLE map rather than part of it, exactly as an undecodable line table does: those
        // frames then answer the derived fallback, never a plausible-but-wrong recorded name.
        private void decodeFuncLits()
        {
            if (m_litStarts is not null)
                return;

            List<int> starts = new();
            List<int> ends = new();
            List<string> suffixes = new();

            if (funcLits.Length > 0)
            {
                foreach (string entry in funcLits.Split(';'))
                {
                    int dash = entry.IndexOf('-');
                    int colon = entry.IndexOf(':');

                    if (dash <= 0 || colon <= dash + 1 || colon == entry.Length - 1 ||
                        !int.TryParse(entry.AsSpan(0, dash), out int start) ||
                        !int.TryParse(entry.AsSpan(dash + 1, colon - dash - 1), out int end) ||
                        start <= 0 || end < start || !validFuncLitSuffix(entry.AsSpan(colon + 1)))
                    {
                        starts.Clear();
                        ends.Clear();
                        suffixes.Clear();
                        break;
                    }

                    starts.Add(start);
                    ends.Add(end);
                    suffixes.Add(entry[(colon + 1)..]);
                }
            }

            m_litSuffixes = suffixes.ToArray();
            m_litEnds = ends.ToArray();
            m_litStarts = starts.ToArray();
        }

        // A recorded suffix is dot-separated counter segments, each a bare positive decimal.
        private static bool validFuncLitSuffix(ReadOnlySpan<char> suffix)
        {
            int digits = 0;

            foreach (char c in suffix)
            {
                if (c >= '0' && c <= '9')
                {
                    digits++;
                }
                else if (c == '.' && digits > 0)
                {
                    digits = 0;
                }
                else
                {
                    return false;
                }
            }

            return digits > 0;
        }

        // isRootedGoPath recognizes the absolute recorded form on either platform shape: a leading
        // slash, or a Windows drive letter. Go spells every recorded path with forward slashes, so
        // there is only ever one separator to consider.
        internal static bool isRootedGoPath(string path)
        {
            if (path.Length > 0 && path[0] == '/')
                return true;

            return path.Length > 1 && path[1] == ':';
        }
    }

    /// <summary>
    /// One reading of what .NET measures of the heap, in Go's terms. <c>runtime.ReadMemStats</c> and
    /// <c>runtime/metrics.Read</c> both report the heap from here and from nowhere else, so the two
    /// cannot disagree. Taking one allocates nothing and collects nothing.
    /// </summary>
    public readonly struct ManagedHeap
    {
        /// <summary>The bytes of the objects in the heap (MemStats.HeapAlloc), read now.</summary>
        internal readonly uint64 Objects;

        /// <summary>The bytes allocated since the program started (MemStats.TotalAlloc), read now.</summary>
        internal readonly uint64 Allocated;

        /// <summary>The bytes of the objects that collections took (/gc/heap/frees:bytes).</summary>
        internal readonly uint64 Freed;

        // The highest Allocated and Freed that any reading gave. Both are counters in Go and only grow.
        private static uint64 s_allocated, s_freed;

        /// <summary>The bytes the heap has from the system, those in Objects among them.</summary>
        internal readonly uint64 Committed;

        /// <summary>The bytes the heap gave back to the system and has not taken again (HeapReleased).</summary>
        internal readonly uint64 Released;

        /// <summary>The bytes the last full collection left alive (/gc/heap/live:bytes).</summary>
        internal readonly uint64 Live;

        /// <summary>MemStats.NextGC.</summary>
        internal readonly uint64 Goal;

        /// <summary>The full collections (MemStats.NumGC), and those the program asked for.</summary>
        internal readonly uint64 Cycles, ForcedCycles;

        internal ManagedHeap(GcPauseSnapshot gc)
        {
            // .NET counts the free space around objects that are held still twice, and takes it from the sum: with 100,000
            // pointers whose addresses the program took, 20 MB in use read as -1 MB. The last collection counted what it
            // left alive right, so the objects are never less than that.
            uint64 objects = Math.Max((uint64)Math.Max(0, System.GC.GetTotalMemory(forceFullCollection: false)), leftByLastCollection());

            // Read after the objects, and never below them: what is in the heap was allocated, and has its
            // memory from the system. The two readings are a moment apart and count the threads' unfinished
            // blocks differently, so their difference can fall by some bytes where Go's count of the freed
            // cannot: the highest one stands, and the objects are what is allocated and not freed. Another
            // reader may have raised the freed since; it raised the allocated first, so that is read again.
            uint64 allocated = raise(ref s_allocated, Math.Max((uint64)System.GC.GetTotalAllocatedBytes(precise: false), objects));
            Freed = raise(ref s_freed, allocated - objects);
            Allocated = System.Threading.Volatile.Read(ref s_allocated);
            Objects = Allocated - Freed;

            // The committed bytes are as old as the last full collection.
            Committed = Math.Max(gc.CommittedBytes, Objects);
            Released = gc.HeapReleased;
            Live = gc.LiveBytes;
            Goal = gc.HeapSizeBytes;
            Cycles = gc.NumGC;
            ForcedCycles = Math.Min(gc.NumForcedGC, gc.NumGC);
        }

        // What the last collection of any generation left alive, and the number of that collection.
        private static uint64 s_left;
        private static int64 s_leftBy;

        // Not the last FULL collection's: the smaller ones free memory too, and a program can go on for long without a
        // full one. .NET allocates 288 bytes for an answer, so it is asked once for each collection, and until then while
        // one in the background is not through.
        private static uint64 leftByLastCollection()
        {
            int64 collections = System.GC.CollectionCount(0);

            if (collections == 0)
                return 0;

            if (System.Threading.Volatile.Read(ref s_leftBy) != collections)
            {
                GCMemoryInfo last = System.GC.GetGCMemoryInfo();

                System.Threading.Volatile.Write(ref s_left, (uint64)Math.Max(0, last.HeapSizeBytes - last.FragmentedBytes));
                System.Threading.Volatile.Write(ref s_leftBy, last.Index);
            }

            return System.Threading.Volatile.Read(ref s_left);
        }

        // Raises highest to value unless it is there already, and answers what it then is.
        private static uint64 raise(ref uint64 highest, uint64 value)
        {
            uint64 seen = System.Threading.Volatile.Read(ref highest);

            while (seen < value)
            {
                uint64 found = System.Threading.Interlocked.CompareExchange(ref highest, value, seen);

                if (found == seen)
                    return value;

                seen = found;
            }

            return seen;
        }

        // Puts the reading where runtime/metrics' own compute functions look for it (metrics.go), so that
        // each metric is still worked out by Go's arithmetic: free is committed less what is in use, total
        // is the sum. What .NET does not measure stays 0 in the aggregate: the COUNTS of objects, the
        // stacks, the spans and the caches.
        internal void FillIn(ref statAggregate a)
        {
            a.heapStats.inObjects = Objects;
            a.heapStats.totalAllocated = Allocated;
            a.heapStats.totalFreed = Freed;
            a.heapStats.heapStatsDelta.inHeap = (int64)Objects;
            a.heapStats.heapStatsDelta.committed = (int64)Committed;
            a.heapStats.heapStatsDelta.released = (int64)Released;
            a.sysStats.heapGoal = Goal;
            a.sysStats.gcCyclesDone = Cycles;
            a.sysStats.gcCyclesForced = ForcedCycles;
        }
    }

    /// <summary>Takes the reading of the heap that <c>runtime/metrics.Read</c> reports.</summary>
    public static ManagedHeap readManagedHeap()
    {
        ensureCommittedSample();

        return new ManagedHeap(GcPauseRecorder.Read());
    }

    // The committed bytes come from the pause recorder's sample of the last full collection. Before the
    // first one, or with GO2CS_GC_PAUSE_HISTORY=0, there is none, and the CLR is asked (288 B a call).
    private static void ensureCommittedSample()
    {
        if (GcPauseRecorder.HasCommittedSample)
            return;

        GCMemoryInfo info = System.GC.GetGCMemoryInfo();
        GcPauseRecorder.SampleCommitted(info.TotalCommittedBytes, info.HeapSizeBytes, info.HeapSizeBytes - info.FragmentedBytes);
    }

    // ReadMemStats populates m with memory allocator statistics.
    public static void ReadMemStats(ж<MemStats> Ꮡm)
    {
        // Go reads the stats inside stopTheWorld(stwReadMemStats). The pair records its pause
        // without allocating (StwPauses), so this read path stays allocation-free.
        worldStop stw = stopTheWorld(stwReadMemStats);
        ref var m = ref Ꮡm.Value;

        // ⚠ THIS READ PATH MUST NOT ALLOCATE, and that is a landing precondition rather than a
        // nicety (DESIGN-readmemstats-surface.md §8.2): net/textproto's banked
        // TestReadMIMEHeaderAllocations brackets each header read between two ReadMemStats calls and
        // asserts under 32,768 B per iteration, so anything allocated after the first call captures
        // TotalAlloc — or before the second one does — lands INSIDE the measured window and is
        // charged to ReadMIMEHeader. GolibTests.GcMeasurementSurfaceProbes.ReadMemStatsPerCallAllocation
        // is the guard, and it is pinned at ZERO.
        //
        // The one allocation this body used to make was invisible: GCMemoryInfo is a struct, but
        // GC.GetGCMemoryInfo() allocates a fresh GCMemoryInfoData CLASS behind it on EVERY call —
        // 288 B on net9.0/9.0.19 x64, measured, which is 25 % of net/textproto's per-iteration budget
        // in the worst bracketed window (§7.1.4). So the committed/heap-size figures now come from
        // the recorder, which already samples them once per gen2 collection; the direct read below
        // runs only when there is no recorder sample to reuse — before the first observed collection,
        // or with GO2CS_GC_PAUSE_HISTORY=0, where it restores the pre-recorder behavior exactly.
        //
        // The cost of reusing the recorder's sample is freshness: TotalCommittedBytes is a snapshot
        // as of the last GC in EITHER case, and is now as of the last observed GEN2 collection. It is
        // therefore fresh at every point a Go test reads it — runtime.GC() and debug.FreeOSMemory()
        // both drain the recorder before returning — and as stale as the last full cycle elsewhere.
        ensureCommittedSample();

        // One snapshot under one lock, filling the caller's own PauseNs/PauseEnd backing storage
        // in place. This is the SAME snapshot runtime/debug.readGCStats reads, which is what makes
        // TestReadGCStats' nine cross-surface assertions hold by construction: there is no second
        // source for them to disagree with.
        GcPauseSnapshot gc = GcPauseRecorder.ReadInto(m.PauseNs, m.PauseEnd);

        // The heap's numbers, by the reading runtime/metrics.Read takes as well.
        var heap = new ManagedHeap(gc);

        m.Alloc = heap.Objects;
        m.HeapAlloc = heap.Objects;
        m.TotalAlloc = heap.Allocated;
        m.HeapSys = heap.Committed + heap.Released;
        m.HeapInuse = heap.Objects;
        m.HeapIdle = heap.Committed + heap.Released - heap.Objects;
        m.HeapReleased = heap.Released;
        m.NextGC = heap.Goal;
        m.LastGC = gc.LastGcEndUnixNs;
        m.PauseTotalNs = gc.PauseTotalNs;
        m.NumGC = (uint32)heap.Cycles;
        m.NumForcedGC = (uint32)heap.ForcedCycles;
        m.EnableGC = true;

        // What the runtime's own converted code took from the system beside the heap: the permanent
        // allocator's chunks, the tracer's buffers. sysAlloc counts it as Go does, runtime/metrics reads
        // the same counters, and none of it is .NET's heap. Most programs take none, and these are 0.
        // The fields are read directly, since a field's box would allocate.
        m.StackSys = (uint64)memstats.stacks_sys;
        m.MSpanSys = (uint64)memstats.mspan_sys;
        m.MCacheSys = (uint64)memstats.mcache_sys;
        m.BuckHashSys = (uint64)memstats.buckhash_sys;
        m.GCSys = (uint64)memstats.gcMiscSys;
        m.OtherSys = (uint64)memstats.other_sys;
        m.Sys = m.HeapSys + m.StackSys + m.MSpanSys + m.MCacheSys + m.BuckHashSys + m.GCSys + m.OtherSys;

        // Deliberately left zero: Mallocs/Frees/Lookups/HeapObjects/BySize, the Stack/MSpan/MCacheInuse
        // fields, GCCPUFraction and DebugGC. A field is answered only when a
        // managed measurement means the SAME THING the Go field means; where the CLR measures
        // something adjacent-but-different, the field stays zero and the header names the adjacent
        // quantity and why it was refused (§4.3).
        startTheWorld(stw);
    }

    // LockOSThread wires the calling goroutine to its current operating system thread.
    //
    // THE BINDING HALF IS STILL TRUE BY CONSTRUCTION — a goroutine IS a managed thread here, so
    // "this goroutine will not be migrated" holds whether or not these bodies run. What the four
    // empty bodies got WRONG is the ACCOUNTING half: Go's `m.lockedExt`/`m.lockedInt` counters and
    // the `m.lockedg`/`g.lockedm` back-links are STATE Go's own suite reads back, through
    // `runtime.LockOSCounts` (export_test.go), and a no-op answers 0,0 where Go answers 1,0.
    // Measured 2026-09-08 at 44f858717 and reproduced at this tree: `lockedExt` had ZERO
    // increment/decrement sites corpus-wide and `lockedInt` exactly 3, all of them `oneNewExtraM`'s
    // cgo extra-M path — because the hand-own displaced the very code that maintains them
    // (positive control: `locks++` reads 24 in this same folder). So these carry Go's whole body now.
    //
    // DELIBERATE DIVERGENCE, ONE, NAMED: Go's LockOSThread starts the template thread first
    // (proc.go, the `newmHandoff.haveTemplateThread` guard) so that a LOCKED thread can hand thread
    // CREATION to a known-good one. `startTemplateThread` exists in the converted corpus
    // (<goos>/proc.cs) but the managed host never creates threads through `newm`, so calling it
    // would start a thread nothing hands work to — speculative machinery, not fidelity. Omitted,
    // and this comment is the omission's record.
    //
    // `dolockOSThread`/`dounlockOSThread` are NOT hand-owned: they are the auto-converted bodies in
    // <goos>/proc.cs, already faithful (they set and clear the same two back-links, behind Go's own
    // `GOARCH == "wasm"` guard), in this same partial class. These four call them exactly as Go does.
    public static void LockOSThread()
    {
        var gp = getg();
        gp.Value.m.Value.lockedExt++;
        if (gp.Value.m.Value.lockedExt == 0)
        {
            gp.Value.m.Value.lockedExt--;
            throw panic("LockOSThread nesting overflow");
        }
        dolockOSThread();

        // golib's copy of lockedExt, which it reads to keep main on the startup thread after an init locked it
        // there (golib MainThread; Go runs main on that thread).
        go.golib.Goroutine.NoteLockOSThread();
    }

    // UnlockOSThread undoes an earlier call to LockOSThread.
    public static void UnlockOSThread()
    {
        var gp = getg();
        if (gp.Value.m.Value.lockedExt == 0)
            return;
        gp.Value.m.Value.lockedExt--;
        dounlockOSThread();
        go.golib.Goroutine.NoteUnlockOSThread();
    }

    // The runtime-internal variants, reached through syscall and startTemplateThread.
    internal static void lockOSThread()
    {
        getg().Value.m.Value.lockedInt++;
        dolockOSThread();
    }

    internal static void unlockOSThread()
    {
        var gp = getg();
        if (gp.Value.m.Value.lockedInt == 0)
            systemstack(badunlockosthread);
        gp.Value.m.Value.lockedInt--;
        dounlockOSThread();
    }

    // Pinner.Pin / Pinner.Unpin live in pinner_impl.cs (Q45). The "address is stable" half of
    // their contract IS a no-op here, exactly as the LockOSThread class above — but the pin BIT
    // and the lifetime HOLD Go's suite measures are real state, and that file owns the whole seam.

    // ------- The traceback surface: Callers / callers (Caller's funnel) / Frames.Next -------

    // One converted-Go call site observed on the managed stack. Tokens are process-lifetime, like Go's
    // program counters, so a pc slice recorded by Callers stays resolvable by any later CallersFrames.
    //
    // CAPTURE IS NOT SYMBOLIZATION. Go's runtime.Callers records program counters and nothing else; the
    // function name, file and line are found later, by CallersFrames or FuncForPC, for the pcs somebody
    // actually asks about. Until 2026-10-02 this record was filled at CAPTURE, from a StackTrace built
    // with file info, which makes the CLR open the PDB of every assembly on the stack -- for every frame,
    // the skipped ones included. log/slog calls runtime.Callers on every record whether or not a handler
    // ever prints a source, so a program that only logged paid a symbol read per assembly: measured on a
    // busy disk as up to 3.5 s of waiting inside log/slog's tests (TestSetDefault's 1 s deadline missed 1
    // run in 3), and here as 39-57 ms for a first Callers against 7 ms, and ~25,000 ns per call against
    // ~13,800.
    //
    // So a record made from a live frame carries only what capture saw -- the method, the REPORTED IL
    // offset and whether the frame is a return address -- and Resolve fills the rest on the first READ of
    // the token (callerFrameRecord), through this file's own PDB reader. A record whose Method is null
    // was built already resolved (a root frame, a synthetic pc).
    internal sealed class CallerFrameRecord
    {
        public string Function = string.Empty;

        // The name runtime/pprof symbolizes the frame by (runtime_FrameSymbolName; see goFrameName's
        // `symbol`). Null means the same as Function, which it is for every non-generic frame.
        public string? SymbolName;
        public string File = string.Empty;
        public nint Line;

        // The Go line of the function's `func` keyword (Go's _func.startLine / Frame.startLine), 0 where
        // no source position is known. See goFunctionStartLine.
        public nint StartLine;

        public System.Reflection.MethodBase? Method;
        public int ILOffset;
        public bool ReturnAddress;

        // M:N item 7d: a parked twin's frame, positioned by the converted file's line of the call it awaits (its
        // [GoTwinOf] stamp), not by an IL offset; 0 for every other frame.
        public int StampedCsLine;

        // With it: the awaited call's place among its statement's same-name calls ((ordinal << 16) | total) and the Go
        // name it is recorded under, read from the twin it awaits; 0 and null where not known.
        public int StampedCall;
        public string? StampedCallee;

        // The frame is suspended in the call AT ILOffset itself, read at capture from the callee (see
        // suspendedAtReportedCall), so the line is that call's rather than returnSiteILOffset's answer.
        public bool SuspendedAtReportedCall;

        // The method the frame is suspended calling, kept when the capture found a call of it after the
        // reported offset, so Resolve can settle the call by it (calleeSettledCallSite). Null otherwise.
        public System.Reflection.MethodBase? Callee;

        // A method value's `-fm` wrapper (goMethodValueName): Go's traceback never shows one, so
        // Frames.Next skips it. Known at RESOLVE time only -- it needs the PDB, which capture never reads
        // -- so runtime.Callers still COUNTS the wrapper's pc where Go's does not.
        public bool Hidden;
        private int m_resolved;

        // Idempotent and safe from any thread: the fields are written once, under the record's own lock,
        // and m_resolved is published last.
        public void Resolve()
        {
            if (Method is null || Volatile.Read(ref m_resolved) != 0)
                return;

            lock (this)
            {
                if (m_resolved != 0)
                    return;

                // A method-expression wrapper is Go's AUTOGENERATED function, positioned as Go positions
                // it (the same rule the FuncForPC record applies).
                if (isAutogeneratedWrapper(Method))
                {
                    File = "<autogenerated>";
                    Line = 1;
                }
                else if (StampedCsLine > 0)
                {
                    // A parked twin (item 7d): the stamp's line in MoveNext's own file, mapped to Go as any line is. The
                    // call's own line inside a multi-line statement (goCallLineDelta) needs IL, so it is the statement's.
                    (string? csFile, _) = methodSourcePosition(Method);
                    int callDelta = 0;

                    // A call on a later line of its statement: Go's line for it, from the position map's per-call table.
                    if (StampedCall != 0 && StampedCallee is { } callee && goSourcePath(csFile) is { Length: > 0 } csPath &&
                        goPositionMapRecord(Method, csPath) is { } record && record.HasCallsAt(StampedCsLine) &&
                        record.CallLineDelta(StampedCsLine, callee, StampedCall >> 16, StampedCall & 0xFFFF) is { } delta)
                    {
                        callDelta = delta;
                    }

                    (File, Line) = goSourcePosition(Method, csFile, StampedCsLine, callDelta);
                }
                else
                {
                    // The LINE is the call's (Go's pc-1): see returnSiteILOffset. The NAME below is read
                    // at the REPORTED offset, as it always was -- a literal is named by the frame's own
                    // line, never by the method's first sequence point.
                    int callSite = !ReturnAddress ? -1 :
                        SuspendedAtReportedCall ? ILOffset :
                        Callee is { } callee && calleeSettledCallSite(Method, ILOffset, callee) is >= 0 and var settled ? settled :
                        returnSiteILOffset(Method, ILOffset);
                    (string file, int line) = goILPosition(Method, callSite >= 0 ? callSite : ILOffset);
                    File = file;
                    Line = line;
                }

                // M:N (A2). A twin's frame is named, and started, as the function it was generated from.
                string function = goTwinFrameName(Method, ILOffset, out string symbol);
                Function = function;
                SymbolName = symbol == function ? null : symbol;
                Hidden = function.EndsWith("-fm", StringComparison.Ordinal);
                StartLine = goFunctionStartLine(goTwinOrigin(Method) ?? Method);
                Volatile.Write(ref m_resolved, 1);
            }
        }
    }

    // A captured pc's IDENTITY: the method, the offset the runtime reported for the frame, whether the
    // frame is a return address, and whether it is suspended at the reported call itself (see
    // internCallerFrame). A struct, so interning a frame formats no string -- the key was once
    // "{module GUID}:{token}:{offset}", built per frame per call. It deliberately holds the REPORTED offset,
    // not the resolved call site: resolving needs the PDB, and capture must not read it.
    //
    // THE METHOD IS ITS HANDLE, not its metadata token: Native AOT gives a member no token (reading one
    // throws), and a converted program published with it died at its first runtime.Caller (measured
    // 2026-10-06 on windows; GolibTests' CallSiteKeyTests). The handle names what the token named:
    // StackFrame.GetMethod() reports a generic method's DEFINITION for every instantiation, a method of a
    // generic type's included, so one handle per method definition as there was one token per definition
    // in its module (measured under the JIT and under Native AOT). Under the JIT the key therefore selects
    // the same frames as before.
    //
    // THE OFFSET is the IL offset. Native AOT has no IL and reports -1 for every frame, so there, and only
    // there, it is the NATIVE offset (NativeOffset says which): per machine-code call site, so a source site
    // the compiler unrolled is two pcs. No position is resolved from either under Native AOT (no IL offset to
    // map; methodSourcePosition's token read fails inside its catch), so a frame there has its name and no
    // file:line. Under the JIT a negative IL offset keeps today's key, by construction. suspendedAtReportedCall
    // is handed the IL offset, never the native one, so under Native AOT its negative-offset guard returns
    // before it reads a token or resolves IL.
    //
    // The caveat that follows, stated: two reported offsets that resolve to ONE call site are two pcs.
    // The CLR reports one offset per site for a given compilation of the method, so under the Release
    // TieredCompilation=0 default a site has one pc for the life of the process (pinned by GolibTests'
    // LazyCallersTests.ACallSiteHasOnePcAcrossCalls); only a tiering promotion, which recompiles the
    // method, can give the same site a second one.
    private readonly record struct CallSiteKey(RuntimeMethodHandle Method, int Offset, bool NativeOffset, bool ReturnAddress, bool SuspendedAtReportedCall, System.Reflection.MethodBase? Callee);

    // A frame as a capture sees it: the site, and the raw callee directly inside it. Maps to the canonical
    // site's token (internCallerFrame), so the capture's callee tests run once per observed pair.
    private readonly record struct ObservedSite(RuntimeMethodHandle Method, int Offset, bool NativeOffset, bool ReturnAddress, System.Reflection.MethodBase? Callee);

    private static readonly object s_callerTableLock = new();
    private static readonly Dictionary<string, nuint> s_callerTokens = new();
    private static readonly Dictionary<CallSiteKey, nuint> s_callSiteTokens = new();
    private static readonly Dictionary<ObservedSite, nuint> s_observedSiteTokens = new();
    private static readonly List<CallerFrameRecord> s_callerRecords = new();

    // EVERY CALL SITE OWNS A SPAN, AND ITS TOKEN SITS IN THE MIDDLE. Go's consumers do arithmetic on a
    // return PC: runtime.expandFrames and runtime/pprof's expandInlinedFrames write `f.PC + 1`, and Go's
    // Frames.Next takes `pc--` on a return PC, so the pair round-trips inside one function. Tokens once
    // were dense (1, 2, 3, ...) and resolved by exact match, so that `+1` named the NEXT minted call
    // site: every block-profile stack symbolized as the wrong function (TestBlockProfileBias, measured
    // at the I2 store, 2026-09-26). The span is GoSyntheticPC's stride, for the same reason it has one.
    //
    // THE BAND IS NON-CANONICAL AND UNTAGGED. It starts at 0x8000_8000_0000_0000: bits 63 and 47 set,
    // bits 62..48 clear. That keeps it disjoint by construction from every other space a uintptr can
    // hold in this corpus: tagged pointer tokens, the identity band among them (bit 63 set, bit 47
    // CLEAR; ManagedPointerTokens.IsTaggedToken, IsIdentityToken); synthetic PCs (from 0xFFFF_8000_0000_0000,
    // GoSyntheticPC); and every x64 user-mode or kernel address, which has bits 63..47 all equal, so
    // a pinned data pointer or a marshal buffer can never name a call site. The band holds 2^35 spans
    // before a carry into bit 48 would clear bit 47 and make a tagged token; the record list is an
    // int-indexed List, so it can never reach that. (It first started at 2^32, a valid user-mode
    // address: the i9's hardening note on 96ce90f997. The i9's 0x8000_0000_0000_0000 is tagged.)
    // 64-bit only, as the corpus is (the synthetic registry refuses 32-bit).
    private const int CallerSpanShift = 12;
    private static readonly nuint s_callerSpanBase = unchecked((nuint)0x8000_8000_0000_0000UL);

    private static nuint callerSpanStart(int index) => s_callerSpanBase + ((nuint)index << CallerSpanShift);

    // Callers fills pc with the return PCs of function invocations on the calling goroutine's
    // stack, skipping `skip` frames (0 identifies the frame for Callers itself, 1 its caller).
    // The auto body enters the raw-metal unwinder on its first step (callers → getcallersp, an
    // assembly stub); the CLR answers the API CONTRACT natively — walk the managed stack and
    // project it to GO-LOGICAL frames (captureCallers below).
    // DynamicSecurityMethod: the CLR never implicitly tail-calls this method, so its caller keeps the frame the
    // walk starts from (golib's DynamicSecurityMethodAttribute).
    [MethodImpl(MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod]
    public static nint Callers(nint skip, slice<uintptr> pc)
    {
        // Go picks off a 0-length pc before touching the walker (a nil pc array is the
        // print-a-traceback signal there); preserve the observable short-circuit.
        if (len(pc) == 0)
            return 0;

        // +1 drops captureCallers' own frame, so Go's skip==0 lands on THIS frame — which is
        // exactly what "0 identifies the frame for Callers itself" means.
        return captureCallers(framesToSkip(skip) + 1, pc);
    }

    // callers is the runtime-internal funnel every other traceback entry point goes through
    // (Caller, mprof's profile recorders, proc's createstack, tracestack) and the only one that
    // actually reaches getcallersp — Go's own body opens with `sp := getcallersp()`. It is
    // "almost identical to Callers" (Go's comment on the declaration) with one difference that
    // matters here: it starts from its CALLER's pc/sp, so skip==0 identifies the frame that
    // called it, not its own. Severing the chain at this boundary rather than at each public
    // entry point is what leaves runtime.Caller auto-converted and Go-shaped while still working.
    [MethodImpl(MethodImplOptions.NoInlining)]
    internal static nint callers(nint skip, slice<uintptr> pcbuf)
    {
        // +2 drops captureCallers' frame and this one, so Go's skip==0 lands on the caller.
        return captureCallers(framesToSkip(skip) + 2, pcbuf);
    }

    // Go counts a negative skip as 0, and no stack is deeper than an int32, so the frames that are added to skip do not overflow it.
    private static nint framesToSkip(nint skip) => Math.Clamp(skip, 0, int.MaxValue);

    // The walk itself. What counts as a frame is what Go's unwinder reports: functions the GO
    // SOURCE declares. Converted declarations count — free functions and [GoRecv] receivers on
    // the package class, methods on the structs nested in it, and function literals (compiler
    // display classes nested in the same scope). go2cs dispatch machinery does not: an interface
    // adapter shell or a generated forwarder has no Go frame, exactly as Go's interface dispatch
    // adds none. Depth DELTAS between two Callers calls on one goroutine therefore match Go's
    // logical model — the property io's flatten tests assert (readDepth == myDepth+2). The BOTTOM
    // is Go's too where the host can name it: a host method marked GoStackRoot reports the Go
    // frame it stands in for (the test host's testing.tRunner), and a goroutine ends at
    // runtime.goexit (see the walk's tail).
    //
    // ⚠ This method IS itself a Go-source frame by that test (it is declared on runtime_package),
    // as is every entry point above it, so each caller adds its own frame to `skip`. Keep them
    // and this one NoInlining: the CLR's StackTrace does not report inlined frames, and Go's
    // unwinder does (through the compiler's inline trees), so an inlined hop would silently
    // shift every answer by one.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nint captureCallers(nint skip, slice<uintptr> pc)
    {
        if (len(pc) == 0)
            return 0;

        // The whole stack has to be taken here: StackTrace's first frame is then this method's, as LiveStack's is.
        LiveStack frames = LiveStack.Top(skip + len(pc)) ?? new LiveStack(new StackTrace(skipFrames: 0, fNeedFileInfo: false).GetFrames());
        nint remainingSkip = skip;
        nint count = 0;

        bool sawRoot = false;
        bool sawInitDriver = false;
        bool bottomIsMain = false;
        int sequencesMet = 0;
        uintptr? owner = null;

        for (int i = 0; frames.Has(i); i++)
        {
            StackFrame frame = frames[i];
            System.Reflection.MethodBase? method = frame.GetMethod();

            if (method is null)
                continue;

            // A deferring GoFrame.Run: if its sequence is running a panic, Go's unwinder would find that
            // panic's frames here, beneath the deferred call (splicePanic). Spliced frames take the
            // live frames' own skip and capacity path, since Go's skip counts gopanic ([P2-3]).
            if (method == GoFrame.RunMethod)
            {
                // Pairing advances for every Run frame; a thread that refuses splices (a stopped
                // range-over-func seq's coro) answers its live stack only.
                if (GoFrame.SequenceFromTop(sequencesMet++) is ({ } panic, long activation) && !GoFrame.SplicesRefused)
                {
                    foreach (uintptr spliced in splicePanic(panic, activation, frames, i, remainingSkip + len(pc) - count, out owner))
                    {
                        if (remainingSkip > 0)
                        {
                            remainingSkip--;
                            continue;
                        }

                        pc[count++] = spliced;

                        if (count == len(pc))
                            return count;
                    }
                }

                continue;
            }

            GoStackRootAttribute? root = null;

            if (!isGoSourceFrame(method))
            {
                sawInitDriver = sawInitDriver || isInitDriver(method);
                root = stackRootOf(method);

                if (root is null)
                    continue;

                sawRoot = true;
            }

            bottomIsMain = root is null && isGoMain(method);

            // The deferring function beneath a spliced panic: Go's unwinder finds it at the call that panicked, not where
            // it runs its deferred calls.
            uintptr? panickedAt = owner;
            owner = null;

            if (remainingSkip > 0)
            {
                remainingSkip--;
                continue;
            }

            pc[count++] = root is not null ? internRootFrame(root.Function, root.File, root.Line) :
                panickedAt ?? internCallerFrame(method, frame, callee: i > 0 ? frames[i - 1].GetMethod() : null);

            // A full buffer ends the walk from the top, as Go's does: no root is forced in at the
            // cost of a real frame, and no frame is read that nobody gets.
            if (count == len(pc))
                return count;
        }

        // GO'S BOTTOM FRAME. Go's unwinder ends every goroutine at runtime.goexit, the return address
        // newproc plants below the start function, and Go's own tests read that bottom (runtime's
        // testCallersEqual drops the last frame it is given). A goroutine a `go` statement started
        // carries a creator; a host method standing in for Go's own root (the test host's tRunner)
        // carries GoStackRoot. The main goroutine's runtime.main root is modeled while it initializes the packages and
        // under main.main (below), and a thread a host entered without a root gets none: nothing on it stands
        // where a Go frame is.
        // M:N (A2). THE CALLERS A PARK TOOK OFF THE STACK. A twin that parked is resumed alone:
        // its awaiting callers are suspended state machines, reached through the parent link, and each is a
        // frame at the call it awaits. Nothing is resumed on a goroutine that never parked, and on a thread
        // that is not a carrier, so the walk above is the whole answer there.
        for (GoTaskCore? callee = GoScheduler.ResumedTwin, caller = callee?.Parent; caller is not null; callee = caller, caller = caller.Parent)
        {
            if (parkedTwinFrame(caller, callee) is not uintptr parked)
                continue;

            if (remainingSkip > 0)
            {
                remainingSkip--;
                continue;
            }

            if (count >= len(pc))
                return count;

            pc[count++] = parked;
        }

        // The packages' initialization runs beneath runtime.main, in place of go2cs's own driver (isInitDriver).
        if (sawInitDriver && !sawRoot && Goroutine.Current?.Creator is null)
        {
            foreach (uintptr initRoot in initRootFrames())
            {
                if (remainingSkip > 0)
                {
                    remainingSkip--;
                    continue;
                }

                if (count >= len(pc))
                    return count;

                pc[count++] = initRoot;
            }

            sawRoot = true;
        }

        // main.main is called by runtime.main. A walk that ended at main.main had `more` false for it, and code that reads
        // frames as `for f, more := frames.Next(); more; …` never saw it: logrus found no caller for a log call in main.
        if (bottomIsMain && !sawRoot && Goroutine.Current is { IsMain: true })
        {
            if (remainingSkip > 0)
                remainingSkip--;
            else if (count >= len(pc))
                return count;
            else
                pc[count++] = internRootFrame("runtime.main", "runtime/proc.go", MainCallsMainLine);

            sawRoot = true;
        }

        if ((sawRoot || Goroutine.Current?.Creator is not null) && remainingSkip == 0 && count < len(pc))
            pc[count++] = internRootFrame("runtime.goexit", "runtime/asm_amd64.s", 1771);

        return count;
    }

    // The line of runtime.main that calls main.main (go1.26.12's runtime/proc.go), pinned with the other root lines.
    private const int MainCallsMainLine = 290;

    // The program's own main.main: the function `main` of the class `main_package` that declares the entry point.
    private static bool isGoMain(System.Reflection.MethodBase method) =>
        method.Name == "main" && method.DeclaringType is { Name: "main_package" } declaring &&
        declaring == method.Module.Assembly.EntryPoint?.DeclaringType;

    // Go's frames beneath a package's initializers and init functions.
    private static uintptr[] initRootFrames() =>
    [
        internRootFrame("runtime.doInit1", "runtime/proc.go", 8103),
        internRootFrame("runtime.doInit", "runtime/proc.go", 8070),
        internRootFrame("runtime.main", "runtime/proc.go", 258)
    ];

    // go2cs's own driver of a package's initialization: the generated `ᴛᴛinit` and `ᴛᴛinitImports` of a package class
    // (package_init.cs) and the literal `ᴛᴛinit` hands to golib. Go has runtime.doInit there. Shown, they put names no Go
    // program has, and the path of a generated file on the machine that built the program, in the stack of everything a
    // package runs as it initializes.
    private static bool isInitDriver(System.Reflection.MethodBase method)
    {
        const string Driver = "\u1D1B\u1D1Binit";

        ReadOnlySpan<char> name = method.Name;

        if (name.StartsWith("<"))
        {
            int end = name.IndexOf('>');

            if (end < 0)
                return false;

            name = name[1..end];
        }

        if (name is not (Driver or Driver + "Imports"))
            return false;

        Type? declaring = method.DeclaringType;

        while (declaring is not null && declaring.Name.StartsWith('<'))
            declaring = declaring.DeclaringType;

        return declaring is not null && declaring.Name.EndsWith("_package", StringComparison.Ordinal);
    }

    // The GoStackRoot a host method carries, read once per method: a walk passes the same few host
    // frames on every call.
    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, GoStackRootAttribute?> s_stackRoots = new();

    private static GoStackRootAttribute? stackRootOf(System.Reflection.MethodBase method) =>
        s_stackRoots.GetOrAdd(method, static m => (GoStackRootAttribute?)Attribute.GetCustomAttribute(m, typeof(GoStackRootAttribute), inherit: false));

    // THE PROGRAM'S OWN C# IN A CRASH (J564). A C# program that calls converted Go has frames of its own on the stack
    // of a panic nobody recovered: the method that indexed a slice out of range, the lambda Go called back, the callers
    // of the Go function that panicked. Go's traceback has no name for them and printed none, so the report said what
    // went wrong and not where. The crash traceback prints such a frame in the form Go gives a frame whose arguments it
    // cannot show, `Namespace.Type.Method(...)`, with the C# file and line beneath where the symbols have them, and
    // no ` +0x` offset.
    //
    // WHICH FRAMES. One whose outermost type is in no namespace go2cs writes into (`go`, where every converted package,
    // its hand-written files, the test host and golib are, and `go2cs`), is not .NET's (`System`, `Microsoft`,
    // `Internal`, by namespace or by assembly), is not a type the C# compiler made at the top level (`<Module>`,
    // `<PrivateImplementationDetails>`) and is not written by go2cs-gen. A converted Go program has no such frame,
    // so its report is what it was, to the byte. runtime.Callers, runtime.Stack and the fatal report do not ask.
    //
    // The name is .NET's own for the method, a lambda's and a constructor's included: the reader is a C# developer.
    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, string?> s_hostFrameNames = new();

    private static string? hostFrameName(System.Reflection.MethodBase method) =>
        s_hostFrameNames.GetOrAdd(method, static m =>
        {
            try
            {
                if (m.DeclaringType is not { } declaring || isGeneratedByGo2cs(m) || isGeneratedByGo2cs(declaring))
                    return null;

                string scope = declaring.Name;
                Type outermost = declaring;

                while (outermost.DeclaringType is { } outer)
                {
                    scope = $"{outer.Name}.{scope}";
                    outermost = outer;
                }

                if (!string.IsNullOrEmpty(outermost.Namespace))
                    scope = $"{outermost.Namespace}.{scope}";

                return isHostScope(scope, outermost.Name, declaring.Assembly.GetName().Name) ? $"{scope}.{m.Name}" : null;
            }
            catch (Exception)
            {
                // A frame that cannot be named is left out. The report keeps every other frame.
                return null;
            }
        });

    // The same for a frame that has no method (Native AOT), from the names the stack trace data keeps.
    private static string? hostFrameName(StackFrame frame)
    {
        try
        {
            if (DiagnosticMethodInfo.Create(frame) is not { DeclaringTypeName: { Length: > 0 } declaring } method)
                return null;

            string scope = declaring.Replace('+', '.');
            int nested = declaring.IndexOf('+');
            string outermost = nested < 0 ? declaring : declaring[..nested];

            return isHostScope(scope, outermost[(outermost.LastIndexOf('.') + 1)..], method.DeclaringAssemblyName) ? $"{scope}.{method.Name}" : null;
        }
        catch (Exception)
        {
            return null;
        }
    }

    private static bool isHostScope(string scope, string outermostName, string? assembly)
    {
        if (outermostName.StartsWith('<'))
            return false;

        foreach (string prefix in s_notHostNamespaces)
        {
            if (scope.StartsWith(prefix, StringComparison.Ordinal))
                return false;
        }

        // An assembly's simple name; DiagnosticMethodInfo gives the display name.
        if (assembly is not null && assembly.IndexOf(',') is >= 0 and int comma)
            assembly = assembly[..comma];

        return assembly is not ("golib" or "System" or "mscorlib" or "netstandard") &&
            assembly?.StartsWith("System.", StringComparison.Ordinal) != true &&
            assembly?.StartsWith("Microsoft.", StringComparison.Ordinal) != true;
    }

    private static readonly string[] s_notHostNamespaces = ["go.", "go2cs.", "System.", "Microsoft.", "Internal."];

    // A type or a method whose attributes cannot be read was not written by go2cs-gen, whose attributes are golib's and
    // .NET's: one of them is of an assembly that is not beside the program, and .NET resolves them all to find one.
    private static bool isGeneratedByGo2cs(System.Reflection.MemberInfo member)
    {
        try
        {
            return Attribute.GetCustomAttribute(member, typeof(System.CodeDom.Compiler.GeneratedCodeAttribute), inherit: false)
                is System.CodeDom.Compiler.GeneratedCodeAttribute { Tool: { } tool } && tool.StartsWith("go2cs", StringComparison.Ordinal);
        }
        catch (Exception)
        {
            return false;
        }
    }

    // Whether a method's attributes can be read at all, and whether it is [StackTraceHidden]. See collectGoFrames.
    private static bool attributesResolve(System.Reflection.MethodBase method, out bool hidden)
    {
        try
        {
            hidden = method.IsDefined(typeof(System.Diagnostics.StackTraceHiddenAttribute), inherit: false);
            return true;
        }
        catch (Exception)
        {
            hidden = false;
            return false;
        }
    }

    // A modelled root frame's file (the GoStackRoot frame, the goexit tail) rooted by the rule a
    // RECORDED Go frame's file is (GoPositionMapRecord.ResolveGoFile): a GOROOT-relative form against
    // the link-time root, defaultGOROOT, and the recorded form as it stands when there is none. Both
    // consumers read it -- Callers' Frame.File here and the printed traceback in appendGoFrames -- so
    // runtime/debug's TestStack, run by the pipeline with GOROOT set, reads tRunner's line as
    // GOROOT/src/testing/testing.go beside the frames above it.
    private static string rootFrameFile(string file) =>
        resolveRecordedGoFile(file, "", defaultGOROOT.ToString());

    // Interns a root frame no live call site backs: the record is the Go frame itself, keyed by its
    // Go function and line so every walk that reaches the root answers the same PC, as Go's does, and runtime.main has
    // one for the call of an init task and another for the call of main.main. The key carries the rooted file as well: the link-time root is fixed for a real process, and keying on
    // it keeps a record from answering a root it was not rooted at.
    private static uintptr internRootFrame(string function, string file, int line)
    {
        file = rootFrameFile(file);
        string key = $"root:{function}:{file}:{line}";

        lock (s_callerTableLock)
        {
            if (s_callerTokens.TryGetValue(key, out nuint token))
                return token;

            s_callerRecords.Add(new CallerFrameRecord { Function = function, File = file, Line = line });
            token = callerSpanStart(s_callerRecords.Count - 1) + ((nuint)1 << (CallerSpanShift - 1));
            s_callerTokens[key] = token;
            return token;
        }
    }

    // GO'S PANICKING FRAMES (docs/phase4/DESIGN-panic-stack-frames.md §3.B, option B). Go runs a
    // panic's deferred calls ON the panicking stack, so its unwinder, walking down from a deferred
    // call, finds runtime.gopanic, the fault frames (panicmem and sigpanic for a hardware fault,
    // panicdivide for an integer divide), then the frames the panic was raised in, then the deferring
    // function. The CLR has unwound those frames before the emitted finally runs the deferred call.
    // They survive as the panic's SiteTrace, the raised exception's trace from its throw site to its
    // first catching frame, and this splices them back. gopanic calls the deferred func at
    // GopanicCallsDeferredLine, the pinned release's panic.go line.
    //
    // OWNERSHIP IS CHECKED BY ACTIVATION, NOT BY METHOD ([P2-2], amended by COORD's review of the cut).
    // Every link of a splice must be a panic whose SiteOwner is the ACTIVATION of the Run being walked:
    // golib stamps it only where the site provably ends (GoFrame.Run), and moves it on with a panic that goes
    // from one deferring function straight to the next (PanicException.ExtendSite). A link fails the whole
    // splice otherwise, so a panic re-raised in any other way, or a site golib could not place, splices NOTHING: a missing splice is a known divergence, and a wrong one is a
    // silent lie. The owner is the activation AND its thread (SiteOwnerThread): activation numbers are
    // per thread, and range-over-func carries a panic from a coro's thread to the ranging goroutine.
    // Two kinds of site pass:
    //   - one that ends at the DEFERRING FUNCTION (its own catch caught the panic first): the site's
    //     last Go frame is that function, checked again against the next live Go frame by method, and
    //     handed to the live walk, which reports it there in place of its own (Go's line is the call's);
    //   - one that ends at the RUN, in exactly three cases, and the chain then continues with the panic
    //     Beneath, whose gopanic called the deferred call: the zero-argument nil-deferred-func thunk
    //     (no Go frame of its own; its fault frames alone), the deferred delegate that is itself the
    //     panic's first catcher (SiteIsTheDeferredCall; all its Go frames stay), or a Go func literal
    //     handed straight to defer, whose frame is the site's last Go frame (all its Go frames stay).
    //     Every OTHER panic a deferred call raises is refused: the converter's defer wrappers (`() => c()`
    //     for a named func type, `defer panic(v)`'s thunk, the lambdas for a call whose results are
    //     dropped) look like Go's closures at run time, and Go ELIDES its deferwrap except over the panic
    //     machinery, so any of them would splice a frame Go does not show, or misname one Go does (COORD's
    //     verification of the re-cut, B2 and C3). The converter's DEFERRED-CLOSURE record is what tells a
    //     closure from a wrapper (isRecordedDeferredClosure); without it, or without a symbol file to read
    //     the lambda's position from, the closure is refused as before.
    // Only the fault kinds golib tags where the panic is RAISED are spliced (PanicFaultKind, faultFrames). A
    // runtime error with no kind (an unhashable key, a comparison of uncomparable values, a write to a nil map
    // with a struct key, ...: a runtime frame that is not modelled) is refused, and an explicit panic thrown
    // outside Go code (a golib helper) is refused too, as a second guard.
    //
    // The chain is walked iteratively with a visited set, and every frame goes out through the caller's
    // skip and capacity path, so a long chain truncates from the top as Go's does ([P2-3]).
    //
    // A WRAPPER THAT IS THE PANIC SITE IS KEPT (COORD 93c2bdd50b): Go's elideWrapperCalling keeps a
    // wrapper whose callee is gopanic, sigpanic or panicwrap. So a GoWrapper frame that is the site's
    // FIRST Go frame is emitted; every other wrapper keeps the live walk's elision.
    //
    // Named, not folded ([P2-4]): runtime.gopanic is also a real converted method, and a live walk
    // through it (Go code calling it directly) interns a second record for the function.
    // The line at which gopanic calls a deferred function (runtime/panic.go), shared by the Callers splice and the crash
    // traceback's `panic(...)` frame: the `fn()` in gopanic's defer loop at the Go release src/version.props pins
    // (go1.26.10). repoguard's TestRootFrameLinesMatchThePinnedGoRoot derives it from that GOROOT and fails when it moves.
    private const int GopanicCallsDeferredLine = 860;

    // The runtime frames between gopanic and the site, innermost first, as Go's unwinder names them for each kind of panic.
    private static uintptr[] faultFrames(PanicFaultKind kind) => kind switch
    {
        // Go's `(*T).M` wrapper called with a nil *T (builtin.panicwrapRecv raised it, the emitter's marker):
        // gopanic | runtime.panicwrap | (*T).M | owner.
        PanicFaultKind.Panicwrap => [internRootFrame("runtime.panicwrap", "runtime/error.go", 348)],
        PanicFaultKind.Memory =>
        [
            internRootFrame("runtime.panicmem", "runtime/panic.go", 336),
            GOOS == "windows"u8
                ? internRootFrame("runtime.sigpanic", "runtime/signal_windows.go", 393)
                : internRootFrame("runtime.sigpanic", "runtime/signal_unix.go", 931)
        ],
        PanicFaultKind.Divide => [internRootFrame("runtime.panicdivide", "runtime/panic.go", 315)],
        PanicFaultKind.Shift => [internRootFrame("runtime.panicshift", "runtime/panic.go", 307)],
        PanicFaultKind.Bounds =>
        [
            internRootFrame("runtime.panicBounds64", "runtime/panic.go", 236),
            GOARCH == "arm64"u8
                ? internRootFrame("runtime.panicBounds", "runtime/asm_arm64.s", 1770)
                : GOARCH == "loong64"u8
                    ? internRootFrame("runtime.panicBounds", "runtime/asm_loong64.s", 1214)
                    : internRootFrame("runtime.panicBounds", "runtime/asm_amd64.s", 2129)
        ],
        PanicFaultKind.AssertEmpty => [internRootFrame("runtime.panicdottypeE", "runtime/iface.go", 283)],
        PanicFaultKind.AssertMethods =>
        [
            internRootFrame("runtime.panicdottypeE", "runtime/iface.go", 283),
            internRootFrame("runtime.panicdottypeI", "runtime/iface.go", 293)
        ],
        PanicFaultKind.AssertInterface =>
        [
            internRootFrame("runtime.getitab", "runtime/iface.go", 102),
            internRootFrame("runtime.typeAssert", "runtime/iface.go", 482)
        ],
        PanicFaultKind.AssertNil => [internRootFrame("runtime.panicnildottype", "runtime/iface.go", 299)],
        PanicFaultKind.MapAssign => [internRootFrame("runtime.mapassign", "internal/runtime/maps/runtime.go", 208)],
        PanicFaultKind.MapAssignFast32 => [internRootFrame("runtime.mapassign_fast32", "internal/runtime/maps/runtime_fast32.go", 197)],
        PanicFaultKind.MapAssignFast64 => [internRootFrame("runtime.mapassign_fast64", "internal/runtime/maps/runtime_fast64.go", 198)],
        PanicFaultKind.MapAssignFast64Ptr => [internRootFrame("runtime.mapassign_fast64ptr", "internal/runtime/maps/runtime_fast64.go", 376)],
        PanicFaultKind.MapAssignFastStr => [internRootFrame("runtime.mapassign_faststr", "internal/runtime/maps/runtime_faststr.go", 265)],
        PanicFaultKind.CloseNil => [internRootFrame("runtime.closechan", "runtime/chan.go", CloseNilLine)],
        PanicFaultKind.CloseClosed => [internRootFrame("runtime.closechan", "runtime/chan.go", CloseClosedLine)],
        PanicFaultKind.Send =>
        [
            internRootFrame("runtime.chansend", "runtime/chan.go", SendClosedLine),
            internRootFrame("runtime.chansend1", "runtime/chan.go", 161)
        ],
        PanicFaultKind.SendWoken =>
        [
            internRootFrame("runtime.chansend", "runtime/chan.go", SendWokenLine),
            internRootFrame("runtime.chansend1", "runtime/chan.go", 161)
        ],
        PanicFaultKind.SelectOneSend =>
        [
            internRootFrame("runtime.chansend", "runtime/chan.go", SendClosedLine),
            internRootFrame("runtime.selectnbsend", "runtime/chan.go", 785)
        ],
        PanicFaultKind.Select => [internRootFrame("runtime.selectgo", "runtime/select.go", 542)],
        PanicFaultKind.MakeSliceLen =>
        [
            internRootFrame("runtime.panicmakeslicelen", "runtime/slice.go", 30),
            internRootFrame("runtime.makeslice", "runtime/slice.go", MakeSliceLenLine)
        ],
        PanicFaultKind.MakeSliceCap =>
        [
            internRootFrame("runtime.panicmakeslicecap", "runtime/slice.go", 34),
            internRootFrame("runtime.makeslice", "runtime/slice.go", MakeSliceCapLine)
        ],
        PanicFaultKind.MakeChan => [internRootFrame("runtime.makechan", "runtime/chan.go", 88)],
        _ => []
    };

    // Functions that panic at two places (runtime/chan.go, runtime/slice.go).
    private const int CloseNilLine = 416;
    private const int CloseClosedLine = 425;
    private const int SendClosedLine = 226;
    private const int SendWokenLine = 307;
    private const int MakeSliceLenLine = 112;
    private const int MakeSliceCapLine = 114;

    // wanted: how many frames the caller still takes, skipped ones included. A deferred function that asks for its caller while a
    // panic leaves a deep recursion needs one, and every level below it is in the site.
    private static List<uintptr> splicePanic(PanicException panic, long activation, LiveStack live, int runIndex, nint wanted, out uintptr? ownerFrame)
    {
        System.Reflection.MethodBase? owner = null;
        ownerFrame = null;

        for (int j = runIndex + 1; owner is null && live.Has(j); j++)
        {
            if (live[j].GetMethod() is { } liveMethod && isGoSourceFrame(liveMethod))
                owner = liveMethod;
        }

        List<uintptr> spliced = [];
        HashSet<PanicException> visited = new(ReferenceEqualityComparer.Instance);

        for (PanicException? link = panic; link is not null; link = link.Beneath)
        {
            if (!visited.Add(link) || link.SiteOwner != activation || !ReferenceEquals(link.SiteOwnerThread, GoFrame.ThreadToken))
                return [];

            if (spliceableSite(link) is not { } accepted)
                return [];

            (List<StackFrame> site, StackFrame[] raw) = accepted;

            spliced.Add(internRootFrame("runtime.gopanic", "runtime/panic.go", GopanicCallsDeferredLine));

            spliced.AddRange(faultFrames(link.FaultKind));

            // An explicit panic raised inside Go functions the JIT inlined into the faulting frame: their frames, as Go
            // records them (inlinedPanicFrames).
            if (link.FaultKind == PanicFaultKind.Explicit && site.Count > 0 && isFaultingFrame(site[0], raw) &&
                inlinedPanicFrames(site[0].GetMethod()!, site[0].GetILOffset()) is { } inlined)
            {
                foreach ((System.Reflection.MethodBase method, int ilOffset) in inlined)
                    spliced.Add(internInlinedFrame(method, ilOffset));
            }

            if (!link.SiteEndsAtRun)
            {
                // The site ends at the deferring function, and the chain ends with it.
                if (site.Count == 0 || site[^1].GetMethod() != owner)
                    return [];

                int last = Array.LastIndexOf(raw, site[^1]);

                ownerFrame = internCallerFrame(owner!, site[^1], returnAddress: !isFaultingFrame(site[^1], raw), callee: rawCalleeOf(site[^1], raw, ref last));
                site.RemoveAt(site.Count - 1);
                addSite(site, raw);

                return spliced;
            }

            addSite(site, raw);
        }

        return spliced;

        void addSite(List<StackFrame> site, StackFrame[] raw)
        {
            int at = 0;

            foreach (StackFrame siteFrame in site)
            {
                if (spliced.Count >= wanted)
                    return;

                spliced.Add(internCallerFrame(siteFrame.GetMethod()!, siteFrame, returnAddress: !isFaultingFrame(siteFrame, raw), callee: rawCalleeOf(siteFrame, raw, ref at)));
            }
        }
    }

    // One link of a panic chain judged by the rules splicePanic and the crash traceback share: the link's Go site
    // frames (the faulting frame first) and the raw trace they came from, or null when it is a link a splice refuses.
    // Ownership by activation stays the caller's: splicePanic checks the Run it walks, the crash traceback the chain's.
    // printed: a printed stack hides the runtime frames, so a panic with no fault kind passes.
    private static (List<StackFrame> site, StackFrame[] raw)? spliceableSite(PanicException link, bool printed = false)
    {
        if (link.FaultKind == PanicFaultKind.Unmodelled && !printed || link.CrossedRangeFunc)
            return null;

        StackFrame[] raw = link.SiteFrames();
        List<StackFrame> site = goSiteFrames(raw);

        // The second guard: an explicit panic that golib code, not Go source, threw.
        if (link.FaultKind == PanicFaultKind.Explicit && firstMethodOf(raw) is { } thrower && !isGoSourceFrame(thrower, keepWrapper: true))
            return null;

        // THE WRAPPER FRAME, keyed on the EMITTER'S marker, never on names or frame shapes (COORD's check of
        // round 3). A method-expression wrapper as the site's first Go frame is kept only when the wrapper
        // raised the panic itself (RaisedByWrapper: builtin.wrapperRecv/panicwrapRecv on a nil receiver),
        // because Go keeps a wrapper only when its callee is the panic machinery. Any other panic with a
        // wrapper there (a callee the JIT inlined into it, a promoted method's embedded deref) is refused.
        if (site.Count > 0 && isWrapperFrame(site[0].GetMethod()) != link.RaisedByWrapper)
            return null;

        // An INTRINSIFIED atomic on a nil address: Go's intrinsic faults with no frame of its own, while a
        // call through a func value keeps the frame, and a run cannot tell the two apart (COORD's check of
        // round 3), so a fault whose first site frame is one of them is refused.
        if (link.FaultKind == PanicFaultKind.Memory && site.Count > 0 && isIntrinsifiedAtomic(site[0].GetMethod()))
            return null;

        // An explicit panic from a function Go replaces with an INTRINSIC on amd64: Go's frames are the
        // intrinsic's runtime frames (panicdivide, panicoverflow), not the Go source's, so it is refused.
        if (link.FaultKind == PanicFaultKind.Explicit && site.Count > 0 && isPanickingIntrinsic(site[0].GetMethod()))
            return null;

        // A nil receiver box dereferenced inside a go2cs-gen interface ADAPTER: Go answers panicwrap when the
        // call is dispatched and panicmem/sigpanic when its compiler devirtualizes it, which a run cannot
        // know, so it is refused.
        if (link.FaultKind == PanicFaultKind.Memory && adapterBeforeFirstGoFrame(raw))
            return null;

        // A site that a Run caught first, a deferred call of its own having raised the panic: only the nil-func thunk, the
        // thunk of `defer panic(v)`, a Go function or method that was deferred itself, or a Go func literal handed
        // straight to defer, which raised the panic itself or through its callees, Go's `main.main.func1` and `panic(...)`
        // above the deferring function. The deferred call's frame is the last Go frame of that first stretch; for a
        // compiler-generated method, the converter's closure record is what tells a literal from a converter thunk, which Go
        // elides (isRecordedDeferredClosure). What ExtendSite added below that stretch is judged frame by frame, as the live
        // stack is.
        if (link.CaughtFirstByARun)
        {
            StackFrame[] first = link.SiteTrace?.GetFrames() ?? [];
            List<StackFrame> called = goSiteFrames(first);

            if (!(called.Count == 0 && link.FaultKind == PanicFaultKind.Memory && firstMethodOf(first) == GoFrame.NilDeferredCallMethod) &&
                !(called.Count > 0 && isDeclaredMethodOrDeferredClosure(called[^1].GetMethod()!)) &&
                !isDeferredPanicThunk(link, called))
                return null;
        }

        return (site, raw);
    }

    // Whether a deferred call's frame is Go's own: a method with a declared name, or a func literal, which carries its Go
    // name or has a record. Any other lambda may be a converter's wrapper around the call, which Go does not show.
    private static bool isDeclaredMethodOrDeferredClosure(System.Reflection.MethodBase method) =>
        !method.Name.Contains('<', StringComparison.Ordinal) || goFuncLiteral(method) is not null || isRecordedDeferredClosure(method);

    // A trace's Go frames, the faulting one first, which is kept though it is a wrapper or a thunk: its callee is the panic.
    private static List<StackFrame> goSiteFrames(StackFrame[] raw)
    {
        List<StackFrame> site = [];

        foreach (StackFrame siteFrame in raw)
        {
            System.Reflection.MethodBase? siteMethod = siteFrame.GetMethod();

            if (siteMethod is not null && (isGoSourceFrame(siteMethod) || site.Count == 0 && isGoSourceFrame(siteMethod, keepWrapper: true)))
                site.Add(siteFrame);
        }

        return site;
    }

    // `defer panic(v)`: the converter's thunk is the whole of the site, and it raised the panic itself. Go compiles the
    // statement into a deferwrap closure, a wrapper that its tracebacks elide except where its callee is the panic
    // machinery, which is here (elideWrapperCalling).
    private static bool isDeferredPanicThunk(PanicException link, List<StackFrame> site) =>
        link.FaultKind == PanicFaultKind.Explicit && site.Count == 1 && site[0].GetMethod() is { } thunk && isRecordedThunk(thunk);

    // Go's amd64 intrinsics whose Go source panics (cmd/compile/internal/ssagen/intrinsics.go, go1.24.13):
    // math/bits.Div64, and Div, its alias on amd64. Their panic(divideError)/panic(overflowError) never runs;
    // the intrinsic raises through runtime.panicdivide/panicoverflow. Div32 is NOT intrinsified, so its
    // Go-source panic keeps its frame (gopanic | math/bits.Div32), as Go's does. Matched by declaring type
    // and name because runtime cannot reference math/bits.
    private static bool isPanickingIntrinsic(System.Reflection.MethodBase? method) =>
        method is { Name: "Div64" or "Div", DeclaringType.FullName: "go.math.bits_package" };

    private static bool isWrapperFrame(System.Reflection.MethodBase? method) =>
        method is not null && method.IsDefined(typeof(GoWrapperAttribute), inherit: false);

    // In a generic function, a method value or method expression that depends on the type parameters is a function of that
    // one, `g[...].func2`: Go leaves its frame out as it does a wrapper's, and its position is the line it is written on.
    private static bool isAutogeneratedWrapper(System.Reflection.MethodBase method)
    {
        if (method.GetCustomAttributes(typeof(GoWrapperAttribute), inherit: false) is not [GoWrapperAttribute wrapper])
            return false;

        int number = wrapper.GoName.LastIndexOf(".func", StringComparison.Ordinal);

        return number < 0 || !wrapper.GoName.Contains("[...]", StringComparison.Ordinal) ||
            wrapper.GoName.AsSpan(number + ".func".Length).ContainsAnyExcept("0123456789.");
    }

    // Go's intrinsified atomics (cmd/compile's intrinsics.go): internal/runtime/atomic wholesale, and
    // sync/atomic's Load/Store/Swap/CompareAndSwap/Add/And/Or functions except the *Pointer forms, which Go
    // does not intrinsify (their frame stays, as it does here). Keyed by declaring type and name because
    // runtime cannot reference sync/atomic; a refusal, never a model. A method of an atomic type sits in that
    // type's holder (`go.sync.atomicᴛInt32`), which belongs to the package as its package class does.
    private static bool isIntrinsifiedAtomic(System.Reflection.MethodBase? method)
    {
        if (method?.DeclaringType?.FullName is not { } type)
            return false;

        if (isPackageClassOrHolder(type, "go.@internal.runtime.atomic") || isPackageClassOrHolder(type, "go.internal.runtime.atomic"))
            return true;

        if (!isPackageClassOrHolder(type, "go.sync.atomic") || method.Name.EndsWith("Pointer", StringComparison.Ordinal))
            return false;

        return method.Name.StartsWith("Load", StringComparison.Ordinal) || method.Name.StartsWith("Store", StringComparison.Ordinal) ||
               method.Name.StartsWith("Swap", StringComparison.Ordinal) || method.Name.StartsWith("CompareAndSwap", StringComparison.Ordinal) ||
               method.Name.StartsWith("Add", StringComparison.Ordinal) || method.Name.StartsWith("And", StringComparison.Ordinal) ||
               method.Name.StartsWith("Or", StringComparison.Ordinal);
    }

    // Whether a type's full name is a package's class (`go.sync.atomic_package`) or one of its method holders
    // (`go.sync.atomicᴛInt32`), given the package class's full name without its `_package` suffix.
    private static bool isPackageClassOrHolder(string typeFullName, string package) =>
        typeFullName.StartsWith(package, StringComparison.Ordinal) &&
        (typeFullName.AsSpan(package.Length) is "_package" || typeFullName.AsSpan(package.Length).StartsWith("ᴛ", StringComparison.Ordinal));

    // Whether a go2cs-gen interface adapter frame lies between the throw and the site's first Go frame.
    private static bool adapterBeforeFirstGoFrame(StackFrame[] frames)
    {
        foreach (StackFrame frame in frames)
        {
            if (frame.GetMethod() is not { } method)
                continue;

            if (method.DeclaringType is { } declaring && typeof(IGoAdapter).IsAssignableFrom(declaring))
                return true;

            if (isGoSourceFrame(method, keepWrapper: true))
                return false;
        }

        return false;
    }

    private static System.Reflection.MethodBase? firstMethodOf(StackFrame[] frames)
    {
        foreach (StackFrame frame in frames)
        {
            if (frame.GetMethod() is { } method)
                return method;
        }

        return null;
    }

} partial class runtimeᴛFrames {

    // Frames.Next expands the next recorded PC into a Frame. The auto body resolves PCs through
    // findfunc's linker-built funcInfo tables, which have no managed form; the records minted by
    // Callers carry the same answers (Function in Go's spelling, File, Line). A PC this runtime
    // never minted resolves like Go's !funcInfo.valid() — skipped, not fatal. Entry is the start of
    // the call site's span: entry points are not distinct from call SITES in the token model, so two
    // sites in one function report two entries where Go reports one (named, not modeled).
    //
    // Frame.Func and Frame.startLine (census A2, D3; COORD 2026-09-28, reopening the semantic bill's
    // "Frame.Func unchanged"): Go leaves Func nil ONLY for an inlined frame, and go2cs keeps Go's function
    // boundaries one-for-one, so no frame is inlined and every Go frame carries its function's interned
    // *Func (frameFunc). startLine is the function's `func` keyword line (goFunctionStartLine), or a root
    // frame's declaration line at its pinned release (rootFunctionStartLine).
    [GoRecv] public static (Frame frame, bool more) Next(this ref Frames ci)
    {
        while (len(ci.callers) > 0)
        {
            uintptr pcToken = ci.callers[0];
            ci.callers = ci.callers[1..];

            CallerFrameRecord? record = callerFrameRecord(pcToken);

            if (record is null or { Hidden: true })
                continue;

            // Go's own step: a recorded PC is a RETURN pc, "the start of the instruction following
            // the call", so Frames.Next reports the call pc one before it. Consumers add the 1 back
            // (expandFrames, pprof's expandInlinedFrames), and the span keeps both inside the site.
            uintptr entry = frameEntry(pcToken);
            uintptr callPC = pcToken > entry ? pcToken - 1 : pcToken;

            Frame frame = new()
            {
                PC = callPC,
                Func = frameFunc(record.Function, entry),
                Function = record.Function,
                File = record.File,
                Line = record.Line,
                startLine = record.StartLine != 0 ? record.StartLine : rootFunctionStartLine(record.Function),
                Entry = entry
            };

            return (frame, moreCallerFrames(ci.callers));
        }

        return (default!, false);
    }

} partial class runtime_package {

    // True when another Callers-minted PC remains — the precise "more" Go's two-frame prefetch
    // computes (a trailing foreign PC does not promise a Frame that will never come).
    internal static bool moreCallerFrames(slice<uintptr> callers)
    {
        for (nint i = 0; i < len(callers); i++)
        {
            if (callerFrameRecord(callers[i]) is { Hidden: false })
                return true;
        }

        return false;
    }

    // The Go-frame test (see Callers). The frame's TOP-LEVEL declaring scope must be a
    // `<pkg>_package` class or a receiver type's method holder (`<pkg>ᴛ<Type>`, [GoMethodHost]) in
    // namespace `go` — covering the package class itself, the struct types nested in it, a method's
    // holder, and a function literal's display class — and the method must not be
    // go2cs machinery: a generated adapter (IGoAdapter, dispatch plumbing), a go2cs-gen
    // synthesized member (RecvGenerator's ж-forwarders carry [GeneratedCode("go2cs-gen", …)]), or a
    // [StackTraceHidden] linkname forwarder.
    // Everything outside a package class — golib, the BCL, the test-host runtime — is not Go
    // code and never counts. keepWrapper admits a method-expression wrapper, which only splicePanic
    // asks for: the one place Go keeps a wrapper frame is directly beneath the panic machinery.
    //
    // The answer is a property of the METHOD, so it is computed once per method: every capture asks it
    // of every frame on the stack, and the test below is four reflection lookups (measured: it was most
    // of what a runtime.Callers cost once capture stopped symbolizing).
    private static bool isGoSourceFrame(System.Reflection.MethodBase method, bool keepWrapper = false) =>
        (keepWrapper ? s_goSourceFramesKeepingWrappers : s_goSourceFrames).GetOrAdd(method, keepWrapper
            ? static m => classifyGoSourceFrame(m, keepWrapper: true)
            : static m => classifyGoSourceFrame(m, keepWrapper: false));

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, bool> s_goSourceFrames = new();
    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, bool> s_goSourceFramesKeepingWrappers = new();

    // A method whose attributes cannot be read is no converted function: one of them is of an assembly that is not
    // beside the program, which none of golib's and .NET's is, and .NET resolves every attribute of a method to find
    // one. It is the program's own C# (hostFrameName); an exception here would lose the crash report it is asked for.
    private static bool classifyGoSourceFrame(System.Reflection.MethodBase method, bool keepWrapper)
    {
        try
        {
            return goSourceFrameByItsMarks(method, keepWrapper);
        }
        catch (Exception)
        {
            return false;
        }
    }

    private static bool goSourceFrameByItsMarks(System.Reflection.MethodBase method, bool keepWrapper)
    {
        Type? declaring = method.DeclaringType;

        if (declaring is null)
            return false;

        if (typeof(IGoAdapter).IsAssignableFrom(declaring))
            return false;

        // What runs a converted program's initialization and then its main: the generated driver of each package, and
        // the C# entry point, `Main` (go2cs-gen's MainEntryGenerator).
        if (isInitDriver(method) || method.Name == "Main" && method == method.Module.Assembly.EntryPoint)
            return false;

        // A converted //go:linkname or assembly-trampoline forwarder (the converter marks it): Go binds
        // the pull to the target's symbol, so no frame of the puller exists.
        if (method.IsDefined(typeof(System.Diagnostics.StackTraceHiddenAttribute), inherit: false))
            return false;

        // An async twin (M:N) is a Go frame exactly when the function it was generated from is. A suffix-form method's
        // Go-named forwarder is [StackTraceHidden], and the twin generator gives it a twin of its own (`Nameꞏtwin`, awaiting
        // the body's `Name⁔ꞏtwin`), which runs as its state machine's MoveNext. That MoveNext carries none of the marks
        // above, so the twin is judged by its stamp's origin: Go has one frame for the method, its body's. A twin of other
        // machinery (a go2cs-gen ж-overload forwarder) is dropped by the same rule. An origin is never itself a MoveNext.
        if (goTwinOrigin(method) is { } twinOrigin && !isGoSourceFrame(twinOrigin, keepWrapper))
            return false;

        foreach (object attribute in method.GetCustomAttributes(typeof(System.CodeDom.Compiler.GeneratedCodeAttribute), inherit: false))
        {
            if (attribute is System.CodeDom.Compiler.GeneratedCodeAttribute generated && generated.Tool == "go2cs-gen")
                return false;
        }

        if (isShapeWitnessMember(method, declaring) || isMethodSetLambda(method))
            return false;

        // An sstring twin's canonical value delegate (its lambda carries GoTwinForwarderAttribute) is
        // the same kind of machinery: a call through it shows the frames a direct call shows. The
        // twin's @string forwarder is go2cs-gen output, skipped by the check above
        // (docs/phase4/DESIGN-sstring-twin-pilot.md §3.4).
        if (method.IsDefined(typeof(GoTwinForwarderAttribute), inherit: false))
            return false;

        // A method-expression WRAPPER is elided, as Go's tracebackPCs elides a wrapper whose callee
        // is an ordinary function (elideWrapperCalling). A live walk only ever sees that case: Go
        // keeps the wrapper only when its callee is the panic machinery, which no live frame is
        // (splicePanic passes keepWrapper for the spliced site's first frame).
        if (!keepWrapper && method.IsDefined(typeof(GoWrapperAttribute), inherit: false))
            return false;

        // M:N (A2). A twin is two methods to the CLR: the stub that starts its state machine and
        // the state machine's MoveNext, which holds the body. Go has one function there, so the stub is no
        // frame; MoveNext is the frame (goTwinFrameName). The stub of a literal written in a twin
        // (`<outerꞏtwin>b__X`) is the same case; a literal there that is not async is one method and stays.
        if (method.Name.Contains(TwinSuffix, StringComparison.Ordinal) && method.IsDefined(typeof(AsyncStateMachineAttribute), inherit: false))
            return false;

        Type topLevel = declaring;

        while (topLevel.DeclaringType is not null)
            topLevel = topLevel.DeclaringType;

        string? ns = topLevel.Namespace;

        if (ns is null || (ns != "go" && !ns.StartsWith("go.", StringComparison.Ordinal)))
            return false;

        // A method's frame is declared in the holder of its receiver type, beside the package class.
        if (!topLevel.Name.EndsWith("_package", StringComparison.Ordinal) && !GoMethodHostAttribute.IsHost(topLevel))
            return false;

        // A go/defer THUNK is elided as a wrapper is: Go's deferwrap/gowrap closure (isRecordedThunk).
        return keepWrapper || !isRecordedThunk(method);
    }

    // A call through a type parameter that C# cannot constrain, `p.Info(msg)` with `P interface{ *E; Sink }`, goes through a shape
    // witness: a struct in package_info.cs whose static `Info(self, msg) => self.Info(msg)` implements a static abstract member. Go
    // calls the method itself. No Go method is a static member of a struct: each is an extension method of a static class.
    private static bool isShapeWitnessMember(System.Reflection.MethodBase method, Type declaring)
    {
        if (!method.IsStatic || !declaring.IsValueType || declaring.DeclaringType is null)
            return false;

        foreach (Type implemented in declaring.GetInterfaces())
        {
            foreach (System.Reflection.MemberInfo member in implemented.GetMember(method.Name, System.Reflection.MemberTypes.Method, System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic))
            {
                if (member is System.Reflection.MethodInfo { IsAbstract: true })
                    return true;
            }
        }

        return false;
    }

    // The func that reflect hands out for a method is a lambda of the method set that go2cs-gen writes for the type (IGoMethodSet), and a
    // lambda does not carry the mark of the code it stands in. Go calls the method itself.
    private static bool isMethodSetLambda(System.Reflection.MethodBase method) =>
        method.Name.StartsWith('<') && method.Name.Contains($"{nameof(IGoMethodSet)}.{nameof(IGoMethodSet.ᴛMethod)}>", StringComparison.Ordinal);

    // Whether a converted lambda is a go/defer THUNK, the converter's wrapper around a go or defer call
    // (`defer(() => where("x"), ref ᒐ)`). Go compiles such a call into a deferwrap/gowrap closure marked as a
    // wrapper, which tracebackPCs elides, so the deferring function names the deferred call's caller at its
    // deferreturn line; a thunk counted as a Go frame named itself instead, at the go or defer statement's line
    // (behavioral LineMarkerDeferEndTC0, seat #42). The file's GoPositionMap record lists each thunk by its
    // body's (line, column), the lambda's first sequence point, which a Go func literal never shares.
    //
    // THE ONE SYMBOL READ AT CAPTURE. The position is in the PDB, and the elision has to be decided where the
    // frame is counted. It is asked only of a compiler-generated lambda in an assembly that records a thunk,
    // read once per method (the classification is cached), so an assembly with no thunk opens nothing and a
    // capture over any other frame stays a pc capture (LazyCallersTests).
    private static bool isRecordedThunk(System.Reflection.MethodBase method)
    {
        if (!method.Name.Contains(">b__", StringComparison.Ordinal))
            return false;

        System.Reflection.Assembly? assembly = method.DeclaringType?.Assembly ?? method.Module.Assembly;

        if (assembly is null)
            return false;

        Dictionary<string, GoPositionMapRecord>? records;

        lock (s_positionMapLock)
        {
            if (!s_positionMaps.TryGetValue(assembly, out records))
            {
                records = readGoPositionMaps(assembly);
                s_positionMaps[assembly] = records;
            }
        }

        bool anyThunk = false;

        foreach (GoPositionMapRecord candidate in records.Values)
        {
            if (candidate.HasThunks)
            {
                anyThunk = true;
                break;
            }
        }

        if (!anyThunk)
            return false;

        (string? file, int line, int column) = methodSourceStart(method);

        if (file is null || line <= 0)
            return false;

        return goPositionMapRecord(method, goSourcePath(file)) is { HasThunks: true } record && record.IsThunkSite(line, column);
    }

    // Whether a converted lambda is a Go func literal handed straight to defer (`defer func() { r := recover(); panic(r)
    // }()`, emitted `defer(() => { ... }, ref ᒐ)`). Such a closure has no deferring frame of its own, so a panic it raises
    // is first caught by the deferring function's GoFrame.Run, exactly like a panic a converter thunk raises; Go prints
    // the closure's frame and elides the thunk, and only the converter knows which lambda is which. Its file's
    // GoPositionMap record lists each such closure by its lambda's first sequence point (GoPositionMapAttribute.Closures).
    // Read only when a panic chain is spliced, never at capture: an assembly with no closure record, or with no symbol
    // file to read the lambda's position from, answers false, and the chain keeps its refusal.
    private static bool isRecordedDeferredClosure(System.Reflection.MethodBase? method)
    {
        if (method is null || !method.Name.Contains(">b__", StringComparison.Ordinal))
            return false;

        System.Reflection.Assembly? assembly = method.DeclaringType?.Assembly ?? method.Module.Assembly;

        if (assembly is null)
            return false;

        Dictionary<string, GoPositionMapRecord>? records;

        lock (s_positionMapLock)
        {
            if (!s_positionMaps.TryGetValue(assembly, out records))
            {
                records = readGoPositionMaps(assembly);
                s_positionMaps[assembly] = records;
            }
        }

        bool anyClosure = false;

        foreach (GoPositionMapRecord candidate in records.Values)
        {
            if (candidate.HasClosures)
            {
                anyClosure = true;
                break;
            }
        }

        if (!anyClosure)
            return false;

        (string? file, int line, int column) = methodSourceStart(method);

        if (file is null || line <= 0)
            return false;

        return goPositionMapRecord(method, goSourcePath(file)) is { HasClosures: true } record && record.IsDeferredClosureSite(line, column);
    }

    // Interns one observed call site to its process-lifetime token -- the managed spelling of "a PC":
    // stable for the process lifetime, distinct per call site, equal on every recurrence, so pc-equality
    // comparisons behave as they do in Go. Token 0 stays invalid, matching Go's zero-pc sentinel. The
    // key is CallSiteKey, and NOTHING here symbolizes: the record is filled when its token is first read
    // (CallerFrameRecord.Resolve).
    //
    // `returnAddress` says the frame is suspended in a CALL -- true of every frame a live walk sees and
    // of every frame of a panic site but its innermost, the faulting instruction. Go resolves such a
    // PC at pc-1, the call instruction, so its line is the line of the call; see returnSiteILOffset for
    // why the CLR's own answer is not that line under the full-opt JIT. The key carries the mode, so one
    // IL offset seen both ways is two sites. `callee` is the raw frame directly inside this one (the method
    // this frame is suspended calling, or its generated forwarder), null where none is known; see
    // suspendedAtReportedCall. It joins the key too: one reported offset can be either kind of mapping.
    // When the reported offset is not itself the call, the callee is kept for Resolve to settle the call
    // by (calleeSettledCallSite) wherever a call of it follows that offset: the test here reads the IL
    // only, because the statement bounds the settling needs come from the symbol file, which a capture
    // never opens (LazyCallersTests).
    //
    // THE HOT PATH IS ONE LOOKUP. What the callee says about a site (suspendedAtReportedCall, callsCalleeAfter)
    // is a function of the method, the offset and the callee, so it is computed the FIRST time that triple is
    // seen and never again: the observed triple maps straight to its token. Computed on every capture, the
    // callee tests made runtime.Callers 30% slower (measured 2026-10-20, windows, Release, a depth-8 stack:
    // 4.4-4.6 -> 5.8-6.0 us). The token itself is the CANONICAL site's, which carries the callee only where
    // it settles a call, so callees that settle nothing (a virtual call's implementations, an inlined
    // callee's caller) still share one token, as Go's one PC.
    private static uintptr internCallerFrame(System.Reflection.MethodBase method, StackFrame frame, bool returnAddress = true, System.Reflection.MethodBase? callee = null)
    {
        int ilOffset = frame.GetILOffset();
        bool nativeOffset = ilOffset < 0 && !System.Runtime.CompilerServices.RuntimeFeature.IsDynamicCodeSupported;
        int offset = nativeOffset ? frame.GetNativeOffset() : ilOffset;
        ObservedSite observed = new(method.MethodHandle, offset, nativeOffset, returnAddress, returnAddress ? callee : null);

        lock (s_callerTableLock)
        {
            if (s_observedSiteTokens.TryGetValue(observed, out nuint seen))
                return seen;
        }

        // First sight of this site with this callee: read what the callee settles (the IL only), outside the lock.
        bool atReportedCall = returnAddress && callee is not null && suspendedAtReportedCall(method, ilOffset, callee);
        System.Reflection.MethodBase? settlingCallee = returnAddress && callee is not null && !atReportedCall && callsCalleeAfter(method, ilOffset, callee) ? callee : null;
        if (returnAddress && callee is not null && !atReportedCall && settlingCallee is null && invokedCallSite(method, ilOffset, callee) is >= 0 and var invoked) (ilOffset, offset, atReportedCall) = (invoked, invoked, true);
        CallSiteKey key = new(method.MethodHandle, offset, nativeOffset, returnAddress, atReportedCall, settlingCallee);
        lock (s_callerTableLock)
        {
            if (!s_callSiteTokens.TryGetValue(key, out nuint token))
            {
                s_callerRecords.Add(new CallerFrameRecord { Method = method, ILOffset = ilOffset, ReturnAddress = returnAddress, SuspendedAtReportedCall = atReportedCall, Callee = settlingCallee });
                // The middle of the new site's span; never 0, so Go's zero-pc sentinel stays invalid.
                token = callerSpanStart(s_callerRecords.Count - 1) + ((nuint)1 << (CallerSpanShift - 1));
                s_callSiteTokens[key] = token;
            }

            s_observedSiteTokens[observed] = token;
            return token;
        }
    }

    // The method of the raw frame directly inside `siteFrame` in `raw` (the frame it is suspended calling),
    // or null when `siteFrame` is the innermost or is not in `raw`. The search starts at `at` and leaves it at the frame: a
    // site's frames stand in raw's order, so all of them are found in one pass, however deep the panic was.
    private static System.Reflection.MethodBase? rawCalleeOf(StackFrame siteFrame, StackFrame[] raw, ref int at)
    {
        while (at < raw.Length && !ReferenceEquals(raw[at], siteFrame))
            at++;

        return at > 0 && at < raw.Length ? raw[at - 1].GetMethod() : null;
    }

    // Whether a panic site's frame is the exception's TOP frame -- the faulting instruction (a throw, a
    // null dereference), whose offset is exact and is not a return address. Every other site frame,
    // including a Go frame beneath a filtered golib helper that raised the panic, is suspended in a call.
    private static bool isFaultingFrame(StackFrame siteFrame, StackFrame[] raw) =>
        raw.Length > 0 && ReferenceEquals(siteFrame, raw[0]);

    // RETURN-SITE RESOLUTION. A non-leaf frame is suspended in a call; Go names the line of that call
    // (pc-1). The CLR resolves the frame's return address to the IL offset of the LAST JIT mapping at or
    // before it, and the full-opt JIT -- the Release TieredCompilation=0 default -- keeps no per-statement
    // boundaries, so the last mapping before a call is routinely the PREVIOUS call's. Measured
    // 2026-10-01 on internal/godebug's TestBisectTestCase (calls to Value at IL 21/45/69/93/117, each
    // statement's compare call at 37/61/85/109/133): TC0 frames read 11/37/61/85/109 -- the previous
    // statement's call, so every line was one early (TestCmdBisect: have 145-147, want 146-148) -- while
    // tier-0 read 20/44/68/92/116, the instruction before each call.
    //
    // Which call, then, depends on what kind of mapping was found. A STATEMENT BOUNDARY (the offset is a
    // sequence point's start) means the frame is inside that statement, so the suspended call is the first
    // call-like instruction AT OR AFTER it -- including the boundary itself when the statement IS a call
    // (`f()` as a statement, a package var initializer): measured in the layout A/B, resolving strictly
    // after there moved runtime/pprof's TestMemoryProfiler frames and runtime's TestLineNumber one call
    // LATE. Any other mapping is a previous CALL's record, so the suspended call is the first one STRICTLY
    // after it. godebug's TC0 offsets read both kinds: 11 (a boundary, -> 21) and 37 (a call, -> 45); its
    // tier-0 offset 20 is a boundary (-> 21). A miss that lands on another call of the same statement
    // names the same line.
    //
    // Two limits, stated. (1) "Previous" is in NATIVE order, so where block layout departs from IL order
    // the next IL call may not be the suspended one; the gates measured the line-attribution rows at TC0
    // with and without this. (2) Under NativeAOT a method has no IL body to read (GetMethodBody returns
    // null or throws), and the frame keeps the CLR's own line, today's answer.
    private static int returnSiteILOffset(System.Reflection.MethodBase method, int ilOffset)
    {
        if (ilOffset < 0)
            return -1;

        int[]? calls = callSiteOffsets(method);
        int[]? statements = sequencePointOffsets(method);

        if (calls is null || statements is null)
            return -1;

        bool boundary = Array.BinarySearch(statements, ilOffset) >= 0;
        int index = Array.BinarySearch(calls, boundary ? ilOffset : ilOffset + 1);

        if (index < 0)
            index = ~index;

        return index < calls.Length ? calls[index] : -1;
    }

    // THE REPORTED CALL ITSELF. returnSiteILOffset reads a reported offset that is not a statement boundary
    // as a PREVIOUS call's record, which is the CLR's usual answer. It is not the only one: when the last
    // call-like IL instruction before the suspended call in its statement is a value-type `newobj` (a struct
    // literal `P{1, 2}`, or the params wrapper of a variadic call), the CLR reports the SUSPENDED call's own
    // offset, under the tiered and the full-opt JIT alike. "Strictly after" then skips to the next
    // statement's first call, and the caller's line lands one statement late (logrus's
    // TestNestedLoggingReportsCorrectCaller at `llog.Info(looksDeliciousˢ)`; measured 2026-10-06 on a probe
    // whose struct-arg and one-literal-variadic shapes, method and plain function alike, read the next
    // statement while a literal argument with no `newobj` read right).
    //
    // The IL alone cannot tell the two readings apart; the CALLEE can. The frame is suspended calling the
    // method of the raw frame directly inside it, so when the call at the reported offset targets that
    // method (or, for a virtual or interface call, a method of the same name the callee implements), the
    // reported offset IS the suspended call. Anything else, including a callee the JIT inlined away and so
    // left no frame for, keeps returnSiteILOffset's reading.
    private static bool suspendedAtReportedCall(System.Reflection.MethodBase method, int ilOffset, System.Reflection.MethodBase callee)
    {
        if (ilOffset < 0 || callSiteOffsets(method) is not { } calls || Array.BinarySearch(calls, ilOffset) < 0)
            return false;

        return callTarget(method, ilOffset) is { } target && targetsCallee(target, callee);
    }

    // Whether a call naming `target` is a call of `callee`, the method of the raw frame it is suspended in.
    private static bool targetsCallee(System.Reflection.MethodBase target, System.Reflection.MethodBase callee)
    {
        if (target.Module == callee.Module && target.MetadataToken == callee.MetadataToken)
            return true;

        // A call names a Go-named forwarder; where the JIT inlines it, the frame is its suffix-form body.
        if (target is System.Reflection.MethodInfo forwarder && glyphBodyOf(forwarder) is { } body &&
            body.Module == callee.Module && body.MetadataToken == callee.MetadataToken)
            return true;

        // A call names a RecvGenerator `this ж<T>` overload of a pointer-receiver method, and the frame inside it is the
        // method it forwards to: the Go-named `this ref T` forwarder, or that forwarder's suffix-form body where the JIT
        // inlined the forwarder (goRecvForwardee answers the body when there is one). log/slog's TestCallDepth: a
        // `logger.Log(...)` call on a `ж<Logger>` reported its own offset, which this test did not relate to the
        // `ref Logger` forwarder frame, so the line fell to the next statement at TieredCompilation=0.
        if (goRecvForwardee(target) is { } forwardee &&
            ((forwardee.Module == callee.Module && forwardee.MetadataToken == callee.MetadataToken) ||
             (callee is System.Reflection.MethodInfo calleeForwarder && glyphBodyOf(calleeForwarder) is { } calleeBody &&
              calleeBody.Module == forwardee.Module && calleeBody.MetadataToken == forwardee.MetadataToken)))
            return true;

        // A virtual or interface call names the slot; the frame is the override or the implementation.
        return (target.IsVirtual || target.IsAbstract) &&
            (callee.Name == target.Name || callee.Name.EndsWith("." + target.Name, StringComparison.Ordinal));
    }

    // Whether a call of `callee` follows `ilOffset` in the method's IL: the capture's test for keeping the callee
    // for Resolve (calleeSettledCallSite). The IL only, so it opens no symbol file.
    private static bool callsCalleeAfter(System.Reflection.MethodBase method, int ilOffset, System.Reflection.MethodBase callee)
    {
        if (ilOffset < 0 || callSiteOffsets(method) is not { } calls)
            return false;

        int index = Array.BinarySearch(calls, ilOffset);

        for (int i = index < 0 ? ~index : index; i < calls.Length; i++)
        {
            if (callTarget(method, calls[i]) is { } target && targetsCallee(target, callee))
                return true;
        }

        return false;
    }

    // THE CALL THE FRAME IS SUSPENDED IN, settled at Resolve by the callee, or -1 when the callee settles
    // nothing and returnSiteILOffset's reading stands. The reported offset being a call of the callee is
    // settled at capture (suspendedAtReportedCall); this settles the other case: returnSiteILOffset names a
    // call that does NOT target the callee, so it cannot be the suspended one, and the reported offset's
    // statement holds exactly ONE call of the callee at or after that offset. That call it is.
    //
    // This is the optimized JIT inside an expression that keeps a value on the evaluation stack from one call
    // to the next (a method chain `a.F().G().H()`), which has no mapping between its calls: every frame
    // suspended in the chain reports the chain's first offset, and "the first call after" named the box the
    // chain starts from, not the call. Measured 2026-10-20 on CallerLineMultiLine's S1 (Release, TC0 and
    // tiered alike): Main reported IL 0xB1 for the call of Done at 0xD7, the line read the statement's first
    // (89) where Go's is the call's (92); Debug reported 0xDB, the call itself.
    //
    // NEVER A GUESS: two or more calls of the callee after the reported offset (the chain's Add, Add, Add)
    // cannot be told apart from that offset, and keep returnSiteILOffset's answer, as before. A callee the
    // JIT inlined away left no frame, so its caller's frame names a callee no call here targets: unsettled.
    // A statement that settles nothing -- no call of the callee, the stack-held local's case, or two, a
    // statement of several regions -- hands the frame to regionSettledCallSite, which reads the JIT's own.
    //
    // THE DEFERRING FRAME is settled across the whole method, not one statement. A frame suspended calling
    // GoFrame.Run is a deferred call's caller, running its finally (Go's deferreturn), and the JIT can report
    // it at IL offset 0, outside any statement that holds the call. Measured 2026-10-29 on linux, Release: at
    // TieredCompilation=0 for a method-group defer (`defer(where, s, ref ᒐ)`), and under tiering for every
    // deferring method of the behavioral LineMarkerDeferEndTC0; the line read the function's first statement
    // where Go's is its closing brace or executed return. A method holds exactly ONE call of Run, the
    // converter's `finally { ᒐ.Run(); }`, so that call it is; a method with two settles nothing.
    private static int calleeSettledCallSite(System.Reflection.MethodBase method, int ilOffset, System.Reflection.MethodBase callee)
    {
        int candidate = returnSiteILOffset(method, ilOffset);

        if (candidate < 0 || callTarget(method, candidate) is not { } named || targetsCallee(named, callee))
            return -1;

        if (callSiteOffsets(method) is not { } calls || sequencePointOffsets(method) is not { Length: > 0 } statements)
            return -1;

        if (callee == GoFrame.RunMethod)
        {
            int only = -1;

            foreach (int call in calls)
            {
                if (callTarget(method, call) is not { } target || !targetsCallee(target, callee))
                    continue;

                if (only >= 0)
                    return -1;

                only = call;
            }

            return only;
        }

        int index = Array.BinarySearch(statements, ilOffset);

        if (index < 0)
            index = ~index - 1;

        int end = index >= 0 && index + 1 < statements.Length ? statements[index + 1] : int.MaxValue;
        int found = -1;

        foreach (int call in calls)
        {
            if (call < ilOffset || call >= end || callTarget(method, call) is not { } target || !targetsCallee(target, callee))
                continue;

            // Two calls of the callee: the statement cannot tell them apart, but the JIT's region may.
            if (found >= 0)
            {
                found = -1;
                break;
            }

            found = call;
        }

        return found >= 0 ? found : regionSettledCallSite(method, ilOffset, candidate, callee, calls);
    }

    // THE STACK-HELD LOCAL. Where the optimizing C# compiler keeps a local on the evaluation stack (`dup` where a local
    // would be `ldloc`), no statement boundary is stack-empty, and the JIT maps only its OWN boundaries (ilBoundaryOffsets):
    // a frame suspended in a call reports the instruction after the previous VOID call, which can be a whole statement
    // before the call, so the statement settle above finds nothing. Measured 2026-10-31 (windows, Release) on the behavioral
    // CallerLineStackLocal and CallerLineCallSite: the C# compiler holds the local only where nothing pins it -- one u8
    // literal anywhere in the method kept it in a slot -- and every frame read the previous statement's line.
    //
    // The suspended call lies between the reported offset and the next boundary, so where that region holds exactly ONE
    // call of the callee, that call it is. It fires only where today's reading is PROVABLY wrong: it names a direct `call`
    // of another method, and the statement settle found nothing -- no call of the callee, or two (a statement of several
    // regions: CallerLineMultiLine's pkgSlice stores each element with the stack empty after it, so each is a region of
    // its own though the statement holds every call). Anything indirect keeps today's reading -- a
    // virtual or interface call, a calli or a delegate Invoke, named today or anywhere in the region, may be the callee's
    // frame or hide it -- and so do a callee frame no call can name (a dynamic method or an IL stub), and zero or two
    // calls of the callee in the region. Unique match is not a heuristic: ambiguity is never broken by distance or order.
    //
    // WHAT IT COVERS, stated: tier-0 frames are exact on a unique match, since the region is tier-0's own. Optimized
    // frames (tiering off, Tier1, OSR) are PARTIAL: the optimized map keeps fewer boundaries, so the reported offset can
    // sit further back and the region may not reach the suspended call; it can move one wrong line to another, never a
    // right one to wrong, because it fires only where today's reading is already wrong. Measured on a plain C# probe at
    // tiering off: two frames suspended in two different calls both reported the instruction after the method's first void
    // call. With the call-counting delay at 0 (#53) methods reach Tier1 sooner, so optimized frames are the common case.
    private static int regionSettledCallSite(System.Reflection.MethodBase method, int ilOffset, int named, System.Reflection.MethodBase callee, int[] calls)
    {
        if (!isDirectCall(method, named) || callTarget(method, named) is not { } namedTarget || isDelegateInvoke(namedTarget))
            return -1;

        if (callee.DeclaringType is null || callee is System.Reflection.Emit.DynamicMethod || callee.Name.StartsWith("IL_STUB", StringComparison.Ordinal))
            return -1;

        if (ilBoundaryOffsets(method) is not { } boundaries)
            return -1;

        int next = Array.BinarySearch(boundaries, ilOffset + 1);

        if (next < 0)
            next = ~next;

        int end = next < boundaries.Length ? boundaries[next] : int.MaxValue;
        int found = -1;

        foreach (int call in calls)
        {
            if (call < ilOffset || call >= end)
                continue;

            if (callTarget(method, call) is not { } target || isIndirectCall(method, call, target))
                return -1;

            if (!targetsCallee(target, callee))
                continue;

            if (found >= 0)
                return -1;

            found = call;
        }

        return found >= 0 ? found : droppedBoundarySettledCallSite(method, ilOffset, end, callee, calls, boundaries);
    }

    // THE DROPPED BOUNDARY. The optimized JIT can keep no IL boundary at all for a statement that reads a closure-captured
    // variable and then calls a hoisted-literal accessor (`genericHelper<float64>(t, genericFloat64ˢ)` where `t` is a
    // display-class field): a frame suspended in that statement's call reports the PREVIOUS statement's offset, so the
    // region above, which ends at the modelled boundary the JIT dropped, holds no call of the callee and today's line
    // names a statement that does not hold the suspended call. Measured 2026-11-05 on linux, Release, tiering off:
    // testing's testHelper reported IL 0xE9 (the recoverHelper statement) for both calls at helperfuncs_test.go:86 and
    // :87, TestArtifactDirSpecified's runTest frame read testing_test.go:1073 for the call on :1074, and runtime/pprof's
    // printCountProfile key closure read pprof.go:500 (an `if` with no call) for the WriteString on :501. In a plain C#
    // probe the drift held with the accessor inlined or not; the same call with the field read directly, an ldstr
    // literal, or an uncaptured parameter reported its own statement.
    //
    // The region is widened across every following boundary the JIT may drop, defined narrowly: a stack-empty boundary
    // whose statement's first call is a hoisted-literal accessor (droppedBoundary). The call settled must then be the ONLY
    // call of the callee in the widened region, and no virtual, interface, calli or delegate call may sit in it (COORD
    // ruling (a), 2026-11-05). A GENERIC callee is refused outright: the frame reports a generic method as its open
    // definition (StackFrame.GetMethod takes the typical definition), so two instantiations' calls in one region are one
    // observation with one IL offset -- TestTBHelper's GenericFloat64 and GenericInt frames, which differ only in their
    // native offsets, and no in-process map ties a native offset to a call. That test keeps its disclosure.
    // It fires only where today's reading is already wrong: the region settle found no call of the callee, so today's
    // line names a statement that does not hold the suspended call.
    private static int droppedBoundarySettledCallSite(System.Reflection.MethodBase method, int ilOffset, int end, System.Reflection.MethodBase callee, int[] calls, int[] boundaries)
    {
        if (callee.ContainsGenericParameters)
            return -1;

        int widened = end;

        while (widened != int.MaxValue && droppedBoundary(method, widened, calls, boundaries))
        {
            int next = Array.BinarySearch(boundaries, widened + 1);

            if (next < 0)
                next = ~next;

            widened = next < boundaries.Length ? boundaries[next] : int.MaxValue;
        }

        if (widened == end)
            return -1;

        int settled = -1;

        foreach (int call in calls)
        {
            if (call < ilOffset || call >= widened)
                continue;

            if (callTarget(method, call) is not { } target || isIndirectCall(method, call, target))
                return -1;

            if (!targetsCallee(target, callee))
                continue;

            if (settled >= 0)
                return -1;

            settled = call;
        }

        return settled;
    }

    // Whether the optimized JIT may drop the boundary at `boundary`: it is a stack-empty boundary (a PDB statement
    // start) whose statement's first call, before the next boundary, is a hoisted-literal accessor -- the static
    // `ref readonly` getter the converter emits for a hoisted literal (`genericFloat64ˢ`).
    private static bool droppedBoundary(System.Reflection.MethodBase method, int boundary, int[] calls, int[] boundaries)
    {
        if (sequencePointOffsets(method) is not { } statements || Array.BinarySearch(statements, boundary) < 0)
            return false;

        int next = Array.BinarySearch(boundaries, boundary + 1);

        if (next < 0)
            next = ~next;

        int end = next < boundaries.Length ? boundaries[next] : int.MaxValue;
        int index = Array.BinarySearch(calls, boundary);

        if (index < 0)
            index = ~index;

        return index < calls.Length && calls[index] < end && callTarget(method, calls[index]) is System.Reflection.MethodInfo
        {
            IsStatic: true, IsSpecialName: true, ReturnType.IsByRef: true
        } accessor && accessor.Name.StartsWith("get_", StringComparison.Ordinal) && accessor.Name.EndsWith("ˢ", StringComparison.Ordinal);
    }

    private static bool isDirectCall(System.Reflection.MethodBase method, int ilOffset) =>
        ilByte(method, ilOffset) == 0x28;

    // A call whose target is chosen at run time: calli, a delegate Invoke, or a callvirt of a virtual or interface method.
    // A callvirt of a non-virtual method (the C# compiler's null check) names its target as a call does.
    private static bool isIndirectCall(System.Reflection.MethodBase method, int ilOffset, System.Reflection.MethodBase target) =>
        ilByte(method, ilOffset) switch
        {
            0x28 or 0x73 => isDelegateInvoke(target),
            0x6F => target.IsVirtual || target.IsAbstract || isDelegateInvoke(target),
            _ => true
        };

    private static bool isDelegateInvoke(System.Reflection.MethodBase target) =>
        target.Name == "Invoke" && target.DeclaringType is { } type && typeof(Delegate).IsAssignableFrom(type);

    private static int ilByte(System.Reflection.MethodBase method, int ilOffset)
    {
        try
        {
            return method.GetMethodBody()?.GetILAsByteArray() is { } il && ilOffset >= 0 && ilOffset < il.Length ? il[ilOffset] : -1;
        }
        catch (Exception)
        {
            return -1;
        }
    }

    // INLINED PANIC SITES (COORD's frame-hint ruling, 2026-10-22). Go records inlined frames, so its traceback always
    // shows the function an explicit panic was raised in. The optimized JIT -- the Release TieredCompilation=0 default --
    // inlines a small Go function into its caller, the panic's trace then holds only the caller, and the function's
    // frame is gone (math/bits.Div32 is the measured case: its `throw panic(overflowError)` inlined into the probe left
    // ONE frame, the caller, reported at the start of the statement holding the call). The IL restores it, so nothing
    // is emitted and nothing runs off the panic path: the faulting frame's statement names the call the panic came
    // from, and that callee's own IL names its panic site.
    //
    // NEVER A GUESS. A frame is added only when the IL proves which one: from the reported offset to the end of its
    // statement (read as returnSiteILOffset reads a boundary or a previous call's record) there is exactly ONE call, and
    // it reaches exactly ONE explicit panic site (panicChain). Anything else keeps the frames the trace has. A statement
    // that panics itself needs no rule of its own: its builtin.panic call is one of its calls, so the window holds two
    // (refused) or, past the callee, only that call, which is not Go source. Implicit faults (an integer divide, a nil dereference) inside an
    // inlinee are not covered: a statement cannot say which instruction faulted, so they keep today's frames.
    //
    // Returns the chain innermost first -- the function that panicked, then each inlined caller above it -- as Go's
    // traceback lists them between gopanic and the faulting frame, or null.
    private static (System.Reflection.MethodBase method, int ilOffset)[]? inlinedPanicFrames(System.Reflection.MethodBase faulting, int ilOffset)
    {
        if (ilOffset < 0 || callSiteOffsets(faulting) is not { } calls || sequencePointOffsets(faulting) is not { Length: > 0 } statements)
            return null;

        int index = Array.BinarySearch(statements, ilOffset);
        bool boundary = index >= 0;

        if (index < 0)
            index = ~index - 1;

        int end = index >= 0 && index + 1 < statements.Length ? statements[index + 1] : int.MaxValue;
        int from = boundary ? ilOffset : ilOffset + 1;
        int candidate = -1;

        foreach (int call in calls)
        {
            if (call < from || call >= end)
                continue;

            if (candidate >= 0)
                return null;

            candidate = call;
        }

        if (candidate < 0 || callTarget(faulting, candidate) is not { } callee || !isGoSourceFrame(callee))
            return null;

        return panicChain(callee, 1) is { Kind: PanicReach.One } reach ? reach.Chain : null;
    }

    private enum PanicReach { None, One, Unknown }

    private readonly record struct PanicChain(PanicReach Kind, (System.Reflection.MethodBase method, int ilOffset)[]? Chain);

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, PanicChain> s_panicChains = new();

    private const int PanicChainDepth = 4;

    // The explicit panic sites `method` reaches through calls the JIT could have inlined: its own builtin.panic calls and
    // the Go functions it calls that reach one. One site is a chain; none is None; two or more, a call the IL cannot
    // follow (calli, or a virtual or interface dispatch, which could hide a panic), or a depth past the cap is Unknown.
    private static PanicChain panicChain(System.Reflection.MethodBase method, int depth)
    {
        if (s_panicChains.TryGetValue(method, out PanicChain known))
            return known;

        PanicChain reach = panicChainOf(method, depth, out bool capped);

        // An answer that met the depth cap belongs to THIS walk, not to the method, so only an uncapped one is cached.
        if (!capped)
            s_panicChains.TryAdd(method, reach);

        return reach;
    }

    private static PanicChain panicChainOf(System.Reflection.MethodBase method, int depth, out bool capped)
    {
        capped = false;

        if (depth > PanicChainDepth)
        {
            capped = true;
            return new(PanicReach.Unknown, null);
        }

        if (callSiteOffsets(method) is not { } calls || sequencePointOffsets(method) is not { Length: > 0 } statements)
            return new(PanicReach.Unknown, null);

        (System.Reflection.MethodBase method, int ilOffset)[]? chain = null;

        foreach (int call in calls)
        {
            System.Reflection.MethodBase? target = callTarget(method, call);
            (System.Reflection.MethodBase method, int ilOffset)[] found;

            if (target is null || target.IsVirtual && !target.IsFinal)
                return new(PanicReach.Unknown, null);

            if (isBuiltinPanic(target))
            {
                found = [(method, statementOf(statements, call))];
            }
            else if (isGoSourceFrame(target))
            {
                PanicChain inner = panicChainOf(target, depth + 1, out bool innerCapped);
                capped |= innerCapped;

                if (inner.Kind == PanicReach.Unknown)
                    return inner;

                if (inner.Kind == PanicReach.None)
                    continue;

                found = [.. inner.Chain!, (method, statementOf(statements, call))];
            }
            else
            {
                continue;
            }

            if (chain is not null)
                return new(PanicReach.Unknown, null);

            chain = found;
        }

        return chain is null ? new(PanicReach.None, null) : new(PanicReach.One, chain);
    }

    // The sequence point a call belongs to: the position tier-0 reports for a frame raised at that call.
    private static int statementOf(int[] statements, int ilOffset)
    {
        int index = Array.BinarySearch(statements, ilOffset);
        return index >= 0 ? ilOffset : statements[Math.Max(0, ~index - 1)];
    }

    private static bool isBuiltinPanic(System.Reflection.MethodBase? target) =>
        target is not null && target.Name == "panic" && target.DeclaringType == typeof(builtin);

    // A frame record for an inlined function at an IL offset of its own: no StackFrame exists for it, so it is keyed on
    // the method and the offset, and resolved as a faulting frame (no return-site adjustment).
    private static uintptr internInlinedFrame(System.Reflection.MethodBase method, int ilOffset)
    {
        string key = $"inlined:{method.Module.ModuleVersionId}:{method.MetadataToken}:{ilOffset}";

        lock (s_callerTableLock)
        {
            if (s_callerTokens.TryGetValue(key, out nuint token))
                return token;

            s_callerRecords.Add(new CallerFrameRecord { Method = method, ILOffset = ilOffset, ReturnAddress = false });
            token = callerSpanStart(s_callerRecords.Count - 1) + ((nuint)1 << (CallerSpanShift - 1));
            s_callerTokens[key] = token;
            return token;
        }
    }

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<(System.Reflection.MethodBase, int), System.Reflection.MethodBase?> s_callTargets = new();

    // The method a call-like instruction at `ilOffset` names (call, callvirt or newobj; calli names none),
    // resolved in the caller's generic context, or null when it cannot be read. Cached per site.
    private static System.Reflection.MethodBase? callTarget(System.Reflection.MethodBase method, int ilOffset) =>
        s_callTargets.GetOrAdd((method, ilOffset), static key =>
        {
            (System.Reflection.MethodBase m, int offset) = key;

            try
            {
                byte[]? il = m.GetMethodBody()?.GetILAsByteArray();

                if (il is null || offset + 5 > il.Length || il[offset] is not (0x28 or 0x6F or 0x73))
                    return null;

                Type[]? typeArguments = m.DeclaringType is { IsGenericType: true } declaring ? declaring.GetGenericArguments() : null;
                Type[]? methodArguments = m.IsGenericMethod ? m.GetGenericArguments() : null;

                return m.Module.ResolveMethod(BitConverter.ToInt32(il, offset + 1), typeArguments, methodArguments);
            }
            catch (Exception)
            {
                return null;
            }
        });

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, int[]?> s_callSiteOffsets = new();

    // The IL offsets of a method's call-like instructions (call, callvirt, newobj, calli), ascending, or
    // null when the method has no readable IL body (NativeAOT, a dynamic method). Decoded once per method.
    private static int[]? callSiteOffsets(System.Reflection.MethodBase method) =>
        s_callSiteOffsets.GetOrAdd(method, static m =>
        {
            byte[]? il;

            try
            {
                il = m.GetMethodBody()?.GetILAsByteArray();
            }
            catch (Exception)
            {
                return null;
            }

            if (il is null)
                return null;

            List<int> calls = [];
            int i = 0;

            while (i < il.Length)
            {
                int start = i;
                System.Reflection.Emit.OpCode op;

                if (il[i] == 0xFE && i + 1 < il.Length)
                {
                    if (!ILOpCodeTable.TwoByte.TryGetValue(il[i + 1], out op))
                        return null;
                    i += 2;
                }
                else if (!ILOpCodeTable.OneByte.TryGetValue(il[i], out op))
                {
                    return null;
                }
                else
                {
                    i += 1;
                }

                if (op.FlowControl == System.Reflection.Emit.FlowControl.Call || op == System.Reflection.Emit.OpCodes.Newobj)
                    calls.Add(start);

                i += op.OperandType switch
                {
                    System.Reflection.Emit.OperandType.InlineNone => 0,
                    System.Reflection.Emit.OperandType.ShortInlineBrTarget or System.Reflection.Emit.OperandType.ShortInlineI or System.Reflection.Emit.OperandType.ShortInlineVar => 1,
                    System.Reflection.Emit.OperandType.InlineVar => 2,
                    System.Reflection.Emit.OperandType.InlineI8 or System.Reflection.Emit.OperandType.InlineR => 8,
                    System.Reflection.Emit.OperandType.InlineSwitch when i + 4 <= il.Length => 4 + 4 * BitConverter.ToInt32(il, i),
                    _ => 4
                };
            }

            return calls.ToArray();
        });

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<System.Reflection.MethodBase, int[]?> s_ilBoundaryOffsets = new();

    // THE JIT'S OWN BOUNDARIES: the IL offsets at which tier-0's IL-to-native map can start a mapping where no PDB
    // statement does, ascending -- every instruction the evaluation stack is EMPTY at, and the instruction after a call
    // that returns nothing (a void call or callvirt; not a constructor call). Measured 2026-10-31 on windows, Release,
    // tier-0: a value call, even one whose result is popped, left no mapping with a value held beneath it; a void call
    // did. A boundary this omits only widens the region regionSettledCallSite reads, so a mapping the JIT may also make
    // (after a nop, a newobj, a calli) is left out rather than guessed.
    //
    // One forward pass, as ECMA-335 III.1.7.5 lets a verifier infer the stack: a branch records its target's depth, a
    // handler is entered at depth 1 (catch, filter) or 0 (finally, fault), and the instruction after an unconditional
    // transfer takes the depth a forward branch reached it with, else 0. Null where the pass cannot be exact -- no IL
    // body (NativeAOT), an unreadable call token, a calli or jmp (their stack effect is not a method token's), or two
    // edges reaching one instruction at different depths -- so the caller settles nothing.
    private static int[]? ilBoundaryOffsets(System.Reflection.MethodBase method) =>
        s_ilBoundaryOffsets.GetOrAdd(method, static m =>
        {
            byte[]? il;
            IList<System.Reflection.ExceptionHandlingClause> clauses;

            try
            {
                System.Reflection.MethodBody? body = m.GetMethodBody();
                il = body?.GetILAsByteArray();
                clauses = body?.ExceptionHandlingClauses ?? [];
            }
            catch (Exception)
            {
                return null;
            }

            if (il is null)
                return null;

            Dictionary<int, int> reached = [];

            foreach (System.Reflection.ExceptionHandlingClause clause in clauses)
            {
                reached[clause.TryOffset] = 0;
                reached[clause.HandlerOffset] = clause.Flags is System.Reflection.ExceptionHandlingClauseOptions.Finally or System.Reflection.ExceptionHandlingClauseOptions.Fault ? 0 : 1;

                if (clause.Flags == System.Reflection.ExceptionHandlingClauseOptions.Filter)
                    reached[clause.FilterOffset] = 1;
            }

            List<int> boundaries = [];
            int depth = 0, i = 0;
            bool flowsIn = true, afterVoidCall = false, prefixed = false;

            // A branch reaching `target` at depth `at`: a target already reached (or, backward, already read) must agree.
            bool reach(int target, int at)
            {
                if (reached.TryGetValue(target, out int known))
                    return known == at;

                reached[target] = at;
                return true;
            }

            while (i < il.Length)
            {
                int start = i;
                System.Reflection.Emit.OpCode op;

                if (il[i] == 0xFE && i + 1 < il.Length)
                {
                    if (!ILOpCodeTable.TwoByte.TryGetValue(il[i + 1], out op))
                        return null;
                    i += 2;
                }
                else if (!ILOpCodeTable.OneByte.TryGetValue(il[i], out op))
                {
                    return null;
                }
                else
                {
                    i += 1;
                }

                if (reached.TryGetValue(start, out int known))
                {
                    if (flowsIn && known != depth)
                        return null;
                    depth = known;
                }
                else if (!flowsIn)
                {
                    depth = 0;
                }

                // Recorded at every instruction, so a backward branch to it compares against the depth it was read at.
                reached[start] = depth;

                if (!prefixed && (depth == 0 || afterVoidCall))
                    boundaries.Add(start);

                prefixed = op.OpCodeType == System.Reflection.Emit.OpCodeType.Prefix;
                afterVoidCall = false;
                flowsIn = true;

                int operand = op.OperandType switch
                {
                    System.Reflection.Emit.OperandType.InlineNone => 0,
                    System.Reflection.Emit.OperandType.ShortInlineBrTarget or System.Reflection.Emit.OperandType.ShortInlineI or System.Reflection.Emit.OperandType.ShortInlineVar => 1,
                    System.Reflection.Emit.OperandType.InlineVar => 2,
                    System.Reflection.Emit.OperandType.InlineI8 or System.Reflection.Emit.OperandType.InlineR => 8,
                    System.Reflection.Emit.OperandType.InlineSwitch when i + 4 <= il.Length => 4 + 4 * BitConverter.ToInt32(il, i),
                    _ => 4
                };

                if (i + operand > il.Length)
                    return null;

                int pop, push;

                if (op == System.Reflection.Emit.OpCodes.Call || op == System.Reflection.Emit.OpCodes.Callvirt || op == System.Reflection.Emit.OpCodes.Newobj)
                {
                    if (callTarget(m, start) is not { } target)
                        return null;

                    int parameters = target.GetParameters().Length;
                    bool constructs = op == System.Reflection.Emit.OpCodes.Newobj;
                    bool returnsNothing = target is System.Reflection.ConstructorInfo || target is System.Reflection.MethodInfo { ReturnType: var type } && type == typeof(void);

                    pop = parameters + (!constructs && !target.IsStatic ? 1 : 0);
                    push = constructs || !returnsNothing ? 1 : 0;
                    afterVoidCall = !constructs && returnsNothing && target is not System.Reflection.ConstructorInfo;
                }
                else if (op == System.Reflection.Emit.OpCodes.Calli || op == System.Reflection.Emit.OpCodes.Jmp)
                {
                    return null;
                }
                else if (op == System.Reflection.Emit.OpCodes.Ret)
                {
                    pop = depth;
                    push = 0;
                }
                else
                {
                    pop = op.StackBehaviourPop switch
                    {
                        System.Reflection.Emit.StackBehaviour.Pop0 => 0,
                        System.Reflection.Emit.StackBehaviour.Pop1 or System.Reflection.Emit.StackBehaviour.Popi or System.Reflection.Emit.StackBehaviour.Popref => 1,
                        System.Reflection.Emit.StackBehaviour.Popi_popi_popi or System.Reflection.Emit.StackBehaviour.Popref_popi_popi or System.Reflection.Emit.StackBehaviour.Popref_popi_popi8 or
                            System.Reflection.Emit.StackBehaviour.Popref_popi_popr4 or System.Reflection.Emit.StackBehaviour.Popref_popi_popr8 or System.Reflection.Emit.StackBehaviour.Popref_popi_popref or
                            System.Reflection.Emit.StackBehaviour.Popref_popi_pop1 => 3,
                        System.Reflection.Emit.StackBehaviour.Varpop => -1,
                        _ => 2
                    };
                    push = op.StackBehaviourPush switch
                    {
                        System.Reflection.Emit.StackBehaviour.Push0 => 0,
                        System.Reflection.Emit.StackBehaviour.Push1_push1 => 2,
                        System.Reflection.Emit.StackBehaviour.Varpush => -1,
                        _ => 1
                    };

                    if (pop < 0 || push < 0)
                        return null;
                }

                if (pop > depth)
                    return null;

                depth += push - pop;

                if (op == System.Reflection.Emit.OpCodes.Leave || op == System.Reflection.Emit.OpCodes.Leave_S)
                    depth = 0;

                switch (op.OperandType)
                {
                    case System.Reflection.Emit.OperandType.ShortInlineBrTarget:
                        if (!reach(i + 1 + (sbyte)il[i], depth))
                            return null;
                        break;

                    case System.Reflection.Emit.OperandType.InlineBrTarget:
                        if (!reach(i + 4 + BitConverter.ToInt32(il, i), depth))
                            return null;
                        break;

                    case System.Reflection.Emit.OperandType.InlineSwitch:
                        int count = BitConverter.ToInt32(il, i), next = i + operand;

                        for (int k = 0; k < count; k++)
                        {
                            if (!reach(next + BitConverter.ToInt32(il, i + 4 + 4 * k), depth))
                                return null;
                        }
                        break;
                }

                flowsIn = op.FlowControl is not (System.Reflection.Emit.FlowControl.Branch or System.Reflection.Emit.FlowControl.Return or System.Reflection.Emit.FlowControl.Throw);
                i += operand;
            }

            return boundaries.ToArray();
        });

    // The ECMA-335 opcode table, keyed by encoding, built from System.Reflection.Emit.OpCodes on first
    // use. A holder class rather than a static constructor on the package class, whose type
    // initialization this must not change.
    private static class ILOpCodeTable
    {
        internal static readonly Dictionary<byte, System.Reflection.Emit.OpCode> OneByte = new();
        internal static readonly Dictionary<byte, System.Reflection.Emit.OpCode> TwoByte = new();

        static ILOpCodeTable()
        {
            foreach (System.Reflection.FieldInfo field in typeof(System.Reflection.Emit.OpCodes).GetFields(System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.Static))
            {
                if (field.GetValue(null) is not System.Reflection.Emit.OpCode op)
                    continue;

                ushort value = unchecked((ushort)op.Value);

                if (op.Size == 1)
                    OneByte[(byte)value] = op;
                else
                    TwoByte[(byte)(value & 0xFF)] = op;
            }
        }
    }

    // The call site whose span holds pc, or null. Callers hold s_callerTableLock.
    private static int? callerSpanIndex(nuint pc)
    {
        if (pc < s_callerSpanBase)
            return null;

        nuint index = (pc - s_callerSpanBase) >> CallerSpanShift;
        return index < (nuint)s_callerRecords.Count ? (int)index : null;
    }

    // The ENTRY of the span holding pc: a caller span's start, or a synthetic PC's function span
    // start. Any other pc is its own entry, as a function value's token is (FuncForPC(fn.Pointer())).
    internal static uintptr frameEntry(uintptr pc)
    {
        lock (s_callerTableLock)
        {
            if (callerSpanIndex(pc) is int index)
                return callerSpanStart(index);
        }

        if (GoSyntheticPC.Resolve(pc) is { } method)
            return GoSyntheticPC.Of(method);

        return pc;
    }

    // runtime_FrameSymbolName's managed answer (runtime/pprof's symtab linkname reads it): the name pprof
    // symbolizes a frame by. Go returns the RAW function symbol there, never funcNameForPrint's form.
    // The frame's own record carries it (CallerFrameRecord.SymbolName), found by the frame's pc: Frames.Next
    // reports the call pc one below the token, which is still inside the record's span. A frame no record
    // answers for keeps its Function, as Go's own runtime_FrameSymbolName does for an invalid funcInfo.
    public static @string GoFrameSymbolName(Frame f) =>
        f.PC != 0 && callerFrameRecord(f.PC) is CallerFrameRecord { SymbolName: string symbol } ? symbol : f.Function;

    internal static CallerFrameRecord? callerFrameRecord(uintptr token)
    {
        nuint value = token;

        CallerFrameRecord? found = null;

        lock (s_callerTableLock)
        {
            if (callerSpanIndex(value) is int index)
                found = s_callerRecords[index];
        }

        // The READ of a token is where it symbolizes (CallerFrameRecord), outside the table lock: the
        // resolution reads a PDB and must not hold up a concurrent capture.
        if (found is not null)
        {
            found.Resolve();
            return found;
        }

        // SECOND SOURCE, ONE RENDERER. A pc outside the caller table is not necessarily foreign: it
        // may be a SYNTHETIC PC minted by internal/abi's FuncPCABI0/FuncPCABIInternal for a function
        // whose address Go takes without calling it (runtime/pprof's lostProfileEvent is the first
        // consumer — its frame printed as `0x0` until this arm existed, because Frames.Next skips a
        // pc this returns null for). The two spaces are disjoint BY CONSTRUCTION and it is asserted
        // rather than assumed: caller tokens sit in spans from 0x8000_8000_0000_0000 (callerSpanStart,
        // GolibTests.RuntimeCallerPCSpanTests); synthetic PCs sit in the canonical high half
        // (GolibTests.SyntheticPCRegistryTests). So the caller
        // table always answers first and this arm can never shadow it.
        if (syntheticFrameRecord(value) is CallerFrameRecord synthetic)
            return synthetic;

        // THIRD SOURCE: a reflect func token. reflect's Value.Pointer() answers a delegate-method
        // token (value_impl.cs, delegateMethodToken) that FuncForPC already names (managedFuncName);
        // without this arm Frames.Next skipped it as foreign, so CallersFrames and FuncForPC
        // disagreed about one pc (runtime's TestCallersFromWrapper). Only a token registered for a
        // delegate answers, so a pointer token never resolves here.
        return ManagedPointerTokens.ResolveDelegateMethod(value) is System.Reflection.MethodBase method
            ? methodFrameRecord(method, ManagedPointerTokens.IsMethodValueToken(value))
            : null;
    }

    private static readonly Dictionary<(System.Reflection.MethodBase, bool), CallerFrameRecord> s_methodFrames = new();

    // The record for a function reached through a reflect func token, cached per method and per KIND:
    // a method VALUE (receiver bound) is a different Go function from the method itself, its `-fm`
    // wrapper (ManagedPointerTokens.IsMethodValue). Keyed by the MethodBase OBJECT: reflect's Method(i)
    // builds its func values as DynamicMethods, whose MethodHandle throws (the reason
    // delegateMethodToken keys the same way).
    private static CallerFrameRecord methodFrameRecord(System.Reflection.MethodBase method, bool methodValue)
    {
        lock (s_syntheticFrameLock)
        {
            if (s_methodFrames.TryGetValue((method, methodValue), out CallerFrameRecord? cached))
                return cached;
        }

        CallerFrameRecord record = newMethodFrameRecord(method, methodValue);

        lock (s_syntheticFrameLock)
        {
            s_methodFrames.TryAdd((method, methodValue), record);
            return s_methodFrames[(method, methodValue)];
        }
    }

    // One function's record with no live frame, named by the rule Callers applies to a Go frame
    // (goFrameName: receivers, test variants, function literals, wrappers) and by the registry's own
    // spelling otherwise. A method-expression wrapper reports Go's position for one:
    // <autogenerated>:1.
    private static CallerFrameRecord newMethodFrameRecord(System.Reflection.MethodBase method, bool methodValue)
    {
        // A pointer-receiver func value binds RecvGenerator's `this ж<T>` forwarder, which is go2cs-gen
        // output and so never a Go frame; it is named and positioned as the Go method it forwards to. A
        // value-receiver one binds the holder's Go-named forwarder itself (another package's method expression,
        // or one the converter does not bind to the body), named and positioned as its suffix-form body.
        method = goRecvForwardee(method) ?? (method is System.Reflection.MethodInfo forwarder ? glyphBodyOf(forwarder) : null) ?? method;

        // A METHOD VALUE is Go's autogenerated `-fm` wrapper (`main.T.M-fm`, at <autogenerated>:1), and
        // one taken through an INTERFACE is named by the interface (`fmt.Stringer.String-fm`).
        if (methodValue)
            return new CallerFrameRecord { Function = (goInterfaceMethodName(method) ?? goFrameName(method, null)) + "-fm", File = "<autogenerated>", Line = 1, StartLine = 1 };

        if (isAutogeneratedWrapper(method))
            return new CallerFrameRecord { Function = goFrameName(method, null), File = "<autogenerated>", Line = 1, StartLine = 1 };

        // The forwarder of a promoted method, unbound, is Go's wrapper for the method's expression too.
        if (goPromotedWrapperPackage(method) is not null)
            return new CallerFrameRecord { Function = goFrameName(method, StackFrame.OFFSET_UNKNOWN, out _, unbound: true), File = "<autogenerated>", Line = 1, StartLine = 1 };

        (string file, int line) = method is System.Reflection.Emit.DynamicMethod ? (string.Empty, 0) : syntheticFramePosition(method);

        string function;
        string symbol;

        if (isGoSourceFrame(method, keepWrapper: true))
        {
            function = goFrameName(method, null, out symbol);
        }
        else
        {
            function = GoSyntheticPC.GoNameOf(method);
            symbol = function;
        }

        return new CallerFrameRecord
        {
            Function = function,
            SymbolName = symbol == function ? null : symbol,
            File = file,
            Line = line,
            StartLine = method is System.Reflection.Emit.DynamicMethod ? 0 : goFunctionStartLine(method)
        };
    }

    // The Go method a RecvGenerator forwarder forwards to, or null when the method is not one. The
    // forwarder is the `this ж<T>` overload of a pointer-receiver method (`this ref T`), in
    // the same package class under the same name; Go has no overloading, so the receiver TYPE is what
    // tells two receivers' methods of one name apart.
    private static System.Reflection.MethodBase? goRecvForwardee(System.Reflection.MethodBase method)
    {
        if (method is not System.Reflection.MethodInfo { IsStatic: true, DeclaringType: { } declaring } forwarder ||
            !forwarder.IsDefined(typeof(System.Runtime.CompilerServices.ExtensionAttribute), inherit: false))
        {
            return null;
        }

        System.Reflection.ParameterInfo[] parameters = forwarder.GetParameters();

        if (parameters.Length == 0 || pointerReferent(parameters[0].ParameterType) is not Type referent)
            return null;

        const System.Reflection.BindingFlags anyStatic = System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

        foreach (System.Reflection.MethodInfo candidate in declaring.GetMethods(anyStatic))
        {
            if (candidate.Name != forwarder.Name || candidate == forwarder)
                continue;

            System.Reflection.ParameterInfo[] candidateParameters = candidate.GetParameters();

            // The forwardee is a POINTER-receiver method by golib's receiver rule, not by [GoRecv]: since face
            // lift A a converted pointer receiver is an unmarked `this ref T`, and a `this ref` marked
            // [GoCopyBound] (outside a hand-owned package) is a value receiver bound through a copy.
            if (candidateParameters.Length != parameters.Length || !candidateParameters[0].ParameterType.IsByRef ||
                !go.golib.TypeExtensions.IsPointerSetByRefReceiver(candidate, candidateParameters[0].ParameterType))
            {
                continue;
            }

            Type receiver = candidateParameters[0].ParameterType.GetElementType()!;

            bool sameReceiver = receiver == referent ||
                (receiver.IsGenericType && referent.IsGenericType && receiver.GetGenericTypeDefinition() == referent.GetGenericTypeDefinition());

            if (sameReceiver)
                return glyphBodyOf(candidate) ?? candidate;
        }

        return null;
    }

    // The suffix-form BODY a Go-named forwarder forwards to, or null when the method is no such forwarder. The forwarder
    // is a [StackTraceHidden] extension method of a holder; its body `<name>⁔` sits in the holder's package class with the
    // forwarder's parameter list, so the body is matched by name and parameter shape (glyphSameShape: each method
    // declares its own type parameters).
    private static System.Reflection.MethodBase? glyphBodyOf(System.Reflection.MethodInfo forwarder)
    {
        if (!forwarder.IsDefined(typeof(System.Diagnostics.StackTraceHiddenAttribute), inherit: false) || forwarder.DeclaringType is not { } holder)
            return null;

        Type? package = GoMethodHostAttribute.PackageClassOf(holder);

        if (package is null || package == holder)
            return null;

        Type[] parameterTypes = Array.ConvertAll(forwarder.GetParameters(), parameter => parameter.ParameterType);
        const System.Reflection.BindingFlags anyStatic = System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

        foreach (System.Reflection.MethodInfo candidate in package.GetMethods(anyStatic))
        {
            if (glyphMethodGoName(candidate) != forwarder.Name)
                continue;

            System.Reflection.ParameterInfo[] parameters = candidate.GetParameters();

            if (parameters.Length != parameterTypes.Length)
                continue;

            bool same = true;

            for (int i = 0; i < parameters.Length && same; i++)
                same = glyphSameShape(parameters[i].ParameterType, parameterTypes[i]);

            if (same)
                return candidate;
        }

        return null;
    }

    // Two parameter types of two methods that declare their own type parameters: the same type, or the same shape with a
    // method type parameter in the same position (`ref cell<T>` against `ref cell<T>`, each T the declaring method's own).
    private static bool glyphSameShape(Type a, Type b)
    {
        if (a == b)
            return true;

        if (a.IsGenericParameter || b.IsGenericParameter)
            return a.IsGenericParameter && b.IsGenericParameter && a.GenericParameterPosition == b.GenericParameterPosition;

        if (a.HasElementType || b.HasElementType)
            return a.HasElementType && b.HasElementType && a.IsByRef == b.IsByRef && a.IsArray == b.IsArray && a.IsPointer == b.IsPointer &&
                   glyphSameShape(a.GetElementType()!, b.GetElementType()!);

        if (!a.IsGenericType || !b.IsGenericType || a.GetGenericTypeDefinition() != b.GetGenericTypeDefinition())
            return false;

        Type[] left = a.GetGenericArguments(), right = b.GetGenericArguments();

        for (int i = 0; i < left.Length; i++)
        {
            if (!glyphSameShape(left[i], right[i]))
                return false;
        }

        return true;
    }

    // `<pkg>.<Interface>.<Method>` when the method implements an interface method on its declaring Go
    // type -- the generated implementation a method value taken through an interface binds -- or null.
    // Go names that method value by the INTERFACE, never by the dynamic type behind it.
    private static string? goInterfaceMethodName(System.Reflection.MethodBase method)
    {
        if (method is not System.Reflection.MethodInfo { IsStatic: false, DeclaringType: { } declaring } implementation || declaring.IsInterface)
            return null;

        foreach (Type contract in declaring.GetInterfaces())
        {
            if (goImportPathOf(contract) is not string importPath)
                continue;

            System.Reflection.InterfaceMapping map = declaring.GetInterfaceMap(contract);

            for (int i = 0; i < map.TargetMethods.Length; i++)
            {
                if (map.TargetMethods[i] != implementation)
                    continue;

                return $"{importPath}.{goTypeName(contract)}.{GoNameAttribute.GoNameOf(map.InterfaceMethods[i])}";
            }
        }

        return null;
    }

    private static readonly object s_syntheticFrameLock = new();
    private static readonly Dictionary<RuntimeMethodHandle, CallerFrameRecord> s_syntheticFrames = new();

    // A synthetic PC resolved to the frame a traceback can print.
    //
    // A token knows WHICH FUNCTION, never which instruction, so the position is the FUNCTION's: the
    // method's first sequence point in its portable PDB (methodSourcePosition, the source the
    // closure-name rule already reads), mapped through the file's [GoPositionMap] record exactly as
    // goFramePosition maps a live frame's. That is a function's own declaration-site position, which
    // is what Go's frame for a function-entry PC reports too. Go's runtime/pprof requires it: a
    // location is `lookupFailed` when any frame has an empty Function, an empty File or Line 0
    // (proto.go), and then its mapping's HasFunctions is false -- windows' TestConvertCPUProfile and
    // TestConvertMemProfile read exactly that for FuncPCABIInternal(f1)/(f2), both synthetic here.
    //
    // WHERE NO PDB IS FOUND (none embedded, none beside the assembly) file and line stay empty and
    // line 0, the answer this record gave before a PDB was read. That was once the reason not to read
    // one at all: a published single-file host without a PDB would leave frames unnamed. The
    // closure-name seat measured that the -tests host finds its PDBs, so the fallback now costs only
    // the host that ships none, and it costs that host exactly what every host paid before.
    //
    // Keyed on the method rather than the pc because callers do arithmetic on a PC — runtime writes
    // `FuncPCABI0(goexit) + sys.PCQuantum`, pprof writes `+ 1` — so an unbounded set of pcs resolves
    // to one bounded set of functions, and moreCallerFrames re-resolves every remaining pc per frame.
    private static CallerFrameRecord? syntheticFrameRecord(nuint pc)
    {
        if (GoSyntheticPC.Resolve(pc) is not System.Reflection.MethodBase method)
            return null;

        RuntimeMethodHandle handle = method.MethodHandle;

        lock (s_syntheticFrameLock)
        {
            if (s_syntheticFrames.TryGetValue(handle, out CallerFrameRecord? cached))
                return cached;

            // A Go frame is named by the rule Callers applies (goFrameName: receivers, test variants,
            // function literals, wrappers); anything else keeps the registry's own spelling.
            CallerFrameRecord record = newMethodFrameRecord(method, methodValue: false);

            s_syntheticFrames[handle] = record;
            return record;
        }
    }

    private static readonly Dictionary<System.Reflection.MethodBase, int> s_functionStartLines = new();

    // The Go line of a function's `func` keyword, Go's _func.startLine: what runtime.FrameStartLine and
    // runtime/pprof's Function.start_line report (census A2, D3). It is read from the SAME record every
    // frame position comes from, at the method's first sequence point:
    //   - a function LITERAL (a compiler-generated lambda or local function, `<Outer>b__…`) answers the
    //     start of the innermost recorded funcLits span containing that point, which the converter records
    //     from lit.Pos(), the literal's `func` keyword;
    //   - a named function answers its declaration's entry (GoPositionMapRecord.FunctionStartFor).
    // A method-expression wrapper is Go's autogenerated function and answers 1 (<autogenerated>:1). 0 where
    // no PDB or no record names a position, the answer every frame gave before. Cached per method: every
    // call site of one function reads the same line.
    private static int goFunctionStartLine(System.Reflection.MethodBase method)
    {
        lock (s_functionStartLines)
        {
            if (s_functionStartLines.TryGetValue(method, out int cached))
                return cached;
        }

        int startLine = 0;

        if (isAutogeneratedWrapper(method))
        {
            startLine = 1;
        }
        else
        {
            (string? csFile, int csLine) = methodSourcePosition(method);

            if (csFile is not null && csLine > 0 && goPositionMapRecord(method, goSourcePath(csFile)) is { } record)
            {
                if (method.Name.Length > 0 && method.Name[0] == '<' || goTwinLiteralName(method) is not null)
                {
                    int goLine = record.GoLineFor(csLine);
                    startLine = goLine <= 0 ? 0 : record.FuncLiteralStartFor(goLine);
                }
                else
                {
                    startLine = record.FunctionStartFor(csLine);
                }

                if (startLine > 0)
                    startLine = record.ReportedPosition(goSourcePath(csFile), startLine).line;
            }
        }

        lock (s_functionStartLines)
        {
            s_functionStartLines[method] = startLine;
        }

        return startLine;
    }

    // The start lines of the ROOT frames no live method backs (internRootFrame's records: the goroutine
    // root, the test-host root, and the panic machinery splicePanic splices), as the same release declares them
    // that the frames' own lines are pinned to. Keyed by the Go function name the root is interned under; sigpanic
    // is declared per OS, as splicePanic names its file. Every line here, and every root frame line beside its
    // internRootFrame, is the release src/version.props pins (go1.26.10): repoguard's
    // TestRootFrameLinesMatchThePinnedGoRoot derives each from that GOROOT and fails when one moves.
    internal static nint rootFunctionStartLine(string function) => function switch
    {
        "runtime.goexit" => 1770,       // runtime/asm_amd64.s: TEXT runtime·goexit
        "runtime.doInit1" => 8074,      // runtime/proc.go
        "runtime.doInit" => 8068,       // runtime/proc.go
        "runtime.main" => 149,          // runtime/proc.go
        "runtime.gopanic" => 809,       // runtime/panic.go
        "runtime.panicmem" => 334,      // runtime/panic.go
        "runtime.panicdivide" => 313,   // runtime/panic.go
        "runtime.panicwrap" => 324,     // runtime/error.go
        "runtime.panicshift" => 305,    // runtime/panic.go
        "runtime.panicBounds64" => 211, // runtime/panic.go
        "runtime.panicBounds" => GOARCH == "arm64"u8 ? 1756 : GOARCH == "loong64"u8 ? 1190 : 2105, // runtime/asm_arm64.s, asm_loong64.s, asm_amd64.s
        "runtime.panicdottypeE" => 282, // runtime/iface.go
        "runtime.panicdottypeI" => 288, // runtime/iface.go
        "runtime.panicnildottype" => 298, // runtime/iface.go
        "runtime.getitab" => 44,        // runtime/iface.go
        "runtime.typeAssert" => 475,    // runtime/iface.go
        "runtime.mapassign" => 206,     // internal/runtime/maps/runtime.go
        "runtime.mapassign_fast32" => 195, // internal/runtime/maps/runtime_fast32.go
        "runtime.mapassign_fast64" => 196, // internal/runtime/maps/runtime_fast64.go
        "runtime.mapassign_fast64ptr" => 374, // internal/runtime/maps/runtime_fast64.go
        "runtime.mapassign_faststr" => 263, // internal/runtime/maps/runtime_faststr.go
        "runtime.closechan" => 414,     // runtime/chan.go
        "runtime.chansend" => 176,      // runtime/chan.go
        "runtime.chansend1" => 160,     // runtime/chan.go
        "runtime.selectnbsend" => 784,  // runtime/chan.go
        "runtime.selectgo" => 122,      // runtime/select.go
        "runtime.makechan" => 75,       // runtime/chan.go
        "runtime.panicmakeslicelen" => 29, // runtime/slice.go
        "runtime.panicmakeslicecap" => 33, // runtime/slice.go
        "runtime.sigpanic" => GOOS == "windows"u8 ? 384 : 912, // runtime/signal_windows.go : signal_unix.go
        "testing.tRunner" => 1876,      // testing/testing.go
        // The allocator frames a heap-profile record starts with (memProfileAlloc). Go 1.26 records them
        // and Go 1.24 did not.
        "runtime.mallocgc" => 1067,     // runtime/malloc.go
        "runtime.newobject" => 2156,    // runtime/malloc.go
        "runtime.newarray" => 2199,     // runtime/malloc.go
        "runtime.makeslice" => 102,     // runtime/slice.go
        "runtime.growslice" => 178,     // runtime/slice.go
        _ => 0
    };

    private static readonly Dictionary<string, ж<Func>> s_frameFuncs = new(StringComparer.Ordinal);

    // The *Func a Go frame carries (Frame.Func), INTERNED per Go function name: Go's Func is a pointer
    // into the one pclntab entry of its function, so every frame of one function carries the same *Func.
    // Minted like FuncForPC's (a FuncRecord in s_funcRecords, so Name/Entry/FileLine answer the same way),
    // with the entry of the first frame that reached it. Every frame here is a Go frame (captureCallers
    // keeps no other), and nothing is ever inlined, so every frame with a name carries one; an unnamed
    // record keeps Go's nil. FuncForPC answers this same box (one *Func per function, as Go's). The box is a
    // HandleBox: Func is zero-size, and a plain box of it would be the zerobase, which every zero-size allocation
    // shares (golib's GoZeroBase), making every *Func equal to every other.
    internal static ж<Func> frameFunc(string function, uintptr entry)
    {
        if (function.Length == 0)
            return default!;

        lock (s_frameFuncs)
        {
            if (s_frameFuncs.TryGetValue(function, out ж<Func>? box))
                return box;

            box = new HandleBox<Func>(new Func());
            s_funcRecords.Add(box, new FuncRecord { Name = function, Pc = entry });
            s_frameFuncs[function] = box;
            return box;
        }
    }

    // A method's own position with no live frame: its first sequence point, reported the way
    // goFramePosition reports a frame -- the Go position its file's record maps it to, or the converted
    // C# position where the record has none -- and ("", 0) where no PDB names one.
    private static (string file, int line) syntheticFramePosition(System.Reflection.MethodBase method)
    {
        (string? csFile, int csLine) = methodSourcePosition(method);

        if (csFile is null || csLine <= 0)
            return (string.Empty, 0);

        string csPath = goSourcePath(csFile);
        GoPositionMapRecord? record = goPositionMapRecord(method, csPath);

        if (record is null)
            return isGeneratedFile(csPath) ? ("<autogenerated>", 1) : (csPath, csLine);

        int goLine = record.GoLineFor(csLine);

        return goLine <= 0 ? (csPath, csLine) : record.ReportedPosition(csPath, goLine);
    }

    // ------- FuncForPC / Func.Name / Func.Entry / Func.FileLine: a *Func recovered from a token -------
    //
    // The header above used to say a *Func has no managed referent. That was true when it was
    // written and stopped being true when ManagedPointerTokens landed (2026-08-29): reflect's
    // Value.Pointer() mints an identity token AND registers the object behind it, so a function
    // VALUE's token resolves back to its delegate, and a Callers() PC token already resolves to a
    // CallerFrameRecord carrying the Go-spelled name. Both are recoverable; nothing about PCs
    // being opaque tokens rather than addresses changed.
    //
    // What this does NOT restore is Go's *Func as a window onto pclntab — there is still no
    // symbol table and no inline tree. It answers the questions callers actually ask of a *Func
    // recovered from a function value or a traceback frame: its name (reflect's own abi_test.go
    // names every subtest `t.Run(runtime.FuncForPC(fn.Pointer()).Name(), ...)`, and answering ""
    // there made Go's testing package renumber the subtests #00, #01, ... turning one naming gap
    // into 83 orphaned comparison rows that read as 83 defects), and — since 2026-09-02 — its
    // Entry() and FileLine(pc). Both fell through to the auto-converted funcInfo()/firstmoduledata
    // walk until now, which is a permanent empty stub (symtab.cs's Ꮡfirstmoduledata, assigned
    // exactly once, to a moduledata whose pclntable is always empty) and could never resolve —
    // structurally, not intermittently, which is why TestCaller (runtime_test, symtab_test.go)
    // crashed the whole host on any goroutine that happened to reach Entry(). The record below
    // widens to carry the PC beside the name rather than adding a second table, so FuncForPC mints
    // both in the one mint site. Entry() returns the start of the span holding that PC (2026-09-26,
    // caller spans; the PC itself before) — this host's documented answer
    // to "what identifies this function" (PC values are opaque process-lifetime tokens, never
    // addresses; see the file header) — and FileLine(pc) resolves the SAME Go-position data
    // Callers()/Frames.Next() already serve, through callerFrameRecord. firstmoduledata and
    // Frame.Func are deliberately UNCHANGED by this arc: see docs/phase4/CENSUS-runtime-semantic-bill.md.
    // AMENDED 2026-09-28 (census A2, D3; COORD reopened the Frame.Func half): Frames.Next now sets
    // Frame.Func, one *Func interned per Go function (frameFunc, a record in this same table), because
    // Go leaves Func nil only for an inlined frame and no frame here is inlined.
    // AMENDED 2026-11-09 (the *Func identity seat): FuncForPC answers the SAME box, frameFunc's, one per Go
    // function. Until then FuncForPC interned one box per call-site ENTRY, so FuncForPC(pc) and a frame's Func
    // were not the same pointer where Go's are, and two call sites of one function gave two FuncForPC boxes but
    // one Frame.Func. runtime's TestFunctionAlignmentTraceback compares the two (frame.Func != f) and reaches the
    // comparison on an arm64 process, which skips its code-byte read. firstmoduledata stays unchanged.
    internal sealed class FuncRecord
    {
        public string Name = string.Empty;
        public uintptr Pc;
    }

    internal static readonly ConditionalWeakTable<object, FuncRecord> s_funcRecords = new();

    // FuncForPC returns a *Func describing the function the token names, or nil when the token
    // names nothing this host can resolve — which is Go's own answer for a pc in no function.
    //
    // ONE *Func PER GO FUNCTION, the box Frames.Next sets as Frame.Func (frameFunc). Go's *Func points into the
    // pclntab at its function, so FuncForPC answers the same pointer for every pc in it, at every call site, and a
    // frame of the function carries that pointer too: symtab_test.go walks `for FuncForPC(pc) == f { pc++ }` to the
    // function's end and then compares frame.Func with f. Entry() answers per function as well: the entry of the
    // first span that reached the function, as frameFunc has always recorded it. A call site's own span is
    // frameEntry's answer (GoCallerSpanEntry), no longer a *Func's.
    public static ж<Func> FuncForPC(uintptr pc)
    {
        string? name = managedFuncName(pc);

        if (string.IsNullOrEmpty(name))
            return default!;

        return frameFunc(name!, frameEntry(pc));
    }

} partial class runtimeᴛFunc {

    // Name returns the Go spelling recorded when the *Func was minted. A Func this host did not
    // mint carries no record and answers "", exactly as Go's Name() does for a nil *Func.
    public static @string Name(this ж<Func> Ꮡf)
    {
        if (Ꮡf == nil)
            return ""u8;

        return s_funcRecords.TryGetValue(Ꮡf, out FuncRecord? record) ? (@string)record.Name : ""u8;
    }

    // Entry returns the start of the span holding the PC this *Func was minted from (the PC itself
    // for a token outside every span, such as a function value's). Go's Entry() names "the entry
    // address of the function"; this host has no addresses, only opaque per-call-site tokens
    // (the file header's standing doctrine), and a token already IS this host's answer to which
    // function a *Func names — the same identity Name() reads out of the same record. A box with
    // no record (there should be none minted any other way) answers 0. A nil *Func FAULTS, as Go's
    // Entry does: it dereferences f.raw() with no nil check (only Name() checks), so the program
    // dies naming runtime.(*Func).Entry (TestTracebackRuntimeMethod).
    public static uintptr Entry(this ж<Func> Ꮡf)
    {
        if (Ꮡf == nil)
            throw RuntimeErrorPanic.NilPointerDereference();

        return s_funcRecords.TryGetValue(Ꮡf, out FuncRecord? record) ? record.Pc : 0;
    }

    // FileLine returns the Go position recorded for pc, exactly as Callers()/Frames.Next() already
    // resolve it — a CallerFrameRecord keyed directly by the token, with no per-function line
    // table to walk (each call site is its own token here, unlike Go's linker-built pclntab where
    // one function's *Func spans many pcs). Go's own doc is explicit that pc need not belong to f
    // ("anyone can call this function, and they might just be wrong about targetpc belonging to
    // f"), so this reads pc alone; the common case is a caller passing Ꮡf.Entry() straight back in,
    // which resolves because Entry() returns the start of the span FuncForPC minted Ꮡf from. No record
    // for pc answers Go's own no-position case: ("", 0). A nil *Func FAULTS, as Go's FileLine does
    // (it reads f.raw() with no nil check).
    public static (@string @file, nint line) FileLine(this ж<Func> Ꮡf, uintptr pc)
    {
        @string @file = default!;

        if (Ꮡf == nil)
            throw RuntimeErrorPanic.NilPointerDereference();

        CallerFrameRecord? record = callerFrameRecord(pc);

        if (record is null)
            return (@file, 0);

        @file = record.File;
        return (@file, record.Line);
    }

} partial class runtime_package {

    // The two token kinds a pc can be in this host, tried in the order that costs least.
    private static string? managedFuncName(uintptr pc)
    {
        // A Callers()/callers() PC: the record already holds the Go spelling goFrameName produced.
        if (callerFrameRecord(pc) is CallerFrameRecord record && record.Function.Length > 0)
            return record.Function;

        // A reflect Value.Pointer() token: resolves to the object the token named. For a function
        // value that is the delegate, whose MethodInfo is what goFrameName spells.
        object? referent = ManagedPointerTokens.Resolve((nuint)pc);

        while (referent is IInterfaceAdapter { Value: not null } adapter)
            referent = adapter.Value;

        // golib's one unwrap rule (GoFuncPair.Underlying): a defined func type's conversion `Fn(f)` is a delegate over
        // f's Invoke, and the function it names is f's, as in Go.
        if (referent is Delegate d)
            return goFrameName(global::go.golib.PullSeq.Function(d).Method, StackFrame.OFFSET_UNKNOWN, out _, unbound: !ManagedPointerTokens.IsMethodValue(d));

        // THE FALLBACK, and it is why this increment is two changes rather than one. A delegate's
        // token is now derived from its TARGET METHOD, so two method values of one method share a
        // token — and the box table above holds WEAK references, so the delegate that happened to
        // register last can be collected while another sharing the token is still live. Resolve then
        // answers nothing, and answering "" here is the exact failure that once made Go's testing
        // package renumber its subtests: one naming gap became 83 orphaned comparison rows that read
        // as 83 defects.
        //
        // The method is remembered strongly beside the weak box precisely so this question does not
        // depend on any delegate surviving. That makes the seam better than it was before the
        // collapse rather than merely as good: today a collected function value is unrecoverable, and
        // after this it is not.
        if (ManagedPointerTokens.ResolveDelegateMethod((nuint)pc) is {} method)
            return goFrameName(method, StackFrame.OFFSET_UNKNOWN, out _, unbound: !ManagedPointerTokens.IsMethodValueToken((nuint)pc));

        return null;
    }

    // ---- the guard's view (RuntimeCallerPCSpanTests): GolibTests is outside runtime's
    //      InternalsVisibleTo grant, and its own methods are not Go frames, so this Go-prefixed
    //      public helper owns the two call sites the guard needs ----

    /// <summary>Returns the PCs <c>Callers(1, ...)</c> records at two DISTINCT call sites in this
    /// one function: the frame each names is this probe, at a different site.</summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    public static (uintptr first, uintptr second) GoCallerSitesProbe()
    {
        slice<uintptr> a = new slice<uintptr>(1);
        slice<uintptr> b = new slice<uintptr>(1);
        Callers(1, a);
        Callers(1, b);
        return (a[0], b[0]);
    }

    /// <summary>Returns the entry of the span holding <paramref name="pc"/> (frameEntry): a call site's own span,
    /// which FuncForPC's *Func no longer reports now that it is one per function.</summary>
    public static uintptr GoCallerSpanEntry(uintptr pc) => frameEntry(pc);

    /// <summary>Returns the first and last value the caller-span band can ever hold: the start of span 0
    /// and the end of span <c>int.MaxValue</c>, the largest index the record list can reach.</summary>
    public static (uintptr first, uintptr last) GoCallerSpanBand()
    {
        return (callerSpanStart(0), callerSpanStart(int.MaxValue) + (((nuint)1 << CallerSpanShift) - 1));
    }

    /// <summary>Records <c>Callers(1, ...)</c> two frames deep beneath a converted linkname forwarder's
    /// shape: this probe calls a [StackTraceHidden] forwarder, which calls the recording function. Go
    /// has no frame for a forwarder, so the second frame must name this probe.</summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    public static slice<uintptr> GoForwardedCallersProbe()
    {
        return goHiddenForwarderProbe();
    }

    [System.Diagnostics.StackTraceHidden]
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static slice<uintptr> goHiddenForwarderProbe()
    {
        return goCallersRecordingProbe();
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static slice<uintptr> goCallersRecordingProbe()
    {
        slice<uintptr> pc = new slice<uintptr>(2);
        Callers(1, pc);
        return pc;
    }

    /// <summary>Renders the crash traceback of a panic raised beneath a [StackTraceHidden] forwarder
    /// probe, as an unrecovered panic's report prints it. Go has no frame for a forwarder, so the
    /// traceback must name the raising function and this probe, and never the forwarder.</summary>
    [MethodImpl(MethodImplOptions.NoInlining)]
    public static string GoForwardedPanicTraceProbe()
    {
        try
        {
            goHiddenPanicForwarderProbe();
        }
        catch (PanicException panic)
        {
            return crashTraceback(panic, panic);
        }

        return string.Empty;
    }

    [System.Diagnostics.StackTraceHidden]
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void goHiddenPanicForwarderProbe()
    {
        goPanicRaisingProbe();
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void goPanicRaisingProbe()
    {
        throw panic((@string)"probe");
    }

    // ---- the guard's view (GolibTests RuntimeStopTheWorldContractTests) ----

    /// <summary>
    /// Two stop/start-the-world pairs in sequence, each on its own goroutine, the shape of
    /// TestDebugLog followed by TestDebugLogInterleaving. Returns the first pair's failure by name,
    /// if it had one, and whether the second pair got through worldsema within the timeout: a
    /// first pair that dies while holding worldsema leaves the second parked for ever.
    /// </summary>
    public static (string? firstFailure, bool secondCompleted) GoStopTheWorldTwiceProbe(int timeoutMs)
    {
        string? firstFailure = null;

        using (ManualResetEventSlim first = new(false))
        {
            Goroutine.Start(() =>
            {
                try
                {
                    worldStop stw = stopTheWorld(stwUnknown);
                    startTheWorld(stw);
                }
                catch (Exception ex)
                {
                    firstFailure = $"{ex.GetType().Name}: {ex.Message}";
                }

                first.Set();
            });

            if (!first.Wait(timeoutMs))
                return ("the first stop-the-world never returned", false);
        }

        ManualResetEventSlim second = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                worldStop stw = stopTheWorld(stwUnknown);
                startTheWorld(stw);
            }
            catch (Exception)
            {
                // A failure of the second pair still returned, which is not what this watches.
            }

            second.Set();
        });

        // The event is not disposed: on a leak the parked goroutine still holds it.
        return (firstFailure, second.Wait(timeoutMs));
    }

    /// <summary>
    /// worldsema's and metricsSema's holders across a REUSED thread (golib's GoroutineThreadPool): goroutine A
    /// takes both and ends without releasing either -- the stale-holder shape -- and goroutine B, run until it
    /// lands on A's thread, calls the releases a holder makes. Returns whether B landed on A's thread and whether
    /// both locks were still A's afterwards, then releases what A still holds.
    /// </summary>
    public static (bool sameThread, bool worldsemaStillHeld, bool metricsSemaStillHeld) GoSemaHolderReuseProbe(int timeoutMs)
    {
        worldStop stw = default;
        int threadA = 0;
        long worldKey = 0, metricsKey = 0;

        using (ManualResetEventSlim taken = new(false))
        {
            Goroutine.Start(() =>
            {
                stw = stopTheWorld(stwUnknown);
                metricsLock();
                worldKey = Volatile.Read(ref s_worldsemaHolder);
                metricsKey = Volatile.Read(ref s_metricsSemaHolder);
                threadA = Environment.CurrentManagedThreadId;
                taken.Set();
            });

            if (!taken.Wait(timeoutMs))
                return (false, false, false);
        }

        bool sameThread = false;

        // A's worker goes back to the idle set after A's body; B is retried until it lands there.
        for (int attempt = 0; attempt < 20 && !sameThread; attempt++)
        {
            using ManualResetEventSlim done = new(false);

            Goroutine.Start(() =>
            {
                if (Environment.CurrentManagedThreadId == threadA)
                {
                    sameThread = true;
                    startTheWorld(stw);
                    metricsUnlock();
                }

                done.Set();
            });

            done.Wait(timeoutMs);
        }

        bool worldHeld = Volatile.Read(ref s_worldsemaHolder) == worldKey;
        bool metricsHeld = Volatile.Read(ref s_metricsSemaHolder) == metricsKey;

        // Release what A still holds, so no later caller parks on it.
        if (Interlocked.CompareExchange(ref s_metricsSemaHolder, 0, metricsKey) == metricsKey)
            s_metricsSema.Release();

        if (Interlocked.CompareExchange(ref s_worldsemaHolder, 0, worldKey) == worldKey)
            semrelease1(Ꮡworldsema, true, 0);

        return (sameThread, worldHeld, metricsHeld);
    }

    /// <summary>
    /// One stop/start-the-world pair on the calling thread, with a GC reason (stwGCMarkTerm) or an
    /// other one (stwUnknown). What it raises propagates.
    /// </summary>
    public static void GoStopTheWorldPair(bool gcReason)
    {
        worldStop stw = stopTheWorld(gcReason ? stwGCMarkTerm : stwUnknown);
        startTheWorld(stw);
    }

    /// <summary>
    /// The four /sched/pauses sample counts, read the way runtime/metrics reads them: each
    /// histogram written into a metric value, every bucket summed (underflow and overflow included),
    /// which is exactly what TestSchedPauseMetrics' sampleCount adds up.
    /// </summary>
    public static (uint64 stoppingGC, uint64 stoppingOther, uint64 totalGC, uint64 totalOther) GoStwPauseSampleCounts()
    {
        // metrics.Read's own order: the metrics lock, then initMetrics (which sets timeHistBuckets,
        // the bucket boundaries every time histogram writes against), then the reads.
        metricsLock();

        try
        {
            initMetrics();

            return (count(Ꮡsched.of(schedt.ᏑstwStoppingTimeGC)), count(Ꮡsched.of(schedt.ᏑstwStoppingTimeOther)),
                    count(Ꮡsched.of(schedt.ᏑstwTotalTimeGC)), count(Ꮡsched.of(schedt.ᏑstwTotalTimeOther)));
        }
        finally
        {
            metricsUnlock();
        }

        static uint64 count(ж<timeHistogram> h)
        {
            ж<metricValue> value = Ꮡ(new metricValue(nil));
            h.write(value);
            ж<metricFloat64Histogram> hist = (ж<metricFloat64Histogram>)(uintptr)value.Value.pointer;
            uint64 n = 0;

            slice<uint64> counts = hist.Value.counts;

            for (nint i = 0; i < len(counts); i++)
                n += counts[i];

            return n;
        }
    }

    /// <summary>
    /// flushallmcaches, as ReadMemStatsSlow, ReadMetricsSlow and readmemstats_m reach it inside their
    /// stopped world. Returns what it raised by type and message, or null if it returned.
    /// </summary>
    public static string? GoFlushAllMcachesProbe()
    {
        try
        {
            flushallmcaches();
            return null;
        }
        catch (Exception ex)
        {
            return $"{ex.GetType().Name}: {ex.Message}";
        }
    }

    /// <summary>
    /// THE LEAK ARM. A goroutine stops the world and then panics INSIDE the stopped-world region,
    /// under a frame that recovers, the way a test body recovers what its callee raised. Then a
    /// second goroutine stops and starts the world. Returns whether the region was entered, what the
    /// first goroutine recovered, and whether the second pair got through worldsema within the
    /// timeout. Go would throw "panic during preemptoff" here; the managed contract releases
    /// worldsema as the panic leaves the region, so the next stop does not park on it.
    /// </summary>
    public static (bool regionEntered, string? recovered, bool secondCompleted) GoStopTheWorldRegionPanicProbe(int timeoutMs)
    {
        bool regionEntered = false;
        string? recovered = null;

        using (ManualResetEventSlim first = new(false))
        {
            Goroutine.Start(() =>
            {
                try
                {
                    GoFrame frame = default;

                    try
                    {
                        frame.Push(() => recovered = recover()?.ToString());
                        stopTheWorld(stwUnknown);
                        regionEntered = true;
                        throw panic((@string)"a panic inside a stop-the-world region");
                    }
                    catch (Exception ex) when (GoFrame.IsPanic(ex, out PanicException? p))
                    {
                        GoFrame.Capture(p);
                    }
                    finally
                    {
                        frame.Run();
                    }
                }
                catch (Exception ex)
                {
                    recovered ??= $"escaped: {ex.GetType().Name}: {ex.Message}";
                }

                first.Set();
            });

            if (!first.Wait(timeoutMs))
                return (regionEntered, "the first goroutine never finished", false);
        }

        ManualResetEventSlim second = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                worldStop stw = stopTheWorld(stwUnknown);
                startTheWorld(stw);
            }
            catch (Exception)
            {
                // A failure of the second pair still returned, which is not what this watches.
            }

            second.Set();
        });

        bool secondCompleted = second.Wait(timeoutMs);

        // On a leak, release the permit the panic left held so the parked goroutine finishes and a
        // red arm does not park every later stop in the test host. The reading is taken first.
        if (!secondCompleted)
            semrelease(Ꮡworldsema);

        return (regionEntered, recovered, secondCompleted);
    }

    /// <summary>
    /// THE metricsSema LEAK ARM, the same shape: a goroutine takes metricsLock and then panics
    /// INSIDE the region under a recovering frame; a second goroutine then takes and releases
    /// metricsLock. The 2026-09-26 park came from this lock (readMetricsLocked threw while holding
    /// it). Returns whether the region was entered, what was recovered, and whether the second
    /// goroutine got the lock within the timeout.
    /// </summary>
    public static (bool regionEntered, string? recovered, bool secondCompleted) GoMetricsRegionPanicProbe(int timeoutMs)
    {
        bool regionEntered = false;
        string? recovered = null;

        using (ManualResetEventSlim first = new(false))
        {
            Goroutine.Start(() =>
            {
                try
                {
                    GoFrame frame = default;

                    try
                    {
                        frame.Push(() => recovered = recover()?.ToString());
                        metricsLock();
                        regionEntered = true;
                        throw panic((@string)"a panic inside a metricsSema region");
                    }
                    catch (Exception ex) when (GoFrame.IsPanic(ex, out PanicException? p))
                    {
                        GoFrame.Capture(p);
                    }
                    finally
                    {
                        frame.Run();
                    }
                }
                catch (Exception ex)
                {
                    recovered ??= $"escaped: {ex.GetType().Name}: {ex.Message}";
                }

                first.Set();
            });

            if (!first.Wait(timeoutMs))
                return (regionEntered, "the first goroutine never finished", false);
        }

        ManualResetEventSlim second = new(false);

        Goroutine.Start(() =>
        {
            metricsLock();
            metricsUnlock();
            second.Set();
        });

        bool secondCompleted = second.Wait(timeoutMs);

        // On a leak, release the permit the panic left held (see the worldsema arm above).
        if (!secondCompleted)
            metricsUnlock();

        return (regionEntered, recovered, secondCompleted);
    }

    /// <summary>
    /// readMetricsLocked as ReadMetricsSlow (export_test) reaches it: the metrics lock and
    /// initMetrics, then the RAW ADDRESS of the caller's []runtime/metrics.Sample backing store.
    /// What it raises propagates; the lock is released either way, so a red arm leaks nothing.
    /// </summary>
    public static void GoReadMetricsLockedProbe(@unsafe.Pointer samplesp, nint len, nint cap)
    {
        metricsLock();

        try
        {
            initMetrics();
            readMetricsLocked(samplesp, len, cap);
        }
        finally
        {
            metricsUnlock();
        }
    }

    /// <summary>
    /// The shape of runtime's TestDebugLog without its ResetDebugLog: one record written through a
    /// debug logger, then the dump DumpDebugLog takes (printDebugLogImpl into the goroutine's
    /// writebuf). Returns the dump. What it raises propagates.
    /// </summary>
    public static string GoDebugLogRoundTripProbe(string text)
    {
        dlogImpl().s(text).end();

        ж<g> gp = getg();
        gp.Value.writebuf = new slice<byte>(0, 1 << 20);

        try
        {
            printDebugLogImpl();
            return ((@string)gp.Value.writebuf).ToString();
        }
        finally
        {
            gp.Value.writebuf = default!;
        }
    }

    // ---- the guard's view (GolibTests RuntimeGCPacerKnobTests) ----

    /// <summary>
    /// The GC pacer's two knobs as the runtime holds them (gcController.gcPercent and memoryLimit, what
    /// /gc/gogc:percent and /gc/gomemlimit:bytes read), beside what readGOGC and readGOMEMLIMIT compute
    /// from the runtime's environment snapshot now.
    /// </summary>
    public static (int32 gcPercent, int64 memoryLimit, int32 fromGOGC, int64 fromGOMEMLIMIT) GoGCPacerKnobsProbe() =>
        (ᏑgcController.of(gcControllerState.ᏑgcPercent).Load(), ᏑgcController.of(gcControllerState.ᏑmemoryLimit).Load(),
         readGOGC(), readGOMEMLIMIT());

    /// <summary>
    /// Runs the pacer's startup step (gcinitController) over a SUBSTITUTED environment snapshot, then
    /// <paramref name="body"/>. The runtime's environment snapshot and the whole gcController are
    /// restored afterwards, whatever the body does.
    /// </summary>
    public static void GoGCPacerFromEnvironmentProbe(string[] environment, Action body)
    {
        slice<@string> savedEnvs = envs;
        gcControllerState savedController = gcController;

        try
        {
            slice<@string> snapshot = new slice<@string>(environment.Length);

            for (int i = 0; i < environment.Length; i++)
                snapshot[i] = environment[i];

            envs = snapshot;
            gcinitController();
            body();
        }
        finally
        {
            envs = savedEnvs;
            gcController = savedController;
        }
    }

    // ---- the guard's view (GolibTests RuntimeSchedZeroValueTests) ----

    /// <summary>
    /// The lengths of the count arrays of the five time histograms Go's schedt embeds by value
    /// (timeToRun and the four stop-the-world ones). Go's zero value holds each as a zeroed
    /// [timeHistNumBuckets*timeHistNumSubBuckets]atomic.Uint64; a zero length here means sched was
    /// built as default(schedt), which skips the field initializers that allocate those arrays, and a
    /// record into any of them indexes out of range.
    /// </summary>
    public static (nint timeToRun, nint stwStoppingGC, nint stwStoppingOther, nint stwTotalGC, nint stwTotalOther) GoSchedHistogramLengths() =>
        (len(sched.timeToRun.counts), len(sched.stwStoppingTimeGC.counts), len(sched.stwStoppingTimeOther.counts),
         len(sched.stwTotalTimeGC.counts), len(sched.stwTotalTimeOther.counts));

    /// <summary>
    /// Go's timeHistNumBuckets * timeHistNumSubBuckets: the length every one of those arrays has in Go.
    /// </summary>
    public static nint GoTimeHistogramLength => timeHistNumBuckets * timeHistNumSubBuckets;

    /// <summary>
    /// GolibTests' probe for shrinkstack's refusal (RuntimeHostFatalRefusalTests): shrinks the
    /// calling goroutine's stack, as runtime's ShrinkStackAndVerifyFramePointers export does, and
    /// returns what it raised, or null if it returned.
    /// </summary>
    public static string? GoShrinkstackRefusalProbe(int timeoutMs) =>
        RunRefusalProbe(timeoutMs, "shrinkstack", () => shrinkstack(getg()));

    private static string? RunRefusalProbe(int timeoutMs, string name, Action call)
    {
        string? failure = $"{name} never returned";

        using ManualResetEventSlim returned = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                call();
                failure = null;
            }
            catch (Exception ex)
            {
                failure = $"{ex.GetType().Name}: {ex.Message}";
            }

            returned.Set();
        });

        returned.Wait(timeoutMs);
        return failure;
    }

    /// <summary>The address range of this runtime's Go TEXT: every program counter it hands to Go code
    /// lies inside it -- caller tokens from the caller-span band's base, function PCs in GoSyntheticPC's
    /// band above it. runtime/pprof reports it as the executable's text mapping (proto_*_impl.cs), the
    /// role Go's own text segment plays, so a profile location built from one of these PCs has a
    /// mapping. <c>end</c> is exclusive, so the single address <c>ulong.MaxValue</c> is outside.</summary>
    public static (ulong start, ulong end) GoSyntheticTextRange()
    {
        return ((ulong)s_callerSpanBase, ulong.MaxValue);
    }

    /// <summary>
    /// GolibTests' probe for traceMap (RuntimeTraceMapTests): puts each string twice into a fresh
    /// traceMap, as runtime's TraceMap export does, resets it, and repeats. Returns one line per put
    /// ("s=id,inserted"), or what the puts raised.
    /// </summary>
    public static string GoTraceMapProbe(string[] values, int rounds)
    {
        StringBuilder reading = new();

        try
        {
            ж<traceMap> tab = @new<traceMap>();

            for (int round = 0; round < rounds; round++)
            {
                for (int pass = 0; pass < 2; pass++)
                {
                    foreach (string value in values)
                    {
                        @string s = value;
                        (uint64 id, bool inserted) = tab.put(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(s)), (uintptr)len(s));
                        reading.Append($"{value}={id},{inserted};");
                    }
                }

                tab.reset();
            }
        }
        catch (Exception ex)
        {
            reading.Append($"{ex.GetType().Name}: {ex.Message}");
        }

        return reading.ToString();
    }

    // rawstring (string.go) allocates storage for a new string; the returned string and byte slice both
    // refer to the same storage, which the caller fills through the slice and then drops. Go takes it
    // from mallocgc, which this host does not run (there is no Go heap), so the converted body died in
    // mallocgcTiny on an anonymous nil dereference. One managed byte[] backs both views: @string(byte[])
    // wraps its argument without copying, and no @string hands out a writable view of its bytes, so
    // the slice is the only writer. The storage is zeroed, which Go permits ("not zeroed" is what
    // callers may not rely on).
    internal static (@string s, slice<byte> b) rawstring(nint size)
    {
        byte[] backing = AllocationCounter.NewArray<byte>(size);
        return (new @string(backing), new slice<byte>(backing));
    }

    // GoRawstringProbe is the GolibTests seam for rawstring (GolibTests is outside the
    // InternalsVisibleTo grant). It fills the returned byte slice and reads the string back, which is
    // rawstring's contract: the string and the slice refer to the same storage.
    public static @string GoRawstringProbe(nint size, byte fill)
    {
        var (s, b) = rawstring(size);

        for (nint i = 0; i < size; i++)
            b[i] = fill;

        return s;
    }

    // efaceHash (alg.go) is the hash Go gives an interface value. Go's body hands nilinterhash a pointer
    // to the interface variable, which reads the eface and hashes its data word by the dynamic type.
    // Here the variable is a managed reference with no address, so the converted body died in the
    // arm-2a refusal ("*eface over 0x...") and took runtime's TestSmhasherAvalanche with it. This
    // hashes the dynamic VALUE instead, on Go's own rules for the part that is expressible: a nil
    // interface hashes to its seed, an unhashable dynamic type panics naming it (the topmost type, as
    // Go's comment asks), and the value is hashed as c1 * typehash(t, value, seed ^ c0).
    //
    // typehash over a managed value covers the two shapes whose memory is the value itself: a
    // regular-memory kind (bool, the integers, uintptr) hashed over its own bytes at Go's size (the
    // memhash32/memhash64/memhash split typehash applies), and a string hashed over its content
    // (strhash is memhash over the bytes). Every other kind (floats, complex, arrays, structs,
    // nested interfaces, pointers) needs a walk over fields or an address this host does not have,
    // and is refused by name below instead of hashed to a number that would look real.
    //
    // ifaceHash (below) is the same hash over interface{ F() }: Go's interhash reads the itab's type and hashes
    // the data word by that dynamic type exactly as nilinterhash does, so both share interfaceValueHash. It waited
    // for the converter to lift a manual declaration's signature (the placeholder now declares the lifted
    // ifaceHash_i, which this body names as converted code does; it is never declared by hand).
    internal static uintptr efaceHash(any i, uintptr seed) => interfaceValueHash(i, seed);

    internal static uintptr ifaceHash(ifaceHash_i i, uintptr seed) => interfaceValueHash(i, seed);

    private sealed class RawBoxData
    {
        #pragma warning disable CS0649 // Never assigned: Unsafe.As reinterprets a boxed value through this class, so Data names the box's first payload byte.
        public byte Data;
        #pragma warning restore CS0649
    }

    private static uintptr interfaceValueHash(object? v, uintptr h)
    {
        if (v is null)
            return h;

        ж<_type> Ꮡt = abi.TypeOf(v);

        if ((~Ꮡt).Equal == default!)
            throw panic(((errorString)("hash of unhashable type "u8 + toRType(Ꮡt).@string())));

        return c1 * dynamicValueHash(Ꮡt, v, (uintptr)(h ^ c0));
    }

    private static uintptr dynamicValueHash(ж<_type> Ꮡt, object v, uintptr h)
    {
        // The value the descriptor describes: an adapter carrier unwraps to the Go value it stands for,
        // as abi.TypeOf's own classification did.
        while (v is IInterfaceAdapter { Value: not null } carrier)
            v = carrier.Value;

        if (v is IValueAdapter { Value: not null } valueAdapter)
            v = valueAdapter.Value;

        abi.Kind kind = Ꮡt.Kind();

        if (kind >= abi.Bool && kind <= abi.Uintptr)
        {
            // Regular memory: the payload of the boxed value type IS the value, at its Go size.
            int size = (int)Ꮡt.Value.Size_;

            if (!v.GetType().IsValueType || size == 0)
                throw panic("runtime: efaceHash: a " + kind + " value of dynamic type " + v.GetType().FullName + " is not a boxed value the managed host can hash");

            byte[] bytes = new byte[size];
            MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<RawBoxData>(v).Data, size).CopyTo(bytes);
            return hashManagedBytes(bytes, h);
        }

        if (kind == abi.String && v is @string s)
        {
            byte[] bytes = new byte[len(s)];
            s.ToSpan().CopyTo(bytes);
            return hashManagedBytes(bytes, h);
        }

        throw panic("runtime: efaceHash: hashing a " + kind + " value is not implemented by the managed host");
    }

    // hashManagedBytes hashes a byte[] through the retained-box route memhash accepts (hash_impl.cs, rule 2:
    // a pointer minted from an element of a managed byte[]), with the memhash32/memhash64 split typehash
    // applies to a 4- or 8-byte regular-memory type. An empty array has no element to point at, so a
    // one-byte stand-in carries the pointer for the zero-length hash.
    private static uintptr hashManagedBytes(byte[] bytes, uintptr h)
    {
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(@unsafe.StringData(new @string(bytes.Length == 0 ? new byte[1] : bytes)));

        return bytes.Length switch
        {
            4 => memhash32(p, h),
            8 => memhash64(p, h),
            _ => memhash(p, h, (uintptr)(nuint)bytes.Length)
        };
    }

    // GoIfaceHashProbe is the GolibTests seam for ifaceHash (alg.go): the hash Go gives a value held in
    // interface{ F() }. GolibTests cannot name the lifted ifaceHash_i, so the argument arrives as an object
    // and only null is passable from there; the value-hashing arms are the ones GoEfaceHashProbe covers and
    // TestSmhasherAvalanche's IfaceKey row reads through the runtime's own converted test types.
    public static uintptr GoIfaceHashProbe(object? i, uintptr seed) => ifaceHash((ifaceHash_i)i!, seed);

    // GoEfaceHashProbe is the GolibTests seam for efaceHash (GolibTests is outside the
    // InternalsVisibleTo grant): the hash Go gives an interface value, as export_test.go's EfaceHash does.
    public static uintptr GoEfaceHashProbe(any i, uintptr seed) => efaceHash(i, seed);

    // M:N: a hidden async twin runs as its state machine's MoveNext, on a compiler-generated nested
    // type named `<childꞏtwin>d__N`. A frame there is named for the function the twin was generated from. The
    // state machine's IL offsets say nothing about that function, so the offset is dropped.
    private static string goTwinFrameName(System.Reflection.MethodBase method, int ilOffset, out string symbol) =>
        goTwinOrigin(method) is { } origin ? goFrameName(origin, StackFrame.OFFSET_UNKNOWN, out symbol) : goFrameName(method, ilOffset, out symbol);

    // The suffix the twin generator gives a hidden async twin's name.
    private const string TwinSuffix = "ꞏtwin";

    // The function a twin's state machine was generated from, for the MoveNext of one; null for any other method, a
    // literal's machine (`<<outerꞏtwin>b__X>d`, named by goTwinLiteralName), and a twin whose stamp cannot be read. M:N
    // item 7d: the origin is the one its [GoTwinOf] stamp names (twinStamp), never the first method of the name.
    private static System.Reflection.MethodBase? goTwinOrigin(System.Reflection.MethodBase method)
    {
        if (method.Name != "MoveNext" || method.DeclaringType is not { Name: { } machine } type || !machine.StartsWith('<') ||
            machine.StartsWith("<<", StringComparison.Ordinal) || !machine.Contains(TwinSuffix + ">d__", StringComparison.Ordinal))
        {
            return null;
        }

        return twinStamp(type).Origin;
    }

    // A function literal's Go name without its package, from the GoFuncAttribute the converter writes on the lambda or
    // local function it emits, or null. A twin's literal frame is the MoveNext of its state machine (goTwinLiteralName);
    // the attribute is on the stub the machine was generated for, which TwinGenerator writes beside its [GoTwinOf] stamp.
    private static string? goFuncLiteral(System.Reflection.MethodBase method)
    {
        if (method.GetCustomAttributes(typeof(GoFuncAttribute), inherit: false) is [GoFuncAttribute literal])
            return literal.Name;

        if (goTwinLiteralName(method) is not string stub || method.DeclaringType?.DeclaringType is not Type closure)
            return null;

        const System.Reflection.BindingFlags all = System.Reflection.BindingFlags.Static | System.Reflection.BindingFlags.Instance |
            System.Reflection.BindingFlags.Public | System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

        foreach (System.Reflection.MethodInfo candidate in closure.GetMethods(all))
        {
            if (candidate.Name == stub && candidate.GetCustomAttributes(typeof(GoFuncAttribute), inherit: false) is [GoFuncAttribute twin])
                return twin.Name;
        }

        return null;
    }

    // M:N (A2). A function literal written in a twin and started as a goroutine is an async lambda:
    // a stub named `<outerꞏtwin>b__X` and a state machine `<<outerꞏtwin>b__X>d` whose MoveNext holds the
    // literal's body. That MoveNext is the literal's frame, so it answers to the stub's name: the name a
    // literal's frame is read from (goFrameName). So does the MoveNext of an iterator literal written as a C#
    // iterator, `<<outer>g__outer_funcN|X>d` (J627). Null for any other method. The positions stay MoveNext's
    // own, since the stub has none.
    private static string? goTwinLiteralName(System.Reflection.MethodBase method)
    {
        if (method.Name != "MoveNext" || method.DeclaringType is not { Name: { } machine })
            return null;

        if (!machine.StartsWith("<<", StringComparison.Ordinal) || !machine.EndsWith(">d", StringComparison.Ordinal))
            return null;

        return machine.IndexOf(TwinSuffix + ">", StringComparison.Ordinal) > 2 ||
            typeof(System.Collections.IEnumerator).IsAssignableFrom(method.DeclaringType) ? machine[1..^2] : null;
    }

    // M:N (A2), item 7d. A SUSPENDED TWIN AS A FRAME: its MoveNext, at the line of the call it awaits, read
    // from its [GoTwinOf] stamp at the machine's state (twinStamp). The pc is interned per machine and state, so the same
    // twin met parked at the same await is one pc. A twin whose stamp or state cannot be read is a frame with its name
    // and its first line; nothing here throws.
    private static uintptr? parkedTwinFrame(GoTaskCore twin, GoTaskCore? callee)
    {
        if (twin.MachineSnapshot is not { } machine)
            return null;

        TwinStamp stamp = twinStamp(machine.GetType());

        // The rule the live walk applies to a frame: the runtime's own driver of a goroutine's twin is a
        // suspended state machine too, and is no Go frame parked as it is none on the stack.
        if (stamp.MoveNext is null || !isGoSourceFrame(stamp.MoveNext))
            return null;

        (int state, int csLine, int call) = stamp.Await(machine);

        // The awaited call is named by the callee it awaits (that twin's origin), as the plain method's IL named it, so
        // the position map's per-call table gives a later-line call its own Go line.
        string? calleeName = callee?.MachineSnapshot is { } calleeMachine && twinStamp(calleeMachine.GetType()).Origin is { } calleeOrigin
            ? goCalleeName(calleeOrigin)
            : null;

        // The key's offset is no IL offset (the stamp carries a line): -2 - state keeps each await apart, and apart from
        // every real offset and from -1 (unknown).
        CallSiteKey key = new(stamp.MoveNext.MethodHandle, -2 - state, false, true, false, null);

        lock (s_callerTableLock)
        {
            if (!s_callSiteTokens.TryGetValue(key, out nuint token))
            {
                s_callerRecords.Add(new CallerFrameRecord { Method = stamp.MoveNext, ILOffset = -1, ReturnAddress = true, StampedCsLine = csLine, StampedCall = call, StampedCallee = calleeName });
                token = callerSpanStart(s_callerRecords.Count - 1) + ((nuint)1 << (CallerSpanShift - 1));
                s_callSiteTokens[key] = token;
            }

            return token;
        }
    }

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<Type, TwinStamp> s_twinStamps = new();

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2067",
        Justification = "A twin's machine is read for its MoveNext, its state field and its kickoff's [GoTwinOf]; a member the trimmer removed makes the frame degrade to its name, never throw.")]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "As above: a missing member degrades the frame.")]
    private static TwinStamp twinStamp(Type machine) => s_twinStamps.GetOrAdd(machine, static type => new TwinStamp(type));

    // M:N item 7d (docs/phase4/DATA-mn-origin-table.md). A twin's state machine read through its kickoff's [GoTwinOf]
    // stamp, which go2cs-gen's TwinGenerator writes: the kickoff is the method of the machine's declaring type whose
    // AsyncStateMachineAttribute names exactly this machine (identity, not a name); the origin is the ONE method of the
    // stamp's host named as the stamp says with exactly its parameters (by-ref stripped, a generic type open, null for a
    // type parameter); a parked await's line is the stamp's line at the machine's state (the compiler numbers awaits in
    // source order, which GenTests' TwinStampTests holds every stamp to). No member is found by its name alone and no IL
    // is read. The one reflection left is the state field's value. Anything missing (no stamp, two matching methods, a
    // trimmed member) leaves Origin null and the line 0, so the frame keeps its own name and first line.
    private sealed class TwinStamp
    {
        public readonly System.Reflection.MethodBase? MoveNext;

        public readonly System.Reflection.MethodBase? Origin;

        private readonly int[] m_sites = [];
        private readonly int[] m_calls = [];
        private readonly System.Reflection.FieldInfo? m_state;

        [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070",
            Justification = "A missing member degrades the frame to its name; see twinStamp.")]
        [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075",
            Justification = "A missing member degrades the frame to its name; see twinStamp.")]
        public TwinStamp(Type machine)
        {
            const System.Reflection.BindingFlags members = System.Reflection.BindingFlags.Instance | System.Reflection.BindingFlags.Public |
                System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.DeclaredOnly;

            const System.Reflection.BindingFlags declared = members | System.Reflection.BindingFlags.Static;

            try
            {
                MoveNext = machine.GetMethod("MoveNext", members);
                m_state = machine.GetField(StateField, members);

                foreach (System.Reflection.MethodInfo kickoff in machine.DeclaringType?.GetMethods(declared) ?? [])
                {
                    if (System.Reflection.CustomAttributeExtensions.GetCustomAttribute<AsyncStateMachineAttribute>(kickoff)?.StateMachineType != machine)
                        continue;

                    if (System.Reflection.CustomAttributeExtensions.GetCustomAttribute<GoTwinOfAttribute>(kickoff) is { } stamp)
                    {
                        m_sites = stamp.AwaitSites;
                        m_calls = stamp.CallOrdinals;
                        Origin = resolve(stamp, declared);
                    }

                    break;
                }
            }
            catch (Exception)
            {
                // A machine the runtime cannot read keeps its frame's own name and first line.
            }
        }

        // The suspended `machine`'s state, the converted file's line of the call it awaits there (0 where not known),
        // and that call's ordinal among its statement's same-name calls ((ordinal << 16) | total; 0 where not known).
        public (int State, int Line, int Call) Await(object machine)
        {
            try
            {
                if (m_state?.GetValue(machine) is not int state || (uint)state >= (uint)m_sites.Length)
                    return (-1, 0, 0);

                return (state, m_sites[state], (uint)state < (uint)m_calls.Length ? m_calls[state] : 0);
            }
            catch (Exception)
            {
                return (-1, 0, 0);
            }
        }

        [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075",
            Justification = "The stamp's host is a type the twin names; a method the trimmer removed leaves the origin unknown.")]
        private static System.Reflection.MethodBase? resolve(GoTwinOfAttribute stamp, System.Reflection.BindingFlags declared)
        {
            System.Reflection.MethodBase? found = null;

            foreach (System.Reflection.MethodInfo candidate in stamp.Host.GetMethods(declared))
            {
                if (candidate.Name != stamp.Name || !parametersMatch(candidate.GetParameters(), stamp.Parameters))
                    continue;

                if (found is not null)
                    return null;

                found = candidate;
            }

            return found;
        }

        private static bool parametersMatch(System.Reflection.ParameterInfo[] actual, Type?[] stamped)
        {
            if (actual.Length != stamped.Length)
                return false;

            for (int i = 0; i < actual.Length; i++)
            {
                Type type = actual[i].ParameterType is { IsByRef: true } byRef ? byRef.GetElementType()! : actual[i].ParameterType;

                if (stamped[i] is not { } expected)
                {
                    if (!type.ContainsGenericParameters || type.IsConstructedGenericType)
                        return false;
                }
                else if ((type.IsGenericType ? type.GetGenericTypeDefinition() : type) != expected)
                {
                    return false;
                }
            }

            return true;
        }

        private const string StateField = "<>1__state";
    }

    // runtime/debug.SetMaxThreads: sched.maxmcount is the M:N scheduler's thread ceiling, which golib owns. Kept at the
    // end of the class, so it moves no cited line above it.
    public static nint SetMaxThreadsManaged(nint @in) => global::go.golib.GoScheduler.SetMaxThreads(@in);
}

// This file takes field views of metricData and the emission does not, so its stamp is this file's
// (the converter stamps the types its emission views).
partial class runtime_package { [GoBoxViews] partial struct metricData {} }

// THE CALL THROUGH A FUNCTION VALUE. The IL names the delegate's Invoke, never the function the frame inside is, so no rule
// above relates that call to its callee, and the line was the one returnSiteILOffset's first call gave: `for _, fn := range
// handlers { fn(l, r) }` read the `for` line, and a call whose last argument builds the variadic wrapper read the statement
// after it (k8s.io/apimachinery's TestHandleCrashContextual: klog's header one line late).
partial class runtime_package {
    // The IL offset of the delegate Invoke `method` is suspended in, given the reported offset and the frame inside it, or -1
    // where that is not settled. The IL only: it runs at capture, which opens no symbol file.
    //
    // The JIT records an offset for every call it does not inline, and a frame reports the last record at or before its return
    // address: the suspended call's own, or the previous one's. So the suspended call is never past an Invoke that follows the
    // reported offset, and the FIRST Invoke there is it when its signature is the callee's. A first Invoke of another
    // signature, a calli, or a call that names the callee settles nothing. An Invoke AT the reported offset is the suspended
    // one in two cases, and the previous call's record otherwise: the call before it is a value-type newobj
    // (suspendedAtReportedCall's measured case), or the code is unoptimized, where the JIT starts a statement after each call.
    private static int invokedCallSite(System.Reflection.MethodBase method, int ilOffset, System.Reflection.MethodBase callee)
    {
        if (ilOffset < 0 || (callee.DeclaringType is null && !isFuncView(callee)) || callSiteOffsets(method) is not { } calls)
            return -1;

        int index = Array.BinarySearch(calls, ilOffset);

        if (index >= 0)
        {
            if (callTarget(method, ilOffset) is { } reported && invokes(reported, callee) &&
                (isUnoptimized(method) || (index > 0 && ilByte(method, calls[index - 1]) == 0x73 && callTarget(method, calls[index - 1])?.DeclaringType is { IsValueType: true })))
                return ilOffset;

            index++;
        }
        else
        {
            index = ~index;
        }

        for (; index < calls.Length; index++)
        {
            if (callTarget(method, calls[index]) is not { } target || targetsCallee(target, callee))
                return -1;

            if (isDelegateInvoke(target))
                return invokes(target, callee) ? calls[index] : -1;
        }

        return -1;
    }

    // Whether the assembly of `method` was compiled for debugging, so that the JIT does not optimize it.
    private static bool isUnoptimized(System.Reflection.MethodBase method) =>
        Attribute.GetCustomAttribute(method.Module.Assembly, typeof(System.Diagnostics.DebuggableAttribute)) is System.Diagnostics.DebuggableAttribute { IsJITOptimizerDisabled: true };

    // Whether `target` is the Invoke of a delegate with the signature of `callee`.
    private static bool invokes(System.Reflection.MethodBase target, System.Reflection.MethodBase callee)
    {
        if (!isDelegateInvoke(target) || target is not System.Reflection.MethodInfo invoke || callee is not System.Reflection.MethodInfo function || invoke.ReturnType != function.ReturnType)
            return false;

        System.Reflection.ParameterInfo[] wanted = invoke.GetParameters();
        System.Reflection.ParameterInfo[] given = function.GetParameters();
        int first = isFuncView(callee) ? 1 : 0;

        if (wanted.Length != given.Length - first)
            return false;

        for (int i = 0; i < wanted.Length; i++)
        {
            if (wanted[i].ParameterType != given[first + i].ParameterType)
                return false;
        }

        return true;
    }

    // Whether `callee` is the code golib makes for a func read as a func of another type (GoFuncViews): a method of no class, whose
    // first parameter is the object that holds its constants.
    private static bool isFuncView(System.Reflection.MethodBase callee) =>
        callee.DeclaringType is null && callee.GetParameters() is [{ ParameterType: { } held }, ..] && held.FullName == "System.Runtime.CompilerServices.Closure";
}
