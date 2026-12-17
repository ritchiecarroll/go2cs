using System;
using System.Collections;
using System.Reflection;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

#nullable enable

namespace GolibTests;

// Guards golib's GoOverlappedDoor, the user-owned IOCP handoff (seat 1, COORD GO 2026-12-16; design H rev
// 1-3, P3 reads 1-3). One arm per cell of the design's state table and per rule of the count, driven the
// way a converted wrapper drives it: Submit or Post before the call, the funnel's last error noted, then
// Submitted / Harvested / Dequeue after. The kernel's side is simulated by writing the native block,
// so every arm is platform-neutral: nothing here makes a system call. The real round trip (a kernel
// write, a port, a dequeue, the container_of) is the behavioral rows' WindowsIocp*.
//
// Each arm uses its own handle value, because the door's observed handle state is process-wide.
[TestClass]
[DoNotParallelize]
public class GoOverlappedDoorTests
{
    private const int ErrorIoPending = 997;
    private const int ErrorIoIncomplete = 996;
    private const int ErrorAccessDenied = 5;

#pragma warning disable CS0649
    // A Win32 OVERLAPPED image: Internal, InternalHigh, Offset, OffsetHigh, hEvent.
    private struct Ov
    {
        internal nuint Internal;
        internal nuint InternalHigh;
        internal uint Offset;
        internal uint OffsetHigh;
        internal nuint HEvent;
    }

    // A struct holding references with an OVERLAPPED first, as fsnotify's watch does.
    private struct Watch
    {
        internal Ov ov;
        internal string path;
        internal Ov second;

        internal static ref Ov Ꮡov(ref Watch instance) => ref instance.ov;
        internal static ref Ov Ꮡsecond(ref Watch instance) => ref instance.second;
    }
#pragma warning restore CS0649

    private static int s_handle = 0x7100;

    private static uintptr NextHandle() => (uintptr)(nuint)(uint)System.Threading.Interlocked.Add(ref s_handle, 4);

    private static unsafe nuint* Block(uintptr address) => (nuint*)(nuint)address;

    private static int LiveBlocks()
    {
        FieldInfo field = typeof(GoOverlappedDoor).GetField("s_byAddress", BindingFlags.NonPublic | BindingFlags.Static)!;
        return ((ICollection)field.GetValue(null)!).Count;
    }

    private static int Count(uintptr address)
    {
        FieldInfo field = typeof(GoOverlappedDoor).GetField("s_byAddress", BindingFlags.NonPublic | BindingFlags.Static)!;
        IDictionary map = (IDictionary)field.GetValue(null)!;
        object? state = map[(nuint)address];

        return state is null ? -1 : (int)state.GetType().GetField("Count")!.GetValue(state)!;
    }

    // Submit, then the call's result, as a converted wrapper emits them.
    private static uintptr SubmitPending(ж<Ov> key, uintptr handle, params object?[] retains)
    {
        uintptr address = GoOverlappedDoor.Submit(key, handle, default, retains);
        GoOverlappedDoor.NoteFunnelError(ErrorIoPending);
        GoOverlappedDoor.Submitted(key);
        return address;
    }

    private static void DequeueAt(uintptr address, out ж<Ov>? dequeued)
    {
        ж<ж<Ov>> slot = new StandardBox<ж<Ov>>(new NativeBox<Ov>((nuint)address));
        GoOverlappedDoor.Dequeue(slot);
        dequeued = slot.IsNull ? null : slot.Value;
    }

    // ---- the state "none" ------------------------------------------------------------------------

    // A retained object made in a frame of its own, so only the door can be what keeps it alive.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference SubmitRetaining(ж<Ov> key, uintptr handle, int error)
    {
        object buffer = new();
        GoOverlappedDoor.Submit(key, handle, default, buffer);
        GoOverlappedDoor.NoteFunnelError(error);
        GoOverlappedDoor.Submitted(key);
        return new WeakReference(buffer);
    }

    [TestMethod]
    public void ATimedOutDequeueLeavesANullSlotAlone()
    {
        ж<ж<Ov>> slot = @new<ж<Ov>>();
        GoOverlappedDoor.Dequeue(slot);

        Assert.IsTrue(slot.IsNull);
    }

