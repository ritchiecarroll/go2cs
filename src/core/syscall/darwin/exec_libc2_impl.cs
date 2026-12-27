// exec_libc2_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from or inspired by Go, whose notices they carry (license of record:
// LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Copyright 2009,2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - Exec: DERIVED FROM src/syscall/exec_unix.go, Go 1.26.11, func Exec. Execve receives unmanaged copies of argv and
//   envp, and the converted GOOS branch ladder is dropped.
// - forkExec: INSPIRED BY src/syscall/exec_unix.go, Go 1.26.11, func forkExec. Go's argument validation kept; the
//   child is started with posix_spawn in place of fork and exec.
// - pipe: INSPIRED BY src/syscall/zsyscall_darwin_amd64.go (generated from the declarations in
//   src/syscall/syscall_darwin.go, whose notice this file carries), Go 1.26.11, func pipe. Libc's pipe writes a
//   native pair that is copied into the caller's array.
// - runtime_BeforeExec, runtime_AfterExec, the posix_spawn seam and the native surface: original go2cs code.
//   Runtime_BeforeExec and runtime_AfterExec are empty bodies for bodyless declarations.

// The darwin exec seam -- forkExec over posix_spawn(3), Exec over an unmanaged execve(2), and the
// pipe both stand on -- darwin increment 10 (b), 2026-09-05: the darwin companion of the linux
// hand-own syscall/linux/exec_unix.cs (whole-file, 2026-08-22 / 09-02), whose header carries the
// design of record (docs/phase4/DESIGN-linux-exec.md §2, §3, §5.1) and the measured history: a child
// half that runs MANAGED code between fork() and execve() is unsound by rule in a multithreaded CLR
// process, and an execve handed managed argv/envp comes up with garbage argv and an EMPTY environ
// (the fork-bomb class, 96 processes in 7 minutes). Darwin's auto conversion has both walls --
// exec_libc2.cs's forkAndExecInChild runs rawSyscall(libc_fork_trampoline) and then managed code in
// the child; exec_unix.cs's Exec hands execveDarwin the boxes SlicePtrFromStrings built -- and a
// third of its own in the pipe every capture stands on. The SigIgnoreDisposition probe reached the
// first of them the moment increment 10 (a) opened LookPath.
//
// THREE DISPLACEMENTS, all through manualConversionFuncs ("syscall": forkExec, Exec, pipe ->
// goosDarwin -- a BODIED converted function is displaced only through the registry), each body here:
//
//   forkExec -- posix_spawn, the linux seam's mapping verbatim where darwin's ABI agrees and stated
//               where it differs. posix_spawnattr_t and posix_spawn_file_actions_t are POINTER-sized
//               opaque handles on darwin (init allocates behind them; the over-sized blocks below
//               hold the handle, as the linux blocks hold glibc's structs); sigset_t is a 32-bit
//               word; the flag values are Apple's (sys/spawn.h: SETPGROUP 0x0002, SETSIGMASK 0x0008,
//               SETSID 0x0400); pthread_sigmask's how-values are 1/2/3 where linux has 0/1/2;
//               TIOCSPGRP is the package's own darwin constant (0x80047476); a failed Foreground
//               transfer kills the child through kill(2), darwin having no syscall(2)-by-number
//               keystone; and the chdir action is posix_spawn_file_actions_addchdir_np (macOS
//               10.15+), probed by CALL exactly as the linux seam probes glibc 2.29+. The child's
//               ignored signals are those of a Go parent (runtime's signal_spawn). The
//               SysProcAttr fields that posix_spawn has no form of -- Chroot, Credential, Ptrace,
//               Setctty, Noctty -- go another way: a list of calls that the parent writes and a few
//               machine instructions make in the child (exec_child_darwin_impl.cs, 2026-12-26).
//   Exec     -- the linux hand-own's marshalling body: BytePtrFromString / SlicePtrFromStrings kept
//               as the EINVAL-on-embedded-NUL validators they also are, their boxes discarded, and
//               execve(2) given unmanaged copies; the rlimit restore and the BeforeExec/AfterExec
//               bracket keep their positions. The converted body's solaris/darwin/openbsd branch
//               ladder is dead under layout L3 (this file is darwin/) and is not carried.
//               runtime_BeforeExec / runtime_AfterExec: the empty bodies the linux seam argues for
//               (both are func(), nothing is computed, and the runtime state they would guard does
//               not exist in this model).
//   pipe     -- the shape runtime's increment 4 fixed one package over: the converted wrapper hands
//               the keystone `(uintptr)Ꮡp` for a ж<array<int32>>, a box whose storage is a managed
//               Int32[] -- under Q44 a TOKEN, never an address -- so pipe(2) would write through
//               junk. Here an 8-byte native pair is handed to libc and copied back into the box.
//               os.Pipe (os/exec's stdout/stderr capture) and Go's own forkExecPipe stand on it.
//
// SOUNDNESS RULE, the linux seam's and exec_windows.cs's: every buffer a native call receives lives
// in UNMANAGED memory for the duration of the call and is freed in a finally.
//
// THE FILE NAME IS LOAD-BEARING: exec_libc2.cs is an emitted darwin-only principal (Go's
// exec_libc2.go is darwin/openbsd), so this companion is routed by the L3 merge to darwin/ alone.
// exec_unix.cs exists on both unix flavours, and a companion named after it would be copied into
// linux/ beside the whole-file hand-own there.

