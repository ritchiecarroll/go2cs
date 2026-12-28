// GoMethodSourceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Guards the generated method source (golib's IGoMethodSource, MethodSource.cs): every GENERIC value type with Go methods
/// answers each method closed over its own type parameters, through a delegate compiled code creates, so golib never
/// needs MakeGenericMethod to bind a generic type's method (Native AOT finds code only for an instantiation it compiled).
/// GolibTests' GenericMethodSourceTests holds golib to taking the source; this holds the generator to writing one that
/// compiles and answers correctly when executed.
/// </summary>
[TestClass]
public class GoMethodSourceTests
{
    private const string Path = @"C:\go2cs\src\core\stest\stest.cs";

    // Two type parameters, a value method, and a pointer method emitted `this ref` (answered by RecvGenerator's ж twin),
    // declared over type parameters named apart from the type's, as Go allows (`func (p *Pair[A, B]) Swap(v B) B`).
    private const string Package =
        """
        using System.Reflection;

        namespace go;

        [GoPackage("stest")]
        public static partial class stest_package
        {
            public partial struct Pair<K, V> { public K k; public V v; }
            public partial struct Plain { public nint n; }

            public static @string String<K, V>(this Pair<K, V> p) => (@string)$"{p.k}={p.v}";

            public static B Swap<A, B>(this ref Pair<A, B> p, B v)
            {
                B old = p.v;
                p.v = v;
                return old;
            }

            public static nint Get(this Plain p) => p.n;

            // Executed by the test: the source's methods, closed over <@string, nint>, called on a value and on a box.
            public static string Probe()
            {
                IGoMethodSource source = default(Pair<@string, nint>);
                MethodInfo text = source.GoMethod("String", false)!;
                MethodInfo swap = source.GoMethod("Swap", true)!;
                ж<Pair<@string, nint>> box = Ꮡ(new Pair<@string, nint> { k = "z", v = 26 });
                object? old = swap.Invoke(null, [box, (nint)5]);

                return $"{text.Invoke(null, [box.Value])} {old} {box.Value.v} {text.ContainsGenericParameters} {swap.GetParameters()[0].ParameterType.Name} " +
                       $"{source.GoMethod("Swap", false) is null} {source.GoMethod("Missing", false) is null}";
            }
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static (Dictionary<string, string> sources, Diagnostic[] errors, Compilation output) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("stest",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\stest\obj\stest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        // RecvGenerator runs too, so the ж<Pair> twin the pointer arm names exists to resolve against.
        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> sources = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => tree.FilePath.EndsWith(".MethodSource.g.cs", StringComparison.Ordinal))
            .ToDictionary(tree => System.IO.Path.GetFileName(tree.FilePath), tree => tree.ToString());

        // The executed compilation is the package with the parts under test: the method source, and RecvGenerator's ж
        // twins it names. The type's main generated part is left out, because this harness's Roslyn cannot resolve its
        // ToString's string.Join over the net10 reference assemblies (CS0121); the real builds compile it.
        Compilation executed = compilation.AddSyntaxTrees(output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => tree.FilePath.EndsWith(".MethodSource.g.cs", StringComparison.Ordinal) || tree.FilePath.Contains("go2cs.RecvGenerator")));

        Diagnostic[] errors = [.. executed.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)];

        return (sources, errors, executed);
    }

    [TestMethod]
    public void AGenericTypesSourceAnswersEachMethodClosedOverItsOwnParameters()
    {
        (Dictionary<string, string> sources, Diagnostic[] errors, Compilation output) = Run();

        Assert.AreEqual(0, errors.Length, "the package, its method source and the ж twins compile: " + string.Join("; ", errors.Take(3)));

        string source = sources.Single().Value;
        StringAssert.Contains(source, "partial struct Pair<K, V> : global::go.IGoMethodSource");
        StringAssert.Contains(source, "private delegate V ᴛGoMethod1(global::go.ж<global::go.stest_package.Pair<K, V>> recv, V arg1);",
            "the pointer method is named through its ж twin, over the TYPE's parameters");
        StringAssert.Contains(source, "(\"Swap\", true) => ((ᴛGoMethod1)global::go.stest_package.Swap<K, V>).Method,");

        using MemoryStream image = new();
        Assert.IsTrue(output.Emit(image).Success, "the package emits an assembly");

        System.Reflection.MethodInfo probe = Assembly.Load(image.ToArray()).GetType("go.stest_package", throwOnError: true)!.GetMethod("Probe")!;

        Assert.AreEqual("z=5 26 5 False ж`1 True True", probe.Invoke(null, null));
    }

    // A generic struct over an embedded one: Go's methods of `cache` are its own Size, and Lock, Name and seal of `gate`.
    private const string EmbedPackage =
        """
        namespace go;

