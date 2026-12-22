// PromotedMetadataEmbedTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A `-tests` white-box test struct can EMBED a production type by pointer — net's
/// dnsclient_unix_test.go declares <c>resolvConfTest</c> over <c>*resolverConfig</c> — and under
/// the reference test model that embedded type is METADATA in the test compilation (the test
/// assembly references the production project; it never recompiles its sources). Go promotes the
/// embed's unexported fields AND methods there, because the test file IS the same Go package; the
/// friend grant (InternalsVisibleTo) is what projects that same-package visibility into C#. The
/// TypeGenerator's metadata fallback read only PUBLIC fields (correct for a genuine cross-package
/// embed, where Go itself hides unexported members) and had NO metadata method harvest at all, so
/// promotion did not happen and every promoted selection the converter emitted was a missing
/// member (net cgo-off Linux build: CS0117/CS1061/CS1929 ×8, one file, one type).
/// </summary>
/// <remarks>
/// These tests run the REAL TypeGenerator over the two-assembly shape. The discriminator under
/// test is Go's own promotion rule projected through existing metadata: a member is promoted when
/// it is accessible to this compilation AND (it is public, or the embedding struct's containing
/// class carries the same <c>[GoPackage]</c> identity as the embedded type's). Cross-package
/// method promotion stays converter territory (the explicit-hop emission in convSelectorExpr) —
/// the generator must NOT start minting cross-package forwarders.
/// </remarks>
[TestClass]
public class PromotedMetadataEmbedTests
{
    // The minimal production surface: the box, the attributes the generator matches by full name,
    // and the friend grant the real test model mints via InternalsVisibleTo. resolverConfig
    // mirrors net's: an INTERNAL struct with internal fields, an internal direct-ж (box) primary,
    // and internal [GoRecv]-style ref-receiver methods. Server is the cross-package control: a
    // public struct with a public and an internal field, and a public and an internal method.
    private const string ProductionSource =
        """
        using System.Runtime.CompilerServices;

        [assembly: InternalsVisibleTo("promo-test")]

        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            public class GoPackageAttribute : System.Attribute
            {
                public GoPackageAttribute(string name) { }
            }

            [GoPackage("net")]
            public static partial class net_package
            {
                internal partial struct resolverConfig
                {
                    internal long lastChecked;
                    internal int initOnce;
                }

                public partial struct Server
                {
                    public int Port;
                    internal int secret;

                    // Backlog has no field-reference accessor, as a field the declaration never had (the reflect
                    // bridge's hand-added abi.Type fields); Port's is the one Server's own generator declares.
                    public int Backlog;

                    public static ref int ᏑPort(ref Server instance) => ref instance.Port;
                }

                internal static void init(this ж<resolverConfig> Ꮡconf) { }

                internal static bool tryAcquireSema(this ref resolverConfig conf) => true;

                internal static void releaseSema(this ref resolverConfig conf) { }

                // The pointer TWINS RecvGenerator compiles beside every [GoRecv] ref-receiver method in
                // the real production assembly, spelled as its ReceiverMethodTemplate emits them. They
                // are part of the metadata the test compilation reads; without them this fixture could
                // not see a harvest that counts one Go method twice (net's linux CS1929, 2026-09-23).
                [global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.0")]
                internal static bool tryAcquireSema(this ж<resolverConfig> Ꮡconf) => Ꮡconf.Value.tryAcquireSema();

                [global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.0")]
                internal static void releaseSema(this ж<resolverConfig> Ꮡconf) => Ꮡconf.Value.releaseSema();

                // A method and a package-level FUNCTION sharing one name — legal in Go
                // (different scopes: net's LookupHost function vs (*Resolver).LookupHost).
                // Both must stay callable from the test package: the function bare, the method
                // through the embedding struct.
                internal static bool lookupColliding(this ref resolverConfig conf) => true;

                internal static bool lookupColliding(string host) => true;

                public static void ServePublic(this ref Server s) { }

                internal static void serveInternal(this ref Server s) { }
            }
        }
        """;

