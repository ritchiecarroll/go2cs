namespace go;

using fmt = fmt_package;
using Δio = io_package;
using Δruntime = runtime_package;
using pprof = global::go.runtime.pprof_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using global::go.runtime;

partial class main_package {

[GoLazy] partial class lazyᴛruntimeNames { internal static slice<test> runtimeNames = [
    new("runtime.cmpstring", testRuntimeCmpstring),
    new("sync.runtime_canSpin", testSyncRuntimeCanSpin),
    new("sync.runtime_doSpin", testSyncRuntimeDoSpin),
    new("sync.runtime_Semacquire", testSyncRuntimeSemacquire),
    new("sync.runtime_Semrelease", testSyncRuntimeSemrelease),
    new("sync.runtime_registerPoolCleanup", testSyncRuntimeRegisterPoolCleanup),
    new("sync.poolCleanup", testSyncPoolCleanup),
    new("runtime/pprof.runtime_cyclesPerSecond", testRuntimePprofRuntimeCyclesPerSecond),
    new("runtime/pprof.readProfile", testRuntimePprofReadProfile),
    new("runtime/pprof.runtime_setProfLabel", testRuntimePprofRuntimeSetProfLabel),
    new("runtime/pprof.runtime_getProfLabel", testRuntimePprofRuntimeGetProfLabel),
    new("runtime/pprof.runtime_FrameStartLine", testRuntimePprofRuntimeFrameStartLine),
    new("runtime/pprof.runtime_FrameSymbolName", testRuntimePprofRuntimeFrameSymbolName),
    new("runtime/pprof.runtime_expandFinalInlineFrame", testRuntimePprofRuntimeExpandFinalInlineFrame),
    new("runtime.memhash", testRuntimeMemhash),
    new("runtime.strhash", testRuntimeStrhash),
    new("runtime.nilinterhash", testRuntimeNilinterhash),
    new("runtime.typehash", testRuntimeTypehash),
    new("runtime.stringHash", testRuntimeStringHash),
    new("runtime.atomicwb", testRuntimeAtomicwb),
    new("runtime.cputicks", testRuntimeCputicks),
    new("runtime.iscgo", testRuntimeIscgo),
    new("runtime.cgocall", testRuntimeCgocall),
    new("runtime._cgo_setenv", testRuntimeCgoSetenv),
    new("runtime._cgo_unsetenv", testRuntimeCgoUnsetenv),
    new("runtime.getitab", testRuntimeGetitab),
    new("runtime.convT64", testRuntimeConvT64),
    new("runtime.convTstring", testRuntimeConvTstring),
    new("runtime.convTslice", testRuntimeConvTslice),
    new("runtime.mallocgc", testRuntimeMallocgc),
    new("runtime.newarray", testRuntimeNewarray),
    new("runtime.typedmemmove", testRuntimeTypedmemmove),
    new("runtime.typedslicecopy", testRuntimeTypedslicecopy),
    new("runtime.throw", testRuntimeThrow),
    new("runtime.gopark", testRuntimeGopark),
    new("runtime.goready", testRuntimeGoready),
    new("runtime.wakep", testRuntimeWakep),
    new("runtime.goyield", testRuntimeGoyield),
    new("runtime.entersyscall", testRuntimeEntersyscall),
    new("runtime.entersyscallblock", testRuntimeEntersyscallblock),
    new("runtime.procPin", testRuntimeProcPin),
    new("runtime.cheaprand", testRuntimeCheaprand),
    new("runtime.cheaprand64", testRuntimeCheaprand64),
    new("runtime.cheaprandn", testRuntimeCheaprandn),
    new("runtime.zeroVal", testRuntimeZeroVal),
    new("runtime.goarm", testRuntimeGoarm),
    new("runtime.makeslice", testRuntimeMakeslice),
    new("runtime.add", testRuntimeAdd),
    new("runtime.memclrNoHeapPointers", testRuntimeMemclrNoHeapPointers),
    new("runtime.memmove", testRuntimeMemmove),
    new("runtime.memequal", testRuntimeMemequal),
    new("runtime.noescape", testRuntimeNoescape),
    new("runtime.procyield", testRuntimeProcyield),
    new("runtime.morestack_noctxt", testRuntimeMorestackNoctxt),
    new("runtime.gcWriteBarrier2", testRuntimeGcWriteBarrier2),
    new("runtime.FuncForPC", testRuntimeFuncForPC),
    new("runtime.callers", testRuntimeCallers),
    new("runtime.callers", testRuntimeCallersRcaller1),
    new("runtime.entersyscall", testRuntimeEntersyscallExitsys)
]; }

/*linkname*/ internal static partial nint runtimeCmpstring(@string a, @string b) {
    return Δruntime.GoLinknameCmpstring(a, b);
}

internal static void testRuntimeCmpstring() {
    fmt.Println(runtimeCmpstring("a", "b"), runtimeCmpstring("b", "b"), runtimeCmpstring("bc", "b"));
}

/*linkname*/ internal static partial bool syncRuntimeCanSpin(nint i) {
    return Δruntime.GoLinknameCanSpin(i);
}

internal static void testSyncRuntimeCanSpin() {
    fmt.Println(syncRuntimeCanSpin(1000));
}

/*linkname*/ internal static partial void syncRuntimeDoSpin() {
    Δruntime.GoLinknameDoSpin();
}

internal static void testSyncRuntimeDoSpin() {
    syncRuntimeDoSpin();
    fmt.Println("ok");
}

/*linkname*/ internal static partial void syncRuntimeSemacquire(ж<uint32> addr) {
    Δruntime.GoLinknameSemacquire(addr);
}

internal static void testSyncRuntimeSemacquire() {
    ref var x = ref heap<uint32>((uint32)1, out var Ꮡx);
    syncRuntimeSemacquire(Ꮡx);
    fmt.Println(x);
}

/*linkname*/ internal static partial void syncRuntimeSemrelease(ж<uint32> addr, bool handoff, nint skipframes) {
    Δruntime.GoLinknameSemrelease(addr, handoff, skipframes);
}

internal static void testSyncRuntimeSemrelease() {
    ref var x = ref heap<uint32>((uint32)1, out var Ꮡx);
    syncRuntimeSemrelease(Ꮡx, false, 0);
    fmt.Println(x);
}

/*linkname*/ internal static partial void syncRuntimeRegisterPoolCleanup(Action cleanup) {
    Δruntime.GoLinknameRegisterPoolCleanup(cleanup);
}

internal static void testSyncRuntimeRegisterPoolCleanup() {
    ref var p = ref heap(new Δsync.Pool(), out var Ꮡp);
    Ꮡp.Put((nint)1);
    nint n = 0;
    syncRuntimeRegisterPoolCleanup([GoFunc("testSyncRuntimeRegisterPoolCleanup.func1")] () => {
        n++;
    });
    Δruntime.GC();
    fmt.Println(n > 0);
}

/*linkname*/ internal static partial void syncPoolCleanup() {
    Δsync.poolCleanup();
}

internal static void testSyncPoolCleanup() {
    syncPoolCleanup();
    fmt.Println("ok");
}

/*linkname*/ internal static partial int64 runtimePprofRuntimeCyclesPerSecond() {
    return Δruntime.pprof_cyclesPerSecond();
}

internal static void testRuntimePprofRuntimeCyclesPerSecond() {
    fmt.Println(runtimePprofRuntimeCyclesPerSecond() > 0);
}

/*linkname*/ internal static partial (slice<uint64> data, slice<@unsafe.Pointer> tags, bool eof) runtimePprofReadProfile() {
    var (ᴛ1, ᴛ2, ᴛ3) = Δruntime.runtime_pprof_readProfile();
    return (ᴛ1, ᴛ2, ᴛ3);
}

internal static void testRuntimePprofReadProfile() {
    pprof.StartCPUProfile(Δio.Discard);
    pprof.StopCPUProfile();
    var (_, _, eof) = runtimePprofReadProfile();
    fmt.Println(eof);
}

/*linkname*/ internal static partial void runtimePprofRuntimeSetProfLabel(@unsafe.Pointer labels) {
    pprof.GoLinknameSetProfLabel(labels);
}

internal static void testRuntimePprofRuntimeSetProfLabel() {
    runtimePprofRuntimeSetProfLabel(nil);
    fmt.Println("ok");
}

/*linkname*/ internal static partial @unsafe.Pointer runtimePprofRuntimeGetProfLabel() {
    return pprof.GoLinknameGetProfLabel();
}

internal static void testRuntimePprofRuntimeGetProfLabel() {
    fmt.Println(runtimePprofRuntimeGetProfLabel() == nil);
}

/*linkname*/ internal static partial nint runtimePprofRuntimeFrameStartLine(ж<Δruntime.Frame> f) {
    return Δruntime.GoLinknameFrameStartLine(f);
}

internal static partial void testRuntimePprofRuntimeFrameStartLine() {
    var pc = new slice<uintptr>(1);
    Δruntime.Callers(1, pc);
    ref var f = ref heap<Δruntime.Frame>(out var Ꮡf);
    (f, _) = Δruntime.CallersFrames(pc).Next();
    fmt.Println(runtimePprofRuntimeFrameStartLine(Ꮡf) > 0);
}

/*linkname*/ internal static partial @string runtimePprofRuntimeFrameSymbolName(ж<Δruntime.Frame> f) {
    return pprof.GoLinknameFrameSymbolName(f);
}

internal static partial void testRuntimePprofRuntimeFrameSymbolName() {
    var pc = new slice<uintptr>(1);
    Δruntime.Callers(1, pc);
    ref var f = ref heap<Δruntime.Frame>(out var Ꮡf);
    (f, _) = Δruntime.CallersFrames(pc).Next();
    fmt.Println(runtimePprofRuntimeFrameSymbolName(Ꮡf));
}

/*linkname*/ internal static partial slice<uintptr> runtimePprofRuntimeExpandFinalInlineFrame(slice<uintptr> stk) {
    return pprof.GoLinknameExpandFinalInlineFrame(stk);
}

internal static partial void testRuntimePprofRuntimeExpandFinalInlineFrame() {
    var pc = new slice<uintptr>(1);
    Δruntime.Callers(1, pc);
    fmt.Println(len(runtimePprofRuntimeExpandFinalInlineFrame(pc)) >= 1);
}

/*linkname*/ internal static partial uintptr runtimeMemhash(@unsafe.Pointer p, uintptr h, uintptr s) {
    return (uintptr)(uintptr)Δruntime.GoLinknameMemhash(p, (uintptr)h, (uintptr)s);
}

internal static void testRuntimeMemhash() {
    var (a, b) = (slice<byte>("hello"u8), slice<byte>("hello"u8));
    fmt.Println(runtimeMemhash(@unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), 0, 5) == runtimeMemhash(@unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 0, 5));
}

