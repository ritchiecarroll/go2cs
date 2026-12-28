// BoundedGoroutineInterceptorGeneratorTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// BoundedGoroutineInterceptorGenerator: a <c>go</c> statement the converter proved cannot recurse is recorded in
/// package_info.cs by the position of its <c>goǃ</c> call, and the generator starts exactly that call on the bounded
/// reservation, through the same rung's <c>GoStack</c>-marked twin, with the call's own caller information. A record
/// that does not land on a call of an unmarked rung is GO2CS0010, never a skipped record, so a stale record cannot put an
/// unproved goroutine on the small reservation.
/// </summary>
/// <remarks>
/// Each arm runs the REAL generator over an in-memory compilation, then EMITS and RUNS it: golib's stand-in launchers
/// report which rung ran, with which reservation and from which line, so an interception is proved by what the program
/// does, not by the generated text. The planted-stale arm was RED with the generator's landing check disabled (the record
/// was skipped and the build went green), and green with it restored.
/// </remarks>
[TestClass]
public class BoundedGoroutineInterceptorGeneratorTests
{
    // golib's shapes: the unmarked rungs, each ending with the caller-information pair, and their GoStack-marked twins.
    // A launcher runs its goroutine inline and appends "<reservation>:<rung>@<caller line>" to Trace.
    private const string Golib =
        """
        using System.Runtime.CompilerServices;

        namespace go
        {
            public enum GoStack { Default, Bounded }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public sealed class GoBoundedGoroutineAttribute(string file, int line, int column) : System.Attribute
            {
                public string File => file;
                public int Line => line;
                public int Column => column;
                public GoBoundedGoroutineAttribute(string file, int line, int column, int ordinal, bool returnsValue) : this(file, line, column) => ReturnsValue = returnsValue;
                public bool? ReturnsValue { get; }
            }

            public static class builtin
            {
                public static string Trace = "";

                private static void Note(GoStack stack, string rung, int line) => Trace += (Trace.Length > 0 ? "," : "") + $"{(stack == GoStack.Bounded ? "bounded" : "default")}:{rung}@{line}";

                public static void goǃ(System.Threading.WaitCallback action, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(GoStack.Default, "WaitCallback", ᴛcallerLine); action(null); }
                public static void goǃ(System.Action action, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(GoStack.Default, "Action", ᴛcallerLine); action(); }
                public static void goǃ<T>(System.Action<T> action, T arg, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(GoStack.Default, "Action1", ᴛcallerLine); action(arg); }
                public static void goǃ<T1, T2>(System.Action<T1, T2> action, T1 arg1, T2 arg2, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(GoStack.Default, "Action2", ᴛcallerLine); action(arg1, arg2); }
                public static void goǃ<T, TResult>(System.Func<T, TResult> action, T arg, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(GoStack.Default, "Func1", ᴛcallerLine); action(arg); }

                public static void goǃ(System.Threading.WaitCallback action, GoStack stack, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(stack, "WaitCallback", ᴛcallerLine); action(null); }
                public static void goǃ(System.Action action, GoStack stack, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(stack, "Action", ᴛcallerLine); action(); }
                public static void goǃ<T>(System.Action<T> action, T arg, GoStack stack, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(stack, "Action1", ᴛcallerLine); action(arg); }
                public static void goǃ<T1, T2>(System.Action<T1, T2> action, T1 arg1, T2 arg2, GoStack stack, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(stack, "Action2", ᴛcallerLine); action(arg1, arg2); }
                public static void goǃ<T, TResult>(System.Func<T, TResult> action, T arg, GoStack stack, [CallerFilePath] string ᴛcallerFile = "", [CallerLineNumber] int ᴛcallerLine = 0) { Note(stack, "Func1", ᴛcallerLine); action(arg); }

                public static void other(System.Action action) => action();
            }

            public sealed class ж<T>
            {
                public T val = default!;
            }
        }
        """;

