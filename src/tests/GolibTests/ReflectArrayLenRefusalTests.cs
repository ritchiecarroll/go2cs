using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

// reflect's rtype.Len read the descriptor's CARRIED dims alone and answered 0 when they were
// missing, while internal/abi's Type.Len one layer down already went on to the declared dims of a
// defined array and then REFUSED by name (UnknownGoSize). So a type-only array descriptor answered
// reflect.TypeFor[[4]int32]().Len() == 0. That is a plausible length and a wrong one, and it flows
// on silently into New, Convert and type identity. The G5 probe measured it inside a generic
// against `go run`. rtype.Len now reads exactly what abi.Type.Len reads.
[TestClass]
public class ReflectArrayLenRefusalTests
{
    [TestMethod]
    public void TypeForAnUnnamedArrayRefusesItsLenInsteadOfAnsweringZero()
    {
        reflect.Type t = reflect.TypeFor<array<@string>>();

        Assert.AreEqual(reflect.Array, t.Kind(), "reflect.TypeFor[[N]string]() is not an array type");

        PanicException panic = Assert.ThrowsException<PanicException>(() => t.Len(), "Len() answered instead of refusing");

        StringAssert.StartsWith(panic.Message, "runtime error: ", "the refusal is not a runtime error");
        StringAssert.Contains(panic.Message, "[?]string", "the refusal does not name the array type");
    }

    [TestMethod]
    public void ALiveArrayStillAnswersItsLength()
    {
        reflect.Type t = reflect.TypeOf(new array<@string>(new @string[] { "a", "b" }));

        Assert.AreEqual(reflect.Array, t.Kind(), "reflect.TypeOf([2]string{...}) is not an array type");
        Assert.AreEqual((nint)2, t.Len(), "a live [2]string lost its length");
    }
}
