// NamedArrayPointerElementTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// The zero value of a named fixed-size array: an element whose type needs construction is constructed, and a POINTER
/// to that same type is not, since Go's zero pointer is nil. The generator asked its question of the type behind the
/// pointer and wrote <c>new ж&lt;node&gt;(nil)</c>, which cannot compile (CS0144): Go's
/// <c>type nodes [3]*node</c> over a node with an array field, and wazero's
/// <c>type regInUseSet[...] [64]*vrState[...]</c>.
/// </summary>
[TestClass]
public class NamedArrayPointerElementTests
{
    private const string Path = @"C:\go2cs\src\core\ptest\ptest.cs";

    // The converter's own shapes. `values` is the control: its element is constructed.
    private const string Package =
        """
        namespace go;

        [GoPackage("ptest")]
        public static partial class ptest_package
        {
            partial struct node { internal array<nint> buf = new(4); internal nint n; }

            partial struct cell<T> { internal array<nint> buf = new(4); internal T v; }

            [GoType("[3]node")] partial struct values;

            [GoType("[3]ж<node>")] partial struct pointers;

            [GoType("[3]ж<cell<T>>")] partial struct generics<T>;
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using any = System.Object;
        """;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static (Compilation Output, string[] Generated) Generate()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("ptest",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\ptest\obj\ptest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out ImmutableArray<Diagnostic> _);

        return (output, output.SyntaxTrees.Skip(compilation.SyntaxTrees.Length).Select(tree => tree.ToString()).ToArray());
    }

    [TestMethod]
    public void APointerElementIsNeverConstructed()
    {
        (_, string[] generated) = Generate();

        foreach (string name in new[] { "pointers", "generics<T>" })
        {
            string part = generated.Single(source => source.Contains($" partial struct {name} "));
            Assert.IsFalse(part.Contains(">(nil)"), $"{name}: a pointer element's zero value is nil, never a construction:\n{part}");
        }
    }

    [TestMethod]
    public void AStructElementThatNeedsItIsStillConstructed()
    {
        (_, string[] generated) = Generate();

        string part = generated.Single(source => source.Contains(" partial struct values "));
        Assert.IsTrue(part.Contains("new node(nil)"), $"values: node's array field is allocated by its constructor:\n{part}");
    }

    [TestMethod]
    public void EveryGeneratedArrayCompiles()
    {
        (Compilation output, _) = Generate();

        Diagnostic[] errors = output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .ToArray();

        Assert.AreEqual(0, errors.Length, "the package and its generated arrays must compile:\n" + string.Join("\n", errors.Select(error => error.ToString())));
    }
}
