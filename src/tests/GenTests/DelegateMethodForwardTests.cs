// DelegateMethodForwardTests.cs - Gbtc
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
/// An interface's member forwards to a func type's Go method, never to the delegate's own member of that name:
/// <c>type Handler func(string) string; func (h Handler) Invoke(s string) string</c>.
/// </summary>
/// <remarks>
/// C# binds <c>h.Invoke(s)</c> to the delegate's own Invoke, which calls the func value and skips the method, with no
/// diagnostic. The converter declares such a method as <c>ΔInvoke</c>, so a forward written under the interface's name
/// is silently wrong. The generator reads the marked name from the type Go selects the method on: the func type itself,
/// or one a struct embeds, by value or by pointer, in this package or another.
/// </remarks>
[TestClass]
public class DelegateMethodForwardTests
{
    private const string LibPackage =
        """
        namespace go.example;

        [GoPackage("example/lib")]
        public static partial class lib_package
        {
            public delegate @string Handler(@string _);

            public static @string ΔInvoke(this Handler h, @string s) => h(h(s));
        }
        """;

    private const string MainPackage =
        """
        using go;
        using lib = go.example.lib_package;

        [assembly: GoImplement<global::go.example.lib_package.Handler, global::go.main_package.Invoker>]
        [assembly: GoImplement<global::go.main_package.local, global::go.main_package.Invoker>]
        [assembly: GoImplement<global::go.main_package.byValue, global::go.main_package.Invoker>]
        [assembly: GoImplement<global::go.main_package.byPointer, global::go.main_package.Invoker>]
        [assembly: GoImplement<global::go.main_package.nearer, global::go.main_package.Invoker>]
        [assembly: GoImplement<global::go.main_package.plain, global::go.main_package.Invoker>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] public partial interface Invoker
            {
                @string Invoke(@string _);
            }

            internal delegate @string local(@string _);

            internal static @string ΔInvoke(this local h, @string s) => h(h(s));

            [GoType] internal partial struct byValue
            {
                /*embed*/ internal local local;
            }

            [GoType] internal partial struct byPointer
            {
                /*embed*/ internal ж<local> local;
            }

            // Not a func type: its method keeps its name.
            [GoType] internal partial struct plain
            {
                internal nint n;
            }

            internal static @string Invoke(this plain p, @string s) => s;

            // plain's Invoke is one level further down than local's, so Go selects local's.
            [GoType] internal partial struct nearer
            {
                /*embed*/ internal local local;
                public partial ref deep deep { get; }
            }

            [GoType] internal partial struct deep
            {
                public partial ref plain plain { get; }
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

    // The text of the ImplementGenerator part for each struct of MainPackage, by the struct's name.
    private static Dictionary<string, string> Parts()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions library = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        List<MetadataReference> references = [.. trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))];

        CSharpCompilation lib = CSharpCompilation.Create("example.lib",
            [CSharpSyntaxTree.ParseText(LibPackage, options), CSharpSyntaxTree.ParseText(TemplateUsings, options)], references, library);

        using MemoryStream image = new();
        EmitResult emitted = lib.Emit(image);
        Assert.IsTrue(emitted.Success, "lib must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(MainPackage, options, path: @"C:\go2cs\src\main\main.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\main\obj\main.GlobalUsings.g.cs")],
            references, library);

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> parts = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => tree.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) && !tree.FilePath.Contains("AdapterRegistry", StringComparison.Ordinal))
            .ToDictionary(tree => Path.GetFileName(tree.FilePath).Split('-')[0].Split('.')[^1], tree => tree.ToString());

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && diagnostic.Location.SourceTree?.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) is true)
            .Select(diagnostic => diagnostic.ToString())];

        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));

        return parts;
    }

    // The body the generated member of the interface has.
    private static string ForwardOf(string part)
    {
        const string Member = "Invoker.Invoke(global::go.@string _) => ";
        int start = part.IndexOf(Member, StringComparison.Ordinal);

        Assert.IsTrue(start >= 0, "no Invoker.Invoke member in:\n" + part);

        return part[(start + Member.Length)..part.IndexOf(';', start)];
    }

    [TestMethod]
    public void TheForwardCallsTheRenamedMethodWhereverGoSelectsAFuncTypes()
    {
        Dictionary<string, string> parts = Parts();

        Assert.AreEqual("global::go.example.lib_package.ΔInvoke(m_value, _)", ForwardOf(parts["Handler"]), "another package's func type");
        Assert.AreEqual("this.local.ΔInvoke(_)", ForwardOf(parts["byValue"]), "one embedded by value");
        Assert.AreEqual("this.local.Value.ΔInvoke(_)", ForwardOf(parts["byPointer"]), "one embedded by pointer");
        StringAssert.EndsWith(ForwardOf(parts["nearer"]), ".ΔInvoke(_)", "one embedded beside a struct that has the method further down");
    }

    [TestMethod]
    public void AStructsOwnMethodOfTheNameKeepsIt() =>
        Assert.AreEqual("this.Invoke(_)", ForwardOf(Parts()["plain"]));
}
