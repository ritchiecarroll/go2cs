// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are derived from or inspired by Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - The converted output: DERIVED FROM src/runtime/mfinal.go, Go 1.26.11, funcs lockRankMayQueueFinalizer,
//   queuefinalizer, iterate_finq, wakefing, finalizercommit, finReadQueueStats, runFinalizers,
//   isGoPointerWithoutSpan. Go's code and comments.
// - SetFinalizer, createfing, blockUntilEmptyFinalizerQueue, KeepAlive: INSPIRED BY src/runtime/mfinal.go, Go
//   1.26.11, funcs SetFinalizer, createfing, blockUntilEmptyFinalizerQueue, KeepAlive. The same contract over CLR
//   finalization and golib's runner.
// - the finalizer registry and runner: ReferentOf, Hold, Finalized, Cancel, EnsureRunner, Enqueue, WaitForIdle, Run,
//   Dispatch: original go2cs code. The managed machinery.
// Garbage collector: finalizers and block profiling.

// go2cs HAND-OWNED (frozen converted output + one native replacement): SetFinalizer's converted
// body walks type descriptors (efaceOf/_type/findObject) — raw-metal on non-native types that is
// meaningless against managed objects (it throws on first call, and os.newFile sets a finalizer
// on every opened file). Its body below is replaced with a native .NET finalizer bridge;
// everything else in this file is the unmodified converted output (vestigial GC-queue machinery
// other runtime files reference, kept for compilation). The marker keeps -stdlib reconverts from
// regenerating the Go version over this file.
//
// POINTER-MINT DOOR (2026-09-13, C1; coordinator ruling, mailbox c58b4c01d s2). golib names two
// doors and they are not interchangeable: `new @unsafe.Pointer(box)` "takes the ADDRESS from the box
// and RETAINS NOTHING" while `@unsafe.Pointer.FromPinnedBox(box)` is "the RETAINING door ... which
// the syscall pin fix depends on" (unsafe.cs:237). This file uses the BARE mint at four sites where
// the converter now emits the retaining one, so the sibling .auto and this file differ there; the
// two hand-owns in the same position (registry/windows/value.cs, syscall/windows/security_windows.cs)
// each say in their header which door they want, and this is that sentence. Read per site rather
// than settled in one line, because the answer is not the same at all four. In-file line
// numbers are as of this commit; the symbol beside each is the durable half.
//
//   :255  gopark(finalizercommit, <lock>, ...)  -- THE DOOR IS WRONG HERE, and the callee is what
//         says so: gopark STORES the pointer (`mp.Value.waitlock = @lock`, <goos>/proc.cs:407) and
//         park_m reads through it after the goroutine has parked. The corpus already agrees with
//         itself one declaration further down -- goparkunlock passes the same parameter as
//         `@unsafe.Pointer.FromPinnedBox(Ꮡlock)` (<goos>/proc.cs:419). Nothing can go wrong today
//         because the argument is Ꮡfinlock, a package-level box that is statically rooted and can
//         never be collected, but that is the ARGUMENT being safe, not the door being right. If this
//         body is ever revived (see the reachability note below) this site takes FromPinnedBox.
//
//   :289  r = <Ꮡregs.of(abi.RegArgs.ᏑInts)>  -- BARE IS CORRECT. `regs` is a live local for the whole
//         frame and is handed to reflectcall separately as `Ꮡregs`, so the box is rooted by the
//         minting frame independently of this pointer; there is nothing for the retaining door to add.
//
//   :302  ityp = (ж<interfacetype>)(uintptr)(<(~f).fint>)  -- NOT A DOOR QUESTION. The .auto reaches
//         the same type through Reinterpret; both forms are a pure cast and neither retains. Listed
//         so a reader diffing against the sibling does not count it as a fourth divergence.
//
//   :318  reflectcall(nil, <(~f).fn>, ...)  -- UNDECIDABLE, and that is the honest answer rather than
//         a default. reflectcall is a BODYLESS partial (stubs.cs:271) with no *_impl.cs companion, so
//         there is no callee contract to read: whether it must retain `fn` is a property of a body
//         that does not exist. Whoever implements it decides this site in the same commit.
//
// REACHABILITY, which is why none of the above is a live defect. All four sites are inside runfinq,
// and runfinq is started only by `goǃ(runfinq)` in the converted createfing (:227). createfing has
// NO caller in this corpus -- SetFinalizer calls GoFinalizerQueue.EnsureRunner (:538) instead, and
// every other mention of createfing here is a comment, a MethodBase reference (s_runfinq, :649) or a
// funcID comparison (traceback.cs:1302). So this is the vestigial machinery the paragraph above
// declares dead, and reflectcall being unimplemented would stop the body anyway. The doors are
// recorded now because the 1.24 three-way merge keeps THIS side of these lines uncontested -- the
// 1.23 and 1.24 .auto agree on them, so ours wins with no conflict marker -- and a divergence nobody
// wrote down is one that gets re-decided by accident.
[module: go.GoManualConversion]

namespace go;

using abi = @internal.abi_package;
using goarch = @internal.goarch_package;
using atomic = @internal.runtime.atomic_package;
using sys = @internal.runtime.sys_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;

partial class runtime_package {

internal static UntypedInt finBlockSize => /* 4 * 1024 */ 4096;

// finBlock is an block of finalizers to be executed. finBlocks
// are arranged in a linked list for the finalizer queue.
//
// finBlock is allocated from non-GC'd memory, so any heap pointers
// must be specially handled. GC currently assumes that the finalizer
// queue does not grow during marking (but it can shrink).
[GoBoxViews] [GoType] partial struct finBlock {
    internal sys.NotInHeap _;
    internal ж<finBlock> alllink;
    internal ж<finBlock> next;
    internal uint32 cnt;
    internal int32 __;
    internal array<finalizer> fin = new((uintptr)(finBlockSize - 2 * goarch.PtrSize - 2 * 4) / @unsafe.Sizeof(new finalizer(nil)));
}

internal static ж<atomic.Uint32> ᏑfingStatus = new StandardBox<atomic.Uint32>(default(atomic.Uint32));
internal static ref atomic.Uint32 fingStatus => ref ᏑfingStatus.Value;

// finalizer goroutine status.
internal const uint32 fingUninitialized = /* iota */ 0;

internal const uint32 fingCreated = /* 1 << (iota - 1) */ 1;

internal const uint32 fingRunningFinalizer = 2;

internal const uint32 fingWait = 4;

internal const uint32 fingWake = 8;

internal static ж<mutex> Ꮡfinlock = new StandardBox<mutex>(new mutex(nil));
internal static ref mutex finlock => ref Ꮡfinlock.Value; // protects the following variables

internal static ж<g> fing; // goroutine that runs finalizers

internal static ж<ж<finBlock>> Ꮡfinq = new StandardBox<ж<finBlock>>(default(ж<finBlock>));
internal static ref ж<finBlock> finq => ref Ꮡfinq.ValueSlot;  // list of finalizers that are to be executed

internal static ж<finBlock> finc;  // cache of free blocks

internal static ж<array<byte>> Ꮡfinptrmask = new StandardBox<array<byte>>(new array<byte>(64));
internal static ref array<byte> finptrmask => ref Ꮡfinptrmask.Value;

internal static uint64 finqueued; // monotonic count of queued finalizers
internal static uint64 finexecuted; // monotonic count of executed finalizers

internal static ж<finBlock> allfin; // list of all blocks

// NOTE: Layout known to queuefinalizer.
[GoType] partial struct finalizer {
    internal ж<funcval> fn;    // function to call (may be a heap pointer)
    internal @unsafe.Pointer arg; // ptr to object (may be a heap pointer)
    internal uintptr nret;        // bytes of return values from fn
    internal ж<_type> fint;      // type of first argument of fn
    internal ж<ptrtype> ot;    // type of ptr to object (may be a heap pointer)
}

// Each Finalizer is 5 words, ptr ptr INT ptr ptr (INT = uintptr here)
// Each byte describes 8 words.
// Need 8 Finalizers described by 5 bytes before pattern repeats:
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
//	ptr ptr INT ptr ptr
// aka
//
//	ptr ptr INT ptr ptr ptr ptr INT
//	ptr ptr ptr ptr INT ptr ptr ptr
//	ptr INT ptr ptr ptr ptr INT ptr
//	ptr ptr ptr INT ptr ptr ptr ptr
//	INT ptr ptr ptr ptr INT ptr ptr
//
// Assumptions about Finalizer layout checked below.
internal static array<byte> finalizer1 = new byte[]{
    (byte)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((1 << (int)(0)) | (1 << (int)(1))) | (0 << (int)(2))) | (1 << (int)(3))) | (1 << (int)(4))) | (1 << (int)(5))) | (1 << (int)(6))) | (0 << (int)(7))),
    (byte)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((1 << (int)(0)) | (1 << (int)(1))) | (1 << (int)(2))) | (1 << (int)(3))) | (0 << (int)(4))) | (1 << (int)(5))) | (1 << (int)(6))) | (1 << (int)(7))),
    (byte)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((1 << (int)(0)) | (0 << (int)(1))) | (1 << (int)(2))) | (1 << (int)(3))) | (1 << (int)(4))) | (1 << (int)(5))) | (0 << (int)(6))) | (1 << (int)(7))),
    (byte)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((1 << (int)(0)) | (1 << (int)(1))) | (1 << (int)(2))) | (0 << (int)(3))) | (1 << (int)(4))) | (1 << (int)(5))) | (1 << (int)(6))) | (1 << (int)(7))),
    (byte)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((UntypedInt)((0 << (int)(0)) | (1 << (int)(1))) | (1 << (int)(2))) | (1 << (int)(3))) | (1 << (int)(4))) | (0 << (int)(5))) | (1 << (int)(6))) | (1 << (int)(7)))
}.array();

