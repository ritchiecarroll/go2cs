// ContextualKeywordTypeNameTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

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
    }

    [TestMethod]
    public void EveryRefusedNameIsEscapedAndCompilesEscaped()
    {
        foreach (string name in BannedNamesThisCompilerKnows())
        {
            Assert.AreEqual(name, EscapeCsKeyword(name), $"`{name}` is not a reserved word, so the reserved-word escape leaves it bare");

            string escaped = EscapeCsTypeName(name);
            Assert.AreEqual($"@{name}", escaped, $"a type named `{name}` takes the escape");
            Assert.AreEqual($"@{name}<T>", EscapeCsTypeName($"{name}<T>"), "a generic name escapes its simple name");

            List<Diagnostic> errors = Errors(Compile($"namespace probe {{ partial struct {escaped} {{ }} partial struct {escaped} {{ }} struct user {{ {escaped} f; }} }}"));
            Assert.AreEqual(0, errors.Count, $"`{escaped}` declares and references: {string.Join("; ", errors)}");
        }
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
}
