using System;
using System.Linq;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

// reflect.StringHeader's shape: a header whose Data is a NUMBER (uintptr), not an unsafe.Pointer. ccgo, which
// modernc.org/sqlite and modernc.org/libc are generated with, takes the base of a package's C string literals once as
// `__ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data` and reads every literal at `__ccgo_ts + N` for
// the program's life (docs/phase4/DESIGN-sqlite-ccgo-ts.md, sections 10 and 11).
//
// The number is the address of the string's own bytes, which unsafe.StringData names too. (L) a header over PACKAGE-LEVEL
// storage holds them still for as long as the program runs; (H) every other header through the element box's pin-only hold, as
// &b[0] does.
[TestClass]
public unsafe class StringHeaderNumberTests
{
    // reflect.StringHeader: Data uintptr; Len int.
    private struct NumberStringHeader
    {
        public uintptr Data;
        public nint Len;
    }

    private static nuint DataOf(ж<@string> source) => (nuint)source.Reinterpret<@string, NumberStringHeader>().Value.Data;

    private static string CString(nuint at)
    {
        int n = 0;

        while (((byte*)at)[n] != 0)
            n++;

        return System.Text.Encoding.ASCII.GetString((byte*)at, n);
    }

    private static string Bytes(nuint at, int length) => System.Text.Encoding.ASCII.GetString((byte*)at, length);

    private static void Churn()
    {
        for (int round = 0; round < 3; round++)
        {
            for (int i = 0; i < 4000; i++)
                _ = new byte[128];

            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    // W1: ccgo's shape. A package-level literal's NUL-terminated strings read at Data + 0, + 6 and + 12.
    [TestMethod]
    public void W1_APackageLevelLiteralsDataReadsItsCStringsAtEveryOffset()
    {
        ж<@string> Ꮡts1 = new StaticBox<@string>("hello\x00world\x00%s=%d\x00");
        nuint ts = DataOf(Ꮡts1);

        Assert.AreEqual("hello", CString(ts + 0));
        Assert.AreEqual("world", CString(ts + 6));
        Assert.AreEqual("%s=%d", CString(ts + 12));
    }

    // W1b: the vfs pair. A second package-level literal has its own stable number and its own bytes.
    [TestMethod]
    public void W1b_ASecondPackageLevelLiteralHasItsOwnNumberAndBytes()
    {
        ж<@string> Ꮡccgo = new StaticBox<@string>("w1b-a\x00");
        ж<@string> Ꮡvfs = new StaticBox<@string>("w1b-b\x00");
        nuint a = DataOf(Ꮡccgo), b = DataOf(Ꮡvfs);

        Assert.AreNotEqual(a, b, "two literals, two numbers");
        Assert.AreEqual("w1b-a", CString(a));
        Assert.AreEqual("w1b-b", CString(b));
        Assert.AreEqual(a, DataOf(Ꮡccgo), "a second read of the same variable reads the same number");
    }

    // W1c: the gethostname shape through (H): a header over a LOCAL holding a heap string reads the string's live bytes.
    [TestMethod]
    public void W1c_AHeaderOverAHeapStringReadsItsBytes()
    {
        @string host = new(System.Text.Encoding.ASCII.GetBytes("gethostname"));
        ref @string s = ref heap(host, out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();

        Assert.AreEqual(11, (int)sh.Value.Len);
        Assert.AreEqual("gethostname", Bytes((nuint)sh.Value.Data, 11));
        GC.KeepAlive(sh);
    }

    // W2: stability. A second read, a second package-level variable over the same backing, and a substring.
    [TestMethod]
    public void W2_ThePackageLevelNumberIsStableAcrossReadsVariablesAndSubstrings()
    {
        @string literal = "w2-stable\x00";
        ж<@string> Ꮡfirst = new StaticBox<@string>(literal);
        ж<@string> Ꮡsecond = new StaticBox<@string>(literal);
        ж<@string> Ꮡsub = new StaticBox<@string>(literal[3..]);
        nuint base_ = DataOf(Ꮡfirst);

        Assert.AreEqual(base_, DataOf(Ꮡfirst), "the same number on a second read");
        Assert.AreEqual(base_, DataOf(Ꮡsecond), "a second variable sharing the backing reads the same number");
        Assert.AreEqual(base_ + 3, DataOf(Ꮡsub), "a substring reads base + offset");
        Assert.AreEqual("stable", CString(DataOf(Ꮡsub)));
    }

    // W3: a package-level string's bytes survive forced compacting collections with finalizers.
    [TestMethod]
    public void W3_APackageLevelCopySurvivesForcedCollections()
    {
        ж<@string> Ꮡlit = new StaticBox<@string>("w3-survives\x00");
        nuint at = DataOf(Ꮡlit);

        Churn();

        Assert.AreEqual("w3-survives", CString(at));
    }

    // W4: one string has one number, whichever header is read first and wherever the string is kept, and it is StringData's.
    [TestMethod]
    [DataRow(false)]
    [DataRow(true)]
    public void W4_EveryHeaderOverOneStringReadsStringDatasNumber(bool packageFirst)
    {
        @string literal = "w4-order\x00";
        ref @string local = ref heap(literal, out ж<@string> Ꮡlocal);
        ж<@string> Ꮡpkg = new StaticBox<@string>(literal);

        nuint first = DataOf(packageFirst ? Ꮡpkg : Ꮡlocal), second = DataOf(packageFirst ? Ꮡlocal : Ꮡpkg);
        Assert.AreEqual(first, second);
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(literal), first);
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(literal[3..]), first + 3);

        Churn();
        Assert.AreEqual(first, DataOf(Ꮡpkg));
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(literal), first);
        Assert.AreEqual("w4-order", CString(first));
        GC.KeepAlive(Ꮡlocal);
    }