    [TestMethod]
    public void ANilOverlappedPassesZeroAndMakesNoRecord()
    {
        int before = LiveBlocks();

        Assert.AreEqual((nuint)0, (nuint)GoOverlappedDoor.Submit<Ov>(null, NextHandle(), default));
        Assert.AreEqual((nuint)0, (nuint)GoOverlappedDoor.Post<Ov>(null));
        Assert.AreEqual(before, LiveBlocks());
    }

    [TestMethod]
    public void ANativeOverlappedPassesItsOwnAddress()
    {
        NativeBox<Ov> native = new(0x5000);

        Assert.AreEqual((nuint)0x5000, (nuint)GoOverlappedDoor.Submit(native, NextHandle(), default));
    }

    [TestMethod]
    public void ACompletionRoutineIsRefusedByName()
    {
        ж<Watch> w = @new<Watch>();

        InvalidOperationException thrown = Assert.ThrowsException<InvalidOperationException>(() =>
            GoOverlappedDoor.Submit(w.of(Watch.Ꮡov), NextHandle(), (uintptr)(nuint)0x1234));

        StringAssert.Contains(thrown.Message, "completion routine");
    }

    // ---- the submit and the count -----------------------------------------------------------------

    [TestMethod]
    public unsafe void APendingSubmitCountsAndItsDequeueReturnsTheGoPointer()
    {
        ж<Watch> w = @new<Watch>();
        w.Value.path = "kept";
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();

        uintptr address = SubmitPending(key, handle);

        Assert.AreNotEqual((nuint)0, (nuint)address);
        Assert.AreEqual(1, Count(address));

        // The kernel completes: status and byte count in the block.
        Block(address)[0] = 0;
        Block(address)[1] = 42;

        DequeueAt(address, out ж<Ov>? dequeued);

        Assert.IsTrue(key.Equals(dequeued), "the dequeue hands back the Go pointer the block stands for");
        Assert.AreEqual((nuint)42, w.Value.ov.InternalHigh, "the kernel's byte count is copied back into the Go value");
        Assert.AreEqual(0, Count(address));
    }

    [TestMethod]
    public void TwoMintsOfOnePointerAreOneRecord()
    {
        ж<Watch> w = @new<Watch>();
        uintptr handle = NextHandle();

        uintptr first = SubmitPending(w.of(Watch.Ꮡov), handle);
        uintptr second = SubmitPending(w.of(Watch.Ꮡov), handle);

        Assert.AreEqual((nuint)first, (nuint)second);
        Assert.AreEqual(2, Count(first));
    }

    [TestMethod]
    public void TwoOverlappedsInOneAllocationAreTwoRecords()
    {
        ж<Watch> w = @new<Watch>();
        uintptr handle = NextHandle();

        uintptr first = SubmitPending(w.of(Watch.Ꮡov), handle);
        uintptr second = SubmitPending(w.of(Watch.Ꮡsecond), handle);

        Assert.AreNotEqual((nuint)first, (nuint)second);

        slice<Ov> elements = new slice<Ov>(2);
        uintptr e0 = SubmitPending(Ꮡ(elements, 0), handle);
        uintptr e1 = SubmitPending(Ꮡ(elements, 1), handle);

        Assert.AreNotEqual((nuint)e0, (nuint)e1, "&ops[0] and &ops[1] share a root but are two OVERLAPPEDs");
    }

    [TestMethod]
    public void TheReArmUnderCancelHoldsTheRecordUntilItsLastPacket()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        WeakReference held = SubmitRetaining(key, handle, ErrorIoPending);
        uintptr address = GoOverlappedDoor.Lookup(key, handle);
        SubmitPending(key, handle);

        Assert.AreEqual(2, Count(address), "fsnotify's startRead: cancel, then submit again before the aborted packet");

        DequeueAt(address, out ж<Ov>? aborted);
        GC.Collect();
        GC.WaitForPendingFinalizers();

        Assert.IsTrue(key.Equals(aborted));
        Assert.AreEqual(1, Count(address));
        Assert.IsTrue(held.IsAlive, "the first dequeue must not drop the retains while a submission is still in flight");

        DequeueAt(address, out ж<Ov>? evt);
        GC.Collect();
        GC.WaitForPendingFinalizers();

