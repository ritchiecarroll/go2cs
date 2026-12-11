// ForeignSameNameValueEmbedAdapterTests.cs - Gbtc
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
/// A FOREIGN struct named like the struct it embeds by value: klog's <c>internal/buffer.Buffer</c> embeds
/// <c>bytes.Buffer</c>, and a struct cannot carry a member named like itself, so the converter spells the embedded
/// member <c>ΔBuffer</c>. The ImplementGenerator reads a foreign struct's value embeds from METADATA by the embed
/// convention (member named like its type), which missed the marked spelling; klog's <c>*buffer.Buffer</c> as
/// <c>io.Writer</c> then fell to <c>m_box.Value.Write(p)</c>, which bound klog's own logBridge.Write (CS1929, atlas
/// batch 6, 2026-12-10). The pointer-embed reader already admitted the marker. Behavioral
/// ForeignSameNameValueEmbedIface is the end-to-end guard.
/// </summary>
[TestClass]
public class ForeignSameNameValueEmbedAdapterTests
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

            public static partial class bytes_package
            {
                public partial struct Buffer { public long N; }
            }

            // bytes.Buffer's pointer-receiver Write, in its method holder.
            [GoMethodHost(typeof(bytes_package.Buffer))]
            public static partial class bytesᴛBuffer
            {
                public static long Write(this ref bytes_package.Buffer b, long p) => p;
            }
        }

        // klog's internal/buffer: a NESTED namespace, so its own extensions are out of the consumer's scope.
        namespace go.example.@internal
        {
            public static partial class buffer_package
            {
                // `type Buffer struct { bytes.Buffer; Tmp [64]byte }`: the embed is spelled ΔBuffer.
                [GoMemberRecord("ΔBuffer", GoMemberFact.Embedded)]
                public partial struct Buffer
                {
                    public global::go.bytes_package.Buffer ΔBuffer;
                    public long Tmp;
                }

                // The control: the same embed under a struct name that does not collide.
                [GoMemberRecord("Buffer", GoMemberFact.Embedded)]
                public partial struct Buf
                {
                    public global::go.bytes_package.Buffer Buffer;
                }

                // A struct with a FIELD named like the marked spelling over another type: not an embed.
                public partial struct Other
                {
                    public global::go.bytes_package.Buffer ΔBuffer;
                }
            }

            // P3's nf2: `type Buffer struct { Buffer bytes.Buffer; inner.Inner }`. The NAMED field is spelled ΔBuffer like
            // klog's embed but carries no embed record; Write is promoted from Inner only (Go: `inner 3 named 0`).
            // Outer is the same shape without the collision, a named field spelled like its type. Inner lives in a
            // THIRD package, so the promotion is cross-package and the adapter reaches it through the value embeds.
            public static partial class inner_package
            {
                public partial struct Inner { public long N; }
            }

            [global::go.GoMethodHost(typeof(inner_package.Inner))]
            public static partial class innerᴛInner
            {
                public static long Write(this ref inner_package.Inner i, long p) => p;
            }

            public static partial class nf2_package
            {
                [GoMemberRecord("Inner", GoMemberFact.Embedded)]
                public partial struct Buffer
                {
                    public global::go.bytes_package.Buffer ΔBuffer;
                    public inner_package.Inner Inner;
                }

                [GoMemberRecord("Inner", GoMemberFact.Embedded)]
                public partial struct Outer
                {
                    public global::go.bytes_package.Buffer Buffer;
                    public inner_package.Inner Inner;
                }
            }
        }
        """;

    // klog itself: package klog, whose own logBridge declares a Write the fallback bound to.
    private const string ConsumerSource =
        """
        using go;

        [assembly: GoImplement<global::go.example.@internal.buffer_package.Buffer, global::go.example.klog_package.Writer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.@internal.buffer_package.Buf, global::go.example.klog_package.Writer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.@internal.nf2_package.Buffer, global::go.example.klog_package.Writer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.@internal.nf2_package.Outer, global::go.example.klog_package.Writer>(Pointer = true)]

        namespace go.example;

        public static partial class klog_package
        {
            public interface Writer { long Write(long p); }

            public partial struct logBridge { }
        }

        public static class klogᴛlogBridge
        {
            public static long Write(this klog_package.logBridge lb, long p) => p;
        }
        """;

    private static readonly string[] s_bindFailures = ["CS1929", "CS1501", "CS0117", "CS1061"];

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (Dictionary<string, string> Sources, Compilation Updated) Run()
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create("same-name-embed-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create("same-name-embed-consumer",
            [CSharpSyntaxTree.ParseText(ConsumerSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        foreach (GeneratorRunResult each in driver.GetRunResult().Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, updated);
    }

    private static (string HintName, string Source) PointerAdapter(Dictionary<string, string> sources, string structName, string package = "buffer")
    {
        List<KeyValuePair<string, string>> adapters = sources
            // Two structs named Buffer: the second adapter's hint name takes a `.1` suffix.
            .Where(entry => System.Text.RegularExpressions.Regex.IsMatch(entry.Key, @"-ptr(\.\d+)?\.g\.cs$") && entry.Value.Contains($"{package}_package.{structName}>"))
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
    public void AForeignStructNamedLikeItsValueEmbedForwardsThroughTheMarkedMember()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        foreach ((string structName, string call) in new[]
                 {
                     ("Buffer", "global::go.bytesᴛBuffer.Write(ref m_box.Value.ΔBuffer, p)"),
                     ("Buf", "global::go.bytesᴛBuffer.Write(ref m_box.Value.Buffer, p)")
                 })
        {
            (string hintName, string adapter) = PointerAdapter(sources, structName);

            StringAssert.Contains(adapter, call, $"{structName}: Write is forwarded through the embed");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{structName}: {string.Join("; ", failures)}\n{adapter}");
        }
    }

    // A NAMED field spelled like an embed (ΔBuffer in a struct named Buffer, or Buffer of type bytes.Buffer) promotes
    // nothing: Write comes from the marked embed Inner, never the named field. Forwarding it to the named field is a
    // silent wrong write (P3, KLOG-CBOR CHANGES; the Outer shape predates the seat).
    [TestMethod]
    public void ANamedFieldSpelledLikeAnEmbedIsNotForwardedTo()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        foreach (string structName in new[] { "Buffer", "Outer" })
        {
            (string hintName, string adapter) = PointerAdapter(sources, structName, "nf2");

            StringAssert.Contains(adapter, "Write(ref m_box.Value.Inner, p)", $"{structName}: Write is Inner's");
            Assert.IsFalse(adapter.Contains("m_box.Value.ΔBuffer") || adapter.Contains("m_box.Value.Buffer"), $"{structName}: the named field is not an embed\n{adapter}");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{structName}: {string.Join("; ", failures)}\n{adapter}");
        }
    }

    // Only a struct named like the embedded type has its embed renamed: a ΔBuffer field on another struct is a field.
    [TestMethod]
    public void TheMarkedSpellingIsAnEmbedOnlyOnTheStructItCollidesWith()
    {
        CSharpCompilation production = CSharpCompilation.Create("same-name-embed-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, new CSharpParseOptions(LanguageVersion.Latest))], CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        INamedTypeSymbol Struct(string name) => production.GetTypeByMetadataName($"go.example.internal.buffer_package+{name}")!;

        Assert.AreEqual("ΔBuffer", StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(Struct("Buffer")).Single().Name);
        Assert.AreEqual("Buffer", StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(Struct("Buf")).Single().Name);
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(Struct("Other")).Count, "a marked field on a struct of another name is not an embed");

        INamedTypeSymbol Nf2(string name) => production.GetTypeByMetadataName($"go.example.internal.nf2_package+{name}")!;

        Assert.AreEqual("Inner", string.Join(",", StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(Nf2("Buffer")).Select(embed => embed.Name)), "an unrecorded ΔBuffer field is not an embed");
        Assert.AreEqual("Inner", string.Join(",", StructDeclarationSyntaxExtensions.GetForeignValueEmbeds(Nf2("Outer")).Select(embed => embed.Name)), "an unrecorded field named like its type is not an embed");
    }
}
