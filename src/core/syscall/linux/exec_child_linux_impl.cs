// exec_child_linux_impl.cs - Gbtc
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
// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - forkExecInChild: DERIVED FROM src/syscall/exec_unix.go, Go 1.26.12, func forkExec, from the fork lock on, and
//   src/syscall/exec_linux.go, func forkAndExecInChild.
// - childCalls: DERIVED FROM src/syscall/exec_linux.go, Go 1.26.12, func forkAndExecInChild1. The system calls the
//   child makes, in Go's order and with Go's arguments, written into a list instead of made.
// - childPlan, childCode: original go2cs code.

// A CHILD THAT RUNS A LIST OF SYSTEM CALLS
//
// exec_unix.cs starts a child with posix_spawn, which has no form of most SysProcAttr fields: a controlling terminal,
// another user, another root, namespaces, a signal at the parent's death. Go's own child sets them by system calls it makes
// between clone and exec, in Go. No managed code can run there: the child has one thread of the CLR's, whose locks and
// collector belong to the parent (docs/phase4/DESIGN-linux-exec.md, section 2).
//
// So the child runs no managed code. Everything Go's child does there is a system call, so the parent writes the calls
// down before it starts the child (childCalls, which follows forkAndExecInChild1 line for line), and childCode, some fifty
// machine instructions, makes them one after the other: the first is clone itself, the last is execve. It touches the list
// and nothing else, no stack and no libc, so it is as safe in a vfork child as Go's own code is. A call that fails sends its
// errno through the pipe Go's child uses, and forkExecInChild reads it as Go's forkExec does.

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
    return sys.Chroot != ""u8 || sys.Credential != nil || sys.Ptrace || sys.Setctty || sys.Noctty || sys.Pdeathsig != 0 ||
        sys.Cloneflags != 0 || sys.Unshareflags != 0 || sys.UidMappings != nil || sys.GidMappings != nil ||
        len(sys.AmbientCaps) > 0 || sys.UseCgroupFD;
}

// childPlan is a list of system calls in native memory, with the buffers they point to, that childCode makes in the child.
// Its layout is childCode's: the result, the address of the calls after a failure, the address of the parent's calls after
// clone, the address of the first call, then the calls, ten words each: the
// call's number, five arguments, the address of the first argument or zero, and what is done with the result.
internal sealed unsafe class childPlan : IDisposable {
    // What childCode does with a call's result.
    private const long Ignored = 0; // nothing
    private const long Checked = 1; // an error ends the child; anything else is stored at the address, if there is one
    private const long Split = 2;   // clone: the child goes on, and the parent takes its own list
    private const long Return = 3;  // childCode returns
    private const long Skip = 4;    // the result equals the value: that many bytes of the list are skipped
    private const long Or = 5;      // the value's bits are set in the 32-bit word at the address
    private const long Answer = 6;  // a word at the address that is not zero ends the child as that errno

    private const int HeaderWords = 4;
    private const int CallWords = 10;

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

    public long* Cell(long value = 0) {
        long* cell = (long*)Buffer(sizeof(long));
        *cell = value;
        return cell;
    }

    // Bytes answers a copy of value, which has no terminator of its own.
    public byte* Bytes(ReadOnlySpan<byte> value) {
        byte* buffer = Buffer(value.Length);
        value.CopyTo(new Span<byte>(buffer, value.Length));
        return buffer;
    }

    // Call adds a call whose error ends the child.
    public void Call(uintptr trap, uintptr a1 = default, uintptr a2 = default, uintptr a3 = default, uintptr a4 = default, uintptr a5 = default) {
        add(Checked, null, 0, null, trap, a1, a2, a3, a4, a5);
    }

    // CallInto is Call, and keeps the result.
    public void CallInto(long* cell, uintptr trap, uintptr a1 = default, uintptr a2 = default, uintptr a3 = default, uintptr a4 = default) {
        add(Checked, cell, 0, null, trap, a1, a2, a3, a4, default);
    }

    // CallWith is Call with a first argument an earlier CallInto answers.
    public void CallWith(long* cell, uintptr trap, uintptr a2 = default, uintptr a3 = default) {
        add(Checked, null, 0, cell, trap, default, a2, a3, default, default);
    }

    // CallAnyway adds a call whose error Go's child does not look at.
    public void CallAnyway(uintptr trap, uintptr a1 = default, uintptr a2 = default, uintptr a3 = default, uintptr a4 = default) {
        add(Ignored, null, 0, null, trap, a1, a2, a3, a4, default);
    }

    // Clone adds the call that starts the child: what was added before it runs in the parent, what follows in the child.
    public void Clone(uintptr trap, uintptr a1, uintptr a2, uintptr a3) {
        add(Split, null, 0, null, trap, a1, a2, a3, default, default);
    }