// lockRankMayQueueFinalizer records the lock ranking effects of a
// function that may call queuefinalizer.
internal static void lockRankMayQueueFinalizer() {
    lockWithRankMayAcquire(Ꮡfinlock, getLockRank(Ꮡfinlock));
}

internal static void queuefinalizer(@unsafe.Pointer p, ж<funcval> Ꮡfn, uintptr nret, ж<_type> Ꮡfint, ж<ptrtype> Ꮡot) {
    ref var fn = ref Ꮡfn.Value;
    ref var fint = ref Ꮡfint.Value;
    ref var ot = ref Ꮡot.Value;

    if (gcphase != _GCoff) {
        // Currently we assume that the finalizer queue won't
        // grow during marking so we don't have to rescan it
        // during mark termination. If we ever need to lift
        // this assumption, we can do it by adding the
        // necessary barriers to queuefinalizer (which it may
        // have automatically).
        @throw("queuefinalizer during GC"u8);
    }
    @lock(Ꮡfinlock);
    if (finq == nil || (~finq).cnt == (uint32)len((~finq).fin)) {
        if (finc == nil) {
            finc = @unsafe.Pointer.To<finBlock>(persistentalloc(finBlockSize, 0, Ꮡmemstats.of(mstats.ᏑgcMiscSys)));
            finc.Value.alllink = allfin;
            allfin = finc;
            if (finptrmask[0] == 0) {
                // Build pointer mask for Finalizer array in block.
                // Check assumptions made in finalizer1 array above.
                if ((@unsafe.Sizeof(new finalizer(nil)) != 5 * goarch.PtrSize || @unsafe.Offsetof(new finalizer(nil).GetType(), "fn") != 0 || @unsafe.Offsetof(new finalizer(nil).GetType(), "arg") != goarch.PtrSize || @unsafe.Offsetof(new finalizer(nil).GetType(), "nret") != 2 * goarch.PtrSize || @unsafe.Offsetof(new finalizer(nil).GetType(), "fint") != 3 * goarch.PtrSize || @unsafe.Offsetof(new finalizer(nil).GetType(), "ot") != 4 * goarch.PtrSize)) {
                    @throw("finalizer out of sync"u8);
                }
                foreach (var i in range(len(finptrmask))) {
                    finptrmask[i] = finalizer1[i % len(finalizer1)];
                }
            }
        }
        var block = finc;
        finc = block.Value.next;
        block.Value.next = finq;
        finq = block;
    }
    var f = finq.at(finBlock.Ꮡfin, (nint)((~finq).cnt));
    atomic.Xadd(finq.of(finBlock.Ꮡcnt), +1);
    // Sync with markroots
    f.Value.fn = Ꮡfn;
    f.Value.nret = nret;
    f.Value.fint = Ꮡfint;
    f.Value.ot = Ꮡot;
    f.Value.arg = p;
    finqueued++;
    unlock(Ꮡfinlock);
    ᏑfingStatus.Or(fingWake);
}

//go:nowritebarrier
internal static void iterate_finq(Action<ж<funcval>, @unsafe.Pointer, uintptr, ж<_type>, ж<ptrtype>> callback) {
    for (var fb = allfin; fb != nil; fb = fb.Value.alllink) {
        for (var i = (uint32)0; i < (~fb).cnt; i++) {
            var f = fb.at(finBlock.Ꮡfin, (nint)(i));
            callback((~f).fn, (~f).arg, (~f).nret, (~f).fint, (~f).ot);
        }
    }
}

internal static ж<g> wakefing() {
    {
        var ok = ᏑfingStatus.CompareAndSwap((uint32)((uint32)(fingCreated | fingWait) | fingWake), fingCreated); if (ok) {
            return fing;
        }
    }
    return default!;
}

// go2cs NATIVE BRIDGE, and the ONE live door (COORD c58b4c01d). The converted body below the fold
// started the CONVERTED runfinq via `goǃ(runfinq)` -- the body this file's own header declares dead,
// which dies in gopark on its first park. That was harmless only while createfing had NO CALLER:
// SetFinalizer calls GoFinalizerQueue.EnsureRunner() directly and never came through here.
//
// ⚠ 1.24's mcleanup.go GIVES IT ITS FIRST CALLER. AddCleanup calls createfing(), so a corpus that
// took mcleanup.cs as a plain auto would have started the dead runner from a live public API --
// runtime.AddCleanup would compile, return a Cleanup, and never run it, with no throw and no
// diagnostic. A door that starts a runner the header declares dead is that defect waiting for its
// next caller, so it is rewired rather than left standing beside the live one. (1.26's AddCleanup starts
// cleanup goroutines instead: GoFinalizerQueue.EnsureCleanupRunner.)
//
// EnsureRunner performs the identical fingUninitialized -> fingCreated CAS (see its body), so the
// flag-word transition Go makes here is unchanged; only the runner started by it is the live one.
internal static void createfing() {
    // start the finalizer goroutine exactly once
    GoFinalizerQueue.EnsureRunner();
}

internal static bool finalizercommit(ж<g> Ꮡgp, @unsafe.Pointer @lock) {
    ref var gp = ref Ꮡgp.Value;

    unlock(@unsafe.Pointer.To<mutex>(@lock));
    // fingStatus should be modified after fing is put into a waiting state
    // to avoid waking fing in running state, even if it is about to be parked.
    ᏑfingStatus.Or(fingWait);
    return true;
}

