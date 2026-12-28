// exec_child_darwin_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are derived from Go, whose notices they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - forkExecInChild: DERIVED FROM src/syscall/exec_unix.go, Go 1.26.12, func forkExec, from the fork lock on, and
//   src/syscall/exec_libc2.go, func forkAndExecInChild.
// - childCalls: DERIVED FROM src/syscall/exec_libc2.go, Go 1.26.12, func forkAndExecInChild. The calls the child makes, in
//   Go's order and with Go's arguments, written into a list instead of made.
// - childPlan, childCode: original go2cs code.

// A CHILD THAT RUNS A LIST OF CALLS
//
// exec_libc2_impl.cs starts a child with posix_spawn, which has no form of five SysProcAttr fields: Chroot, Credential, Ptrace,
// Setctty and Noctty. For a command that sets one of them this is linux/exec_child_linux_impl.cs, whose header says why no
// managed code may run in the child, over again: the parent writes down the calls that Go's child makes, and childCode, some
// fifty machine instructions, makes them one after the other. The first is fork, the last is execve.
//
// macOS has no stable system call numbers, so the calls are libSystem's functions, by address, as Go's own are. fork copies the
// process: the child has a list, a stack and an errno of its own.

[module: go.GoManualConversion]

namespace go;

using errorspkg = errors_package;
using Δruntime = runtime_package;
using go.golib;
using go.sync;
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;

partial class syscall_package {

// needsChildPlan reports whether sys asks for something posix_spawn has no form of.
internal static bool needsChildPlan(ref SysProcAttr sys) {
    return sys.Chroot != ""u8 || sys.Credential != nil || sys.Ptrace || sys.Setctty || sys.Noctty;
}

// childPlan is a list of function calls in native memory, with the buffers they point to, that childCode makes in the child.
// Its layout is childCode's: the result, the address of the calls after a failure, the address of the parent's calls after fork,
// the address of the first call, the address of __error, which answers where errno is; then the calls, eight words each: the
// function's address, three arguments, the address of the first argument or zero, what is done with the result, the address the
// result is stored at or zero, and a word that is not used.
internal sealed unsafe class childPlan : IDisposable {
    // What childCode does with a call's result.
    private const long Ignored = 0; // nothing
    private const long Checked = 1; // an error ends the child; anything else is stored at the address, if there is one
    private const long Split = 2;   // fork: the child goes on, and the parent takes its own list
    private const long Return = 3;  // childCode returns

    private const int HeaderWords = 5;
    private const int CallWords = 8;

    private readonly List<long[]> m_calls = [];
    private readonly List<IntPtr> m_buffers = [];

    public void Dispose() {
        foreach (IntPtr buffer in m_buffers) {
            Marshal.FreeHGlobal(buffer);
        }
        m_buffers.Clear();
    }

    // Buffer answers size zeroed bytes that live as long as the plan.
    public byte* Buffer(nint size) {
        IntPtr buffer = Marshal.AllocHGlobal(size + sizeof(long));
        m_buffers.Add(buffer);
        new Span<byte>((void*)buffer, checked((int)(size + sizeof(long)))).Clear();
        return (byte*)buffer;
    }

    // Bytes answers a copy of value, which has no terminator of its own.
    public byte* Bytes(ReadOnlySpan<byte> value) {
        byte* buffer = Buffer(value.Length);
        value.CopyTo(new Span<byte>(buffer, value.Length));
        return buffer;
    }

    // Call adds a call whose error ends the child.
    public void Call(string function, uintptr a1 = default, uintptr a2 = default, uintptr a3 = default) {
        add(Checked, null, function, a1, a2, a3);
    }

    // CallInto is Call, and keeps the result, 32 bits of it.
    public void CallInto(int* cell, string function) {
        add(Checked, cell, function, default, default, default);
    }

    // CallAnyway adds a call whose error Go's child does not look at.
    public void CallAnyway(string function, uintptr a1 = default, uintptr a2 = default, uintptr a3 = default) {
        add(Ignored, null, function, a1, a2, a3);
    }

