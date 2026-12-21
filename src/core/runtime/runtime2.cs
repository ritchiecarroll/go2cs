// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// This file is derived from or inspired by Go, whose notice it carries above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - The converted output: DERIVED FROM src/runtime/runtime2.go, Go 1.26.11, funcs newMWeakPointer, getcallerfp;
//   methods waitReason.String, waitReason.isMutexWait, waitReason.isSyncWait, waitReason.isChanWait,
//   waitReason.isWaitingForSuspendG, waitReason.isIdleInSynctest. Go's declarations and comments.
// - efaceOf: INSPIRED BY src/runtime/runtime2.go, Go 1.26.11, func efaceOf. An inert eface in place of the raw
//   reinterpret.
global using itab = go.@internal.abi_package.ITab;

// go2cs HAND-OWNED. Unlike the companion pattern (runtime2_impl.cs supplies the bodyless
// guintptr/muintptr/… partials this file declares), two edits here modify REGENERATED content a
// companion cannot supply — efaceOf's body (a raw-metal reinterpret stubbed to an inert eface) and
// the gomaxprocs/ncpu field-initializer seed (bootstrap-populated in Go). This marker drops
// runtime2.go from a -stdlib reconvert so those edits — and the frozen bodyless partials the
// companion implements — survive. (Trade-off: converter improvements to runtime2.go no longer flow
// here until this is unfrozen; acceptable for a Phase-4 operational hand-owned file.)
[module: go.GoManualConversion]
// Re-derived at the Go 1.26 hop (H6, runtime2 seat 2): this file is go1.26.9's runtime2.go as the converter
// emits it, with the hand-owned edits below re-applied by name: [GoType] on every struct (a hand-owned
// file's types have no package_info record), efaceOf, the bootstrap seeds, m.mWaitList and mPadded's pad.

namespace go;

using abi = @internal.abi_package;
using chacha8rand = @internal.chacha8rand_package;
using goarch = @internal.goarch_package;
using atomic = @internal.runtime.atomic_package;
using sys = @internal.runtime.sys_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;
using System.Runtime.CompilerServices;
using FieldOffsetAttribute = global::System.Runtime.InteropServices.FieldOffsetAttribute;
using LayoutKind = global::System.Runtime.InteropServices.LayoutKind;
using StructLayoutAttribute = global::System.Runtime.InteropServices.StructLayoutAttribute;
using static runtime_package;

