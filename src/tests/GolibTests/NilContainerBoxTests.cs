using System.Diagnostics;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// P2-DIMS-FOLLOWON E2: a NIL slice or map whose element, key or value reaches an unnamed array crosses into an
/// interface carrying the lengths its static type names (<c>PointerExtensions.OrTypedNil</c> on a slice or map, emitted by the
/// converter at the conversion), as ONE interned box per (CLR type, lengths). Each arm builds the value as the
/// converter's emission does and reads what Go reads; the controls are a recorded empty value of the same Go type.
/// </summary>
/// <remarks>
/// A nil built in C# that never takes the accessor keeps the floor; NilSliceAndMapDimsPinTests pin that limit.
/// </remarks>
[TestClass]
public class NilContainerBoxTests
{
    // A JIT-optimizer-disabled (Debug) build of the CALLER pays 72 B for every constant span literal it passes, the
    // converter's `OrTypedNil(2L, 3L, 4L)` and `[2L]` included, whatever the callee does: measured with a callee
    // that returns a static object, and [MethodImpl(AggressiveOptimization)] does not change it (P2-NIL-DIMS-ALLOC).
    // Release reads 0 at the same call. The allocation guards below report INCONCLUSIVE there, never green and never
    // red, when GolibTests or golib is such a build. The NamedSliceLenCapAllocationTests precedent; run
    // dotnet test -c Release for the live guard.
    private static void RequireOptimizedMeasurement()
    {
        foreach (Assembly assembly in new[] { typeof(NilContainerBoxTests).Assembly, typeof(slice<nint>).Assembly })
        {
            if (assembly.GetCustomAttribute<DebuggableAttribute>()?.IsJITOptimizerDisabled == true)
            {
                Assert.Inconclusive($"{assembly.GetName().Name} is a JIT-optimizer-disabled (Debug) build: a constant " +
                    "span literal costs 72 B per call there, so this allocation guard measures nothing; " +
                    "run dotnet test -c Release for the live guard");
            }
        }
    }

    /// <summary><c>var sn [][2]byte; any(sn)</c>: Go reads <c>[][2]uint8</c>, the type of <c>[][2]byte{}</c>.</summary>
    [TestMethod]
    public void ANilSliceOfArraysCrossesCarryingItsElementLength()
    {
        slice<array<byte>> sn = default;
        slice<array<byte>> recorded = GoReflect.WithElemDims(new array<byte>[] { }.slice(), 2);
        object x = sn.OrTypedNil(2L);

        Assert.AreEqual((nint)2, reflect.TypeOf(x).Elem().Len());
        Assert.AreEqual("[][2]uint8", (string)reflect.TypeOf(x).String());
        Assert.AreEqual("[][2]uint8", (string)go.fmt_package.Sprintf("%T", x), "%T");
        Assert.AreEqual(reflect.TypeOf(recorded), reflect.TypeOf(x), "one Go type, one descriptor");
    }

    /// <summary>The box is a boxed nil slice: it asserts back to the slice, nil and empty, and it is shared.</summary>
    [TestMethod]
    public void TheNilSliceBoxAssertsBackNilAndIsInterned()
    {
        slice<array<byte>> sn = default;
        object x = sn.OrTypedNil(2L);

        Assert.IsInstanceOfType(x, typeof(slice<array<byte>>));
        Assert.IsTrue(((slice<array<byte>>)x).IsNil, "x.([][2]byte) == nil, as in Go");
        Assert.AreSame(x, sn.OrTypedNil(2L), "one box per (type, lengths)");
        Assert.AreNotSame(x, sn.OrTypedNil(3L), "another length is another box");
        Assert.AreEqual((nint)3, reflect.TypeOf(sn.OrTypedNil(3L)).Elem().Len());
    }

    /// <summary>A slice of arrays of arrays, <c>[][2][3]uint8</c>, takes the two-length overload.</summary>
    [TestMethod]
    public void ANilSliceOfNestedArraysCarriesBothLengths()
    {
        slice<array<array<byte>>> s = default;

        Assert.AreEqual("[][2][3]uint8", (string)reflect.TypeOf(s.OrTypedNil(2L, 3L)).String());
    }

