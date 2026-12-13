// ForeignValueEmbedBoxReceiverMintTests.cs - Gbtc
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
/// The other half of <see cref="ForeignValueEmbedBoxReceiverAdapterTests"/>: that fixture hand-writes the struct's
/// cross-package class (<c>apiᴛPodᴛxpkg</c>), so it proves the adapter BINDS such a forwarder, not that one is MINTED.
/// Here the REAL TypeGenerator runs over the converter's own shape (P3's NIT 2 on F1b, ruled by COORD 2026-12-11):
/// <c>Pod</c> embeds another package's <c>TypeMeta</c> by value (<c>/*embed*/</c>), and TypeMeta's <c>GetObjectKind</c>
/// takes a heap box. StructTypeTemplate must mint, in Pod's PUBLIC cross-package class, the extension the adapter arm
/// binds: named for the member, its first parameter <c>ж&lt;Pod&gt;</c>.
/// </summary>
[TestClass]
public class ForeignValueEmbedBoxReceiverMintTests
{
    // apimachinery's meta/v1, compiled to metadata first, as another package's assembly is.
    private const string MetaSource =
        """
        namespace go.example;

        [GoPackage("meta")]
        public static partial class meta_package
        {
            public interface ObjectKind { nint Kind(); }

            // The two members of TypeMeta's own generated half that Pod's generated half calls, written out here so
            // this metadata package needs only its source.
            public partial struct TypeMeta
            {
                public nint K;

                public TypeMeta(NilType _) { K = 0; }

                public static bool operator ==(TypeMeta left, TypeMeta right) => left.K == right.K;

                public static bool operator !=(TypeMeta left, TypeMeta right) => !(left == right);

                public override bool Equals(object? obj) => obj is TypeMeta other && this == other;

                public override int GetHashCode() => K.GetHashCode();
            }

            // `func (o *TypeMeta) GetObjectKind() ObjectKind { return o }`: the receiver escapes, so a box.
            public static ObjectKind GetObjectKind(this ж<TypeMeta> Ꮡo) => null!;

            // `func (o *TypeMeta) Kind() string`: a pointer receiver that does not escape, by ref.
            public static nint Kind(this ref TypeMeta o) => o.K;
        }
        """;

    // k8s.io/api/core/v1's Pod, as the converter writes it.
    private const string ApiSource =
        """
        namespace go.example;

        [GoPackage("api")]
        public static partial class api_package
        {
            [GoType] public partial struct Pod
            {
                /*embed*/ public meta_package.TypeMeta TypeMeta;
                public nint Name;
            }
        }
        """;

    private const string TemplateUsings = """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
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

    [TestMethod]
    public void TheStructMintsThePublicBoxForwarderTheAdapterBinds()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);
        List<MetadataReference> references = GolibReferences();

        CSharpCompilation meta = CSharpCompilation.Create("meta",
            [CSharpSyntaxTree.ParseText(MetaSource, options, path: "meta.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "GlobalUsings.g.cs")],
            references, libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = meta.Emit(image);
        Assert.IsTrue(emitted.Success, "meta must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error)));
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        CSharpCompilation api = CSharpCompilation.Create("api",
            [CSharpSyntaxTree.ParseText(ApiSource, options, path: "api.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "GlobalUsings.g.cs")],
            references, libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator()).WithUpdatedParseOptions(options);
        driver = driver.RunGeneratorsAndUpdateCompilation(api, out Compilation output, out _);

        string pod = string.Join("\n", driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .Where(source => source.HintName.EndsWith(".Pod.g.cs", StringComparison.Ordinal))
            .Select(source => source.SourceText.ToString()));

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();

        StringAssert.Contains(pod, "public static class apiᴛPodᴛxpkg", "Pod's cross-package class is minted, and public:\n" + pod);
        StringAssert.Contains(pod,
            "public static global::go.example.meta_package.ObjectKind GetObjectKind(this ж<global::go.example.api_package.Pod> Ꮡtarget)",
            "it holds the box forwarder the adapter arm binds: named for the member, first parameter ж<Pod>:\n" + pod);
        Assert.AreEqual(0, errors.Length, "the struct and its forwarders must compile:\n" + string.Join("\n", errors) + "\n" + pod);
    }
}
