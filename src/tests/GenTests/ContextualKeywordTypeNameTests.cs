// ContextualKeywordTypeNameTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go2cs.Common;

namespace go2cs.Tests;

/// <summary>
/// C# refuses some CONTEXTUAL keywords as a type name (<c>file</c> CS9056, <c>required</c> CS9029, <c>scoped</c>
/// CS9062, <c>extension</c> CS9306). The converter writes the three that are full Go identifiers as <c>@file</c>
/// everywhere, but go2cs-gen reads a type's name back from its SYMBOL, which carries the bare name, and its
/// reserved-word escape (<c>EscapeCsKeyword</c>) does not cover a contextual keyword: a Go type named <c>file</c>
/// implementing an interface by value generated <c>partial struct file : sizer</c>, CS9056.
/// </summary>
[TestClass]
public class ContextualKeywordTypeNameTests
{
    // The converter's own measured table (src/go2cs/csBannedTypeAndAliasNames_test.go, .NET 10 SDK at LangVersion 14),
    // each name with the language version that made it a refused type name. `extension` is C# 14: the Roslyn this test
    // compiles against (the analyzer's 4.14 floor, C# 13) does not refuse it, and the converter Δ-renames a type so
    // named, so it never reaches go2cs-gen bare. The tests read the table through the compiler they run, so a Roslyn
    // that knows C# 14 adds `extension` back by itself.
    private static readonly (string Name, string Since)[] s_bannedTypeNames =
    [
        ("file", "CSharp11"),
        ("required", "CSharp11"),
        ("scoped", "CSharp11"),
        ("extension", "CSharp14"),
    ];

    private static IEnumerable<string> BannedNamesThisCompilerKnows() =>
        s_bannedTypeNames
            .Where(entry => System.Enum.TryParse(entry.Since, out LanguageVersion since) && LanguageVersion.Latest.MapSpecifiedToEffectiveVersion() >= since)
            .Select(entry => entry.Name);

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static CSharpCompilation Compile(params string[] sources) =>
        CSharpCompilation.Create(
            "contextual-keyword-type-names",
            sources.Select(source => CSharpSyntaxTree.ParseText(source, new CSharpParseOptions(LanguageVersion.Latest))),
            CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

    private static List<Diagnostic> Errors(Compilation compilation) =>
        [.. compilation.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)];

    // Derives the banned set from the compiler rather than restating it: every contextual keyword is declared as a
    // struct name bare, and the ones C# refuses are exactly the table above. A compiler that bans another one fails
    // here by name, before any converted package meets it.
    [TestMethod]
    public void TheCompilerRefusesExactlyTheTabledContextualKeywordsAsTypeNames()
    {
        List<string> refused = [];

        foreach (string keyword in SyntaxFacts.GetContextualKeywordKinds().Select(SyntaxFacts.GetText).Distinct())
        {
            if (Errors(Compile($"namespace probe {{ partial struct {keyword} {{ }} }}")).Count > 0)
                refused.Add(keyword);
        }

        CollectionAssert.AreEquivalent(BannedNamesThisCompilerKnows().ToList(), refused, $"refused bare as a type name: {string.Join(", ", refused)}");
        CollectionAssert.AreEquivalent(s_bannedTypeNames.Select(entry => entry.Name).ToList(), RefusedContextualTypeNames.ToList(), "go2cs-gen's escape set is the tabled set");
    }

    [TestMethod]
    public void EveryRefusedNameIsEscapedAndCompilesEscaped()
    {
        foreach (string name in BannedNamesThisCompilerKnows())
        {
            Assert.AreEqual(name, EscapeCsKeyword(name), $"`{name}` is not a reserved word, so the reserved-word escape leaves it bare");

            string escaped = EscapeCsRefusedTypeName(name);
            Assert.AreEqual($"@{name}", escaped, $"a type named `{name}` takes the escape");
            Assert.AreEqual($"@{name}<T>", EscapeCsRefusedTypeName($"{name}<T>"), "a generic name escapes its simple name");

            List<Diagnostic> errors = Errors(Compile($"namespace probe {{ partial struct {escaped} {{ }} partial struct {escaped} {{ }} struct user {{ {escaped} f; }} }}"));
            Assert.AreEqual(0, errors.Count, $"`{escaped}` declares and references: {string.Join("; ", errors)}");
        }

        foreach (string name in new[] { "value", "field", "var", "record", "partial" })
            Assert.AreEqual(name, EscapeCsRefusedTypeName(name), $"`{name}` is a type name C# accepts, so it stays bare");

        Assert.AreEqual("@fixed", EscapeCsRefusedTypeName("fixed"), "a reserved word takes the escape");
    }

