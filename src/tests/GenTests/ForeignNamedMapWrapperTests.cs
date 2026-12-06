// ForeignNamedMapWrapperTests.cs - Gbtc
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
/// A defined type over ANOTHER package's named map, <c>type Headers otherpkg.Header</c> (net/http's own test has
/// <c>type headerOnlyResponseWriter Header</c> from its internal test package, testing/fstest's <c>type shuffledFS
/// MapFS</c>), is a map in Go: it is ranged, indexed, assigned, deleted from and len()'d. The base arrives as compiled
/// metadata, which the TypeGenerator read no definition from, so it gave the plain named-base wrapper, with no map
/// surface, and every one of those forms failed to compile. The base's own package gave it the map template, so its key
/// and value are read there, as symbols. The twin of <see cref="ForeignNamedSliceWrapperTests"/>.
/// </summary>
[TestClass]
public class ForeignNamedMapWrapperTests
{
    private const string FilePath = @"C:\go2cs\src\core\fstest\fstest.cs";

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The other package: a named map with a composite value (http.Header's shape) and a struct value, a GENERIC named
    // map, and a named struct, each with the [GoType] definition the converter writes.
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

            [GoType("map[@string, slice<@string>]")] public partial struct Header;

            [GoType("map[nint, Entry]")] public partial struct Table;

            [GoType("map[K, V]")] public partial struct Pairs<K, V>;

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
    public void ADefinedTypeOverAForeignNamedMapIsAMap()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.Header")] partial struct headers;

                // A local hop over the foreign one: the walk crosses into metadata at its second step.
                [GoType("headers")] partial struct headerView;

                [GoType("global::go.lib_package.Table")] partial struct table;

                // Index, assign, comma-ok, delete, len, a range, the conversions both ways and make, over the wrapper,
                // the hop, and a map whose value is the other package's struct.
                internal static nint Probe(headers h, headerView view, table t, lib_package.Header hdr, @string k) {
                    h[k] = view[k];
                    var (values, ok) = h[k, ꟷ];
                    delete(h, "gone");
                    headers fromBase = hdr;
                    lib_package.Header toBase = h;
                    headerView fromHop = h;
                    headers made = new headers(4);
                    made["m"] = values;
                    nint sum = 0;
                    foreach (var (key, value) in view)
                        sum += len(key) + len(value);
                    t[1] = new lib_package.Entry(N: 2);
                    var (entry, found) = t[1, ꟷ];
                    delete(t, 3);
                    return len(h) + len(view) + len(fromBase) + len(toBase) + len(fromHop) + len(made) + len(t) +
                        entry.N + t[1].N + sum + (ok ? 1 : 0) + (found ? 1 : 0);
                }
            """);

        Assert.AreEqual(0, errors.Length, "the map forms do not compile over the foreign named map:\n" +
            string.Join("\n", errors.Select(error => error.ToString())));

        foreach (string name in (string[])["headers", "headerView"])
        {
            StringAssert.Contains(Part(generated, name),
                $"partial struct {name} : IMap<global::go.@string, global::go.slice<global::go.@string>>, ISupportMake<{name}>",
                $"{name} did not take the map template");
        }

        StringAssert.Contains(Part(generated, "table"),
            "partial struct table : IMap<nint, global::go.lib_package.Entry>, ISupportMake<table>",
            "table did not take the map template");

        StringAssert.Contains(Part(generated, "headers"), "public static implicit operator headers(global::go.lib_package.Header value)",
            "the wrapper does not convert from its foreign base");
    }

    [TestMethod]
    public void AForeignGenericNamedMapAndAForeignStructKeepTheirWrappers()
    {
        // A generic base's open definition names its key and value in its own type parameters, which would not bind
        // here, so it keeps the plain wrapper it had; a struct base keeps its forwarded fields.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.Pairs<nint, @string>")] partial struct pairsView;

                [GoType("global::go.lib_package.Point")] partial struct pointView;

                internal static nint Probe(pairsView s, pointView p) => p.X + (s == default ? 0 : 1);
            """);

        Assert.AreEqual(0, errors.Length, "the wrappers no longer compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        Assert.IsFalse(Part(generated, "pairsView").Contains("IMap<", StringComparison.Ordinal), "the generic base took the map template");
        Assert.IsFalse(Part(generated, "pointView").Contains("IMap<", StringComparison.Ordinal), "the struct base took the map template");
        StringAssert.Contains(Part(generated, "pointView"), "ref nint X", "the struct base lost its forwarded field");
    }
}