    // Fork adds the call that starts the child: what was added before it runs in the parent, what follows in the child.
    public void Fork() {
        add(Split, null, "fork", default, default, default);
    }

    private void add(long mode, int* address, string function, uintptr a1, uintptr a2, uintptr a3) {
        m_calls.Add([GoCgoDynamicImports.Resolve(function, libSystemB), (long)a1, (long)a2, (long)a3, 0, mode, (long)address, 0]);
    }

    // Run makes the calls. It answers fork's result to the parent: the child's process ID, or a negated errno.
    // A call that fails in the child sends its errno to pipe. The parent restores the signal mask at savedMask.
    public long Run(nint pipe, byte* savedMask) {
        IntPtr code = childCode.Entry;
        int child = m_calls.Count;

        // After a failure: the errno goes to the pipe, and the child ends (Go's childerror). Go calls exit; here _exit, since
        // exit would run what the parent's libraries registered to run at their own end.
        long* plan = (long*)Buffer((HeaderWords + (child + 4) * CallWords) * sizeof(long));
        CallAnyway("write", (uintptr)pipe, (uintptr)plan, sizeof(long));
        CallAnyway("_exit", 253);

        // The parent's side of fork.
        CallAnyway("pthread_sigmask", SIG_SETMASK, (uintptr)savedMask);
        add(Return, null, "getpid", default, default, default);

        long* calls = plan + HeaderWords;
        plan[1] = (long)(calls + child * CallWords);
        plan[2] = (long)(calls + (child + 2) * CallWords);
        plan[3] = (long)calls;
        plan[4] = GoCgoDynamicImports.Resolve("__error", libSystemB);

        for (int i = 0; i < m_calls.Count; i++) {
            m_calls[i].CopyTo(new Span<long>(calls + i * CallWords, CallWords));
        }

        return ((delegate* unmanaged<long*, long>)code)(plan);
    }
}

// childCode is the routine that makes a childPlan's calls: position-independent machine code in a page of its own, which
// is written first and made executable, and no longer writable, afterwards. The text beside each instruction is Go
// assembler; both listings are the same program, and `go tool asm` answers these bytes for them. A function with a variable
// number of arguments, ioctl and fcntl, takes the third one from the stack on arm64, and on amd64 the number of its arguments
// in vector registers in AX.
internal static unsafe class childCode {
    private static readonly byte[] s_amd64 =
    [
        // DI is the plan. BX is the call, R12 the plan.
        0x53,                                //          PUSHQ BX
        0x41, 0x54,                          //          PUSHQ R12
        0x48, 0x83, 0xec, 0x08,              //          SUBQ $8, SP
        0x49, 0x89, 0xfc,                    //          MOVQ DI, R12
        0x48, 0x8b, 0x5f, 0x18,              //          MOVQ 24(DI), BX
        0x48, 0x8b, 0x7b, 0x08,              // next:    MOVQ 8(BX), DI
        0x48, 0x8b, 0x73, 0x10,              //          MOVQ 16(BX), SI
        0x48, 0x8b, 0x53, 0x18,              //          MOVQ 24(BX), DX
        0x48, 0x8b, 0x43, 0x20,              //          MOVQ 32(BX), AX
        0x48, 0x85, 0xc0,                    //          TESTQ AX, AX
        0x74, 0x03,                          //          JEQ call
        0x48, 0x8b, 0x38,                    //          MOVQ 0(AX), DI
        0x31, 0xc0,                          // call:    XORL AX, AX
        0xff, 0x13,                          //          CALL 0(BX)
        0x48, 0x8b, 0x4b, 0x28,              //          MOVQ 40(BX), CX
        0x48, 0x8b, 0x53, 0x30,              //          MOVQ 48(BX), DX
        0x48, 0x83, 0xc3, 0x40,              //          ADDQ $64, BX
        0x48, 0x83, 0xf9, 0x00,              //          CMPQ CX, $0
        0x74, 0xd2,                          //          JEQ next
        0x48, 0x83, 0xf9, 0x03,              //          CMPQ CX, $3
        0x74, 0x44,                          //          JEQ return
        0x83, 0xf8, 0xff,                    //          CMPL AX, $-1
        0x74, 0x21,                          //          JEQ failed
        0x48, 0x83, 0xf9, 0x02,              //          CMPQ CX, $2
        0x74, 0x09,                          //          JEQ split
        0x48, 0x85, 0xd2,                    //          TESTQ DX, DX
        0x74, 0xbc,                          //          JEQ next
        0x89, 0x02,                          //          MOVL AX, 0(DX)
        0xeb, 0xb8,                          //          JMP next
        0x85, 0xc0,                          // split:   TESTL AX, AX
        0x74, 0xb4,                          //          JEQ next
        0x48, 0x63, 0xc0,                    //          MOVLQSX AX, AX
        0x49, 0x89, 0x04, 0x24,              // parent:  MOVQ AX, 0(R12)
        0x49, 0x8b, 0x5c, 0x24, 0x10,        //          MOVQ 16(R12), BX
        0xeb, 0xa6,                          //          JMP next
        0x41, 0xff, 0x54, 0x24, 0x20,        // failed:  CALL 32(R12)
        0x8b, 0x00,                          //          MOVL 0(AX), AX
        0x48, 0x83, 0x7b, 0xe8, 0x02,        //          CMPQ -24(BX), $2
        0x74, 0x0b,                          //          JEQ nochild
        0x49, 0x89, 0x04, 0x24,              //          MOVQ AX, 0(R12)
        0x49, 0x8b, 0x5c, 0x24, 0x08,        //          MOVQ 8(R12), BX
        0xeb, 0x8d,                          //          JMP next
        0x48, 0xf7, 0xd8,                    // nochild: NEGQ AX
        0xeb, 0xd7,                          //          JMP parent
        0x49, 0x8b, 0x04, 0x24,              // return:  MOVQ 0(R12), AX
        0x48, 0x83, 0xc4, 0x08,              //          ADDQ $8, SP
        0x41, 0x5c,                          //          POPQ R12
        0x5b,                                //          POPQ BX
        0xc3,                                //          RET
    ];

