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
            "/memory/classes/metadata/mspan/inuse:bytes", "/memory/classes/metadata/mcache/inuse:bytes",
            "/memory/classes/metadata/other:bytes", "/memory/classes/other:bytes");

        Assert.IsTrue(v[0] > 0, "the objects' bytes are measured");
        Assert.IsTrue(v[1] >= v[0], $"the total holds the objects: {v[1]:N0} against {v[0]:N0}");
        Assert.IsTrue(v[2] > 0, "the cycles are measured");

        for (int i = 3; i < v.Length; i++)
            Assert.AreEqual(0UL, v[i], $"sample {i} has no .NET measurement and must not be given a number");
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
