// AdapterTierInternalTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// The ᴠ adapter tier is converter plumbing, so it is INTERNAL even when both of its sides are public
/// (COORD ruling ADAPTER-TIER-INTERNAL, 2026-12-11). The converter names an adapter only by its bare composed
/// name, inside the package that declares it, and golib reaches one only through <c>IInterfaceAdapter</c> /
/// <c>IValueAdapter</c>. A metadata census of every published nugetgo module and of 208 standard-library
/// assemblies found no adapter type referenced from another assembly. A public adapter was surface that no
/// one could use and that the binary-compatibility guard had to police: twelve of them left with the
/// named-interface embed coverage and reddened the 1.26.12.1 pack. Both arms are pinned here: the
/// interface-sourced adapter (<c>SourceᴠTarget</c>) and the value adapter over a foreign struct
/// (<c>pkg_StructᴠIface</c>), each with public sides, each emitted internal and still compiling. So is the other half of
/// the split: a POINTER-form adapter (<c>pkg_StructжIface</c>) with public sides stays PUBLIC, because another assembly
/// does bind one (os over io/fs's <c>PathErrorжerror</c>; made internal, the std build reads CS0122 forty times).
/// </summary>
[TestClass]
public class AdapterTierInternalTests
{
    private const string InterfacePackage =
        """
        namespace go;

        [GoPackage("adapt")]
        public static partial class adapt_package
        {
            partial interface Reader { nint Read(); }

            partial interface Reader1 { nint Read(); }
        }
        """;

    private const string InterfacePackageInfo =
        """
        using go;

        [assembly: GoImplement<global::go.adapt_package.Reader, global::go.adapt_package.Reader1>]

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

    [TestMethod]
    public void AnInterfaceAdapterWithPublicSidesIsInternal()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("adapt",
            [
                CSharpSyntaxTree.ParseText(InterfacePackage, options, path: "adapt.cs"),
                CSharpSyntaxTree.ParseText(InterfacePackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "adapt.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        Type package = Assembly.Load(image.ToArray()).GetType("go.adapt_package")!;
        Type adapter = package.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic).Single(type => type.Name == "ReaderᴠReader1");

        Assert.IsTrue(package.GetNestedType("Reader")!.IsNestedPublic && package.GetNestedType("Reader1")!.IsNestedPublic, "both sides are public");
        Assert.IsTrue(adapter.IsNestedAssembly, $"the adapter is internal, not {adapter.Attributes & TypeAttributes.VisibilityMask}");
    }

    // The value arm: a PUBLIC foreign struct adapted to a PUBLIC interface of the consuming package.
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
                public partial struct Outer
                {
                    public int N;
                }

                public static int O(this Outer target) => target.N;
            }
        }
        """;

    private const string ConsumingSource =
        """
        using go;

        [assembly: GoImplement<global::go.lib_package.Outer, global::go.main_package.Getter>]

        namespace go;

        public static partial class main_package
        {
            public partial interface Getter
            {
                int O();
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

    [TestMethod]
    public void AValueAdapterWithPublicSidesIsInternal()
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create("tier-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation consuming = CSharpCompilation.Create("tier-consumer",
            [CSharpSyntaxTree.ParseText(ConsumingSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<string> adapters = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .Where(source => source.HintName.Contains("Getter"))
            .Select(source => source.SourceText.ToString())
            .ToList();

        Assert.AreEqual(1, adapters.Count, "exactly one adapter is generated for the record");

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();
        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}\n{adapters[0]}");

        StringAssert.Contains(adapters[0], "internal sealed class lib_OuterᴠGetter", adapters[0]);
        Assert.IsFalse(adapters[0].Contains("public sealed class lib_OuterᴠGetter"), adapters[0]);
    }

    // The pointer arm: the same public sides, adapted through the pointer (`*lib.Outer` to main.Getter).
    private const string PointerProductionSource =
        """
        namespace go
        {
            public class ж<T>
            {
                public static readonly ж<T> NilBox = new(default!);
                public ж(T value) { Value = value; }
                public T Value;
            }

            public interface IжAdapter { object? Box { get; } }

            public static class AdapterRegistry
            {
                public static void Register(System.Type boxType, System.Type interfaceType, System.Func<object, object> factory) { }
            }

            public sealed class GoDeferredRegistrations
            {
                public static readonly GoDeferredRegistrations Adapters = new();
                public void Defer(System.Action register) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            public static partial class lib_package
            {
                public partial struct Outer
                {
                    public int N;
                }

                // `func (o *Outer) O() int`: a pointer receiver, so only *Outer implements Getter.
                public static int O(this ж<Outer> Ꮡo) => Ꮡo.Value.N;
            }
        }
        """;

    private const string PointerConsumingSource =
        """
        using go;

        [assembly: GoImplement<global::go.lib_package.Outer, global::go.main_package.Getter>(Pointer = true)]

        namespace go;

        public static partial class main_package
        {
            public partial interface Getter
            {
                int O();
            }
        }
        """;

    // What a package's own C# adds to one of its adapters, as reflect does to rtypeжType.
    private const string AdapterPart =
        """
        namespace go;

        public static partial class main_package
        {
            partial class lib_OuterжGetter
            {
                internal object? Held() => Box;
            }
        }
        """;

    [TestMethod]
    public void APointerAdapterWithPublicSidesStaysPublic() =>
        ReadPointerAdapter("public sealed class lib_OuterжGetter", PointerConsumingSource);

    /// <summary>
    /// A library built without twins, as deploy-core's is, stopped with CS0260: only the twins made an adapter partial.
    /// </summary>
    [TestMethod]
    public void AnAdapterThePackageAddsAPartToIsPartialWithoutTwins() =>
        ReadPointerAdapter("public sealed partial class lib_OuterжGetter", PointerConsumingSource, AdapterPart);

    private static void ReadPointerAdapter(string declaration, params string[] consumingSources)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create("tier-pointer-production",
            [CSharpSyntaxTree.ParseText(PointerProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation consuming = CSharpCompilation.Create("tier-pointer-consumer",
            consumingSources.Select(source => CSharpSyntaxTree.ParseText(source, parseOptions)),
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<string> adapters = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .Where(source => source.HintName.Contains("Getter"))
            .Select(source => source.SourceText.ToString())
            .ToList();

        Assert.AreEqual(1, adapters.Count, "exactly one adapter is generated for the record");

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();
        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}\n{adapters[0]}");

        StringAssert.Contains(adapters[0], declaration, adapters[0]);
        Assert.IsFalse(adapters[0].Contains(declaration.Replace("public", "internal")), adapters[0]);
    }
}
