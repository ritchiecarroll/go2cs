// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
// Export guts for testing.
global using TimeTimer = global::go.runtime_package.timeTimer;
global using CPUStats = global::go.runtime_package.cpuStats;
global using G = global::go.runtime_package.g;
global using Sudog = global::go.runtime_package.sudog;
global using XRegPerG = global::go.runtime_package.xRegPerG;
global using Mutex = global::go.runtime_package.mutex;

namespace go;

using abi = @internal.abi_package;
using goarch = @internal.goarch_package;
using goos = @internal.goos_package;
using atomic = @internal.runtime.atomic_package;
using gc = @internal.runtime.gc_package;
using sys = @internal.runtime.sys_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;
using static global::go.runtime_package;
using ꓸꓸꓸAddrRange = variadic<runtime_internal_test_package.AddrRange>;
using ꓸꓸꓸunsafeꓸPointer = variadic<unsafe_package.Pointer>;

partial class runtime_internal_test_package {

public static readonly ж<Func<uint64, uint64, uint64>> ᏑFadd64 = new StaticBox<Func<uint64, uint64, uint64>>(fadd64);
public static ref Func<uint64, uint64, uint64> Fadd64 => ref ((StaticBox<Func<uint64, uint64, uint64>>)ᏑFadd64).ValueSlot;
public static readonly ж<Func<uint64, uint64, uint64>> ᏑFsub64 = new StaticBox<Func<uint64, uint64, uint64>>(fsub64);
public static ref Func<uint64, uint64, uint64> Fsub64 => ref ((StaticBox<Func<uint64, uint64, uint64>>)ᏑFsub64).ValueSlot;
public static readonly ж<Func<uint64, uint64, uint64>> ᏑFmul64 = new StaticBox<Func<uint64, uint64, uint64>>(fmul64);
public static ref Func<uint64, uint64, uint64> Fmul64 => ref ((StaticBox<Func<uint64, uint64, uint64>>)ᏑFmul64).ValueSlot;
public static readonly ж<Func<uint64, uint64, uint64>> ᏑFdiv64 = new StaticBox<Func<uint64, uint64, uint64>>(fdiv64);
public static ref Func<uint64, uint64, uint64> Fdiv64 => ref ((StaticBox<Func<uint64, uint64, uint64>>)ᏑFdiv64).ValueSlot;
public static readonly ж<Func<uint64, uint32>> ᏑF64to32 = new StaticBox<Func<uint64, uint32>>(f64to32);
public static ref Func<uint64, uint32> F64to32 => ref ((StaticBox<Func<uint64, uint32>>)ᏑF64to32).ValueSlot;
public static readonly ж<Func<uint32, uint64>> ᏑF32to64 = new StaticBox<Func<uint32, uint64>>(f32to64);
public static ref Func<uint32, uint64> F32to64 => ref ((StaticBox<Func<uint32, uint64>>)ᏑF32to64).ValueSlot;
public static readonly ж<Func<uint64, uint64, (int32, bool)>> ᏑFcmp64 = new StaticBox<Func<uint64, uint64, (int32, bool)>>(fcmp64);
public static ref Func<uint64, uint64, (int32, bool)> Fcmp64 => ref ((StaticBox<Func<uint64, uint64, (int32, bool)>>)ᏑFcmp64).ValueSlot;
public static readonly ж<Func<int64, uint64>> ᏑFintto64 = new StaticBox<Func<int64, uint64>>(fintto64);
public static ref Func<int64, uint64> Fintto64 => ref ((StaticBox<Func<int64, uint64>>)ᏑFintto64).ValueSlot;
public static readonly ж<Func<uint64, (int64, bool)>> ᏑF64toint = new StaticBox<Func<uint64, (int64, bool)>>(f64toint);
public static ref Func<uint64, (int64, bool)> F64toint => ref ((StaticBox<Func<uint64, (int64, bool)>>)ᏑF64toint).ValueSlot;

public static readonly ж<Action> ᏑEntersyscall = new StaticBox<Action>(default(Action));
public static ref Action Entersyscall => ref ((StaticBox<Action>)ᏑEntersyscall).ValueSlot;
internal static void initᴛEntersyscall() { Entersyscall = entersyscall; }
public static readonly ж<Action> ᏑExitsyscall = new StaticBox<Action>(default(Action));
public static ref Action Exitsyscall => ref ((StaticBox<Action>)ᏑExitsyscall).ValueSlot;
internal static void initᴛExitsyscall() { Exitsyscall = exitsyscall; }
public static readonly ж<Func<bool>> ᏑLockedOSThread = new StaticBox<Func<bool>>(lockedOSThread);
public static ref Func<bool> LockedOSThread => ref ((StaticBox<Func<bool>>)ᏑLockedOSThread).ValueSlot;
public static readonly ж<Func<ж<uintptr>, uintptr, uintptr>> ᏑXadduintptr = new StaticBox<Func<ж<uintptr>, uintptr, uintptr>>(atomic.Xadduintptr);
public static ref Func<ж<uintptr>, uintptr, uintptr> Xadduintptr => ref ((StaticBox<Func<ж<uintptr>, uintptr, uintptr>>)ᏑXadduintptr).ValueSlot;

public static ж<bool> ReadRandomFailed;
internal static void initᴛReadRandomFailed() { ReadRandomFailed = ᏑreadRandomFailed; }

public static readonly ж<Func<float64, float64>> ᏑFastlog2 = new StaticBox<Func<float64, float64>>(default(Func<float64, float64>));
public static ref Func<float64, float64> Fastlog2 => ref ((StaticBox<Func<float64, float64>>)ᏑFastlog2).ValueSlot;
internal static void initᴛFastlog2() { Fastlog2 = fastlog2; }

public static readonly ж<Func<@string, (int64, bool)>> ᏑParseByteCount = new StaticBox<Func<@string, (int64, bool)>>(parseByteCount);
public static ref Func<@string, (int64, bool)> ParseByteCount => ref ((StaticBox<Func<@string, (int64, bool)>>)ᏑParseByteCount).ValueSlot;

public static readonly ж<Func<int64>> ᏑNanotime = new StaticBox<Func<int64>>(nanotime);
public static ref Func<int64> Nanotime => ref ((StaticBox<Func<int64>>)ᏑNanotime).ValueSlot;
public static readonly ж<Func<int64>> ᏑCputicks = new StaticBox<Func<int64>>(cputicks);
public static ref Func<int64> Cputicks => ref ((StaticBox<Func<int64>>)ᏑCputicks).ValueSlot;
public static readonly ж<Func<int64>> ᏑCyclesPerSecond = new StaticBox<Func<int64>>(default(Func<int64>));
public static ref Func<int64> CyclesPerSecond => ref ((StaticBox<Func<int64>>)ᏑCyclesPerSecond).ValueSlot;
internal static void initᴛCyclesPerSecond() { CyclesPerSecond = pprof_cyclesPerSecond; }
public static readonly ж<Action> ᏑNetpollBreak = new StaticBox<Action>(default(Action));
public static ref Action NetpollBreak => ref ((StaticBox<Action>)ᏑNetpollBreak).ValueSlot;
internal static void initᴛNetpollBreak() { NetpollBreak = netpollBreak; }
public static readonly ж<Action<uint32>> ᏑUsleep = new StaticBox<Action<uint32>>(default(Action<uint32>));
public static ref Action<uint32> Usleep => ref ((StaticBox<Action<uint32>>)ᏑUsleep).ValueSlot;
internal static void initᴛUsleep() { Usleep = usleep; }

public static readonly ж<uintptr> ᏑPhysPageSize = new StaticBox<uintptr>(default(uintptr));
public static ref uintptr PhysPageSize => ref ((StaticBox<uintptr>)ᏑPhysPageSize).ValueSlot;
internal static void initᴛPhysPageSize() { PhysPageSize = physPageSize; }
public static readonly ж<uintptr> ᏑPhysHugePageSize = new StaticBox<uintptr>(default(uintptr));
public static ref uintptr PhysHugePageSize => ref ((StaticBox<uintptr>)ᏑPhysHugePageSize).ValueSlot;
internal static void initᴛPhysHugePageSize() { PhysHugePageSize = physHugePageSize; }

public static readonly ж<Action> ᏑNetpollGenericInit = new StaticBox<Action>(default(Action));
public static ref Action NetpollGenericInit => ref ((StaticBox<Action>)ᏑNetpollGenericInit).ValueSlot;
internal static void initᴛNetpollGenericInit() { NetpollGenericInit = netpollGenericInit; }

public static readonly ж<Action<@unsafe.Pointer, @unsafe.Pointer, uintptr>> ᏑMemmove = new StaticBox<Action<@unsafe.Pointer, @unsafe.Pointer, uintptr>>(memmove);
public static ref Action<@unsafe.Pointer, @unsafe.Pointer, uintptr> Memmove => ref ((StaticBox<Action<@unsafe.Pointer, @unsafe.Pointer, uintptr>>)ᏑMemmove).ValueSlot;
public static readonly ж<Action<@unsafe.Pointer, uintptr>> ᏑMemclrNoHeapPointers = new StaticBox<Action<@unsafe.Pointer, uintptr>>(memclrNoHeapPointers);
public static ref Action<@unsafe.Pointer, uintptr> MemclrNoHeapPointers => ref ((StaticBox<Action<@unsafe.Pointer, uintptr>>)ᏑMemclrNoHeapPointers).ValueSlot;

public static readonly ж<Action<any, any>> ᏑCgoCheckPointer = new StaticBox<Action<any, any>>(default(Action<any, any>));
public static ref Action<any, any> CgoCheckPointer => ref ((StaticBox<Action<any, any>>)ᏑCgoCheckPointer).ValueSlot;
internal static void initᴛCgoCheckPointer() { CgoCheckPointer = cgoCheckPointer; }

public const bool CrashStackImplemented = /* crashStackImplemented */ false;

public static UntypedInt TracebackInnerFrames => /* tracebackInnerFrames */ 50;
public static UntypedInt TracebackOuterFrames => /* tracebackOuterFrames */ 50;

internal static readonly ж<slice<slice<global::go.runtime_package.lockRank>>> ᏑLockPartialOrder = new StaticBox<slice<slice<global::go.runtime_package.lockRank>>>(default(slice<slice<global::go.runtime_package.lockRank>>));
internal static ref slice<slice<global::go.runtime_package.lockRank>> LockPartialOrder => ref ((StaticBox<slice<slice<global::go.runtime_package.lockRank>>>)ᏑLockPartialOrder).ValueSlot;
internal static void initᴛLockPartialOrder() { LockPartialOrder = lockPartialOrder; }

public partial struct LockRank /*num:nint*/;

internal static @string String⁔(/*this*/ LockRank l) {
    return ((global::go.runtime_package.lockRank)(nint)l).String();
}

public const bool PreemptMSupported = /* preemptMSupported */ true;

public partial struct LFNode {
    public uint64 Next;
    public uintptr Pushcnt;
}

public static void LFStackPush(ж<uint64> head, ж<LFNode> node) {
    (head.Reinterpret<uint64, global::go.runtime_package.lfstack>()).push(node.Reinterpret<LFNode, global::go.runtime_package.lfnode>());
}

public static ж<LFNode> LFStackPop(ж<uint64> head) {
    return @unsafe.Pointer.To<LFNode>((head.Reinterpret<uint64, global::go.runtime_package.lfstack>()).pop());
}
public static void LFNodeValidate(ж<LFNode> node) {
    lfnodeValidate(node.Reinterpret<LFNode, global::go.runtime_package.lfnode>());
}

public static void Netpoll(int64 delta) {
    systemstack([GoFunc("Netpoll.func1")] () => {
        netpoll(delta);
    });
}

public static slice<byte> /*ret*/ PointerMask(any x) {
    slice<byte> ret = default;

    systemstack([GoFunc("PointerMask.func1")] () => {
        ret = pointerMask(x);
    });
    return ret;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string runqIsNotEmptyInitiallyˢ => ref runqIsNotEmptyInitiallyˢᵇ;
private static readonly @string runqIsNotEmptyInitiallyˢᵇ = "runq is not empty initially"u8;
internal static ref readonly @string badElementˢ => ref badElementˢᵇ;
private static readonly @string badElementˢᵇ = "bad element"u8;
internal static ref readonly @string runqIsNotEmptyAfterwardsˢ => ref runqIsNotEmptyAfterwardsˢᵇ;
private static readonly @string runqIsNotEmptyAfterwardsˢᵇ = "runq is not empty afterwards"u8;

public static void RunSchedLocalQueueTest() {
    var pp = @new<global::go.runtime_package.p>();
    var gs = new slice<global::go.runtime_package.g>(/* len(pp.runq) */ 256, () => new());
    Escape(gs); // Ensure gs doesn't move, since we use guintptrs
    for (nint i = 0; i < /* len(pp.runq) */ 256; i++) {
        {
            var (g, _) = runqget(pp); if (g != nil) {
                @throw(runqIsNotEmptyInitiallyˢ);
            }
        }
        for (nint j = 0; j < i; j++) {
            runqput(pp, Ꮡ(gs, i), false);
        }
        for (nint j = 0; j < i; j++) {
            var (g, _) = runqget(pp); if (g != Ꮡ(gs, i)) {
                print((@string)"bad element at iter ", i, (@string)"/", j, (@string)"\n");
                @throw(badElementˢ);
            }
        }
        {
            var (g, _) = runqget(pp); if (g != nil) {
                @throw(runqIsNotEmptyAfterwardsˢ);
            }
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string badStealˢ => ref badStealˢᵇ;
private static readonly @string badStealˢᵇ = "bad steal"u8;

public static void RunSchedLocalQueueStealTest() {
    var p1 = @new<global::go.runtime_package.p>();
    var p2 = @new<global::go.runtime_package.p>();
    var gs = new slice<global::go.runtime_package.g>(/* len(p1.runq) */ 256, () => new());
    Escape(gs); // Ensure gs doesn't move, since we use guintptrs
    for (nint i = 0; i < /* len(p1.runq) */ 256; i++) {
        for (nint j = 0; j < i; j++) {
            gs[j].sig = 0;
            runqput(p1, Ꮡ(gs, j), false);
        }
        var gp = runqsteal(p2, p1, true);
        nint s = 0;
        if (gp != nil) {
            s++;
            gp.Value.sig++;
        }
        for (;;) {
            (gp, _) = runqget(p2);
            if (gp == nil) {
                break;
            }
            s++;
            gp.Value.sig++;
        }
        for (;;) {
            (gp, _) = runqget(p1);
            if (gp == nil) {
                break;
            }
            gp.Value.sig++;
        }
        for (nint j = 0; j < i; j++) {
            if (gs[j].sig != 1) {
                print((@string)"bad element ", j, (@string)"(", gs[j].sig, (@string)") at iter ", i, (@string)"\n");
                @throw(badElementˢ);
            }
        }
        if (s != i / 2 && s != i / 2 + 1) {
            print((@string)"bad steal ", s, (@string)", want ", i / 2, (@string)" or ", i / 2 + 1, (@string)", iter ", i, (@string)"\n");
            @throw(badStealˢ);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string queueIsEmptyˢ => ref queueIsEmptyˢᵇ;
private static readonly @string queueIsEmptyˢᵇ = "queue is empty"u8;

public static partial void RunSchedLocalQueueEmptyTest(nint iters) {
    // Test that runq is not spuriously reported as empty.
    // Runq emptiness affects scheduling decisions and spurious emptiness
    // can lead to underutilization (both runnable Gs and idle Ps coexist
    // for arbitrary long time).
    var done = new channel<bool>(1);
    var p = @new<global::go.runtime_package.p>();
    var gs = new slice<global::go.runtime_package.g>(2, () => new());
    Escape(gs); // Ensure gs doesn't move, since we use guintptrs
    var ready = @new<uint32>();
    for (nint i = 0; i < iters; i++) {
        ready.Value = 0;
        var next0 = (i & 1) == 0;
        var next1 = (i & 2) == 0;
        runqput(p, Ꮡ(gs, 0), next0);
        var doneʗ1 = done;
        var pʗ1 = p;
        var readyʗ1 = ready;
        goǃ([GoFunc("RunSchedLocalQueueEmptyTest.func1")] () => {
            for (atomic.Xadd(readyʗ1, 1); atomic.Load(readyʗ1) != 2; ) {
            }
            if (runqempty(pʗ1)) {
                println((@string)"next:", next0, next1);
                @throw(queueIsEmptyˢ);
            }
            doneʗ1.ᐸꟷ(true);
        });
        for (atomic.Xadd(ready, 1); atomic.Load(ready) != 2; ) {
        }
        runqput(p, Ꮡ(gs, 1), next1);
        runqget(p);
        ᐸꟷ(done);
        runqget(p);
    }
}

public static readonly ж<Func<@string, uintptr, uintptr>> ᏑStringHash = new StaticBox<Func<@string, uintptr, uintptr>>(stringHash);
public static ref Func<@string, uintptr, uintptr> StringHash => ref ((StaticBox<Func<@string, uintptr, uintptr>>)ᏑStringHash).ValueSlot;
public static readonly ж<Func<slice<byte>, uintptr, uintptr>> ᏑBytesHash = new StaticBox<Func<slice<byte>, uintptr, uintptr>>(bytesHash);
public static ref Func<slice<byte>, uintptr, uintptr> BytesHash => ref ((StaticBox<Func<slice<byte>, uintptr, uintptr>>)ᏑBytesHash).ValueSlot;
public static readonly ж<Func<uint32, uintptr, uintptr>> ᏑInt32Hash = new StaticBox<Func<uint32, uintptr, uintptr>>(int32Hash);
public static ref Func<uint32, uintptr, uintptr> Int32Hash => ref ((StaticBox<Func<uint32, uintptr, uintptr>>)ᏑInt32Hash).ValueSlot;
public static readonly ж<Func<uint64, uintptr, uintptr>> ᏑInt64Hash = new StaticBox<Func<uint64, uintptr, uintptr>>(int64Hash);
public static ref Func<uint64, uintptr, uintptr> Int64Hash => ref ((StaticBox<Func<uint64, uintptr, uintptr>>)ᏑInt64Hash).ValueSlot;
public static readonly ж<Func<@unsafe.Pointer, uintptr, uintptr, uintptr>> ᏑMemHash = new StaticBox<Func<@unsafe.Pointer, uintptr, uintptr, uintptr>>(memhash);
public static ref Func<@unsafe.Pointer, uintptr, uintptr, uintptr> MemHash => ref ((StaticBox<Func<@unsafe.Pointer, uintptr, uintptr, uintptr>>)ᏑMemHash).ValueSlot;
public static readonly ж<Func<@unsafe.Pointer, uintptr, uintptr>> ᏑMemHash32 = new StaticBox<Func<@unsafe.Pointer, uintptr, uintptr>>(memhash32);
public static ref Func<@unsafe.Pointer, uintptr, uintptr> MemHash32 => ref ((StaticBox<Func<@unsafe.Pointer, uintptr, uintptr>>)ᏑMemHash32).ValueSlot;
public static readonly ж<Func<@unsafe.Pointer, uintptr, uintptr>> ᏑMemHash64 = new StaticBox<Func<@unsafe.Pointer, uintptr, uintptr>>(memhash64);
public static ref Func<@unsafe.Pointer, uintptr, uintptr> MemHash64 => ref ((StaticBox<Func<@unsafe.Pointer, uintptr, uintptr>>)ᏑMemHash64).ValueSlot;
public static readonly ж<Func<any, uintptr, uintptr>> ᏑEfaceHash = new StaticBox<Func<any, uintptr, uintptr>>(default(Func<any, uintptr, uintptr>));
public static ref Func<any, uintptr, uintptr> EfaceHash => ref ((StaticBox<Func<any, uintptr, uintptr>>)ᏑEfaceHash).ValueSlot;
internal static void initᴛEfaceHash() { EfaceHash = efaceHash; }
internal static readonly ж<Func<ifaceHash_i, uintptr, uintptr>> ᏑIfaceHash = new StaticBox<Func<ifaceHash_i, uintptr, uintptr>>(default(Func<ifaceHash_i, uintptr, uintptr>));
internal static ref Func<ifaceHash_i, uintptr, uintptr> IfaceHash => ref ((StaticBox<Func<ifaceHash_i, uintptr, uintptr>>)ᏑIfaceHash).ValueSlot;
internal static void initᴛIfaceHash() { IfaceHash = ifaceHash; }

public static ж<bool> UseAeshash;
internal static void initᴛUseAeshash() { UseAeshash = ᏑuseAeshash; }

public static void MemclrBytes(slice<byte> bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var s = Ꮡb.Reinterpret<slice<byte>, global::go.runtime_package.Δslice>();
    memclrNoHeapPointers(s.Δarray, (uintptr)s.len);
}

public const float32 HashLoad = /* hashLoad */ 0.875f;

// entry point for testing
public static @string /*s*/ GostringW(slice<uint16> w) {
    @string s = default;

    var wʗ1 = w;
    systemstack([GoFunc("GostringW.func1")] () => {
        s = gostringw(Ꮡ(wʗ1, 0));
    });
    return s;
}

public static readonly ж<Func<ж<byte>, int32, int32, int32>> ᏑOpen = new StaticBox<Func<ж<byte>, int32, int32, int32>>(default(Func<ж<byte>, int32, int32, int32>));
public static ref Func<ж<byte>, int32, int32, int32> Open => ref ((StaticBox<Func<ж<byte>, int32, int32, int32>>)ᏑOpen).ValueSlot;
internal static void initᴛOpen() { Open = (ж<byte> ᴛ0, int32 ᴛ1, int32 ᴛ2) => open(ref ᴛ0.DerefOrNull(), ᴛ1, ᴛ2); }
public static readonly ж<Func<int32, int32>> ᏑClose = new StaticBox<Func<int32, int32>>(default(Func<int32, int32>));
public static ref Func<int32, int32> Close => ref ((StaticBox<Func<int32, int32>>)ᏑClose).ValueSlot;
internal static void initᴛClose() { Close = closefd; }
public static readonly ж<Func<int32, @unsafe.Pointer, int32, int32>> ᏑRead = new StaticBox<Func<int32, @unsafe.Pointer, int32, int32>>(default(Func<int32, @unsafe.Pointer, int32, int32>));
public static ref Func<int32, @unsafe.Pointer, int32, int32> Read => ref ((StaticBox<Func<int32, @unsafe.Pointer, int32, int32>>)ᏑRead).ValueSlot;
internal static void initᴛRead() { Read = read; }
public static readonly ж<Func<uintptr, @unsafe.Pointer, int32, int32>> ᏑWrite = new StaticBox<Func<uintptr, @unsafe.Pointer, int32, int32>>(default(Func<uintptr, @unsafe.Pointer, int32, int32>));
public static ref Func<uintptr, @unsafe.Pointer, int32, int32> Write => ref ((StaticBox<Func<uintptr, @unsafe.Pointer, int32, int32>>)ᏑWrite).ValueSlot;
internal static void initᴛWrite() { Write = write; }

public static slice<@string> Envs() { return envs; }
public static void SetEnvs(slice<@string> e) { envs = e; }

public static UntypedInt PtrSize => /* goarch.PtrSize */ 8;

public static uintptr ClobberdeadPtr => /* clobberdeadPtr */ unchecked((uintptr)16045725885737590445);

public static bool Clobberfree() {
    return runtime_package.debug.clobberfree != 0;
}

public static ж<int64> ForceGCPeriod;
internal static void initᴛForceGCPeriod() { ForceGCPeriod = Ꮡforcegcperiod; }

// SetTracebackEnv is like runtime/debug.SetTraceback, but it raises
// the "environment" traceback level, so later calls to
// debug.SetTraceback (e.g., from testing timeouts) can't lower it.
public static void SetTracebackEnv(@string level) {
    setTraceback(level);
    traceback_env = traceback_cache;
}

public static readonly ж<Func<@unsafe.Pointer, uint32>> ᏑReadUnaligned32 = new StaticBox<Func<@unsafe.Pointer, uint32>>(readUnaligned32);
public static ref Func<@unsafe.Pointer, uint32> ReadUnaligned32 => ref ((StaticBox<Func<@unsafe.Pointer, uint32>>)ᏑReadUnaligned32).ValueSlot;
public static readonly ж<Func<@unsafe.Pointer, uint64>> ᏑReadUnaligned64 = new StaticBox<Func<@unsafe.Pointer, uint64>>(readUnaligned64);
public static ref Func<@unsafe.Pointer, uint64> ReadUnaligned64 => ref ((StaticBox<Func<@unsafe.Pointer, uint64>>)ᏑReadUnaligned64).ValueSlot;

public static (uintptr pagesInUse, uintptr counted) CountPagesInUse() {
    uintptr pagesInUse = default;
    uintptr counted = default;

    var stw = stopTheWorld(stwForTestCountPagesInUse);

    pagesInUse = Ꮡmheap_.ᏑpagesInUse.Load();

    foreach (var (_, s) in range(mheap_.allspans)) {
        if (s.Ꮡstate.get() == mSpanInUse) {
            counted += s.npages;
        }
    }

    startTheWorld(stw);

    return (pagesInUse, counted);
}

public static uint32 Fastrand() { return (uint32)rand(); }
public static uint64 Fastrand64() { return rand(); }
public static uint32 Fastrandn(uint32 n) { return randn(n); }

public partial struct ProfBuf /*global::go.runtime_package.profBuf*/;

public static ж<ProfBuf> NewProfBuf(nint hdrsize, nint bufwords, nint tags) {
    return newProfBuf(hdrsize, bufwords, tags).Reinterpret<global::go.runtime_package.profBuf, ProfBuf>();
}

internal static void Write⁔(/*this*/ ж<ProfBuf> Ꮡp, ж<@unsafe.Pointer> tag, int64 now, slice<uint64> hdr, slice<uintptr> stk) {
    (Ꮡp.Reinterpret<ProfBuf, global::go.runtime_package.profBuf>()).write(tag, now, hdr, stk);
}

internal static global::go.runtime_package.profBufReadMode ProfBufBlocking => /* profBufBlocking */ 0;
internal static global::go.runtime_package.profBufReadMode ProfBufNonBlocking => /* profBufNonBlocking */ 1;

internal static (slice<uint64>, slice<@unsafe.Pointer>, bool) Read⁔(/*this*/ ж<ProfBuf> Ꮡp, global::go.runtime_package.profBufReadMode mode) {
    return (Ꮡp.Reinterpret<ProfBuf, global::go.runtime_package.profBuf>()).read(mode);
}

internal static void Close⁔(/*this*/ ж<ProfBuf> Ꮡp) {
    (Ꮡp.Reinterpret<ProfBuf, global::go.runtime_package.profBuf>()).close();
}

internal static CPUStats ReadCPUStats() {
    return work.cpuStats;
}

public static void ReadMetricsSlow(ж<global::go.runtime_package.MemStats> memStats, @unsafe.Pointer samplesp, nint len, nint cap) {
    var stw = stopTheWorld(stwForTestReadMetricsSlow);

    // Initialize the metrics beforehand because this could
    // allocate and skew the stats.
    metricsLock();
    initMetrics();

    systemstack([GoFunc("ReadMetricsSlow.func1")] () => {
        // Donate the racectx to g0. readMetricsLocked calls into the race detector
        // via map access.
        getg().Value.racectx = getg().Value.m.Value.curg.Value.racectx;

        // Read the metrics once before in case it allocates and skews the metrics.
        // readMetricsLocked is designed to only allocate the first time it is called
        // with a given slice of samples. In effect, this extra read tests that this
        // remains true, since otherwise the second readMetricsLocked below could
        // allocate before it returns.
        readMetricsLocked(samplesp, len, cap);

        // Read memstats first. It's going to flush
        // the mcaches which readMetrics does not do, so
        // going the other way around may result in
        // inconsistent statistics.
        readmemstats_m(ref (memStats).DerefOrNull());

        // Read metrics again. We need to be sure we're on the
        // system stack with readmemstats_m so that we don't call into
        // the stack allocator and adjust metrics between there and here.
        readMetricsLocked(samplesp, len, cap);

        // Undo the donation.
        getg().Value.racectx = 0;
    });
    metricsUnlock();

    startTheWorld(stw);
}

public static ж<bool> DoubleCheckReadMemStats;
internal static void initᴛDoubleCheckReadMemStats() { DoubleCheckReadMemStats = ᏑdoubleCheckReadMemStats; }

internal partial struct ReadMemStatsSlow_bySize /*dyn*/ {
    public uint64 Mallocs, Frees;
}

// ReadMemStatsSlow returns both the runtime-computed MemStats and
// MemStats accumulated by scanning the heap.
public static (global::go.runtime_package.MemStats @base, global::go.runtime_package.MemStats slow) ReadMemStatsSlow() {
    ref var @base = ref heap(new global::go.runtime_package.MemStats(), out var Ꮡbase);
    global::go.runtime_package.MemStats slow = new();

    var stw = stopTheWorld(stwForTestReadMemStatsSlow);

    // Run on the system stack to avoid stack growth allocation.
    systemstack([GoFunc("ReadMemStatsSlow.func1")] () => {
        // Make sure stats don't change.
        getg().Value.m.Value.mallocing++;

        readmemstats_m(ref (Ꮡbase).DerefOrNull());

        // Initialize slow from base and zero the fields we're
        // recomputing.
        slow.AssignFrom(Ꮡbase.Value);
        slow.Alloc = 0;
        slow.TotalAlloc = 0;
        slow.Mallocs = 0;
        slow.Frees = 0;
        slow.HeapReleased = 0;
        array<ReadMemStatsSlow_bySize> bySize = new(68); /* gc.NumSizeClasses */

        // Add up current allocations in spans.
        foreach (var (_, s) in range(mheap_.allspans)) {
            if (s.Ꮡstate.get() != mSpanInUse) {
                continue;
            }
            if (s.isUnusedUserArenaChunk()) {
                continue;
            }
            var sizeclass = s.spanclass.sizeclass(); if (sizeclass == 0) {
                slow.Mallocs++;
                slow.Alloc += (uint64)s.elemsize;
            } else {
                slow.Mallocs += (uint64)s.allocCount;
                slow.Alloc += (uint64)s.allocCount * (uint64)s.elemsize;
                bySize[sizeclass].Mallocs += (uint64)s.allocCount;
            }
        }

        // Add in frees by just reading the stats for those directly.
        ref var m = ref heap(new global::go.runtime_package.heapStatsDelta(), out var Ꮡm);
        Ꮡmemstats.ᏑheapStats.unsafeRead(Ꮡm);

        // Collect per-sizeclass free stats.
        uint64 smallFree = default;
        for (nint i = 0; i < gc.NumSizeClasses; i++) {
            slow.Frees += m.smallFreeCount[i];
            bySize[i].Frees += m.smallFreeCount[i];
            bySize[i].Mallocs += m.smallFreeCount[i];
            smallFree += m.smallFreeCount[i] * (uint64)gc.SizeClassToSize[i];
        }
        slow.Frees += m.tinyAllocCount + m.largeFreeCount;
        slow.Mallocs += slow.Frees;

        slow.TotalAlloc = slow.Alloc + m.largeFree + smallFree;

        foreach (var i in range(len(slow.BySize))) {
            slow.BySize[i].Mallocs = bySize[i].Mallocs;
            slow.BySize[i].Frees = bySize[i].Frees;
        }

        for (global::go.runtime_package.chunkIdx i = mheap_.pages.start; i < mheap_.pages.end; i++) {
            var chunk = Ꮡmheap_.Ꮡpages.tryChunkOf(i);
            if (chunk == nil) {
                continue;
            }
            nuint pg = chunk.Ꮡscavenged.popcntRange(0, pallocChunkPages);
            slow.HeapReleased += (uint64)pg * (uint64)pageSize;
        }
        foreach (var (_, p) in range(allp)) {
            // Only count scav bits for pages in the cache
            nint pg = sys.OnesCount64((~p).pcache.cache & (~p).pcache.scav);
            slow.HeapReleased += (uint64)pg * (uint64)pageSize;
        }

        getg().Value.m.Value.mallocing--;
    });

    startTheWorld(stw);
    return (@base.ΔClone(), slow.ΔClone());
}

// ShrinkStackAndVerifyFramePointers attempts to shrink the stack of the current goroutine
// and verifies that unwinding the new stack doesn't crash, even if the old
// stack has been freed or reused (simulated via poisoning).
public static void ShrinkStackAndVerifyFramePointers() { GoFrame ᒐ = default; try {
    nint before = stackPoisonCopy;
    defer([GoFunc("ShrinkStackAndVerifyFramePointers.func1")] () => {
        stackPoisonCopy = before;
    }, ref ᒐ);
    stackPoisonCopy = 1;

    var gp = getg();
    var gpʗ1 = gp;
    systemstack([GoFunc("ShrinkStackAndVerifyFramePointers.func2")] () => {
        shrinkstack(gpʗ1);
    });
    // If our new stack contains frame pointers into the old stack, this will
    // crash because the old stack has been poisoned.
    FPCallers(new slice<uintptr>(1024));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public partial struct StackPoisonCopyRestore /*num:nint*/;

internal static void Restore⁔(/*this*/ StackPoisonCopyRestore s) { stackPoisonCopy = (nint)s; }

public static StackPoisonCopyRestore StackPoisonCopy() {
    nint before = stackPoisonCopy;
    stackPoisonCopy = 1;
    return (StackPoisonCopyRestore)before;
}

// BlockOnSystemStack switches to the system stack, prints "x\n" to
// stderr, and blocks in a stack containing
// "runtime.blockOnSystemStackInternal".
public static void BlockOnSystemStack() {
    systemstack(blockOnSystemStackInternal);
}

internal static void blockOnSystemStackInternal() {
    print((@string)"x\n");
    @lock(Ꮡdeadlock);
    @lock(Ꮡdeadlock);
}

public partial struct RWMutex {
    internal global::go.runtime_package.rwmutex rw;
}

internal static void Init⁔(/*this*/ ж<RWMutex> Ꮡrw) {
    Ꮡrw.Ꮡrw.init(lockRankTestR, lockRankTestRInternal, lockRankTestW);
}

internal static void RLock⁔(/*this*/ ж<RWMutex> Ꮡrw) {
    Ꮡrw.Ꮡrw.rlock();
}

internal static void RUnlock⁔(/*this*/ ж<RWMutex> Ꮡrw) {
    Ꮡrw.Ꮡrw.runlock();
}

internal static void Lock⁔(/*this*/ ж<RWMutex> Ꮡrw) {
    Ꮡrw.Ꮡrw.@lock();
}

internal static void Unlock⁔(/*this*/ ж<RWMutex> Ꮡrw) {
    Ꮡrw.Ꮡrw.unlock();
}

public static (uint32 external, uint32 @internal) LockOSCounts() {
    var gp = getg();
    if ((~(~gp).m).lockedExt + (~(~gp).m).lockedInt == 0) {
        if ((~gp).lockedm != 0) {
            throw panic("lockedm on non-locked goroutine");
        }
    } else {
        if ((~gp).lockedm == 0) {
            throw panic("nil lockedm on locked goroutine");
        }
    }
    return ((~(~gp).m).lockedExt, (~(~gp).m).lockedInt);
}

// go2cs generated this placeholder — func TracebackSystemstack is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func KeepNArenaHints is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// MapNextArenaHint reserves a page at the next arena growth hint,
// preventing the arena from growing there, and returns the range of
// addresses that are no longer viable.
//
// This may fail to reserve memory. If it fails, it still returns the
// address range it attempted to reserve.
public static (uintptr start, uintptr end, bool ok) MapNextArenaHint() {
    uintptr start = default;
    uintptr end = default;
    bool ok = default;

    var hint = mheap_.arenaHints;
    var addr = hint.addr;
    if (hint.down) {
        (start, end) = (addr - (uintptr)heapArenaBytes, addr);
        addr -= physPageSize;
    } else {
        (start, end) = (addr, addr + (uintptr)heapArenaBytes);
    }
    @unsafe.Pointer got = sysReserve((@unsafe.Pointer)addr, physPageSize, ""u8);
    ok = (addr == (uintptr)got);
    if (!ok) {
        // We were unable to get the requested reservation.
        // Release what we did get and fail.
        sysUnreserve(got, physPageSize);
    }
    return (start, end, ok);
}

public static (uintptr, bool) NextArenaHint() {
    if (mheap_.arenaHints == nil) {
        return (0, false);
    }
    return (mheap_.arenaHints.addr, true);
}

internal static ж<G> Getg() {
    return getg();
}

public static uint64 Goid() {
    return (~getg()).goid;
}

internal static bool GIsWaitingOnMutex(ж<G> Ꮡgp) {
    ref var gp = ref Ꮡgp.DerefOrNull();

    return readgstatus(Ꮡgp) == _Gwaiting && gp.waitreason.isMutexWait();
}

public static ж<bool> CasGStatusAlwaysTrack;
internal static void initᴛCasGStatusAlwaysTrack() { CasGStatusAlwaysTrack = ᏑcasgstatusAlwaysTrack; }

//go:noinline
public static partial byte PanicForTesting(slice<byte> b, nint i) {
    return unexportedPanicForTesting(b, i);
}

//go:noinline
internal static partial byte unexportedPanicForTesting(slice<byte> b, nint i) {
    return b[i];
}

// go2cs generated this placeholder — func G0StackOverflow is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

internal static void stackOverflow(ж<byte> x) {
    ref var buf = ref heap(new array<byte>(256), out var Ꮡbuf);
    stackOverflow(Ꮡbuf.at<byte>(0));
}

public static partial void RunGetgThreadSwitchTest() {
    // Test that getg works correctly with thread switch.
    // With gccgo, if we generate getg inlined, the backend
    // may cache the address of the TLS variable, which
    // will become invalid after a thread switch. This test
    // checks that the bad caching doesn't happen.

    var ch = new channel<nint>(0);
    goǃ([GoFunc("RunGetgThreadSwitchTest.func1")] (channel<nint> chΔ1) => {
        chΔ1.ᐸꟷ(5);
        LockOSThread();
    }, ch);

    var g1 = getg();

    // Block on a receive. This is likely to get us a thread
    // switch. If we yield to the sender goroutine, it will
    // lock the thread, forcing us to resume on a different
    // thread.
    ᐸꟷ(ch);

    var g2 = getg();
    if (g1 != g2) {
        throw panic("g1 != g2");
    }

    // Also test getg after some control flow, as the
    // backend is sensitive to control flow.
    var g3 = getg();
    if (g1 != g3) {
        throw panic("g1 != g3");
    }
}

// Expose freegc for testing.
public static void Freegc(@unsafe.Pointer p, uintptr size, bool noscan) {
    freegc(p, size, noscan);
}

// Expose gcAssistBytes for the current g for testing.
public static int64 AssistCredit() {
    var assistG = getg();
    if ((~(~assistG).m).curg != nil) {
        assistG = assistG.Value.m.Value.curg;
    }
    return (~assistG).gcAssistBytes;
}

// Expose gcBlackenEnabled for testing.
public static bool GcBlackenEnable() {
    // Note we do a non-atomic load here.
    // Some checks against gcBlackenEnabled (e.g., in mallocgc)
    // are currently done via non-atomic load for performance reasons,
    // but other checks are done via atomic load (e.g., in mgcmark.go),
    // so interpreting this value in a test may be subtle.
    return gcBlackenEnabled != 0;
}

public const bool SizeSpecializedMallocEnabled = /* sizeSpecializedMallocEnabled */ false;

public const bool RuntimeFreegcEnabled = /* runtimeFreegcEnabled */ false;

public static UntypedInt PageSize => /* pageSize */ 8192;
public static UntypedInt PallocChunkPages => /* pallocChunkPages */ 512;
public static UntypedInt PageAlloc64Bit => /* pageAlloc64Bit */ 1;
public static uintptr PallocSumBytes => /* pallocSumBytes */ 8;

// Expose pallocSum for testing.
public partial struct PallocSum /*num:uint64*/;

public static PallocSum PackPallocSum(nuint start, nuint max, nuint end) { return (PallocSum)(uint64)packPallocSum(start, max, end); }
internal static nuint Start⁔(/*this*/ PallocSum m) { return ((global::go.runtime_package.pallocSum)(uint64)m).start(); }
internal static nuint Max⁔(/*this*/ PallocSum m) { return ((global::go.runtime_package.pallocSum)(uint64)m).max(); }
internal static nuint End⁔(/*this*/ PallocSum m) { return ((global::go.runtime_package.pallocSum)(uint64)m).end(); }

// Expose pallocBits for testing.
public partial struct PallocBits /*global::go.runtime_package.pallocBits*/;

internal static (nuint, nuint) Find⁔(/*this*/ ж<PallocBits> Ꮡb, uintptr npages, nuint searchIdx) {
    return (Ꮡb.Reinterpret<PallocBits, global::go.runtime_package.pallocBits>()).find(npages, searchIdx);
}
internal static void AllocRange⁔(/*this*/ ж<PallocBits> Ꮡb, nuint i, nuint n) { (Ꮡb.Reinterpret<PallocBits, global::go.runtime_package.pallocBits>()).allocRange(i, n); }
internal static void Free⁔(/*this*/ ж<PallocBits> Ꮡb, nuint i, nuint n) { (Ꮡb.Reinterpret<PallocBits, global::go.runtime_package.pallocBits>()).free(i, n); }
internal static PallocSum Summarize⁔(/*this*/ ж<PallocBits> Ꮡb) { return (PallocSum)(uint64)(Ꮡb.Reinterpret<PallocBits, global::go.runtime_package.pallocBits>()).summarize(); }
internal static nuint PopcntRange⁔(/*this*/ ж<PallocBits> Ꮡb, nuint i, nuint n) { return (Ꮡb.Reinterpret<PallocBits, global::go.runtime_package.pageBits>()).popcntRange(i, n); }

// SummarizeSlow is a slow but more obviously correct implementation
// of (*pallocBits).summarize. Used for testing.
public static PallocSum SummarizeSlow(ж<PallocBits> b) {
    nuint start = default, most = default, end = default;

    const nuint N = /* uint(len(b)) * 64 */ 512;
    while (start < N && (b.Reinterpret<PallocBits, global::go.runtime_package.pageBits>()).get(start) == 0) {
        start++;
    }
    while (end < N && (b.Reinterpret<PallocBits, global::go.runtime_package.pageBits>()).get(N - end - 1) == 0) {
        end++;
    }
    nuint run = (nuint)0;
    for (nuint i = (nuint)0; i < N; i++) {
        if ((b.Reinterpret<PallocBits, global::go.runtime_package.pageBits>()).get(i) == 0) {
            run++;
        } else {
            run = 0;
        }
        most = max(most, run);
    }
    return PackPallocSum(start, most, end);
}

// Expose non-trivial helpers for testing.
public static nuint FindBitRange64(uint64 c, nuint n) { return findBitRange64(c, n); }

// Given two PallocBits, returns a set of bit ranges where
// they differ.
public static slice<BitRange> DiffPallocBits(ж<PallocBits> a, ж<PallocBits> b) {
    var ba = a.Reinterpret<PallocBits, global::go.runtime_package.pageBits>();
    var bb = b.Reinterpret<PallocBits, global::go.runtime_package.pageBits>();

    slice<BitRange> d = default;
    nuint @base = (nuint)0;
    nuint size = (nuint)0;
    for (nuint i = (nuint)0; i < (nuint)/* len(ba) */ 8 * 64; i++) {
        if (ba.get(i) != bb.get(i)) {
            if (size == 0) {
                @base = i;
            }
            size++;
        } else {
            if (size != 0) {
                d = append(d, new BitRange(@base, size));
            }
            size = 0;
        }
    }
    if (size != 0) {
        d = append(d, new BitRange(@base, size));
    }
    return d;
}

// StringifyPallocBits gets the bits in the bit range r from b,
// and returns a string containing the bits as ASCII 0 and 1
// characters.
public static @string StringifyPallocBits(ж<PallocBits> b, BitRange r) {
    @string str = ""u8;
    for (nuint j = r.I; j < r.I + r.N; j++) {
        if ((b.Reinterpret<PallocBits, global::go.runtime_package.pageBits>()).get(j) != 0) {
            str += "1"u8;
        } else {
            str += "0"u8;
        }
    }
    return str;
}

// Expose pallocData for testing.
public partial struct PallocData /*global::go.runtime_package.pallocData*/;

// Go method set entry for 'PallocData.allocAll()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void allocAll⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).allocAll();

// Go method set entry for 'PallocData.allocPages64()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void allocPages64⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint i, uint64 alloc) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).allocPages64(i, alloc);

// Go method set entry for 'PallocData.allocRange()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void allocRange⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint i, nuint n) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).allocRange(i, n);

// Go method set entry for 'PallocData.find()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static (nuint, nuint) find⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).find(npages, searchIdx);

// Go method set entry for 'PallocData.find1()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static nuint find1⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint searchIdx) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).find1(searchIdx);

// Go method set entry for 'PallocData.findLargeN()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static (nuint, nuint) findLargeN⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).findLargeN(npages, searchIdx);

// Go method set entry for 'PallocData.findSmallN()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static (nuint, nuint) findSmallN⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).findSmallN(npages, searchIdx);

// Go method set entry for 'PallocData.free()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void free⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint i, nuint n) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).free(i, n);

// Go method set entry for 'PallocData.free1()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void free1⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint i) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).free1(i);

// Go method set entry for 'PallocData.freeAll()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static void freeAll⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).freeAll();

// Go method set entry for 'PallocData.pages64()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static uint64 pages64⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ, nuint i) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).pages64(i);

// Go method set entry for 'PallocData.summarize()', which pallocData promotes from an embedded field; PallocData is defined over it.
internal static global::go.runtime_package.pallocSum summarize⁔(/*this*/ ж<PallocData> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<PallocData, global::go.runtime_package.pallocData>().of(global::go.runtime_package.pallocData.ᏑpallocBits).summarize();

internal static (nuint, nuint) FindScavengeCandidate⁔(/*this*/ ж<PallocData> Ꮡd, nuint searchIdx, uintptr min, uintptr max) {
    return (Ꮡd.Reinterpret<PallocData, global::go.runtime_package.pallocData>()).findScavengeCandidate(searchIdx, min, max);
}
internal static void AllocRange⁔(/*this*/ ж<PallocData> Ꮡd, nuint i, nuint n) { (Ꮡd.Reinterpret<PallocData, global::go.runtime_package.pallocData>()).allocRange(i, n); }
internal static void ScavengedSetRange⁔(/*this*/ ж<PallocData> Ꮡd, nuint i, nuint n) {
    (Ꮡd.Reinterpret<PallocData, global::go.runtime_package.pallocData>()).scavenged.setRange(i, n);
}
internal static ж<PallocBits> PallocBits⁔(/*this*/ ж<PallocData> Ꮡd) {
    return Ꮡd.Reinterpret<PallocData, global::go.runtime_package.pallocData>().ᏑpallocBits.Reinterpret<global::go.runtime_package.pallocBits, PallocBits>();
}
internal static ж<PallocBits> Scavenged⁔(/*this*/ ж<PallocData> Ꮡd) {
    return Ꮡd.Reinterpret<PallocData, global::go.runtime_package.pallocData>().Ꮡscavenged.Reinterpret<global::go.runtime_package.pageBits, PallocBits>();
}

// Expose fillAligned for testing.
public static uint64 FillAligned(uint64 x, nuint m) { return fillAligned(x, m); }

// Expose pageCache for testing.
public partial struct PageCache /*global::go.runtime_package.pageCache*/;

public static uintptr PageCachePages => /* pageCachePages */ 64;

public static PageCache NewPageCache(uintptr @base, uint64 cache, uint64 scav) {
    return new PageCache(new pageCache(@base: @base, cache: cache, scav: scav));
}
internal static bool Empty⁔(/*this*/ ж<PageCache> Ꮡc) { return (Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>()).empty(); }
internal static uintptr Base⁔(/*this*/ ж<PageCache> Ꮡc) { return (Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>()).@base; }
internal static uint64 Cache⁔(/*this*/ ж<PageCache> Ꮡc) { return (Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>()).cache; }
internal static uint64 Scav⁔(/*this*/ ж<PageCache> Ꮡc) { return (Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>()).scav; }
internal static (uintptr, uintptr) Alloc⁔(/*this*/ ж<PageCache> Ꮡc, uintptr npages) {
    return (Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>()).alloc(npages);
}
internal static void Flush⁔(/*this*/ ж<PageCache> Ꮡc, ж<PageAlloc> s) {
    var cp = Ꮡc.Reinterpret<PageCache, global::go.runtime_package.pageCache>();
    var sp = s.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();

    var cpʗ1 = cp;
    var spʗ1 = sp;
    systemstack([GoFunc("(*PageCache).Flush.func1")] () => {
        // None of the tests need any higher-level locking, so we just
        // take the lock internally.
        @lock(spʗ1.mheapLock);
        cpʗ1.flush(spʗ1);
        unlock(spʗ1.mheapLock);
    });
}

// Expose chunk index type.
public partial struct ChunkIdx /*num:nuint*/;

// Expose pageAlloc for testing. Note that because pageAlloc is
// not in the heap, so is PageAlloc.
public partial struct PageAlloc /*global::go.runtime_package.pageAlloc*/;

internal static (uintptr, uintptr) Alloc⁔(/*this*/ ж<PageAlloc> Ꮡp, uintptr npages) {
    var pp = Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();

    uintptr addr = default, scav = default;
    var ppʗ1 = pp;
    systemstack([GoFunc("(*PageAlloc).Alloc.func1")] () => {
        // None of the tests need any higher-level locking, so we just
        // take the lock internally.
        @lock(ppʗ1.mheapLock);
        (addr, scav) = ppʗ1.alloc(npages);
        unlock(ppʗ1.mheapLock);
    });
    return (addr, scav);
}
internal static PageCache AllocToCache⁔(/*this*/ ж<PageAlloc> Ꮡp) {
    var pp = Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();

    ref var c = ref heap(new PageCache(), out var Ꮡc);
    var ppʗ1 = pp;
    systemstack([GoFunc("(*PageAlloc).AllocToCache.func1")] () => {
        // None of the tests need any higher-level locking, so we just
        // take the lock internally.
        @lock(ppʗ1.mheapLock);
        Ꮡc.Value = new PageCache(ppʗ1.allocToCache());
        unlock(ppʗ1.mheapLock);
    });
    return c;
}
internal static void Free⁔(/*this*/ ж<PageAlloc> Ꮡp, uintptr @base, uintptr npages) {
    var pp = Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();

    var ppʗ1 = pp;
    systemstack([GoFunc("(*PageAlloc).Free.func1")] () => {
        // None of the tests need any higher-level locking, so we just
        // take the lock internally.
        @lock(ppʗ1.mheapLock);
        ppʗ1.free(@base, npages);
        unlock(ppʗ1.mheapLock);
    });
}
internal static (ChunkIdx, ChunkIdx) Bounds⁔(/*this*/ ж<PageAlloc> Ꮡp) {
    return ((ChunkIdx)(nuint)(Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>()).start, (ChunkIdx)(nuint)(Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>()).end);
}
internal static uintptr /*r*/ Scavenge⁔(/*this*/ ж<PageAlloc> Ꮡp, uintptr nbytes) {
    uintptr r = default;

    var pp = Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();
    var ppʗ1 = pp;
    systemstack([GoFunc("(*PageAlloc).Scavenge.func1")] () => {
        r = ppʗ1.scavenge(nbytes, default, true);
    });
    return r;
}
internal static slice<AddrRange> InUse⁔(/*this*/ ref PageAlloc p) {
    var ranges = new slice<AddrRange>(0, () => new(nil), len(p.inUse.ranges));
    foreach (var (_, r) in range(p.inUse.ranges)) {
        ranges = append(ranges, new AddrRange(r));
    }
    return ranges;
}

// Returns nil if the PallocData's L2 is missing.
internal static ж<PallocData> PallocData⁔(/*this*/ ж<PageAlloc> Ꮡp, ChunkIdx i) {
    global::go.runtime_package.chunkIdx ci = (global::go.runtime_package.chunkIdx)(nuint)i;
    return (Ꮡp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>()).tryChunkOf(ci).Reinterpret<global::go.runtime_package.pallocData, PallocData>();
}

// AddrRange is a wrapper around addrRange for testing.
public partial struct AddrRange {
    /*embed*/ internal global::go.runtime_package.addrRange addrRange;
}

// MakeAddrRange creates a new address range.
public static AddrRange MakeAddrRange(uintptr @base, uintptr limit) {
    return new AddrRange(makeAddrRange(@base, limit));
}

// Base returns the virtual base address of the address range.
internal static uintptr Base⁔(/*this*/ AddrRange a) {
    return a.addrRange.@base.addr();
}

// Base returns the virtual address of the limit of the address range.
internal static uintptr Limit⁔(/*this*/ AddrRange a) {
    return a.addrRange.limit.addr();
}

// Equals returns true if the two address ranges are exactly equal.
internal static bool ΔEquals⁔(/*this*/ AddrRange a, AddrRange b) {
    return a == b;
}

// Size returns the size in bytes of the address range.
internal static uintptr Size⁔(/*this*/ AddrRange a) {
    return a.addrRange.size();
}

// testSysStat is the sysStat passed to test versions of various
// runtime structures. We do actually have to keep track of this
// because otherwise memstats.mappedReady won't actually line up
// with other stats in the runtime during tests.
internal static ж<global::go.runtime_package.sysMemStat> testSysStat;
internal static void initᴛtestSysStat() { testSysStat = Ꮡmemstats.Ꮡother_sys; }

// AddrRanges is a wrapper around addrRanges for testing.
public partial struct AddrRanges {
    /*embed*/ internal global::go.runtime_package.addrRanges addrRanges;
    internal bool mutable;
}

// NewAddrRanges creates a new empty addrRanges.
//
// Note that this initializes addrRanges just like in the
// runtime, so its memory is persistentalloc'd. Call this
// function sparingly since the memory it allocates is
// leaked.
//
// This AddrRanges is mutable, so we can test methods like
// Add.
public static AddrRanges NewAddrRanges() {
    ref var r = ref heap<global::go.runtime_package.addrRanges>(new addrRanges(), out var Ꮡr);
    Ꮡr.init(testSysStat);
    return new AddrRanges(r, true);
}

// MakeAddrRanges creates a new addrRanges populated with
// the ranges in a.
//
// The returned AddrRanges is immutable, so methods like
// Add will fail.
public static AddrRanges MakeAddrRanges(params ꓸꓸꓸAddrRange aʗp) {
    var a = aʗp.sslice();

    // Methods that manipulate the backing store of addrRanges.ranges should
    // not be used on the result from this function (e.g. add) since they may
    // trigger reallocation. That would normally be fine, except the new
    // backing store won't come from the heap, but from persistentalloc, so
    // we'll leak some memory implicitly.
    var ranges = new slice<global::go.runtime_package.addrRange>(0, len(a));
    var total = (uintptr)0;
    foreach (var (_, r) in range(a)) {
        ranges = append(ranges, r.addrRange);
        total += r.Size();
    }
    return new AddrRanges(new addrRanges(
        ranges: ranges,
        totalBytes: total,
        sysStat: testSysStat
    ), false);
}

// Ranges returns a copy of the ranges described by the
// addrRanges.
internal static slice<AddrRange> Ranges⁔(/*this*/ ref AddrRanges a) {
    var result = new slice<AddrRange>(0, () => new(nil), len(a.addrRanges.ranges));
    foreach (var (_, r) in range(a.addrRanges.ranges)) {
        result = append(result, new AddrRange(r));
    }
    return result;
}

// FindSucc returns the successor to base. See addrRanges.findSucc
// for more details.
internal static nint FindSucc⁔(/*this*/ ref AddrRanges a, uintptr @base) {
    return a.addrRanges.findSucc(@base);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string attemptToMutateImmutableˢ => ref attemptToMutateImmutableˢᵇ;
private static readonly @string attemptToMutateImmutableˢᵇ = "attempt to mutate immutable AddrRanges"u8;

// Add adds a new AddrRange to the AddrRanges.
//
// The AddrRange must be mutable (i.e. created by NewAddrRanges),
// otherwise this method will throw.
internal static void Add⁔(/*this*/ ж<AddrRanges> Ꮡa, AddrRange r) {
    ref var a = ref Ꮡa.DerefOrNull();

    if (!a.mutable) {
        @throw(attemptToMutateImmutableˢ);
    }
    Ꮡa.of(AddrRanges.ᏑaddrRanges).add(r.addrRange);
}

// TotalBytes returns the totalBytes field of the addrRanges.
internal static uintptr TotalBytes⁔(/*this*/ ref AddrRanges a) {
    return a.addrRanges.totalBytes;
}

// BitRange represents a range over a bitmap.
public partial struct BitRange {
    public nuint I, N; // bit index and length in bits
}

// NewPageAlloc creates a new page allocator for testing and
// initializes it with the scav and chunks maps. Each key in these maps
// represents a chunk index and each value is a series of bit ranges to
// set within each bitmap's chunk.
//
// The initialization of the pageAlloc preserves the invariant that if a
// scavenged bit is set the alloc bit is necessarily unset, so some
// of the bits described by scav may be cleared in the final bitmap if
// ranges in chunks overlap with them.
//
// scav is optional, and if nil, the scavenged bitmap will be cleared
// (as opposed to all 1s, which it usually is). Furthermore, every
// chunk index in scav must appear in chunks; ones that do not are
// ignored.
public static ж<PageAlloc> NewPageAlloc(map<ChunkIdx, slice<BitRange>> chunks, map<ChunkIdx, slice<BitRange>> scav) {
    var p = @new<global::go.runtime_package.pageAlloc>();

    // We've got an entry, so initialize the pageAlloc.
    p.init(@new<global::go.runtime_package.mutex>(), testSysStat, true);
    lockInit(ref (p.mheapLock).DerefOrNull(), lockRankMheap);
    foreach (var (i, init) in chunks) {
        var addr = chunkBase((global::go.runtime_package.chunkIdx)(nuint)i);

        // Mark the chunk's existence in the pageAlloc.
        var pʗ1 = p;
        systemstack([GoFunc("NewPageAlloc.func1")] () => {
            @lock(pʗ1.mheapLock);
            pʗ1.grow(addr, pallocChunkBytes);
            unlock(pʗ1.mheapLock);
        });

        // Initialize the bitmap and update pageAlloc metadata.
        global::go.runtime_package.chunkIdx ci = chunkIndex(addr);
        var chunk = p.chunkOf(ci);

        // Clear all the scavenged bits which grow set.
        chunk.Ꮡscavenged.clearRange(0, pallocChunkPages);

        // Simulate the allocation and subsequent free of all pages in
        // the chunk for the scavenge index. This sets the state equivalent
        // with all pages within the index being free.
        p.Ꮡscav.of(pageAlloc_scav.Ꮡindex).alloc(ci, pallocChunkPages);
        p.Ꮡscav.of(pageAlloc_scav.Ꮡindex).free(ci, 0, pallocChunkPages);

        // Apply scavenge state if applicable.
        if (scav != nil) {
            var (scvg, ok) = scav[i, ꟷ]; if (ok) {
                foreach (var (_, s) in range(scvg)) {
                    // Ignore the case of s.N == 0. setRange doesn't handle
                    // it and it's a no-op anyway.
                    if (s.N != 0) {
                        chunk.Ꮡscavenged.setRange(s.I, s.N);
                    }
                }
            }
        }

        // Apply alloc state.
        foreach (var (_, s) in range(init)) {
            // Ignore the case of s.N == 0. allocRange doesn't handle
            // it and it's a no-op anyway.
            if (s.N != 0) {
                chunk.allocRange(s.I, s.N);

                // Make sure the scavenge index is updated.
                p.Ꮡscav.of(pageAlloc_scav.Ꮡindex).alloc(ci, s.N);
            }
        }

        // Update heap metadata for the allocRange calls above.
        var pʗ2 = p;
        systemstack([GoFunc("NewPageAlloc.func2")] () => {
            @lock(pʗ2.mheapLock);
            pʗ2.update(addr, pallocChunkPages, false, false);
            unlock(pʗ2.mheapLock);
        });
    }

    return p.Reinterpret<global::go.runtime_package.pageAlloc, PageAlloc>();
}

// FreePageAlloc releases hard OS resources owned by the pageAlloc. Once this
// is called the pageAlloc may no longer be used. The object itself will be
// collected by the garbage collector once it is no longer live.
public static void FreePageAlloc(ж<PageAlloc> pp) {
    var p = pp.Reinterpret<PageAlloc, global::go.runtime_package.pageAlloc>();

    // Free all the mapped space for the summary levels.
    if (pageAlloc64Bit != 0) {
        for (nint l = 0; l < summaryLevels; l++) {
            // This isn't quite right, as some of this memory may
            // be Ready instead of Reserved. The mappedReady and
            // testSysStat adjustments below correct for the
            // difference.
            sysUnreserve(@unsafe.Pointer.FromPinnedBox(Ꮡ(p.summary[l], 0)), (uintptr)cap(p.summary[l]) * pallocSumBytes);
        }
    } else {
        var resSize = (uintptr)0;
        foreach (var (_, s) in range(p.summary.ΔRangeSnapshot())) {
            resSize += (uintptr)cap(s) * pallocSumBytes;
        }
        // See sysUnreserve comment above.
        var evalᴛ1 = alignUp(resSize, physPageSize);
        sysUnreserve(@unsafe.Pointer.FromPinnedBox(Ꮡ(p.summary[0], 0)), evalᴛ1);
    }

    // Subtract back out whatever we mapped for the summaries.
    // sysUsed adds to p.sysStat and memstats.mappedReady no matter what
    // (and in anger should actually be accounted for), and there's no other
    // way to figure out how much we actually mapped.
    ᏑgcController.ᏑmappedReady.Add(-(int64)p.summaryMappedReady);
    testSysStat.add(-(int64)p.summaryMappedReady);

    // Free extra data structures.
    //
    // TODO(prattmic): As above, some of this may be Ready, so we should
    // manually adjust mappedReady and testSysStat?
    sysUnreserve(@unsafe.Pointer.FromPinnedBox(Ꮡ(p.scav.index.chunks, 0)), (uintptr)cap(p.scav.index.chunks) * /* unsafe.Sizeof(atomicScavChunkData{}) */ (uintptr)8);

    // Free the mapped space for chunks.
    foreach (var i in range(len(p.chunks))) {
        var x = p.chunks[i]; if (x != nil) {
            p.chunks[i] = ж<array<global::go.runtime_package.pallocData>>.NilBoxOfDims(8192L);
            // This memory comes from sysAlloc and will always be page-aligned.
            sysFree(@unsafe.Pointer.FromPinnedBox(x), /* unsafe.Sizeof(*p.chunks[0]) */ (uintptr)1048576, testSysStat);
        }
    }
}

// BaseChunkIdx is a convenient chunkIdx value which works on both
// 64 bit and 32 bit platforms, allowing the tests to share code
// between the two.
//
// This should not be higher than 0x100*pallocChunkBytes to support
// mips and mipsle, which only have 31-bit address spaces.
public static readonly ж<ChunkIdx> ᏑBaseChunkIdx = new StaticBox<ChunkIdx>(func([GoFunc("init.func2")] ChunkIdx () => {
    uintptr prefix = default;
    if (pageAlloc64Bit != 0) {
        prefix = 0xc000;
    } else {
        prefix = 0x100;
    }
    var baseAddr = prefix * (uintptr)pallocChunkBytes;
    if (goos.IsAix != 0) {
        baseAddr += arenaBaseOffset;
    }
    return (ChunkIdx)(nuint)chunkIndex(baseAddr);
})());
public static ref ChunkIdx BaseChunkIdx => ref ((StaticBox<ChunkIdx>)ᏑBaseChunkIdx).ValueSlot;

// PageBase returns an address given a chunk index and a page index
// relative to that chunk.
public static uintptr PageBase(ChunkIdx c, nuint pageIdx) {
    return chunkBase((global::go.runtime_package.chunkIdx)(nuint)c) + (uintptr)pageIdx * (uintptr)pageSize;
}

public partial struct BitsMismatch {
    public uintptr Base;
    public uint64 Got, Want;
}

public static (nint n, bool ok) CheckScavengedBitsCleared(slice<BitsMismatch> mismatches) {
    nint n = default;
    bool ok = default;

    ok = true;

    // Run on the system stack to avoid stack growth allocation.
    var mismatchesʗ1 = mismatches;
    systemstack([GoFunc("CheckScavengedBitsCleared.func1")] () => {
        getg().Value.m.Value.mallocing++;

        // Lock so that we can safely access the bitmap.
        @lock(Ꮡmheap_.Ꮡlock);

chunkLoop:
        for (global::go.runtime_package.chunkIdx i = mheap_.pages.start; i < mheap_.pages.end; i++) {
            var chunk = Ꮡmheap_.Ꮡpages.tryChunkOf(i);
            if (chunk == nil) {
                continue;
            }
            var cb = chunkBase(i);
            for (nint j = 0; j < (nint)(pallocChunkPages / 64); j++) {
                // Run over each 64-bit bitmap section and ensure
                // scavenged is being cleared properly on allocation.
                // If a used bit and scavenged bit are both set, that's
                // an error, and could indicate a larger problem, or
                // an accounting problem.
                var want = chunk.scavenged[j] & ~chunk.pallocBits[j];
                var got = chunk.scavenged[j];
                if (want != got) {
                    ok = false;
                    if (n >= len(mismatchesʗ1)) {
                        goto break_chunkLoop;
                    }
                    mismatchesʗ1[n] = new BitsMismatch(
                        Base: cb + (uintptr)j * 64 * (uintptr)pageSize,
                        Got: got,
                        Want: want
                    );
                    n++;
                }
            }
continue_chunkLoop:;
        }
break_chunkLoop:;
        unlock(Ꮡmheap_.Ꮡlock);

        getg().Value.m.Value.mallocing--;
    });

    if (randomizeHeapBase && len(mismatches) > 0) {
        // When goexperiment.RandomizedHeapBase64 is set we use a series of
        // padding pages to generate randomized heap base address which have
        // both the alloc and scav bits set. Because of this we expect exactly
        // one arena will have mismatches, so check for that explicitly and
        // remove the mismatches if that property holds. If we see more than one
        // arena with this property, that is an indication something has
        // actually gone wrong, so return the mismatches.
        //
        // We do this, instead of ignoring the mismatches in the chunkLoop, because
        // it's not easy to determine which arena we added the padding pages to
        // programmatically, without explicitly recording the base address somewhere
        // in a global variable (which we'd rather not do as the address of that variable
        // is likely to be somewhat predictable, potentially defeating the purpose
        // of our randomization).
        var affectedArenas = new map<global::go.runtime_package.arenaIdx, bool>{};
        foreach (var (_, mismatch) in range(mismatches)) {
            if (mismatch.Base > 0) {
                affectedArenas[arenaIndex(mismatch.Base)] = true;
            }
        }
        if (len(affectedArenas) == 1) {
            ok = true;
            // zero the mismatches
            foreach (var i in range(n)) {
                mismatches[i] = new BitsMismatch();
            }
        }
    }

    return (n, ok);
}

public static uintptr /*leaked*/ PageCachePagesLeaked() {
    uintptr leaked = default;

    var stw = stopTheWorld(stwForTestPageCachePagesLeaked);

    // Walk over destroyed Ps and look for unflushed caches.
    var deadp = allp.slice(len(allp), cap(allp));
    foreach (var (_, p) in range(deadp)) {
        // Since we're going past len(allp) we may see nil Ps.
        // Just ignore them.
        if (p != nil) {
            leaked += (uintptr)sys.OnesCount64((~p).pcache.cache);
        }
    }

    startTheWorld(stw);
    return leaked;
}

public static readonly ж<Action<uint32>> ᏑProcYield = new StaticBox<Action<uint32>>(procyield);
public static ref Action<uint32> ProcYield => ref ((StaticBox<Action<uint32>>)ᏑProcYield).ValueSlot;
public static readonly ж<Action> ᏑOSYield = new StaticBox<Action>(default(Action));
public static ref Action OSYield => ref ((StaticBox<Action>)ᏑOSYield).ValueSlot;
internal static void initᴛOSYield() { OSYield = osyield; }

internal static readonly ж<Action<ж<global::go.runtime_package.mutex>>> ᏑLock = new StaticBox<Action<ж<global::go.runtime_package.mutex>>>(default(Action<ж<global::go.runtime_package.mutex>>));
internal static ref Action<ж<global::go.runtime_package.mutex>> Lock => ref ((StaticBox<Action<ж<global::go.runtime_package.mutex>>>)ᏑLock).ValueSlot;
internal static void initᴛLock() { Lock = @lock; }
internal static readonly ж<Action<ж<global::go.runtime_package.mutex>>> ᏑUnlock = new StaticBox<Action<ж<global::go.runtime_package.mutex>>>(default(Action<ж<global::go.runtime_package.mutex>>));
internal static ref Action<ж<global::go.runtime_package.mutex>> Unlock => ref ((StaticBox<Action<ж<global::go.runtime_package.mutex>>>)ᏑUnlock).ValueSlot;
internal static void initᴛUnlock() { Unlock = unlock; }

internal static readonly ж<Func<ж<global::go.runtime_package.mutex>, bool>> ᏑMutexContended = new StaticBox<Func<ж<global::go.runtime_package.mutex>, bool>>(mutexContended);
internal static ref Func<ж<global::go.runtime_package.mutex>, bool> MutexContended => ref ((StaticBox<Func<ж<global::go.runtime_package.mutex>, bool>>)ᏑMutexContended).ValueSlot;

internal static ж<global::go.runtime_package.mutex> SemRootLock(ж<uint32> addr) {
    var root = semtable.rootFor(addr);
    return root.Ꮡlock;
}

public static readonly ж<Action<ж<uint32>>> ᏑSemacquire = new StaticBox<Action<ж<uint32>>>(default(Action<ж<uint32>>));
public static ref Action<ж<uint32>> Semacquire => ref ((StaticBox<Action<ж<uint32>>>)ᏑSemacquire).ValueSlot;
internal static void initᴛSemacquire() { Semacquire = semacquire; }
public static readonly ж<Action<ж<uint32>, bool, nint>> ᏑSemrelease1 = new StaticBox<Action<ж<uint32>, bool, nint>>(default(Action<ж<uint32>, bool, nint>));
public static ref Action<ж<uint32>, bool, nint> Semrelease1 => ref ((StaticBox<Action<ж<uint32>, bool, nint>>)ᏑSemrelease1).ValueSlot;
internal static void initᴛSemrelease1() { Semrelease1 = semrelease1; }

// go2cs generated this placeholder — func SemNwait is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

public static UntypedInt SemTableSize => /* semTabSize */ 251;

// SemTable is a wrapper around semTable exported for testing.
public partial struct SemTable {
    /*embed*/ internal global::go.runtime_package.semTable semTable;
}

// Enqueue simulates enqueuing a waiter for a semaphore (or lock) at addr.
internal static void Enqueue⁔(/*this*/ ref SemTable t, ж<uint32> addr) {
    var s = acquireSudog();
    s.Value.releasetime = 0;
    s.Value.acquiretime = 0;
    s.Value.ticket = 0;
    t.semTable.rootFor(addr).queue(addr, s, false);
}

// Dequeue simulates dequeuing a waiter for a semaphore (or lock) at addr.
//
// Returns true if there actually was a waiter to be dequeued.
internal static bool Dequeue⁔(/*this*/ ref SemTable t, ж<uint32> addr) {
    var (s, _, _) = t.semTable.rootFor(addr).dequeue(addr);
    if (s != nil) {
        releaseSudog(s);
        return true;
    }
    return false;
}

// mspan wrapper for testing.
public partial struct MSpan /*global::go.runtime_package.mspan*/;

// Allocate an mspan for testing.
public static ж<MSpan> AllocMSpan() {
    ref var s = ref heap<ж<global::go.runtime_package.mspan>>(out var Ꮡs);
    systemstack([GoFunc("AllocMSpan.func1")] () => {
        @lock(Ꮡmheap_.Ꮡlock);
        Ꮡs.ValueSlot = @unsafe.Pointer.To<global::go.runtime_package.mspan>(Ꮡmheap_.Ꮡspanalloc.alloc());
        Ꮡs.ValueSlot.init(0, 0);
        unlock(Ꮡmheap_.Ꮡlock);
    });
    return s.Reinterpret<global::go.runtime_package.mspan, MSpan>();
}

// Free an allocated mspan.
public static void FreeMSpan(ж<MSpan> s) {
    systemstack([GoFunc("FreeMSpan.func1")] () => {
        @lock(Ꮡmheap_.Ꮡlock);
        Ꮡmheap_.Ꮡspanalloc.free(@unsafe.Pointer.FromPinnedBox(s));
        unlock(Ꮡmheap_.Ꮡlock);
    });
}

public static nint MSpanCountAlloc(ж<MSpan> ms, slice<byte> bits) {
    var s = ms.Reinterpret<MSpan, global::go.runtime_package.mspan>();
    s.nelems = (uint16)(len(bits) * 8);
    s.gcmarkBits = Ꮡ(bits, 0).Reinterpret<byte, global::go.runtime_package.gcBits>();
    nint result = s.countAlloc();
    s.gcmarkBits = default;
    return result;
}

public static UntypedInt TimeHistSubBucketBits => /* timeHistSubBucketBits */ 2;
public static UntypedInt TimeHistNumSubBuckets => /* timeHistNumSubBuckets */ 4;
public static UntypedInt TimeHistNumBuckets => /* timeHistNumBuckets */ 40;
public static UntypedInt TimeHistMinBucketBits => /* timeHistMinBucketBits */ 9;
public static UntypedInt TimeHistMaxBucketBits => /* timeHistMaxBucketBits */ 48;

public partial struct TimeHistogram /*global::go.runtime_package.timeHistogram*/;

// Count returns the counts for the given bucket, subBucket indices.
// Returns true if the bucket was valid, otherwise returns the counts
// for the overflow bucket if bucket > 0 or the underflow bucket if
// bucket < 0, and false.
internal static (uint64, bool) Count⁔(/*this*/ ж<TimeHistogram> Ꮡth, nint bucket, nint subBucket) {
    var t = Ꮡth.Reinterpret<TimeHistogram, global::go.runtime_package.timeHistogram>();
    if (bucket < 0) {
        return (t.Ꮡunderflow.Load(), false);
    }
    nint i = bucket * (nint)TimeHistNumSubBuckets + subBucket;
    if (i >= /* len(t.counts) */ 160) {
        return (t.Ꮡoverflow.Load(), false);
    }
    return (t.at(global::go.runtime_package.timeHistogram.Ꮡcounts, i).Load(), true);
}

internal static void Record⁔(/*this*/ ж<TimeHistogram> Ꮡth, int64 duration) {
    (Ꮡth.Reinterpret<TimeHistogram, global::go.runtime_package.timeHistogram>()).record(duration);
}

public static readonly ж<Func<slice<float64>>> ᏑTimeHistogramMetricsBuckets = new StaticBox<Func<slice<float64>>>(timeHistogramMetricsBuckets);
public static ref Func<slice<float64>> TimeHistogramMetricsBuckets => ref ((StaticBox<Func<slice<float64>>>)ᏑTimeHistogramMetricsBuckets).ValueSlot;

public static nint SetIntArgRegs(nint a) {
    @lock(Ꮡfinlock);
    nint old = intArgRegs;
    if (a >= 0) {
        intArgRegs = a;
    }
    unlock(Ꮡfinlock);
    return old;
}

public static bool FinalizerGAsleep() {
    return (ᏑfingStatus.Load() & fingWait) != 0;
}

// For GCTestMoveStackOnNextCall, it's important not to introduce an
// extra layer of call, since then there's a return before the "real"
// next call.
public static readonly ж<Action> ᏑGCTestMoveStackOnNextCall = new StaticBox<Action>(gcTestMoveStackOnNextCall);
public static ref Action GCTestMoveStackOnNextCall => ref ((StaticBox<Action>)ᏑGCTestMoveStackOnNextCall).ValueSlot;

// For GCTestIsReachable, it's important that we do this as a call so
// escape analysis can see through it.
public static uint64 /*mask*/ GCTestIsReachable(params ꓸꓸꓸunsafeꓸPointer ptrsʗp) {
    var ptrs = ptrsʗp;

    return gcTestIsReachable(ptrs.ꓸꓸꓸ);
}

// For GCTestPointerClass, it's important that we do this as a call so
// escape analysis can see through it.
//
// This is nosplit because gcTestPointerClass is.
//
//go:nosplit
public static @string GCTestPointerClass(@unsafe.Pointer p) {
    return gcTestPointerClass(p);
}

public const bool Raceenabled = /* raceenabled */ false;

public static UntypedFloat GCBackgroundUtilization => /* gcBackgroundUtilization */ 0.25;
public static UntypedFloat GCGoalUtilization => /* gcGoalUtilization */ 0.25;
public static UntypedInt DefaultHeapMinimum => /* defaultHeapMinimum */ 4194304;
public static UntypedInt MemoryLimitHeapGoalHeadroomPercent => /* memoryLimitHeapGoalHeadroomPercent */ 3;
public static UntypedInt MemoryLimitMinHeapGoalHeadroom => /* memoryLimitMinHeapGoalHeadroom */ 1048576;

public partial struct GCController {
    /*embed*/ internal global::go.runtime_package.gcControllerState gcControllerState;
}

public static ж<GCController> NewGCController(nint gcPercent, int64 memoryLimit) {
    // Force the controller to escape. We're going to
    // do 64-bit atomics on it, and if it gets stack-allocated
    // on a 32-bit architecture, it may get allocated unaligned
    // space.
    var g = Escape(@new<GCController>());
    g.gcControllerState.test = true; // Mark it as a test copy.
    g.of(GCController.ᏑgcControllerState).init((int32)gcPercent, memoryLimit);
    return g;
}

internal static void StartCycle⁔(/*this*/ ж<GCController> Ꮡc, uint64 stackSize, uint64 globalsSize, float64 scannableFrac, nint gomaxprocs) {
    ref var c = ref Ꮡc.DerefOrNull();

    var (trigger, _) = Ꮡc.of(GCController.ᏑgcControllerState).trigger();
    if (c.heapMarked > trigger) {
        trigger = c.heapMarked;
    }
    Ꮡc.of(GCController.ᏑmaxStackScan).Store(stackSize);
    Ꮡc.of(GCController.ᏑglobalsScan).Store(globalsSize);
    Ꮡc.of(GCController.ᏑheapLive).Store(trigger);
    Ꮡc.of(GCController.ᏑheapScan).Add((int64)((float64)(trigger - c.heapMarked) * scannableFrac));
    Ꮡc.of(GCController.ᏑgcControllerState).startCycle(0, gomaxprocs, new gcTrigger(kind: gcTriggerHeap));
}

internal static float64 AssistWorkPerByte⁔(/*this*/ ж<GCController> Ꮡc) {
    return Ꮡc.of(GCController.ᏑassistWorkPerByte).Load();
}

internal static uint64 HeapGoal⁔(/*this*/ ж<GCController> Ꮡc) {
    return Ꮡc.of(GCController.ᏑgcControllerState).heapGoal();
}

internal static uint64 HeapLive⁔(/*this*/ ж<GCController> Ꮡc) {
    return Ꮡc.of(GCController.ᏑheapLive).Load();
}

internal static uint64 HeapMarked⁔(/*this*/ ref GCController c) {
    return c.heapMarked;
}

internal static uint64 Triggered⁔(/*this*/ ref GCController c) {
    return c.triggered;
}

public partial struct GCControllerReviseDelta {
    public int64 HeapLive;
    public int64 HeapScan;
    public int64 HeapScanWork;
    public int64 StackScanWork;
    public int64 GlobalsScanWork;
}

internal static void Revise⁔(/*this*/ ж<GCController> Ꮡc, GCControllerReviseDelta d) {
    Ꮡc.of(GCController.ᏑheapLive).Add(d.HeapLive);
    Ꮡc.of(GCController.ᏑheapScan).Add(d.HeapScan);
    Ꮡc.of(GCController.ᏑheapScanWork).Add(d.HeapScanWork);
    Ꮡc.of(GCController.ᏑstackScanWork).Add(d.StackScanWork);
    Ꮡc.of(GCController.ᏑglobalsScanWork).Add(d.GlobalsScanWork);
    Ꮡc.of(GCController.ᏑgcControllerState).revise();
}

internal static void EndCycle⁔(/*this*/ ж<GCController> Ꮡc, uint64 bytesMarked, int64 assistTime, int64 elapsed, nint gomaxprocs) {
    Ꮡc.of(GCController.ᏑassistTime).Store(assistTime);
    Ꮡc.of(GCController.ᏑgcControllerState).endCycle(elapsed, gomaxprocs, false);
    Ꮡc.of(GCController.ᏑgcControllerState).resetLive(bytesMarked);
    Ꮡc.of(GCController.ᏑgcControllerState).commit(false);
}

internal static bool AddIdleMarkWorker⁔(/*this*/ ж<GCController> Ꮡc) {
    return Ꮡc.of(GCController.ᏑgcControllerState).addIdleMarkWorker();
}

internal static bool NeedIdleMarkWorker⁔(/*this*/ ж<GCController> Ꮡc) {
    return Ꮡc.of(GCController.ᏑgcControllerState).needIdleMarkWorker();
}

internal static void RemoveIdleMarkWorker⁔(/*this*/ ж<GCController> Ꮡc) {
    Ꮡc.of(GCController.ᏑgcControllerState).removeIdleMarkWorker();
}

internal static void SetMaxIdleMarkWorkers⁔(/*this*/ ж<GCController> Ꮡc, int32 max) {
    Ꮡc.of(GCController.ᏑgcControllerState).setMaxIdleMarkWorkers(max);
}

internal static bool alwaysFalse;
internal static any escapeSink;

public static T Escape<T>(T x) {
    x = x.ΔCopy();

    if (alwaysFalse) {
        escapeSink = (x.ΔCopy()).OrTypedNilOf();
    }
    return x;
}

// Acquirem blocks preemption.
public static void Acquirem() {
    acquirem();
}

public static void Releasem() {
    releasem(ref ((~getg()).m).DerefOrNull());
}

// GoschedIfBusy is an explicit preemption check to call back
// into the scheduler. This is useful for tests that run code
// which spend most of their time as non-preemptible, as it
// can be placed right after becoming preemptible again to ensure
// that the scheduler gets a chance to preempt the goroutine.
public static void GoschedIfBusy() {
    goschedIfBusy();
}

public partial struct PIController {
    /*embed*/ internal global::go.runtime_package.piController piController;
}

public static partial ж<PIController> NewPIController(float64 kp, float64 ti, float64 tt, float64 min, float64 max) {
    return Ꮡ(new PIController(new piController(
        kp: kp,
        ti: ti,
        tt: tt,
        min: min,
        max: max
    )
    ));
}

internal static (float64, bool) Next⁔(/*this*/ ref PIController c, float64 input, float64 setpoint, float64 period) {
    return c.piController.next(input, setpoint, period);
}

public static UntypedFloat CapacityPerProc => /* capacityPerProc */ 1e+09;
public static UntypedFloat GCCPULimiterUpdatePeriod => /* gcCPULimiterUpdatePeriod */ 1e+07;

public partial struct GCCPULimiter {
    internal global::go.runtime_package.gcCPULimiterState limiter;
}

public static ж<GCCPULimiter> NewGCCPULimiter(int64 now, int32 gomaxprocs) {
    // Force the controller to escape. We're going to
    // do 64-bit atomics on it, and if it gets stack-allocated
    // on a 32-bit architecture, it may get allocated unaligned
    // space.
    var l = Escape(@new<GCCPULimiter>());
    l.limiter.test = true;
    l.Ꮡlimiter.resetCapacity(now, gomaxprocs);
    return l;
}

internal static uint64 Fill⁔(/*this*/ ref GCCPULimiter l) {
    return l.limiter.bucket.fill;
}

internal static uint64 Capacity⁔(/*this*/ ref GCCPULimiter l) {
    return l.limiter.bucket.capacity;
}

internal static uint64 Overflow⁔(/*this*/ ref GCCPULimiter l) {
    return l.limiter.overflow;
}

internal static bool Limiting⁔(/*this*/ ж<GCCPULimiter> Ꮡl) {
    return Ꮡl.Ꮡlimiter.limiting();
}

internal static bool NeedUpdate⁔(/*this*/ ж<GCCPULimiter> Ꮡl, int64 now) {
    return Ꮡl.Ꮡlimiter.needUpdate(now);
}

internal static void StartGCTransition⁔(/*this*/ ж<GCCPULimiter> Ꮡl, bool enableGC, int64 now) {
    Ꮡl.Ꮡlimiter.startGCTransition(enableGC, now);
}

internal static void FinishGCTransition⁔(/*this*/ ж<GCCPULimiter> Ꮡl, int64 now) {
    Ꮡl.Ꮡlimiter.finishGCTransition(now);
}

internal static void Update⁔(/*this*/ ж<GCCPULimiter> Ꮡl, int64 now) {
    Ꮡl.Ꮡlimiter.update(now);
}

internal static void AddAssistTime⁔(/*this*/ ж<GCCPULimiter> Ꮡl, int64 t) {
    Ꮡl.Ꮡlimiter.addAssistTime(t);
}

internal static void ResetCapacity⁔(/*this*/ ж<GCCPULimiter> Ꮡl, int64 now, int32 nprocs) {
    Ꮡl.Ꮡlimiter.resetCapacity(now, nprocs);
}

public static UntypedInt ScavengePercent => /* scavengePercent */ 1;

public partial struct Scavenger {
    public Func<int64, int64> Sleep;
    public Func<uintptr, (uintptr, int64)> Scavenge;
    public Func<bool> ShouldStop;
    public Func<int32> GoMaxProcs;
    internal atomic.Uintptr released;
    internal global::go.runtime_package.scavengerState scavenger;
    internal channel/*<-*/<EmptyStruct> stop = channel/*<-*/<EmptyStruct>.SendOnly;
    internal /*<-*/channel<EmptyStruct> done = /*<-*/channel<EmptyStruct>.RecvOnly;
}

internal static partial void Start⁔(/*this*/ ж<Scavenger> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (s.Sleep == nil || s.Scavenge == nil || s.ShouldStop == nil || s.GoMaxProcs == nil) {
        throw panic("must populate all stubs");
    }

    // Install hooks.
    s.scavenger.sleepStub = s.Sleep;
    s.scavenger.scavenge = s.Scavenge;
    s.scavenger.shouldStop = s.ShouldStop;
    s.scavenger.gomaxprocs = s.GoMaxProcs;

    // Start up scavenger goroutine, and wait for it to be ready.
    var stop = new channel<EmptyStruct>(0);
    s.stop = stop.AsSendOnly();
    var done = new channel<EmptyStruct>(0);
    s.done = done.AsRecvOnly();
    var doneʗ1 = done;
    var stopʗ1 = stop;
    goǃ([GoFunc("(*Scavenger).Start.func1")] () => {
        // This should match bgscavenge, loosely.
        Ꮡs.Ꮡscavenger.init();
        Ꮡs.Ꮡscavenger.park();
        for (;;) {
            var stopᴛ1 = stopʗ1;
            switch (builtin.trySelect(ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
            case 0 when stopᴛ1.ꟷᐳ(out _): {
                close(doneʗ1);
                return;
            }
            default: {
                break;
            }}
            var (released, workTime) = Ꮡs.Ꮡscavenger.run();
            if (released == 0) {
                Ꮡs.Ꮡscavenger.park();
                continue;
            }
            Ꮡs.Ꮡreleased.Add(released);
            Ꮡs.Ꮡscavenger.sleep(workTime);
        }
    });
    if (!Ꮡs.BlockUntilParked(1000000000 /* 1 second */)) {
        throw panic("timed out waiting for scavenger to get ready");
    }
}

// BlockUntilParked blocks until the scavenger parks, or until
// timeout is exceeded. Returns true if the scavenger parked.
//
// Note that in testing, parked means something slightly different.
// In anger, the scavenger parks to sleep, too, but in testing,
// it only parks when it actually has no work to do.
internal static bool BlockUntilParked⁔(/*this*/ ж<Scavenger> Ꮡs, int64 timeout) {
    ref var s = ref Ꮡs.DerefOrNull();

    // Just spin, waiting for it to park.
    //
    // The actual parking process is racy with respect to
    // wakeups, which is fine, but for testing we need something
    // a bit more robust.
    var start = nanotime();
    while (nanotime() - start < timeout) {
        @lock(Ꮡs.Ꮡscavenger.Ꮡlock);
        var parked = s.scavenger.parked;
        unlock(Ꮡs.Ꮡscavenger.Ꮡlock);
        if (parked) {
            return true;
        }
        Gosched();
    }
    return false;
}

// Released returns how many bytes the scavenger released.
internal static uintptr Released⁔(/*this*/ ж<Scavenger> Ꮡs) {
    return Ꮡs.Ꮡreleased.Load();
}

// Wake wakes up a parked scavenger to keep running.
internal static void Wake⁔(/*this*/ ж<Scavenger> Ꮡs) {
    Ꮡs.Ꮡscavenger.wake();
}

// Stop cleans up the scavenger's resources. The scavenger
// must be parked for this to work.
internal static void Stop⁔(/*this*/ ж<Scavenger> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    @lock(Ꮡs.Ꮡscavenger.Ꮡlock);
    var parked = s.scavenger.parked;
    unlock(Ꮡs.Ꮡscavenger.Ꮡlock);
    if (!parked) {
        throw panic("tried to clean up scavenger that is not parked");
    }
    close(s.stop);
    Ꮡs.Wake();
    ᐸꟷ(s.done);
}

public partial struct ScavengeIndex {
    internal global::go.runtime_package.scavengeIndex i;
}

public static ж<ScavengeIndex> NewScavengeIndex(ChunkIdx min, ChunkIdx max) {
    var s = @new<ScavengeIndex>();
    // This is a bit lazy but we easily guarantee we'll be able
    // to reference all the relevant chunks. The worst-case
    // memory usage here is 512 MiB, but tests generally use
    // small offsets from BaseChunkIdx, which results in ~100s
    // of KiB in memory use.
    //
    // This may still be worth making better, at least by sharing
    // this fairly large array across calls with a sync.Pool or
    // something. Currently, when the tests are run serially,
    // it takes around 0.5s. Not all that much, but if we have
    // a lot of tests like this it could add up.
    s.i.chunks = new slice<global::go.runtime_package.atomicScavChunkData>((nint)(max));
    s.Ꮡi.Ꮡmin.Store((uintptr)min);
    s.Ꮡi.Ꮡmax.Store((uintptr)max);
    s.Ꮡi.ᏑminHeapIdx.Store((uintptr)min);
    s.i.test = true;
    return s;
}

internal static (ChunkIdx, nuint) Find⁔(/*this*/ ж<ScavengeIndex> Ꮡs, bool force) {
    var (ci, off) = Ꮡs.Ꮡi.find(force);
    return ((ChunkIdx)(nuint)ci, off);
}

internal static void AllocRange⁔(/*this*/ ref ScavengeIndex s, uintptr @base, uintptr limit) {
    global::go.runtime_package.chunkIdx sc = chunkIndex(@base);
    global::go.runtime_package.chunkIdx ec = chunkIndex(limit - 1);
    nuint si = chunkPageIndex(@base);
    nuint ei = chunkPageIndex(limit - 1);

    if (sc == ec) {
        // The range doesn't cross any chunk boundaries.
        s.i.alloc(sc, ei + 1 - si);
    } else {
        // The range crosses at least one chunk boundary.
        s.i.alloc(sc, (nuint)pallocChunkPages - si);
        for (global::go.runtime_package.chunkIdx c = sc + 1; c < ec; c++) {
            s.i.alloc(c, pallocChunkPages);
        }
        s.i.alloc(ec, ei + 1);
    }
}

internal static void FreeRange⁔(/*this*/ ж<ScavengeIndex> Ꮡs, uintptr @base, uintptr limit) {
    global::go.runtime_package.chunkIdx sc = chunkIndex(@base);
    global::go.runtime_package.chunkIdx ec = chunkIndex(limit - 1);
    nuint si = chunkPageIndex(@base);
    nuint ei = chunkPageIndex(limit - 1);

    if (sc == ec) {
        // The range doesn't cross any chunk boundaries.
        Ꮡs.Ꮡi.free(sc, si, ei + 1 - si);
    } else {
        // The range crosses at least one chunk boundary.
        Ꮡs.Ꮡi.free(sc, si, (nuint)pallocChunkPages - si);
        for (global::go.runtime_package.chunkIdx c = sc + 1; c < ec; c++) {
            Ꮡs.Ꮡi.free(c, 0, pallocChunkPages);
        }
        Ꮡs.Ꮡi.free(ec, 0, ei + 1);
    }
}

internal static void ResetSearchAddrs⁔(/*this*/ ж<ScavengeIndex> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    foreach (var (_, a) in range(slice<ж<global::go.runtime_package.atomicOffAddr>>([Ꮡs.Ꮡi.ᏑsearchAddrBg, Ꮡs.Ꮡi.ᏑsearchAddrForce]))) {
        var (addr, marked) = a.Load();
        if (marked) {
            a.StoreUnmark(addr, addr);
        }
        a.Clear();
    }
    s.i.freeHWM = minOffAddr;
}

internal static void NextGen⁔(/*this*/ ж<ScavengeIndex> Ꮡs) {
    Ꮡs.Ꮡi.nextGen();
}

internal static void SetEmpty⁔(/*this*/ ref ScavengeIndex s, ChunkIdx ci) {
    s.i.setEmpty((global::go.runtime_package.chunkIdx)(nuint)ci);
}

public static bool CheckPackScavChunkData(uint32 gen, uint16 inUse, uint16 lastInUse, uint8 flags) {
    var sc0 = new scavChunkData(
        gen: gen,
        inUse: inUse,
        lastInUse: lastInUse,
        scavChunkFlags: ((global::go.runtime_package.scavChunkFlags)flags)
    );
    var scp = sc0.pack();
    var sc1 = unpackScavChunkData(scp);
    return sc0 == sc1;
}

public static UntypedInt GTrackingPeriod => /* gTrackingPeriod */ 8;

public static readonly ж<@unsafe.Pointer> ᏑZeroBase = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
public static ref @unsafe.Pointer ZeroBase => ref ((StaticBox<@unsafe.Pointer>)ᏑZeroBase).ValueSlot;
internal static void initᴛZeroBase() { ZeroBase = @unsafe.Pointer.FromBox(Ꮡzerobase); }

public static uintptr UserArenaChunkBytes => /* userArenaChunkBytes */ 4194304;

public partial struct UserArena {
    internal ж<global::go.runtime_package.userArena> arena;
}

public static partial ж<UserArena> NewUserArena() {
    return Ꮡ(new UserArena(newUserArena()));
}

// go2cs generated this placeholder — func New is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

internal static void Slice⁔(/*this*/ ref UserArena a, any sl, nint cap) {
    a.arena.Δslice(sl, cap);
}

internal static void Free⁔(/*this*/ ref UserArena a) {
    a.arena.free();
}

public static nint GlobalWaitingArenaChunks() {
    nint n = 0;
    systemstack([GoFunc("GlobalWaitingArenaChunks.func1")] () => {
        @lock(Ꮡmheap_.Ꮡlock);
        for (var s = mheap_.userArena.quarantineList.first; s != nil; s = s.next) {
            n++;
        }
        unlock(Ꮡmheap_.Ꮡlock);
    });
    return n;
}

public static T UserArenaClone<T>(T s) {
    s = s.ΔCopy();

    return arena_heapify((s).OrTypedNilOf())._<T>();
}

public static readonly ж<Func<uintptr, uintptr, uintptr>> ᏑAlignUp = new StaticBox<Func<uintptr, uintptr, uintptr>>(alignUp);
public static ref Func<uintptr, uintptr, uintptr> AlignUp => ref ((StaticBox<Func<uintptr, uintptr, uintptr>>)ᏑAlignUp).ValueSlot;

public static bool BlockUntilEmptyFinalizerQueue(int64 timeout) {
    return blockUntilEmptyFinalizerQueue(timeout);
}

public static bool BlockUntilEmptyCleanupQueue(int64 timeout) {
    return ᏑgcCleanups.blockUntilEmpty(timeout);
}

public static nint FrameStartLine(ж<global::go.runtime_package.Frame> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    return f.startLine;
}

// PersistentAlloc allocates some memory that lives outside the Go heap.
// This memory will never be freed; use sparingly.
public static @unsafe.Pointer PersistentAlloc(uintptr n, uintptr align) {
    return persistentalloc(n, align, Ꮡmemstats.Ꮡother_sys);
}

public static UntypedInt TagAlign => /* tagAlign */ 512;

// FPCallers works like Callers and uses frame pointer unwinding to populate
// pcBuf with the return addresses of the physical frames on the stack.
public static nint FPCallers(slice<uintptr> pcBuf) {
    return fpTracebackPCs((@unsafe.Pointer)getfp(), pcBuf);
}

public const bool FramePointerEnabled = /* framepointer_enabled */ true;

public static readonly ж<Func<@unsafe.Pointer, bool>> ᏑIsPinned = new StaticBox<Func<@unsafe.Pointer, bool>>(default(Func<@unsafe.Pointer, bool>));
public static ref Func<@unsafe.Pointer, bool> IsPinned => ref ((StaticBox<Func<@unsafe.Pointer, bool>>)ᏑIsPinned).ValueSlot;
internal static void initᴛIsPinned() { IsPinned = isPinned; }
public static readonly ж<Func<@unsafe.Pointer, ж<uintptr>>> ᏑGetPinCounter = new StaticBox<Func<@unsafe.Pointer, ж<uintptr>>>(default(Func<@unsafe.Pointer, ж<uintptr>>));
public static ref Func<@unsafe.Pointer, ж<uintptr>> GetPinCounter => ref ((StaticBox<Func<@unsafe.Pointer, ж<uintptr>>>)ᏑGetPinCounter).ValueSlot;
internal static void initᴛGetPinCounter() { GetPinCounter = pinnerGetPinCounter; }

public static void SetPinnerLeakPanic(Action f) {
    pinnerLeakPanic = f;
}
public static Action GetPinnerLeakPanic() {
    return pinnerLeakPanic;
}

internal static uintptr testUintptr;

public static void MyGenericFunc<T>() {
    systemstack([GoFunc("MyGenericFunc[...].func1")] () => {
        testUintptr = 4;
    });
}

public static bool UnsafePoint(uintptr pc) {
    var fi = findfunc(pc);
    var v = pcdatavalue(fi, abi.PCDATA_UnsafePoint, pc);
    switch (v) {
    case var ᴛ when ᴛ == abi.UnsafePointUnsafe: {
        return true;
    }
    case var ᴛ when ᴛ == abi.UnsafePointSafe: {
        return false;
    }
    case var ᴛ when ᴛ == abi.UnsafePointRestart1 || ᴛ == abi.UnsafePointRestart2 || ᴛ == abi.UnsafePointRestartAtEntry: {
        // These are all interruptible, they just encode a nonstandard
        // way of recovering when interrupted.
        return false;
    }
    default: {
        array<byte> buf = new(20);
        throw panic("invalid unsafe point code " + ((sstring)itoa(buf[..], (uint64)v)));
        break;
    }}
}

public partial struct TraceMap {
    /*embed*/ internal global::go.runtime_package.traceMap traceMap;
}

internal static (uint64, bool) PutString⁔(/*this*/ ж<TraceMap> Ꮡm, @string s) {
    return Ꮡm.ᏑtraceMap.put(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(s)), (uintptr)len(s));
}

internal static void Reset⁔(/*this*/ ж<TraceMap> Ꮡm) {
    Ꮡm.ᏑtraceMap.reset();
}

public static void SetSpinInGCMarkDone(bool spin) {
    ᏑgcDebugMarkDone.of(gcDebugMarkDoneᴛ1.ᏑspinAfterRaggedBarrier).Store(spin);
}

public static bool GCMarkDoneRestarted() {
    // Only read this outside of the GC. If we're running during a GC, just report false.
    var mp = acquirem();
    if (gcphase != _GCoff) {
        releasem(ref (mp).DerefOrNull());
        return false;
    }
    var restarted = gcDebugMarkDone.restartedDueTo27993;
    releasem(ref (mp).DerefOrNull());
    return restarted;
}

public static void GCMarkDoneResetRestartFlag() {
    var mp = acquirem();
    while (gcphase != _GCoff) {
        releasem(ref (mp).DerefOrNull());
        Gosched();
        mp = acquirem();
    }
    gcDebugMarkDone.restartedDueTo27993 = false;
    releasem(ref (mp).DerefOrNull());
}

public partial struct BitCursor {
    internal global::go.runtime_package.bitCursor b;
}

public static BitCursor NewBitCursor(ж<byte> buf) {
    return new BitCursor(b: new bitCursor(ptr: buf, n: 0));
}

internal static void Write⁔(/*this*/ BitCursor b, ж<byte> data, uintptr cnt) {
    b.b.write(data, cnt);
}
internal static BitCursor Offset⁔(/*this*/ BitCursor b, uintptr cnt) {
    return new BitCursor(b: b.b.offset(cnt));
}

public static UntypedInt BubbleAssocUnbubbled => /* bubbleAssocUnbubbled */ 0;
public static UntypedInt BubbleAssocCurrentBubble => /* bubbleAssocCurrentBubble */ 1;
public static UntypedInt BubbleAssocOtherBubble => /* bubbleAssocOtherBubble */ 2;

public partial struct TraceStackTable /*global::go.runtime_package.traceStackTable*/;

internal static void Reset⁔(/*this*/ ж<TraceStackTable> Ꮡt) {
    Ꮡt.of(TraceStackTable.Ꮡtab).reset();
}

internal static partial void TraceStack(ж<G> gp, ж<TraceStackTable> tab) {
    traceStack(0, gp, tab.Reinterpret<TraceStackTable, global::go.runtime_package.traceStackTable>());
}

public static ж<bool> X86HasAVX;
internal static void initᴛX86HasAVX() { X86HasAVX = Ꮡx86HasAVX; }

public static ж<int32> DebugDecorateMappings;
internal static void initᴛDebugDecorateMappings() { DebugDecorateMappings = Ꮡdebug.of(debugᴛ1.Ꮡdecoratemappings); }

public static bool SetVMANameSupported() { return setVMANameSupported(); }

public partial struct ListHead {
    internal global::go.runtime_package.listHead l;
}

internal static void Init⁔(/*this*/ ref ListHead head, uintptr off) {
    head.l.init(off);
}

public partial struct ListNode {
    internal global::go.runtime_package.listNode l;
}

internal static void Push⁔(/*this*/ ref ListHead head, @unsafe.Pointer p) {
    head.l.push(p);
}

internal static @unsafe.Pointer Pop⁔(/*this*/ ref ListHead head) {
    return head.l.pop();
}

internal static void Remove⁔(/*this*/ ref ListHead head, @unsafe.Pointer p) {
    head.l.remove(p);
}

public partial struct ListHeadManual {
    internal global::go.runtime_package.listHeadManual l;
}

internal static void Init⁔(/*this*/ ref ListHeadManual head, uintptr off) {
    head.l.init(off);
}

public partial struct ListNodeManual {
    internal global::go.runtime_package.listNodeManual l;
}

internal static void Push⁔(/*this*/ ref ListHeadManual head, @unsafe.Pointer p) {
    head.l.push(p);
}

internal static @unsafe.Pointer Pop⁔(/*this*/ ref ListHeadManual head) {
    return head.l.pop();
}

internal static void Remove⁔(/*this*/ ref ListHeadManual head, @unsafe.Pointer p) {
    head.l.remove(p);
}

public static @string Hexdumper(uintptr @base, nint wordBytes, Action<uintptr, Action> mark, params variadic<slice<byte>> dataʗp) {
    var data = dataʗp.sslice();

    var buf = new slice<byte>(0, 2048);
    getg().Value.writebuf = buf;
    var h = new hexdumper(addr: @base, addrBytes: 4, wordBytes: (uint8)wordBytes);
    if (mark != nil) {
        h.mark = [GoFunc("Hexdumper.func1")] (uintptr addr, global::go.runtime_package.hexdumpMarker m) => {
            var mʗ1 = m;
            mark(addr, () => mʗ1.start());
        };
    }
    foreach (var (_, d) in range(data)) {
        h.write(d);
    }
    h.close();
    nint n = len((~getg()).writebuf);
    getg().Value.writebuf = default;
    if (n == cap(buf)) {
        throw panic("Hexdumper buf too small");
    }
    return (@string)(buf.slice(0, n));
}

public static @string HexdumpWords(uintptr p, uintptr bytes) {
    var buf = new slice<byte>(0, 2048);
    getg().Value.writebuf = buf;
    hexdumpWords(p, bytes, default);
    nint n = len((~getg()).writebuf);
    getg().Value.writebuf = default;
    if (n == cap(buf)) {
        throw panic("HexdumpWords buf too small");
    }
    return (@string)(buf.slice(0, n));
}

// DumpPrintQuoted provides access to print(quoted()) for the tests in
// runtime/print_quoted_test.go, allowing us to test that implementation.
public static @string DumpPrintQuoted(@string s) {
    var gp = getg();
    gp.Value.writebuf = new slice<byte>(0, (1 << 20));
    print((global::go.runtime_package.quoted)s);
    var buf = gp.Value.writebuf;
    gp.Value.writebuf = default;

    return (@string)buf;
}

// DumpPrint returns the output of print(v).
public static @string DumpPrint<T>(T v) {
    v = v.ΔCopy();

    var gp = getg();
    gp.Value.writebuf = new slice<byte>(0, 2048);
    print((v).OrTypedNilOf());
    var buf = gp.Value.writebuf;
    gp.Value.writebuf = default;

    return (@string)buf;
}

public static readonly ж<nint> ᏑFloat64Bytes = new StaticBox<nint>(float64Bytes);
public static ref nint Float64Bytes => ref ((StaticBox<nint>)ᏑFloat64Bytes).ValueSlot;
public static readonly ж<nint> ᏑFloat32Bytes = new StaticBox<nint>(float32Bytes);
public static ref nint Float32Bytes => ref ((StaticBox<nint>)ᏑFloat32Bytes).ValueSlot;
public static readonly ж<nint> ᏑComplex128Bytes = new StaticBox<nint>(complex128Bytes);
public static ref nint Complex128Bytes => ref ((StaticBox<nint>)ᏑComplex128Bytes).ValueSlot;
public static readonly ж<nint> ᏑComplex64Bytes = new StaticBox<nint>(complex64Bytes);
public static ref nint Complex64Bytes => ref ((StaticBox<nint>)ᏑComplex64Bytes).ValueSlot;

} // end runtime_internal_test_package
