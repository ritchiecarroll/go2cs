// ForeignGenericPointerEmbedTests.cs - Gbtc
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
/// Two defects with a FOREIGN GENERIC struct, <c>sync/atomic</c>'s <c>Pointer[T]</c>, whose pointer-receiver methods
/// convert to extensions declared over the OPEN type: <c>Load&lt;T&gt;(this ж&lt;Pointer&lt;T&gt;&gt;)</c>.
/// </summary>
/// <remarks>
/// <para>
/// Embedded by pointer: <c>struct{ *atomic.Pointer[int]; hooks }</c> cast to <c>interface{ Load() *int; Store(*int) }</c>.
/// The metadata scan for the hop element's box methods compared <c>Pointer&lt;T&gt;</c> with <c>Pointer&lt;nint&gt;</c> by
/// exact equality and found none. Beside a value embed, the hop then provides no member, so Load and Store left it and
/// bound nothing (CS7036 on sync.Map's Load, the nearest candidate).
/// </para>
/// <para>
/// Beside a LOCAL generic of the same name: the record's struct is looked up by name, and a generic instantiation
/// matches by base name and arity, so the foreign <c>atomic.Pointer[int]</c> resolved to the local <c>Pointer[T]</c>.
/// The record was built as the local type's, an open <c>Pointerжloader&lt;T&gt;</c> over the local Pointer (CS0029),
/// and the adapter the cast site names, <c>atomic_Pointerжloader</c>, was never written (CS0246).
/// </para>
/// </remarks>
[TestClass]
public class ForeignGenericPointerEmbedTests
{
    private const string AtomicPackage =
        """
        namespace go.sync;

        [GoPackage("sync/atomic")]
        public static partial class atomic_package
        {
            public partial struct Pointer<T>
            {
                internal ж<T> v;
            }

            public static ж<T> Load<T>(this ж<Pointer<T>> Ꮡx) => Ꮡx.Value.v;

            public static void Store<T>(this ж<Pointer<T>> Ꮡx, ж<T> val) => Ꮡx.Value.v = val;
        }
        """;

    private const string EmbedPackage =
        """
        using go;

        [assembly: GoImplement<global::go.main_package.holder, global::go.main_package.loadStorer>]
        [assembly: GoImplement<global::go.main_package.holder, global::go.main_package.loadStorer>(Pointer = true)]

        namespace go;

        using atomic = sync.atomic_package;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] internal partial struct hooks
            {
                internal nint n;
            }

            internal static nint Hooks(this hooks h) => h.n;

            // A pointer embed of the foreign generic beside a value embed.
            [GoType] internal partial struct holder
            {
                /*embed*/ public ж<atomic.Pointer<nint>> Pointer;
                /*embed*/ internal hooks hooks;
            }

            [GoType] internal partial interface loadStorer
            {
                ж<nint> Load();
                void Store(ж<nint> _);
            }
        }
        """;

    private const string PairPackage =
        """
        using go;

        [assembly: GoImplement<global::go.main_package.Pointer<nint>, global::go.main_package.loader>(Pointer = true, Closed = true)]
        [assembly: GoImplement<global::go.sync.atomic_package.Pointer<nint>, global::go.main_package.loader>(Pointer = true)]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            // A local generic named like the foreign one, with a pointer-receiver Load.
            [GoType] internal partial struct Pointer<T>
            {
                internal ж<T> v;
            }

            internal static ж<T> Load<T>(this ref Pointer<T> p) => p.v;

            [GoType] internal partial interface loader
            {
                ж<nint> Load();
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

        return [.. trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))];
    }

    // The ImplementGenerator parts generated for `package`, and the compile errors those parts carry.
    private static (Dictionary<string, string> Parts, string[] Errors) Run(string package)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions library = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);
        List<MetadataReference> references = References();

        CSharpCompilation atomic = CSharpCompilation.Create("sync.atomic",
            [CSharpSyntaxTree.ParseText(AtomicPackage, options, path: @"C:\go2cs\src\core\sync\atomic\type.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\sync\atomic\obj\atomic.GlobalUsings.g.cs")],
            references, library);

        using MemoryStream image = new();
        EmitResult emitted = atomic.Emit(image);
        Assert.IsTrue(emitted.Success, "sync/atomic must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(package, options, path: @"C:\go2cs\src\main\main.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\main\obj\main.GlobalUsings.g.cs")],
            references, library);

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> parts = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => tree.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal))
            .ToDictionary(tree => tree.FilePath, tree => tree.ToString());

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && parts.ContainsKey(diagnostic.Location.SourceTree?.FilePath ?? ""))
            .Select(diagnostic => diagnostic.ToString())];

        return (parts, errors);
    }

    [TestMethod]
    public void AForeignGenericPointerEmbedBesideAValueEmbedForwardsItsMethodsThroughTheHop()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(EmbedPackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "loadStorer.Load() => this.Pointer.Load();", "the value form forwards Load through the embed:\n" + all);
        StringAssert.Contains(all, "loadStorer.Store(global::go.ж<nint> _) => this.Pointer.Store(_);", "and Store:\n" + all);
        StringAssert.Contains(all, "loadStorer.Load() => m_box.Value.Pointer.Load();", "the pointer adapter forwards through it too:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void AForeignGenericRecordIsNotBuiltAsTheLocalGenericOfTheSameName()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(PairPackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "class atomic_Pointerжloader", "the foreign record gets the adapter the cast site names:\n" + all);
        Assert.IsFalse(all.Contains("class Pointerжloader<T>"), "no open adapter over the LOCAL Pointer for the foreign record:\n" + all);
        StringAssert.Contains(all, "class Pointerжloader ", "control: the local closed record keeps its own adapter:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }
}