    private struct named
    {
        public @string name;

        internal static ref @string Ꮡname(ref named instance) => ref instance.name;
    }

    private static @string HeapString(string text) => new(System.Text.Encoding.ASCII.GetBytes(text));

    // W4b: a string made at run time, a field of a package variable and an element of an array in one. Each number is right for
    // as long as the program runs.
    [TestMethod]
    public void W4b_APackageVariablesStringOfAnyMakingAndPlaceReadsStringDatasNumber()
    {
        ж<@string> Ꮡmade = new StaticBox<@string>(HeapString("w4b-made\0"));
        ж<named> Ꮡone = new StaticBox<named>(new named { name = HeapString("w4b-field\0") });
        ж<array<@string>> Ꮡlist = new StaticBox<array<@string>>(new array<@string>(new[] { HeapString("w4b-zero\0"), HeapString("w4b-one\0") }));
        (nuint made, nuint field, nuint element) = (DataOf(Ꮡmade), DataOf(Ꮡone.of(named.Ꮡname)), DataOf(Ꮡlist.at<@string>(1)));

        Churn();
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(Ꮡmade.Value), made);
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(Ꮡone.Value.name), field);
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(Ꮡlist.Value[1]), element);
        Assert.AreEqual("w4b-made w4b-field w4b-one", $"{CString(made)} {CString(field)} {CString(element)}");
        Assert.IsTrue(((ж<byte>)(uintptr)(made + 4)) == @unsafe.StringData(Ꮡmade.Value[4..]));
    }

    // W4c: the string of any other struct's field is not kept by a header read over it, once the goroutine's last four numbers
    // are others (HeaderNumberHold).
    [TestMethod]
    public void W4c_AStringInAStructOnTheHeapIsNotKept()
    {
        WeakReference bytes = ReadField();

        for (int i = 0; i < 4; i++)
            ReadField();

        Churn();
        Assert.IsFalse(bytes.IsAlive);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static WeakReference ReadField()
    {
        ж<named> Ꮡs = Ꮡ(new named { name = HeapString("w4c-field") });
        Assert.AreEqual((nuint)(uintptr)@unsafe.StringData(Ꮡs.Value.name), DataOf(Ꮡs.of(named.Ꮡname)));
        return new WeakReference(Ꮡs.Value.name.UnsafeBackingWindow().m_array);
    }

    // W5 (F4): an empty string reads Data 0, Len 0; under (L) a zero-length window of a non-empty backing reads
    // base + offset.
    [TestMethod]
    public void W5_AnEmptyStringReadsZeroAndAnLEndWindowReadsBasePlusOffset()
    {
        ж<@string> Ꮡempty = new StaticBox<@string>(default(@string));
        Assert.AreEqual((nuint)0, DataOf(Ꮡempty));
        Assert.AreEqual(0, (int)Ꮡempty.Reinterpret<@string, NumberStringHeader>().Value.Len);

        @string literal = "w5-end";
        ж<@string> Ꮡwhole = new StaticBox<@string>(literal);
        ж<@string> Ꮡend = new StaticBox<@string>(literal[6..]);
        Assert.AreEqual(DataOf(Ꮡwhole) + 6, DataOf(Ꮡend), "(L): a zero-length window at the end reads base + offset");
    }

    // W5b (P3's item 3): under (H) a zero-length window at the END of a non-empty backing has no element to box, and
    // reads 0, as an empty string does. Disclosed: Go keeps base + offset.
    [TestMethod]
    public void W5b_AnHEndWindowReadsZero()
    {
        @string full = new(System.Text.Encoding.ASCII.GetBytes("w5b"));
        ref @string end = ref heap(full[3..], out ж<@string> Ꮡend);

        Assert.AreEqual((nuint)0, DataOf(Ꮡend));
    }

    // W7: the cgo door crosses (L)'s number (held for good, as Go's rodata is not a Go pointer to cgoIsGoPointer) and
    // refuses (H)'s (Go heap memory, as &b[0] is refused under 3.1). (H)'s EXACT number is refused by the pin registry,
    // and an INTERIOR one (h + 2) by the pin-extent index: the element box's pin covers the whole backing.
    [TestMethod]
    public void W7_TheDoorCrossesLAndRefusesH()
    {
        ж<@string> Ꮡlit = new StaticBox<@string>("w7-door\x00");
        nuint l = DataOf(Ꮡlit);
        GoCgoArgs.VoidPointer(new @unsafe.Pointer((uintptr)l), "f");
        GoCgoArgs.VoidPointer(new @unsafe.Pointer((uintptr)(l + 2)), "f");
        Assert.AreEqual(l, (nuint)(uintptr)@unsafe.StringData(Ꮡlit.Value));
        GoCgoArgs.VoidPointer(new @unsafe.Pointer((uintptr)l), "f");

        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes("w7-heap")), out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();
        nuint h = (nuint)sh.Value.Data;

        Assert.ThrowsException<PanicException>(() => GoCgoArgs.VoidPointer(new @unsafe.Pointer((uintptr)h), "f"), "(H)'s exact number");
        Assert.ThrowsException<PanicException>(() => GoCgoArgs.VoidPointer(new @unsafe.Pointer((uintptr)(h + 2)), "f"), "(H)'s interior number, h + 2");
        GC.KeepAlive(sh);
    }

    // W8 (D5): a header store with a native Data rebuilds the string, as a copy.
    [TestMethod]
    public void W8_AHeaderStoreWithANativeDataRebuildsTheStringAsACopy()
    {
        byte* block = (byte*)NativeMemory.Alloc(3);

        try
        {
            block[0] = (byte)'a';
            block[1] = (byte)'b';
            block[2] = (byte)'c';

            ref @string alias = ref heap(default(@string), out ж<@string> Ꮡalias);
            ж<NumberStringHeader> hdr = Ꮡalias.Reinterpret<@string, NumberStringHeader>();

            hdr.Value.Data = (uintptr)(nuint)block;
            hdr.OnHeaderStore();
            hdr.Value.Len = 3;
            hdr.OnHeaderStore();

            block[0] = (byte)'X';
            Assert.IsTrue(alias == "abc", "the string is a copy of the native bytes at the commit");
        }
        finally
        {
            NativeMemory.Free(block);
        }
    }

    // W12 (P3's F1): a string over a REUSED buffer reads the NEW bytes, behind a package-level variable too.
    [TestMethod]
    public void W12_AReusedBufferReadsNewBytes()
    {
        byte[] buffer = System.Text.Encoding.ASCII.GetBytes("old!");

        ref @string local = ref heap(@string.AliasOf(new slice<byte>(buffer)), out ж<@string> Ꮡlocal);
        nuint h = DataOf(Ꮡlocal);
        Assert.AreEqual("old!", Bytes(h, 4));

        ж<@string> Ꮡpkg = new StaticBox<@string>(@string.AliasOf(new slice<byte>(buffer)));
        Assert.AreEqual("old!", Bytes(DataOf(Ꮡpkg), 4));

        buffer[0] = (byte)'n';
        buffer[1] = (byte)'e';
        buffer[2] = (byte)'w';

        Assert.AreEqual("new!", Bytes(h, 4));
        Assert.AreEqual(h, DataOf(Ꮡpkg));
        GC.KeepAlive(Ꮡlocal);
    }

    // reflect.SliceHeader: Data uintptr; Len, Cap int.
    private struct NumberSliceHeader
    {
        public uintptr Data;
        public nint Len;
        public nint Cap;
    }

    private static void ReadHeapStrings(int count)
    {
        for (int i = 0; i < count; i++)
        {
            ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes($"heap-{i}")), out ж<@string> Ꮡs);
            _ = DataOf(Ꮡs);
        }
    }

    // What a round adds to the heap for good, of the sizes read before the first round and after each of five. Sizes two
    // rounds apart are compared, and the second smallest of those four growths is halved. A heap that goes between two
    // levels, in any order, can rise over at most two of the four; one that rises once does so over at most two as well.
    // What stays in every round is in all four.
    private static long GrowthOfARound(long[] heap)
    {
        long[] overTwo = new long[heap.Length - 2];

        for (int i = 0; i < overTwo.Length; i++)
            overTwo[i] = heap[i + 2] - heap[i];

        Array.Sort(overTwo);
        return overTwo[1] / 2;
    }

    [TestMethod]
    public void TheGrowthOfARoundIsWhatStaysInEveryRound()
    {
        const long level = 75_000_000, swing = 18_100_000, leak = 4_000_000;

        // Every order of two levels, the one that osx-arm64 read and its opposite among them.
        for (int order = 0; order < 64; order++)
        {
            long[] heap = Enumerable.Range(0, 6).Select(i => level + (order >> i & 1) * swing).ToArray();
            Assert.IsTrue(GrowthOfARound(heap) <= 0, $"a heap between two levels keeps nothing: {string.Join(", ", heap)}");
        }

        for (int first = 1; first < 6; first++)
            Assert.AreEqual(0, GrowthOfARound(Enumerable.Range(0, 6).Select(i => i < first ? level : level + swing).ToArray()), $"one rise, in round {first}");

        Assert.AreEqual(leak, GrowthOfARound(Enumerable.Range(0, 6).Select(i => level + i * leak).ToArray()), "what stays in every round");
        Assert.AreEqual(leak, GrowthOfARound(Enumerable.Range(0, 6).Select(i => level + i * leak + i % 2 * swing).ToArray()), "what stays in every round, beside a swing");
    }

    // W9: churn. 100,000 distinct heap strings read through (H) are not kept.
    //
    // What stays is read over five such rounds (GrowthOfARound). The number registry drops a collected string's entry at
    // the first registration after a collection, so where the first generation is large enough for no collection to run in
    // the loop, a round's 100,000 entries wait for the next round: the heap ends the first one about 9 MB higher, and the
    // others where they began. On osx-arm64 the heap has gone between two levels 18 MB apart, one round down and the next
    // one up. A string, a box or an entry that stays for good adds to every round.
    [TestMethod]
    public void W9_HeapChurnIsNotKept()
    {
        const int strings = 100_000;
        long[] heap = new long[6];
        int[] collections = new int[heap.Length - 1];
        Churn();
        heap[0] = GC.GetTotalMemory(forceFullCollection: true);

        for (int round = 0; round < collections.Length; round++)
        {
            int before = GC.CollectionCount(0);
            ReadHeapStrings(strings);
            collections[round] = GC.CollectionCount(0) - before;
            Churn();
            heap[round + 1] = GC.GetTotalMemory(forceFullCollection: true);
        }

        string rounds = $"{string.Join(", ", collections.Select((_, round) => heap[round + 1] - heap[round]))} bytes in the rounds of {strings} strings, with {string.Join(", ", collections)} collections while they were read";
        Console.WriteLine($"READING string header churn: the heap grew by {rounds}");
        Assert.IsTrue(GrowthOfARound(heap) < strings * 10L, $"nothing of a heap string stays once it is dropped; the heap grew by {rounds}");
    }

    // W10: the first read, raced by 4 threads on each of 2,000 fresh package-level strings: every thread reads the same
    // number for a string, and it stays right.
    [TestMethod]
    public void W10_RacedFirstReadsAgreeOnOneNumber()
    {
        const int strings = 2_000, threads = 4;
        var boxes = new ж<@string>[strings];
        nuint[,] got = new nuint[strings, threads];
        int[] arrived = new int[strings];

        for (int i = 0; i < strings; i++)
            boxes[i] = new StaticBox<@string>(new @string(System.Text.Encoding.ASCII.GetBytes($"w10-{i}")));

        var workers = new System.Threading.Thread[threads];

        for (int t = 0; t < threads; t++)
        {
            int me = t;
            workers[t] = new System.Threading.Thread(() =>
            {
                for (int i = 0; i < strings; i++)
                {
                    System.Threading.Interlocked.Increment(ref arrived[i]);
                    System.Threading.SpinWait spin = default;

                    while (System.Threading.Volatile.Read(ref arrived[i]) < threads)
                        spin.SpinOnce(-1);

                    got[i, me] = DataOf(boxes[i]);
                }
            });
            workers[t].Start();
        }

        foreach (System.Threading.Thread worker in workers)
            worker.Join();

        Churn();

        for (int i = 0; i < strings; i++)
        {
            for (int t = 1; t < threads; t++)
                Assert.AreEqual(got[i, 0], got[i, t], $"string {i}: two threads read different numbers");

            Assert.AreEqual($"w10-{i}", Bytes(got[i, 0], $"w10-{i}".Length));
        }
    }

    // W13's precursor and W15 (QW-8, P3's item 1): the pointer FromHeaderData answers CARRIES the element box, so a
    // pointee box derived from it alone, the LAST link, keeps the bytes across forced compacting collections with
    // finalizers, with the string, the header and the pointer all dropped. W13 proper (below) is the same chain through
    // the view door the converter emits for (*RawMem)(p)[:n:n].
    [TestMethod]
    public void W13a_AStringHeadersCarriedPointerKeepsTheBytesThroughTheLastLink()
    {
        ж<byte> last = LastLinkOfString();
        Churn();

        Assert.AreEqual((byte)'c', last.Value, "the bytes the header named are still read through the last link");
    }

    [TestMethod]
    public void W15_ASliceHeadersCarriedPointerKeepsTheBytesThroughTheLastLink()
    {
        ж<byte> last = LastLinkOfSlice();
        Churn();

        Assert.AreEqual((byte)'s', last.Value, "the slice's bytes are still read through the last link");
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static ж<byte> LastLinkOfString()
    {
        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes("carried")), out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();
        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(sh);

        Assert.IsNotNull(p.RetainedSource, "a header box's Data pointer carries its element box");
        return @unsafe.Pointer.To<byte>(p);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static ж<byte> LastLinkOfSlice()
    {
        ref slice<byte> b = ref heap(new slice<byte>(System.Text.Encoding.ASCII.GetBytes("slice")), out ж<slice<byte>> Ꮡb);
        ж<NumberSliceHeader> h = Ꮡb.Reinterpret<slice<byte>, NumberSliceHeader>();
        Assert.AreEqual(5, (int)h.Value.Len);
        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(h);

        Assert.IsNotNull(p.RetainedSource, "a slice header box's Data pointer carries its element box");
        return @unsafe.Pointer.To<byte>(p);
    }

    // W13 (R-b), on the view door: Xgethostname's chain as the converter emits it, `copy(dst,
    // (*RawMem)(unsafe.Pointer(sh.Data))[:n:n])` = copy(dst, View<byte>(FromHeaderData(sh), 0, n, n, N)). Only the LAST
    // link, the slice, is held across forced compacting collections with finalizers; the string, the header and the
    // pointer are dropped. The carried pointer names the element box itself, so the door takes V1: a managed window on
    // the string's own backing, with no raw span to go stale. After the copy, once the chain is collected, the element
    // box's pin has left the pin-extent index.
    [TestMethod]
    public void W13_TheHostnameChainThroughTheViewDoorReadsTheBytesHoldingOnlyTheSlice()
    {
        (slice<byte> view, nuint h, nint n) = HostnameView("w13-hostname");
        Churn();

        Assert.IsFalse(view.IsNativeBacked, "V1: a managed window on the string's backing, no raw span");

        slice<byte> name = new(n);
        Assert.AreEqual(n, copy(name, view));
        Assert.AreEqual("w13-hostname", System.Text.Encoding.ASCII.GetString(name.ToSpan()));

        Churn();
        Assert.AreEqual(0, PinExtents.EntriesOver(h, h + (nuint)n), "after the copy and a collection, the element box's pin has left the index");
    }

    // W13b: what the carry buys at the view door. W13 does not need it: while the header box lives, the bare number
    // resolves through the pin registry to the same element box, and the door takes V1 either way. Here only the
    // POINTER outlives the chain (the string and the header are dropped, then compacting collections with finalizers),
    // and the view is cut afterwards: the carried element box is all that keeps the number resolvable, so the door still
    // takes V1 over the string's own bytes. A bare number would resolve to nothing and be cut as a raw native window.
    [TestMethod]
    public void W13b_TheCarriedPointerAloneStillCutsAManagedWindowAfterTheHeaderIsGone()
    {
        @unsafe.Pointer p = CarriedPointerOnly("w13b-carried", out nint n);
        Churn();

        slice<byte> view = @unsafe.Pointer.View<byte>(p, 0, n, n, 1L << 20);

        Assert.IsFalse(view.IsNativeBacked, "V1: the carried element box keeps the number resolvable, so no raw span is cut");

        slice<byte> name = new(n);
        Assert.AreEqual(n, copy(name, view));
        Assert.AreEqual("w13b-carried", System.Text.Encoding.ASCII.GetString(name.ToSpan()));
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static @unsafe.Pointer CarriedPointerOnly(string text, out nint n)
    {
        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes(text)), out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();
        n = sh.Value.Len;

        return @unsafe.Pointer.FromHeaderData(sh);
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (slice<byte> view, nuint h, nint n) HostnameView(string text)
    {
        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes(text)), out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();
        nint n = sh.Value.Len;
        nuint h = (nuint)sh.Value.Data;

        // The one live entry is the ELEMENT BOX's pin-only hold, taken when (H) minted h at the Data read above and kept
        // by the header box; FromHeaderData below carries that same box. The slice the view door returns pins nothing.
        Assert.AreEqual(1, PinExtents.EntriesOver(h, h + (nuint)n), "while the chain lives, the element box's pin is one index entry over the backing");

        slice<byte> view = @unsafe.Pointer.View<byte>(@unsafe.Pointer.FromHeaderData(sh), 0, n, n, 1L << 20);

        return (view, h, n);
    }

    // W13c: HostnameView's count, where a page boundary falls inside the backing. The index gives a pin one node per 4 KiB
    // page its bytes cover; a count of nodes read one pin as two whenever the allocator put the backing across a page
    // (the flake first seen at GoCgoArgsTests.NamedArrayPin.cs). A 4000-byte backing crosses a page almost every time, so
    // the arm reads the crossing on every run, and the element box's pin-only hold is still ONE entry over it.
    [TestMethod]
    public void W13c_AnElementBoxPinOverABackingThatCrossesAPageIsOneIndexEntry()
    {
        Assert.IsNotNull(PinExtents.Current, "GolibTests is a cgo process: the index is on");

        // Each header box keeps its element box's pin, so a tried backing is not reused by the next.
        System.Collections.Generic.List<ж<NumberStringHeader>> kept = new();

        for (int i = 0; i < 1000; i++)
        {
            (ж<NumberStringHeader> sh, nuint h, nint n) = HeaderOverNewBacking(new string('x', 4000));
            kept.Add(sh);

            if (h >> 12 == (h + (nuint)n - 1) >> 12)
                continue;

            Assert.AreEqual(1, PinExtents.EntriesOver(h, h + (nuint)n), "the element box's pin over a backing that crosses a page is one index entry");
            GC.KeepAlive(kept);
            return;
        }

        Assert.Fail("the premise: a 4000-byte string backing whose bytes cross a 4 KiB page");
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static (ж<NumberStringHeader> sh, nuint h, nint n) HeaderOverNewBacking(string text)
    {
        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes(text)), out ж<@string> Ꮡs);
        ж<NumberStringHeader> sh = Ꮡs.Reinterpret<@string, NumberStringHeader>();

        return (sh, (nuint)sh.Value.Data, sh.Value.Len);
    }

    // W16 (P3's item 2): a header built field by field is a PLAIN struct box; FromHeaderData answers exactly today's
    // number pointer for it: the same number, carrying nothing.
    [TestMethod]
    public void W16_APlainStructHeaderKeepsTodaysNumberPointer()
    {
        ref NumberStringHeader plain = ref heap(new NumberStringHeader { Data = (uintptr)(nuint)0x1234, Len = 1 }, out ж<NumberStringHeader> Ꮡplain);
        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(Ꮡplain);
        @unsafe.Pointer today = (uintptr)(nuint)0x1234;

        Assert.AreEqual((nuint)(uintptr)today, (nuint)(uintptr)p, "the same number as today's (@unsafe.Pointer)p.Data");
        Assert.IsNull(p.RetainedSource, "a plain struct's Data carries nothing, as today");

        ref NumberStringHeader zero = ref heap(default(NumberStringHeader), out ж<NumberStringHeader> Ꮡzero);
        Assert.IsTrue(@unsafe.Pointer.FromHeaderData(Ꮡzero).IsNull, "a zero Data is the nil pointer, as today");
    }

    // ---- P3's code read of fe14d5faf8: arms a (store orders), fix 2 and nit 5. Read red at fe14d5faf8 first. ----

    private static ж<NumberStringHeader> HeapHeader(string text, out ж<@string> source)
    {
        ref @string s = ref heap(new @string(System.Text.Encoding.ASCII.GetBytes(text)), out source);
        return source.Reinterpret<@string, NumberStringHeader>();
    }

    // A read through unsafe.Pointer(h.Data) after compacting collections with finalizers: the bytes the header names now.
    private static string ReadThroughData<THeader>(ж<THeader> header, int length)
    {
        Churn();
        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(header);
        string read = Bytes((nuint)(uintptr)p, length);
        GC.KeepAlive(p);
        return read;
    }

    // a1: Data THEN Len, the re-slice idiom `h.Data += 2; h.Len -= 2`: the Data store alone names a window past the
    // backing (held), the Len store commits the string over the SAME backing from byte 2.
    [TestMethod]
    public void A1_DataThenLenReSlicesOverTheSameBacking()
    {
        ж<NumberStringHeader> h = HeapHeader("abcdef", out ж<@string> Ꮡs);
        nuint d = (nuint)h.Value.Data;

        h.Value.Data = (uintptr)(d + 2);
        h.OnHeaderStore();
        h.Value.Len -= 2;
        h.OnHeaderStore();

        Assert.IsTrue(Ꮡs.Value == "cdef", $"the re-slice is the backing's bytes from 2, got {Ꮡs.Value}");
        Assert.AreEqual("cdef", ReadThroughData(h, 4), "unsafe.Pointer(h.Data) reads the window after a collection");
    }

    // ---- DETERMINISM (COORD's ask on A2 and Fix2): a held backing must not move, and the run must be able to show a move.

    // A young (gen0), unpinned backing behind a filler that dies first, so a compacting collection has room to slide it.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static byte[] YoungBacking(string text)
    {
        byte[] filler = new byte[16 * 1024];
        filler[0] = 1;
        return System.Text.Encoding.ASCII.GetBytes(text);
    }

    // The array's data address now, read under a `fixed` that ends at once.
    private static nuint AddressOf(byte[] array)
    {
        fixed (byte* data = array)
            return (nuint)data;
    }

    // Collect, run finalizers (a dead element box's pin is released by its finalizer), then compact, three times.
    private static void CompactingChurn()
    {
        for (int round = 0; round < 3; round++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();

            for (int i = 0; i < 4000; i++)
                _ = new byte[64];

            GC.Collect(0, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    private static ж<NumberStringHeader> HeaderOver(byte[] bytes, out ж<@string> source)
    {
        ref @string s = ref heap(new @string(bytes), out source);
        return source.Reinterpret<@string, NumberStringHeader>();
    }

    // The arm's verdict on the move: Inconclusive BY NAME when the unpinned twin did not move (this run could not have
    // shown one); otherwise the held backing must not have moved.
    private static void AssertHeldWhileTwinMoved(byte[] held, nuint heldBefore, byte[] twin, nuint twinBefore)
    {
        if (AddressOf(twin) == twinBefore)
            Assert.Inconclusive("the unpinned twin did not move in this run, so the arm could not have shown a move");

        Assert.AreEqual(heldBefore, AddressOf(held), "the backing under the header's word MOVED: nothing held it still");
    }

    // a2: Len THEN Data, deterministic. The backing under the stored word is held still by the header (fix 1 keeps the
    // minted box), and the bytes read through unsafe.Pointer(h.Data) are the window's, while an unpinned twin moved.
    [TestMethod]
    public void A2_LenThenDataReSlicesOverTheSameBacking()
    {
        byte[] bytes = YoungBacking("abcdef"), twin = YoungBacking("ABCDEF");
        ж<NumberStringHeader> h = HeaderOver(bytes, out ж<@string> Ꮡs);
        nuint d = (nuint)h.Value.Data;

        h.Value.Len = 4;
        h.OnHeaderStore();
        h.Value.Data = (uintptr)(d + 2);
        h.OnHeaderStore();
        Assert.IsTrue(Ꮡs.Value == "cdef", $"got {Ꮡs.Value}");

        nuint before = AddressOf(bytes), twinBefore = AddressOf(twin);
        CompactingChurn();
        AssertHeldWhileTwinMoved(bytes, before, twin, twinBefore);

        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(h);
        Assert.AreEqual("cdef", Bytes((nuint)(uintptr)p, 4));
        GC.KeepAlive(p);
        GC.KeepAlive(twin);
    }

    // a2's earlier, non-deterministic form, kept as a plain control.
    [TestMethod]
    public void A2b_LenThenDataControl()
    {
        ж<NumberStringHeader> h = HeapHeader("abcdef", out ж<@string> Ꮡs);
        nuint d = (nuint)h.Value.Data;

        h.Value.Len = 4;
        h.OnHeaderStore();
        Assert.IsTrue(Ꮡs.Value == "abcd");

        h.Value.Data = (uintptr)(d + 2);
        h.OnHeaderStore();

        Assert.IsTrue(Ꮡs.Value == "cdef", $"got {Ꮡs.Value}");
        Assert.AreEqual("cdef", ReadThroughData(h, 4));
    }

    // a3: Data alone, with its OWN word: the string is unchanged and still read after a collection.
    [TestMethod]
    public void A3_DataStoredWithItsOwnWordChangesNothing()
    {
        ж<NumberStringHeader> h = HeapHeader("abcdef", out ж<@string> Ꮡs);

        h.Value.Data = h.Value.Data;
        h.OnHeaderStore();

        Assert.IsTrue(Ꮡs.Value == "abcdef");
        Assert.AreEqual("abcdef", ReadThroughData(h, 6));
    }

    // a4: the slice twin of the re-slice, then a WRITE through the rebuilt slice: it lands in the shared backing after a
    // compacting collection, as Go's write through the re-sliced header does.
    [TestMethod]
    public void A4_ASliceReSlicedThroughItsHeaderSharesAndWritesTheBacking()
    {
        byte[] backing = System.Text.Encoding.ASCII.GetBytes("abcdef");
        ref slice<byte> b = ref heap(new slice<byte>(backing), out ж<slice<byte>> Ꮡb);
        ж<NumberSliceHeader> h = Ꮡb.Reinterpret<slice<byte>, NumberSliceHeader>();
        nuint d = (nuint)h.Value.Data;

        h.Value.Data = (uintptr)(d + 2);
        h.OnHeaderStore();
        h.Value.Len = 4;
        h.OnHeaderStore();
        h.Value.Cap = 4;
        h.OnHeaderStore();

        Churn();

        Assert.AreEqual(4, (int)len(Ꮡb.Value));
        Assert.AreEqual((byte)'c', Ꮡb.Value[0], "the rebuilt slice reads the backing's byte 2 after a collection");

        Ꮡb.Value[0] = (byte)'X';
        Assert.AreEqual((byte)'X', backing[2], "a write through the rebuilt slice lands in the shared backing");
    }

    // Fix 2: a word copied from ANOTHER header (`h2.Data = h1.Data`) commits, and the header keeps the box the registry
    // answered with, so the bytes are still read after h1, its string and every other hold are gone.
    [TestMethod]
    public void Fix2_AWordCopiedFromAnotherHeaderIsKeptAlive()
    {
        byte[] bytes = YoungBacking("xyz"), twin = YoungBacking("XYZ");
        ж<NumberStringHeader> h2 = CopiedHeaderOver(bytes, out ж<@string> Ꮡs2);
        Assert.IsTrue(Ꮡs2.Value == "xyz");

        nuint before = AddressOf(bytes), twinBefore = AddressOf(twin);
        CompactingChurn();
        AssertHeldWhileTwinMoved(bytes, before, twin, twinBefore);

        @unsafe.Pointer p = @unsafe.Pointer.FromHeaderData(h2);
        Assert.AreEqual("xyz", Bytes((nuint)(uintptr)p, 3), "the copied word still names the bytes after h1 is gone");
        GC.KeepAlive(p);
        GC.KeepAlive(twin);
    }

    // Fix 2's earlier, non-deterministic form, kept as a plain control.
    [TestMethod]
    public void Fix2b_CopiedWordControl()
    {
        ж<NumberStringHeader> h2 = CopiedHeader(out ж<@string> Ꮡs2);

        Assert.IsTrue(Ꮡs2.Value == "xyz");
        Assert.AreEqual("xyz", ReadThroughData(h2, 3));
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static ж<NumberStringHeader> CopiedHeaderOver(byte[] bytes, out ж<@string> Ꮡs2)
    {
        ж<NumberStringHeader> h1 = HeaderOver(bytes, out _);
        ref @string s2 = ref heap(default(@string), out Ꮡs2);
        ж<NumberStringHeader> h2 = Ꮡs2.Reinterpret<@string, NumberStringHeader>();

        h2.Value.Data = h1.Value.Data;
        h2.OnHeaderStore();
        h2.Value.Len = 3;
        h2.OnHeaderStore();
        return h2;
    }

    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    private static ж<NumberStringHeader> CopiedHeader(out ж<@string> Ꮡs2)
    {
        ж<NumberStringHeader> h1 = HeapHeader("xyz", out _);
        ref @string s2 = ref heap(default(@string), out Ꮡs2);
        ж<NumberStringHeader> h2 = Ꮡs2.Reinterpret<@string, NumberStringHeader>();

        h2.Value.Data = h1.Value.Data;
        h2.OnHeaderStore();
        h2.Value.Len = 3;
        h2.OnHeaderStore();
        return h2;
    }

    // P3's glance, item a: a MISALIGNED interior word (`Data += 1` over an []int32 header) lies inside the backing's
    // bytes but on no element, and is no native address either: refused by name, never viewed as native memory.
    [TestMethod]
    public void ItemA_AMisalignedInteriorWordIsRefusedByName()
    {
        ref slice<int> s = ref heap(new slice<int>(new[] { 1, 2, 3, 4 }), out ж<slice<int>> Ꮡs);
        ж<NumberSliceHeader> h = Ꮡs.Reinterpret<slice<int>, NumberSliceHeader>();
        nuint d = (nuint)h.Value.Data;

        h.Value.Data = (uintptr)(d + 1);

        PanicException refused = Assert.ThrowsException<PanicException>(h.OnHeaderStore);
        StringAssert.Contains(refused.Message, "not on an element boundary");
        Assert.AreEqual(4, (int)len(Ꮡs.Value), "the slice keeps its last consistent words");
    }

    // Nit 5: unsafe.Pointer(h.Data) over a NIL header is Go's nil dereference.
    [TestMethod]
    public void Nit5_ANilHeaderPanicsAsGoNilDereference()
    {
        PanicException fromNull = Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.FromHeaderData<NumberStringHeader>(null!));
        StringAssert.Contains(fromNull.Message, "nil pointer dereference");

        PanicException fromNilBox = Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.FromHeaderData(go.ж<NumberStringHeader>.NilBox));
        StringAssert.Contains(fromNilBox.Message, "nil pointer dereference");
    }

    // W12's (H) half on a buffer no package variable has read: the header reads the live bytes after the write.
    [TestMethod]
    public void W12b_ThroughHAWrittenBufferReadsItsNewBytes()
    {
        byte[] buffer = System.Text.Encoding.ASCII.GetBytes("aaaa");
        ref @string local = ref heap(@string.AliasOf(new slice<byte>(buffer)), out ж<@string> Ꮡlocal);
        ж<NumberStringHeader> sh = Ꮡlocal.Reinterpret<@string, NumberStringHeader>();
        nuint h = (nuint)sh.Value.Data;

        buffer[0] = (byte)'b';

        Assert.AreEqual("baaa", Bytes(h, 4), "(H) names the live bytes");
        GC.KeepAlive(sh);
    }
}
