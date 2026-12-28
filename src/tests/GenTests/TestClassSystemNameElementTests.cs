// TestClassSystemNameElementTests.cs - Gbtc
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
/// An internal test file's named composite type over a production type whose name is also a type of namespace
/// System: production <c>type Decimal struct{v int}</c> and, in a <c>_test.go</c> file, <c>type DecimalSlice
/// []Decimal</c> (shopspring/decimal's shape). The test file's class is not the production package class, so the
/// element name binds through the test project's <c>global using static</c> of that class, and the converted project's
/// <c>global using System;</c> brings System.Decimal in at the same level: the generated part named the element bare
/// and every mention was CS0104 (30 in the module). The production class's own wrappers bind the name by nesting,
/// which no using can tie, so only a name from another package class is spelled in full.
/// </summary>
[TestClass]
public class TestClassSystemNameElementTests
{
    private const string FilePath = @"C:\go2cs\src\dec\dec_test.cs";

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    // The production package: a struct named like System.Decimal, one named like System.Numerics.Complex, and one
    // whose name nothing in System declares; a named slice and a named map named like System.Index and System.Range;
    // a struct named T, like a type parameter; and generic structs named like System.Collections.Generic's List<T>,
    // Dictionary<K, V> and Stack<T>, the last with more parameters than .NET's.
    private const string Production =
        """
        namespace go;

        [GoPackage("dec")]
        public static partial class dec_package
        {
            [GoType] public partial struct Decimal
            {
                public nint v;
            }

            [GoType] public partial struct Complex
            {
                public nint re;
            }

            [GoType] public partial struct Amount
            {
                public nint n;
            }

            public partial struct Index /*[]nint*/;

            public partial struct Range /*map[nint, nint]*/;

            [GoType] public partial struct T
            {
                public nint t;
            }

            [GoType] public partial struct List<E>
            {
                public E head;
            }

            [GoType] public partial struct Dictionary<K, V>
            {
                public K key;
                public V value;
            }

            [GoType] public partial struct Stack<A, B>
            {
                public A a;
                public B b;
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

    private static SyntaxTree Usings(string assembly, string extra = "") =>
        CSharpSyntaxTree.ParseText(TemplateUsings + extra, s_options, path: $@"C:\go2cs\src\{assembly}\obj\{assembly}.GlobalUsings.g.cs");

    // The production package, generated and compiled to an image, as the test project's <ProjectReference> reaches it.
    private static MetadataReference ProductionReference()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("dec",
            [CSharpSyntaxTree.ParseText(Production, s_options, path: @"C:\go2cs\src\dec\dec.cs"), Usings("dec")],
            References(), s_compilationOptions);

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, "the production package does not compile:\n" +
            string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return MetadataReference.CreateFromImage(image.ToArray());
    }

    // The internal test project: the converter's package_test_info.cs brings the production class in with a global
    // using static, and the test file's types sit in the test class.
    private static (Diagnostic[] errors, Dictionary<string, string> generated) Run(string declarations)
    {
        string source =
            $$"""
            namespace go;

            using static go.dec_package;

