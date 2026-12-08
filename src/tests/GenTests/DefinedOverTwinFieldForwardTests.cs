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

    private static (Dictionary<string, string> generated, Diagnostic[] errors) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions compilationOptions = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);

        CSharpCompilation compilation = CSharpCompilation.Create("tdf",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\tdf\obj\tdf.GlobalUsings.g.cs")],
            References(),
            compilationOptions);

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
}
