// NestedNamespaceForwarderTests.cs - Gbtc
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
/// A cross-package promoted forwarder calls the promoted method in EXTENSION form
/// (<c>target.ExitError.Value.Error()</c>), which C# binds only where the declaring class's namespace is in scope:
/// the forwarder's own and enclosing namespaces, and the file's usings. os/exec's methods are declared in
/// <c>go.os</c>, so <c>struct{ *exec.ExitError }</c> in a module package (<c>go.example</c>) or in package main
/// (<c>go</c>) failed CS1929 on every promoted method (lane H, 2026-12-05, k8s.io/utils exec's ExitErrorWrapper).
/// The generated file now carries <c>using global::go.os;</c> for such a method.
/// </summary>
[TestClass]
public class NestedNamespaceForwarderTests
{
    private const string GolibSource =
        """
        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            public class GoPackageAttribute : System.Attribute
            {
                public GoPackageAttribute(string name) { }
            }

            public class GoRecvAttribute : System.Attribute { }
        }
        """;

    // os/exec's shape: a package class in the NESTED namespace go.os, its methods beside it.
    private const string PackageExec =
        """
        namespace go.os
        {
            [global::go.GoPackage("exec")]
            public static partial class exec_package
            {
                public partial struct ExitError { public int N; }

                public static string Error(this global::go.ж<ExitError> Ꮡe) => "";

                public static int Code(this ExitError e) => e.N;
            }
        }

        // A KEYWORD segment: internal/abi's namespace is go.@internal, and its using must keep the escape.
        namespace go.@internal
        {
            [global::go.GoPackage("abi")]
            public static partial class abi_package
            {
                public partial struct Type { public int N; }

                public static int Size(this global::go.ж<Type> Ꮡt) => 0;
            }
        }
        """;

    // A package in the ROOT namespace: the control, whose methods every go.* namespace already sees.
    private const string PackageRoot =
        """
        namespace go
        {
            [GoPackage("rt")]
            public static partial class rt_package
            {
                public partial struct Plain { }

                public static int Size(this Plain p) => 0;
            }
        }
        """;

    private const string ModuleConsumer =
        """
        using go;

        namespace go.example
        {
            [GoPackage("lib")]
            public static partial class lib_package
            {
                [GoType] partial struct Wrapper
                {
                    public partial ref ж<global::go.os.exec_package.ExitError> ExitError { get; }
                }

                [GoType] partial struct ByValue
                {
                    public partial ref global::go.os.exec_package.ExitError ExitError { get; }
                }

                [GoType] partial struct Keyword
                {
                    public partial ref ж<global::go.@internal.abi_package.Type> Type { get; }
                }

                [GoType] partial struct Control
                {
                    public partial ref global::go.rt_package.Plain Plain { get; }
                }
            }
        }
        """;

    private const string MainConsumer =
        """
        using go;

        namespace go
        {
            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] partial struct Wrapper
                {
                    public partial ref ж<global::go.os.exec_package.ExitError> ExitError { get; }
                }
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static Dictionary<string, string> Generate(string consumerSource)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);
        List<MetadataReference> references = [.. CoreReferences()];

        foreach ((string name, string source) in new[] { ("nn-golib", GolibSource), ("nn-exec", PackageExec), ("nn-rt", PackageRoot) })
        {
            CSharpCompilation upstream = CSharpCompilation.Create(name, [CSharpSyntaxTree.ParseText(source, parseOptions)], references, libraryOptions);

            using MemoryStream image = new();
            EmitResult emitted = upstream.Emit(image);
            Assert.IsTrue(emitted.Success, $"{name} must emit clean: {string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error))}");

            references.Add(MetadataReference.CreateFromImage(image.ToArray()));
        }

        CSharpCompilation consumer = CSharpCompilation.Create("nn-consumer", [CSharpSyntaxTree.ParseText(consumerSource, parseOptions)], references, libraryOptions);

        GeneratorDriverRunResult result = CSharpGeneratorDriver.Create(new TypeGenerator()).RunGenerators(consumer).GetRunResult();

        foreach (GeneratorRunResult each in result.Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Assert.AreEqual(0, result.Diagnostics.Length, $"the generator must report no diagnostics: {string.Join("; ", result.Diagnostics)}");

        return result.Results.SelectMany(generator => generator.GeneratedSources).ToDictionary(source => source.HintName, source => source.SourceText.ToString());
    }

    private static string GeneratedFor(Dictionary<string, string> sources, string qualifiedStruct)
    {
        string? key = sources.Keys.FirstOrDefault(hint => hint.Contains($"{qualifiedStruct}.g.cs"));
        Assert.IsNotNull(key, $"the TypeGenerator must generate for {qualifiedStruct}; got: {string.Join(", ", sources.Keys)}");
        return sources[key!];
    }

    [TestMethod]
    public void AModulePackageForwarderImportsTheNestedNamespace()
    {
        Dictionary<string, string> sources = Generate(ModuleConsumer);

        foreach (string structName in new[] { "Wrapper", "ByValue" })
        {
            string generated = GeneratedFor(sources, $"lib_package.{structName}");

            // Precondition: the promoted methods are forwarded, in extension form.
            StringAssert.Contains(generated, ".Code()", $"{structName} forwards Code");

            StringAssert.Contains(generated, "using global::go.os;", $"{structName}'s forwarders bind go.os's extension methods");
        }

        // A keyword segment keeps its escape: `using global::go.internal;` does not parse.
        string keyword = GeneratedFor(sources, "lib_package.Keyword");

        StringAssert.Contains(keyword, ".Size()", "Keyword forwards Size");
        StringAssert.Contains(keyword, "using global::go.@internal;", $"the keyword segment is escaped:\n{keyword}");

        // Control: a method declared in the ROOT namespace is already in scope from go.example.
        string control = GeneratedFor(sources, "lib_package.Control");

        StringAssert.Contains(control, ".Size()", "the control forwards Size");
        Assert.IsFalse(control.Contains("using global::go;"), $"a root-namespace method adds no using:\n{control}");
    }

    [TestMethod]
    public void APackageMainForwarderImportsTheNestedNamespace()
    {
        string generated = GeneratedFor(Generate(MainConsumer), "main_package.Wrapper");

        StringAssert.Contains(generated, ".Error()", "precondition: the box-receiver method is forwarded");
        StringAssert.Contains(generated, "using global::go.os;", "package main's namespace go does not enclose go.os either");
    }
}
