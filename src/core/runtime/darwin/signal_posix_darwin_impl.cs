// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - sigenable, sigdisable, sigignore: INSPIRED BY src/runtime/signal_unix.go, Go 1.26.11, funcs sigenable,
//   sigdisable, sigignore. The same install, removal and ignore of OS handlers, over .NET's PosixSignalRegistration.
// - the start-up donor read, the signal map, throwFromSignal, installPosixSignal, InitPosixSignalBridge and the other
//   helpers: original go2cs code. The bridge they stand on.
using System.Collections.Generic;
using System.Runtime.InteropServices;
using go;

// Hand-finished conversion of signal_unix.go's OS-handler-INSTALL layer — sigenable/sigdisable/
// sigignore — over .NET PosixSignalRegistration, the DARWIN flavor of the os/signal bridge
// (docs/phase4/DESIGN-signal-posix-bridge-darwin.md, Q52; the linux flavor and the design of record it
// extends: runtime/linux/signal_posix_impl.cs, DESIGN-signal-posix-bridge.md v2). A DISTINCT basename
// by rule: the L3 layout places one hand-own per logical name only when an emitted principal exists
// and refuses two differing same-basename copies, and `signal_posix` has no principal.
//
// WHY. signal_enable/signal_disable/signal_ignore (sigqueue.go, auto-converted and UNTOUCHED) do the
// sig.wanted/ignored bookkeeping and then call one of these three to reach the kernel. The auto bodies
// install Go's own sigtramp via setsig -> sigaction — and on darwin `setsig` wants
// abi.FuncPCABI0(sigtramp), a program counter for an ASSEMBLY trampoline the kernel would jump to on
// delivery, which no libc body can supply: FuncPCABI0 panics by name there, which is exactly where
// both mac legs of SignalPrimitives died since increment 6 (train 27, exit 2 / stderr 20 / stdout 2).
// The door is the REVERSE direction of every darwin increment before it — the kernel calling INTO
// managed code on an arbitrary thread — and it collides with the CLR's own handler chain. The bridge
// installs no trampoline at all: .NET owns the kernel side and a managed callback makes Go's
// per-delivery decision, on a threadpool thread, never in a signal context.
//
// THE BRIDGE — PERSISTENT registrations carrying Go's sighandler DECISION, exactly the linux v2 shape
// (its header carries the measured history: v1's per-Notify install got the swallows fatally wrong —
// TestStop's pre-Notify SIGUSR1 took the whole host down). Go installs at initsig for every _SigNotify
// signal at PROCESS START and Notify/Stop toggle FORWARDING (sig.wanted), never installation; so the
// bridge registers ONCE, at runtime-assembly load, for the whole mapped set, and the handler decides
// per delivery:
//
//     sigsend(s) delivered   -> ctx.Cancel = true   (wanted: os/signal channel has it)
//     signal_ignored(s)      -> ctx.Cancel = true   (user- or inherited-ignored: swallow)
//     _SigThrow member       -> report, exit 2      (QUIT, ABRT, EMT and SYS; the faults stay the CLR's)
//     _SigKill member        -> dieFromSignal       (die by the signal, as Go does)
//     otherwise              -> ctx.Cancel = true   (_SigNotify-only: swallow, like Go)
//
// WHAT DIFFERS FROM LINUX, clause by clause (the design's §3 table): the NUMBER MAP is darwin's
// (USR1 30, USR2 31, CHLD 20, CONT 19, WINCH 28, INFO 29, and since increment 9 the job-control trio
// TSTP 18, TTIN 21, TTOU 22 — defs_darwin_amd64.cs; HUP/INT/QUIT/TERM share the classic numbers);
// the _SigKill/_SigThrow SETS are read from signal_darwin.go's sigtable
// (kill = HUP, INT, TERM; throw = QUIT, ABRT, EMT, SYS); the INHERITED-DISPOSITION SEED
// is read through increment 6's real sigaction body (GoSigactionQuery — the 16-byte darwin mirror,
// the handler word 1 == SIG_IGN) instead of a raw 160-byte glibc P/Invoke; and ensureSigM /
// pthread_sigmask (increment 5) are elided the same way, because the registration owns its own
// thread and mask. The install side of increment 6's sigaction serves the bridge since increment 9
// (the restore after an Ignore, below) and stays the truth for dieFromSignal's setsig(sig, _SIG_DFL)
// — the SIGPIPE death path, where darwin is AHEAD of linux (§3.4).
//
// INCREMENT 9 (Q64's darwin half, 2026-09-05 — ONE RULE with the linux flavour, C1's Q64): Go's
// Ignore is a KERNEL disposition. sigignore's first form only guaranteed the registration and let
// the handler swallow — a managed cancel that the kernel never consults at tcsetpgrp (the
// job-control mute-hang class) and that no exec'd child inherits, where Go's setsig(sig, _SIG_IGN)
// is both. It now installs the kernel SIG_IGN through the signal(2) P/Invoke below FOR THE
// CLR-FREE CLASS ONLY — the mapped signals no CLR handler owns (sigIsKernelIgnorable: SIGUSR2 and
// the job-control trio here; USR1/USR2 and the trio on linux, darwin's class differing by the one
// member SIGUSR1, the CLR's activation-injection signal on this platform) — because a kernel
// SIG_IGN on a CLR-owned signal would clobber a live CLR handler, the same fact that keeps SIGCHLD
// out of the eager set. The CLR-owned set keeps the swallow model, and its RESIDUAL is stated
// rather than left implicit: a child exec'd while such a signal is Ignore'd inherits SIG_DFL,
// where Go's child inherits SIG_IGN. For the class, the SIG_IGN is installed after SAVING the
// sigaction it displaces (.NET's own SA_SIGINFO handler for a registered signal; SIG_DFL or the
// inherited disposition for one not yet registered), and sigenable — Go's Notify, the ONLY call
// that undoes an Ignore: Reset does not, sigdisable reaches the kernel solely in its
// !sigInstallGoHandler arm — puts that sigaction back verbatim through increment 6's install arm
// before the registration is guaranteed, so .NET's handler is live again with its flags (the
// linux flavour reinstalls through its ignored-mask and a SIG_DFL clear before Create: the same
// contract, one mechanism per flavour, stated). The map gains the job-control trio (SIGTSTP 18,
// SIGTTIN 21, SIGTTOU 22), which Go's initsig deliberately skips (_SigDefault) and Notify installs
// on demand — the on-demand path sigenable already is. The unmapped residual is unchanged.
//
// 2026-12-26, the linux flavour's amendment of that day (DESIGN-signal-posix-bridge.md), in darwin's numbers: every signal
// that .NET lets a program register is mapped; an inherited ignore is kept for SIGHUP and SIGINT alone; a signal whose
// Create installed nothing takes .NET's handler on loan (armSignal); and a child starts with what a Go parent would give it
// (signal_heldIgnored, signal_spawn). The kernel's own ignore now serves every mapped signal the CLR has no use for, and the
// residual that increment 9 states above, a child of the CLR-owned set, is left for SIGUSR1 alone.
//
// THE RESIDUAL: the synchronous faults the CLR owns (SIGILL, SIGTRAP, SIGBUS, SIGFPE, SIGSEGV), and SIGKILL and SIGSTOP,
// which nothing can catch. SIGPROF is caught and dropped, and SIGPIPE is left to the CLR's SIG_IGN: Go's handler drops the
// SIGPIPE of the kernel on this platform (sigfwdgo, golang.org/issue/33384), and a Notify sees the one that runtime.sigpipe
// sends itself for a write to a broken standard output or error. The DISPOSITION LOG of §2.3
// — the set of signals whose inherited handler is neither SIG_DFL nor SIG_IGN, i.e. the CLR's own
// catches — is written to stderr ONCE at init ONLY under GO2CS_SIGNAL_DISPOSITION_LOG=1: an
// unconditional line would put a byte on every converted program's stderr and break the very
// behavioral-stderr acceptance (stderr 0) the bridge is measured by. That gating is a stated
// refinement of the design, not a deviation from what it asks for.
//
// PLACEMENT. The three names are registered goosLinuxDarwin in manualConversionFuncs
// (manualTypeOperations.go), so a darwin -stdlib emission drops the auto bodies to placeholders and
// this file supplies them; the other ~1,400 lines of signal_unix.cs keep reconverting. Shared logic
// becomes a flat core file only AFTER this second flavor is measured (COORD 493a41bf7), not before.
[module: GoManualConversion]

