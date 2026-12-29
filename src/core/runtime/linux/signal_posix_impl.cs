// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry above (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// PROVENANCE, part by part:
// - sigenable, sigdisable, sigignore, dieFromSignal: INSPIRED BY src/runtime/signal_unix.go, Go 1.26.11, funcs
//   sigenable, sigdisable, sigignore, dieFromSignal. The same install, removal and ignore of OS handlers, over .NET's
//   PosixSignalRegistration.
// - the start-up donor read, the signal map, throwFromSignal, installPosixSignal, InitPosixSignalBridge and the other
//   helpers: original go2cs code. The bridge they stand on.
using System.Collections.Generic;
using System.Runtime.InteropServices;
using go;

// Hand-finished conversion of signal_unix.go's OS-handler-INSTALL layer — sigenable/sigdisable/
// sigignore — over .NET PosixSignalRegistration, the Linux flavor of the os/signal bridge.
//
// WHY. signal_enable/signal_disable/signal_ignore (sigqueue.go, auto-converted and UNTOUCHED) do the
// sig.wanted/ignored bookkeeping and then call one of these three to reach the kernel. The auto bodies
// install Go's own sigtramp via setsig -> sysSigaction -> rt_sigaction, and sigenable/sigdisable first
// hand off to ensureSigM's goroutine over rt_sigprocmask. Both syscalls are unimplemented external
// stubs on the CLR — the CLR OWNS Linux signal handling (its own SIGSEGV/SIGCHLD/SIGTERM handlers,
// signals for GC/thread suspension), and there is no native Go trampoline to install — so every
// signal.Notify/Ignore threw (rt_sigaction) or threw on a background goroutine (rt_sigprocmask). That
// is the os/exec-family wall: TestWaitInterrupt/*, TestSIGQUIT, TestSIGCHLD.
//
// THE BRIDGE, v2 — PERSISTENT registrations carrying Go's sighandler DECISION. Go does not install
// handlers per-Notify: initsig installs the runtime's handler for every _SigNotify signal at PROCESS
// START, and Notify/Stop toggle FORWARDING (sig.wanted), never installation. The observable
// consequences are what os/signal's own suite asserts: an unwanted SIGUSR1/SIGWINCH is SWALLOWED by
// the runtime handler (TestStop sends both before Notify and after Stop, and the process must
// survive), while an unwanted SIGHUP/SIGINT/SIGTERM/SIGQUIT still DIES (_SigKill — the
// default-death-after-Reset shape TestNohup's uncaught family pins). v1 installed on Notify and
// disposed on Stop, which got the deaths right and the swallows fatally wrong — TestStop's
// pre-Notify SIGUSR1 hit the kernel default and took the whole test host down (exit 138), leaving
// every later test unmeasured. v2 therefore registers ONCE, at runtime-assembly load, for the whole
// mapped set, and the handler makes Go's decision per delivery:
//
//     sigsend(s) delivered   -> ctx.Cancel = true   (wanted: os/signal channel has it)
//     signal_ignored(s)      -> ctx.Cancel = true   (user- or inherited-ignored: swallow)
//     _SigKill member        -> ctx.Cancel = false  (die by the signal, like Go's dieFromSignal)
//     otherwise              -> ctx.Cancel = true   (_SigNotify-only: swallow, like Go)
//
// sigsend re-checks sig.wanted itself, which is why the ONE handler serves Notify, Ignore and Stop
// alike: the auto sigqueue bookkeeping above this file remains the single source of truth. The whole
// delivery machinery below sigsend — signal_recv, the note wakeup, the channel — stays auto.
// sigdisable therefore does NOTHING kernel-side (Go never uninstalls either); sigenable/sigignore
// merely ensure the persistent registration exists (a no-op after module init).
//
// ensureSigM and its enableSigChan/maskUpdatedChan handshake are ELIDED, not reimplemented: they were
// the protocol of the rt_sigprocmask goroutine, and PosixSignalRegistration owns its own delivery
// thread and mask. Those members remain in the auto file, now unreferenced.
//
// THE RESIDUAL. v1 called this the PosixSignal enum boundary; that was wrong. The enum members carry
// NEGATIVE values, and .NET's Unix implementation deliberately passes a POSITIVE value through as the
// raw platform signal number — probe-measured 2026-08-27: Create((PosixSignal)10) registers, SIGUSR1
// delivers, ctx.Cancel suppresses the default death. The honest residual is the set the raw cast
// cannot serve: the synchronous faults the CLR owns (SIGILL/SIGABRT/SIGBUS/SIGFPE/SIGSEGV — Go's
// _SigPanic/_SigThrow world), SIGPIPE (registers but does not deliver — .NET handles EPIPE
// internally; probe-measured timeout), SIGPROF (sigenable's own guard), the real-time range, and
// SIGKILL/SIGSTOP (uncatchable everywhere). Tests needing those stay the rt_sigaction disclosure.
// 2026-12-26: the set was wider than that. SIGALRM, SIGSTKFLT, SIGURG, SIGXCPU, SIGXFSZ, SIGVTALRM, SIGIO, SIGPWR, SIGSYS and
// the real-time signals from 35 on were in no list: a Notify of one was never answered, and the signal ended the process,
// which Go's handler does not let it. The cast serves them all, and SIGPIPE takes the handler on loan (armSignal). What is
// left: SIGILL, SIGTRAP, SIGBUS, SIGFPE and SIGSEGV, which the CLR holds for the faults of its own code.
// One difference: Go drops a SIGPIPE from kill when the process started with SIGPIPE ignored and the thread that takes it runs
// no goroutine (sigfwdgo), so most of them, and one of a write never. .NET does not say which thread took it: all arrive here.
//
// PLACEMENT. The three names are registered goosLinux in manualConversionFuncs (manualTypeOperations.go),
// so a Linux -stdlib emission drops the auto bodies to placeholders and this file supplies them; the
// other ~1,440 lines of signal_unix.cs keep reconverting. Darwin's copy stays auto until its own arc.
// dieFromSignal joined them 2026-09-26 (goosLinux alone), for the SIGPIPE death -- see its body.
// Design: docs/phase4/DESIGN-signal-posix-bridge.md (v2 amendment dated 2026-08-27).
//
// Q64 amendment (2026-09-05): sigignore installs the KERNEL SIG_IGN -- Go's setsig(sig, _SIG_IGN) --
// for the CLR-FREE class (SIGUSR1/SIGUSR2 and the job-control trio SIGTSTP/SIGTTIN/SIGTTOU), because
// the kernel's tty layer and an exec'd child consult the DISPOSITION, which a PosixSignalRegistration
// does not carry. Without it a background-pgrp host under a controlling tty was STOPPED by SIGTTOU at
// syscall.TestForeground's restore ioctl -- the mute class in a T-state costume: no handler, no
// deadline, no results file. The CLR-owned signals keep the swallow model; a child still inherits an Ignore of one
// (signal_heldIgnored).
[module: GoManualConversion]