// go2cs: finqueued/finexecuted count only the converted queue above, which the managed
// SetFinalizer never feeds (it enqueues on GoFinalizerQueue). The live counts are that queue's,
// so they are added here under the same lock, which keeps Go's read shape: one consistent pair.
internal static (uint64 queued, uint64 executed) finReadQueueStats() {
    uint64 queued = default!;
    uint64 executed = default!;

    @lock(Ꮡfinlock);
    queued = finqueued + (uint64)global::System.Threading.Interlocked.Read(ref GoFinalizerQueue.s_finalizersQueued);
    executed = finexecuted + (uint64)global::System.Threading.Interlocked.Read(ref GoFinalizerQueue.s_finalizersExecuted);
    unlock(Ꮡfinlock);
    return (queued, executed);
}

// This is the goroutine that runs all of the finalizers.
//
// go2cs: Go 1.26 renamed runfinq to runFinalizers (traceback keys it as FuncID_runFinalizers).
// The dated comments in this file that say runfinq name the same function under its Go 1.24 name.
internal static void runFinalizers() {
    @unsafe.Pointer frame = default!;
    uintptr framecap = default!;
    nint argRegs = default!;
    var gp = getg();
    @lock(Ꮡfinlock);
    fing = gp;
    unlock(Ꮡfinlock);
    while (ᐧ) {
        @lock(Ꮡfinlock);
        var fb = finq;
        finq = default!;
        if (fb == nil) {
            gopark(finalizercommit, new @unsafe.Pointer(Ꮡfinlock), waitReasonFinalizerWait, traceBlockSystemGoroutine, 1);
            continue;
        }
        argRegs = intArgRegs;
        unlock(Ꮡfinlock);
        if (raceenabled) {
            racefingo();
        }
        while (fb != nil) {
            var n = fb.Value.cnt;
            for (var i = n; i > 0; i--) {
                var f = fb.at(finBlock.Ꮡfin, (nint)(i - 1));
                ref var regs = ref heap(new abi.RegArgs(), out var Ꮡregs);
                // The args may be passed in registers or on stack. Even for
                // the register case, we still need the spill slots.
                // TODO: revisit if we remove spill slots.
                //
                // Unfortunately because we can have an arbitrary
                // amount of returns and it would be complex to try and
                // figure out how many of those can get passed in registers,
                // just conservatively assume none of them do.
                var framesz = @unsafe.Sizeof(((any)default!)) + (~f).nret;
                if (framecap < framesz) {
                    // The frame does not contain pointers interesting for GC,
                    // all not yet finalized objects are stored in finq.
                    // If we do not mark it as FlagNoScan,
                    // the last finalized object is not collected.
                    frame = mallocgc(framesz, nil, true);
                    framecap = framesz;
                }
                if ((~f).fint == nil) {
                    @throw("missing type in finalizer"u8);
                }
                @unsafe.Pointer r = frame;
                if (argRegs > 0){
                    r = new @unsafe.Pointer(Ꮡregs.of(abi.RegArgs.ᏑInts));
                } else {
                    // frame is effectively uninitialized
                    // memory. That means we have to clear
                    // it before writing to it to avoid
                    // confusing the write barrier.
                    (@unsafe.Pointer.To<array<uintptr>>(frame)).Value = new uintptr[]{}.array();
                }
                var exprᴛ1 = (~f).fint.Kind();
                if (exprᴛ1 == abi.Pointer) {
                    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(r), f.Value.arg);
                }
                else if (exprᴛ1 == abi.Interface) {
                    var ityp = @unsafe.Pointer.To<interfacetype>(new @unsafe.Pointer((~f).fint));
                    (@unsafe.Pointer.To<eface>(r)).Value._type = (~f).ot.of(ptrtype.ᏑType);
                    (@unsafe.Pointer.To<eface>(r)).Value.data = f.Value.arg;
                    if (len((~ityp).Methods) != 0) {
                        // direct use of pointer
                        // set up with empty interface
                        // convert to interface with methods
                        // this conversion is guaranteed to succeed - we checked in SetFinalizer
                        (@unsafe.Pointer.To<iface>(r)).Value.tab = assertE2I(ityp, (@unsafe.Pointer.To<eface>(r)).Value._type);
                    }
                }
                else { /* default: */
                    @throw("bad type kind in finalizer"u8);
                }

                ᏑfingStatus.Or(fingRunningFinalizer);
                reflectcall(nil, new @unsafe.Pointer((~f).fn), frame, (uint32)framesz, (uint32)framesz, (uint32)framesz, Ꮡregs);
                ᏑfingStatus.And(~fingRunningFinalizer);
                // Drop finalizer queue heap references
                // before hiding them from markroot.
                // This also ensures these will be
                // clear if we reuse the finalizer.
                f.Value.fn = default!;
                f.Value.arg = default!;
                f.Value.ot = default!;
                atomic.Store(fb.of(finBlock.Ꮡcnt), i - 1);
            }
            var next = fb.Value.next;
            @lock(Ꮡfinlock);
            finexecuted += (uint64)n;
            fb.Value.next = finc;
            finc = fb;
            unlock(Ꮡfinlock);
            fb = next;
        }
    }
}

internal static bool isGoPointerWithoutSpan(@unsafe.Pointer p) {
    // 0-length objects are okay.
    if (p.Value == @unsafe.Pointer.FromRef(ref (Ꮡzerobase).Value)) {
        return true;
    }
    // Global initializers might be linker-allocated.
    //	var Foo = &Object{}
    //	func main() {
    //		runtime.SetFinalizer(Foo, nil)
    //	}
    // The relevant segments are: noptrdata, data, bss, noptrbss.
    // We cannot assume they are in any order or even contiguous,
    // due to external linking.
    for (var datap = Ꮡfirstmoduledata; datap != nil; datap = datap.Value.next) {
        if ((~datap).noptrdata <= (uintptr)p && (uintptr)p < (~datap).enoptrdata || (~datap).data <= (uintptr)p && (uintptr)p < (~datap).edata || (~datap).bss <= (uintptr)p && (uintptr)p < (~datap).ebss || (~datap).noptrbss <= (uintptr)p && (uintptr)p < (~datap).enoptrbss) {
            return true;
        }
    }
    return false;
}

// blockUntilEmptyFinalizerQueue blocks until either the finalizer
// queue is emptied (and the finalizers have executed) or the timeout
// is reached. Returns true if the finalizer queue was emptied.
// This is used by the runtime and sync tests.
// PUBLIC rather than internal (the accessibility the exported-ness rule would give it): Go's
// sync and runtime tests reach this symbol by `//go:linkname`, which crosses the package boundary
// the way a C# `public` does — an `internal` symbol is invisible to the forwarder the converter
// emits in the pulling assembly (linknameForwardTargets in go2cs/visitFuncDecl.go).
public static bool blockUntilEmptyFinalizerQueue(int64 timeout) {
    // go2cs NATIVE REPLACEMENT (second one in this file — see the module header). The converted
    // body waits on the finalizer GOROUTINE's state (finq / fing / readgstatus): there is no
    // finalizer g here, `fing` is nil, and the first readgstatus derefs it.
    //
    // Two waits, because there are two queues. WaitForPendingFinalizers drains the CLR's own
    // finalizer queue, which is what runs each GoFinalizerSentinel's `~` — and that only ENQUEUES
    // onto the Go finalizer queue below. Draining THAT queue is what "the finalizers have
    // executed" means here, so both waits are owed; the CLR wait alone would report an empty
    // queue while every Go finalizer was still pending.
    //
    // The timeout DOES have a managed expression now (it did not before the runner existed, and
    // this comment used to say so): the drain is bounded, so a finalizer that blocks on its caller
    // makes this return false exactly where Go's would. Go's `timeout` is nanoseconds.
    System.GC.WaitForPendingFinalizers();
    int budgetMs = timeout <= 0
        ? 0
        : (int)global::System.Math.Min(timeout / 1_000_000, global::System.Int32.MaxValue);
    return GoFinalizerQueue.WaitForIdleFinalizers(budgetMs);
}

