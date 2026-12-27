// ManagedPointerTokenRunningCountTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// THE REGISTRY'S COUNT IS A RUNNING COUNT, NOT ConcurrentDictionary.Count (i9 sizing, ledger 6e59daa04c).
// Every NEW registration used to read `s_table.Count`, which takes EVERY bucket lock, and the lock array
// grows with the table (1,536 locks measured at 10k-120k entries) and never shrinks. So once a process
// had registered a few thousand pointers, each fresh-box ж -> uintptr conversion cost ~14-15 us
// (os.ReadFile makes 7 such registrations: ~93 of its 131-136 us). With a running count the same
// conversion measured 0.19-0.21 us.
//
// Two arms. PERF: a fresh-box conversion after 20k live registrations stays under 5 us -- a 25x margin
// over the measured 0.2 us, and still 2.8x under the ~14 us before. The bound was 1 us (5x) until the hosted
// macOS slow mode read 1217 ns on osx-x64 (run 43064826815, a leg whose raw yields also ran 2.6-3.6 s): an
// absolute wall-clock bar that runs on darwin needs at least 10x its typical, or a paired host reference
// (COORD, 2026-11-11). The method keeps its name (fail sets and history are keyed by it), which predates the
// widened bound. The arm prints a READING line on every run (the best batch and each round, ns per
// conversion), so darwin's own typical is measured; if it proves well above 0.2 us, the bar becomes paired
// (the same batch allocated but not converted, barring the excess). INVARIANT: the count may OVER-count (an overwrite of a
// live address increments it) but must never read BELOW the table between sweeps, because Resolve's
// `s_count == 0` fast path would then skip a live entry; and an overwritten entry still resolves to the
// box that last registered it.
[TestClass]
public class ManagedPointerTokenRunningCountTests
{
    private const int Live = 20_000;
    private const int Batch = 2_000;
    private const double BoundNs = 5_000;

    private static uintptr s_sink;

    // An element pointer's number, with the pointer registered at it whatever is registered there already. The conversion
    // alone shares the pin of a live pointer to the element and registers nothing (issue 167, SharedPinTests); several
    // registrants of one address, which these tests are about, are pointers of several types, or a pin taken as here.
    internal static uintptr registered(ж<byte> box)
    {
        uintptr number = (uintptr)box;
        ManagedPointerTokens.RegisterPinned((nuint)number, box);
        return number;
    }

    [TestMethod]
    public void AFreshBoxConversionStaysUnderAMicrosecondAfterTwentyThousandRegistrations()
    {
        // Grow the table (and with it ConcurrentDictionary's lock array) with LIVE registrations, so no
        // sweep can shrink it underneath the measurement.
        List<ж<long>> held = new(Live);

        for (int i = 0; i < Live; i++)
        {
            ж<long> box = Ꮡ((long)i);
            held.Add(box);
            s_sink = box;
        }

        // Best of five batches: the bound is about the per-registration cost, not a scheduling hiccup.
        double best = double.MaxValue;
        double[] rounds = new double[5];

        for (int round = 0; round < 5; round++)
        {
            Stopwatch clock = Stopwatch.StartNew();

            for (int i = 0; i < Batch; i++)
                s_sink = Ꮡ((long)i);

            clock.Stop();
            rounds[round] = clock.Elapsed.TotalMilliseconds * 1_000_000 / Batch;
            best = Math.Min(best, rounds[round]);
        }

        GC.KeepAlive(held);

        Console.WriteLine($"READING AFreshBoxConversion: best {best:F0} ns per conversion after {Live} live registrations " +
            $"(rounds {string.Join(" ", Array.ConvertAll(rounds, r => r.ToString("F0")))} ns; bound {BoundNs} ns)");

        Assert.IsTrue(best < BoundNs,
            $"a fresh-box ж -> uintptr conversion costs {best:F0} ns after {Live} live registrations (bound {BoundNs} ns; " +
            $"~14,000 is the per-registration ConcurrentDictionary.Count, ~200 the running count)");
    }

