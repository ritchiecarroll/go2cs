using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

// slice-array-addr-dims M3 (2026-12-07). A Go [][4]int32 is the C# slice<array<int>>, and the element
// length lives only in the Go type. reflect.MakeSlice built its elements with the container's own fill,
// default(array<int>), so every element had length 0 where Go's zero element is a [4]int32. encoding/gob
// decodes a [][4]int32 by MakeSlice and then decInt32Array on each element: a length-0 element decoded
// nothing and its own growSlice panicked "reflect.Value.Set using unaddressable value". Grow has the same
// hole in the tail it exposes to SetLen and to Append/AppendSlice through extendSlice.
[TestClass]
public class ReflectMakeSliceElemDimsTests
{
    // The type of a [][4]int32, read off a slice that recorded its element length the way the
    // converter's make() emission does.
    private static reflect.Type SliceOfArray4() =>
        reflect.TypeOf(GoReflect.WithElemDims(new array<int>[] { }.slice(), 4));

    [TestMethod]
    public void MakeSliceBuildsEveryElementAtTheTypesArrayLength()
    {
        reflect.Value s = reflect.MakeSlice(SliceOfArray4(), 2, 3);

        Assert.AreEqual((nint)4, s.Index(0).Len(), "element 0 of MakeSlice([][4]int32, 2, 3)");
        Assert.AreEqual((nint)4, s.Index(1).Len(), "element 1 of MakeSlice([][4]int32, 2, 3)");
        // The capacity past the length is Go-zeroed storage too: a re-slice exposes it.
        Assert.AreEqual((nint)4, s.Slice(0, 3).Index(2).Len(), "element 2, past the length, inside the capacity");
    }

    [TestMethod]
    public void AnEmptyMadeSliceStillAnswersItsElementLength()
    {
        // No element to observe: the answer is the record MakeSlice took.
        reflect.Value s = reflect.MakeSlice(SliceOfArray4(), 0, 0);

        Assert.AreEqual((nint)4, reflect.TypeOf(s.Interface()).Elem().Len(), "TypeOf(MakeSlice([][4]int32, 0, 0).Interface()).Elem().Len()");
    }

    [TestMethod]
    public void GrowThenSetLenExposesElementsAtTheArrayLength()
    {
        // gob's decodeArrayHelper shape: Grow, SetLen to the capacity, then decode into Index(i).
        reflect.Value p = reflect.New(SliceOfArray4()).Elem();
        p.Set(reflect.MakeSlice(SliceOfArray4(), 1, 1));
        p.Grow(5);
        p.SetLen(p.Cap());

        for (nint i = 0; i < p.Len(); i++)
            Assert.AreEqual((nint)4, p.Index(i).Len(), $"element {i} after Grow(5) and SetLen(Cap())");
    }

    [TestMethod]
    public void AppendSliceGrowsWithElementsAtTheArrayLength()
    {
        // 3 + 1 past a capacity of 3: the grown backing has a tail past the new length (Go's growslice
        // takes 6 here), which only the grow fill sizes; 1 + 1 lands exactly on its capacity.
        reflect.Value three = reflect.MakeSlice(SliceOfArray4(), 3, 3);
        reflect.Value grown = reflect.AppendSlice(three, reflect.MakeSlice(SliceOfArray4(), 1, 1));

        Assert.AreEqual((nint)4, grown.Len(), "AppendSlice length");
        Assert.IsTrue(grown.Cap() > grown.Len(), "the grown backing has no tail past the length to measure");
        reflect.Value whole = grown.Slice(0, grown.Cap());
        for (nint i = 0; i < whole.Len(); i++)
            Assert.AreEqual((nint)4, whole.Index(i).Len(), $"element {i} of the grown backing");
    }

    [TestMethod]
    public void AnEmptyMadeMapStillAnswersItsValueLength()
    {
        // MapOf's lengths reach the made map, which has no entry to measure, and a pointer to it (reflect2's MakeMap).
        reflect.Type mapType = reflect.MapOf(reflect.TypeOf((nint)0), SliceOfArray4().Elem());
        reflect.Value pointer = reflect.New(mapType);
        pointer.Elem().Set(reflect.MakeMap(mapType));

        Assert.AreEqual((nint)4, reflect.TypeOf(reflect.MakeMap(mapType).Interface()).Elem().Len(), "TypeOf(MakeMap(map[int][4]int32).Interface()).Elem().Len()");
        Assert.AreEqual((nint)4, reflect.TypeOf(pointer.Elem().Interface()).Elem().Len(), "through a pointer to the map");
    }
}