// SetFinalizer sets the finalizer associated with obj to the provided
// finalizer function. When the garbage collector finds an unreachable block
// with an associated finalizer, it clears the association and runs
// finalizer(obj) in a separate goroutine. This makes obj reachable again,
// but now without an associated finalizer. Assuming that SetFinalizer
// is not called again, the next time the garbage collector sees
// that obj is unreachable, it will free obj.
//
// SetFinalizer(obj, nil) clears any finalizer associated with obj.
//
// The argument obj must be a pointer to an object allocated by calling
// new, by taking the address of a composite literal, or by taking the
// address of a local variable.
// The argument finalizer must be a function that takes a single argument
// to which obj's type can be assigned, and can have arbitrary ignored return
// values. If either of these is not true, SetFinalizer may abort the
// program.
//
// Finalizers are run in dependency order: if A points at B, both have
// finalizers, and they are otherwise unreachable, only the finalizer
// for A runs; once A is freed, the finalizer for B can run.
// If a cyclic structure includes a block with a finalizer, that
// cycle is not guaranteed to be garbage collected and the finalizer
// is not guaranteed to run, because there is no ordering that
// respects the dependencies.
//
// The finalizer is scheduled to run at some arbitrary time after the
// program can no longer reach the object to which obj points.
// There is no guarantee that finalizers will run before a program exits,
// so typically they are useful only for releasing non-memory resources
// associated with an object during a long-running program.
// For example, an [os.File] object could use a finalizer to close the
// associated operating system file descriptor when a program discards
// an os.File without calling Close, but it would be a mistake
// to depend on a finalizer to flush an in-memory I/O buffer such as a
// [bufio.Writer], because the buffer would not be flushed at program exit.
//
// It is not guaranteed that a finalizer will run if the size of *obj is
// zero bytes, because it may share same address with other zero-size
// objects in memory. See https://go.dev/ref/spec#Size_and_alignment_guarantees.
//
// It is not guaranteed that a finalizer will run for objects allocated
// in initializers for package-level variables. Such objects may be
// linker-allocated, not heap-allocated.
//
// Note that because finalizers may execute arbitrarily far into the future
// after an object is no longer referenced, the runtime is allowed to perform
// a space-saving optimization that batches objects together in a single
// allocation slot. The finalizer for an unreferenced object in such an
// allocation may never run if it always exists in the same batch as a
// referenced object. Typically, this batching only happens for tiny
// (on the order of 16 bytes or less) and pointer-free objects.
//
// A finalizer may run as soon as an object becomes unreachable.
// In order to use finalizers correctly, the program must ensure that
// the object is reachable until it is no longer required.
// Objects stored in global variables, or that can be found by tracing
// pointers from a global variable, are reachable. A function argument or
// receiver may become unreachable at the last point where the function
// mentions it. To make an unreachable object reachable, pass the object
// to a call of the [KeepAlive] function to mark the last point in the
// function where the object must be reachable.
//
// For example, if p points to a struct, such as os.File, that contains
// a file descriptor d, and p has a finalizer that closes that file
// descriptor, and if the last use of p in a function is a call to
// syscall.Write(p.d, buf, size), then p may be unreachable as soon as
// the program enters [syscall.Write]. The finalizer may run at that moment,
// closing p.d, causing syscall.Write to fail because it is writing to
// a closed file descriptor (or, worse, to an entirely different
// file descriptor opened by a different goroutine). To avoid this problem,
// call KeepAlive(p) after the call to syscall.Write.
//
// A single goroutine runs all finalizers for a program, sequentially.
// If a finalizer must run for a long time, it should do so by starting
// a new goroutine.
//
// In the terminology of the Go memory model, a call
// SetFinalizer(x, f) “synchronizes before” the finalization call f(x).
// However, there is no guarantee that KeepAlive(x) or any other use of x
// “synchronizes before” f(x), so in general a finalizer should use a mutex
// or other synchronization mechanism if it needs to access mutable state in x.
// For example, consider a finalizer that inspects a mutable field in x
// that is modified from time to time in the main program before x
// becomes unreachable and the finalizer is invoked.
// The modifications in the main program and the inspection in the finalizer
// need to use appropriate synchronization, such as mutexes or atomic updates,
// to avoid read-write races.
public static void SetFinalizer(any obj, any finalizer) {
    // go2cs NATIVE BRIDGE (see the file header): Go's implementation validates the argument
    // types via type descriptors and queues the pair on the runtime's finalizer list. Here the
    // registration ties the finalizer to the object's lifetime with a ConditionalWeakTable -
    // when obj becomes unreachable, the sentinel's .NET finalizer invokes the Go finalizer with
    // obj (resurrected for the call, exactly Go's guarantee). Go permits finalizers to never
    // run; invocation timing follows the .NET GC.
    if (obj is null or NilType) {
        @throw("runtime.SetFinalizer: first argument is nil"u8);
    }
    // A NIL POINTER names no allocation -- a nil *T, and a defined pointer type's nil (`type PT *int`, whose zero value
    // holds a null box). Go's findObject finds no span for address 0 and isGoPointerWithoutSpan(nil) is false, so Go
    // throws here (mfinal.go, SetFinalizer). Registering instead would key the finalizer on the element type's
    // canonical nil box, which every nil pointer of that type shares (DefinedPointerStorageReinterpret).
    if (obj is INilPointer { IsNilPointer: true }) {
        @throw("runtime.SetFinalizer: pointer not in allocated block"u8);
    }
    // Key the registration on the REFERENT, not on the pointer box. Go finalizes the *object* a
    // pointer points at, and a go2cs pointer box is frequently a per-expression temporary: the
    // canonical `runtime.SetFinalizer(&buf[0], f)` form allocates a fresh ж<byte> for the argument
    // alone, so keying on it registered against a lifetime nothing in the program shares - the
    // finalizer became due the moment the box died (or, under a non-optimizing JIT that roots the
    // whole frame, could never become due at all) instead of when buf's storage was released.
    // ReferentObject resolves an element ref to its backing storage, a field ref to the containing
    // allocation, and a boxed value to the box itself, so the registration tracks exactly the
    // allocation Go would finalize - and two boxes for the same address share one registration.
    object referent = ReferentOf(obj);
    // Go's findObject finds no span for the ZEROBASE, and isGoPointerWithoutSpan ("0-length objects
    // are okay") returns before any finalizer check -- even "finalizer already set" and a mismatched
    // finalizer type. Every zero-size allocation is that one pointer (golib's GoZeroBase), so a
    // registration here would collide across unrelated allocations.
    if (GoZeroBase.Is(referent)) {
        return;
    }
    if (finalizer is null or NilType) {
        // SetFinalizer(obj, nil) clears any previously registered finalizer.
        if (s_finalizerRegistry.TryGetValue(referent, out GoFinalizerSentinel? cleared)) {
            cleared.Cancel();
            s_finalizerRegistry.Remove(referent);
        }
        return;
    }
    if (finalizer is not Delegate) {
        @throw("runtime.SetFinalizer: second argument is not a function"u8);
    }
    // GO REJECTS AN UNCALLABLE PAIRING HERE, AND SO DO WE NOW. Go's own check is at
    // runtime/mfinal.go:468-499 (1.23.12; :490-521 at 1.24.13, rule and messages byte-identical),
    // and it runs BEFORE "finalizer already set" -- this call sits in Go's order for that reason.
    //
    // ⚠ ONE PREDICATE, TWO CALLERS. The finalizer runner asks the SAME question at dispatch, so
    // registration and dispatch cannot disagree. They did: registration asked nothing beyond "is it
    // a delegate", dispatch asked .NET's default binder -- which answers a DIFFERENT question, since
    // it never applies a user-defined conversion -- and a pairing Go ACCEPTS was dropped in silence.
    //
    // ⚠ TYPES ONLY, NO VALUE RETAINED. The bound argument is discarded here and recomputed at
    // dispatch. Keeping it would hold the referent (or an adapter shell over it) STRONGLY, and a
    // finalizer whose registration pins its own referent can never run at all.
    //
    // ⚠ AND IT VALIDATES `obj`, NOT `referent` -- this said `referent` for one commit and it refused
    // TestFinalizerType's ITERATION 0, the matching case, with `cannot pass *runtime_test.T to
    // finalizer func(*int)`. The two are DIFFERENT OBJECTS on purpose: `referent` is the LIFETIME
    // key (ReferentOf resolves a field ref to its containing allocation, which is what Go finalizes),
    // while `obj` is the GO VALUE the finalizer is called with. Go validates the interface's dynamic
    // type -- `*int` for `&new(T).v` -- so the check must see `obj`. The line twelve below already
    // says this about the sentinel: "the ORIGINAL box, because that is the argument the Go finalizer
    // must be invoked with (its parameter is the pointer type, not the storage)". The dispatch side
    // was right all along; only this call was wrong, and it fires first.
    if (!GoReflect.TryBindFinalizerArgument(obj, (Delegate)finalizer, out object? _, out string? rejection)) {
        @throw(rejection);
    }
    if (s_finalizerRegistry.TryGetValue(referent, out GoFinalizerSentinel? _)) {
        @throw("runtime.SetFinalizer: finalizer already set"u8);
    }
    // Bring the finalizer runner into existence, exactly where Go's createfing does it — the
    // registration is what makes a finalizer goroutine necessary. See GoFinalizerQueue.
    GoFinalizerQueue.EnsureRunner();
    // The sentinel keeps the ORIGINAL box, because that is the argument the Go finalizer must be
    // invoked with (its parameter is the pointer type, not the storage).
    //
    // THE GATE (A11) orders this object's cleanups after this finalizer: Go runs a cleanup "only once
    // [ptr] has been finalized and becomes unreachable without an associated finalizer". It is linked
    // to the object's cleanup set, if one exists, under the lock AddCleanup links from the other side.
    GoFinalizerGate gate = new();
    // A slice of an array in the object, or a pointer into one, keeps the object, as in Go.
    if (obj is INilPointer pointer) {
        global::go.golib.ArrayOwners.Tie(pointer);
    }

    lock (s_cleanupFinalizerLink) {
        s_finalizerRegistry.Add(referent, new GoFinalizerSentinel(obj, (Delegate)finalizer, gate));

        if (s_cleanupRegistry.TryGetValue(referent, out GoCleanupSet? cleanups)) {
            cleanups.Gate = gate;
        }
    }
}

