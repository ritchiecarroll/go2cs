// SameNamePackageIdentityTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Two Go packages may share a NAME: k8s.io/api/rbac/v1 and k8s.io/apimachinery/pkg/apis/meta/v1 are both
/// <c>package v1</c>, and rbac's Role embeds meta's ObjectMeta. The TypeGenerator decides whether an embed is of the
/// struct's own package from the [GoPackage] identity, and that identity is the name AND the import path (the stamp, or
/// else the package class's namespace), never the name alone. Read by name alone, the embed looked same-package, its
/// promoted methods went to the same-package forwarder class without the embed's namespace using, and every forwarder
/// was CS1929 (1925 of them in the client-go closure).
/// </summary>
/// <remarks>
/// The `-tests` reference model is the other side of the line: a white-box test class lives in another assembly but
/// in the SAME namespace under the SAME [GoPackage] name (net_package and net_internal_test_package), and Go calls
/// that one package, so its embeds stay same-package.
/// </remarks>
[TestClass]
public class SameNamePackageIdentityTests
{
    private const string GolibSource =
        """
        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            public class GoPackageAttribute : System.Attribute
            {
                public GoPackageAttribute(string name) { }
                public string? ImportPath { get; set; }
            }

            public class GoRecvAttribute : System.Attribute { }
        }
        """;

    // Package meta/v1: `package v1`, the embedded type and one exported method.
    private const string MetaPackage =
        """
        namespace go.meta
        {
            [go.GoPackage("v1")]
            public static partial class v1_package
            {
                public partial struct ObjectMeta { public int N; }

                public static string GetName(this ObjectMeta m) => "";
            }
        }
        """;

    // Package rbac/v1: ALSO `package v1`, another Go package, embedding meta's ObjectMeta.
    private const string RbacConsumer =
        """
        using go;

        namespace go.rbac
        {
            [GoPackage("v1")]
            public static partial class v1_package
            {
                [GoType] partial struct Role
                {
                    public partial ref go.meta.v1_package.ObjectMeta ObjectMeta { get; }
                }
            }
        }
        """;

    // meta/v1's white-box test class: another assembly, the same namespace and [GoPackage] name, so the same Go package.
    private const string InternalTestConsumer =
        """
        using go;

        namespace go.meta
        {
            [GoPackage("v1")]
            public static partial class v1_internal_test_package
            {
                [GoType] partial struct testRole
                {
                    public partial ref go.meta.v1_package.ObjectMeta ObjectMeta { get; }
                }
            }
        }
        """;

    private static string Generate(string consumerSource, string structName)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        List<MetadataReference> references =
        [
            MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
            MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"))
        ];

        foreach ((string name, string source) in new[] { ("sn-golib", GolibSource), ("sn-meta", MetaPackage) })
        {
            CSharpCompilation upstream = CSharpCompilation.Create(name, [CSharpSyntaxTree.ParseText(source, parseOptions)], references, libraryOptions);

            using MemoryStream image = new();
            EmitResult emitted = upstream.Emit(image);
            Assert.IsTrue(emitted.Success, $"{name} must emit clean: {string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error))}");

            references.Add(MetadataReference.CreateFromImage(image.ToArray()));
        }

        CSharpCompilation consumer = CSharpCompilation.Create("sn-consumer", [CSharpSyntaxTree.ParseText(consumerSource, parseOptions)], references, libraryOptions);
        GeneratorDriverRunResult result = CSharpGeneratorDriver.Create(new TypeGenerator()).RunGenerators(consumer).GetRunResult();

        foreach (GeneratorRunResult each in result.Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Assert.AreEqual(0, result.Diagnostics.Length, $"the generator must report no diagnostics: {string.Join("; ", result.Diagnostics)}");

        Dictionary<string, string> sources = result.Results.SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        string? key = sources.Keys.FirstOrDefault(hint => hint.EndsWith($"_package.{structName}.g.cs"));
        Assert.IsNotNull(key, $"the TypeGenerator must generate for {structName}; got: {string.Join(", ", sources.Keys)}");

        return sources[key!];
    }

    [TestMethod]
    public void ASameNamedPackageElsewhereIsAnotherPackage()
    {
        string generated = Generate(RbacConsumer, "Role");
        int at = generated.IndexOf("public static class v1ᴛRoleᴛxpkg", System.StringComparison.Ordinal);

        Assert.IsTrue(at >= 0, "meta/v1's ObjectMeta is another Go package's embed, so Role's promotions go to its sibling class:\n" + generated);
        StringAssert.Contains(generated[at..], "public static string GetName(this global::go.rbac.v1_package.Role target) => target.ObjectMeta.GetName();");

        // The forwarder calls GetName in extension form, which C# finds only through meta's namespace.
        StringAssert.Contains(generated, "using global::go.meta;");
        Assert.IsFalse(generated.Contains("v1ᴛRoleᴛpkg"), "no same-package forwarder class: nothing of Role's own package is promoted");
    }

    [TestMethod]
    public void TheWhiteBoxTestClassStaysTheSamePackage()
    {
        string generated = Generate(InternalTestConsumer, "testRole");

        Assert.IsFalse(generated.Contains("ᴛxpkg"), "a same-namespace, same-name class is the same Go package (the -tests model):\n" + generated);
        StringAssert.Contains(generated, "GetName(this global::go.meta.v1_internal_test_package.testRole target) => target.ObjectMeta.GetName();");
    }
}
