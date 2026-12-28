// ForeignAliasPointerEmbedTests.cs - Gbtc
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
/// A FOREIGN struct embedded by pointer through an ALIAS: <c>type IP = atomic.Pointer[int]; struct{ *IP }</c>.
/// </summary>
/// <remarks>
/// Go names an embedded field after its type as spelled, so the member is <c>ж&lt;IP&gt; IP</c>, and its symbol
/// resolves <c>IP</c> to <c>Pointer&lt;nint&gt;</c>. The pointer-embed lookup matched the member name against the
/// element type's name, so the alias embed was not found. The hop element's box methods were then unknown, and
/// every promoted pointer-receiver forwarder dereferenced first: <c>this.IP.Value.Load()</c> (CS1929). A VALUE embed
/// spelled through an alias has no package qualifier in its spelling, which is how the value form decided an embed was
/// foreign, so its forwarder called the embed's extension directly from a namespace that cannot see it (CS1929).
/// </remarks>
[TestClass]
public class ForeignAliasPointerEmbedTests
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

            public partial struct Bool
            {
                internal bool v;
            }

            public static bool Load(this ж<Bool> Ꮡx) => Ꮡx.Value.v;

            public static bool Val(this Bool x) => x.v;
        }
        """;

    private const string AliasPackage =
        """
        global using IP = go.sync.atomic_package.Pointer<nint>;
        global using IB = go.sync.atomic_package.Bool;

        using go;

        [assembly: GoImplement<global::go.main_package.holder, global::go.main_package.loadStorer>]
        [assembly: GoImplement<global::go.main_package.holder, global::go.main_package.loadStorer>(Pointer = true)]
        [assembly: GoImplement<global::go.main_package.flag, global::go.main_package.boolLoader>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            // The generic foreign struct embedded by pointer through an alias.
            [GoType] internal partial struct holder
            {
                /*embed*/ public ж<IP> IP;
            }

            [GoType] internal partial interface loadStorer
            {
                ж<nint> Load();
                void Store(ж<nint> _);
            }

            // A non-generic one.
            [GoType] internal partial struct flag
            {
                /*embed*/ public ж<IB> IB;
            }

            [GoType] internal partial interface boolLoader
            {
                bool Load();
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
    public void AnAliasSpelledPointerEmbedOfAForeignGenericForwardsThroughTheBox()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(AliasPackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "loadStorer.Load() => this.IP.Load();", "the value form forwards Load on the embedded box:\n" + all);
        StringAssert.Contains(all, "loadStorer.Store(global::go.ж<nint> _) => this.IP.Store(_);", "and Store:\n" + all);
        StringAssert.Contains(all, "loadStorer.Load() => m_box.Value.IP.Load();", "the pointer adapter forwards through it too:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void AnAliasSpelledPointerEmbedOfAForeignNonGenericForwardsThroughTheBox()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(AliasPackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "boolLoader.Load() => this.IB.Load();", "the forwarder binds on the embedded box:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    // The alias is named like a C# keyword (`type lock = atomic.Bool`): the symbol's name has no `@`, the spelling has.
    [TestMethod]
    public void AnAliasNamedLikeAKeywordIsFoundToo()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(AliasPackage.Replace("IB", "@lock"));
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "boolLoader.Load() => this.@lock.Load();", "the forwarder binds on the embedded box:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    // The same embed through an alias ANOTHER package declares: `type IP = atomic.Bool` in mid, and `struct{ *mid.IP }`
    // here. The converter names the imported alias with its package, `midꓸIP`, and the member after the alias alone.
    private const string ImportedAliasPackage =
        """
        global using midꓸIP = go.sync.atomic_package.Bool;

        using go;

        [assembly: GoImplement<global::go.main_package.flag, global::go.main_package.boolLoader>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] internal partial struct flag
            {
                /*embed*/ public ж<midꓸIP> IP;
            }

            [GoType] internal partial interface boolLoader
            {
                bool Load();
            }
        }
        """;

    [TestMethod]
    public void AnEmbedThroughAnotherPackagesAliasForwardsThroughTheBox()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(ImportedAliasPackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "boolLoader.Load() => this.IP.Load();", "the forwarder binds on the embedded box:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    private const string AliasValuePackage =
        """
        global using IB = go.sync.atomic_package.Bool;

        using go;

        [assembly: GoImplement<global::go.main_package.flag, global::go.main_package.valer>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            // A foreign struct embedded by VALUE through an alias: no qualifier in the spelling.
            [GoType] internal partial struct flag
            {
                /*embed*/ public IB IB;
            }

            [GoType] internal partial interface valer
            {
                bool Val();
            }
        }
        """;

    [TestMethod]
    public void AnAliasSpelledValueEmbedOfAForeignStructCallsItsPackageClass()
    {
        (Dictionary<string, string> parts, string[] errors) = Run(AliasValuePackage);
        string all = string.Join("\n", parts.Values);

        StringAssert.Contains(all, "valer.Val() => global::go.sync.atomic_package.Val(this.IB);",
            "the embed's extension is out of reach, so the forwarder calls its package class:\n" + all);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void TheAliasSpelledMemberIsFoundAsAPointerEmbed()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(AtomicPackage, options), CSharpSyntaxTree.ParseText(AliasPackage, options),
             CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            References(), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        INamedTypeSymbol holder = compilation.GetTypeByMetadataName("go.main_package+holder")!;
        List<(string Name, INamedTypeSymbol Type)> embeds = StructDeclarationSyntaxExtensions.GetPointerEmbeds(holder);

        Assert.AreEqual(1, embeds.Count, "the alias-spelled embed is the struct's one pointer embed");
        Assert.AreEqual("IP", embeds[0].Name);
        Assert.AreEqual("Pointer", embeds[0].Type.Name, "its element is the aliased type");
    }
}