[module: go.GoManualConversion]

namespace go;

using System;
using System.Runtime.InteropServices;
using errorspkg = errors_package;
using Δruntime = runtime_package;
using @internal;
// atomic.Pointer<Rlimit>.Load() is an extension on ж<atomic.Pointer<T>> declared in go.sync;
// without this import the only Load in scope is sync_package's map overload and Exec's rlimit
// restore binds to it (CS7036). rlimit.cs and the principal exec_libc2.cs carry the same line.
using go.sync;

partial class syscall_package {

// ============================== forkExec ==============================

// forkExec -- Go's validation preserved verbatim ahead of the spawn (exec_unix.go), then the seam.
internal static (nint pid, error err) forkExec(@string argv0, slice<@string> argv, ж<ProcAttr> Ꮡattr) {
    ref var attr = ref Ꮡattr.DerefOrNull();
    if (Ꮡattr == nil) {
        Ꮡattr = ᏑzeroProcAttr; attr = ref Ꮡattr.DerefOrNull();
    }
    var sys = attr.Sys;
    if (sys == nil) {
        sys = ᏑzeroSysProcAttr;
    }

    // Go's EINVAL-on-embedded-NUL contract, observable and kept: the validators run, their boxes
    // are discarded, and the buffers posix_spawn receives are the unmanaged ones the seam builds.
    error err = default!;
    (_, err) = BytePtrFromString(argv0);
    if (err != default!) {
        return (0, err);
    }
    (_, err) = SlicePtrFromStrings(argv);
    if (err != default!) {
        return (0, err);
    }
    (_, err) = SlicePtrFromStrings(attr.Env);
    if (err != default!) {
        return (0, err);
    }
    if (attr.Dir != ""u8) {
        (_, err) = BytePtrFromString(attr.Dir);
        if (err != default!) {
            return (0, err);
        }
    }

    // Both Setctty and Foreground use the Ctty field, but they give it slightly different meanings.
    // The texts are spelled here rather than referenced: the converter hoists a body's string
    // literals WITH the body, so forkExec's `…ˢ` hoists cease to exist the moment its body is
    // displaced, and a hand-own that referenced one would dangle.
    if ((~sys).Setctty && (~sys).Foreground) {
        return (0, errorspkg.New("both Setctty and Foreground set in SysProcAttr"u8));
    }
    if ((~sys).Setctty && (~sys).Ctty >= len(attr.Files)) {
        return (0, errorspkg.New("Setctty set but Ctty not valid in child"u8));
    }

    // Go converts Chroot to C form with its other strings, and a NUL in it is EINVAL before anything starts.
    if ((~sys).Chroot != ""u8) {
        var (_, chrootErr) = BytePtrFromString((~sys).Chroot);
        if (chrootErr != default!) {
            return (0, chrootErr);
        }
    }

    // What posix_spawn has no form of, a list of calls does (exec_child_darwin_impl.cs): these fields, and a child that is to
    // start with SIGUSR1 ignored, which signal_spawn cannot give it.
    if (needsChildPlan(ref (sys).DerefOrNull()) || (Δruntime.signal_heldIgnored((uint32)(nint)SIGUSR1) && childCode.Entry != IntPtr.Zero)) {
        return forkExecInChild(argv0, argv, ref attr, ref (sys).DerefOrNull());
    }

    return posixSpawnForkExec(argv0, argv, ref attr, ref (sys).DerefOrNull());
}

// go2cs HOST SEAM (not in Go): the directory a child starts in, as the converted-test host would have
// it -- the same seam under the same name as syscall/windows/exec_windows.cs (see there). Consulted
// with the executable and the directory the child would start in (attr.Dir, or this process's own when
// that is empty); null means "unchanged", and a program never has one.
internal static Func<string, string, string?>? childDirectoryComposer;

internal static @string composeChildDirectory(@string argv0, @string dir) {
    Func<string, string, string?>? composer = System.Threading.Volatile.Read(ref childDirectoryComposer);

    if (composer is null) {
        return dir;
    }

    string? composed = composer(argv0.ToString(), dir != ""u8 ? dir.ToString() : System.IO.Directory.GetCurrentDirectory());

    if (composed is null) {
        return dir;
    }

    return composed;
}

// go2cs HOST SEAM (not in Go), the environment half of childDirectoryComposer: a child the host moved
// keeps a PWD that names where it now starts. The twin of syscall/linux/exec_unix.cs's (see there for
// the measured case, cfile's TestIssue59563). On darwin the run root sits under /var, a link to
// /private/var, so the PWD os/exec sets and the directory the composer chose differ in spelling while
// naming the same directory, which is exactly what realpath settles here.
internal static slice<@string> respellChildPwd(slice<@string> env, @string dir) {
    string target = dir.ToString();
    string? canonicalTarget = spawnCanonicalPath(target);

    if (canonicalTarget is null) {
        return env;
    }

    for (nint i = len(env) - 1; i >= 0; i--) {
        string entry = env[i].ToString();

        if (!entry.StartsWith("PWD=", StringComparison.Ordinal)) {
            continue;
        }

        string pwd = entry[4..];

        if (pwd == target || !pwd.StartsWith('/') || spawnCanonicalPath(pwd) != canonicalTarget) {
            return env;
        }

        var entries = new @string[(int)len(env)];

        for (nint j = 0; j < len(env); j++) {
            entries[j] = env[j];
        }

        entries[i] = "PWD=" + target;
        return new slice<@string>(entries);
    }

    return env;
}

// realpath(3) with a NULL buffer, freed here; null on any failure.
internal static string? spawnCanonicalPath(string path) {
    IntPtr resolved = spawnRealpath(path, IntPtr.Zero);

    if (resolved == IntPtr.Zero) {
        return null;
    }

    try {
        return Marshal.PtrToStringUTF8(resolved);
    }
    finally {
        spawnFree(resolved);
    }
}

internal static (nint pid, error err) posixSpawnForkExec(@string argv0, slice<@string> argv, ref ProcAttr attr, ref SysProcAttr sys) {
    // libSystem's opaque handles, driven only through their init/destroy/add functions -- never by
    // layout knowledge. On darwin each block holds a pointer the init call allocates behind; the
    // allocations are the linux seam's sizes, generous over the 8 bytes darwin needs.
    IntPtr fileActions = IntPtr.Zero;
    IntPtr spawnAttr = IntPtr.Zero;
    IntPtr sigsetMask = IntPtr.Zero;
    IntPtr sigsetDefault = IntPtr.Zero;
    IntPtr pathz = IntPtr.Zero;
    IntPtr dirz = IntPtr.Zero;
    IntPtr argvVec = IntPtr.Zero;
    IntPtr envVec = IntPtr.Zero;

    try {
        pathz = MarshalStringZ(argv0);
        argvVec = MarshalStringVector(argv);

        // The directory is composed BEFORE the environment is marshalled, so a child the host moves
        // keeps a PWD that names where it starts (respellChildPwd).
        @string dir = composeChildDirectory(argv0, attr.Dir);

        envVec = MarshalStringVector(dir == attr.Dir ? attr.Env : respellChildPwd(attr.Env, dir));

        fileActions = Marshal.AllocHGlobal(128);
        int rc = posix_spawn_file_actions_init(fileActions);
        if (rc != 0) {
            Marshal.FreeHGlobal(fileActions);
            fileActions = IntPtr.Zero;
            return (0, (Errno)(uintptr)rc);
        }

        spawnAttr = Marshal.AllocHGlobal(512);
        rc = posix_spawnattr_init(spawnAttr);
        if (rc != 0) {
            Marshal.FreeHGlobal(spawnAttr);
            spawnAttr = IntPtr.Zero;
            return (0, (Errno)(uintptr)rc);
        }

        // The child's working directory rides an action so it happens child-side, in order, before
        // exec -- macOS 10.15+; probed by call, never by version string, the miss a NAMED error.
        // `dir` was composed above.
        if (dir != ""u8) {
            dirz = MarshalStringZ(dir);
            try {
                rc = posix_spawn_file_actions_addchdir_np(fileActions, dirz);
            }
            catch (EntryPointNotFoundException) {
                return (0, errorspkg.New("posix_spawn seam: ProcAttr.Dir needs posix_spawn_file_actions_addchdir_np (macOS 10.15+)"u8));
            }
            if (rc != 0) {
                return (0, (Errno)(uintptr)rc);
            }
        }

        // Go's child-side fd shuffle, expressed as data (the linux seam's §3): pass 1 lifts any
        // source that sits inside the already-written target zone up to a scratch fd; pass 2 dup2s
        // every source into its child slot -- adddup2(i,i) is POSIX's defined way to CLEAR
        // close-on-exec on an inherited fd; pass 3 closes the scratch fds. Everything else in the
        // parent is close-on-exec by ForkLock discipline, exactly as in Go. Child fds the caller did
        // NOT provide below the std triple are closed, matching Go's guarantee that a short Files
        // list yields CLOSED std descriptors, not inherited ones.
        nint childCount = len(attr.Files);
        nint scratchBase = childCount;
        for (nint fi = 0; fi < childCount; fi++) {
            nint parentFd = ((nint)attr.Files[fi]);
            if (parentFd >= scratchBase) {
                scratchBase = parentFd + 1;
            }
        }

        var sources = new nint[childCount];
        for (nint i = 0; i < childCount; i++) {
            sources[i] = ((nint)attr.Files[i]);
        }

        nint nextScratch = scratchBase;
        var scratches = new System.Collections.Generic.List<nint>();
        for (nint i = 0; i < childCount; i++) {
            if (sources[i] >= 0 && sources[i] < i) {
                rc = posix_spawn_file_actions_adddup2(fileActions, (int)sources[i], (int)nextScratch);
                if (rc != 0) {
                    return (0, (Errno)(uintptr)rc);
                }
                sources[i] = nextScratch;
                scratches.Add(nextScratch);
                nextScratch++;
            }
        }
        for (nint i = 0; i < childCount; i++) {
            if (sources[i] < 0) {
                // A nil entry of os.ProcAttr.Files: the child starts with that descriptor closed.
                rc = addCloseAlways(fileActions, (int)i);
                if (rc != 0) {
                    return (0, (Errno)(uintptr)rc);
                }
                continue;
            }
            rc = posix_spawn_file_actions_adddup2(fileActions, (int)sources[i], (int)i);
            if (rc != 0) {
                return (0, (Errno)(uintptr)rc);
            }
        }
        foreach (nint scratch in scratches) {
            rc = posix_spawn_file_actions_addclose(fileActions, (int)scratch);
            if (rc != 0) {
                return (0, (Errno)(uintptr)rc);
            }
        }
        for (nint i = childCount; i < 3; i++) {
            rc = addCloseAlways(fileActions, (int)i);
            if (rc != 0) {
                return (0, (Errno)(uintptr)rc);
            }
        }

        // Attributes: the child's signal mask is this thread's, as in Go (msigrestore). exec resets caught handlers to
        // their default, so the mask and any IGNORED disposition are the signal state that survives into the new image; the
        // ignored signals follow at the spawn. The CLR blocks no signal on the threads it runs managed code on. Then the
        // billed pgid/sid requests.
        sigsetMask = Marshal.AllocHGlobal(128);
        sigemptyset(sigsetMask);
        pthread_sigmask(SIG_BLOCK, IntPtr.Zero, sigsetMask);
        short flags = POSIX_SPAWN_SETSIGMASK;
        rc = posix_spawnattr_setsigmask(spawnAttr, sigsetMask);
        if (rc != 0) {
            return (0, (Errno)(uintptr)rc);
        }
        if (sys.Setpgid || sys.Foreground) {
            flags |= POSIX_SPAWN_SETPGROUP;
            rc = posix_spawnattr_setpgroup(spawnAttr, (int)sys.Pgid);
            if (rc != 0) {
                return (0, (Errno)(uintptr)rc);
            }
        }
        if (sys.Setsid) {
            flags |= POSIX_SPAWN_SETSID;
        }

        // The spawn window itself keeps Go's ForkLock discipline: fds created elsewhere stay
        // close-on-exec-atomic relative to the child's inheritance snapshot.
        acquireForkLock();
        int childPid;
        try {
            // The child starts with the signals ignored that a Go parent in this state ignores (signal_spawn). The
            // others that this process ignores, SIGPIPE first of all, which the CLR ignores, go to their default.
            int spawned = 0;
            sigsetDefault = Marshal.AllocHGlobal(128);
            sigemptyset(sigsetDefault);
            rc = Δruntime.signal_spawn(onlyIgnoredHere => {
                short allFlags = flags;
                if (onlyIgnoredHere != 0) {
                    for (int sig = 1; sig <= 31; sig++) {
                        if ((onlyIgnoredHere >> sig & 1) != 0) {
                            sigaddset(sigsetDefault, sig);
                        }
                    }
                    allFlags |= POSIX_SPAWN_SETSIGDEF;
                    int rcDefault = posix_spawnattr_setsigdefault(spawnAttr, sigsetDefault);
                    if (rcDefault != 0) {
                        return rcDefault;
                    }
                }
                int rcFlags = posix_spawnattr_setflags(spawnAttr, allFlags);
                if (rcFlags != 0) {
                    return rcFlags;
                }
                unsafe {
                    int pid;
                    int rcSpawn = posixSpawnCall(posixSpawnFn, &pid, pathz, fileActions, spawnAttr, argvVec, envVec);
                    spawned = pid;
                    return rcSpawn;
                }
            });
            childPid = spawned;
        }
        finally {
            releaseForkLock();
        }

        // libSystem reports child-setup and exec failures synchronously in rc (a missing binary is
        // ENOENT HERE) and reaps any partially-created child itself -- no zombie to wait for.
        if (rc != 0) {
            return (0, (Errno)(uintptr)rc);
        }

        // Foreground: place the child's process group in the terminal's foreground, from the PARENT.
        // Go's child performs ioctl(Ctty, TIOCSPGRP, &pgrp) between fork and exec with every signal
        // blocked; posix_spawn has no such action, so the mapping is SETPGROUP above plus this call
        // after the spawn returns. The residual window -- the exec'd image can run before the
        // transfer lands -- is stated rather than hidden; the transfer itself is exact: the group is
        // the child's own pid when Pgid is 0, as in Go. SIGTTOU is blocked on THIS thread for the
        // call: the kernel stops a background caller with SIGTTOU deliverable, and refuses it with
        // the signal blocked.
        if (sys.Foreground) {
            int pgrp = sys.Pgid != 0 ? (int)sys.Pgid : childPid;
            IntPtr pgrpBuf = Marshal.AllocHGlobal(sizeof(int));
            IntPtr blockSet = Marshal.AllocHGlobal(128);
            IntPtr savedSet = Marshal.AllocHGlobal(128);
            try {
                Marshal.WriteInt32(pgrpBuf, pgrp);
                sigemptyset(blockSet);
                sigaddset(blockSet, (int)SIGTTOU);
                pthread_sigmask(SIG_BLOCK, blockSet, savedSet);
                int rcIoctl, errnoIoctl = 0;
                try {
                    rcIoctl = ioctl((int)sys.Ctty, (ulong)TIOCSPGRP, pgrpBuf);
                    if (rcIoctl < 0) {
                        errnoIoctl = Marshal.GetLastPInvokeError();
                    }
                }
                finally {
                    pthread_sigmask(SIG_SETMASK, savedSet, IntPtr.Zero);
                }
                if (rcIoctl < 0) {
                    // Go's child reports the ioctl failure as the spawn's error (childerror); the
                    // child here already exists, so it is killed AND REAPED before the error is
                    // returned -- Go's own shape (exec_unix.go: "wait for it to exit, to make sure
                    // the zombies don't accumulate", retried over EINTR). The reap is load-bearing
                    // precisely HERE and nowhere else on this seam: forkExec returns an ERROR on
                    // this path, so os/exec never builds a Process and nothing ever waits. The
                    // header's "this process's own first wait is the only reaper" is true of a
                    // child that SUCCEEDS; it cannot absorb one discarded here. The status pointer
                    // is NULL rather than Go's &wstatus because Go discards it on this path too,
                    // and NULL keeps the call clear of the box-address question the pipe body
                    // above exists for.
                    //
                    // DIVERGENCE from the linux twin, stated rather than left to be found:
                    // syscall/linux/exec_unix.cs -- the design of record -- kills without reaping
                    // while carrying the same "as Go's parent reaps" comment. That half is its
                    // owner's to route and is not touched from here; this seam diverges toward Go.
                    unsafe {
                        killCall(killFn, childPid, (int)SIGKILL);
                    }
                    var (_, werr) = wait4(childPid, nil, 0, nil);
                    while (AreEqual(werr, EINTR)) {
                        (_, werr) = wait4(childPid, nil, 0, nil);
                    }
                    return (0, (Errno)(uintptr)errnoIoctl);
                }
            }
            finally {
                Marshal.FreeHGlobal(pgrpBuf);
                Marshal.FreeHGlobal(blockSet);
                Marshal.FreeHGlobal(savedSet);
            }
        }

        return (childPid, default!);
    }
    finally {
        if (sigsetMask != IntPtr.Zero) {
            Marshal.FreeHGlobal(sigsetMask);
        }
        if (sigsetDefault != IntPtr.Zero) {
            Marshal.FreeHGlobal(sigsetDefault);
        }
        if (spawnAttr != IntPtr.Zero) {
            posix_spawnattr_destroy(spawnAttr);
            Marshal.FreeHGlobal(spawnAttr);
        }
        if (fileActions != IntPtr.Zero) {
            posix_spawn_file_actions_destroy(fileActions);
            Marshal.FreeHGlobal(fileActions);
        }
        FreeStringVector(argvVec);
        FreeStringVector(envVec);
        if (dirz != IntPtr.Zero) {
            Marshal.FreeHGlobal(dirz);
        }
        if (pathz != IntPtr.Zero) {
            Marshal.FreeHGlobal(pathz);
        }
    }
}

// addCloseAlways closes fd in the child whether or not it is open there: darwin's posix_spawn fails when a close does.
private static int addCloseAlways(IntPtr fileActions, int fd) {
    int rc = posix_spawn_file_actions_addopen(fileActions, fd, "/dev/null", O_RDONLY, 0);
    return rc != 0 ? rc : posix_spawn_file_actions_addclose(fileActions, fd);
}

// ============================== Exec ==============================

// The bodies the linux seam argues for. Empty is the whole implementation: both are func(), nothing
// is computed, and the runtime state they would guard does not exist in this model.
internal static partial void runtime_BeforeExec() {
}

internal static partial void runtime_AfterExec() {
}

// Exec invokes the execve(2) system call -- the linux hand-own's marshalling body, one flavour over.
public static error /*err*/ Exec(@string argv0, slice<@string> argv, slice<@string> envv) {
    error err = default!;

    // Validation only -- Go's EINVAL-on-embedded-NUL contract. The boxes these produce are
    // deliberately discarded; the buffers execve actually receives are the unmanaged ones below.
    (_, err) = BytePtrFromString(argv0);
    if (err != default!) {
        return err;
    }
    (_, err) = SlicePtrFromStrings(argv);
    if (err != default!) {
        return err;
    }
    (_, err) = SlicePtrFromStrings(envv);
    if (err != default!) {
        return err;
    }

    IntPtr argv0ʋ = IntPtr.Zero;
    IntPtr argvʋ = IntPtr.Zero;
    IntPtr envvʋ = IntPtr.Zero;

    try {
        argv0ʋ = MarshalStringZ(argv0);
        argvʋ = MarshalStringVector(argv);
        envvʋ = MarshalStringVector(envv);

        runtime_BeforeExec();
        var rlim = ᏑorigRlimitNofile.Load();
        if (rlim != nil) {
            Setrlimit(RLIMIT_NOFILE, rlim);
        }
        // The new image starts with the signals ignored that Go's would: exec resets a caught signal and keeps an
        // ignored one, and the CLR ignores SIGPIPE.
        Errno err1 = (Errno)(uintptr)Δruntime.signal_spawn(onlyIgnoredHere => {
            var changed = new System.Collections.Generic.List<(int sig, (ulong handler, uint32 mask, int32 flags) action)>();
            for (int sig = 1; sig <= 31; sig++) {
                if ((onlyIgnoredHere >> sig & 1) != 0) {
                    changed.Add((sig, Δruntime.GoSigactionQuery(sig)));
                    // A handler that does nothing, C's abs, and not the default: until execve the rest of the program goes
                    // on, and a write to a closed pipe would end it there. execve resets a caught signal.
                    Δruntime.GoSigactionInstall(sig, (ulong)NativeLibrary.GetExport(NativeLibrary.GetMainProgramHandle(), "abs"), 0, SA_RESTARTʟ);
                }
            }
            int rc = execve(argv0ʋ, argvʋ, envvʋ);
            // Reached only when execve FAILED -- on success this process is already gone, and the
            // finally below never runs, which is correct: the image that owned the memory is gone too.
            int errno = rc < 0 ? Marshal.GetLastPInvokeError() : 0;
            foreach (var (sig, action) in changed) {
                Δruntime.GoSigactionInstall(sig, action.handler, action.mask, action.flags);
            }
            return errno;
        });
        runtime_AfterExec();
        return err1;
    }
    finally {
        FreeStringVector(envvʋ);
        FreeStringVector(argvʋ);
        if (argv0ʋ != IntPtr.Zero) {
            Marshal.FreeHGlobal(argv0ʋ);
        }
    }
}

// ============================== pipe ==============================

// pipe(2) -- Go: `func pipe(p *[2]int32) (err error)`, the //sys wrapper zsyscall_darwin_amd64.go
// generates. The native pair is written by libc and copied into the caller's box, which never
// leaves managed memory.
internal static error /*err*/ pipe([GoArrayDims(2)] ж<array<int32>> Ꮡp) {
    IntPtr fds = Marshal.AllocHGlobal(8);
    try {
        Marshal.WriteInt32(fds, 0, -1);
        Marshal.WriteInt32(fds, 4, -1);
        if (pipe_libc(fds) != 0) {
            return errnoErr((Errno)(uintptr)Marshal.GetLastPInvokeError());
        }
        ref var p = ref Ꮡp.Value;
        p[0] = Marshal.ReadInt32(fds, 0);
        p[1] = Marshal.ReadInt32(fds, 4);
        return default!;
    }
    finally {
        Marshal.FreeHGlobal(fds);
    }
}

// ============================== the native surface ==============================

// MarshalStringZ copies a Go string into unmanaged memory as NUL-terminated UTF-8 bytes.
internal static IntPtr MarshalStringZ(@string value) {
    byte[] bytes = ((slice<byte>)value).ToArray();
    IntPtr buffer = Marshal.AllocHGlobal(bytes.Length + 1);
    Marshal.Copy(bytes, 0, buffer, bytes.Length);
    Marshal.WriteByte(buffer, bytes.Length, 0);
    return buffer;
}

// MarshalStringVector builds a NULL-terminated char** in unmanaged memory. A nil slice yields an
// empty vector -- Go's own SlicePtrFromStrings semantics (an empty child environment, never an
// inherited one).
internal static IntPtr MarshalStringVector(slice<@string> values) {
    nint count = len(values);
    IntPtr vector = Marshal.AllocHGlobal((int)((count + 1) * IntPtr.Size));
    for (nint i = 0; i < count; i++) {
        Marshal.WriteIntPtr(vector, (int)(i * IntPtr.Size), MarshalStringZ(values[i]));
    }
    Marshal.WriteIntPtr(vector, (int)(count * IntPtr.Size), IntPtr.Zero);
    return vector;
}

internal static void FreeStringVector(IntPtr vector) {
    if (vector == IntPtr.Zero) {
        return;
    }
    for (int i = 0; ; i += IntPtr.Size) {
        IntPtr entry = Marshal.ReadIntPtr(vector, i);
        if (entry == IntPtr.Zero) {
            break;
        }
        Marshal.FreeHGlobal(entry);
    }
    Marshal.FreeHGlobal(vector);
}

// Apple's flag values (sys/spawn.h) and signal-mask how-values (sys/signal.h) -- darwin's, not
// glibc's: SIG_BLOCK/SIG_UNBLOCK/SIG_SETMASK are 1/2/3 here where linux has 0/1/2.
internal const short POSIX_SPAWN_SETPGROUP = 0x0002;
internal const short POSIX_SPAWN_SETSIGDEF = 0x0004;
internal const short POSIX_SPAWN_SETSIGMASK = 0x0008;
internal const short POSIX_SPAWN_SETSID = 0x0400;
internal const int SIG_BLOCK = 1;
internal const int SA_RESTARTʟ = 2;
internal const int SIG_SETMASK = 3;

private const string libSystemB = "/usr/lib/libSystem.B.dylib";

// posix_spawn(3) and kill(2) are reached through function pointers that golib's import resolver binds
// (GoCgoDynamicImports.Resolve, the binding os's readdir_r uses), not through DllImport, so that one helper
// per call can take the call as a pointer: production passes the resolved libc function, and GolibTests'
// darwin transition tests pass an [UnmanagedCallersOnly] probe through the public seams below. Every argument
// is blittable (int, int*, IntPtr), so the call needs no marshalling stub.
private static unsafe delegate* unmanaged[Cdecl]<int*, IntPtr, IntPtr, IntPtr, IntPtr, IntPtr, int> s_posixSpawn;
private static unsafe delegate* unmanaged[Cdecl]<int, int, int> s_kill;

private static unsafe delegate* unmanaged[Cdecl]<int*, IntPtr, IntPtr, IntPtr, IntPtr, IntPtr, int> posixSpawnFn {
    get {
        if (s_posixSpawn == null) {
            s_posixSpawn = (delegate* unmanaged[Cdecl]<int*, IntPtr, IntPtr, IntPtr, IntPtr, IntPtr, int>)GoCgoDynamicImports.Resolve("posix_spawn", libSystemB);
        }
        return s_posixSpawn;
    }
}

private static unsafe delegate* unmanaged[Cdecl]<int, int, int> killFn {
    get {
        if (s_kill == null) {
            s_kill = (delegate* unmanaged[Cdecl]<int, int, int>)GoCgoDynamicImports.Resolve("kill", libSystemB);
        }
        return s_kill;
    }
}

// posixSpawnCall makes the spawn inside the syscall window. The parent blocks here until the child has
// exec'd, the wait Go's parent spends in readlen on the exec pipe, which is a bracketed syscall().
internal static unsafe int posixSpawnCall(delegate* unmanaged[Cdecl]<int*, IntPtr, IntPtr, IntPtr, IntPtr, IntPtr, int> fn, int* pid, IntPtr path, IntPtr fileActions, IntPtr attrp, IntPtr argv, IntPtr envp) {
    runtime_package.syscallEntersyscall();
    try {
        return fn(pid, path, fileActions, attrp, argv, envp);
    }
    finally {
        runtime_package.syscallExitsyscall();
    }
}

// killCall makes the kill inside the syscall window: Go's kill is syscall() (zsyscall_darwin_amd64.go:403).
internal static unsafe int killCall(delegate* unmanaged[Cdecl]<int, int, int> fn, int pid, int sig) {
    runtime_package.syscallEntersyscall();
    try {
        return fn(pid, sig);
    }
    finally {
        runtime_package.syscallExitsyscall();
    }
}

// GoPosixSpawnCall and GoKillCall are GolibTests' seams: each runs its helper with fn as the native function.
public static unsafe int GoPosixSpawnCall(nint fn) => posixSpawnCall((delegate* unmanaged[Cdecl]<int*, IntPtr, IntPtr, IntPtr, IntPtr, IntPtr, int>)fn, null, IntPtr.Zero, IntPtr.Zero, IntPtr.Zero, IntPtr.Zero, IntPtr.Zero);

public static unsafe int GoKillCall(nint fn) => killCall((delegate* unmanaged[Cdecl]<int, int, int>)fn, 0, 0);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_init(IntPtr fileActions);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_destroy(IntPtr fileActions);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_adddup2(IntPtr fileActions, int fd, int newFd);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_addclose(IntPtr fileActions, int fd);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_addchdir_np(IntPtr fileActions, IntPtr path);

[DllImport(libSystemB, SetLastError = false, EntryPoint = "realpath")]
internal static extern IntPtr spawnRealpath([MarshalAs(UnmanagedType.LPUTF8Str)] string path, IntPtr resolved);

[DllImport(libSystemB, SetLastError = false, EntryPoint = "free")]
internal static extern void spawnFree(IntPtr pointer);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_init(IntPtr attrp);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_destroy(IntPtr attrp);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_setflags(IntPtr attrp, short flags);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_setpgroup(IntPtr attrp, int pgroup);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_setsigmask(IntPtr attrp, IntPtr sigmask);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawnattr_setsigdefault(IntPtr attrp, IntPtr sigdefault);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int posix_spawn_file_actions_addopen(IntPtr fileActions, int fd, [MarshalAs(UnmanagedType.LPUTF8Str)] string path, int oflag, ushort mode);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int sigemptyset(IntPtr set);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int sigaddset(IntPtr set, int signum);

[DllImport(libSystemB, SetLastError = false)]
internal static extern int pthread_sigmask(int how, IntPtr set, IntPtr oldset);

// ioctl(2) returns -1 and SETS errno, so the errno is read back through SetLastError.
[DllImport(libSystemB, SetLastError = true)]
internal static extern int ioctl(int fd, ulong request, IntPtr arg);

[DllImport(libSystemB, SetLastError = true)]
internal static extern int execve(IntPtr path, IntPtr argv, IntPtr envp);

[DllImport(libSystemB, EntryPoint = "pipe", SetLastError = true)]
private static extern int pipe_libc(IntPtr fds);

} // end syscall_package
