// ForeignPointerAdapterValueMethodNilTests.cs - Gbtc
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
/// ImplementGenerator's POINTER adapter for a struct of ANOTHER assembly (time.Time through fmt.Stringer, a sibling
/// package's T or FG[int]) is bound from metadata. A value method the struct DECLARES forwards a box golib's
/// <c>GoReflect.ValueMethodRecv</c> has checked, so a nil <c>*T</c> raises Go's <c>(*T).M</c> wrapper text, "value
/// method pkg.T.M called using nil *T pointer", where the box twin's own dereference would fault (reviewer MUST-FIX
/// 1, 2026-12-16). A pointer-receiver method still binds the box itself.
/// </summary>
[TestClass]
public class ForeignPointerAdapterValueMethodNilTests
{
    // The referenced assembly: the golib surface the adapter binds, a struct in another namespace segment (so the
    // adapter forwards through the package-class static), a generic one, and one in `go` itself (instance form). Each
    // value method has the box twin the converted standard library carries.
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

            public static class GoReflect
            {
                public static ж<T> ValueMethodRecv<T>(ж<T>? recv, string method) => recv!;
            }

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

            public static partial class lib2_package
            {
                public partial struct U
                {
                }

                public static string Show(this U u) => "U";

                public static string Show(this ж<U> Ꮡu) => Ꮡu.Value.Show();

                public static string Grow(this ж<U> Ꮡu) => "grow";

                public static string @event(this U u) => "event";

                public static string @event(this ж<U> Ꮡu) => Ꮡu.Value.@event();
            }
        }

        namespace go.@internal
        {
            public static partial class pkg_package
            {
                public partial struct T
                {
                }

                public static string Show(this T t) => "T";

                public static string Show(this ж<T> Ꮡt) => Ꮡt.Value.Show();

                public static string Grow(this ж<T> Ꮡt) => "grow";

                public static string @event(this T t) => "event";

                public static string @event(this ж<T> Ꮡt) => Ꮡt.Value.@event();

                public partial struct FG<E>
                {
                }

                public static string Show<E>(this FG<E> f) => "FG";

                public static string Show<E>(this ж<FG<E>> Ꮡf) => Ꮡf.Value.Show();

                public static string Grow<E>(this ж<FG<E>> Ꮡf) => "grow";

                public static string @event<E>(this FG<E> f) => "event";

                public static string @event<E>(this ж<FG<E>> Ꮡf) => Ꮡf.Value.@event();
            }
        }
        """;

    private const string ConsumingSource =
        """
        using go;

        [assembly: GoImplement<global::go.@internal.pkg_package.T, global::go.probe_package.shower>(Pointer = true)]
        [assembly: GoImplement<global::go.@internal.pkg_package.FG<nint>, global::go.probe_package.shower>(Pointer = true)]
        [assembly: GoImplement<global::go.lib2_package.U, global::go.probe_package.shower>(Pointer = true)]

        namespace go;

        public static partial class probe_package
        {
            internal partial interface shower
            {
                string Show();
                string Grow();
                string @event();
            }
        }
        """;

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (Dictionary<string, string> Adapters, Compilation Updated) Generate()
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create("foreign-nil-production",
            [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)));

        CSharpCompilation consuming = CSharpCompilation.Create("foreign-nil-probe",
            [CSharpSyntaxTree.ParseText(ConsumingSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())), libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out _);

        Dictionary<string, string> adapters = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (adapters, updated);
    }

    private static string Adapter(Dictionary<string, string> adapters, string fragment) =>
        adapters.Single(entry => entry.Key.Contains(fragment) && entry.Key.Contains("shower")).Value;

    [TestMethod]
    public void TheForeignAdaptersCompile()
    {
        (_, Compilation updated) = Generate();

        List<Diagnostic> errors = updated.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToList();

        Assert.AreEqual(0, errors.Count, string.Join("; ", errors.Select(error => $"{error.Id} {error.GetMessage()}")));
    }

    [TestMethod]
    public void AForeignDeclaredValueMethodForwardsACheckedBoxThroughThePackageClassStatic()
    {
        // Failing-first record (2026-12-16): the forwarder passed m_box to the box twin, whose dereference raises the
        // nil-pointer text where Go's wrapper raises panicwrap.
        string adapter = Adapter(Generate().Adapters, ".T-");

        StringAssert.Contains(adapter, "=> global::go.@internal.pkg_package.Show(global::go.GoReflect.ValueMethodRecv(m_box, \"Show\"));");
        StringAssert.Contains(adapter, "=> global::go.@internal.pkg_package.@event(global::go.GoReflect.ValueMethodRecv(m_box, \"event\"));");
        StringAssert.Contains(adapter, "=> global::go.@internal.pkg_package.Grow(m_box);", "a pointer-receiver method binds the box itself");
    }

    [TestMethod]
    public void AForeignGenericDeclaredValueMethodForwardsACheckedBox()
    {
        string adapter = Adapter(Generate().Adapters, "FG_");

        StringAssert.Contains(adapter, "=> global::go.@internal.pkg_package.Show(global::go.GoReflect.ValueMethodRecv(m_box, \"Show\"));");
        StringAssert.Contains(adapter, "=> global::go.@internal.pkg_package.Grow(m_box);");
    }

    [TestMethod]
    public void AForeignDeclaredValueMethodInTheSameNamespaceForwardsACheckedBox()
    {
        string adapter = Adapter(Generate().Adapters, ".U-");

        StringAssert.Contains(adapter, "=> global::go.GoReflect.ValueMethodRecv(m_box, \"Show\").Show();");
        StringAssert.Contains(adapter, "=> global::go.GoReflect.ValueMethodRecv(m_box, \"event\").@event();");
        StringAssert.Contains(adapter, "=> m_box.Grow();");
    }
}