namespace go;

using System;
using System.Diagnostics;
using System.Text;
using go.golib;
using atomic = @internal.runtime.atomic_package;
using @internal;
using @internal.runtime;

partial class runtime_package
{
    // The persistent registrations, keyed by system signal number. Created at module init for the
    // whole mapped set and NEVER disposed — Go never uninstalls its runtime handler either. The lock
    // guards the once-only install against a converted caller reaching signal_enable concurrently.
    private static readonly object s_sigPosixLock = new object();
    private static readonly Dictionary<int, PosixSignalRegistration> s_sigPosixRegs = new Dictionary<int, PosixSignalRegistration>();

    // libc signal(2), used to clear an inherited SIG_IGN so .NET will install its handler and — since
    // increment 9 — to install Go's Ignore as the KERNEL disposition. SIG_DFL is the null handler on
    // darwin as on linux; SIG_IGN is 1.
    private static readonly IntPtr SIG_DFL = IntPtr.Zero;
    private static readonly IntPtr SIG_IGN = (IntPtr)1;
    [DllImport("libc", EntryPoint = "signal", SetLastError = true)]
    private static extern IntPtr sys_signal(int signum, IntPtr handler);

    // The dispositions this process INHERITED, snapshotted at module init before anything repaints
    // them — the bridge's fwdSig: Go's sigdisable RESTORES the pre-Go disposition when the handler is
    // no longer needed, so a post-Stop SIGHUP under nohup lands on the restored SIG_IGN and the
    // process survives (TestNohup's shape). sig.ignored cannot carry this fact through a Notify
    // (signal_enable clears the bit, correctly), so the handler's die decision consults the snapshot.
    private static uint s_inheritedIgnoredMask;

    // The signals a Notify caught last: set by sigenable, cleared by sigignore, and by sigdisable for a signal whose
    // inherited SIG_IGN it restores. handlingSig cannot say this: sigdisable clears it here for every signal.
    private static uint s_notifiedMask;

    // Go respects an inherited SIG_IGN for SIGHUP and SIGINT alone (sigInstallGoHandler): it installs its handler over
    // that of any other signal at start-up, so a program started with SIGTERM ignored still dies by SIGTERM.
    private static bool sigKeepsInheritedIgnore(uint32 sig) => sig is sigHUP or sigINT && ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0;

    // The signals with _SigDefault in Go's table, whose disposition initsig leaves as it is until a Notify.
    private static bool sigUntouchedAtStartup(uint32 sig) => sig is sigCONT or sigTSTP or sigTTIN or sigTTOU;

