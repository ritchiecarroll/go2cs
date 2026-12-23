// cgroup_linux_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// The CPU count and the CPU cgroup's limit at the start of a linux program: getCPUCount, defaultGOMAXPROCSInit and the
// first defaultGOMAXPROCS in one, for the machines most programs run on.
//
// WHY. Go reads both before main, and so must a converted program. The converted readers are Go's own and they are
// right, but with all they reach they are over 200 methods, and a program that is not compiled ahead of time has to
// compile them first: some 17 ms of every start (linux/amd64, 4 cores, 2026-12-23). The methods here are a few.
//
// WHAT IT ANSWERS. It opens the files Go opens, at the moment Go opens them. So the cgroup is the one the process is in
// at its start, as in Go, and a program that is moved to another one later keeps it. It reads the lines the kernel
// writes and nothing else. For anything more (a path with an escape, a line it cannot read, a file larger than its
// buffer) it leaves nothing open and answers false, and the caller runs Go's own functions, which decide. So does
// GODEBUG=containermaxprocs=0, whose metric Go's defaultGOMAXPROCSInit counts. Every later read of the limit is Go's
// ReadCPULimit, over the files opened here.
//
// StartUpCgroupTests (src/tests/GolibTests) holds the parser to the converted ones over the same text.
//
// Hand-owned (no cgroup_linux_impl.go exists, so a reconvert never regenerates this file).

using System;
using System.Numerics;
using System.Runtime.InteropServices;
using go.@internal.runtime;
using cgroup = go.@internal.runtime.cgroup_package;

[module: go.GoManualConversion]
// UNSAFE: this file's own code needs /unsafe, so it says so: the converter raises runtime.csproj's
// <AllowUnsafeBlocks> on a hand-owned declaration (projectFileWriter.go allowUnsafeBlocks).

namespace go;

partial class runtime_package
{
    // The two files of /proc, in one buffer. A machine with many mounts has a mountinfo of some tens of kilobytes.
    private const int StartCgroupSize = 16 * 1024;
    private const int StartMountSize = 256 * 1024;
    private const int StartPathSize = 4096;

    static partial void startProcs(ref int32 procs)
    {
        if (debug.containermaxprocs <= 0)
            return;

        int32 count = startCPUCount();

        if (!openStartCgroup(out cgroup.CPU cpu, out bool opened, out double limit))
            return;

        numCPUStartup = count;
        cgroupCPU = cpu;
        cgroupOK = opened;
        procs = limit < 0 ? defaultGOMAXPROCS(count) : startLowered(count, limit);
    }

    // adjustCgroupGOMAXPROCS for a limit already read.
    private static int32 startLowered(int32 count, double limit) =>
        limit > 0 ? (int32)Math.Min(count, Math.Max(Math.Ceiling(limit), 2D)) : count;

    // TEST SEAM (StartUpCgroupTests): the default the short way gives this process now, 0 where it leaves it to Go's
    // functions. Nothing of the runtime's own is changed, and nothing is left open.
    public static nint GoStartProcsProbe()
    {
        int32 count = startCPUCount();

        if (!openStartCgroup(out cgroup.CPU cpu, out bool opened, out double limit) || limit < 0)
            return 0;

        if (opened)
            cpu.Close();

        return startLowered(count, limit);
    }

    // getCPUCount: the same call over the same number of bytes, with its answers for a failed call and an empty mask.
    // Go's 64K-CPU mask is a boxed array in the converted body.
    private static unsafe int32 startCPUCount()
    {
        const int Words = 8192 / sizeof(ulong);
        ulong* mask = stackalloc ulong[Words];
        new Span<ulong>(mask, Words).Clear();

        if (libc_sched_getaffinity(0, Words * sizeof(ulong), mask) < 0)
            return 1;

        int32 count = 0;

        for (int i = 0; i < Words; i++)
            count += BitOperations.PopCount(mask[i]);

        return count == 0 ? 1 : count;
    }

    [DllImport("libc", EntryPoint = "sched_getaffinity")]
    private static extern unsafe int libc_sched_getaffinity(int pid, nint length, ulong* mask);

