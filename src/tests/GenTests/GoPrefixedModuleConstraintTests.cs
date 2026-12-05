// GoPrefixedModuleConstraintTests.cs - Gbtc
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
/// A module whose path starts <c>go.</c> (go.uber.org, go.etcd.io, go.yaml.in, ...) converts into a namespace under
/// <c>go.go</c>, and once <c>go.go</c> exists every bare <c>go.X</c> written inside a <c>go.*</c> namespace binds to
/// <c>go.go.X</c>: lookup meets the namespace <c>go.go</c> as a member of <c>go</c> before the root. go2cs-gen wrote a
/// generic method's constraint as the symbol's plain display string, so zap's <c>objects[T zapcore.ObjectMarshaler]</c>
/// receiver got the ж-forwarder <c>where T : go.go.uber.org.zap.zapcore_package.ObjectMarshaler</c> inside
/// <c>namespace go.go.uber.org</c>: CS0234, then CS0314. The constraint is now written <c>global::</c>-qualified, as
/// every other type spelling in the forwarder already is.
/// </summary>
[TestClass]
public class GoPrefixedModuleConstraintTests
{
    private const string Source = """
        namespace go
        {
            [System.AttributeUsage(System.AttributeTargets.Method)]
            public sealed class GoRecvAttribute : System.Attribute { }

            public class ж<T> { public ref T DerefOrNull() => throw null!; public ref T val => throw null!; }
        }

        // The constraint's package, under a go.-prefixed module path: its namespace makes go.go exist.
        namespace go.go.example.org.lib
        {
            public static partial class marsh_package
            {
                public interface Marshaler { }
            }
        }

        namespace go.go.example.org
        {
            using marsh = global::go.go.example.org.lib.marsh_package;

            public partial struct objects<T>
                where T : marsh.Marshaler
            {
            }

            public static partial class app_package
            {
                [GoRecv] public static void Reset<T>(this ref objects<T> os, int n)
                    where T : marsh.Marshaler
                {
                }
            }
        }
        """;

    private static (string forwarder, Diagnostic[] generatedErrors) Run()
    {
        CSharpCompilation compilation = CSharpCompilation.Create("app",
            [CSharpSyntaxTree.ParseText(Source)],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location)],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        CSharpGeneratorDriver.Create(new RecvGenerator())
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        SyntaxTree[] generated = output.SyntaxTrees.Except(compilation.SyntaxTrees).ToArray();

        string[] forwarders = generated
            .Select(tree => tree.ToString())
            .Where(text => text.Contains(" Reset<T>(this ж<", StringComparison.Ordinal))
            .ToArray();

        Assert.AreEqual(1, forwarders.Length, "exactly one ж-forwarder is generated for Reset<T>:\n" + string.Join("\n----\n", generated.Select(tree => tree.ToString())));

        // The codes a misbound spelling produces; the shim lacks golib, so other codes are not this defect's.
        Diagnostic[] errors = output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Id is "CS0234" or "CS0246" or "CS0314" && generated.Contains(diagnostic.Location.SourceTree))
            .ToArray();

        return (forwarders[0], errors);
    }

    [TestMethod]
    public void AConstraintUnderAGoPrefixedModuleIsGlobalQualified()
    {
        (string forwarder, _) = Run();

        StringAssert.Contains(forwarder, "where T : global::go.go.example.org.lib.marsh_package.Marshaler",
            "the forwarder's constraint must be global::-qualified, or go.go captures its root:\n" + forwarder);
    }

    [TestMethod]
    public void TheForwarderBindsItsConstraint()
    {
        (string forwarder, Diagnostic[] errors) = Run();

        Assert.AreEqual(0, errors.Length, "the generated forwarder misbinds a type:\n" + string.Join("\n", errors) + "\n" + forwarder);
    }

    // A converted package of a go.-prefixed module, against the real golib: its own namespace makes go.go exist.
    private static string ModulePackage(string levelBasic, string otherBasic, string valueType) => $$"""
        [assembly: go.GoImplicitConv<go.go.example.org.app_package.Level, go.go.example.org.app_package.Other>(ValueType = "{{valueType}}")]

        namespace go.go.example.org;

        [GoPackage("app")]
        public static partial class app_package
        {
            partial struct Level /*num:{{levelBasic}}*/;
            partial struct Other /*num:{{otherBasic}}*/;
        }
        """;

    private const string TemplateUsings = """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        global using uint8 = System.Byte;
        global using uint16 = System.UInt16;
        global using uint32 = System.UInt32;
        global using uint64 = System.UInt64;
        global using int8 = System.SByte;
        global using int16 = System.Int16;
        global using int32 = System.Int32;
        global using int64 = System.Int64;
        global using float32 = System.Single;
        global using float64 = System.Double;
        global using complex128 = System.Numerics.Complex;
        global using rune = System.Int32;
        global using GoBigConst = System.Numerics.BigInteger;
        global using GoTagAttribute = System.ComponentModel.DescriptionAttribute;
        global using GoInitAttribute = System.Runtime.CompilerServices.ModuleInitializerAttribute;
        """;

    private static IEnumerable<MetadataReference> GolibReferences()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    /// <summary>
    /// The implicit conversion between two named numerics names its target with the symbol's plain display string
    /// (ImplicitConvGenerator, the ValueType arm), so in a go.-prefixed module the operator's return type and its
    /// <c>new</c> bind under go.go. The template roots both operand spellings, and the generator roots the two bodies
    /// it writes itself: a uintptr-backed source (<c>new T((nint)(nuint)src.Value)</c>) and a pair whose basics do not
    /// convert implicitly (<c>new T((long)src.Value)</c> for uint64 to int64).
    /// </summary>
    [TestMethod]
    [DataRow("nint", "nint", "nint", "(nint)src.Value", DisplayName = "the template's own body")]
    [DataRow("uintptr", "nint", "nint", "(nint)(nuint)src.Value", DisplayName = "a uintptr-backed source")]
    [DataRow("uint64", "int64", "int64", "(long)src.Value", DisplayName = "a pair with no implicit basic conversion")]
    public void ANamedNumericConversionUnderAGoPrefixedModuleCompiles(string levelBasic, string otherBasic, string valueType, string body)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("app",
            [CSharpSyntaxTree.ParseText(ModulePackage(levelBasic, otherBasic, valueType), options, path: @"C:\go2cs\src\app\app.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\app\obj\app.GlobalUsings.g.cs")],
            GolibReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new ImplicitConvGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string generated = string.Join("\n----\n", output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .Select(tree => tree.FilePath + "\n" + tree.ToString())
            .Where(text => text.Contains("implicit operator", StringComparison.Ordinal)));

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();

        Assert.IsTrue(generated.Length > 0, "no conversion operator was generated");
        StringAssert.Contains(generated, body, "the row did not take the body it names, so it tests another path:\n" + generated);
        Assert.AreEqual(0, errors.Length, "the conversion must compile under a go.-prefixed module:\n" + string.Join("\n", errors) + "\n" + generated);
    }
}