    // signal_heldIgnored reports whether a Go process in this state holds sig at SIG_IGN: exec keeps that disposition and
    // resets every other one, so syscall gives a child exactly these. The bridge's own kernel disposition does not answer
    // it: it swallows an ignored SIGHUP in a handler, and .NET ignores SIGPIPE. Nor does sig.ignored alone: signal.Ignore() marks
    // every number, SIGKILL too, and sigignore leaves the ones without _SigNotify, and SIGPROF, as they are.
    public static bool signal_heldIgnored(uint32 sig) =>
        signal_ignored(sig) && sig != _SIGPROF && (sigtable[(nint)sig].flags & (int32)_SigNotify) != 0 ||
        ((s_notifiedMask >> (int)sig) & 1) == 0 && ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0 && (sigKeepsInheritedIgnore(sig) || sigUntouchedAtStartup(sig));

    /// <summary>
    /// Runs <paramref name="start"/>, which starts a child or replaces this process, with every signal ignored that a Go process
    /// in this state ignores, and answers what it answers. The argument it gets is the set of signals, a signal's bit being its
    /// number, that this process ignores and Go does not.
    /// </summary>
    /// <remarks>
    /// posix_spawn can set a signal to its default in the child and to nothing else, and a child inherits SIG_IGN only from the
    /// kernel's disposition of its parent. So a signal that the program ignores and the bridge swallows in a handler becomes the
    /// kernel's to ignore, as Go's own Ignore makes it, and stays so until a Notify. It does not go back after the call: macOS stores a new
    /// disposition without the lock that a delivery holds, and a delivery that finds SIG_IGN in the handler's place jumps to address
    /// 1. One change for an Ignore is what Go risks too; one for every child is not. SIGUSR1 is left as it is: the CLR suspends its
    /// threads by it. The lock keeps a Notify of another goroutine out until the child has started.
    /// </remarks>
    public static int signal_spawn(Func<uint, int> start)
    {
        lock (s_sigPosixLock)
        {
            uint onlyIgnoredHere = 0;

            for (int sig = 1; sig <= 31; sig++)
            {
                if (sig is 9 or 17)
                    continue;       // SIGKILL and SIGSTOP have one disposition

                bool ignored = GoSigactionQuery(sig).handler == 1;
                bool held = signal_heldIgnored((uint32)sig);

                if (ignored && !held)
                {
                    onlyIgnoredHere |= 1u << sig;
                }
                else if (held && !ignored && sig != sigUSR1)
                {
                    ignoreAtKernel((uint32)sig);
                }
            }

            return start(onlyIgnoredHere);
        }
    }

    // The signals whose KERNEL disposition this bridge set to SIG_IGN on Go's behalf (sigignore), and
    // the sigaction each displaced, put back verbatim by sigenable — Go's fwdSig discipline applied
    // to the one handler the bridge cannot reinstall by itself, .NET's own. Both under s_sigPosixLock.
    private static uint s_kernelIgnoredMask;
    private static readonly (ulong handler, uint32 mask, int32 flags)[] s_displacedActions = new (ulong, uint32, int32)[32];

    // .NET's START-UP THREE, and the handler the bridge borrows for them (2026-11-08) -- the linux flavour's
    // fix, darwin's numbers and increment 6's typed sigaction arms. dotnet/dotnet 0427b9abbead (the 10.0.14
    // source), src/runtime/src/native/libs/System.Native/pal_signal.c: InitializeSignalHandlingCore installs
    // SIGINT, SIGQUIT and SIGCONT at START-UP (HAS_CONSOLE_SIGNALS), and InstallSignalHandler, finding SIG_IGN,
    // marks the signal installed and returns without installing, so no later PosixSignalRegistration.Create
    // installs it either. Clearing an inherited SIG_IGN on one of these left SIG_DFL with no handler: the
    // process died by (or never received) the signal it Notified for, and an inherited-ignored SIGINT killed
    // it even without a Notify, where Go (initsig) keeps that ignore until Notify. Measured on linux by strace
    // (the 1.26.10.3 re-bank's os/signal host); the guard is System.Native's, shared by both flavours. So:
    // installPosixSignal keeps these three's inherited SIG_IGN; sigenable ARMS one that was born ignored with
    // .NET's own SignalHandler, its sigaction copied from a signal .NET did install (two donors must agree);
    // sigdisable puts an armed SIGINT's kernel SIG_IGN back (Go's fwdSig restore). See the linux flavour's
    // block for the delivery path through .NET's pipe and worker.
    // 2026-12-26: the same loan serves every signal whose Create installed nothing, which the kernel's own disposition says
    // (armSignal): SIGQUIT at start-up, which Go catches whatever it inherited, and a SIGABRT that has been handled once.
    private static bool sigNetDecidesAtStartup(uint32 sig) => sig == sigINT || sig == sigQUIT || sig == sigCONT;

    // Why the last arm was refused, or null. Under s_sigPosixLock.
    private static string? s_armRefusal;

    // The donors: eagerly registered, none of them the CLR PAL's (SIGTERM may be; SIGUSR1 is its activation-
    // injection signal on this platform) and none of the start-up three.
    private static readonly int[] s_signalHandlerDonors = { sigUSR2, sigWINCH, sigHUP, sigXCPU, sigVTALRM };
    private const int SA_SIGINFO_DARWIN = 0x40;

