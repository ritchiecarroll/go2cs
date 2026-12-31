// DefinedOverTwinFieldForwardTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A Go DEFINED type over a struct whose fields are layout twins (O2a): <c>type DB B</c>, with
/// <c>type B struct{ List []A; M map[string]A }</c> and <c>type A struct{ B B }</c>, so B.List and B.M are stored as
/// GoSliceCell ᵂList and GoMapCell ᵂM beside by-value properties under the Go names.
/// <list type="bullet">
/// <item>The TypeGenerator forwards each twin ONCE, through its storage and GoTwin's door, both the ref property and
/// the Ꮡ accessor: <c>ref GoTwin.Slice&lt;A&gt;(ref m_value.ᵂList)</c>. It forwarded the twin twice (the cell under its
/// Go name, and B's by-value property), CS0102, and <c>ref m_value.List</c> cannot take a by-value property by
/// reference.</item>
/// <item>Over a chain (<c>type DD DB</c>), m_value is the next wrapper, whose forward is a ref already:
/// <c>ref m_value.List</c>.</item>
/// </list>
/// The behavioral row DefinedOverTwinField runs the shape against go run.
/// </summary>
[TestClass]
public class DefinedOverTwinFieldForwardTests
{
    private const string Path = @"C:\go2cs\src\core\tdf\tdf.cs";

    private const string Package =
        """
        using go;

        namespace go;

        [GoPackage("tdf")]
        public static partial class tdf_package
        {
            public partial struct A {
                public B B;
                public nint Tag;
            }

            public partial struct B {
                [global::go.golib.GoTwinField(typeof(slice<A>), "List")] internal global::go.golib.GoSliceCell ᵂList;
                public slice<A> List { readonly get => global::go.golib.GoTwin.Slice<A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<A>(ref ᵂList) = value; }
                [global::go.golib.GoTwinField(typeof(map<@string, A>), "M")] internal global::go.golib.GoMapCell ᵂM;
                public map<@string, A> M { readonly get => global::go.golib.GoTwin.Map<@string, A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂM)); set => global::go.golib.GoTwin.Map<@string, A>(ref ᵂM) = value; }
                public nint V;
            }

            public partial struct DB /*B*/;

            public partial struct DD /*DB*/;

            public static nint Probe()
            {
                var d = new DB();
                d.List = append(d.List, new A(Tag: 1));
                DB.ᏑList(ref d)[0].Tag = 2;
                var dd = new DD();
                dd.List = append(dd.List, new A(Tag: 3));
                return d.List[0].Tag + dd.List[0].Tag + d.V;
            }
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    private static List<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => (MetadataReference)MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))
            .ToList();
    }

    private static readonly CSharpParseOptions s_options = new(LanguageVersion.Preview);

    private static CSharpCompilation Compile(string package, string path, string assembly, MetadataReference[]? extra = null)
    {
        return CSharpCompilation.Create(assembly,
            [CSharpSyntaxTree.ParseText(package, s_options, path: path), CSharpSyntaxTree.ParseText(TemplateUsings, s_options, path: System.IO.Path.Combine(System.IO.Path.GetDirectoryName(path)!, "obj", assembly + ".GlobalUsings.g.cs"))],
            [.. References(), .. extra ?? []],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));
    }

    private static (Dictionary<string, string> generated, Diagnostic[] errors) Run(string package = Package, string path = Path, string assembly = "tdf", MetadataReference[]? extra = null)
    {
        CSharpParseOptions options = s_options;
        CSharpCompilation compilation = Compile(package, path, assembly, extra);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> generated = driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (generated, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    private static string GeneratedFor(Dictionary<string, string> sources, string hint)
    {
        string? key = sources.Keys.FirstOrDefault(name => name.EndsWith(hint, StringComparison.Ordinal));
        Assert.IsNotNull(key, $"nothing was generated for {hint}; got: {string.Join(", ", sources.Keys)}");
        return sources[key!];
    }

    private static int Count(string text, string part) => text.Split([part], StringSplitOptions.None).Length - 1;

    [TestMethod]
    public void ADefinedTypeForwardsEachTwinFieldOnceThroughItsStorage()
    {
        (Dictionary<string, string> generated, Diagnostic[] errors) = Run();
        string db = GeneratedFor(generated, "tdf_package.DB.g.cs");

        StringAssert.Contains(db, "public ref global::go.slice<global::go.tdf_package.A> List => ref global::go.golib.GoTwin.Slice<global::go.tdf_package.A>(ref m_value.ᵂList);");
        StringAssert.Contains(db, "public ref global::go.map<global::go.@string, global::go.tdf_package.A> M => ref global::go.golib.GoTwin.Map<global::go.@string, global::go.tdf_package.A>(ref m_value.ᵂM);");
        StringAssert.Contains(db, "public static ref global::go.slice<global::go.tdf_package.A> ᏑList(ref DB instance) => ref global::go.golib.GoTwin.Slice<global::go.tdf_package.A>(ref instance.m_value.ᵂList);");
        StringAssert.Contains(db, "public static ref global::go.map<global::go.@string, global::go.tdf_package.A> ᏑM(ref DB instance) => ref global::go.golib.GoTwin.Map<global::go.@string, global::go.tdf_package.A>(ref instance.m_value.ᵂM);");
        Assert.AreEqual(1, Count(db, " List => "), "the twin List is forwarded once");
        Assert.AreEqual(1, Count(db, " M => "), "the twin M is forwarded once");
        StringAssert.Contains(db, "public ref nint V => ref m_value.V;", "a plain field keeps its forward");

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));
    }

    [TestMethod]
    public void ADefinedTypeOverADefinedTypeForwardsThroughTheNextWrapper()
    {
        (Dictionary<string, string> generated, _) = Run();
        string dd = GeneratedFor(generated, "tdf_package.DD.g.cs");

        StringAssert.Contains(dd, "public ref global::go.slice<global::go.tdf_package.A> List => ref m_value.List;");
        StringAssert.Contains(dd, "public static ref global::go.slice<global::go.tdf_package.A> ᏑList(ref DD instance) => ref instance.m_value.List;");
        Assert.AreEqual(1, Count(dd, " List => "), "forwarded once");
    }

    // A twin whose Go name is a C# keyword, as the converter writes it: storage ᵂbase, property @base, attribute "base".
    private const string KeywordPackage =
        """
        using go;