        Assert.IsTrue(key.Equals(evt));
        Assert.AreEqual(0, Count(address));
        Assert.IsFalse(held.IsAlive, "at zero the retains go");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void TheCountStopsAtZero()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr address = SubmitPending(key, NextHandle());

        DequeueAt(address, out _);
        DequeueAt(address, out ж<Ov>? again);

        Assert.AreEqual(0, Count(address));
        Assert.IsTrue(key.Equals(again), "a dequeue at zero still returns the key (go-winio dequeues, then harvests)");
    }

    [TestMethod]
    public unsafe void AFailureThatIssuedNothingCountsNone()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        WeakReference held = SubmitRetaining(key, handle, ErrorAccessDenied);
        uintptr address = GoOverlappedDoor.Lookup(key, handle);
        GC.Collect();
        GC.WaitForPendingFinalizers();

        Assert.AreEqual(0, Count(address));
        Assert.IsFalse(held.IsAlive, "a failed submit retains nothing");

        // kernelbase's STATUS_PENDING left in Internal with a non-pending error is "not issued" too.
        GoOverlappedDoor.Submit(key, NextHandle(), default);
        Block(address)[0] = 0x103;
        GoOverlappedDoor.NoteFunnelError(ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);

        Assert.AreEqual(0, Count(address));
    }

    // ---- a synchronous success: the packet rule ---------------------------------------------------

    private static unsafe int SynchronousSuccess(uintptr handle, nuint status = 0, nuint hEvent = 0)
    {
        ж<Watch> w = @new<Watch>();
        w.Value.ov.HEvent = hEvent;
        ж<Ov> key = w.of(Watch.Ꮡov);

        uintptr address = GoOverlappedDoor.Submit(key, handle, default);
        Block(address)[0] = status;
        Block(address)[1] = 7;
        GoOverlappedDoor.NoteFunnelError(status == 0 ? 0 : 234);
        GoOverlappedDoor.Submitted(key);

        Assert.AreEqual((nuint)7, w.Value.ov.InternalHigh, "a synchronous completion is copied back at the return");

        return Count(address);
    }

    private static void Associate(uintptr handle, bool skip)
    {
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.NoteAssociated(handle);
        GoOverlappedDoor.NoteCompletionModes(handle, skip ? (byte)1 : (byte)0);
    }

    [TestMethod]
    public void ASynchronousSuccessOnNoPortCountsNone() =>
        Assert.AreEqual(0, SynchronousSuccess(NextHandle()), "LockFileEx on a handle with no port");

    [TestMethod]
    public void ASynchronousSuccessOnAPortCountsOne()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: false);

        Assert.AreEqual(1, SynchronousSuccess(handle));
    }

    [TestMethod]
    public void ASynchronousSuccessThatSkipsThePortCountsNone()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: true);

        Assert.AreEqual(0, SynchronousSuccess(handle), "FILE_SKIP_COMPLETION_PORT_ON_SUCCESS (go-winio)");
    }

    [TestMethod]
    public void AWarningStillQueuesAPacketWhenSuccessSkipsThePort()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: true);

        Assert.AreEqual(1, SynchronousSuccess(handle, status: 0x80000005), "STATUS_BUFFER_OVERFLOW is a warning, not a success");
    }

    [TestMethod]
    public void AnErrorStatusQueuesNoPacket()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: false);

        Assert.AreEqual(0, SynchronousSuccess(handle, status: 0xC0000022));
    }

    [TestMethod]
    public void TheEventLowBitSuppressesThePacket()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: false);

        Assert.AreEqual(0, SynchronousSuccess(handle, hEvent: 0x101));
    }

    [TestMethod]
    public void AClosedHandleForgetsItsPort()
    {
        uintptr handle = NextHandle();
        Associate(handle, skip: false);
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.NoteClosed(handle);

        Assert.AreEqual(0, SynchronousSuccess(handle));
    }

    // ---- the token --------------------------------------------------------------------------------

    [TestMethod]
    public void ATokenPostedTwiceCountsTwo()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);

        uintptr address = GoOverlappedDoor.Post(key);
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.Submitted(key);
        GoOverlappedDoor.Post(key);
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.Submitted(key);

        Assert.AreEqual(2, Count(address));

        DequeueAt(address, out ж<Ov>? first);
        DequeueAt(address, out ж<Ov>? second);

        Assert.IsTrue(key.Equals(first) && key.Equals(second));
        Assert.AreEqual(0, Count(address));
    }

    // ---- the lookups ------------------------------------------------------------------------------

    [TestMethod]
    public void ALookupAnswersOnlyForItsOwnHandle()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        uintptr address = SubmitPending(key, handle);

        Assert.IsTrue(GoOverlappedDoor.TryLookup(w.of(Watch.Ꮡov), handle, out uintptr found));
        Assert.AreEqual((nuint)address, (nuint)found);
        Assert.IsFalse(GoOverlappedDoor.TryLookup(key, NextHandle(), out _), "another handle's lookup is not this record's");
        Assert.AreEqual((nuint)address, (nuint)GoOverlappedDoor.Lookup(key, handle));
    }

    [TestMethod]
    public void ALookupMissPassesThePointerAsItConvertsToday()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);

        Assert.AreEqual((nuint)(uintptr)key, (nuint)GoOverlappedDoor.Lookup(key, NextHandle()));
    }

    [TestMethod]
    public unsafe void AHarvestReleasesOnlyWhenComplete()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        uintptr address = SubmitPending(key, handle);

        GoOverlappedDoor.Lookup(key, handle);
        GoOverlappedDoor.NoteFunnelError(ErrorIoIncomplete);
        GoOverlappedDoor.Harvested(key);

        Assert.AreEqual(1, Count(address), "ERROR_IO_INCOMPLETE releases nothing");

        Block(address)[0] = 0;
        Block(address)[1] = 9;
        GoOverlappedDoor.Lookup(key, handle);
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.Harvested(key);

        Assert.AreEqual(0, Count(address));
        Assert.AreEqual((nuint)9, w.Value.ov.InternalHigh);
    }

    // ---- the refusals -----------------------------------------------------------------------------

    [TestMethod]
    public void AnOverlappedInFlightOnOneHandleIsRefusedOnAnother()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        SubmitPending(key, NextHandle());

        InvalidOperationException thrown = Assert.ThrowsException<InvalidOperationException>(() => GoOverlappedDoor.Submit(key, NextHandle(), default));

        StringAssert.Contains(thrown.Message, "in flight on one handle");
    }

    [TestMethod]
    public void AnIdleRecordIsReboundToAnotherHandle()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr address = SubmitPending(key, NextHandle());
        DequeueAt(address, out _);

        uintptr other = NextHandle();

        Assert.AreEqual((nuint)address, (nuint)SubmitPending(key, other), "count 0: the same block, bound to the new handle");
        Assert.IsTrue(GoOverlappedDoor.TryLookup(key, other, out _));
    }

    [TestMethod]
    public void AnOverlappedThePollerOwnsIsRefused()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        GoAsyncIO.GetOrCreateOperationState(key, static () => new object());

        try
        {
            InvalidOperationException thrown = Assert.ThrowsException<InvalidOperationException>(() => GoOverlappedDoor.Submit(key, NextHandle(), default));

            StringAssert.Contains(thrown.Message, "std poller owns");
        }
        finally
        {
            GoAsyncIO.RemoveOperationState(key);
        }
    }

    [TestMethod]
    public void ThePollerRetiresAnIdleDoorRecordAndRefusesOneInFlight()
    {
        ж<Watch> idle = @new<Watch>();
        ж<Ov> idleKey = idle.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        int before = LiveBlocks();

        uintptr address = SubmitPending(idleKey, handle);
        DequeueAt(address, out _);

        GoAsyncIO.GetOrBindOperationState(idleKey, 1, 'r', static () => new object());

        try
        {
            Assert.IsFalse(GoOverlappedDoor.TryLookup(idleKey, handle, out _), "the idle door record is retired");
            Assert.AreEqual(before, LiveBlocks(), "and its block freed");
        }
        finally
        {
            GoAsyncIO.RemoveOperationState(idleKey);
        }

        ж<Watch> busy = @new<Watch>();
        ж<Ov> busyKey = busy.of(Watch.Ꮡov);
        SubmitPending(busyKey, NextHandle());

        InvalidOperationException thrown = Assert.ThrowsException<InvalidOperationException>(() =>
            GoAsyncIO.GetOrBindOperationState(busyKey, 2, 'r', static () => new object()));

        StringAssert.Contains(thrown.Message, "still has in flight");
        Assert.IsFalse(GoAsyncIO.TryGetOperationState(busyKey, out _));
    }

    // ---- collection -------------------------------------------------------------------------------

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static uintptr SubmitAndDrop(bool pending, out WeakReference root)
    {
        ж<Watch> w = @new<Watch>();
        root = new WeakReference(w);
        ж<Ov> key = w.of(Watch.Ꮡov);

        uintptr address = GoOverlappedDoor.Submit(key, NextHandle(), default, new object());
        GoOverlappedDoor.NoteFunnelError(pending ? ErrorIoPending : ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);

        return address;
    }

    private static void CollectFully()
    {
        for (int i = 0; i < 3; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }
    }

    [TestMethod]
    public void AnIdleRecordGoesWithItsGoValue()
    {
        uintptr address = SubmitAndDrop(pending: false, out WeakReference root);
        CollectFully();

        Assert.IsFalse(root.IsAlive, "the door's table must not keep the Go value alive");
        Assert.AreEqual(-1, Count(address), "an idle record's block is freed with it");
    }

    [TestMethod]
    public void ARecordCollectedWithAPacketOwedParksItsBlockUntilThatDequeue()
    {
        uintptr address = SubmitAndDrop(pending: true, out WeakReference root);
        CollectFully();

        Assert.IsFalse(root.IsAlive, "fsnotify's Close and Remove drop the watch with the aborted packet still queued");
        Assert.AreEqual(1, Count(address), "the block is parked: the kernel may still write its status word");

        DequeueAt(address, out ж<Ov>? dequeued);

        Assert.IsTrue(dequeued is null || dequeued.IsNilPointer, "the parked packet's dequeue answers nil");
        Assert.AreEqual(-1, Count(address), "and frees the block");
    }

    // ---- a queued call that returns success (P3 close-check item 1) -------------------------------

    // ReadDirectoryChangesW with an OVERLAPPED returns nonzero when the read is QUEUED, so the funnel's
    // last error stays 0 while kernelbase's STATUS_PENDING sits in Internal. Measured on Windows at
    // 3bb37ce813: error 0, status 0x103, count before 0, 3 of 3 (WindowsIocpContainerOf).
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static unsafe WeakReference SubmitQueued(ж<Ov> key, uintptr handle, nuint status)
    {
        object buffer = new();
        uintptr address = GoOverlappedDoor.Submit(key, handle, default, buffer);

        if (status != nuint.MaxValue)
            Block(address)[0] = status;

        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.Submitted(key);
        return new WeakReference(buffer);
    }

    [TestMethod]
    public void AQueuedCallThatReturnsSuccessCountsOneAndHoldsItsBuffer()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        WeakReference held = SubmitQueued(key, handle, 0x103);
        uintptr address = GoOverlappedDoor.Lookup(key, handle);
        CollectFully();

        Assert.AreEqual(1, Count(address), "a queued read is in flight: its packet will come");
        Assert.IsTrue(held.IsAlive, "and its buffer is held until that packet");

        DequeueAt(address, out ж<Ov>? dequeued);
        CollectFully();

        Assert.IsTrue(key.Equals(dequeued));
        Assert.AreEqual(0, Count(address));
        Assert.IsFalse(held.IsAlive, "at zero the retains go");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void AQueuedCallThatLeftTheSentinelCountsOne()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        SubmitQueued(key, handle, nuint.MaxValue);
        uintptr address = GoOverlappedDoor.Lookup(key, handle);

        Assert.AreEqual(1, Count(address), "a success that left the status word unwritten is counted, never dropped");
        GC.KeepAlive(w);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static uintptr SubmitQueuedAndDrop(out WeakReference root)
    {
        ж<Watch> w = @new<Watch>();
        root = new WeakReference(w);
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        SubmitQueued(key, handle, 0x103);

        // TryLookup, not Lookup: a Lookup's ticket would hold the record on this thread until its next door call.
        GoOverlappedDoor.TryLookup(key, handle, out uintptr address);
        return address;
    }

    [TestMethod]
    public void AQueuedCallDroppedInFlightParksItsBlock()
    {
        uintptr address = SubmitQueuedAndDrop(out WeakReference root);
        CollectFully();

        Assert.IsFalse(root.IsAlive);
        Assert.AreEqual(1, Count(address), "fsnotify's Remove: the queued read's block is parked, not freed");

        DequeueAt(address, out ж<Ov>? dequeued);

        Assert.IsTrue(dequeued is null || dequeued.IsNilPointer);
        Assert.AreEqual(-1, Count(address));
    }

    [TestMethod]
    public unsafe void AQueuedCallWhileOneIsInFlightCountsOne()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        uintptr address = SubmitPending(key, handle);
        Associate(handle, skip: true);

        // A completed status in the word, so only the count-before leg can count this call.
        uintptr again = GoOverlappedDoor.Submit(key, handle, default);
        Block(again)[0] = 0;
        GoOverlappedDoor.NoteFunnelError(0);
        GoOverlappedDoor.Submitted(key);

        Assert.AreEqual(2, Count(address), "with one in flight the status word is not this call's, so a success counts whatever the modes say");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public unsafe void AFailedCallWhileOneIsInFlightCountsNothing()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        Associate(handle, skip: false);
        uintptr address = SubmitPending(key, handle);

        // A completed status in the word: without the count-before leg this would read as a synchronous completion on a port.
        uintptr again = GoOverlappedDoor.Submit(key, handle, default);
        Block(again)[0] = 0;
        GoOverlappedDoor.NoteFunnelError(ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);

        Assert.AreEqual(1, Count(address), "a call that failed with one in flight issued nothing");
        GC.KeepAlive(w);
    }

    // ---- a freed block's address (P3 close-check item 2) -------------------------------------------

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static uintptr SubmitIdleAndDrop()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr address = GoOverlappedDoor.Submit(key, NextHandle(), default);
        GoOverlappedDoor.NoteFunnelError(ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);

        return address;
    }

    [TestMethod]
    public void AStalePacketForAFreedBlockAnswersNilAndTouchesNoOtherRecord()
    {
        // Sixteen dropped records, as P3's probe made them: their blocks are freed with them.
        uintptr[] freed = new uintptr[16];

        for (int i = 0; i < freed.Length; i++)
            freed[i] = SubmitIdleAndDrop();

        CollectFully();

        // New records with reads in flight: none may take a freed block's address while a stale
        // packet for it can still arrive.
        ж<Watch>[] live = new ж<Watch>[16];
        uintptr[] liveAddresses = new uintptr[16];

        for (int i = 0; i < live.Length; i++)
        {
            live[i] = @new<Watch>();
            liveAddresses[i] = SubmitPending(live[i].of(Watch.Ꮡov), NextHandle());
        }

        foreach (uintptr address in freed)
        {
            CollectionAssert.DoesNotContain(liveAddresses, address, "a freed block's address is not handed out again while it is quarantined");

            DequeueAt(address, out ж<Ov>? stale);

            Assert.IsTrue(stale is null || stale.IsNilPointer, "a stale packet for a freed block answers nil");
        }

        foreach (uintptr address in liveAddresses)
            Assert.AreEqual(1, Count(address), "and touches no live record");

        GC.KeepAlive(live);
    }

    // ---- the quarantine's length ---------------------------------------------------------------------

    private static object Gate => typeof(GoOverlappedDoor).GetField("s_gate", BindingFlags.NonPublic | BindingFlags.Static)!.GetValue(null)!;

    private static object StateOf(uintptr address)
    {
        FieldInfo map = typeof(GoOverlappedDoor).GetField("s_byAddress", BindingFlags.NonPublic | BindingFlags.Static)!;
        return ((IDictionary)map.GetValue(null)!)[(nuint)address]!;
    }

    // What ~Record does for an idle record, under the door's gate.
    private static void FreeBlockOf(object state)
    {
        MethodInfo free = typeof(GoOverlappedDoor).GetMethod("FreeBlock", BindingFlags.NonPublic | BindingFlags.Static)!;

        lock (Gate)
            free.Invoke(null, [state]);
    }

    // How many records the door keeps on the root of the record that owns state.
    private static int RecordsOnRootOf(object state)
    {
        object weak = state.GetType().GetField("Record")!.GetValue(state)!;
        object?[] target = [null];
        weak.GetType().GetMethod("TryGetTarget")!.Invoke(weak, target);
        object root = target[0]!.GetType().GetProperty("RootObject")!.GetValue(target[0])!;
        object table = typeof(GoOverlappedDoor).GetField("s_roots", BindingFlags.NonPublic | BindingFlags.Static)!.GetValue(null)!;
        object?[] found = [root, null];

        return (bool)table.GetType().GetMethod("TryGetValue")!.Invoke(table, found)! ? ((ICollection)found[1]!).Count : 0;
    }

    private static uintptr SubmitIdle(ж<Watch> w)
    {
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr address = GoOverlappedDoor.Submit(key, NextHandle(), default);
        GoOverlappedDoor.NoteFunnelError(ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);

        return address;
    }

    [TestMethod]
    public void ATombstoneLastsSixtyFourFrees()
    {
        CollectFully();

        ж<Watch>[] values = new ж<Watch>[65];

        for (int i = 0; i < values.Length; i++)
            values[i] = @new<Watch>();

        uintptr first = SubmitIdle(values[0]);
        FreeBlockOf(StateOf(first));

        for (int i = 1; i < 64; i++)
            FreeBlockOf(StateOf(SubmitIdle(values[i])));

        DequeueAt(first, out ж<Ov>? stale);

        Assert.IsTrue(stale is null || stale.IsNilPointer, "after 63 later frees the first block is still a tombstone");

        FreeBlockOf(StateOf(SubmitIdle(values[64])));
        DequeueAt(first, out ж<Ov>? released);

        Assert.IsFalse(released is null || released.IsNilPointer, "the 64th later free returns it to the allocator, and its address passes through as it converts today");
        GC.KeepAlive(values);
    }

    // ---- a record found after its finalizer (P3 close-check item 4) --------------------------------

    [TestMethod]
    public void ARecordWhoseBlockWasFreedIsNotFoundAgain()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        uintptr address = GoOverlappedDoor.Submit(key, handle, default);
        GoOverlappedDoor.NoteFunnelError(ErrorAccessDenied);
        GoOverlappedDoor.Submitted(key);
        object state = StateOf(address);

        // What ~Record leaves for an idle record when Go hands the object back (runtime.SetFinalizer).
        FreeBlockOf(state);

        Assert.IsFalse(GoOverlappedDoor.TryLookup(key, handle, out _), "a record whose block is freed answers no lookup");
        Assert.AreEqual(0, RecordsOnRootOf(state), "and is dropped from its root");

        uintptr again = GoOverlappedDoor.Submit(key, handle, default);
        GoOverlappedDoor.NoteFunnelError(ErrorIoPending);
        GoOverlappedDoor.Submitted(key);

        Assert.AreNotEqual((nuint)address, (nuint)again, "a resubmit takes a new block");
        Assert.AreEqual(1, Count(again));
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void ARecordWhoseBlockWasParkedIsNotFoundAgain()
    {
        ж<Watch> w = @new<Watch>();
        ж<Ov> key = w.of(Watch.Ꮡov);
        uintptr handle = NextHandle();
        uintptr address = SubmitPending(key, handle);

        // What ~Record leaves when Go hands the object back (runtime.SetFinalizer resurrects it).
        FieldInfo map = typeof(GoOverlappedDoor).GetField("s_byAddress", BindingFlags.NonPublic | BindingFlags.Static)!;
        object state = ((IDictionary)map.GetValue(null)!)[(nuint)address]!;
        state.GetType().GetField("Parked")!.SetValue(state, true);

        Assert.IsFalse(GoOverlappedDoor.TryLookup(key, handle, out _), "a parked record answers no lookup");
        Assert.AreEqual(0, RecordsOnRootOf(state), "and is dropped from its root");

        uintptr again = GoOverlappedDoor.Submit(key, handle, default);
        GoOverlappedDoor.NoteFunnelError(ErrorIoPending);
        GoOverlappedDoor.Submitted(key);

        Assert.AreNotEqual((nuint)address, (nuint)again, "a resubmit takes a new block, never the parked one");
        Assert.AreEqual(1, Count(again));
        GC.KeepAlive(w);
    }
}
