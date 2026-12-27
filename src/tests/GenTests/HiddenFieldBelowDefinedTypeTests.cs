// HiddenFieldBelowDefinedTypeTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A struct that embeds an interface beside a struct with a deeper FIELD of the name of one of its methods, where the
/// field is below a DEFINED type: <c>type W struct{ Y; Namer }</c>, <c>type Y struct{ lib.F3 }</c>, <c>type F3 mid</c>,
/// <c>type mid struct{ inner }</c> and <c>inner</c> with a field <c>Name</c>. Go selects the method.
/// </summary>
/// <remarks>
/// TypeGenerator declares an accessor <c>Name</c> on W, so the interface's method cannot be a public member as well
/// (CS0102) and is implemented explicitly. The implement generator looks for such fields itself, and read the fields a type
/// declares: a defined type declares none, so it found no <c>Name</c> below F3. 1.26.11.1 built the form of one package,
/// where the accessor was missing too. The control has the same fields without a defined type.
/// </remarks>
[TestClass]
public class HiddenFieldBelowDefinedTypeTests
{
    // The package of the defined types, compiled with its own generated parts and referenced as an image.
    private const string LibPackage =
        """
        using go;

        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            public partial struct inner {
                public nint Name;
            }
            public partial struct mid {
                /*embed*/ internal inner inner;
            }
            public partial struct F3 /*mid*/;
            public partial struct F4 {
                /*embed*/ internal inner inner;
            }
        }
        """;

    private const string Package =
        """
        using go;

        [assembly: GoImplement<global::go.a_package.Foreign, global::go.a_package.Namer>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Own, global::go.a_package.Namer>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Pointer, global::go.a_package.Namer>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Control, global::go.a_package.Namer>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Free, global::go.a_package.Namer>(Promoted = true)]

        namespace go;

        [GoPackage("a")]
        public static partial class a_package
        {
            public partial interface Namer { @string Name(); }

            public partial struct inner {
                public nint Name;
            }
            public partial struct mid {
                /*embed*/ public inner inner;
            }
            public partial struct D /*mid*/;
            public partial struct D2 /*D*/;
            public partial struct Y {
                /*embed*/ public lib_package.F3 F3;
            }
            public partial struct Z {
                /*embed*/ public D2 D2;
            }

            public partial struct Foreign {
                /*embed*/ public Y Y;
                /*embed*/ public Namer Namer;
            }
            public partial struct Own {
                /*embed*/ public Z Z;
                /*embed*/ public Namer Namer;
            }
            public partial struct Pointer {
                /*embed*/ public ж<D> D;
                /*embed*/ public Namer Namer;
            }
            public partial struct Control {
                /*embed*/ public lib_package.F4 F4;
                /*embed*/ public Namer Namer;
            }
            public partial struct Free {
                public D2 named;
                /*embed*/ public Namer Namer;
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

    private static readonly CSharpParseOptions s_options = new(LanguageVersion.Preview);

    private static Compilation Generate(string name, string source, params MetadataReference[] references)
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        CSharpCompilation compilation = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText(source, s_options, path: $@"C:\go2cs\src\core\{name}\{name}.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, s_options, path: $@"C:\go2cs\src\core\{name}\obj\{name}.GlobalUsings.g.cs")],
            trusted.Split(System.IO.Path.PathSeparator)
                .Select(path => (MetadataReference)MetadataReference.CreateFromFile(path))
                .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))
                .Concat(references),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        // MemberRecordGenerator too: the /*embed*/ mark is a comment, which the lib image does not keep. What says there that a
        // field is embedded is the [GoMemberRecord] this generator writes, as in every real library.
        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new MemberRecordGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        return output;
    }

    private static readonly Lazy<Compilation> s_generated = new(() =>
    {
        Compilation lib = Generate("lib", LibPackage);
        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = lib.Emit(image);
        Assert.IsTrue(emitted.Success, "lib must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return Generate("a", Package, MetadataReference.CreateFromImage(image.ToArray()));
    });

    private static string ImplementPart(string structName) =>
        s_generated.Value.SyntaxTrees.Single(tree => tree.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) &&
            System.IO.Path.GetFileName(tree.FilePath).Contains($".{structName}-global__", StringComparison.Ordinal)).ToString();

    [TestMethod]
    [DataRow("Foreign", DisplayName = "below another package's defined type")]
    [DataRow("Own", DisplayName = "below a chain of this package's defined types")]
    [DataRow("Pointer", DisplayName = "through a pointer to a defined type")]
    [DataRow("Control", DisplayName = "the control, without a defined type")]
    public void AnInterfaceMethodBesideAFieldBelowADefinedTypeIsExplicit(string structName)
    {
        string part = ImplementPart(structName);

        string type = s_generated.Value.SyntaxTrees.Single(tree => tree.FilePath.Contains("go2cs.TypeGenerator", StringComparison.Ordinal) &&
            System.IO.Path.GetFileName(tree.FilePath) == $"go.a_package.{structName}.g.cs").ToString();

        StringAssert.Contains(type, "ref nint Name =>", $"{structName} has no accessor for the field, so the test has nothing to tell");
        StringAssert.Contains(part, "global::go.a_package.Namer.Name() => Namer.Name();", $"{structName} has an accessor `Name` for the field, so the method takes the explicit form");
        Assert.IsFalse(part.Contains("public global::go.@string Name()", StringComparison.Ordinal), $"a public `Name()` beside {structName}'s accessor is CS0102");
    }

    [TestMethod]
    public void AMethodWithNoFieldOfItsNameStaysAPublicMember() =>
        StringAssert.Contains(ImplementPart("Free"), "public global::go.@string Name() => Namer.Name();", "a NAMED field of the defined type promotes nothing");

    [TestMethod]
    public void TheGeneratedPackageCompiles()
    {
        string[] errors = [.. s_generated.Value.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Select(diagnostic => diagnostic.ToString())];
        Assert.AreEqual(0, errors.Length, string.Join("\n", errors.Take(8)));
    }
}
