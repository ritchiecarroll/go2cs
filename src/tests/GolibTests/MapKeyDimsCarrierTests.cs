using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// P2-DIMS-FOLLOWON: a map KEY's array lengths ride a pointer to the map. C# spells every <c>[N]T</c> as
/// <c>array&lt;T&gt;</c>, and the flat dims list a typed nil carries follows a map's value, so the key needs its
/// own slot: <c>ж&lt;T&gt;.NilBoxOfKeyDims</c> on a nil, and the map itself behind a live pointer.
/// </summary>
/// <remarks>
/// Each row carries a control: the same pointer without the key slot answers what golib answered before.
/// </remarks>
[TestClass]
public class MapKeyDimsCarrierTests
{
    private static bool Refuses(System.Func<object> read)
    {
        try
        {
            _ = read();
        }
        catch (System.Exception)
        {
            return true;
        }

        return false;
    }

    /// <summary>
    /// <c>(*map[[2]int]bool)(nil)</c>: the descriptor of the pointer hands the key's length down to the map.
    /// </summary>
    [TestMethod]
    public void ATypedNilPointerToAMapCarriesItsKeyLengths()
    {
        ж<map<array<nint>, bool>> carried = go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([2L]);

        Assert.AreEqual((nint)2, reflect.TypeOf(carried).Elem().Key().Len(), "the key slot must reach the map's key");
        Assert.AreEqual("*map[[2]int]bool", (string)reflect.TypeOf(carried).String(), "the pointer must name the key's length");
        Assert.IsTrue(Refuses(() => reflect.TypeOf(go.ж<map<array<nint>, bool>>.NilBox).Elem().Key().Len()),
            "the control: the plain typed nil carries no key length, and Len refuses");
    }

    /// <summary>
    /// The key's lengths and the value's lengths ride together: <c>(*map[[2]int][3]byte)(nil)</c>.
    /// </summary>
    [TestMethod]
    public void KeyAndValueLengthsRideTogether()
    {
        reflect.Type t = reflect.TypeOf(go.ж<map<array<nint>, array<byte>>>.NilBoxOfKeyDims([2L], 3L)).Elem();

        Assert.AreEqual((nint)2, t.Key().Len(), "the key's length");
        Assert.AreEqual((nint)3, t.Elem().Len(), "the value's length, from the flat list");
    }

    /// <summary>
    /// One Go type, one typed nil: two <c>(*map[[2]int]bool)(nil)</c> expressions are the same instance, a
    /// different key length is a different Go type, and no key lengths is the plain dims nil.
    /// </summary>
    [TestMethod]
    public void OneGoTypeHasOneTypedNil()
    {
        Assert.AreSame(go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([2L]), go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([2L]),
            "equal Go types must intern one nil, so the nils compare equal");
        Assert.AreNotSame(go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([2L]), go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([3L]),
            "map[[2]int]bool and map[[3]int]bool are different Go types");
        Assert.AreSame(go.ж<map<array<nint>, bool>>.NilBox, go.ж<map<array<nint>, bool>>.NilBoxOfKeyDims([]),
            "with no key lengths the call is the plain typed nil");
    }

    /// <summary>
    /// A LIVE pointer asks the map it points at, which recorded its key lengths where it was made; a pointer to
    /// that pointer hands them down too.
    /// </summary>
    [TestMethod]
    public void ALivePointerAsksTheMapItPointsAt()
    {
        map<array<nint>, bool> m = GoReflect.WithMapKeyDims(new map<array<nint>, bool>(), 2);
        ж<map<array<nint>, bool>> p = new StandardBox<map<array<nint>, bool>>(m);
        ж<ж<map<array<nint>, bool>>> pp = new StandardBox<ж<map<array<nint>, bool>>>(p);

        Assert.AreEqual((nint)2, reflect.TypeOf(p).Elem().Key().Len(), "TypeOf(&m).Elem().Key().Len()");
        Assert.AreEqual((nint)2, reflect.TypeOf(pp).Elem().Elem().Key().Len(), "TypeOf(&pp).Elem().Elem().Key().Len()");

        ж<map<array<nint>, bool>> unrecorded = new StandardBox<map<array<nint>, bool>>(new map<array<nint>, bool>());
        Assert.IsTrue(Refuses(() => reflect.TypeOf(unrecorded).Elem().Key().Len()),
            "the control: an empty map that recorded nothing has no key length to hand up");
    }

