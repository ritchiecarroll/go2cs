// StructWrapperValueFieldTests.cs - Gbtc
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
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A defined type over a struct forwards the struct's fields under their Go names, and declares its own accessor for
/// the underlying value. When the struct has a field named Value the two were one name twice: gorm's clause package,
/// <c>type Eq struct{ Column, Value interface{} }</c> with <c>type Gt Eq</c>, was CS0102 ("'Gt' already contains a
/// definition for 'Value'"). In Go <c>gt.Value</c> is the field, so the field keeps the name and the accessor takes
/// NamedWrapperValue (<c>Value‿</c>), the name the template already gives it for a wrapper whose own type is named
/// Value. A wrapper over a struct with no Value field keeps the plain accessor.
/// </summary>
[TestClass]
public class StructWrapperValueFieldTests
{
    private const string Source =
        """
        namespace go;

        public static partial class main_package
        {
            [GoType] partial struct Eq
            {
                public object Column;
                public object Value;
            }

            [GoType("Eq")] partial struct Gt;

            [GoType] partial struct Pair
            {
                public nint A;
                public nint B;
            }

            [GoType("Pair")] partial struct Swapped;

            // A consumer: the forwarded field is read and written through the wrapper, under its Go name.
            internal static object Bump(Gt gt)
            {
                gt.Value = 1;
                return gt.Value;
            }
        }
        """;

    private const string TemplateUsings = """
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

    private static IEnumerable<MetadataReference> GolibReferences()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static (Dictionary<string, string> Sources, Diagnostic[] Errors) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("structwrapper",
            [CSharpSyntaxTree.ParseText(Source, options, path: "main.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: "GlobalUsings.g.cs")],
            GolibReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator()).WithUpdatedParseOptions(options);
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    private static string GeneratedFor(Dictionary<string, string> sources, string type)
    {
        string? key = sources.Keys.FirstOrDefault(hint => hint.EndsWith($".{type}.g.cs", StringComparison.Ordinal));
        Assert.IsNotNull(key, $"the TypeGenerator must generate {type}; got: {string.Join(", ", sources.Keys)}");

        return sources[key!];
    }

    [TestMethod]
    public void AForwardedValueFieldKeepsItsNameAndTheAccessorStepsAside()
    {
        (Dictionary<string, string> sources, Diagnostic[] errors) = Run();
        string gt = GeneratedFor(sources, "Gt");

        StringAssert.Contains(gt, "ref object Value => ref m_value.Value;", "the field is forwarded under its Go name:\n" + gt);
        StringAssert.Contains(gt, "public Eq Value‿ => m_value;", "the underlying accessor takes NamedWrapperValue:\n" + gt);
        Assert.AreEqual(0, errors.Length, "the wrapper and its consumer must compile:\n" + string.Join("\n", errors) + "\n" + gt);
    }

    [TestMethod]
    public void AWrapperWithNoValueFieldKeepsThePlainAccessor()
    {
        (Dictionary<string, string> sources, _) = Run();
        string swapped = GeneratedFor(sources, "Swapped");

        StringAssert.Contains(swapped, "public Pair Value => m_value;", "no forwarded Value, so the accessor keeps its name:\n" + swapped);
        Assert.IsFalse(swapped.Contains("Value‿"), "the rename is scoped to a forwarded Value member:\n" + swapped);
    }
}