/*linkname*/ internal static partial uintptr runtimeStrhash(@unsafe.Pointer p, uintptr h) {
    return (uintptr)(uintptr)Δruntime.GoLinknameStrhash(p, (uintptr)h);
}

internal static void testRuntimeStrhash() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "hello";
    ref var b = ref heap<@string>(out var Ꮡb);
    b = (@string)slice<byte>("hello"u8);
    fmt.Println(runtimeStrhash(@unsafe.Pointer.FromPinnedBox(Ꮡa), 7) == runtimeStrhash(@unsafe.Pointer.FromPinnedBox(Ꮡb), 7));
}

/*linkname*/ internal static partial uintptr runtimeNilinterhash(@unsafe.Pointer p, uintptr h) {
    return (uintptr)(uintptr)Δruntime.GoLinknameNilinterhash(p, (uintptr)h);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object helloˢ = (@string)"hello"u8;

internal static void testRuntimeNilinterhash() {
    ref var a = ref heap<any>(out var Ꮡa);
    a = helloˢ;
    ref var b = ref heap<any>(out var Ꮡb);

    b = ((@string)slice<byte>("hello"u8));
    ref var c = ref heap<any>(out var Ꮡc);
    c = (nint)5;
    fmt.Println(runtimeNilinterhash(@unsafe.Pointer.FromPinnedBox(Ꮡa), 7) == runtimeNilinterhash(@unsafe.Pointer.FromPinnedBox(Ꮡb), 7), runtimeNilinterhash(@unsafe.Pointer.FromPinnedBox(Ꮡa), 7) == runtimeNilinterhash(@unsafe.Pointer.FromPinnedBox(Ꮡc), 7));
}

partial struct k {
    internal nint a;
    internal @string b;
}

/*linkname*/ internal static partial uintptr runtimeTypehash(uintptr t, @unsafe.Pointer p, uintptr h) {
    return (uintptr)(uintptr)Δruntime.GoLinknameTypehash((uintptr)t, p, (uintptr)h);
}

internal static void testRuntimeTypehash() {
    ref var a = ref heap<k>(out var Ꮡa);
    a = new k(1, "x");
    ref var b = ref heap<k>(out var Ꮡb);
    b = new k(1, (@string)slice<byte>("x"u8));
    ref var c = ref heap<k>(out var Ꮡc);
    c = new k(2, "x");
    var t = (uintptr)typ(a);
    fmt.Println(runtimeTypehash(t, @unsafe.Pointer.FromPinnedBox(Ꮡa), 3) == runtimeTypehash(t, @unsafe.Pointer.FromPinnedBox(Ꮡb), 3), runtimeTypehash(t, @unsafe.Pointer.FromPinnedBox(Ꮡa), 3) == runtimeTypehash(t, @unsafe.Pointer.FromPinnedBox(Ꮡc), 3));
}

/*linkname*/ internal static partial uintptr runtimeStringHash(@string s, uintptr seed) {
    return (uintptr)(uintptr)Δruntime.GoLinknameStringHash(s, (uintptr)seed);
}

internal static void testRuntimeStringHash() {
    fmt.Println(runtimeStringHash("hello", 1) == runtimeStringHash((@string)slice<byte>("hello"u8), 1), runtimeStringHash("a", 1) == runtimeStringHash("b", 1));
}

/*linkname*/ internal static partial void runtimeAtomicwb(ж<@unsafe.Pointer> ptr, @unsafe.Pointer @new) {
    Δruntime.GoLinknameAtomicwb(ptr, @new);
}

internal static void testRuntimeAtomicwb() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    ref var p = ref heap<@unsafe.Pointer>(out var Ꮡp);
    runtimeAtomicwb(Ꮡp, @unsafe.Pointer.FromPinnedBox(Ꮡx));
    fmt.Println("ok");
}