            [GoPackage("dec")]
            public static partial class dec_internal_test_package
            {
            {{declarations}}
            }
            """;

        CSharpCompilation compilation = CSharpCompilation.Create("dec.tests",
            [CSharpSyntaxTree.ParseText(source, s_options, path: FilePath), Usings("dec.tests", "global using static global::go.dec_package;\n")],
            References().Append(ProductionReference()), s_compilationOptions);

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
        generated.Values.FirstOrDefault(text => text.Contains($"partial struct {name}", StringComparison.Ordinal) ||
                                                text.Contains($"partial class {name}", StringComparison.Ordinal)) ??
        throw new AssertFailedException($"no generated part for {name}; parts: " + string.Join(", ", generated.Keys));

    [TestMethod]
    public void ATestClassWrapperOverAProductionTypeNamedLikeASystemTypeCompiles()
    {
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                public partial struct DecimalSlice /*[]Decimal*/;

                public partial struct complexPair /*[2]Complex*/;

                public partial struct decimalChan /*chan Decimal*/;

                public partial struct rates /*map[Decimal, Complex]*/;

                public partial struct decimalRef /*ж<Decimal>*/;

                internal static nint Probe(DecimalSlice s, complexPair p, decimalChan c, rates r, decimalRef d) =>
                    len(s) + s[0].v + len(p) + p[1].re + len(c) + len(r) + d.Value.v;
            """);

        Assert.AreEqual(0, errors.Length, "the wrappers over production types named like System types do not compile:\n" +
            string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "DecimalSlice"),
            "partial struct DecimalSlice : ISlice<global::go.dec_package.Decimal>, ISupportMake<DecimalSlice>, ISliceWrap<DecimalSlice, global::go.dec_package.Decimal>",
            "the slice element is not spelled in full");
        StringAssert.Contains(Part(generated, "complexPair"), "IArray<global::go.dec_package.Complex>", "the array element is not spelled in full");
        StringAssert.Contains(Part(generated, "decimalChan"), "IChannel<global::go.dec_package.Decimal>", "the channel element is not spelled in full");
        StringAssert.Contains(Part(generated, "rates"), "IMap<global::go.dec_package.Decimal, global::go.dec_package.Complex>",
            "the map key and value are not spelled in full");
        StringAssert.Contains(Part(generated, "decimalRef"), "IPointer<global::go.dec_package.Decimal>", "the pointee is not spelled in full");
    }

    [TestMethod]
    public void ATestClassOwnElementAndABuiltinElementStayBare()
    {
        // Controls, green at the base as at the fix: a test-local element binds by nesting in the test class and a
        // builtin through `using go;`, so neither is respelled. A production type whose name System does not declare
        // is spelled in full like any other package class's type, which cannot tie either.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                public partial struct item
                {
                    public nint n;
                }

                public partial struct items /*[]item*/;

                public partial struct words /*[]@string*/;

                public partial struct amounts /*[]Amount*/;

                internal static nint Probe(items i, words w, amounts a) => len(i) + i[0].n + len(w) + len(a) + a[0].n;
            """);

        Assert.AreEqual(0, errors.Length, "the controls do not compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "items"), "ISlice<item>,", "the test-local element changed");
        StringAssert.Contains(Part(generated, "words"), "ISlice<@string>,", "the builtin element changed");
    }

    [TestMethod]
    public void ATestClassPlainWrapperOverAProductionTypeNamedLikeASystemTypeCompiles()
    {
        // `type myDecimal Decimal` and its kin, declared as the plain defined-type arm reads them. The converter writes a
        // production type named from the test class in full already (`/*global::go.dec_package.Decimal*/`), so this
        // bare spelling is the generator's own contract rather than converter output; the arm names the wrapped type
        // in the value field, the constructor, Value and both conversions, and each tied with System.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                public partial struct myDecimal /*Decimal*/;

                public partial struct myIndex /*Index*/;

                public partial struct myRange /*Range*/;

                internal static nint Probe(myDecimal d, myIndex i, myRange r) =>
                    ((Decimal)d).v + len((Index)i) + len((Range)r) + ((myDecimal)default(Decimal)).Value.v;
            """);

        Assert.AreEqual(0, errors.Length, "the plain wrappers over production types named like System types do not compile:\n" +
            string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "myDecimal"), "global::go.dec_package.Decimal", "the wrapped struct is not spelled in full");
        StringAssert.Contains(Part(generated, "myIndex"), "global::go.dec_package.Index", "the wrapped named slice is not spelled in full");
        StringAssert.Contains(Part(generated, "myRange"), "global::go.dec_package.Range", "the wrapped named map is not spelled in full");
    }

    [TestMethod]
    public void ATestClassGenericWrapperKeepsItsTypeParameter()
    {
        // A generic named slice in the test class over a production package that declares a type named T: the element
        // names the declaration's own type parameter, which must stay bare and not become global::go.dec_package.T.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                public partial struct Stack<T> /*[]T*/;

                internal static nint Probe(Stack<nint> s) => len(s) + s[0];
            """);

        Assert.AreEqual(0, errors.Length, "the generic wrapper does not compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "Stack"), "ISlice<T>,", "the type parameter was respelled");
    }

    [TestMethod]
    public void ATestClassWrapperOverAProductionGenericNamedLikeADotNetGenericCompiles()
    {
        // `type lists []List[int]` in an internal test file (issue 123): the element ties with System.Collections.Generic's
        // List<T>, which the generated part imports, and is named in full at the number of type arguments it is written
        // with, at any depth. The test class's own Queue<T> and golib's slice<T> stay as written.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType] public partial struct Queue<E>
                {
                    public E head;
                }

                public partial struct lists /*[]List<nint>*/;

                public partial struct nested /*[]List<Dictionary<nint, List<@string>>>*/;

                public partial struct pairs /*[2]Dictionary<nint, List<nint>>*/;

                public partial struct table /*map[nint, List<nint>]*/;

                public partial struct deep /*[]slice<List<nint>>*/;

                public partial struct stacks /*[]Stack<nint, Dictionary<nint, nint>>*/;

                public partial struct queues /*[]Queue<List<nint>>*/;

                internal static nint Probe(lists l, nested n, pairs p, table t, deep d, stacks s, queues q) =>
                    l[0].head + n[0].head.key + p[1].value.head + t[1].head + d[0][0].head + s[0].b.value + q[0].head.head;
            """);

        Assert.AreEqual(0, errors.Length, "the wrappers do not compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "lists"), "ISlice<global::go.dec_package.List<nint>>,", "the element is not named in full");
        StringAssert.Contains(Part(generated, "queues"), "ISlice<Queue<global::go.dec_package.List<nint>>>,", "the test class's own generic was respelled");
        StringAssert.Contains(Part(generated, "deep"), "ISlice<slice<global::go.dec_package.List<nint>>>,", "golib's slice was respelled");
    }

    [TestMethod]
    public void ATestClassPlainWrapperOverAProductionNamedCompositeIsSliceAndMapLike()
    {
        // `type myIndex Index` and its kin as the converter writes them: an internal test project references production
        // as an assembly, so the wrapped named slice, map and struct arrive as metadata, and the fully qualified
        // definition comment is what lets the generator resolve them. The wrappers are slice-like and map-like and
        // forward the struct's fields. A bare comment (`/*Index*/`) takes the plain arm instead (len CS0315, a field
        // read CS1061); the converter does not write one, so this pins the spelling it does write.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                public partial struct metaIndex /*global::go.dec_package.Index*/;

                public partial struct metaRange /*global::go.dec_package.Range*/;

                public partial struct metaDecimal /*global::go.dec_package.Decimal*/;

                internal static nint Probe(metaIndex i, metaRange r, metaDecimal d) => len(i) + i[0] + len(r) + r[1] + d.v;
            """);

        Assert.AreEqual(0, errors.Length, "the wrappers over metadata named composites do not compile:\n" +
            string.Join("\n", errors.Select(error => error.ToString())));

        StringAssert.Contains(Part(generated, "metaIndex"), "ISlice<nint>,", "the wrapper over a named slice is not slice-like");
        StringAssert.Contains(Part(generated, "metaRange"), "IMap<nint, nint>,", "the wrapper over a named map is not map-like");
    }

    [TestMethod]
    public void ATestClassGenericPlainWrapperKeepsItsTypeParameter()
    {
        // The plain defined-type arm over a generic struct of the test class, in a production package that declares a
        // type named T: the definition's T names the wrapper's own type parameter and must stay bare.
        (Diagnostic[] errors, Dictionary<string, string> generated) = Run(
            """
                [GoType] public partial struct pair<T>
                {
                    public T a;
                }

                public partial struct myPair<T> /*pair<T>*/;

                internal static nint Probe(myPair<nint> p) => ((pair<nint>)p).a;
            """);

        Assert.AreEqual(0, errors.Length, "the generic plain wrapper does not compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));

        Assert.IsFalse(Part(generated, "myPair").Contains("dec_package.T", StringComparison.Ordinal), "the type parameter was respelled");
    }
}
