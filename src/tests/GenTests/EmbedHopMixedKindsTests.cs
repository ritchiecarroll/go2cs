// EmbedHopMixedKindsTests.cs - Gbtc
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
using static go2cs.Symbols;

namespace go2cs.Tests;

/// <summary>
/// Two defects in how ImplementGenerator finds and uses a struct's pointer embed (its "hop"), each found by a CS1929
/// in a real module and each guarded by a behavioral row: ForeignPtrEmbedIfaceUser and EmbeddedFuncTypePromotion.
/// These tests pin the same two decisions at the generator, so removing either fix fails here as well.
/// </summary>
/// <remarks>
/// <para>
/// A struct named like the type it embeds by pointer cannot carry a member of its own name, so the converter writes the
/// member with the Δ marker: sqlx's <c>Conn</c> embeds <c>*sql.Conn</c> as <c>ΔConn</c>. GetPointerEmbeds has to read that
/// member as the embed, or the hop element is never resolved.
/// </para>
/// <para>
/// A struct with depth-1 embeds of mixed kinds (go-redis's <c>redisClient{*baseClient; cmdable; hooks}</c>) must route
/// through the pointer embed only the methods that embed provides. <c>Ping</c> comes from the func-type embed
/// <c>cmdable</c>; routed through the hop it became <c>this.baseClient.Value.Ping()</c>, which binds nothing (CS1929).
/// </para>
/// </remarks>
[TestClass]
public class EmbedHopMixedKindsTests
{
    // A stand-in for golib's pointer box: GetPointerEmbeds keys on the `ж<T>` shape.
    private const string Box = "namespace go { public sealed class ж<T> { } }";

    private const string SameNamedPointerEmbeds =
        """
        namespace sql { public struct Conn { } }

        namespace sqlx
        {
            // The converter's spelling of `type Conn struct{ *sql.Conn }`.
            partial struct Conn
            {
                /*embed*/ public go.ж<sql.Conn> ΔConn;
            }

            // Control: the same member in a struct NOT named like the element is not the marked embed.
            partial struct Tx
            {
                /*embed*/ public go.ж<sql.Conn> ΔConn;
            }
        }

        namespace sqly
        {
            // Control: the same spelling with no embed mark is a named field, which promotes nothing.
            partial struct Conn
            {
                public go.ж<sql.Conn> ΔConn;
            }
        }
        """;