/*linkname*/ internal static partial int64 runtimeCputicks() {
    return Δruntime.GoLinknameCputicks();
}

internal static void testRuntimeCputicks() {
    var a = runtimeCputicks();
    fmt.Println(runtimeCputicks() >= a);
}

internal static bool runtimeIscgo { get => global::go.runtime_package.iscgo; set => global::go.runtime_package.iscgo = value; }

internal static void testRuntimeIscgo() {
    var x = runtimeIscgo;
    fmt.Println(x == runtimeIscgo);
}

internal static int32 runtimeCgocall(uintptr fn, @unsafe.Pointer arg) {
    throw panic("go2cs: runtimeCgocall pulls runtime.cgocall through //go:linkname, and go2cs has no body for it: it calls machine code on a stack of the Go runtime, which a .NET program does not have");
}

internal static void testRuntimeCgocall() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeCgocall(0, nil);
    }
}

internal static @unsafe.Pointer runtimeCgoSetenv { get => global::go.runtime_package._cgo_setenv; set => global::go.runtime_package._cgo_setenv = value; }

internal static void testRuntimeCgoSetenv() {
    @unsafe.Pointer x = runtimeCgoSetenv;
    fmt.Println((x == nil) == (runtimeCgoSetenv == nil));
}

internal static @unsafe.Pointer runtimeCgoUnsetenv { get => global::go.runtime_package._cgo_unsetenv; set => global::go.runtime_package._cgo_unsetenv = value; }

