using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// PINNED, E2's limit (P2-DIMS-FOLLOWON; COORD rulings 2026-12-08T08:55Z item 3 and 2026-12-09T03:06Z): a NIL slice or map
/// whose element or key is an unnamed array has no backing or store to record its lengths on, so the type taken from
/// its value has none. E2 carries them where the converter writes the conversion into an interface
/// (NilContainerBoxTests; ReflectNilSliceDims lines 1c, 1d, 14, b3, b4, b7, c4). A nil that reaches an interface with
/// no such conversion -- through a type parameter, or built and boxed in C# as here -- keeps the floor, and KnownIssues
/// names it ("Reflection refuses the length of an unnamed array type built without a value").
/// </summary>
/// <remarks>
/// Each pin reads golib's spelling of the converter's emission (<c>slice&lt;array&lt;byte&gt;&gt; sn = default;</c>) and
/// asserts what Go would contradict: the length refuses by name, and the type is not the one a recorded value of the
/// same Go type answers. Neither assertion reads the type's printed name, so 3b's renaming does not move them.
/// </remarks>
[TestClass]
public class NilSliceAndMapDimsPinTests
{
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
    /// Rows 1c and 1d: <c>var sn [][2]byte</c> and <c>[][2]byte(nil)</c> into <c>any</c>. Go reads <c>[][2]uint8</c>,
    /// equal to <c>reflect.TypeOf([][2]byte{})</c>; here the element's length refuses and the types differ. The
    /// recorded empty slice is the control.
    /// </summary>
    [TestMethod]
    public void PinnedANilSliceOfArraysRefusesItsElementLengthByName()
    {
        slice<array<byte>> sn = default;
        slice<array<byte>> recorded = GoReflect.WithElemDims(new array<byte>[] { }.slice(), 2);

        Assert.AreEqual((nint)2, reflect.TypeOf(recorded).Elem().Len(), "the control: a recorded empty slice answers");

        string? refusal = RefusalOf(() => reflect.TypeOf(sn).Elem().Len());
        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");
        Assert.AreNotEqual(reflect.TypeOf(recorded), reflect.TypeOf(sn), "Go reads one type; a cure makes these equal");
    }

    /// <summary>
    /// Rows b3, b4 and b7: <c>var mb map[[3]byte]string</c> into <c>any</c>. Go reads <c>map[[3]uint8]string</c> with a
    /// key of length 3; here the key's length refuses and the type differs from an empty map literal's, which records
    /// its key where it is made (the control).
    /// </summary>
    [TestMethod]
    public void PinnedANilMapOfArrayKeysRefusesItsKeyLengthByName()
    {
        map<array<byte>, @string> mb = default;
        map<array<byte>, @string> made = GoReflect.WithMapKeyDims(new map<array<byte>, @string>(), 3);

        Assert.AreEqual((nint)3, reflect.TypeOf(made).Key().Len(), "the control: a map made empty records its key");

        string? refusal = RefusalOf(() => reflect.TypeOf(mb).Key().Len());
        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");
        Assert.AreNotEqual(reflect.TypeOf(made), reflect.TypeOf(mb), "Go reads one type; a cure makes these equal");
    }
}
