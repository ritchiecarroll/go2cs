// ForeignCopyBoundValueAdapterTests.cs - Gbtc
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
/// A VALUE adapter over a FOREIGN struct forwards each member in container-qualified static form,
/// passing the wrapped copy. A method promoted through a POINTER embed is in the struct's VALUE method
/// set, and its forwarder takes the struct BY REF (<c>[GoCopyBound] this ref Outer</c>: lib's
/// <c>Outer{base; *obj}</c> promoting <c>(*obj).IncO</c>). The wrapped copy is a readonly field, so
/// <c>IncO(m_value)</c> was CS1620 (lane H, 2026-12-05, ForeignUnexportedPtrEmbed). The adapter now
/// forwards through a local copy: Go's value interface calls the method on a copy, the copy carries the
/// same pointer, and the write lands beyond it.
/// </summary>
/// <remarks>
/// A GENERIC struct's forwarder is declared over the OPEN receiver, <c>IncG&lt;T&gt;(this ref Gen&lt;T&gt;)</c>, in the
/// struct's promoted-method class, and binds a closed <c>Gen&lt;nint&gt;</c> by inference. The by-ref scan compared the
/// receiver to the CLOSED type, so it missed the method and the adapter passed the readonly copy: CS1620 (NOTE4,
/// <c>ViaPtr[T]{*Inner}</c> as <c>Namer</c> from another package). Behavioral GenericDefinedForeignShapes is the
/// end-to-end guard. The same scan decides which members a struct DECLARES beside an embedded interface: a generic
/// struct's own <c>Name&lt;T&gt;(this W&lt;T&gt;)</c> was missed the same way, and the adapter forwarded <c>Name</c> to the
/// embedded <c>Namer</c> field, a silent wrong answer.
/// </remarks>
[TestClass]
public class ForeignCopyBoundValueAdapterTests
{
    // The referenced ("production") assembly: the golib surface a value adapter binds, the attribute the
    // generator matches by full name, and the foreign struct with one member of each receiver form.
    private const string ProductionSource =
        """
        namespace go
        {
            public interface IValueAdapter { object? Value { get; } }

            public class GoCopyBoundAttribute : System.Attribute { }

            public class GoEmbeddedAttribute : System.Attribute { }

            public class GoPromotedHostAttribute : System.Attribute
            {
                public GoPromotedHostAttribute(System.Type @struct) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            public static partial class lib_package
            {
                public partial struct Outer
                {
                    public int N;
                }

                // Promoted through a pointer embed: VALUE-set, taken by ref.
                [GoCopyBound] public static void IncO(this ref Outer target) { }

                [GoCopyBound] public static int Add(this ref Outer target, int delta) => delta;

                // A plain value receiver: the control, forwarded as it always was.
                public static int O(this Outer target) => target.N;

                // A generic struct whose pointer embed promotes into its value method set.
                public partial struct Gen<T>
                {
                    public T V;
                }

                public partial interface Namer
                {
                    int Name();
                }

                // A generic struct that embeds Namer and declares its own Name, which shadows the promoted one. The attribute
                // says that the field is embedded: the /*embed*/ comment does not reach the image, and without either the
                // generator takes Namer for an ordinary field, so that the test has nothing to tell.
                public partial struct W<T>
                {
                    [GoEmbedded] public Namer Namer;
                    public T V;
                }

                // W's own value-receiver Name, declared over the OPEN receiver.
                public static int Name<T>(this W<T> target) => 1;
            }

            // Gen's promoted-method class, as StructTypeTemplate mints it: each forwarder over the OPEN receiver.
            [GoPromotedHost(typeof(lib_package.Gen<>))]
            public static class libᴛGenᴛpkg
            {
                [GoCopyBound] public static void IncG<T>(this ref lib_package.Gen<T> target) { }

                [GoCopyBound] public static int AddG<T>(this ref lib_package.Gen<T> target, int delta) => delta;
            }
        }
        """;

