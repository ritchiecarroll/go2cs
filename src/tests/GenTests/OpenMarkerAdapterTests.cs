// OpenMarkerAdapterTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A pointer to a generic struct that meets another package's interface with a method that does nothing, Go's sealed-marker
/// idiom: <c>type G[E any] struct{ lib.T }</c>, <c>func (T) sealed() {}</c>, <c>v.(lib.Sealed)</c> of a <c>&amp;G[int]{}</c>.
/// </summary>
/// <remarks>
/// Such a method has no GoForeignPromotion record: the adapter answers it with a stand-in. The adapter was then not
/// registered, and golib, which finds a closed box's adapter through the registration of its generic one, answered the
/// assertion with false. The behavioral row SealedMarkerGenericPointer compares the assertions with Go.
/// </remarks>
[TestClass]
public class OpenMarkerAdapterTests
{
    private const string Usings =
        """
        global using static go.builtin;
        global using System;
        global using any = System.Object;
        """;

    private const string Lib =
        """
        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            public partial interface Sealed { void @sealed(); }
            public partial interface Open { void Name(); }

            [GoType] public partial struct T { }

            internal static void @sealed(this T _) { }
        }
        """;

    private const string Package =
        """
        using go;

        [assembly: GoImplement(typeof(global::go.a_package.G<>), typeof(global::go.lib_package.Sealed), Pointer = true)]
        [assembly: GoImplement(typeof(global::go.a_package.G<>), typeof(global::go.lib_package.Open), Pointer = true)]
        [assembly: GoImplement(typeof(global::go.a_package.Two<,>), typeof(global::go.lib_package.Sealed), Pointer = true)]

        namespace go;

        [GoPackage("a")]
        public static partial class a_package
        {
            [GoType] public partial struct G<E> { /*embed*/ public lib_package.T T; }
            [GoType] public partial struct Two<K, V> { /*embed*/ public lib_package.T T; }

            public static void Name<E>(this G<E> _) { }
        }
        """;

    private static CSharpCompilation Compile(string name, string source, params MetadataReference[] more)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        IEnumerable<MetadataReference> references = trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))
            .Concat(more);

        CSharpCompilation compilation = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText(source, options, path: $@"C:\go2cs\src\core\{name}\{name}.cs"), CSharpSyntaxTree.ParseText(Usings, options, path: $@"C:\go2cs\src\core\{name}\obj\{name}.GlobalUsings.g.cs")],
            references, new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        return (CSharpCompilation)output;
    }

    [TestMethod]
    public void TheAdapterOfAnEmptyMarkerIsRegisteredForItsGenericStruct()
    {
        CSharpCompilation lib = Compile("lib", Lib);
        using System.IO.MemoryStream image = new();
        Assert.IsTrue(lib.Emit(image).Success, string.Join("\r\n", lib.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation output = Compile("a", Package, MetadataReference.CreateFromImage(image.ToArray()));
        string[] errors = [.. output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Select(diagnostic => diagnostic.ToString())];
        string text = string.Join("\r\n", output.SyntaxTrees.Select(tree => tree.ToString()));

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors));
        StringAssert.Contains(text, "AdapterRegistry.RegisterOpen(typeof(G<>), typeof(global::go.lib_package.Sealed), typeof(GжSealed<>));");
        StringAssert.Contains(text, "AdapterRegistry.RegisterOpen(typeof(Two<,>), typeof(global::go.lib_package.Sealed), typeof(TwoжSealed<,>));");
        Assert.IsFalse(text.Contains("RegisterOpen(typeof(G<>), typeof(global::go.lib_package.Open)", StringComparison.Ordinal), "golib resolves this interface by the struct's own method");

        // Native AOT has no code for the adapter that golib would close by reflection, so the struct names it (issue 160).
        StringAssert.Contains(text, "interfaceType == typeof(global::go.lib_package.Sealed) ? static box => new GжSealed<E>((global::go.ж<G<E>>)box) :");
        StringAssert.Contains(text, "interfaceType == typeof(global::go.lib_package.Sealed) ? static box => new TwoжSealed<K, V>((global::go.ж<Two<K, V>>)box) :");
    }
}
