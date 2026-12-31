// StringLiteralCacheTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Runtime.Loader;
using System.Text;
using System.Threading;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// Pins <c>StringLiteralCache</c>, the cache behind <c>implicit operator @string(string)</c>: a C#
/// string LITERAL converts once and is shared; every other string converts exactly as before.
/// </summary>
/// <remarks>
/// The arms: the bytes are today's bytes (including a lone surrogate, NUL and the empty string);
/// a literal is cached and shared; a run-time string is never cached, even when its content equals
/// a cached literal; the shared value cannot be mutated through Go's copying exits; concurrent
/// first conversions agree on one value while the table grows; a collectible module's literal is
/// not admitted; and the allocation counter charges a miss and never a hit.
/// </remarks>
[TestClass]
public partial class StringLiteralCacheTests
{
    private static bool SameBacking(@string a, @string b) =>
        Unsafe.AreSame(ref MemoryMarshal.GetReference(a.ToSpan()), ref MemoryMarshal.GetReference(b.ToSpan()));

    // A string with the same content as a literal, built at run time (gen 0, never frozen).
    private static string RuntimeCopy(string literal) => new(literal.AsSpan());

    [TestMethod]
    public void ConversionBytesMatchTodaysTranscodingMissThenHit()
    {
        string[] cases =
        [
            "plc-ascii",
            "plc-héllo, 世界 \U0001F600",
            "plc-a\0b",
            "plc-lone-\uD800-high",
            "plc-lone-\uDC00-low",
            "plc-reversed-\uDC00\uD800",
            "",
        ];

        foreach (string literal in cases)
        {
            byte[] expected = Encoding.UTF8.GetBytes(literal);
            @string miss = literal;
            @string hit = literal;

            CollectionAssert.AreEqual(expected, miss.ToSpan().ToArray(), $"miss bytes for {Escape(literal)}");
            CollectionAssert.AreEqual(expected, hit.ToSpan().ToArray(), $"hit bytes for {Escape(literal)}");
            Assert.AreEqual(new @string(literal), hit, "equal to the uncached constructor's conversion");
            Assert.AreEqual(new @string(literal).GetHashCode(), hit.GetHashCode(), "hash equal to the uncached conversion");
        }

        // The lone-surrogate rule is the encoder's replacement character, EF BF BD, as before.
        @string lone = "plc-lone-\uD800-high";
        Assert.IsTrue(lone.ToSpan().IndexOf(new byte[] { 0xEF, 0xBF, 0xBD }) >= 0);
        Assert.AreEqual((nint)7, ((@string)"plc-a\0b").Length, "NUL is one byte, inside the string");
    }

    [TestMethod]
    public void ALiteralIsCachedAndEveryEvaluationSharesOneValue()
    {
        @string first = "plc-shared-literal";
        @string second = "plc-shared-literal";

        Assert.IsTrue(StringLiteralCache.Contains("plc-shared-literal"), "a frozen literal is admitted");
        Assert.IsTrue(SameBacking(first, second), "every evaluation of one literal yields one backing array");
        Assert.AreEqual(int.MaxValue, GC.GetGeneration("plc-shared-literal"), "precondition: the literal is frozen");
    }

    [TestMethod]
    public void ARunTimeStringIsNeverCachedEvenWithALiteralsContent()
    {
        @string literal = "plc-runtime-twin";
        string runtime = RuntimeCopy("plc-runtime-twin");
        int before = StringLiteralCache.Count;

        @string a = runtime;
        @string b = runtime;

        Assert.AreNotEqual(int.MaxValue, GC.GetGeneration(runtime), "precondition: a run-time string is not frozen");
        Assert.IsFalse(StringLiteralCache.Contains(runtime), "a run-time string is never admitted");
        Assert.AreEqual(before, StringLiteralCache.Count, "converting a run-time string adds no entry");
        Assert.IsFalse(SameBacking(a, b), "each run-time conversion allocates its own backing, as before");
        Assert.IsFalse(SameBacking(a, literal), "a content-equal run-time string does not hit the literal's entry");
        Assert.AreEqual(literal, a);
        Assert.AreEqual(literal, b);
        Assert.IsTrue(StringLiteralCache.Contains("plc-runtime-twin"), "the literal stays cached");
    }

    [TestMethod]
    public void NullConvertsToTheEmptyStringAndIsNotCached()
    {
        string none = null;
        @string converted = none!;

        Assert.AreEqual((nint)0, converted.Length);
        Assert.AreEqual((@string)"", converted);
        Assert.AreEqual(new @string((string?)null), converted);
    }

