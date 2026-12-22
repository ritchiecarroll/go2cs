// GenericPointerInterfaceReopenValidationTests.cs - Gbtc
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
/// The re-open of a generic pointer adapter's interface (see <see cref="GenericPointerInterfaceReopenTests"/>) is
/// validated member by member against the type's own Go methods. Two members that Go accepts were rejected, and
/// the adapter then kept the record's CLOSED interface over its open parameters,
/// <c>AtomicжReplaceable&lt;T&gt; : Replaceable&lt;string&gt;</c>, whose forwards return <c>T</c> (CS0029).
/// </summary>
/// <remarks>
/// <para>
/// The shape is k8s.io/kube-openapi's pkg/cached: <c>Value[T]</c> declares <c>Get() (value T, etag string, err
/// error)</c> with NAMED results, which the converter spells as tuple element names on the interface member but not
/// on the method's own result; and <c>LastSuccess[T]</c> embeds <c>Atomic[T]</c>, so its <c>Store</c> is PROMOTED,
/// an extension method the struct generator writes in this same compilation, where this generator cannot see it.
/// </para>
/// <para>
/// A result now compares without tuple element names, which C# treats as the same type, and a member the type does
/// not declare is looked for through its embedded fields, as Go's method set is.
/// </para>
/// </remarks>
[TestClass]
public class GenericPointerInterfaceReopenValidationTests
{
    private const string GolibSurface =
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

