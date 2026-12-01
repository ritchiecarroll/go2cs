using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// GoArrayZero.Unsized / UnsizedNew: the zero value of a type parameter, or of a struct holding one by value, where no
// array-dims companion carries the length (a method of a generic type; the converter's arrayTypeArgZero.go). It is
// builtin.GoZero for every type argument but array<E>, whose Go length is not in its C# type, and there it panics by
// name: a length-0 array would be a silent wrong value. A NAMED array converts to a wrapper that knows its length.
// ArrayTypeArgZeroRefusals runs the converted forms.
[TestClass]
public class UnsizedArrayZeroTests
{
    private const string Refusal = "go2cs: the zero value of a type parameter whose type argument is an array has no length in C#";

    private struct Cell<T>
    {
        public T V;
    }

    [TestMethod]
    public void ANonArrayTypeArgumentIsGoZero()
    {
        Assert.AreEqual((nint)0, GoArrayZero.Unsized<nint>(), "an int zero");
        Assert.AreEqual((@string)"", GoArrayZero.Unsized<@string>(), "a string zero");
        Assert.IsTrue(GoArrayZero.Unsized<slice<nint>>() == nil, "a slice zero is nil");
        Assert.AreEqual((nint)0, GoArrayZero.Unsized<Cell<nint>, nint>().V, "a struct zero holding an int");
        Assert.AreEqual((nint)0, GoArrayZero.UnsizedNew<nint>().Value, "new(int)");
        Assert.AreEqual((nint)0, GoArrayZero.UnsizedNew<Cell<nint>, nint>().Value.V, "new of a struct holding an int");
    }

    [TestMethod]
    public void AnArrayTypeArgumentPanicsByName()
    {
        AssertRefused(() => GoArrayZero.Unsized<array<nint>>(), "var z T");
        AssertRefused(() => GoArrayZero.Unsized<Cell<array<nint>>, array<nint>>(), "a struct holding T");
        AssertRefused(() => GoArrayZero.Unsized<Cell<nint>, nint, array<byte>>(), "the second of two parameters");
        AssertRefused(() => GoArrayZero.Unsized<Cell<nint>, nint, nint, array<byte>>(), "the third of three parameters");
        AssertRefused(() => GoArrayZero.UnsizedNew<array<nint>>(), "new(T)");
        AssertRefused(() => GoArrayZero.UnsizedNew<Cell<array<nint>>, array<nint>>(), "new of a struct holding T");
        AssertRefused(() => GoArrayZero.UnsizedNew<Cell<nint>, nint, array<byte>>(), "new, the second of two parameters");
        AssertRefused(() => GoArrayZero.UnsizedNew<Cell<nint>, nint, nint, array<byte>>(), "new, the third of three parameters");
    }

    private static void AssertRefused(System.Action zero, string form)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(zero, $"{form}: an array type argument built a short zero");
        StringAssert.StartsWith(panic.Message, Refusal, $"{form}: the refusal's text");
    }
}
