// PromotedFieldBelowValueEmbedTests.cs - Gbtc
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
/// Two decisions of the struct template, each guarded end to end by a behavioral row (EmbeddedPointerFieldIdentity and
/// GenericStructEquality) and pinned here at the generator.
/// </summary>
/// <remarks>
/// <para>
/// The accessor reference of a field promoted through a VALUE embed whose own path crosses an embedded pointer
/// (<c>Handler{ Session }</c>, <c>Session{ *Conn }</c>, <c>&amp;h.n</c>) forwards the value embed's box. As a plain
/// <c>ref</c> it ran the hop at every use, so the address followed a later replacement of the pointer.
/// </para>
/// <para>
/// Equality and hashing leave a blank field out, and the constructor does not store the value a literal passes for one.
/// </para>
/// </remarks>
[TestClass]
public class PromotedFieldBelowValueEmbedTests
{
    private const string Package =
        """
        using go;

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            [GoType] partial struct Conn
            {
                public nint N;
            }

            [GoType] partial struct Session
            {
                /*embed*/ public ж<Conn> Conn;
                public nint Own;
            }

            [GoType] partial struct Handler
            {
                /*embed*/ public Session Session;
            }

            [GoType] partial struct Deep
            {
                /*embed*/ public Handler Handler;
            }

            [GoType] partial struct Blanks
            {
                public nint A;
                internal nint _;
                public nint B;
                internal @string __;
            }

            [GoType] partial struct OnlyBlank
            {
                internal nint _;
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

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    // The part the TypeGenerator writes for one struct of Package, once every generated part compiles.
    private static string PartOf(string structName)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(Package, options, path: @"C:\go2cs\src\core\main\main.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\main\obj\main.GlobalUsings.g.cs")],
            References(), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => diagnostic.ToString())];

        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));

        return output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Single(tree => System.IO.Path.GetFileName(tree.FilePath).Contains($".{structName}.", StringComparison.Ordinal))
            .ToString();
    }

    [TestMethod]
    public void AFieldBelowAPointerIsForwardedAsItsBoxThroughEveryValueEmbed()
    {
        StringAssert.Contains(PartOf("Session"), "ж<nint> ᏑN(ref Session instance) => instance.Conn.of(global::go.main_package.Conn.ᏑN);");
        StringAssert.Contains(PartOf("Handler"), "ж<nint> ᏑN(ref Handler instance) => global::go.main_package.Session.ᏑN(ref instance.Session);");
        StringAssert.Contains(PartOf("Deep"), "ж<nint> ᏑN(ref Deep instance) => global::go.main_package.Handler.ᏑN(ref instance.Handler);");
    }

    [TestMethod]
    public void AFieldAboveThePointerKeepsItsRef()
    {
        // Own and the pointer itself are storage of the enclosing allocation.
        StringAssert.Contains(PartOf("Handler"), "ref nint ᏑOwn(ref Handler instance) => ref instance.Session.Own;");
        StringAssert.Contains(PartOf("Handler"), "ᏑConn(ref Handler instance) => ref instance.Session.Conn;");
        StringAssert.Contains(PartOf("Deep"), "ref nint ᏑOwn(ref Deep instance) => ref instance.Handler.Own;");
    }

    [TestMethod]
    public void ABlankFieldIsNeitherComparedHashedNorStored()
    {
        string part = PartOf("Blanks");

        StringAssert.Contains(part, "this.A == other.A");
        StringAssert.Contains(part, "this.B == other.B");
        Assert.IsFalse(part.Contains("this._ ") || part.Contains("this.__ "), "a blank field is neither compared nor assigned:\n" + part);

        string hash = part[part.IndexOf("int GetHashCode()", StringComparison.Ordinal)..];
        hash = hash[..hash.IndexOf(';')];

        Assert.IsTrue(hash.Contains('A') && hash.Contains('B') && !hash.Contains('_'), "a blank field is not hashed: " + hash);
        StringAssert.Contains(part, "nint _ = default!", "the literal still passes the value, so the parameter stays");
    }

    [TestMethod]
    public void AStructOfBlankFieldsAlwaysComparesEqual() =>
        StringAssert.Contains(PartOf("OnlyBlank"), "true /* empty */");
}