    // The white-box bridge class carries the SAME [GoPackage("net")] identity as production —
    // that is the same-Go-package statement. The external-test class is a DIFFERENT Go package
    // ("net_test"), so despite compiling in the same friend assembly its embeds promote only
    // what Go promotes cross-package: exported fields.
    private const string TestSource =
        """
        using go;

        namespace go
        {
            [GoPackage("net")]
            public static partial class net_internal_test_package
            {
                [GoType] internal partial struct resolvConfTest
                {
                    internal string dir;
                    internal partial ref ж<global::go.net_package.resolverConfig> resolverConfig { get; }
                }
            }

            [GoPackage("net_test")]
            public static partial class net_test_package
            {
                [GoType] internal partial struct serverProbe
                {
                    internal partial ref ж<global::go.net_package.Server> Server { get; }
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

    private static readonly CSharpParseOptions ParseOptions = new(LanguageVersion.Latest);

    // The test compilation over the emitted production assembly, with any extra trees beside TestSource.
    private static CSharpCompilation FriendTestCompilation(params SyntaxTree[] extra)
    {
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create(
            "promo-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, ParseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error))}");

        return CSharpCompilation.Create(
            "promo-test",
            [CSharpSyntaxTree.ParseText(TestSource, ParseOptions), .. extra],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);
    }

    private static Dictionary<string, string> RunTypeGeneratorOverFriendShape()
    {
        CSharpCompilation test = FriendTestCompilation();

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator());
        driver = driver.RunGenerators(test);

        return driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());
    }

    private static string GeneratedFor(Dictionary<string, string> sources, string structName)
    {
        string? key = sources.Keys.FirstOrDefault(hint => hint.Contains(structName));
        Assert.IsNotNull(key, $"the TypeGenerator must generate for {structName}; got: {string.Join(", ", sources.Keys)}");
        return sources[key!];
    }

    [TestMethod]
    public void WhiteBoxEmbedOfProductionTypePromotesInternalFields()
    {
        string generated = GeneratedFor(RunTypeGeneratorOverFriendShape(), "resolvConfTest");

        // The promoted instance accessor and its static field-reference sibling — the exact
        // members the converter's emission binds (`conf.lastChecked = …`,
        // `conf.of(resolvConfTest.ᏑinitOnce)`).
        StringAssert.Contains(generated, "ref instance.resolverConfig.Value.lastChecked",
            "an internal field of the same-Go-package metadata embed must promote a Ꮡ field reference");
        StringAssert.Contains(generated, "lastChecked => ref resolverConfig.Value.lastChecked",
            "an internal field of the same-Go-package metadata embed must promote an instance accessor");
        StringAssert.Contains(generated, "ᏑinitOnce",
            "every promoted field carries its Ꮡ reference accessor");
    }

    [TestMethod]
    public void WhiteBoxEmbedOfProductionTypePromotesInternalMethods()
    {
        string generated = GeneratedFor(RunTypeGeneratorOverFriendShape(), "resolvConfTest");

        // The [GoRecv]-style ref-receiver methods forward through the deref'd embed hop; the
        // direct-ж (box) primary binds the embed's box itself, no `.Value`.
        StringAssert.Contains(generated, "tryAcquireSema(this ref global::go.net_internal_test_package.resolvConfTest target",
            "an internal ref-receiver method of the same-Go-package metadata embed must promote a value forwarder");
        StringAssert.Contains(generated, "target.resolverConfig.DerefOrNull().tryAcquireSema()",
            "the ref-receiver forwarder descends through the pointer embed's deref'd hop");
        StringAssert.Contains(generated, "releaseSema",
            "every accessible same-package method promotes");
        StringAssert.Contains(generated, "target.resolverConfig.init()",
            "a direct-ж (box) primary binds the embed's box, not the deref'd value");

        // A promoted method whose name a package-level FUNCTION also carries is minted like any other: Go's method set
        // has it. Its forwarder lives in the struct's holder class, which nothing imports `using static`, so it cannot
        // shadow the bare function call (TheFunctionAndThePromotedMethodOfOneNameBothBind compiles both).
        StringAssert.Contains(generated, "lookupColliding(this ref global::go.net_internal_test_package.resolvConfTest target",
            "a method named like a package-level function must still promote");
        StringAssert.Contains(generated, "target.resolverConfig.DerefOrNull().lookupColliding()",
            "its forwarder descends through the pointer embed's deref'd hop like any ref-receiver method");
    }

    // net's lookupCustomResolver embeds *Resolver, whose LookupHost is also a package function. The test package
    // calls the function bare and the method through the embedding struct; both must bind. A forwarder minted into
    // the package class once shadowed the bare call (54 CS1501 in net); one skipped left the promoted call to bind
    // the production extension on the wrong receiver (CS1929).
    [TestMethod]
    public void TheFunctionAndThePromotedMethodOfOneNameBothBind()
    {
        const string Probe =
            """
            namespace go
            {
                using static go.net_package;

