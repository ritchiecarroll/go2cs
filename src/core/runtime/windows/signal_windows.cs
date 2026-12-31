// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using abi = @internal.abi_package;
using sys = @internal.runtime.sys_package;
using windows = @internal.runtime.syscall.windows_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;
using @internal.runtime.syscall;

partial class runtime_package {

internal static void preventErrorDialogs() {
    var errormode = stdcall(_GetErrorMode);
    stdcall(_SetErrorMode, (uintptr)((uintptr)((uintptr)(errormode | (uintptr)windows.SEM_FAILCRITICALERRORS) | (uintptr)windows.SEM_NOGPFAULTERRORBOX) | (uintptr)windows.SEM_NOOPENFILEERRORBOX));

    // Disable WER fault reporting UI.
    // Do this even if WER is disabled as a whole,
    // as WER might be enabled later with setTraceback("wer")
    // and we still want the fault reporting UI to be disabled if this happens.
    ref var werflags = ref heap(new uintptr(), out var Ꮡwerflags);
    stdcall(_WerGetFlags, windows.CurrentProcess, (uintptr)@unsafe.Pointer.FromBox(Ꮡwerflags));
    stdcall(_WerSetFlags, (uintptr)(werflags | (uintptr)windows.WER_FAULT_REPORTING_NO_UI));
}

// go2cs generated this placeholder — func enableWER is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// in sys_windows_386.s, sys_windows_amd64.s, and sys_windows_arm64.s
internal static partial void exceptiontramp();
internal static partial void firstcontinuetramp();
internal static partial void lastcontinuetramp();
internal static partial void sehtramp();
internal static partial void sigresume();

internal static void initExceptionHandler() {
    var evalᴛ1 = abi.FuncPCABI0(exceptiontramp);
    stdcall(_AddVectoredExceptionHandler, 1, evalᴛ1);
    if (GOARCH == "386"u8) {
        // use SetUnhandledExceptionFilter for windows-386.
        // note: SetUnhandledExceptionFilter handler won't be called, if debugging.
        var evalᴛ2 = abi.FuncPCABI0(lastcontinuetramp);
        stdcall(_SetUnhandledExceptionFilter, evalᴛ2);
    } else {
        var evalᴛ3 = abi.FuncPCABI0(firstcontinuetramp);
        stdcall(_AddVectoredContinueHandler, 1, evalᴛ3);
        var evalᴛ4 = abi.FuncPCABI0(lastcontinuetramp);
        stdcall(_AddVectoredContinueHandler, 0, evalᴛ4);
    }
}

// isAbort returns true, if context r describes exception raised
// by calling runtime.abort function.
//
//go:nosplit
internal static bool isAbort(ж<windows.Context> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var pc = r.PC();
    if (GOARCH == "386"u8 || GOARCH == "amd64"u8) {
        // In the case of an abort, the exception IP is one byte after
        // the INT3 (this differs from UNIX OSes).
        pc--;
    }
    return isAbortPC(pc);
}

// isgoexception reports whether this exception should be translated
// into a Go panic or throw.
//
// It is nosplit to avoid growing the stack in case we're aborting
// because of a stack overflow.
//
//go:nosplit
internal static bool isgoexception(ref windows.ExceptionRecord info, ж<windows.Context> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    // Only handle exception if executing instructions in Go binary
    // (not Windows library code).
    // TODO(mwhudson): needs to loop to support shared libs
    if (r.PC() < firstmoduledata.text || ((r.PC()) is var evalᴛ1 && firstmoduledata.etext < evalᴛ1)) {
        return false;
    }

    // Go will only handle some exceptions.
    switch (info.ExceptionCode) {
    default: {
        return false;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_ACCESS_VIOLATION: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_IN_PAGE_ERROR: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_INT_DIVIDE_BY_ZERO: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_INT_OVERFLOW: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_DENORMAL_OPERAND: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_DIVIDE_BY_ZERO: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_INEXACT_RESULT: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_OVERFLOW: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_UNDERFLOW: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_BREAKPOINT: {
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_ILLEGAL_INSTRUCTION: { // breakpoint arrives this way on arm64
        break;
    }}
    return true;
}

internal static UntypedInt callbackVEH => iota;
internal static UntypedInt callbackFirstVCH => 1;
internal static UntypedInt callbackLastVCH => 2;

// sigFetchGSafe is like getg() but without panicking
// when TLS is not set.
// Only implemented on windows/386, which is the only
// arch that loads TLS when calling getg(). Others
// use a dedicated register.
internal static partial ж<g> sigFetchGSafe();

internal static ж<g> sigFetchG() {
    if (GOARCH == "386"u8) {
        return sigFetchGSafe();
    }
    return getg();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string exceptionDispatchedBelowˢ => ref exceptionDispatchedBelowˢᵇ;
private static readonly @string exceptionDispatchedBelowˢᵇ = "exception dispatched below goroutine stack bottom"u8;
internal static ref readonly @string unknownSigtrampCallbackˢ => ref unknownSigtrampCallbackˢᵇ;
private static readonly @string unknownSigtrampCallbackˢᵇ = "unknown sigtramp callback"u8;

// sigtrampgo is called from the exception handler function, sigtramp,
// written in assembly code.
// Return EXCEPTION_CONTINUE_EXECUTION if the exception is handled,
// else return EXCEPTION_CONTINUE_SEARCH.
//
// It is nosplit for the same reason as exceptionhandler.
//
//go:nosplit
internal static int32 sigtrampgo(ж<windows.ExceptionPointers> Ꮡep, nint kind) {
    ref var ep = ref Ꮡep.DerefOrNull();

    var gp = sigFetchG();
    if (gp == nil) {
        return windows.EXCEPTION_CONTINUE_SEARCH;
    }

    // Windows delivers exceptions on the faulting goroutine's own stack. If the
    // OS wrote past the bottom of that stack, the neighboring goroutine's stack
    // is already corrupted, so crash now instead of running on bad memory.
    if (gp != (~(~gp).m).g0 && (~gp).stack.lo != 0 && sys.GetCallerSP() < (~gp).stack.lo) {
        @throw(exceptionDispatchedBelowˢ);
    }

    Func<ж<windows.ExceptionRecord>, ж<windows.Context>, ж<g>, int32> fn = default;
    switch (kind) {
    case var ᴛ when ᴛ == callbackVEH: {
        fn = exceptionhandler;
        break;
    }
    case var ᴛ when ᴛ == callbackFirstVCH: {
        fn = firstcontinuehandler;
        break;
    }
    case var ᴛ when ᴛ == callbackLastVCH: {
        fn = lastcontinuehandler;
        break;
    }
    default: {
        @throw(unknownSigtrampCallbackˢ);
        break;
    }}

    // Check if we are running on g0 stack, and if we are,
    // call fn directly instead of creating the closure.
    // for the systemstack argument.
    //
    // A closure can't be marked as nosplit, so it might
    // call morestack if we are at the g0 stack limit.
    // If that happens, the runtime will call abort
    // and end up in sigtrampgo again.
    // TODO: revisit this workaround if/when closures
    // can be compiled as nosplit.
    //
    // Note that this scenario should only occur on
    // TestG0StackOverflow. Any other occurrence should
    // be treated as a bug.
    int32 ret = default;
    if (gp != (~(~gp).m).g0) {
        var fnʗ1 = fn;
        var gpʗ1 = gp;
        systemstack([GoFunc("sigtrampgo.func1")] () => {
            ret = fnʗ1(Ꮡep.Value.Record, Ꮡep.Value.Context, gpʗ1);
        });
    } else {
        ret = fn(ep.Record, ep.Context, gp);
    }
    if (ret == windows.EXCEPTION_CONTINUE_SEARCH) {
        return ret;
    }

    // Check if we need to set up the control flow guard workaround.
    // On Windows, the stack pointer in the context must lie within
    // system stack limits when we resume from exception.
    // Store the resume SP and PC in alternate registers
    // and return to sigresume on the g0 stack.
    // sigresume makes no use of the stack at all,
    // loading SP from RX and jumping to RY, being RX and RY two scratch registers.
    // Note that blindly smashing RX and RY is only safe because we know sigpanic
    // will not actually return to the original frame, so the registers
    // are effectively dead. But this does mean we can't use the
    // same mechanism for async preemption.
    if (ep.Context.PC() == abi.FuncPCABI0(sigresume)) {
        // sigresume has already been set up by a previous exception.
        return ret;
    }
    prepareContextForSigResume(ref (ep.Context).DerefOrNull());
    ep.Context.SetSP((~(~(~gp).m).g0).sched.sp);
    var evalᴛ1 = abi.FuncPCABI0(sigresume);
    ep.Context.SetPC(evalᴛ1);
    return ret;
}

// Called by sigtramp from Windows VEH handler.
// Return value signals whether the exception has been handled (EXCEPTION_CONTINUE_EXECUTION)
// or should be made available to other handlers in the chain (EXCEPTION_CONTINUE_SEARCH).
//
// This is nosplit to avoid growing the stack until we've checked for
// _EXCEPTION_BREAKPOINT, which is raised by abort() if we overflow the g0 stack.
//
//go:nosplit
internal static int32 exceptionhandler(ж<windows.ExceptionRecord> Ꮡinfo, ж<windows.Context> Ꮡr, ж<g> Ꮡgp) {
    ref var info = ref Ꮡinfo.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();
    ref var gp = ref Ꮡgp.DerefOrNull();

    if (!isgoexception(ref (Ꮡinfo).DerefOrNull(), Ꮡr)) {
        return windows.EXCEPTION_CONTINUE_SEARCH;
    }

    if (gp.throwsplit || isAbort(Ꮡr)) {
        // We can't safely sigpanic because it may grow the stack.
        // Or this is a call to abort.
        // Don't go through any more of the Windows handler chain.
        // Crash now.
        winthrow(Ꮡinfo, Ꮡr, Ꮡgp);
    }

    // After this point, it is safe to grow the stack.

    // Make it look like a call to the signal func.
    // Have to pass arguments out of band since
    // augmenting the stack frame would break
    // the unwinding code.
    gp.sig = info.ExceptionCode;
    gp.sigcode0 = info.ExceptionInformation[0];
    gp.sigcode1 = info.ExceptionInformation[1];
    gp.sigpc = r.PC();

    // Only push runtime·sigpanic if r.ip() != 0.
    // If r.ip() == 0, probably panicked because of a
    // call to a nil func. Not pushing that onto sp will
    // make the trace look like a call to runtime·sigpanic instead.
    // (Otherwise the trace will end at runtime·sigpanic and we
    // won't get to see who faulted.)
    // Also don't push a sigpanic frame if the faulting PC
    // is the entry of asyncPreempt. In this case, we suspended
    // the thread right between the fault and the exception handler
    // starting to run, and we have pushed an asyncPreempt call.
    // The exception is not from asyncPreempt, so not to push a
    // sigpanic call to make it look like that. Instead, just
    // overwrite the PC. (See issue #35773)
    if (r.PC() != 0 && r.PC() != abi.FuncPCABI0(asyncPreempt)) {
        r.PushCall(abi.FuncPCABI0(sigpanic0), r.PC());
    } else {
        // Not safe to push the call. Just clobber the frame.
        r.SetPC(abi.FuncPCABI0(sigpanic0));
    }
    return windows.EXCEPTION_CONTINUE_EXECUTION;
}

// sehhandler is reached as part of the SEH chain.
//
// It is nosplit for the same reason as exceptionhandler.
//
//go:nosplit
internal static int32 sehhandler(ж<windows.ExceptionRecord> _Δp0, uint64 _Δp1, ж<windows.Context> _Δp2, ж<windows.DISPATCHER_CONTEXT> Ꮡdctxt) {
    ref var dctxt = ref Ꮡdctxt.DerefOrNull();

    var g0 = getg();
    if (g0 == nil || (~(~g0).m).curg == nil) {
        // No g available, nothing to do here.
        return windows.EXCEPTION_CONTINUE_SEARCH_SEH;
    }
    // The Windows SEH machinery will unwind the stack until it finds
    // a frame with a handler for the exception or until the frame is
    // outside the stack boundaries, in which case it will call the
    // UnhandledExceptionFilter. Unfortunately, it doesn't know about
    // the goroutine stack, so it will stop unwinding when it reaches the
    // first frame not running in g0. As a result, neither non-Go exceptions
    // handlers higher up the stack nor UnhandledExceptionFilter will be called.
    //
    // To work around this, manually unwind the stack until the top of the goroutine
    // stack is reached, and then pass the control back to Windows.
    var gp = g0.Value.m.Value.curg;
    var ctxt = dctxt.Ctx();
    ref var @base = ref heap(new uintptr(), out var Ꮡbase);
    ref var sp = ref heap(new uintptr(), out var Ꮡsp);
    for (;;) {
        var evalᴛ1 = ctxt.PC();
        var entry = stdcall(_RtlLookupFunctionEntry, evalᴛ1, (uintptr)@unsafe.Pointer.FromBox(Ꮡbase), 0);
        if (entry == 0) {
            break;
        }
        var evalᴛ2 = ctxt.PC();
        stdcall(_RtlVirtualUnwind, 0, @base, evalᴛ2, entry, (uintptr)ctxt, 0, (uintptr)@unsafe.Pointer.FromBox(Ꮡsp), 0);
        if (sp < (~gp).stack.lo || (~gp).stack.hi <= sp) {
            break;
        }
    }
    return windows.EXCEPTION_CONTINUE_SEARCH_SEH;
}

// It seems Windows searches ContinueHandler's list even
// if ExceptionHandler returns EXCEPTION_CONTINUE_EXECUTION.
// firstcontinuehandler will stop that search,
// if exceptionhandler did the same earlier.
//
// It is nosplit for the same reason as exceptionhandler.
//
//go:nosplit
internal static int32 firstcontinuehandler(ж<windows.ExceptionRecord> info, ж<windows.Context> r, ж<g> gp) {
    if (!isgoexception(ref (info).DerefOrNull(), r)) {
        return windows.EXCEPTION_CONTINUE_SEARCH;
    }
    return windows.EXCEPTION_CONTINUE_EXECUTION;
}

// lastcontinuehandler is reached, because runtime cannot handle
// current exception. lastcontinuehandler will print crash info and exit.
//
// It is nosplit for the same reason as exceptionhandler.
//
//go:nosplit
internal static int32 lastcontinuehandler(ж<windows.ExceptionRecord> Ꮡinfo, ж<windows.Context> Ꮡr, ж<g> gp) {
    ref var info = ref Ꮡinfo.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    if (islibrary || isarchive) {
        // Go DLL/archive has been loaded in a non-go program.
        // If the exception does not originate from go, the go runtime
        // should not take responsibility of crashing the process.
        return windows.EXCEPTION_CONTINUE_SEARCH;
    }

    // VEH is called before SEH, but arm64 MSVC DLLs use SEH to trap
    // illegal instructions during runtime initialization to determine
    // CPU features, so if we make it to the last handler and we're
    // arm64 and it's an illegal instruction and this is coming from
    // non-Go code, then assume it's this runtime probing happen, and
    // pass that onward to SEH.
    if (GOARCH == "arm64"u8 && info.ExceptionCode == windows.EXCEPTION_ILLEGAL_INSTRUCTION && (r.PC() < firstmoduledata.text || ((r.PC()) is var evalᴛ1 && firstmoduledata.etext < evalᴛ1))) {
        return windows.EXCEPTION_CONTINUE_SEARCH;
    }

    winthrow(Ꮡinfo, Ꮡr, gp);
    return 0; // not reached
}

// Always called on g0. gp is the G where the exception occurred.
//
//go:nosplit
internal static void winthrow(ж<windows.ExceptionRecord> Ꮡinfo, ж<windows.Context> Ꮡr, ж<g> Ꮡgp) {
    ref var info = ref Ꮡinfo.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();
    ref var gp = ref Ꮡgp.DerefOrNull();

    var g0 = getg();

    if (Ꮡpanicking.Load() != 0) { // traceback already printed
        exit(2);
    }
    Ꮡpanicking.Store(1);

    // In case we're handling a g0 stack overflow, blow away the
    // g0 stack bounds so we have room to print the traceback. If
    // this somehow overflows the stack, the OS will trap it.
    g0.Value.stack.lo = 0;
    g0.Value.stackguard0 = (~g0).stack.lo + (uintptr)stackGuard;
    g0.Value.stackguard1 = g0.Value.stackguard0;

    var evalᴛ1 = r.PC();
    print((@string)"Exception ", (hex)(uint64)info.ExceptionCode, (@string)" ", (hex)(uint64)info.ExceptionInformation[0], (@string)" ", (hex)(uint64)info.ExceptionInformation[1], (@string)" ", (hex)(uint64)evalᴛ1, (@string)"\n");

    print((@string)"PC=", (hex)(uint64)r.PC(), (@string)"\n");
    if ((~(~g0).m).incgo && Ꮡgp == (~(~g0).m).g0 && (~(~g0).m).curg != nil) {
        if (iscgo) {
            print((@string)"signal arrived during external code execution\n");
        }
        Ꮡgp = g0.Value.m.Value.curg; gp = ref Ꮡgp.DerefOrNull();
    }
    print((@string)"\n");

    g0.Value.m.Value.throwing = throwTypeRuntime;
    (~g0).m.of(m.Ꮡcaughtsig).set(Ꮡgp);

    var (level, _, docrash) = gotraceback();
    if (level > 0) {
        tracebacktrap(r.PC(), r.SP(), r.LR(), Ꮡgp);
        tracebackothers(Ꮡgp);
        dumpregs(ref (Ꮡr).DerefOrNull());
    }

    if (docrash) {
        dieFromException(Ꮡinfo, Ꮡr);
    }

    exit(2);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string unexpectedSignalDuringˢ => ref unexpectedSignalDuringˢᵇ;
private static readonly @string unexpectedSignalDuringˢᵇ = "unexpected signal during runtime execution"u8;
internal static ref readonly @string faultˢ => ref faultˢᵇ;
private static readonly @string faultˢᵇ = "fault"u8;

internal static void sigpanic() {
    var gp = getg();
    if (!canpanic()) {
        @throw(unexpectedSignalDuringˢ);
    }

    switch ((~gp).sig) {
    case var ᴛ when ᴛ == windows.EXCEPTION_ACCESS_VIOLATION || ᴛ == windows.EXCEPTION_IN_PAGE_ERROR: {
        if ((~gp).sigcode1 < 0x1000) {
            panicmem();
        }
        if ((~gp).paniconfault) {
            panicmemAddr((~gp).sigcode1);
        }
        if (inUserArenaChunk((~gp).sigcode1)) {
            // We could check that the arena chunk is explicitly set to fault,
            // but the fact that we faulted on accessing it is enough to prove
            // that it is.
            print((@string)"accessed data from freed user arena ", (hex)(uint64)(~gp).sigcode1, (@string)"\n");
        } else {
            print((@string)"unexpected fault address ", (hex)(uint64)(~gp).sigcode1, (@string)"\n");
        }
        @throw(faultˢ);
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_INT_DIVIDE_BY_ZERO: {
        panicdivide();
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_INT_OVERFLOW: {
        panicoverflow();
        break;
    }
    case var ᴛ when ᴛ == windows.EXCEPTION_FLT_DENORMAL_OPERAND || ᴛ == windows.EXCEPTION_FLT_DIVIDE_BY_ZERO || ᴛ == windows.EXCEPTION_FLT_INEXACT_RESULT || ᴛ == windows.EXCEPTION_FLT_OVERFLOW || ᴛ == windows.EXCEPTION_FLT_UNDERFLOW: {
        panicfloat();
        break;
    }}
    @throw(faultˢ);
}

// Following are not implemented.
internal static void initsig(bool preinit) {
}

internal static void sigenable(uint32 sig) {
}

internal static void sigdisable(uint32 sig) {
}

internal static void sigignore(uint32 sig) {
}

internal static @string signame(uint32 sig) {
    return ""u8;
}

//go:nosplit
internal static void crash() {
    dieFromException(nil, nil);
}

// dieFromException raises an exception that bypasses all exception handlers.
// This provides the expected exit status for the shell.
//
//go:nosplit
internal static void dieFromException(ж<windows.ExceptionRecord> Ꮡinfo, ж<windows.Context> r) {
    ref var info = ref Ꮡinfo.DerefOrNull();

    if (Ꮡinfo == nil) {
        var gp = getg();
        if ((~gp).sig != 0) {
            // Try to reconstruct an exception record from
            // the exception information stored in gp.
            Ꮡinfo = Ꮡ(new windows.ExceptionRecord(
                ExceptionAddress: (~gp).sigpc,
                ExceptionCode: (~gp).sig,
                NumberParameters: 2
            )); info = ref Ꮡinfo.DerefOrNull();
            info.ExceptionInformation[0] = gp.Value.sigcode0;
            info.ExceptionInformation[1] = gp.Value.sigcode1;
        } else {
            // By default, a failing Go application exits with exit code 2.
            // Use this value when gp does not contain exception info.
            Ꮡinfo = Ꮡ(new windows.ExceptionRecord(
                ExceptionCode: 2
            )); info = ref Ꮡinfo.DerefOrNull();
        }
    }
    stdcall(_RaiseFailFastException, (uintptr)Ꮡinfo, (uintptr)r, windows.FAIL_FAST_GENERATE_EXCEPTION_ADDRESS);
}

// gsignalStack is unused on Windows.
partial struct gsignalStack {
}

} // end runtime_package
