// GoTypePlacementTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// GO2CS0023: a hand-written <c>[GoType]</c> declaration that does not stand directly in a <c>*_package</c> class of a
/// namespace.
/// </summary>
/// <remarks>
/// TypeGenerator completes a type by reopening <c>&lt;name&gt;_package</c> in its namespace. For a declaration anywhere
/// else that is another type: the program built, the interface it declared had no run-time shells, and every type
/// assertion to it answered false with no message. A build that would go green with members missing at run time gets an
/// error, by GeneratorDiagnostics' own rule; a declaration that runs there as a plain value gets a warning.
/// </remarks>
[TestClass]
public class GoTypePlacementTests
{
    private const string Failer = "[go.GoType] public partial interface Failer { string Error(); }";

    private static IReadOnlyList<Diagnostic> Placement(string source, out GeneratorRunResult run)
    {
        (run, IReadOnlyList<Diagnostic> diagnostics) = GeneratorSkipRecordTests.Generate(new TypeGenerator(), source);
        return diagnostics;
    }

    private static void AssertRefused(string source, string typeName)
    {
        IReadOnlyList<Diagnostic> diagnostics = Placement(source, out GeneratorRunResult run);
        Diagnostic refused = GeneratorSkipRecordTests.Single(diagnostics, "GO2CS0023", DiagnosticSeverity.Error);

        StringAssert.Contains(refused.GetMessage(), $"'{typeName}'");
        StringAssert.Contains(refused.GetMessage(), "_package");
        Assert.IsTrue(refused.Location.IsInSource, "the error names the declaration's place");
        Assert.AreEqual(typeName, refused.Location.SourceTree!.GetText().ToString(refused.Location.SourceSpan));
        Assert.IsFalse(run.GeneratedSources.Any(generated => generated.HintName.Contains(typeName)),
            "nothing is generated for a type it cannot complete");
        GeneratorSkipRecordTests.AssertGenerated(run, "main_package.good");
    }

    [TestMethod]
    public void DirectlyInANamespace() => AssertRefused($"namespace MyApp {{ {Failer} }}", "Failer");

    [TestMethod]
    public void DirectlyInAFileScopedNamespace() => AssertRefused($"namespace MyApp; {Failer}", "Failer");

    [TestMethod]
    public void InAClassOfAnotherName() => AssertRefused($"namespace MyApp {{ public static partial class Types {{ {Failer} }} }}", "Failer");

    [TestMethod]
    public void OutsideAnyNamespace() => AssertRefused(Failer, "Failer");

    [TestMethod]
    public void InAPackageClassOutsideAnyNamespace() => AssertRefused($"public static partial class my_package {{ {Failer} }}", "Failer");

    [TestMethod]
    public void InATypeInsideAPackageClass() =>
        AssertRefused($"namespace MyApp {{ public static partial class my_package {{ public partial struct outer {{ {Failer} }} }} }}", "Failer");

    [TestMethod]
    public void InAPackageClassInsideAnotherClass() =>
        AssertRefused($"namespace MyApp {{ public partial class Program {{ public static partial class my_package {{ {Failer} }} }} }}", "Failer");

    [TestMethod]
    public void AGenericInterface() =>
        AssertRefused("namespace MyApp { [go.GoType] public partial interface Giver<T> { T Give(); } }", "Giver");

    [TestMethod]
    public void AStructWithFields() => AssertRefused("namespace MyApp { [go.GoType] public partial struct Point { public int X; } }", "Point");

    // These built and ran as plain values in 1.26.11.1, so the generator says it and generates what it always did.
    [TestMethod]
    [DataRow("[go.GoType] public partial struct Marker { }", "Marker")]
    [DataRow("[go.GoType] public partial struct Marker { public static int Count; public int Two => 2; }", "Marker")]
    [DataRow("[go.GoType(\"num:nint\")] public partial struct Count;", "Count")]
    [DataRow("[go.GoType(\"[]nint\")] public partial struct Ints;", "Ints")]
    [DataRow("[go.GoType(\"map[@string, nint]\")] public partial struct Dict;", "Dict")]
    [DataRow("[go.GoType(\"[3]nint\")] public partial struct Three;", "Three")]
    [DataRow("[go.GoType(\"chan nint\")] public partial struct Pipe;", "Pipe")]
    public void AFieldlessStructAndATypeWithADefinitionAreWarnedOfAndGenerated(string declaration, string typeName)
    {
        foreach (string source in new[] { $"namespace MyApp {{ {declaration} }}", $"namespace MyApp {{ public static partial class Types {{ {declaration} }} }}" })
        {
            IReadOnlyList<Diagnostic> diagnostics = Placement(source, out GeneratorRunResult run);
            Diagnostic warned = GeneratorSkipRecordTests.Single(diagnostics, "GO2CS0023", DiagnosticSeverity.Warning);

            Assert.AreEqual(typeName, warned.Location.SourceTree!.GetText().ToString(warned.Location.SourceSpan));
            GeneratorSkipRecordTests.AssertGenerated(run, $".{typeName}.g.cs");
        }
    }

    // Outside any namespace the generated file did not parse (CS1001), so nothing that worked is refused.
    [TestMethod]
    [DataRow("[go.GoType] public partial struct Marker { }", "Marker")]
    [DataRow("public static partial class my_package { [go.GoType(\"[]nint\")] public partial struct Ints; }", "Ints")]
    public void OutsideAnyNamespaceEveryTypeIsRefused(string source, string typeName) => AssertRefused(source, typeName);

    [TestMethod]
    [DataRow("namespace MyApp { public static partial class my_package { " + Failer + " } }")]
    [DataRow("namespace MyApp; public static partial class my_package { " + Failer + " }")]
    [DataRow("namespace MyApp { namespace Inner { public static partial class my_package { " + Failer + " } } }")]
    public void InAPackageClassInANamespaceItIsCompleted(string source)
    {
        IReadOnlyList<Diagnostic> diagnostics = Placement(source, out GeneratorRunResult run);

        Assert.IsFalse(diagnostics.Any(diagnostic => diagnostic.Id == "GO2CS0023"), string.Join("; ", diagnostics));
        GeneratorSkipRecordTests.AssertGenerated(run, "my_package.Failer");
    }
}
