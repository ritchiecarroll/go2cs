// AliasedInterfacePointerRecordTests.cs - Gbtc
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
/// One pointer adapter for a type and an interface that two records name: once by the interface's own name and once by
/// another package's alias of it (<c>type Tty = tty.Tty</c>). The converter writes a record per spelling, and the
/// second made the adapter class again (CS0102, CS0111). lazygit's gocui does this with tcell's Tty (2026-12-23).
/// </summary>
[TestClass]
public class AliasedInterfacePointerRecordTests
{
    private const string PackageSource =
        """
        namespace go;

        partial class aliasrec_package {

        partial struct wrap {
            internal nint n;
        }

        internal static nint Start(this ref wrap w) { w.n++; return w.n; }

        partial interface Tty {
            nint Start();
        }

        } // end aliasrec_package
        """;

    private const string PackageInfo =
        """
        using go;

        [assembly: GoImplement<wrap, go.aliasrec_package.Tty>(Pointer = true)]
        [assembly: GoImplement<wrap, cellꓸTty>(Pointer = true)]

        namespace go;

        [GoPackage("aliasrec")]
        public static partial class aliasrec_package
        {
            public partial interface Tty {}
            internal partial struct wrap {}
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using static go.aliasrec_package;
        global using System;
        global using any = System.Object;
        global using cellꓸTty = go.aliasrec_package.Tty;
        """;

    [TestMethod]
    public void TwoRecordsOfOneInterfaceMakeOneAdapter()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("aliasrec",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "aliasrec.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "aliasrec.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        int adapters = driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Count(source => source.HintName.Contains("wrap") && source.HintName.Contains("-ptr"));

        Assert.AreEqual(1, adapters, "one adapter class for the pair");
    }
}