internal static void testRuntimeCgoUnsetenv() {
    @unsafe.Pointer x = runtimeCgoUnsetenv;
    fmt.Println((x == nil) == (runtimeCgoUnsetenv == nil));
}

internal static @unsafe.Pointer runtimeGetitab(@unsafe.Pointer inter, @unsafe.Pointer typ, bool canfail) {
    throw panic("go2cs: runtimeGetitab pulls runtime.getitab through //go:linkname, and go2cs has no body for it: a .NET interface value has no itab");
}

internal static void testRuntimeGetitab() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeGetitab(nil, nil, false);
    }
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeConvT64(uint64 val) {
    return Δruntime.GoLinknameConvT64(val);
}

internal static void testRuntimeConvT64() {
    fmt.Println(~@unsafe.Pointer.To<uint64>(runtimeConvT64(12345678901UL)));
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeConvTstring(@string val) {
    return Δruntime.GoLinknameConvTstring(val);
}

internal static void testRuntimeConvTstring() {
    fmt.Println(~@unsafe.Pointer.To<@string>(runtimeConvTstring("hey")));
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeConvTslice(slice<byte> val) {
    return Δruntime.GoLinknameConvTslice(val);
}

internal static void testRuntimeConvTslice() {
    fmt.Println(~@unsafe.Pointer.To<slice<byte>>(runtimeConvTslice([1, 2])));
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeMallocgc(uintptr size, @unsafe.Pointer typ, bool needzero) {
    return Δruntime.GoLinknameMallocgc((uintptr)size, typ, needzero);
}

internal static void testRuntimeMallocgc() {
    @unsafe.Pointer p = runtimeMallocgc(8, nil, true);
    var s = @unsafe.Slice(@unsafe.Pointer.To<byte>(p), 8);
    s[3] = 1;
    fmt.Println(s);
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeNewarray(@unsafe.Pointer typ, nint n) {
    return global::go.reflect_package.GoLinknameUnsafeNewArray(typ, n);
}

internal static void testRuntimeNewarray() {
    var s = @unsafe.Slice(@unsafe.Pointer.To<@string>(runtimeNewarray(typ(""), 2)), 2);
    s[1] = "q";
    fmt.Printf("%q\n"u8, s);
}

/*linkname*/ internal static partial void runtimeTypedmemmove(@unsafe.Pointer typ, @unsafe.Pointer dst, @unsafe.Pointer src) {
    global::go.reflect_package.GoLinknameTypedmemmove(typ, dst, src);
}

internal static void testRuntimeTypedmemmove() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "x";
    ref var b = ref heap<@string>(out var Ꮡb);
    b = "y";
    runtimeTypedmemmove(typ(a), @unsafe.Pointer.FromPinnedBox(Ꮡa), @unsafe.Pointer.FromPinnedBox(Ꮡb));
    fmt.Println(a, b);
}

/*linkname*/ internal static partial nint runtimeTypedslicecopy(@unsafe.Pointer typ, @unsafe.Pointer dstPtr, nint dstLen, @unsafe.Pointer srcPtr, nint srcLen) {
    return global::go.reflect_package.GoLinknameTypedslicecopy(typ, dstPtr, dstLen, srcPtr, srcLen);
}

internal static void testRuntimeTypedslicecopy() {
    var (a, b) = (new slice<@string>(2), slice<@string>(["x", "y", "z"]));
    nint n = runtimeTypedslicecopy(typ(""), @unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), 2, @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 3);
    fmt.Println(n, a);
}

/*linkname*/ internal static partial void runtimeThrow(@string s) {
    Δruntime.GoLinknameThrow(s);
}

internal static void testRuntimeThrow() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeThrow("x");
    }
}