    private static readonly CSharpParseOptions s_parseOptions =
        new CSharpParseOptions(LanguageVersion.Latest).WithFeatures([new("InterceptorsNamespaces", "go2cs.Interceptors")]);

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        return
        [
            MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
            MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll")),
            MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Threading.ThreadPool.dll"))
        ];
    }

    private sealed record Run(Compilation Updated, ImmutableArray<Diagnostic> GeneratorDiagnostics, ImmutableArray<GeneratedSourceResult> Sources);

    // The converted file: main_package.Body() runs `body` and answers golib's trace. Every `goǃ(` the body holds is
    // written on a line of its own, so a statement's line is the line its `goǃ` text starts on.
    private static string MainSource(string body, string members = "") =>
        $$"""
        using static go.builtin;

        namespace go
        {
            public static partial class main_package
            {
                private struct hidden { public int n; }

                private static int Leaf(int n) => n + 1;
                {{members}}

                // A converted value-receiver method and two same-named methods that disagree on returning a value; the box
                // overloads (`Ꮡw.send`) and the boxes come from a sibling generator (AddsABoxOverload).
                internal struct watcher { public int n; }
                internal static void send(this ref watcher w, int v) => w.n = v;
                internal static void tick(this ref watcher w) => w.n++;
                internal static int pick(this ref watcher w, int v) => v;
                internal static void pick(this ref watcher w, string v) { }

                public static string Body()
                {
                    builtin.Trace = "";
                    {{body}}
                    return builtin.Trace;
                }
            }
        }
        """;

    // The position of the nth (0-based) `goǃ(` in the converted file: its 1-based line and UTF-16 column.
    private static (int line, int column) Site(string source, int nth)
    {
        int index = -1;

        for (int i = 0; i <= nth; i++)
        {
            index = source.IndexOf("goǃ(", index + 1, StringComparison.Ordinal);
            Assert.IsTrue(index >= 0, $"the fixture holds no goǃ call #{nth}");
        }

        string before = source.Substring(0, index);
        int line = before.Count(c => c == '\n') + 1;
        int column = index - (before.LastIndexOf('\n') + 1) + 1;

        return (line, column);
    }

    private static string Record(string file, (int line, int column) site) => $"[assembly: go.GoBoundedGoroutine(\"{file}\", {site.line}, {site.column})]";

    // A record that says whether the call returns a value, as the converter writes it for a method of another package.
    private static string Record(string file, (int line, int column) site, bool returnsValue) =>
        $"[assembly: go.GoBoundedGoroutine(\"{file}\", {site.line}, {site.column}, 0, {(returnsValue ? "true" : "false")})]";

    private static Run Generate(string mainSource, IEnumerable<string> records, IIncrementalGenerator? sibling = null, string mainPath = "main.cs")
    {
        CSharpCompilation compilation = CSharpCompilation.Create(
            "bounded-goroutine-test",
            [
                CSharpSyntaxTree.ParseText(Golib, s_parseOptions, path: "golib_stand_in_impl.cs"),
                CSharpSyntaxTree.ParseText(string.Join("\r\n", records), s_parseOptions, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(mainSource, s_parseOptions, path: mainPath)
            ],
            CoreReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, nullableContextOptions: NullableContextOptions.Enable));

        ISourceGenerator[] generators = sibling is null
            ? [new BoundedGoroutineInterceptorGenerator().AsSourceGenerator()]
            : [new BoundedGoroutineInterceptorGenerator().AsSourceGenerator(), sibling.AsSourceGenerator()];

        GeneratorDriver driver = CSharpGeneratorDriver.Create(generators, parseOptions: s_parseOptions);
        driver = driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> diagnostics);

        return new Run(updated, diagnostics, [.. driver.GetRunResult().Results.SelectMany(result => result.GeneratedSources)]);
    }

    // Emits the compilation, runs main_package.Body() and answers golib's trace.
    private static string Execute(Compilation compilation)
    {
        using MemoryStream image = new();
        EmitResult emitted = compilation.Emit(image);

        Assert.IsTrue(emitted.Success, $"the fixture must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        Assembly assembly = Assembly.Load(image.ToArray());

        return (string)assembly.GetType("go.main_package")!.GetMethod("Body")!.Invoke(null, null)!;
    }

    private static string[] Mismatches(Run run) =>
        [.. run.GeneratorDiagnostics.Where(diagnostic => diagnostic.Id == "GO2CS0010").Select(diagnostic => diagnostic.GetMessage())];

    [TestMethod]
    [DataRow("goǃ(() => { });", "Action", DisplayName = "a parameterless lambda")]
    [DataRow("goǃ(ᴛ1 => Leaf(ᴛ1), 4);", "Func1", DisplayName = "a one-argument expression lambda whose call returns a value")]
    [DataRow("goǃ(ᴛ1 => { Leaf(ᴛ1); }, 4);", "Action1", DisplayName = "a one-argument block lambda")]
    [DataRow("goǃ((ᴛ1, ᴛ2) => { }, new hidden(), 2);", "Action2", DisplayName = "a generic rung over a private type no generated file can name")]
    [DataRow("goǃ(Leaf, 4);", "Func1", DisplayName = "a method group with a result")]
    public void ARecordedGoStatementStartsOnTheBoundedReservationFromItsOwnLine(string statement, string rung)
    {
        string source = MainSource(statement);
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", site)]);

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual(1, run.Sources.Length, "one generated file for the compilation's records");
        Assert.AreEqual($"bounded:{rung}@{site.line}", Execute(run.Updated));
    }

    // Only the recorded call moves: the unrecorded one beside it keeps the default reservation.
    [TestMethod]
    public void AGoStatementWithoutARecordKeepsTheDefaultReservation()
    {
        string source = MainSource("goǃ(() => { });\r\n                goǃ(() => { });");
        (int line, int column) recorded = Site(source, 1);
        Run run = Generate(source, [Record("main.cs", recorded)]);

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual($"default:Action@{recorded.line - 1},bounded:Action@{recorded.line}", Execute(run.Updated));
    }

    // The control: without a record nothing is generated and every call keeps the default reservation.
    [TestMethod]
    public void WithoutRecordsNothingIsGenerated()
    {
        string source = MainSource("goǃ(() => { });");
        Run run = Generate(source, []);

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length);
        Assert.AreEqual(0, run.Sources.Length);
        Assert.AreEqual($"default:Action@{Site(source, 0).line}", Execute(run.Updated));
    }

    // A sibling generator's member, like a field property GoFieldAccess records: every generator reads the same input, so
    // to this one the goroutine's body names a member that does not exist yet. The call still binds one rung.
    private sealed class AddsAMember : IIncrementalGenerator
    {
        public void Initialize(IncrementalGeneratorInitializationContext context) =>
            context.RegisterSourceOutput(context.CompilationProvider, static (production, _) =>
                production.AddSource("added.g.cs", "namespace go { public static partial class main_package { public static int Added => 7; } }"));
    }

    [TestMethod]
    [DataRow("goǃ(() => { int x = Added; });", "Action", DisplayName = "a lambda body naming a sibling generator's member")]
    [DataRow("goǃ(() => Leaf(Added));", "Action", DisplayName = "a parameterless expression lambda whose call returns a value")]
    [DataRow("goǃ(ᴛ1 => Leaf(ᴛ1), Added);", "Func1", DisplayName = "an argument the sibling supplies, to an expression lambda")]
    [DataRow("goǃ(ᴛ1 => { Leaf(ᴛ1); }, Added);", "Action1", DisplayName = "an argument the sibling supplies, to a block lambda")]
    [DataRow("goǃ(Leaf, Added);", "Func1", DisplayName = "a method group with a result, beside a sibling member")]
    public void ACallThatBindsOnlyAfterASiblingGeneratorIsStillIntercepted(string statement, string rung)
    {
        string source = MainSource(statement);
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", site)], sibling: new AddsAMember());

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual($"bounded:{rung}@{site.line}", Execute(run.Updated));
    }

    // go2cs-gen's pointer-receiver box overloads, and a box only a sibling supplies (a field property's, `r.root`).
    private sealed class AddsABoxOverload : IIncrementalGenerator
    {
        public void Initialize(IncrementalGeneratorInitializationContext context) =>
            context.RegisterSourceOutput(context.CompilationProvider, static (production, _) =>
                production.AddSource("box.g.cs",
                    "namespace go { public static partial class main_package { " +
                    "internal static ж<watcher> AddedBox => new(); " +
                    "internal static void send(this ж<watcher> w, int v) => w.val.n = v; " +
                    "internal static void tick(this ж<watcher> w) => w.val.n++; " +
                    "internal static int pick(this ж<watcher> w, int v) => v; } }"));
    }

    // A method group whose receiver or overload only a sibling supplies does not resolve here, as at the census's six
    // behavioral sites (`goǃ(Ꮡs.send, (nint)7)`, `goǃ(r.root.release)`): RED, GO2CS0010 on a valid build, before the
    // name lookup. Every method the name can mean agrees on returning no value, so the rung is the void one.
    [TestMethod]
    [DataRow("var Ꮡw = new ж<watcher>(); goǃ(Ꮡw.send, 7);", "Action1", DisplayName = "a box overload of a converted method")]
    [DataRow("goǃ(AddedBox.send, 7);", "Action1", DisplayName = "a box overload on a receiver the sibling supplies")]
    [DataRow("goǃ(AddedBox.tick);", "Action", DisplayName = "a parameterless box overload: its methods' parameter count rules out WaitCallback")]
    public void AMethodGroupOnlyASiblingResolvesIsInterceptedByWhatItsNameMeans(string statement, string rung)
    {
        string source = MainSource(statement);
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", site)], sibling: new AddsABoxOverload());

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual($"bounded:{rung}@{site.line}", Execute(run.Updated));
    }

    // The package with its methods in holders, as the converter declares them: Body() runs `inPackage` in the package
    // class and then tracker's method run, which runs `inHolder` in tracker's holder. inbox's methods are in inbox's.
    private static string HolderSource(string inPackage, string inHolder) =>
        $$"""
        using static go.builtin;

        namespace go
        {
            using static main_package;

            public class GoMethodHostAttribute(System.Type receiver) : System.Attribute
            {
                public System.Type Receiver { get; } = receiver;
            }

            public static partial class main_package
            {
                internal struct inbox { public int n; }
                internal struct tracker { public inbox @in; }

                public static string Body()
                {
                    builtin.Trace = "";
                    {{inPackage}}
                    tracker t = new();
                    t.run();
                    return builtin.Trace;
                }
            }

            [GoMethodHost(typeof(main_package.inbox))]
            public static partial class mainᴛinbox
            {
                internal static void send(this ref inbox i, int v) => i.n = v;
                internal static void tick(this ref inbox i) => i.n++;
            }

            [GoMethodHost(typeof(main_package.tracker))]
            public static partial class mainᴛtracker
            {
                internal static void run(this ref tracker t)
                {
                    {{inHolder}}
                }
            }
        }
        """;

    // The box overloads go2cs-gen writes into inbox's holder, and a box only a sibling supplies.
    private sealed class AddsAHolderBoxOverload : IIncrementalGenerator
    {
        public void Initialize(IncrementalGeneratorInitializationContext context) =>
            context.RegisterSourceOutput(context.CompilationProvider, static (production, _) =>
                production.AddSource("holderbox.g.cs",
                    "namespace go { public static partial class main_package { internal static ж<inbox> AddedInbox => new(); } " +
                    "public static partial class mainᴛinbox { " +
                    "internal static void send(this ж<main_package.inbox> i, int v) => i.val.n = v; " +
                    "internal static void tick(this ж<main_package.inbox> i) => i.val.n++; } }"));
    }

    // AMethodGroupOnlyASiblingResolvesIsInterceptedByWhatItsNameMeans, with the methods where the converter declares
    // them: in the receiver type's holder, which neither the package class nor another type's holder has in scope by
    // name. RED before the holders of the package were read: GO2CS0010 on a valid build, at the behavioral project
    // GoStmtReceiverBoxGroup's `goǃ(Ꮡt.Ꮡin.send)`.
    [TestMethod]
    [DataRow("", "goǃ(AddedInbox.send, 7);", "Action1", DisplayName = "from another type's holder")]
    [DataRow("", "goǃ(AddedInbox.tick);", "Action", DisplayName = "from another type's holder, parameterless")]
    [DataRow("goǃ(AddedInbox.send, 7);", "", "Action1", DisplayName = "from the package class")]
    [DataRow("goǃ(AddedInbox.tick);", "", "Action", DisplayName = "from the package class, parameterless")]
    public void AMethodGroupNamingAMethodOfAnotherHolderIsInterceptedByWhatItsNameMeans(string inPackage, string inHolder, string rung)
    {
        string source = HolderSource(inPackage, inHolder);
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", site)], sibling: new AddsAHolderBoxOverload());

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual($"bounded:{rung}@{site.line}", Execute(run.Updated));
    }

    // Another package's method on a box only a sibling supplies (`goǃ(s.ᏑP.Stop)`, a field's box). No name in this
    // compilation means the method, or a method of this package has the name (Leaf returns a value, and Quiet does not), so
    // the record says whether it returns one. RED before it did: GO2CS0010 on a valid build (issue 138).
    private sealed class AddsAFieldBoxOfAnotherPackage : IIncrementalGenerator
    {
        public void Initialize(IncrementalGeneratorInitializationContext context) =>
            context.RegisterSourceOutput(context.CompilationProvider, static (production, _) =>
                production.AddSource("fieldbox.g.cs",
                    "namespace go { public static partial class main_package { internal static ж<lib_package.Pump> AddedPump => new(); } " +
                    "public static class lib_package { public struct Pump { public int n; } } " +
                    "public static class libᴛPump { " +
                    "public static void Stop(this ж<lib_package.Pump> p) => p.val.n++; " +
                    "public static void Leaf(this ж<lib_package.Pump> p, int v) => p.val.n = v; " +
                    "public static int Quiet(this ж<lib_package.Pump> p, int v) => v; } }"));
    }

    [TestMethod]
    [DataRow("goǃ(AddedPump.Stop);", false, "Action", DisplayName = "no result and no argument: not a WaitCallback")]
    [DataRow("goǃ(AddedPump.Leaf, 7);", false, "Action1", DisplayName = "no result, where this package's method of the name has one")]
    [DataRow("goǃ(AddedPump.Quiet, 7);", true, "Func1", DisplayName = "a result, where this package's method of the name has none")]
    [DataRow("goǃ(ᴛ1 => AddedPump.Quiet(ᴛ1), 7);", true, "Func1", DisplayName = "a result, through an expression lambda")]
    [DataRow("goǃ(() => AddedPump.Quiet(7));", true, "Action", DisplayName = "a result that a parameterless lambda drops")]
    public void AMethodOfAnotherPackageIsInterceptedByWhatItsRecordSays(string statement, bool returnsValue, string rung)
    {
        string source = MainSource(statement, "internal static void Quiet(int v) { }");
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", site, returnsValue)], sibling: new AddsAFieldBoxOfAnotherPackage());

        Assert.AreEqual(0, run.GeneratorDiagnostics.Length, string.Join("; ", run.GeneratorDiagnostics));
        Assert.AreEqual($"bounded:{rung}@{site.line}", Execute(run.Updated));
    }

    // A record that says the wrong thing cannot start the goroutine on another rung: C# refuses the interceptor.
    [TestMethod]
    public void ARecordThatSaysTheWrongResultFailsTheBuild()
    {
        string source = MainSource("goǃ(AddedPump.Quiet, 7);");
        Run run = Generate(source, [Record("main.cs", Site(source, 0), false)], sibling: new AddsAFieldBoxOfAnotherPackage());

        // C# checks an interceptor against its call when it emits, not before.
        EmitResult emitted = run.Updated.Emit(Stream.Null);

        Assert.IsFalse(emitted.Success, "the wrong rung was intercepted without a word");
        StringAssert.Contains(string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)), "CS9177");
    }

    // Methods of that name that disagree on returning a value leave the rung undecided: an error, never a guess.
    [TestMethod]
    public void AMethodGroupWhoseNameMeansMethodsThatDisagreeFailsTheBuild()
    {
        string source = MainSource("goǃ(AddedBox.pick, 7);");
        Run run = Generate(source, [Record("main.cs", Site(source, 0))], sibling: new AddsABoxOverload());

        string[] mismatches = Mismatches(run);

        Assert.AreEqual(1, mismatches.Length, string.Join("; ", run.GeneratorDiagnostics));
        StringAssert.Contains(mismatches[0], "cannot be read as returning a value or not");
    }

    // (a) of the proof: a record that does not land on a call of an unmarked goǃ rung fails the build at the record.
    [TestMethod]
    public void AStaleRecordFailsTheBuild()
    {
        string source = MainSource("int unrelated = Leaf(1);\r\n                goǃ(() => { });");
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", (site.line - 1, site.column))]);

        string[] mismatches = Mismatches(run);

        Assert.AreEqual(1, mismatches.Length, string.Join("; ", run.GeneratorDiagnostics));
        StringAssert.Contains(mismatches[0], "does not land on the first token of a goǃ call");
        Assert.AreEqual(DiagnosticSeverity.Error, run.GeneratorDiagnostics.Single().Severity);
        Assert.AreEqual("package_info.cs", Path.GetFileName(run.GeneratorDiagnostics.Single().Location.SourceTree?.FilePath ?? run.GeneratorDiagnostics.Single().Location.GetLineSpan().Path));
    }

    [TestMethod]
    [DataRow(0, 1, "does not land on the first token of a goǃ call", DisplayName = "one column past the call")]
    [DataRow(0, -1, "does not land on the first token of a goǃ call", DisplayName = "one column before the call")]
    public void ARecordOffTheCallsFirstTokenFailsTheBuild(int lineShift, int columnShift, string reason)
    {
        string source = MainSource("goǃ(() => { });");
        (int line, int column) site = Site(source, 0);
        Run run = Generate(source, [Record("main.cs", (site.line + lineShift, site.column + columnShift))]);

        string[] mismatches = Mismatches(run);

        Assert.AreEqual(1, mismatches.Length, string.Join("; ", run.GeneratorDiagnostics));
        StringAssert.Contains(mismatches[0], reason);
    }

    [TestMethod]
    public void ARecordOfAFileTheCompilationLacksFailsTheBuild()
    {
        string source = MainSource("goǃ(() => { });");
        Run run = Generate(source, [Record("other.cs", Site(source, 0))]);

        string[] mismatches = Mismatches(run);

        Assert.AreEqual(1, mismatches.Length, string.Join("; ", run.GeneratorDiagnostics));
        StringAssert.Contains(mismatches[0], "names no file of this compilation");
    }

    // A call of a marked rung or of another method is not one this record can mean.
    [TestMethod]
    [DataRow("goǃ(() => { }, GoStack.Bounded);", "not of an unmarked goǃ rung", DisplayName = "a GoStack-marked rung")]
    public void ARecordOnAnotherCallFailsTheBuild(string statement, string reason)
    {
        string source = MainSource(statement);
        Run run = Generate(source, [Record("main.cs", Site(source, 0))]);

        string[] mismatches = Mismatches(run);

        Assert.AreEqual(1, mismatches.Length, string.Join("; ", run.GeneratorDiagnostics));
        StringAssert.Contains(mismatches[0], reason);
    }

    // The interceptor is a frame of its own in go2cs-gen's interceptor namespace, which golib's creator walk skips.
    [TestMethod]
    public void TheInterceptorLivesInTheInterceptorNamespaceAsAHiddenFrame()
    {
        string source = MainSource("goǃ(() => { });");
        Run run = Generate(source, [Record("main.cs", Site(source, 0))]);
        string generated = run.Sources.Single().SourceText.ToString();

        StringAssert.Contains(generated, "namespace go2cs.Interceptors");
        StringAssert.Contains(generated, "global::System.Diagnostics.StackTraceHidden");
        StringAssert.Contains(generated, "global::go.GoStack.Bounded");
    }
}
