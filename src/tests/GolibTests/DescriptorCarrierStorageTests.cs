using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// `type Any interface{}` and `type Rd io.Reader` are aliases in C#, and a carrier interface describes the Go type by name.
// The carrier names the C# type a variable of the Go type has (GoLocalNameAttribute.Stored); reflection stores that type
// where a descriptor names the carrier, also inside a container it built from the carrier.
[TestClass]
public class DescriptorCarrierStorageTests
{
    public interface IRead
    {
        @string Read();
    }

    [GoLocalName("Any", Stored = typeof(object))]
    private interface Anyᴅ { }

    [GoLocalName("Rd", Stored = typeof(IRead))]
    private interface Rdᴅ { }

    // A carrier of a package converted before the attribute said what the carrier stands for.
    [GoLocalName("Old")]
    private interface Oldᴅ { }

    [GoLocalName("local")]
    private struct main_local { }

    [TestMethod]
    public void ACarrierStandsForTheInterfaceItNames()
    {
        Assert.AreEqual(typeof(object), GoReflect.StoredTypeOf(typeof(Anyᴅ)));
        Assert.AreEqual(typeof(IRead), GoReflect.StoredTypeOf(typeof(Rdᴅ)));
    }

    [TestMethod]
    public void AContainerOfACarrierStandsForAContainerOfTheInterface()
    {
        Assert.AreEqual(typeof(slice<object>), GoReflect.StoredTypeOf(typeof(slice<Anyᴅ>)));
        Assert.AreEqual(typeof(map<@string, slice<IRead>>), GoReflect.StoredTypeOf(typeof(map<@string, slice<Rdᴅ>>)));
        Assert.AreEqual(typeof(ж<object>), GoReflect.StoredTypeOf(typeof(ж<Anyᴅ>)));
        Assert.AreEqual(typeof(Func<object, IRead>), GoReflect.StoredTypeOf(typeof(Func<Anyᴅ, Rdᴅ>)));
    }

    [TestMethod]
    public void AnyOtherTypeIsItsOwn()
    {
        foreach (Type type in new[] { typeof(object), typeof(int), typeof(IRead), typeof(slice<int>), typeof(map<,>), typeof(Oldᴅ), typeof(main_local) })
            Assert.AreEqual(type, GoReflect.StoredTypeOf(type));
    }

    [TestMethod]
    public void ANewPointerHoldsTheInterface()
    {
        Assert.IsInstanceOfType(GoReflect.NewPointerBox(typeof(Anyᴅ), null), typeof(ж<object>));
        Assert.IsInstanceOfType(GoReflect.NewPointerBox(typeof(Rdᴅ), null), typeof(ж<IRead>));
    }

    [TestMethod]
    public void EveryValueIsAssignableToAnEmptyCarrier()
    {
        Assert.IsTrue(GoReflect.GoImplements(typeof(Anyᴅ), typeof(int)));
        Assert.IsTrue(GoReflect.TryMarshalAssignable((nint)5, typeof(Anyᴅ), out object? stored));
        Assert.AreEqual((nint)5, stored);
        Assert.IsFalse(GoReflect.TryMarshalAssignable((nint)5, typeof(Rdᴅ), out _));
    }
}
