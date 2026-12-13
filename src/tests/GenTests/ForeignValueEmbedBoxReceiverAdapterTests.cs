// ForeignValueEmbedBoxReceiverAdapterTests.cs - Gbtc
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
/// A FOREIGN struct that promotes, through a VALUE embed from a third package, a method whose converted receiver is a
/// heap BOX: apimachinery's <c>metav1.TypeMeta.GetObjectKind</c> returns its receiver, so it converts as
/// <c>GetObjectKind⁔(/*this*/ ж&lt;TypeMeta&gt;)</c>, and every k8s API type embeds TypeMeta. The pointer adapter
/// for <c>*Pod</c> as <c>runtime.Object</c>, built outside Pod's package, read neither Pod's package class nor the
/// value-embed arm's value/ref set for it, so it fell to <c>m_box.Value.GetObjectKind()</c> (CS1929, F1b, atlas
/// census 2026-12-10: 163 client-go sites). Pod's own cross-package class already carries the forwarder that takes the
/// box; the adapter binds it. A ref-receiver member of the same embed and a value-receiver member of another embed keep
/// their routes. Behavioral ForeignValueEmbedBoxReceiver is the end-to-end guard.
/// </summary>
[TestClass]
public class ForeignValueEmbedBoxReceiverAdapterTests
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

            // What MemberRecordGenerator writes on a struct for each `/*embed*/` field, read back from METADATA: a
            // foreign FIELD is an embed only when so marked (GetForeignValueEmbeds).
            public enum GoMemberFact : byte { Embedded = 1 }

            [System.AttributeUsage(System.AttributeTargets.Struct, AllowMultiple = true)]
            public sealed class GoMemberRecordAttribute : System.Attribute
            {
                public GoMemberRecordAttribute(string member, GoMemberFact fact) { }
            }
        }

        // apimachinery's meta/v1, in a nested namespace.
        namespace go.example.meta
        {
            public static partial class meta_package
            {
                public interface ObjectKind { long Kind(); }

                public partial struct TypeMeta { public long K; }

                public partial struct Label { public long Text; }
            }

            [go.GoMethodHost(typeof(meta_package.TypeMeta))]
            public static partial class metaᴛTypeMeta
            {
                // `func (o *TypeMeta) GetObjectKind() ObjectKind { return o }`: the receiver escapes, so a box.
                public static meta_package.ObjectKind GetObjectKind(this go.ж<meta_package.TypeMeta> Ꮡo) => null!;

                // `func (o *TypeMeta) Kind() string`: a pointer receiver that does not escape, by ref.
                public static long Kind(this ref meta_package.TypeMeta o) => o.K;
            }

            [go.GoMethodHost(typeof(meta_package.Label))]
            public static partial class metaᴛLabel
            {
                // `func (l Label) Describe() string`: a value receiver.
                public static long Describe(this meta_package.Label l) => l.Text;
            }

            // P5's "P2" shape, the pointer arm's decline: X and E each declare a box-receiver M.
            public static partial class meta_package
            {
                public partial struct X { public long V; }

                public partial struct E { public long V; }
            }

            [go.GoMethodHost(typeof(meta_package.X))]
            public static partial class metaᴛX
            {
                public static long M(this go.ж<meta_package.X> Ꮡx) => 1;
            }

            [go.GoMethodHost(typeof(meta_package.E))]
            public static partial class metaᴛE
            {
                public static long M(this go.ж<meta_package.E> Ꮡe) => 2;
            }
        }

        // k8s.io/api/core/v1: Pod embeds TypeMeta by value; its cross-package class holds the promoted forwarders. The
        // xpkg classes below are HAND-WRITTEN: this fixture proves the adapter binds them; that StructTypeTemplate mints
        // them (name, ж<S> first parameter, public) is ForeignValueEmbedBoxReceiverMintTests.
        namespace go.example.api
        {
            public static partial class api_package
            {
                [go.GoMemberRecord("TypeMeta", go.GoMemberFact.Embedded)]
                public partial struct Pod
                {
                    public global::go.example.meta.meta_package.TypeMeta TypeMeta;
                    public long Name;
                }

                [go.GoMemberRecord("Label", go.GoMemberFact.Embedded)]
                public partial struct Tagged
                {
                    public global::go.example.meta.meta_package.Label Label;
                }

                // `type Pair struct { X *meta.X; *meta.E }`: a NAMED pointer field and a real pointer embed, both declaring
                // M. Go promotes only the embed's M (a named field promotes nothing); before GPE, by spelling the pointer arm saw two
                // candidates and declined (with GPE it binds the embed; see the test).
                [go.GoMemberRecord("E", go.GoMemberFact.Embedded)]
                public partial struct Pair
                {
                    public go.ж<global::go.example.meta.meta_package.X> X;
                    public go.ж<global::go.example.meta.meta_package.E> E;
                }
            }

            public static class apiᴛPodᴛxpkg
            {
                public static global::go.example.meta.meta_package.ObjectKind GetObjectKind(this go.ж<api_package.Pod> Ꮡtarget) => null!;
                public static long Kind(this ref api_package.Pod target) => target.TypeMeta.K;
                public static long Kind(this go.ж<api_package.Pod> Ꮡtarget) => Ꮡtarget.Value.TypeMeta.K;
            }

            public static class apiᴛTaggedᴛxpkg
            {
                public static long Describe(this api_package.Tagged target) => target.Label.Text;
                public static long Describe(this go.ж<api_package.Tagged> Ꮡtarget) => Ꮡtarget.Value.Label.Text;
            }

            // StructTypeTemplate mints this from Pair's promoted-member list, which reads only the marked embed E.
            public static class apiᴛPairᴛxpkg
            {
                public static long M(this go.ж<api_package.Pair> Ꮡtarget) => 2;
            }
        }
        """;

    // client-go: converts *Pod and *Tagged to interfaces outside api's package.
    private const string ConsumerSource =
        """
        using go;

        [assembly: GoImplement<global::go.example.api.api_package.Pod, global::go.example.client_package.Object>(Pointer = true)]
        [assembly: GoImplement<global::go.example.api.api_package.Pod, global::go.example.client_package.KindedObject>(Pointer = true)]
        [assembly: GoImplement<global::go.example.api.api_package.Tagged, global::go.example.client_package.Describer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.api.api_package.Pair, global::go.example.client_package.Mer>(Pointer = true)]

        namespace go.example;

        public static partial class client_package
        {
            public interface Object { global::go.example.meta.meta_package.ObjectKind GetObjectKind(); }

            public interface KindedObject
            {
                global::go.example.meta.meta_package.ObjectKind GetObjectKind();
                long Kind();
            }

            public interface Describer { long Describe(); }

            public interface Mer { long M(); }
        }
        """;

    private static readonly string[] s_bindFailures = ["CS1929", "CS1501", "CS0117", "CS1061", "CS1620", "CS1615"];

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

        CSharpCompilation production = CSharpCompilation.Create("box-embed-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create("box-embed-consumer",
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

    private static (string HintName, string Source) PointerAdapter(Dictionary<string, string> sources, string structName, string interfaceName)
    {
        List<KeyValuePair<string, string>> adapters = sources
            .Where(entry => entry.Key.EndsWith("-ptr.g.cs") && entry.Key.Contains($"{structName}-") && entry.Key.Contains($"client_package.{interfaceName}-"))
            .ToList();

        Assert.AreEqual(1, adapters.Count, $"one pointer adapter of {structName} as {interfaceName}, saw {adapters.Count} of: {string.Join(" | ", sources.Keys)}");
        return (adapters[0].Key, adapters[0].Value);
    }

    private static List<string> BindFailures(Compilation updated, string hintName) =>
        updated.GetDiagnostics()
            .Where(diagnostic => s_bindFailures.Contains(diagnostic.Id) && diagnostic.Location.SourceTree?.FilePath.EndsWith(hintName) is true)
            .Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}")
            .ToList();

    [TestMethod]
    public void APromotedBoxReceiverMethodForwardsThroughTheStructsCrossPackageClass()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        foreach (string interfaceName in new[] { "Object", "KindedObject" })
        {
            (string hintName, string adapter) = PointerAdapter(sources, "Pod", interfaceName);

            StringAssert.Contains(adapter, "global::go.example.api.apiᴛPodᴛxpkg.GetObjectKind(m_box)", $"{interfaceName}: GetObjectKind binds Pod's box forwarder");
            Assert.IsFalse(adapter.Contains("m_box.Value.GetObjectKind("), $"{interfaceName}: no value-fallback call remains\n{adapter}");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{interfaceName}: {string.Join("; ", failures)}\n{adapter}");
        }
    }

    // The CONTROL, green before the fix and after it: the ref-receiver member of the same embed and a value-receiver
    // member keep the value-embed arm's route. (Kind's adapter also holds GetObjectKind, the member the fix moves, so
    // only its Kind route is asserted here; its binding is asserted above.)
    [TestMethod]
    public void RefAndValueReceiverPromotionsKeepTheValueEmbedRoute()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        (_, string kinded) = PointerAdapter(sources, "Pod", "KindedObject");
        StringAssert.Contains(kinded, "Kind(ref m_box.Value.TypeMeta)", "Kind is forwarded through the embed by ref");
        Assert.IsFalse(kinded.Contains("apiᴛPodᴛxpkg.Kind("), $"Kind does not move to the cross-package class\n{kinded}");

        (string taggedHint, string tagged) = PointerAdapter(sources, "Tagged", "Describer");
        StringAssert.Contains(tagged, "Describe(m_box.Value.Label)", "Describe is forwarded through the embed by value");
        Assert.IsFalse(tagged.Contains("xpkg"), $"a value-receiver promotion does not move\n{tagged}");
        Assert.AreEqual(0, BindFailures(updated, taggedHint).Count, tagged);
    }

    // Before GPE (T34 block below): a named pointer field and a real pointer embed both declare M (P3's NIT 3 on F1b), so the pointer arm, which reads
    // the struct's members by spelling, sees two candidates and declines. The arm then binds the struct's forwarder for the
    // real embed, Go's answer. This fixture's xpkg class carries ONLY the ж<Pair> overload, so here the fallback would be
    // CS1061; StructTypeTemplate also mints the value overload, so in a real conversion the fallback (m_box.Value.M())
    // already compiled and ran correctly at master (behavioral row ForeignValueEmbedBoxReceiver, its Pair line). This arm
    // pins the ROUTE, not a cure.
    // T34 union (2026-12-13): with P5 GEN-POINTER-EMBED-NAMED-FIELD (3733f975fa) in the same tree, the pointer-embed arm
    // resolves the named-field/embed pair itself and binds the REAL embed's own forwarder through the embed field,
    // metaᴛE.M(m_box.Value.E), before this arm's Pair forwarder is reached. That is still Go's answer (M through the
    // embed E, never through X, no fallback), so the pinned route is the embed E's forwarder; the three other assertions
    // stand unchanged.
    [TestMethod]
    public void ANamedPointerFieldBesideAPointerEmbedBindsTheEmbedsForwarder()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run();

        (string hintName, string adapter) = PointerAdapter(sources, "Pair", "Mer");
        StringAssert.Contains(adapter, "global::go.example.meta.metaᴛE.M(m_box.Value.E)", $"M binds the embed E's forwarder through the embed\n{adapter}");
        Assert.IsFalse(adapter.Contains("m_box.Value.M("), $"no fallback call remains\n{adapter}");
        Assert.IsFalse(adapter.Contains("m_box.Value.X."), $"the named field X is never the route\n{adapter}");
        Assert.AreEqual(0, BindFailures(updated, hintName).Count, $"{string.Join("; ", BindFailures(updated, hintName))}\n{adapter}");
    }
}
