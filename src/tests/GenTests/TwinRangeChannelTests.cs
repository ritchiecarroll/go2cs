// TwinRangeChannelTests.cs - Gbtc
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
using go2cs;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GenTests;

/// <summary>
/// Go's <c>for v := range ch</c> in a twin. The converter writes it as a <c>foreach</c>, whose enumerator receives on the
/// thread, so a twin held its thread for as long as the loop waited, without a word in the report. The twin now receives in
/// Go's order and parks; the plain method is not touched.
/// </summary>
[TestClass]
public class TwinRangeChannelTests
{
    private const string Source = """
        using System;
        using System.Runtime.CompilerServices;
        using go;
        using static go.builtin;

        namespace go;

        public static partial class range_package
        {
            [GoType("chan nint")] public partial struct Jobs;

            internal static nint asked;

            // A closed channel holding 1 to n: ranging over it never waits, so a twin of a row runs to its end.
            internal static channel<nint> filled(nint n)
            {
                asked++;
                var c = new channel<nint>(n);
                for (nint i = 1; i <= n; i++) {
                    c.ᐸꟷ(i);
                }
                close(c);
                return c;
            }

            public static nint sum()
            {
                nint n = 0;
                foreach (var v in filled(4)) {
                    n += v;
                }
                return n;
            }

            public static nint noVariable()
            {
                nint n = 0;
                foreach (var _ᴛ1 in filled(4)) {
                    n++;
                }
                return n;
            }

            public static nint defined()
            {
                nint n = 0;
                Jobs c = filled(4);
                foreach (var v in c) {
                    n = n * 10 + v;
                }
                return n;
            }

            // The channel is evaluated once, before the loop.
            public static nint once()
            {
                asked = 0;
                foreach (var v in filled(3)) {
                }
                return asked;
            }

            // continue and break, plain and to a label, as the converter writes them.
            public static nint labels()
            {
                nint n = 0;
                var c = filled(9);
            outer:
                foreach (var v in c) {
                    if (v == 1) {
                        continue;
                    }
                    foreach (var w in c) {
                        if (w == 4) {
                            goto continue_outer;
                        }
                        if (w == 8) {
                            goto break_outer;
                        }
                        n = n * 10 + w;
                    }
                    n = n * 10 + v;
            continue_outer:;
                }
            break_outer:;
                foreach (var v in c) {
                    n = n * 10 + v;
                    break;
                }
                return n;
            }

            // Go 1.22: each time round has a v of its own.
            public static nint fresh()
            {
                Func<nint> all = () => 0;
                foreach (var v in filled(3)) {
                    var before = all;
                    all = () => before() * 10 + v;
                }
                return all();
            }

            // Two loops on one line, the inner one without braces: both ends fall on one position.
            public static nint braceless()
            {
                nint n = 0;
                var c = filled(4);
                foreach (var v in c) foreach (var w in c) n = n * 10 + w;
                return n;
            }

            // A ref local that lives across the loop is derived again after each receive.
            public static nint refLive()
            {
                ref var a = ref heap<nint>(1, out var Ꮡa);
                foreach (var v in filled(3)) {
                    a += v;
                    Ꮡa.Value *= 2;
                }
                return a;
            }

            public static nint returns()
            {
                foreach (var v in filled(4)) {
                    if (v == 3) {
                        return v;
                    }
                }
                return 0;
            }

            // A goroutine's literal, the usual worker.
            public static void worker(channel<nint> jobs)
            {
                goǃ(() => {
                    foreach (var v in jobs) {
                        asked += v;
                    }
                });
            }

            // Not channels: these keep their loop, and no twin.
            public static nint notAChannel()
            {
                nint n = 0;
                foreach (var v in range(4)) {
                    n += v;
                }
                foreach (var v in new nint[] { 1, 2 }) {
                    n += v;
                }
                return n;
            }

            // A send on a DEFINED channel type, `type sem chan struct{}`, the usual semaphore. Its wrapper has no twin of a send.
            public partial struct Holder { public Jobs jobs; }

            public static nint sendDefined()
            {
                Jobs c = new Jobs(4);
                Holder h = default;
                h.jobs = c;
                c.ᐸꟷ(1);
                h.jobs.ᐸꟷ(2);
                c.ᐸꟷ(ᐸꟷ<nint>(c) + 2);
                close<nint>(c);
                return ᐸꟷ<nint>(c) * 10 + ᐸꟷ<nint>(c);
            }

            public static void sendOnly(Jobs c) { c.ᐸꟷ(5); }

            // A case of a select waits in the select, not in the send.
            public static nint sendCase()
            {
                Jobs c = new Jobs(1);
                switch (select(c.ᐸꟷ(7, ꓸꓸꓸ))) {
                case 0: {
                    break;
                }}
                return ᐸꟷ<nint>(c);
            }

            // The line a call after the loop reports, which must be the source's own.
            public static nint line([CallerLineNumber] int at = 0) => at;

            public static nint after()
            {
                foreach (var v in
                         filled(2)) { // two
                    asked += v;
                } // end
                return line();
            }
        }
        """;

