// GenericDefinedContainerWrapperTests.cs - Gbtc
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
/// A Go defined type over an INSTANTIATED generic named slice, map or array, <c>type IList List[int]</c>, <c>type
/// PList[T any] List[T]</c>, <c>type MDict lib.Dict[string, int]</c>, is a slice, map or array in Go: it is made,
/// indexed, ranged and len()'d like its base. Its element types are the generic declaration's, at the instantiation's
/// types.
/// <list type="bullet">
/// <item>Over a declaration in the SAME package, the TypeGenerator read the element from <c>List&lt;T&gt;</c>'s own
/// definition, <c>[]T</c>, and wrote it as it stands: a wrapper <c>IList : ISlice&lt;T&gt;</c> over a T nothing
/// declares (CS0246). A wrapper whose own parameter has the same name bound by luck.</item>
/// <item>Over ANOTHER package's, read from metadata, it declined a generic base, and the plain named-base wrapper has
/// no slice or map surface: CS0021 at each index, and no overload of <c>len</c>.</item>
/// </list>
/// </summary>
[TestClass]
public class GenericDefinedContainerWrapperTests
{
    private const string FilePath = @"C:\go2cs\src\core\fstest\fstest.cs";

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The other package: a generic named slice, map and array, each with the [GoType] definition the converter writes.
    // Grid's element is written in terms of T, not T itself.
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

            [GoType("[]T")] public partial struct List<T>;

            [GoType("[]slice<T>")] public partial struct Grid<T>;

            [GoType("map[K, V]")] public partial struct Dict<K, V>;

            [GoType("[3]T")] public partial struct Arr<T>;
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

        // The generated parts are read too: an unbound element type is an error in the wrapper, not in its users.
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

    private static void AssertClean(Diagnostic[] errors, Dictionary<string, string> generated)
    {
        Assert.AreEqual(0, errors.Length, "the wrappers do not compile:\n" +
            string.Join("\n", errors.Select(error => error.ToString())) + "\n" + string.Join("\n", generated.Keys));
    }

    private static void AssertSlice(Dictionary<string, string> generated, string name, string element) =>
        StringAssert.Contains(Part(generated, name),
            $"partial struct {name} : ISlice<{element}>, ISupportMake<{name}>, ISliceWrap<{name}, {element}>",
            $"{name} is not a slice of {element}");

    private static void AssertMap(Dictionary<string, string> generated, string name, string key, string value) =>
        StringAssert.Contains(Part(generated, name),
            $"partial struct {name} : IMap<{key}, {value}>, ISupportMake<{name}>",
            $"{name} is not a map from {key} to {value}");

    [TestMethod]
    public void OverAGenericDeclarationOfTheSamePackage()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("[]T")] partial struct List<T>;

                [GoType("[]slice<T>")] partial struct Grid<T>;

                [GoType("map[K, V]")] partial struct Dict<K, V>;

                [GoType("[3]T")] partial struct Arr<T>;

                [GoType("List<nint>")] partial struct IList;

                [GoType("Grid<nint>")] partial struct IGrid;

                // The wrapper's own parameter has another name than the base's, and a chain passes it on.
                [GoType("List<U>")] partial struct PList<U>;

                [GoType("PList<@string>")] partial struct SList;

                [GoType("Dict<@string, nint>")] partial struct IDict;

                // The base's parameters in the other order.
                [GoType("Dict<V, K>")] partial struct Swap<K, V>;

                [GoType("Swap<bool, @string>")] partial struct BDict;

                [GoType("Arr<nint>")] partial struct IArr;

                internal static nint Probe(IList il, IGrid ig, PList<nint> pl, SList sl, IDict id, BDict bd, IArr ia) {
                    il[1] = il[0] + 5;
                    sl[0] = "s";
                    id["z"] = 2;
                    bd["b"] = true;
                    ia[2] = 7;
                    IList window = il[1..];
                    nint sum = 0;
                    foreach (nint v in il)
                        sum += v;
                    return sum + ig[0][0] + pl[0] + len(sl[0]) + id["z"] + (bd["b"] ? 1 : 0) + ia[2] + len(window) + len(id) + len(ia);
                }
            """);

        AssertClean(errors, generated);
        AssertSlice(generated, "IList", "nint");
        AssertSlice(generated, "IGrid", "slice<nint>");
        AssertSlice(generated, "PList<U>", "U");
        AssertSlice(generated, "SList", "@string");
        AssertMap(generated, "IDict", "@string", "nint");
        AssertMap(generated, "Swap<K, V>", "V", "K");
        AssertMap(generated, "BDict", "@string", "bool");
        StringAssert.Contains(Part(generated, "IArr"), "IArray<nint>", "IArr is not an array of nint");
    }

    [TestMethod]
    public void OverAnotherPackagesGenericDeclaration()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType("global::go.lib_package.List<@string>")] partial struct MList;

                [GoType("global::go.lib_package.List<global::go.lib_package.Entry>")] partial struct EList;

                [GoType("global::go.lib_package.Grid<nint>")] partial struct MGrid;

                [GoType("global::go.lib_package.List<U>")] partial struct GList<U>;

                // A local hop over the foreign one: the walk crosses into metadata at its second step.
                [GoType("GList<nint>")] partial struct HList;

                [GoType("global::go.lib_package.Dict<@string, nint>")] partial struct MDict;

                [GoType("global::go.lib_package.Arr<nint>")] partial struct MArr;

                internal static nint Probe(MList ml, EList el, MGrid mg, GList<nint> gl, HList hl, MDict md, MArr ma, lib_package.List<@string> set) {
                    ml[1] = "b";
                    md["z"] = 2;
                    ma[2] = 7;
                    MList fromBase = set;
                    lib_package.List<@string> toBase = ml;
                    nint sum = 0;
                    foreach (var (key, value) in md)
                        sum += len(key) + value;
                    return sum + len(ml[1]) + el[0].N + mg[0][0] + gl[0] + hl[0] + md["z"] + ma[2] + len(fromBase) + len(toBase) + len(md) + len(ma);
                }
            """);

        AssertClean(errors, generated);
        AssertSlice(generated, "MList", "@string");
        AssertSlice(generated, "EList", "global::go.lib_package.Entry");
        AssertSlice(generated, "MGrid", "global::go.slice<nint>");
        AssertSlice(generated, "GList<U>", "U");
        AssertSlice(generated, "HList", "nint");
        AssertMap(generated, "MDict", "@string", "nint");
        StringAssert.Contains(Part(generated, "MArr"), "IArray<nint>", "MArr is not an array of nint");
        StringAssert.Contains(Part(generated, "MList"), "public static implicit operator MList(global::go.lib_package.List<@string> value)",
            "the wrapper does not convert from its foreign base");
    }
}