    // When at least two donors hold the SAME SA_SIGINFO handler, returns that sigaction; the detail names
    // every donor's reading either way.
    private static bool readAgreeingDonor(out (ulong handler, uint32 mask, int32 flags) agreed, out string detail)
    {
        StringBuilder readings = new StringBuilder();
        agreed = default;
        int agreeing = 0;

        foreach (int donor in s_signalHandlerDonors)
        {
            (ulong handler, uint32 mask, int32 flags) action;
            try
            {
                // Of a donor that the program ignores, .NET's handler is the one ignoreAtKernel put away.
                action = ((s_kernelIgnoredMask >> donor) & 1) != 0 ? s_displacedActions[donor] : GoSigactionQuery(donor);
            }
            catch
            {
                readings.Append(donor).Append(":unreadable ");
                continue;
            }

            bool siginfo = (action.flags & SA_SIGINFO_DARWIN) != 0;
            readings.Append(donor).Append(":0x").Append(action.handler.ToString("x")).Append(siginfo ? "/siginfo " : "/plain ");

            if (action.handler == 0 || action.handler == 1 || !siginfo)
                continue;

            if (agreeing == 0)
            {
                agreed = action;
                agreeing = 1;
            }
            else if (action.handler == agreed.handler)
            {
                agreeing++;
            }
            else
            {
                detail = "donors disagree: " + readings.ToString().TrimEnd();
                return false;
            }
        }

        detail = (agreeing >= 2 ? "agreeing donors: " : "fewer than two agreeing donors: ") + readings.ToString().TrimEnd();
        return agreeing >= 2;
    }

    // armSignal (under s_sigPosixLock) installs .NET's SignalHandler on a registered signal that .NET left without one.
    // A refusal leaves the disposition as it is and is never silent.
    private static void armSignal(uint32 sig)
    {
        try
        {
            if (GoSigactionQuery((int)sig).handler > 1)
                return;

            if (!readAgreeingDonor(out (ulong handler, uint32 mask, int32 flags) donor, out string detail))
            {
                s_armRefusal = "signal " + sig + ": " + detail;
                Console.Error.WriteLine("[go2cs] signal bridge: signal " + sig + " is ignored and .NET installs no handler for it after start-up; Notify cannot deliver it (" + detail + ")");
                return;
            }

            GoSigactionInstall((int)sig, donor.handler, donor.mask, donor.flags);
        }
        catch (Exception ex)
        {
            s_armRefusal = "signal " + sig + ": sigaction failed: " + ex.Message;
            Console.Error.WriteLine("[go2cs] signal bridge: signal " + sig + " is ignored and installing .NET's handler for it failed; Notify cannot deliver it");
            return;
        }

        s_armRefusal = null;
    }

    // TEST SEAM: whether this process started with sig ignored. signal_ignored says so for SIGHUP and SIGINT alone, as in Go.
    public static bool GoInheritedIgnoredProbe(uint32 sig) => ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0;

    // TEST SEAM (GolibTests is outside runtime's InternalsVisibleTo grant): the donors' agreement on THIS
    // runtime, and the last arm refusal, if any.
    public static (bool Agree, string Detail, string? LastRefusal) GoSignalHandlerDonorProbe()
    {
        lock (s_sigPosixLock)
        {
            bool agree = readAgreeingDonor(out _, out string detail);
            return (agree, detail, s_armRefusal);
        }
    }

    // Darwin's signal numbers (defs_darwin_amd64.cs), the classic asynchronous range this bridge maps.
    // Named .NET members are translated by the runtime; a POSITIVE value rides .NET's raw-number
    // pass-through (the linux bridge's measured residual note: the enum members are NEGATIVE, a
    // positive value is the platform number).
    private const int sigHUP = 1, sigINT = 2, sigQUIT = 3, sigABRT = 6, sigEMT = 7, sigSYS = 12,
                      sigALRM = 14, sigTERM = 15, sigURG = 16, sigTSTP = 18, sigCONT = 19, sigCHLD = 20,
                      sigTTIN = 21, sigTTOU = 22, sigIO = 23, sigXCPU = 24, sigXFSZ = 25, sigVTALRM = 26,
                      sigPROF = 27, sigWINCH = 28, sigINFO = 29, sigUSR1 = 30, sigUSR2 = 31;

    // The signals whose Ignore is the kernel's SIG_IGN: every mapped one that the CLR installs no handler of its own on
    // at its start, so SIG_IGN cannot clobber a live CLR install. SIGCHLD is one: under SIG_IGN the kernel reaps every
    // child and a wait answers ECHILD, as in Go. darwin's class differs from the linux flavour's by ONE member, because
    // SIGUSR1 is the CLR's activation-injection signal here (coreclr pal/src/exception/signal.cpp: INJECT_ACTIVATION_SIGNAL
    // is SIGRTMIN where defined and SIGUSR1 where not, and darwin defines no SIGRTMIN; installed at PAL init, accepting the
    // process's own activations) — a kernel SIG_IGN there would discard the runtime's GC-suspension activations. HUP, INT,
    // QUIT, TERM, CONT, WINCH and USR1 keep the swallow model.
    //
    // THE FOUR CLASSIC SIGNALS ARE NOT ONE CLASS. This comment used to gloss HUP/INT/QUIT/TERM as
    // "the PAL's console and exit handlers"; that grouping is measured WRONG on linux (.NET
    // 10.0.11, /proc/self/status SigCgt — the kernel's own caught-signal mask, read directly and
    // hand-decoded rather than inferred). The caught set is built in STAGES, so reading it once
    // cannot tell "the CLR does not own this signal" from "the CLR has not installed it yet":
    //
    //     before any managed Console use    INT QUIT TERM (+ the synchronous faults)
    //     after Console initialisation      + CONT   — the terminal reinit named above
    //     after the first Process reap      + CHLD   — the reaping named above
    //
    // The reaping and terminal reasons above are therefore CONFIRMED, each by the stage that
    // installs it. HUP is caught at NO stage the probe reached: INT/QUIT/TERM are PAL-init
    // handlers and HUP is not one of them, so on linux it keeps the swallow model with no measured
    // CLR owner at all. It stays OUT of the CLR-free class regardless, because "not observed
    // caught" is not "measured CLR-free" — widening the class is a measurement, and on the linux
    // flavour it is C1's Q64 call, not an inference drawn here. WINCH is likewise unobserved, but
    // that probe ran with no controlling terminal and so cannot speak to it. Darwin's own caught
    // set is UNMEASURED (no mac leg): the linux reading is recorded beside the darwin claim rather
    // than used to correct darwin by analogy.
    private static bool sigIsKernelIgnorable(uint32 sig)
        => MapPosixSignal(sig) is not null && !((int)sig is sigHUP or sigINT or sigQUIT or sigTERM or sigCONT or sigWINCH or sigUSR1);

