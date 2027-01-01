// OwnCSharpFileTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Diagnostics;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A C# file that a person adds beside the converted ones (issue J569) is C#, and builds as in any project: no pass takes it for
/// converted Go. A call from it INTO Go still passes a plain literal as a Go string.
/// </summary>
/// <remarks>
/// Each arm runs every generator and every analyzer of go2cs-gen, with the real golib, over a converted main.cs and one more file.
/// RED before: Console.WriteLine("hi") was GO2CS0006, a [GeneratedRegex] method got a second body (CS0757), and a class named
/// ..._package in a namespace of the user's own was reopened (CS0260).
/// </remarks>
[TestClass]
public class OwnCSharpFileTests
{
    private const string Main =
        """
        namespace go.example.com;

        partial class main_package {

        public static object? Kept = 1;

        public static @string Describe(object x) {
            var m = new map<object, nint>{[(@string)"hi"] = 1};
            return (@string)$"{x.GetType().Name} {AreEqual(x, (@string)"hi")} {m[x]}";
        }

        public static @string Call(System.Func<object> f) => Describe(f());

        public static @string Generic<T>(T x) => (@string)typeof(T).Name;

        internal static void main() { MAIN }

        } // end main_package
        """;

    private const string PackageInfo = """[assembly: go.GoPackage("main")]""";

    private static readonly CSharpParseOptions s_parseOptions =
        new CSharpParseOptions(LanguageVersion.Latest).WithFeatures([new("InterceptorsNamespaces", "go2cs.Interceptors")]);

    private sealed record Built(Compilation Compilation, ImmutableArray<GeneratedSourceResult> Sources, Diagnostic[] Problems)
    {
        // What go2cs-gen writes for the user's file: nothing. ExtensionHostListGenerator's one file names every static class of the
        // assembly, for golib to look into, and adds nothing to any.
        public string[] ForTheUser =>
            [.. Sources.Where(source => source.HintName != ExtensionHostListGenerator.HintName && source.SourceText.ToString().Contains("MyApp")).Select(source => source.HintName)];

        public string Said => string.Join("\n", Problems.Select(problem => problem.ToString()));
    }

    private static Built Build(string own, string path = "Mine.cs", string main = "")
    {
        CSharpCompilation compilation = CSharpCompilation.Create(
            "own-csharp-file",
            [
                CSharpSyntaxTree.ParseText("global using static go.builtin;\n" + Main.Replace("MAIN", main), s_parseOptions, path: "main.cs"),
                CSharpSyntaxTree.ParseText(own, s_parseOptions, path: path)
            ],
            [
                .. ((string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!).Split(Path.PathSeparator)
                    .Where(file => Path.GetFileName(file).StartsWith("System.", StringComparison.Ordinal))
                    .Select(file => MetadataReference.CreateFromFile(file)),
                MetadataReference.CreateFromFile(typeof(golib::go.builtin).Assembly.Location)
            ],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true, nullableContextOptions: NullableContextOptions.Enable));

        Type[] types = [.. typeof(LiteralInterceptorGenerator).Assembly.GetTypes().Where(type => type is { IsAbstract: false, IsClass: true })];

        ISourceGenerator[] generators =
        [
            .. types.Where(type => typeof(IIncrementalGenerator).IsAssignableFrom(type) && type.IsDefined(typeof(GeneratorAttribute)))
                .Select(type => ((IIncrementalGenerator)Activator.CreateInstance(type)!).AsSourceGenerator()),
            .. types.Where(type => typeof(ISourceGenerator).IsAssignableFrom(type) && type.IsDefined(typeof(GeneratorAttribute)))
                .Select(type => (ISourceGenerator)Activator.CreateInstance(type)!)
        ];

        ImmutableArray<DiagnosticAnalyzer> analyzers =
            [.. types.Where(type => typeof(DiagnosticAnalyzer).IsAssignableFrom(type)).Select(type => (DiagnosticAnalyzer)Activator.CreateInstance(type)!)];

        Assert.IsTrue(generators.Length > 10 && analyzers.Length > 3, $"{generators.Length} generators and {analyzers.Length} analyzers found");

        GeneratorDriver driver = CSharpGeneratorDriver.Create(generators, parseOptions: s_parseOptions)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> generated);

        Diagnostic[] problems =
        [
            .. generated.Concat(updated.GetDiagnostics()).Concat(updated.WithAnalyzers(analyzers).GetAnalyzerDiagnosticsAsync().Result)
                .Where(diagnostic => diagnostic.Severity >= DiagnosticSeverity.Warning)
        ];