    [TestMethod]
    public void TheSharedValueCannotBeMutatedThroughGosCopyingExits()
    {
        @string literal = "plc-immutable";

        slice<byte> asSlice = literal;      // Go []byte(s): a copy
        asSlice[0] = (byte)'X';
        byte[] asArray = literal;           // the byte[] exit: a copy
        asArray[1] = (byte)'Y';
        slice<byte> sub = ((@string)"plc-immutable")[4..];
        sub[0] = (byte)'Z';

        @string again = "plc-immutable";
        Assert.AreEqual("plc-immutable", again.ToString(), "the cached value is unchanged after writes to every exit");
        Assert.IsTrue(SameBacking(literal, again));
        Assert.AreEqual((@string)"plc-immutable"u8, again);
    }

    [TestMethod]
    public void ConcurrentFirstConversionsAgreeOnOneValueWhileTheTableGrows()
    {
        const int threads = 16;
        @string[][] seen = new @string[threads][];
        using Barrier start = new(threads);
        List<Exception> errors = [];

        Thread[] workers = Enumerable.Range(0, threads).Select(t => new Thread(() =>
        {
            try
            {
                @string[] mine = new @string[s_literals.Length];
                start.SignalAndWait();

                // Each thread walks the literals in its own order, many times, racing the inserts and
                // the table growth the 600 entries force.
                for (int round = 0; round < 50; round++)
                {
                    for (int k = 0; k < s_literals.Length; k++)
                    {
                        int i = (k * (2 * t + 1) + round) % s_literals.Length;
                        @string v = s_literals[i];

                        if (mine[i].Length == 0)
                            mine[i] = v;
                        else if (!SameBacking(mine[i], v))
                            throw new InvalidOperationException($"thread {t}: {s_literals[i]} changed backing between evaluations");
                    }
                }

                seen[t] = mine;
            }
            catch (Exception ex)
            {
                lock (errors) errors.Add(ex);
            }
        })).ToArray();

        foreach (Thread w in workers) w.Start();
        foreach (Thread w in workers) w.Join();

        Assert.AreEqual(0, errors.Count, string.Join(Environment.NewLine, errors));

        for (int i = 0; i < s_literals.Length; i++)
        {
            byte[] expected = Encoding.UTF8.GetBytes(s_literals[i]);

            for (int t = 0; t < threads; t++)
            {
                CollectionAssert.AreEqual(expected, seen[t][i].ToSpan().ToArray(), $"bytes of {s_literals[i]} on thread {t}");
                Assert.IsTrue(SameBacking(seen[0][i], seen[t][i]), $"{s_literals[i]}: threads 0 and {t} got different values");
            }

            Assert.IsTrue(StringLiteralCache.Contains(s_literals[i]), $"{s_literals[i]} cached");
        }

        Assert.IsTrue(StringLiteralCache.Count >= s_literals.Length);
    }

    private static readonly Type s_cache = typeof(StringLiteralCache);

    private static object? CacheStatic(string name) =>
        s_cache.GetField(name, BindingFlags.NonPublic | BindingFlags.Static)!.GetValue(null);

    [TestMethod]
    public void TheShiftMatchesThePublishedTableAndAnOlderShiftIndexesItInBounds()
    {
        // Force growth past the initial table, as the concurrent test does.
        foreach (string literal in s_literals)
            _ = (@string)literal;

        Array slots = (Array)CacheStatic("s_slots")!;
        int shift = (int)CacheStatic("s_shift")!;
        int log2 = System.Numerics.BitOperations.Log2((uint)slots.Length);

        Assert.AreEqual(1 << log2, slots.Length, "the table length is a power of two");
        Assert.IsTrue(log2 > 8, "the table grew past its initial 256 slots");
        Assert.AreEqual(64 - log2, shift, "at rest, s_shift is the published table's shift");
        Assert.IsTrue(slots.Length >= 2 * StringLiteralCache.Count, "the table is at most half full");

        // A reader can pair a newer table with an older shift (it acquires s_shift first). Tables only
        // grow, so every older shift indexes the newer table in bounds.
        MethodInfo index = s_cache.GetMethod("Index", BindingFlags.NonPublic | BindingFlags.Static)!;

        foreach (string literal in s_literals)
        {
            for (int older = 64 - 8; older >= shift; older--)
            {
                int i = (int)index.Invoke(null, [literal, older])!;
                Assert.IsTrue(i >= 0 && i < slots.Length, $"{literal}: shift {older} gives index {i} outside {slots.Length} slots");
            }
        }
    }