    // MapPosixSignal maps a darwin signal number to the .NET PosixSignal value that carries it, or
    // null for the residual.
    private static PosixSignal? MapPosixSignal(uint32 sig)
    {
        // The PosixSignal members below are unsupported on windows (CA1416); this file is darwin-only, so
        // the guard is never taken at run time and answers the unmapped value if it ever were.
        if (OperatingSystem.IsWindows())
            return null;

        switch ((int)sig)
        {
            case sigHUP:   return PosixSignal.SIGHUP;
            case sigINT:   return PosixSignal.SIGINT;
            case sigQUIT:  return PosixSignal.SIGQUIT;
            case sigTERM:  return PosixSignal.SIGTERM;
            case sigTSTP:  return PosixSignal.SIGTSTP;   // job-control trio: on demand only (Go's _SigDefault)
            case sigCONT:  return PosixSignal.SIGCONT;
            case sigCHLD:  return PosixSignal.SIGCHLD;
            case sigTTIN:  return PosixSignal.SIGTTIN;
            case sigTTOU:  return PosixSignal.SIGTTOU;
            case sigWINCH: return PosixSignal.SIGWINCH;

            // By raw platform number; EMT and INFO are darwin's own.
            case sigABRT or sigEMT or sigSYS or sigALRM or sigURG or sigIO or sigXCPU or sigXFSZ or sigVTALRM
              or sigPROF or sigINFO or sigUSR1 or sigUSR2:
                return (PosixSignal)(int)sig;
            default:       return null;
        }
    }

    // Whether an UNWANTED, un-ignored delivery of sig kills the process — Go's _SigKill, read from
    // signal_darwin.go's sigtable: HUP/INT/TERM die; USR1/USR2/CHLD/CONT/WINCH/INFO and the
    // job-control trio TSTP/TTIN/TTOU are _SigNotify(+_SigIgn/_SigDefault) and are swallowed — for
    // the trio exactly Go's installed handler, which returns on an unwanted delivery: initsig never
    // installs it (so before a Notify the kernel default, stop, applies — and so it does here, the
    // trio being absent from the eager set), and after a Notify Go keeps it, as the registration
    // is kept.
    private static bool sigDiesByDefault(uint32 sig)
    {
        switch ((int)sig)
        {
            case sigHUP:
            case sigINT:
            case sigTERM:
                return true;
            default:
                return false;
        }
    }

    // Go's _SigThrow disposition (signal_darwin.go), without the synchronous faults, which the CLR owns. Under the
    // default GOTRACEBACK the runtime prints the traceback and reaches exit(2) — an EXITED process with status 2, which
    // is what os/exec's TestWaitInterrupt/SIGQUIT asserts.
    private static bool sigThrowsByDefault(uint32 sig)
    {
        return (int)sig is sigQUIT or sigABRT or sigEMT or sigSYS;
    }

    // The report Go writes before exiting on an unwanted _SigThrow, in the TRUTHFUL HALF the managed
    // runtime can produce (the linux bridge's ruling, 2026-08-28): the frames of the thread doing the
    // capturing — .NET's signal-dispatch thread, NOT a goroutine, and the header says so — the live
    // goroutine count the registry genuinely knows, and the goroutines whose stacks cannot be walked
    // declared MISSING rather than reconstructed. The dump is best effort; the exit status is not.
    private static void throwFromSignal(uint32 sig)
    {
        try
        {
            StringBuilder report = new();

            // Go's own text for this signal, then the BLANK line its traceback follows.
            report.Append(sigtable[(nint)sig].name.ToString()).Append("\n\n");
            report.Append("goroutine (signal handler) [running]:\n");
            appendGoFrames(report, new StackTrace(fNeedFileInfo: true));

            int live = Goroutine.Count;

            if (live > 0)
            {
                report.Append("[go2cs] ").Append(live)
                      .Append(live == 1 ? " goroutine was live; " : " goroutines were live; ")
                      .Append("the managed runtime cannot capture another thread's stack\n")
                      .Append("        in-process, so their frames are absent rather than reconstructed.\n");
            }

            Console.Error.Write(report.ToString());
            Console.Error.Flush();
        }
        catch
        {
            // Nothing further can be said; the exit below is the part that must happen.
        }

        global::go.golib.MainExit.Exit(2);
    }

