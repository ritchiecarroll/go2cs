// RecompiledSuiteConversionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A test suite that is compiled together with the sources of the package under test holds two package classes in one
/// assembly, <c>chk_package</c> and <c>chk_test_package</c>. A conversion between a struct of the one and a struct of the
/// other, <c>mine(chk.Named{})</c>, names each type through its own class (issue 118).
/// </summary>
/// <remarks>
/// The ImplicitConvGenerator told a type of another package by its assembly alone. So the operator in <c>mine</c> said
/// <c>Named</c>, which <c>chk_test_package</c> does not have (CS0246); and where that class declares a <c>Named</c> of its own,
/// it stood in for the package's (CS0555).
/// </remarks>
[TestClass]
public class RecompiledSuiteConversionTests
{
    private const string Attributes =
        """
        namespace go
        {
            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplicitConvAttribute<TSource, TTarget> : System.Attribute
            {
                public bool Inverted { get; set; }
                public bool Indirect { get; set; }
                public string? ValueType { get; set; }
            }
        }
        """;

    // The two classes; the records are in a file of their own, as in a converted suite.
    private static string Suite(string testMembers) =>
        $$"""
        using go;

        namespace go;

        public static partial class chk_package
        {
            public partial struct Named
            {
                public nint V;

                public Named(nint V = default!) { this.V = V; }
            }

            public partial struct Twin
            {
                public nint V;

                public Twin(nint V = default!) { this.V = V; }
            }
        }

        public static partial class chk_test_package
        {
            internal partial struct mine
            {
                internal nint V;

                internal mine(nint V = default!) { this.V = V; }
            }

            public partial struct Named
            {
                public nint V;

                public Named(nint V = default!) { this.V = V; }
            }

        {{testMembers}}
        }
        """;

    [TestMethod]
    public void AStructOfThePackageUnderTestIsNamedThroughItsClass()
    {
        (GeneratorRunResult run, Diagnostic[] errors) = Run(
            Suite(
                """
                    internal static nint Own(chk_package.Named value) => ((mine)value).V;
                    internal static nint Back(mine value) => ((chk_package.Named)value).V;
                """),
            """
            using go;

            [assembly: GoImplicitConv<go.chk_package.Named, go.chk_test_package.mine>]
            [assembly: GoImplicitConv<go.chk_test_package.mine, go.chk_package.Named>]

            namespace go;

            public static partial class chk_test_package { }
            """);

        Assert.AreEqual(2, run.GeneratedSources.Length, "each direction has its operator");
        Assert.AreEqual(0, errors.Length, $"both casts must compile: {Text(errors)}");
    }

    [TestMethod]
    public void TwoStructsOfOneNameConvertBothWays()
    {
        (GeneratorRunResult run, Diagnostic[] errors) = Run(
            Suite(
                """
                    internal static nint Own(chk_package.Named value) => ((Named)value).V;
                    internal static nint Back(Named value) => ((chk_package.Named)value).V;
                """),
            """
            using go;

            [assembly: GoImplicitConv<go.chk_package.Named, go.chk_test_package.Named>]
            [assembly: GoImplicitConv<go.chk_test_package.Named, go.chk_package.Named>]

            namespace go;

            public static partial class chk_test_package { }
            """);

        Assert.AreEqual(2, run.GeneratedSources.Length, "each direction has its operator, though the two names are equal");
        Assert.AreEqual(0, errors.Length, $"both casts must compile: {Text(errors)}");
    }

    // A record between a type and itself, in two spellings, has no operator (J441, CS0555).
    [TestMethod]
    public void ATypeHasNoConversionToItself()
    {
        (GeneratorRunResult run, Diagnostic[] errors) = Run(
            Suite("    internal static nint Own(chk_package.Named value) => value.V;"),
            """
            using go;

            [assembly: GoImplicitConv<go.chk_package.Named, global::go.chk_package.Named>]

            namespace go;

            public static partial class chk_package { }
            """);

        Assert.AreEqual(0, run.GeneratedSources.Length, "no operator converts a type to itself");
        Assert.AreEqual(0, errors.Length, Text(errors));
    }

    // The control: a pair of the package's own, recorded in its own file, is named by its simple name as ever.
    [TestMethod]
    public void APairOfOneClassKeepsItsSimpleNames()
    {
        (GeneratorRunResult run, Diagnostic[] errors) = Run(
            Suite("    internal static nint Own(chk_package.Named value) => ((chk_package.Twin)value).V;"),
            """
            using go;

            [assembly: GoImplicitConv<go.chk_package.Named, go.chk_package.Twin>]

            namespace go;

            public static partial class chk_package { }
            """);

        Assert.AreEqual(0, errors.Length, $"the cast must compile: {Text(errors)}");
        StringAssert.Contains(run.GeneratedSources.Single().SourceText.ToString(), "implicit operator Twin(Named src) => new Twin(src.V);");
    }

    private static string Text(Diagnostic[] errors) => string.Join("; ", errors.Select(error => error.ToString()));

    private static (GeneratorRunResult run, Diagnostic[] errors) Run(params string[] sources)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        List<MetadataReference> references =
        [
            MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
            MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"))
        ];

        CSharpCompilation attributes = CSharpCompilation.Create("recompiled-attributes", [CSharpSyntaxTree.ParseText(Attributes, parseOptions)], references, libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = attributes.Emit(image);
        Assert.IsTrue(emitted.Success, $"the attribute assembly must emit clean: {string.Join("; ", emitted.Diagnostics)}");
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        CSharpCompilation consumer = CSharpCompilation.Create("recompiled-tests", sources.Select(source => CSharpSyntaxTree.ParseText(source, parseOptions)), references, libraryOptions);

        CSharpGeneratorDriver.Create(new ImplicitConvGenerator())
            .RunGeneratorsAndUpdateCompilation(consumer, out Compilation updated, out _);

        GeneratorRunResult run = CSharpGeneratorDriver.Create(new ImplicitConvGenerator()).RunGenerators(consumer).GetRunResult().Results.Single();

        Assert.IsNull(run.Exception, $"the generator must not throw: {run.Exception}");

        return (run, [.. updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)]);
    }
}
