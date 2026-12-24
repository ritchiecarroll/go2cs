// ForeignNamedArrayWrapperTests.cs - Gbtc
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
/// A defined type over ANOTHER package's named array, <c>type arr lib.Arr</c> with <c>type Arr [2]Item</c>, is an array of
/// two <c>lib.Item</c>. The base's definition text holds the element as the other package writes it, <c>Item</c>, which
/// names nothing here (CS0246), so the element is read as a symbol from the array interface the base's wrapper implements.
/// The twin of <see cref="ForeignNamedSliceWrapperTests"/>.
/// </summary>
[TestClass]
public class ForeignNamedArrayWrapperTests
{
    private const string FilePath = @"C:\go2cs\src\core\fstest\fstest.cs";

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The other package: named arrays of a struct, of pointers to it, of arrays of it and of another named array, and a
    // generic one.
    private const string Upstream =
        """
        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            [GoType] public partial struct Item
            {
                public nint N;
            }

            [GoType("[2]Item")] public partial struct Arr;

            [GoType("[2]ж<Item>")] public partial struct Ptrs;

            [GoType("[2]array<Item>")] public partial struct Grid;

            [GoType("[2]Arr")] public partial struct Of;

            [GoType("[2]T")] public partial struct Pair<T>;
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
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .ToArray();

        Dictionary<string, string> generated = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .ToDictionary(tree => Path.GetFileName(tree.FilePath), tree => tree.ToString());

        return (errors, generated);
    }

    private static string Part(Dictionary<string, string> generated, string name) =>
        generated.Values.FirstOrDefault(text => text.Contains($"partial struct {name}", StringComparison.Ordinal)) ??
        throw new AssertFailedException($"no generated part for {name}; parts: " + string.Join(", ", generated.Keys));

    [TestMethod]
    public void ADefinedTypeOverAForeignNamedArrayHasItsElements()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.Arr")] partial struct arr;

                // A local hop over the foreign one: the walk crosses into metadata at its second step.
                [GoType("arr")] partial struct arrView;

                [GoType("global::go.lib_package.Ptrs")] partial struct ptrs;

                [GoType("global::go.lib_package.Grid")] partial struct grid;

                [GoType("global::go.lib_package.Of")] partial struct of;

                [GoType("global::go.lib_package.Pair<@string>")] partial struct names;

                internal static nint Probe(arr a, arrView view, ptrs p, grid g, of o, names n, lib_package.Arr b) {
                    a[1].N = view[0].N;
                    arr fromBase = b;
                    lib_package.Arr toBase = a;
                    lib_package.Item item = fromBase[0];
                    nint sum = item.N + toBase[1].N + g[1][0].N + o[1][1].N + len(n[0]);
                    foreach (lib_package.Item value in a)
                        sum += value.N;
                    p[0] = p[1];
                    return sum + len(a) + len(view);
                }
            """);

        Assert.AreEqual(0, errors.Length, string.Join("\n", errors.Select(error => error.ToString())));

        foreach ((string name, string element) in new[]
        {
            ("arr", "global::go.lib_package.Item"),
            ("arrView", "global::go.lib_package.Item"),
            ("ptrs", "global::go.ж<global::go.lib_package.Item>"),
            ("grid", "global::go.array<global::go.lib_package.Item>"),
            ("of", "global::go.lib_package.Arr"),
            ("names", "@string") // the argument as this package writes it
        })
        {
            StringAssert.Contains(Part(generated, $"{name} :"), $"IArray<{element}>", name);
        }
    }

    // Go converts between the type and the unnamed array, `[2]lib.Item(a)` and `arr(items)`. C# applies one implicit
    // conversion, which stops at `lib_package.Arr`, so the wrapper has the pair of its own (CS0030 and CS0029 before).
    [TestMethod]
    public void ADefinedTypeOverAForeignNamedArrayConvertsToAndFromTheArray()
    {
        (Diagnostic[] errors, _) = Run(
            """
                [GoType("global::go.lib_package.Arr")] partial struct arr;

                [GoType("arr")] partial struct arrView;

                [GoType("global::go.lib_package.Ptrs")] partial struct ptrs;

                [GoType("global::go.lib_package.Pair<nint>")] partial struct ints;

                [GoType("global::go.lib_package.Pair<T>")] partial struct pair<T>;

                internal static nint Probe(array<lib_package.Item> items, array<ж<lib_package.Item>> pointers, array<nint> n) {
                    arr a = items;
                    arrView view = (arrView)items;
                    ptrs p = pointers;
                    ints i = n;
                    pair<nint> g = n;
                    array<lib_package.Item> fromArr = a, fromView = (array<lib_package.Item>)view;
                    array<ж<lib_package.Item>> fromPtrs = p;
                    array<nint> fromInts = i, fromPair = g;
                    slice<arr> list = new arr[]{ new lib_package.Item[]{ default }.array(2) }.slice();
                    return len(fromArr) + len(fromView) + len(fromPtrs) + len(fromInts) + len(fromPair) + len(list);
                }
            """);

        Assert.AreEqual(0, errors.Length, string.Join("\n", errors.Select(error => error.ToString())));
    }
}