    /// <summary>A non-nil slice crosses as itself: its backing already records the length.</summary>
    [TestMethod]
    public void ALiveSliceCrossesAsItself()
    {
        slice<array<byte>> live = GoReflect.WithElemDims(new array<byte>[] { new array<byte>(2) }.slice(), 2);
        object x = live.OrTypedNil(2L);

        Assert.AreEqual((nint)1, ((slice<array<byte>>)x).Length);
        Assert.AreNotSame(x, ((slice<array<byte>>)default).OrTypedNil(2L), "a live value is never the nil box");
        Assert.AreEqual((nint)2, reflect.TypeOf(x).Elem().Len());
    }

    /// <summary><c>var mb map[[3]byte]string; any(mb)</c>: Go reads a key of length 3.</summary>
    [TestMethod]
    public void ANilMapOfArrayKeysCrossesCarryingItsKeyLength()
    {
        map<array<byte>, @string> mb = default;
        map<array<byte>, @string> made = GoReflect.WithMapKeyDims(new map<array<byte>, @string>(), 3);
        object x = mb.OrTypedNilKeyDims([3L]);

        Assert.AreEqual((nint)3, reflect.TypeOf(x).Key().Len());
        Assert.AreEqual("map[[3]uint8]string", (string)reflect.TypeOf(x).String());
        Assert.AreEqual(reflect.TypeOf(made), reflect.TypeOf(x), "one Go type, one descriptor");
        Assert.IsTrue(((map<array<byte>, @string>)x).IsNil);
    }

    /// <summary>
    /// A LIVE map of array keys and array values crosses with no allocation beyond the bare conversion's, as Go's
    /// map-to-interface conversion allocates nothing: the converter's <c>m.OrTypedNilKeyDims([2L], 3L)</c> and a
    /// three-length <c>s.OrTypedNil(2L, 3L, 4L)</c> build their lengths on the stack (P3's E2 nit, 2026-12-10).
    /// </summary>
    [TestMethod]
    public void ALiveContainerCrossesWithNoAllocationBeyondTheConversion()
    {
        RequireOptimizedMeasurement();

        map<array<byte>, array<nint>> m = GoReflect.WithMapKeyDims(new map<array<byte>, array<nint>>(), 2);
        slice<array<byte>> s = new array<byte>[] { new array<byte>(2) }.slice();
        object sink = null!;

        for (int warm = 0; warm < 3; warm++)
        {
            sink = m.OrTypedNilKeyDims([2L], 3L);
            sink = s.OrTypedNil(2L, 3L, 4L);
            sink = m;
            sink = s;
        }

        const int Rounds = 1000;
        long before = System.GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < Rounds; i++)
        {
            sink = m;
            sink = s;
        }

