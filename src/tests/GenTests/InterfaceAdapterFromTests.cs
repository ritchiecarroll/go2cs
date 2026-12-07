// InterfaceAdapterFromTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// An interface-sourced adapter (<c>[GoImplement&lt;SourceInterface, TargetInterface&gt;]</c>) carries a static
/// <c>ᐧFrom</c>, the converter's call site for every interface-to-interface conversion its C# types do not cover:
/// nil stays nil and a value whose adapter chain already holds the target hands that level back (golib
/// <c>builtin.AdaptInterface</c>). The fixture is compiled against the real golib, run, and asked Go's questions:
/// a nil source converts to nil, a non-nil one to a non-nil adapter, and the way back is the original value.
/// </summary>
[TestClass]
public class InterfaceAdapterFromTests
{
    private const string Package =
        """
        namespace go;

        [GoPackage("adapt")]
        public static partial class adapt_package
        {
            partial interface Reader { nint Read(); }

            partial interface Reader1 { nint Read(); }

            // A dynamic value whose C# type implements Reader only.
            public sealed class Impl : Reader
            {
                public nint Read() => 7;
            }
        }
        """;

    private const string PackageInfo =
        """
        using go;

        [assembly: GoImplement<global::go.adapt_package.Reader, global::go.adapt_package.Reader1>]
        [assembly: GoImplement<global::go.adapt_package.Reader1, global::go.adapt_package.Reader>]

        namespace go;

        public static partial class adapt_package
        {
            public partial interface Reader {}
            public partial interface Reader1 {}
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using System;
        global using any = System.Object;
        """;

    private static (Compilation output, string generated) Generate()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("adapt",
            [
                CSharpSyntaxTree.ParseText(Package, options, path: "adapt.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "adapt.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        string generated = string.Join("\n", output.SyntaxTrees.Except(input.SyntaxTrees).Select(tree => tree.ToString()));

        return (output, generated);
    }

    [TestMethod]
    public void TheInterfaceSourcedAdapterCarriesFrom()
    {
        (_, string generated) = Generate();

        StringAssert.Contains(generated,
            "public static global::go.adapt_package.Reader1? ᐧFrom(global::go.adapt_package.Reader? value) => " +
            "global::go.builtin.AdaptInterface<global::go.adapt_package.Reader, global::go.adapt_package.Reader1>(value, static source => new ReaderᴠReader1(source));");
    }

    [TestMethod]
    public void FromKeepsNilNilAndFindsTheOriginalValueOnTheWayBack()
    {
        (Compilation output, _) = Generate();

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        Assembly assembly = Assembly.Load(image.ToArray());
        Type package = assembly.GetType("go.adapt_package")!;
        Type there = package.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic).Single(type => type.Name == "ReaderᴠReader1");
        Type back = package.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic).Single(type => type.Name == "Reader1ᴠReader");
        System.Reflection.MethodInfo fromThere = there.GetMethod("ᐧFrom", BindingFlags.Public | BindingFlags.Static)!;
        System.Reflection.MethodInfo fromBack = back.GetMethod("ᐧFrom", BindingFlags.Public | BindingFlags.Static)!;

        Assert.IsNull(fromThere.Invoke(null, [null]), "a nil Reader converts to a nil Reader1");

        object impl = Activator.CreateInstance(package.GetNestedType("Impl")!)!;
        object? adapted = fromThere.Invoke(null, [impl]);

        Assert.IsNotNull(adapted, "a non-nil Reader converts to a non-nil Reader1");
        Assert.AreSame(there, adapted.GetType(), "the value is adapted: Impl is no Reader1 in C#");
        Assert.AreSame(impl, fromBack.Invoke(null, [adapted]), "Reader(Reader1(r)) is r itself, not an adapter over the adapter");
    }
}
