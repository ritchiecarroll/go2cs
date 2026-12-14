using System.Diagnostics;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// I9-NILPTR-DIMS: the two golib carriers a nil or empty value needs to keep its array lengths. A nil
/// <c>*[N]T</c> and an empty <c>map[K][N]T</c> have no value to measure N from, so the converter hands N in.
/// </summary>
/// <remarks>
/// <c>OrTypedNil(dims)</c> is the empty-interface boundary for a pointer whose nil may have come from a
/// producer that stamped nothing (a field, an element, a map miss). <c>WithMapElemDims</c> and
/// <c>WithMapKeyDims</c> record the lengths on the map's store where the map is created. Each row carries
/// a control: the same value without the carrier answers what the converter emitted before the fix.
/// </remarks>
[TestClass]
public class NilPtrArrayDimsProducerTests
{
    // A JIT-optimizer-disabled (Debug) build of the CALLER pays 72 B for every constant span literal it passes, the
    // converter's `OrTypedNil(2L, 3L, 4L)` and `[2L]` included, whatever the callee does: measured with a callee
    // that returns a static object, and [MethodImpl(AggressiveOptimization)] does not change it (P2-NIL-DIMS-ALLOC).
    // Release reads 0 at the same call. The allocation guards below report INCONCLUSIVE there, never green and never
    // red, when GolibTests or golib is such a build. The NamedSliceLenCapAllocationTests precedent; run
    // dotnet test -c Release for the live guard.
    private static void RequireOptimizedMeasurement()
    {
        foreach (Assembly assembly in new[] { typeof(NilPtrArrayDimsProducerTests).Assembly, typeof(slice<nint>).Assembly })
        {
            if (assembly.GetCustomAttribute<DebuggableAttribute>()?.IsJITOptimizerDisabled == true)
            {
                Assert.Inconclusive($"{assembly.GetName().Name} is a JIT-optimizer-disabled (Debug) build: a constant " +
                    "span literal costs 72 B per call there, so this allocation guard measures nothing; " +
                    "run dotnet test -c Release for the live guard");
            }
        }
    }

    /// <summary>
    /// A plain C# null, which is what a struct field or slice element of type <c>ж&lt;array&lt;T&gt;&gt;</c>
    /// holds until written, reaches reflect as Go's <c>*[4]int32</c> when the boundary names 4.
    /// </summary>
    [TestMethod]
    public void ANullPointerAtTheBoundaryAnswersTheLengthsItIsHanded()
    {
        ж<array<int>>? field = null;

        Assert.AreEqual((nint)4, reflect.TypeOf(field.OrTypedNil(4L)).Elem().Len(),
            "the boundary must hand the nil its length, as Go's typed nil carries it");
        bool refused = false;

        try
        {
            _ = reflect.TypeOf(field.OrTypedNil()).Elem().Len();
        }
        catch (System.Exception)
        {
            refused = true;
        }

        Assert.IsTrue(refused, "the control: with no lengths Len refuses, the defect the carrier closes");
    }

    /// <summary>
    /// The language's NilBox, which a zero <c>ж&lt;T&gt;</c> may already hold, is replaced the same way; and a
    /// live box passes through unchanged, so a non-nil pointer is never rewritten.
    /// </summary>
    [TestMethod]
    public void TheNilBoxIsReplacedAndALiveBoxPassesThrough()
    {
        ж<array<int>> nilBox = go.ж<array<int>>.NilBox;
        ж<array<int>> live = new StandardBox<array<int>>(new array<int>(2));

        CollectionAssert.AreEqual(new nint[] { 3, 2 }, GoReflect.PointeeArrayDims(nilBox.OrTypedNil(3L, 2L)),
            "nested lengths are handed down outermost first");
        Assert.AreSame(live, live.OrTypedNil(5L), "a live pointer must come back as itself");
    }

    /// <summary>
    /// The boundary runs on every pointer that crosses into <c>any</c>, most of them live (net/http puts a pooled
    /// <c>*[N]byte</c> back on every write), so passing the lengths must cost a live pointer nothing. The
    /// <c>params long[]</c> form allocates an array per call; one and two lengths bind fixed-arity overloads.
    /// </summary>
    [TestMethod]
    public void ALivePointerCrossesWithoutAllocating()
    {
        ж<array<byte>> live = new StandardBox<array<byte>>(new array<byte>(1024));
        object? last = live.OrTypedNil(1024L);
        last = live.OrTypedNil(32L, 32L);

        long before = System.GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 1000; i++)
        {
            last = live.OrTypedNil(1024L);
            last = live.OrTypedNil(32L, 32L);
        }

        long allocated = System.GC.GetAllocatedBytesForCurrentThread() - before;

        Assert.AreSame(live, last);
        Assert.AreEqual(0L, allocated, "a live pointer crossing the boundary must not allocate");
    }

    /// <summary>
    /// The variable-arity forms cost a live pointer nothing either: three lengths, and a map key's lengths beside
    /// the element's, ride spans the call builds on the stack, so only a nil copies them out (P2-E2-ALLOC, the
    /// pointer arm of the container fix).
    /// </summary>
    [TestMethod]
    public void ALivePointerWithMoreLengthsOrAKeyCrossesWithoutAllocating()
    {
        RequireOptimizedMeasurement();

        ж<array<byte>> live = new StandardBox<array<byte>>(new array<byte>(24));
        object? last = live.OrTypedNil(2L, 3L, 4L);
        last = live.OrTypedNilKeyDims([2L], 3L);

        long before = System.GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < 1000; i++)
        {
            last = live.OrTypedNil(2L, 3L, 4L);
            last = live.OrTypedNilKeyDims([2L], 3L);
        }

        long allocated = System.GC.GetAllocatedBytesForCurrentThread() - before;

        Assert.AreSame(live, last);
        Assert.AreEqual(0L, allocated, "a live pointer crossing the boundary must not allocate, whatever its lengths");
    }

    /// <summary>
    /// An empty <c>map[string][4]int</c> has no entry to measure: the record made at creation answers 4.
    /// </summary>
    [TestMethod]
    public void AnEmptyMapAnswersTheElementLengthsRecordedAtCreation()
    {
        map<@string, array<nint>> recorded = GoReflect.WithMapElemDims(new map<@string, array<nint>>(), 4);
        map<@string, array<nint>> control = new map<@string, array<nint>>();

        Assert.AreEqual((nint)4, reflect.TypeOf(recorded).Elem().Len());
        Assert.IsNull(GoReflect.MapElemArrayDims(control), "the control: an unrecorded empty map has nothing to answer");
    }

    /// <summary>
    /// The key side is recorded separately, and the record follows a copy of the map, because a copy shares
    /// the store.
    /// </summary>
    [TestMethod]
    public void AMapKeyRecordFollowsACopyOfTheMap()
    {
        map<array<byte>, bool> made = GoReflect.WithMapKeyDims(new map<array<byte>, bool>(), 8);
        map<array<byte>, bool> copy = made;

        Assert.AreEqual((nint)8, reflect.TypeOf(copy).Key().Len());
        Assert.IsNull(GoReflect.MapKeyArrayDims(new map<array<byte>, bool>()), "the control: no record, no answer");
    }
}
