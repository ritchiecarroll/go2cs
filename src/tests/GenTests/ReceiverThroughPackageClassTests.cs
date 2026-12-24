// ReceiverThroughPackageClassTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A method whose receiver names the type through its package class is the type's own, and no method of another package
/// class's type of the same name.
/// </summary>
/// <remarks>
/// The behavioral row is MethodHolderNames (embeds.go). Two classes with one type name are a test assembly:
/// encoding/gob has <c>gob_package.Point</c> and <c>gob_test_package.Point</c>.
/// </remarks>
[TestClass]
public class ReceiverThroughPackageClassTests
{
    private const string Package =
        """
        using go;

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] partial struct C
            {
            }

            public static @string Decode(this C _) { return "C"; }
            public static @string Other(this C _) { return "other"; }

            [GoType] partial struct Point
            {
                /*embed*/ public C C;
            }

            [GoType] partial struct List<K, V>
            {
                /*embed*/ public C C;
            }
        }

        [GoPackage("main_test")]
        public static partial class main_test_package
        {
            [GoType] partial struct Point
            {
                /*embed*/ public main_package.C C;
            }
        }

        public static class Holders
        {
            public static @string Other(this ref main_package.Point p) => "Point";
            public static @string Decode(this main_test_package.Point p) => "test Point";
            public static @string Decode<A, B>(this main_package.List<A, B> l) => "List";
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The parts the TypeGenerator writes for one struct of Package, once every generated part compiles.
    private static string PartOf(string typeName)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        IEnumerable<MetadataReference> references = trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(Package, options, path: @"C:\go2cs\src\core\main\main.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\main\obj\main.GlobalUsings.g.cs")],
            references, new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => diagnostic.ToString())];

        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));

        string[] parts = [.. output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => System.IO.Path.GetFileName(tree.FilePath).Contains($"go.{typeName}", StringComparison.Ordinal))
            .Select(tree => tree.ToString())];

        Assert.AreNotEqual(0, parts.Length, $"the generator wrote a part for {typeName}");

        return string.Join("\n", parts);
    }

    [TestMethod]
    [DataRow("main_package.Point", "Other", "Decode")]
    [DataRow("main_test_package.Point", "Decode", "Other")]
    [DataRow("main_package.List", "Decode", "Other")]
    public void OnlyItsOwnMethodsHideThePromotedOnes(string typeName, string own, string promoted)
    {
        string part = PartOf(typeName);

        Assert.IsFalse(part.Contains($" {own}(this ", StringComparison.Ordinal) || part.Contains($" {own}<K, V>(this ", StringComparison.Ordinal), $"{typeName} declares {own}:\n{part}");
        Assert.IsTrue(part.Contains($" {promoted}(this ", StringComparison.Ordinal) || part.Contains($" {promoted}<K, V>(this ", StringComparison.Ordinal), $"{typeName} promotes {promoted}:\n{part}");
    }
}
