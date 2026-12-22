// EmbeddedInterfaceTieTests.cs - Gbtc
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
/// The forwarder of a method promoted from an embedded struct ranks against the methods of the interfaces the struct
/// embeds: a tie promotes neither, and a shallower interface keeps the name.
/// </summary>
/// <remarks>
/// The behavioral row is PromotedForeignDepth (ifacetie.go), across packages too. The forwarder was minted whatever the
/// interfaces held, so an assertion, reflect and fmt found a method Go does not have, or reflect called the deeper one.
/// </remarks>
[TestClass]
public class EmbeddedInterfaceTieTests
{
    private const string Package =
        """
        using go;

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] partial interface Decoder
            {
                @string Decode();
            }

            [GoType] partial struct C
            {
            }

            public static @string Decode(this C _) { return "C"; }
            public static @string Other(this C _) { return "other"; }

            [GoType] partial struct Mid
            {
                /*embed*/ public C C;
            }

            [GoType] partial struct WIface
            {
                /*embed*/ public Decoder Decoder;
            }

            [GoType] partial struct Tie
            {
                /*embed*/ public C C;
                /*embed*/ public Decoder Decoder;
            }

            [GoType] partial struct Near
            {
                /*embed*/ public Mid Mid;
                /*embed*/ public Decoder Decoder;
            }

            [GoType] partial struct Far
            {
                /*embed*/ public C C;
                /*embed*/ public WIface WIface;
            }

            [GoType] partial struct TieBelow
            {
                /*embed*/ public Mid Mid;
                /*embed*/ public WIface WIface;
            }

            [GoType] partial struct Named
            {
                /*embed*/ public C C;
                public Decoder D;
            }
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
    private static string PartOf(string structName)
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
            .Where(tree => System.IO.Path.GetFileName(tree.FilePath).Contains($".{structName}.", StringComparison.Ordinal))
            .Select(tree => tree.ToString())];

        Assert.AreNotEqual(0, parts.Length, $"the generator wrote a part for {structName}");

        return string.Join("\n", parts);
    }

    [TestMethod]
    [DataRow("Tie", "AMBIGUOUS")]
    [DataRow("TieBelow", "AMBIGUOUS")]
    [DataRow("Near", "SHADOWED")]
    public void AnInterfaceAsShallowTakesTheNameFromTheStruct(string structName, string says)
    {
        string part = PartOf(structName);

        Assert.IsFalse(part.Contains(" Decode(this ", StringComparison.Ordinal), "no Decode forwarder:\n" + part);
        StringAssert.Contains(part, $"Decode' {(says == "AMBIGUOUS" ? "promotion is " : "is ")}{says}");
        StringAssert.Contains(part, " Other(this ", "a name the interface does not hold is promoted still");
    }

    [TestMethod]
    [DataRow("Far")]
    [DataRow("Named")]
    public void ADeeperInterfaceOrANamedFieldTakesNothing(string structName) =>
        StringAssert.Contains(PartOf(structName), " Decode(this ");
}