        [GoPackage("etest")]
        public static partial class etest_package
        {
            public partial struct gate { internal nint n; }

            public static void Lock(this ref gate g) => g.n++;
            public static @string Name(this gate g, params ReadOnlySpan<nint> more) => "gate"u8;
            internal static nint seal(this ж<gate> Ꮡg) => 1;

            public partial struct cache<K, V> {
                internal partial ref gate gate { get; }
                public V v;
            }

            public static nint Size<K, V>(this cache<K, V> c) => 1;

            // Declared on the type, so the embed's Name of this one is hidden.
            public partial struct named<T> {
                internal partial ref gate gate { get; }
            }

            public static nint Name<T>(this named<T> c) => 2;

            // Through an embedded pointer, the embed's pointer methods are the struct's own value methods.
            public partial struct held<T> {
                internal partial ref ж<gate> gate { get; }
            }
        }
        """;

    /// <summary>
    /// The methods a generic struct promotes from an embedded field are written by the type's own generated part, not by the
    /// converter, and the source answers them too: `any(&amp;c).(sync.Locker)` of a cache[K, V] that embeds a sync.Mutex
    /// panicked under Native AOT ("cannot close method Lock ... over its type arguments").
    /// </summary>
    [TestMethod]
    public void AMethodPromotedFromAnEmbeddedFieldIsInTheSource()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("etest",
            [CSharpSyntaxTree.ParseText(EmbedPackage, options, path: @"C:\go2cs\src\core\etest\etest.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\etest\obj\etest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        SyntaxTree[] generated = [.. output.SyntaxTrees.Except(compilation.SyntaxTrees)];
        string part(string type) => string.Join("\n", generated.Where(tree => tree.FilePath.Contains(type) && !tree.FilePath.Contains(".Method")).Select(tree => tree.ToString()));
        string source(string type) => generated.SingleOrDefault(tree => tree.FilePath.Contains(type) && tree.FilePath.EndsWith(".MethodSource.g.cs", StringComparison.Ordinal))?.ToString() ?? "";

        string cache = source("cache");
        string shown = $"\nthe source:\n{cache}\nthe type's part:\n{part("cache")}";

        StringAssert.Contains(cache, "(\"Size\", false) =>", "its own method" + shown);
        StringAssert.Contains(cache, "(\"Lock\", true) =>", "the embed's pointer method" + shown);
        StringAssert.Contains(cache, "(\"Name\", false) =>", "the embed's value method" + shown);
        StringAssert.Contains(cache, "(\"seal\", true) =>", "an unexported one, which an interface of the package can ask for" + shown);
        Assert.IsFalse(cache.Contains("(\"Lock\", false)"), "a pointer method is not in the value's set" + shown);
        Assert.IsFalse(cache.Contains("(\"Name\", true)"), "a value method is one candidate, its own form" + shown);

        string named = source("named");
        Assert.AreEqual(2, named.Split("(\"Name\", false) =>").Length, "one Name, the type's own:\n" + named);
        StringAssert.Contains(named, "etest_package.Name<T>).Method", "the type's own:\n" + named);

        // golib asks a value of `held` for Lock by reference, and a pointer to one for the ж<T> form.
        string held = source("held");
        StringAssert.Contains(held, "(\"Lock\", false) =>", "a pointer embed's pointer method, of the value:\n" + held);
        StringAssert.Contains(held, "(\"Lock\", true) =>", "and of a pointer to it:\n" + held + "\n" + part("held"));
        StringAssert.Contains(held, "(\"Name\", false) =>", "a pointer embed's value method:\n" + held);
        Assert.IsFalse(held.Contains("(\"Name\", true)"), "a value method is one candidate:\n" + held);

        // The delegates and the method groups bind: no error lies in a method source. (GenTests' Roslyn has no partial
        // properties, so the embeds' own declarations report errors, as in GenericPointerEmbedPromotionTests.)
        Diagnostic[] errors = [.. output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error &&
            diagnostic.Location.SourceTree?.FilePath.EndsWith(".MethodSource.g.cs", StringComparison.Ordinal) == true)];

        Assert.AreEqual(0, errors.Length, string.Join("\n", errors.Take(5)) + shown);
    }

    // Generic structs over embedded INTERFACES: `both` promotes two, one with a method of its own name and a constraint on
    // its parameter; `plain` is not generic.
    private const string InterfacePackage =
        """
        using go;

