// SameNameDeepPromotionTests.cs - Gbtc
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
/// A struct that Go gives a whole interface's method set from BELOW a struct embed: golang.org/x/net's ipv4 and ipv6
/// <c>PacketConn{genericOpt; payloadHandler}</c> over <c>payloadHandler{net.PacketConn; rawOpt}</c>, and the plain
/// <c>Wrapper{inner}</c> over <c>inner{Addrer}</c>.
/// </summary>
/// <remarks>
/// <para>
/// Same name: the interface's field is the EMBEDDED struct's, under the interface's name, and the type generator
/// declares its promoted accessor on the outer struct as <c>ΔPacketConn</c> (CS0542 forbids the bare name). The implement
/// generator looked for a field of that name on the struct itself, found none, and derived <c>PacketConn</c>, the TYPE:
/// CS0120 on the value partial's members and CS1061 on the method-set twins.
/// </para>
/// <para>
/// Any name: the converter writes a call through a POINTER to such a struct as a method call on the box
/// (<c>w.LocalAddr()</c> on <c>ж&lt;Wrapper&gt;</c>), and only the value twins existed (CS1929, CS1061 from another
/// package, where the twins' class is out of sight). Each promoted method gets its <c>ж&lt;S&gt;</c> form in the twins'
/// own class, which golib's method-set scan reads as the same Go method (IsValueMethodTwin keys on the declaring type).
/// A depth-1 embed is the control: the converter spells its calls through the field, so it gets no form. An ORDINARY field
/// of the interface's type beside the struct embed (<c>Beside{inner; held Addrer}</c>) is no such embed, and the form stays.
/// </para>
/// </remarks>
[TestClass]
public class SameNameDeepPromotionTests
{
    private const string Path = @"C:\go2cs\src\core\a\a.cs";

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
        [assembly: GoImplement<global::go.a_package.Beside, global::go.enc_package.Encoding>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.Beside, global::go.enc_package.Encoding>(Promoted = true)]
        [assembly: GoImplement<global::go.a_package.Shallow, global::go.enc_package.Encoding>(Pointer = true)]
        [assembly: GoImplement<global::go.a_package.Shallow, global::go.enc_package.Encoding>(Promoted = true)]

        namespace go;

        [GoPackage("a")]
        public static partial class a_package
        {
            [GoType] public partial struct handler
            {
                /*embed*/ public enc_package.Encoding Encoding;
                public nint n;
            }

            [GoType] public partial struct Encoding
            {
                /*embed*/ public handler handler;
                public @string Name;
            }

            [GoType] public partial struct inner
            {
                /*embed*/ public enc_package.Encoding Encoding;
                public nint n;
            }

            [GoType] public partial struct Wrapper
            {
                /*embed*/ public inner inner;
                public @string Name;
            }

            [GoType] public partial struct Beside
            {
                /*embed*/ public inner inner;
                internal enc_package.Encoding held;
            }

            [GoType] public partial struct Shallow
            {
                /*embed*/ public enc_package.Encoding Encoding;
                public @string Name;
            }
        }
        """;

    // Calls a C# consumer in the struct's own assembly writes, where the now-public twins' class is in scope beside the
    // struct's members: the value call must bind the struct's instance member, the box call the pointer form.
    private const string CallerPath = @"C:\go2cs\src\core\a\caller.cs";

    private const string Caller =
        """
        namespace go;

