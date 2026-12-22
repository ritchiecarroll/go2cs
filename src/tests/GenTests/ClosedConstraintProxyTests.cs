// ClosedConstraintProxyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A constraint proxy whose record is CLOSED: the constraint is a generic interface at the call's own type arguments
/// (<c>func FirstOf[T any, M MoverOf[T]](ms []M, d T) M</c> called with <c>[]*item</c> and an int).
/// </summary>
/// <remarks>
/// A self-referential constraint is constructed over the element's box to find the member the element declares. A closed
/// constraint is constructed already, and constructing it again throws. Roslyn reports a throwing generator as the warning
/// CS8785 and keeps nothing it generated, so every adapter of the package was missing. These tests run the real generator over
/// both spellings of the record, beside a self-referential one, and read the generator's own diagnostics first.
/// </remarks>
[TestClass]
public class ClosedConstraintProxyTests
{
    private const string Source =
        """
        using go;

        [assembly: GoImplement<global::go.main_package.item, global::go.main_package.MoverOf<int>>(Closed = true, ConstraintProxy = true)]
        [assembly: GoImplement(typeof(global::go.main_package.Box<>), typeof(global::go.main_package.Setter<global::go.golib.GoTypeParameter0>), Closed = true, ConstraintProxy = true)]
        [assembly: GoImplement<global::go.main_package.item, global::go.main_package.Lesser<global::go.main_package.item>>(ConstraintProxy = true)]

        namespace go.golib { public readonly struct GoTypeParameter0 { } }

        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Pointer { get; set; }
                public bool Closed { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute : System.Attribute
            {
                public GoImplementAttribute(System.Type structType, System.Type interfaceType) { }
                public bool Pointer { get; set; }
                public bool Closed { get; set; }
                public bool ConstraintProxy { get; set; }
            }

            public static partial class main_package
            {
                public partial struct item { public int n; }

                public partial struct Box<E> { public E e; }

                public partial interface MoverOf<T> { void Move(T d); }

                public partial interface Setter<T> { void Set(T v); }

                public partial interface Lesser<T> { bool Less(T other); }

                public static void Move(this ref item i, int d) => i.n += d;

                public static bool Less(this ref item i, ж<item> other) => i.n < other.Value.n;

                public static void Set<E>(this ref Box<E> b, E v) => b.e = v;
            }
        }
        """;

    private static GeneratorRunResult Run()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        CSharpCompilation compilation = CSharpCompilation.Create(
            "closed-constraint-proxy",
            [CSharpSyntaxTree.ParseText(Source, new CSharpParseOptions(LanguageVersion.Latest))],
            [
                MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
                MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"))
            ],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        Diagnostic[] errors = [.. compilation.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)];
        Assert.AreEqual(0, errors.Length, $"the source under test must compile: {string.Join("; ", errors.Select(error => error.ToString()))}");

        GeneratorRunResult result = CSharpGeneratorDriver.Create(new ImplementGenerator()).RunGenerators(compilation).GetRunResult().Results.Single();
        Assert.IsNull(result.Exception, $"the generator threw, so the package would have no adapters at all: {result.Exception}");

        return result;
    }

    private static string Proxy(string name)
    {
        GeneratorRunResult result = Run();
        GeneratedSourceResult proxy = result.GeneratedSources.FirstOrDefault(source => source.SourceText.ToString().Contains($"class {name}"));

        Assert.IsNotNull(proxy.SourceText, $"no proxy {name} among: {string.Join(", ", result.GeneratedSources.Select(source => source.HintName))}");

        return proxy.SourceText.ToString();
    }

    [TestMethod]
    public void AClosedConstraintForwardsAtTheCallsOwnArgument()
    {
        string proxy = Proxy("itemжMoverOf");

        StringAssert.Contains(proxy, "MoverOf<int>");
        StringAssert.Contains(proxy, "Move(");
    }

    [TestMethod]
    public void AClosedConstraintOverAGenericElementForwardsAtItsParameter()
    {
        string proxy = Proxy("BoxжSetter");

        StringAssert.Contains(proxy, "Setter<E>");
        StringAssert.Contains(proxy, "Set(");
    }

    [TestMethod]
    public void ASelfReferentialConstraintKeepsItsProxyBesideThem()
    {
        StringAssert.Contains(Proxy("itemжLesser"), "Less(");
    }
}
