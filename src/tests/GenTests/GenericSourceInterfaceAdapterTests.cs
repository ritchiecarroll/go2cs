// GenericSourceInterfaceAdapterTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// An interface value of a generic interface converted to another interface. When every instantiation of the
/// source satisfies the target, the converter writes ONE definition record over the source's type parameters,
/// <c>[GoImplement(typeof(Getter&lt;&gt;), typeof(Nower&lt;&gt;))]</c>, and the generator emits one generic adapter
/// class over them, <c>GetterᴠNower&lt;T&gt; : Nower&lt;T&gt;</c>, whose <c>ᐧFrom</c> the cast site closes at its own
/// arguments. When only an instantiation satisfies the target, the converter writes a CLOSED record per
/// conversion and the adapter is a non-generic class named without the source's arguments.
/// </summary>
/// <remarks>
/// <para>
/// Two closed records between instantiations of the same two interfaces compose one class name, so the converter
/// numbers the second one (<c>Ordinal = 2</c>) and its class is <c>GetterᴠListerᴛ2</c>. Until 2026-12-22 the pair was a
/// known issue: CS0102 on that name, which the last test still reads from the records without the number.
/// </para>
/// <para>
/// The behavioral row ValueAdapterIfaceSourceGeneric compiles the open shapes end to end through the converter;
/// these tests hold the generator half alone, from the records the converter writes.
/// </para>
/// </remarks>
[TestClass]
public class GenericSourceInterfaceAdapterTests
{
    private const string Package =
        """
        namespace go;

        [GoPackage("gsrc")]
        public static partial class gsrc_package
        {
            partial interface Getter<T> { T Get(); nint Size(); }

            partial interface Nower<T> { T Get(); }

            partial interface Lister<T> { slice<T> Get(); }

            partial interface Lenner { nint Len(); }

            // Lenned constrains T where Getter does not: Go's `type Lenned[T Lenner] interface{ Get() T }`.
            partial interface Lenned<T> where T : Lenner { T Get(); }

            public sealed class Box : Lenner
            {
                public nint Len() => 3;
            }

            public sealed class BoxImpl : Getter<Box>
            {
                public Box Get() => new();

                public nint Size() => 1;
            }

            // A dynamic value whose C# type implements Getter<nint> only.
            public sealed class IntImpl : Getter<nint>
            {
                public nint Get() => 7;

                public nint Size() => 1;
            }
        }
        """;

    private const string OpenPackageInfo =
        """
        using go;

        [assembly: GoImplement(typeof(global::go.gsrc_package.Getter<>), typeof(global::go.gsrc_package.Nower<>))]

        namespace go;

        public static partial class gsrc_package
        {
            public partial interface Getter<T> {}
            public partial interface Nower<T> {}
            public partial interface Lister<T> {}
        }
        """;

    // Getter[T] to Lenned[T]: every instantiation of Getter that Lenned admits converts, so the record is open, and the
    // adapter must carry Lenned's `where T : Lenner` or the class it implements is CS0314.
    private const string ConstrainedTargetPackageInfo =
        """
        using go;

        [assembly: GoImplement(typeof(global::go.gsrc_package.Getter<>), typeof(global::go.gsrc_package.Lenned<>))]

        namespace go;

        public static partial class gsrc_package
        {
            public partial interface Getter<T> {}
            public partial interface Lenner {}
            public partial interface Lenned<T> {}
        }
        """;

    // Getter[[]int] to Lister[int] and Getter[[]string] to Lister[string]: the target's argument is not the
    // source's, so each conversion is closed, both compose GetterᴠLister, and the second one carries a number.
    private const string ClosedPairPackageInfo =
        """
        using go;

        [assembly: GoImplement<global::go.gsrc_package.Getter<global::go.slice<nint>>, global::go.gsrc_package.Lister<nint>>]
        [assembly: GoImplement<global::go.gsrc_package.Getter<global::go.slice<global::go.@string>>, global::go.gsrc_package.Lister<global::go.@string>>(Ordinal = 2)]

        namespace go;

        public static partial class gsrc_package
        {
            public partial interface Getter<T> {}
            public partial interface Nower<T> {}
            public partial interface Lister<T> {}
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using System;
        global using any = System.Object;
        """;

    private static (Compilation output, string generated) Generate(string packageInfo)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("gsrc",
            [
                CSharpSyntaxTree.ParseText(Package, options, path: "gsrc.cs"),
                CSharpSyntaxTree.ParseText(packageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "gsrc.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        string generated = string.Join("\n", output.SyntaxTrees.Except(input.SyntaxTrees).Select(tree => tree.ToString()));

        return (output, generated);
    }

    [TestMethod]
    public void AnOpenRecordEmitsOneGenericAdapterOverTheSourceTypeParameters()
    {
        (Compilation output, string generated) = Generate(OpenPackageInfo);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)) + "\n" + generated);