    [TestMethod]
    public void ARangeOverAChannelAwaitsEachReceive()
    {
        (string twins, Assembly assembly) = Build();

        foreach ((string row, nint want) in new (string, nint)[]
                 {
                     ("sum", 10), ("noVariable", 4), ("defined", 1234), ("once", 1), ("labels", 3679), ("fresh", 123), ("braceless", 234), ("refLive", 30), ("returns", 3)
                 })
        {
            Assert.AreEqual(want, Plain(assembly, row), row + ", plain");
            Assert.AreEqual(want, Twin(assembly, row), row + ", twin\n" + twins);
            Assert.IsTrue(Text(twins, row).Contains("await "), row + " awaits its receive\n" + twins);
            Assert.IsFalse(Text(twins, row).Contains("foreach"), row + " keeps no enumerator\n" + twins);
        }
    }

    [TestMethod]
    public void AWorkerThatOnlyRangesIsLaunchedAsATwin()
    {
        (string twins, _) = Build();

        StringAssert.Contains(Text(twins, "worker"), "goǃtwin(", twins);
        StringAssert.Contains(Text(twins, "worker"), "await ", twins);
    }

    [TestMethod]
    public void ASendOnADefinedChannelTypeIsAwaited()
    {
        (string twins, Assembly assembly) = Build();

        foreach ((string row, nint want) in new (string, nint)[] { ("sendDefined", 23), ("sendCase", 7) })
        {
            Assert.AreEqual(want, Plain(assembly, row), row + ", plain");
            Assert.AreEqual(want, Twin(assembly, row), row + ", twin\n" + twins);
        }

        Assert.AreEqual(3, Text(twins, "sendDefined").Split(".ᐸꟷꞏtwin(").Length - 1, "each send is awaited\n" + twins);
        StringAssert.Contains(Text(twins, "sendOnly"), ".ᐸꟷꞏtwin(", "a function that only sends has a twin\n" + twins);
    }

    [TestMethod]
    public void ARangeOverAnythingElseIsLeftAlone()
    {
        (string twins, Assembly assembly) = Build();

        Assert.AreEqual((nint)9, Plain(assembly, "notAChannel"));
        Assert.IsFalse(twins.Contains("async global::go.golib.GoTask<nint> notAChannelꞏtwin"), twins);
    }

    [TestMethod]
    public void TheLinesOfATwinStayTheSourcesOwn()
    {
        (string twins, Assembly assembly) = Build();

        Assert.AreEqual(Plain(assembly, "after"), Twin(assembly, "after"), twins);
    }

    // The text of one twin, from its name to the end of its lines.
    private static string Text(string twins, string name)
    {
        int start = twins.IndexOf(" " + name + "ꞏtwin(", StringComparison.Ordinal);
        Assert.IsTrue(start >= 0, name + " has a twin\n" + twins);
        return twins.Substring(start, twins.IndexOf("#line default", start, StringComparison.Ordinal) - start);
    }

    private static readonly CSharpParseOptions Options = new(LanguageVersion.CSharp13);

    private static (string twins, Assembly assembly) Build()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("twinrange",
            [CSharpSyntaxTree.ParseText(Source, Options, path: @"C:\twinrange\range.cs")],
            References(), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        Dictionary<string, string> properties = new() { ["build_property.GoTwins"] = "true" };

        CSharpGeneratorDriver.Create([new RecvGenerator(), new FieldAccessGenerator(), new TypeGenerator(), new ImplementGenerator(), new TwinGenerator()], parseOptions: Options,
                optionsProvider: new BuildProperties(properties))
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string twins = string.Join("\n", output.SyntaxTrees.Skip(compilation.SyntaxTrees.Length).Select(tree => tree.ToString()));

        using MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult built = output.Emit(image);
        Assert.IsTrue(built.Success, string.Join("\n", built.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)) + "\n" + twins);

        return (twins, Assembly.Load(image.ToArray()));
    }

    private static object Plain(Assembly assembly, string name) =>
        Package(assembly).GetMethod(name, BindingFlags.Public | BindingFlags.Static)!.Invoke(null, null)!;

    private static object Twin(Assembly assembly, string name)
    {
        object task = Package(assembly).GetMethod(name + "ꞏtwin", BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.Static)!.Invoke(null, null)!;
        object awaiter = task.GetType().GetMethod("GetAwaiter")!.Invoke(task, null)!;

        Assert.IsTrue((bool)awaiter.GetType().GetProperty("IsCompleted")!.GetValue(awaiter)!, "nothing in the run parks, so the twin completes");
        return awaiter.GetType().GetMethod("GetResult")!.Invoke(awaiter, null)!;
    }

    private static Type Package(Assembly assembly) => assembly.GetType("go.range_package", throwOnError: true)!;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.IGoEquatable).Assembly.Location));
    }

    private sealed class BuildProperties(Dictionary<string, string> properties) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptionsProvider
    {
        private readonly Options m_global = new(properties);

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GlobalOptions => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(SyntaxTree tree) => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(AdditionalText textFile) => m_global;

        private sealed class Options(Dictionary<string, string> values) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions
        {
            public override bool TryGetValue(string key, [System.Diagnostics.CodeAnalysis.NotNullWhen(true)] out string? value) => values.TryGetValue(key, out value);
        }
    }
}