    // installPosixSignal (called under s_sigPosixLock) creates the PERSISTENT registration for sig
    // if it does not exist yet. Go's signal.Notify OVERRIDES an inherited SIG_IGN (setsig installs
    // unconditionally); .NET's PosixSignalRegistration RESPECTS it and won't install a handler for a
    // signal it saw ignored, so an INHERITED SIG_IGN — and ONLY that — is cleared to SIG_DFL first.
    // The guard is load-bearing (the linux bridge measured it under strace): .NET installs its own
    // native handlers for the signals it tracks and refcounts its per-signal enable, so an
    // UNCONDITIONAL signal(sig, SIG_DFL) clobbers a live .NET install and the Create that follows is
    // a native no-op. CORRECTED 2026-11-08: the clear serves only a signal .NET installs LAZILY, at
    // its first Create; .NET's start-up three (SIGINT, SIGQUIT, SIGCONT) were decided at start-up from
    // the inherited SIG_IGN and get nothing after the clear, so for them the clear turned "ignored" into
    // "dies" -- see sigNetDecidesAtStartup. Their ignore is now kept until a Notify arms them. Module
    // init has already seeded sig.ignored from the same read, so nothing observable is lost: an
    // inherited-ignored SIGHUP keeps surviving (the handler swallows via signal_ignored) exactly as
    // under Go.
    private static void installPosixSignal(uint32 sig, PosixSignal ps)
    {
        int key = (int)sig;
        if (s_sigPosixRegs.ContainsKey(key))
        {
            return;
        }
        uint32 s = sig;
        // Not for .NET's start-up three: .NET decided those at start-up and will install nothing after the
        // clear, so it would turn an inherited ignore into a death (sigNetDecidesAtStartup, 2026-11-08).
        if (((s_inheritedIgnoredMask >> (int)sig) & 1) != 0 && !sigNetDecidesAtStartup(sig))
        {
            sys_signal((int)sig, SIG_DFL);
        }
        s_sigPosixRegs[key] = PosixSignalRegistration.Create(ps, ctx =>
        {
            setSignalMask(SIG_SETMASK_MASK, s_startSignalMask);

            if (s == sigABRT)
            {
                rearmAbort();
            }
            if (s == _SIGPROF)
            {
                ctx.Cancel = true;      // Go's handler takes a profile sample; a Notify never sees it
            }
            else if (sigsend(s))
            {
                ctx.Cancel = true;      // wanted: delivered to the os/signal queue
            }
            else if (signal_ignored(s))
            {
                ctx.Cancel = true;      // user- or inherited-ignored: swallow
            }
            else if (sigThrowsByDefault(s))
            {
                // Unwanted _SigThrow: Go does NOT die by this signal -- it reports and exits 2.
                // Cancel=true because THIS process owns the death.
                ctx.Cancel = true;
                throwFromSignal(s);
            }
            else if (sigDiesByDefault(s) && !sigKeepsInheritedIgnore(s))
            {
                // Unwanted _SigKill: die by the signal, like Go. Not ctx.Cancel = false: .NET would put back the
                // disposition it found, which is SIG_IGN for a SIGTERM that the process started with ignored.
                ctx.Cancel = true;
                dieFromSignal(s);
            }
            else
            {
                // Unwanted _SigNotify-only, or a _SigKill signal the process was born ignoring
                // (Go restores that inherited SIG_IGN on Stop — fwdSig): swallow, like Go.
                ctx.Cancel = true;
            }
        });
    }

    // SIGABRT sent from outside. .NET's handler calls the CLR's own after noting the signal, and that one sets SIG_DFL and
    // returns, taking the signal for its own abort: without this the next would end the process. An abort of the CLR's never
    // gets here: it sets SIG_DFL first.
    private static void rearmAbort()
    {
        lock (s_sigPosixLock)
        {
            if (((s_kernelIgnoredMask >> sigABRT) & 1) == 0)
                armSignal(sigABRT);
        }
    }

    // The registrations at start-up run with the signals blocked, so that .NET's signal thread, which starts with the first
    // and takes the mask of its creator, is never interrupted while its own pipe is full: linux/signal_posix_impl.cs says why.
    // Left open: the signals of a fault in the thread's own code (4, 5, 7, 8, 10, 11, 12), and SIGUSR1 (30), by which the CLR
    // stops a thread on macOS.
    private const uint SignalsOfAThreadsOwn = 1u << 3 | 1u << 4 | 1u << 6 | 1u << 7 | 1u << 9 | 1u << 10 | 1u << 11 | 1u << 29;
    private const int SIG_BLOCK_MASK = 1;
    private const int SIG_SETMASK_MASK = 3;

    // Returns its error number, not errno; sigset_t is 32 bits.
    [DllImport("libc", EntryPoint = "pthread_sigmask")]
    private static extern unsafe int sys_pthread_sigmask(int how, uint* set, uint* old);

    // The mask the process started with: a thread that .NET's signal thread starts, to hand a signal over, takes this one again.
    private static uint s_startSignalMask;

    private static unsafe uint setSignalMask(int how, uint mask)
    {
        uint old = 0;
        sys_pthread_sigmask(how, &mask, &old);
        return old;
    }

