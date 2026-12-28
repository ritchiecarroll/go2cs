// ThreadMapLimit.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Globalization;
using System.IO;
using System.Threading;

namespace go.golib;

/// <summary>
/// Ends the program with a report in Go's words when the process is about to run out of memory
/// mappings for new goroutine threads (Linux).
/// </summary>
/// <remarks>
/// <para>
/// A goroutine has its own thread here, and a thread takes four memory mappings (measured: its
/// stack and guard page, and the .NET runtime's alternate signal stack and guard page). Linux caps
/// a process's mappings at <c>vm.max_map_count</c>, 65,530 by default, so about 16,000 goroutines
/// can be alive at once (go2cs issue 165). At the cap the .NET runtime aborts with its own text,
/// which says nothing about goroutines. Go's runtime, when it cannot create a thread, says so and
/// throws <c>newosproc</c>.
/// </para>
/// <para>
/// The count of mappings is read only now and then: every <see cref="FarInterval"/> new threads,
/// and every <see cref="NearInterval"/> once fewer than <see cref="NearBand"/> mappings are free.
/// A program ends only when the next <see cref="NearInterval"/> threads would not fit, with
/// <see cref="Reserve"/> mappings to spare. A reading first waits for the threads admitted before
/// it to run, since a thread that has not run may not have its mappings yet: without that wait, many
/// goroutines starting others at once reach the cap before the count shows it. Where the count or
/// the cap cannot be read, nothing is checked.
/// </para>
/// </remarks>
internal static class ThreadMapLimit
{
    /// <summary>The mappings one goroutine thread takes.</summary>
    internal const int MapsPerThread = 4;

    /// <summary>New threads between two readings while the cap is far off.</summary>
    internal const int FarInterval = 256;

    /// <summary>New threads between two readings near the cap.</summary>
    internal const int NearInterval = 16;

    /// <summary>The free mappings below which the count is read every <see cref="NearInterval"/> threads.</summary>
    internal const int NearBand = 2048;

    /// <summary>The mappings kept for the rest of the process, above the next threads' own.</summary>
    internal const int Reserve = 32;

    private static readonly Lock s_gate = new();

    // vm.max_map_count; 0 where it cannot be read, and then nothing is checked.
    private static volatile int s_limit = readLimit();

    // New threads admitted before the next reading; under s_gate.
    private static int s_tickets = FarInterval;

    // Admitted threads that have not run yet.
    private static int s_starting;

    // The longest a reading waits for them.
    private static readonly TimeSpan s_startingWait = TimeSpan.FromSeconds(1);

    /// <summary>
    /// Asked before each new goroutine thread. Returns when the thread may be created; otherwise
    /// writes the report and ends the process. The new thread says <see cref="Started"/>.
    /// </summary>
    internal static void Admit()
    {
        if (s_limit == 0)
            return;

        // A lock a goroutine: it costs nothing beside the thread it admits, and it holds the other
        // creators while one reads, so no more than a reading's interval is created on its answer.
        lock (s_gate)
        {
            if (s_tickets == 0)
                s_tickets = read();

            s_tickets--;
            Interlocked.Increment(ref s_starting);
        }
    }

    /// <summary>Said by a new goroutine thread as it begins to run, and so has its mappings.</summary>
    internal static void Started()
    {
        if (s_limit != 0)
            Interlocked.Decrement(ref s_starting);
    }

    /// <summary>
    /// GolibTests' seam: replaces the cap with the mappings the process has now and
    /// <paramref name="spare"/> more, and reads the count at the next new thread. Returns the
    /// mappings the process has now, or -1 where they cannot be read.
    /// </summary>
    internal static int SetLimitForTest(int spare)
    {
        lock (s_gate)
        {
            int used = countMaps();

            if (used >= 0)
            {
                s_limit = used + spare;
                s_tickets = 0;
            }

            return used;
        }
    }

    // The new threads the next reading allows, or the end of the program. Under s_gate.
    private static int read()
    {
        long deadline = Environment.TickCount64 + (long)s_startingWait.TotalMilliseconds;

        for (SpinWait wait = new(); Volatile.Read(ref s_starting) > 0 && Environment.TickCount64 < deadline;)
            wait.SpinOnce();

        int used = countMaps();

        if (used < 0)
            return FarInterval;

        int free = s_limit - used;

        if (free < NearInterval * MapsPerThread + Reserve)
            end(s_limit);

        return free < NearBand ? NearInterval : FarInterval;
    }

    // Go's runtime.newm on a thread it cannot create, then throw("newosproc"): status 2, and no
    // recover() sees it. No goroutine blocks follow: rendering thousands of them would need the
    // mappings that have run out.
    private static void end(int limit)
    {
        MainExit.AwaitReportOwner();
        MainExit.BeginFatal(2);

        builtin.WriteFatalReport(
            $"runtime: failed to create new OS thread (have {GoroutineThreadPool.Live} already)\n" +
            $"runtime: a goroutine's thread takes {MapsPerThread} memory mappings and vm.max_map_count is {limit}; " +
            "raise it with sysctl, or build with GoTwinsFor and run with GO2CS_MN=1 (experimental)\n" +
            "fatal error: newosproc\n");

        MainExit.FatalReported();
        MainExit.Exit(2);
    }

    private static int readLimit()
    {
        if (!OperatingSystem.IsLinux())
            return 0;

        try
        {
            string text = File.ReadAllText("/proc/sys/vm/max_map_count").Trim();

            return int.TryParse(text, NumberStyles.None, CultureInfo.InvariantCulture, out int limit) ? limit : 0;
        }
        catch (Exception)
        {
            return 0;
        }
    }

    // The process's mappings, one per line of /proc/self/maps; -1 where it cannot be read.
    private static int countMaps()
    {
        try
        {
            using FileStream maps = new("/proc/self/maps", FileMode.Open, FileAccess.Read, FileShare.ReadWrite, 1);
            // On the stack: the kernel hands out about a page at a time, and the reading asks
            // nothing of the heap when mappings are short.
            Span<byte> buffer = stackalloc byte[4096];
            int count = 0, read;

            while ((read = maps.Read(buffer)) > 0)
                count += buffer[..read].Count((byte)'\n');

            return count;
        }
        catch (Exception)
        {
            return -1;
        }
    }
}