internal static void runtimeGopark(Func<uintptr, @unsafe.Pointer, bool> unlockf, @unsafe.Pointer @lock, uint8 reason, uint8 traceReason, nint traceskip) {
    throw panic("go2cs: runtimeGopark pulls runtime.gopark through //go:linkname, and go2cs has no body for it: a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond parks one");
}

internal static void testRuntimeGopark() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeGopark(default, nil, 0, 0, 0);
    }
}

internal static void runtimeGoready(uintptr gp, nint traceskip) {
    throw panic("go2cs: runtimeGoready pulls runtime.goready through //go:linkname, and go2cs has no body for it: a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond wakes one");
}

internal static void testRuntimeGoready() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeGoready(0, 0);
    }
}

/*linkname*/ internal static partial void runtimeWakep() {
    Δruntime.GoLinknameWakep();
}

internal static void testRuntimeWakep() {
    runtimeWakep();
    fmt.Println("ok");
}

/*linkname*/ internal static partial void runtimeGoyield() {
    Δruntime.GoLinknameGoyield();
}

internal static void testRuntimeGoyield() {
    runtimeGoyield();
    fmt.Println("ok");
}

/*linkname*/ internal static partial void runtimeEntersyscall() {
    Δruntime.GoLinknameEntersyscall();
}

/*linkname*/ internal static partial void runtimeExitsyscall() {
    Δruntime.GoLinknameExitsyscall();
}

