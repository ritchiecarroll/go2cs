using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// A type that is itself an interface implements another one when its own methods hold every method of it: by Go name,
// signature and, for an unexported method, package (GoReflect.GoImplements, behind reflect's Implements).
[TestClass]
public class InterfaceImplementsTests
{
    [TestMethod]
    [DataRow(typeof(implone_package.Named), typeof(impltwo_package.Named), true)]
    [DataRow(typeof(implone_package.Wide), typeof(impltwo_package.Named), true)]
    [DataRow(typeof(implone_package.Named), typeof(implone_package.Wide), false)]
    [DataRow(typeof(implone_package.Named), typeof(implone_package.Counts), false)]
    [DataRow(typeof(implone_package.Hidden), typeof(implone_package.AlsoHidden), true)]
    [DataRow(typeof(implone_package.Hidden), typeof(impltwo_package.Hidden), false)]
    [DataRow(typeof(implone_package.EmbedsHidden), typeof(implone_package.Hidden), true)]
    [DataRow(typeof(implone_package.EmbedsHidden), typeof(impltwo_package.Hidden), false)]
    [DataRow(typeof(implone_package.Named), typeof(object), true)]
    [DataRow(typeof(object), typeof(implone_package.Named), false)]
    public void AnInterfaceImplementsAnotherByItsOwnMethods(Type type, Type interfaceType, bool implements)
    {
        Assert.AreEqual(implements, GoReflect.GoImplements(interfaceType, type));
    }
}

[GoPackage("implone")]
public static class implone_package
{
    public interface Named
    {
        bool IsZero();
    }

    public interface Wide : Named
    {
        @string String();
    }

    public interface Counts
    {
        nint IsZero();
    }

    public interface Hidden
    {
        nint hidden();
    }

    public interface AlsoHidden
    {
        nint hidden();
    }

    public interface EmbedsHidden : Hidden;
}

[GoPackage("impltwo")]
public static class impltwo_package
{
    public interface Named
    {
        bool IsZero();
    }

    public interface Hidden
    {
        nint hidden();
    }
}