    // OpenCPU, and ReadCPULimit once: 0 for no limit, and -1 when ReadCPULimit has to be asked.
    private static unsafe bool openStartCgroup(out cgroup.CPU cpu, out bool opened, out double limit)
    {
        cpu = default;
        opened = false;
        limit = 0;

        byte* buffer = (byte*)NativeMemory.Alloc(StartCgroupSize + StartMountSize);
        byte* path = stackalloc byte[StartPathSize + 32];

        try
        {
            int cgroupLength, mountLength;

            fixed (byte* name = "/proc/self/cgroup\0"u8)
                cgroupLength = readStartFile(name, buffer, StartCgroupSize);

            fixed (byte* name = "/proc/self/mountinfo\0"u8)
                mountLength = readStartFile(name, buffer + StartCgroupSize, StartMountSize);

            // Without /proc, OpenCPU answers an error; the converted one says so.
            if (cgroupLength <= 0 || mountLength <= 0)
                return false;

            int length = GoStartCgroupPath(new ReadOnlySpan<byte>(buffer, cgroupLength),
                new ReadOnlySpan<byte>(buffer + StartCgroupSize, mountLength), new Span<byte>(path, StartPathSize), out int version);

            if (length < 0)
                return false;

            // No cgroup. A file that does not open below means the same, as in Go: a v2 root has no cpu.max, and the
            // cgroup may be gone by now.
            if (length == 0)
                return true;

            Span<byte> file = new(path + length, 32);
            byte* text = stackalloc byte[64];

            if (version == 2)
            {
                "/cpu.max\0"u8.CopyTo(file);
                int max = libc_open((nint)path, StartOpenFlags, 0);

                if (max < 0)
                    return true;

                cpu = cgroup.GoOpenedCPU(2, max, -1);
                opened = true;
                limit = GoStartLimitV2(readStartText(max, text));
                return true;
            }

            "/cpu.cfs_quota_us\0"u8.CopyTo(file);
            int quota = libc_open((nint)path, StartOpenFlags, 0);

            if (quota < 0)
                return true;

            "/cpu.cfs_period_us\0"u8.CopyTo(file);
            int period = libc_open((nint)path, StartOpenFlags, 0);

            // Go returns its error here too, with the first file open.
            if (period < 0)
                return true;

            cpu = cgroup.GoOpenedCPU(1, quota, period);
            opened = true;

            ReadOnlySpan<byte> quotaText = readStartText(quota, text);

            if (!quotaText.SequenceEqual("-1\n"u8))
            {
                long quotaValue = startNumber(quotaText, '\n');
                long periodValue = startNumber(readStartText(period, text), '\n');
                limit = quotaValue > 0 && periodValue > 0 ? (double)quotaValue / periodValue : -1;
            }

            return true;
        }
        finally
        {
            NativeMemory.Free(buffer);
        }
    }

    // cgroup.FindCPU over the text of the two files: the path of the process's CPU cgroup, and its version. The path's
    // length, 0 when there is none, and -1 for text that is left to Go's parser. Public for StartUpCgroupTests.
    public static int GoStartCgroupPath(ReadOnlySpan<byte> cgroupFile, ReadOnlySpan<byte> mountFile, Span<byte> path, out int version)
    {
        version = 0;
        ReadOnlySpan<byte> cgroup = default;

        // hierarchy-ID:controller-list:cgroup-path. The v1 line with the cpu controller wins over the v2 line.
        while (cgroupFile.Length > 0)
        {
            int end = cgroupFile.IndexOf((byte)'\n');

            if (end < 0)
                return -1;

            ReadOnlySpan<byte> line = cgroupFile[..end];
            cgroupFile = cgroupFile[(end + 1)..];

            int first = line.IndexOf((byte)':');

            if (first < 0)
                return -1;

            int second = line[(first + 1)..].IndexOf((byte)':');

            if (second < 0)
                return -1;

            ReadOnlySpan<byte> name = line[(first + second + 2)..];

            if (name.Length == 0 || name[0] != '/' || name.Length > path.Length)
                return -1;

            if (first == 1 && line[0] == '0')
            {
                cgroup = name;
                version = 2;
            }
            else if (startHasCPU(line.Slice(first + 1, second)))
            {
                cgroup = name;
                version = 1;
                break;
            }
        }

        if (version == 0)
            return 0;

        // 36 35 98:0 /root /mount rw,noatime master:1 - type source options
        while (mountFile.Length > 0)
        {
            int end = mountFile.IndexOf((byte)'\n');

            if (end < 0)
                return -1;

            ReadOnlySpan<byte> line = mountFile[..end];
            mountFile = mountFile[(end + 1)..];

            for (int field = 0; field < 3; field++)
            {
                int space = line.IndexOf((byte)' ');

                if (space < 0)
                    return -1;

                line = line[(space + 1)..];
            }

            int rootEnd = line.IndexOf((byte)' ');

            // A root that is no path (net:[4026531840], a mounted namespace) ends Go's search with an error.
            if (rootEnd <= 0 || line[0] != '/')
                return -1;

            ReadOnlySpan<byte> root = line[..rootEnd];
            line = line[(rootEnd + 1)..];
            int mountEnd = line.IndexOf((byte)' ');

            if (mountEnd <= 0 || line[0] != '/')
                return -1;

            ReadOnlySpan<byte> mount = line[..mountEnd];
            line = line[(mountEnd + 1)..];
            int dash = line.IndexOf(" - "u8);

            if (dash < 0)
                return -1;

            line = line[(dash + 3)..];
            int typeEnd = line.IndexOf((byte)' ');

            if (typeEnd < 0)
                return -1;

            if (!line[..typeEnd].SequenceEqual(version == 2 ? "cgroup2"u8 : "cgroup"u8))
                continue;

            if (version == 1)
            {
                line = line[(typeEnd + 1)..];
                int source = line.IndexOf((byte)' ');

                if (source < 0)
                    return -1;

                if (!startHasCPU(line[(source + 1)..]))
                    continue;
            }

            if (root.IndexOf((byte)'\\') >= 0 || mount.IndexOf((byte)'\\') >= 0)
                return -1;

            if (!startHasPrefix(cgroup, root))
                continue;

            ReadOnlySpan<byte> rest = root.Length == 1 && cgroup.Length > 1 ? cgroup : cgroup[root.Length..];

            // Outside this cgroup namespace: this mount does not reach it.
            if (startHasPrefix(rest, "/.."u8))
                continue;

            if (mount.Length + rest.Length > path.Length)
                return -1;

            mount.CopyTo(path);
            rest.CopyTo(path[mount.Length..]);
            return mount.Length + rest.Length;
        }

        return 0;
    }

