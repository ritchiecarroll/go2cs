// GenericDelegateAdapterTests.cs - Gbtc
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
/// A GENERIC named func type with a method, converted to an interface: a C# generic delegate behind a value adapter
/// class. go.uber.org/zap converts <c>anyFieldC[T]</c> to <c>interface{ Any(string, any) Field }</c> at dozens of
/// type arguments.
/// </summary>
/// <remarks>
/// <para>
/// The adapter was a class per closed record, named from the delegate's bare name, so a second instantiation of one
/// pair composed the same class again (CS0102, CS0111, CS8646). It is now ONE class generic over the delegate's open
/// definition, <c>fieldCᴠanyer&lt;T&gt;</c> wrapping <c>fieldC&lt;T&gt;</c>, which the converter instantiates at each
/// conversion site (<c>new fieldCᴠanyer&lt;bool&gt;(…)</c>), and it repeats the delegate's constraints.
/// </para>
/// <para>
/// Two shapes keep a class per instantiation, and each has an arm here: a LOCAL pair the converter marks
/// <c>Closed = true</c> (the interface names the type parameter, so one instantiation satisfies it), and a FOREIGN
/// pair recorded at a closed instantiation. A foreign delegate takes the generic class only from the converter's
/// DEFINITION record, <c>GoImplement(typeof(Handler&lt;&gt;), typeof(handler))</c>.
/// </para>
/// </remarks>
[TestClass]
public class GenericDelegateAdapterTests
{
    // The referenced assembly: the golib surface the generated adapters bind, and a FOREIGN package's generic delegates.
    private const string ShimSource =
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
            public class GoImplementAttribute : System.Attribute
            {
                public GoImplementAttribute(System.Type structDefinition, System.Type interfaceType) { }
                public bool Pointer { get; set; }
                public bool Promoted { get; set; }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
                public bool Closed { get; set; }
            }

            // THE FOREIGN PACKAGE: Handle names no type parameter, so every Handler satisfies an interface asking for
            // it; Get names T, so exactly one Getter satisfies an interface asking for Get() of a concrete type.
            public static partial class lib_package
            {
                public delegate string Handler<T>(T v);

                public static string Handle<T>(this Handler<T> h, object v) => v is T t ? h(t) : "";

                public delegate T Getter<T>();

