// WhiteboxFriendBoxForwardTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A white-box test package can assert <c>var _ I = &amp;t{}</c> for a PRODUCTION type whose pointer
/// methods the production half never converts to that interface itself (go-sql-driver/mysql's
/// driver_test.go: <c>_ driver.Pinger = &amp;mysqlConn{}</c> — database/sql only type-asserts). The
/// pointer adapter is then generated into the TEST assembly, over a struct it knows only from
/// METADATA, and must forward each member to the production assembly's direct-ж extension
/// (<c>internal static error Ping(this ж&lt;mysqlConn&gt; Ꮡmc, …)</c>: every method of an unexported Go
/// type is C# internal). The test assembly can call it, because production grants it
/// InternalsVisibleTo.
/// </summary>
/// <remarks>
/// The foreign-struct scan admitted only a PUBLIC box extension — the rule that keeps a consumer
/// WITHOUT a grant off an internal twin it cannot see (elf over zstd's reader) — so the friend's
/// members fell to the <c>m_box.Value</c> default and the adapter was CS1929 at every member (six in
/// mysql's tests). A ref-form pointer method (<c>this ref T</c>) was never affected: it binds
/// through the ref-returning <c>Value</c>. The pair below runs the REAL generator, against the real
/// golib, over both sides of the rule: a friend binds the box and compiles, and a non-friend keeps
/// the old form.
/// </remarks>
[TestClass]
public class WhiteboxFriendBoxForwardTests
{
    // An unexported Go type and its direct-ж pointer method (the escaping-receiver form): both
    // internal. Production never converts *mysqlConn to Pinger.
    private const string ProductionSource =
        """
        using System.Runtime.CompilerServices;

        [assembly: InternalsVisibleTo("friend-test")]

        namespace go
        {
            public static partial class driver_package
            {
                public partial interface Pinger
                {
                    go.error Ping();
                }
            }

            public static partial class mysql_package
            {
                internal partial struct mysqlConn
                {
                    public int Dummy;
                }

                internal static go.error Ping(this ж<mysqlConn> Ꮡmc) => default!;
            }
        }
        """;

    // The no-friend control: an EXPORTED struct whose box extension is internal, read by an
    // assembly with no grant -- the elf-over-zstd shape. It must keep the m_box.Value form.
    private const string ForeignSource =
        """
        namespace go
        {
            public static partial class driver_package
            {
                public partial interface Pinger
                {
                    go.error Ping();
                }
            }

            public static partial class zstd_package
            {
                public partial struct Reader
                {
                    public int Dummy;
                }

                internal static go.error Ping(this ж<Reader> Ꮡr) => default!;
            }
        }
        """;

    private static IEnumerable<MetadataReference> GolibReferences()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static (string Adapter, Diagnostic[] Errors) Run(string productionName, string productionSource, string testName, string record, string hintPart)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Preview);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true);

        CSharpCompilation production = CSharpCompilation.Create(
            productionName,
            [CSharpSyntaxTree.ParseText(productionSource, parseOptions)],
            GolibReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production must emit clean: {string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error))}");

        string testSource =
            $$"""
            using go;

            {{record}}

            namespace go;

            public static partial class consumer_package
            {
            }
            """;

        CSharpCompilation test = CSharpCompilation.Create(
            testName,
            [CSharpSyntaxTree.ParseText(testSource, parseOptions)],
            GolibReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator()).WithUpdatedParseOptions(parseOptions);
        driver = driver.RunGeneratorsAndUpdateCompilation(test, out Compilation updated, out _);

        GeneratedSourceResult adapterSource = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .FirstOrDefault(source => source.HintName.Contains(hintPart) && source.HintName.Contains("Pinger"));

        Assert.IsNotNull(adapterSource.SourceText, $"the pointer adapter for ({hintPart}, Pinger) must be generated");

        Diagnostic[] errors = updated.GetDiagnostics().Where(d => d.Severity == DiagnosticSeverity.Error).ToArray();

        return (adapterSource.SourceText.ToString(), errors);
    }

    [TestMethod]
    public void AFriendForwardsToTheInternalBoxExtension()
    {
        (string adapter, Diagnostic[] errors) = Run(
            "friend-production", ProductionSource, "friend-test",
            "[assembly: GoImplement<global::go.mysql_package.mysqlConn, global::go.driver_package.Pinger>(Pointer = true)]",
            "mysqlConn");

        StringAssert.Contains(adapter, "=> m_box.Ping();");
        Assert.AreEqual(0, errors.Length, $"the friend's adapter must compile:\n{string.Join("\n", errors)}\n{adapter}");
    }

    [TestMethod]
    public void ANonFriendKeepsTheValueForm()
    {
        (string adapter, _) = Run(
            "foreign-production", ForeignSource, "nonfriend-consumer",
            "[assembly: GoImplement<global::go.zstd_package.Reader, global::go.driver_package.Pinger>(Pointer = true)]",
            "Reader");

        // No grant: the internal extension is invisible here, so the scan must not admit it -- the
        // forward stays on the value (a loud CS1929 if nothing else binds, never a call to a member
        // this assembly cannot see).
        StringAssert.Contains(adapter, "=> m_box.Value.Ping();");
    }
}