    /// <summary>
    /// The empty-interface boundary: a null pointer crosses as the nil that carries the key lengths, and a live
    /// pointer comes back as itself.
    /// </summary>
    [TestMethod]
    public void TheBoundaryNamesTheKeyLengthsForANil()
    {
        ж<map<array<nint>, bool>>? field = null;
        ж<map<array<nint>, bool>> live = new StandardBox<map<array<nint>, bool>>(new map<array<nint>, bool>());

        Assert.AreEqual((nint)2, reflect.TypeOf(field.OrTypedNilKeyDims([2L])).Elem().Key().Len(),
            "a nil field crossing into any must carry its key length");
        Assert.AreSame(live, live.OrTypedNilKeyDims([2L]), "a live pointer must come back as itself");
    }

    private static string? RefusalOf(System.Func<object> read)
    {
        try
        {
            _ = read();
        }
        catch (System.Exception ex)
        {
            return ex.Message;
        }

        return null;
    }

    /// <summary>
    /// PINNED, out of scope (KnownIssues, "Reflection refuses the length of an unnamed array type built without a
    /// value"): a map reached through a SLICE has no key slot, because a slice descriptor carries no key cargo, so
    /// <c>reflect.TypeFor[[]map[[2]int]bool]().Elem().Key().Len()</c> refuses by name where Go reads 2. The converter
    /// keeps today's TypeFor there. When a seat cures it, this pin flips and goes with it.
    /// </summary>
    [TestMethod]
    public void PinnedAMapUnderASliceRefusesItsKeyLengthByName()
    {
        string? refusal = RefusalOf(() => reflect.TypeFor<slice<map<array<nint>, bool>>>().Elem().Key().Len());

        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");
    }

    /// <summary>
    /// <c>reflect.New</c> of a map type makes a box holding a NIL map, which has no store to record on, so the box
    /// carries the key's lengths itself (E1): the Value New answers, and the box its <c>Interface()</c> hands out,
    /// both keep the key length of the type New was given. This arm was step 1's pin; E1 flipped it.
    /// </summary>
    [TestMethod]
    public void TheKeyOfANilMapInAReflectNewBoxKeepsItsLength()
    {
        reflect.Type mapType = reflect.TypeOf(go.ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem();

        Assert.AreEqual((nint)3, mapType.Key().Len(), "the control: the type New is given carries the key length");
        Assert.AreEqual((nint)3, reflect.New(mapType).Elem().Type().Key().Len(), "the Value New answers keeps the key length");
        Assert.AreEqual((nint)3, reflect.TypeOf(reflect.New(mapType).Interface()).Elem().Key().Len(),
            "the box Interface() hands out keeps the key length");
    }

    /// <summary>
    /// The address of a NIL map, <c>&amp;m</c> for <c>var m map[[2]int32]bool</c>, is a live pointer whose map has no
    /// store to record on. The converter moves <c>m</c> to the heap as <c>heap&lt;T&gt;(out var Ꮡm)</c>, whose box says
    /// no length, so a read of the box alone refuses by name; the converter names the lengths where the address enters
    /// <c>any</c>, <c>Ꮡm.OrTypedNilKeyDims([2L])</c>, and the read answers 2 as in Go. A live map made by a literal is
    /// the control.
    /// </summary>
    [TestMethod]
    public void TheKeyOfANilMapBehindItsAddressIsNamedWhereItEntersAny()
    {
        _ = builtin.heap<map<array<int32>, bool>>(out ж<map<array<int32>, bool>> address);
        string? refusal = RefusalOf(() => reflect.TypeOf(address).Elem().Key().Len());

        Assert.IsNotNull(refusal, "the box alone names no length");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");
        Assert.AreEqual((nint)2, reflect.TypeOf(address.OrTypedNilKeyDims([2L])).Elem().Key().Len(), "the address the converter writes into any");

        _ = builtin.heap(GoReflect.WithMapKeyDims(new map<array<int32>, bool>(), 2), out ж<map<array<int32>, bool>> live);
        Assert.AreEqual((nint)2, reflect.TypeOf(live).Elem().Key().Len(), "the control: a recorded live map answers");
    }

    /// <summary>
    /// <c>q := new(map[[2]int32]bool)</c> points at a nil map, and <c>reflect.TypeOf(q).Elem().Key().Len()</c> reads 2
    /// as in Go, through the converter's own spelling into <c>any</c>, <c>q.OrTypedNilKeyDims([2L])</c>. The call
    /// written in place, <c>reflect.TypeOf(new(map[[2]int32]bool))</c>, is passed bare and still refuses (KnownIssues).
    /// </summary>
    [TestMethod]
    public void TheKeyOfANilMapMadeByNewIsNamedWhereItEntersAny()
    {
        ж<map<array<int32>, bool>> q = builtin.@new<map<array<int32>, bool>>();
        string? refusal = RefusalOf(() => reflect.TypeOf(q).Elem().Key().Len());

        Assert.IsNotNull(refusal, "the pointer alone names no length");
        Assert.AreEqual((nint)2, reflect.TypeOf(q.OrTypedNilKeyDims([2L])).Elem().Key().Len());
    }
}