    // SkipIf leaves out the next calls when the call answers value.
    public void SkipIf(uintptr value, int calls, uintptr trap) {
        add(Skip, (long*)(calls * CallWords * sizeof(long)), (long)value, null, trap, default, default, default, default, default);
    }

    // SetBits sets bits in the 32-bit word at the address. Its system call, getpid, does nothing.
    public void SetBits(uint32* word, uint32 bits) {
        add(Or, (long*)word, bits, null, SYS_GETPID, default, default, default, default, default);
    }

    // EndUnlessZero ends the child with the errno at the cell, if it holds one.
    public void EndUnlessZero(long* cell) {
        add(Answer, cell, 0, null, SYS_GETPID, default, default, default, default, default);
    }

    private void add(long mode, long* address, long value, long* first, uintptr trap, uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5) {
        m_calls.Add([(long)trap, (long)a1, (long)a2, (long)a3, (long)a4, (long)a5, (long)first, mode, (long)address, value]);
    }

    // Run makes the calls. It answers clone's result to the parent: the child's process ID, or a negated errno.
    // A call that fails in the child sends its errno to pipe. The parent restores the signal mask at savedMask.
    public long Run(nint pipe, byte* savedMask) {
        IntPtr code = childCode.Entry;
        int child = m_calls.Count;

        // After a failure: the errno goes to the pipe, and the child ends (Go's childerror).
        long* plan = (long*)Buffer((HeaderWords + (child + 4) * CallWords) * sizeof(long));
        add(Ignored, null, 0, null, SYS_WRITE, (uintptr)pipe, (uintptr)plan, sizeof(long), default, default);
        add(Ignored, null, 0, null, SYS_EXIT, 253, default, default, default, default);

        // The parent's side of clone.
        add(Ignored, null, 0, null, SYS_RT_SIGPROCMASK, SIG_SETMASK, (uintptr)savedMask, default, sizeof(long), default);
        add(Return, null, 0, null, SYS_GETPID, default, default, default, default, default);

        long* calls = plan + HeaderWords;
        plan[1] = (long)(calls + child * CallWords);
        plan[2] = (long)(calls + (child + 2) * CallWords);
        plan[3] = (long)calls;

        for (int i = 0; i < m_calls.Count; i++) {
            m_calls[i].CopyTo(new Span<long>(calls + i * CallWords, CallWords));
        }

        return ((delegate* unmanaged<long*, long>)code)(plan);
    }
}

