// OmittedEmbedConstructionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A keyed composite literal that omits a VALUE EMBED: Go's <c>embeds{N: 1}</c> over
/// <c>type embeds struct { inner; N int }</c>, which the converter writes <c>new embeds(N: 1)</c>. The
/// TypeGenerator's field-wise constructor takes the embed as an optional parameter of type <c>T</c>, so the
/// omitted argument arrives as <c>default(T)</c>: an inner whose array field has no backing. Go's
/// <c>len(embeds{N: 1}.V)</c> is 2 and go2cs read 0, and a write <c>x.V[1] = 4</c> panicked index out of range.
/// The constructor now builds an all-zero embed argument as Go's zero, <c>new T(nil)</c>, the way the NilType
/// constructor builds every promoted embed. An embed the literal names is kept as given, a pointer embed stays
/// nil, and the parameter stays <c>T</c> (a nullable parameter would change the public signature).
/// </summary>
[TestClass]
public class OmittedEmbedConstructionTests
{
    private const string Path = @"C:\go2cs\src\core\oemb\oemb.cs";

    // The converter's own shapes (KeyedLiteralOmittedEmbed's main.cs, with package_info.cs's GoValueClone stamps): a
    // value embed, a generic value embed, a pointer embed, and a plain struct-typed field as the control the
    // needy-field path already covered.
    private const string Package =
        """
        namespace go;

        [GoPackage("oemb")]
        public static partial class oemb_package
        {
            [GoValueClone("V")] partial struct inner {
                public array<nint> V = new(2);
            }

            [GoValueClone("inner")] partial struct embeds {
                /*embed*/ internal inner inner;
                public nint N;
            }

            [GoValueClone("@in")] partial struct named {
                internal inner @in;
                public nint N;
            }

            [GoValueClone("V")] partial struct gin<T> {
                public array<T> V = new(2);
            }

            [GoValueClone("gin")] partial struct gemb {
                /*embed*/ internal gin<nint> gin;
                public nint N;
            }

            partial struct ptrEmbed {
                /*embed*/ internal ж<inner> inner;
                public nint N;
            }

            public static string Probe()
            {
                var e = new embeds(N: 1);
                var g = new gemb(N: 1);
                var p = new ptrEmbed(N: 1);
                var kept = new embeds(inner: new inner(V: array<nint>([8, 9])), N: 1);
                var y = e.ΔClone();
                y.V[1] = 4;
                return $"{len(e.V)} {len(g.V)} {len(new named(N: 1).@in.V)} {p.inner == nil} {kept.V[0]} {kept.V[1]} {e.V[1]} {y.V[1]}";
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

    private static (string generated, Diagnostic[] errors, Compilation output) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("oemb",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\oemb\obj\oemb.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string generated = string.Join("\n", driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Select(source => source.SourceText.ToString()));

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();

        return (generated, errors, output);
    }

    [TestMethod]
    public void AnOmittedValueEmbedIsBuiltAsGosZero()
    {
        (string generated, Diagnostic[] errors, Compilation output) = Run();

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));
        StringAssert.Contains(generated, "this.inner = global::go.golib.GoOmittedEmbed.IsDefaultValue(inner) ? new global::go.oemb_package.inner(nil) : inner;");
        StringAssert.Contains(generated, "this.gin = global::go.golib.GoOmittedEmbed.IsDefaultValue(gin) ? new global::go.oemb_package.gin<nint>(nil) : gin;");
        StringAssert.Contains(generated, "embeds(global::go.oemb_package.inner inner = default!, nint N = default!)", "the parameter stays plain T");

        using MemoryStream image = new();
        Assert.IsTrue(output.Emit(image).Success, "the package emits an assembly");
        System.Reflection.MethodInfo probe = Assembly.Load(image.ToArray()).GetType("go.oemb_package", throwOnError: true)!.GetMethod("Probe")!;

        // Go: len(embeds{N: 1}.V) is 2, len(gemb{N: 1}.V) is 2, len(named{N: 1}.in.V) is 2, ptrEmbed{N: 1}.inner is
        // nil, a named embed keeps [8 9], and a copy written at [1] leaves the original 0.
        Assert.AreEqual("2 2 2 True 8 9 0 4", probe.Invoke(null, null)!.ToString());
    }
}