            public interface error { }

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
        }
        """;

    // Atomic declares both members over its box; LastSuccess declares Get and is given Store by its embedded Atomic.
    // pinned is the COINCIDENCE control: it embeds Atomic<string> whatever its own E, so pinned<string> implements
    // Replaceable<string> but no pinned<E> implements Replaceable<E>.
    private const string PackageSource =
        """
        namespace go;

        public static partial class probe_package
        {
            public partial interface Value<T>
            {
                (T value, string etag, error err) Get();
            }

            public partial interface Replaceable<T> : Value<T>
            {
                void Store(Value<T> _);
            }

            public partial struct Atomic<T> { public Value<T> value; }

            public static void Store<T>(this ж<Atomic<T>> Ꮡx, Value<T> val) => Ꮡx.Value.value = val;

            public static (T, string, error) Get<T>(this ж<Atomic<T>> Ꮡx) => Ꮡx.Value.value.Get();

            public partial struct LastSuccess<T>
            {
                /*embed*/ public Atomic<T> Atomic;
                internal long gets;
            }

            public static (T, string, error) Get<T>(this ж<LastSuccess<T>> Ꮡc) => new ж<Atomic<T>>(Ꮡc.Value.Atomic).Get();

            public partial struct pinned<E>
            {
                /*embed*/ public Atomic<string> Atomic;
            }

            public partial interface runner<T>
            {
                T Run(T _);
            }

            // A generic FUNC type with a method, and a struct that embeds it.
            public delegate T Pipe<T>(T _);

            public static T Run<T>(this Pipe<T> p, T v) => p(p(v));

            public partial struct stage<T>
            {
                /*embed*/ public Pipe<T> Pipe;
            }
        }

        // The promoted methods the struct generator writes, which the adapters' `m_box.Store(_)` binds. Declared
        // OUTSIDE the package class, as a generated promotion is invisible to ImplementGenerator, so the re-open is
        // decided by the embedded field alone.
        public static class promoted_twins
        {
            public static void Store<T>(this ж<probe_package.LastSuccess<T>> Ꮡc, probe_package.Value<T> val) => new ж<probe_package.Atomic<T>>(Ꮡc.Value.Atomic).Store(val);
            public static void Store<E>(this ж<probe_package.pinned<E>> Ꮡp, probe_package.Value<string> val) => new ж<probe_package.Atomic<string>>(Ꮡp.Value.Atomic).Store(val);
            public static (string, string, error) Get<E>(this ж<probe_package.pinned<E>> Ꮡp) => new ж<probe_package.Atomic<string>>(Ꮡp.Value.Atomic).Get();
            public static T Run<T>(this ж<probe_package.stage<T>> Ꮡs, T v) => Ꮡs.Value.Pipe.Run(v);
        }
        """;

    private const string AtomicString = "[assembly: GoImplement<go.probe_package.Atomic<string>, go.probe_package.Replaceable<string>>(Pointer = true)]";
    private const string LastSuccessString = "[assembly: GoImplement<go.probe_package.LastSuccess<string>, go.probe_package.Replaceable<string>>(Pointer = true)]";
    private const string PinnedString = "[assembly: GoImplement<go.probe_package.pinned<string>, go.probe_package.Replaceable<string>>(Pointer = true)]";

    private const string StageInt = "[assembly: GoImplement<go.probe_package.stage<int>, go.probe_package.runner<int>>(Pointer = true)]";

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;
        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    /// <summary>
    /// Runs the REAL generator over one compilation carrying the given records and answers each generated adapter's
    /// class declaration line and the compilation's errors.
    /// </summary>
    private static (List<string> Adapters, List<Diagnostic> Errors) Run(params string[] records)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);

        CSharpCompilation compilation = CSharpCompilation.Create(
            "generic-pointer-reopen-validation",
            [
                CSharpSyntaxTree.ParseText(GolibSurface, parseOptions),
                CSharpSyntaxTree.ParseText("using go;\n\n" + string.Join("\n", records) + "\n\n" + PackageSource, parseOptions)
            ],
            CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> generatorDiagnostics);

        // A generator that throws reports CS8785 and emits nothing, which would read as "no adapter" below.
        Assert.AreEqual("", string.Join("; ", generatorDiagnostics.Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}")),
            "the generator must run without diagnostics");

        List<string> adapters = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .SelectMany(source => source.SourceText.ToString().Split('\n'))
            .Select(line => line.Trim())
            .Where(line => line.Contains("sealed class ") && (line.Contains("жReplaceable") || line.Contains("жrunner")))
            .ToList();

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();

        return (adapters, errors);
    }

    private static string Describe(List<Diagnostic> errors) => string.Join(" | ", errors.Select(error => $"{error.Id} {error.GetMessage()}"));

    /// <summary>
    /// NAMED RESULTS: the interface member returns <c>(T value, string etag, error err)</c>, the Go method
    /// <c>(T, string, error)</c>. Red before the fix with CS0029, the adapter keeping <c>Replaceable&lt;string&gt;</c>.
    /// </summary>
    [TestMethod]
    public void ANamedResultReopensTheInterface()
    {
        (List<string> adapters, List<Diagnostic> errors) = Run(AtomicString);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile; saw: {Describe(errors)}");
        StringAssert.Contains(adapters.Single(line => line.Contains("AtomicжReplaceable")), "AtomicжReplaceable<T> : global::go.probe_package.Replaceable<T>",
            "the interface names the type's own parameter");
    }

    /// <summary>
    /// A PROMOTED member: LastSuccess declares Get and gets Store from its embedded Atomic. Red before the fix with
    /// CS0029, the adapter keeping <c>Replaceable&lt;string&gt;</c>.
    /// </summary>
    [TestMethod]
    public void AMethodPromotedFromAnEmbeddedFieldReopensTheInterface()
    {
        (List<string> adapters, List<Diagnostic> errors) = Run(LastSuccessString);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile; saw: {Describe(errors)}");
        StringAssert.Contains(adapters.Single(line => line.Contains("LastSuccessжReplaceable")), "LastSuccessжReplaceable<T> : global::go.probe_package.Replaceable<T>",
            "the interface names the type's own parameter");
    }

    /// <summary>
    /// A member promoted from an embedded generic FUNC type, <c>struct{ Pipe[T] }</c>: the field's C# type is a delegate,
    /// not a struct. Red before the fix with CS0029 and CS1503, the adapter keeping <c>runner&lt;int&gt;</c>.
    /// </summary>
    [TestMethod]
    public void AMethodPromotedFromAnEmbeddedFuncTypeReopensTheInterface()
    {
        (List<string> adapters, List<Diagnostic> errors) = Run(StageInt);

        Assert.AreEqual(0, errors.Count, $"the adapter must compile; saw: {Describe(errors)}");
        StringAssert.Contains(adapters.Single(line => line.Contains("stageжrunner")), "stageжrunner<T> : global::go.probe_package.runner<T>",
            "the interface names the type's own parameter");
    }

    /// <summary>
    /// THE CONTROL: pinned embeds <c>Atomic&lt;string&gt;</c> for every E, so its argument only COINCIDES with the
    /// interface's and the closed interface is kept.
    /// </summary>
    [TestMethod]
    public void AnEmbeddedFieldAtAFixedArgumentStaysClosed()
    {
        (List<string> adapters, List<Diagnostic> errors) = Run(PinnedString);

        Assert.AreEqual(0, errors.Count, $"the control must compile; saw: {Describe(errors)}");
        StringAssert.Contains(adapters.Single(line => line.Contains("pinnedжReplaceable")), "pinnedжReplaceable<E> : global::go.probe_package.Replaceable<string>",
            "pinned's methods are Atomic<string>'s for every E");
    }
}