    [TestMethod]
    public void AnOverwrittenEntryStillResolvesAndTheCountNeverReadsBelowTheTable()
    {
        // One element address, registered again and again by FRESH boxes, where every registration overwrites a live entry.
        slice<byte> buffer = new(16);
        ж<byte> last = Ꮡ(buffer, 0);
        uintptr address = last;

        int slackBefore = ManagedPointerTokens.RegisteredCount - ManagedPointerTokens.TableCount;
        Assert.IsTrue(slackBefore >= 0, $"the count already reads {-slackBefore} below the table");

        // Enough overwrites to drive a count that fell on each one below any slack it started with.
        int overwrites = slackBefore + 64;

        for (int i = 0; i < overwrites; i++)
        {
            last = Ꮡ(buffer, 0);
            uintptr again = registered(last);
            Assert.AreEqual(address, again, "the same element must answer the same address");
        }

        int slackAfter = ManagedPointerTokens.RegisteredCount - ManagedPointerTokens.TableCount;
        Assert.IsTrue(slackAfter >= 0,
            $"after {overwrites} overwrites the count reads {-slackAfter} BELOW the table: Resolve's empty-table fast path could skip a live entry");

        Assert.AreSame(last, ManagedPointerTokens.Resolve((nuint)address),
            "the overwritten address must resolve to the box that last registered it");

        GC.KeepAlive(buffer);
    }

    // ONE ADDRESS PINNED AGAIN AND AGAIN. gorilla/websocket's maskBytes takes `&b[0]` once per word, so each turn pins a
    // fresh box at one address, and every earlier box that is still alive is kept beside the latest. The k-th pin used to
    // look through all of them, so masking n words cost n*n. The boxes are held here, so no collection shortens the list.
    //
    // The bar is a RATIO on the same host, so a slow runner slows both sides: a pin where Live boxes are pinned against
    // a pin at an address of its own, where at most Short are. Each side keeps its best of five rounds. A pin that looks
    // through the earlier boxes reads about Live / (Short / 2) times slower (57651 ns against about 400 ns measured
    // before the fix); a pin that does not reads about 1x.
    [TestMethod]
    public void PinningOneAddressCostsTheSameHoweverManyBoxesItHas()
    {
        const int Short = 200;
        const double BoundRatio = 10;
        slice<byte> buffer = new(16);
        List<ж<byte>> held = new(Live + 5 * Batch + 5 * Short);

        void pin(slice<byte> at, int count)
        {
            for (int i = 0; i < count; i++)
            {
                ж<byte> box = Ꮡ(at, 0);
                held.Add(box);
                s_sink = registered(box);
            }
        }

        double bestOf(Func<slice<byte>> at, int count)
        {
            double best = double.MaxValue;

            for (int round = 0; round < 5; round++)
            {
                slice<byte> target = at();
                Stopwatch clock = Stopwatch.StartNew();
                pin(target, count);
                clock.Stop();
                best = Math.Min(best, clock.Elapsed.TotalMilliseconds * 1_000_000 / count);
            }

            return best;
        }

        double alone = bestOf(() => new slice<byte>(16), Short);
        pin(buffer, Live);
        double crowded = bestOf(() => buffer, Batch);
        double ratio = crowded / alone;

        Console.WriteLine($"READING PinningOneAddress: best {crowded:F0} ns per pin with {Live} boxes pinned there, {alone:F0} ns with at most {Short}; ratio {ratio:F1} (bound {BoundRatio})");
        Assert.IsTrue(ratio < BoundRatio, $"a pin of an address {Live} live boxes are pinned at costs {crowded:F0} ns, {ratio:F1} times a pin of one with at most {Short} ({alone:F0} ns; bound {BoundRatio}x)");

        // Each of them still answers for the address.
        foreach (int i in new[] { 5 * Short, 5 * Short + 1, 5 * Short + Live / 2, 5 * Short + Live, held.Count - 1 })
            Assert.AreSame(held[i], ManagedPointerTokens.ResolveWhere((nuint)s_sink, box => ReferenceEquals(box, held[i]) ? box : null));

        GC.KeepAlive(held);
        GC.KeepAlive(buffer);
    }

