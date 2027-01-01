using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using go;
using go.golib;
using go.runtime;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using metrics = go.runtime.metrics_package;
using Δruntime = go.runtime_package;

namespace GolibTests;

/// <summary>
/// The heap in runtime/metrics.Read (runtime's ManagedHeap, managed_impl.cs). ReadMemStats read .NET's heap and
/// metrics.Read read Go's own allocator counters, which nothing fills, so a Prometheus client served 0 for its
/// go_memstats_ metrics. Behavioral row RuntimeMetricsMemory compares the two surfaces beside Go; these arms hold
/// what has no counterpart there: what stays 0, that a read collects nothing, and the pauses' hand-over.
/// </summary>
[TestClass]
[DoNotParallelize]
public class RuntimeMetricsHeapTests
{
    private static ulong[] Read(params string[] names)
    {
        slice<metrics.Sample> samples = new(names.Length);

        for (int i = 0; i < names.Length; i++)
            samples[i].Name = names[i];

        metrics.Read(samples);
        ulong[] values = new ulong[names.Length];

        for (int i = 0; i < names.Length; i++)
            values[i] = samples[i].Value.Uint64();

        return values;
    }

    [TestMethod]
    public void WhatIsNotMeasuredStaysZeroBesideWhatIs()
    {
        Δruntime.GC();

        ulong[] v = Read("/memory/classes/heap/objects:bytes", "/memory/classes/total:bytes", "/gc/cycles/total:gc-cycles",
            "/gc/heap/allocs:objects", "/gc/heap/objects:objects", "/memory/classes/heap/stacks:bytes",
            "/memory/classes/metadata/mspan/inuse:bytes", "/memory/classes/metadata/mcache/inuse:bytes");

        Assert.IsTrue(v[0] > 0, "the objects' bytes are measured");
        Assert.IsTrue(v[1] >= v[0], $"the total holds the objects: {v[1]:N0} against {v[0]:N0}");
        Assert.IsTrue(v[2] > 0, "the cycles are measured");

        for (int i = 3; i < v.Length; i++)
            Assert.AreEqual(0UL, v[i], $"sample {i} has no .NET measurement and must not be given a number");
    }

    /// <summary>
    /// What the converted runtime takes from the system beside the heap is counted by Go's own counters, on both
    /// surfaces: here two of the permanent allocator's blocks, each large enough to come straight from the system.
    /// </summary>
    [TestMethod]
    public void WhatTheRuntimeTakesBesideTheHeapIsInBothSurfacesAndInSys()
    {
        ж<Δruntime.MemStats> stats = @new<Δruntime.MemStats>();
        Δruntime.ReadMemStats(stats);
        ulong before = stats.Value.OtherSys;

        Δruntime.GoPersistentAllocProbe(300 << 10);
        ulong[] v = Read("/memory/classes/other:bytes", "/memory/classes/heap/objects:bytes", "/memory/classes/heap/unused:bytes",
            "/memory/classes/heap/free:bytes", "/memory/classes/heap/released:bytes", "/memory/classes/total:bytes");
        Δruntime.ReadMemStats(stats);
        ref Δruntime.MemStats m = ref stats.Value;

        Assert.IsTrue(m.OtherSys >= before + (600 << 10), $"the blocks are counted: {before:N0} -> {m.OtherSys:N0}");
        Assert.AreEqual(m.OtherSys, v[0], "metrics.Read gives the same number");
        Assert.AreEqual((ulong)m.HeapSys + m.StackSys + m.MSpanSys + m.MCacheSys + m.BuckHashSys + m.GCSys + m.OtherSys, m.Sys, "Sys is the sum of its parts");
        Assert.IsTrue(v[5] >= v[1] + v[2] + v[3] + v[4] + v[0], "the total holds the heap and what is beside it");
    }

