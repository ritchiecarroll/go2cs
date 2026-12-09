using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// P2-DIMS-FOLLOWON 3b (COORD ruling 2026-12-08T08:55Z, item 2): an unnamed array type whose length nothing carries is
/// named with an honest unknown length, <c>[?]T</c>, and naming it never throws. C# spells every <c>[N]T</c> as
/// <c>array&lt;T&gt;</c>, so without carried dims golib cannot say N; it used to print <c>[]T</c>, the name of a
/// slice, which reads as a different Go type. Go itself never prints <c>[?]</c>: each shape here is still wrong
/// against Go, and KnownIssues names them ("Reflection refuses the length of an unnamed array type built without a
/// value").
/// </summary>
/// <remarks>
/// The controls keep what already answered: a carried length prints it, and a slice is still <c>[]T</c>.
/// </remarks>
[TestClass]
public class UnknownArrayLengthNameTests
{
    /// <summary>The bare array type, with no dims: the length position prints <c>?</c>.</summary>
    [TestMethod]
    public void AnArrayWithNoLengthNamesItsLengthUnknown()
    {
        Assert.AreEqual("[?]int", GoReflect.GoTypeName(typeof(array<nint>)));
        Assert.AreEqual("[?]string", GoReflect.GoTypeName(typeof(array<@string>)));
    }

    /// <summary>
    /// An inner array past the carried dims (<c>[4][N]uint8</c> with only <c>4</c> carried) keeps the outer length and
    /// names the inner one unknown.
    /// </summary>
    [TestMethod]
    public void AnInnerArrayPastTheCarriedDimsNamesItsLengthUnknown()
    {
        Assert.AreEqual("[4][?]uint8", GoReflect.GoTypeName(typeof(array<array<byte>>), [4]));
    }

    /// <summary>
    /// Every container that reaches such an array names it the same way: a slice's element, a map's key and value, a
    /// pointer's pointee and a channel's element.
    /// </summary>
    [TestMethod]
    public void EveryContainerNamesAnUnknownLengthTheSameWay()
    {
        Assert.AreEqual("[][?]uint8", GoReflect.GoTypeName(typeof(slice<array<byte>>)));
        Assert.AreEqual("map[[?]int32]bool", GoReflect.GoTypeName(typeof(map<array<int>, bool>)));
        Assert.AreEqual("map[string][?]int", GoReflect.GoTypeName(typeof(map<@string, array<nint>>)));
        Assert.AreEqual("*[?]int", GoReflect.GoTypeName(typeof(ж<array<nint>>)));
        Assert.AreEqual("chan [?]uint16", GoReflect.GoTypeName(typeof(channel<array<ushort>>)));
    }

    /// <summary>
    /// What <c>reflect</c> and <c>%T</c> print for the E2 shape, a nil slice of arrays taken from its value
    /// (<c>var s [][2]byte</c>): <c>[][?]uint8</c> where Go prints <c>[][2]uint8</c>, and no throw.
    /// </summary>
    [TestMethod]
    public void ANilSliceOfArraysNamesItsElementLengthUnknownThroughReflectAndPercentT()
    {
        slice<array<byte>> s = default;

        Assert.AreEqual("[][?]uint8", (string)reflect.TypeOf(s).String(), "reflect.Type.String");
        // %T is reflect.TypeOf(arg).String() in the converted fmt (print.cs, printArg); builtin.GetGoTypeName is a
        // different helper that prints a bare container's managed name, so the arm goes through fmt itself.
        Assert.AreEqual("[][?]uint8", (string)go.fmt_package.Sprintf("%T", s), "%T");
    }

    /// <summary>The controls: a carried length prints, a slice stays a slice, and nothing else moves.</summary>
    [TestMethod]
    public void ACarriedLengthAndASliceKeepTheirNames()
    {
        Assert.AreEqual("[4]int", GoReflect.GoTypeName(typeof(array<nint>), [4]));
        Assert.AreEqual("[][2]uint8", GoReflect.GoTypeName(typeof(slice<array<byte>>), [2]));
        Assert.AreEqual("[]int", GoReflect.GoTypeName(typeof(slice<nint>)));
    }
}