    // Two boxes that take turns at one address: each turn displaces a live box through a new weak reference, so a list
    // that only appends would grow by one per turn with nothing for a collection to free.
    [TestMethod]
    public void TwoBoxesTakingTurnsAtOneAddressKeepAShortList()
    {
        slice<byte> buffer = new(16);
        ж<byte> first = Ꮡ(buffer, 0), second = Ꮡ(buffer, 0);
        uintptr address = first;
        Assert.AreEqual(address, registered(second));

        for (int i = 0; i < Batch; i++)
            ManagedPointerTokens.RegisterPinned((nuint)address, i % 2 == 0 ? first : second);

        int kept = keptBeside((nuint)address);
        Assert.IsTrue(kept is > 0 and <= 8, $"{kept} entries are kept for two boxes after {Batch} turns");

        foreach (ж<byte> one in new[] { first, second })
            Assert.AreSame(one, ManagedPointerTokens.ResolveWhere((nuint)address, box => ReferenceEquals(box, one) ? box : null));

        GC.KeepAlive(buffer);
    }

    // Compacting the list changes no reader's answer. Boxes pinned at one address, some pinned again and some left to
    // die across a collection, are offered to every ResolveWhere caller in one order: each live box at its newest
    // registration, newest first. That order is read before the list fills and again after a compaction it forces;
    // the second must be the boxes pinned meanwhile (newest first) and then the first, unchanged. The number reader,
    // (ж<byte>)address, answers the latest box both times, and every live box still answers for the address.
    [TestMethod]
    public void CompactingTheListChangesNoReadersAnswer()
    {
        slice<byte> buffer = new(16);
        List<ж<byte>?> boxes = pinBoxes(buffer, 64);
        uintptr address = registered(boxes[0]!);
        Console.WriteLine($"READING Compacting: pinned {boxes.Count}, offered {offered((nuint)address).Count}, kept {keptBeside((nuint)address)}");

        // Some are pinned again, so the list holds a box twice; every third dies.
        foreach (int i in new[] { 5, 17, 40, 5, 63, 2 })
            ManagedPointerTokens.RegisterPinned((nuint)address, boxes[i]!);

        Console.WriteLine($"READING Compacting: re-pinned, offered {offered((nuint)address).Count}, kept {keptBeside((nuint)address)}");

        for (int i = 0; i < boxes.Count; i += 3)
            boxes[i] = null;

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        List<object> before = offered((nuint)address);
        Console.WriteLine($"READING Compacting: after the collection, offered {before.Count}, kept {keptBeside((nuint)address)}, latest pinned there {((INilPointer)ManagedPointerTokens.Resolve((nuint)address)!).IsPinnedAt((nuint)address)}");
        Assert.IsTrue(before.Count >= 40, $"{before.Count} live boxes offered");
        Assert.AreSame(before[0], (ж<byte>)address, "the number reader answers the latest box");

        // Pin new boxes, as the conversion to a number does, until a compaction is seen: the list's count falls.
        List<ж<byte>> added = [];
        int seen = keptBeside((nuint)address);
        bool compacted = false;

        for (int i = 0; i < 4096 && !compacted; i++)
        {
            ж<byte> box = Ꮡ(buffer, 0);
            added.Add(box);
            Assert.AreEqual(address, registered(box), "a pin of the element reports its address");
            int now = keptBeside((nuint)address);
            compacted = now < seen;
            seen = now;
        }

        Assert.IsTrue(compacted, "no compaction was seen");

        List<object> after = offered((nuint)address);
        List<object> expected = [];

        for (int i = added.Count - 1; i >= 0; i--)
            expected.Add(added[i]);

        expected.AddRange(before);
        // By reference: two pointer boxes at one address are Equal, as Go's pointers are.
        Assert.AreEqual(expected.Count, after.Count, "a compaction changed how many live boxes a reader is offered");

        for (int i = 0; i < expected.Count; i++)
            Assert.AreSame(expected[i], after[i], $"a compaction changed the box a reader is offered at place {i}");
        Assert.AreSame(after[0], (ж<byte>)address, "the number reader answers the latest box after a compaction");

        foreach (object one in after)
            Assert.AreSame(one, ManagedPointerTokens.ResolveWhere((nuint)address, box => ReferenceEquals(box, one) ? box : null));

        GC.KeepAlive(boxes);
        GC.KeepAlive(buffer);
    }

