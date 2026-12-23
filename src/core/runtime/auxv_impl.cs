// auxv_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// The kernel's auxiliary vector, for the two packages that pull runtime.getAuxv by //go:linkname:
// golang.org/x/sys/cpu and golang.org/x/sys/unix.
//
// Go's getAuxv returns the variable auxv, which sysargs (os_linux.go) fills at start-up from the
// process's initial stack, above argv and envp, or from /proc/self/auxv when a library is loaded into
// a program that is not Go's. sysargs does not run in a converted program and the .NET host owns the
// initial stack, so auxv stays nil. GoLinknameGetAuxv takes Go's second route and reads the file.
//
// THE FILE IS FLAT because the pull is in code that builds for every platform ("defined here for all
// platforms so x/sys/cpu and x/sys/unix can assume the getAuxv symbol exists", runtime.go). Go fills
// auxv on Linux and on the BSDs; on Windows and macOS its answer is nil, and it is nil here too.
//
// This file has no `<name>.go` counterpart, so a -stdlib reconvert never emits over it; the module
// marker states the ownership explicitly and matches the other hand-owned runtime files.

using System;
using System.IO;
using System.Runtime.InteropServices;
using System.Threading;

[module: go.GoManualConversion]

namespace go;

partial class runtime_package
{
    // Go's callers all share one slice, the runtime's own. So does every caller here.
    private static readonly Lazy<slice<uintptr>> s_auxv = new(ReadAuxv, LazyThreadSafetyMode.ExecutionAndPublication);

    /// <summary>
    /// The body of a <c>//go:linkname</c> pull of <c>runtime.getAuxv</c>: the (tag, value) pairs the kernel gave the
    /// process, without the <c>AT_NULL</c> pair that ends them, or a nil slice where the system has none.
    /// </summary>
    public static slice<uintptr> GoLinknameGetAuxv()
    {
        return s_auxv.Value;
    }

    private static slice<uintptr> ReadAuxv()
    {
        if (!OperatingSystem.IsLinux())
            return default!;

        byte[] vector;

        try
        {
            vector = File.ReadAllBytes("/proc/self/auxv");
        }
        catch (Exception ex) when (ex is IOException or UnauthorizedAccessException)
        {
            // Go's sysargs returns with auxv nil when it cannot open or read the file.
            return default!;
        }

        ReadOnlySpan<nuint> words = MemoryMarshal.Cast<byte, nuint>(vector);
        int count = 0;

        while (count + 1 < words.Length && words[count] != 0)
            count += 2;

        uintptr[] pairs = new uintptr[count];

        for (int i = 0; i < count; i++)
            pairs[i] = words[i];

        return new slice<uintptr>(pairs);
    }
}