// Ends the association of an object with the finalizer that is about to run, unless another has taken its place. The
// object's cleanups keep their link to that finalizer's gate, which holds them until it has run.
private static void ForgetFinalizer(object target, GoFinalizerSentinel ran) {
    object referent = ReferentOf(target);

    lock (s_cleanupFinalizerLink) {
        if (s_finalizerRegistry.TryGetValue(referent, out GoFinalizerSentinel? registered) && ReferenceEquals(registered, ran)) {
            s_finalizerRegistry.Remove(referent);
        }
    }
}

// The object whose lifetime is the Go allocation obj references - see INilPointer.ReferentObject.
// A non-pointer obj (or a named-pointer wrapper, which keeps the interface default) is its own
// referent.
private static object ReferentOf(any obj) {
    return obj is INilPointer pointer ? pointer.ReferentObject : obj!;
}

// Maps an object to the sentinel keeping its Go finalizer registration alive. The sentinel
// strong-references its target, and a ConditionalWeakTable value keeps its key alive only as
// long as the key is otherwise reachable - the pair becomes collectible together (dependent
// handles tolerate the value->key cycle), at which point the sentinel's finalizer runs with
// the target resurrected.
private static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, GoFinalizerSentinel> s_finalizerRegistry = new();

private sealed class GoFinalizerSentinel
{
    private readonly object m_target;
    private readonly Delegate m_finalizer;
    private volatile bool m_cancelled;
    // The ties of the object's arrays, which may put off its death (golib's ArrayOwners).
    private readonly global::go.golib.ArrayOwners.Ties? m_ties;
    private int m_deaths;

    // A pointer that holds its array still would keep the array for ever from here: see KeptPointers.
    public GoFinalizerSentinel(object target, Delegate finalizer, GoFinalizerGate gate)
    {
        m_target = global::go.golib.KeptPointers.Keep(target);
        m_finalizer = finalizer;
        m_ties = global::go.golib.ArrayOwners.TiesOf(ReferentOf(target));
        m_deaths = m_ties?.Deaths ?? 0;
        Gate = gate;
    }

    // The gate this registration's cleanups wait on (mcleanup.cs reads it when a cleanup is added
    // after the finalizer).
    public GoFinalizerGate Gate { get; }

    public void Cancel()
    {
        m_cancelled = true;
        // No finalizer is left to wait for, so a cleanup on this object runs at its first death.
        Gate.Cancel();
        global::System.GC.SuppressFinalize(this); // qualified: bare `GC` binds Go's runtime.GC()
    }

    ~GoFinalizerSentinel()
    {
        if (m_cancelled)
            return;

        if (m_ties?.DecidesLater(ref m_deaths) == true)
        {
            global::System.GC.ReRegisterForFinalize(this);
            return;
        }

        // Go clears the association before it calls the finalizer, so the finalizer may set one on its object again, as a
        // program does that wants to be told of every collection (J437). The table's entry outlives the object's
        // resurrection, so without this the second SetFinalizer was "finalizer already set".
        object target = global::go.golib.KeptPointers.Restore(m_target);
        ForgetFinalizer(target, this);

        // HAND OFF, never invoke here. Running the Go finalizer inline on the CLR finalizer thread
        // is what deadlocked runtime/pprof's TestGoroutineCounts — see GoFinalizerQueue below.
        GoFinalizerQueue.Enqueue(m_finalizer, target, Gate);
    }
}

// A11: THE ORDER GO SPECIFIES BETWEEN A FINALIZER AND A CLEANUP ON ONE OBJECT. "If ptr has both a
// cleanup and a finalizer, the cleanup will only run once it has been finalized and becomes
// unreachable without an associated finalizer." The two registrations' sentinels die in the same
// collection and .NET finalizes them in no specified order, so the order is imposed at DISPATCH:
//
//   PENDING   -- the finalizer is registered and has not run. A cleanup sentinel whose object dies
//                now is HELD here instead of queued.
//   RAN       -- the runner has called the Go finalizer. Every held cleanup is RE-ATTACHED to the
//                resurrected object (the same sentinel and id, its `~` re-armed), so it runs at
//                the object's NEXT death, or never if the finalizer kept it alive, exactly Go's rule.
//                A cleanup sentinel finalized after this point belongs to the same death and is
//                re-attached at once.
//   CANCELLED -- SetFinalizer(obj, nil) cleared the finalizer: nothing to wait for, so cleanups queue
//                at the object's first death as they would with no finalizer at all.
internal sealed class GoFinalizerGate
{
    private const int Pending = 0, Ran = 1, Cancelled = 2;

