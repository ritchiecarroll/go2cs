// LinuxSyscallRefusalTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A system call golib refuses by name (a record the kernel cannot be given) panics from inside syscall.Syscall, whose
/// body has no deferred exitsyscall. The goroutine must be running Go code again when the panic reaches a deferred call,
/// which may make a system call of its own.
/// </summary>
[TestClass]
public class LinuxSyscallRefusalTests
{
    public struct Record
    {
        public @unsafe.Pointer Func;
        public array<byte> Name;

        public Record() => Name = new array<byte>(4);
    }

    [TestMethod]
    public void ARefusedCallLeavesTheSystemCall()
    {
        ref Record record = ref heap(new Record(), out ж<Record> box);
        Func<nint> function = static () => 1;
        record.Func = new @unsafe.Pointer((uintptr)GoFuncCookie.Of(function));

        Exception? refused = null, thrown = null;
        uint before = 0, after = 0;
        nint depth = -1;
        nint pid = 0;
        using ManualResetEventSlim done = new();

        goǃ(() =>
        {
            try
            {
                before = runtime_package.GoCurrentGStatus();

                try
                {
                    syscall_package.Syscall((uintptr)syscall_package.SYS_IOCTL, 0, 0, (uintptr)box);
                }
                catch (PanicException ex)
                {
                    refused = ex;
                }

                after = runtime_package.GoCurrentGStatus();
                depth = GoNativeCall.TransitionDepth;

                (uintptr r1, _, _) = syscall_package.Syscall((uintptr)syscall_package.SYS_GETPID, 0, 0, 0);
                pid = (nint)(nuint)r1;
            }
            catch (Exception ex)
            {
                thrown = ex;
            }
            finally
            {
                done.Set();
            }
        });

        Assert.IsTrue(done.Wait(TimeSpan.FromSeconds(30)));
        Assert.IsNotNull(refused, "premise: the call is refused");
        StringAssert.Contains(refused.Message, "names a Go func");
        Assert.AreEqual(before, after, "the status the goroutine had before the call");
        Assert.AreEqual((nint)0, depth);
        Assert.IsNull(thrown, $"the next system call: {thrown}");
        Assert.AreEqual(Environment.ProcessId, (int)pid);
        GC.KeepAlive(function);
    }
}
