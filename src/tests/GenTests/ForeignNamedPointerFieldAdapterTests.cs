// ForeignNamedPointerFieldAdapterTests.cs - Gbtc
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
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A NAMED pointer field spelled like its type (<c>Writer *inner.Writer</c>) is emitted as <c>ж&lt;Writer&gt; Writer</c>,
/// exactly the spelling of a pointer embed (<c>*inner.Writer</c>), but promotes nothing. GetPointerEmbeds read the
/// spelling alone, so the ImplementGenerator's FOREIGN pointer arm took the named field for the only pointer embed
/// declaring Write and forwarded a FOREIGN struct's Write to it, though Go promotes Write from the struct's interface
/// embed: a silent wrong write (Go <c>inner 3 named 0</c>, C# <c>inner 0 named 3</c>). A field member is now a pointer
/// embed only when it is a Go embed (MemberMarkers.IsGoEmbedded: the <c>/*embed*/</c> mark in source, or the
/// <c>[GoMemberRecord(..., Embedded)]</c> record read from metadata), the gate H's fold put on the value-embed reader.
/// Behavioral ForeignNamedPointerFieldIface is the end-to-end guard.
/// </summary>
[TestClass]
public class ForeignNamedPointerFieldAdapterTests
{
    private const string ProductionSource =
        """
        namespace go
        {
            public class ж<T>
            {
                public static readonly ж<T> NilBox = new(default!);
                public ж(T value) { Value = value; }
                public T Value;
            }

            public interface IжAdapter { object? Box { get; } }

            public interface IValueAdapter { object? Value { get; } }

            public static class AdapterRegistry
            {
                public static void Register(System.Type boxType, System.Type interfaceType, System.Func<object, object> factory) { }
            }

            public sealed class GoDeferredRegistrations
            {
                public static readonly GoDeferredRegistrations Adapters = new();
                public void Defer(System.Action register) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            public class GoPromotedAttribute : System.Attribute { }

            public class GoPromotedHostAttribute : System.Attribute
            {
                public GoPromotedHostAttribute(System.Type @struct) { }
            }

            public class GoMethodHostAttribute(System.Type receiver) : System.Attribute
            {
                public System.Type Receiver { get; } = receiver;
            }

            // What MemberRecordGenerator writes on a struct for each `/*embed*/` field, read back from METADATA.
            public enum GoMemberFact : byte { Embedded = 1 }

            [System.AttributeUsage(System.AttributeTargets.Struct, AllowMultiple = true)]
            public sealed class GoMemberRecordAttribute : System.Attribute
            {
                public GoMemberRecordAttribute(string member, GoMemberFact fact) { }
            }
        }

        namespace go.example
        {
            public static partial class inner_package
            {
                public partial struct Writer { public long N; }

                public interface WI { long Write(long p); }
            }

            // inner.Writer's pointer-receiver Write, in its method holder: a direct-ж primary.
            [global::go.GoMethodHost(typeof(inner_package.Writer))]
            public static partial class innerᴛWriter
            {
                public static long Write(this global::go.ж<inner_package.Writer> w, long p) => p;
            }

            public static partial class plib_package
            {
                // `type Named struct { Writer *inner.Writer; inner.WI }`: Writer is a NAMED field (no embed record);
                // Write is promoted from the interface embed WI. Its own package's ImplementGenerator gives the struct
                // the promoted interface member as a public instance method (GoImplement<Named, WI>(Promoted = true)).
                [GoMemberRecord("WI", GoMemberFact.Embedded)]
                public partial struct Named : inner_package.WI
                {
                    public global::go.ж<inner_package.Writer> Writer;
                    public inner_package.WI WI;

                    public long Write(long p) => WI.Write(p);
                }

                // The control: `type Embedded struct { *inner.Writer }`, the same member under its embed record.
                [GoMemberRecord("Writer", GoMemberFact.Embedded)]
                public partial struct Embedded
                {
                    public global::go.ж<inner_package.Writer> Writer;
                }
            }
        }
        """;

    private const string ConsumerSource =
        """
        using go;

        [assembly: GoImplement<global::go.example.plib_package.Named, global::go.example.main_package.Writer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.plib_package.Embedded, global::go.example.main_package.Writer>(Pointer = true)]

        namespace go.example;

        public static partial class main_package
        {
            public interface Writer { long Write(long p); }
        }
        """;