    [TestMethod]
    public void ALiteralInConstantUseGetsItsPlace()
    {
        // Which literals lie behind another one follows from their addresses, so from the build: a loop over such a literal
        // took up to a quarter more time than the same loop in another build (J446). The cache is a second golib's, whose
        // table no other test has grown.
        FreshCache cache = new();
        object[] before = [.. s_unevenLiterals.Select(literal => cache.Backing(literal))];
        string[] settled = [.. s_unevenLiterals.Where(cache.IsAtItsPlace)];
        string[] displaced = [.. s_unevenLiterals.Except(settled)];
        int slots = cache.Slots.Length, count = cache.Count;

        Assert.IsTrue(displaced.Length > 10, $"{displaced.Length} literals are displaced: the test shows nothing");

        // The table changes for a literal in constant use, not for each one displaced.
        foreach (string literal in displaced)
            cache.Backing(literal);

        Assert.IsTrue(displaced.All(literal => !cache.IsAtItsPlace(literal)), "one use of a displaced literal gave it a place");

        string hot = displaced[0];

        for (int i = 0; i < 20_000; i++)
            Assert.AreSame(before[Array.IndexOf(s_unevenLiterals, hot)], cache.Backing(hot), $"use {i} answers another value");

        Assert.IsTrue(cache.IsAtItsPlace(hot), "a literal used 20,000 times still lies behind another one");
        Assert.AreEqual(slots, cache.Slots.Length, "one literal in constant use grew the table");
        Assert.AreEqual(count, cache.Count, "a new table holds the same literals");
        Assert.AreEqual(1, settled.Count(literal => !cache.IsAtItsPlace(literal)), "how many literals lost their place");

        for (int i = 0; i < s_unevenLiterals.Length; i++)
            Assert.AreSame(before[i], cache.Backing(s_unevenLiterals[i]), $"{s_unevenLiterals[i]} is not found after the exchange");

        // Two in constant use that want one place: the table grows until each has its own, or to its limit.
        string rival = s_unevenLiterals.First(literal => literal != hot && cache.Place(literal) == cache.Place(hot));

        for (int i = 0; i < 20_000; i++)
        {
            cache.Backing(rival);
            cache.Backing(hot);
        }

        Assert.IsTrue(cache.IsAtItsPlace(rival) && cache.IsAtItsPlace(hot) || !StringLiteralCache.MayGrow(cache.Slots.Length, count),
            "of two literals in constant use one has no place, and the table could still grow");
        Assert.IsTrue(cache.Slots.Length > slots, "two literals in constant use had one place, and the table did not grow");

        // It ends: every literal in constant use, one after another, round after round, until a round writes no new table.
        Array? last = null;
        int rounds = 0;

        while (last != cache.Slots && rounds++ < 10)
        {
            last = cache.Slots;

            foreach (string literal in s_unevenLiterals)
            {
                for (int i = 0; i < 4_100; i++)
                    cache.Backing(literal);
            }
        }

        Assert.IsTrue(cache.Slots.Length <= 16 * count, $"{cache.Slots.Length} slots for {count} literals");
        Assert.AreSame(last, cache.Slots, "ten rounds of the same uses, and each wrote another table");

        for (int i = 0; i < s_unevenLiterals.Length; i++)
            Assert.AreSame(before[i], cache.Backing(s_unevenLiterals[i]), $"{s_unevenLiterals[i]} changed its value");
    }

    [TestMethod]
    public void TheTableOfAProgramWithManyLiteralsStaysSmall()
    {
        // 24 bytes a slot: what literals in constant use may make of the table, whatever the program holds.
        foreach (int literals in new[] { 1, 100, 455, 5_000, 40_000, 1_000_000 })
        {
            int slots = 256;

            while (slots < literals * 2)
                slots *= 2;

            int least = slots;

            while (StringLiteralCache.MayGrow(slots, literals))
                slots *= 2;

            Assert.IsTrue(slots == least || slots * 24L <= 4 << 20 && slots <= literals * 16, $"{literals} literals: {slots} slots");
        }
    }

    // golib a second time, in a context of its own: a cache that starts empty.
    private sealed class FreshCache
    {
        private const BindingFlags Hidden = BindingFlags.NonPublic | BindingFlags.Static;

        private readonly Type m_cache = new AssemblyLoadContext("plc-fresh").LoadFromAssemblyPath(typeof(@string).Assembly.Location).GetType(typeof(StringLiteralCache).FullName!)!;
        private readonly MethodInfo m_get, m_index;
        private readonly FieldInfo m_bytes;