#pragma warning disable CA1416 // PosixSignal.SIGCHLD/SIGCONT/SIGWINCH are unsupported on windows; this file compiles only into the linux flavour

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

    // libc signal(2), used only to clear an inherited SIG_IGN so .NET will install its handler.
    // SIG_DFL is the null handler on Linux.
    private static readonly IntPtr SIG_DFL = IntPtr.Zero;
    [DllImport("libc", EntryPoint = "signal", SetLastError = true)]
    private static extern IntPtr sys_signal(int signum, IntPtr handler);

    // The libc sigaction READ side (act = NULL), used only to observe dispositions this process
    // INHERITED — a pure read conflicts with nothing the CLR owns, unlike the install side the
    // bridge exists to route. glibc's struct sigaction leads with the sa_handler union on linux-x64;
    // 160 bytes generously covers the 152-byte struct. SIG_IGN is (void*)1.
    [DllImport("libc", EntryPoint = "sigaction", SetLastError = false)]
    private static extern int sys_sigaction_read(int signum, IntPtr act, IntPtr oldact);

    private static readonly IntPtr SIG_IGN_HANDLER = (IntPtr)1;

    // The dispositions this process INHERITED, snapshotted at module init before anything repaints
    // them. This is the bridge's fwdSig: Go's sigdisable RESTORES the pre-Go disposition when the
    // handler is no longer needed (sigInstallGoHandler false -> setsig(fwdSig)), so a post-Stop
    // SIGHUP under nohup lands on the restored SIG_IGN and the process survives — TestNohup's
    // nohup/2 shape. sig.ignored cannot carry this fact through a Notify (signal_enable clears the
    // bit, correctly), so the handler's die decision consults the snapshot instead of re-dying on a
    // signal the process was born ignoring.
    private static ulong s_inheritedIgnoredMask;

    // The signals a Notify caught last: set by sigenable, cleared by sigignore, and by sigdisable for a signal whose
    // inherited SIG_IGN it restores. handlingSig cannot say this: sigdisable clears it here for every signal.
    private static ulong s_notifiedMask;

    // Go respects an inherited SIG_IGN for SIGHUP and SIGINT alone (sigInstallGoHandler): it installs its handler over
    // that of any other signal at start-up, so a program started with SIGTERM ignored still dies by SIGTERM.
    private static bool sigKeepsInheritedIgnore(uint32 sig) => sig is 1 or 2 && ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0;

    // The signals with _SigDefault in Go's table (SIGCONT, SIGTSTP, SIGTTIN, SIGTTOU), whose disposition initsig leaves as
    // it is until a Notify.
    private static bool sigUntouchedAtStartup(uint32 sig) => sig is 18 or 20 or 21 or 22;

    // signal_heldIgnored reports whether a Go process in this state holds sig at SIG_IGN: exec keeps that disposition and
    // resets every other one, so syscall gives a child exactly these. The bridge's own kernel disposition does not answer
    // it: it swallows an ignored SIGHUP in a handler, and .NET ignores SIGPIPE. Nor does sig.ignored alone: signal.Ignore() marks
    // every number, SIGKILL too, and sigignore leaves the ones without _SigNotify, and SIGPROF, as they are.
    public static bool signal_heldIgnored(uint32 sig) =>
        signal_ignored(sig) && sig != _SIGPROF && (sigtable[(nint)sig].flags & (int32)_SigNotify) != 0 ||
        ((s_notifiedMask >> (int)sig) & 1) == 0 && ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0 && (sigKeepsInheritedIgnore(sig) || sigUntouchedAtStartup(sig));

    // signal_handlersLock is held while a signal has a handler for a moment that is not its own: syscall gives one the kernel's
    // SIG_IGN to start a child or to exec (setSignals). Neither a Notify here nor another start there may see that state.
    public static object signal_handlersLock => s_sigPosixLock;

    // The signals this bridge itself set to the kernel SIG_IGN in sigignore (the CLR-FREE class
    // below). Consulted by installPosixSignal, which clears the disposition back to SIG_DFL before
    // .NET Creates a handler -- Create is a no-op over a live SIG_IGN -- so a Notify AFTER an Ignore
    // reinstalls delivery, as Go's does. Distinct from s_inheritedIgnoredMask, whose bits feed the
    // handler's die decision and are never cleared.
    private static ulong s_bridgeIgnoredMask;

    // .NET's START-UP THREE, and the handler the bridge borrows for them (2026-11-08).
    //
    // dotnet/dotnet 0427b9abbead (the 10.0.14 source), src/runtime/src/native/libs/System.Native/pal_signal.c:
    // InitializeSignalHandlingCore installs SIGINT, SIGQUIT and SIGCONT at START-UP (HAS_CONSOLE_SIGNALS),
    // and InstallSignalHandler, finding SIG_IGN, sets g_handlerIsInstalled[sig-1] = true and returns WITHOUT
    // installing. Every later EnablePosixSignalHandling of that signal returns early on the flag, so a
    // PosixSignalRegistration.Create installs nothing, and DisablePosixSignalHandling never restores a signal
    // console input still needs. For these three an inherited SIG_IGN is therefore FINAL on .NET's side:
    // clearing it to SIG_DFL (the clear below, which serves every LAZILY installed signal) leaves SIG_DFL with
    // no handler, and the process dies by -- or never receives -- the signal. strace, 2026-11-08: inherited
    // ignored, three reads of SIG_IGN, the clear, no install, "killed by SIGINT"; at the default, .NET's
    // SA_SIGINFO handler installed and the kill delivered. Go keeps an inherited SIG_IGN on SIGHUP/SIGINT
    // until Notify (initsig) and installs over it on Notify (sigenable); the bridge now does the same:
    //   - installPosixSignal never clears an inherited SIG_IGN on these three (the registration is still
    //     created, which sets .NET's per-signal registration flag), so the ignore survives until Notify;
    //   - sigenable on one of them that was born ignored ARMS it: installs .NET's OWN SignalHandler, its
    //     whole sigaction copied byte for byte from a signal .NET did install through the bridge's eager
    //     registrations. A delivery then takes .NET's own path (the pipe, its worker thread, the managed
    //     callback below); an uncancelled one meets HandleNonCanceledPosixSignal with the original SIG_IGN
    //     .NET recorded, which does nothing -- Go's ignore;
    //   - sigdisable on an armed SIGINT puts the kernel SIG_IGN back: Go's sigdisable restores fwdSig for a
    //     signal it would not otherwise handle (sigInstallGoHandler is false only for SIGHUP and SIGINT).
    // A managed handler of our own is not an option: it would run managed code in signal context.
    //
    // 2026-12-26: the same loan serves every signal whose Create installed nothing, which the kernel's own disposition says
    // (armSignal): SIGPIPE, which .NET sets to SIG_IGN at its start and then leaves alone, and SIGQUIT at start-up, which Go
    // catches whatever the process inherited. A Go program that calls Notify(SIGPIPE) receives one for a write to any broken
    // pipe or connection, and the write still answers EPIPE; with .NET's handler in place of its SIG_IGN, so does this one.
    private static bool sigNetDecidesAtStartup(uint32 sig) => sig == 2 || sig == 3 || sig == 18;

    // Why the last arm was refused, or null. Read by GoSignalHandlerDonorProbe; never silent (see armSignal).
    private static string? s_armRefusal;

    // The donors: signals the bridge registers eagerly that NEITHER the CLR's PAL owns (it may own SIGTERM, and
    // SIGRTMIN is its activation signal) NOR are among the start-up three. Whatever handler they hold after
    // Create is System.Native's SignalHandler, installed by InstallSignalHandler with SA_SIGINFO. Two must agree
    // before anything is installed, so a donor that was ignored, displaced or re-pointed refuses instead of
    // lending the wrong handler.
    private static readonly int[] s_signalHandlerDonors = { 12, 28, 1, 24, 30 };   // SIGUSR2, SIGWINCH, SIGHUP, SIGXCPU, SIGPWR

    // glibc's linux-x64 struct sigaction: sa_handler at 0, sa_mask (128 bytes) at 8, sa_flags at 136,
    // sa_restorer at 144. SA_SIGINFO is 4.
    private const int SigactionBytes = 160;
    private const int SaFlagsOffset = 136;
    private const int SA_SIGINFO = 4;

    // The libc sigaction INSTALL side, used ONLY to install .NET's own handler (borrowed, never ours) on a
    // start-up signal .NET skipped.
    [DllImport("libc", EntryPoint = "sigaction", SetLastError = false)]
    private static extern int sys_sigaction_install(int signum, IntPtr act, IntPtr oldact);

    // Reads every donor's current sigaction and, when at least two hold the SAME SA_SIGINFO handler, copies one
    // whole into `into` and returns true. The detail names each donor's reading either way.
    private static bool readAgreeingDonor(IntPtr into, out string detail)
    {
        IntPtr buffer = Marshal.AllocHGlobal(SigactionBytes);
        try
        {
            StringBuilder readings = new StringBuilder();
            IntPtr agreed = IntPtr.Zero;
            int agreeing = 0;

            foreach (int donor in s_signalHandlerDonors)
            {
                for (int i = 0; i < SigactionBytes; i += 8)
                    Marshal.WriteInt64(buffer, i, 0L);

                if (sys_sigaction_read(donor, IntPtr.Zero, buffer) != 0)
                {
                    readings.Append(donor).Append(":unreadable ");
                    continue;
                }

                IntPtr handler = Marshal.ReadIntPtr(buffer);
                bool siginfo = (Marshal.ReadInt32(buffer, SaFlagsOffset) & SA_SIGINFO) != 0;
                readings.Append(donor).Append(":0x").Append(((long)handler).ToString("x")).Append(siginfo ? "/siginfo " : "/plain ");

                if (handler == IntPtr.Zero || handler == SIG_IGN_HANDLER || !siginfo)
                    continue;

                if (agreeing == 0)
                {
                    agreed = handler;
                    agreeing = 1;
                    byte[] copy = new byte[SigactionBytes];
                    Marshal.Copy(buffer, copy, 0, SigactionBytes);
                    Marshal.Copy(copy, 0, into, SigactionBytes);
                }
                else if (handler == agreed)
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
        finally
        {
            Marshal.FreeHGlobal(buffer);
        }
    }

    // sigDisposition reads the kernel's handler of sig: SIG_DFL, SIG_IGN_HANDLER, or an address.
    private static IntPtr sigDisposition(uint32 sig)
    {
        IntPtr old = Marshal.AllocHGlobal(SigactionBytes);
        try
        {
            return sys_sigaction_read((int)sig, IntPtr.Zero, old) == 0 ? Marshal.ReadIntPtr(old) : SIG_DFL;
        }
        finally
        {
            Marshal.FreeHGlobal(old);
        }
    }

    // armSignal (under s_sigPosixLock) installs .NET's SignalHandler on a registered signal that .NET left without one.
    // A refusal leaves the disposition as it is and is NEVER silent: one stderr line names the signal and the donors'
    // readings.
    private static void armSignal(uint32 sig)
    {
        IntPtr handler = sigDisposition(sig);
        if (handler != SIG_DFL && handler != SIG_IGN_HANDLER)
            return;

        IntPtr donor = Marshal.AllocHGlobal(SigactionBytes);
        try
        {
            if (!readAgreeingDonor(donor, out string detail))
            {
                s_armRefusal = "signal " + sig + ": " + detail;
                Console.Error.WriteLine("[go2cs] signal bridge: signal " + sig + " is ignored and .NET installs no handler for it after start-up; Notify cannot deliver it (" + detail + ")");
                return;
            }

            if (sys_sigaction_install((int)sig, donor, IntPtr.Zero) != 0)
            {
                s_armRefusal = "signal " + sig + ": sigaction install failed";
                Console.Error.WriteLine("[go2cs] signal bridge: signal " + sig + " is ignored and installing .NET's handler for it failed; Notify cannot deliver it");
                return;
            }

            s_armRefusal = null;
        }
        finally
        {
            Marshal.FreeHGlobal(donor);
        }
    }

    // TEST SEAM: whether this process started with sig ignored. signal_ignored says so for SIGHUP and SIGINT alone, as in Go.
    public static bool GoInheritedIgnoredProbe(uint32 sig) => ((s_inheritedIgnoredMask >> (int)sig) & 1) != 0;

    // TEST SEAM (GolibTests is outside runtime's InternalsVisibleTo grant): the donors' agreement on THIS
    // runtime, so a servicing change that moves or splits System.Native's SignalHandler reds a test rather than
    // a user, and the last arm refusal, if any.
    public static (bool Agree, string Detail, string? LastRefusal) GoSignalHandlerDonorProbe()
    {
        lock (s_sigPosixLock)
        {
            IntPtr scratch = Marshal.AllocHGlobal(SigactionBytes);
            try
            {
                bool agree = readAgreeingDonor(scratch, out string detail);
                return (agree, detail, s_armRefusal);
            }
            finally
            {
                Marshal.FreeHGlobal(scratch);
            }
        }
    }

    // MapPosixSignal maps a Linux/amd64 signal number to the .NET PosixSignal value that carries it,
    // or null for the residual. Numbers are the stable Linux ABI values mirrored by
    // defs_linux_amd64.cs. Positive values ride .NET's raw-number pass-through (see THE RESIDUAL in
    // the file header); the named members are kept for the signals that have them.
    private static PosixSignal? MapPosixSignal(uint32 sig)
    {
        switch ((int)sig)
        {
            case 1:  return PosixSignal.SIGHUP;
            case 2:  return PosixSignal.SIGINT;
            case 3:  return PosixSignal.SIGQUIT;
            case 10: return (PosixSignal)10;  // SIGUSR1, raw platform number
            case 12: return (PosixSignal)12;  // SIGUSR2, raw platform number
            case 15: return PosixSignal.SIGTERM;
            case 17: return PosixSignal.SIGCHLD;
            case 18: return PosixSignal.SIGCONT;
            case 20: return (PosixSignal)20;  // SIGTSTP, raw platform number
            case 21: return (PosixSignal)21;  // SIGTTIN, raw platform number
            case 22: return (PosixSignal)22;  // SIGTTOU, raw platform number
            case 28: return PosixSignal.SIGWINCH;

            // By number: SIGABRT, SIGPIPE, SIGALRM, SIGSTKFLT, SIGURG, SIGXCPU, SIGXFSZ, SIGVTALRM, SIGPROF, SIGIO, SIGPWR, SIGSYS, and the
            // real-time signals after 34, which is .NET's own.
            case 6 or 13 or 14 or 16 or (>= 23 and <= 27) or (>= 29 and <= 31) or (>= 35 and <= 64): return (PosixSignal)(int)sig;
            default: return null;
        }
    }

    // Whether an UNWANTED, un-ignored delivery of sig kills the process — Go's _SigKill (SIGQUIT
    // carries _SigThrow, but without a Go traceback to print the observable is the same death by
    // signal). Linux sigtab rows for the mapped set: HUP/INT/QUIT/TERM die; USR1/USR2/CHLD/CONT/
    // WINCH are _SigNotify-only and are swallowed.
    private static bool sigDiesByDefault(uint32 sig)
    {
        switch ((int)sig)
        {
            case 1:
            case 2:
            case 15:
                return true;
            default:
                return false;
        }
    }

    // Go's _SigThrow disposition. sigtab_linux_generic.go marks SIGQUIT
    // `{_SigNotify + _SigThrow, "SIGQUIT: quit"}` -- NOT _SigKill -- and signal_unix.go's
    // sighandler acts on exactly that difference: the `if flags&_SigKill != 0 { dieFromSignal(sig) }`
    // arm is skipped, the comment "_SigThrow means that we should exit now" applies, the traceback
    // is printed, and under the DEFAULT GOTRACEBACK the runtime reaches `exit(2)` (panic.go).
    // Dying BY the signal happens only under GOTRACEBACK=crash. So a Go program sent SIGQUIT is an
    // ordinary EXITED process with status 2 that left a goroutine dump on stderr -- which is
    // precisely what os/exec's TestWaitInterrupt/SIGQUIT asserts (ps.Exited(), ExitCode() == 2,
    // and stderr containing a blank line followed by "goroutine ").
    //
    // Scoped to SIGQUIT, SIGABRT, SIGSTKFLT and SIGSYS. Go's _SigThrow set also carries the synchronous faults
    // (SIGILL/SIGFPE/SIGSEGV/SIGBUS); those stay OUT because the CLR owns them, they are
    // the residual this file's header already declares, and a PosixSignalRegistration cannot take
    // them from it. SIGQUIT is the member a program actually receives asynchronously.
    private static bool sigThrowsByDefault(uint32 sig)
    {
        return sig is 3 or 6 or 16 or 31;
    }

    // The report Go writes before exiting on an unwanted _SigThrow, in the TRUTHFUL HALF the
    // managed runtime can actually produce (coordinator ruling, 2026-08-28: the truthful half,
    // never a fabricated whole).
    //
    // WHAT IS HONEST HERE, precisely. Go dumps EVERY goroutine's stack. The CLR has no supported
    // cross-thread stack walk -- the same limit runtime.Stack's `all` parameter already documents
    // and declines in managed_impl.cs -- so the only frames capturable are those on the thread
    // doing the capturing, and here that is .NET's signal-dispatch thread, NOT a goroutine.
    // This is therefore the one place the corpus must NOT reuse its usual "goroutine 1 [running]:"
    // header: runtime.Stack writes that because ITS caller genuinely is the goroutine, whereas
    // writing it here would name frames as a goroutine's that demonstrably are not. The header
    // says what the block actually is; the live goroutine COUNT is reported because the registry
    // genuinely knows it; and the goroutines whose stacks cannot be walked are declared MISSING
    // rather than reconstructed.
    //
    // The dump is best effort; the exit status is not. A report that cannot be written must still
    // leave an EXITED process with status 2, because that is the half of Go's contract this can
    // always honor.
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
    // if it does not exist yet. The handler makes Go's sighandler decision per delivery — see the
    // file header. Go's signal.Notify OVERRIDES an inherited SIG_IGN (setsig installs
    // unconditionally); .NET's PosixSignalRegistration RESPECTS it and won't install a handler for a
    // signal it saw ignored, so an INHERITED SIG_IGN — and ONLY that — is cleared to SIG_DFL first.
    // The guard is load-bearing, not an optimization (strace-measured 2026-08-27): .NET installs its
    // own native handlers for the signals it tracks (SIGINT for Console, SIGCONT for terminal
    // reinit, SIGCHLD for process reaping) and its per-signal enable is refcounted, so an
    // UNCONDITIONAL signal(sig, SIG_DFL) here CLOBBERED a live .NET install and the following
    // Create was a native no-op — the disposition stayed SIG_DFL and delivery never reached any
    // handler (TestSIGCONT's timeout; TestNotifyContextNotifications' child dying from a SIGINT it
    // had asked for). For the inherited-IGN case the clear serves only a signal .NET installs LAZILY,
    // at its first Create, which then reads the SIG_DFL the clear left and installs: SIGHUP and the
    // rest of the mapped set. CORRECTED 2026-11-08: the earlier claim that the clear is safe for EVERY
    // inherited ignore was wrong for .NET's start-up three (SIGINT, SIGQUIT, SIGCONT). .NET decided
    // those at start-up, found SIG_IGN and installed nothing it will ever install later (see
    // sigNetDecidesAtStartup), so the clear left SIG_DFL with no handler and the process died by the
    // signal even without a Notify -- strace on the linux re-bank's os/signal host, and pal_signal.c at
    // dotnet/dotnet 0427b9abbead. Their inherited SIG_IGN is now kept until a Notify arms them. Module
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
        if ((((s_inheritedIgnoredMask | s_bridgeIgnoredMask) >> (int)sig) & 1) != 0 && !sigNetDecidesAtStartup(sig) && sig != _SIGPIPE)
        {
            sys_signal((int)sig, SIG_DFL);
        }

        // No longer ignored once a delivery handler exists. Only the BRIDGE bit is cleared: the
        // inherited bit is what the handler's die decision consults and must survive.
        s_bridgeIgnoredMask &= ~(1UL << (int)sig);
        s_sigPosixRegs[key] = PosixSignalRegistration.Create(ps, ctx =>
        {
            setSignalMask(SIG_SETMASK_MASK, s_startSignalMask);

            if (s == 6)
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
                // Unwanted _SigThrow: Go does NOT die by this signal -- it reports and
                // exits 2. Cancel=true because THIS process owns the death; letting the
                // kernel default also fire would replace the very exit status the report
                // is about.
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

    // SIGABRT sent from outside, as systemd's watchdog sends it. .NET's handler calls the CLR's own after noting the signal, and
    // that one sets SIG_DFL and returns, taking the signal for its own abort: without this the next would end the process.
    // An abort of the CLR's never gets here: it sets SIG_DFL first. Residual: in a process STARTED with SIGABRT ignored the CLR's
    // handler aborts it, where Go prints the goroutines and exits with status 2.
    private static void rearmAbort()
    {
        lock (s_sigPosixLock)
        {
            if (((s_bridgeIgnoredMask >> 6) & 1) == 0)
                armSignal(6);
        }
    }

    // Seeds runtime.sig.ignored with the dispositions this process INHERITED, the way Go's initsig
    // does (getsig(i) == _SIG_IGN -> sigInitIgnored(i)), then installs the persistent registrations
    // for the whole mapped set — Go's initsig moment, at runtime-assembly load: before any user code
    // can ask os/signal.Ignored, send a signal, or Notify. Seeding MUST precede installing, because
    // installing clears an inherited SIG_IGN disposition to let .NET take the signal.
    // .NET's handler writes each signal into a pipe of 64 KB that one thread of .NET's empties, and waits while the pipe is
    // full. That thread could be the one the next signal interrupts, and then waited for room that only it makes: a program
    // under a flood of signals stopped for ever, where Go joins the signals that wait. .NET starts the thread at the first
    // registration, and a new thread takes the signal mask of the one that starts it; so the registrations at start-up run
    // with the signals blocked, and the thread is never interrupted. Left open: the signals of a fault in the thread's own
    // code (4, 5, 7, 8, 11, 31), and 32 to 34, which are the thread library's and the CLR's.
    private const ulong SignalsOfAThreadsOwn = 1UL << 3 | 1UL << 4 | 1UL << 6 | 1UL << 7 | 1UL << 10 | 1UL << 30 | 7UL << 31;
    private const int SIG_BLOCK_MASK = 0;
    private const int SIG_SETMASK_MASK = 2;

    [DllImport("libc", EntryPoint = "pthread_sigmask")]
    private static extern unsafe int sys_pthread_sigmask(int how, ulong* set, ulong* old);

    // The mask the process started with: a thread that .NET's signal thread starts, to hand a signal over, takes this one again.
    private static ulong s_startSignalMask;

    // glibc's sigset_t is 128 bytes, of which the kernel has the first 8.
    private static unsafe ulong setSignalMask(int how, ulong mask)
    {
        ulong* set = stackalloc ulong[16];
        ulong* old = stackalloc ulong[16];
        new Span<ulong>(set, 16).Clear();
        new Span<ulong>(old, 16).Clear();
        set[0] = mask;
        sys_pthread_sigmask(how, set, old);
        return old[0];
    }

    [System.Runtime.CompilerServices.ModuleInitializer]
    internal static void InitPosixSignalBridge()
    {
        if (!OperatingSystem.IsLinux())
            return;

        IntPtr old = Marshal.AllocHGlobal(160);
        try
        {
            // 9/19 are SIGKILL/SIGSTOP (their dispositions cannot differ from default); 32/33 are
            // NPTL-reserved and not observable signals; 34 is the CLR's own.
            for (int signum = 1; signum <= 64; signum++)
            {
                if (signum is 9 or 19 or 32 or 33 or 34)
                    continue;

                // SIGPIPE (13) is never seeded, for two reasons that agree. Go's own initsig seeds only
                // the signals it declines to handle (sigInstallGoHandler respects an inherited SIG_IGN
                // for SIGHUP and SIGINT alone) and installs its handler on SIGPIPE whatever it inherited,
                // so a Go program started with SIGPIPE ignored still dies on EPIPE to stdout or stderr.
                // And the SIG_IGN this read would see is not the parent's anyway: the CLR sets it at
                // startup, before any managed code (rt_sigaction, old handler SIG_DFL -- measured
                // 2026-09-26), so seeding it made runtime.sigpipe return in EVERY converted process.
                if (signum == 13)
                    continue;

                if (sys_sigaction_read(signum, IntPtr.Zero, old) != 0)
                    continue;

                if (Marshal.ReadIntPtr(old) == SIG_IGN_HANDLER)
                {
                    s_inheritedIgnoredMask |= 1UL << signum;

                    if (sigKeepsInheritedIgnore((uint32)signum))
                        sigInitIgnored((uint32)signum);

                    // Go's handler ends the ignore of SIGCHLD, under which the kernel reaps every child and a wait
                    // finds none. The bridge has no handler for it (below); its default lets a wait find the child.
                    if (signum == 17)
                        sys_signal(signum, SIG_DFL);
                }
            }
        }
        catch
        {
            // Defensive: an unreadable disposition just leaves that signal reported non-ignored,
            // which is where the mask already was.
        }
        finally
        {
            Marshal.FreeHGlobal(old);
        }

        s_startSignalMask = setSignalMask(SIG_BLOCK_MASK, ~SignalsOfAThreadsOwn);

        lock (s_sigPosixLock)
        {
            // SIGCHLD (17) is deliberately ABSENT from the eager set, and the omission is
            // measured, not stylistic: with an eager SIGCHLD registration, os/exec's full
            // parallel suite SEGFAULTED in bundled-native runtime frames (crash-on-first-run,
            // reproducible; core's faulting thread parked in coreclr's own crash machinery, the
            // interrupted context unsymbolized runtime internals) — every child exit fired the
            // extra managed dispatch concurrently with the CLR's own SIGCHLD reaping under spawn
            // storms. Without it: four consecutive full-suite runs clean (2026-08-28). The
            // omission costs NO Go observable — SIGCHLD's default action IS ignore, so eager
            // swallow and kernel default are indistinguishable — and signal.Notify(SIGCHLD)
            // still installs on demand through sigenable (os/exec's TestSIGCHLD is the measured
            // consumer). The suspected runtime-internal dispatch/reap race is noted for
            // upstream; the bridge simply declines to enter it for a signal that gains nothing.
            // SIGURG (23) is absent for the same reason, SIGPIPE (13) because the CLR's own SIG_IGN swallows it, and
            // the job-control three (20 to 22) because Go too leaves them alone until a Notify (sigUntouchedAtStartup).
            // The kernel's default for the others is to end the process, which Go's handler does not.
            foreach (uint32 sig in new uint32[] { 1, 2, 3, 6, 10, 12, 14, 15, 16, 18, 24, 25, 26, 27, 28, 29, 30, 31 })
            {
                installPosixSignal(sig, MapPosixSignal(sig)!.Value);
            }

            for (uint32 sig = 35; sig <= 64; sig++)
            {
                installPosixSignal(sig, MapPosixSignal(sig)!.Value);
            }

            // Go catches SIGQUIT whatever it inherited: `kill -QUIT` on a program a script started with `&` prints the
            // goroutines. .NET installed nothing (sigNetDecidesAtStartup).
            armSignal(3);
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
                return; // residual: no honest .NET carrier — stays the rt_sigaction refusal
            }
            lock (s_sigPosixLock)
            {
                atomic.Cas(ᏑhandlingSig.at<uint32>((nint)(sig)), 0, 1);
                s_notifiedMask |= 1UL << (int)sig;
                installPosixSignal(sig, ps.Value);
                // Go's Notify installs over an inherited SIG_IGN; for .NET's start-up three, and over its own
                // SIG_IGN on SIGPIPE, only the borrowed handler can (see sigNetDecidesAtStartup).
                armSignal(sig);
            }
        }
    }

    // sigdisable disables the Go signal handler for the signal sig.
    // It is only called while holding the os/signal.handlers lock,
    // via os/signal.disableSignal and signal_disable. Kernel-side this is a deliberate NO-OP: Go
    // never uninstalls its runtime handler either — Stop/Reset semantics live entirely in the
    // wanted-bit the caller just cleared, which routes the next delivery to the handler's
    // default decision (die for the _SigKill set, swallow otherwise), exactly Go's
    // default-handling-after-Reset observable.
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

                // Go's sigdisable restores fwdSig for a signal sigInstallGoHandler declines -- an
                // inherited SIG_IGN on SIGHUP or SIGINT. SIGHUP's swallow already reads as that ignore
                // (the handler consults the inherited bit); an ARMED SIGINT gets its kernel SIG_IGN back,
                // and the next Notify re-arms it. SIGQUIT and SIGCONT keep the handler, as Go keeps its own.
                if (sigKeepsInheritedIgnore(sig))
                {
                    s_notifiedMask &= ~(1UL << (int)sig);

                    if (sig == 2)
                    {
                        sys_signal((int)sig, SIG_IGN_HANDLER);
                    }
                }
            }
        }
    }

    // sigignore ignores the signal sig.
    // It is only called while holding the os/signal.handlers lock,
    // via os/signal.ignoreSignal and signal_ignore. The caller has already set sig.ignored and
    // cleared sig.wanted, which is the whole observable: the persistent handler swallows the next
    // delivery via signal_ignored. Guaranteeing the registration here (idempotent) is what makes
    // Ignore suppress a signal whose default would kill.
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
            lock (s_sigPosixLock)
            {
                atomic.Store(ᏑhandlingSig.at<uint32>((nint)(sig)), 0);
                s_notifiedMask &= ~(1UL << (int)sig);

                if (sigIgnoreInstallsKernelDisposition(sig))
                {
                    // Go's sigignore IS setsig(sig, _SIG_IGN) -- a KERNEL disposition, and the kernel is
                    // what consults it: tty_check_change lets a process in a BACKGROUND process group
                    // run tcsetpgrp/TIOCSPGRP only if SIGTTOU is ignored (SIG_IGN) or blocked, else it
                    // delivers SIGTTOU to that group, whose default action is STOP. exec inherits the
                    // disposition too. A .NET PosixSignalRegistration is a HANDLER, not SIG_IGN: the
                    // kernel does not treat it as ignored and exec resets it to SIG_DFL -- so the
                    // swallow-in-handler model left this class at SIG_DFL and syscall.TestForeground's
                    // restore ioctl STOPPED a background-pgrp host under a controlling tty (Q64; Q55's
                    // Setpgid is correct and merely EXPOSED the latent gap). Drop any live registration
                    // first -- the eager SIGUSR1 one -- so a later sigenable can re-Create a handler.
                    if (s_sigPosixRegs.TryGetValue((int)sig, out PosixSignalRegistration existing))
                    {
                        existing.Dispose();
                        s_sigPosixRegs.Remove((int)sig);
                    }

                    sys_signal((int)sig, SIG_IGN_HANDLER);
                    s_bridgeIgnoredMask |= 1UL << (int)sig;
                }
                else
                {
                    // TWO POPULATIONS REACH THIS BRANCH and only one is CLR-owned. Where the CLR really
                    // does hold the signal -- SIGINT/SIGCONT/SIGWINCH (console), SIGTERM -- the
                    // kernel SIG_IGN would clobber a live CLR handler, so the swallow model is kept: it is
                    // the DELIVERY observable os/signal's own suite asserts. SIGHUP ALSO LANDS HERE AND IS
                    // NOT CLR-OWNED -- its SigCgt bit is clear before any Console use, after Console init
                    // and after the first Process reap (staged read, 2026-09-07) -- so this branch must not
                    // be read as claiming otherwise for it. The reason above is wrong for SIGHUP; the
                    // residual below is not.
                    // SIGHUP is nonetheless NOT widened into the kernel-disposition class above, and the
                    // ground is a MEASURED NULL rather than the reason just corrected: all three
                    // Ignore(syscall.SIGHUP) sites in Go's own suite (signal_test.go 219, 317, 780) assert
                    // the IN-PROCESS Ignored/delivery observable the swallow model already satisfies, none
                    // of them execs a child after the Ignore, and the row banks at its linux counts today --
                    // so the widening would move zero verdicts. Recorded here so it is not re-walked.
                    // If it is ever widened, the interaction to carry: SIGHUP is the one signal that can hold
                    // BOTH mask bits at once (s_inheritedIgnoredMask under nohup, s_bridgeIgnoredMask after
                    // an explicit Ignore). installPosixSignal ORs them and clears only the bridge bit, which
                    // is what keeps TestNohup's nohup/2 survival path intact.
                    // What exec would lose this way, a child's SIG_IGN, syscall gives it: signal_heldIgnored.
                    PosixSignal? ps = MapPosixSignal(sig);
                    if (ps is not null)
                    {
                        installPosixSignal(sig, ps.Value);
                    }
                }
            }
        }
    }

    // The signals whose Ignore installs the KERNEL SIG_IGN rather than the swallow-in-handler model:
    // the user signals a child reads back across exec (SIGUSR1 10, SIGUSR2 12), the job-control
    // trio the tty layer consults at tcsetpgrp (SIGTSTP 20, SIGTTIN 21, SIGTTOU 22), SIGCHLD (17), under whose
    // SIG_IGN the kernel reaps every child and a wait answers ECHILD, and the signals the CLR has no use for.
    // The CLR installs no handler of its own on them at its start, so SIG_IGN cannot clobber a live
    // CLR install, unlike SIGINT/SIGCONT/SIGWINCH (console). Go's Ignore is
    // SIG_IGN for EVERY _SigNotify signal; the bridge narrows the kernel-disposition install to the
    // class it can serve without taking a signal away from the CLR, and states the residual for the
    // rest at sigignore's else branch.
    private static bool sigIgnoreInstallsKernelDisposition(uint32 sig)
        => MapPosixSignal(sig) is not null && !(sig is 1 or 2 or 3 or 15 or 18 or 28);

    // The syscall numbers for Go's own raise (tgkill on the calling thread) and exit (exit_group),
    // through libc's syscall(2) as the rtsigprocmask seam does. They differ per arch (S3 site 3;
    // docs/phase4/DATA-la64-s3-census.md §2): amd64's exit_group, 231, is munlockall at arm64, which
    // returns 0 and lets a "dying" process carry on. runtime sits below the syscall flavour, so it
    // cannot read the flavour's zsysnum; the arch switch is the census's form (a), as
    // golib/runtime/ThreadCpuTime.cs does it. null for an arch with no mapping. No static field holds
    // the answer: a throwing initializer here would poison runtime_package.
    internal static (long getpid, long gettid, long tgkill, long exitGroup)? dieNumbersFor(Architecture arch) => arch switch
    {
        Architecture.X64 => (39, 186, 234, 231),
        Architecture.Arm64 => (172, 178, 131, 94),
        _ => null,
    };

    /// <summary>
    /// GolibTests' probe for dieFromSignal's per-arch numbers (S3 site 3): dieNumbersFor's answer, or
    /// null for an unmapped arch. Pure: no syscall.
    /// </summary>
    public static (long getpid, long gettid, long tgkill, long exitGroup)? GoDieNumbersProbe(Architecture arch) => dieNumbersFor(arch);

    [DllImport("libc", EntryPoint = "syscall", SetLastError = true)]
    private static extern long sys_syscall(long number, long a1, long a2, long a3);

    // dieFromSignal kills the program with sig by the kernel's DEFAULT action -- Go's
    // dieFromSignal (signal_unix.go), in the shape the managed host can honor. Reached from
    // runtime.sigpipe's die branch (EPIPE on stdout or stderr, SIGPIPE neither caught nor ignored in
    // Go's model) and from crash()'s SIGABRT.
    //
    // Go's body raises FIRST, so a handler Go forwards to (fwdSig) sees the signal, and only then
    // sets SIG_DFL and raises again. Here the "previous" disposition is the CLR's -- SIG_IGN for
    // SIGPIPE, which would swallow that first raise -- so it is skipped and the order is: unblock sig
    // on the raising thread, mark it unhandled, SIG_DFL, raise, and Go's exit(2) if still alive. The
    // disposition changes only here, in a process that is dying: a living process keeps the CLR's
    // SIGPIPE SIG_IGN, which .NET's own socket sends rely on (they carry no MSG_NOSIGNAL; with SIG_DFL
    // a Socket.Send to a closed peer kills the process -- measured 2026-09-26).
    //
    // RESIDUALS, named (F5 L2, 2026-09-26):
    //   * NOT a residual, though it was first sized as one: a program STARTED with SIGPIPE ignored.
    //     Go also dies there -- initsig installs Go's handler on SIGPIPE whatever it inherited
    //     (sigInstallGoHandler honors an inherited SIG_IGN only for SIGHUP and SIGINT) -- which is
    //     exactly why InitPosixSignalBridge never seeds SIGPIPE.
    //   * Notify(SIGPIPE) and a broken write to a NON-std fd: Go's handler receives the kernel's
    //     SIGPIPE and delivers it to the channel; under the CLR's SIG_IGN the kernel never raises it,
    //     so the channel stays empty. The write still returns EPIPE, as in Go. No row asserts the
    //     delivery: the one Notify(SIGPIPE) in GOROOT outside cmd/ is os's TestStdPipe, whose fd-3
    //     cases assert only EPIPE and a normal exit.
    //   * crash()'s SIGABRT now ends the process by SIGABRT (Go's behaviour) instead of throwing
    //     NotImplementedException from the `raise` stub.
    //   * darwin keeps its own bridge seed and the converted dieFromSignal until its own arc; neither
    //     is measured here (no darwin host).
    internal static void dieFromSignal(uint32 sig)
    {
        unblocksig(sig);

        // Mark the signal as unhandled to ensure it is forwarded.
        atomic.Store(ᏑhandlingSig.at<uint32>((nint)(sig)), 0);

        sys_signal((int)sig, SIG_DFL);

        // An arch with no mapping cannot raise by number. It is refused, never misread, and the process
        // still dies with Go's own fallback status: exactly what Go does below when the signal does not
        // end it.
        var numbers = dieNumbersFor(RuntimeInformation.ProcessArchitecture);

        if (numbers is null)
        {
            System.Console.Error.WriteLine("fatal: dieFromSignal: no tgkill/exit_group numbers for " + RuntimeInformation.ProcessArchitecture + "; exiting with status 2");
            System.Environment.Exit(2);
            return;
        }

        var (sysGetpid, sysGettid, sysTgkill, sysExitGroup) = numbers.Value;

        sys_syscall(sysTgkill, sys_syscall(sysGetpid, 0, 0, 0), sys_syscall(sysGettid, 0, 0, 0), sig);

        // The signal is thread-directed and unblocked, so the default action is taken before tgkill
        // returns; the yields are Go's own allowance for a system that delivers it late.
        System.Threading.Thread.Yield();
        System.Threading.Thread.Yield();
        System.Threading.Thread.Yield();

        // If we are still somehow running, just exit with the wrong status.
        sys_syscall(sysExitGroup, 2, 0, 0);
    }
}