    private readonly object m_lock = new();
    private int m_state;
    private global::System.Collections.Generic.List<GoCleanupSentinel>? m_held;
    // Set when the finalizer has run: the resurrected object a late cleanup re-attaches to. The gate
    // is reachable only from the dying registration by then, so this does not extend the object's life.
    private object? m_target;

    // Called from a cleanup sentinel's `~` on the CLR finalizer thread. True when the gate took the
    // cleanup (held, or re-attached at once); false when it should be queued as usual.
    internal bool Hold(GoCleanupSentinel sentinel)
    {
        object? target;

        lock (m_lock)
        {
            if (m_state == Cancelled)
                return false;

            if (m_state == Pending)
            {
                (m_held ??= new()).Add(sentinel);
                return true;
            }

            target = m_target;
        }

        ReattachCleanups(target!, [sentinel]);
        return true;
    }

    // Called by the runner after the Go finalizer body returns (or throws) with the object it was
    // given.
    internal void Finalized(object target)
    {
        global::System.Collections.Generic.List<GoCleanupSentinel>? held;

        lock (m_lock)
        {
            if (m_state != Pending)
                return;

            m_state = Ran;
            m_target = target;
            held = m_held;
            m_held = null;
        }

        if (held is not null)
            ReattachCleanups(target, held);
    }

    internal void Cancel()
    {
        lock (m_lock)
        {
            if (m_state == Pending)
                m_state = Cancelled;
        }
    }

    // Whether a cleanup registered now still has this finalizer to wait for. A ConditionalWeakTable
    // entry OUTLIVES its key's resurrection (measured: the entry is still found through the object a
    // finalizer resurrected), so the object's cleanup set still names this gate after the finalizer
    // ran, and a set linked to it would be held again at every later death. (The finalizer's own
    // entry is taken out before it runs: ForgetFinalizer.)
    internal bool IsPending
    {
        get
        {
            lock (m_lock)
                return m_state == Pending;
        }
    }
}

// The `fing` analogue: the single background thread that RUNS Go finalizers, sequentially, and the cleanup goroutines.
//
// WHY IT EXISTS (measured 2026-09-04, Q23, guarded by GolibTests' FinalizerDispatchTests).
// GoFinalizerSentinel used to invoke the Go finalizer INLINE from its `~`, i.e. on the CLR's own
// finalizer thread, and runtime.GC() (managed_impl.cs) calls System.GC.WaitForPendingFinalizers().
// Those two facts together make a caller and its own finalizer deadlock whenever the finalizer
// waits on the caller — and Go's runtime/pprof/pprof_test.go does exactly that on purpose:
//
//     runtime.SetFinalizer(garbage, func(v **int) { close(fingReady); <-c })
//     garbage = nil
//     for i := 0; i < 2; i++ { runtime.GC() }
//     <-fingReady                       // c is closed only at the END of the test
//
// The first runtime.GC() collected `garbage`, the sentinel's `~` ran the body, the body blocked on
// `<-c`, WaitForPendingFinalizers could never return, and TestGoroutineCounts sat there to the
// 25-minute package deadline — at Release+TC0 AND at Debug, which is what ruled out every
// liveness story and pointed at dispatch instead.
//
// Go has no such deadlock because its model is the one this file's own SetFinalizer doc comment
// states: "A single goroutine runs all finalizers for a program, sequentially." A goroutine can
// park indefinitely without stopping anything else, and Go's runtime.GC() does not wait for
// finalizer BODIES at all — it completes a GC cycle and returns while `fing` runs them
// concurrently. That is precisely what lets the test reach `<-fingReady`.
//
// So this is Go's shape, not a workaround: one dedicated thread, one queue, finalizers run one at a
// time in FIFO order, and the cleanups have a queue and threads of their own. The CLR finalizer thread is never blocked by user code, and a Go finalizer
// that parks parks only this thread — exactly as it would park `fing`.
//
// MEASURED AFTER THE FIX, so the next reader need not re-run it: TestGoroutineCounts through the
// -tests pipeline (Release, tiered off, oracle go1.23.12) completes in 10.41 s where it used to
// reach the 25-minute package deadline, and now dies one line PAST the finalizer — at
// pprof_goroutineProfileWithLabels, an unimplemented external stub, which is a different wall and
// somebody else's item. The 10.41 s is the design working rather than a cost: the first
// runtime.GC() pays the drain budget once because that body really is parked, the second pays
// nothing because WaitForIdle recognizes it, and the row proceeds.
//
// WHAT THE CALLER STILL GETS. runtime.GC() and blockUntilEmptyFinalizerQueue wait for this queue
// to go idle, BOUNDED. Well-behaved finalizers complete in microseconds, so those callers keep the
// stronger-than-Go guarantee the corpus already relies on (sync's pool/oncefunc rows, unique's
// drainMaps, internal/weak, io's multi_test); a finalizer that waits on its caller degrades to
// Go's actual contract — GC() returns, the finalizer runs on — instead of hanging the process.
internal static class GoFinalizerQueue
{
    /// <summary>
    /// How long runtime.GC() waits for the Go finalizer queue to go idle before carrying on.
    /// </summary>
    /// <remarks>
    /// A safety net, not a performance assumption: legitimate finalizers (an os.File close, a netFD
    /// close, crypto/tls's cache decrement) complete in microseconds, so this is only ever reached
    /// by a finalizer that is deliberately waiting on its caller — where Go's own runtime.GC()
    /// would not have waited at all. Sized well above the slowest legitimate host and well below
    /// any package deadline, and paid ONCE per parked body rather than per collection.
    /// </remarks>
    internal const int DrainBudgetMs = 10_000;

    // This goroutine's START FUNCTION, as an identity and never as something to call. Go's fing is
    // `go runFinalizers()` (createfing), and `isSystemGoroutine` keys on exactly that start function
    // (`f.funcID == abi.FuncID_runFinalizers`) to decide both that fing is a system goroutine and
    // that it counts as a USER one while a finalizer body is running. Naming runFinalizers here
    // reproduces that classification with the fact Go uses. The converted runFinalizers body would
    // die in gopark if it were ever invoked; a method group is a compile-checked way to take its
    // identity without reflection and without invoking it. (Go 1.24 named it runfinq.)
    private static readonly global::System.Reflection.MethodBase s_runFinalizers = ((global::System.Action)runFinalizers).Method;

    // The cleanup goroutines' start function, as above: Go's `go runCleanups()` (createGs).
    private static readonly global::System.Reflection.MethodBase s_runCleanups = ((global::System.Action)runCleanups).Method;

    // Go 1.26's finqueued/finexecuted for the finalizers this queue carries (finReadQueueStats adds
    // them). Cleanups are not counted: Go 1.26 queues those separately (mcleanup.go). Written from the
    // CLR finalizer thread and from the runner, so they move by Interlocked.
    internal static long s_finalizersQueued;
    internal static long s_finalizersExecuted;

    // Go's two: all finalizers on one goroutine (fing), and the cleanups on up to max(GOMAXPROCS/4, 1) of their own
    // (gcCleanups). So a finalizer that blocks stops no cleanup, and a cleanup that blocks stops no finalizer.
    private static readonly Runners s_finalizers = new(finalizers: true);
    private static readonly Runners s_cleanups = new(finalizers: false);

    private static int s_started;

    // Started from SetFinalizer rather than from the first `~`, mirroring Go's createfing: the
    // registration is what brings the finalizer runner into existence, and doing it here keeps
    // thread creation off the CLR finalizer thread.
    internal static void EnsureRunner()
    {
        if (global::System.Threading.Volatile.Read(ref s_started) != 0 ||
            global::System.Threading.Interlocked.CompareExchange(ref s_started, 1, 0) != 0)
        {
            return;
        }

        // Go's createfing sets fingCreated on exactly this transition, and the runtime's own
        // export_test bridge FinalizerGAsleep() reads fingStatus. Until this landed, every write to
        // fingStatus in this file sat inside the vestigial converted queuefinalizer/createfing/
        // runfinq machinery the header declares dead -- so the flag word was never maintained by the
        // LIVE runner and the bridge answered false forever.
        ᏑfingStatus.CompareAndSwap(fingUninitialized, fingCreated);
        s_finalizers.Ensure(most: 1);
    }

