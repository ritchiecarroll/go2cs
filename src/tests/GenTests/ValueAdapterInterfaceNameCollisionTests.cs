// ValueAdapterInterfaceNameCollisionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A FOREIGN value type converted to TWO interfaces that share a simple name — the package's own <c>Clock</c>
/// and the foreign <c>lib.Clock</c> — composed one value-adapter class twice: k8s.io/client-go's util/flowcontrol
/// against k8s.io/utils/clock (CS0102, CS0579, CS0111, CS8646). Within a colliding group the FOREIGN interface
/// now takes its package prefix (<c>lib_RealClockᴠlib_Clock</c>) and the local one stays bare; a group of one
/// composes exactly the name it always did. The converter's valueAdapterNameCollisionSet (adapterNameCollisions.go) resolves the cast sites
/// to the same names from the same records.
/// </summary>
[TestClass]
public class ValueAdapterInterfaceNameCollisionTests
{
    private const string ProductionSource =
        """
        namespace go
        {
            public interface IValueAdapter { object? Value { get; } }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            public static partial class lib_package
            {
                public partial interface PassiveClock
                {
                    int Now();
                }

                public partial interface Clock : PassiveClock
                {
                    void Sleep(int d);
                }

                public partial struct RealClock
                {
                    public int Base;
                }

                public static int Now(this RealClock c) => c.Base;

                public static void Sleep(this RealClock c, int d) { }
            }
        }
        """;

    private const string LocalInterfaceSource =
        """
        namespace go
        {
            public static partial class main_package
            {
                internal partial interface Clock : global::go.lib_package.PassiveClock
                {
                    void Sleep(int d);
                }
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
        yield return MetadataReference.CreateFromFile(typeof(System.ComponentModel.EditorBrowsableAttribute).Assembly.Location);
    }

    private static (List<string> AdapterClasses, List<Diagnostic> Errors) Generate(params string[] records)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create(
            "value-collision-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        string consumingSource = $"using go;\n\n{string.Join("\n", records)}\n\nnamespace go;\n\npublic static partial class main_package {{ }}\n";

        CSharpCompilation consuming = CSharpCompilation.Create(
            "value-collision-consumer",
            [CSharpSyntaxTree.ParseText(consumingSource, parseOptions), CSharpSyntaxTree.ParseText(LocalInterfaceSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<string> adapterClasses = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .SelectMany(source => source.SourceText.ToString().Split('\n'))
            .Where(line => line.Contains(" sealed class ") && line.Contains("ᴠ"))
            .Select(line => line.Trim().Split(' ')[3])
            .OrderBy(name => name, System.StringComparer.Ordinal)
            .ToList();

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();

        return (adapterClasses, errors);
    }

    [TestMethod]
    public void TheForeignInterfaceOfACollidingGroupTakesItsPackagePrefix()
    {
        (List<string> classes, List<Diagnostic> errors) = Generate(
            "[assembly: GoImplement<global::go.lib_package.RealClock, global::go.main_package.Clock>]",
            "[assembly: GoImplement<global::go.lib_package.RealClock, global::go.lib_package.Clock>]",
            "[assembly: GoImplement<global::go.lib_package.RealClock, global::go.lib_package.PassiveClock>]");

        CollectionAssert.AreEqual(
            new[] { "lib_RealClockᴠClock", "lib_RealClockᴠPassiveClock", "lib_RealClockᴠlib_Clock" },
            classes,
            $"generated: {string.Join(", ", classes)}");

        Assert.AreEqual(0, errors.Count, $"the adapters must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}");
    }

    [TestMethod]
    public void AGroupOfOneKeepsTheBareName()
    {
        (List<string> classes, List<Diagnostic> errors) = Generate(
            "[assembly: GoImplement<global::go.lib_package.RealClock, global::go.lib_package.Clock>]");

        CollectionAssert.AreEqual(new[] { "lib_RealClockᴠClock" }, classes, $"generated: {string.Join(", ", classes)}");
        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}");
    }
}