// childCode is the routine that makes a childPlan's calls: position-independent machine code in a page of its own, which
// is written first and made executable, and no longer writable, afterwards. The text beside each instruction is Go
// assembler; both listings are the same program, and `go tool asm` answers these bytes for them.
internal static unsafe class childCode {
    private static readonly byte[] s_amd64 =
    [
        // DI is the plan. BX is the call, R12 the plan.
        0x53,                                //         PUSHQ BX
        0x41, 0x54,                          //         PUSHQ R12
        0x49, 0x89, 0xfc,                    //         MOVQ DI, R12
        0x48, 0x8b, 0x5f, 0x18,              //         MOVQ 24(DI), BX
        0x48, 0x8b, 0x7b, 0x08,              // next:   MOVQ 8(BX), DI
        0x48, 0x8b, 0x73, 0x10,              //         MOVQ 16(BX), SI
        0x48, 0x8b, 0x53, 0x18,              //         MOVQ 24(BX), DX
        0x4c, 0x8b, 0x53, 0x20,              //         MOVQ 32(BX), R10
        0x4c, 0x8b, 0x43, 0x28,              //         MOVQ 40(BX), R8
        0x48, 0x8b, 0x43, 0x30,              //         MOVQ 48(BX), AX
        0x48, 0x85, 0xc0,                    //         TESTQ AX, AX
        0x74, 0x03,                          //         JEQ call
        0x48, 0x8b, 0x38,                    //         MOVQ 0(AX), DI
        0x48, 0x8b, 0x03,                    // call:   MOVQ 0(BX), AX
        0x0f, 0x05,                          //         SYSCALL
        0x48, 0x8b, 0x4b, 0x38,              //         MOVQ 56(BX), CX
        0x48, 0x8b, 0x53, 0x40,              //         MOVQ 64(BX), DX
        0x48, 0x8b, 0x73, 0x48,              //         MOVQ 72(BX), SI
        0x48, 0x83, 0xc3, 0x50,              //         ADDQ $80, BX
        0x48, 0x83, 0xf9, 0x00,              //         CMPQ CX, $0
        0x74, 0xc5,                          //         JEQ next
        0x48, 0x83, 0xf9, 0x01,              //         CMPQ CX, $1
        0x74, 0x20,                          //         JEQ check
        0x48, 0x83, 0xf9, 0x02,              //         CMPQ CX, $2
        0x74, 0x3d,                          //         JEQ split
        0x48, 0x83, 0xf9, 0x04,              //         CMPQ CX, $4
        0x74, 0x4e,                          //         JEQ skip
        0x48, 0x83, 0xf9, 0x05,              //         CMPQ CX, $5
        0x74, 0x59,                          //         JEQ or
        0x48, 0x83, 0xf9, 0x06,              //         CMPQ CX, $6
        0x74, 0x5a,                          //         JEQ answer
        0x49, 0x8b, 0x04, 0x24,              //         MOVQ 0(R12), AX
        0x41, 0x5c,                          //         POPQ R12
        0x5b,                                //         POPQ BX
        0xc3,                                //         RET
        0x48, 0x3d, 0x01, 0xf0, 0xff, 0xff,  // check:  CMPQ AX, $-4095
        0x73, 0x0a,                          //         JCC failed
        0x48, 0x85, 0xd2,                    //         TESTQ DX, DX
        0x74, 0x92,                          //         JEQ next
        0x48, 0x89, 0x02,                    //         MOVQ AX, 0(DX)
        0xeb, 0x8d,                          //         JMP next
        0x48, 0xf7, 0xd8,                    // failed: NEGQ AX
        0x49, 0x89, 0x04, 0x24,              // fail:   MOVQ AX, 0(R12)
        0x49, 0x8b, 0x5c, 0x24, 0x08,        //         MOVQ 8(R12), BX
        0xe9, 0x7c, 0xff, 0xff, 0xff,        //         JMP next
        0x48, 0x85, 0xc0,                    // split:  TESTQ AX, AX
        0x0f, 0x84, 0x73, 0xff, 0xff, 0xff,  //         JEQ next
        0x49, 0x89, 0x04, 0x24,              //         MOVQ AX, 0(R12)
        0x49, 0x8b, 0x5c, 0x24, 0x10,        //         MOVQ 16(R12), BX
        0xe9, 0x65, 0xff, 0xff, 0xff,        //         JMP next
        0x48, 0x39, 0xf0,                    // skip:   CMPQ AX, SI
        0x0f, 0x85, 0x5c, 0xff, 0xff, 0xff,  //         JNE next
        0x48, 0x01, 0xd3,                    //         ADDQ DX, BX
        0xe9, 0x54, 0xff, 0xff, 0xff,        //         JMP next
        0x09, 0x32,                          // or:     ORL SI, 0(DX)
        0xe9, 0x4d, 0xff, 0xff, 0xff,        //         JMP next
        0x48, 0x8b, 0x02,                    // answer: MOVQ 0(DX), AX
        0x48, 0x85, 0xc0,                    //         TESTQ AX, AX
        0x0f, 0x84, 0x41, 0xff, 0xff, 0xff,  //         JEQ next
        0xeb, 0xb5,                          //         JMP fail
    ];

    private static readonly uint[] s_arm64 =
    [
        // R0 is the plan. R19 is the call, R20 the plan.
        0xa9bf53f3, //         STP.W (R19, R20), -16(RSP)
        0xaa0003f4, //         MOVD R0, R20
        0xf9400c13, //         MOVD 24(R0), R19
        0xa9408660, // next:   LDP 8(R19), (R0, R1)
        0xa9418e62, //         LDP 24(R19), (R2, R3)
        0xa9429664, //         LDP 40(R19), (R4, R5)
        0xf9401a68, //         MOVD 48(R19), R8
        0xb4000048, //         CBZ R8, call
        0xf9400100, //         MOVD 0(R8), R0
        0xf9400268, // call:   MOVD 0(R19), R8
        0xd4000001, //         SVC
        0xa943aa69, //         LDP 56(R19), (R9, R10)
        0xf940266b, //         MOVD 72(R19), R11
        0x91014273, //         ADD $80, R19
        0xb4fffea9, //         CBZ R9, next
        0xf100053f, //         CMP $1, R9
        0x54000180, //         BEQ check
        0xf100093f, //         CMP $2, R9
        0x54000260, //         BEQ split
        0xf100113f, //         CMP $4, R9
        0x540002a0, //         BEQ skip
        0xf100153f, //         CMP $5, R9
        0x540002e0, //         BEQ or
        0xf100193f, //         CMP $6, R9
        0x54000320, //         BEQ answer
        0xf9400280, //         MOVD 0(R20), R0
        0xa8c153f3, //         LDP.P 16(RSP), (R19, R20)
        0xd65f03c0, //         RET
        0xb13ffc1f, // check:  CMN $4095, R0
        0x54000082, //         BHS failed
        0xb4fffcaa, //         CBZ R10, next
        0xf9000140, //         MOVD R0, 0(R10)
        0x17ffffe3, //         B next
        0xcb0003e0, // failed: NEG R0, R0
        0xf9000280, // fail:   MOVD R0, 0(R20)
        0xf9400693, //         MOVD 8(R20), R19
        0x17ffffdf, //         B next
        0xb4fffbc0, // split:  CBZ R0, next
        0xf9000280, //         MOVD R0, 0(R20)
        0xf9400a93, //         MOVD 16(R20), R19
        0x17ffffdb, //         B next
        0xeb0b001f, // skip:   CMP R11, R0
        0x54fffb21, //         BNE next
        0x8b0a0273, //         ADD R10, R19
        0x17ffffd7, //         B next
        0xb940014c, // or:     MOVWU 0(R10), R12
        0xaa0b018c, //         ORR R11, R12
        0xb900014c, //         MOVW R12, 0(R10)
        0x17ffffd3, //         B next
        0xf9400140, // answer: MOVD 0(R10), R0
        0xb4fffa20, //         CBZ R0, next
        0x17ffffef, //         B fail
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

        // The kernel makes the instruction cache agree with the page as it becomes executable.
        if (mprotectʟ(page, size, PROT_READ | PROT_EXEC) == 0) {
            return page;
        }

        munmapʟ(page, size);
        return IntPtr.Zero;
    }
}

