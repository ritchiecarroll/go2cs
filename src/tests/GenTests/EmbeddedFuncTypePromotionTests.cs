// EmbeddedFuncTypePromotionTests.cs - Gbtc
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
/// A struct that embeds a defined Go func type holds a C# delegate, and Go promotes the func type's methods like any
/// embed's (mongo-driver's decodeAdapter embeds ValueDecoderFunc; go-redis's Client embeds cmdable, whose methods are
/// its command set). Two halves failed. The embed was built as a promoted struct's box is, <c>new F(nil)</c>, a
/// delegate creation with no method (CS0149), where Go's zero is a nil func, which a delegate's default already is.
/// And the promoted-method harvest read struct declarations only, so no forwarder was written (CS1929, "'ж&lt;Client&gt;'
/// does not contain a definition for 'Ping'"). The delegate's methods are now read from its package class's symbols,
/// the harvest a metadata struct takes, which serves a func type of the struct's own package and of another one.
/// </summary>
[TestClass]
public class EmbeddedFuncTypePromotionTests
{
    // Another package's func type, compiled to metadata before the consumer is generated.
    private const string FnlibSource =
        """
        namespace go;

        [GoPackage("fnlib")]
        public static partial class fnlib_package
        {
            public delegate nint Handler(nint x);

            public static nint Serve(this Handler h, nint x) => h(x) * 10;

            public delegate T Of<T>(nint x);

            public static nint Serve<T>(this Of<T> h, nint x) => x;
        }
        """;

    private const string Source =
        """
        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            public delegate @string DecoderFunc(nint n);

            public static @string Decode(this DecoderFunc fn, nint n) => fn(n);

            [GoType] partial struct typeDecoder
            {
                /*embed*/ public DecoderFunc DecoderFunc;
                internal @string name;
            }

            [GoType] partial struct server
            {
                /*embed*/ public fnlib_package.Handler Handler;
                internal nint id;
            }

            [GoType] partial struct local { }

            internal static nint Serve(this local l, nint x) => x;

            // Go promotes neither Serve of tied and tiedOf, and Handler's of below.
            [GoType] partial struct tied
            {
                internal partial ref local local { get; }
                /*embed*/ public fnlib_package.Handler Handler;
            }

            [GoType] partial struct tiedOf
            {
                internal partial ref local local { get; }
                /*embed*/ public fnlib_package.Of<nint> Of;
            }

            [GoType] partial struct wrap
            {
                internal partial ref local local { get; }
            }

            [GoType] partial struct below
            {
                internal partial ref wrap wrap { get; }
                /*embed*/ public fnlib_package.Handler Handler;
            }

            // Consumers: the promoted method through the value and through the pointer, and a literal that omits the
            // embed (Go's nil func).
            internal static @string Use(typeDecoder d, ж<typeDecoder> pd) => d.Decode(1) + pd.Decode(2);

            internal static bool Omitted() => new typeDecoder(name: "o").DecoderFunc is null;
        }
        """;

    private const string TemplateUsings = """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        global using uint8 = System.Byte;
        global using uint16 = System.UInt16;
        global using uint32 = System.UInt32;
        global using uint64 = System.UInt64;
        global using int8 = System.SByte;
        global using int16 = System.Int16;
        global using int32 = System.Int32;
        global using int64 = System.Int64;
        global using float32 = System.Single;
        global using float64 = System.Double;
        global using complex128 = System.Numerics.Complex;
        global using rune = System.Int32;
        global using GoBigConst = System.Numerics.BigInteger;
        global using GoTagAttribute = System.ComponentModel.DescriptionAttribute;
        global using GoInitAttribute = System.Runtime.CompilerServices.ModuleInitializerAttribute;
        """;