    // The same two shapes declared in source: the `/*embed*/` mark on the field's own line is what the converter writes.
    private const string LocalSource =
        """
        namespace go.example
        {
            public static partial class local_package
            {
                public partial struct Writer { public long N; }

                public partial struct Named
                {
                    public global::go.ж<Writer> Writer;
                }

                public partial struct Embedded
                {
                    /*embed*/ public global::go.ж<Writer> Writer;
                }
            }
        }

        namespace go
        {
            public class ж<T> { public T Value = default!; }
        }
        """;

    private static readonly string[] s_bindFailures = ["CS1929", "CS1501", "CS0117", "CS1061"];

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static CSharpCompilation Production() =>
        CSharpCompilation.Create("named-pointer-field-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, new CSharpParseOptions(LanguageVersion.Latest))], CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

    private static (Dictionary<string, string> Sources, Compilation Updated) Run()
    {
        using MemoryStream image = new();
        EmitResult emitted = Production().Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create("named-pointer-field-consumer",
            [CSharpSyntaxTree.ParseText(ConsumerSource, new CSharpParseOptions(LanguageVersion.Latest))],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        foreach (GeneratorRunResult each in driver.GetRunResult().Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, updated);
    }

    private static (string HintName, string Source) PointerAdapter(Dictionary<string, string> sources, string structName)
    {
        List<KeyValuePair<string, string>> adapters = sources
            .Where(entry => entry.Key.EndsWith("-ptr.g.cs") && entry.Value.Contains($"plib_package.{structName}>"))
            .ToList();

        Assert.AreEqual(1, adapters.Count, $"one pointer adapter over {structName}, saw {adapters.Count} of: {string.Join(" | ", sources.Keys)}");
        return (adapters[0].Key, adapters[0].Value);
    }

    private static List<string> BindFailures(Compilation updated, string hintName) =>
        updated.GetDiagnostics()
            .Where(diagnostic => s_bindFailures.Contains(diagnostic.Id) && diagnostic.Location.SourceTree?.FilePath.EndsWith(hintName) is true)
            .Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}")
            .ToList();

    [TestMethod]
    public void AForeignNamedPointerFieldIsNotAPointerEmbed()
    {
        CSharpCompilation production = Production();

        INamedTypeSymbol Struct(string name) => production.GetTypeByMetadataName($"go.example.plib_package+{name}")!;

        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetPointerEmbeds(Struct("Named")).Count, "an unrecorded field named like its pointer type is not an embed");
        Assert.AreEqual("Writer", string.Join(",", StructDeclarationSyntaxExtensions.GetPointerEmbeds(Struct("Embedded")).Select(embed => embed.Name)), "the recorded member is the embed");
    }

    [TestMethod]
    public void ALocalNamedPointerFieldIsNotAPointerEmbed()
    {
        CSharpCompilation local = CSharpCompilation.Create("named-pointer-field-local",
            [CSharpSyntaxTree.ParseText(LocalSource, new CSharpParseOptions(LanguageVersion.Latest))], CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        INamedTypeSymbol Struct(string name) => local.GetTypeByMetadataName($"go.example.local_package+{name}")!;

        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetPointerEmbeds(Struct("Named")).Count, "an unmarked field named like its pointer type is not an embed");
        Assert.AreEqual("Writer", string.Join(",", StructDeclarationSyntaxExtensions.GetPointerEmbeds(Struct("Embedded")).Select(embed => embed.Name)), "the /*embed*/ member is the embed");
    }

    // Write is promoted from Named's interface embed WI, never the named field: the adapter binds the struct's promoted
    // member (which calls WI), where the ungated reader forwarded to `m_box.Value.Writer`. The control forwards
    // through its pointer embed.
    [TestMethod]
    public void TheForeignPointerArmDoesNotForwardToANamedField()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        (string namedHint, string named) = PointerAdapter(sources, "Named");

        Assert.IsFalse(named.Contains("m_box.Value.Writer"), $"Named: the named field Writer is not an embed\n{named}");
        StringAssert.Contains(named, "m_box.Value.Write(p)", "Named: Write binds the struct's promoted member, which calls WI");

        List<string> namedFailures = BindFailures(updated, namedHint);
        Assert.AreEqual(0, namedFailures.Count, $"Named: {string.Join("; ", namedFailures)}\n{named}");

        (string embeddedHint, string embedded) = PointerAdapter(sources, "Embedded");

        StringAssert.Contains(embedded, "m_box.Value.Writer", "Embedded: Write is forwarded through the pointer embed");

        List<string> embeddedFailures = BindFailures(updated, embeddedHint);
        Assert.AreEqual(0, embeddedFailures.Count, $"Embedded: {string.Join("; ", embeddedFailures)}\n{embedded}");
    }
}
