// StringWrapperConversionTests.cs - Gbtc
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
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// go2cs-gen gives every defined string type (<c>[GoType("@string")]</c>) golib's <c>IGoStringWrapper&lt;T&gt;</c>, the
/// member golib's StringToType&lt;T&gt;(@string) reaches a named type argument through instead of reflection: Go's
/// <c>T(s)</c>, and an untyped string constant used as <c>T</c>, where <c>T</c> is a <c>~string</c> type parameter
/// instantiated with <c>type Mode string</c>. These rows compile a wrapper, run golib's conversion on it and on @string
/// itself, and compare with Go's answers. Behavioral ApproxStringDefinedType runs the converter's side from Go source;
/// NumericWrapperConversionTests is the numeric counterpart.
/// </summary>
[TestClass]
public class StringWrapperConversionTests
{
    private const string Package =
        """
        namespace go;

        [GoPackage("scast")]
        public static partial class scast_package
        {
            [GoType("@string")] partial struct mode;

            public static string Probe() => string.Join(" ",
                ((@string)StringToType<mode>((@string)"on"u8)).ToString(),
                StringToType<mode>((@string)"on"u8) == (mode)(@string)"on"u8,
                StringToType<mode>((@string)"héllo"u8).Length,
                StringToType<@string>((@string)"k"u8).ToString(),
                StringToType<mode>(default(@string)).Length);
        }
        """;

    private static (Compilation Output, Diagnostic[] Errors) Generated()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        IEnumerable<MetadataReference> references = trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));

        CSharpCompilation compilation = CSharpCompilation.Create("scast",
            [CSharpSyntaxTree.ParseText(Package, options, path: @"C:\go2cs\src\core\scast\scast.cs"),
             CSharpSyntaxTree.ParseText("global using static go.builtin;\nglobal using System;\n", options, path: @"C:\go2cs\src\core\scast\obj\scast.GlobalUsings.g.cs")],
            references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        return (output, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    [TestMethod]
    public void ADefinedStringImplementsTheWrapper()
    {
        (Compilation output, Diagnostic[] errors) = Generated();

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));

        INamedTypeSymbol type = output.GetTypeByMetadataName("go.scast_package")!.GetTypeMembers("mode").Single();

        Assert.IsTrue(type.AllInterfaces.Any(contract => contract.ToDisplayString() == "go.golib.IGoStringWrapper<go.scast_package.mode>"),
            "mode implements IGoStringWrapper<mode>: " + string.Join(", ", type.AllInterfaces.Select(contract => contract.ToDisplayString())));
    }

    [TestMethod]
    public void GolibsConversionGivesGosAnswersThroughTheGeneratedMember()
    {
        (Compilation output, Diagnostic[] errors) = Generated();

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));

        using MemoryStream image = new();
        Assert.IsTrue(output.Emit(image).Success, "the package emits an assembly");

        System.Reflection.MethodInfo probe = Assembly.Load(image.ToArray()).GetType("go.scast_package", throwOnError: true)!.GetMethod("Probe")!;

        // Go: string(mode("on")) "on"; mode("on") == "on" true; len(mode("héllo")) 6 bytes; string("k") "k"; len(mode("")) 0.
        Assert.AreEqual("on True 6 k 0", probe.Invoke(null, null));
    }
}
