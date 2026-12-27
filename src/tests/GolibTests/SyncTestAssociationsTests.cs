using System;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using static go.golib.SyncTestAssociations;
using synctest = go.@internal.synctest_package;

namespace GolibTests;

/// <summary>
/// The record that says which synctest bubble a pointer belongs to (runtime/synctest.go, getOrSetBubbleSpecial): one record
/// for every pointer to one variable, none for a copy of it, alive as long as the variable and no longer, and still there
/// when its bubble has ended.
/// </summary>
[TestClass]
public class SyncTestAssociationsTests
{
    private const int TimeoutMs = 30000;

    private struct Counter
    {
        public long State;
        public uint Sema;
    }

    private struct Owner
    {
        public long Before;
        public Counter First;
        public Counter Second;

        public static ref Counter ᏑFirst(ref Owner o) => ref o.First;
        public static ref Counter ᏑSecond(ref Owner o) => ref o.Second;
    }

    private static readonly ж<Counter> s_global = new StaticBox<Counter>(default(Counter));

    private static ж<T> New<T>(T value)
    {
        heap(value, out ж<T> box);
        return box;
    }

    // A bubble that has ended by the time it is returned; with body, what the body does is done inside it.
    private static SyncTestBubble Bubble(Action? body = null)
    {
        SyncTestBubble? bubble = null;
        Exception? escaped = null;
        using ManualResetEventSlim done = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                SyncTestBubble.Run(() =>
                {
                    bubble = SyncTestBubble.Current;

                    try
                    {
                        body?.Invoke();
                    }
                    catch (Exception ex)
                    {
                        escaped = ex;
                    }
                });
            }
            finally
            {
                done.Set();
            }
        });

        Assert.IsTrue(done.Wait(TimeoutMs), "the bubble never ended");
        Assert.IsNull(escaped, $"escaped: {escaped}");
        return bubble!;
    }

    private static void Collect()
    {
        for (int i = 0; i < 3; i++)
        {
            GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
            GC.WaitForPendingFinalizers();
        }
    }

    [TestMethod]
    public void EveryPointerToOneVariableFindsOneRecord()
    {
        SyncTestBubble a = Bubble();
        SyncTestBubble b = Bubble();
        ж<Owner> owner = New(default(Owner));
        slice<Owner> owners = new Owner[3].slice();

        Check(() => owner.of(Owner.ᏑFirst), () => owner.of(Owner.ᏑSecond));
        Check(() => Ꮡ(owners, 1).of(Owner.ᏑFirst), () => Ꮡ(owners, 2).of(Owner.ᏑFirst));
        Check(() => Ꮡ(owners[1..], 0).of(Owner.ᏑSecond), () => Ꮡ(owners, 0).of(Owner.ᏑSecond));

        // The window's element 0 and the whole slice's element 1 are one variable.
        Assert.IsTrue(IsAssociated(Ꮡ(owners, 1).of(Owner.ᏑSecond), a));

        void Check(Func<ж<Counter>> place, Func<ж<Counter>> other)
        {
            Assert.IsFalse(IsAssociated(place(), a));
            Assert.AreEqual(CurrentBubble, Associate(place(), a));
            Assert.AreEqual(CurrentBubble, Associate(place(), a));
            Assert.IsTrue(IsAssociated(place(), a));
            Assert.IsFalse(IsAssociated(place(), b));
            Assert.AreEqual(OtherBubble, Associate(place(), b));

            Assert.IsFalse(IsAssociated(other(), a), "another variable of the same allocation has no record");
            Assert.AreEqual(CurrentBubble, Associate(other(), b));
            Disassociate(other());

            Assert.IsTrue(IsAssociated(place(), a), "the other variable's record is its own");
        }
    }

    [TestMethod]
    public void ADisassociatedVariableTakesTheNextBubble()
    {
        SyncTestBubble a = Bubble();
        SyncTestBubble b = Bubble();
        ж<Counter> p = New(default(Counter));

        Disassociate(p);   // with no record: nothing to do
        Assert.AreEqual(CurrentBubble, Associate(p, a));
        Disassociate(p);
        Assert.IsFalse(IsAssociated(p, a));
        Assert.AreEqual(CurrentBubble, Associate(p, b));
    }

    [TestMethod]
    public void ACopyAndAGrownSliceStartWithNoRecord()
    {
        SyncTestBubble a = Bubble();
        SyncTestBubble b = Bubble();
        ж<Owner> owner = New(default(Owner));
        ж<Owner> before = New(owner.Value);
        Assert.AreEqual(CurrentBubble, Associate(owner.of(Owner.ᏑFirst), a));
        ж<Owner> after = New(owner.Value);

        Assert.AreEqual(CurrentBubble, Associate(before.of(Owner.ᏑFirst), b));
        Assert.AreEqual(CurrentBubble, Associate(after.of(Owner.ᏑFirst), b));
        Assert.IsTrue(IsAssociated(owner.of(Owner.ᏑFirst), a));

        slice<Counter> counters = new Counter[1].slice();
        Assert.AreEqual(CurrentBubble, Associate(Ꮡ(counters, 0), a));
        slice<Counter> grown = append(counters, default(Counter));
        Assert.IsFalse(IsAssociated(Ꮡ(grown, 0), a), "the grown slice's element is another variable");
        Assert.IsTrue(IsAssociated(Ꮡ(counters, 0), a));
    }

    [TestMethod]
    public void NilAndAPackageVariableAreNeverAssociated()
    {
        SyncTestBubble a = Bubble();

        foreach (ж<Counter>? p in new[] { null, s_global })
        {
            Assert.AreEqual(Unbubbled, Associate(p, a));
            Assert.IsFalse(IsAssociated(p, a));
            Disassociate(p);
        }
    }

    [TestMethod]
    public unsafe void CMemoryAndTheZeroSizeBaseAreNeverAssociated()
    {
        SyncTestBubble a = Bubble();
        void* memory = System.Runtime.InteropServices.NativeMemory.AllocZeroed(64);

        try
        {
            ж<Counter> native = (ж<Counter>)(uintptr)(nuint)memory;
            Assert.AreEqual(Unbubbled, Associate(native, a));
            Assert.IsFalse(IsAssociated(native, a));
        }
        finally
        {
            System.Runtime.InteropServices.NativeMemory.Free(memory);
        }

        Assert.AreEqual(Unbubbled, Associate(@new<EmptyStruct>(), a));
        Assert.IsFalse(IsAssociated(@new<EmptyStruct>(), a));
    }

    [TestMethod]
    public void ARecordOutlivesItsBubbleAndTheCollector()
    {
        ж<Owner> owner = New(default(Owner));
        Bubble(() => Associate(owner.of(Owner.ᏑFirst), SyncTestBubble.Current!));
        Collect();

        Assert.AreEqual(OtherBubble, Associate(owner.of(Owner.ᏑFirst), Bubble()));
    }

    [TestMethod]
    public void ARecordDoesNotKeepItsVariableAlive()
    {
        // While the bubble still runs, through the package's own Associate, which pins the storage of the pointer it is given.
        WeakReference[] gone = [];

        Bubble(() =>
        {
            gone = AssociateAndDrop();
            Collect();
        });

        for (int i = 0; i < gone.Length; i++)
            Assert.IsFalse(gone[i].IsAlive, $"variable {i} was kept");

        [MethodImpl(MethodImplOptions.NoInlining)]
        static WeakReference[] AssociateAndDrop()
        {
            ж<Counter> alone = New(default(Counter));
            ж<Owner> owner = New(default(Owner));
            Counter[] elements = new Counter[4];
            slice<Counter> counters = elements.slice();

            foreach (ж<Counter> p in new[] { alone, owner.of(Owner.ᏑSecond), Ꮡ(counters, 2) })
            {
                Assert.AreEqual((nint)CurrentBubble, (nint)synctest.Associate(p));
                Assert.IsTrue(synctest.IsAssociated(p));
            }

            return [new WeakReference(alone), new WeakReference(owner), new WeakReference(elements)];
        }
    }

    [TestMethod]
    public void ThePackagesThreeCallsAnswerAsGo()
    {
        ж<Counter> p = New(default(Counter));
        nint again = -1, other = -1, fresh = -1;
        bool associated = false, afterwards = true;

        Bubble(() =>
        {
            synctest.Associate(p);
            again = (nint)synctest.Associate(p);
            associated = synctest.IsAssociated(p);
        });

        Bubble(() =>
        {
            other = (nint)synctest.Associate(p);
            synctest.Disassociate(p);
            afterwards = synctest.IsAssociated(p);
            fresh = (nint)synctest.Associate(p);
        });

        Assert.AreEqual((nint)CurrentBubble, again);
        Assert.IsTrue(associated);
        Assert.AreEqual((nint)OtherBubble, other);
        Assert.IsFalse(afterwards);
        Assert.AreEqual((nint)CurrentBubble, fresh);
    }
}