    [TestMethod]
    public void AStructNamedLikeItsPointerEmbedReadsTheMarkedMemberAsTheEmbed()
    {
        Compilation compilation = CSharpCompilation.Create("SameNamedPointerEmbed",
            [CSharpSyntaxTree.ParseText(SameNamedPointerEmbeds), CSharpSyntaxTree.ParseText(Box)],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location)]);

        INamedTypeSymbol Type(string metadataName) => compilation.GetTypeByMetadataName(metadataName)!;

        (string Name, INamedTypeSymbol Type) embed = StructDeclarationSyntaxExtensions.GetPointerEmbeds(Type("sqlx.Conn")).Single();

        Assert.AreEqual($"{ShadowVarMarker}Conn", embed.Name, "the hop is addressed through the member the converter declared");
        Assert.AreEqual("sql.Conn", embed.Type.ToDisplayString(), "and its element is the foreign Conn, so its box methods and namespace resolve");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetPointerEmbeds(Type("sqlx.Tx")).Count, "only a struct named like the element carries that spelling");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetPointerEmbeds(Type("sqly.Conn")).Count, "an unmarked field is not an embed");
    }

    private const string Path = @"C:\go2cs\src\core\main\main.cs";

    private const string Package =
        """
        using go;

        [assembly: GoImplement<global::go.main_package.redisClient, global::go.main_package.pingProcessor>]
        [assembly: GoImplement<global::go.main_package.redisClient, global::go.main_package.pingProcessor>(Pointer = true)]
        [assembly: GoImplement<global::go.main_package.soloClient, global::go.main_package.processor>]

        namespace go;

        [GoPackage("main")]
        public static partial class main_package
        {
            internal delegate @string cmdable(@string cmd);

            internal static @string Ping(this cmdable c) => c("ping");

            [GoType] partial struct baseClient
            {
                internal @string addr;
            }

            internal static @string Process(this ref baseClient c, @string cmd) => c.addr + cmd;

            [GoType] partial struct hooks
            {
                internal nint n;
            }

            internal static nint Hooks(this hooks h) => h.n;

            // Mixed kinds: Process comes through the pointer embed, Ping through the func-type embed.
            [GoType] partial struct redisClient
            {
                /*embed*/ internal ж<baseClient> baseClient;
                /*embed*/ internal cmdable cmdable;
                /*embed*/ internal hooks hooks;
            }

            [GoType] partial interface pingProcessor
            {
                @string Ping();
                @string Process(@string cmd);
            }

            // Control: the pointer embed is the only depth-1 embed, so the hop stays unconditional.
            [GoType] partial struct soloClient
            {
                /*embed*/ internal ж<baseClient> baseClient;
            }

            [GoType] partial interface processor
            {
                @string Process(@string cmd);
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

    // The value implementation part generated for `structName` cast to `interfaceName`, with the compile errors carried
    // by every implement part generated for that struct.
    private static (string Value, string[] Errors) ValuePart(string structName, string interfaceName)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("main",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path),
             CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\main\obj\main.GlobalUsings.g.cs")],
            References(), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator(), new RecvGenerator(), new ImplementGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        Dictionary<string, string> parts = output.SyntaxTrees.Except(compilation.SyntaxTrees).ToDictionary(tree => tree.FilePath, tree => tree.ToString());

        List<KeyValuePair<string, string>> implement = [.. parts.Where(part =>
            part.Key.Contains("go2cs.ImplementGenerator", StringComparison.Ordinal) &&
            System.IO.Path.GetFileName(part.Key).Contains($".{structName}-global__", StringComparison.Ordinal))];

        KeyValuePair<string, string> value = implement.SingleOrDefault(part =>
            System.IO.Path.GetFileName(part.Key).EndsWith($".{interfaceName}.g.cs", StringComparison.Ordinal));

        Assert.IsNotNull(value.Value, $"no value part for {structName} as {interfaceName}; generated: " + string.Join(", ", parts.Keys.Select(System.IO.Path.GetFileName)));

        HashSet<string> implementPaths = [.. implement.Select(part => part.Key)];

        string[] errors = [.. output.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error && implementPaths.Contains(diagnostic.Location.SourceTree?.FilePath ?? ""))
            .Select(diagnostic => diagnostic.ToString())];

        return (value.Value, errors);
    }

    [TestMethod]
    public void AMixedKindStructRoutesThroughItsPointerEmbedOnlyWhatThatEmbedProvides()
    {
        (string value, string[] errors) = ValuePart("redisClient", "pingProcessor");

        StringAssert.Contains(value, "pingProcessor.Ping() => this.Ping();", "Ping is promoted from the func-type embed, not through the hop:\n" + value);
        Assert.IsFalse(value.Contains("this.baseClient.Value.Ping()") || value.Contains("this.baseClient.Ping()"), "baseClient has no Ping (CS1929):\n" + value);
        StringAssert.Contains(value, "pingProcessor.Process(global::go.@string cmd) => this.baseClient.Process(cmd);",
            "Process still goes through the pointer embed that provides it:\n" + value);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }

    [TestMethod]
    public void ASolePointerEmbedKeepsTheUnconditionalHop()
    {
        (string value, string[] errors) = ValuePart("soloClient", "processor");

        StringAssert.Contains(value, "processor.Process(global::go.@string cmd) => this.baseClient.Process(cmd);",
            "with no other depth-1 embed every method goes through the hop:\n" + value);
        Assert.AreEqual(0, errors.Length, "the generated parts compile:\n" + string.Join("\n", errors));
    }
}