    // A promotion changes no reader's order either. When the latest box at an address dies, a read gives the table's
    // entry to the newest live box kept beside it, and takes that one out of the list. The boxes left are offered newest
    // first, as before. Promote removes in place. Moving the list's last entry into the freed place instead could not
    // red this guard: every entry after the promoted one fails answersFor, which reads only the box and the address and
    // is applied before any reader's own accept, so no reader is ever offered one of them.
    [TestMethod]
    public void APromotionKeepsTheOrderReadersAreOffered()
    {
        slice<byte> buffer = new(16);
        List<ж<byte>?> boxes = pinBoxes(buffer, 8);

        // The latest and the two pinned just before it die; box 4 is then the newest live one.
        uintptr address = dropNewest(boxes, 3);
        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        Assert.AreSame(boxes[4], (ж<byte>)address, "a read promotes the newest live box kept beside the latest");

        ж<byte> next = Ꮡ(buffer, 0);
        Assert.AreEqual(address, registered(next), "a pin of the element reports its address");
        List<object> order = offered((nuint)address);
        object[] expected = [next, boxes[4]!, boxes[3]!, boxes[2]!, boxes[1]!, boxes[0]!];
        Assert.AreEqual(expected.Length, order.Count, "after a promotion a reader is offered every live box once");

        for (int i = 0; i < expected.Length; i++)
            Assert.AreSame(expected[i], order[i], $"after a promotion the box a reader is offered at place {i} changed");

        GC.KeepAlive(boxes);
        GC.KeepAlive(buffer);
    }

    // ONE ADDRESS READ BACK AGAIN AND AGAIN. maskBytes converts each word's number back to a pointer: at the buffer's own
    // address that read finds the latest box pinned there, of another pointee type, and asks the boxes kept beside it for
    // one of its own type. Every one of them is of the latest's box type, so none can be; the read walked them all, and a
    // frame's cost grew with the frames before it. The bar is a ratio, as above: the read where Live boxes are pinned
    // against the read where at most Short are, each the best of five rounds.
    [TestMethod]
    public void ReadingAPinnedAddressBackCostsTheSameHoweverManyBoxesItHas()
    {
        const int Short = 200;
        const double BoundRatio = 10;
        slice<byte> crowdedBuffer = new(16), aloneBuffer = new(16);
        List<ж<byte>> held = new(Live + Short);

        uintptr pinAll(slice<byte> at, int count)
        {
            uintptr address = default;

            for (int i = 0; i < count; i++)
            {
                ж<byte> box = Ꮡ(at, 0);
                held.Add(box);
                address = registered(box);
            }

            return address;
        }

        double bestOf(uintptr address)
        {
            double best = double.MaxValue;

            for (int round = 0; round < 5; round++)
            {
                Stopwatch clock = Stopwatch.StartNew();

                for (int i = 0; i < Batch; i++)
                    s_wordSink = (ж<ulong>)address;

                clock.Stop();
                best = Math.Min(best, clock.Elapsed.TotalMilliseconds * 1_000_000 / Batch);
            }

            return best;
        }

        uintptr alone = pinAll(aloneBuffer, Short), crowded = pinAll(crowdedBuffer, Live);
        double aloneNs = bestOf(alone), crowdedNs = bestOf(crowded), ratio = crowdedNs / aloneNs;

        Console.WriteLine($"READING ReadingAPinnedAddressBack: best {crowdedNs:F0} ns per read with {Live} boxes pinned there, {aloneNs:F0} ns with {Short}; ratio {ratio:F1} (bound {BoundRatio})");
        Assert.IsTrue(ratio < BoundRatio, $"reading back an address {Live} live boxes are pinned at costs {crowdedNs:F0} ns, {ratio:F1} times one with {Short} ({aloneNs:F0} ns; bound {BoundRatio}x)");

        // Every box is still offered to a reader that tells them apart.
        foreach (int i in new[] { Short, Short + Live / 2, held.Count - 1 })
            Assert.AreSame(held[i], ManagedPointerTokens.ResolveWhere((nuint)crowded, box => ReferenceEquals(box, held[i]) ? box : null));

        GC.KeepAlive(held);
        GC.KeepAlive(crowdedBuffer);
        GC.KeepAlive(aloneBuffer);
    }

