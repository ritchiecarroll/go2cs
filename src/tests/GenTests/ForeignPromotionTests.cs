// ForeignPromotionTests.cs - Gbtc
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
/// An unexported method of another package that a type has by promotion, <c>type retryOption struct {
/// grpc.EmptyCallOption }</c>, called on the embedded value from the converter's <c>GoForeignPromotion</c> record.
/// </summary>
/// <remarks>
/// The method is internal to its own assembly, so the implementation of the interface member stubbed it, or called a
/// method of that bare name the type declares of its own, which is another method in Go. The behavioral test
/// ForeignUnexportedPromotion runs the calls; these tests hold the generated text and its compile, against the same
/// package without its records.
/// </remarks>
[TestClass]
public class ForeignPromotionTests
{
    private const string LibPackage =
        """
        namespace go;

        [GoPackage("lib")]
        public static partial class lib_package
        {
            public partial interface Option { nint before(@string note); }
            public partial interface Preparer { nint before(@string prefix); }
            public partial interface Counter { void count(); nint before(@string note); }

            [GoType] public partial struct Named { public @string Name; }
            [GoType] public partial struct Counting { public nint Calls; }

            // Has before from a field no other package can name.
            [GoType] public partial struct Keeps { /*embed*/ internal Named hidden; }

            // Its method's signature names its parameter.
            public partial interface Taker<E> { (E, bool) take(slice<E> from, nint at); }
            public partial interface Tagged<U> { nint before(@string note); }
            [GoType] public partial struct Box<E> { public E V; }

            // Has mark as a public member, from an interface no other package can name.
            public partial interface Marker { @string mark(); }
            internal partial interface marker { @string mark(); }
            [GoType] public partial struct Marked : marker { /*embed*/ internal marker marker; public @string mark() => marker.mark(); }

            internal static (E, bool) take<E>(this Box<E> b, slice<E> from, nint at) => (b.V, true);
            internal static nint before(this Named o, @string note) => 1;
            internal static nint before(this ж<Counting> o, @string note) => ++o.Value.Calls;
            internal static void count(this ж<Counting> o) => o.Value.Calls += 10;
        }

        // What go2cs-gen writes for Keeps: this library is compiled without it.
        [GoPromotedHost(typeof(lib_package.Keeps))] public static class libᴛKeepsᴛpkg
        {
            internal static nint before(this ж<lib_package.Keeps> o, @string note) => 1;
        }
        """;

    private const string Records =
        """
        [assembly: GoForeignPromotion(typeof(global::go.a_package.retry), "before", "Named")]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.shared), "before", "Counting", PointerReceiver = true)]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.shared), "count", "Counting", PointerReceiver = true)]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.twoLevels), "before", "inner.Counting", PointerReceiver = true)]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.twoLevels), "count", "inner.Counting", PointerReceiver = true)]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.Named), "before", "ΔNamed")]
        """;

    // lib's own types, which this package converts, and one of this package's that embeds Keeps.
    private const string OwnRecords =
        """
        [assembly: GoForeignPromotion(typeof(global::go.lib_package.Named), "before")]
        [assembly: GoForeignPromotion(typeof(global::go.lib_package.Counting), "before", PointerReceiver = true)]
        [assembly: GoForeignPromotion(typeof(global::go.lib_package.Keeps), "before", Forwarded = true)]
        [assembly: GoForeignPromotion(typeof(global::go.a_package.keeper), "before", "Keeps", Forwarded = true)]
        """;

    private const string OwnImplements =
        """

        [assembly: GoImplement<global::go.lib_package.Named, global::go.lib_package.Option>]
        [assembly: GoImplement<global::go.lib_package.Named, global::go.lib_package.Option>(Pointer = true)]
        [assembly: GoImplement<global::go.lib_package.Counting, global::go.lib_package.Option>(Pointer = true)]
        [assembly: GoImplement<global::go.lib_package.Keeps, global::go.lib_package.Option>]
        [assembly: GoImplement<global::go.lib_package.Keeps, global::go.lib_package.Option>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.keeper, global::go.lib_package.Option>]
        [assembly: GoImplement<global::go.a_package.keeper, global::go.lib_package.Option>(Pointer = true)]
        """;

    private const string Implements =
        """
        [assembly: GoImplement<global::go.a_package.retry, global::go.lib_package.Option>]
        [assembly: GoImplement<global::go.a_package.retry, global::go.lib_package.Option>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.retry, global::go.lib_package.Preparer>]
        [assembly: GoImplement<global::go.a_package.shared, global::go.lib_package.Counter>]
        [assembly: GoImplement<global::go.a_package.shared, global::go.lib_package.Counter>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.twoLevels, global::go.lib_package.Counter>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.Named, global::go.lib_package.Option>]
        """;

