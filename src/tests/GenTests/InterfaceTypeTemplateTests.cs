// InterfaceTypeTemplateTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using go2cs.Templates.InterfaceType;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go2cs.Symbols;

namespace go2cs.Tests;

/// <summary>
/// Pins the identifiers a runtime duck-typing SHELL emits. Every shape here is reachable only
/// through a keyword-named Go interface or member, or through a Go parameter that collides with the
/// shell's own receiver name — cases the behavioral corpus covers for METHODS but cannot cover for
/// the interface NAME, because the converter always suffixes a lifted anonymous interface with
/// <c>_type</c>, so a Δ shell over a verbatim interface name (database/sql's <c>decimal</c>) is only
/// reachable through a named interface.
/// </summary>
/// <remarks>
/// These tests originally pinned the <c>ᴛAs</c> renderer that anonymous interfaces used to carry.
/// That renderer was retired when dyn interfaces moved onto the shells
/// (docs/phase4/DESIGN-named-interface-wrappers.md, stage 3) — every property below is a property of
/// the surviving one, retargeted rather than dropped, because each was a real emitted-identifier bug.
/// </remarks>
[TestClass]
public class InterfaceTypeTemplateTests
{
    private static MethodInfo Method(string name, string returnType, params (string type, string name)[] parameters) =>
        new()
        {
            Name = name,
            ReturnType = returnType,
            Parameters = parameters,
            GenericTypes = "",
            TypeConstraints = new Dictionary<string, string[]>()
        };

    private static string GenerateShells(string interfaceName, params MethodInfo[] methods) =>
        new InterfaceTypeTemplate
        {
            PackageNamespace = "go",
            PackageName = "probe",
            Scope = "internal",
            InterfaceName = interfaceName,
            OperatorConstraints = [],
            Methods = methods,
            EmitShells = true,
            UsingStatements = []
        }
        .Generate();

