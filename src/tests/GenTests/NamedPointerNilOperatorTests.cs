// NamedPointerNilOperatorTests.cs - Gbtc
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
/// A named pointer type (<c>type P *pair</c>) is a generated pointer STRUCT over its box (option A, 2026-12-16), and its
/// zero value holds a null box (<c>P np = default;</c>). Every OUTBOUND conversion the generator writes for it must read
/// that null box as Go's nil pointer: to the box (<c>(ж&lt;pair&gt;)np</c>), to <c>uintptr</c> and to <c>void*</c>. Each
/// defers to the box's own operator, which already answers a null box (0 and null), so the wrapper hands over its box as
/// it is. (While the wrapper was a CLASS its zero value was itself null, and the operators read the box with <c>?.</c>:
/// with <c>value.m_value</c> they faulted where Go's <c>uintptr(unsafe.Pointer(np))</c> is 0 and <c>unsafe.Pointer(np) ==
/// nil</c> is true. A struct cannot be null, so that fault has no route.) Compiled with the real golib and the generated
/// part, then RUN.
/// The behavioral row DefinedNamedPointer carries the same lines through the converter.
/// </summary>
[TestClass]
public class NamedPointerNilOperatorTests
{
    private const string Path = @"C:\go2cs\src\core\npnil\npnil.cs";

    private const string Package =
        """
        namespace go;

        [GoPackage("npnil")]
        public static partial class npnil_package
        {
            public partial struct pair {
                public nint A;
            }

            public partial struct P /*ж<pair>*/;

            public static unsafe string Probe()
            {
                P np = default;
                ж<pair> box = np;
                void* raw = np;
                return $"{((uintptr)np).Value} {raw == null} {box == null}";
            }
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    private static List<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => (MetadataReference)MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location))
            .ToList();
    }

    private static (string generated, Diagnostic[] errors, Compilation output) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("npnil",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\npnil\obj\npnil.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string generated = string.Join("\n", driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Where(source => source.HintName.Contains("npnil_package.P.", StringComparison.Ordinal))
            .Select(source => source.SourceText.ToString()));

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();

        return (generated, errors, output);
    }

    [TestMethod]
    public void EveryOutboundConversionOfANamedPointerReadsANullWrapperAsNil()
    {
        (string generated, Diagnostic[] errors, Compilation output) = Run();

        Assert.AreEqual(0, errors.Length, "the package compiles: " + string.Join("; ", errors.Take(5)));

        using MemoryStream image = new();
        Assert.IsTrue(output.Emit(image).Success, "the package emits an assembly");
        System.Reflection.MethodInfo probe = Assembly.Load(image.ToArray()).GetType("go.npnil_package", throwOnError: true)!.GetMethod("Probe")!;

        // Go: var np P; uintptr(unsafe.Pointer(np)) is 0, unsafe.Pointer(np) == nil and (*pair)(np) == nil are true.
        Assert.AreEqual("0 True True", probe.Invoke(null, null)!.ToString());

        // The generated operators themselves, each handing over its box as it is.
        StringAssert.Contains(generated, "public static unsafe implicit operator uintptr(P value) => (uintptr)value.m_value;");
        StringAssert.Contains(generated, "public static unsafe implicit operator void*(P value) => (void*)value.m_value;");
        StringAssert.Contains(generated, "public static implicit operator ж<pair>(P value) => value.m_value;");
        Assert.IsFalse(generated.Contains("?.m_value"), "a struct wrapper is never null, so nothing reads its box with `?.`");
    }
}