        namespace go;

        [GoPackage("kw")]
        public static partial class kw_package
        {
            public partial struct A {
                public B B;
            }

            public partial struct B {
                [global::go.golib.GoTwinField(typeof(slice<A>), "base")] internal global::go.golib.GoSliceCell ᵂbase;
                internal slice<A> @base { readonly get => global::go.golib.GoTwin.Slice<A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂbase)); set => global::go.golib.GoTwin.Slice<A>(ref ᵂbase) = value; }
                [global::go.golib.GoTwinField(typeof(map<@string, A>), "object")] internal global::go.golib.GoMapCell ᵂobject;
                internal map<@string, A> @object { readonly get => global::go.golib.GoTwin.Map<@string, A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂobject)); set => global::go.golib.GoTwin.Map<@string, A>(ref ᵂobject) = value; }
            }

            public partial struct DB /*B*/;

            // C embeds B: its twins are PROMOTED, through StructTypeTemplate's RefTo over the embed hop.
            public partial struct C {
                /*embed*/ public B B;
            }

            public static nint Probe()
            {
                var d = new DB();
                d.@base = append(d.@base, new A());
                DB.Ꮡobject(ref d) = new map<@string, A>();
                var c = new C();
                c.@base = append(c.@base, new A());
                C.Ꮡbase(ref c) = append(C.Ꮡbase(ref c), new A());
                return len(d.@base) + len(d.@object) + len(c.@base);
            }
        }
        """;

    [TestMethod]
    public void ATwinNamedByACSharpKeywordIsForwardedEscaped()
    {
        // P3's probe (twin-forward review): `type B struct{ base []A; object map[string]A }`, `type DB B`. The member list
        // carried a twin's Go name unescaped, so DB's forward read `ref ... base => ...`, which does not parse.
        (Dictionary<string, string> generated, Diagnostic[] errors) = Run(KeywordPackage, @"C:\go2cs\src\core\kw\kw.cs", "kw");
        string db = GeneratedFor(generated, "kw_package.DB.g.cs");

        StringAssert.Contains(db, " @base => ref global::go.golib.GoTwin.Slice<global::go.kw_package.A>(ref m_value.ᵂbase);");
        StringAssert.Contains(db, " @object => ref global::go.golib.GoTwin.Map<global::go.@string, global::go.kw_package.A>(ref m_value.ᵂobject);");
        StringAssert.Contains(db, " Ꮡobject(ref DB instance) => ref global::go.golib.GoTwin.Map<global::go.@string, global::go.kw_package.A>(ref instance.m_value.ᵂobject);");
        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));
    }

    [TestMethod]
    public void AKeywordTwinPromotedThroughAnEmbedIsReachedByItsStorage()
    {
        // P3's NIT (twin-forward fold): the same keyword twin reached by PROMOTION, `type C struct{ B }`. RefTo trims the
        // '@' before it looks the twin up, so c.@base and C.Ꮡbase(ref c) go through the storage, ᵂbase.
        (Dictionary<string, string> generated, Diagnostic[] errors) = Run(KeywordPackage, @"C:\go2cs\src\core\kw\kw.cs", "kw");
        string c = GeneratedFor(generated, "kw_package.C.g.cs");

        StringAssert.Contains(c, "global::go.golib.GoTwin.Slice<global::go.kw_package.A>(ref B.ᵂbase)", "promoted @base reads the storage:\n" + c);
        StringAssert.Contains(c, "global::go.golib.GoTwin.Slice<global::go.kw_package.A>(ref instance.B.ᵂbase)", "promoted Ꮡbase reads the storage:\n" + c);
        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));
    }

    [TestMethod]
    public void OverASourceReferencedStructTheTwinIsForwardedByNameToday()
    {
        // TODAY'S BEHAVIOR, pinned (P3's NIT on the twin-forward seat): the storage forward is same-compilation only. Over a
        // struct in a CompilationReference (GenTests, the IDE; a converted build references compiled metadata, which
        // GetForeignStructMembers serves), the twin's storage is internal to the other assembly, so the forward names the
        // Go name and reads `ref m_value.List`, a by-value property: CS8156 at the forward and at its Ꮡ accessor. A cure
        // flips this arm.
        string lib =
            """
            using go;

            namespace go;

            [GoPackage("tdflib")]
            public static partial class tdflib_package
            {
                public partial struct A {
                    public B B;
                    public nint Tag;
                }

                public partial struct B {
                    [global::go.golib.GoTwinField(typeof(slice<A>), "List")] internal global::go.golib.GoSliceCell ᵂList;
                    public slice<A> List { readonly get => global::go.golib.GoTwin.Slice<A>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<A>(ref ᵂList) = value; }
                    public nint V;

                    public B(NilType _) { }
                }
            }
            """;
        string main =
            """
            using go;

            namespace go;

            [GoPackage("tdfmain")]
            public static partial class tdfmain_package
            {
                public partial struct DB /*global::go.tdflib_package.B*/;

                public static nint Probe()
                {
                    var d = new DB();
                    d.List = append(d.List, new tdflib_package.A());
                    return len(d.List) + d.V;
                }
            }
            """;

        CSharpCompilation library = Compile(lib, @"C:\go2cs\src\core\tdflib\tdflib.cs", "tdflib");
        (Dictionary<string, string> generated, Diagnostic[] errors) = Run(main, @"C:\go2cs\src\core\tdfmain\tdfmain.cs", "tdfmain", [library.ToMetadataReference()]);
        string db = GeneratedFor(generated, "tdfmain_package.DB.g.cs");

        StringAssert.Contains(db, "public ref global::go.slice<global::go.tdflib_package.A> List => ref m_value.List;");
        StringAssert.Contains(db, "public static ref global::go.slice<global::go.tdflib_package.A> ᏑList(ref DB instance) => ref instance.m_value.List;");
        StringAssert.Contains(db, "public ref nint V => ref m_value.V;", "a plain field forwards as ever");

        string[] codes = errors.Select(error => error.Id).ToArray();
        CollectionAssert.AreEqual(new[] { "CS8156", "CS8156" }, codes, "exactly the two by-name forwards: " + string.Join("; ", errors.Take(5)));
        Assert.IsTrue(errors.All(error => error.Location.GetLineSpan().Path.EndsWith("tdfmain_package.DB.g.cs", StringComparison.Ordinal)), "both in DB's forward");
    }

    // Fields of a generic type, stored as that type over a stand-in, whose property returns a reference: in a plain struct and in
    // a generic one, where the attribute names the unbound type and the property says the closed one.
    private const string ShapePackage =
        """
        using go;

        namespace go;

        [GoPackage("shp")]
        public static partial class shp_package
        {
            public partial struct Wrap<T> {
                public nint N;
                public slice<T> Items;
            }

            public partial struct A {
                public B B;
            }

            public partial struct B {
                [global::go.golib.GoTwinField(typeof(Wrap<A>), "Kids")] internal Wrap<EmptyStruct> ᵂKids;
                [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Wrap<A> Kids => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<A>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂKids));
            }

            public partial struct GA<T> {
                public GB<T> B;
            }

            public partial struct GB<T> {
                [global::go.golib.GoTwinField(typeof(Wrap<>), "Kids")] internal Wrap<EmptyStruct> ᵂKids;
                [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Wrap<GA<T>> Kids => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<GA<T>>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂKids));
            }

            public partial struct DB /*B*/;

            public static nint Probe()
            {
                var d = new DB();
                d.Kids.N = 2;
                DB.ᏑKids(ref d).N++;
                var g = new GB<nint>();
                GB<nint>.ᏑKids(ref g).N = d.Kids.N;
                return g.Kids.N;
            }
        }
        """;

    [TestMethod]
    public void AFieldStoredOverAStandInIsTheGoField()
    {
        (Dictionary<string, string> generated, Diagnostic[] errors) = Run(ShapePackage, @"C:\go2cs\src\core\shp\shp.cs", "shp");
        string b = GeneratedFor(generated, "shp_package.B.g.cs"), gb = GeneratedFor(generated, "shp_package.GB_T_.g.cs"), db = GeneratedFor(generated, "shp_package.DB.g.cs");

        StringAssert.Contains(b, " ᏑKids(ref B instance) => ref global::go.golib.GoTwin.Shape<global::go.shp_package.Wrap<global::go.EmptyStruct>, global::go.shp_package.Wrap<global::go.shp_package.A>>(ref instance.ᵂKids);");
        StringAssert.Contains(b, "\"Kids\" => ((ж<B>)parentBox).of(ᏑKids),");
        StringAssert.Contains(gb, " ᏑKids(ref GB<T> instance) => ref global::go.golib.GoTwin.Shape<global::go.shp_package.Wrap<global::go.EmptyStruct>, global::go.shp_package.Wrap<global::go.shp_package.GA<T>>>(ref instance.ᵂKids);");
        StringAssert.Contains(gb, "\"Kids\" => ((ж<GB<T>>)parentBox).of(ᏑKids),", "the storage's own name is no Go field");
        Assert.AreEqual(1, Count(db, " Kids => "), "forwarded once, and never as an embed");

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));
    }
}