        [assembly: GoImplement(typeof(go.itest_package.both<>), typeof(go.itest_package.Reader), Promoted = true)]
        [assembly: GoImplement(typeof(go.itest_package.both<>), typeof(go.itest_package.Namer), Promoted = true)]
        [assembly: GoImplement<go.itest_package.plain, go.itest_package.Namer>(Promoted = true)]

        namespace go;

        [GoPackage("itest")]
        public static partial class itest_package
        {
            public interface Reader { (nint n, error err) Read(slice<byte> p); void Skip(nint @in, params ReadOnlySpan<nint> more); }
            public interface Namer { @string Name(); }

            [GoType] public partial struct both<T> where T : struct { public Reader Reader; public Namer Namer; public T v; }
            [GoType] public partial struct plain { public Namer Namer; }

            public static nint Size<T>(this both<T> b) where T : struct => 1;
        }
        """;

    /// <summary>
    /// The methods a generic struct promotes from an embedded INTERFACE are ImplementGenerator's, one class for each
    /// interface; each class answers its own, and the struct asks the class golib names (IGoPromotedMethodSource).
    /// </summary>
    [TestMethod]
    public void AMethodPromotedFromAnEmbeddedInterfaceIsInItsClasssSource()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("itest",
            [CSharpSyntaxTree.ParseText(InterfacePackage, options, path: @"C:\go2cs\src\core\itest\package_info.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\itest\obj\itest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        SyntaxTree[] generated = [.. output.SyntaxTrees.Except(compilation.SyntaxTrees)];
        string shown = "\n" + string.Join("\n", generated.Where(tree => tree.FilePath.Contains("ImplementGenerator")).Select(tree => $"{tree.FilePath}\n{tree}"));

        string part = generated.Single(tree => tree.FilePath.EndsWith(".PromotedMethodSource.g.cs", StringComparison.Ordinal)).ToString();
        StringAssert.Contains(part, "partial struct both<T> : global::go.golib.IGoPromotedMethodSource", "one part, and none for plain" + shown);
        StringAssert.Contains(part, "host == typeof(global::go.itestᴛbothᴛReaderᴛpromoted) ? global::go.itestᴛbothᴛReaderᴛpromoted.ᴛGoMethod<T>(name) :", shown);
        StringAssert.Contains(part, "host == typeof(global::go.itestᴛbothᴛNamerᴛpromoted) ? global::go.itestᴛbothᴛNamerᴛpromoted.ᴛGoMethod<T>(name) :", shown);

        string hosts = string.Join("\n", generated.Where(tree => tree.FilePath.Contains("both<T>-") || tree.FilePath.Contains("both_T_-")).Select(tree => tree.ToString()));

        foreach (string name in (string[])["Read", "Skip", "Name"])
            StringAssert.Contains(hosts, $"\"{name}\" => ((ᴛGoMethod", shown);

        Assert.IsFalse(generated.Any(tree => tree.FilePath.Contains("plain") && tree.ToString().Contains("ᴛGoMethod")), "plain is not generic" + shown);

        Diagnostic[] errors = [.. output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error &&
            diagnostic.Location.SourceTree?.FilePath.Contains("ImplementGenerator") == true)];

        Assert.AreEqual(0, errors.Length, string.Join("\n", errors.Take(5)) + shown);
    }

    // A defined type over anything but a func is a struct in C#, so it carries the table too.
    [TestMethod]
    [DataRow("num:nint")]
    [DataRow("@string")]
    [DataRow("[3]T")]
    [DataRow("[]T")]
    [DataRow("map[@string, T]")]
    [DataRow("chan T")]
    public void ADefinedTypeOfEveryStructKindCarriesTheSource(string definition)
    {
        string package = $"using go;\n\nnamespace go;\n\n[GoPackage(\"stest\")]\npublic static partial class stest_package\n{{\n    public partial struct Defined<T> /*{definition}*/;\n\n    public static nint Get<T>(this Defined<T> d) => 1;\n}}\n";
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(CSharpCompilation.Create("stest", [CSharpSyntaxTree.ParseText(package, options, path: Path)], References(),
                new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true)), out Compilation output, out _);

        StringAssert.Contains(string.Concat(output.SyntaxTrees.Where(tree => tree.FilePath.EndsWith(".MethodSource.g.cs", StringComparison.Ordinal))),
            "(\"Get\", false) => ((ᴛGoMethod0)global::go.stest_package.Get<T>).Method,");
    }

    [TestMethod]
    public void ANonGenericTypeCarriesNoSource()
    {
        Assert.IsFalse(Run().sources.Keys.Any(name => name.Contains("Plain")), "Plain is not generic");
    }
}
