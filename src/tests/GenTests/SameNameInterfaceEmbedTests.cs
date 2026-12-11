// SameNameInterfaceEmbedTests.cs - Gbtc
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
/// A struct that embeds an INTERFACE carrying the struct's own simple name, from another package: Go's
/// <c>type Encoding struct { encoding.Encoding }</c> (golang.org/x/text encoding/internal), and the everyday wrapper
/// idiom <c>type Conn struct { net.Conn }</c>.
/// </summary>
/// <remarks>
/// A C# member cannot be named like its enclosing type (CS0542), so the converter declares the embed field as
/// <c>ΔEncoding</c>. The implement generator derived the forwarding field from the INTERFACE's simple name and spelled
/// it <c>Encoding</c>: inside <c>struct Encoding</c> that binds the TYPE (CS0120 on the value partial's forward), and
/// <c>recvᴛ.Encoding</c> / <c>m_box.Value.Encoding</c> bind nothing (CS1061, the method-set entries and the pointer
/// adapter). The control is a struct of a DIFFERENT name embedding the same interface, whose field keeps the plain name.
/// </remarks>
[TestClass]
public class SameNameInterfaceEmbedTests
{
    private const string Path = @"C:\go2cs\src\core\a\a.cs";

    // The embedded interface's package, compiled on its own and referenced as an image, as a converted build does.
    private const string EncPackage =
        """
        namespace go;

        [GoPackage("enc")]
        public static partial class enc_package
        {
            public partial interface Encoding { @string NewDecoder(); }
        }
        """;

    private const string Package =
        """
        using go;

        [assembly: GoImplement<global::go.a_package.Encoding, global::go.enc_package.Encoding>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.Encoding, global::go.enc_package.Encoding>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Wrapper, global::go.enc_package.Encoding>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.Wrapper, global::go.enc_package.Encoding>(Promoted = true)]

        namespace go;

        [GoPackage("a")]
        public static partial class a_package
        {
            [GoType] public partial struct Encoding
            {
                /*embed*/ public enc_package.Encoding ΔEncoding;
                public @string Name;
            }

            [GoType] public partial struct Wrapper
            {
                /*embed*/ public enc_package.Encoding Encoding;
                public @string Name;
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

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static Dictionary<string, string> Run(out Compilation output)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        CSharpCompilationOptions library = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);

        CSharpCompilation enc = CSharpCompilation.Create("enc",
            [CSharpSyntaxTree.ParseText(EncPackage, options, path: @"C:\go2cs\src\core\enc\enc.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\enc\obj\enc.GlobalUsings.g.cs")],
            References(), library);

        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = enc.Emit(image);
        Assert.IsTrue(emitted.Success, "enc must emit clean: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation compilation = CSharpCompilation.Create("a",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\a\obj\a.GlobalUsings.g.cs")],
            References().Append(MetadataReference.CreateFromImage(image.ToArray())), library);

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out output, out _);

        return output.SyntaxTrees.Except(compilation.SyntaxTrees).ToDictionary(tree => tree.FilePath, tree => tree.ToString());
    }

    // Every implement part generated for the struct named `structName` (the value partial and its method-set entries,
    // and the pointer adapter), with the compile errors the generated trees carry.
    private static (List<KeyValuePair<string, string>> Parts, string[] Errors) ImplementParts(string structName)
    {
        Dictionary<string, string> parts = Run(out Compilation output);

        List<KeyValuePair<string, string>> implement = [.. parts.Where(part =>
            part.Key.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) &&
            System.IO.Path.GetFileName(part.Key).Contains($".{structName}-global__", StringComparison.Ordinal))];

        Assert.AreNotEqual(0, implement.Count, $"no implement part for {structName}; generated: " + string.Join(", ", parts.Keys.Select(System.IO.Path.GetFileName)));

        HashSet<string> paths = [.. implement.Select(part => part.Key)];

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && paths.Contains(diagnostic.Location.SourceTree?.FilePath ?? ""))
            .Select(diagnostic => diagnostic.ToString())];

        return (implement, errors);
    }

    [TestMethod]
    public void ASameNameInterfaceEmbedForwardsThroughTheDeclaredField()
    {
        (List<KeyValuePair<string, string>> parts, string[] errors) = ImplementParts("Encoding");

        Assert.AreEqual(2, parts.Count, "the value implementation and the pointer adapter: " + string.Join(", ", parts.Select(part => part.Key)));
        string all = string.Join("\n", parts.Select(part => part.Value));

        StringAssert.Contains(all, "=> ΔEncoding.NewDecoder()", "the value partial forwards through the field the struct declares");
        StringAssert.Contains(all, "recvᴛ.ΔEncoding.NewDecoder()", "the method-set entry reads the declared field");
        StringAssert.Contains(all, "m_box.Value.ΔEncoding.NewDecoder()", "the pointer adapter reads the declared field");
        Assert.IsFalse(all.Contains("=> Encoding.NewDecoder()"), "bare `Encoding` inside struct Encoding binds the TYPE (CS0120)");
        // `enc_package.Encoding.NewDecoder()` is the explicit implementation's own NAME and stays; the receivers must not
        // read a member struct Encoding does not declare (CS1061).
        Assert.IsFalse(all.Contains("recvᴛ.Encoding.") || all.Contains("m_box.Value.Encoding."), "a receiver reads `.Encoding`, which struct Encoding does not declare (CS1061)");
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void ADifferentlyNamedStructKeepsThePlainEmbedField()
    {
        (List<KeyValuePair<string, string>> parts, string[] errors) = ImplementParts("Wrapper");

        Assert.AreEqual(2, parts.Count, "the value implementation and the pointer adapter: " + string.Join(", ", parts.Select(part => part.Key)));
        string all = string.Join("\n", parts.Select(part => part.Value));

        StringAssert.Contains(all, "=> Encoding.NewDecoder()", "Wrapper's embed field is named after the interface, as before");
        StringAssert.Contains(all, "m_box.Value.Encoding.NewDecoder()", "and its pointer adapter reads it under that name");
        Assert.IsFalse(all.Contains("ΔEncoding"), "no marker where nothing collides");
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }
}
