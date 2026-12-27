// AliasEmbedMethodTests.cs - Gbtc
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
/// A struct that embeds a type of its package through an ALIAS gets that type's methods, as when it embeds the type by its
/// name: <c>type alias = over</c>, <c>type viaAlias struct{ alias }</c>. The generator looked for a declaration of the name
/// <c>alias</c>, found none, and went on to the interface that <c>over</c> embeds, or to a deeper embed's method: a silent wrong
/// call. The AliasReceiverForms row runs the forms beside Go; these hold what is generated for each.
/// </summary>
[TestClass]
public class AliasEmbedMethodTests
{
    private const string Package =
        """
        global using alias = go.main_package.over;
        global using intBox = go.main_package.box<nint>;
        global using @lock = go.main_package.@object;

        using go;

        [assembly: GoImplement<global::go.main_package.viaAlias, global::go.main_package.namer>(Pointer = true)]
        [assembly: GoImplement<global::go.main_package.viaName, global::go.main_package.namer>(Pointer = true)]
        [assembly: GoImplement<global::go.main_package.viaLock, global::go.main_package.namer>(Pointer = true)]
        [assembly: GoImplement<global::go.main_package.outer, global::go.main_package.namer>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] internal partial interface namer { @string Name(); }

            // Go gives a method declared through the alias to the type.
            [GoType] internal partial struct over {
                /*embed*/ internal namer namer;
            }
            internal static @string Name(this alias o) { return "over"; }

            [GoType] internal partial struct @object {
                /*embed*/ internal namer namer;
            }
            internal static @string Name(this @object o) { return "object"; }

            [GoType] internal partial struct viaAlias {
                /*embed*/ internal alias alias;
            }
            [GoType] internal partial struct viaName {
                /*embed*/ internal over over;
            }
            [GoType] internal partial struct viaLock {
                /*embed*/ internal @lock @lock;
            }

            [GoType] internal partial struct inner { }
            internal static @string Name(this inner _) { return "inner"; }
            [GoType] internal partial struct mid {
                /*embed*/ internal inner inner;
            }
            [GoType] internal partial struct empty { }
            [GoType] internal partial struct box<T> {
                internal T v;
            }
            internal static @string Name<T>(this ref box<T> b) { return "box"; }
            [GoType] internal partial struct outer {
                /*embed*/ internal mid mid;
                /*embed*/ internal ж<empty> empty;
                /*embed*/ internal ж<intBox> intBox;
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

    private static readonly Lazy<(Dictionary<string, string> Parts, string[] Errors)> s_run = new(Run);

    private static (Dictionary<string, string> Parts, string[] Errors) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(Package, options, path: @"C:\go2cs\src\main\main.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\main\obj\main.GlobalUsings.g.cs")],
            trusted.Split(System.IO.Path.PathSeparator)
                .Select(path => MetadataReference.CreateFromFile(path))
                .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location)),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        return (output.SyntaxTrees.Except(compilation.SyntaxTrees)
                    .Where(tree => tree.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal))
                    .ToDictionary(tree => System.IO.Path.GetFileName(tree.FilePath), tree => tree.ToString()),
                [.. output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Select(diagnostic => diagnostic.ToString())]);
    }

    // The line that answers Name in the adapter of a struct.
    private static string Forward(string structName) =>
        s_run.Value.Parts.Single(part => part.Key.Contains($"main_package.{structName}-", StringComparison.Ordinal)).Value
            .Split('\n').Single(line => line.Contains("namer.Name() =>", StringComparison.Ordinal)).Split("=>")[1].Trim();

    [TestMethod]
    [DataRow("viaName", "m_box.of(viaName.Ꮡover).Value.Name();", DisplayName = "by its name, the method declared through an alias")]
    [DataRow("viaAlias", "m_box.of(viaAlias.Ꮡalias).Value.Name();", DisplayName = "through an alias")]
    [DataRow("viaLock", "m_box.of(viaLock.Ꮡlock).Value.Name();", DisplayName = "through an alias named like a C# keyword")]
    public void APointerCallsTheTypesOwnMethodAndNotItsInterfaces(string structName, string expected) =>
        Assert.AreEqual(expected, Forward(structName));

    [TestMethod]
    public void AValueCallsTheMethodOfAPointerToAnAliasAndNotADeeperOne() =>
        StringAssert.Contains(Forward("outer"), "this.intBox");

    [TestMethod]
    public void TheGeneratedPackageCompiles() =>
        Assert.AreEqual(0, s_run.Value.Errors.Length, string.Join("\n", s_run.Value.Errors));
}