partial class runtime_package {

// G status
//
// Beyond indicating the general state of a G, the G status
// acts like a lock on the goroutine's stack (and hence its
// ability to execute user code).
//
// If you add to this list, add to the list
// of "okay during garbage collection" status
// in mgcmark.go too.
//
// TODO(austin): The _Gscan bit could be much lighter-weight.
// For example, we could choose not to run _Gscanrunnable
// goroutines found in the run queue, rather than CAS-looping
// until they become _Grunnable. And transitions like
// _Gscanwaiting -> _Gscanrunnable are actually okay because
// they don't affect stack ownership.
// defined constants
// _Gidle means this goroutine was just allocated and has not
// yet been initialized.
internal static UntypedInt _Gidle => iota; // 0

// _Grunnable means this goroutine is on a run queue. It is
// not currently executing user code. The stack is not owned.
internal static UntypedInt _Grunnable => 1; // 1

// _Grunning means this goroutine may execute user code. The
// stack is owned by this goroutine. It is not on a run queue.
// It is assigned an M (g.m is valid) and it usually has a P
// (g.m.p is valid), but there are small windows of time where
// it might not, namely upon entering and exiting _Gsyscall.
internal static UntypedInt _Grunning => 2; // 2

// _Gsyscall means this goroutine is executing a system call.
// It is not executing user code. The stack is owned by this
// goroutine. It is not on a run queue. It is assigned an M.
// It may have a P attached, but it does not own it. Code
// executing in this state must not touch g.m.p.
internal static UntypedInt _Gsyscall => 3; // 3

// _Gwaiting means this goroutine is blocked in the runtime.
// It is not executing user code. It is not on a run queue,
// but should be recorded somewhere (e.g., a channel wait
// queue) so it can be ready()d when necessary. The stack is
// not owned *except* that a channel operation may read or
// write parts of the stack under the appropriate channel
// lock. Otherwise, it is not safe to access the stack after a
// goroutine enters _Gwaiting (e.g., it may get moved).
internal static UntypedInt _Gwaiting => 4; // 4

// _Gmoribund_unused is currently unused, but hardcoded in gdb
// scripts.
internal static UntypedInt _Gmoribund_unused => 5; // 5

// _Gdead means this goroutine is currently unused. It may be
// just exited, on a free list, or just being initialized. It
// is not executing user code. It may or may not have a stack
// allocated. The G and its stack (if any) are owned by the M
// that is exiting the G or that obtained the G from the free
// list.
internal static UntypedInt _Gdead => 6; // 6

// _Genqueue_unused is currently unused.
internal static UntypedInt _Genqueue_unused => 7; // 7

// _Gcopystack means this goroutine's stack is being moved. It
// is not executing user code and is not on a run queue. The
// stack is owned by the goroutine that put it in _Gcopystack.
internal static UntypedInt _Gcopystack => 8; // 8

// _Gpreempted means this goroutine stopped itself for a
// suspendG preemption. It is like _Gwaiting, but nothing is
// yet responsible for ready()ing it. Some suspendG must CAS
// the status to _Gwaiting to take responsibility for
// ready()ing this G.
internal static UntypedInt _Gpreempted => 9; // 9

// _Gleaked represents a leaked goroutine caught by the GC.
internal static UntypedInt _Gleaked => 10; // 10

// _Gdeadextra is a _Gdead goroutine that's attached to an extra M
// used for cgo callbacks.
internal static UntypedInt _Gdeadextra => 11; // 11

// _Gscan combined with one of the above states other than
// _Grunning indicates that GC is scanning the stack. The
// goroutine is not executing user code and the stack is owned
// by the goroutine that set the _Gscan bit.
//
// _Gscanrunning is different: it is used to briefly block
// state transitions while GC signals the G to scan its own
// stack. This is otherwise like _Grunning.
//
// atomicstatus&~Gscan gives the state the goroutine will
// return to when the scan completes.
internal static UntypedInt _Gscan => 0x1000;
internal static UntypedInt _Gscanrunnable => /* _Gscan + _Grunnable */ 4097; // 0x1001
internal static UntypedInt _Gscanrunning => /* _Gscan + _Grunning */ 4098; // 0x1002
internal static UntypedInt _Gscansyscall => /* _Gscan + _Gsyscall */ 4099; // 0x1003
internal static UntypedInt _Gscanwaiting => /* _Gscan + _Gwaiting */ 4100; // 0x1004
internal static UntypedInt _Gscanpreempted => /* _Gscan + _Gpreempted */ 4105; // 0x1009
internal static UntypedInt _Gscanleaked => /* _Gscan + _Gleaked */ 4106; // 0x100a
internal static UntypedInt _Gscandeadextra => /* _Gscan + _Gdeadextra */ 4107; // 0x100b

// P status

// _Pidle means a P is not being used to run user code or the
// scheduler. Typically, it's on the idle P list and available
// to the scheduler, but it may just be transitioning between
// other states.
//
// The P is owned by the idle list or by whatever is
// transitioning its state. Its run queue is empty.
internal static UntypedInt _Pidle => iota;

// _Prunning means a P is owned by an M and is being used to
// run user code or the scheduler. Only the M that owns this P
// is allowed to change the P's status from _Prunning. The M
// may transition the P to _Pidle (if it has no more work to
// do), or _Pgcstop (to halt for the GC). The M may also hand
// ownership of the P off directly to another M (for example,
// to schedule a locked G).
internal static UntypedInt _Prunning => 1;

// _Psyscall_unused is a now-defunct state for a P. A P is
// identified as "in a system call" by looking at the goroutine's
// state.
internal static UntypedInt _Psyscall_unused => 2;

// _Pgcstop means a P is halted for STW and owned by the M
// that stopped the world. The M that stopped the world
// continues to use its P, even in _Pgcstop. Transitioning
// from _Prunning to _Pgcstop causes an M to release its P and
// park.
//
// The P retains its run queue and startTheWorld will restart
// the scheduler on Ps with non-empty run queues.
internal static UntypedInt _Pgcstop => 3;

// _Pdead means a P is no longer used (GOMAXPROCS shrank). We
// reuse Ps if GOMAXPROCS increases. A dead P is mostly
// stripped of its resources, though a few things remain
// (e.g., trace buffers).
internal static UntypedInt _Pdead => 4;

// Mutual exclusion locks.  In the uncontended case,
// as fast as spin locks (just a few user-level instructions),
// but on the contention path they sleep in the kernel.
// A zeroed Mutex is unlocked (no need to initialize each lock).
// Initialization is helpful for static lock ranking, but not required.
[GoType] [StructLayout(LayoutKind.Explicit, Size = 8)] partial struct mutex {
    // Empty struct if lock ranking is disabled, otherwise includes the lock rank
    [FieldOffset(0)] /*embed*/ internal readonly lockRankStruct lockRankStruct;
    // Futex-based impl treats it as uint32 key,
    // while sema-based impl as M* waitm.
    // Used to be a union, but unions break precise GC.
    [FieldOffset(0)] internal uintptr key;
}

// TEST SEAM (GolibTests is outside runtime's InternalsVisibleTo grant): mutex's CLR size and layout. The zero-size layout
// arc lays its zero-size lockRankStruct embed and its key both at offset 0 under explicit layout, so the CLR size is Go's
// 8 (sequential layout put the generator's one-byte embed storage after key: 16).
public static (int size, string? mismatch) GoMutexClrLayout => (Unsafe.SizeOf<mutex>(), GoReflect.ClrLayoutMismatch(typeof(mutex)));

[GoType] partial struct funcval {
    internal uintptr fn;
}

// variable-size, fn-specific data here
[GoBoxViews] [GoType] partial struct iface {
    internal ж<itab> tab;
    internal @unsafe.Pointer data;
}

[GoBoxViews] [GoType] partial struct eface {
    internal ж<_type> _type;
    internal @unsafe.Pointer data;
}

internal static ж<eface> efaceOf(ж<any> Ꮡep) {
    // Hand-adjusted (this file carries the GoManualConversion marker above so a reconvert keeps
    // this edit): Go reinterprets the
    // interface value's own memory as an eface{_type, data} to walk its type descriptor —
    // raw-metal on a non-native type, meaningless against a managed `any` box (the reinterpret
    // panicked on first touch, taking the whole runtime_package type initializer down with it:
    // iface.cs's uint16Type/…/sliceType and netpoll.cs's pdType field initializers all run
    // (~efaceOf(…))._type at class-init). Return an inert default eface (nil _type, nil data)
    // instead — the descriptor-walking consumers are themselves vestigial in converted code
    // (go2cs replaces itab dispatch with C# interfaces + source generators).
    return Ꮡ(new eface());
}

// The guintptr, muintptr, and puintptr are all used to bypass write barriers.
// It is particularly important to avoid write barriers when the current P has
// been released, because the GC thinks the world is stopped, and an
// unexpected write barrier would not be synchronized with the GC,
// which can lead to a half-executed write barrier that has marked the object
// but not queued it. If the GC skips the object and completes before the
// queuing can occur, it will incorrectly free the object.
//
// We tried using special assignment functions invoked only when not
// holding a running P, but then some updates to a particular memory
// word went through write barriers and some did not. This breaks the
// write barrier shadow checking mode, and it is also scary: better to have
// a word that is completely ignored by the GC than to have one for which
// only a few updates are ignored.
//
// Gs and Ps are always reachable via true pointers in the
// allgs and allp lists or (during allocation before they reach those lists)
// from stack variables.
//
// Ms are always reachable via true pointers either from allm or
// freem. Unlike Gs and Ps we do free Ms, so it's important that
// nothing ever hold an muintptr across a safe point.
// go2cs generated this placeholder — type Δguintptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func ptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func set is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func cas is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func guintptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func setGNoWB is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — type puintptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func ptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func set is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — type muintptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func ptr is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func set is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func setMNoWB is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

[GoBoxViews] [GoType] partial struct gobuf {
    // The offsets of sp, pc, and g are known to (hard-coded in) libmach.
    //
    // ctxt is unusual with respect to GC: it may be a
    // heap-allocated funcval, so GC needs to track it, but it
    // needs to be set and cleared from assembly, where it's
    // difficult to have write barriers. However, ctxt is really a
    // saved, live register, and we only ever exchange it between
    // the real register and the gobuf. Hence, we treat it as a
    // root during stack scanning, which means assembly that saves
    // and restores it doesn't need write barriers. It's still
    // typed as a pointer so that any other writes from Go get
    // write barriers.
    internal uintptr sp;
    internal uintptr pc;
    internal guintptr g;
    internal @unsafe.Pointer ctxt;
    internal uintptr lr;
    internal uintptr bp; // for framepointer-enabled architectures
}

// maybeTraceablePtr is a special pointer that is conditionally trackable
// by the GC. It consists of an address as a uintptr (vu) and a pointer
// to a data element (vp).
//
// maybeTraceablePtr values can be in one of three states:
// 1. Unset: vu == 0 && vp == nil
// 2. Untracked: vu != 0 && vp == nil
// 3. Tracked: vu != 0 && vp != nil
//
// Do not set fields manually. Use methods instead.
// Extend this type with additional methods if needed.
[GoBoxViews] [GoType] internal partial struct maybeTraceablePtr {
    internal @unsafe.Pointer vp; // For liveness only.
    internal uintptr vu;        // Source of truth.
}

} partial class runtimeᴛmaybeTraceablePtr {

// untrack unsets the pointer but preserves the address.
// This is used to hide the pointer from the GC.
//
//go:nosplit
[GoRecv] internal static void setUntraceable(this ref maybeTraceablePtr p) {
    p.vp = default!;
}

// setTraceable resets the pointer to the stored address.
// This is used to make the pointer visible to the GC.
//
//go:nosplit
[GoRecv] internal static void setTraceable(this ref maybeTraceablePtr p) {
    p.vp = (@unsafe.Pointer)p.vu;
}

// set sets the pointer to the data element and updates the address.
//
//go:nosplit
[GoRecv] internal static void set(this ref maybeTraceablePtr p, @unsafe.Pointer v) {
    p.vp = v;
    p.vu = (uintptr)v;
}

// get retrieves the pointer to the data element.
//
//go:nosplit
[GoRecv] internal static @unsafe.Pointer get(this ref maybeTraceablePtr p) {
    return (@unsafe.Pointer)p.vu;
}

// uintptr returns the uintptr address of the pointer.
//
//go:nosplit
[GoRecv] internal static uintptr uintptr(this ref maybeTraceablePtr p) {
    return p.vu;
}

} partial class runtime_package {

// maybeTraceableChan extends conditionally trackable pointers (maybeTraceablePtr)
// to track hchan pointers.
//
// Do not set fields manually. Use methods instead.
[GoBoxViews] [GoType] internal partial struct maybeTraceableChan {
    /*embed*/ internal maybeTraceablePtr maybeTraceablePtr;
}

} partial class runtimeᴛmaybeTraceableChan {

//go:nosplit
[GoRecv] internal static void set(this ref maybeTraceableChan p, ж<hchan> Ꮡc) {
    p.maybeTraceablePtr.set(@unsafe.Pointer.FromPinnedBox(Ꮡc));
}

//go:nosplit
[GoRecv] internal static ж<hchan> get(this ref maybeTraceableChan p) {
    return @unsafe.Pointer.To<hchan>(p.maybeTraceablePtr.get());
}

} partial class runtime_package {

// sudog (pseudo-g) represents a g in a wait list, such as for sending/receiving
// on a channel.
//
// sudog is necessary because the g ↔ synchronization object relation
// is many-to-many. A g can be on many wait lists, so there may be
// many sudogs for one g; and many gs may be waiting on the same
// synchronization object, so there may be many sudogs for one object.
//
// sudogs are allocated from a special pool. Use acquireSudog and
// releaseSudog to allocate and free them.
[GoBoxViews] [GoType] partial struct sudog {
// The following fields are protected by the hchan.lock of the
// channel this sudog is blocking on. shrinkstack depends on
// this for sudogs involved in channel ops.
    internal ж<g> g;
    internal ж<sudog> next;
    internal ж<sudog> prev;
    internal maybeTraceablePtr elem; // data element (may point to stack)
// The following fields are never accessed concurrently.
// For channels, waitlink is only accessed by g.
// For semaphores, all fields (including the ones above)
// are only accessed when holding a semaRoot lock.
    internal int64 acquiretime;
    internal int64 releasetime;
    internal uint32 ticket;
    // isSelect indicates g is participating in a select, so
    // g.selectDone must be CAS'd to win the wake-up race.
    internal bool isSelect;
    // success indicates whether communication over channel c
    // succeeded. It is true if the goroutine was awoken because a
    // value was delivered over channel c, and false if awoken
    // because c was closed.
    internal bool success;
    // waiters is a count of semaRoot waiting list other than head of list,
    // clamped to a uint16 to fit in unused space.
    // Only meaningful at the head of the list.
    // (If we wanted to be overly clever, we could store a high 16 bits
    // in the second entry in the list.)
    internal uint16 waiters;
    internal ж<sudog> parent;          // semaRoot binary tree
    internal ж<sudog> waitlink;          // g.waiting list or semaRoot
    internal ж<sudog> waittail;          // semaRoot
    internal maybeTraceableChan c; // channel
}

[GoType] partial struct libcall {
    internal uintptr fn;
    internal uintptr n; // number of parameters
    internal uintptr args; // parameters
    internal uintptr r1; // return values
    internal uintptr r2;
    internal uintptr err; // error number
}

// Stack describes a Go execution stack.
// The bounds of the stack are exactly [lo, hi),
// with no implicit data structures on either side.
[GoType] partial struct stack {
    internal uintptr lo;
    internal uintptr hi;
}

// heldLockInfo gives info on a held lock and the rank of that lock
[GoType] partial struct heldLockInfo {
    internal uintptr lockAddr;
    internal lockRank rank;
}

[GoBoxViews] [GoType] internal partial struct g {
    // Stack parameters.
    // stack describes the actual stack memory: [stack.lo, stack.hi).
    // stackguard0 is the stack pointer compared in the Go stack growth prologue.
    // It is stack.lo+StackGuard normally, but can be StackPreempt to trigger a preemption.
    // stackguard1 is the stack pointer compared in the //go:systemstack stack growth prologue.
    // It is stack.lo+StackGuard on g0 and gsignal stacks.
    // It is ~0 on other goroutine stacks, to trigger a call to morestackc (and crash).
    internal stack stack;   // offset known to runtime/cgo
    internal uintptr stackguard0; // offset known to liblink
    internal uintptr stackguard1; // offset known to liblink
    internal ж<_panic> _panic; // innermost panic - offset known to liblink
    internal ж<_defer> _defer; // innermost defer
    internal ж<m> m;   // current m; offset known to arm liblink
    internal gobuf sched;
    internal uintptr syscallsp; // if status==Gsyscall, syscallsp = sched.sp to use during gc
    internal uintptr syscallpc; // if status==Gsyscall, syscallpc = sched.pc to use during gc
    internal uintptr syscallbp; // if status==Gsyscall, syscallbp = sched.bp to use in fpTraceback
    internal uintptr stktopsp; // expected sp at top of stack, to check in traceback
    // param is a generic pointer parameter field used to pass
    // values in particular contexts where other storage for the
    // parameter would be difficult to find. It is currently used
    // in four ways:
    // 1. When a channel operation wakes up a blocked goroutine, it sets param to
    //    point to the sudog of the completed blocking operation.
    // 2. By gcAssistAlloc1 to signal back to its caller that the goroutine completed
    //    the GC cycle. It is unsafe to do so in any other way, because the goroutine's
    //    stack may have moved in the meantime.
    // 3. By debugCallWrap to pass parameters to a new goroutine because allocating a
    //    closure in the runtime is forbidden.
    // 4. When a panic is recovered and control returns to the respective frame,
    //    param may point to a savedOpenDeferState.
    internal @unsafe.Pointer param;
    internal atomic.Uint32 atomicstatus;
    internal uint32 stackLock; // sigprof/scang lock; TODO: fold in to atomicstatus
    internal uint64 goid;
    internal guintptr schedlink;
    internal int64 waitsince;      // approx time when the g become blocked
    internal waitReason waitreason; // if status==Gwaiting
    internal bool preempt; // preemption signal, duplicates stackguard0 = stackpreempt
    internal bool preemptStop; // transition to _Gpreempted on preemption; otherwise, just deschedule
    internal bool preemptShrink; // shrink stack at synchronous safe point
    // asyncSafePoint is set if g is stopped at an asynchronous
    // safe point. This means there are frames on the stack
    // without precise pointer information.
    internal bool asyncSafePoint;
    internal bool paniconfault; // panic (instead of crash) on unexpected fault address
    internal bool gcscandone; // g has scanned stack; protected by _Gscan bit in status
    internal bool throwsplit; // must not split stack
    // activeStackChans indicates that there are unlocked channels
    // pointing into this goroutine's stack. If true, stack
    // copying needs to acquire channel locks to protect these
    // areas of the stack.
    internal bool activeStackChans;
    // parkingOnChan indicates that the goroutine is about to
    // park on a chansend or chanrecv. Used to signal an unsafe point
    // for stack shrinking.
    internal atomic.Bool parkingOnChan;
    // inMarkAssist indicates whether the goroutine is in mark assist.
    // Used by the execution tracer.
    internal bool inMarkAssist;
    internal bool coroexit; // argument to coroswitch_m
    internal int8 raceignore;  // ignore race detection events
    internal bool nocgocallback;  // whether disable callback from C
    internal bool tracking;  // whether we're tracking this G for sched latency statistics
    internal uint8 trackingSeq; // used to decide whether to track this G
    internal int64 trackingStamp; // timestamp of when the G last started being tracked
    internal int64 runnableTime; // the amount of time spent runnable, cleared when running, only used when tracking
    internal muintptr lockedm;
    internal uint8 fipsIndicator;
    internal bool fipsOnlyBypass;
    internal bool ditWanted; // set if g wants to be executed with DIT enabled
    internal bool syncSafePoint; // set if g is stopped at a synchronous safe point.
    internal atomic.Bool runningCleanups;
    internal uint32 sig;
    internal int32 secret; // current nesting of runtime/secret.Do calls.
    internal slice<byte> writebuf;
    internal uintptr sigcode0;
    internal uintptr sigcode1;
    internal uintptr sigpc;
    internal uint64 parentGoid;          // goid of goroutine that created this goroutine
    internal uintptr gopc;         // pc of go statement that created this goroutine
    internal ж<slice<ancestorInfo>> ancestors; // ancestor information goroutine(s) that created this goroutine (only used if debug.tracebackancestors)
    internal uintptr startpc;         // pc of goroutine function
    internal uintptr racectx;
    internal ж<sudog> waiting;      // sudog structures this g is waiting on (that have a valid elem ptr); in lock order
    internal slice<uintptr> cgoCtxt; // cgo traceback context
    internal @unsafe.Pointer labels; // profiler labels
    internal ж<timer> timer;      // cached timer for time.Sleep
    internal int64 sleepWhen;          // when to sleep until
    internal atomic.Uint32 selectDone;  // are we participating in a select and did someone win the race?
    // goroutineProfiled indicates the status of this goroutine's stack for the
    // current in-progress goroutine profile
    internal goroutineProfileStateHolder goroutineProfiled;
    internal ж<coro> coroarg; // argument during coroutine transfers
    internal ж<synctestBubble> bubble;
    // xRegs stores the extended register state if this G has been
    // asynchronously preempted.
    internal xRegPerG xRegs;
    // Per-G tracer state.
    internal gTraceState trace;
// Per-G GC state

    // gcAssistBytes is this G's GC assist credit in terms of
    // bytes allocated. If this is positive, then the G has credit
    // to allocate gcAssistBytes bytes without assisting. If this
    // is negative, then the G must correct this by performing
    // scan work. We track this in bytes to make it fast to update
    // and check for debt in the malloc hot path. The assist ratio
    // determines how this corresponds to scan work debt.
    internal int64 gcAssistBytes;
    // valgrindStackID is used to track what memory is used for stacks when a program is
    // built with the "valgrind" build tag, otherwise it is unused.
    internal uintptr valgrindStackID;
}

// gTrackingPeriod is the number of transitions out of _Grunning between
// latency tracking runs.
internal static UntypedInt gTrackingPeriod => 8;

// tlsSlots is the number of pointer-sized slots reserved for TLS on some platforms,
// like Windows.
internal static UntypedInt tlsSlots => 6;
internal static UntypedInt tlsSize => /* tlsSlots * goarch.PtrSize */ 48;

// Values for m.freeWait.
internal static UntypedInt freeMStack => 0; // M done, free stack and reference.
internal static UntypedInt freeMRef => 1; // M done, free reference.
internal static UntypedInt freeMWait => 2; // M still in use.

[GoBoxViews] [GoType] internal partial struct m {
    internal ж<g> g0;  // goroutine with scheduling stack
    internal gobuf morebuf;  // gobuf arg to morestack
    internal uint32 divmod; // div/mod denominator for arm - known to liblink (cmd/internal/obj/arm/obj5.go)
// Fields whose offsets are not known to debuggers.
    internal uint64 procid;            // for debuggers, but offset not hard-coded
    internal ж<g> gsignal;             // signal-handling g
    internal gsignalStack goSigStack;      // Go-allocated signal handling stack
    internal sigset sigmask;            // storage for saved signal mask
    internal array<uintptr> tls = new(tlsSlots); // thread-local storage (for x86 extern register)
    internal Action mstartfn;
    internal ж<g> curg;    // current running goroutine
    internal guintptr caughtsig; // goroutine running during fatal signal
    internal uint32 signalSecret;   // whether we have secret information in our signal stack
    // p is the currently attached P for executing Go code, nil if not executing user Go code.
    //
    // A non-nil p implies exclusive ownership of the P, unless curg is in _Gsyscall.
    // In _Gsyscall the scheduler may mutate this instead. The point of synchronization
    // is the _Gscan bit on curg's status. The scheduler must arrange to prevent curg
    // from transitioning out of _Gsyscall if it intends to mutate p.
    internal puintptr p;
    internal puintptr nextp; // The next P to install before executing. Implies exclusive ownership of this P.
    internal puintptr oldp; // The P that was attached before executing a syscall.
    internal int64 id;
    internal int32 mallocing;
    internal throwType throwing;
    internal @string preemptoff; // if != "", keep curg running on this m
    internal int32 locks;
    internal int32 dying;
    internal int32 profilehz;
    internal bool spinning; // m is out of work and is actively looking for work
    internal bool blocked; // m is blocked on a note
    internal bool newSigstack; // minit on C thread called sigaltstack
    internal int8 printlock;
    internal bool incgo;          // m is executing a cgo call
    internal bool isextra;          // m is an extra m
    internal bool isExtraInC;          // m is an extra m that does not have any Go frames
    internal bool isExtraInSig;          // m is an extra m in a signal handler
    internal atomic.Uint32 freeWait; // Whether it is safe to free g0 and delete m (one of freeMRef, freeMStack, freeMWait)
    internal bool needextram;
    internal bool g0StackAccurate; // whether the g0 stack has accurate bounds
    internal uint8 traceback;
    internal slice<ж<p>> allpSnapshot;  // Snapshot of allp for use after dropping P in findRunnable, nil otherwise.
    internal uint64 ncgocall;        // number of cgo calls in total
    internal int32 ncgo;         // number of cgo calls currently in progress
    internal atomic.Uint32 cgoCallersUse; // if non-zero, cgoCallers in use temporarily
    internal ж<cgoCallers> cgoCallers; // cgo traceback if crashing in cgo call
    internal note park;
    internal ж<m> alllink; // on allm
    internal muintptr schedlink;
    internal listNodeManual idleNode;
    internal guintptr lockedg;
    internal array<uintptr> createstack = new(32); // stack that created this thread, it's used for StackRecord.Stack0, so it must align with it.
    internal uint32 lockedExt;      // tracking for external LockOSThread
    internal uint32 lockedInt;      // tracking for internal lockOSThread
    // go1.24 RENAMES this field to `mWaitList mWaitList` -- a list head, not a single m.
    // NOT CARRIED BY C1-2, and NOT because nothing needs it. At 1.24.13
    // goexperiment.spinbitmutex is ON, so the converter selects and emits
    // lock_spinbit.go, and FOUR of its sites name m.mWaitList -- measured on a
    // reconverted tree at windows/lock_spinbit.cs:220, :227 (twice) and :233.
    //
    // An earlier reading of "0 references in src/core" was taken on the PRE-HOP
    // corpus, where the selected lock file was a tristate the corpus emitted none of.
    // That is a fact about the pre-hop corpus and not about the tree this patch runs
    // on: a hop bill is sized on the RECONVERTED tree.
    //
    // The four sites are C1-2b's input rather than C1-2's omission. The corpus runs
    // Go's mutex on the MANAGED lock core (lock_managed_impl.cs, hand-own, shared by
    // every target), and at 1.23.12 the selected tristate file did not reach the build.
    // The open question is WHICH mechanism kept it out and whether that mechanism
    // reaches lock_spinbit.go -- not whether to add a field. Adding m.mWaitList and its
    // type so lock_spinbit.cs compiles beside the managed core would put two lock
    // protocols in one runtime and paper over which of them runs.
    // Measured 2026-09-13 (C1-2, COORD 82de2fc7c and b3a32e52d; i9 c2b26c50b).
    // Still not carried at go1.26.9 (H6, runtime2 seat 2): lock_spinbit.cs is flat now, and the
    // unmasked runtime build at the hop names m.mWaitList nowhere (0 of 357 distinct errors), so the
    // managed lock core still keeps lock_spinbit's m-list protocol out of the build.
    internal bool ditEnabled;        // set if DIT is currently enabled on this M
    internal mLockProfile mLockProfile; // fields relating to runtime.lock contention
    internal slice<uintptr> profStack; // used for memory/block/mutex stack traces
    // wait* are used to carry arguments from gopark into park_m, because
    // there's no stack to put them on. That is their sole purpose.
    internal Func<ж<g>, @unsafe.Pointer, bool> waitunlockf;
    internal @unsafe.Pointer waitlock;
    internal nint waitTraceSkip;
    internal traceBlockReason waitTraceBlockReason;
    internal uint32 syscalltick;
    internal ж<m> freelink; // on sched.freem
    internal mTraceState trace;
    // These are here to avoid using the G stack so the stack can move during the call.
    internal uintptr libcallpc; // for cpu profiler
    internal uintptr libcallsp;
    internal guintptr libcallg;
    internal winlibcall winsyscall; // stores syscall parameters on windows
    internal uintptr vdsoSP; // SP for traceback while in VDSO call (0 if not in call)
    internal uintptr vdsoPC; // PC for traceback while in VDSO call
    // preemptGen counts the number of completed preemption
    // signals. This is used to detect when a preemption is
    // requested, but fails.
    internal atomic.Uint32 preemptGen;
    // Whether this is a pending preemption signal on this M.
    internal atomic.Uint32 signalPending;
    // pcvalue lookup cache
    internal pcvalueCache pcvalueCache;
    /*embed*/ internal dlogPerM dlogPerM;
    /*embed*/ internal mOS mOS;
    internal chacha8rand.State chacha8;
    internal uint64 cheaprand;
    // Up to 10 locks held by this m, maintained by the lock ranking code.
    internal nint locksHeldLen;
    internal array<heldLockInfo> locksHeld = new(10);
    // self points this M until mexit clears it to return nil.
    internal mWeakPointer self;
}

internal static UntypedInt mRedZoneSize => /* (16 << 3) * asanenabledBit */ 0; // redZoneSize(2048)

[GoBoxViews] [GoType] partial struct mPadded {
    /*embed*/ internal m m;
    // Size the runtime.m structure so it fits in the 2048-byte size class, and
    // not in the next-smallest (1792-byte) size class. That leaves the 11 low
    // bits of muintptr values available for flags, as required by
    // lock_spinbit.go.
    // The pad is NOT CARRIED, as the go1.24 m pad was not (C1-2, COORD 82de2fc7c): it keeps Go's m in the
    // 2048-byte size class so muintptr's low bits stay free for spinbit flags. C# struct layout is the CLR's
    // and has no size class, and its length is unsafe.Sizeof(m{}), which the emission folds per target
    // (1824 linux, 1936 darwin, 1912 windows at go1.26.9) and one flat hand-own cannot.
}

// mWeakPointer is a "weak" pointer to an M. A weak pointer for each M is
// available as m.self. Users may copy mWeakPointer arbitrarily, and get will
// return the M if it is still live, or nil after mexit.
//
// The zero value is treated as a nil pointer.
//
// Note that get may race with M exit. A successful get will keep the m object
// alive, but the M itself may be exited and thus not actually usable.
[GoType] internal partial struct mWeakPointer {
    internal ж<atomic.Pointer<m>> m;
}

internal static mWeakPointer newMWeakPointer(ж<m> Ꮡmp) {
    var w = new mWeakPointer(m: @new<atomic.Pointer<m>>());
    w.m.Store(Ꮡmp);
    return w;
}

} partial class runtimeᴛmWeakPointer {

internal static ж<m> get(this mWeakPointer w) {
    if (w.m == nil) {
        return default!;
    }
    return w.m.Load();
}

// clear sets the weak pointer to nil. It cannot be used on zero value
// mWeakPointers.
internal static void clear(this mWeakPointer w) {
    w.m.Store(nil);
}

} partial class runtime_package {

[GoType("dyn")] partial struct p_mspancache {
    // We need an explicit length here because this field is used
    // in allocation codepaths where write barriers are not allowed,
    // and eliminating the write barrier/keeping it eliminated from
    // slice updates is tricky, more so than just managing the length
    // ourselves.
    internal nint len;
    internal array<ж<mspan>> buf = new(128);
}

[GoBoxViews] [GoType] internal partial struct p {
    internal int32 id;
    internal uint32 status; // one of pidle/prunning/...
    internal puintptr link;
    internal uint32 schedtick;     // incremented on every scheduler call
    internal uint32 syscalltick;     // incremented on every system call
    internal sysmontick sysmontick; // last tick observed by sysmon
    internal muintptr m;   // back-link to associated m (nil if idle)
    internal ж<mcache> mcache;
    internal pageCache pcache;
    internal uintptr raceprocctx;
    // oldm is the previous m this p ran on.
    //
    // We are not assosciated with this m, so we have no control over its
    // lifecycle. This value is an m.self object which points to the m
    // until the m exits.
    //
    // Note that this m may be idle, running, or exiting. It should only be
    // used with mgetSpecific, which will take ownership of the m only if
    // it is idle.
    internal mWeakPointer oldm;
    internal slice<ж<_defer>> deferpool; // pool of available defer structs (see panic.go)
    internal array<ж<_defer>> deferpoolbuf = new(32);
    // Cache of goroutine ids, amortizes accesses to runtime·sched.goidgen.
    internal uint64 goidcache;
    internal uint64 goidcacheend;
    // Queue of runnable goroutines. Accessed without lock.
    internal uint32 runqhead;
    internal uint32 runqtail;
    internal array<guintptr> runq = new(256);
    // runnext, if non-nil, is a runnable G that was ready'd by
    // the current G and should be run next instead of what's in
    // runq if there's time remaining in the running G's time
    // slice. It will inherit the time left in the current time
    // slice. If a set of goroutines is locked in a
    // communicate-and-wait pattern, this schedules that set as a
    // unit and eliminates the (potentially large) scheduling
    // latency that otherwise arises from adding the ready'd
    // goroutines to the end of the run queue.
    //
    // Note that while other P's may atomically CAS this to zero,
    // only the owner P can CAS it to a valid G.
    internal guintptr runnext;
    // Available G's (status == Gdead)
    internal gList gFree;
    internal slice<ж<sudog>> sudogcache;
    internal array<ж<sudog>> sudogbuf = new(128);
    // Cache of mspan objects from the heap.
    internal p_mspancache mspancache;
    // Cache of a single pinner object to reduce allocations from repeated
    // pinner creation.
    internal ж<pinner> pinnerCache;
    internal pTraceState trace;
    internal persistentAlloc palloc; // per-P to avoid mutex
    // Per-P GC state
    internal int64 gcAssistTime;        // Nanoseconds in assistAlloc
    internal atomic.Int64 gcFractionalMarkTime; // Nanoseconds in fractional mark worker
    // limiterEvent tracks events for the GC CPU limiter.
    internal limiterEvent limiterEvent;
    // gcMarkWorkerMode is the mode for the next mark worker to run in.
    // That is, this is used to communicate with the worker goroutine
    // selected for immediate execution by
    // gcController.findRunnableGCWorker. When scheduling other goroutines,
    // this field must be set to gcMarkWorkerNotWorker.
    internal gcMarkWorkerMode gcMarkWorkerMode;
    // gcMarkWorkerStartTime is the nanotime() at which the most recent
    // mark worker started.
    internal int64 gcMarkWorkerStartTime;
    // nextGCMarkWorker is the next mark worker to run. This may be set
    // during start-the-world to assign a worker to this P. The P runs this
    // worker on the next call to gcController.findRunnableGCWorker. If the
    // P runs something else or stops, it must release this worker via
    // gcController.releaseNextGCMarkWorker.
    //
    // See comment in gcBgMarkWorker about the lifetime of
    // gcBgMarkWorkerNode.
    //
    // Only accessed by this P or during STW.
    internal ж<gcBgMarkWorkerNode> nextGCMarkWorker;
    // gcw is this P's GC work buffer cache. The work buffer is
    // filled by write barriers, drained by mutator assists, and
    // disposed on certain GC state transitions.
    internal gcWork gcw;
    // wbBuf is this P's GC write barrier buffer.
    //
    // TODO: Consider caching this in the running G.
    internal wbBuf wbBuf;
    internal uint32 runSafePointFn; // if 1, run sched.safePointFn at next safe point
    // statsSeq is a counter indicating whether this P is currently
    // writing any stats. Its value is even when not, odd when it is.
    internal atomic.Uint32 statsSeq;
    // Timer heap.
    internal timers timers;
    // Cleanups.
    internal ж<cleanupBlock> cleanups;
    internal uint64 cleanupsQueued; // monotonic count of cleanups queued by this P
    // maxStackScanDelta accumulates the amount of stack space held by
    // live goroutines (i.e. those eligible for stack scanning).
    // Flushed to gcController.maxStackScan once maxStackScanSlack
    // or -maxStackScanSlack is reached.
    internal int64 maxStackScanDelta;
    // gc-time statistics about current goroutines
    // Note that this differs from maxStackScan in that this
    // accumulates the actual stack observed to be used at GC time (hi - sp),
    // not an instantaneous measure of the total stack size that might need
    // to be scanned (hi - lo).
    internal uint64 scannedStackSize; // stack size of goroutines scanned by this P
    internal uint64 scannedStacks; // number of goroutines scanned by this P
    // preempt is set to indicate that this P should be enter the
    // scheduler ASAP (regardless of what G is running on it).
    internal bool preempt;
    // gcStopTime is the nanotime timestamp that this P last entered _Pgcstop.
    internal int64 gcStopTime;
    // goroutinesCreated is the total count of goroutines created by this P.
    internal uint64 goroutinesCreated;
    // xRegs is the per-P extended register state used by asynchronous
    // preemption. This is an empty struct on platforms that don't use extended
    // register state.
    internal xRegPerP xRegs;
}

[GoBoxViews] [GoType("dyn")] partial struct schedt_disable {
    // user disables scheduling of user goroutines.
    internal bool user;
    internal gQueue runnable; // pending runnable Gs
}

[GoBoxViews] [GoType("dyn")] partial struct schedt_gFree {
    internal mutex @lock;
    internal gList stack; // Gs with stacks
    internal gList noStack; // Gs without stacks
}

// Padding is no longer needed. False sharing is now not a worry because p is large enough
// that its size class is an integer multiple of the cache line size (for any of our architectures).
[GoBoxViews] [GoType] partial struct schedt {
    internal atomic.Uint64 goidgen;
    internal atomic.Int64 lastpoll; // time of last network poll, 0 if currently polling
    internal atomic.Int64 pollUntil; // time to which current poll is sleeping
    internal atomic.Int32 pollingNet; // 1 if some P doing non-blocking network poll
    internal mutex @lock;
// When increasing nmidle, nmidlelocked, nmsys, or nmfreed, be
// sure to call checkdead().
    internal listHeadManual midle; // idle m's waiting for work
    internal int32 nmidle;          // number of idle m's waiting for work
    internal int32 nmidlelocked;          // number of locked m's waiting for work
    internal int64 mnext;          // number of m's that have been created and next M ID
    internal int32 maxmcount;          // maximum number of m's allowed (or die)
    internal int32 nmsys;          // number of system m's not counted for deadlock
    internal int64 nmfreed;          // cumulative number of freed m's
    internal atomic.Int32 ngsys; // number of system goroutines
    internal atomic.Int32 nGsyscallNoP; // number of goroutines in syscalls without a P but whose M is not isExtraInC
    internal puintptr pidle; // idle p's
    internal atomic.Int32 npidle;
    internal atomic.Int32 nmspinning;  // See "Worker thread parking/unparking" comment in proc.go.
    internal atomic.Uint32 needspinning; // See "Delicate dance" comment in proc.go. Boolean. Must hold sched.lock to set to 1.
    // Global runnable queue.
    internal gQueue runq;
    // disable controls selective disabling of the scheduler.
    //
    // Use schedEnableUser to control this.
    //
    // disable is protected by sched.lock.
    internal schedt_disable disable;
    // Global cache of dead G's.
    internal schedt_gFree gFree;
    // Central cache of sudog structs.
    internal mutex sudoglock;
    internal ж<sudog> sudogcache;
    // Central pool of available defer structs.
    internal mutex deferlock;
    internal ж<_defer> deferpool;
    // freem is the list of m's waiting to be freed when their
    // m.exited is set. Linked through m.freelink.
    internal ж<m> freem;
    internal atomic.Bool gcwaiting; // gc is waiting to run
    internal int32 stopwait;
    internal note stopnote;
    internal atomic.Bool sysmonwait;
    internal note sysmonnote;
    // safePointFn should be called on each P at the next GC
    // safepoint if p.runSafePointFn is set.
    internal Action<ж<p>> safePointFn;
    internal int32 safePointWait;
    internal note safePointNote;
    internal int32 profilehz; // cpu profiling rate
    internal int64 procresizetime; // nanotime() of last change to gomaxprocs
    internal int64 totaltime; // ∫gomaxprocs dt up to procresizetime
    internal bool customGOMAXPROCS; // GOMAXPROCS was manually set from the environment or runtime.GOMAXPROCS
    // sysmonlock protects sysmon's actions on the runtime.
    //
    // Acquire and hold this mutex to block sysmon from interacting
    // with the rest of the runtime.
    internal mutex sysmonlock;
    // timeToRun is a distribution of scheduling latencies, defined
    // as the sum of time a G spends in the _Grunnable state before
    // it transitions to _Grunning.
    internal timeHistogram timeToRun;
    // idleTime is the total CPU time Ps have "spent" idle.
    //
    // Reset on each GC cycle.
    internal atomic.Int64 idleTime;
    // totalMutexWaitTime is the sum of time goroutines have spent in _Gwaiting
    // with a waitreason of the form waitReasonSync{RW,}Mutex{R,}Lock.
    internal atomic.Int64 totalMutexWaitTime;
    // stwStoppingTimeGC/Other are distributions of stop-the-world stopping
    // latencies, defined as the time taken by stopTheWorldWithSema to get
    // all Ps to stop. stwStoppingTimeGC covers all GC-related STWs,
    // stwStoppingTimeOther covers the others.
    internal timeHistogram stwStoppingTimeGC;
    internal timeHistogram stwStoppingTimeOther;
    // stwTotalTimeGC/Other are distributions of stop-the-world total
    // latencies, defined as the total time from stopTheWorldWithSema to
    // startTheWorldWithSema. This is a superset of
    // stwStoppingTimeGC/Other. stwTotalTimeGC covers all GC-related STWs,
    // stwTotalTimeOther covers the others.
    internal timeHistogram stwTotalTimeGC;
    internal timeHistogram stwTotalTimeOther;
    // totalRuntimeLockWaitTime (plus the value of lockWaitTime on each M in
    // allm) is the sum of time goroutines have spent in _Grunnable and with an
    // M, but waiting for locks within the runtime. This field stores the value
    // for Ms that have exited.
    internal atomic.Int64 totalRuntimeLockWaitTime;
    // goroutinesCreated (plus the value of goroutinesCreated on each P in allp)
    // is the sum of all goroutines created by the program.
    internal atomic.Uint64 goroutinesCreated;
}

// Values for the flags field of a sigTabT.
internal static UntypedInt _SigNotify => /* 1 << iota */ 1; // let signal.Notify have signal, even if from kernel
internal static UntypedInt _SigKill => 2; // if signal.Notify doesn't take it, exit quietly
internal static UntypedInt _SigThrow => 4; // if signal.Notify doesn't take it, exit loudly
internal static UntypedInt _SigPanic => 8; // if the signal is from the kernel, panic
internal static UntypedInt _SigDefault => 16; // if the signal isn't explicitly requested, don't monitor it
internal static UntypedInt _SigGoExit => 32; // cause all runtime procs to exit (only used on Plan 9).
internal static UntypedInt _SigSetStack => 64; // Don't explicitly install handler, but add SA_ONSTACK to existing libc handler
internal static UntypedInt _SigUnblock => 128; // always unblock; see blockableSig
internal static UntypedInt _SigIgn => 256; // _SIG_DFL action is to ignore the signal

// Layout of in-memory per-function information prepared by linker
// See https://golang.org/s/go12symtab.
// Keep in sync with linker (../cmd/link/internal/ld/pcln.go:/pclntab)
// and with package debug/gosym and with symtab.go in package runtime.
[GoType] internal partial struct _func {
    /*embed*/ public @internal.runtime.sys_package.NotInHeap NotInHeap; // Only in static data
    internal uint32 entryOff; // start pc, as offset from moduledata.text
    internal int32 nameOff;  // function name, as index into moduledata.funcnametab.
    internal int32 args;  // in/out args size
    internal uint32 deferreturn; // offset of start of a deferreturn call instruction from entry, if any.
    internal uint32 pcsp;
    internal uint32 pcfile;
    internal uint32 pcln;
    internal uint32 npcdata;
    internal uint32 cuOffset;     // runtime.cutab offset of this function's CU
    internal int32 startLine;      // line number of start of function (func keyword/TEXT directive)
    internal abi.FuncID funcID; // set for certain special runtime functions
    internal abi.FuncFlag flag;
    internal array<byte> _ = new(1); // pad
    internal uint8 nfuncdata;   // must be last, must end on a uint32-aligned boundary
}

// The end of the struct is followed immediately by two variable-length
// arrays that reference the pcdata and funcdata locations for this
// function.
// pcdata contains the offset into moduledata.pctab for the start of
// that index's table. e.g.,
// &moduledata.pctab[_func.pcdata[_PCDATA_UnsafePoint]] is the start of
// the unsafe point table.
//
// An offset of 0 indicates that there is no table.
//
// pcdata [npcdata]uint32
// funcdata contains the offset past moduledata.gofunc which contains a
// pointer to that index's funcdata. e.g.,
// *(moduledata.gofunc +  _func.funcdata[_FUNCDATA_ArgsPointerMaps]) is
// the argument pointer map.
//
// An offset of ^uint32(0) indicates that there is no entry.
//
// funcdata [nfuncdata]uint32

// Pseudo-Func that is returned for PCs that occur in inlined code.
// A *Func can be either a *_func or a *funcinl, and they are distinguished
// by the first uintptr.
//
// TODO(austin): Can we merge this with inlinedCall?
[GoBoxViews] [GoType] partial struct funcinl {
    internal uint32 ones;  // set to ^0 to distinguish from _func
    internal uintptr entry; // entry of the real (the "outermost") frame
    internal @string name;
    internal @string @file;
    internal int32 line;
    internal int32 startLine;
}

// Lock-free stack node.
// Also known to export_test.go.
[GoBoxViews] [GoType] partial struct lfnode {
    internal uint64 next;
    internal uintptr pushcnt;
}

[GoBoxViews] [GoType] partial struct forcegcstate {
    internal mutex @lock;
    internal ж<g> g;
    internal atomic.Bool idle;
}

// A _defer holds an entry on the list of deferred calls.
// If you add a field here, add code to clear it in deferProcStack.
// This struct must match the code in cmd/compile/internal/ssagen/ssa.go:deferstruct
// and cmd/compile/internal/ssagen/ssa.go:(*state).call.
// Some defers will be allocated on the stack and some on the heap.
// All defers are logically part of the stack, so write barriers to
// initialize them are not required. All defers must be manually scanned,
// and for heap defers, marked.
[GoBoxViews] [GoType] partial struct _defer {
    internal bool heap;
    internal bool rangefunc;    // true for rangefunc list
    internal uintptr sp; // sp at time of defer
    internal uintptr pc; // pc at time of defer
    internal Action fn;  // can be nil for open-coded defers
    internal ж<_defer> link; // next defer on G; can point to either heap or stack!
    // If rangefunc is true, *head is the head of the atomic linked list
    // during a range-over-func execution.
    internal ж<atomic.Pointer<_defer>> head;
}

// A _panic holds information about an active panic.
//
// A _panic value must only ever live on the stack.
//
// The gopanicFP and link fields are stack pointers, but don't need special
// handling during stack growth: because they are pointer-typed and
// _panic values only live on the stack, regular stack pointer
// adjustment takes care of them.
[GoBoxViews] [GoType] internal partial struct _panic {
    internal any arg;     // argument to panic
    internal ж<_panic> link; // link to earlier panic
    // startPC and startSP track where _panic.start was called.
    internal uintptr startPC;
    internal @unsafe.Pointer startSP;
    // The current stack frame that we're running deferred calls for.
    internal @unsafe.Pointer sp;
    internal uintptr lr;
    internal @unsafe.Pointer fp;
    // retpc stores the PC where the panic should jump back to, if the
    // function last returned by _panic.next() recovers the panic.
    internal uintptr retpc;
    // Extra state for handling open-coded defers.
    internal ж<uint8> deferBitsPtr;
    internal @unsafe.Pointer slotsPtr;
    internal bool recovered; // whether this panic has been recovered
    internal bool repanicked; // whether this panic repanicked
    internal bool goexit;
    internal bool deferreturn;
    internal @unsafe.Pointer gopanicFP; // frame pointer of the gopanic frame
}

// savedOpenDeferState tracks the extra state from _panic that's
// necessary for deferreturn to pick up where gopanic left off,
// without needing to unwind the stack.
[GoType] partial struct savedOpenDeferState {
    internal uintptr retpc;
    internal uintptr deferBitsOffset;
    internal uintptr slotsOffset;
}

// ancestorInfo records details of where a goroutine was started.
[GoType] partial struct ancestorInfo {
    internal slice<uintptr> pcs; // pcs from the stack of this goroutine
    internal uint64 goid;    // goroutine id of this goroutine; original goroutine possibly dead
    internal uintptr gopc;   // pc of go statement that created this goroutine
}

// A waitReason explains why a goroutine has been stopped.
// See gopark. Do not re-use waitReasons, add new ones.
[GoType("num:uint8")] internal partial struct waitReason;

internal static waitReason waitReasonZero => /* iota */ 0;                 // ""
internal static waitReason waitReasonGCAssistMarking => 1;      // "GC assist marking"
internal static waitReason waitReasonIOWait => 2;               // "IO wait"
internal static waitReason waitReasonDumpingHeap => 3;          // "dumping heap"
internal static waitReason waitReasonGarbageCollection => 4;    // "garbage collection"
internal static waitReason waitReasonGarbageCollectionScan => 5; // "garbage collection scan"
internal static waitReason waitReasonPanicWait => 6;            // "panicwait"
internal static waitReason waitReasonGCAssistWait => 7;         // "GC assist wait"
internal static waitReason waitReasonGCSweepWait => 8;          // "GC sweep wait"
internal static waitReason waitReasonGCScavengeWait => 9;       // "GC scavenge wait"
internal static waitReason waitReasonFinalizerWait => 10;        // "finalizer wait"
internal static waitReason waitReasonForceGCIdle => 11;          // "force gc (idle)"
internal static waitReason waitReasonUpdateGOMAXPROCSIdle => 12; // "GOMAXPROCS updater (idle)"
internal static waitReason waitReasonSemacquire => 13;           // "semacquire"
internal static waitReason waitReasonSleep => 14;                // "sleep"
internal static waitReason waitReasonChanReceiveNilChan => 15;   // "chan receive (nil chan)"
internal static waitReason waitReasonChanSendNilChan => 16;      // "chan send (nil chan)"
internal static waitReason waitReasonSelectNoCases => 17;        // "select (no cases)"
internal static waitReason waitReasonSelect => 18;               // "select"
internal static waitReason waitReasonChanReceive => 19;          // "chan receive"
internal static waitReason waitReasonChanSend => 20;             // "chan send"
internal static waitReason waitReasonSyncCondWait => 21;         // "sync.Cond.Wait"
internal static waitReason waitReasonSyncMutexLock => 22;        // "sync.Mutex.Lock"
internal static waitReason waitReasonSyncRWMutexRLock => 23;     // "sync.RWMutex.RLock"
internal static waitReason waitReasonSyncRWMutexLock => 24;      // "sync.RWMutex.Lock"
internal static waitReason waitReasonSyncWaitGroupWait => 25;    // "sync.WaitGroup.Wait"
internal static waitReason waitReasonTraceReaderBlocked => 26;   // "trace reader (blocked)"
internal static waitReason waitReasonWaitForGCCycle => 27;       // "wait for GC cycle"
internal static waitReason waitReasonGCWorkerIdle => 28;         // "GC worker (idle)"
internal static waitReason waitReasonGCWorkerActive => 29;       // "GC worker (active)"
internal static waitReason waitReasonPreempted => 30;            // "preempted"
internal static waitReason waitReasonDebugCall => 31;            // "debug call"
internal static waitReason waitReasonGCMarkTermination => 32;    // "GC mark termination"
internal static waitReason waitReasonStoppingTheWorld => 33;     // "stopping the world"
internal static waitReason waitReasonFlushProcCaches => 34;      // "flushing proc caches"
internal static waitReason waitReasonTraceGoroutineStatus => 35; // "trace goroutine status"
internal static waitReason waitReasonTraceProcStatus => 36;      // "trace proc status"
internal static waitReason waitReasonPageTraceFlush => 37;       // "page trace flush"
internal static waitReason waitReasonCoroutine => 38;            // "coroutine"
internal static waitReason waitReasonGCWeakToStrongWait => 39;   // "GC weak to strong wait"
internal static waitReason waitReasonSynctestRun => 40;          // "synctest.Run"
internal static waitReason waitReasonSynctestWait => 41;         // "synctest.Wait"
internal static waitReason waitReasonSynctestChanReceive => 42;  // "chan receive (durable)"
internal static waitReason waitReasonSynctestChanSend => 43;     // "chan send (durable)"
internal static waitReason waitReasonSynctestSelect => 44;       // "select (durable)"
internal static waitReason waitReasonSynctestWaitGroupWait => 45; // "sync.WaitGroup.Wait (durable)"
internal static waitReason waitReasonCleanupWait => 46;          // "cleanup wait"

internal static array<@string> waitReasonStrings = new golib.SparseArray<@string>{
    [waitReasonZero] = ""u8,
    [waitReasonGCAssistMarking] = "GC assist marking"u8,
    [waitReasonIOWait] = "IO wait"u8,
    [waitReasonChanReceiveNilChan] = "chan receive (nil chan)"u8,
    [waitReasonChanSendNilChan] = "chan send (nil chan)"u8,
    [waitReasonDumpingHeap] = "dumping heap"u8,
    [waitReasonGarbageCollection] = "garbage collection"u8,
    [waitReasonGarbageCollectionScan] = "garbage collection scan"u8,
    [waitReasonPanicWait] = "panicwait"u8,
    [waitReasonSelect] = "select"u8,
    [waitReasonSelectNoCases] = "select (no cases)"u8,
    [waitReasonGCAssistWait] = "GC assist wait"u8,
    [waitReasonGCSweepWait] = "GC sweep wait"u8,
    [waitReasonGCScavengeWait] = "GC scavenge wait"u8,
    [waitReasonChanReceive] = "chan receive"u8,
    [waitReasonChanSend] = "chan send"u8,
    [waitReasonFinalizerWait] = "finalizer wait"u8,
    [waitReasonForceGCIdle] = "force gc (idle)"u8,
    [waitReasonUpdateGOMAXPROCSIdle] = "GOMAXPROCS updater (idle)"u8,
    [waitReasonSemacquire] = "semacquire"u8,
    [waitReasonSleep] = "sleep"u8,
    [waitReasonSyncCondWait] = "sync.Cond.Wait"u8,
    [waitReasonSyncMutexLock] = "sync.Mutex.Lock"u8,
    [waitReasonSyncRWMutexRLock] = "sync.RWMutex.RLock"u8,
    [waitReasonSyncRWMutexLock] = "sync.RWMutex.Lock"u8,
    [waitReasonSyncWaitGroupWait] = "sync.WaitGroup.Wait"u8,
    [waitReasonTraceReaderBlocked] = "trace reader (blocked)"u8,
    [waitReasonWaitForGCCycle] = "wait for GC cycle"u8,
    [waitReasonGCWorkerIdle] = "GC worker (idle)"u8,
    [waitReasonGCWorkerActive] = "GC worker (active)"u8,
    [waitReasonPreempted] = "preempted"u8,
    [waitReasonDebugCall] = "debug call"u8,
    [waitReasonGCMarkTermination] = "GC mark termination"u8,
    [waitReasonStoppingTheWorld] = "stopping the world"u8,
    [waitReasonFlushProcCaches] = "flushing proc caches"u8,
    [waitReasonTraceGoroutineStatus] = "trace goroutine status"u8,
    [waitReasonTraceProcStatus] = "trace proc status"u8,
    [waitReasonPageTraceFlush] = "page trace flush"u8,
    [waitReasonCoroutine] = "coroutine"u8,
    [waitReasonGCWeakToStrongWait] = "GC weak to strong wait"u8,
    [waitReasonSynctestRun] = "synctest.Run"u8,
    [waitReasonSynctestWait] = "synctest.Wait"u8,
    [waitReasonSynctestChanReceive] = "chan receive (durable)"u8,
    [waitReasonSynctestChanSend] = "chan send (durable)"u8,
    [waitReasonSynctestSelect] = "select (durable)"u8,
    [waitReasonSynctestWaitGroupWait] = "sync.WaitGroup.Wait (durable)"u8,
    [waitReasonCleanupWait] = "cleanup wait"u8
}.array();

} partial class runtimeᴛwaitReason {

internal static @string String(this waitReason w) {
    if (w < 0 || w >= ((waitReason)(uint8)len(waitReasonStrings))) {
        return "unknown wait reason"u8;
    }
    return waitReasonStrings[w];
}

// isMutexWait returns true if the goroutine is blocked because of
// sync.Mutex.Lock or sync.RWMutex.[R]Lock.
//
//go:nosplit
internal static bool isMutexWait(this waitReason w) {
    return w == waitReasonSyncMutexLock || w == waitReasonSyncRWMutexRLock || w == waitReasonSyncRWMutexLock;
}

// isSyncWait returns true if the goroutine is blocked because of
// sync library primitive operations.
//
//go:nosplit
internal static bool isSyncWait(this waitReason w) {
    return waitReasonSyncCondWait <= w && w <= waitReasonSyncWaitGroupWait;
}

// isChanWait is true if the goroutine is blocked because of non-nil
// channel operations or a select statement with at least one case.
//
//go:nosplit
internal static bool isChanWait(this waitReason w) {
    return w == waitReasonSelect || w == waitReasonChanReceive || w == waitReasonChanSend;
}

internal static bool isWaitingForSuspendG(this waitReason w) {
    return runtime_package.isWaitingForSuspendG[w];
}

} partial class runtime_package {

// isWaitingForSuspendG indicates that a goroutine is only entering _Gwaiting and
// setting a waitReason because it needs to be able to let the suspendG
// (used by the GC and the execution tracer) take ownership of its stack.
// The G is always actually executing on the system stack in these cases.
//
// TODO(mknyszek): Consider replacing this with a new dedicated G status.
internal static array<bool> isWaitingForSuspendG = new golib.SparseArray<bool>{
    [waitReasonStoppingTheWorld] = true,
    [waitReasonGCMarkTermination] = true,
    [waitReasonGarbageCollection] = true,
    [waitReasonGarbageCollectionScan] = true,
    [waitReasonTraceGoroutineStatus] = true,
    [waitReasonTraceProcStatus] = true,
    [waitReasonPageTraceFlush] = true,
    [waitReasonGCAssistMarking] = true,
    [waitReasonGCWorkerActive] = true,
    [waitReasonFlushProcCaches] = true
}.array(47);

} partial class runtimeᴛwaitReason {

internal static bool isIdleInSynctest(this waitReason w) {
    return runtime_package.isIdleInSynctest[w];
}

} partial class runtime_package {

// isIdleInSynctest indicates that a goroutine is considered idle by synctest.Wait.
internal static array<bool> isIdleInSynctest = new golib.SparseArray<bool>{
    [waitReasonChanReceiveNilChan] = true,
    [waitReasonChanSendNilChan] = true,
    [waitReasonSelectNoCases] = true,
    [waitReasonSleep] = true,
    [waitReasonSyncCondWait] = true,
    [waitReasonSynctestWaitGroupWait] = true,
    [waitReasonCoroutine] = true,
    [waitReasonSynctestRun] = true,
    [waitReasonSynctestWait] = true,
    [waitReasonSynctestChanReceive] = true,
    [waitReasonSynctestChanSend] = true,
    [waitReasonSynctestSelect] = true
}.array(47);

// Linked-list of all Ms. Written under sched.lock, read atomically.
internal static ж<ж<m>> Ꮡallm = new StandardBox<ж<m>>(default(ж<m>));
internal static ref ж<m> allm => ref Ꮡallm.ValueSlot;

// Hand-adjusted (this file carries the GoManualConversion marker above so a reconvert keeps this
// seed): in Go these are populated by
// the runtime bootstrap (osinit/schedinit), which converted code does not run — .NET is the
// runtime. Left zero they break consumers at runtime while compiling clean (sync.Pool's pinSlow
// sizes its poolLocal array from runtime.GOMAXPROCS(0) → make(…, 0) → index out of range on the
// first fmt.Println). Seed them from the real environment instead. Go 1.25 renamed ncpu to
// numCPUStartup (osinit's getCPUCount); the seed follows the name.
internal static ж<int32> Ꮡgomaxprocs = new StandardBox<int32>((int32)Environment.ProcessorCount);
internal static ref int32 gomaxprocs => ref Ꮡgomaxprocs.Value;
internal static int32 numCPUStartup = (int32)Environment.ProcessorCount;
internal static ж<forcegcstate> Ꮡforcegc = new StandardBox<forcegcstate>(new forcegcstate());
internal static ref forcegcstate forcegc => ref Ꮡforcegc.Value;
internal static ж<schedt> Ꮡsched = new StandardBox<schedt>(new schedt());
internal static ref schedt sched => ref Ꮡsched.Value;
internal static int32 newprocs;

// allpLock protects P-less reads and size changes of allp, idlepMask,
// and timerpMask, and all writes to allp.
internal static ж<mutex> ᏑallpLock = new StandardBox<mutex>(new mutex(nil));
internal static ref mutex allpLock => ref ᏑallpLock.Value;

// len(allp) == gomaxprocs; may change at safe points, otherwise
// immutable.
internal static ж<slice<ж<p>>> Ꮡallp = new StandardBox<slice<ж<p>>>(default(slice<ж<p>>));
internal static ref slice<ж<p>> allp => ref Ꮡallp.ValueSlot;

// Bitmask of Ps in _Pidle list, one bit per P. Reads and writes must
// be atomic. Length may change at safe points.
//
// Each P must update only its own bit. In order to maintain
// consistency, a P going idle must set the idle mask simultaneously with
// updates to the idle P list under the sched.lock, otherwise a racing
// pidleget may clear the mask before pidleput sets the mask,
// corrupting the bitmap.
//
// N.B., procresize takes ownership of all Ps in stopTheWorldWithSema.
internal static pMask idlepMask;

// Bitmask of Ps that may have a timer, one bit per P. Reads and writes
// must be atomic. Length may change at safe points.
//
// Ideally, the timer mask would be kept immediately consistent on any timer
// operations. Unfortunately, updating a shared global data structure in the
// timer hot path adds too much overhead in applications frequently switching
// between no timers and some timers.
//
// As a compromise, the timer mask is updated only on pidleget / pidleput. A
// running P (returned by pidleget) may add a timer at any time, so its mask
// must be set. An idle P (passed to pidleput) cannot add new timers while
// idle, so if it has no timers at that time, its mask may be cleared.
//
// Thus, we get the following effects on timer-stealing in findRunnable:
//
//   - Idle Ps with no timers when they go idle are never checked in findRunnable
//     (for work- or timer-stealing; this is the ideal case).
//   - Running Ps must always be checked.
//   - Idle Ps whose timers are stolen must continue to be checked until they run
//     again, even after timer expiration.
//
// When the P starts running again, the mask should be set, as a timer may be
// added at any time.
//
// TODO(prattmic): Additional targeted updates may improve the above cases.
// e.g., updating the mask when stealing a timer.
internal static pMask timerpMask;

// goarmsoftfp is used by runtime/cgo assembly.
//
//go:linkname goarmsoftfp

// Pool of GC parked background workers. Entries are type
// *gcBgMarkWorkerNode.
internal static ж<lfstack> ᏑgcBgMarkWorkerPool = new StandardBox<lfstack>(default(lfstack));
internal static ref lfstack gcBgMarkWorkerPool => ref ᏑgcBgMarkWorkerPool.Value;

// Total number of gcBgMarkWorker goroutines. Protected by worldsema.
internal static int32 gcBgMarkWorkerCount;

// Information about what cpu features are available.
// Packages outside the runtime should not use these
// as they are not an external api.
// Set on startup in asm_{386,amd64}.s
internal static uint32 processorVersionInfo;
internal static bool isIntel;

// set by cmd/link on arm systems
// accessed using linkname by internal/runtime/atomic.
//
// goarm should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/creativeprojects/go-selfupdate
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname goarm
public static uint8 goarm;
public static uint8 goarmsoftfp;

// Set by the linker so the runtime can determine the buildmode.
internal static bool islibrary; // -buildmode=c-shared
internal static bool isarchive; // -buildmode=c-archive

// Must agree with internal/buildcfg.FramePointerEnabled.
internal const bool framepointer_enabled = /* GOARCH == "amd64" || GOARCH == "arm64" */ true;

// getcallerfp returns the frame pointer of the caller of the caller
// of this function.
//
//go:nosplit
//go:noinline
internal static partial uintptr getcallerfp() {
    var fp = getfp(); // This frame's FP.
    if (fp != 0) {
        fp = ~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)fp); // The caller's FP.
        fp = ~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)fp); // The caller's caller's FP.
    }
    return fp;
}

} // end runtime_package