    private const string AttributeSource =
        """
        namespace go
        {
            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
            }
        }
        """;

    // The root site, shaped as the converter writes package_info.cs (the generator takes the package from the file's
    // first class): a struct named `file` implementing an interface by VALUE, a generic one named `required`, and a
    // numeric defined type named `scoped`.
    private const string ValueImplementSource =
        """
        using go;

        [assembly: GoImplement<go.main_package.@file, go.main_package.sizer>]
        [assembly: GoImplement<go.main_package.@required<string>, go.main_package.sizer>]
        [assembly: GoImplement<go.main_package.@scoped, go.main_package.sizer>]

        namespace go
        {
            public static partial class main_package
            {
                internal partial struct @file { public int n; }

                internal partial struct @required<T> { public T[] items; }

                internal partial struct @scoped { public short value; }

                internal static int size(this @file f) => f.n;

                internal static int size<T>(this @required<T> r) => r.items.Length;

                internal static int size(this @scoped s) => s.value * 2;

                internal partial interface sizer
                {
                    int size();
                }
            }
        }
        """;

    [TestMethod]
    public void AContextualKeywordNamedStructImplementsAnInterfaceByValue()
    {
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(Compile(AttributeSource, ValueImplementSource), out Compilation updated, out ImmutableArray<Diagnostic> _);

        GeneratorRunResult run = driver.GetRunResult().Results.Single();
        Assert.IsNull(run.Exception, $"the generator must not throw: {run.Exception}");

        foreach (string name in new[] { "file", "required", "scoped" })
        {
            Assert.IsTrue(run.GeneratedSources.Any(source => source.SourceText.ToString().Contains($"partial struct @{name}")),
                $"the `{name}` partial is declared escaped: {string.Join(", ", run.GeneratedSources.Select(source => source.HintName))}");
        }

        List<Diagnostic> errors = Errors(updated);
        Assert.AreEqual(0, errors.Count, $"the generated partials compile: {string.Join("; ", errors)}");
    }

    // A contextual keyword C# ACCEPTS as a type name stays bare: escaping it is legal, but it would move generated text
    // for no defect (COORD ruling on P3's NOTE1). `value` names a struct in internal/godebug and
    // crypto/internal/fips140cache, `field` one in encoding/json and go/parser.
    private const string AcceptedKeywordSource =
        """
        using go;

        [assembly: GoImplement<go.main_package.value, go.main_package.sizer>]
        [assembly: GoImplement<go.main_package.field<string>, go.main_package.sizer>]

        namespace go
        {
            public static partial class main_package
            {
                internal partial struct value { public int n; }

                internal partial struct field<T> { public T[] items; }

                internal static int size(this value v) => v.n;

                internal static int size<T>(this field<T> f) => f.items.Length;

                internal partial interface sizer
                {
                    int size();
                }
            }
        }
        """;

    [TestMethod]
    public void AContextualKeywordTheCompilerAcceptsStaysBare()
    {
        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(Compile(AttributeSource, AcceptedKeywordSource), out Compilation updated, out ImmutableArray<Diagnostic> _);

        GeneratorRunResult run = driver.GetRunResult().Results.Single();
        Assert.IsNull(run.Exception, $"the generator must not throw: {run.Exception}");

        string generated = string.Join("\n----\n", run.GeneratedSources.Select(source => source.SourceText.ToString()));

        foreach (string name in new[] { "value", "field" })
        {
            StringAssert.Contains(generated, $"partial struct {name}", $"the `{name}` partial is declared:\n{generated}");
            Assert.IsFalse(generated.Contains($"@{name}"), $"`{name}` is a type name C# accepts, so it is not escaped:\n{generated}");
        }

        List<Diagnostic> errors = Errors(updated);
        Assert.AreEqual(0, errors.Count, $"the generated partials compile: {string.Join("; ", errors)}");
    }