    private static List<MetadataReference> GolibReferences()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return [.. trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))];
    }

    private static (Dictionary<string, string> Sources, Diagnostic[] Errors) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);
        List<MetadataReference> references = GolibReferences();

        CSharpCompilation fnlib = CSharpCompilation.Create("fnlib",
            [CSharpSyntaxTree.ParseText(FnlibSource, options, path: "lib.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "GlobalUsings.g.cs")],
            references, libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = fnlib.Emit(image);
        Assert.IsTrue(emitted.Success, "fnlib must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error)));
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        CSharpCompilation compilation = CSharpCompilation.Create("funcembed",
            [CSharpSyntaxTree.ParseText(Source, options, path: "main.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "GlobalUsings.g.cs")],
            references, libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator()).WithUpdatedParseOptions(options);
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    private static string GeneratedFor(Dictionary<string, string> sources, string type)
    {
        string? key = sources.Keys.FirstOrDefault(hint => hint.EndsWith($".{type}.g.cs", StringComparison.Ordinal));
        Assert.IsNotNull(key, $"the TypeGenerator must generate {type}; got: {string.Join(", ", sources.Keys)}");

        return sources[key!];
    }

    [TestMethod]
    public void AFuncTypeEmbedIsNilAndPromotesItsMethods()
    {
        (Dictionary<string, string> sources, Diagnostic[] errors) = Run();
        string decoder = GeneratedFor(sources, "typeDecoder");

        Assert.IsFalse(decoder.Contains("new global::go.main_package.DecoderFunc(nil)"), "a delegate embed is never constructed:\n" + decoder);
        StringAssert.Contains(decoder, "this.DecoderFunc = DecoderFunc;", "an omitted embed argument stays the nil func:\n" + decoder);
        StringAssert.Contains(decoder, "Decode(this global::go.main_package.typeDecoder target, nint n) => target.DecoderFunc.Decode(n);",
            "the func type's method is promoted through the embed:\n" + decoder);
        StringAssert.Contains(decoder, "Decode(this ж<global::go.main_package.typeDecoder> Ꮡtarget, nint n)", "and through the pointer:\n" + decoder);
        Assert.AreEqual(0, errors.Length, "the struct and its consumers must compile:\n" + string.Join("\n", errors) + "\n" + decoder);
    }

    [TestMethod]
    public void AnotherPackagesFuncTypePromotesThroughTheSiblingClass()
    {
        (Dictionary<string, string> sources, Diagnostic[] errors) = Run();
        string server = GeneratedFor(sources, "server");

        Assert.IsFalse(server.Contains("new global::go.fnlib_package.Handler(nil)"), "a delegate embed is never constructed:\n" + server);
        StringAssert.Contains(server, "class mainᴛserverᴛxpkg", "a cross-package promotion is minted into the sibling class:\n" + server);
        StringAssert.Contains(server, "Serve(this global::go.main_package.server target, nint x) => target.Handler.Serve(x);",
            "another package's func type promotes its exported method:\n" + server);
        Assert.AreEqual(0, errors.Length, "the struct must compile:\n" + string.Join("\n", errors) + "\n" + server);
    }

    // An embed of this package and another package's func type have one method, equally deep: Go promotes neither. The
    // local embed's was promoted, with no message, as if the func type had none.
    [TestMethod]
    public void AnotherPackagesFuncTypeIsRankedBesideAnEmbedOfThisPackage()
    {
        (Dictionary<string, string> sources, Diagnostic[] errors) = Run();

        foreach (string name in new[] { "tied", "tiedOf" })
        {
            string tied = GeneratedFor(sources, name);

            Assert.IsFalse(tied.Contains(" Serve("), $"{name} promotes no Serve:\n" + tied);
            StringAssert.Contains(tied, "'local.Serve' promotion is AMBIGUOUS with an embed of another package", $"{name} says why:\n" + tied);
        }

        string below = GeneratedFor(sources, "below");

        StringAssert.Contains(below, "Serve(this global::go.main_package.below target, nint x) => target.Handler.Serve(x);",
            "the shallower method is promoted:\n" + below);
        Assert.IsFalse(below.Contains("target.wrap.Serve(x)"), "and the deeper one is not:\n" + below);
        Assert.AreEqual(0, errors.Length, "the structs must compile:\n" + string.Join("\n", errors));
    }
}