    private const string Package =
        """
        namespace go;

        public static partial class a_package
        {
            [GoType] internal partial struct retry
            {
                /*embed*/ public lib_package.Named Named;
                internal nint tries;
            }

            [GoType] internal partial struct shared
            {
                /*embed*/ public ж<lib_package.Counting> Counting;
            }

            [GoType] internal partial struct inner
            {
                /*embed*/ public lib_package.Counting Counting;
            }

            // Defined over a struct: go2cs-gen writes the forwards of its fields beside these implementations.
            [GoType("holder")] internal partial struct twoLevels;

            [GoType] internal partial struct holder
            {
                /*embed*/ internal inner inner;
            }

            // Named like the field its struct embeds.
            [GoType("retry")] internal partial struct Named;

            [GoType] internal partial struct keeper
            {
                /*embed*/ public lib_package.Keeps Keeps;
            }

            [GoType] internal partial struct intBox { /*embed*/ public lib_package.Box<nint> Box; }
            [GoType] internal partial struct anyBox<T> { /*embed*/ public lib_package.Box<T> Box; internal nint n; }
            [GoType] internal partial struct tagged<T> { /*embed*/ public lib_package.Named Named; internal T v; }
            [GoType("lib_package.Marked")] internal partial struct marked;

            // retry's own method of the promoted one's name, which Go keeps apart.
            internal static nint before(this retry _, @string note) => -1;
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

    private static readonly CSharpParseOptions s_options = new(LanguageVersion.Preview);
    private static readonly CSharpCompilationOptions s_library = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);

    private static byte[] Emit(Compilation compilation)
    {
        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = compilation.Emit(image);
        Assert.IsTrue(emitted.Success, $"{compilation.AssemblyName} must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return image.ToArray();
    }

    private static byte[] Lib(string source)
    {
        CSharpCompilation lib = CSharpCompilation.Create("lib",
            [CSharpSyntaxTree.ParseText(source, s_options, path: @"C:\go2cs\src\core\lib\lib.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, s_options, path: @"C:\go2cs\src\core\lib\obj\lib.GlobalUsings.g.cs")],
            References(), s_library);

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(lib, out Compilation built, out _);

        return Emit(built);
    }

    // Package a with its generated files, those files by name, and the errors it carries.
    private static (Compilation Output, Dictionary<string, string> Parts, string[] Errors) Run(string records)
    {
        CSharpCompilation compilation = CSharpCompilation.Create("a",
            [
                CSharpSyntaxTree.ParseText($"using go;\r\n\r\n{records}\r\n{Implements}\r\n\r\nnamespace go;\r\n\r\n[GoPackage(\"a\")]\r\npublic static partial class a_package {{ }}", s_options, path: @"C:\go2cs\src\core\a\package_info.cs"),
                CSharpSyntaxTree.ParseText(Package, s_options, path: @"C:\go2cs\src\core\a\a.cs"),
                CSharpSyntaxTree.ParseText(TemplateUsings, s_options, path: @"C:\go2cs\src\core\a\obj\a.GlobalUsings.g.cs")
            ],
            References().Append(MetadataReference.CreateFromImage(Lib(LibPackage))), s_library);

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out System.Collections.Immutable.ImmutableArray<Diagnostic> reported);

        Dictionary<string, string> parts = output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Where(tree => tree.FilePath.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal))
            .ToDictionary(tree => System.IO.Path.GetFileName(tree.FilePath), tree => tree.ToString());

        string[] errors = [.. output.GetDiagnostics().Concat(reported).Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Select(diagnostic => diagnostic.ToString())];

        return (output, parts, errors);
    }

    // The value of `retry{}.before("")` through lib's Option, with package a run beside the given lib.
    private static object? CallBefore(byte[] lib)
    {
        System.Runtime.Loader.AssemblyLoadContext context = new("ForeignPromotionTests", isCollectible: true);

        try
        {
            System.Reflection.Assembly loadedLib = context.LoadFromStream(new System.IO.MemoryStream(lib));
            System.Reflection.Assembly loadedA = context.LoadFromStream(new System.IO.MemoryStream(Emit(Run(Records).Output)));
            object retry = Activator.CreateInstance(loadedA.GetType("go.a_package+retry", throwOnError: true)!)!;
            System.Reflection.MethodInfo before = loadedLib.GetType("go.lib_package+Option", throwOnError: true)!.GetMethod("before")!;

            return before.Invoke(retry, [Activator.CreateInstance(before.GetParameters()[0].ParameterType)]);
        }
        finally
        {
            context.Unload();
        }
    }

    private static string Accessors(Dictionary<string, string> parts) =>
        parts.Single(part => part.Key.EndsWith(".promoted.g.cs", StringComparison.Ordinal)).Value;

    [TestMethod]
    public void ARecordedMethodIsCalledOnTheEmbeddedValue()
    {
        (_, Dictionary<string, string> parts, string[] errors) = Run(Records);
        string text = string.Join("\r\n", parts.Values);

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors) + "\r\n" + text);

        StringAssert.Contains(text, "=> promotedᴛ.before(this.Named, note);", "the value implementation reads the embedded value");
        StringAssert.Contains(text, "=> promotedᴛ.before(m_box.Value.Named, note);", "the pointer adapter reads it through the box");
        StringAssert.Contains(text, "=> promotedᴛ.before(this.Counting, note);", "a pointer receiver takes the embedded pointer itself");
        StringAssert.Contains(text, "=> promotedᴛ.count(this.Counting);", "a method with no result is called as well");
        Assert.IsFalse(text.Contains("=> default!", StringComparison.Ordinal), "no member answers a zero value:\r\n" + text);
    }

    [TestMethod]
    public void AnotherPackagesOwnTypeIsTheReceiver()
    {
        (_, Dictionary<string, string> parts, string[] errors) = Run(OwnRecords + OwnImplements + "\n" + Records);
        string text = string.Join("\r\n", parts.Values);

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors) + "\r\n" + text);

        StringAssert.Contains(text, "=> promotedᴛ.before(m_value, note);", "the value adapter passes its value");
        StringAssert.Contains(text, "=> promotedᴛ.before(global::go.GoReflect.ValueMethodRecv(m_box, \"before\").Value, note);", "the pointer adapter checks for nil as a value method's call does");
        StringAssert.Contains(text, "=> promotedᴛ.before(m_box, note);", "a pointer receiver takes the box");
        Assert.IsFalse(text.Contains("=> default!", StringComparison.Ordinal), "no member answers a zero value:\r\n" + text);
    }

    [TestMethod]
    public void AMethodFromAFieldThisPackageCannotNameIsCalledThroughItsForwarder()
    {
        Dictionary<string, string> parts = Run(OwnRecords + OwnImplements + "\n" + Records).Parts;
        string text = string.Join("\r\n", parts.Values);

        StringAssert.Contains(text, "=> promotedᴛ.before(global::go.builtin.Ꮡ(m_value), note);", "the forwarder takes a box, so a value is boxed");
        StringAssert.Contains(text, "=> promotedᴛ.before(global::go.builtin.Ꮡ(this.Keeps), note);");
        StringAssert.Contains(text, "=> promotedᴛ.before(m_box.of(global::go.a_package.keeper.ᏑKeeps), note);");
        StringAssert.Contains(Accessors(parts), "UnsafeAccessorType(\"go.libᴛKeepsᴛpkg, lib\")] object? ᴛhost, ж<global::go.lib_package.Keeps> ᴛrecv, ");
    }

    [TestMethod]
    public void AMethodWhoseSignatureNamesItsTypesParameterIsDeclaredOverIt()
    {
        (_, Dictionary<string, string> parts, string[] errors) = Run(
            """
            [assembly: GoForeignPromotion(typeof(global::go.a_package.intBox), "take", "Box", Signature = new[] { "(E, bool)", "slice<E>", "nint" })]
            [assembly: GoForeignPromotion(typeof(global::go.a_package.anyBox<>), "take", "Box", Signature = new[] { "(E, bool)", "slice<E>", "nint" })]
            [assembly: GoImplement<global::go.a_package.intBox, global::go.lib_package.Taker<nint>>]
            [assembly: GoImplement<global::go.a_package.anyBox<bool>, global::go.lib_package.Taker<bool>>(Pointer = true)]