    private static ж<ulong>? s_wordSink;

    // A READER OF ANOTHER TYPE AMONG MANY OF THE LATEST'S. A pointer to a Go array and pointers to its first element share
    // one pinned address. With the array's box kept first and many element boxes pinned after it, through the list's
    // compactions and a collection, a read of the number as the array's pointer still answers the array's own box: the
    // element boxes are of the latest's type and are passed by, but the array's box is not.
    [TestMethod]
    public void AReaderOfAnotherTypeIsStillOfferedItsBoxAmongManyOfTheLatestsType()
    {
        array<byte> backing = new(16);
        ж<array<byte>> whole = Ꮡ(backing);
        uintptr address = whole;
        slice<byte> elements = backing[..];
        List<ж<byte>> held = [];

        for (int i = 0; i < 100; i++)
        {
            ж<byte> box = Ꮡ(elements, 0);
            held.Add(box);
            Assert.AreEqual(address, registered(box), "the array's pointer and its first element's share the address");

            if (i == 50)
            {
                GC.Collect();
                GC.WaitForPendingFinalizers();
                GC.Collect();
            }
        }

        Assert.AreSame(held[^1], ManagedPointerTokens.Resolve((nuint)address), "the latest is the last element box");
        Assert.AreSame(whole, (ж<array<byte>>)address, "a read as the array's pointer answers the array's own box");

        GC.KeepAlive(held);
        GC.KeepAlive(whole);
    }

    // The same list read right after a collection. Prune recomputes the one-type mark from the live entries, and the read
    // that follows the first pin after the collection is the one that meets Prune's answer before a full list is compacted
    // (Compact recomputes the mark too, and would hide a wrong one from a later read). The array's box is pinned between
    // element boxes, so the live entries' first type and last type are both the element's, and only the mixed answer is
    // right: a Prune that kept either type would let the reader skip the array's box.
    [TestMethod]
    public void AReaderOfAnotherTypeIsOfferedItsBoxRightAfterACollection()
    {
        array<byte> backing = new(16);
        ж<array<byte>> whole = Ꮡ(backing);
        slice<byte> elements = backing[..];
        List<ж<byte>> held = [];
        const int collectAt = 24;

        for (int i = 0; i < 64; i++)
        {
            ж<byte> box = Ꮡ(elements, 0);
            held.Add(box);
            uintptr address = registered(box);

            if (i == 8)
                Assert.AreEqual(address, (uintptr)whole, "the array's pointer and its first element's share the address");

            if (i == collectAt)
            {
                GC.Collect();
                GC.WaitForPendingFinalizers();
                GC.Collect();
            }

            if (i > collectAt)
                Assert.AreSame(whole, (ж<array<byte>>)address, $"read {i - collectAt} after the collection: a read as the array's pointer answers the array's own box");
        }

        GC.KeepAlive(held);
        GC.KeepAlive(whole);
    }

