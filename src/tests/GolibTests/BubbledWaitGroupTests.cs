using System;
using System.Diagnostics;
using System.IO;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.Win32.SafeHandles;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using sync = go.sync_package;

namespace GolibTests;

/// <summary>
/// Go 1.26's WaitGroup inside a synctest bubble (sync/waitgroup.go): an
/// Add from a bubble associates the WaitGroup with it, so a Wait from that bubble parks durably with
/// Go's <c>sync.WaitGroup.Wait (durable)</c> and counts idle, while a WaitGroup added outside the bubble
/// does not; the two fatal texts of a WaitGroup used across bubbles; the zero-count Wait that
/// disassociates; and Go 1.25's <c>WaitGroup.Go</c>.
/// </summary>
[TestClass]
public class BubbledWaitGroupTests
{
    private const int TimeoutMs = 30000;

    private const string MultipleBubbles = "sync: WaitGroup.Add called from multiple synctest bubbles";
    private const string InsideAndOutside = "sync: WaitGroup.Add called from inside and outside synctest bubble";

    private static ж<sync.WaitGroup> NewWaitGroup()
    {
        heap(new sync.WaitGroup(), out ж<sync.WaitGroup> box);
        return box;
    }

    // Runs body on a goroutine and waits for it; what escaped comes out, the asserting stays here.
    private static Exception? OnGoroutine(Action body)
    {
        Exception? escaped = null;
        using ManualResetEventSlim done = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                body();
            }
            catch (Exception ex)
            {
                escaped = ex;
            }
            finally
            {
                done.Set();
            }
        });

        Assert.IsTrue(done.Wait(TimeoutMs), "the goroutine never finished");
        return escaped;
    }

    private static void AssertNoFailure(Exception? escaped) =>
        Assert.IsNull(escaped, $"escaped: {escaped}");

    // Runs body as a bubble's root. What it throws is caught there and returned: a root goroutine that
    // throws ends the test host, as an unrecovered goroutine panic ends a Go program, so a red run (the
    // seat's WaitGroup absent) would take every later test down with it instead of failing each by name.
    private static Exception? InBubble(Action body)
    {
        Exception? thrown = null;

        Exception? escaped = OnGoroutine(() => SyncTestBubble.Run(() =>
        {
            try
            {
                body();
            }
            catch (Exception ex)
            {
                thrown = ex;
            }
        }));

        return thrown ?? escaped;
    }

    [TestMethod]
    public void AWaitOnAWaitGroupAddedInTheBubbleIsDurable()
    {
        WaitReason parkedWith = default;

        AssertNoFailure(InBubble(() =>
        {
            ж<sync.WaitGroup> wg = NewWaitGroup();
            Goroutine? waiter = null;
            wg.Add(1);

            Goroutine.Start(() =>
            {
                Volatile.Write(ref waiter, Goroutine.Current);
                wg.Wait();
            });

            // Returns only once every member is durably blocked: the waiter's Wait must count.
            SyncTestBubble.Wait();
            parkedWith = Volatile.Read(ref waiter)!.Reason;

            wg.Done();
        }));

        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, parkedWith);
        Assert.AreEqual("sync.WaitGroup.Wait (durable)", WaitReasons.Text(parkedWith));
    }

    [TestMethod]
    public void AWaitOnAWaitGroupAddedOutsideIsNotDurable()
    {
        ж<sync.WaitGroup> wg = NewWaitGroup();
        wg.Add(1);   // from no bubble: never associated

        Goroutine? waiter = null;
        int waitReturned = 0;
        Exception? escaped = null;
        using ManualResetEventSlim done = new(false);

        Goroutine.Start(() =>
        {
            try
            {
                SyncTestBubble.Run(() =>
                {
                    Goroutine.Start(() =>
                    {
                        Volatile.Write(ref waiter, Goroutine.Current);
                        wg.Wait();
                    });

                    SyncTestBubble.Wait();
                    Interlocked.Exchange(ref waitReturned, 1);
                });
            }
            catch (Exception ex)
            {
                escaped = ex;
            }
            finally
            {
                done.Set();
            }
        });

        // Observed first and asserted last: the Done below must run whatever was seen, or a failing run
        // would leave the member parked and the bubble open past the test.
        bool parked = SpinWait.SpinUntil(() => Volatile.Read(ref waiter)?.State == GoroutineState.Parked, TimeoutMs);
        Thread.Sleep(500);
        int returnedEarly = Volatile.Read(ref waitReturned);
        WaitReason parkedWith = Volatile.Read(ref waiter)?.Reason ?? default;

        wg.Done();   // from no bubble, on a WaitGroup no bubble added to: no fatal
        bool finished = done.Wait(TimeoutMs);

        Assert.IsTrue(parked, "the waiter never parked");
        Assert.AreEqual(0, returnedEarly, "synctest.Wait returned while a member waited on a WaitGroup added outside the bubble");
        Assert.AreEqual(WaitReason.SyncWaitGroupWait, parkedWith);
        Assert.IsTrue(finished, "the bubble never finished");
        AssertNoFailure(escaped);
    }

    // Add's three fatals end the process, so each runs in a CHILD: the parent re-runs this assembly's test host on one
    // method, and reads the report from a crash-output file (BackstopCrashOutputTests says why not from stderr).
    private const string FatalVariable = "GO2CS_TEST_WGBUBBLE_FATAL";
    private const string FatalFileVariable = "GO2CS_TEST_WGBUBBLE_FILE";

    // Added to the crash-output file's name: the file that says the first Add passed. A file of its own, because on
    // Unix a write at an offset leaves the crash output's position where it was, and the report would write over it.
    private const string FirstAddSuffix = ".first";

    // The crash output's handle, rooted for the child's life.
    private static SafeFileHandle? s_crashOutput;

    // The CHILD. Run on its own it does nothing.
    [TestMethod]
    public void ChildAddsToAWaitGroupAcrossBubbles()
    {
        string? kind = Environment.GetEnvironmentVariable(FatalVariable);

        if (string.IsNullOrEmpty(kind))
            return;

        string path = Environment.GetEnvironmentVariable(FatalFileVariable)!;
        s_crashOutput = File.OpenHandle(path, FileMode.Create, FileAccess.Write, FileShare.ReadWrite);
        CrashReport.SetCrashOutputFd(unchecked((nuint)(nint)s_crashOutput.DangerousGetHandle()));

        ж<sync.WaitGroup> wg = NewWaitGroup();
        Action add = () => wg.Add(1);

        // The first Add must pass: a fatal there would give the parent the right text for the wrong call.
        AssertNoFailure(kind == "outside-then-inside" ? OnGoroutine(add) : InBubble(add));
        File.WriteAllText(path + FirstAddSuffix, "first Add passed");
        Exception? escaped = kind == "inside-then-outside" ? OnGoroutine(add) : InBubble(add);
        Assert.Fail($"the second Add did not end the process: {escaped}");
    }

    // From a second bubble, whether or not the first has ended.
    [TestMethod]
    public void AnAddFromASecondBubbleIsFatal() => AssertFatal("two-bubbles", MultipleBubbles);

    // From outside, on a WaitGroup a bubble added to: the flag is set and the caller is in no bubble.
    [TestMethod]
    public void AnAddFromOutsideAfterOneInABubbleIsFatal() => AssertFatal("inside-then-outside", InsideAndOutside);

    // From a bubble, on a WaitGroup already counting from outside: the state was not zero and had no flag.
    [TestMethod]
    public void AnAddInABubbleAfterOneFromOutsideIsFatal() => AssertFatal("outside-then-inside", InsideAndOutside);

    private static void AssertFatal(string kind, string text)
    {
        string path = Path.Combine(Path.GetTempPath(), $"go2cs-wgbubble-{Guid.NewGuid():N}.out");
        string filter = $"FullyQualifiedName={typeof(BubbledWaitGroupTests).FullName}.{nameof(ChildAddsToAWaitGroupAcrossBubbles)}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(BubbledWaitGroupTests).Assembly.Location, "--filter", filter])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment[FatalVariable] = kind;
        start.Environment[FatalFileVariable] = path;

        try
        {
            using Process process = Process.Start(start)!;
            Task<string> stdout = process.StandardOutput.ReadToEndAsync();
            Task<string> stderr = process.StandardError.ReadToEndAsync();

            if (!process.WaitForExit(180_000))
            {
                process.Kill(entireProcessTree: true);
                Assert.Fail("the child did not finish in 180 s");
            }

            string child = stdout.Result + stderr.Result;
            string report = File.Exists(path) ? File.ReadAllText(path) : "";
            Assert.AreNotEqual(0, process.ExitCode, $"the second Add should have ended the process:\n{child}");
            Assert.IsTrue(File.Exists(path + FirstAddSuffix), $"the first Add did not pass:\n{child}");
            StringAssert.StartsWith(report, $"fatal error: {text}", $"the child:\n{child}");
        }
        finally
        {
            File.Delete(path);
            File.Delete(path + FirstAddSuffix);
        }
    }

    // Whether wg is associated with the calling goroutine's bubble.
    private static bool AssociatedHere(ж<sync.WaitGroup> wg) => SyncTestAssociations.IsAssociated(wg, SyncTestBubble.Current!);

    [TestMethod]
    public void AZeroCountWaitInTheBubbleDisassociates()
    {
        ж<sync.WaitGroup> kept = NewWaitGroup();
        ж<sync.WaitGroup> released = NewWaitGroup();
        bool keptHere = false, releasedHere = true;

        AssertNoFailure(InBubble(() =>
        {
            kept.Add(1);
            kept.Done();
            keptHere = AssociatedHere(kept);

            released.Add(1);
            released.Done();
            released.Wait();   // zero count, no waiter: Go 1.26 disassociates here
            releasedHere = AssociatedHere(released);
        }));

        // The control: without the Wait the association outlives the count, as Go's special does.
        Assert.IsTrue(keptHere, "an Add from a bubble recorded no association");
        Assert.IsFalse(releasedHere, "a zero-count Wait left the WaitGroup associated");

        // And it can be reused from another bubble without Go's fatal.
        AssertNoFailure(InBubble(() => { released.Add(1); released.Done(); }));
    }

    // Wait's twin keeps the Go 1.25 rule (docs/phase4/DESIGN-mn-waitgroup-twin.md): a zero-count wait with no waiter
    // left disassociates. This process runs with the scheduler off, so the twin answers on its plain path; the twin's own
    // zero-count return on a carrier is WaitGroupTwinTests' child row.
    [TestMethod]
    public void AZeroCountWaitTwinInTheBubbleDisassociates()
    {
        ж<sync.WaitGroup> released = NewWaitGroup();
        bool before = false, after = true;
        bool completed = false;

        AssertNoFailure(InBubble(() =>
        {
            released.Add(1);
            released.Done();
            before = AssociatedHere(released);

            GoTask task = released.Waitꞏtwin();   // zero count, no waiter
            completed = task.GetAwaiter().IsCompleted;
            task.GetAwaiter().GetResult();
            after = AssociatedHere(released);
        }));

        Assert.IsTrue(before, "an Add from a bubble recorded no association");
        Assert.IsTrue(completed, "a zero count returns a completed task");
        Assert.IsFalse(after, "a zero-count Wait twin left the WaitGroup associated");
        AssertNoFailure(InBubble(() => { released.Add(1); released.Done(); }));
    }

    // Exactly a converted package-level variable's shape: `internal static ж<T> ᏑX = new StaticBox<T>(...)`.
    private static readonly ж<sync.WaitGroup> ᏑpackageLevelWaitGroup = new StaticBox<sync.WaitGroup>(default(sync.WaitGroup));

    // A package-level struct holding a WaitGroup: `&holder.WG` is a field view whose source is the static box.
    private struct WaitGroupHolder
    {
        public nint Before;
        public sync.WaitGroup WG;
    }

    private static readonly ж<WaitGroupHolder> ᏑpackageLevelHolder = new StaticBox<WaitGroupHolder>(default(WaitGroupHolder));

    private static readonly FieldRefFunc<sync.WaitGroup> s_holderWaitGroup = static p => ref ((ж<WaitGroupHolder>)p).Value.WG;

    // Go answers Unbubbled for a package-level WaitGroup, because it is outside every heap span
    // (runtime/synctest.go:383-386): Go records no association, and its Wait is NOT durable, so synctest.Wait
    // would not return while a member waits on it. The converted global's box is a StaticBox, so golib answers
    // the same. Until the package-level box marker (BOARD 2026-10-15), a global was boxed as heap storage and
    // this test stated the opposite (GoLeavesAPackageLevelWaitGroupUnbubbled_HereItIsAssociated). Go's two
    // fatals cannot fire for a global either, since it never carries the bubble flag.
    [TestMethod]
    public void APackageLevelWaitGroupIsUnbubbled_AsInGo() =>
        AssertUnbubbled(ᏑpackageLevelWaitGroup, "a package-level WaitGroup");

    // A field of a package-level variable is outside the heap too, and its view answers through its source.
    [TestMethod]
    public void AFieldOfAPackageLevelVariableIsUnbubbled_AsInGo() =>
        AssertUnbubbled(ᏑpackageLevelHolder.of(s_holderWaitGroup), "a WaitGroup field of a package-level variable");

    private static void AssertUnbubbled(ж<sync.WaitGroup> wg, string what)
    {
        WaitReason parkedWith = default;
        bool recorded = true, flagged = true;
        bool parked = false;

        AssertNoFailure(InBubble(() =>
        {
            Goroutine? waiter = null;
            wg.Add(1);
            recorded = AssociatedHere(wg);
            flagged = (WaitGroupWords.State(wg) & WaitGroupWords.BubbleFlag) != 0;

            Goroutine.Start(() =>
            {
                Volatile.Write(ref waiter, Goroutine.Current);
                wg.Wait();
            });

            // Not SyncTestBubble.Wait: Go's would not return, because the waiter's Wait is not durable for a
            // package-level WaitGroup. The waiter's park reason is read directly instead.
            parked = SpinWait.SpinUntil(() =>
                Volatile.Read(ref waiter)?.Reason is WaitReason.SyncWaitGroupWait or WaitReason.SynctestWaitGroupWait, TimeoutMs);

            parkedWith = Volatile.Read(ref waiter)!.Reason;

            wg.Done();   // releases the waiter
        }));

        Assert.IsTrue(parked, $"{what}: the waiter never parked");
        Assert.IsFalse(recorded || flagged, $"{what} was associated with the bubble; Go leaves it Unbubbled");
        Assert.AreEqual(WaitReason.SyncWaitGroupWait, parkedWith, $"{what}: its Wait parked as durable inside the bubble; Go's is not");
        Assert.AreEqual(0UL, WaitGroupWords.State(wg), $"{what}: its state word is zero after its count drained");
    }

    [TestMethod]
    public void GoRunsFAndRemovesTheTask()
    {
        ж<sync.WaitGroup> wg = NewWaitGroup();
        int ran = 0;

        AssertNoFailure(OnGoroutine(() =>
        {
            for (int i = 0; i < 4; i++)
                wg.Go(() => Interlocked.Increment(ref ran));

            wg.Wait();
        }));

        Assert.AreEqual(4, Volatile.Read(ref ran));
    }

    [TestMethod]
    public void GoCallsDoneWhenFEndsInGoexit()
    {
        ж<sync.WaitGroup> wg = NewWaitGroup();

        // Go's deferred Done runs on Goexit; a lost Done would leave this Wait parked forever.
        AssertNoFailure(OnGoroutine(() =>
        {
            wg.Go(() => throw new GoexitException());
            wg.Wait();
        }));
    }

    [TestMethod]
    public void GoInsideTheBubbleWaitsDurably()
    {
        int ran = 0;

        AssertNoFailure(InBubble(() =>
        {
            ж<sync.WaitGroup> wg = NewWaitGroup();
            channel<int> gate = new(0);

            wg.Go(() => { gate.Receive(); Interlocked.Increment(ref ran); });

            // Both members durably blocked: the task on a bubbled channel, nothing else running.
            SyncTestBubble.Wait();
            gate.Send(1);
            wg.Wait();
        }));

        Assert.AreEqual(1, Volatile.Read(ref ran));
    }

    // The lifetime rows: which memory a WaitGroup's bubble record belongs to. As a Go program run with go1.26.12 (three
    // tests of testing/synctest), each Wait below lets the bubble go idle.

    private struct Owner
    {
        public long Name;
        public sync.WaitGroup Group;

        public static ref sync.WaitGroup ᏑGroup(ref Owner o) => ref o.Group;
    }

    // Waits on wg from a goroutine of the bubble, lets the bubble go idle, releases it, and answers what the wait parked with.
    private static WaitReason ParkedOn(ж<sync.WaitGroup> wg, Action release)
    {
        Goroutine? waiter = null;
        channel<int> back = new(1);

        Goroutine.Start(() =>
        {
            Volatile.Write(ref waiter, Goroutine.Current);
            wg.Wait();
            back.Send(1);
        });

        SyncTestBubble.Wait();
        WaitReason parked = Volatile.Read(ref waiter)!.Reason;
        release();
        back.Receive();
        return parked;
    }

    [TestMethod]
    public void AGrownSliceAndItsOldArrayEachHaveTheirOwnWaitGroup()
    {
        WaitReason moved = default, old = default, second = default;

        AssertNoFailure(InBubble(() =>
        {
            slice<sync.WaitGroup> groups = new(1, 1);
            Ꮡ(groups, 0).Add(1);
            ж<sync.WaitGroup> before = Ꮡ(groups, 0);
            groups = append(groups, new sync.WaitGroup());

            Ꮡ(groups, 0).Add(1);   // the copy has the count and the flag, and takes a record of its own
            moved = ParkedOn(Ꮡ(groups, 0), () => Ꮡ(groups, 0).Add(-2));
            old = ParkedOn(before, before.Done);

            Ꮡ(groups, 1).Add(1);
            second = ParkedOn(Ꮡ(groups, 1), () => Ꮡ(groups, 1).Done());
        }));

        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, moved, "the moved element");
        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, old, "the element of the old array");
        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, second, "the appended element");
    }

    [TestMethod]
    public void AStructCopiedBeforeAndAfterItsFirstUseHasAWaitGroupOfItsOwn()
    {
        WaitReason first = default, early = default, late = default;

        AssertNoFailure(InBubble(() =>
        {
            heap(default(Owner), out ж<Owner> a);
            heap(a.Value, out ж<Owner> b);   // before the first use
            a.of(Owner.ᏑGroup).Add(1);
            heap(a.Value, out ж<Owner> c);   // after it: one on the count, the flag set, no record

            b.of(Owner.ᏑGroup).Add(1);
            c.of(Owner.ᏑGroup).Add(1);

            first = ParkedOn(a.of(Owner.ᏑGroup), () => a.of(Owner.ᏑGroup).Done());
            early = ParkedOn(b.of(Owner.ᏑGroup), () => b.of(Owner.ᏑGroup).Done());
            late = ParkedOn(c.of(Owner.ᏑGroup), () => c.of(Owner.ᏑGroup).Add(-2));
        }));

        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, first, "the original");
        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, early, "the copy made before the first use");
        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, late, "the copy made after it");
    }

    [TestMethod]
    public void AWaitGroupIsCollectedWhileItsBubbleStillRuns()
    {
        const int Count = 100;
        int left = Count;
        WaitReason next = default;

        AssertNoFailure(InBubble(() =>
        {
            WeakReference[] dropped = Drop();

            for (int i = 0; i < 3; i++)
            {
                GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
                GC.WaitForPendingFinalizers();
            }

            left = Array.FindAll(dropped, reference => reference.IsAlive).Length;

            // Later groups take the memory; none may meet a record that is not its own.
            for (int i = 0; i < 1000; i++)
            {
                ж<sync.WaitGroup> later = NewWaitGroup();
                later.Add(1);
                later.Done();
                later.Wait();
            }

            ж<sync.WaitGroup> last = NewWaitGroup();
            last.Add(1);
            next = ParkedOn(last, last.Done);
        }));

        Assert.AreEqual(0, left, "WaitGroups the bubble still kept");
        Assert.AreEqual(WaitReason.SynctestWaitGroupWait, next, "a WaitGroup made after them");

        [MethodImpl(MethodImplOptions.NoInlining)]
        static WeakReference[] Drop()
        {
            WeakReference[] references = new WeakReference[Count];

            for (int i = 0; i < Count; i++)
            {
                heap(default(Owner), out ж<Owner> owner);
                owner.of(Owner.ᏑGroup).Add(1);   // counted, associated, and never waited on
                references[i] = new WeakReference(owner);
            }

            return references;
        }
    }
}
