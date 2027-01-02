// TwinLocalIteratorTests.cs - Gbtc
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
/// go2cs writes a Go iterator literal as a local iterator function, so the function around it holds a <c>yield</c> that
/// is not its own. The twin generator refused it all the same, and a function that waits before it returns its iterator
/// held a thread for each goroutine that waited there. Only a yield of the method itself refuses a twin; a local
/// iterator is copied into the twin as it is written.
/// </summary>
[TestClass]
public class TwinLocalIteratorTests
{
    private const string Source = """
        using System;
        using System.Collections.Generic;
        using System.Runtime.CompilerServices;
        using go;
        using static go.builtin;

        namespace go;

        public static partial class local_package
        {
            // A buffered channel holding 1 to n, closed: a receive never waits, so a twin of a row runs to its end.
            internal static channel<nint> filled(nint n)
            {
                var c = new channel<nint>(n);
                for (nint i = 1; i <= n; i++) {
                    c.ᐸꟷ(i);
                }
                close(c);
                return c;
            }

            internal static nint total(IEnumerable<nint> values)
            {
                nint n = 0;
                foreach (var v in values) {
                    n += v;
                }
                return n;
            }

            public static nint waits()
            {
                var c = filled(3);
                nint first = ᐸꟷ(c);
                return total(local());

                IEnumerable<nint> local()
                {
                    yield return first;
                    yield return first + 1;
                }
            }

            public static nint nested()
            {
                var c = filled(3);
                nint first = ᐸꟷ(c);
                return outer();

                nint outer()
                {
                    return total(inner());

                    IEnumerable<nint> inner()
                    {
                        yield return first * 5;
                    }
                }
            }

            public static nint inLambda()
            {
                var c = filled(3);
                nint first = ᐸꟷ(c);
                Func<nint> over = () =>
                {
                    return total(inner());

                    IEnumerable<nint> inner()
                    {
                        yield return first * 7;
                    }
                };
                return over();
            }

            // C# takes no yield in a lambda itself (CS1621): local function, lambda in it, local iterator in that.
            public static nint lambdaInLocal()
            {
                var c = filled(3);
                nint first = ᐸꟷ(c);
                return outer();

                nint outer()
                {
                    Func<nint> over = () =>
                    {
                        return total(inner());

                        IEnumerable<nint> inner()
                        {
                            yield return first * 11;
                        }
                    };
                    return over();
                }
            }

            // The method is the iterator: it has no twin.
            public static IEnumerable<nint> own()
            {
                var c = filled(3);
                yield return ᐸꟷ(c);
            }
        }
        """;

    [TestMethod]
    public void AMethodAroundALocalIteratorIsTwinnedAndRuns()
    {
        (string twins, Assembly assembly) = Build();

        (string row, nint want)[] rows = [("waits", 3), ("nested", 5), ("inLambda", 7), ("lambdaInLocal", 11)];

        // A refused public method has a twin too, a forwarder: only an async one parks. Every row that lacks one is named.
        string missing = string.Join(", ", rows.Where(r => !twins.Contains(Async(r.row), StringComparison.Ordinal)).Select(r => r.row));
        Assert.AreEqual("", missing, "these have no async twin\n" + twins);

        foreach ((string row, nint want) in rows)
        {
            Assert.AreEqual(want, Plain(assembly, row), row + ", plain");
            Assert.AreEqual(want, Twin(assembly, row), row + ", twin\n" + twins);
        }
    }

    [TestMethod]
    public void AMethodThatIsAnIteratorIsRefused()
    {
        (string twins, _) = Build();

        Assert.IsFalse(twins.Contains("async global::go.golib.GoTask<global::System.Collections.Generic.IEnumerable<nint>> ownꞏtwin(", StringComparison.Ordinal), twins);
        Assert.IsTrue(twins.Contains("|own|iterator", StringComparison.Ordinal), "the report names the refusal\n" + twins);
    }

    private static string Async(string row) => "async global::go.golib.GoTask<nint> " + row + "ꞏtwin(";

    private static readonly CSharpParseOptions Options = new(LanguageVersion.CSharp13);

    private static (string twins, Assembly assembly) Build()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("twinlocal",
            [CSharpSyntaxTree.ParseText(Source, Options, path: @"C:\twinlocal\local.cs")],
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

    private static Type Package(Assembly assembly) => assembly.GetType("go.local_package", throwOnError: true)!;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.IGoEquatable).Assembly.Location));
    }

    private sealed class BuildProperties(Dictionary<string, string> properties) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptionsProvider
    {
        private readonly Values m_global = new(properties);

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GlobalOptions => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(SyntaxTree tree) => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(AdditionalText textFile) => m_global;

        private sealed class Values(Dictionary<string, string> values) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions
        {
            public override bool TryGetValue(string key, [System.Diagnostics.CodeAnalysis.NotNullWhen(true)] out string? value) => values.TryGetValue(key, out value);
        }
    }
}