        public FreshCache()
        {
            m_get = m_cache.GetMethod("Get")!;
            m_index = m_cache.GetMethod("Index", Hidden)!;
            m_bytes = m_get.ReturnType.GetElementType()!.GetFields(BindingFlags.NonPublic | BindingFlags.Instance).Single(field => field.FieldType == typeof(byte[]));
        }

        public Array Slots => (Array)m_cache.GetField("s_slots", Hidden)!.GetValue(null)!;

        public int Count => (int)m_cache.GetField("s_count", Hidden)!.GetValue(null)!;

        public object Backing(string literal) => m_bytes.GetValue(m_get.Invoke(null, [literal]))!;

        public int Place(string literal) => (int)m_index.Invoke(null, [literal, 64 - System.Numerics.BitOperations.Log2((uint)Slots.Length)])!;

        public bool IsAtItsPlace(string literal)
        {
            object slot = Slots.GetValue(Place(literal))!;

            return ReferenceEquals(slot.GetType().GetField("Key")!.GetValue(slot), literal);
        }
    }

    [TestMethod]
    public void TheGrownTableIsPublishedBeforeItsShiftAndReadAfterIt()
    {
        // The ordering that keeps a hit in bounds without a lock, pinned in the source because a race
        // test cannot make the wrong order fail on demand: the writer publishes s_slots, THEN s_shift;
        // the reader acquires s_shift, THEN reads s_slots.
        string file = Path.GetFullPath(Path.Combine(TestSourceDirectory(), "..", "..", "core", "golib", "StringLiteralCache.cs"));

        if (!File.Exists(file))
            Assert.Inconclusive($"golib source not found at {file}");

        string source = File.ReadAllText(file);

        AssertOrdered(source, "int shift = Volatile.Read(ref s_shift);", "GetArrayDataReference(s_slots)", "the hit path acquires s_shift before it reads s_slots");
        AssertOrdered(source, "Volatile.Write(ref s_slots, grown);", "Volatile.Write(ref s_shift, 64 - log2);", "a grow publishes s_slots before s_shift");
        Assert.AreEqual(1, Count(source, "Volatile.Write(ref s_shift"), "s_shift is written in one place");
        Assert.AreEqual(1, Count(source, "Volatile.Write(ref s_slots, grown)"), "a larger table is published in one place");
        Assert.AreEqual(1, Count(source, "Slot[] swapped = (Slot[])slots.Clone();"), "the other table that is published has as many slots");
        Assert.AreEqual(2, Count(source, "Volatile.Write(ref s_slots"), "s_slots is written in two places");

        static void AssertOrdered(string text, string first, string second, string why)
        {
            int a = text.IndexOf(first, StringComparison.Ordinal), b = text.IndexOf(second, StringComparison.Ordinal);
            Assert.IsTrue(a >= 0, $"not found: {first}");
            Assert.IsTrue(b >= 0, $"not found: {second}");
            Assert.IsTrue(a < b, why);
        }

        static int Count(string text, string what) => (text.Length - text.Replace(what, "").Length) / what.Length;
    }

    private static string TestSourceDirectory([CallerFilePath] string thisFile = "") => Path.GetDirectoryName(thisFile)!;

    [TestMethod]
    public void AnUncachedConversionIsCopiedOutAndALargeOneSkipsTheThreadSlot()
    {
        // Every conversion returns a ref the operator copies from at once; an uncached one lands in a
        // per-thread slot first, so two in a row must not alias.
        @string a = RuntimeCopy("plc-uncached-a");
        @string b = RuntimeCopy("plc-uncached-b");

        Assert.AreEqual("plc-uncached-a", a.ToString(), "the first conversion survives the second");
        Assert.AreEqual("plc-uncached-b", b.ToString());
        Assert.IsFalse(SameBacking(a, b));

        // At the limit the conversion uses the slot; one byte over, it gets a box of its own and the
        // slot keeps what it held, so the slot never keeps a large backing alive.
        @string atLimit = new string('x', StringLiteralCache.UncachedSlotLimit);
        Assert.IsTrue(SameBacking(atLimit, (@string)CacheStatic("t_uncached")!), "a conversion at the limit lands in the slot");

        @string overLimit = new string('y', StringLiteralCache.UncachedSlotLimit + 1);
        Assert.IsTrue(SameBacking(atLimit, (@string)CacheStatic("t_uncached")!), "a conversion over the limit leaves the slot alone");
        Assert.AreEqual(new string('y', StringLiteralCache.UncachedSlotLimit + 1), overLimit.ToString());
        Assert.AreEqual(new string('x', StringLiteralCache.UncachedSlotLimit), atLimit.ToString());

        // A hit returns a ref into the table and never touches the slot.
        @string first = "plc-uncached-literal";
        @string second = "plc-uncached-literal";
        Assert.IsTrue(SameBacking(first, second));
        Assert.IsTrue(SameBacking(atLimit, (@string)CacheStatic("t_uncached")!), "a literal conversion leaves the slot alone");
    }