    /// <summary>
    /// The bytes allocated and freed only grow, as Go says of both, whatever a collection does between .NET's two readings
    /// that the freed bytes are worked out from. Go's TestReadMetricsCumulative, with more reads.
    /// </summary>
    [TestMethod]
    public void AllocatedAndFreedBytesNeverFall()
    {
        using CancellationTokenSource stop = new();
        byte[][] sink = new byte[64][];

        Thread[] writers = new Thread[4];

        for (int w = 0; w < writers.Length; w++)
        {
            int seed = w;
            writers[w] = new Thread(() =>
            {
                for (int i = seed; !stop.IsCancellationRequested; i++)
                    sink[i % sink.Length] = new byte[1024];
            });
            writers[w].Start();
        }

        try
        {
            ulong[] last = new ulong[2];
            ж<Δruntime.MemStats> stats = @new<Δruntime.MemStats>();

            for (int i = 0; i < 20_000; i++)
            {
                ulong[] v = Read("/gc/heap/allocs:bytes", "/gc/heap/frees:bytes", "/memory/classes/heap/objects:bytes");
                Assert.IsTrue(v[0] >= last[0], $"read {i}: allocated fell from {last[0]:N0} to {v[0]:N0}");
                Assert.IsTrue(v[1] >= last[1], $"read {i}: freed fell from {last[1]:N0} to {v[1]:N0}");
                Assert.AreEqual(v[0] - v[1], v[2], $"read {i}: the objects are what is allocated and not freed");

                Δruntime.ReadMemStats(stats);
                Assert.IsTrue(stats.Value.TotalAlloc >= v[0], $"read {i}: ReadMemStats is behind: {v[0]:N0}, then {stats.Value.TotalAlloc:N0}");
                Assert.IsTrue(stats.Value.TotalAlloc - stats.Value.HeapAlloc >= v[1], $"read {i}: ReadMemStats takes back freed bytes");
                (last[0], last[1]) = (stats.Value.TotalAlloc, stats.Value.TotalAlloc - stats.Value.HeapAlloc);
            }
        }
        finally
        {
            stop.Cancel();

            foreach (Thread writer in writers)
                writer.Join();
        }
    }

    /// <summary>
    /// A pointer whose address the program took holds its storage still. .NET's reading of the heap takes the free space
    /// around such storage off twice, and was below zero with 100,000 of them: HeapAlloc was 17,592,186,044,402 MB.
    /// </summary>
    [TestMethod]
    public void WhatIsHeldStillIsCounted()
    {
        const int Count = 100_000;

        // No less than 20 bytes of header and length, 32 of elements for the first and 200 for the second.
        const ulong Bytes = Count * (52UL + 220UL);
        ж<Δruntime.MemStats> stats = @new<Δruntime.MemStats>();

        Δruntime.GC();
        Δruntime.ReadMemStats(stats);
        ulong before = stats.Value.HeapAlloc;

        long[][] held = new long[Count][];
        byte[][] between = new byte[Count][];
        GCHandle[] holds = new GCHandle[Count];

        try
        {
            for (int i = 0; i < Count; i++)
            {
                (held[i], between[i]) = (new long[4], new byte[200]);
                holds[i] = GCHandle.Alloc(held[i], GCHandleType.Pinned);
            }

            for (int i = 0; i < 4; i++)
            {
                Δruntime.GC();
                Δruntime.ReadMemStats(stats);
                Assert.IsTrue(stats.Value.HeapAlloc >= before + Bytes, $"collection {i}: {before:N0} before {Bytes:N0} more, {stats.Value.HeapAlloc:N0} after");
                Assert.IsTrue(stats.Value.HeapAlloc < before + 4 * Bytes, $"collection {i}: {stats.Value.HeapAlloc:N0} in use");
                Assert.IsTrue(Read("/memory/classes/heap/objects:bytes")[0] >= before + Bytes, "metrics.Read counts it too");
            }

            GC.KeepAlive(between);
        }
        finally
        {
            foreach (GCHandle hold in holds)
            {
                if (hold.IsAllocated)
                    hold.Free();
            }
        }
    }

    private static byte[][]? s_dropped;

