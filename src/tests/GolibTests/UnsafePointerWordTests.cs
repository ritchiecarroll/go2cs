using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using atomic = go.sync.atomic_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// An <c>unsafe.Pointer</c> stored into Go memory that holds a WORD (docs/phase4/DESIGN-cgo-phase3-marshaling.md, 18.3 to
/// 18.7, seat S-B1): the word is the referent's number, taken through the pinning projection, and a per-slot entry keeps
/// the referent alive and pinned while the word is published.
/// </summary>
/// <remarks>
/// <para>
/// The arms drive the shapes the converter emits for <c>*p</c> and <c>*p = v</c> with <c>p</c> a <c>*unsafe.Pointer</c>
/// (<see cref="Load"/>, <see cref="Store"/>), and the hand-owned atomic doors. Before the cure the converter emitted
/// <c>p.Value</c>, which the reference floor's exemption let write a CLR REFERENCE into the word: the collector does not
/// trace the word, so the referent could move or die under a pointer still in use (the .5 BOARD row of 2026-11-16).
/// </para>
/// <para>
/// SAFETY ON THE RED TREE. Every arm asserts first that the stored word is the referent's number (its pinned address, or
/// its order token). Before the cure the word is a CLR reference, so each arm fails at that assert, before any collection
/// and before any read that could follow a dangling reference inside the test host.
/// </para>
/// </remarks>
[TestClass]
public unsafe class UnsafePointerWordTests
{
    // ---- the emitted shapes (the converter's W1/W2 door: before the cure, `p.Value`) ----

    private static @unsafe.Pointer Load(ж<@unsafe.Pointer> p) => @unsafe.Pointer.LoadWord(p);

    private static void Store(ж<@unsafe.Pointer> p, @unsafe.Pointer v) => @unsafe.Pointer.StoreWord(p, v);

    // ---- fixtures ----

    private struct Pair
    {
        internal long a;
        internal long b;
    }

    private struct Holder
    {
        internal string s;
        internal object? root;
    }

    private struct Named
    {
        internal string name;
        internal nint scalar;

        internal static ref nint Ꮡscalar(ref Named instance) => ref instance.scalar;
    }

    // A word of Go memory and the *unsafe.Pointer over it, minted as the converter mints `(*unsafe.Pointer)(unsafe.Pointer(&w))`.
    private static (ж<uintptr> word, ж<@unsafe.Pointer> slot) WordSlot()
    {
        ж<uintptr> word = new StandardBox<uintptr>(0);
        ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(word));

