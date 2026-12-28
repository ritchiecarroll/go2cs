// WiderInterfaceAdapterTests.cs - Gbtc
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
/// A DEFINITION record whose interface takes parameters the type does not, <c>[assembly: GoImplement(typeof(gval&lt;&gt;),
/// typeof(setter&lt;,&gt;), Pointer = true, TargetArguments = new[] { 1 })]</c>, generates ONE pointer adapter generic
/// over the INTERFACE's parameters, <c>gvalжsetter&lt;K, V&gt;</c> wrapping <c>ж&lt;gval&lt;V&gt;&gt;</c>; a VALUE record
/// generates the value adapter the same way, <c>gvalᴠgetter&lt;K, V&gt;</c> holding a <c>gval&lt;V&gt;</c> copy.
/// </summary>
/// <remarks>
/// The converter writes the record for a local generic pointer converted inside a generic function to an interface over
/// more of the function's parameters: a function-local interface binds every one, so <c>&amp;gval[V]{}</c> converted to
/// <c>setter[K, V]</c> (GenericLiftAndDeepEmbed's localIfaceSecond). Without TargetArguments the record had no adapter
/// shape to take, the converter dropped it, and the cast site's <c>gvalжsetter&lt;K, V&gt;</c> was CS0246.
/// </remarks>
[TestClass]
public class WiderInterfaceAdapterTests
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
                public int[]? InterfaceArguments { get; set; }
                public int[]? TargetArguments { get; set; }
                public System.Type[]? InterfaceTypeArguments { get; set; }
                public System.Type[]? StructTypeArguments { get; set; }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public sealed class GoExtensionHostAttribute(System.Type host) : System.Attribute;

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }
        }

        namespace go.golib
        {
            public readonly struct GoTypeParameter0;
            public readonly struct GoTypeParameter1;
        }
        """;

    private const string PackageSource =
        """
        namespace go;

        public static partial class probe_package
        {
            public partial struct gval<T>
            {
                public T v;
            }

            internal static void Set<T>(this ж<gval<T>> Ꮡg, T v) => Ꮡg.Value.v = v;

            internal static T Get<T>(this gval<T> g) => g.v;

            internal partial interface setter<K, V>
            {
                void Set(V _);
            }

            internal partial interface getter<K, V>
            {
                V Get();
            }

            // The cast site the converter writes inside localIfaceSecond[K, V].
            internal static V Second<K, V>(V v)
            {
                ж<gval<V>> box = new(default);
                setter<K, V> s = new gvalжsetter<K, V>(box);
                s.Set(v);
                return box.Value.v;
            }

            // The value form's cast site.
            internal static V SecondValue<K, V>(V v)
            {
                getter<K, V> g = new gvalᴠgetter<K, V>(new gval<V> { v = v });
                return g.Get();
            }
        }
        """;

    private const string WiderPointer = "[assembly: GoImplement(typeof(go.probe_package.gval<>), typeof(go.probe_package.setter<,>), Pointer = true, TargetArguments = new[] { 1 })]";

    // A count that does not match the type's parameters names no construction, so no adapter is written for it.
    private const string MiscountedPointer = "[assembly: GoImplement(typeof(go.probe_package.gval<>), typeof(go.probe_package.setter<,>), Pointer = true, TargetArguments = new[] { 0, 1 })]";

    private const string WiderAdapter = "class gvalжsetter<K, V> : global::go.probe_package.setter<K, V>";

    private const string WiderValue = "[assembly: GoImplement(typeof(go.probe_package.gval<>), typeof(go.probe_package.getter<,>), TargetArguments = new[] { 1 })]";

    private const string WiderValueAdapter = "class gvalᴠgetter<K, V> : global::go.probe_package.getter<K, V>";

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    /// <summary>
    /// Runs the REAL generator over one compilation carrying the given records and answers the generated sources
    /// (keyed by hint name) and the compilation they were folded into.
    /// </summary>
    private static (Dictionary<string, string> Sources, Compilation Updated) Run(params string[] records) => RunSource(PackageSource, records);

    private static (Dictionary<string, string> Sources, Compilation Updated) RunSource(string packageSource, params string[] records)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);

        CSharpCompilation compilation = CSharpCompilation.Create(
            "wider-interface-adapter",
            [
                CSharpSyntaxTree.ParseText(GolibSurface, parseOptions),
                // The records head the package class's own file, as they do in package_info.cs: the generator places
                // each implementation in the package class its record's file declares.
                CSharpSyntaxTree.ParseText("using go;\n\n" + string.Join("\n", records) + "\n\n" + packageSource, parseOptions)
            ],
            CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> generatorDiagnostics);

        // A generator that throws reports CS8785 and emits nothing, which would read as "no adapter" below.
        Assert.AreEqual("", string.Join("; ", generatorDiagnostics.Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}")),
            "the generator must run without diagnostics");

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, updated);
    }

    // Every generated source that declares the given type, so a duplicate shows up as a count of two.
    private static List<string> Declaring(Dictionary<string, string> sources, string declaration) =>
        sources.Values.Where(text => text.Contains(declaration)).ToList();

    private static string Errors(Compilation compilation) =>
        string.Join("; ", compilation.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}"));

    /// <summary>
    /// The record generates the adapter over the interface's parameters, wrapping the type constructed from the one
    /// TargetArguments names, and the cast site's spelling compiles against it.
    /// </summary>
    [TestMethod]
    public void AWiderInterfaceRecordGeneratesAnAdapterOverTheInterfacesParameters()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run(WiderPointer, WiderValue);

        Assert.AreEqual("", Errors(updated), "the adapter and the cast site must compile");

        List<string> adapters = Declaring(sources, WiderAdapter);

        Assert.AreEqual(1, adapters.Count, $"one adapter was expected, saw: {string.Join(" | ", sources.Keys)}");
        StringAssert.Contains(adapters[0], "ж<global::go.probe_package.gval<V>>", "the adapter must wrap gval constructed at the interface's V");
    }

    /// <summary>
    /// The record is idempotent: written twice it still generates one adapter.
    /// </summary>
    [TestMethod]
    public void TwoWiderInterfaceRecordsOfOnePairGenerateOneAdapter()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run(WiderPointer, WiderPointer, WiderValue, WiderValue);

        Assert.AreEqual("", Errors(updated), "a second class of one name is CS0101");
        Assert.AreEqual(1, Declaring(sources, WiderAdapter).Count, $"one adapter was expected, saw: {string.Join(" | ", sources.Keys)}");
    }

    /// <summary>
    /// Control: TargetArguments naming a count other than the type's arity is not taken, so the wider adapter is not
    /// written and the cast site fails to bind (CS0246), as it did before the record field existed.
    /// </summary>
    [TestMethod]
    public void AMiscountedTargetArgumentsWritesNoWiderAdapter()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run(MiscountedPointer, WiderValue);

        Assert.AreEqual(0, Declaring(sources, WiderAdapter).Count, "no wider adapter was expected");
        StringAssert.Contains(Errors(updated), "CS0246", "the cast site must not bind");
    }

    /// <summary>
    /// The value record generates ONE value adapter over the interface's parameters, holding gval constructed at the
    /// interface's V, and the value cast site compiles against it. A partial of gval could not implement getter&lt;K, V&gt;.
    /// </summary>
    [TestMethod]
    public void AWiderValueRecordGeneratesAValueAdapterOverTheInterfacesParameters()
    {
        (Dictionary<string, string> sources, Compilation updated) = Run(WiderPointer, WiderValue, WiderValue);

        Assert.AreEqual("", Errors(updated), "the value adapter and the value cast site must compile");

        List<string> adapters = Declaring(sources, WiderValueAdapter);

        Assert.AreEqual(1, adapters.Count, $"one value adapter was expected, saw: {string.Join(" | ", sources.Keys)}");
        StringAssert.Contains(adapters[0], "global::go.probe_package.gval<V>", "the value adapter must hold gval constructed at the interface's V");
    }

    // A type with NO type parameters behind generic interfaces, two of them named Option in two packages. The cast sites
    // are the converter's: `return None{}` and `return &Count{}` in a function generic over T. The records' package class
    // comes first, since the generator writes into the first one of the file.
    private const string PlainPackageSource =
        """
        namespace go;

        public static partial class probe_package
        {
            public partial struct None
            {
                public int why;
            }

            public partial struct Count
            {
                public int n;
            }

            internal static int Name(this None n) => n.why;

            internal static int Name(this ж<Count> Ꮡc) => ++Ꮡc.Value.n;

            public partial interface Option<T>
            {
                int Name();
            }

            internal static Option<T> Find<T>() => new NoneᴠOption<T>(new None());

            internal static Option<T> Pointer<T>(ж<Count> c) => new CountжOption<T>(c);
        }

        public static partial class other_package
        {
            public partial interface Option<T>
            {
                int Name();
            }
        }
        """;

    private const string PlainValue = "[assembly: GoImplement(typeof(go.probe_package.None), typeof(go.probe_package.Option<>))]";

    private const string PlainPointer = "[assembly: GoImplement(typeof(go.probe_package.Count), typeof(go.probe_package.Option<>), Pointer = true)]";

    private const string PlainForeignValue = "[assembly: GoImplement(typeof(go.probe_package.None), typeof(go.other_package.Option<>))]";

    /// <summary>
    /// A type with no type parameters recorded against a generic interface's definition takes one adapter generic over the
    /// interface's parameters, by value and by pointer: a partial of None cannot name every Option&lt;T&gt;.
    /// </summary>
    [TestMethod]
    public void APlainTypeRecordGeneratesAnAdapterOverTheInterfacesParameters()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunSource(PlainPackageSource, PlainValue, PlainPointer);

        Assert.AreEqual("", Errors(updated), "the adapters and the cast sites must compile");
        Assert.AreEqual(1, Declaring(sources, "class NoneᴠOption<T> : global::go.probe_package.Option<T>").Count, $"one value adapter was expected, saw: {string.Join(" | ", sources.Keys)}");
        Assert.AreEqual(1, Declaring(sources, "class CountжOption<T> : global::go.probe_package.Option<T>").Count, $"one pointer adapter was expected, saw: {string.Join(" | ", sources.Keys)}");
    }

    /// <summary>
    /// Two interfaces of one simple name behind one plain type take two class names, the other package's qualified by its
    /// package, as the converter spells it at the cast site. One name for both was CS0102.
    /// </summary>
    [TestMethod]
    public void APlainTypeBehindTwoInterfacesOfOneNameTakesTwoAdapters()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunSource(PlainPackageSource, PlainValue, PlainPointer, PlainForeignValue);

        Assert.AreEqual("", Errors(updated), "both adapters must compile");
        Assert.AreEqual(1, Declaring(sources, "class NoneᴠOption<T> : global::go.probe_package.Option<T>").Count, "the package's own interface keeps the short name");
        Assert.AreEqual(1, Declaring(sources, "class Noneᴠother_Option<T> : global::go.other_package.Option<T>").Count, "the other package's interface is qualified");
    }

    // What the methods of the type and the interface settle is written in the record, the rest are the adapter's parameters:
    // `one` as `getter[K, int]`, `pair[A, B]` as `namer` where B is a string, `holder[N]` as `lister[K, list[N]]`, whose
    // constraint on N no placeholder meets.
    private const string SettledPackageSource =
        """
        namespace go;

        public static partial class probe_package
        {
            public partial interface getter<K, V>
            {
                V Get();
            }

            public partial struct one;

            internal static int Get(this one _) => 1;

            internal static getter<K, int> One<K>() => new oneᴠgetter<K>(new one());

            public partial interface namer
            {
                string Name();
            }

            public partial struct pair<A, B>
            {
                public A a;
                public B b;
            }

            internal static B Name<A, B>(this pair<A, B> p) => p.b;

            internal static namer Pair<T>(T v) => new pairᴠnamer<T>(new pair<T, string> { a = v, b = "b" });

            public interface number<T> where T : number<T>;

            public partial struct list<N> where N : number<N>;

            public partial struct holder<N> where N : number<N>;

            internal static list<N> List<N>(this holder<N> _) where N : number<N> => default;

            public partial interface lister<K, L>
            {
                L List();
            }

            internal static lister<K, list<N>> Holder<K, N>() where N : number<N> => new holderᴠlister<N, K>(new holder<N>());
        }
        """;

    private const string SettledInterface = "[assembly: GoImplement(typeof(go.probe_package.one), typeof(go.probe_package.getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(int) })]";

    private const string SettledStruct = "[assembly: GoImplement(typeof(go.probe_package.pair<,>), typeof(go.probe_package.namer), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(string) })]";

    private const string SettledConstrained = "[assembly: GoImplement(typeof(go.probe_package.holder<>), typeof(go.probe_package.lister<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.probe_package.list<>), typeof(go.golib.GoTypeParameter0) })]";

    /// <summary>
    /// An argument the record names is written into the adapter and an open one is a parameter of it, on the interface's side and
    /// on the type's. A definition takes the types after it as its arguments.
    /// </summary>
    [TestMethod]
    public void AnAdapterIsGenericOverWhatTheRecordLeavesOpen()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunSource(SettledPackageSource, SettledInterface, SettledStruct, SettledConstrained);

        Assert.AreEqual("", Errors(updated), "the adapters and the cast sites must compile");
        Assert.AreEqual(1, Declaring(sources, "class oneᴠgetter<K> : global::go.probe_package.getter<K, int>").Count, $"saw: {string.Join(" | ", sources.Keys)}");
        Assert.AreEqual(1, Declaring(sources, "class pairᴠnamer<A> : global::go.probe_package.namer").Count, $"saw: {string.Join(" | ", sources.Keys)}");
        Assert.AreEqual(1, Declaring(sources, "class holderᴠlister<N, K> : global::go.probe_package.lister<K, global::go.probe_package.list<N>>").Count, $"saw: {string.Join(" | ", sources.Keys)}");
    }
}