    /// <summary>
    /// What a collection freed is not counted any more, whatever an earlier one had left alive. The record of the full
    /// collections is written on the finalizer thread, so that is held up here: the record is older than the collection.
    /// A program that drops its memory and then has only smaller collections is in the same place.
    /// </summary>
    [TestMethod]
    public void WhatACollectionFreedIsNotCounted()
    {
        const ulong Bytes = 64 << 20;
        ж<Δruntime.MemStats> stats = @new<Δruntime.MemStats>();

        hold();
        Δruntime.GC();
        Δruntime.ReadMemStats(stats);
        ulong held = stats.Value.HeapAlloc;

        using ManualResetEventSlim entered = new(), release = new();

        try
        {
            leave(entered, release);

            for (int i = 0; i < 100 && !entered.IsSet; i++)
            {
                GC.Collect(0);
                entered.Wait(50);
            }

            Assert.IsTrue(entered.IsSet, "the finalizer thread is held up");

            s_dropped = null;
            GC.Collect();
            Δruntime.ReadMemStats(stats);
            ulong dropped = stats.Value.HeapAlloc;

            Assert.IsTrue(dropped + Bytes / 2 < held, $"{held:N0} held, {dropped:N0} after a collection took {Bytes:N0}");
        }
        finally
        {
            s_dropped = null;
            release.Set();
            GC.WaitForPendingFinalizers();
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        static void hold()
        {
            s_dropped = new byte[Bytes >> 10][];

            for (int i = 0; i < s_dropped.Length; i++)
                s_dropped[i] = new byte[1024];
        }

        [MethodImpl(MethodImplOptions.NoInlining)]
        static void leave(ManualResetEventSlim entered, ManualResetEventSlim release) =>
            _ = new HoldsTheFinalizerThread(entered, release);
    }

    private sealed class HoldsTheFinalizerThread(ManualResetEventSlim entered, ManualResetEventSlim release)
    {
        ~HoldsTheFinalizerThread()
        {
            entered.Set();
            release.Wait(TimeSpan.FromSeconds(60));
        }
    }

    [TestMethod]
    public void AReadCollectsNothing()
    {
        Read("/memory/classes/heap/objects:bytes");
        int before = GC.CollectionCount(GC.MaxGeneration);

        for (int i = 0; i < 200; i++)
            Read("/memory/classes/heap/objects:bytes", "/memory/classes/total:bytes", "/gc/heap/live:bytes");

        // The few MB these reads allocate are the young generation's work.
        Assert.IsTrue(GC.CollectionCount(GC.MaxGeneration) - before <= 1, "200 reads ran full collections");
    }

    [TestMethod]
    public void ThePausesOfEveryCollectionAreHandedOverOnceTwoACollection()
    {
        ulong[] pauses = new ulong[2 * GcPauseRecorder.RingLength];
        long cycle = 0;
        GcPauseRecorder.Drain();
        GcPauseRecorder.ReadPausesSince(ref cycle, pauses);
        GcPauseSnapshot before = GcPauseRecorder.Read();
        Assert.AreEqual((long)before.NumGC, cycle, "the first hand-over goes up to the last collection seen");

        for (int i = 0; i < 3; i++)
            Δruntime.GC();

        GcPauseSnapshot after = GcPauseRecorder.Read();
        int count = GcPauseRecorder.ReadPausesSince(ref cycle, pauses);
        ulong sum = 0;

        for (int i = 0; i < count; i++)
            sum += pauses[i];

        Assert.IsTrue(after.NumGC >= before.NumGC + 3, $"three cycles seen: {before.NumGC} -> {after.NumGC}");
        Assert.IsTrue(cycle >= (long)after.NumGC);
        Assert.AreEqual(2 * (cycle - (long)before.NumGC), count, "two pauses a collection");
        Assert.IsTrue(sum >= after.PauseTotalNs - before.PauseTotalNs, $"their sum is PauseTotalNs': {sum} against {after.PauseTotalNs - before.PauseTotalNs}");
        Assert.AreEqual(0, GcPauseRecorder.ReadPausesSince(ref cycle, pauses) % 2, "a hand-over is never half a collection");
        Assert.ThrowsException<ArgumentOutOfRangeException>(() => { long c = 0; GcPauseRecorder.ReadPausesSince(ref c, new ulong[8]); });
    }
}