    // Two boxes of ONE class at one number that a walk tells apart, so ResolveWhere's one-type shortcut is not for a walk.
    // An array<T> has no length in its type: Go's (*[4]int)(z) and (*[1]int)(z) are both a box of array<nint> at z's first
    // element, and the interior walk reads the length from the box's value. The [1] box, pinned last, refuses element 1
    // ("past the array"); the [4] box, the list's only entry, has it. The last assertion is the control: told that this
    // accept answers by the type alone, ResolveWhere skips the list and answers nothing. ([0] in place of [1] does not
    // show it: a zero-length array's box does not answer for its pin, so the [4] box is promoted to the latest.)
    [TestMethod]
    public void AWalkIsOfferedAnArrayBoxOfTheLatestsTypeWithAnotherLength()
    {
        slice<nint> z = new(new nint[] { 1, 2, 3, 4 });
        ж<array<nint>> four = go.array<nint>.AliasPointer(z, 4);
        ж<array<nint>> one = go.array<nint>.AliasPointer(z, 1);
        nuint number = (nuint)(uintptr)four;

        Assert.AreEqual(number, (nuint)(uintptr)one, "premise: both arrays start at z's first element");
        Assert.AreSame(four.GetType(), one.GetType(), "premise: the length is not in the box's type");
        Assert.AreSame(one, ManagedPointerTokens.Resolve(number), "premise: the [1] box is the latest");

        Func<object, object?> second = static box => GoReflect.ResolveInteriorAlias(box, (nuint)IntPtr.Size, typeof(nint), out _);
        Assert.IsNull(second(one), "premise: a [1]int has no element 1");

        ж<nint>? element = ManagedPointerTokens.ResolveWhere(number, second) as ж<nint>;

        Assert.IsNotNull(element, "the [4] box's element 1 answers the walk");
        element.Value = 9;
        Assert.AreEqual((nint)9, z[1], "and it is z's own element");
        Assert.IsNull(ManagedPointerTokens.ResolveWhere(number, one, second, acceptByTypeAlone: true), "control: the shortcut would lose it");

        GC.KeepAlive(four);
        GC.KeepAlive(one);
    }

    // Drops the newest `count` boxes and answers their address, read from the latest: registering a box again
    // makes it the latest. In its own frame, so a Debug build's temporaries keep none of them alive.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static uintptr dropNewest(List<ж<byte>?> boxes, int count)
    {
        uintptr address = registered(boxes[^1]!);

        for (int i = boxes.Count - count; i < boxes.Count; i++)
            boxes[i] = null;

        return address;
    }

    // In its own frame, so the boxes a caller drops are not kept alive by this one.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static List<ж<byte>?> pinBoxes(slice<byte> buffer, int count)
    {
        List<ж<byte>?> boxes = new(count);

        for (int i = 0; i < count; i++)
        {
            ж<byte> box = Ꮡ(buffer, 0);
            ManagedPointerTokens.RegisterPinned((nuint)(uintptr)box, box);
            boxes.Add(box);
        }

        return boxes;
    }

    // Every live box ResolveWhere offers for the number, in its order, each once: the answer any caller's accept picks
    // from. A box offered twice gives the same answer both times, so its first place is the one that counts. Kept by
    // reference, since boxes at one address are Equal.
    private static List<object> offered(nuint address)
    {
        List<object> order = [];

        ManagedPointerTokens.ResolveWhere(address, box =>
        {
            if (!order.Exists(one => ReferenceEquals(one, box)))
                order.Add(box);

            return null;
        });

        return order;
    }

    private static int keptBeside(nuint address)
    {
        const BindingFlags Any = BindingFlags.Static | BindingFlags.Instance | BindingFlags.NonPublic | BindingFlags.Public;
        IDictionary displaced = (IDictionary)typeof(ManagedPointerTokens).GetField("s_displaced", Any)!.GetValue(null)!;
        object list = displaced[address]!;

        return (int)list.GetType().GetField("Count", Any)!.GetValue(list)!;
    }
}
