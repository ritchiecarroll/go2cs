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
/// refused, unless the struct holds the member itself. docs/KnownIssues.md has the refusal among the older versions; the behavioral guard for the ranked cases is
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

                // `type Direct struct{}` with `func (Direct) Decode() int64`: a method lib's struct declares.
                public partial struct Direct { }

                public static long Decode(this Direct _) => 9;

                // `type Wrap struct{ Direct }`: Wrap promotes Direct's Decode, one level below it.
                public partial struct Wrap { }
            }

            // Wrap's promoted-method class, as lib's own generator writes it: the forwarder says how deep Go reaches
            // Decode, and the box shim beside it does not.
            [GoPromotedHost(typeof(lib_package.Wrap))]
            public static class libᴛWrapᴛpkg
            {
                [GoPromoted(Depth = 1)] public static long Decode(this lib_package.Wrap w) => 9;

                public static long Decode(this ж<lib_package.Wrap> Ꮡw) => 9;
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
        [assembly: GoImplement<global::go.example.main_package.Said, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.Said, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.Forwarded, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.Forwarded, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.Plain, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ShallowGeneric, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ShallowAlias, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.UnrankedGeneric, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.UnrankedAlias, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.TwoForeign, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.ForeignBelow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.EntryShallow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.EntryDeep, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrEntry, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrEntry, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrEntryPlain, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrEntryPlain, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrDeep, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrDeep, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrBesideDirect, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrBesideDirect, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrShallow, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrShallow, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.FarBesideWrap, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrMulti, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrMulti, global::go.example.lib_package.Decoder>(Pointer = true)]
        [assembly: GoImplement<global::go.example.main_package.PtrMultiDeep, global::go.example.lib_package.Decoder>]
        [assembly: GoImplement<global::go.example.main_package.PtrMultiDeep, global::go.example.lib_package.Decoder>(Pointer = true)]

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

            // The same embeds, and the struct has the answer: a method of its own, and the forwarder that the converter
            // writes from Go's selection.
            public partial struct Said
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public M M;
            }

            public static long Decode(this Said s) => 3;

            public partial struct Forwarded
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public M M;
            }

            [global::go.GoPromoted(Depth = 2)] public static long Decode(this Forwarded recv) => recv.Far.Decode();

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

            // A pointer embed whose Decode sits deeper than another embed's: Y declares Decode (depth 1), and the
            // pointer reaches one at depth 2 -- D1's entry (`struct{ Y; *D }`, D over a struct whose embed declares
            // Decode), the same over a generic base (Gn), and a plain struct M promoting X's. Beside lib.Direct, which
            // declares it. PtrShallow is the control: the pointer embed is the shallow one.
            public partial struct Y { }

            public static long Decode(this Y _) => 2;

            public partial struct DGn { }

            [GoPromoted(Depth = 1)] public static long Decode(this DGn _) => 1;

            public partial struct PtrEntry
            {
                /*embed*/ public Y Y;
                /*embed*/ public ж<DGn> DGn;
            }

            public partial struct PtrEntryPlain
            {
                /*embed*/ public Y Y;
                /*embed*/ public ж<D1> D1;
            }

            public partial struct PtrDeep
            {
                /*embed*/ public Y Y;
                /*embed*/ public ж<L> L;
            }

            public partial struct PtrBesideDirect
            {
                /*embed*/ public global::go.example.lib_package.Direct Direct;
                /*embed*/ public ж<L> L;
            }

            public partial struct PtrShallow
            {
                /*embed*/ public ж<Y> Y;
                /*embed*/ public M M;
            }

            // Two pointer embeds: each member gets the hop of the pointer whose type holds it. PtrMulti's D1 holds
            // Decode two levels down, below Y's. PtrMultiDeep's D2 holds it three down, and Y2 two (Y2's own Decode is
            // promoted, so the hop paths never see it): Go selects Y2's.
            public partial struct Z { }

            public static long Other(this Z _) => 3;

            public partial struct Y2
            {
                /*embed*/ public Y Y;
            }

            // lib.Wrap's Decode sits two levels below Wrap's embedder: three below FarBesideWrap, too deep to rank
            // against Far's hidden depth. Its box shim, read as a method Wrap declares, ranked it the shallower one.
            public partial struct L2w
            {
                /*embed*/ public global::go.example.lib_package.Wrap Wrap;
            }

            public partial struct FarBesideWrap
            {
                /*embed*/ public global::go.example.lib_package.Far Far;
                /*embed*/ public L2w L2w;
            }

            public partial struct PtrMulti
            {
                /*embed*/ public Y Y;
                /*embed*/ public ж<D1> D1;
                /*embed*/ public ж<Z> Z;
            }

            public partial struct PtrMultiDeep
            {
                /*embed*/ public ж<D2> D2;
                /*embed*/ public ж<Y2> Y2;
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
    [DataRow("Said")]
    [DataRow("Forwarded")]
    public void AStructThatHoldsTheMemberItselfIsNotRefused(string structName)
    {
        // Issue 148: the walk ranked the embeds and refused, though the struct declares the method, as the refusal's own
        // text advises, or has the forwarder the converter wrote for the one Go selects.
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, structName).Count, $"{structName} is not refused");

        string pointer = PointerAdapter(sources, structName);
        string value = ValueAdapter(sources, structName);

        foreach (string embed in new[] { "Far", "M" })
            Assert.IsFalse(pointer.Contains($"m_box.Value.{embed}.") || value.Contains($"this.{embed}."), $"{structName}: the member is the struct's own, not {embed}'s\n{pointer}\n{value}");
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
    [DataRow("FarBesideWrap", "'L2w.Wrap'")]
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

    private static string ValueAdapter(Dictionary<string, string> sources, string structName)
    {
        List<string> adapters = sources
            .Where(entry => entry.Key.StartsWith($"go.example.main_package.{structName}-") && !entry.Key.EndsWith("-ptr.g.cs"))
            .Select(entry => entry.Value)
            .ToList();

        Assert.AreEqual(1, adapters.Count, $"one value adapter over {structName}, saw {adapters.Count} of: {string.Join(" | ", sources.Keys)}");
        return adapters[0];
    }

    // Go selects Decode through the embed holding its shallowest occurrence. Through a pointer embed holding it deeper,
    // both adapters forwarded to the pointer's (silent): neither may name the pointer embed's member now.
    [TestMethod]
    [DataRow("PtrEntry", "DGn")]
    [DataRow("PtrEntryPlain", "D1")]
    [DataRow("PtrDeep", "L")]
    [DataRow("PtrBesideDirect", "L")]
    [DataRow("PtrMulti", "D1")]
    [DataRow("PtrMultiDeep", "D2")]
    public void APointerEmbedHoldingTheMemberDeeperDoesNotTakeIt(string structName, string pointerEmbed)
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, structName).Count);

        string value = ValueAdapter(sources, structName);
        string pointer = PointerAdapter(sources, structName);

        Assert.IsFalse(value.Contains($"this.{pointerEmbed}.Value.Decode()"), $"the value adapter must not forward to {pointerEmbed}:\n{value}");
        Assert.IsFalse(pointer.Contains($"m_box.Value.{pointerEmbed}.Value.Decode()"), $"the pointer adapter must not forward to {pointerEmbed}:\n{pointer}");
    }

    // The control: the pointer embed holds the shallowest Decode, and both adapters keep forwarding through it.
    [TestMethod]
    public void APointerEmbedHoldingTheShallowestMemberTakesIt()
    {
        (Dictionary<string, string> sources, _) = Run();

        StringAssert.Contains(ValueAdapter(sources, "PtrShallow"), "this.Y.Value.Decode()");
        StringAssert.Contains(PointerAdapter(sources, "PtrShallow"), "m_box.Value.Y.Value.Decode()");
    }

    [TestMethod]
    public void AForeignMemberWithNoLocalRivalIsForwarded()
    {
        (Dictionary<string, string> sources, ImmutableArray<Diagnostic> diagnostics) = Run();

        Assert.AreEqual(0, Refusals(diagnostics, "Plain").Count, "Plain is not refused");
        StringAssert.Contains(PointerAdapter(sources, "Plain"), "m_box.Value.Far.Decode()", "Plain forwards to Far's member");
    }
}