    private static readonly uint[] s_arm64 =
    [
        // R0 is the plan. R19 is the call, R20 the plan.
        0xd100c3ff, //          SUB $48, RSP
        0xa9017bfd, //          STP (R29, R30), 16(RSP)
        0xa90253f3, //          STP (R19, R20), 32(RSP)
        0xaa0003f4, //          MOVD R0, R20
        0xf9400c13, //          MOVD 24(R0), R19
        0xa9408660, // next:    LDP 8(R19), (R0, R1)
        0xa941a262, //          LDP 24(R19), (R2, R8)
        0xb4000048, //          CBZ R8, call
        0xf9400100, //          MOVD 0(R8), R0
        0xf90003e2, // call:    MOVD R2, 0(RSP)
        0xf9400268, //          MOVD 0(R19), R8
        0xd63f0100, //          CALL (R8)
        0xa942aa69, //          LDP 40(R19), (R9, R10)
        0x91010273, //          ADD $64, R19
        0xb4fffee9, //          CBZ R9, next
        0xf1000d3f, //          CMP $3, R9
        0x54000300, //          BEQ return
        0x3100041f, //          CMNW $1, R0
        0x54000160, //          BEQ failed
        0xf100093f, //          CMP $2, R9
        0x54000080, //          BEQ split
        0xb4fffe0a, //          CBZ R10, next
        0xb9000140, //          MOVW R0, 0(R10)
        0x17ffffee, //          B next
        0x34fffda0, // split:   CBZW R0, next
        0x93407c00, //          SXTW R0, R0
        0xf9000280, // parent:  MOVD R0, 0(R20)
        0xf9400a93, //          MOVD 16(R20), R19
        0x17ffffe9, //          B next
        0xf9401288, // failed:  MOVD 32(R20), R8
        0xd63f0100, //          CALL (R8)
        0xb9400000, //          MOVWU 0(R0), R0
        0xf85e8269, //          MOVD -24(R19), R9
        0xf100093f, //          CMP $2, R9
        0x54000080, //          BEQ nochild
        0xf9000280, //          MOVD R0, 0(R20)
        0xf9400693, //          MOVD 8(R20), R19
        0x17ffffe0, //          B next
        0xcb0003e0, // nochild: NEG R0, R0
        0x17fffff3, //          B parent
        0xf9400280, // return:  MOVD 0(R20), R0
        0xa94253f3, //          LDP 32(RSP), (R19, R20)
        0xa9417bfd, //          LDP 16(RSP), (R29, R30)
        0x9100c3ff, //          ADD $48, RSP
        0xd65f03c0, //          RET
    ];