[DllImport("libc", EntryPoint = "mmap", SetLastError = false)]
internal static extern IntPtr mmapʟ(IntPtr addr, nint length, int prot, int flags, int fd, nint offset);

[DllImport("libc", EntryPoint = "mprotect", SetLastError = false)]
internal static extern int mprotectʟ(IntPtr addr, nint length, int prot);

[DllImport("libc", EntryPoint = "munmap", SetLastError = false)]
internal static extern int munmapʟ(IntPtr addr, nint length);

// forkExecInChild is Go's forkExec from the fork lock on, for a child that needs a childPlan.
internal static unsafe (nint pid, error err) forkExecInChild(@string argv0, slice<@string> argv, ref ProcAttr attr, ref SysProcAttr sys) {
    if (childCode.Entry == IntPtr.Zero) {
        return (0, errorspkg.Join(errorspkg.New("syscall: this system grants no executable memory, which starting a command with these SysProcAttr fields needs"u8), ENOTSUP));
    }

    // The directory is composed before the environment is marshalled, as posixSpawnForkExec does.
    @string dir = composeChildDirectory(argv0, attr.Dir);

    IntPtr argv0p = IntPtr.Zero, argvp = IntPtr.Zero, envvp = IntPtr.Zero;
    var p = new slice<nint>(2);
    var mapPipe = new slice<nint>(2);
    p[0] = p[1] = mapPipe[0] = mapPipe[1] = -1;

    using var plan = new childPlan();

    try {
        argv0p = MarshalStringZ(argv0);
        argvp = MarshalStringVector(argv);
        envvp = MarshalStringVector(dir == attr.Dir ? attr.Env : respellChildPwd(attr.Env, dir));

        long pid;
        int32* pidfd = (int32*)plan.Buffer(sizeof(int32));
        *pidfd = -1;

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

            // Allocate another pipe for parent to child communication for
            // synchronizing writing of User ID/Group ID mappings.
            if (sys.UidMappings != nil || sys.GidMappings != nil) {
                errΔ1 = forkExecPipe(mapPipe);
                if (errΔ1 != nil) {
                    return (0, errΔ1);
                }
            }

            // Guard against side effects of shuffling fds in the child.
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

            byte* savedMask = plan.Buffer(sizeof(long));
            childCalls(plan, argv0p, argvp, envvp, dir, ref attr, ref sys, nextfd, mapPipe, pidfd, savedMask);

            // The child gets its death signal when this THREAD ends. Go keeps an idle thread; so must golib, this one.
            if (sys.Pdeathsig != 0) {
                GoroutineThreadState.KeepThread();
            }

            // Kick off child.
            pid = plan.Run(pipe, savedMask);
        }
        finally {
            releaseForkLock();
        }

        if (pid < 0) {
            return (0, (Errno)(uintptr)(-pid));
        }

        // parent; return PID
        if (sys.PidFD != nil) {
            sys.PidFD.Value = *pidfd;
        }

        if (sys.UidMappings != nil || sys.GidMappings != nil) {
            Close(mapPipe[0]);
            mapPipe[0] = -1;
            Errno err2 = 0;
            // uid/gid mappings will be written after fork and unshare(2) for user namespaces.
            if ((sys.Unshareflags & (uintptr)CLONE_NEWUSER) == 0) {
                error errΔ2 = writeUidGidMappings((nint)pid, ref sys);
                if (errΔ2 != nil) {
                    err2 = errΔ2._<Errno>();
                }
            }
            Write(mapPipe[1], childWord((long)(uintptr)err2));
            Close(mapPipe[1]);
            mapPipe[1] = -1;
        }

        // Read child error status.
        Close(p[1]);
        p[1] = -1;
        var status = childWord(0);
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
            ref var wstatus = ref heap(new WaitStatus(), out var Ꮡwstatus);
            while (ᐧ) {
                (_, error err1) = Wait4((nint)pid, Ꮡwstatus, 0, nil);
                if (!AreEqual(err1, EINTR)) {
                    break;
                }
            }

            // OS-specific cleanup on failure.
            forkAndExecFailureCleanup(ref attr, ref sys);

            return (0, err);
        }

        // Read got EOF, so pipe closed on exec, so exec succeeded.
        return ((nint)pid, default!);
    }
    finally {
        foreach (nint fd in new[] { p[0], p[1], mapPipe[0], mapPipe[1] }) {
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

private static slice<byte> childWord(long word) {
    var bytes = new slice<byte>(sizeof(long));
    MemoryMarshal.Write(bytes.ToSpan(), in word);
    return bytes;
}

// childCalls writes down what Go's forkAndExecInChild1 does. Its comments are Go's.
private static unsafe void childCalls(childPlan child, IntPtr argv0, IntPtr argv, IntPtr envv, @string dir, ref ProcAttr attr, ref SysProcAttr sys, nint nextfd, slice<nint> mapPipe, int32* pidfd, byte* savedMask) {
    // Defined in linux/prctl.h starting with Linux 4.3.
    const long PR_CAP_AMBIENT = 0x2f;
    const long PR_CAP_AMBIENT_RAISE = 0x2;

    // Record parent PID so child can test if it has died.
    var (ppid, _) = rawSyscallNoError(SYS_GETPID, 0, 0, 0);

    var fd = new nint[len(attr.Files)];
    for (nint i = 0; i < fd.Length; i++) {
        fd[i] = (nint)attr.Files[i];
    }

    // runtime_BeforeFork: every signal is blocked across the fork, so no handler of the parent's runs in the child.
    byte* everySignal = child.Bytes([0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff]);
    child.CallAnyway(SYS_RT_SIGPROCMASK, SIG_SETMASK, (uintptr)everySignal, (uintptr)savedMask, sizeof(long));

    uintptr flags = sys.Cloneflags;
    if ((sys.Cloneflags & (uintptr)CLONE_NEWUSER) == 0 && (sys.Unshareflags & (uintptr)CLONE_NEWUSER) == 0) {
        flags |= (uintptr)CLONE_VFORK | (uintptr)CLONE_VM;
    }
    if (sys.PidFD != nil) {
        flags |= (uintptr)CLONE_PIDFD;
    }
    // Whether to use clone3.
    if (sys.UseCgroupFD || (flags & (uintptr)CLONE_NEWTIME) != 0 || forceClone3) {
        // The fields of cloneArgs, eight bytes each.
        long* clone3 = (long*)child.Buffer(11 * sizeof(long));
        clone3[0] = (long)flags;
        clone3[4] = (long)(uintptr)(nint)SIGCHLD;
        if (sys.UseCgroupFD) {
            clone3[0] |= (long)(uintptr)CLONE_INTO_CGROUP;
            clone3[10] = sys.CgroupFD;
        }
        if (sys.PidFD != nil) {
            clone3[1] = (long)pidfd;
        }
        child.Clone(_SYS_clone3, (uintptr)clone3, 11 * sizeof(long), 0);
    } else {
        flags |= (uintptr)(nint)SIGCHLD;
        child.Clone(SYS_CLONE, flags, 0, (uintptr)pidfd);
    }

    // Fork succeeded, now in child.

    // Enable the "keep capabilities" flag to set ambient capabilities later.
    if (len(sys.AmbientCaps) > 0) {
        child.Call(SYS_PRCTL, PR_SET_KEEPCAPS, 1);
    }

    // Wait for User ID/Group ID mappings to be written.
    if (sys.UidMappings != nil || sys.GidMappings != nil) {
        child.Call(SYS_CLOSE, (uintptr)mapPipe[1]);
        // A read that fills less than the errno leaves EINVAL.
        long* err2 = child.Cell((long)(uintptr)EINVAL);
        child.Call(SYS_READ, (uintptr)mapPipe[0], (uintptr)err2, sizeof(long));
        child.EndUnlessZero(err2);
    }

    // Session ID
    if (sys.Setsid) {
        child.Call(SYS_SETSID);
    }

    // Set process group
    if (sys.Setpgid || sys.Foreground) {
        // Place child in process group.
        child.Call(SYS_SETPGID, 0, (uintptr)sys.Pgid);
    }

    if (sys.Foreground) {
        long* pgrp = child.Cell(sys.Pgid);
        if (sys.Pgid == 0) {
            child.CallInto(pgrp, SYS_GETPID);
        }

        // Place process group in foreground.
        child.Call(SYS_IOCTL, (uintptr)sys.Ctty, (uintptr)TIOCSPGRP, (uintptr)pgrp);
    }

    // Restore the signal mask. We do this after TIOCSPGRP to avoid
    // having the kernel send a SIGTTOU signal to the process group.
    resetChildSignals(child, savedMask);

    // Unshare
    if (sys.Unshareflags != 0) {
        child.Call(SYS_UNSHARE, sys.Unshareflags);

        if ((sys.Unshareflags & (uintptr)CLONE_NEWUSER) != 0 && sys.GidMappings != nil) {
            writeChildFile(child, "/proc/self/setgroups\0"u8, sys.GidMappingsEnableSetgroups ? "allow\0"u8 : "deny\0"u8);
            writeChildFile(child, "/proc/self/gid_map\0"u8, formatIDMappings(sys.GidMappings).ToSpan());
        }

        if ((sys.Unshareflags & (uintptr)CLONE_NEWUSER) != 0 && sys.UidMappings != nil) {
            writeChildFile(child, "/proc/self/uid_map\0"u8, formatIDMappings(sys.UidMappings).ToSpan());
        }

        // The unshare system call in Linux doesn't unshare mount points
        // mounted with --shared. Systemd mounts / with --shared. For a
        // long discussion of the pros and cons of this see debian bug 739593.
        // The Go model of unsharing is more like Plan 9, where you ask
        // to unshare and the namespaces are unconditionally unshared.
        // To make this model work we must further mark / as MS_PRIVATE.
        // This is what the standard unshare command does.
        if ((sys.Unshareflags & (uintptr)CLONE_NEWNS) == (uintptr)CLONE_NEWNS) {
            child.Call(SYS_MOUNT, (uintptr)child.Bytes("none\0"u8), (uintptr)child.Bytes("/\0"u8), 0, (uintptr)MS_REC | (uintptr)MS_PRIVATE);
        }
    }

    // Chroot
    if (sys.Chroot != ""u8) {
        child.Call(SYS_CHROOT, (uintptr)childString(child, sys.Chroot));
    }

    // User and groups
    if (sys.Credential != nil) {
        ref var cred = ref sys.Credential.DerefOrNull();
        nint ngroups = len(cred.Groups);
        uint32* groups = null;
        if (ngroups > 0) {
            groups = (uint32*)child.Bytes(MemoryMarshal.AsBytes(cred.Groups.ToSpan()));
        }
        if (!(sys.GidMappings != nil && !sys.GidMappingsEnableSetgroups && ngroups == 0) && !cred.NoSetGroups) {
            child.Call(_SYS_setgroups, (uintptr)ngroups, (uintptr)groups);
        }
        child.Call(sys_SETGID, cred.Gid);
        child.Call(sys_SETUID, cred.Uid);
    }

    if (len(sys.AmbientCaps) != 0) {
        // Ambient capabilities were added in the 4.3 kernel,
        // so it is safe to always use _LINUX_CAPABILITY_VERSION_3.
        uint32* hdr = (uint32*)child.Buffer(2 * sizeof(uint32));
        hdr[0] = _LINUX_CAPABILITY_VERSION_3;
        // Two of capData: effective, permitted, inheritable.
        uint32* data = (uint32*)child.Buffer(6 * sizeof(uint32));

        child.Call(SYS_CAPGET, (uintptr)hdr, (uintptr)data);

        foreach (var (_, c) in range(sys.AmbientCaps)) {
            // Add the c capability to the permitted and inheritable capability mask,
            // otherwise we will not be able to add it to the ambient capability mask.
            nint index = (nint)capToIndex(c);
            if (index > 1) {
                continue; // no such capability: the call that raises it answers EINVAL
            }
            child.SetBits(data + 3 * index + 1, capToMask(c));
            child.SetBits(data + 3 * index + 2, capToMask(c));
        }

        child.Call(SYS_CAPSET, (uintptr)hdr, (uintptr)data);

        foreach (var (_, c) in range(sys.AmbientCaps)) {
            child.Call(SYS_PRCTL, (uintptr)PR_CAP_AMBIENT, (uintptr)PR_CAP_AMBIENT_RAISE, c);
        }
    }

    // Chdir
    if (dir != ""u8) {
        child.Call(SYS_CHDIR, (uintptr)childString(child, dir));
    }

    // Parent death signal
    if (sys.Pdeathsig != 0) {
        child.Call(SYS_PRCTL, PR_SET_PDEATHSIG, (uintptr)(nint)sys.Pdeathsig);

        // Signal self if parent is already dead. This might cause a
        // duplicate signal in rare cases, but it won't matter when
        // using SIGKILL.
        long* pid = child.Cell();
        child.SkipIf(ppid, 2, SYS_GETPPID);
        child.CallInto(pid, SYS_GETPID);
        child.CallWith(pid, SYS_KILL, (uintptr)(nint)sys.Pdeathsig);
    }

    // Pass 1: look for fd[i] < i and move those up above len(fd)
    // so that pass 2 won't stomp on an fd it needs later.
    for (nint i = 0; i < fd.Length; i++) {
        if (fd[i] >= 0 && fd[i] < i) {
            child.Call(SYS_DUP3, (uintptr)fd[i], (uintptr)nextfd, (uintptr)O_CLOEXEC);
            fd[i] = nextfd;
            nextfd++;
        }
    }

    // Pass 2: dup fd[i] down onto i.
    for (nint i = 0; i < fd.Length; i++) {
        if (fd[i] == -1) {
            child.CallAnyway(SYS_CLOSE, (uintptr)i);
            continue;
        }
        if (fd[i] == i) {
            // dup2(i, i) won't clear close-on-exec flag on Linux,
            // probably not elsewhere either.
            child.Call(SYS_FCNTL, (uintptr)fd[i], (uintptr)F_SETFD, 0);
            continue;
        }
        // The new fd is created NOT close-on-exec,
        // which is exactly what we want.
        child.Call(SYS_DUP3, (uintptr)fd[i], (uintptr)i, 0);
    }

    // By convention, we don't close-on-exec the fds we are
    // started with, so if len(fd) < 3, close 0, 1, 2 as needed.
    // Programs that know they inherit fds >= 3 will need
    // to set them close-on-exec.
    for (nint i = fd.Length; i < 3; i++) {
        child.CallAnyway(SYS_CLOSE, (uintptr)i);
    }

    // Detach fd 0 from tty
    if (sys.Noctty) {
        child.Call(SYS_IOCTL, 0, (uintptr)TIOCNOTTY, 0);
    }

    // Set the controlling TTY to Ctty
    if (sys.Setctty) {
        child.Call(SYS_IOCTL, (uintptr)sys.Ctty, (uintptr)TIOCSCTTY, 1);
    }

    // Restore original rlimit.
    ж<Rlimit> rlim = ᏑorigRlimitNofile.Load();
    if (rlim != nil) {
        // Some other process may have changed our rlimit by
        // calling prlimit. We can check for that case because
        // our current rlimit will not be the value we set when
        // caching the rlimit in the init function in rlimit.go.
        //
        // Note that this test is imperfect, since it won't catch
        // the case in which some other process used prlimit to
        // set our rlimits to max-1/max. In that case we will fall
        // back to the original cur/max when starting the child.
        // We hope that setting to max-1/max is unlikely.
        ref var lim = ref heap(new Rlimit(), out var Ꮡlim);
        error err = Getrlimit(RLIMIT_NOFILE, Ꮡlim);
        if (err != nil || (lim.Cur == rlim.Value.Max - 1 && lim.Max == rlim.Value.Max)) {
            child.CallAnyway(SYS_PRLIMIT64, 0, RLIMIT_NOFILE, (uintptr)child.Bytes(MemoryMarshal.AsBytes(new ReadOnlySpan<Rlimit>(in rlim.Value))), 0);
        }
    }

    // Enable tracing if requested.
    // Do this right before exec so that we don't unnecessarily trace the runtime
    // setting up after the fork. See issue #21428.
    if (sys.Ptrace) {
        child.Call(SYS_PTRACE, PTRACE_TRACEME, 0, 0);
    }

    // Time to exec.
    child.Call(SYS_EXECVE, (uintptr)argv0, (uintptr)argv, (uintptr)envv);
}

// childSignals compares this process's signals with those of a Go process in the same state. exec resets a caught signal to its
// default and keeps an ignored one, so a child inherits exactly the signals its parent ignores, and this process's differ from
// Go's both ways: the CLR ignores SIGPIPE, and a signal that the program ignores may have a handler here that drops it.
// It answers three sets, a signal's bit being its number less one: those a child is to start with ignored; ignored here where
// Go's child starts with the default; and ignored by Go but not here. The lock keeps out what another start gives a signal for
// the length of its posix_spawn, or a failing Exec for the length of its execve.
internal static unsafe (uint64 ignored, uint64 onlyIgnoredHere, uint64 ignoredByGo) childSignals() {
    // The kernel's sigaction begins with the handler; no processor's is longer.
    long* action = stackalloc long[8];
    uint64 inherited = 0, onlyIgnoredHere = 0, ignoredByGo = 0;

    lock (Δruntime.signal_handlersLock) {
        for (int sig = 1; sig <= 64; sig++) {
            // libc keeps 32 and 33 for its threads. SIG_DFL is 0 and SIG_IGN is 1; SIGKILL and SIGSTOP have neither.
            var (_, _, err) = RawSyscall6(SYS_RT_SIGACTION, (uintptr)sig, 0, (uintptr)action, sizeof(long), 0, 0);
            bool ignored = action[0] == 1;
            bool held = Δruntime.signal_heldIgnored((uint32)sig);
            uint64 bit = 1UL << (sig - 1);

            if (err != 0) {
                continue;
            }
            if (held || (ignored && sig is 32 or 33)) {
                inherited |= bit;
            } else if (ignored) {
                onlyIgnoredHere |= bit;
            }
            if (held && !ignored) {
                ignoredByGo |= bit;
            }
        }
    }

    return (inherited, onlyIgnoredHere, ignoredByGo);
}

// execWithSignals replaces this process with a new program, which starts with the signals ignored that a Go program in this state
// ignores, and no others: execve resets a caught signal and keeps an ignored one, as in childSignals. It returns only when execve
// fails, with every handler back. Until execve the rest of the program goes on, so a signal that only this process ignores gets
// a handler that does nothing, which execve resets, and not its default: a write to a closed pipe would end the program there.
private static unsafe Errno execWithSignals(uintptr argv0, uintptr argv, uintptr envv) {
    lock (Δruntime.signal_handlersLock) {
        var (_, onlyIgnoredHere, ignoredByGo) = childSignals();
        long[] ignoring = setSignals(onlyIgnoredHere, emptyHandler());
        long[] handlers = setSignals(ignoredByGo, SIG_IGNʟ);

        var (_, _, err) = RawSyscall(SYS_EXECVE, argv0, argv, envv);

        restoreSignals(ignoredByGo, handlers);
        restoreSignals(onlyIgnoredHere, ignoring);

        return err;
    }
}

private const nint SIG_IGNʟ = 1;

// emptyHandler is a signal handler that does nothing: C's abs, which reads its one argument, the signal's number, and answers.
private static nint emptyHandler() => NativeLibrary.GetExport(NativeLibrary.GetMainProgramHandle(), "abs");

// setSignals gives each signal of a set a handler, and answers what restoreSignals puts back: the kernel's sigaction of each
// signal, eight words, more than any processor's has. libc's signal restarts a system call the handler interrupts.
private static unsafe long[] setSignals(uint64 set, nint handler) {
    long[] before = set == 0 ? [] : new long[64 * 8];

    fixed (long* actions = before) {
        for (int sig = 1; sig <= 64; sig++) {
            if ((set >> (sig - 1) & 1) != 0) {
                RawSyscall6(SYS_RT_SIGACTION, (uintptr)sig, 0, (uintptr)(actions + (sig - 1) * 8), sizeof(long), 0, 0);
                signalʟ(sig, handler);
            }
        }
    }

    return before;
}

private static unsafe void restoreSignals(uint64 set, long[] before) {
    fixed (long* actions = before) {
        for (int sig = 1; sig <= 64; sig++) {
            if ((set >> (sig - 1) & 1) != 0) {
                RawSyscall6(SYS_RT_SIGACTION, (uintptr)sig, (uintptr)(actions + (sig - 1) * 8), 0, sizeof(long), 0, 0);
            }
        }
    }
}

[DllImport("libc", EntryPoint = "signal")]
private static extern nint signalʟ(int sig, nint handler);

// resetChildSignals is runtime_AfterForkInChild: the handlers of the parent go back to their default before any signal can
// arrive, and then the mask is the one the forking thread had. Every signal is set, whatever its handler is now: another
// goroutine, or the CLR, may install one between this list and clone, and it must not run in the child.
private static unsafe void resetChildSignals(childPlan child, byte* savedMask) {
    var (ignored, _, _) = childSignals();
    byte* standard = child.Buffer(64);
    byte* ignore = child.Buffer(64);
    *(long*)ignore = 1; // SIG_IGN

    for (int sig = 1; sig <= 64; sig++) {
        if (sig is 9 or 19) {
            continue; // SIGKILL and SIGSTOP have one disposition
        }
        child.Call(SYS_RT_SIGACTION, (uintptr)sig, (uintptr)((ignored >> (sig - 1) & 1) != 0 ? ignore : standard), 0, sizeof(long));
    }

    child.CallAnyway(SYS_RT_SIGPROCMASK, SIG_SETMASK, (uintptr)savedMask, 0, sizeof(long));
}

// writeChildFile opens, writes and closes a file in the child, as Go's child writes its ID mappings.
private static unsafe void writeChildFile(childPlan child, ReadOnlySpan<byte> path, ReadOnlySpan<byte> data) {
    long* file = child.Cell();
    child.CallInto(file, SYS_OPENAT, (uintptr)(nint)_AT_FDCWD, (uintptr)child.Bytes(path), (uintptr)O_WRONLY, 0);
    child.CallWith(file, SYS_WRITE, (uintptr)child.Bytes(data), (uintptr)data.Length);
    child.CallWith(file, SYS_CLOSE);
}

// childString answers value with a terminating zero.
private static unsafe byte* childString(childPlan child, @string value) {
    return child.Bytes(slice<byte>(value + "\0"u8).ToSpan());
}

} // end syscall_package