        Assert.IsTrue(slot.IsNative, "the premise: the reinterpret is a native box over the Go word");
        return (word, slot);
    }

    // The stored word names its referent: an address the referent's box is pinned at, or the referent's order token.
    private static void AssertWordNames(nuint word, object box, string what)
    {
        Assert.AreNotEqual((nuint)0, word, $"{what}: the word is 0");

        if (ManagedPointerTokens.IsTaggedToken(word))
        {
            Assert.AreEqual(((INilPointer)box).PointerOrderToken, word, $"{what}: the word is a token, but not the referent's");
            return;
        }

        Assert.IsTrue(((INilPointer)box).IsPinnedAt(word), $"{what}: the word 0x{word:X} is not an address the referent is pinned at (a CLR reference, or a transient address)");
    }

    private static nuint WordOf(ж<uintptr> word) => word.Value.Value;

    // One round of the cycle procedure (design 18.7 finding 3).
    private static void CollectRound()
    {
        GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
        GC.WaitForPendingFinalizers();
    }

    private const int Rounds = 10;

    // Runs the stated cap, every round, and answers the round in which each reference first read dead (0: alive after the cap).
    private static int[] RoundsToDeath(params WeakReference[] weak)
    {
        int[] died = new int[weak.Length];

        for (int round = 1; round <= Rounds; round++)
        {
            CollectRound();

            for (int i = 0; i < weak.Length; i++)
            {
                if (died[i] == 0 && !weak[i].IsAlive)
                    died[i] = round;
            }
        }

        return died;
    }

    // ---- B-12: the number a store writes is the PINNING projection's ----

    [TestMethod]
    public void B12_AValueTypeReferentIsStoredAsItsPinnedAddressAndSurvivesCompaction()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Pair> x = new StandardBox<Pair>(new Pair { a = 41, b = 42 });

        Store(slot, @unsafe.Pointer.FromBox(x));
        AssertWordNames(WordOf(word), x, "a value-type referent");

        WeakReference xWeak = StoreAndForget(slot);
        GC.KeepAlive(x);
        x = null!;

        for (int round = 0; round < 3; round++)
            CollectRound();

        @unsafe.Pointer loaded = Load(slot);
        Assert.IsInstanceOfType(loaded.Referent, typeof(ж<Pair>), "the load answers the referent's box");
        Assert.IsTrue(xWeak.IsAlive, "the published word keeps its referent alive");
        Assert.AreEqual(141L, @unsafe.Pointer.To<Pair>(loaded).Value.a, "and the referent's bytes are intact");

        GC.KeepAlive(word);
    }

    // Stores a fresh value-type referent whose only reference is the slot's, and answers a weak reference to it.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference StoreAndForget(ж<@unsafe.Pointer> slot)
    {
        ж<Pair> fresh = new StandardBox<Pair>(new Pair { a = 141, b = 142 });
        Store(slot, @unsafe.Pointer.FromBox(fresh));
        return new WeakReference(fresh);
    }

    [TestMethod]
    public void B12_CompareAndSwapComparesTheProjectionNotTheCarriedNumber()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Pair> x = new StandardBox<Pair>(new Pair { a = 1 });
        ж<Pair> y = new StandardBox<Pair>(new Pair { a = 2 });
        ж<Pair> z = new StandardBox<Pair>(new Pair { a = 3 });

        Store(slot, @unsafe.Pointer.FromBox(x));
        AssertWordNames(WordOf(word), x, "the stored referent");
        nuint stored = WordOf(word);

        CollectRound();

        Assert.IsFalse(atomic.CompareAndSwapPointer(slot, @unsafe.Pointer.FromBox(y), @unsafe.Pointer.FromBox(z)), "a CAS whose old is another box fails");
        Assert.AreEqual(stored, WordOf(word), "and leaves the word unchanged");

        // Item (i), the positive control: a fresh FromBox mint of the box the load returned.
        object? referent = Load(slot).Referent;
        Assert.AreSame(x, referent, "the load answers the stored box");
        Assert.IsTrue(atomic.CompareAndSwapPointer(slot, @unsafe.Pointer.FromBox((ж<Pair>)referent!), @unsafe.Pointer.FromBox(z)), "a CAS whose old is a fresh mint of the stored box succeeds");
        AssertWordNames(WordOf(word), z, "the swapped-in referent");
        Assert.AreSame(z, Load(slot).Referent, "and the load answers the new box");
    }

    [TestMethod]
    public void B12_AReferenceBearingReferentIsStoredAsItsOrderToken()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Holder> r = new StandardBox<Holder>(new Holder { s = "kept" });

        Store(slot, @unsafe.Pointer.FromBox(r));

        Assert.IsTrue(ManagedPointerTokens.IsTaggedToken(WordOf(word)), "a referent that holds a reference has no address: the word is its token");
        AssertWordNames(WordOf(word), r, "a reference-bearing referent");
        Assert.AreSame(r, Load(slot).Referent, "and the load answers its box");
    }

    [TestMethod]
    public void B12_AnUnpinnableReferentIsRefusedByName()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Named> container = new StandardBox<Named>(new Named { name = "tcp", scalar = 5 });
        ж<nint> field = container.of(Named.Ꮡscalar);
        Assert.AreEqual(PointerStorage.Unpinnable, field.StorageKind, "the premise: a field of a struct that holds a reference");

        PanicException? refused = null;

        try
        {
            Store(slot, @unsafe.Pointer.FromBox(field));
        }
        catch (PanicException panic)
        {
            refused = panic;
        }

        Assert.IsNotNull(refused, "a store of storage that can be neither pinned nor tokened is refused");
        StringAssert.Contains(refused!.Message, "can be neither pinned nor tokened");
        Assert.AreEqual((nuint)0, WordOf(word), "and stores nothing");
    }

    // ---- B-8: the counted bag ----

    [TestMethod]
    public void B8_StoringTheSameWordTwiceAndACasOfItselfKeepTheReferent()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        WeakReference weak = StoreTwiceAndCasItself(slot);
        AssertWordNames(WordOf(word), weak.Target!, "the twice-stored referent");

        for (int round = 0; round < 3; round++)
            CollectRound();

        Assert.IsTrue(weak.IsAlive, "the entry for the current word never reaches count 0");
        object? first = Load(slot).Referent;
        object? second = Load(slot).Referent;
        Assert.IsNotNull(first);
        Assert.AreSame(first, second, "both loads answer the same box");
        Assert.AreSame(weak.Target, first);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference StoreTwiceAndCasItself(ж<@unsafe.Pointer> slot)
    {
        ж<Pair> a = new StandardBox<Pair>(new Pair { a = 7 });
        @unsafe.Pointer pa = @unsafe.Pointer.FromBox(a);
        Store(slot, pa);
        Store(slot, pa);
        Assert.IsTrue(atomic.CompareAndSwapPointer(slot, pa, pa), "CAS(a, a) succeeds");
        return new WeakReference(a);
    }

    // ---- B-6: racing stores and a loader ----

    [TestMethod]
    public void B6_RacingStoresAndALoaderOnlyEverSeeAWholeReferent()
    {
        (ж<uintptr> word, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Pair> a = new StandardBox<Pair>(new Pair { a = 1 });
        ж<Pair> b = new StandardBox<Pair>(new Pair { a = 2 });
        @unsafe.Pointer pa = @unsafe.Pointer.FromBox(a);
        @unsafe.Pointer pb = @unsafe.Pointer.FromBox(b);
        atomic.StorePointer(slot, pa);
        AssertWordNames(WordOf(word), a, "the first store");

        const int n = 2000;
        int stray = 0;
        using ManualResetEventSlim go = new(false);
        bool done = false;

        Thread wa = new(() => { go.Wait(); for (int i = 0; i < n; i++) atomic.StorePointer(slot, pa); });
        Thread wb = new(() => { go.Wait(); for (int i = 0; i < n; i++) atomic.StorePointer(slot, pb); });
        Thread reader = new(() =>
        {
            go.Wait();
            while (!Volatile.Read(ref done))
            {
                object? seen = atomic.LoadPointer(slot).Referent;
                if (!ReferenceEquals(seen, a) && !ReferenceEquals(seen, b))
                    Interlocked.Increment(ref stray);
            }
        });

        wa.Start();
        wb.Start();
        reader.Start();
        go.Set();
        wa.Join();
        wb.Join();
        Volatile.Write(ref done, true);
        reader.Join();

        Assert.AreEqual(0, stray, "every load answered box a or box b, never a number");

        CollectRound();
        object? last = atomic.LoadPointer(slot).Referent;
        Assert.IsTrue(ReferenceEquals(last, a) || ReferenceEquals(last, b), "the final word names one of the two boxes");
        AssertWordNames(WordOf(word), last!, "the final word");
    }

    // ---- B-7: memmove copies the entry ----

    [TestMethod]
    public void B7_AMemmoveCopiesTheReferentAndTheSourceKeepsIt()
    {
        slice<uintptr> words = new(2);
        ж<@unsafe.Pointer> src = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)));
        ж<@unsafe.Pointer> dst = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 1)));
        ж<Pair> x = new StandardBox<Pair>(new Pair { a = 9 });

        Store(src, @unsafe.Pointer.FromBox(x));
        AssertWordNames(words[0].Value, x, "the source word");

        runtime_package.GoMemmove(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 1)), @unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)), new uintptr(8));

        Assert.AreEqual(words[0].Value, words[1].Value, "the word was copied");
        Assert.AreSame(x, Load(dst).Referent, "the destination reads the box");
        Assert.AreSame(x, Load(src).Referent, "the source still reads it");

        // A copy over []uintptr is a copy of numbers: Go keeps nothing alive by a uintptr.
        slice<uintptr> numbers = new(2);
        copy(numbers, words);
        ж<@unsafe.Pointer> copied = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(numbers, 0)));
        Assert.IsNull(Load(copied).RetainedSource, "a word copied by `copy` over []uintptr reads as a number");

        GC.KeepAlive(x);
    }

    // ---- B-9: a clear drops the entry ----

    [TestMethod]
    public void B9_AClearDropsTheReferent()
    {
        slice<uintptr> words = new(1);
        ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)));
        WeakReference key = StoreKey(slot, words);

        runtime_package.GoMemclrNoHeapPointers(@unsafe.Pointer.FromPinnedBox(Ꮡ(words, 0)), new uintptr(8));
        Assert.AreEqual((nuint)0, words[0].Value, "the clear zeroed the word");

        Assert.AreNotEqual(0, RoundsToDeath(key)[0], "the cleared word no longer keeps the key");
        GC.KeepAlive(words);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference StoreKey(ж<@unsafe.Pointer> slot, slice<uintptr> words)
    {
        ж<Pair> k = new StandardBox<Pair>(new Pair { a = 5 });
        Store(slot, @unsafe.Pointer.FromBox(k));
        AssertWordNames(words[0].Value, k, "the stored key");
        return new WeakReference(k);
    }

    // ---- B-4: the cycle arms, one test, one loop (design 18.7 finding 3) ----
    //
    // c2 (no cycle) is the CONTROL that the loop collects. c1 (a reference-bearing referent that reaches the destination's
    // box), c3 (self) and c4 (mutual) are the named leak: each reads ALIVE after the drop and the cap, and DEAD after one
    // word of the cycle is overwritten through W2 and the cap runs again.

    [TestMethod]
    public void B4_CyclesThroughPublishedWordsLeakUntilAWordIsOverwrittenAndTheControlDies()
    {
        WeakReference c2 = MakeControl();
        WeakReference c1 = MakeReferenceCycle();
        WeakReference c3 = MakeSelf();
        (WeakReference c4a, WeakReference c4b) = MakeMutual();

        int[] first = RoundsToDeath(c2, c1, c3, c4a, c4b);
        Console.WriteLine($"step one, round of death (0 = alive after {Rounds}): c2 {first[0]}, c1 {first[1]}, c3 {first[2]}, c4 {first[3]}/{first[4]}");

        Assert.AreNotEqual(0, first[0], "INSTRUMENT: the control c2 must die within the cap, or no reading below means anything");
        Assert.AreEqual(0, first[1], "c1 (a referent that reaches the destination's own box) leaks while published");
        Assert.AreEqual(0, first[2], "c3 (self) leaks while published");
        Assert.AreEqual(0, first[3], "c4 (mutual) leaks while published: A");
        Assert.AreEqual(0, first[4], "c4 (mutual) leaks while published: B");

        OverwriteFirstWord(c1);
        OverwriteFirstWord(c3);
        OverwriteFirstWord(c4a);

        int[] second = RoundsToDeath(c1, c3, c4a, c4b);
        Console.WriteLine($"step two, round of death: c1 {second[0]}, c3 {second[1]}, c4 {second[2]}/{second[3]}");

        Assert.AreNotEqual(0, second[0], "c1 dies after its word is overwritten");
        Assert.AreNotEqual(0, second[1], "c3 dies after its word is overwritten");
        Assert.AreNotEqual(0, second[2], "c4's A dies after one word of the cycle is overwritten");
        Assert.AreNotEqual(0, second[3], "c4's B dies after one word of the cycle is overwritten");
    }

    // c2: a word backing D stores a fresh value-type referent; nothing reaches D. Answers D.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference MakeControl()
    {
        (ж<uintptr> d, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Pair> x = new StandardBox<Pair>(new Pair { a = 2 });
        Store(slot, @unsafe.Pointer.FromBox(x));
        AssertWordNames(WordOf(d), x, "c2's word");
        return new WeakReference(d);
    }

    // c1: D stores a reference-bearing referent that holds D's own box. Answers D.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference MakeReferenceCycle()
    {
        (ж<uintptr> d, ж<@unsafe.Pointer> slot) = WordSlot();
        ж<Holder> r = new StandardBox<Holder>(new Holder { s = "c1", root = d });
        Store(slot, @unsafe.Pointer.FromBox(r));
        AssertWordNames(WordOf(d), r, "c1's word");
        return new WeakReference(d);
    }

    // c3: D stores its own address. Answers D.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference MakeSelf()
    {
        (ж<uintptr> d, ж<@unsafe.Pointer> slot) = WordSlot();
        Store(slot, @unsafe.Pointer.FromBox(d));
        AssertWordNames(WordOf(d), d, "c3's word");
        return new WeakReference(d);
    }

    // c4: A stores B's address and B stores A's. Answers A and B.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static (WeakReference, WeakReference) MakeMutual()
    {
        (ж<uintptr> a, ж<@unsafe.Pointer> slotA) = WordSlot();
        (ж<uintptr> b, ж<@unsafe.Pointer> slotB) = WordSlot();
        Store(slotA, @unsafe.Pointer.FromBox(b));
        Store(slotB, @unsafe.Pointer.FromBox(a));
        AssertWordNames(WordOf(a), b, "c4's word in A");
        AssertWordNames(WordOf(b), a, "c4's word in B");
        return (new WeakReference(a), new WeakReference(b));
    }

    // Step two reaches the slot through the weak reference's target, which is alive BECAUSE of the leak.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void OverwriteFirstWord(WeakReference weak)
    {
        if (weak.Target is not ж<uintptr> backing)
        {
            Assert.Fail("NEWS: a leaked backing read dead before its word was overwritten");
            return;
        }

        ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(backing));
        Store(slot, @unsafe.Pointer.Nil);
    }

    // ---- W2(a) and W1 over C memory ----

    private static (nuint memory, ж<@unsafe.Pointer> slot) CWordSlot()
    {
        nuint memory = (nuint)NativeMemory.AllocZeroed(16);
        ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(new @unsafe.Pointer((uintptr)memory));
        return (memory, slot);
    }

    [TestMethod]
    public void W2a_AGoPointerStoredIntoCMemoryIsRefusedByNameAndANumberIsWritten()
    {
        (nuint memory, ж<@unsafe.Pointer> slot) = CWordSlot();

        try
        {
            ж<Pair> x = new StandardBox<Pair>(new Pair { a = 1 });
            PanicException? refused = null;

            try
            {
                Store(slot, @unsafe.Pointer.FromBox(x));
            }
            catch (PanicException panic)
            {
                refused = panic;
            }

            Assert.IsNotNull(refused, "a Go pointer stored into C memory is refused");
            StringAssert.Contains(refused!.Message, "a Go pointer into C memory");
            Assert.AreEqual(0L, Marshal.ReadInt64((nint)memory), "and stores nothing");

            Store(slot, new @unsafe.Pointer((uintptr)0x1238));
            Assert.AreEqual(0x1238L, Marshal.ReadInt64((nint)memory), "a number is written as the word");
            Assert.AreEqual((nuint)0x1238, (nuint)(uintptr)Load(slot), "and loads back as the number");
            Assert.IsNull(Load(slot).RetainedSource, "which carries nothing");

            Store(slot, @unsafe.Pointer.Nil);
            Assert.AreEqual(0L, Marshal.ReadInt64((nint)memory), "nil writes 0");
            Assert.IsTrue(Load(slot) == nil, "and 0 loads as nil");
        }
        finally
        {
            NativeMemory.Free((void*)memory);
        }
    }

    [TestMethod]
    public void W1_AGoAddressReadOutOfCMemoryIsRefusedByName()
    {
        (nuint memory, ж<@unsafe.Pointer> slot) = CWordSlot();

        try
        {
            ж<Pair> x = new StandardBox<Pair>(new Pair { a = 1 });
            uintptr pinned = x; // the box's own number conversion pins it and registers the address
            Marshal.WriteInt64((nint)memory, (long)pinned.Value);

            PanicException? refused = null;

            try
            {
                _ = Load(slot);
            }
            catch (PanicException panic)
            {
                refused = panic;
            }

            Assert.IsNotNull(refused, "a word in C memory that names Go memory is refused");
            StringAssert.Contains(refused!.Message, "a Go pointer read out of C memory");
            GC.KeepAlive(x);
        }
        finally
        {
            NativeMemory.Free((void*)memory);
        }
    }

    // P3's MUST (review of 780e8c97e0): a MANAGED slot that holds nil. Go's `p := new(unsafe.Pointer)` then `*p = v` and
    // `*p` store and read; the doors' managed arm must not read the held value first. Before the fix it read `p.Value`,
    // which throws a nil dereference on a standard box whose reference-typed value is null (ж.StandardBox.cs). The alias
    // the door replaced took ValueSlot, as DerefOrNull does, and did not throw.
    [TestMethod]
    public void W1W2_AManagedSlotHoldingNilLoadsNilAndTakesAStore()
    {
        ж<@unsafe.Pointer> slot = new StandardBox<@unsafe.Pointer>((@unsafe.Pointer)null!);

        Assert.IsNull(Load(slot), "a managed slot holding nil loads nil, as Go's *p does");

        @unsafe.Pointer v = new @unsafe.Pointer((uintptr)0x5678);
        Store(slot, v);

        Assert.AreSame(v, Load(slot), "the store lands in the managed slot and the load reads it back");

        Store(slot, null);

        Assert.IsNull(Load(slot), "a nil store into a managed slot reads back nil");
    }

    // `noescape(unsafe.Pointer(&p))`: a function that takes the number and converts it back (segmentio/encoding's json).
    private static @unsafe.Pointer NoEscape(@unsafe.Pointer p, nuint step = 0)
    {
        uintptr number = (uintptr)p;
        return (@unsafe.Pointer)(uintptr)((number ^ 0) + (uintptr)step);
    }

    // The number names the variable, as in Go: it is read and stored in place.
    private static void Reads(ж<@unsafe.Pointer> slot, object? held, Func<object?> variable)
    {
        Assert.AreEqual(held is null ? 0 : (nuint)(uintptr)@unsafe.Pointer.FromPinnedBox((ж<nint>)held), (nuint)(uintptr)(Load(slot) ?? new @unsafe.Pointer((uintptr)0)));

        heap(8, out ж<nint> other);
        Store(slot, @unsafe.Pointer.FromPinnedBox(other));
        Assert.IsNotNull(variable());
        Assert.AreEqual((nint)8, @unsafe.Pointer.To<nint>(Load(slot)).Value);

        Store(slot, null);
        Assert.IsNull(variable());
    }

    private struct NumberHolder
    {
        public nint N;
        public @unsafe.Pointer P;

        internal static ref nint ᏑN(ref NumberHolder instance) => ref instance.N;
        internal static ref @unsafe.Pointer ᏑP(ref NumberHolder instance) => ref instance.P;
    }

    // A variable that holds a pointer, and a field that does, has a number that is a place in Go memory (FieldPlaces.cs), so the
    // number and back is the variable. Before, its number was the address of a .NET reference: the word rule read the reference as a word, and let a
    // word be stored over it, and 1.26.12.1 refused both.
    [TestMethod]
    public void W1W2_TheNumberOfAVariableOrAFieldThatHoldsAPointerNamesIt()
    {
        heap(7, out ж<nint> n);
        @unsafe.Pointer held = @unsafe.Pointer.FromPinnedBox(n);

        heap(held, out ж<@unsafe.Pointer> variable);
        ж<@unsafe.Pointer> old = @unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(variable)));
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
        Assert.AreSame(held, Load(old));
        Reads(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(variable))), n, () => variable.ValueSlot);

        heap(n, out ж<ж<nint>> typed);
        Reads(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(typed))), n, () => typed.ValueSlot);

        heap<@unsafe.Pointer>(null!, out ж<@unsafe.Pointer> empty);
        Reads(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(empty))), null, () => empty.ValueSlot);
        GC.KeepAlive(variable);

        heap(new NumberHolder { N = 1, P = held }, out ж<NumberHolder> holder);
        ж<@unsafe.Pointer> field = holder.of(NumberHolder.ᏑP);
        Reads(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(field))), n, () => holder.Value.P);

        // The plain field beside it keeps its word.
        ж<nint> plain = holder.of(NumberHolder.ᏑN);
        Assert.AreEqual((nuint)1, (nuint)(uintptr)Load(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(plain)))));
    }

    // The same for an element of a slice of pointers, by its own number and by the first element's number and a step.
    [TestMethod]
    public void W1W2_TheNumberOfAnElementThatHoldsAPointerNamesIt()
    {
        heap(7, out ж<nint> n);
        @unsafe.Pointer held = @unsafe.Pointer.FromPinnedBox(n);

        slice<@unsafe.Pointer> elements = new([held, held, held]);
        ж<@unsafe.Pointer> old = @unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(Ꮡ(elements, 1))));
        GC.Collect(2, GCCollectionMode.Forced, blocking: true, compacting: true);
        Reads(old, n, () => elements[1]);
        Reads(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromBox(Ꮡ(elements, 0)), 16)), n, () => elements[2]);
        Assert.AreSame(held, elements[0]);
    }

    // `*(*map[string]int)(noescape(unsafe.Pointer(&p)))`, p an unsafe.Pointer that holds a map's word: the reference there is an
    // unsafe.Pointer's, and was read as the map (segmentio/encoding's json, in 1.26.11.1 too). A map variable's own number at
    // once is right as before.
    [TestMethod]
    public void AMapOrAChannelIsNotReadOutOfAPointerVariablesNumber()
    {
        map<@string, nint> map = new(1) { ["a"] = 3 };
        heap(map, out ж<map<@string, nint>> own);
        heap(@unsafe.Pointer.FromPinnedBox(own), out ж<@unsafe.Pointer> variable);

        ж<map<@string, nint>> read = @unsafe.Pointer.To<map<@string, nint>>(NoEscape(@unsafe.Pointer.FromBox(variable)));
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = read.Value.Count).Message, "dereference of a managed pointer with no address");
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => read.Value = map).Message, "dereference of a managed pointer with no address");

        ж<channel<nint>> channel = @unsafe.Pointer.To<channel<nint>>(NoEscape(@unsafe.Pointer.FromBox(variable)));
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = channel.Value).Message, "dereference of a managed pointer with no address");

        Assert.AreEqual((nint)3, @unsafe.Pointer.To<map<@string, nint>>(NoEscape(@unsafe.Pointer.FromBox(own))).Value["a"]);
    }

    // Plain words keep their numbers: storage of the program's own words, held still or not, and an address a .NET reference
    // was at once.
    [TestMethod]
    public void W1W2_TheNumberOfAPlainWordIsStillAWord()
    {
        heap<uintptr>((uintptr)0x1234, out ж<uintptr> word);
        ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromPinnedBox(word)));
        Assert.AreEqual((nuint)0x1234, (nuint)(uintptr)Load(slot));

        nuint address = (nuint)(uintptr)@unsafe.Pointer.FromPinnedBox(word);
        heap<@unsafe.Pointer>(null!, out ж<@unsafe.Pointer> reference);
        go.golib.GoHeapNumbers.NoteNumber(address, reference);
        Assert.IsTrue(go.golib.GoHeapNumbers.IsReference(address));

        slot = @unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromPinnedBox(word)));
        Assert.IsFalse(go.golib.GoHeapNumbers.IsReference(address), "the number of a plain word takes the mark away");
        Store(slot, new @unsafe.Pointer((uintptr)0x5678));
        Assert.AreEqual((nuint)0x5678, (nuint)word.Value);

        // What else in the same 4 MB was taken as a number changes nothing for a word that was not, Go's or C's.
        go.golib.GoHeapNumbers.NoteNumber(address + 8, reference);
        Assert.IsTrue(go.golib.GoHeapNumbers.IsReference(address + 8));
        Assert.AreEqual((nuint)0x5678, (nuint)(uintptr)Load(@unsafe.Pointer.To<@unsafe.Pointer>(new @unsafe.Pointer((uintptr)address))));
        GC.KeepAlive(word);

        slice<byte> buffer = new(32);
        slot = @unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromPinnedBox(Ꮡ(buffer, 0)), 8));
        Store(slot, new @unsafe.Pointer((uintptr)0x5678));
        Assert.AreEqual((nuint)0x5678, (nuint)(uintptr)Load(slot));
        Assert.AreEqual((byte)0x78, buffer[8]);
        GC.KeepAlive(buffer);

        // An array of another length at an address that a mark was made for, and the last words of a long one.
        slice<uintptr> words = new(1000);
        words[999] = 9;
        words[33] = 3;
        @unsafe.Pointer first = @unsafe.Pointer.FromBox(Ꮡ(words, 0));
        Assert.AreEqual((nuint)9, (nuint)(uintptr)Load(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(first, 999 * 8))));
        Assert.AreEqual((nuint)3, (nuint)(uintptr)Load(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(first, 33 * 8))));
        GC.KeepAlive(words);

        heap(new array<uintptr>(4), out ж<array<uintptr>> four);
        four.Value[3] = 4;
        Assert.AreEqual((nuint)4, (nuint)(uintptr)Load(@unsafe.Pointer.To<@unsafe.Pointer>(NoEscape(@unsafe.Pointer.FromPinnedBox(four), 24))));
    }

    private struct NumberSliceHeader
    {
        public uintptr Data;
        public nint Len;
        public nint Cap;
    }

    private struct NumberStringHeader
    {
        public uintptr Data;
        public nint Len;
    }

    // Every place that answers a Go address as a number notes it: a header's Data word, the number of a pin, a void*.
    [TestMethod]
    public void W1W2_ANumberFromAHeaderIsStillAWord()
    {
        heap(new slice<uintptr>(new uintptr[] { 10, 11, 12 }), out ж<slice<uintptr>> words);
        AllForms(() => words.Reinterpret<slice<uintptr>, NumberSliceHeader>().Value.Data + 8, () => words.Value[1]);

        heap(words.Value[1..], out ж<slice<uintptr>> rest);
        AllForms(() => rest.Reinterpret<slice<uintptr>, NumberSliceHeader>().Value.Data, () => words.Value[1]);

        AllForms(() => (uintptr)Ꮡ(words.Value, 0) + 8, () => words.Value[1]);
        AllForms(() => (uintptr)(nuint)(void*)Ꮡ(words.Value, 2) - 8, () => words.Value[1]);
        AllForms(() => (uintptr)(nuint)(void*)@unsafe.Pointer.FromPinnedBox(Ꮡ(words.Value, 0)) + 8, () => words.Value[1]);

        slice<byte> bytes = new(32);
        bytes[8] = 11;
        heap(@unsafe.String(Ꮡ(bytes, 0), (nint)32), out ж<@string> text);
        AllForms(() => text.Reinterpret<@string, NumberStringHeader>().Value.Data + 8, () => (uintptr)BitConverter.ToUInt64(bytes.ToSpan()[8..16]));

        heap(new array<uintptr>(3), out ж<array<uintptr>> three);
        three.Value[1] = 11;
        AllForms(() => (uintptr)three + 8, () => three.Value[1]);
    }

    // The word is 11: the four atomics and the two plain forms, each over a number taken anew.
    private static void AllForms(Func<uintptr> number, Func<uintptr> word)
    {
        // A .NET reference was at the address before, and its mark is still there.
        heap<@unsafe.Pointer>(null!, out ж<@unsafe.Pointer> reference);

        ж<@unsafe.Pointer> slot()
        {
            go.golib.GoHeapNumbers.NoteNumber((nuint)number(), reference);
            GC.Collect(0);
            return @unsafe.Pointer.To<@unsafe.Pointer>(new @unsafe.Pointer(number()));
        }

        Assert.AreEqual((nuint)11, (nuint)(uintptr)atomic.LoadPointer(slot()));
        Assert.AreEqual((nuint)11, (nuint)(uintptr)Load(slot()));
        atomic.StorePointer(slot(), new @unsafe.Pointer((uintptr)22));
        Assert.AreEqual((nuint)22, (nuint)word());
        Store(slot(), new @unsafe.Pointer((uintptr)23));
        Assert.AreEqual((nuint)23, (nuint)word());
        Assert.AreEqual((nuint)23, (nuint)(uintptr)atomic.SwapPointer(slot(), new @unsafe.Pointer((uintptr)24)));
        Assert.AreEqual((nuint)24, (nuint)word());
        Assert.IsTrue(atomic.CompareAndSwapPointer(slot(), new @unsafe.Pointer((uintptr)24), new @unsafe.Pointer((uintptr)11)));
        Assert.AreEqual((nuint)11, (nuint)word());
    }
}
