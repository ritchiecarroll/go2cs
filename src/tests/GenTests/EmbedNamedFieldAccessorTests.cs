// EmbedNamedFieldAccessorTests.cs - Gbtc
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

namespace go2cs.Tests;

/// <summary>
/// A struct type NAMED <c>field</c>, embedded: fxamacker/cbor's <c>encodingField</c> and <c>decodingField</c> embed
/// <c>type field struct</c>. The promoted accessor reaches through the embed, <c>ref field.name</c>, and inside a C# 14
/// property accessor a bare <c>field</c> is the contextual backing-field keyword: the accessor read as an
/// auto-property returning by ref, CS8145 once per promoted field (16 in cbor, atlas batch 6, 2026-12-10). The hop
/// that opens an accessor body names the MEMBER, <c>@field</c>, by value and through a pointer embed. Behavioral
/// EmbeddedStructNamedField is the end-to-end guard.
/// </summary>
[TestClass]
public class EmbedNamedFieldAccessorTests
{
    private const string Source =
        """
        namespace go
        {
            public class ж<T> { public ж(T value) { Value = value; } public T Value = default!; }

            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            public class GoPackageAttribute : System.Attribute
            {
                public GoPackageAttribute(string name) { }
            }

            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] internal partial struct field
                {
                    internal long name;
                }

                [GoType] internal partial struct decodingField
                {
                    /*embed*/ internal field field;
                    internal long typInfo;
                }

                [GoType] internal partial struct pointerField
                {
                    /*embed*/ internal ж<field> field;
                    internal long tag;
                }
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (Dictionary<string, string> Sources, Compilation Updated) Run()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("embed-named-field",
            [CSharpSyntaxTree.ParseText(Source, new CSharpParseOptions(LanguageVersion.Latest))], CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> _);

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, updated);
    }

    [TestMethod]
    public void APromotedAccessorThroughAnEmbedNamedFieldNamesTheMember()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        foreach ((string structName, string accessor) in new[]
                 {
                     ("decodingField", "name => ref @field.name;"),
                     ("pointerField", "name => ref @field.Value.name;")
                 })
        {
            string? key = sources.Keys.FirstOrDefault(hint => hint.EndsWith($".{structName}.g.cs"));
            Assert.IsNotNull(key, $"the TypeGenerator must generate for {structName}; got: {string.Join(", ", sources.Keys)}");

            StringAssert.Contains(sources[key!], accessor, $"{structName}'s promoted accessor must name the member, not the keyword");

            List<string> autoProperties = updated.GetDiagnostics()
                .Where(diagnostic => diagnostic.Id == "CS8145" && diagnostic.Location.SourceTree?.FilePath.EndsWith(key!) is true)
                .Select(diagnostic => diagnostic.ToString())
                .ToList();

            Assert.AreEqual(0, autoProperties.Count, $"{structName}: {string.Join("; ", autoProperties)}");
        }
    }
}
