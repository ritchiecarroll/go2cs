using System;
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
