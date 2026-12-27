// PublishedOwnNameReferenceTests.cs - Gbtc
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
/// A promoted field with the struct's own name, debug/gosym's <c>type Func struct{ *Sym }</c> over a Sym with a field Func. Its
/// reference is <c>ᏑΔFunc</c>, the name converted code writes, and was declared <c>ᏑFunc</c> through 1.26.12.1. The published name
/// is public API of go.debug.gosym, so it stays, hidden, and forwards. An unexported field was never public and has no such name.
/// </summary>
[TestClass]
public class PublishedOwnNameReferenceTests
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
                [GoType] public partial struct Sym
                {
                    public ж<Func> Func;
                    internal long note;
                }

                [GoType] public partial struct Func
                {
                    /*embed*/ public ж<Sym> Sym;
                }

                [GoType] public partial struct Held
                {
                    public long Outer;
                }

                [GoType] public partial struct Outer
                {
                    /*embed*/ public Held Held;
                }

                [GoType] internal partial struct note
                {
                    /*embed*/ public ж<Sym> Sym;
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
        CSharpCompilation compilation = CSharpCompilation.Create("published-own-name-reference",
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
    public void ThePublishedNameForwardsToTheRenamedReference()
    {
        (Dictionary<string, string> sources, _) = Run();

        string func = sources.Single(source => source.Key.EndsWith(".Func.g.cs")).Value;
        string outer = sources.Single(source => source.Key.EndsWith(".Outer.g.cs")).Value;
        string note = sources.Single(source => source.Key.EndsWith(".note.g.cs")).Value;

        StringAssert.Contains(func, " ᏑΔFunc(ref Func instance) => instance.Sym.of(");
        StringAssert.Contains(func, " ᏑFunc(ref Func instance) => ᏑΔFunc(ref instance);");
        StringAssert.Contains(outer, " ᏑΔOuter(ref Outer instance) => ref instance.Held.Outer;");
        StringAssert.Contains(outer, " ᏑOuter(ref Outer instance) => ref ᏑΔOuter(ref instance);");
        StringAssert.Contains(note, " ᏑΔnote(ref note instance)");
        Assert.IsFalse(note.Contains(" Ꮡnote(ref note instance)"), note);

        foreach (string line in (func + outer).Split('\n').Where(line => line.Contains(" ᏑFunc(") || line.Contains(" ᏑOuter(")))
            StringAssert.Contains(line, "EditorBrowsableState.Never");
    }
}
