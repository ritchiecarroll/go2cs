// ParentProcesses.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.InteropServices;

// go2cs HAND-OWNED (whole file) — part of the Phase-4 test host (see PackageAncestry.cs on what the marker declares).
[module: go.GoManualConversion]

namespace go.testing_runtime;

/// <summary>
/// The processes this one descends from. .NET has no API for a process's parent, and the test host needs it to
/// recognize a helper that its own test started (<c>TestHost.InheritedSandboxFromParent</c>).
/// </summary>
internal static partial class ParentProcesses
{
    // A bound for a chain read while processes come and go. A helper is one or two levels below its host.
    private const int MaxDepth = 16;

    /// <summary>
    /// This process's ancestors, the nearest first, each with the directory of its executable. One whose executable
    /// cannot be read, such as another user's process, is left out. The walk ends at a process that cannot be read at
    /// all, or that started after its child: the system gives a dead parent's id to a new one.
    /// </summary>
    public static IEnumerable<(int id, string directory)> Ancestors()
    {
        int id = Environment.ProcessId;
        DateTime started;

        using (Process self = Process.GetCurrentProcess())
            started = self.StartTime;

        for (int depth = 0; depth < MaxDepth; depth++)
        {
            id = ParentOf(id);

            if (id <= 0 || !TryDescribe(id, ref started, out string directory))
                yield break;

            if (directory.Length > 0)
                yield return (id, directory);
        }
    }

    private static bool TryDescribe(int id, ref DateTime childStarted, out string directory)
    {
        directory = "";

        try
        {
            using Process process = Process.GetProcessById(id);

            if (process.StartTime > childStarted)
                return false;

            childStarted = process.StartTime;
            directory = Path.GetDirectoryName(process.MainModule?.FileName) ?? "";
            return true;
        }
        catch (Exception ex) when (IsUnreadable(ex))
        {
            return false;
        }
    }

    /// <summary>The id of a process's parent, or 0 when it cannot be read.</summary>
    internal static int ParentOf(int id)
    {
        try
        {
            return OperatingSystem.IsWindows() ? WindowsParentOf(id) : OperatingSystem.IsMacOS() ? DarwinParentOf(id) : LinuxParentOf(id);
        }
        catch (Exception ex) when (IsUnreadable(ex))
        {
            return 0;
        }
    }

    // What .NET and the calls below throw for a process that has ended or belongs to another user.
    private static bool IsUnreadable(Exception ex) =>
        ex is ArgumentException or InvalidOperationException or Win32Exception or NotSupportedException or IOException or
            UnauthorizedAccessException or DllNotFoundException or EntryPointNotFoundException;

    private static int WindowsParentOf(int id)
    {
        using Process process = Process.GetProcessById(id);

        return NtQueryInformationProcess(process.SafeHandle.DangerousGetHandle(), 0, out ProcessBasicInformation information,
            Marshal.SizeOf<ProcessBasicInformation>(), out _) == 0
            ? (int)information.InheritedFromUniqueProcessId
            : 0;
    }

    // /proc/<id>/stat is `id (name) state ppid …`, and the name may hold spaces and parentheses, so read after its last one.
    private static int LinuxParentOf(int id)
    {
        string stat = File.ReadAllText($"/proc/{id}/stat");
        string[] fields = stat[(stat.LastIndexOf(')') + 1)..].Split(' ', StringSplitOptions.RemoveEmptyEntries);

        return fields.Length > 1 && int.TryParse(fields[1], CultureInfo.InvariantCulture, out int parent) ? parent : 0;
    }

    // proc_pidinfo(PROC_PIDTBSDINFO) fills a struct proc_bsdinfo, whose fifth 32-bit field is pbi_ppid.
    private static unsafe int DarwinParentOf(int id)
    {
        const int ProcPidTbsdInfo = 3, SizeOfBsdInfo = 136, ParentField = 4;
        uint* information = stackalloc uint[SizeOfBsdInfo / sizeof(uint)];

        return proc_pidinfo(id, ProcPidTbsdInfo, 0, information, SizeOfBsdInfo) == SizeOfBsdInfo ? (int)information[ParentField] : 0;
    }

    [StructLayout(LayoutKind.Sequential)]
    private struct ProcessBasicInformation
    {
        public nint ExitStatus;
        public nint PebBaseAddress;
        public nint AffinityMask;
        public nint BasePriority;
        public nint UniqueProcessId;
        public nint InheritedFromUniqueProcessId;
    }

    [DllImport("ntdll.dll")]
    private static extern int NtQueryInformationProcess(nint process, int informationClass, out ProcessBasicInformation information,
        int length, out int returnLength);

    [DllImport("libproc.dylib")]
    private static extern unsafe int proc_pidinfo(int id, int flavor, ulong argument, void* buffer, int size);
}
