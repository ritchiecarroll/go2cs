// DeferredRegistrationKeyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// Which queued registrations a miss runs (<see cref="GoDeferredRegistrations"/>, docs/phase4/DESIGN-type-registry-reach.md
/// section 5.1): only those of assemblies that can NAME every converted type in the miss's key, because a registration
/// names the types it registers in C#. Each row compiles small assemblies with their own references, queues their
/// registrations exactly as a generated module initializer does (a delegate over a static method of that assembly),
/// and shows which ones a miss ran.
/// </summary>
/// <remarks>
/// Every "not run" verdict is followed by a full run that does run it, so the verdict is about the key rule and never
/// about a registration that could not run at all. And the last row shows the rule admits an assembly that can name the
/// key, so the rows cannot pass by a rule that runs nothing.
/// </remarks>
[TestClass]
public class DeferredRegistrationKeyTests
{
    public interface IKeyGreet
    {
        string Greet();
    }

    public interface IThirdGreet
    {
        string Greet();
    }

    public struct KeyNeedy : IGoZeroConstructed
    {
        public array<int> cells = new(3);

        public KeyNeedy() { }

        object IGoZeroConstructed.GoZeroNew() => new KeyNeedy();
    }

    public struct NameableNeedy : IGoZeroConstructed
    {
        public array<int> cells = new(3);

        public NameableNeedy() { }

        object IGoZeroConstructed.GoZeroNew() => new NameableNeedy();
    }

    // A registration's assembly that references golib alone: it can name no type of this test assembly.
    private const string FlagOnly = """
        namespace keyfixture
        {
            public static class Registrations
            {
                public static bool Ran;

                public static void Register() => Ran = true;
            }
        }
        """;

    [TestMethod]
    public void AMissRunsNoQueuedRegistrationThatCannotNameItsKey()
    {
        Assembly blind = Compile("keyblind", FlagOnly, references: []);

        Queue(GoDeferredRegistrations.ZeroFactories, blind);

        KeyNeedy zero = GoZero<KeyNeedy>();

        Assert.AreEqual((nint)3, zero.cells.Length, "control: the miss itself answered through the type's own hook");
        Assert.IsFalse(Ran(blind), "a miss for this assembly's KeyNeedy did not run a registration that cannot name it");

        GoDeferredRegistrations.ZeroFactories.Run();

        Assert.IsTrue(Ran(blind), "control: a full run does run it, so the verdict above is the key rule's");
    }

    [TestMethod]
    public void ATwoAssemblyKeyRunsTheRegistrationOfTheAssemblyThatNamesBoth()
    {
        // The value's own assembly references this one, so it can name both halves of (Gadget, IKeyGreet) and registers
        // the adapter; an assembly that references golib alone can name neither and stays queued.
        Assembly owner = Compile("keyvalue", """
            namespace keyfixture
            {
                public sealed class Gadget
                {
                    public string Greet() => "gadget";
                }

                public sealed class GadgetGreeter(Gadget gadget) : GolibTests.DeferredRegistrationKeyTests.IKeyGreet
                {
                    public string Greet() => gadget.Greet();
                }

                public static class Registrations
                {
                    public static bool Ran;

                    public static void Register()
                    {
                        Ran = true;
                        go.AdapterRegistry.Register(typeof(Gadget), typeof(GolibTests.DeferredRegistrationKeyTests.IKeyGreet), static value => new GadgetGreeter((Gadget)value));
                    }
                }
            }
            """, references: [typeof(DeferredRegistrationKeyTests).Assembly]);

        Assembly blind = Compile("keyblind", FlagOnly, references: []);

        Queue(GoDeferredRegistrations.Adapters, blind);
        Queue(GoDeferredRegistrations.Adapters, owner);

        object gadget = Activator.CreateInstance(owner.GetType("keyfixture.Gadget")!)!;
        (IKeyGreet greeter, bool ok) = gadget._<IKeyGreet>(ꟷ);

        Assert.IsTrue(Ran(owner), "the miss ran the registration of the assembly that names both halves of its key");
        Assert.IsTrue(ok, "and the assertion bound the adapter it registered");
        Assert.AreEqual("gadget", greeter.Greet());
        Assert.IsFalse(Ran(blind), "a registration that can name neither half stayed queued");

        GoDeferredRegistrations.Adapters.Run();

        Assert.IsTrue(Ran(blind), "control: a full run does run it");
    }

