// MarkedMethodBodyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A method that Go code finds its caller through carries marks that keep .NET from merging its forwarder and its pointer
/// overload into their callers (issue 232), so what go2cs-gen writes in front of one calls the method's body itself
/// (<see cref="MarkedMethodBodies"/>, J619). An unmarked method, which .NET merges, is called through its forwarder.
/// </summary>
[TestClass]
public class MarkedMethodBodyTests
{
    private const string PackageSource =
        """
        namespace go;

        partial class lib_package {

        partial struct rec { internal nint n; }
        partial struct val { internal nint n; }

        internal static partial nint Info⁔(/*this*/ ref rec r, @string msg) { r.n++; return r.n; }
        internal static partial nint Warn⁔(/*this*/ ж<rec> Ꮡr, @string msg) { return Ꮡr.Value.n; }
        internal static nint Size⁔(/*this*/ ref rec r) { return r.n; }

        internal static partial nint Info⁔(/*this*/ val v, @string msg) { return v.n; }
        internal static partial nint Warn⁔(/*this*/ val v, @string msg) { return v.n; }
        internal static nint Size⁔(/*this*/ val v) { return v.n; }

        partial interface sink {
            nint Info(@string msg);
            nint Warn(@string msg);
            nint Size();
        }

        } // end lib_package
        """;

    private const string Marked =
        "[System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod]";

    private const string PackageInfo =
        $$"""
        using go;

        [assembly: GoImplement<rec, sink>(Pointer = true)]
        [assembly: GoImplement<val, sink>(Pointer = true)]
        [assembly: GoImplement<val, sink>]

        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            internal partial interface sink {}
            internal partial struct rec {}
            internal partial struct val {}
        }

        [GoMethodHost(typeof(lib_package.rec))] internal static partial class libᴛrec
        {
            {{Marked}} internal static nint Info(this ref lib_package.rec r, @string msg) => lib_package.Info⁔(ref r, msg);
            {{Marked}} internal static nint Warn(this ж<lib_package.rec> Ꮡr, @string msg) => lib_package.Warn⁔(Ꮡr, msg);
            internal static nint Size(this ref lib_package.rec r) => lib_package.Size⁔(ref r);
        }

        [GoMethodHost(typeof(lib_package.val))] internal static partial class libᴛval
        {
            {{Marked}} internal static nint Info(this lib_package.val v, @string msg) => lib_package.Info⁔(v, msg);
            {{Marked}} internal static nint Warn(this lib_package.val v, @string msg) => lib_package.Warn⁔(v, msg);
            internal static nint Size(this lib_package.val v) => lib_package.Size⁔(v);
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using static go.lib_package;
        global using System;
        global using any = System.Object;
        """;

    [TestMethod]
    public void ThePointerOverloadOfAMarkedMethodCallsItsBody()
    {
        GeneratedSourceResult[] sources = Generate();

        string marked = Overload(sources, "Info", "rec");
        StringAssert.Contains(marked, "return lib_package.Info⁔(ref r, msg);");
        StringAssert.Contains(marked, "MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod", "the overload keeps the marks: the Go caller calls it");

        StringAssert.Contains(Overload(sources, "Info", "val"), "return lib_package.Info⁔(v, msg);");
        StringAssert.Contains(Overload(sources, "Size", "rec"), "return r.Size();", "an unmarked method is called through its forwarder");
    }

    [TestMethod]
    public void AnInterfaceAdapterCallsTheBodiesOfMarkedMethods()
    {
        GeneratedSourceResult[] sources = Generate();

        string byReference = Implementation(sources, "rec", "-ptr");
        StringAssert.Contains(byReference, "sink.Info(global::go.@string msg) => lib_package.Info⁔(ref m_box.DerefOrNull(), msg);");
        StringAssert.Contains(byReference, "sink.Warn(global::go.@string msg) => lib_package.Warn⁔(m_box, msg);");
        StringAssert.Contains(byReference, "sink.Size() => m_box.Size();", "an unmarked method is called through its forwarder");

        // A value receiver keeps the check that raises Go's text for a nil pointer (PointerAdapterValueMethodNilTests).
        StringAssert.Contains(Implementation(sources, "val", "-ptr"),
            "sink.Info(global::go.@string msg) => lib_package.Info⁔(global::go.GoReflect.ValueMethodRecv(m_box, \"Info\").Value, msg);");
    }

    [TestMethod]
    public void AStructsOwnImplementationCallsTheBodiesOfMarkedMethods()
    {
        string implementation = Implementation(Generate(), "val", "");

        StringAssert.Contains(implementation, "sink.Info(global::go.@string msg) => lib_package.Info⁔(this, msg);");
        StringAssert.Contains(implementation, "sink.Size() => this.Size();", "an unmarked method is called through its forwarder");
    }

    private static string Overload(GeneratedSourceResult[] sources, string method, string type) =>
        sources.Select(source => source.SourceText.ToString()).Single(text => text.Contains($" {method}(this ж<") && text.Contains($"lib_package.{type}> "));

    private static string Implementation(GeneratedSourceResult[] sources, string type, string kind) =>
        sources.Single(source => source.HintName.Contains($"lib_package.{type}-") && source.HintName.Contains("sink") &&
            source.HintName.Contains("-ptr") == (kind == "-ptr")).SourceText.ToString();

    private static GeneratedSourceResult[] Generate()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("lib",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "lib.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "lib.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return driver.GetRunResult().Results.SelectMany(result => result.GeneratedSources).ToArray();
    }
}