    // The numeric conversion operators, compiled against the real golib with the TypeGenerator that writes each
    // named numeric's partial: `required(w)` and `scoped(w)` from an EXPORTED `Width` put the operator in the less
    // accessible side (the mixed-accessibility arm), and `required(lib.Width)` from another package's `Width`
    // relocates it into the local target (the foreign-source arm). Both hosts were declared by the symbol's bare
    // name, `partial struct required` (CS9029) and `partial struct scoped` (CS9062).
    private const string NumericPackage =
        """
        [assembly: go.GoImplicitConv<go.main_package.Width, go.main_package.@required>(Inverted = true, ValueType = "uint32")]
        [assembly: go.GoImplicitConv<go.main_package.Width, go.main_package.@scoped>(Inverted = true, ValueType = "uint32")]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            partial struct Width /*num:uint32*/;
            partial struct @required /*num:int32*/;
            partial struct @scoped /*num:int16*/;
        }
        """;

    private const string UpstreamNumericPackage =
        """
        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            partial struct Width /*num:uint32*/;
        }
        """;

    private const string ForeignSourceNumericPackage =
        """
        [assembly: go.GoImplicitConv<go.lib_package.Width, go.main_package.@required>(Inverted = true, ValueType = "uint32")]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            partial struct @required /*num:int32*/;
        }
        """;

    private const string TemplateUsings =
        """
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

        List<MetadataReference> references = trusted.Split(Path.PathSeparator).Select(path => (MetadataReference)MetadataReference.CreateFromFile(path)).ToList();
        references.Add(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));

        return references;
    }

    // Runs the TypeGenerator and the ImplicitConvGenerator over one converted package, as a converted project's build
    // does, and returns the generated conversion sources with the compilation's errors.
    private static (string generated, List<Diagnostic> errors) RunNumeric(string assemblyName, string package, List<MetadataReference> references)
    {
        CSharpParseOptions options = new(LanguageVersion.Latest);

        CSharpCompilation compilation = CSharpCompilation.Create(assemblyName,
            [CSharpSyntaxTree.ParseText(package, options, path: $"/go2cs/src/{assemblyName}/{assemblyName}.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: $"/go2cs/src/{assemblyName}/obj/{assemblyName}.GlobalUsings.g.cs")],
            references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new ImplicitConvGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string generated = string.Join("\n----\n", output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Select(tree => tree.ToString())
            .Where(text => text.Contains("implicit operator", StringComparison.Ordinal)));

        return (generated, Errors(output));
    }

    [TestMethod]
    public void AContextualKeywordNamedTargetOfAnExportedNumericHostsItsConversion()
    {
        (string generated, List<Diagnostic> errors) = RunNumeric("main", NumericPackage, GolibReferences());

        Assert.IsTrue(generated.Length > 0, "no conversion operator was generated");

        foreach (string name in new[] { "required", "scoped" })
            StringAssert.DoesNotMatch(generated, new System.Text.RegularExpressions.Regex($@"partial struct {name}\b"), $"the `{name}` host is declared escaped:\n{generated}");

        Assert.AreEqual(0, errors.Count, $"the conversions compile: {string.Join("; ", errors)}\n{generated}");
    }

    [TestMethod]
    public void AContextualKeywordNamedTargetOfAForeignNumericHostsItsConversion()
    {
        List<MetadataReference> references = GolibReferences();
        CSharpParseOptions options = new(LanguageVersion.Latest);

        CSharpCompilation upstream = CSharpCompilation.Create("lib",
            [CSharpSyntaxTree.ParseText(UpstreamNumericPackage, options, path: "/go2cs/src/lib/lib.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "/go2cs/src/lib/obj/lib.GlobalUsings.g.cs")],
            references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(upstream, out Compilation upstreamOutput, out _);

        using MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = upstreamOutput.Emit(image);
        Assert.IsTrue(emitted.Success, $"the upstream package compiles: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");
        references.Add(MetadataReference.CreateFromImage(image.ToArray()));

        (string generated, List<Diagnostic> errors) = RunNumeric("main", ForeignSourceNumericPackage, references);

        Assert.IsTrue(generated.Length > 0, "no conversion operator was generated");
        StringAssert.DoesNotMatch(generated, new System.Text.RegularExpressions.Regex(@"partial struct required\b"), $"the `required` host is declared escaped:\n{generated}");
        Assert.AreEqual(0, errors.Count, $"the conversion compiles: {string.Join("; ", errors)}\n{generated}");
    }
}
