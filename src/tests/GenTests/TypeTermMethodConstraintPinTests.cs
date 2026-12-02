// TypeTermMethodConstraintPinTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Immutable;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go2cs.Tests.ForeignConstraintProxyTests;

namespace go2cs.Tests;

/// <summary>
/// KNOWN-ISSUE PIN: a constraint mixing a NUMERIC type term with a method, Go's <c>interface{ ~int; Put(*string) }</c>,
/// does not build when a named type instantiates it. The pin holds the exact error set the converter's emitted shape
/// meets today, so a change to either wall turns it red.
/// </summary>
/// <remarks>
/// <para>
/// The converter emits the constraint in the CRTP form <c>scored&lt;ΔT&gt;</c>, deriving the operator interfaces its
/// term allows, and records the instantiating type as <c>GoImplement&lt;Score, scored&lt;Score&gt;&gt;</c>. Two walls:
/// </para>
/// <para>
/// CS8920 on the record: an interface with static abstract members cannot be a type argument, an attribute's
/// included, so no record can name the closed form and <c>Score</c> never implements it. This is the C# rule, and the
/// one a cure has to go around.
/// </para>
/// <para>
/// CS0535 on <c>жscored&lt;E&gt;</c>: ConstraintProxyGenerator publishes a generic constraint proxy for every
/// <c>where T : X&lt;T&gt;</c> clause, and a box-forwarding class cannot implement static abstract operators. No pointer
/// type is in such a type set, so nothing could instantiate the proxy either.
/// </para>
/// <para>
/// The constraints whose term is an array, a slice or a composite union build (behavioral row
/// <c>UnionMethodConstraint</c>); the method-only control here still publishes its proxy and compiles.
/// </para>
/// </remarks>
[TestClass]
public class TypeTermMethodConstraintPinTests
{
    private const string OpsSource =
        """
        using go;

        [assembly: GoImplement<go.example.ops_package.Score, go.example.ops_package.scored<go.example.ops_package.Score>>]

        namespace go.example;

        public static partial class ops_package
        {
            public partial interface scored<ΔT> : System.Numerics.IAdditionOperators<ΔT, ΔT, ΔT>
                where ΔT : scored<ΔT>
            {
                string Put();
            }

            public partial struct Score : System.Numerics.IAdditionOperators<Score, Score, Score>
            {
                public int Value;

                public static Score operator +(Score left, Score right) => new() { Value = left.Value + right.Value };

                // A named numeric's own equality, as the struct's generated declaration gives it.
                public static bool operator ==(Score left, Score right) => left.Value == right.Value;

                public static bool operator !=(Score left, Score right) => left.Value != right.Value;

                public override bool Equals(object? obj) => obj is Score other && other.Value == Value;

                public override int GetHashCode() => Value;
            }

            public static string Put(this Score s) => "score:" + s.Value;

            public static string Twice<T>(T v) where T : scored<T>, new() => v.Put() + (v + v).Put();

            public static string Run() => Twice(new Score { Value = 21 });
        }
        """;

    private const string NamedSource =
        """
        using go;

        namespace go.example;

        public static partial class named_package
        {
            public partial interface named<ΔT>
            {
                string Name();
            }

            public static string Describe<T>(T v) where T : named<T> => v.Name();
        }
        """;

    /// <summary>THE PIN: the operator-bearing shape fails with exactly CS8920 (the record) and CS0535 (the proxy).</summary>
    [TestMethod]
    public void AnOperatorBearingTypeTermConstraintMeetsBothWalls()
    {
        Built built = new([], []);

        Build(built, "shims", ShimSource);

        CSharpCompilation compilation = CSharpCompilation.Create(
            "ops",
            [CSharpSyntaxTree.ParseText(OpsSource, new CSharpParseOptions(LanguageVersion.Latest))],
            CoreReferences().Concat(built.Images.Values.Select(image => MetadataReference.CreateFromImage(image))),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, nullableContextOptions: NullableContextOptions.Enable));

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ConstraintProxyGenerator(), new ImplementGenerator());
        driver.RunGeneratorsAndUpdateCompilation(compilation, out Compilation updated, out ImmutableArray<Diagnostic> _);

        using MemoryStream image = new();
        EmitResult emitted = updated.Emit(image);

        string codes = string.Join(" ", emitted.Diagnostics
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => diagnostic.Id)
            .Distinct()
            .OrderBy(id => id, System.StringComparer.Ordinal));

        Assert.AreEqual("CS0535 CS8920", codes, "the known-issue walls moved: update docs/KnownIssues.md and this pin");
        Assert.IsTrue(emitted.Diagnostics.Any(diagnostic => diagnostic.Id == "CS0535" && diagnostic.GetMessage().Contains("жscored<E>")), "CS0535 is the generic proxy's");
    }

    /// <summary>The control: a method-only CRTP constraint still publishes its proxy, and its package compiles.</summary>
    [TestMethod]
    public void AMethodOnlyConstraintStillPublishesItsProxy()
    {
        Built built = new([], []);

        Build(built, "shims", ShimSource);
        Build(built, "named", NamedSource);

        StringAssert.Contains(Source(built, "named", "жnamed-generic-proxy"), "sealed class жnamed<E> : global::go.example.named_package.named<жnamed<E>>, IжAdapter");
    }
}