    [TestMethod]
    public void AHitChargesNothingAndARunTimeMissChargesOneAllocation()
    {
        AllocationCounter.Enable();
        @string warm = "plc-alloc-literal";
        string runtime = RuntimeCopy("plc-alloc-literal");

        long c0 = AllocationCounter.CurrentThreadCount;
        @string hit = "plc-alloc-literal";
        long c1 = AllocationCounter.CurrentThreadCount;
        @string miss = runtime;
        long c2 = AllocationCounter.CurrentThreadCount;

        Assert.AreEqual(0L, c1 - c0, "a cache hit allocates nothing (Go: a literal is RODATA)");
        Assert.AreEqual(1L, c2 - c1, "a run-time conversion charges its UTF-8 backing, as before");

        long b0 = GC.GetAllocatedBytesForCurrentThread();
        for (int i = 0; i < 1000; i++) hit = "plc-alloc-literal";
        long b1 = GC.GetAllocatedBytesForCurrentThread();

        Assert.AreEqual(0L, b1 - b0, "1,000 hits allocate 0 bytes");
        GC.KeepAlive(warm);
        GC.KeepAlive(miss);
    }

    [TestMethod]
    public void ACollectibleModulesLiteralIsNotAdmittedAndTheModuleUnloads()
    {
        WeakReference alc = ConvertInCollectibleContext(out bool frozen, out bool cached, out string bytes, out bool sharedIsGlobal);

        Assert.IsFalse(frozen, "precondition: a collectible module's literal is not frozen");
        Assert.IsFalse(cached, "a collectible module's literal is never admitted (it would pin the module)");
        Assert.AreEqual(string.Concat("plc-alc-", "only-text".AsSpan()), bytes, "the module's literal converted with its own bytes");

        // The runtime's global intern table resolves a collectible module's literal to the instance a
        // NON-collectible module already interned: that one is frozen and owned by the default
        // context, so admitting it pins nothing of the collectible module (measured, this host).
        Assert.IsTrue(sharedIsGlobal, "a literal the default context also holds resolves to its frozen instance");

        for (int i = 0; alc.IsAlive && i < 20; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }

        Assert.IsFalse(alc.IsAlive, "the collectible context unloaded: the cache holds nothing of it");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference ConvertInCollectibleContext(out bool frozen, out bool cached, out string text, out bool sharedIsGlobal)
    {
        const string source = """
            public static class PlcCollectible
            {
                public static string Raw() => "plc-alc-only-text";
                public static go.@string Converted() => "plc-alc-only-text";
                public static string Shared() => "plc-shared-literal";
            }
            """;

        string runtimeDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;
        MetadataReference[] references =
        [
            MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
            MetadataReference.CreateFromFile(Path.Combine(runtimeDir, "System.Runtime.dll")),
            MetadataReference.CreateFromFile(typeof(@string).Assembly.Location),
        ];

        CSharpCompilation compilation = CSharpCompilation.Create("PlcCollectible",
            [CSharpSyntaxTree.ParseText(source)], references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        using MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = compilation.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join(Environment.NewLine, emitted.Diagnostics));

        // golib resolves from the default context (Load returns null), so the module converts through
        // the SAME cache the rest of the process uses.
        AssemblyLoadContext context = new("plc-collectible", isCollectible: true);
        image.Position = 0;
        Type type = context.LoadFromStream(image).GetType("PlcCollectible")!;

        string raw = (string)type.GetMethod("Raw")!.Invoke(null, null)!;
        @string converted = (@string)type.GetMethod("Converted")!.Invoke(null, null)!;
        @string again = (@string)type.GetMethod("Converted")!.Invoke(null, null)!;

        frozen = GC.GetGeneration(raw) == int.MaxValue;
        cached = StringLiteralCache.Contains(raw);
        string shared = (string)type.GetMethod("Shared")!.Invoke(null, null)!;
        sharedIsGlobal = ReferenceEquals(shared, "plc-shared-literal") && GC.GetGeneration(shared) == int.MaxValue;
        text = converted.ToString();
        Assert.AreEqual(converted, again);

        context.Unload();
        return new WeakReference(context);
    }

    private static string Escape(string s) =>
        string.Concat(s.Select(c => c < 0x20 || c > 0x7E ? $"\\u{(int)c:X4}" : c.ToString()));
}
