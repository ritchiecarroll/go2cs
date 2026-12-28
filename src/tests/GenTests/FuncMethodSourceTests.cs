// FuncMethodSourceTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.RegularExpressions;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Guards the method source of a generic func type (FuncMethodSourceGenerator): a delegate can implement no interface, so the
/// class that closes its Go methods stands beside it, and the package that converts an instantiation to an interface registers
/// that instantiation's.
/// </summary>
[TestClass]
public class FuncMethodSourceTests
{
    private const string Lib =
        """
        public delegate V Fn<V>(V _);
        public delegate void Bare<V>(V _);
        internal delegate V Limited<V>(V _) where V : global::System.IComparable<V>, new();

        public static V Twice<V>(this Fn<V> f, V v) => f(f(v));
        internal static nint count<V>(this ж<Fn<V>> f) => 1;
        internal static V Least<V>(this Limited<V> f, V v) where V : global::System.IComparable<V>, new() => f(v);
        """;

    private static MetadataReference[] References() =>
        [.. ((string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!).Split(System.IO.Path.PathSeparator).Append(typeof(golib::go.GoTypeAttribute).Assembly.Location)
            .Distinct().Select(path => MetadataReference.CreateFromFile(path))];

    private static (string[] sources, string[] registered, CSharpCompilation output) Run(string name, string members, params MetadataReference[] references)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText($"using static go.builtin; namespace go; [GoPackage(\"{name}\")] public static partial class {name}_package {{ {members} }}", options)],
            [.. References(), .. references], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new FuncMethodSourceGenerator(), new EscapeRegistryGenerator()).WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Diagnostic[] errors = [.. output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)];
        Assert.AreEqual(0, errors.Length, $"{name} compiles with what the generators wrote: {string.Join("; ", errors.Take(3))}");

        string[] generated = [.. output.SyntaxTrees.Except(compilation.SyntaxTrees).Select(tree => tree.ToString())];

        return ([.. generated.Where(source => source.Contains("IGoMethodSource.GoMethod"))],
                [.. generated.SelectMany(source => Regex.Matches(source, @"GoFuncMethodSources\.Register<(.+)>\(new (.+)\(\)\);").Select(match => $"{match.Groups[1].Value} {match.Groups[2].Value}"))],
                (CSharpCompilation)output);
    }

    [TestMethod]
    public void AGenericFuncTypeWithMethodsHasItsSourceBesideIt()
    {
        string[] sources = Run("stest", Lib).sources;

        Assert.AreEqual(2, sources.Length, "Bare has no methods and gets none");

        string fn = sources.Single(source => source.Contains("ᴛFnMethodSource"));
        StringAssert.Contains(fn, "public sealed class ᴛFnMethodSource<V> : global::go.IGoMethodSource\r\n");
        StringAssert.Contains(fn, "(\"Twice\", false) => ((ᴛGoMethod0)global::go.stest_package.Twice<V>).Method,");
        StringAssert.Contains(fn, "(\"count\", true) => ((ᴛGoMethod1)global::go.stest_package.count<V>).Method,");

        StringAssert.Contains(sources.Single(source => source.Contains("ᴛLimitedMethodSource")),
            "internal sealed class ᴛLimitedMethodSource<V> : global::go.IGoMethodSource where V : global::System.IComparable<V>, new()", "it repeats the constraints");
    }

    [TestMethod]
    public void ThePackageThatConvertsAFuncTypeToAnInterfaceRegistersItsSource()
    {
        string[] registered = Run("stest", Lib + """
            internal static object own(Fn<nint> f) => f;
            internal static object bare(Bare<nint> f) => f;
            internal static object boxed<T>(Fn<T> f) => f;
            internal static object called(Fn<sbyte> f) => boxed(f);
            internal static object through(slice<Limited<short>> f) => f;
            internal static nint never(Fn<long> f) => 1;
            """).registered;

        CollectionAssert.AreEquivalent(new[]
        {
            "global::go.stest_package.Fn<nint> global::go.stest_package.ᴛFnMethodSource<nint>",
            "global::go.stest_package.Fn<sbyte> global::go.stest_package.ᴛFnMethodSource<sbyte>",
            "global::go.stest_package.Limited<short> global::go.stest_package.ᴛLimitedMethodSource<short>"
        }, registered);
    }

    [TestMethod]
    public void AFuncTypeOfAnotherPackageIsRegisteredWhereItIsConverted()
    {
        using MemoryStream image = new();
        Assert.IsTrue(Run("stest", Lib).output.Emit(image).Success);

        CollectionAssert.AreEqual(new[] { "global::go.stest_package.Fn<byte> global::go.stest_package.ᴛFnMethodSource<byte>" },
            Run("user", """
                internal static object fn(stest_package.Fn<byte> f) => f;
                internal static object bare(stest_package.Bare<byte> f) => f;
                """, MetadataReference.CreateFromImage(image.ToArray())).registered);
    }
}