        long bare = System.GC.GetAllocatedBytesForCurrentThread() - before;
        before = System.GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < Rounds; i++)
        {
            sink = m.OrTypedNilKeyDims([2L], 3L);
            sink = s.OrTypedNil(2L, 3L, 4L);
        }

        long accessor = System.GC.GetAllocatedBytesForCurrentThread() - before;

        System.GC.KeepAlive(sink);
        Assert.AreEqual(bare, accessor, $"bytes over {Rounds} crossings: bare conversion {bare}, accessor {accessor}");
    }

    /// <summary>
    /// A NIL slice or map with more lengths than one, or with a key, crosses with no allocation once its box is
    /// interned: Go's convTslice answers a nil slice with no malloc, and a nil map is one pointer (P2-NIL-DIMS-ALLOC).
    /// </summary>
    [TestMethod]
    public void ANilContainerWithMoreLengthsOrAKeyCrossesWithoutAllocating()
    {
        RequireOptimizedMeasurement();

        slice<array<array<array<byte>>>> n3 = default;
        map<@string, array<array<nint>>> nm2 = default;
        map<array<byte>, nint> nk = default;
        object sink = null!;

        for (int warm = 0; warm < 3; warm++)
        {
            sink = n3.OrTypedNil(2L, 3L, 4L);
            sink = nm2.OrTypedNil(2L, 3L);
            sink = nk.OrTypedNilKeyDims([2L]);
        }

        const int Rounds = 1000;
        long before = System.GC.GetAllocatedBytesForCurrentThread();

        for (int i = 0; i < Rounds; i++)
        {
            sink = n3.OrTypedNil(2L, 3L, 4L);
            sink = nm2.OrTypedNil(2L, 3L);
            sink = nk.OrTypedNilKeyDims([2L]);
        }

        long bytes = System.GC.GetAllocatedBytesForCurrentThread() - before;

        System.GC.KeepAlive(sink);
        Assert.AreEqual(0L, bytes, $"bytes over {Rounds} nil crossings");
    }

    /// <summary><c>var m map[string][4]int; any(m)</c>: Go reads a value of length 4.</summary>
    [TestMethod]
    public void ANilMapOfArrayValuesCrossesCarryingItsValueLength()
    {
        map<@string, array<nint>> m = default;

        Assert.AreEqual("map[string][4]int", (string)reflect.TypeOf(m.OrTypedNil(4L)).String());
    }

    /// <summary>
    /// The reflect side: <c>reflect.Zero(reflect.TypeOf([][2]byte{})).Interface()</c> is a nil slice, and its type is the
    /// zero's type, as in Go.
    /// </summary>
    [TestMethod]
    public void ANilSliceValueInterfaceKeepsItsElementLength()
    {
        slice<array<byte>> recorded = GoReflect.WithElemDims(new array<byte>[] { }.slice(), 2);
        object x = reflect.Zero(reflect.TypeOf(recorded)).Interface();

        Assert.IsTrue(((slice<array<byte>>)x).IsNil);
        Assert.AreEqual("[][2]uint8", (string)reflect.TypeOf(x).String());
    }

    /// <summary>
    /// The reflect side for a map KEY: <c>reflect.Zero(t).Interface()</c> for <c>t</c> a <c>map[[2]byte]bool</c> keeps
    /// the key's length, so it is DeepEqual to <c>reflect.New(t).Elem().Interface()</c>, as in Go. Zero dropped the
    /// descriptor's key lengths while New kept them, which ReflectNamedArrayIdentity's <c>zero=</c> column caught.
    /// </summary>
    [TestMethod]
    public void ANilMapValueInterfaceFromZeroKeepsItsKeyLength()
    {
        reflect.Type t = reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<byte>, bool>(), 2));
        object zero = reflect.Zero(t).Interface();
        object fresh = reflect.New(t).Elem().Interface();

        Assert.IsTrue(((map<array<byte>, bool>)zero).IsNil);
        Assert.AreEqual("map[[2]uint8]bool", (string)reflect.TypeOf(zero).String());
        Assert.AreEqual((nint)2, (nint)reflect.TypeOf(zero).Key().Len());
        Assert.IsTrue(reflect.DeepEqual(zero, fresh));
    }

    /// <summary>
    /// <c>var s []map[[2]byte]bool; any(s)</c>: a slice has no key of its own, so it carries the key length of the first
    /// map its element chain reaches, as a creation records it. Appending nil maps to a nil slice makes a backing with
    /// no record and no key to read, and the boundary records the length there.
    /// </summary>
    [TestMethod]
    public void ANilSliceOfMapsCrossesCarryingItsMapsKeyLength()
    {
        slice<map<array<byte>, bool>> s = default;
        slice<map<array<byte>, bool>> made = GoReflect.WithElemKeyDims(new map<array<byte>, bool>[]{}.slice(), 2);
        object x = s.OrTypedNilKeyDims([2L]);

        Assert.AreEqual("[]map[[2]uint8]bool", (string)reflect.TypeOf(x).String());
        Assert.AreEqual(reflect.TypeOf(made), reflect.TypeOf(x), "one Go type, one descriptor");
        Assert.AreSame(x, s.OrTypedNilKeyDims([2L]), "one box per (type, lengths)");
        Assert.AreNotEqual(reflect.TypeOf(x), reflect.TypeOf(s.OrTypedNilKeyDims([3L])), "another length is another type");

        slice<map<array<byte>, bool>> grown = append(s, default(map<array<byte>, bool>));

        Assert.AreEqual(reflect.TypeOf(made), reflect.TypeOf(grown.OrTypedNilKeyDims([2L])), "a live slice made with no record");
        Assert.AreEqual((nint)1, ((slice<map<array<byte>, bool>>)grown.OrTypedNilKeyDims([2L])).Length);
    }
}