        Assembly assembly = Assembly.Load(image.ToArray());
        Type package = assembly.GetType("go.gsrc_package")!;
        Type adapter = package.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic).Single(type => type.Name == "GetterᴠNower`1");

        Assert.IsTrue(adapter.IsGenericTypeDefinition, "one adapter class, generic over the source's type parameter");

        Type closed = adapter.MakeGenericType(typeof(nint));
        Type nower = package.GetNestedType("Nower`1", BindingFlags.Public | BindingFlags.NonPublic)!.MakeGenericType(typeof(nint));
        System.Reflection.MethodInfo from = closed.GetMethod("ᐧFrom", BindingFlags.Public | BindingFlags.Static)!;

        Assert.IsNull(from.Invoke(null, [null]), "a nil Getter[int] converts to a nil Nower[int]");

        object impl = Activator.CreateInstance(package.GetNestedType("IntImpl")!)!;
        object? adapted = from.Invoke(null, [impl]);

        Assert.IsNotNull(adapted, "a non-nil Getter[int] converts to a non-nil Nower[int]");
        Assert.IsTrue(nower.IsInstanceOfType(adapted), "the adapter closed at nint implements Nower<nint>");
        Assert.AreEqual((nint)7, nower.GetMethod("Get")!.Invoke(adapted, null), "Get forwards to the source value");
    }

    [TestMethod]
    public void AnOpenAdapterCarriesTheTargetsConstraintsOnTheSourceTypeParameters()
    {
        (Compilation output, string generated) = Generate(ConstrainedTargetPackageInfo);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)) + "\n" + generated);

        Assembly assembly = Assembly.Load(image.ToArray());
        Type package = assembly.GetType("go.gsrc_package")!;
        Type adapter = package.GetNestedTypes(BindingFlags.Public | BindingFlags.NonPublic).Single(type => type.Name == "GetterᴠLenned`1");
        Type lenner = package.GetNestedType("Lenner", BindingFlags.Public | BindingFlags.NonPublic)!;

        CollectionAssert.AreEqual(new[] { lenner }, adapter.GetGenericArguments()[0].GetGenericParameterConstraints(),
            "the adapter's T carries Lenned's constraint");

        Type box = package.GetNestedType("Box")!;
        Type lenned = package.GetNestedType("Lenned`1", BindingFlags.Public | BindingFlags.NonPublic)!.MakeGenericType(box);
        System.Reflection.MethodInfo from = adapter.MakeGenericType(box).GetMethod("ᐧFrom", BindingFlags.Public | BindingFlags.Static)!;
        object? adapted = from.Invoke(null, [Activator.CreateInstance(package.GetNestedType("BoxImpl")!)]);

        Assert.IsTrue(lenned.IsInstanceOfType(adapted), "the adapter closed at Box implements Lenned<Box>");
        Assert.AreEqual((nint)3, lenner.GetMethod("Len")!.Invoke(lenned.GetMethod("Get")!.Invoke(adapted, null), null),
            "Get forwards to the source value");
    }

    [TestMethod]
    public void EachClosedConversionBetweenTheSameTwoGenericInterfacesHasAnAdapterOfItsOwn()
    {
        (Compilation output, string generated) = Generate(ClosedPairPackageInfo);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)) + "\n" + generated);

        Type package = Assembly.Load(image.ToArray()).GetType("go.gsrc_package")!;
        Type lister = package.GetNestedType("Lister`1", BindingFlags.Public | BindingFlags.NonPublic)!;

        foreach ((string name, string element) in new[] { ("GetterᴠLister", "IntPtr"), ("GetterᴠListerᴛ2", "string") })
        {
            Type? adapter = package.GetNestedType(name, BindingFlags.Public | BindingFlags.NonPublic);

            Assert.IsNotNull(adapter, $"{name} is missing:\n{generated}");

            Type implemented = adapter!.GetInterfaces().Single(type => type.IsGenericType && type.GetGenericTypeDefinition() == lister);
            Assert.AreEqual(element, implemented.GetGenericArguments()[0].Name, $"{name} implements {implemented}");
        }
    }

    // The converter writes the number. Without it the two records compose one class name.
    [TestMethod]
    public void WithoutItsNumberTheSecondClosedConversionRepeatsTheClassName()
    {
        (Compilation output, _) = Generate(ClosedPairPackageInfo.Replace("(Ordinal = 2)", ""));

        Assert.IsTrue(output.GetDiagnostics().Any(diagnostic => diagnostic.Id == "CS0102" && diagnostic.GetMessage().Contains("GetterᴠLister")),
            "expected CS0102 on GetterᴠLister");
    }
}
