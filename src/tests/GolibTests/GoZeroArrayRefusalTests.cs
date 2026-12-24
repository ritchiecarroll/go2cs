using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// builtin.GoZero<T>() and @new<T>(), and their struct forms GoZero<S, T1...>() / @new<S, T1...>(): the zero value of a
// type parameter, or of a struct holding one by value, where no array-dims companion carries the length (a method of a
// generic type; the converter's arrayTypeArgZero.go). It is the plain zero for every type argument but array<E>, whose
// Go length is not in its C# type, and there it panics by name: a length-0 array would be a silent wrong value. A
// NAMED array converts to a wrapper that knows its length. golib's own callers whose zero must not panic (a map miss,
// a closed-channel receive, a failed type assertion) read GoZeroUnchecked, which this pins too.
// ArrayTypeArgZeroRefusals runs the converted forms.
[TestClass]
public class GoZeroArrayRefusalTests
{
    private const string Refusal = "go2cs: the zero value of a type parameter whose type argument is an array has no length in C#";

    private struct Cell<T>
    {
        public T V;
    }

    [TestMethod]
    public void ANonArrayTypeArgumentIsThePlainZero()
    {
        Assert.AreEqual((nint)0, builtin.GoZero<nint>(), "an int zero");
        Assert.AreEqual((@string)"", builtin.GoZero<@string>(), "a string zero");
        Assert.IsTrue(builtin.GoZero<slice<nint>>() == builtin.nil, "a slice zero is nil");
        Assert.AreEqual((nint)0, builtin.GoZero<Cell<nint>, nint>().V, "a struct zero holding an int");
        Assert.AreEqual((nint)0, builtin.@new<nint>().Value, "new(int)");
        Assert.AreEqual((nint)0, builtin.@new<Cell<nint>, nint>().Value.V, "new of a struct holding an int");
    }

    [TestMethod]
    public void AnArrayTypeArgumentPanicsByName()
    {
        AssertRefused(() => builtin.GoZero<array<nint>>(), "var z T");
        AssertRefused(() => builtin.GoZero<Cell<array<nint>>, array<nint>>(), "a struct holding T");
        AssertRefused(() => builtin.GoZero<Cell<nint>, nint, array<byte>>(), "the second of two parameters");
        AssertRefused(() => builtin.GoZero<Cell<nint>, nint, nint, array<byte>>(), "the third of three parameters");
        AssertRefused(() => builtin.@new<array<nint>>(), "new(T)");
        AssertRefused(() => builtin.@new<Cell<array<nint>>, array<nint>>(), "new of a struct holding T");
        AssertRefused(() => builtin.@new<Cell<nint>, nint, array<byte>>(), "new, the second of two parameters");
        AssertRefused(() => builtin.@new<Cell<nint>, nint, nint, array<byte>>(), "new, the third of three parameters");
    }

    [TestMethod]
    public void GolibsOwnZeroDoesNotRefuse()
    {
        Assert.AreEqual((nint)0, builtin.GoZeroUnchecked<array<nint>>().Length, "the unchecked zero is the short array");

        map<@string, array<nint>> m = new();
        Assert.AreEqual((nint)0, m["absent"].Length, "a map miss with no factory reads the unchecked zero");

        (array<nint> value, bool ok) = m["absent", builtin.ꟷ];
        Assert.IsFalse(ok, "a comma-ok miss reports not found");
        Assert.AreEqual((nint)0, value.Length, "and reads the unchecked zero");
    }

    // GO2CS_SHORT_ARRAY_ZERO=1: the length-0 array of go2cs 1.26.11.1, for a program that never reads such a zero.
    [TestMethod]
    [DoNotParallelize]
    public void TheSwitchGivesTheShortZeroBack()
    {
        Assert.IsFalse(builtin.ShortArrayZeroAllowed, "the refusal is the default");
        builtin.ShortArrayZeroAllowed = true;

        try
        {
            Assert.AreEqual((nint)0, builtin.GoZero<array<nint>>().Length, "var z T");
            Assert.AreEqual((nint)0, builtin.GoZero<Cell<array<nint>>, array<nint>>().V.Length, "a struct holding T");
            Assert.AreEqual((nint)0, builtin.@new<array<nint>>().ValueSlot.Length, "new(T)");
            Assert.AreEqual((nint)0, builtin.@new<Cell<array<nint>>, array<nint>>().Value.V.Length, "new of a struct holding T");

            // A zero that is stored over holds what was stored.
            ж<Cell<array<nint>>> cell = builtin.@new<Cell<array<nint>>, array<nint>>();
            cell.Value.V = new array<nint>([1, 2]);
            Assert.AreEqual((nint)2, cell.Value.V[1], "n := new(node[T]); n.v = v");

            channel<array<nint>> closed = new(0);
            builtin.close(closed);
            (array<nint> value, bool ok) = builtin.ᐸꟷ(closed, builtin.ꟷ);
            Assert.IsFalse(ok, "a closed channel");
            Assert.AreEqual((nint)0, value.Length, "a receive from a closed channel");
        }
        finally
        {
            builtin.ShortArrayZeroAllowed = false;
        }

        AssertRefused(() => builtin.GoZero<array<nint>>(), "after it");
    }

    private static void AssertRefused(System.Action zero, string form)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(zero, $"{form}: an array type argument built a short zero");
        StringAssert.StartsWith(panic.Message, Refusal, $"{form}: the refusal's text");
    }
}
