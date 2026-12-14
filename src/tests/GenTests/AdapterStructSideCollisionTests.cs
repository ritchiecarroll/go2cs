// AdapterStructSideCollisionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Two foreign packages that share a package NAME compose one adapter class name, because a foreign side is
/// qualified by its package name alone: on the STRUCT side when two same-named types adapt to one interface
/// (<c>util_KindᴠShower</c>, <c>util_ClockжNamer</c>), and on BOTH sides when each package converts to its own
/// interface — github.com/google/s2a-go's v1 and v2 common_go_proto, reached from google.golang.org/grpc (CS0102).
/// A group whose foreign members share a package name now takes the shortest namespace suffix that separates
/// them (<c>proto_pb_</c> against <c>v2_pb_</c>), for the pointer and the value form alike, and a group the
/// package name already separates keeps its name. The converter's adapterStructSideCollisions.go resolves the
/// cast sites to the same names; the AdapterStructSideCollision and AdapterStructSideCollisionSingle rows
/// compile and run both halves together.
/// </summary>
[TestClass]
public class AdapterStructSideCollisionTests
{
    private const string ProductionSource =
        """
        namespace go
        {
            public class ж<T>
            {
                public static readonly ж<T> NilBox = new(default!);
                public ж(T value) { Value = value; }
                public T Value;
            }

            public interface IжAdapter { object? Box { get; } }

            public interface IValueAdapter { object? Value { get; } }

            public static class AdapterRegistry
            {
                public static void Register(System.Type boxType, System.Type interfaceType, System.Func<object, object> factory) { }
            }

            public sealed class GoDeferredRegistrations
            {
                public static readonly GoDeferredRegistrations Adapters = new();
                public void Defer(System.Action register) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public class GoImplementAttribute<TStruct, TInterface> : System.Attribute
            {
                public bool Promoted { get; set; }
                public bool Pointer { get; set; }
                public bool ConstraintProxy { get; set; }
            }
        }

        namespace go.proto
        {
            public static partial class pb_package
            {
                public partial struct Uid { }
                public static string Name(this ж<Uid> Ꮡu) => "v1";
                public partial interface Namer { string Name(); }
                public partial struct Kind { }
                public static string Show(this Kind k) => "v1";
            }
        }

        namespace go.proto.v2
        {
            public static partial class pb_package
            {
                public partial struct Uid { }
                public static string Name(this ж<Uid> Ꮡu) => "v2";
                public partial interface Namer { string Name(); }
                public partial struct Kind { }
                public static string Show(this Kind k) => "v2";
            }
        }

        namespace go.api
        {
            public static partial class show_package
            {
                public partial interface Shower { string Show(); }
            }
        }

        namespace go.api.v2
        {
            public static partial class show_package
            {
                public partial interface Shower { string Show(); }
            }
        }

        namespace go.a
        {
            public static partial class util_package
            {
                public partial struct Kind { }
                public static string Show(this Kind k) => "a";
                public partial struct Clock { }
                public static string Name(this ж<Clock> Ꮡc) => "a";
            }
        }

        namespace go.b
        {
            public static partial class util_package
            {
                public partial struct Kind { }
                public static string Show(this Kind k) => "b";
                public partial struct Clock { }
                public static string Name(this ж<Clock> Ꮡc) => "b";
            }
        }
        """;