    /// <summary>Go's <c>if gcCleanups.needG() { gcCleanups.createGs() }</c> in AddCleanup.</summary>
    internal static void EnsureCleanupRunner()
    {
        if (s_cleanups.Needs)
            s_cleanups.Ensure(most: global::System.Math.Max((int)GOMAXPROCS(0) / 4, 1));
    }

    /// <summary>
    /// Queues a Go CLEANUP body (<c>runtime.AddCleanup</c>). The delegate already closes over its
    /// argument, so there is nothing to bind and nothing to keep alive.
    /// </summary>
    internal static void EnqueueCleanup(global::System.Action fn) => s_cleanups.Enqueue(new Item(fn, null, null));

    internal static void Enqueue(Delegate fn, object target, GoFinalizerGate gate)
    {
        global::System.Threading.Interlocked.Increment(ref s_finalizersQueued);

        // This is our wakefing: Go sets fingWake before waking the parked finalizer goroutine.
        ᏑfingStatus.Or(fingWake);
        s_finalizers.Enqueue(new Item(fn, target, gate));
    }

    /// <summary>
    /// Blocks until every queued Go finalizer and every queued cleanup has run, or <paramref name="timeoutMs"/>
    /// elapses. Returns whether the queues actually went idle.
    /// </summary>
    internal static bool WaitForIdle(int timeoutMs)
    {
        long start = global::System.Environment.TickCount64;
        bool idle = s_finalizers.WaitForIdle(timeoutMs);

        return s_cleanups.WaitForIdle((int)global::System.Math.Max(timeoutMs - (global::System.Environment.TickCount64 - start), 0)) && idle;
    }

    internal static bool WaitForIdleFinalizers(int timeoutMs) => s_finalizers.WaitForIdle(timeoutMs);

    internal static bool WaitForIdleCleanups(int timeoutMs) => s_cleanups.WaitForIdle(timeoutMs);

    // A FINALIZER item carries the Go value its body must be invoked with, and dispatch re-derives the
    // argument by Go's binding rule. A CLEANUP item carries no object at all: Go's AddCleanup closes
    // `arg` into a `func()` at registration, and the cleanup is never handed the object whose death
    // triggered it. So a cleanup's Target is null and MUST be, because holding the object would be the
    // one thing that stops the cleanup ever running.
    private readonly record struct Item(Delegate Fn, object? Target, GoFinalizerGate? Gate);

    // A queue and the goroutines that run what is in it.
    private sealed class Runners(bool finalizers)
    {
        // How many cleanups Go hands over as one unit of work: what a cleanupBlock holds.
        private const int BlockLength = 20;

        // One goroutine. Since is Environment.TickCount64 (never 0) while it runs a body, and 0 when it does not. Read by
        // WaitForIdle to recognize a PARKED body, see there.
        private sealed class Runner
        {
            internal long Since;
        }

        private readonly global::System.Collections.Concurrent.ConcurrentQueue<Item> m_queue = new();
        private readonly global::System.Threading.SemaphoreSlim m_pending = new(0);

        // Set when nothing is queued AND nothing is executing, or when nothing will run any more.
        private readonly global::System.Threading.ManualResetEventSlim m_idle = new(true);

        // Guards what follows, and m_idle with it: the CLR finalizer thread enqueues while a runner completes.
        private readonly object m_gate = new();
        private Runner[] m_runners = [];
        private int m_outstanding; // queued or executing
        private int m_created;     // Go's ng, which a runtime.Goexit in a body does not take back
        private int m_needed;      // Go's needg

        internal bool Needs => global::System.Threading.Volatile.Read(ref m_created) == 0 || global::System.Threading.Volatile.Read(ref m_needed) > 0;

        internal void Ensure(int most)
        {
            lock (m_gate)
            {
                int need = global::System.Math.Min(m_created == 0 ? global::System.Math.Max(m_needed, 1) : m_needed, most - m_created);
                m_needed = 0;

                for (; need > 0; need--)
                {
                    Runner runner = new();
                    m_runners = [.. m_runners, runner];
                    m_created++;
                    settle();

                    global::System.Threading.Thread thread = new(() => run(runner))
                    {
                        // Go's do not keep a program alive either.
                        IsBackground = true,
                        Name = finalizers ? "go2cs finalizer goroutine" : "go2cs cleanup goroutine"
                    };

                    thread.Start();
                }

                // Queued or running finalizers are work golib's deadlock monitor must wait out, as Go's checkdead waits out
                // a running fing (golib Goroutine.Deadlock.cs).
                global::go.golib.Goroutine.SystemWorkPending ??= static () => !s_finalizers.m_idle.IsSet || !s_cleanups.m_idle.IsSet;
            }
        }

        private void settle()
        {
            if (m_outstanding == 0 || m_runners.Length == 0)
                m_idle.Set();
            else
                m_idle.Reset();
        }

        internal void Enqueue(Item item)
        {
            lock (m_gate)
            {
                m_outstanding++;
                settle();

                int asleep = 0;

                foreach (Runner runner in m_runners)
                {
                    if (global::System.Threading.Volatile.Read(ref runner.Since) == 0)
                        asleep++;
                }

                int queued = m_outstanding - (m_runners.Length - asleep);
                m_needed = global::System.Math.Max(m_needed, (queued + BlockLength - 1) / BlockLength - asleep);
            }

            // The queue is a waker golib's deadlock monitor counts: the epoch moves once the queue reads busy.
            global::go.golib.Goroutine.NoteSystemWork();

            m_queue.Enqueue(item);
            m_pending.Release();
        }

        internal bool WaitForIdle(int timeoutMs)
        {
            if (!m_idle.IsSet)
            {
                // A body that has ALREADY been running longer than the whole budget is parked — Go's fing
                // blocked in a finalizer waiting on its caller. Waiting again cannot help, and without this
                // every later collection would pay the full budget over again. Answer immediately.
                foreach (Runner runner in global::System.Threading.Volatile.Read(ref m_runners))
                {
                    long since = global::System.Threading.Volatile.Read(ref runner.Since);

                    if (since != 0 && global::System.Environment.TickCount64 - since >= timeoutMs)
                        return false;
                }

                if (!m_idle.Wait(timeoutMs))
                    return false;
            }

            return global::System.Threading.Volatile.Read(ref m_outstanding) == 0;
        }

        private void run(Runner runner)
        {
            // This thread IS a goroutine in Go's model -- fing, or one of the cleanups' -- and until it was
            // registered as one it was invisible to everything that reads the registry: runtime.NumGoroutine,
            // a traceback, and the goroutine profile. Registering it as a SYSTEM goroutine is Go's own
            // classification and is what keeps the first two unchanged (UserCount subtracts system goroutines
            // and tracebackothers skips them); the profile sees it only through the user-work window below,
            // which is Go's rule (fingStatus&fingRunningFinalizer, and a cleanup goroutine's runningCleanups).
            using global::go.golib.Goroutine.Scope goroutine = global::go.golib.Goroutine.EnterSystem(finalizers ? s_runFinalizers : s_runCleanups);
            bool goesOn;

            do
            {
                // m_pending.Wait() IS this goroutine's gopark, so fingWait is set across exactly the
                // span Go sets it across. Go's own ordering comment applies verbatim: the flag is set
                // BEFORE the park rather than after, so a waker cannot see "running" for a goroutine
                // that is about to park. Cleared on wake together with fingWake, as Go's wakefing CAS
                // clears both.
                if (finalizers)
                    ᏑfingStatus.Or(fingWait);

                m_pending.Wait();

                if (finalizers)
                    ᏑfingStatus.And(~(uint32)(fingWait | fingWake));

                goesOn = dispatchNext(runner);
            }
            while (goesOn);
        }

