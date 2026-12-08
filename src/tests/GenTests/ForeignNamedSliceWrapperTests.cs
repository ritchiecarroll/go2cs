// ForeignNamedSliceWrapperTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A defined type over ANOTHER package's named slice, x/text collate/build's <c>type entrySort
/// colltab.ContractTrieSet</c>, is a slice in Go: its sort methods take <c>len(fe)</c> and index <c>fe[i]</c>. The
/// base arrives as compiled metadata, where the slice walk read no definition, so the TypeGenerator gave it the plain
/// named-base wrapper, with no slice surface: CS0315 at <c>len</c> and CS0021 at each index, and the package did not
/// build. The base's own package gave it the slice template, so its element is read there, as a symbol.
/// </summary>
[TestClass]
public class ForeignNamedSliceWrapperTests
{
    private const string FilePath = @"C:\go2cs\src\core\fstest\fstest.cs";

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The other package: a named slice of a struct (colltab.ContractTrieSet's shape), a GENERIC named slice, and a
    // named struct, each with the [GoType] definition the converter writes.
    private const string Upstream =
        """
        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            [GoType] public partial struct Entry
            {
                public nint N;
            }

            [GoType("[]Entry")] public partial struct Set;

            [GoType("[]T")] public partial struct Seq<T>;

            [GoType] public partial struct Point
            {
                public nint X;
            }
        }
        """;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static readonly CSharpParseOptions s_options = new(LanguageVersion.Preview);

    private static readonly CSharpCompilationOptions s_compilationOptions = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);

    private static SyntaxTree Usings(string assembly) =>
        CSharpSyntaxTree.ParseText(TemplateUsings, s_options, path: $@"C:\go2cs\src\core\{assembly}\obj\{assembly}.GlobalUsings.g.cs");

    // The other package, generated and compiled to an image, as a <ProjectReference> reaches a converted project.
    private static MetadataReference UpstreamReference()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("lib",
            [CSharpSyntaxTree.ParseText(Upstream, s_options, path: @"C:\go2cs\src\core\lib\lib.cs"), Usings("lib")],
            References(), s_compilationOptions);

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, "the upstream package does not compile:\n" +
            string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return MetadataReference.CreateFromImage(image.ToArray());
    }

    private static (Diagnostic[] errors, Dictionary<string, string> generated) Run(string declarations)
    {
        string source =
            $$"""
            namespace go;

            [GoPackage("fstest")]
            public static partial class fstest_package
            {
            {{declarations}}
            }
            """;

        CSharpCompilation compilation = CSharpCompilation.Create("fstest",
            [CSharpSyntaxTree.ParseText(source, s_options, path: FilePath), Usings("fstest")],
            References().Append(UpstreamReference()), s_compilationOptions);

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Diagnostic[] errors = output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && diagnostic.Location.SourceTree?.FilePath == FilePath)
            .ToArray();

        Dictionary<string, string> generated = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .ToDictionary(tree => Path.GetFileName(tree.FilePath), tree => tree.ToString());

        return (errors, generated);
    }

    private static string Part(Dictionary<string, string> generated, string name) =>
        generated.Values.FirstOrDefault(text => text.Contains($"partial struct {name}", StringComparison.Ordinal)) ??
        throw new AssertFailedException($"no generated part for {name}; parts: " + string.Join(", ", generated.Keys));

    [TestMethod]
    public void ADefinedTypeOverAForeignNamedSliceIsASlice()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.Set")] partial struct entrySort;

                // A local hop over the foreign one: the walk crosses into metadata at its second step.
                [GoType("entrySort")] partial struct entryView;

                // x/text's sort methods, the conversions both ways, slicing and a range, over the wrapper and the hop.
                internal static nint Probe(entrySort fe, entryView view, lib_package.Set set, nint i, nint j) {
                    (fe[i], fe[j]) = (fe[j], fe[i]);
                    bool less = fe[i].N < fe[j].N;
                    entrySort fromBase = set;
                    lib_package.Set toBase = fe;
                    entrySort window = fe[1..];
                    entryView fromHop = fe;
                    nint sum = 0;
                    foreach (lib_package.Entry entry in view)
                        sum += entry.N;
                    return len(fe) + len(view) + len(window) + len(fromBase) + len(toBase) + len(fromHop) + view[0].N + sum + (less ? 1 : 0);
                }
            """);

        Assert.AreEqual(0, errors.Length, "the slice forms do not compile over the foreign named slice:\n" +
            string.Join("\n", errors.Select(error => error.ToString())));

        foreach (string name in (string[])["entrySort", "entryView"])
        {
            StringAssert.Contains(Part(generated, name),
                $"partial struct {name} : ISlice<global::go.lib_package.Entry>, ISupportMake<{name}>, ISliceWrap<{name}, global::go.lib_package.Entry>",
                $"{name} did not take the slice template");
        }

        StringAssert.Contains(Part(generated, "entrySort"), "public static implicit operator entrySort(global::go.lib_package.Set value)",
            "the wrapper does not convert from its foreign base");
    }

    [TestMethod]
    public void AForeignGenericNamedSliceAndAForeignStructKeepTheirWrappers()
    {
        // A generic base's open definition names its element in its own type parameter, which would not bind here, so
        // it keeps the plain wrapper it had; a struct base keeps its forwarded fields.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.Seq<nint>")] partial struct seqView;

                [GoType("global::go.lib_package.Point")] partial struct pointView;

                internal static nint Probe(seqView s, pointView p) => p.X + (s == default ? 0 : 1);
            """);

        Assert.AreEqual(0, errors.Length, "the wrappers no longer compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        Assert.IsFalse(Part(generated, "seqView").Contains("ISlice<", StringComparison.Ordinal), "the generic base took the slice template");
        Assert.IsFalse(Part(generated, "pointView").Contains("ISlice<", StringComparison.Ordinal), "the struct base took the slice template");
        StringAssert.Contains(Part(generated, "pointView"), "ref nint X", "the struct base lost its forwarded field");
    }
}