    private const string LocalInterfacesSource =
        """
        namespace go
        {
            public static partial class main_package
            {
                internal partial interface Shower { string Show(); }
                internal partial interface Namer { string Name(); }
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
        yield return MetadataReference.CreateFromFile(typeof(System.ComponentModel.EditorBrowsableAttribute).Assembly.Location);
    }

    private static (List<string> AdapterClasses, List<Diagnostic> Errors) Generate(params string[] records)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create(
            "struct-side-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)],
            CoreReferences(),
            libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        string consumingSource = $"using go;\n\n{string.Join("\n", records)}\n\nnamespace go;\n\npublic static partial class main_package {{ }}\n";

        CSharpCompilation consuming = CSharpCompilation.Create(
            "struct-side-consumer",
            [CSharpSyntaxTree.ParseText(consumingSource, parseOptions), CSharpSyntaxTree.ParseText(LocalInterfacesSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        List<string> adapterClasses = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .SelectMany(source => source.SourceText.ToString().Split('\n'))
            .Where(line => line.Contains(" sealed class ") && (line.Contains("ᴠ") || line.Contains("ж")))
            .Select(line => line.Trim().Split(' ').SkipWhile(token => token != "class").Skip(1).First().TrimEnd(':'))
            .OrderBy(name => name, System.StringComparer.Ordinal)
            .ToList();

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();

        return (adapterClasses, errors);
    }

    private static string Describe(List<Diagnostic> errors) => string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}"));

    [TestMethod]
    public void BothSidesOfASharedPackageNameTakeTheShortestSeparatingSuffix()
    {
        (List<string> classes, List<Diagnostic> errors) = Generate(
            "[assembly: GoImplement<global::go.proto.pb_package.Uid, global::go.proto.pb_package.Namer>(Pointer = true)]",
            "[assembly: GoImplement<global::go.proto.v2.pb_package.Uid, global::go.proto.v2.pb_package.Namer>(Pointer = true)]",
            "[assembly: GoImplement<global::go.proto.pb_package.Kind, global::go.api.show_package.Shower>]",
            "[assembly: GoImplement<global::go.proto.v2.pb_package.Kind, global::go.api.v2.show_package.Shower>]");

        CollectionAssert.AreEqual(
            new[] { "proto_pb_Kindᴠapi_show_Shower", "proto_pb_Uidжproto_pb_Namer", "v2_pb_Kindᴠv2_show_Shower", "v2_pb_Uidжv2_pb_Namer" },
            classes,
            $"generated: {string.Join(", ", classes)}");

        Assert.AreEqual(0, errors.Count, $"the adapters must compile: {Describe(errors)}");
    }

    [TestMethod]
    public void TheStructSideAloneTakesTheSuffixAndTheInterfaceStaysBare()
    {
        (List<string> classes, List<Diagnostic> errors) = Generate(
            "[assembly: GoImplement<global::go.a.util_package.Kind, global::go.main_package.Shower>]",
            "[assembly: GoImplement<global::go.b.util_package.Kind, global::go.main_package.Shower>]",
            "[assembly: GoImplement<global::go.a.util_package.Clock, global::go.main_package.Namer>(Pointer = true)]",
            "[assembly: GoImplement<global::go.b.util_package.Clock, global::go.main_package.Namer>(Pointer = true)]");

        CollectionAssert.AreEqual(
            new[] { "a_util_ClockжNamer", "a_util_KindᴠShower", "b_util_ClockжNamer", "b_util_KindᴠShower" },
            classes,
            $"generated: {string.Join(", ", classes)}");

        Assert.AreEqual(0, errors.Count, $"the adapters must compile: {Describe(errors)}");
    }

    [TestMethod]
    public void AGroupThePackageNameSeparatesKeepsItsName()
    {
        (List<string> classes, List<Diagnostic> errors) = Generate(
            "[assembly: GoImplement<global::go.proto.pb_package.Uid, global::go.proto.pb_package.Namer>(Pointer = true)]",
            "[assembly: GoImplement<global::go.a.util_package.Kind, global::go.main_package.Shower>]",
            "[assembly: GoImplement<global::go.proto.pb_package.Kind, global::go.main_package.Shower>]");

        CollectionAssert.AreEqual(
            new[] { "pb_KindᴠShower", "pb_UidжNamer", "util_KindᴠShower" },
            classes,
            $"generated: {string.Join(", ", classes)}");

        Assert.AreEqual(0, errors.Count, $"the adapters must compile: {Describe(errors)}");
    }
}
