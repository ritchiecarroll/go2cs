// PointerAdapterValueMethodNilTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// ImplementGenerator's POINTER adapter (<c>pkg_TжI</c>, for a <c>*T</c> converted to an interface in the source) forwards
/// a value method the struct DECLARES through golib's <c>GoReflect.ValueMethodRecv</c>, so a nil <c>*T</c> raises Go's
/// <c>(*T).M</c> wrapper text, "value method pkg.T.M called using nil *T pointer", as the shells built at run time do
/// (COORD ruling 3, revised 2026-12-16). A non-nil box passes through and the pointee is read at the call. A
/// pointer-receiver method still binds the box itself.
/// </summary>
[TestClass]
public class PointerAdapterValueMethodNilTests
{
    private const string PackageSource =
        """
        namespace go;

        partial class nilfwd_package {

        partial struct cell {
            internal nint v;
        }

        internal static @string String(this cell c) { return "cell"; }

        internal static nint Grow(this ref cell c) { c.v++; return c.v; }

        internal static @string @event(this cell c) { return "event"; }

        partial interface stringer {
            @string String();
            nint Grow();
            @string @event();
        }

        } // end nilfwd_package
        """;

    private const string PackageInfo =
        """
        using go;

        [assembly: GoImplement<cell, stringer>(Pointer = true)]

        namespace go;

        [GoPackage("nilfwd")]
        public static partial class nilfwd_package
        {
            internal partial interface stringer {}
            internal partial struct cell {}
        }
        """;

    private const string Usings =
        """
        global using static go.builtin;
        global using static go.nilfwd_package;
        global using System;
        global using any = System.Object;
        """;

    [TestMethod]
    public void ADeclaredValueMethodIsForwardedThroughGoReflectsNilRule()
    {
        // Failing-first record (2026-12-16): the forwarder read `m_box.Value.String()`, whose nil check raises the
        // nil-dereference text where Go's wrapper raises panicwrap.
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("nilfwd",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "nilfwd.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "nilfwd.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        string adapter = driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Single(source => source.HintName.Contains("cell") && source.HintName.Contains("stringer") && source.HintName.Contains("-ptr"))
            .SourceText.ToString();

        StringAssert.Contains(adapter, "global::go.GoReflect.ValueMethodRecv(m_box, \"String\").Value.String()");
        Assert.IsFalse(adapter.Contains("m_box.Value.String()"), "the declared value method no longer reads the box's Value getter");
        StringAssert.Contains(adapter, "m_box.Grow()", "a pointer-receiver method binds the box itself");
    }

    [TestMethod]
    public void AKeywordNamedValueMethodPassesItsGoName()
    {
        // Failing-first record (2026-12-16): the forwarder passed "@event", the C# spelling, which golib finds no
        // method by, so the text read main.K.@event where Go reads main.K.event.
        string adapter = Generate();

        StringAssert.Contains(adapter, "global::go.GoReflect.ValueMethodRecv(m_box, \"event\").Value.@event()");
        Assert.IsFalse(adapter.Contains("\"@event\""), "the name golib reads carries no C# keyword escape");
    }

    private static string Generate()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation input = CSharpCompilation.Create("nilfwd",
            [
                CSharpSyntaxTree.ParseText(PackageSource, options, path: "nilfwd.cs"),
                CSharpSyntaxTree.ParseText(PackageInfo, options, path: "package_info.cs"),
                CSharpSyntaxTree.ParseText(Usings, options, path: "nilfwd.GlobalUsings.g.cs")
            ],
            GoInterfaceMemberGuardTests.References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(GoInterfaceMemberGuardTests.AllGenerators().ToArray())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(input, out Compilation output, out _);

        using MemoryStream image = new();
        EmitResult emitted = output.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join("\n", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        return driver.GetRunResult().Results
            .SelectMany(result => result.GeneratedSources)
            .Single(source => source.HintName.Contains("cell") && source.HintName.Contains("stringer") && source.HintName.Contains("-ptr"))
            .SourceText.ToString();
    }
}