        return new Built(updated, [.. driver.GetRunResult().Results.SelectMany(result => result.GeneratedSources)], problems);
    }

    private static string Run(Built built)
    {
        Assert.AreEqual(0, built.Problems.Length, built.Said);

        using MemoryStream image = new();
        EmitResult emitted = built.Compilation.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics));

        return (string)Assembly.Load(image.ToArray()).GetType("MyApp.Mine")!.GetMethod("Run")!.Invoke(null, null)!;
    }

    private static string InMine(string body) => $"namespace MyApp; public static class Mine {{ public static string Run() {{ {body} }} static string Y(object o) => o.GetType().Name; }}";

    [TestMethod]
    [DataRow("""System.Console.Write("hi"); System.Console.WriteLine("hi"); return "";""", "", DisplayName = "Console")]
    [DataRow("""return new System.Text.StringBuilder("a").Append("b").Insert(0, "c").ToString();""", "cab", DisplayName = "StringBuilder")]
    [DataRow("""return string.Concat("a", "b") + string.Format("{0}", "c") + "x".Equals("x") + object.Equals("a", "b");""", "abcTrueFalse", DisplayName = "string")]
    [DataRow("""return Y("lit");""", "String", DisplayName = "a method of one's own")]
    [DataRow("""System.Func<object, string> f = Y; return f("lit");""", "String", DisplayName = "a delegate")]
    [DataRow("""object o = "x"; System.IComparable c = "y"; var d = new System.Collections.Generic.Dictionary<string, object> { ["a"] = "text" }; d.Add("b", "c"); return o.GetType().Name + c + d["b"];""", "Stringyc", DisplayName = "an object, an interface, a dictionary")]
    [DataRow("""var l = new System.Collections.Generic.List<object> { "one" }; l.Add("two"); return Same("a", "a") + l.Count; static string Same<T>(T x, T y) => typeof(T).Name + Equals(x, y);""", "StringTrue2", DisplayName = "a list, a generic method")]
    public void PlainCSharpBuildsAsInAnyProject(string body, string expected) => Assert.AreEqual(expected, Run(Build(InMine(body))));

    // What the guide asks for (ConsumingGoFromCSharp.md): a Go interface of one's own, marked, in a package class of one's own.
    [TestMethod]
    public void AMarkedGoInterfaceInAClassOfOnesOwnIsCompleted() =>
        Assert.AreEqual("True", Run(Build(
            """
            namespace MyApp;

            public static partial class shapes_package { [go.GoType] public partial interface Shape { double Area(); } }

            public class Square : shapes_package.Shape { public double Area() => 4; }

            public static class Mine { public static string Run() { object o = new Square(); System.Console.WriteLine("hi"); return $"{o is shapes_package.Shape}"; } }
            """)));

    // The control: the same line in the converted main.cs is refused.
    [TestMethod]
    public void TheSameLineInAConvertedFileIsRefused()
    {
        Built built = Build(InMine("""return "";"""), main: """System.Console.WriteLine("captured");""");

        Assert.AreEqual(1, built.Problems.Count(problem => problem.Id == "GO2CS0006"), built.Said);
        Assert.IsTrue(built.Problems.All(problem => problem.Location.GetLineSpan().Path == "main.cs"), built.Said);
    }

    // Go compares an any with "hi", and looks it up in a map: with a System.String both miss, with no error.
    [TestMethod]
    public void ALiteralPassedToGoIsAGoString() =>
        Assert.AreEqual("string True 1", Run(Build(InMine("""return go.example.com.main_package.Describe("hi");"""))));

    // Where that cannot be done the build says so, as before: a C# string would get there with no error.
    [TestMethod]
    [DataRow("""return go.example.com.main_package.Generic("hi");""", DisplayName = "a generic Go function")]
    [DataRow("""var m = new go.map<object, nint>(); m["hi"] = 1; return "";""", DisplayName = "the key of a Go map")]
    [DataRow("""var m = new go.map<nint, object> { [1] = "hi" }; return "";""", DisplayName = "a value of a Go map")]
    [DataRow("""go.example.com.main_package.Kept = "hi"; return "";""", DisplayName = "a Go variable")]
    [DataRow("""go.slice<object> s = ["hi"]; return $"{s}";""", DisplayName = "a collection written as a Go slice")]
    [DataRow("""go.slice<object> s = new object[] { "hi" }; return $"{s}";""", DisplayName = "an array turned into a Go slice")]
    [DataRow("""object? n = null; return go.example.com.main_package.Describe(n ?? "hi");""", DisplayName = "the other side of ??")]
    [DataRow("""var b = System.DateTime.Now.Year > 1; return go.example.com.main_package.Describe(b ? "hi" : (object)1);""", DisplayName = "a side of ?:")]
    [DataRow("""var n = System.DateTime.Now.Year; return go.example.com.main_package.Describe(n switch { 1 => (object)1, _ => "hi" });""", DisplayName = "an arm of switch")]
    [DataRow("""go.example.com.main_package.Kept ??= "hi"; return "";""", DisplayName = "a Go variable by ??=")]
    [DataRow("""(go.example.com.main_package.Kept, int k) = ("hi", 1); return $"{k}";""", DisplayName = "a tuple taken apart into a Go variable")]
    [DataRow("""((int j, go.example.com.main_package.Kept), int k) = ((2, "hi"), 1); return $"{j}{k}";""", DisplayName = "a tuple in a tuple")]
    [DataRow("""return go.example.com.main_package.Call(() => "hi");""", DisplayName = "the result of a lambda")]
    [DataRow("""return go.example.com.main_package.Call(() => { if (Y(1) == "") { return "hi"; } return 1; });""", DisplayName = "a return in a lambda")]
    public void ALiteralThatCannotReachGoAsAGoStringIsRefused(string body)
    {
        Built built = Build(InMine(body));
        Assert.IsTrue(built.Problems.Any(problem => problem.Id is "GO2CS0004" or "GO2CS0005"), $"nothing refused: {built.Said}");
    }

    // The same forms where nothing goes into Go.
    [TestMethod]
    public void TheSameFormsInPlainCSharpBuild() =>
        Assert.AreEqual("hi hi hi hi hi hi 1 hi", Run(Build(InMine(
            """
            System.Collections.Generic.List<object> l = ["hi"]; object[] a = { "hi" }; object? n = null; object? m = null; m ??= "hi";
            (object t, go.example.com.main_package.Kept) = ("hi", 1); System.Func<object> f = () => { return "hi"; };
            return $"{l[0]} {a[0]} {n ?? "hi"} {m} {t} {f()} {go.example.com.main_package.Kept} {(a.Length == 1 ? "hi" : (object)1)}";
            """))));

    // The regex's body comes from .NET's own generator, which does not run here: CS8795 is its place, and CS0757 a second body.
    [TestMethod]
    [DataRow("Mine.cs")]
    [DataRow("Mine_impl.cs")]
    public void AMethodAnotherGeneratorCompletesGetsNoStub(string path)
    {
        Built built = Build("""namespace MyApp; public static partial class Rx { [System.Text.RegularExpressions.GeneratedRegex("[a-z]+")] public static partial System.Text.RegularExpressions.Regex Word(); }""", path);

        Assert.IsTrue(built.Problems.Length == 1 && built.Problems[0].Id == "CS8795", built.Said);
        Assert.AreEqual(0, built.ForTheUser.Length, string.Join("\n", built.ForTheUser));
    }

    // Names that look like go2cs's own, by chance, in a namespace of the user's own.
    [TestMethod]
    [DataRow("Mine.cs")]
    [DataRow("Mine_impl.cs")]
    public void ClassesNamedLikeAPackageByChanceAreLeftAlone(string path)
    {
        Built built = Build(
            """
            namespace MyApp;

            public class gift_package
            {
                public struct Ribbon { public int Length; public interface IBow { } }
                public enum Kind { Plain }
            }

            public static class toy_package
            {
                public static void Play(this ref Size size) => size.W = 7;
                public static int Wide(this Size size) => size.W;
                public interface IToy { string Name { get; } }
            }

            public partial class part_package { public struct Piece { public int N; } public record struct Pair(int A, int B); static void init() { } }

            public struct Size { public int W; }

            public class Car : toy_package.IToy { public string Name => "car"; }

            public static class Mine
            {
                public static string Run()
                {
                    var size = new Size();
                    size.Play();
                    System.Console.WriteLine("hi");

                    return $"{size.Wide()} {new gift_package.Ribbon { Length = 2 }.Length} {new Car().Name} {new part_package.Pair(1, 2)}";
                }
            }
            """, path);

        Assert.AreEqual("7 2 car Pair { A = 1, B = 2 }", Run(built));

        // A partial class is reopened for one thing, the list that keeps the fields of its structs in a trimmed program.
        CollectionAssert.AreEqual(new[] { "MyApp.part_package.GoTypeRegistry.g.cs" }, built.ForTheUser);
    }
}