            """ + Records);

        string text = string.Join("\r\n", parts.Values);

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors));
        StringAssert.Contains(text, "private static extern (E, bool) takeᴛ<E>(");
        StringAssert.Contains(text, "=> promotedᴛ.take(this.Box, from, at);");
        StringAssert.Contains(text, "class anyBoxжTaker<T> : global::go.lib_package.Taker<T>", "the closed pair is opened by the recorded signature");
    }

    [TestMethod]
    public void AnInterfaceWhoseMethodsNameNoParameterStaysClosed()
    {
        // Nothing says that nint is T in Tagged<nint>. Opened, it met Tagged<@string> on one type (CS0695).
        (_, Dictionary<string, string> parts, string[] errors) = Run(
            """
            [assembly: GoForeignPromotion(typeof(global::go.a_package.tagged<>), "before", "Named")]
            [assembly: GoImplement<global::go.a_package.tagged<nint>, global::go.lib_package.Tagged<@string>>]
            [assembly: GoImplement<global::go.a_package.tagged<nint>, global::go.lib_package.Tagged<nint>>]

            """ + Records);

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors));
        Assert.IsFalse(string.Join("\r\n", parts.Values).Contains("Tagged<T>", StringComparison.Ordinal));
    }

    [TestMethod]
    public void ATypeDefinedOverAnotherPackagesStructConvertsToIt()
    {
        (_, Dictionary<string, string> parts, string[] errors) = Run(
            """
            [assembly: GoForeignPromotion(typeof(global::go.a_package.marked), "mark", Forwarded = true)]
            [assembly: GoImplement<global::go.a_package.marked, global::go.lib_package.Marker>]