                public static partial class net_internal_test_package
                {
                    internal static bool probeBare() => lookupColliding("h");
                    internal static bool probePromoted(ref resolvConfTest t) => t.lookupColliding();
                }
            }
            """;

        CSharpCompilation test = FriendTestCompilation(CSharpSyntaxTree.ParseText(Probe, ParseOptions, path: "probe.cs"));

        CSharpGeneratorDriver.Create(new TypeGenerator()).RunGeneratorsAndUpdateCompilation(test, out Compilation output, out _);

        Diagnostic[] probeErrors = output.GetDiagnostics()
            .Where(d => d.Severity == DiagnosticSeverity.Error && d.Location.SourceTree?.FilePath == "probe.cs")
            .ToArray();

        Assert.AreEqual(0, probeErrors.Length,
            "the bare function call and the promoted method call must both bind:\n" + string.Join("\n", probeErrors.Select(d => d.ToString())));
    }

    [TestMethod]
    public void PointerTwinOfARefReceiverMethodIsNotASecondMethod()
    {
        string generated = GeneratedFor(RunTypeGeneratorOverFriendShape(), "resolvConfTest");

        // A [GoRecv] ref-receiver method reaches the test compilation as TWO metadata members -- the
        // method and RecvGenerator's pointer twin -- and a pointer embed harvests both. Counted as two
        // occurrences at one depth they read as a name ANNIHILATED inside the embed, and the forwarder
        // was withheld: net's linux test build, CS1929 at dnsclient_unix_test.cs:420/:422
        // (tryAcquireSema/releaseSema), while init -- a box primary with no twin -- promoted.
        //
        // RED at the base (1719e3b87f's generator): the ambiguity comment is emitted and
        // the value forwarder is not.
        Assert.IsFalse(generated.Contains("AMBIGUOUS inside the embed"),
            "a method and its RecvGenerator pointer twin are one Go method, never an annihilated pair");
        StringAssert.Contains(generated, "tryAcquireSema(this ref global::go.net_internal_test_package.resolvConfTest target",
            "the ref-receiver method must promote despite its pointer twin in metadata");
        StringAssert.Contains(generated, "releaseSema(this ref global::go.net_internal_test_package.resolvConfTest target",
            "the ref-receiver method must promote despite its pointer twin in metadata");
        StringAssert.Contains(generated, "target.resolverConfig.init()",
            "the box primary (no twin) keeps promoting as before");
    }

    [TestMethod]
    public void CrossPackageEmbedPromotesExportedMembersOnlyAndMintsIntoTheSiblingClass()
    {
        string generated = GeneratedFor(RunTypeGeneratorOverFriendShape(), "serverProbe");

        // The external-test class is Go package "net_test": Go promotes only Server's exported
        // members there, friend grant or not.
        StringAssert.Contains(generated, "ᏑPort",
            "an exported field of a cross-package metadata embed promotes (the pre-existing metadata path)");
        Assert.IsFalse(generated.Contains("secret"),
            "an unexported field must NOT promote across Go packages — the friend grant is not a Go visibility rule");

        // An exported method promotes too, and the run-time method set is read off emitted
        // extension methods, so it needs a forwarder: minted into the SIBLING class, never into
        // the package class, and by value because the embed is a pointer. (CrossPackagePromotedForwarderTests
        // holds the rules.)
        int sibling = generated.IndexOf("public static class net_testᴛserverProbeᴛxpkg", System.StringComparison.Ordinal);
        Assert.IsTrue(sibling >= 0, "the cross-package forwarders live in the sibling class");
        StringAssert.Contains(generated[sibling..], "static void ServePublic(this global::go.net_test_package.serverProbe target) => target.Server.DerefOrNull().ServePublic();",
            "an exported cross-package method gains a forwarder in the sibling class");
        // A DECLARATION is what the package class must not gain. The name itself does appear there: MethodSetKeep keeps
        // the forwarder on the struct's generated ToString, naming the sibling class that holds it.
        Assert.IsFalse(generated[..sibling].Contains("ServePublic(this"),
            "the package class must not gain a cross-package forwarder");
        StringAssert.Contains(generated[..sibling], "DynamicDependency(\"ServePublic\", typeof(global::go.net_testᴛserverProbeᴛxpkg))",
            "the full-trim keep names the sibling class");
        Assert.IsFalse(generated.Contains("serveInternal"),
            "an unexported cross-package method is not observable across Go packages and gains no forwarder, friend grant or not");
    }

    [TestMethod]
    public void CrossPackagePointerEmbedTakesItsHopOnceWhereTheInnerTypeDeclaresTheAccessor()
    {
        string generated = GeneratedFor(RunTypeGeneratorOverFriendShape(), "serverProbe");

        // The plain `ref instance.Server.Value.Port` runs the hop at each use of the field reference, so an address taken
        // through it follows a later replacement of the embedded pointer (P3's probe pj: Go `1 0`, the plain form `0 1`).
        // Server declares ᏑPort in metadata, so the promoted reference takes the hop once, as a same-package embed's does.
        StringAssert.Contains(generated, "instance.Server.of(global::go.net_package.Server.ᏑPort)",
            "a cross-package pointer embed whose inner type declares the accessor re-roots at it:\n" + generated);
        Assert.IsFalse(generated.Contains("ref instance.Server.Value.Port"),
            "the plain form, which follows a replaced pointer, must not remain for Port:\n" + generated);

        // No accessor to name: the plain form stays (naming one would be CS0117).
        StringAssert.Contains(generated, "ref instance.Server.Value.Backlog",
            "a metadata field with no declared accessor keeps the plain form:\n" + generated);
    }
}