    [TestMethod]
    public void AForeignValuesAdapterRegisteredByAThirdAssemblyRuns()
    {
        // The value's assembly does not reference this one, so it cannot name IThirdGreet and its own registration stays
        // queued; a third assembly that references both registers the adapter (a foreign value's adapter sits with the
        // conversion, as image's does for color.NRGBA), and the miss runs it.
        Assembly value = Compile("keyforeign", """
            namespace keyfixture
            {
                public sealed class Widget
                {
                    public string Greet() => "widget";
                }

                public static class Registrations
                {
                    public static bool Ran;

                    public static void Register() => Ran = true;
                }
            }
            """, references: []);

        Assembly third = Compile("keythird", """
            namespace keyfixture.third
            {
                public sealed class WidgetGreeter(keyfixture.Widget widget) : GolibTests.DeferredRegistrationKeyTests.IThirdGreet
                {
                    public string Greet() => widget.Greet();
                }

                public static class Registrations
                {
                    public static bool Ran;

                    public static void Register()
                    {
                        Ran = true;
                        go.AdapterRegistry.Register(typeof(keyfixture.Widget), typeof(GolibTests.DeferredRegistrationKeyTests.IThirdGreet), static w => new WidgetGreeter((keyfixture.Widget)w));
                    }
                }
            }
            """, references: [value, typeof(DeferredRegistrationKeyTests).Assembly]);

        Queue(GoDeferredRegistrations.Adapters, value);
        Queue(GoDeferredRegistrations.Adapters, third);

        object widget = Activator.CreateInstance(value.GetType("keyfixture.Widget")!)!;
        (IThirdGreet greeter, bool ok) = widget._<IThirdGreet>(ꟷ);

        Assert.IsTrue(Ran(third), "the miss ran the third assembly's registration, which names both halves of the key");
        Assert.IsTrue(ok, "and the assertion bound the adapter it registered");
        Assert.AreEqual("widget", greeter.Greet());
        Assert.IsFalse(Ran(value), "the value's own assembly cannot name the interface, so its registration stayed queued");

        GoDeferredRegistrations.Adapters.Run();

        Assert.IsTrue(Ran(value), "control: a full run does run it");
    }

    [TestMethod]
    public void AMissRunsAQueuedRegistrationThatCanNameItsKey()
    {
        // The negative control of the rows above: the same flag-only registration, compiled with a reference to this
        // assembly, can name NameableNeedy, so the key rule must run it. A rule that ran nothing would fail here.
        Assembly sighted = Compile("keysighted", """
            namespace keyfixture
            {
                public static class Registrations
                {
                    public static bool Ran;

                    public static System.Type Seen;

                    public static void Register()
                    {
                        Ran = true;
                        Seen = typeof(GolibTests.DeferredRegistrationKeyTests.NameableNeedy);
                    }
                }
            }
            """, references: [typeof(DeferredRegistrationKeyTests).Assembly]);

        Queue(GoDeferredRegistrations.ZeroFactories, sighted);

        _ = GoZero<NameableNeedy>();

        Assert.IsTrue(Ran(sighted), "a miss runs a queued registration whose assembly can name its key");
    }

    // Queues the assembly's Registrations.Register as a generated module initializer does: a delegate over a static method
    // of that assembly, so the queue records the assembly the registration was compiled in.
    private static void Queue(GoDeferredRegistrations registry, Assembly assembly) =>
        registry.Defer((Action)Delegate.CreateDelegate(typeof(Action), RegistrationsOf(assembly).GetMethod("Register")!));

    private static bool Ran(Assembly assembly) =>
        (bool)RegistrationsOf(assembly).GetField("Ran")!.GetValue(null)!;

    private static Type RegistrationsOf(Assembly assembly) =>
        Array.Find(assembly.GetTypes(), static type => type.Name == "Registrations")!;

    // Compiles a fixture under a unique name into one shared directory and loads it from disk, so a fixture that
    // references another resolves it there. Every fixture references the framework and golib; references adds the rest.
    private static Assembly Compile(string stem, string source, Assembly[] references)
    {
        string name = stem + "_" + Guid.NewGuid().ToString("N");
        string runtimeDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        MetadataReference[] metadata =
        [
            MetadataReference.CreateFromFile(typeof(object).Assembly.Location),
            MetadataReference.CreateFromFile(Path.Combine(runtimeDir, "System.Runtime.dll")),
            MetadataReference.CreateFromFile(typeof(GoDeferredRegistrations).Assembly.Location),
            .. Array.ConvertAll(references, static reference => (MetadataReference)MetadataReference.CreateFromFile(reference.Location)),
        ];

        CSharpCompilation compilation = CSharpCompilation.Create(name, [CSharpSyntaxTree.ParseText(source)], metadata,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        string dll = Path.Combine(s_fixtureDirectory, name + ".dll");
        EmitResult emitted;

        using (FileStream image = File.Create(dll))
            emitted = compilation.Emit(image);

        Assert.IsTrue(emitted.Success, string.Join(Environment.NewLine, emitted.Diagnostics));

        return Assembly.LoadFrom(dll);
    }

    private static readonly string s_fixtureDirectory = Directory.CreateDirectory(Path.Combine(Path.GetTempPath(), "deferredkey_" + Guid.NewGuid().ToString("N"))).FullName;
}
