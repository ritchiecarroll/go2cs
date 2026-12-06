// NamedStringSpreadTests.cs - Gbtc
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
/// A variadic spread of a DEFINED string type: Go's <c>append(buf, p...)</c> with <c>type Path string</c>
/// (golang.org/x/text internal/catmsg's <c>Raw</c>), which the converter emits as <c>append(buf, p.ꓸꓸꓸ)</c>.
/// </summary>
/// <remarks>
/// The wrapper go2cs-gen writes for a defined string implemented <c>IByteSeq&lt;byte&gt;.ꓸꓸꓸ</c> only explicitly, so
/// <c>p.ꓸꓸꓸ</c> bound nothing (CS1061), where a named slice or array exposes a public <c>ꓸꓸꓸ</c>. The member is now
/// public and still implements the interface's. Behavioral NamedStringSpread runs the converter's side from Go source.
/// </remarks>
[TestClass]
public class NamedStringSpreadTests
{
    private const string Package =
        """
        namespace go;

        [GoPackage("sspread")]
        public static partial class sspread_package
        {
            [GoType("@string")] partial struct Path;

            public static string Probe()
            {
                slice<byte> buf = slice<byte>("a"u8);
                Path p = (Path)(@string)"bc"u8;
                buf = append(buf, p.ꓸꓸꓸ);
                buf = append(buf, default(Path).ꓸꓸꓸ);
                return ((@string)buf).ToString() + " " + len(buf);
            }
        }
        """;

    private static (Compilation Output, Dictionary<string, string> Generated, Diagnostic[] Errors) Generated()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        IEnumerable<MetadataReference> references = trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));

        CSharpCompilation compilation = CSharpCompilation.Create("sspread",
            [CSharpSyntaxTree.ParseText(Package, options, path: @"C:\go2cs\src\core\sspread\sspread.cs"),
             CSharpSyntaxTree.ParseText("global using static go.builtin;\nglobal using System;\n", options, path: @"C:\go2cs\src\core\sspread\obj\sspread.GlobalUsings.g.cs")],
            references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> generated = output.SyntaxTrees.Except(compilation.SyntaxTrees).ToDictionary(tree => tree.FilePath, tree => tree.ToString());

        return (output, generated, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    [TestMethod]
    public void ADefinedStringExposesAPublicSpread()
    {
        (Compilation output, Dictionary<string, string> generated, Diagnostic[] errors) = Generated();

        string wrapper = string.Join("\n", generated.Where(tree => System.IO.Path.GetFileName(tree.Key).Contains("sspread_package.Path", StringComparison.Ordinal)).Select(tree => tree.Value));

        StringAssert.Contains(wrapper, "public global::System.ReadOnlySpan<byte> ꓸꓸꓸ =>", "the wrapper's spread is public, as a named slice's is");
        Assert.IsFalse(wrapper.Contains("IByteSeq<byte>.ꓸꓸꓸ"), "and no longer explicit-only");
        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));

        INamedTypeSymbol type = output.GetTypeByMetadataName("go.sspread_package")!.GetTypeMembers("Path").Single();
        INamedTypeSymbol byteSeq = type.AllInterfaces.Single(contract => contract.ToDisplayString() == "go.IByteSeq<byte>");
        ISymbol interfaceMember = byteSeq.GetMembers("ꓸꓸꓸ").Single();

        Assert.AreEqual("ꓸꓸꓸ", type.FindImplementationForInterfaceMember(interfaceMember)?.Name, "the public member implements IByteSeq<byte>'s");
    }

    [TestMethod]
    public void AppendOfADefinedStringSpreadGivesGosAnswer()
    {
        (Compilation output, _, Diagnostic[] errors) = Generated();

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));

        using MemoryStream image = new();
        Assert.IsTrue(output.Emit(image).Success, "the package emits an assembly");

        System.Reflection.MethodInfo probe = Assembly.Load(image.ToArray()).GetType("go.sspread_package", throwOnError: true)!.GetMethod("Probe")!;

        // Go: buf := append([]byte("a"), Path("bc")...); buf = append(buf, Path("")...); string(buf) "abc", len 3.
        Assert.AreEqual("abc 3", probe.Invoke(null, null));
    }
}