internal static void testRuntimeEntersyscall() {
    runtimeEntersyscall();
    runtimeExitsyscall();
    fmt.Println("ok");
}

/*linkname*/ internal static partial void runtimeEntersyscallblock() {
    Δruntime.GoLinknameEntersyscallblock();
}

internal static void testRuntimeEntersyscallblock() {
    runtimeEntersyscallblock();
    runtimeExitsyscall();
    fmt.Println("ok");
}

/*linkname*/ internal static partial nint runtimeProcPin() {
    return Δruntime.GoLinknameProcPin();
}

/*linkname*/ internal static partial void runtimeProcUnpin() {
    Δruntime.GoLinknameProcUnpin();
}

internal static void testRuntimeProcPin() {
    nint a = runtimeProcPin();
    nint b = runtimeProcPin();
    runtimeProcUnpin();
    runtimeProcUnpin();
    fmt.Println(a == b, a >= 0);
}

/*linkname*/ internal static partial uint32 runtimeCheaprand() {
    return Δruntime.GoLinknameCheaprand();
}

internal static void testRuntimeCheaprand() {
    var a = runtimeCheaprand();
    nint n = 0;
    foreach (var _ᴛ1 in range(50)) {
        if (runtimeCheaprand() != a) {
            n++;
        }
    }
    fmt.Println(n > 40);
}

/*linkname*/ internal static partial int64 runtimeCheaprand64() {
    return Δruntime.GoLinknameCheaprand64();
}

internal static void testRuntimeCheaprand64() {
    var a = runtimeCheaprand64();
    nint n = 0;
    foreach (var _ᴛ1 in range(50)) {
        if (runtimeCheaprand64() != a) {
            n++;
        }
    }
    fmt.Println(n > 40);
}

/*linkname*/ internal static partial uint32 runtimeCheaprandn(uint32 n) {
    return Δruntime.GoLinknameCheaprandn(n);
}

internal static void testRuntimeCheaprandn() {
    var (ok, seen) = (true, new map<uint32, bool>{});
    foreach (var _ᴛ1 in range(1000)) {
        var v = runtimeCheaprandn(10);
        ok = ok && v < 10;
        seen[v] = true;
    }
    fmt.Println(ok, len(seen));
}

internal static readonly ж<array<byte>> ᏑruntimeZeroVal = new StaticBox<array<byte>>(new array<byte>(1024));
internal static ref array<byte> runtimeZeroVal => ref ((StaticBox<array<byte>>)ᏑruntimeZeroVal).ValueSlot;

internal static void testRuntimeZeroVal() {
    fmt.Println(len(runtimeZeroVal), runtimeZeroVal[5]);
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(ᏑruntimeZeroVal.at<byte>(0));
    fmt.Println(~@unsafe.Pointer.To<int64>(p));
}

internal static uint8 runtimeGoarm { get => global::go.runtime_package.goarm; set => global::go.runtime_package.goarm = value; }

internal static void testRuntimeGoarm() {
    fmt.Println(runtimeGoarm);
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeMakeslice(@unsafe.Pointer et, nint len, nint cap) {
    return global::go.reflect_package.GoLinknameMakeslice(et, len, cap);
}

internal static void testRuntimeMakeslice() {
    var s = @unsafe.Slice(@unsafe.Pointer.To<@string>(runtimeMakeslice(typ(""), 1, 2)), 2);
    s[1] = "q";
    fmt.Printf("%q\n"u8, s);
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeAdd(@unsafe.Pointer p, uintptr x) {
    return Δruntime.GoLinknameAdd(p, (uintptr)x);
}

internal static void testRuntimeAdd() {
    ref var a = ref heap<array<int32>>(array<int32>([1, 2]), out var Ꮡa);
    fmt.Println(~@unsafe.Pointer.To<int32>(runtimeAdd(@unsafe.Pointer.FromPinnedBox(Ꮡa.at<int32>(0)), 4)));
}

/*linkname*/ internal static partial void runtimeMemclrNoHeapPointers(@unsafe.Pointer ptr, uintptr n) {
    Δruntime.GoLinknameMemclrNoHeapPointers(ptr, (uintptr)n);
}

internal static void testRuntimeMemclrNoHeapPointers() {
    var a = slice<byte>([1, 2, 3]);
    runtimeMemclrNoHeapPointers(@unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), 2);
    fmt.Println(a);
}

/*linkname*/ internal static partial void runtimeMemmove(@unsafe.Pointer to, @unsafe.Pointer from, uintptr n) {
    Δruntime.GoLinknameMemmove(to, from, (uintptr)n);
}

internal static void testRuntimeMemmove() {
    var (a, b) = (slice<byte>([1, 2, 3]), slice<byte>([7, 8, 9]));
    runtimeMemmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 2);
    fmt.Println(a);
}