        // THE ITEM NEVER TOUCHES run()'S FRAME. run() never returns, so anything its frame reports live is
        // live for the life of the thread, and an object a finalizer resurrected could never die again:
        // its held cleanups (A11) would never come due. The item is dequeued HERE, in a frame that returns.
        //
        // ⚠ IT USED TO BE DEQUEUED IN run() AND PASSED TO Dispatch BY VALUE, WITH THE LOCAL CLEARED AFTER,
        // and that was green on linux and RED on windows. The item is a 32-byte struct. The windows x64
        // ABI passes a struct that size by reference to a hidden COPY the caller makes in its own frame,
        // and `item = default` clears the named local, never that copy. So the last finalizer item
        // dispatched (its target is the resurrected object) stayed reachable from run()'s frame until the
        // next item overwrote it. Measured on windows Release: after the finalizer resurrected the object
        // and the holder dropped it, a WeakReference read it ALIVE through two collections; one no-op
        // cleanup through the runner freed it at once. SysV passes the struct in the outgoing argument
        // area, which is not reported after the call, hence linux green. CleanupDispatchTests arm 6 is the
        // red; arm 10 reads the object's own death, which no earlier arm's leftover item can mask.
        [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
        private bool dispatchNext(Runner runner) => !m_queue.TryDequeue(out Item item) || dispatch(runner, item);

        // ONE ITEM, IN ITS OWN FRAME. Returning from it ends every reference its body held: the object,
        // the bound argument, DynamicInvoke's argument array (A11; dispatchNext above keeps the item out of
        // run()'s frame as well). Answers whether the goroutine goes on, which a runtime.Goexit in the body ends.
        [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
        private bool dispatch(Runner runner, Item item)
        {
            // |1 so a body starting exactly on a zero tick is not mistaken for "idle".
            global::System.Threading.Volatile.Write(ref runner.Since, global::System.Environment.TickCount64 | 1L);

            // BIND BY GO'S RULE, AND DO IT OUT HERE, ahead of the body, so the two failures are separated
            // STRUCTURALLY rather than by sniffing an exception type. Everything DynamicInvoke throws from
            // the body arrives wrapped in a TargetInvocationException; a binding failure is this call.
            //
            // ⚠ This should be UNREACHABLE: SetFinalizer runs the same predicate at registration and
            // panics there, exactly as Go does. It is kept because the alternative -- what stood here
            // before -- was a binding failure that dequeued the item, decremented the outstanding
            // count, let the queue report idle, and NEVER RAN THE FINALIZER, with no error surface
            // anywhere. That cost runtime's TestFinalizerType its whole package deadline and zero
            // converted verdicts, and nothing in the system could say why.
            //
            // A CLEANUP entry skips it because there is nothing to bind: AddCleanup closed `arg`
            // into a `func()` at registration, exactly as Go does, so the delegate is already
            // complete. Running it through the finalizer binder would ask a question with no
            // answer -- a zero-parameter body has no argument for Go's rule to match -- and the
            // arm above would then throw on a body that is perfectly callable.
            object? argument = null;

            if (finalizers && !GoReflect.TryBindFinalizerArgument(item.Target, item.Fn, out argument, out string? bindRejection))
                throw new global::System.InvalidOperationException(bindRejection);

            bool goesOn = false;

            try
            {
                // The body is the USER's code, so for its duration this system goroutine counts as
                // a user one -- Go sets fingRunningFinalizer, or its runningCleanups, across exactly this span,
                // and isSystemGoroutine answers false while it is set. It is what puts a finalizer that
                // parks (runtime/pprof's TestGoroutineCounts parks one deliberately) into the
                // goroutine profile, carrying whatever labels the body set.
                using global::go.golib.Goroutine.UserWorkScope userWork = global::go.golib.Goroutine.EnterUserWork();

                if (finalizers)
                    ᏑfingStatus.Or(fingRunningFinalizer);
                else
                    ᏑgcCleanups.of(cleanupQueue.Ꮡrunning).Add(1);

                try
                {
                    // A panic that the body does not recover ends the program, as in Go, and as on any other goroutine.
                    // A finalizer that could not be CALLED is ours and not the program's, and was ruled out above.
                    goesOn = global::go.golib.Goroutine.RunUserBody(finalizers ? () => callFinalizer(item.Fn, argument) :
                        (global::System.Action)item.Fn);
                }
                finally
                {
                    if (finalizers)
                        ᏑfingStatus.And(~fingRunningFinalizer);
                    else
                        ᏑgcCleanups.of(cleanupQueue.Ꮡrunning).Add(-1);
                }
            }
            finally
            {
                // The finalizer has run (or ended by runtime.Goexit, which counts as having run): this object's held
                // cleanups re-attach to it now, BEFORE the queue can report idle, so a runtime.GC()
                // that waited for this finalizer also sees its cleanups registered again (A11).
                if (finalizers)
                {
                    item.Gate?.Finalized(item.Target!);
                    global::System.Threading.Interlocked.Increment(ref s_finalizersExecuted);
                }

                lock (m_gate)
                {
                    global::System.Threading.Volatile.Write(ref runner.Since, 0L);
                    m_outstanding--;

                    if (!goesOn)
                        m_runners = global::System.Array.FindAll(m_runners, other => !ReferenceEquals(other, runner));

                    settle();
                }
            }

            return goesOn;
        }
    }

    // What the body throws leaves as itself, for the report and for the host of a test run.
    private static void callFinalizer(Delegate fn, object? argument)
    {
        try
        {
            fn.DynamicInvoke(argument);
        }
        catch (global::System.Reflection.TargetInvocationException wrapped) when (wrapped.InnerException is not null)
        {
            global::System.Runtime.ExceptionServices.ExceptionDispatchInfo.Capture(wrapped.InnerException).Throw();
        }
    }
}

// Mark KeepAlive as noinline so that it is easily detectable as an intrinsic.
//
//go:noinline

// KeepAlive marks its argument as currently reachable.
// This ensures that the object is not freed, and its finalizer is not run,
// before the point in the program where KeepAlive is called.
//
// A very simplified example showing where KeepAlive is required:
//
//	type File struct { d int }
//	d, err := syscall.Open("/file/path", syscall.O_RDONLY, 0)
//	// ... do something if err != nil ...
//	p := &File{d}
//	runtime.SetFinalizer(p, func(p *File) { syscall.Close(p.d) })
//	var buf [10]byte
//	n, err := syscall.Read(p.d, buf[:])
//	// Ensure p is not finalized until Read returns.
//	runtime.KeepAlive(p)
//	// No more uses of p after this point.
//
// Without the KeepAlive call, the finalizer could run at the start of
// [syscall.Read], closing the file descriptor before syscall.Read makes
// the actual system call.
//
// Note: KeepAlive should only be used to prevent finalizers from
// running prematurely. In particular, when used with [unsafe.Pointer],
// the rules for valid uses of unsafe.Pointer still apply.
public static void KeepAlive(any x) {
    // Introduce a use of x that the compiler can't eliminate.
    // This makes sure x is alive on entry. We need x to be alive
    // on entry for "defer runtime.KeepAlive(x)"; see issue 21402.
    if (cgoAlwaysFalse) {
        println(x);
    }
}

} // end runtime_package