            """ + Records);

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors));
        StringAssert.Contains(string.Join("\r\n", parts.Values), "=> ((global::go.lib_package.Marked)this).mark();");
    }

    [TestMethod]
    public void TheAccessorNamesTheMethodsOwnAssembly()
    {
        string accessors = Accessors(Run(Records).Parts);

        StringAssert.Contains(accessors, "UnsafeAccessorKind.StaticMethod, Name = \"before\")]");
        StringAssert.Contains(accessors, "UnsafeAccessorType(\"go.lib_package, lib\")] object? ᴛhost, global::go.lib_package.Named ᴛrecv, ");
        StringAssert.Contains(accessors, "ж<global::go.lib_package.Counting> ᴛrecv");
    }

    [TestMethod]
    public void TwoInterfacesShareOneAccessor()
    {
        // Option and Preparer name before's parameter differently: one method, so one accessor (CS0111 otherwise).
        string accessors = Accessors(Run(Records).Parts);

        Assert.AreEqual(1, accessors.Split("object? ᴛhost, global::go.lib_package.Named ᴛrecv").Length - 1, accessors);
    }

    [TestMethod]
    public void ATypeDefinedOverAStructReachesItsEmbeds()
    {
        string text = string.Join("\r\n", Run(Records).Parts.Values);

        StringAssert.Contains(text, "=> promotedᴛ.count(m_box.of(global::go.a_package.twoLevels.Ꮡinner).of(global::go.a_package.inner.ᏑCounting));");
        StringAssert.Contains(text, "=> promotedᴛ.before(this.ΔNamed, note);", "a field named like the type is forwarded under the marked name");
    }

    [TestMethod]
    public void ARecordWhoseFieldsAreMissingIsAnError()
    {
        string[] errors = Run(Records.Replace("\"Named\")", "\"Renamed\")", StringComparison.Ordinal)).Errors;

        Assert.IsTrue(errors.Any(error => error.Contains("GO2CS0003", StringComparison.Ordinal) && error.Contains("'Renamed'", StringComparison.Ordinal)), string.Join("\r\n", errors));
    }

    [TestMethod]
    public void TheCallReachesTheMethodInItsOwnAssembly() =>
        Assert.AreEqual((nint)1, CallBefore(Lib(LibPackage)), "retry's own before answers -1");

    [TestMethod]
    public void ALibraryWithoutTheMethodIsAnErrorThatNamesIt()
    {
        System.Reflection.TargetInvocationException thrown = Assert.ThrowsException<System.Reflection.TargetInvocationException>(() =>
            CallBefore(Lib(LibPackage.Replace("nint before(this Named o", "nint earlier(this Named o", StringComparison.Ordinal))));

        Assert.IsInstanceOfType(thrown.InnerException, typeof(MissingMethodException));
        StringAssert.Contains(thrown.InnerException!.Message, "Go's method lib.Named.before");
        StringAssert.Contains(thrown.InnerException!.Message, "matching conversions");
    }

    [TestMethod]
    public void WithoutARecordNothingIsDeclared()
    {
        Dictionary<string, string> parts = Run("").Parts;

        Assert.IsFalse(parts.Keys.Any(name => name.EndsWith(".promoted.g.cs", StringComparison.Ordinal)), string.Join(", ", parts.Keys));
    }
}