    // hasPathPrefix.
    private static bool startHasPrefix(ReadOnlySpan<byte> path, ReadOnlySpan<byte> prefix) =>
        prefix.Length == 1 || path.StartsWith(prefix) && (path.Length == prefix.Length || path[prefix.Length] == '/');

    // containsCPU: "cpu" is one of the comma-separated names.
    private static bool startHasCPU(ReadOnlySpan<byte> list)
    {
        while (true)
        {
            int comma = list.IndexOf((byte)',');

            if ((comma < 0 ? list : list[..comma]).SequenceEqual("cpu"u8))
                return true;

            if (comma < 0)
                return false;

            list = list[(comma + 1)..];
        }
    }

    // cpu.max, "<quota> <period>\n" with "max" for no limit: 0 for none, -1 for what ReadCPULimit has to read.
    // Public for StartUpCgroupTests.
    public static double GoStartLimitV2(ReadOnlySpan<byte> text)
    {
        if (text.StartsWith("max "u8))
            return 0;

        int space = text.IndexOf((byte)' ');

        if (space < 0)
            return -1;

        long quota = startNumber(text[..(space + 1)], ' ');
        long period = startNumber(text[(space + 1)..], '\n');

        return quota > 0 && period > 0 ? (double)quota / period : -1;
    }

    // A positive decimal number of up to 18 digits and its terminator, else -1.
    private static long startNumber(ReadOnlySpan<byte> text, char terminator)
    {
        if (text.Length is < 2 or > 19 || text[^1] != terminator)
            return -1;

        text = text[..^1];

        long value = 0;

        foreach (byte digit in text)
        {
            if (digit is < (byte)'0' or > (byte)'9')
                return -1;

            value = value * 10 + (digit - '0');
        }

        return value;
    }

    // The whole file, or -1 when it does not open, does not read or does not fit.
    private static unsafe int readStartFile(byte* name, byte* buffer, int size)
    {
        int file = libc_open((nint)name, StartOpenFlags, 0);

        if (file < 0)
            return -1;

        int length = 0;
        nint read = 0;

        while (length < size && (read = libc_read(file, (nint)(buffer + length), (nuint)(size - length))) > 0)
            length += (int)read;

        libc_close(file);
        return length < size && read == 0 ? length : -1;
    }

    // The one line of a limit file, just opened; empty when it does not read, which leaves it to ReadCPULimit.
    private static unsafe ReadOnlySpan<byte> readStartText(int file, byte* text) =>
        new(text, (int)Math.Max(0, libc_read(file, (nint)text, 64)));

    // O_RDONLY | O_CLOEXEC, the same on amd64 and arm64.
    private const int StartOpenFlags = 0x80000;
}
