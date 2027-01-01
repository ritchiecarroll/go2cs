// KeywordNamedEmbedTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A struct that embeds an interface whose Go name is a C# keyword (<c>type this interface{ Pull() nint }</c>). The
/// embed's field has that name, and the name read from its symbol carries no <c>@</c>: each forward to a member of the
/// interface writes it (<c>m_box.Value.@this.Pull()</c>), or the generated file does not parse (CS0501, CS1520).
/// The behavioral row is IfaceFieldEmbedAdapter (keywordnames.go).
/// </summary>
[TestClass]
public class KeywordNamedEmbedTests
{
    private const string PackageSource =
        """
        namespace go;

        partial class kwembed_package {

        partial interface @this {
            nint Pull();
        }

        partial interface puller {
            nint Pull();
            nint Status();
        }

        // Several embeds: each member goes to the field whose interface declares it.
        partial struct pair {
            /*embed*/ internal @this @this;
            internal nint n;
        }

        internal static nint Status(this pair p) => p.n;

        // One embedded interface, promoted whole.
        partial struct only {
            /*embed*/ internal @this @this;
        }

        // A Go interface named `bool` is Δbool in C#; the field that embeds it keeps Go's name.
        partial interface Δbool {
            nint Pull();
        }

        partial struct renamed {
            /*embed*/ internal Δbool @bool;
        }

        // The interface below a struct embed.
        partial struct below {
            /*embed*/ internal only only;
            internal nint n;
        }

        internal static nint Status(this below b) => b.n;

        } // end kwembed_package
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using static go.kwembed_package;
        global using System;
        global using any = System.Object;
        """;

    private static string PackageInfo(string record) =>
        $$"""
        using go;

        [assembly: {{record}}]

        namespace go;

        [GoPackage("kwembed")]
        public static partial class kwembed_package
        {
            internal partial interface @this {}
            internal partial interface puller {}
            internal partial struct pair {}
            internal partial struct only {}
            internal partial interface Δbool {}
            internal partial struct renamed {}
            [GoBoxViews] internal partial struct below {}
        }
        """;

    [TestMethod]
    [DataRow("GoImplement<pair, @this>(Promoted = true)] [assembly: GoImplement<pair, puller>", "@this.Pull()")]
    [DataRow("GoImplement<pair, puller>(Pointer = true)", "@this.Pull()")]
    [DataRow("GoImplement<only, @this>(Promoted = true)", "@this.Pull()")]
    [DataRow("GoImplement<only, @this>(Pointer = true)", "@this.Pull()")]
    [DataRow("GoImplement<below, puller>(Pointer = true)", "@this.Pull()")]
    [DataRow("GoImplement<renamed, Δbool>(Promoted = true)", "@bool.Pull()")]
    [DataRow("GoImplement<renamed, Δbool>(Pointer = true)", "@bool.Pull()")]
    public void TheForwardNamesTheFieldAsCSharpDoes(string record, string forward)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("kwembed",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "kwembed.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo(record), options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "kwembed.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        string implementation = string.Join("\n", driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Select(source => source.SourceText.ToString()));

        StringAssert.Contains(implementation, forward);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));
    }
}
