// ConcurrentMapWriteTextTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Threading;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go reports two goroutines writing one map as the fatal error "concurrent map writes", exit 2, which no recover sees.
/// A go.map is a .NET Dictionary underneath, and Dictionary reports a write racing another operation, when it
/// notices one, with an InvalidOperationException ("Operations that change non-concurrent collections must have
/// exclusive access"); golib's unhandled-exception backstop printed that exception. FatalReport.ConcurrentMapFault
/// tells the backstop which exceptions are this one, and whether a read or a write noticed it, so it prints Go's text
/// instead. Detection itself is .NET's and best effort, as Go's is.
/// </summary>
[TestClass]
public class ConcurrentMapWriteTextTests
{
    [TestMethod]
    public void DictionarysConcurrentOperationReportUnderAGoMapIsGosConcurrentMapWrites()
    {
        // A real one: eight threads writing one go.map until Dictionary notices, or a bounded number of rounds pass.
        // Each writer stores keys of its own that keep growing (i * 8 + t), so every store can race a resize: with
        // keys that repeat, a writer overwrites once the table is full, and the race window is a round's first
        // microseconds (P3 033003Z). Measured on 12 cores, Release: the first round caught it in each of 100 runs;
        // with the old keys, 98 runs of 100 missed all 50 rounds.
        //
        // Only Dictionary's own report is kept (P3 093048Z). A writer can also die of the damage the race left: an
        // IndexOutOfRangeException or Array.Copy's ArgumentException, often with every map and Dictionary frame inlined
        // into the writer (13 of 300 runs at 8dd2f46c34), and then converted code's ordinary index error has the same
        // trace, so it reads as no map race by design (disclosed in KnownIssues). Those shapes have their own rows; here
        // that writer stops and the round goes on.
        Exception? caught = null;

        for (int round = 0; round < 50 && caught is null; round++)
        {
            map<nint, nint> m = new();
            Thread[] writers = new Thread[8];

            for (int t = 0; t < writers.Length; t++)
            {
                nint offset = t;
                writers[t] = new Thread(() =>
                {
                    try
                    {
                        race_package.Write(m, offset, ref caught);
                    }
                    catch (InvalidOperationException ex)
                    {
                        Interlocked.CompareExchange(ref caught, ex, null);
                    }
                    catch (Exception)
                    {
                        // The race's damage, not Dictionary's report of it: see above.
                    }
                });
                writers[t].Start();
            }

            foreach (Thread writer in writers)
                writer.Join();
        }

        if (caught is null)
            Assert.Fail("Dictionary did not report eight writers racing in 50 rounds");

        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(caught), caught.ToString());
    }

    // The writer, in a class named as converted code's package classes are (`_package`): with the map's frames inlined,
    // the race's trace is this frame alone, and the classifier takes converted code's frame for a map's. Never inlined
    // into the thread's lambda, whose frame is no package class's (P3 093048Z NIT 3).
    private static class race_package
    {
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static void Write(map<nint, nint> m, nint offset, ref Exception? caught)
        {
            for (nint i = 0; i < 200_000 && Volatile.Read(ref caught) is null; i++)
                m[i * 8 + offset] = i;
        }
    }

    // The reader's side: Dictionary's FindValue raises the same exception when a lookup notices a write, and Go's
    // reader prints its own text. The classification reads the go.map frame nearest Dictionary.
    [TestMethod]
    public void AReadThatNoticesTheRaceIsGosConcurrentMapReadAndMapWrite()
    {
        Assert.AreEqual("concurrent map read and map write", FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.FindValue(TKey key)\n" +
            "   at System.Collections.Generic.Dictionary`2.TryGetValue(TKey key, TValue& value)\n" +
            "   at go.map`2.TryGetValue(TKey key, TValue& value)\n" +
            "   at go.map`2.get_Item(TKey key)\n")));

        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at go.map`2.set_Item(TKey key, TValue value)\n")));

        // The indexer's getter reads too, when TryGetValue is inlined into it and the getter keeps its frame.
        Assert.AreEqual("concurrent map read and map write", FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.FindValue(TKey key)\n" +
            "   at go.map`2.get_Item(TKey key)\n")));
    }

    // One that arrives wrapped by the machinery it travelled through is read through the wrapper.
    [TestMethod]
    public void AWrappedReportIsReadThroughItsWrapper()
    {
        TracedException race = new(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at go.map`2.set_Item(TKey key, TValue value)\n");

        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new AggregateException(race)));
        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new System.Reflection.TargetInvocationException(race)));
        Assert.IsNull(FatalReport.ConcurrentMapFault(new AggregateException(race, new InvalidOperationException("other"))), "two inner exceptions are not one race");
    }

    // A race .NET missed corrupted the table, and the next resize fails in Array.Copy below Dictionary: H3's eight
    // writers end this way in 12 runs of 20 under Release JIT. The frames below Dictionary are not its owner.
    [TestMethod]
    public void AResizeOfACorruptedTableIsConcurrentMapWrites()
    {
        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new TracedArgumentException(
            "Destination array was not long enough. Check the destination index, length, and the array's lower bounds.",
            "   at System.Array.CopyImpl(Array sourceArray, Int32 sourceIndex, Array destinationArray, Int32 destinationIndex, Int32 length, Boolean reliable)\n" +
            "   at System.Array.Copy(Array sourceArray, Array destinationArray, Int32 length)\n" +
            "   at System.Collections.Generic.Dictionary`2.Resize(Int32 newSize, Boolean forceNewHashCodes)\n" +
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at go.map`2.set_Item(TKey key, TValue value)\n" +
            "   at go.main_package.writer(nint g)\n")));

        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedArgumentException(
            "Destination array was not long enough. Check the destination index, length, and the array's lower bounds.",
            "   at System.Array.Copy(Array sourceArray, Array destinationArray, Int32 length)\n" +
            "   at go.main_package.copyInto(nint g)\n")), "an Array.Copy of the program's own");
    }

    // An InvalidOperationException with a stack the test chooses.
    private sealed class TracedException(string message, string trace) : InvalidOperationException(message)
    {
        public override string StackTrace => trace;
    }

    // An ArgumentException with a stack the test chooses.
    private sealed class TracedArgumentException(string message, string trace) : ArgumentException(message)
    {
        public override string StackTrace => trace;
    }

    [TestMethod]
    public void OtherExceptionsAreNotConcurrentMapWrites()
    {
        Assert.IsNull(FatalReport.ConcurrentMapFault(new InvalidOperationException("Sequence contains no elements")));
        Assert.IsNull(FatalReport.ConcurrentMapFault(new ArgumentException("An item with the same key has already been added.")));

        // Dictionary's report from a Dictionary golib or the BCL uses for itself keeps its own text.
        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at go.golib.GoTimer.Arm(Int64 when)\n")), "golib's own");
        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at System.Text.Json.JsonSerializer.Serialize(Object value)\n")), "the BCL's own");
        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at System.Collections.Generic.Dictionary`2.TryInsert(TKey key, TValue value, InsertionBehavior behavior)\n" +
            "   at go.GoFuncCookie.Of(Delegate func)\n")), "golib's own, in namespace go");
        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at Host.Program.<>c__DisplayClass2_0.<Main>b__0()\n")), "a C# host's own frame, every map frame inlined");

        // The corruption arms need a Dictionary frame and then a go.map frame: an IndexOutOfRangeException in converted
        // code is an ordinary one.
        Assert.IsNull(FatalReport.ConcurrentMapFault(new IndexOutOfRangeException()));

        // So a damaged table's IndexOutOfRangeException with every map and Dictionary frame inlined into the writer
        // keeps .NET's text: its trace is converted code's index error (disclosed, KnownIssues).
        IndexOutOfRangeException? index = null;

        try
        {
            inlined_package.Index([1, 2], 2);
        }
        catch (IndexOutOfRangeException ex)
        {
            index = ex;
        }

        Assert.IsNotNull(index);
        StringAssert.Contains(index.StackTrace, "inlined_package.Index");
        Assert.IsNull(FatalReport.ConcurrentMapFault(index), "a damaged table, every map frame inlined");
    }

    // IndexOutOfRangeException is sealed: a real one, thrown from a frame named as converted code's.
    private static class inlined_package
    {
        [MethodImpl(MethodImplOptions.NoInlining)]
        internal static int Index(int[] values, int i) => values[i];
    }

    // Under Release JIT the go.map accessor and Dictionary's insert are inlined into the caller, and ThrowHelper hides
    // its frame: the race's trace is the converted caller alone, and it is still a map's.
    [TestMethod]
    public void AnInlinedMapWriteIsStillConcurrentMapWrites()
    {
        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.",
            "   at go.main_package.writer(nint g) in main.cs:line 12\n")));
    }

    // A Native AOT build without stack-trace data (StackTraceSupport=false) names no method: each frame is
    // `module!<BaseAddress>+0x...` (measured 2026-12-01, a race under such a build, P3 093048Z). No frame is an owner,
    // so Dictionary's report is taken on its message, and a corruption arm, which needs a go.map frame, is not.
    [TestMethod]
    public void ARaceWithoutStackTraceDataIsReadOnItsMessage()
    {
        const string nameless =
            "   at racecatch3!<BaseAddress>+0x6caab\n" +
            "   at racecatch3!<BaseAddress>+0x184a3e\n" +
            "   at racecatch3!<BaseAddress>+0x1421eb\n";

        Assert.AreEqual("concurrent map writes", FatalReport.ConcurrentMapFault(new TracedException(
            "Operations that change non-concurrent collections must have exclusive access.", nameless)));

        Assert.IsNull(FatalReport.ConcurrentMapFault(new TracedArgumentException(
            "Destination array was not long enough. Check the destination index, length, and the array's lower bounds.",
            nameless)), "a corruption arm needs a go.map frame");
    }
}