    private const string ConsumingSource =
        """
        using go;

        [assembly: GoImplement<global::go.lib_package.Outer, global::go.main_package.Incer>]
        [assembly: GoImplement<global::go.lib_package.Gen<nint>, global::go.main_package.GenIncer>]
        [assembly: GoImplement<global::go.lib_package.W<nint>, global::go.main_package.WNamer>]

        namespace go;

        public static partial class main_package
        {
            internal partial interface Incer
            {
                void IncO();
                int Add(int delta);
                int O();
            }

            internal partial interface GenIncer
            {
                void IncG();
                int AddG(int delta);
            }

            internal partial interface WNamer
            {
                int Name();
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
        yield return MetadataReference.CreateFromFile(typeof(System.ComponentModel.EditorBrowsableAttribute).Assembly.Location);
    }

    private static (string Adapter, string HintName, Compilation Updated) RunImplementGenerator(string interfaceName = "-global__go.main_package.Incer-")
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create(
            "copy-bound-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create(
            "copy-bound-consumer",
            [CSharpSyntaxTree.ParseText(ConsumingSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<GeneratedSourceResult> adapters = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .Where(source => source.HintName.Contains(interfaceName))
            .ToList();

        Assert.AreEqual(1, adapters.Count, "exactly one adapter is generated for the record");

        return (adapters[0].SourceText.ToString(), adapters[0].HintName, updated);
    }

    // The errors in ONE adapter's own source: each record's adapter compiles beside the other's.
    private static List<Diagnostic> AdapterErrors(Compilation updated, string hintName) =>
        updated.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && diagnostic.Location.SourceTree?.FilePath.EndsWith(hintName) is true)
            .ToList();

    [TestMethod]
    public void AByRefReceiverForwardsThroughACopyAndCompiles()
    {
        (string adapter, string hintName, Compilation updated) = RunImplementGenerator();

        List<Diagnostic> errors = AdapterErrors(updated, hintName);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}\n{adapter}");

        StringAssert.Contains(adapter, "var copy‿ = m_value;");
        StringAssert.Contains(adapter, "global::go.lib_package.IncO(ref copy‿);");
        StringAssert.Contains(adapter, "return global::go.lib_package.Add(ref copy‿, delta);");
    }

    // NOTE4: the generic struct's forwarders take the open receiver by ref; the scan must find them.
    [TestMethod]
    public void AGenericStructsByRefReceiverForwardsThroughACopyAndCompiles()
    {
        (string adapter, string hintName, Compilation updated) = RunImplementGenerator("-global__go.main_package.GenIncer-");

        List<Diagnostic> errors = AdapterErrors(updated, hintName);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}\n{adapter}");

        StringAssert.Contains(adapter, "var copy‿ = m_value;");
        StringAssert.Contains(adapter, "global::go.libᴛGenᴛpkg.IncG(ref copy‿);");
        StringAssert.Contains(adapter, "return global::go.libᴛGenᴛpkg.AddG(ref copy‿, delta);");
    }

    // NOTE4 fold: the own-member scan must find W's own Name over the open receiver, or the adapter forwards to the
    // embedded interface and the interface call answers with the embedded method: no error, the wrong method.
    [TestMethod]
    public void AGenericStructsOwnValueMethodWinsOverItsEmbeddedInterface()
    {
        (string adapter, string hintName, Compilation updated) = RunImplementGenerator("-global__go.main_package.WNamer-");

        List<Diagnostic> errors = AdapterErrors(updated, hintName);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile: {string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"))}\n{adapter}");

        Assert.IsFalse(adapter.Contains("m_value.Namer.Name()"), $"the adapter must not forward to the embedded interface:\n{adapter}");
        StringAssert.Contains(adapter, "global::go.lib_package.Name(m_value)");
    }

    [TestMethod]
    public void AValueReceiverKeepsItsDirectForward()
    {
        (string adapter, _, _) = RunImplementGenerator();

        StringAssert.Contains(adapter, "=> global::go.lib_package.O(m_value);");
    }
}
