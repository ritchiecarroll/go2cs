#nullable enable

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// `type W struct{ Inner }`, Inner over `trace.Span`, which embeds `embedded.Span` with its unexported `span()`: the converter
// writes W's forwarder of span and marks it [GoPromotedFrom(typeof(trace.Span))], the interface the struct embeds. Go names an
// unexported method by its package, and that is the package of the interface which DECLARES the method, embedded. The probe read
// the package of the interface the attribute names, trace, so an assertion of W to trace.Span or to embedded.Span was false.
[TestClass]
public class PromotedFromPackageTests
{
    [TestMethod]
    public void TheMethodsPackageIsThatOfTheInterfaceThatDeclaresIt()
    {
        Assert.IsTrue(typeof(promotedfromuser_package.W).StructurallyImplements(typeof(promotedfromembedded_package.Span)), "embedded.Span");
        Assert.IsTrue(typeof(promotedfromuser_package.W).StructurallyImplements(typeof(promotedfromtrace_package.Span)), "trace.Span");
    }

    [TestMethod]
    public void AnotherPackagesMethodOfTheNameIsNotThatMethod()
    {
        Assert.IsFalse(typeof(promotedfromuser_package.W).StructurallyImplements(typeof(promotedfromuser_package.Spanner)), "the struct's own package");
        Assert.IsFalse(typeof(promotedfromuser_package.W).StructurallyImplements(typeof(promotedfromtrace_package.Own)), "the package of the interface that the attribute names");
    }

    [TestMethod]
    public void AnInterfaceThatDeclaresTheMethodItselfKeepsItsPackage()
    {
        Assert.IsTrue(typeof(promotedfromuser_package.Direct).StructurallyImplements(typeof(promotedfromtrace_package.Own)), "trace's own span");
        Assert.IsFalse(typeof(promotedfromuser_package.Direct).StructurallyImplements(typeof(promotedfromembedded_package.Span)), "embedded.Span");
    }
}

public static class promotedfromembedded_package
{
    public interface Span { void span(); }
}

public static class promotedfromtrace_package
{
    public interface Span : promotedfromembedded_package.Span { @string Name(); }

    public interface Own { void span(); }
}

public static class promotedfromuser_package
{
    public struct W;

    public struct Direct;

    public interface Spanner { void span(); }

    [GoPromotedFrom(typeof(promotedfromtrace_package.Span))] internal static void span(this W _) { }

    public static @string Name(this W _) => "W";

    [GoPromotedFrom(typeof(promotedfromtrace_package.Own))] internal static void span(this Direct _) { }
}
