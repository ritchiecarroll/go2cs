// WhiteboxPointerEmbedHopTests.cs - Gbtc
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
/// An internal (white-box) test file's <c>type fake struct{ *prodK }</c>, converted to its package's own interface
/// through a pointer, forwards each promoted method through the embedded box. prodK is an unexported Go type, so its
/// pointer-receiver methods are internal direct-ж extensions on its method holder, and the test assembly reaches them
/// through the InternalsVisibleTo grant the test model mints. Dereferencing the box first strands the extension
/// receiver: x/crypto ssh/agent's <c>keyringExtended</c> embeds <c>*keyring</c> and failed CS1929 eight times, once
/// for each member of <c>Agent</c>. Without the grant the hop binds only public methods, as before.
/// </summary>
[TestClass]
public class WhiteboxPointerEmbedHopTests
{
    private const string ProductionSource =
        """
        using System.Runtime.CompilerServices;

        [assembly: InternalsVisibleTo("whitebox-hop-test")]

        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
            }

            [System.AttributeUsage(System.AttributeTargets.Class)]
            public class GoMethodHostAttribute : System.Attribute
            {
                public GoMethodHostAttribute(System.Type type) { }
            }
        }

        namespace go.example.com
        {
            public static partial class lib_package
            {
                internal partial struct prodK { public int N; }

                internal partial interface K
                {
                    int List();
                    int Lock(int passphrase);
                }
            }

            [GoMethodHost(typeof(lib_package.prodK))]
            public static partial class libᴛprodK
            {
                internal static int List(this ж<lib_package.prodK> Ꮡk) => 7;

                internal static int Lock(this ж<lib_package.prodK> Ꮡk, int passphrase) => passphrase;

                internal static int Count(this ref lib_package.prodK k) => k.N;
            }
        }
        """;

    private const string TestSource =
        """
        using go;

        [assembly: GoImplement<global::go.example.com.lib_internal_test_package.fake, global::go.example.com.lib_package.K>(Pointer = true)]
        [assembly: GoImplement<global::go.example.com.lib_internal_test_package.mixed, global::go.example.com.lib_internal_test_package.Counter>(Pointer = true)]

        namespace go.example.com
        {
            public static partial class lib_internal_test_package
            {
                internal partial struct fake
                {
                    public partial ref ж<global::go.example.com.lib_package.prodK> prodK { get; }
                }

                internal partial interface Reader
                {
                    int Read();
                }

                internal partial interface Counter
                {
                    int Count();
                    int Read();
                }

                // Mixed embed kinds: the pointer embed is not the only depth-1 promotion source, so each member is
                // routed to the embed that declares it.
                internal partial struct mixed
                {
                    public partial ref ж<global::go.example.com.lib_package.prodK> prodK { get; }
                    /*embed*/ public Reader Reader;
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

    // The pointer adapter the generator writes for (structName, interfaceName) in a test assembly of the given name;
    // production grants internals access to "whitebox-hop-test" only.
    private static string PointerAdapter(string testAssemblyName, string structName = "fake", string interfaceName = "lib_package.K")
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create(
            "whitebox-hop-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation test = CSharpCompilation.Create(
            testAssemblyName,
            [CSharpSyntaxTree.ParseText(TestSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriverRunResult result = CSharpGeneratorDriver.Create(new ImplementGenerator()).RunGenerators(test).GetRunResult();

        foreach (GeneratorRunResult each in result.Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        List<string> matches = result.Results
            .SelectMany(generator => generator.GeneratedSources)
            .Where(source => source.HintName.Contains($"_package.{structName}-") && source.HintName.Contains(interfaceName) && source.HintName.EndsWith("-ptr.g.cs"))
            .Select(source => source.SourceText.ToString())
            .ToList();

        Assert.AreEqual(1, matches.Count, "one generated source matches");
        return matches[0];
    }

    [TestMethod]
    public void AGrantedTestAssemblysPointerAdapterForwardsThroughTheEmbeddedBox()
    {
        string adapter = PointerAdapter("whitebox-hop-test");

        foreach (string call in new[] { "prodK.List()", "prodK.Lock(passphrase)" })
        {
            StringAssert.Contains(adapter, call, "the member binds on the embedded box: " + adapter);
            Assert.IsFalse(adapter.Contains(call.Replace("prodK.", "prodK.Value.")), "the embedded box must not be dereferenced: " + adapter);
        }
    }

    // The control: the grant is what admits the internal box methods. An assembly production does not grant reads
    // none of them, and the adapter keeps the dereference it always wrote for a hop type's unseen methods.
    [TestMethod]
    public void AnUngrantedAssemblysPointerAdapterReadsNoInternalBoxMethod()
    {
        string adapter = PointerAdapter("ungranted-hop-test");

        StringAssert.Contains(adapter, "prodK.Value.List()", "without the grant the internal box method is not read: " + adapter);
    }

    // With MIXED embed kinds the hop is gated on the members its type declares, and the rest route to the other
    // embeds. The gate reads a foreign hop's value-receiver methods from metadata; a granted assembly must admit its
    // internal ones there too, or prodK's Count falls past the hop to the struct box, which has no Count.
    [TestMethod]
    public void AGrantedMixedEmbedAdapterRoutesAnInternalValueMethodToTheHop()
    {
        string adapter = PointerAdapter("whitebox-hop-test", "mixed", "lib_internal_test_package.Counter");

        StringAssert.Contains(adapter, "prodK.Value.Count()", "the internal value-receiver method routes to the pointer embed: " + adapter);
        StringAssert.Contains(adapter, "Reader.Read()", "the interface embed's member routes to the interface field: " + adapter);
    }
}
