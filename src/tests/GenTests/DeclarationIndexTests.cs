// DeclarationIndexTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Runtime.CompilerServices;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

// The generators look a struct up by name, and its extension methods, several times for every struct they fill in.
// Each lookup used to walk every node of the package, so runtime, the largest converted package, spent about nine of its
// ten minutes of compiling there. The index walks a compilation once and must give the answers the walk gave.
[TestClass]
public class DeclarationIndexTests
{
    private static CSharpCompilation Compile(params string[] sources) =>
        CSharpCompilation.Create("indexed", sources.Select(source => CSharpSyntaxTree.ParseText(source)));

    [TestMethod]
    public void OneCompilationHasOneIndex()
    {
        CSharpCompilation compilation = Compile("struct A {}");

        Assert.AreSame(DeclarationIndex.Of(compilation), DeclarationIndex.Of(compilation));
        Assert.AreNotSame(DeclarationIndex.Of(compilation), DeclarationIndex.Of(Compile("struct A {}")));
    }

    // An edit in an IDE makes a new compilation out of the old one: the index answers for the one it is asked about.
    [TestMethod]
    public void AnEditedCompilationHasItsOwnAnswers()
    {
        CSharpCompilation before = Compile("struct A {}");

        Assert.IsNotNull(before.FindStructDeclaration("A"));
        Assert.IsNull(before.FindStructDeclaration("B"));

        CSharpCompilation after = before.ReplaceSyntaxTree(before.SyntaxTrees[0], CSharpSyntaxTree.ParseText("struct B {}"));

        Assert.IsNull(after.FindStructDeclaration("A"));
        Assert.IsNotNull(after.FindStructDeclaration("B"));
        Assert.IsNotNull(before.FindStructDeclaration("A"));
    }

    // The index refers to its compilation and lives in a static table, and still does not keep the compilation alive.
    [TestMethod]
    public void TheIndexDoesNotKeepACompilationAlive()
    {
        WeakReference compilation = IndexOneAndLetItGo();

        for (int i = 0; i < 10 && compilation.IsAlive; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }

        Assert.IsFalse(compilation.IsAlive);

        [MethodImpl(MethodImplOptions.NoInlining)]
        static WeakReference IndexOneAndLetItGo()
        {
            CSharpCompilation indexed = Compile("static class C { static void M(this int i) {} } struct A {}");

            Assert.IsNotNull(indexed.FindStructDeclaration("A"));
            Assert.AreEqual(1, DeclarationIndex.Of(indexed).StaticMethods.Count);

            return new WeakReference(indexed);
        }
    }

    [TestMethod]
    public void StructsKeepTheOrderOfTheTrees()
    {
        DeclarationIndex index = DeclarationIndex.Of(Compile(
            "namespace go; partial class p_package { partial struct B {} struct Outer { struct Inner {} } }",
            "namespace go; partial class p_package { partial struct B {} struct A<T> {} }"));

        CollectionAssert.AreEqual(
            new[] { "go.p_package.B", "go.p_package.Outer", "go.p_package.Outer.Inner", "go.p_package.B", "go.p_package.A<T>" },
            index.Structs.Select(declared => declared.DisplayName).ToArray());
    }

    [TestMethod]
    public void StaticMethodsAreTheOnesThatCanExtendAType()
    {
        DeclarationIndex index = DeclarationIndex.Of(Compile(
            "static class C { static void None() {} static void First(this int i) {} static void Plain(int i) {} }",
            "class D { void Instance(int i) {} static void Second(int i) {} }"));

        CollectionAssert.AreEqual(
            new[] { "First", "Plain", "Second" },
            index.StaticMethods.Select(method => method.Identifier.Text).ToArray());
    }

    [TestMethod]
    public void AStructIsFoundByEachSpellingAndANameNotDeclaredIsNot()
    {
        CSharpCompilation compilation = Compile("namespace go; partial class p_package { struct A {} struct Box<T> {} }");

        foreach (string name in new[] { "A", "go.p_package.A", "global::go.p_package.A", "ж<A>" })
        {
            Assert.AreEqual("A", compilation.FindStructDeclaration(name)?.Identifier.Text, name);
            Assert.AreSame(compilation.FindStructDeclaration(name), compilation.FindStructDeclaration(name));
        }

        Assert.AreEqual("Box", compilation.FindStructDeclaration("Box<nint>")?.Identifier.Text);
        Assert.IsNull(compilation.FindStructDeclaration("Missing"));
        Assert.IsNull(compilation.FindStructDeclaration("Missing"));
    }

    // The converter writes `@` before every keyword, reserved (`@fixed`) or contextual (`@file`), a symbol displays it
    // before a reserved one alone: `[GoType("@file")]` of `type File file` found no struct, and File had no fields.
    [TestMethod]
    public void AStructNamedByAKeywordIsFoundWithItsEscapeAndWithout()
    {
        CSharpCompilation compilation = Compile("namespace go.@internal; partial class p_package { struct @file {} struct @scoped {} struct @fixed {} struct @required<T> {} struct Box<T> {} }");

        foreach (string name in new[] { "file", "scoped", "fixed" })
        {
            foreach (string spelled in new[] { $"@{name}", name, $"go.@internal.p_package.@{name}", $"global::go.@internal.p_package.@{name}", $"ж<@{name}>" })
                Assert.AreEqual(name, compilation.FindStructDeclaration(spelled)?.Identifier.ValueText, spelled);
        }

        Assert.AreEqual("required", compilation.FindStructDeclaration("@required<@file>")?.Identifier.ValueText);
        Assert.AreEqual("Box", compilation.FindStructDeclaration("Box<@file>")?.Identifier.ValueText);
        Assert.IsNull(compilation.FindStructDeclaration("@missing"));
    }
}