        public static class caller
        {
            public static @string EncodingByValue(a_package.Encoding e) => e.NewDecoder();
            public static @string EncodingByPointer(ж<a_package.Encoding> p) => p.NewDecoder();
            public static @string WrapperByValue(a_package.Wrapper w) => w.NewDecoder();
            public static @string WrapperByPointer(ж<a_package.Wrapper> p) => p.NewDecoder();
            public static @string BesideByValue(a_package.Beside b) => b.NewDecoder();
            public static @string BesideByPointer(ж<a_package.Beside> p) => p.NewDecoder();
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
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(Caller, options, path: CallerPath),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\a\obj\a.GlobalUsings.g.cs")],
            References().Append(MetadataReference.CreateFromImage(image.ToArray())), library);

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out output, out _);

        return output.SyntaxTrees.Except(compilation.SyntaxTrees).ToDictionary(tree => tree.FilePath, tree => tree.ToString());
    }

    // The value implementation part generated for `structName` (the partial and its twins' class), with the compile
    // errors its own implement parts (the value part and the pointer adapter) carry.
    private static (string Value, string[] Errors) ValuePart(string structName)
    {
        Dictionary<string, string> parts = Run(out Compilation output);

        List<KeyValuePair<string, string>> implement = [.. parts.Where(part =>
            part.Key.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) &&
            System.IO.Path.GetFileName(part.Key).Contains($".{structName}-global__", StringComparison.Ordinal))];

        KeyValuePair<string, string> value = implement.SingleOrDefault(part => !System.IO.Path.GetFileName(part.Key).Contains("-ptr", StringComparison.Ordinal));

        Assert.IsNotNull(value.Value, $"no value part for {structName}; generated: " + string.Join(", ", parts.Keys.Select(System.IO.Path.GetFileName)));

        HashSet<string> implementPaths = [.. implement.Select(part => part.Key)];

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && implementPaths.Contains(diagnostic.Location.SourceTree?.FilePath ?? ""))
            .Select(diagnostic => diagnostic.ToString())];

        return (value.Value, errors);
    }

    [TestMethod]
    public void ASameNameInterfaceBelowAStructEmbedForwardsThroughThePromotedMember()
    {
        (string value, string[] errors) = ValuePart("Encoding");

        StringAssert.Contains(value, "=> ΔEncoding.NewDecoder()", "the value partial reads the promoted member TypeGenerator declares");
        StringAssert.Contains(value, "recvᴛ.ΔEncoding.NewDecoder()", "the method-set twin reads it too");
        Assert.IsFalse(value.Contains("=> Encoding.NewDecoder()"), "bare `Encoding` inside struct Encoding binds the TYPE (CS0120)");
        Assert.IsFalse(value.Contains("recvᴛ.Encoding."), "struct Encoding has no member `Encoding` (CS1061)");
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void ADifferentlyNamedDeepPromotionKeepsTheInterfacesName()
    {
        (string value, string[] errors) = ValuePart("Wrapper");

        StringAssert.Contains(value, "recvᴛ.Encoding.NewDecoder()", "Wrapper's promoted member is named after the interface, as before");
        Assert.IsFalse(value.Contains("ΔEncoding"), "no marker where nothing collides");
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void ADeepPromotedMethodHasItsPointerFormBesideItsTwin()
    {
        foreach (string structName in new[] { "Encoding", "Wrapper", "Beside" })
        {
            (string value, string[] errors) = ValuePart(structName);

            StringAssert.Contains(value, $"public static global::go.@string NewDecoder(this global::go.ж<a_package.{structName}> Ꮡrecv) => Ꮡrecv.Value.NewDecoder();",
                $"{structName}: a call through the box binds the form, which calls the struct's member");
            StringAssert.Contains(value, "global::System.CodeDom.Compiler.GeneratedCode(",
                $"{structName}: the public class is marked as the type generator marks its own promoted host");
            StringAssert.Contains(value, "global::System.Diagnostics.DebuggerNonUserCode, global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]\r\n" +
                                         $"public static class aᴛ{structName}ᴛEncodingᴛpromoted",
                $"{structName}: the twins' class takes the public struct's accessibility, so another package binds the form, and its name is hidden (tier 2)");
            Assert.AreEqual(1, value.Split($"internal static global::go.@string NewDecoder(this a_package.{structName} recvᴛ)").Length - 1,
                $"{structName}: the value twin it mirrors is still in the same class, once");
            Assert.AreEqual(0, errors.Length, $"{structName}: the generated parts compile:\n" + string.Join("\n", errors));
        }
    }

    [TestMethod]
    public void TheExposedTwinsNeitherShadowNorAmbiguateTheStructsMembers()
    {
        Run(out Compilation output);
        SyntaxTree tree = output.SyntaxTrees.Single(syntaxTree => syntaxTree.FilePath == CallerPath);
        SemanticModel model = output.GetSemanticModel(tree);

        Diagnostic[] errors = [.. model.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)];
        Assert.AreEqual(0, errors.Length, "the calls bind with no ambiguity (CS0121) or other error:\n" + string.Join("\n", errors));

        foreach (Microsoft.CodeAnalysis.CSharp.Syntax.MethodDeclarationSyntax method in tree.GetRoot().DescendantNodes().OfType<Microsoft.CodeAnalysis.CSharp.Syntax.MethodDeclarationSyntax>())
        {
            Microsoft.CodeAnalysis.CSharp.Syntax.InvocationExpressionSyntax call = method.DescendantNodes().OfType<Microsoft.CodeAnalysis.CSharp.Syntax.InvocationExpressionSyntax>().Single();
            IMethodSymbol bound = (IMethodSymbol)model.GetSymbolInfo(call).Symbol!;
            string name = method.Identifier.Text;

            if (name.EndsWith("ByValue", StringComparison.Ordinal))
            {
                Assert.IsNull(bound.ReducedFrom, $"{name}: the value call binds the struct's instance member, never the twin");
                Assert.AreEqual(name.Replace("ByValue", ""), bound.ContainingType.Name, name);
            }
            else
            {
                Assert.IsNotNull(bound.ReducedFrom, $"{name}: the box call binds the pointer form");
                StringAssert.EndsWith(bound.ContainingType.Name, "ᴛEncodingᴛpromoted", name);
                Assert.AreEqual("ж", bound.ReducedFrom!.Parameters[0].Type.Name, $"{name}: the form on the box, not the value twin");
            }
        }
    }

    [TestMethod]
    public void ADepthOneEmbedGetsNoPointerForm()
    {
        (string value, string[] errors) = ValuePart("Shallow");

        Assert.IsFalse(value.Contains("ж<a_package.Shallow>"), "the converter spells a depth-1 call through its field (`(~s).Encoding.NewDecoder()`)");
        StringAssert.Contains(value, "internal static class aᴛShallowᴛEncodingᴛpromoted", "and the twins' class stays internal");
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }
}
