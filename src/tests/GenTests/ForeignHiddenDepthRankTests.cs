// ForeignHiddenDepthRankTests.cs - Gbtc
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
/// A struct that embeds another package's struct whose method Go promotes through fields that package does not export,
/// beside an embed of its own package that reaches a method of the same name. The foreign struct's member sits at least
/// one depth below the struct, at a depth this assembly cannot read. ImplementGenerator's foreign walk ranks a local
/// method one level below the foreign struct as the shallower one (Go accepts no tie), and refuses with GO2CS0003 a
/// local method further down, rather than guess: forwarding to the foreign member built and printed the wrong value
/// when the hidden member was the deeper one. The walk reads an embed by its resolved type, so a generic embed and an
/// alias embed rank and refuse the same way; and two foreign members, neither of whose hidden depth can be read, are
/// refused. docs/KnownIssues.md discloses the refusal; the behavioral guard for the ranked cases is
/// PromotedThroughExportedForeignEmbed's Shallow, A3, A6 and A9 arms.
/// </summary>
[TestClass]
public class ForeignHiddenDepthRankTests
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

            public class GoPromotedAttribute : System.Attribute
            {
                public int Depth { get; init; }
            }

            public class GoPromotedHostAttribute : System.Attribute
            {
                public GoPromotedHostAttribute(System.Type @struct) { }
            }

            public class GoMethodHostAttribute(System.Type receiver) : System.Attribute
            {
                public System.Type Receiver { get; } = receiver;
            }
        }

        namespace go.example
        {
            public static partial class lib_package
            {
                public interface Decoder { long Decode(); }

                // `type Far struct{ a }` over unexported fields down to an interface holding Decode: lib's own
                // ImplementGenerator gives Far the promoted member as a public instance method.
                public partial struct Far
                {
                    public long Decode() => 5;
                }

                // A second struct of lib over hidden fields that hold Decode.
                public partial struct Far2
                {
                    public long Decode() => 7;
                }
            }
        }
        """;

    // X declares Decode; Shallow reaches it one level below Far (depth 2), Unranked two levels below (depth 3). The
    // Generic and Alias pairs reach it through `Gn[int]` and `XA = X` the same way: one level below Far, and further
    // down. TwoForeign embeds Far and Far2; ForeignBelow reaches Far2 one level below Far.
    private const string ConsumerSource =
        """
        global using XA = go.example.main_package.X;
        using go;

        [assembly: GoImplement<global::go.example.main_package.Shallow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.Unranked, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.Plain, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ShallowGeneric, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ShallowAlias, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.UnrankedGeneric, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.UnrankedAlias, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.TwoForeign, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ForeignBelow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.EntryShallow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.EntryDeep, global::go.example.lib_package.Decoder>(Pointer = true)]

        namespace go.example;

        public static partial class main_package
        {
            public partial struct X { }

            public static long Decode(this X _) => 1;

            public partial struct L
            {
                /*embed*/ public X X;
            }

            public partial struct M
            {
                /*embed*/ public L L;
            }

            public partial struct Shallow
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public L L;
            }

            public partial struct Unranked
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public M M;
            }

            public partial struct Plain
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
            }

            public partial struct Gn<T>
            {
                /*embed*/ public X X;
            }

            public partial struct L6
            {
                /*embed*/ public XA XA;
            }

            public partial struct MGeneric
            {
                /*embed*/ public Gn<nint> Gn;
            }

            public partial struct MAlias
            {
                /*embed*/ public L6 L6;
            }

            public partial struct ShallowGeneric
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public Gn<nint> Gn;
            }

            public partial struct ShallowAlias
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public L6 L6;
            }

            public partial struct UnrankedGeneric
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public MGeneric MGeneric;
            }

            public partial struct UnrankedAlias
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public MAlias MAlias;
            }

            public partial struct TwoForeign
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public global::go.example.lib_package.Far2 Far2;
            }

            public partial struct L2
            {
                /*embed*/ public global::go.example.lib_package.Far2 Far2;
            }

            public partial struct ForeignBelow
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public L2 L2;
            }

            // Defined types over a struct, as the converter writes them (`type D1 L`, `type D2 M`): the fields are
            // go2cs-gen's, and Decode is each one's Go method set entry, marked with the depth Go reaches it below the type.
            public partial struct D1 { }

            [GoPromoted(Depth = 1)] public static long Decode(this D1 _) => 1;

            public partial struct D2 { }

            [GoPromoted(Depth = 2)] public static long Decode(this D2 _) => 1;

            public partial struct EntryShallow
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public D1 D1;
            }

            public partial struct EntryDeep
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public D2 D2;
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (Dictionary<string, string> Sources, ImmutableArray<Diagnostic> Diagnostics) Run()
    {
        using MemoryStream image = new();
        EmitResult emitted = CSharpCompilation.Create("hidden-depth-production",
                [CSharpSyntaxTree.ParseText(ProductionSource, new CSharpParseOptions(LanguageVersion.Latest))], CoreReferences(),
                new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary))
            .Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create("hidden-depth-consumer",
            [CSharpSyntaxTree.ParseText(ConsumerSource, new CSharpParseOptions(LanguageVersion.Latest))],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation _, out ImmutableArray<Diagnostic> diagnostics);

        foreach (GeneratorRunResult each in driver.GetRunResult().Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, diagnostics);
    }

    private static string PointerAdapter(Dictionary<string, string> sources, string structName)
    {
        List<string> adapters = sources
            .Where(entry => entry.Key.EndsWith("-ptr.g.cs") && entry.Key.StartsWith($"go.example.main_package.{structName}-"))
            .Select(entry => entry.Value)
            .ToList();

        Assert.AreEqual(1, adapters.Count, $"one pointer adapter over {structName}, saw {adapters.Count} of: {string.Join(" | ", sources.Keys)}");
        return adapters[0];
    }

    private static List<Diagnostic> Refusals(ImmutableArray<Diagnostic> diagnostics, string structName) =>
        diagnostics.Where(diagnostic => diagnostic.Id == "GO2CS0003" && diagnostic.GetMessage().Contains($"to '{structName}'")).ToList();

    [TestMethod]
    public void ALocalMethodTwoLevelsBelowAHiddenForeignMemberIsRefused()
    {
        (_, ImmutableArray<Diagnostic> diagnostics) = Run();

        List<Diagnostic> refusals = Refusals(diagnostics, "Unranked");

        Assert.AreEqual(1, refusals.Count, $"one GO2CS0003 for Unranked's Decode; saw: {string.Join(" | ", diagnostics.Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}"))}");
        Assert.AreEqual(DiagnosticSeverity.Error, refusals[0].Severity, "the refusal keeps the build red");
        StringAssert.Contains(refusals[0].GetMessage(), "'Decode'", "the refusal names the member");
        StringAssert.Contains(refusals[0].GetMessage(), "through 'Far'", "the refusal names the foreign embed");
        StringAssert.Contains(refusals[0].GetMessage(), "through 'M.L.X'", "the refusal names the local embed it could not rank");
    }

    [TestMethod]
    public void ALocalMethodOneLevelBelowTheForeignStructIsTheShallowerOne()
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, "Shallow").Count, "Shallow is ranked, not refused");

        string shallow = PointerAdapter(sources, "Shallow");
        Assert.IsFalse(shallow.Contains("m_box.Value.Far.Decode()"), $"Shallow: Go calls X's Decode, not Far's\n{shallow}");
    }

    // The walk gives the member up, so the adapter calls the struct's own Decode, the member the converter writes along
    // Go's selection (`Gn.X`, `L6.XA`); the behavioral row PromotedThroughExportedForeignEmbed checks its value.
    [TestMethod]
    [DataRow("ShallowGeneric", "=> m_box.Decode();")]
    [DataRow("ShallowAlias", "=> m_box.Decode();")]
    public void AGenericOrAliasEmbedOneLevelBelowTheForeignStructIsTheShallowerOne(string structName, string call)
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, structName).Count, $"{structName} is ranked, not refused");

        string adapter = PointerAdapter(sources, structName);
        Assert.IsFalse(adapter.Contains("m_box.Value.Far.Decode()"), $"{structName}: Go calls X's Decode, not Far's\n{adapter}");
        StringAssert.Contains(adapter, call, $"{structName}: the adapter hands Decode to the struct's own member\n{adapter}");
    }

    // A defined type's Go method set entry ranks at the depth its [GoPromoted] mark gives, not as a method the type
    // declares: one level below the foreign struct (D1's, at Go depth 2) it is the shallower one, and the walk gives the
    // member up to the struct's own Decode, which go2cs-gen ranks the same way.
    [TestMethod]
    public void AnEntryOneLevelBelowTheForeignStructIsTheShallowerOne()
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, "EntryShallow").Count, "EntryShallow is ranked, not refused");

        string adapter = PointerAdapter(sources, "EntryShallow");
        Assert.IsFalse(adapter.Contains("m_box.Value.Far.Decode()"), $"EntryShallow: Go calls D1's Decode, not Far's\n{adapter}");
        StringAssert.Contains(adapter, "=> m_box.Decode();", $"EntryShallow: the adapter hands Decode to the struct's own member\n{adapter}");
    }

    // The refusal names both embeds it could not rank, as the walk spells them. EntryDeep's entry is two levels below
    // the foreign struct (Depth 2): read as a method D2 declares, it was ranked the shallower one and given up, so the
    // adapter called it where Go may call Far's.
    [TestMethod]
    [DataRow("EntryDeep", "'D2'")]
    [DataRow("UnrankedGeneric", "'MGeneric.Gn.X'")]
    [DataRow("UnrankedAlias", "'MAlias.L6.XA'")]
    [DataRow("TwoForeign", "'Far2'")]
    [DataRow("ForeignBelow", "'L2.Far2'")]
    public void AMemberTheWalkCannotRankIsRefused(string structName, string rival)
    {
        (_, ImmutableArray<Diagnostic> diagnostics) = Run();

        List<Diagnostic> refusals = Refusals(diagnostics, structName);

        Assert.AreEqual(1, refusals.Count, $"one GO2CS0003 for {structName}'s Decode; saw: {string.Join(" | ", diagnostics.Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}"))}");
        Assert.AreEqual(DiagnosticSeverity.Error, refusals[0].Severity, "the refusal keeps the build red");
        StringAssert.Contains(refusals[0].GetMessage(), "'Decode'", "the refusal names the member");
        StringAssert.Contains(refusals[0].GetMessage(), "through 'Far'", "the refusal names the foreign embed");
        StringAssert.Contains(refusals[0].GetMessage(), $"through {rival}", "the refusal names the embed it could not rank against");
    }

    [TestMethod]
    public void AForeignMemberWithNoLocalRivalIsForwarded()
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, "Plain").Count, "Plain is not refused");
        StringAssert.Contains(PointerAdapter(sources, "Plain"), "m_box.Value.Far.Decode()", "Plain forwards to Far's member");
    }
}
