#nullable enable

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// `type W struct{ Inner }`, Inner over `trace.Span`, which embeds `embedded.Span` with its unexported `span()`: W's forwarder of
// span is marked [GoPromotedFrom], with the interface that declares it, or with trace.Span, the one the struct embeds, where the
// declaring one has no exported name. Go names an unexported method by its package, and that is the package of the interface
// which DECLARES the method. A probe that read trace here would answer false for W to trace.Span and to embedded.Span.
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