    // Seeds runtime.sig.ignored with the dispositions this process INHERITED, the way Go's initsig
    // does (getsig(i) == _SIG_IGN -> sigInitIgnored(i)) — read through increment 6's sigaction body,
    // the 16-byte darwin mirror, never a raw struct — then installs the persistent registrations for
    // the mapped set: Go's initsig moment, at runtime-assembly load. Seeding MUST precede installing,
    // because installing clears an inherited SIG_IGN disposition to let .NET take the signal.
    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void InitPosixSignalBridge()
    {
        if (!OperatingSystem.IsMacOS())
            return;

        StringBuilder? caught = Environment.GetEnvironmentVariable("GO2CS_SIGNAL_DISPOSITION_LOG") == "1" ? new StringBuilder() : null;

        // The classic asynchronous range. 9/17 are SIGKILL/SIGSTOP on darwin (their dispositions
        // cannot differ from default).
        for (int signum = 1; signum <= 31; signum++)
        {
            if (signum == 9 || signum == 17)
                continue;

            // SIGPIPE (13) is never seeded, for the two reasons the linux flavour's seed records. Go's own
            // initsig seeds only the signals it declines to handle (sigInstallGoHandler respects an inherited
            // SIG_IGN for SIGHUP and SIGINT alone) and installs its handler on SIGPIPE whatever it inherited,
            // so a Go program started with SIGPIPE ignored still dies on EPIPE to stdout or stderr. And the
            // SIG_IGN this read would see is not the parent's anyway: the CLR sets it at startup, before any
            // managed code (measured on linux 2026-09-26; C1's darwin disposition map reads PIPE ignored), so
            // seeding it made runtime.sigpipe return at signal_ignored in EVERY converted darwin process and
            // dieFromSignal never ran: os's TestStdPipe child exited 0 after its EPIPE to fd 1/2, on both mac
            // RIDs at 233420f422, where Go's dies by SIGPIPE.
            if (signum == 13)
                continue;

            ulong handler;
            try
            {
                (handler, _, _) = GoSigactionQuery(signum);
            }
            catch
            {
                // Defensive: an unreadable disposition just leaves that signal reported non-ignored,
                // which is where the mask already was.
                continue;
            }

            if (handler == 1)
            {
                s_inheritedIgnoredMask |= 1u << signum;

                if (sigKeepsInheritedIgnore((uint32)signum))
                    sigInitIgnored((uint32)signum);

                // Go's handler ends the ignore of SIGCHLD, under which the kernel reaps every child and a wait
                // finds none. The bridge has no handler for it (below); its default lets a wait find the child.
                if (signum == sigCHLD)
                    sys_signal(signum, SIG_DFL);
            }
            else if (handler != 0 && caught is not null)
            {
                caught.Append(caught.Length == 0 ? "" : " ").Append(signum);
            }
        }

        if (caught is not null)
        {
            // The design's §2.3 log: the CLR's own catches, so the mac runners STATE their map.
            Console.Error.WriteLine("[go2cs] darwin signal bridge: inherited handlers on {" + caught + "}; inherited SIG_IGN mask 0x" + s_inheritedIgnoredMask.ToString("x"));
        }

        s_startSignalMask = setSignalMask(SIG_BLOCK_MASK, ~SignalsOfAThreadsOwn);

        lock (s_sigPosixLock)
        {
            // SIGCHLD is deliberately ABSENT from the eager set, for the linux bridge's measured
            // reason (an eager SIGCHLD registration raced the CLR's own reaping under os/exec spawn
            // storms and segfaulted in runtime frames); its default action IS ignore, so eager swallow
            // and kernel default are indistinguishable, and signal.Notify(SIGCHLD) still installs on
            // demand through sigenable. SIGINFO, SIGURG and SIGIO are left to on-demand for the same reason
            // (_SigIgn by default), and the job-control three because Go too leaves them alone until a Notify. The kernel's default for the others is to end the
            // process, which Go's handler does not.
            foreach (uint32 sig in new uint32[] { sigHUP, sigINT, sigQUIT, sigABRT, sigEMT, sigSYS, sigALRM, sigTERM, sigCONT, sigXCPU, sigXFSZ, sigVTALRM, sigPROF, sigWINCH, sigUSR1, sigUSR2 })
            {
                PosixSignal? ps = MapPosixSignal(sig);
                if (ps is not null)
                {
                    installPosixSignal(sig, ps.Value);
                }
            }

            // Go catches SIGQUIT whatever it inherited: `kill -QUIT` on a program a script started with `&` prints the
            // goroutines. .NET installed nothing (sigNetDecidesAtStartup).
            armSignal(sigQUIT);
        }

        setSignalMask(SIG_SETMASK_MASK, s_startSignalMask);
    }

    // sigenable enables the Go signal handler to catch the signal sig.
    // It is only called while holding the os/signal.handlers lock,
    // via os/signal.enableSignal and signal_enable. The persistent registration already exists for
    // the mapped set; this merely guarantees it (idempotent) and keeps handlingSig's book. The
    // wanted-bit the caller just set is what flips the handler's decision to delivery.
    internal static void sigenable(uint32 sig)
    {
        if (sig >= (uint32)len(sigtable))
        {
            return;
        }
        // SIGPROF is handled specially for profiling.
        if (sig == _SIGPROF)
        {
            return;
        }
        var t = Ꮡsigtable.at<sigTabT>((nint)(sig));
        if ((int32)((~t).flags & (int32)_SigNotify) != 0)
        {
            PosixSignal? ps = MapPosixSignal(sig);
            if (ps is null)
            {
                return; // residual: no honest .NET carrier — stays disclosed
            }
            lock (s_sigPosixLock)
            {
                // Notify undoes an Ignore (Go's sigenable installs over the SIG_IGN sigignore left):
                // put back the sigaction the kernel SIG_IGN displaced — .NET's own handler, flags
                // and all, which signal(2) could not reinstall — BEFORE the registration is
                // guaranteed, so a first-time Create sees SIG_DFL rather than our SIG_IGN.
                restoreDisplacedDisposition(sig);
                atomic.Cas(ᏑhandlingSig.at<uint32>((nint)(sig)), 0, 1);
                s_notifiedMask |= 1u << (int)sig;
                installPosixSignal(sig, ps.Value);
                // Go's Notify installs over an inherited SIG_IGN; for .NET's start-up three only the borrowed
                // handler can.
                armSignal(sig);
            }
        }
    }

