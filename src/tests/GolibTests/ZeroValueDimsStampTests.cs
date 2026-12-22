using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using reflect = go.reflect_package;

namespace GolibTests;

// slice-array-addr-dims M2 (2026-12-07, COORD ruling 07:20Z). The zero value of [][4]int32 is a nil slice:
// no element to measure, no record, and array<int32> is the C# type of every [N]int32. So for
// `var s [][4]int32`, reflect.TypeOf(&s).Elem().Elem().Len() refused where Go reads 4, and encoding/gob could
// not decode into &s. The length is the variable's static type, so the converter stamps it on the box it
// mints for that variable: heap<T>(out ж<T>, params long[]) and @newOfDims<T>(params long[]). These rows pin
// that the stamped forms answer, that the plain forms still refuse by name (so the stamp, not something
// else, is what answers), and that the stamp outlives the value the box later holds.
[TestClass]
public class ZeroValueDimsStampTests
{
    private static void AssertElemElemLen(nint expected, object pointer, string what)
    {
        Assert.AreEqual(expected, reflect.TypeOf(pointer).Elem().Elem().Len(), what);
    }

    [TestMethod]
    public void TheStampedHeapFormAnswersTheElementLengthOfANilSlice()
    {
        // Binds heap<T>(out ж<T>, params long[]): the 4L after the out argument can bind nothing else.
        heap<slice<array<int>>>(out var Ꮡs, 4L);

        AssertElemElemLen(4, Ꮡs, "TypeOf(&s).Elem().Elem().Len() for var s [][4]int32");
        Assert.IsTrue(Ꮡs.Value == nil, "the stamped zero is still the nil slice");
    }

    [TestMethod]
    public void ThePlainHeapFormStillRefusesByName()
    {
        heap<slice<array<int>>>(out var Ꮡs);

        PanicException panic = Assert.ThrowsException<PanicException>(() => reflect.TypeOf(Ꮡs).Elem().Elem().Len());
        StringAssert.Contains(panic.Message, "[?]int32", "the unstamped refusal does not name the array type");
    }

    [TestMethod]
    public void NewOfDimsAnswersAndPlainNewStillRefuses()
    {
        AssertElemElemLen(4, @newOfDims<slice<array<int>>>(4L), "TypeOf(new([][4]int32)).Elem().Elem().Len()");

        Assert.ThrowsException<PanicException>(() => reflect.TypeOf(@new<slice<array<int>>>()).Elem().Elem().Len(),
            "plain @new answered a length nothing carries");
    }

    [TestMethod]
    public void TheStampCoversAMapValueAndANestedChain()
    {
        heap<map<@string, array<int>>>(out var Ꮡm, 4L);
        AssertElemElemLen(4, Ꮡm, "TypeOf(&m).Elem().Elem().Len() for var m map[string][4]int32");

        // [][2][3]int32: the flat list is {2, 3}; the outer array takes 2 and its element takes 3.
        heap<slice<array<array<int>>>>(out var Ꮡn, 2L, 3L);
        reflect.Type outer = reflect.TypeOf(Ꮡn).Elem().Elem();
        Assert.AreEqual((nint)2, outer.Len(), "outer array of [][2][3]int32");
        Assert.AreEqual((nint)3, outer.Elem().Len(), "inner array of [][2][3]int32");
    }

    [TestMethod]
    public void TheStampHoldsAfterTheBoxTakesAValue()
    {
        // A static-type fact: an assignment through the pointer changes the value, never its type.
        ref slice<array<int>> s = ref heap<slice<array<int>>>(out var Ꮡs, 4L);
        s = new array<int>[] { }.slice();

        AssertElemElemLen(4, Ꮡs, "after s = [][4]int32{}");
    }

    [TestMethod]
    public void AnAddressCarriesTheLengthOfANilThatArrived()
    {
        // `x := [][4]int32(nil); reflect.TypeOf(&x)`: the box holds a value, so no stamp; the crossing records it.
        heap<slice<array<int>>>(default(slice<array<int>>), out var Ꮡx);

        AssertElemElemLen(4, Ꮡx.OrTypedNil(4L), "TypeOf(&x) of a nil that arrived");
        AssertElemElemLen(4, Ꮡx, "the record is the box's, whatever route reads it next");
        Assert.AreSame(Ꮡx, Ꮡx.OrTypedNil(4L), "a live pointer crosses as itself");

        heap<map<array<int>, bool>>(default(map<array<int>, bool>), out var Ꮡm);
        Assert.AreEqual((nint)2, reflect.TypeOf(Ꮡm.OrTypedNilKeyDims([2L])).Elem().Key().Len(), "the key of a nil map behind a pointer");
    }

    [TestMethod]
    public void ALiveSliceOfSlicesOfArraysNamesOneType()
    {
        slice<slice<array<int>>> n = new slice<slice<array<int>>>(1);
        heap<slice<slice<array<int>>>>(n, out var Ꮡn);

        reflect.Type value = reflect.TypeOf(n.OrTypedNil(2L));
        Assert.AreEqual((nint)2, value.Elem().Elem().Len(), "TypeOf(n) for a live [][][2]int32");
        Assert.IsTrue(AreEqual(value, reflect.TypeOf(Ꮡn.OrTypedNil(2L)).Elem()), "TypeOf(&n).Elem() is TypeOf(n)");
    }

    [TestMethod]
    public void ReflectionRefusesToMakeElementsOfAnUnknownLength()
    {
        // No crossing named the length (a type parameter hides it), so an element could only be an array of length 0.
        heap<slice<array<int>>>(default(slice<array<int>>), out var Ꮡx);
        reflect.Value x = reflect.ValueOf(Ꮡx).Elem();
        x.Grow(1);

        PanicException panic = Assert.ThrowsException<PanicException>(() => x.SetLen(1));
        StringAssert.Contains(panic.Message, "the length of [?]int32 is not known");

        Assert.ThrowsException<PanicException>(() => reflect.MakeSlice(x.Type(), 1, 1), "MakeSlice made an array of length 0");
        Assert.AreEqual((nint)0, reflect.MakeSlice(x.Type(), 0, 4).Len(), "a slice that exposes no element is made");
    }
}