    // The generated shells reference types this test assembly does not have (ж<>,
    // IInterfaceAdapter, GoShellBinding), so only SYNTAX is asserted — which is exactly what a
    // mid-token '@' breaks.
    private static void AssertParses(string source)
    {
        Diagnostic[] errors = CSharpSyntaxTree.ParseText(source)
            .GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .ToArray();

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors.Select(error => error.ToString())));
    }

    [TestMethod]
    public void KeywordNamedInterfaceComposesABareShadowMarkerShellName()
    {
        // database/sql's `decimal`: the converter declares the interface escaped.
        string generated = GenerateShells("@decimal", Method("Scan", "void"));

        AssertParses(generated);

        // The interface DECLARATION keeps the escape; both composed shell names drop it.
        StringAssert.Contains(generated, "partial interface @decimal");
        StringAssert.Contains(generated, $"class {ShadowVarMarker}decimal<{ShadowVarMarker}TTarget>");
        StringAssert.Contains(generated, $"class {ShadowVarMarker}decimal{TempVarMarker}Obj");
        Assert.IsFalse(generated.Contains($"{ShadowVarMarker}@decimal"), $"composed the invalid '{ShadowVarMarker}@decimal'");
    }

    [TestMethod]
    public void KeywordNamedMethodComposesBareDelegateAndFieldNames()
    {
        // testing.TB's sealing method, declared DIRECTLY on the interface: syntax-sourced names
        // arrive already escaped.
        string generated = GenerateShells("probe_type", Method("@private", "void"), Method("Label", "global::go.@string"));

        AssertParses(generated);

        // The forwarder DECLARATION keeps the escape.
        StringAssert.Contains(generated, "public void @private()");

        // The binder matches reflection's Name, which is the BARE form — and it is a string
        // literal, not nameof(), because Roslyn hands back the unescaped name for an inherited
        // member and the two must agree.
        StringAssert.Contains(generated, $"ResolveReceiverMethods(typeof({ShadowVarMarker}TTarget), \"private\"");

        // Every COMPOSED name drops the escape — `s_@privateByPtr` is not one token.
        foreach (string composed in new[] { "privateByPtr", "privateByVal", "s_privateByPtr", "s_privateByVal" })
            StringAssert.Contains(generated, composed);

        Assert.IsFalse(generated.Contains("s_@private"), "composed the invalid 's_@privateByPtr'");
    }

    [TestMethod]
    public void ForwardingLocalNeverShadowsAMethodParameter()
    {
        // net/http.Pusher's real shape: a parameter literally named `target`, the same name the
        // shell gives its own receiver (CS0136) — and a by-value call would then hand the RECEIVER
        // to the parameter's slot (CS1503). Neither is a syntax error, so this is asserted on the
        // emitted text.
        string generated = GenerateShells("probe_type",
            Method("Push", "global::go.error", ("global::go.@string", "target"), ("nint", "weight")));

        AssertParses(generated);

        string receiver = $"target{CapturedVarMarker}";

        // The shell's receiver name is marker-suffixed everywhere it is DECLARED, so it cannot
        // collide with any converted Go parameter.
        StringAssert.Contains(generated, $"ByPtr(ж<{ShadowVarMarker}TTarget> {receiver}, global::go.@string target, nint weight)");
        StringAssert.Contains(generated, $"ByVal({ShadowVarMarker}TTarget {receiver}, global::go.@string target, nint weight)");
        StringAssert.Contains(generated, $"public {ShadowVarMarker}probe_type({ShadowVarMarker}TTarget {receiver})");

        // Receiver first, then the method's OWN parameters — never the receiver twice.
        StringAssert.Contains(generated, $"s_PushByPtr(m_target{TempVarMarker}_ptr!, target, weight)");
        StringAssert.Contains(generated, $": m_target{TempVarMarker}, target, weight)");
        Assert.IsFalse(generated.Contains("s_PushByVal!(target, target"), "forwarded the receiver in the parameter's slot");
    }

    [TestMethod]
    public void VoidForwarderDispatchesExactlyOneArm()
    {
        // A void forwarder has no `return` to leave the method on, so the two dispatch arms must be
        // if/else — otherwise the by-pointer arm ran and fell through into the by-value arm,
        // dereferencing a null delegate.
        string generated = GenerateShells("probe_type", Method("Reset", "void"));

        AssertParses(generated);
        StringAssert.Contains(generated, "s_ResetByPtr(");
        StringAssert.Contains(generated, "s_ResetByVal!(");

        // One `else` per forwarder, between the two arms.
        int byPtrIndex = generated.IndexOf("s_ResetByPtr(m_target", System.StringComparison.Ordinal);
        int elseIndex = generated.IndexOf("else", byPtrIndex, System.StringComparison.Ordinal);

        Assert.IsTrue(byPtrIndex > 0 && elseIndex > byPtrIndex && elseIndex < generated.IndexOf("s_ResetByVal!(", System.StringComparison.Ordinal),
            "the by-value arm is not guarded by an else");
    }

    [TestMethod]
    public void TheByValueArmReadsAPointerThroughGoReflectsNilRule()
    {
        // A value method reached through a nil *T is Go's panicwrap (declared) or the nil-pointer fault (promoted),
        // never the box's plain Value fault: the arm reads the pointee through GoReflect.ValueMethodPointee with the
        // by-value method the static binder bound. Failing-first record (2026-12-16): it read m_target_ptr!.Value.
        string generated = GenerateShells("probe_type", Method("Reset", "void"));

        AssertParses(generated);
        StringAssert.Contains(generated, $"global::go.GoReflect.ValueMethodPointee(m_target{TempVarMarker}_ptr, s_ResetByValMethod!)");
        StringAssert.Contains(generated, $"s_ResetByValMethod = byVal{TempVarMarker};");
        Assert.IsFalse(generated.Contains($"m_target{TempVarMarker}_ptr!.Value"), "the by-value arm still reads the box's Value getter");
    }

    [TestMethod]
    public void BothShellsPrintTheDynamicValuesGoText()
    {
        // A shell stands in for a Go dynamic value, so its ToString is that value's: the value or its ж box,
        // each of which answers its Go Error()/String() text through golib's GoMethodText.
        string generated = GenerateShells("probe_type", Method("Reset", "void"));

        AssertParses(generated);
        Assert.AreEqual(2, generated.Split("public override string ToString()").Length - 1, "one ToString per shell (delegate and object)");
        StringAssert.Contains(generated, "_ptr?.ToString() : m_target");
        StringAssert.Contains(generated, "?.ToString() ?? \"<nil>\";");
    }

    [TestMethod]
    public void AnInterfaceWithNoShellsEmitsOnlyTheDeclaration()
    {
        // EmitShells is off for a constraint, empty or ref-parameter-carrying interface.
        // Nothing but the partial declaration may be emitted then — no stamp naming shells that do
        // not exist, and (since stage 3) no ᴛAs machinery either.
        string generated = new InterfaceTypeTemplate
        {
            PackageNamespace = "go",
            PackageName = "probe",
            Scope = "internal",
            InterfaceName = "probe_type",
            OperatorConstraints = [],
            Methods = [Method("Scan", "void")],
            EmitShells = false,
            UsingStatements = []
        }
        .Generate();

        AssertParses(generated);
        StringAssert.Contains(generated, "partial interface probe_type");
        Assert.IsFalse(generated.Contains("GoInterfaceShell"), "stamped a shell attribute with no shells emitted");
        Assert.IsFalse(generated.Contains($"{TempVarMarker}As"), "emitted the retired ᴛAs machinery");
        Assert.IsFalse(generated.Contains($"class {ShadowVarMarker}probe_type"), "emitted a shell class");
    }

    // A GENERIC interface takes both shells, each generic over the interface's own type parameters (the delegate
    // shell's target last) and repeating its where clauses; the stamp names the open definitions, which golib's
    // binder closes over the asserted instantiation's arguments (behavioral GenericIfaceAssert).
    [TestMethod]
    public void AGenericInterfaceShellsOverItsOwnTypeParameters()
    {
        string generated = new InterfaceTypeTemplate
        {
            PackageNamespace = "go",
            PackageName = "probe",
            Scope = "public",
            InterfaceName = "Source<T, U>",
            OperatorConstraints = [],
            Methods = [Method("Next", "T"), Method("Name", "string")],
            EmitShells = true,
            ShellTypeParameters = ["T", "U"],
            ShellConstraintClauses = "where U : struct",
            UsingStatements = []
        }
        .Generate();

        string generic = $"{ShadowVarMarker}Source";
        string objectShell = $"{ShadowVarMarker}Source{TempVarMarker}Obj";

        AssertParses(generated);
        StringAssert.Contains(generated, $"GoInterfaceShell(typeof({generic}<,,>), typeof({objectShell}<,>), \"Next\", \"Name\")");
        StringAssert.Contains(generated, $"sealed class {generic}<T, U, {ShadowVarMarker}TTarget> : Source<T, U>, IInterfaceAdapter where U : struct");
        StringAssert.Contains(generated, $"sealed class {objectShell}<T, U> : Source<T, U>, IInterfaceAdapter where U : struct");
        StringAssert.Contains(generated, "public T Next()");

        // The builder golib reads in place of MakeGenericType (Native AOT): a public static field of the interface
        // itself, closed over the interface's own type parameters, so an assertion's `_<T>` keeps it for that T.
        StringAssert.Contains(generated, $"public static readonly global::System.Func<object, global::go.GoShellBinding, object> {objectShell}{TempVarMarker}New = static (");
        StringAssert.Contains(generated, $") => new {objectShell}<T, U>(");
    }

    [TestMethod]
    public void ANonGenericInterfaceCarriesNoObjectShellBuilder()
    {
        string generated = new InterfaceTypeTemplate
        {
            PackageNamespace = "go",
            PackageName = "probe",
            Scope = "public",
            InterfaceName = "Source",
            OperatorConstraints = [],
            Methods = [Method("Next", "int"), Method("Name", "string")],
            EmitShells = true,
            UsingStatements = []
        }
        .Generate();

        AssertParses(generated);
        StringAssert.Contains(generated, "GoInterfaceShell(");
        Assert.IsFalse(generated.Contains($"{TempVarMarker}New = "), "a non-generic interface's object shell needs no builder: the binder names the plain class");
    }

    private static string GenerateOverload(string interfaceName, string? scope = "public", bool emitShells = false, bool emitOverload = true) =>
        new InterfaceTypeTemplate
        {
            PackageNamespace = "go",
            PackageName = "probe",
            Scope = scope,
            InterfaceName = interfaceName,
            OperatorConstraints = [],
            Methods = [Method("Scan", "void")],
            EmitShells = emitShells,
            EmitAssertOverload = emitOverload,
            UsingStatements = []
        }
        .Generate();

    // Go prints the static interface an assertion started from. golib's `_<T>(this object)` cannot see it, so
    // an exported interface carries an extension overload that names it, binding ahead of the object form by
    // identity conversion. It sits in a top-level `<pkg>_package_asserts` class: an overload that was a member
    // of the package class would turn every `_ = x` and `out _` written inside that class into a method group.
    [TestMethod]
    public void AnInterfaceCarriesAStaticSourceAssertOverloadInATopLevelClass()
    {
        string generated = GenerateOverload("Reader");

        AssertParses(generated);
        StringAssert.Contains(generated, "public static partial class probe_package_asserts");
        StringAssert.Contains(generated, $"public static {ShadowVarMarker}T _<");
        StringAssert.Contains(generated, $">(this probe_package.Reader source) =>");
        StringAssert.Contains(generated, $"source._<probe_package.Reader, {ShadowVarMarker}T>();");

        // The class closes the package class first: it is a sibling of it, not nested in it.
        int packageClassEnd = generated.IndexOf("\n}\r\n", System.StringComparison.Ordinal);
        int assertsClass = generated.IndexOf("class probe_package_asserts", System.StringComparison.Ordinal);

        Assert.IsTrue(packageClassEnd >= 0 && packageClassEnd < assertsClass, "the asserts class is nested in the package class");
    }

    // The type parameter is marker-named so an interface that is itself called T cannot be shadowed by it.
    [TestMethod]
    public void TheOverloadTypeParameterCannotShadowAnInterfaceNamedT()
    {
        string generated = GenerateOverload("T");

        AssertParses(generated);
        StringAssert.Contains(generated, ">(this probe_package.T source) =>");
        StringAssert.Contains(generated, $"source._<probe_package.T, {ShadowVarMarker}T>();");
    }

    // database/sql's `decimal`: the declaration keeps its escape, and so does every use of the name.
    [TestMethod]
    public void AKeywordNamedInterfaceKeepsItsEscapeInTheOverload()
    {
        string generated = GenerateOverload("@decimal");

        AssertParses(generated);
        StringAssert.Contains(generated, ">(this probe_package.@decimal source) =>");
        StringAssert.Contains(generated, $"source._<probe_package.@decimal, {ShadowVarMarker}T>();");
    }

    // An unexported Go interface is a PRIVATE nested type of the package class, which a sibling class cannot name
    // in a signature, so it gets no overload (the converter spells its source explicitly). An internal one, such
    // as a lifted anonymous interface, can be named, and the overload is no wider than it (CS0051).
    [TestMethod]
    public void OnlyANamableInterfaceGetsAnOverload()
    {
        Assert.IsTrue(GenerateOverload("message", "internal").Contains($"internal static {ShadowVarMarker}T _<"));
        Assert.IsFalse(GenerateOverload("message", "private").Contains("_asserts"));
        Assert.IsFalse(GenerateOverload("message", null).Contains("_asserts"));
        Assert.IsFalse(GenerateOverload("message", "").Contains("_asserts"));
        AssertParses(GenerateOverload("message", "internal"));
    }

    // A generic or constraint interface sets no flag, and its declaration is all that is emitted.
    [TestMethod]
    public void AnInterfaceWithoutTheFlagEmitsNoOverload()
    {
        Assert.IsFalse(GenerateShells("probe_type", Method("Scan", "void")).Contains(" _<"));
        Assert.IsFalse(GenerateOverload("Reader", emitOverload: false).Contains("_asserts"));
    }

    [TestMethod]
    public void TheOverloadFollowsTheShellsWithoutBreakingThem()
    {
        string generated = GenerateOverload("Reader", emitShells: true);

        AssertParses(generated);
        StringAssert.Contains(generated, "GoInterfaceShell");
        Assert.IsTrue(generated.IndexOf("class ", System.StringComparison.Ordinal) < generated.IndexOf($"_<", System.StringComparison.Ordinal),
            "the overload is emitted before the shells");
    }

    private static IEnumerable<MetadataReference> PlatformReferences() =>
        ((string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!)
            .Split(System.IO.Path.PathSeparator)
            .Select(path => (MetadataReference)MetadataReference.CreateFromFile(path));

    // The package class's own code writes `_ = x;` and `out _` (the converter emits both everywhere). The overload
    // must not put a `_` member in that class, or those become method groups (CS1656, CS1657). Compiled for real,
    // against the real golib `_<T>`, and with a second interface so the partial asserts class is declared twice, so a regression to a member of the package class fails here.
    [TestMethod]
    public void TheOverloadLeavesDiscardsInThePackageClassBound()
    {
        const string golibStub = """
            namespace go.golib { }
            namespace go
            {
                public static partial class probe_package
                {
                    public static void Discards(Reader reader)
                    {
                        _ = reader;
                        _ = int.TryParse("1", out _);
                    }

                    public static string Call(Reader reader) => reader._<string>();
                }
            }
            """;

        CSharpCompilation compilation = CSharpCompilation.Create(
            "DiscardProbe",
            [CSharpSyntaxTree.ParseText(GenerateOverload("Reader")), CSharpSyntaxTree.ParseText(golibStub), CSharpSyntaxTree.ParseText(GenerateOverload("Writer"))],
            PlatformReferences(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        string[] errors = compilation.GetDiagnostics()
            .Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => diagnostic.ToString())
            .ToArray();

        Assert.AreEqual(0, errors.Length, string.Join("\r\n", errors));

        // And the call binds the overload, not golib's object form.
        SyntaxTree tree = compilation.SyntaxTrees[1];
        SemanticModel model = compilation.GetSemanticModel(tree);
        InvocationExpressionSyntax call = tree.GetRoot().DescendantNodes().OfType<InvocationExpressionSyntax>()
            .Single(invocation => invocation.ToString() == "reader._<string>()");

        IMethodSymbol bound = (IMethodSymbol)model.GetSymbolInfo(call).Symbol!;

        Assert.AreEqual("probe_package_asserts", bound.ContainingType.Name);
    }
}