    // sigdisable disables the Go signal handler for the signal sig.
    // It is only called while holding the os/signal.handlers lock,
    // via os/signal.disableSignal and signal_disable. Kernel-side this is a deliberate NO-OP: Go
    // never uninstalls its runtime handler either — Stop/Reset semantics live entirely in the
    // wanted-bit the caller just cleared, which routes the next delivery to the handler's default
    // decision (die for the _SigKill set, swallow otherwise), Go's default-handling-after-Reset.
    // An Ignore is not undone here either: Go's Reset leaves sigignore's SIG_IGN in the kernel
    // (sigdisable reaches the kernel only in its !sigInstallGoHandler arm), and only a Notify
    // reinstalls — sigenable's restore.
    internal static void sigdisable(uint32 sig)
    {
        if (sig >= (uint32)len(sigtable))
        {
            return;
        }
        if (sig == _SIGPROF)
        {
            return;
        }
        var t = Ꮡsigtable.at<sigTabT>((nint)(sig));
        if ((int32)((~t).flags & (int32)_SigNotify) != 0)
        {
            lock (s_sigPosixLock)
            {
                atomic.Store(ᏑhandlingSig.at<uint32>((nint)(sig)), 0);

                // Go's sigdisable restores fwdSig for a signal sigInstallGoHandler declines (an inherited
                // SIG_IGN on SIGHUP or SIGINT): SIGINT gets its kernel SIG_IGN back, and the next
                // Notify re-arms it. SIGQUIT and SIGCONT keep the handler, as Go keeps its own.
                if (sigKeepsInheritedIgnore(sig))
                {
                    s_notifiedMask &= ~(1u << (int)sig);

                    if (sig == sigINT)
                    {
                        sys_signal((int)sig, SIG_IGN);
                    }
                }
            }
        }
    }

    // sigignore ignores the signal sig.
    // It is only called while holding the os/signal.handlers lock,
    // via os/signal.ignoreSignal and signal_ignore. The caller has already set sig.ignored and
    // cleared sig.wanted; Go then makes the KERNEL ignore the signal (setsig(sig, _SIG_IGN)) and,
    // since increment 9, so does the bridge: the disposition the SIG_IGN displaces is saved for the
    // Notify that undoes it, and the persistent registration — if one exists — simply stops being
    // reached, exactly as Go's sighandler stops being reached. The kernel's answer is what tcsetpgrp
    // consults and what an exec'd child inherits; the managed swallow was neither. The CLR-owned
    // set keeps the managed swallow (sigIsKernelIgnorable), its residual stated in the header.
    internal static void sigignore(uint32 sig)
    {
        if (sig >= (uint32)len(sigtable))
        {
            return;
        }
        if (sig == _SIGPROF)
        {
            return;
        }
        var t = Ꮡsigtable.at<sigTabT>((nint)(sig));
        if ((int32)((~t).flags & (int32)_SigNotify) != 0)
        {
            PosixSignal? ps = MapPosixSignal(sig);
            if (ps is null)
            {
                return;
            }
            lock (s_sigPosixLock)
            {
                atomic.Store(ᏑhandlingSig.at<uint32>((nint)(sig)), 0);
                s_notifiedMask &= ~(1u << (int)sig);
                if (!sigIsKernelIgnorable(sig))
                {
                    // The CLR-owned set keeps the managed swallow: the registration is guaranteed
                    // and the handler cancels via signal_ignored; kernel-side the CLR keeps its own
                    // handler, and the residual (a child inheriting SIG_DFL) is the header's.
                    installPosixSignal(sig, ps.Value);
                    return;
                }
                ignoreAtKernel(sig);
            }
        }
    }

    // ignoreAtKernel (called under s_sigPosixLock) installs SIG_IGN for sig as the KERNEL
    // disposition, saving what it displaces ONCE — Go's setsig(sig, _SIG_IGN) with the fwdSig
    // discipline the restore needs. Idempotent: a second Ignore keeps the first save, which is the
    // disposition that predates both, unless something has put a handler in the place of our SIG_IGN since.
    private static void ignoreAtKernel(uint32 sig)
    {
        uint bit = 1u << (int)sig;
        var action = GoSigactionQuery((int)sig);
        if (action.handler == 1 && (s_kernelIgnoredMask & bit) != 0)
        {
            return;
        }
        s_displacedActions[(int)sig] = action;
        sys_signal((int)sig, SIG_IGN);
        s_kernelIgnoredMask |= bit;
    }

    // restoreDisplacedDisposition (called under s_sigPosixLock) puts back, verbatim, the sigaction
    // an earlier ignoreAtKernel displaced — .NET's SA_SIGINFO handler for a registered signal, or
    // SIG_DFL / the inherited disposition for one that was not — through increment 6's install arm
    // (GoSigactionInstall, sigaction_impl.cs). A no-op when the kernel holds no SIG_IGN of ours.
    private static void restoreDisplacedDisposition(uint32 sig)
    {
        uint bit = 1u << (int)sig;
        if ((s_kernelIgnoredMask & bit) == 0)
        {
            return;
        }
        (ulong handler, uint32 mask, int32 flags) = s_displacedActions[(int)sig];
        GoSigactionInstall((int)sig, handler, mask, flags);
        s_kernelIgnoredMask &= ~bit;
    }
}
