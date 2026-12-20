using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.runtime_package;

namespace GolibTests;

/// <summary>
/// A func value converted to a named func type keeps its code pointer. Go's conversion keeps the funcval, so
/// <c>reflect.ValueOf(Wrapper(f)).Pointer()</c>, <c>%p</c> and <c>runtime.FuncForPC</c> answer exactly what they
/// answer for <c>f</c>. The converter writes the conversion as a delegate over the source delegate's <c>Invoke</c>
/// (<c>new Wrapper(f)</c>), which <see cref="golib.GoFuncPair.Underlying"/> unwraps. reflect's delegateMethodToken
/// (value_impl.cs) mints the token %p and Pointer() answer; the runtime's FuncForPC names what the token resolves to.
/// </summary>
/// <remarks>
/// Failing-first record: before delegateMethodToken unwrapped, the wrapper's token keyed on the source delegate type's
/// <c>Invoke</c>, so it differed from the plain value's (client-go rest's TestConfigSprint prints the field through
/// <c>%p</c>): both pointer tests failed. The FuncForPC test is a control: it passes with the change reverted too, and
/// guards that sharing one token with the wrapper keeps the source's name.
/// </remarks>
[TestClass]
public class FuncPointerNamedConversionTests
{
    private delegate void Thunk();

    private delegate nint Step(nint x);

    [TestMethod]
    public void ADeclaredFuncConvertedToANamedTypeKeepsItsPointer()
    {
        Action plain = wrapperprobe_package.plain;
        Thunk named = new(plain);

        Assert.AreEqual(reflect_package.ValueOf(plain).Pointer(), reflect_package.ValueOf(named).Pointer());
    }

    [TestMethod]
    public void AFuncLiteralConvertedToANamedTypeKeepsItsPointer()
    {
        nint offset = 1;
        Func<nint, nint> literal = x => x + offset;
        Step named = new(literal);

        Assert.AreEqual(reflect_package.ValueOf(literal).Pointer(), reflect_package.ValueOf(named).Pointer());
    }

    [TestMethod]
    public void FuncForPCNamesTheConvertedFuncByItsSource()
    {
        Action plain = wrapperprobe_package.plain;
        uintptr plainPC = reflect_package.ValueOf(plain).Pointer();

        // Minted second, so the shared token resolves to the wrapper: the name must come through it.
        Thunk named = new(plain);
        uintptr namedPC = reflect_package.ValueOf(named).Pointer();

        Assert.AreEqual("wrapperprobe.plain", (string)FuncForPC(plainPC).Name(), "the plain value, the control");
        Assert.AreEqual("wrapperprobe.plain", (string)FuncForPC(namedPC).Name());
        System.GC.KeepAlive(plain);
        System.GC.KeepAlive(named);
    }
}