    private static readonly Lazy<IntPtr> s_entry = new(load);

    // Entry is the routine, or zero where the system grants no executable memory.
    public static IntPtr Entry => s_entry.Value;

    private static IntPtr load() {
        ReadOnlySpan<byte> code = RuntimeInformation.ProcessArchitecture switch {
            Architecture.X64 => s_amd64,
            Architecture.Arm64 => MemoryMarshal.AsBytes<uint>(s_arm64),
            _ => []
        };

        if (code.IsEmpty) {
            return IntPtr.Zero;
        }

        nint size = Environment.SystemPageSize;
        IntPtr page = mmapʟ(IntPtr.Zero, size, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANON, -1, 0);

        if (page == -1) {
            return IntPtr.Zero;
        }

        code.CopyTo(new Span<byte>((void*)page, code.Length));

        if (mprotectʟ(page, size, PROT_READ | PROT_EXEC) != 0) {
            munmapʟ(page, size);
            return IntPtr.Zero;
        }

        sys_icache_invalidate(page, size);
        return page;
    }
}

[DllImport(libSystemB, EntryPoint = "mmap", SetLastError = false)]
private static extern IntPtr mmapʟ(IntPtr addr, nint length, int prot, int flags, int fd, nint offset);

[DllImport(libSystemB, EntryPoint = "mprotect", SetLastError = false)]
private static extern int mprotectʟ(IntPtr addr, nint length, int prot);

[DllImport(libSystemB, EntryPoint = "munmap", SetLastError = false)]
private static extern int munmapʟ(IntPtr addr, nint length);

[DllImport(libSystemB, SetLastError = false)]
private static extern void sys_icache_invalidate(IntPtr start, nint length);

// forkExecInChild is Go's forkExec from the fork lock on, for a child that needs a childPlan.
internal static unsafe (nint pid, error err) forkExecInChild(@string argv0, slice<@string> argv, ref ProcAttr attr, ref SysProcAttr sys) {
    if (childCode.Entry == IntPtr.Zero) {
        return (0, errorspkg.Join(errorspkg.New("syscall: this system grants no executable memory, which starting a command with these SysProcAttr fields needs"u8), ENOTSUP));
    }

    // The directory is composed before the environment is marshalled, as posixSpawnForkExec does.
    @string dir = composeChildDirectory(argv0, attr.Dir);

    IntPtr argv0p = IntPtr.Zero, argvp = IntPtr.Zero, envvp = IntPtr.Zero;
    var p = new slice<nint>(2);
    p[0] = p[1] = -1;

    using var plan = new childPlan();

    try {
        argv0p = MarshalStringZ(argv0);
        argvp = MarshalStringVector(argv);
        envvp = MarshalStringVector(dir == attr.Dir ? attr.Env : respellChildPwd(attr.Env, dir));

        long pid;

        // Acquire the fork lock so that no other threads
        // create new fds that are not yet close-on-exec
        // before we fork.
        acquireForkLock();
        try {
            // Allocate child status pipe close on exec.
            error errΔ1 = forkExecPipe(p);
            if (errΔ1 != nil) {
                return (0, errΔ1);
            }

            // guard against side effects of shuffling fds below.
            // Make sure that nextfd is beyond any currently open files so
            // that we can't run the risk of overwriting any of them.
            // Go's child moves the pipe there first. Here the parent does, so the child has one number for it throughout.
            nint nextfd = len(attr.Files);
            for (nint i = 0; i < len(attr.Files); i++) {
                nextfd = Math.Max(nextfd, (nint)attr.Files[i]);
            }
            nextfd++;
            var (pipe, err1) = fcntl(p[1], F_DUPFD_CLOEXEC, nextfd);
            if (err1 != nil) {
                return (0, err1);
            }
            Close(p[1]);
            p[1] = pipe;
            nextfd = pipe + 1;

            byte* savedMask = plan.Buffer(sizeof(uint));
            childCalls(plan, argv0p, argvp, envvp, dir, ref attr, ref sys, nextfd, savedMask);

            // Kick off child.
            pid = plan.Run(pipe, savedMask);
        }
        finally {
            releaseForkLock();
        }

        if (pid < 0) {
            return (0, (Errno)(uintptr)(-pid));
        }

        // Read child error status.
        Close(p[1]);
        p[1] = -1;
        var status = new slice<byte>(sizeof(long));
        nint n;
        error err;
        while (ᐧ) {
            (n, err) = Read(p[0], status);
            if (!AreEqual(err, EINTR)) {
                break;
            }
        }
        if (err != nil || n != 0) {
            if (n == len(status)) {
                err = (Errno)(uintptr)MemoryMarshal.Read<long>(status.ToSpan());
            }
            if (err == nil) {
                err = EPIPE;
            }

            // Child failed; wait for it to exit, to make sure
            // the zombies don't accumulate
            var (_, werr) = wait4((nint)pid, nil, 0, nil);
            while (AreEqual(werr, EINTR)) {
                (_, werr) = wait4((nint)pid, nil, 0, nil);
            }

            // OS-specific cleanup on failure.
            forkAndExecFailureCleanup(ref attr, ref sys);

            return (0, err);
        }

        // Read got EOF, so pipe closed on exec, so exec succeeded.
        return ((nint)pid, default!);
    }
    finally {
        foreach (nint fd in new[] { p[0], p[1] }) {
            if (fd >= 0) {
                Close(fd);
            }
        }
        FreeStringVector(envvp);
        FreeStringVector(argvp);
        if (argv0p != IntPtr.Zero) {
            Marshal.FreeHGlobal(argv0p);
        }
    }
}

// childCalls writes down what Go's forkAndExecInChild does. Its comments are Go's.
private static unsafe void childCalls(childPlan child, IntPtr argv0, IntPtr argv, IntPtr envv, @string dir, ref ProcAttr attr, ref SysProcAttr sys, nint nextfd, byte* savedMask) {
    var fd = new nint[len(attr.Files)];
    for (nint i = 0; i < fd.Length; i++) {
        fd[i] = (nint)attr.Files[i];
    }

    // runtime_BeforeFork: every signal is blocked across the fork, so no handler of the parent's runs in the child.
    byte* everySignal = child.Bytes([0xff, 0xff, 0xff, 0xff]);
    child.CallAnyway("pthread_sigmask", SIG_SETMASK, (uintptr)everySignal, (uintptr)savedMask);

    child.Fork();

    // Fork succeeded, now in child.

    // Enable tracing if requested.
    if (sys.Ptrace) {
        child.Call("ptrace", PTRACE_TRACEME);
    }

    // Session ID
    if (sys.Setsid) {
        child.Call("setsid");
    }

    // Set process group
    if (sys.Setpgid || sys.Foreground) {
        // Place child in process group.
        child.Call("setpgid", 0, (uintptr)sys.Pgid);
    }

    if (sys.Foreground) {
        int* pgrp = (int*)child.Buffer(sizeof(int));
        *pgrp = (int)sys.Pgid;
        if (*pgrp == 0) {
            child.CallInto(pgrp, "getpid");
        }

        // Place process group in foreground.
        child.Call("ioctl", (uintptr)sys.Ctty, (uintptr)TIOCSPGRP, (uintptr)pgrp);
    }

    // Restore the signal mask. We do this after TIOCSPGRP to avoid
    // having the kernel send a SIGTTOU signal to the process group.
    resetChildSignals(child, savedMask);

    // Chroot
    if (sys.Chroot != ""u8) {
        child.Call("chroot", (uintptr)childString(child, sys.Chroot));
    }

    // User and groups
    if (sys.Credential != nil) {
        ref var cred = ref sys.Credential.DerefOrNull();
        nint ngroups = len(cred.Groups);
        uint32* groups = null;
        if (ngroups > 0) {
            groups = (uint32*)child.Bytes(MemoryMarshal.AsBytes(cred.Groups.ToSpan()));
        }
        if (!cred.NoSetGroups) {
            child.Call("setgroups", (uintptr)ngroups, (uintptr)groups);
        }
        child.Call("setgid", cred.Gid);
        child.Call("setuid", cred.Uid);
    }

    // Chdir
    if (dir != ""u8) {
        child.Call("chdir", (uintptr)childString(child, dir));
    }

    // Pass 1: look for fd[i] < i and move those up above len(fd)
    // so that pass 2 won't stomp on an fd it needs later.
    for (nint i = 0; i < fd.Length; i++) {
        if (fd[i] >= 0 && fd[i] < i) {
            child.Call("dup2", (uintptr)fd[i], (uintptr)nextfd);
            child.Call("fcntl", (uintptr)nextfd, F_SETFD, FD_CLOEXEC);
            fd[i] = nextfd;
            nextfd++;
        }
    }

    // Pass 2: dup fd[i] down onto i.
    for (nint i = 0; i < fd.Length; i++) {
        if (fd[i] == -1) {
            child.CallAnyway("close", (uintptr)i);
            continue;
        }
        if (fd[i] == i) {
            // dup2(i, i) won't clear close-on-exec flag on Linux,
            // probably not elsewhere either.
            child.Call("fcntl", (uintptr)fd[i], F_SETFD, 0);
            continue;
        }
        // The new fd is created NOT close-on-exec,
        // which is exactly what we want.
        child.Call("dup2", (uintptr)fd[i], (uintptr)i);
    }

    // By convention, we don't close-on-exec the fds we are
    // started with, so if len(fd) < 3, close 0, 1, 2 as needed.
    // Programs that know they inherit fds >= 3 will need
    // to set them close-on-exec.
    for (nint i = fd.Length; i < 3; i++) {
        child.CallAnyway("close", (uintptr)i);
    }

    // Detach fd 0 from tty
    if (sys.Noctty) {
        child.Call("ioctl", 0, (uintptr)TIOCNOTTY, 0);
    }

    // Set the controlling TTY to Ctty
    if (sys.Setctty) {
        child.Call("ioctl", (uintptr)sys.Ctty, (uintptr)TIOCSCTTY, 0);
    }

    // Restore original rlimit.
    ж<Rlimit> rlim = ᏑorigRlimitNofile.Load();
    if (rlim != nil) {
        child.CallAnyway("setrlimit", RLIMIT_NOFILE, (uintptr)child.Bytes(MemoryMarshal.AsBytes(new ReadOnlySpan<Rlimit>(in rlim.Value))));
    }

    // Time to exec.
    child.Call("execve", (uintptr)argv0, (uintptr)argv, (uintptr)envv);
}

// resetChildSignals is runtime_AfterForkInChild: the handlers of the parent go back to their default before any signal can
// arrive, and then the mask is the one the forking thread had. A signal that a Go process in this state ignores is ignored in
// the child, whatever the CLR has made of it here.
private static unsafe void resetChildSignals(childPlan child, byte* savedMask) {
    // libSystem's sigaction: the handler, then the mask and the flags, four bytes each.
    byte* standard = child.Buffer(16);
    byte* ignore = child.Buffer(16);
    *(long*)ignore = 1; // SIG_IGN

    for (int sig = 1; sig <= 31; sig++) {
        if (sig is 9 or 17) {
            continue; // SIGKILL and SIGSTOP have one disposition
        }
        child.Call("sigaction", (uintptr)sig, (uintptr)(Δruntime.signal_heldIgnored((uint32)sig) ? ignore : standard));
    }

    child.CallAnyway("pthread_sigmask", SIG_SETMASK, (uintptr)savedMask);
}

// childString answers value with a terminating zero.
private static unsafe byte* childString(childPlan child, @string value) {
    return child.Bytes(slice<byte>(value + "\0"u8).ToSpan());
}

} // end syscall_package
