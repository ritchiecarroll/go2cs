using System;
using System.Linq;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// Go panics for any capacity below the length, -1 included. make<T>(nint, nint = -1) reads -1 as "none given", and that
// default is compiled into every package built against an earlier golib, so a call that gives a capacity binds to an
// overload of its own.
[TestClass]
public class MakeCapacityGivenTests
{
    [TestMethod]
    public void AGivenCapacityOfMinusOnePanics()
    {
        nint none = -1;

        PanicException panic = Assert.ThrowsException<PanicException>(() => make<slice<nint>>(5, none));
        StringAssert.Contains(panic.Message, "makeslice: cap out of range");
        Assert.AreEqual((nint)5, cap(make<slice<nint>>(5)), "no capacity given: the length");
        Assert.AreEqual((nint)7, cap(make<slice<nint>>(5, 7)), "a capacity in range");
    }

    [TestMethod]
    public void APackageBuiltEarlierKeepsItsMeaning()
    {
        // What such a package calls: the (nint, nint) method, its default written into the call.
        System.Reflection.MethodInfo built = typeof(builtin).GetMethods().Single(method =>
            method.Name == "make" && method.GetParameters() is [{ ParameterType: var length }, { ParameterType: var capacity }] &&
            length == typeof(nint) && capacity == typeof(nint));

        slice<nint> made = (slice<nint>)built.MakeGenericMethod(typeof(slice<nint>)).Invoke(null, [(nint)5, (nint)(-1)])!;

        Assert.AreEqual((nint)5, len(made));
        Assert.AreEqual((nint)5, cap(made));
    }
}