                public static T Get<T>(this Getter<T> g) => g();
            }
        }
        """;

    private const string Source =
        """
        using go;

        [assembly: GoImplement<global::go.probe_package.fieldC<bool>, global::go.probe_package.anyer>]
        [assembly: GoImplement<global::go.probe_package.fieldC<int>, global::go.probe_package.anyer>]
        [assembly: GoImplement<global::go.probe_package.fieldC<global::go.probe_package.marshaler>, global::go.probe_package.anyer>]
        [assembly: GoImplement<global::go.probe_package.ordC<int>, global::go.probe_package.anyer>]
        [assembly: GoImplement<global::go.probe_package.counter<int>, global::go.probe_package.nexter>(Closed = true)]
        [assembly: GoImplement(typeof(global::go.lib_package.Handler<>), typeof(global::go.probe_package.handler))]
        [assembly: GoImplement<global::go.lib_package.Getter<string>, global::go.probe_package.getter>]

        namespace go;

        public static partial class probe_package
        {
            // THE SUBJECT, zap's anyFieldC[T]: Any names no type parameter, so every fieldC satisfies anyer.
            public delegate string fieldC<T>(string key, T v);

            public static string Any<T>(this fieldC<T> f, string key, object val) => f(key, val is T t ? t : default!);

            internal partial interface anyer
            {
                string Any(string key, object val);
            }

            public interface marshaler { string M(); }

            // A CONSTRAINT the adapter must repeat, or its wrapped field is CS0314.
            public delegate string ordC<T>(string key, T v) where T : System.IComparable<T>;

            public static string Any<T>(this ordC<T> f, string key, object val) where T : System.IComparable<T> => f(key, val is T t ? t : default!);

            // THE CLOSED CONTROL: Next names T, and nexter wants an int.
            public delegate T counter<T>();

            public static T Next<T>(this counter<T> c) => c();

            internal partial interface nexter
            {
                int Next();
            }

            internal partial interface handler
            {
                string Handle(object v);
            }

            internal partial interface getter
            {
                string Get();
            }

            // The conversion sites, as the converter writes them: the generic adapters instantiated at each argument.
            internal static anyer UseBool() => new fieldCᴠanyer<bool>((key, v) => key);

            internal static anyer UseMarshaler() => new fieldCᴠanyer<marshaler>((key, v) => key);

            internal static anyer UseOrd() => new ordCᴠanyer<int>((key, v) => key);

            internal static handler UseHandler() => new lib_Handlerᴠhandler<long>(v => "");

            internal static nexter UseCounter() => new counterᴠnexter(() => 1);

            internal static getter UseGetter() => new lib_Getterᴠgetter(() => "");
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (List<string> Lines, List<Diagnostic> Errors) Run()
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation shims = CSharpCompilation.Create(
            "generic-delegate-shims",
            [CSharpSyntaxTree.ParseText(ShimSource, parseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = shims.Emit(image);
        Assert.IsTrue(emitted.Success, $"shim compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation compilation = CSharpCompilation.Create(
            "generic-delegate",
            [CSharpSyntaxTree.ParseText(Source, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<string> lines = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .SelectMany(generated => generated.SourceText.ToString().Split('\n'))
            .Select(line => line.Trim())
            .ToList();

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();

        return (lines, errors);
    }

    /// <summary>THE SUBJECT: every pair and every conversion site compiles. Red before the fix with CS0102.</summary>
    [TestMethod]
    public void GenericDelegateAdaptersCompile()
    {
        (List<string> _, List<Diagnostic> errors) = Run();

        Assert.AreEqual(0, errors.Count, $"the generated adapters must compile; saw: {string.Join(" | ", errors.Select(error => error.ToString()))}");
    }

    /// <summary>Three closed records of one pair, a qualified argument among them, fold into ONE generic class.</summary>
    [TestMethod]
    public void ThreeInstantiationsShareOneAdapterOverTheDefinition()
    {
        (List<string> lines, List<Diagnostic> _) = Run();

        string adapter = lines.Single(line => line.Contains("class fieldCᴠanyer"));

        StringAssert.Contains(adapter, "class fieldCᴠanyer<T> : global::go.probe_package.anyer, IValueAdapter", "one class, generic over the definition");
        Assert.IsTrue(lines.Any(line => line.Contains("global::go.probe_package.fieldC<T> m_value")), "the wrapped type is the open definition");
        Assert.IsTrue(lines.Any(line => line.Contains("typeof(fieldCᴠanyer<>)")), "the registration names the unbound class, since an attribute cannot use T");
    }

    /// <summary>The delegate's constraint is repeated on the adapter.</summary>
    [TestMethod]
    public void TheDelegatesConstraintIsCarried()
    {
        (List<string> lines, List<Diagnostic> _) = Run();

        string adapter = lines.Single(line => line.Contains("class ordCᴠanyer"));

        StringAssert.Contains(adapter, "class ordCᴠanyer<T>", "the constrained delegate takes the generic class too");
        StringAssert.Contains(adapter, "where T : global::System.IComparable<T>", "the constraint is repeated, as GetGenericConstraintClause spells it");
    }

    /// <summary>A foreign delegate's DEFINITION record takes the generic class, package-qualified.</summary>
    [TestMethod]
    public void AForeignDefinitionRecordTakesTheGenericClass()
    {
        (List<string> lines, List<Diagnostic> _) = Run();

        StringAssert.Contains(lines.Single(line => line.Contains("class lib_Handlerᴠhandler")), "class lib_Handlerᴠhandler<T>", "the open foreign pair is generic");
        Assert.IsTrue(lines.Any(line => line.Contains("global::go.lib_package.Handler<T> m_value")), "it wraps the open definition");
    }

    /// <summary>THE CONTROLS: a closed carrier and a closed foreign record keep a class for their one instantiation.</summary>
    [TestMethod]
    public void ClosedPairsKeepAClassPerInstantiation()
    {
        (List<string> lines, List<Diagnostic> _) = Run();

        string counter = lines.Single(line => line.Contains("class counterᴠnexter"));
        string getter = lines.Single(line => line.Contains("class lib_Getterᴠgetter"));

        Assert.IsFalse(counter.Contains("counterᴠnexter<"), $"the closed carrier carries no type parameter list; saw: {counter}");
        Assert.IsFalse(getter.Contains("lib_Getterᴠgetter<"), $"the closed foreign pair carries no type parameter list; saw: {getter}");
        Assert.IsTrue(lines.Any(line => line.Contains("global::go.probe_package.counter<int> m_value")), "the closed carrier wraps its one instantiation");
    }
}
