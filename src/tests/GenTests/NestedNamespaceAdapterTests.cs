// NestedNamespaceAdapterTests.cs - Gbtc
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
/// The ImplementGenerator's twin of <see cref="NestedNamespaceForwarderTests"/>. A struct that satisfies an interface
/// through a POINTER embed forwards each member in EXTENSION form (<c>this.ExitError.Error()</c>,
/// <c>this.Request.Value.ProtoAtLeast(major, minor)</c>), which binds only where the namespace of the class declaring
/// the method is in scope. The implementation's usings are those of the file carrying the <c>[GoImplement]</c>
/// record (package_info.cs), which never names a nested namespace, so <c>struct{ *exec.ExitError }</c> satisfying an
/// interface from a module package or package main was CS1929 on every member (lane H, 2026-12-05, k8s.io/utils
/// exec's <c>var _ ExitError = ExitErrorWrapper{}</c>). The implementation now imports each embed's namespace that the
/// package's own does not enclose, as the constraint proxy already does for its element.
/// </summary>
[TestClass]
public class NestedNamespaceAdapterTests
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

            public class GoPromotedAttribute : System.Attribute { }

            public class GoPromotedHostAttribute : System.Attribute
            {
                public GoPromotedHostAttribute(System.Type @struct) { }
            }

            public class GoMethodHostAttribute(System.Type receiver) : System.Attribute
            {
                public System.Type Receiver { get; } = receiver;
            }

            // The control: a package in the ROOT namespace, whose methods every go.* namespace already sees.
            public static partial class rt_package
            {
                public partial struct Plain { }

                public static long Size(this ж<Plain> Ꮡp) => 0;

                // A root-namespace struct whose Count it PROMOTES from another package's embed, and Kind it declares.
                public partial struct Inner { }

                public static long Kind(this Inner i) => 0;
            }

            // Inner's cross-package forwarders: the sibling class StructTypeTemplate mints, with no host attribute.
            public static class rtᴛInnerᴛxpkg
            {
                public static long Count(this rt_package.Inner target) => 0;

                public static long Count(this ж<rt_package.Inner> Ꮡtarget) => 0;
            }
        }

        // os/exec's shape: its package class in the NESTED namespace go.os, a box-receiver method beside it.
        namespace go.os
        {
            public static partial class exec_package
            {
                public partial struct ExitError { public long N; }

                public static string Error(this global::go.ж<ExitError> Ꮡe) => "";
            }

            // ExitError's methods promoted from os.ProcessState (another package): its cross-package forwarders.
            public static class execᴛExitErrorᴛxpkg
            {
                public static long ExitCode(this exec_package.ExitError target) => 0;

                public static long ExitCode(this global::go.ж<exec_package.ExitError> Ꮡtarget) => 0;
            }
        }

        // A KEYWORD segment: internal/xcoff's namespace is go.@internal.
        namespace go.@internal
        {
            public static partial class xcoff_package
            {
                public partial struct SectionHeader { }

                public static long Offset(this global::go.ж<SectionHeader> Ꮡh) => 0;
            }
        }

        // net/http's: another nested namespace.
        namespace go.net
        {
            public static partial class http_package
            {
                public partial struct Request { }

                public static bool ProtoAtLeast(this global::go.ж<Request> Ꮡr, long major, long minor) => true;
            }
        }
        """;

    // A module package: its records sit in a file whose namespace is the package's, as package_info.cs does.
    private const string ModuleSource =
        """
        using go;

        [assembly: GoImplement<global::go.example.lib_package.ExitErrorWrapper, global::go.example.lib_package.Errorer>]
        [assembly: GoImplement<global::go.example.lib_package.ExitErrorWrapper, global::go.example.lib_package.Errorer>(Pointer = true)]
        [assembly: GoImplement<global::go.example.lib_package.RequestWrapper, global::go.example.lib_package.Requester>]
        [assembly: GoImplement<global::go.example.lib_package.SectionWrapper, global::go.example.lib_package.Offsetter>]
        [assembly: GoImplement<global::go.example.lib_package.PlainWrapper, global::go.example.lib_package.Sizer>]
        [assembly: GoImplement<global::go.example.lib_package.ValueWrapper, global::go.example.lib_package.Coder>]
        [assembly: GoImplement<global::go.example.lib_package.RootValueWrapper, global::go.example.lib_package.Counter>]
        [assembly: GoImplement<global::go.os.exec_package.ExitError, global::go.example.lib_package.Coder>]
        [assembly: GoImplement<global::go.rt_package.Inner, global::go.example.lib_package.Counter>]
        [assembly: GoImplement<global::go.os.exec_package.ExitError, global::go.example.lib_package.Coder>(Pointer = true)]

        namespace go.example;

        public static partial class lib_package
        {
            public interface Errorer { string Error(); }

            public interface Requester { bool ProtoAtLeast(long major, long minor); }

            public interface Sizer { long Size(); }

            public interface Offsetter { long Offset(); }

            public interface Coder { long ExitCode(); }

            public interface Counter
            {
                long Count();
                long Kind();
            }

            public partial struct ExitErrorWrapper
            {
                public partial ref ж<global::go.os.exec_package.ExitError> ExitError { get; }
            }

            public partial struct RequestWrapper
            {
                public partial ref ж<global::go.net.http_package.Request> Request { get; }
            }

            public partial struct SectionWrapper
            {
                public partial ref ж<global::go.@internal.xcoff_package.SectionHeader> SectionHeader { get; }
            }

            public partial struct PlainWrapper
            {
                public partial ref ж<global::go.rt_package.Plain> Plain { get; }
            }

            public partial struct ValueWrapper
            {
                public partial ref global::go.os.exec_package.ExitError ExitError { get; }
            }

            public partial struct RootValueWrapper
            {
                public partial ref global::go.rt_package.Inner Inner { get; }
            }
        }
        """;

    // Package main: its namespace is the root go, which does not enclose go.os either.
    private const string MainSource =
        """
        using go;

        [assembly: GoImplement<global::go.main_package.MainWrapper, global::go.main_package.Errorer>]

        namespace go;

        public static partial class main_package
        {
            public interface Errorer { string Error(); }

            public partial struct MainWrapper
            {
                public partial ref ж<global::go.os.exec_package.ExitError> ExitError { get; }
            }
        }
        """;

    // The diagnostics that say a forwarder named no method it could reach.
    private static readonly string[] s_bindFailures = ["CS1929", "CS1501", "CS0117", "CS1061"];

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    private static (Dictionary<string, string> Sources, Compilation Updated) RunImplementGenerator(string consumerSource)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);

        CSharpCompilation production = CSharpCompilation.Create("nested-adapter-production", [CSharpSyntaxTree.ParseText(ProductionSource, parseOptions)], CoreReferences(), libraryOptions);

        using MemoryStream image = new();
        EmitResult emitted = production.Emit(image);
        Assert.IsTrue(emitted.Success, $"production compilation must emit clean: {string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error))}");

        CSharpCompilation consuming = CSharpCompilation.Create(
            "nested-adapter-consumer",
            [CSharpSyntaxTree.ParseText(consumerSource, parseOptions)],
            CoreReferences().Append(MetadataReference.CreateFromImage(image.ToArray())),
            libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new ImplementGenerator());
        driver = driver.RunGeneratorsAndUpdateCompilation(consuming, out Compilation updated, out ImmutableArray<Diagnostic> _);

        foreach (GeneratorRunResult each in driver.GetRunResult().Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        Dictionary<string, string> sources = driver.GetRunResult().Results
            .SelectMany(generator => generator.GeneratedSources)
            .ToDictionary(source => source.HintName, source => source.SourceText.ToString());

        return (sources, updated);
    }

    // The value implementation of one struct: the partial that declares it implements the interface.
    private static (string HintName, string Source) ValueImplementation(Dictionary<string, string> sources, string structName)
    {
        List<KeyValuePair<string, string>> matches = sources
            .Where(entry => entry.Key.Contains($"_package.{structName}-") && !entry.Key.EndsWith("-ptr.g.cs") && !entry.Key.EndsWith("-val.g.cs"))
            .ToList();

        Assert.AreEqual(1, matches.Count, $"one value implementation for {structName}, saw {matches.Count} of: {string.Join(" | ", sources.Keys)}");
        return (matches[0].Key, matches[0].Value);
    }

    // The bind failures the compiler reports in one generated file.
    private static List<string> BindFailures(Compilation updated, string hintName) =>
        updated.GetDiagnostics()
            .Where(diagnostic => s_bindFailures.Contains(diagnostic.Id) && diagnostic.Location.SourceTree?.FilePath.EndsWith(hintName) is true)
            .Select(diagnostic => $"{diagnostic.Id} {diagnostic.GetMessage()}")
            .ToList();

    [TestMethod]
    public void AModulePackageImplementationImportsEachNestedEmbedNamespace()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunImplementGenerator(ModuleSource);

        foreach ((string structName, string call, string expectedUsing) in new[]
                 {
                     ("ExitErrorWrapper", "this.ExitError.Error()", "using go.os;"),
                     ("RequestWrapper", ".ProtoAtLeast(major, minor)", "using go.net;"),
                     // A keyword segment keeps its escape: `using go.internal;` does not parse.
                     ("SectionWrapper", ".Offset()", "using go.@internal;")
                 })
        {
            (string hintName, string implementation) = ValueImplementation(sources, structName);

            // Precondition: the member is forwarded through the embed, in extension form.
            StringAssert.Contains(implementation, call, $"{structName} forwards through its embed");

            StringAssert.Contains(implementation, expectedUsing, $"{structName}'s forwarders bind the embed's extension methods");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{structName}: {string.Join("; ", failures)}\n{implementation}");
        }

        // Control: an embed of the ROOT namespace is already in scope from go.example and adds no using.
        (string controlHint, string control) = ValueImplementation(sources, "PlainWrapper");

        StringAssert.Contains(control, "this.Plain.Size()", "the control forwards Size");
        Assert.IsFalse(control.Split('\n').Any(line => line.StartsWith("using go.")), $"a root-namespace embed adds no using:\n{control}");
        Assert.AreEqual(0, BindFailures(updated, controlHint).Count, "the control binds");
    }

    // `var e Errorer = &w`: the pointer adapter forwards through the same embed, in the same extension form.
    [TestMethod]
    public void APointerAdapterImportsTheNestedEmbedNamespace()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunImplementGenerator(ModuleSource);

        List<KeyValuePair<string, string>> adapters = sources.Where(entry => entry.Key.EndsWith("-ptr.g.cs") && entry.Value.Contains("ExitErrorWrapper")).ToList();
        Assert.AreEqual(1, adapters.Count, $"one pointer adapter over ExitErrorWrapper, saw {adapters.Count} of: {string.Join(" | ", sources.Keys)}");

        (string hintName, string adapter) = (adapters[0].Key, adapters[0].Value);

        StringAssert.Contains(adapter, ".ExitError.Error()", "precondition: the adapter forwards through the embed");
        StringAssert.Contains(adapter, "using go.os;", "the adapter's forwarders bind the embed's extension methods");

        List<string> failures = BindFailures(updated, hintName);
        Assert.AreEqual(0, failures.Count, $"{string.Join("; ", failures)}\n{adapter}");
    }

    // A single FOREIGN value embed forwards in STATIC form, naming the class that holds the method. A method the embed's
    // type promotes from ANOTHER package is held by its cross-package class, `{pkg}ᴛ{Struct}ᴛxpkg`, which carries no
    // host attribute; the call named the package class, which holds no such method (CS1501 in the behavioral row
    // NestedNamespaceForwarder, ValueWrapper's ExitCode and String). Not a namespace question: the root-namespace arm
    // failed alike.
    [TestMethod]
    public void AValueEmbedsCrossPackagePromotionIsCalledOnItsForwarderClass()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunImplementGenerator(ModuleSource);

        foreach ((string structName, string call) in new[]
                 {
                     ("ValueWrapper", "=> global::go.os.execᴛExitErrorᴛxpkg.ExitCode(this.ExitError);"),
                     ("RootValueWrapper", "=> global::go.rtᴛInnerᴛxpkg.Count(this.Inner);")
                 })
        {
            (string hintName, string implementation) = ValueImplementation(sources, structName);

            StringAssert.Contains(implementation, call, $"{structName}: the promoted method is called on its forwarder class");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{structName}: {string.Join("; ", failures)}\n{implementation}");
        }

        // Control: a method the embed's type DECLARES stays on its package class.
        StringAssert.Contains(ValueImplementation(sources, "RootValueWrapper").Source, "=> global::go.rt_package.Kind(this.Inner);");
    }

    private static (string HintName, string Source) ValueAdapter(Dictionary<string, string> sources, string wrapped)
    {
        List<KeyValuePair<string, string>> matches = sources.Where(entry => entry.Key.EndsWith("-val.g.cs") && entry.Value.Contains($"{wrapped} m_value;")).ToList();

        Assert.AreEqual(1, matches.Count, $"one value adapter over {wrapped}, saw {matches.Count} of: {string.Join(" | ", sources.Keys)}");
        return (matches[0].Key, matches[0].Value);
    }

    // The value ADAPTER (a class around a copy of a FOREIGN struct, `var c Coder = exec.ExitError{}`) forwards each method
    // as a static call on the class that holds it. A method the wrapped type promotes from ANOTHER package is held by its
    // cross-package class, which carries no host attribute, so the call named the package class (the mechanism of
    // AValueEmbedsCrossPackagePromotionIsCalledOnItsForwarderClass, in the sibling emitter).
    [TestMethod]
    public void AValueAdapterCallsACrossPackagePromotionOnItsForwarderClass()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunImplementGenerator(ModuleSource);

        foreach ((string wrapped, string call) in new[]
                 {
                     ("global::go.os.exec_package.ExitError", "=> global::go.os.execᴛExitErrorᴛxpkg.ExitCode(m_value);"),
                     ("global::go.rt_package.Inner", "=> global::go.rtᴛInnerᴛxpkg.Count(m_value);")
                 })
        {
            (string hintName, string adapter) = ValueAdapter(sources, wrapped);

            StringAssert.Contains(adapter, call, $"{wrapped}: the promoted method is called on its forwarder class");

            List<string> failures = BindFailures(updated, hintName);
            Assert.AreEqual(0, failures.Count, $"{wrapped}: {string.Join("; ", failures)}\n{adapter}");
        }

        // Control: a method the wrapped type DECLARES stays on its package class.
        StringAssert.Contains(ValueAdapter(sources, "global::go.rt_package.Inner").Source, "=> global::go.rt_package.Kind(m_value);");
    }

    [TestMethod]
    public void APackageMainImplementationImportsTheNestedEmbedNamespace()
    {
        (Dictionary<string, string> sources, Compilation updated) = RunImplementGenerator(MainSource);
        (string hintName, string implementation) = ValueImplementation(sources, "MainWrapper");

        StringAssert.Contains(implementation, "this.ExitError.Error()", "precondition: the box-receiver method is forwarded");
        StringAssert.Contains(implementation, "using go.os;", "package main's namespace go does not enclose go.os either");

        List<string> failures = BindFailures(updated, hintName);
        Assert.AreEqual(0, failures.Count, $"{string.Join("; ", failures)}\n{implementation}");
    }
}