/*linkname*/ internal static partial bool runtimeMemequal(@unsafe.Pointer a, @unsafe.Pointer b, uintptr size) {
    return Δruntime.GoLinknameMemequal(a, b, (uintptr)size);
}

internal static void testRuntimeMemequal() {
    var (a, b) = (slice<byte>([1, 2, 3]), slice<byte>([1, 2, 9]));
    fmt.Println(runtimeMemequal(@unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 2), runtimeMemequal(@unsafe.Pointer.FromPinnedBox(Ꮡ(a, 0)), @unsafe.Pointer.FromPinnedBox(Ꮡ(b, 0)), 3));
}

/*linkname*/ internal static partial @unsafe.Pointer runtimeNoescape(@unsafe.Pointer p) {
    return Δruntime.GoLinknameNoescape(p);
}

internal static void testRuntimeNoescape() {
    ref var x = ref heap<nint>(5, out var Ꮡx);
    fmt.Println(~@unsafe.Pointer.To<nint>(runtimeNoescape(@unsafe.Pointer.FromPinnedBox(Ꮡx))));
}

/*linkname*/ internal static partial void runtimeProcyield(uint32 cycles) {
    Δruntime.GoLinknameProcyield(cycles);
}

internal static void testRuntimeProcyield() {
    runtimeProcyield(30);
    fmt.Println("ok");
}

internal static void runtimeMorestackNoctxt() {
    throw panic("go2cs: runtimeMorestackNoctxt pulls runtime.morestack_noctxt through //go:linkname, and go2cs has no body for it: it grows a stack of the Go runtime from assembly, and a .NET program has none");
}

internal static void testRuntimeMorestackNoctxt() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeMorestackNoctxt();
    }
}

internal static void runtimeGcWriteBarrier2() {
    throw panic("go2cs: runtimeGcWriteBarrier2 pulls runtime.gcWriteBarrier2 through //go:linkname, and go2cs has no body for it: it is the Go collector's write barrier, called from assembly; the .NET collector has its own");
}

internal static void testRuntimeGcWriteBarrier2() {
    fmt.Println("not called");
    if (len(fmt.Sprint()) > 0) {
        runtimeGcWriteBarrier2();
    }
}

/*linkname*/ internal static partial ж<Δruntime.Func> runtimeFuncForPC(uintptr pc) {
    return Δruntime.FuncForPC((uintptr)pc);
}

internal static partial void testRuntimeFuncForPC() {
    var (pc, _, _, _) = Δruntime.Caller(0);
    fmt.Println(runtimeFuncForPC(pc).Name());
}

/*linkname*/ internal static partial nint runtimeCallers(nint skip, slice<uintptr> pcbuf) {
    return Δruntime.GoLinknameCallers(skip, pcbuf);
}

internal static void testRuntimeCallers() {
    var pc = new slice<uintptr>(8);
    nint n = runtimeCallers(0, pc);
    var (f, _) = Δruntime.CallersFrames(pc.slice(0, n)).Next();
    fmt.Println(n > 1, f.Function != ""u8);
}

/*linkname*/ internal static partial nint runtimeCallersRcaller1(nint skip, ж<uintptr> pc, nint len, nint cap) {
    return Δruntime.GoLinknameCallersAt(skip, pc, len, cap);
}

internal static void testRuntimeCallersRcaller1() {
    ref var pc = ref heap(new uintptr(), out var Ꮡpc);
    nint n = runtimeCallersRcaller1(0, Ꮡpc, 1, 1);
    fmt.Println(n, Δruntime.FuncForPC(pc) != nil);
}

internal static void testRuntimeEntersyscallExitsys() {
    runtimeEntersyscall();
    runtimeExitsyscall();
    fmt.Println("ok");
}

} // end main_package
