// DeferredRegistrationKeyTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Reflection;
using System.Threading;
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

    // The race rows' gate: the registration signals that it is running, then waits to be released.
    private static readonly ManualResetEventSlim s_raceEntered = new();
    private static readonly ManualResetEventSlim s_raceRelease = new();

    public static void RaceInside()
    {
        s_raceEntered.Set();
        s_raceRelease.Wait();
    }

    // An assembly whose registration registers the adapter for (Gizmo, IKeyGreet), after the race gate when gated.
    private static Assembly CompileGizmo(string stem, bool gated) => Compile(stem, $$"""
        namespace keyfixture
        {
            public sealed class Gizmo
            {
                public string Greet() => "gizmo";
            }

            public sealed class GizmoGreeter(Gizmo gizmo) : GolibTests.DeferredRegistrationKeyTests.IKeyGreet
            {
                public string Greet() => gizmo.Greet();
            }

            public static class Registrations
            {
                public static bool Ran;

                public static void Register()
                {
                    Ran = true;
                    {{(gated ? "GolibTests.DeferredRegistrationKeyTests.RaceInside();" : "")}}
                    go.AdapterRegistry.Register(typeof(Gizmo), typeof(GolibTests.DeferredRegistrationKeyTests.IKeyGreet), static value => new GizmoGreeter((Gizmo)value));
                }
            }
        }
        """, references: [typeof(DeferredRegistrationKeyTests).Assembly]);

    [TestMethod]
    public void AMissThatWaitedOnAnotherThreadsRunLooksAgain()
    {
        // P3's MUST-FIX (2026-11-29): thread A runs the registration that answers (Gizmo, IKeyGreet); thread B misses
        // the same key while A holds the queue, and waits. When B gets the queue, A's registration has run and is no
        // longer queued, so B runs nothing; but A's run registered what B missed, so B must be told to look again.
        Assembly owner = CompileGizmo("keyrace", gated: true);
        Type gizmo = owner.GetType("keyfixture.Gizmo")!;

        s_raceEntered.Reset();
        s_raceRelease.Reset();
        Queue(GoDeferredRegistrations.Adapters, owner);

        bool foundByA = false, foundByB = false;
        Thread a = new(() => foundByA = AdapterRegistry.TryGetAdapterFactory(gizmo, typeof(IKeyGreet), out _));
        Thread b = new(() => foundByB = AdapterRegistry.TryGetAdapterFactory(gizmo, typeof(IKeyGreet), out _));

        try
        {
            a.Start();
            Assert.IsTrue(s_raceEntered.Wait(TimeSpan.FromSeconds(30)), "control: A is running the registration");

            // B's first lookup misses, since nothing is registered yet, and it blocks on the queue A holds.
            b.Start();
            System.Diagnostics.Stopwatch waited = System.Diagnostics.Stopwatch.StartNew();

            while ((b.ThreadState & System.Threading.ThreadState.WaitSleepJoin) == 0 && waited.Elapsed < TimeSpan.FromSeconds(30))
                Thread.Sleep(1);

            Assert.IsTrue((b.ThreadState & System.Threading.ThreadState.WaitSleepJoin) != 0, "control: B is blocked behind A's run");
        }
        finally
        {
            s_raceRelease.Set();
        }

        Assert.IsTrue(a.Join(TimeSpan.FromSeconds(30)) && b.Join(TimeSpan.FromSeconds(30)), "both lookups returned");
        Assert.IsTrue(foundByA, "control: A, which ran the registration, found the adapter");
        Assert.IsTrue(foundByB, "B, which waited on A's run, was told to look again and found the adapter A registered");
    }

    [TestMethod]
    public void AMissBeforeAnotherThreadsRunFinishedLooksAgain()
    {
        // The same contract without the wait: a caller whose lookup missed before another thread's run registered the
        // answer asks after that run has finished and the queue holds nothing for its key. It must still be told to
        // look again, since its lookup came before the registration. (The run here stands in for the other thread's.)
        Assembly owner = CompileGizmo("keylate", gated: false);
        Type gizmo = owner.GetType("keyfixture.Gizmo")!;

        Queue(GoDeferredRegistrations.Adapters, owner);

        Assert.IsTrue(AdapterRegistry.TryGetAdapterFactory(gizmo, typeof(IKeyGreet), out _), "control: the other thread's run registered it");
        Assert.IsTrue(GoDeferredRegistrations.Adapters.RunFor(gizmo, typeof(IKeyGreet)), "a caller that missed before that run is told to look again");
    }

    [TestMethod]
    public void AMissOnASynthesizedStructRunsNoCompiledRegistration()
    {
        // P3's unread case: a struct golib mints at run time (reflect.StructOf) lives in golib's dynamic assembly. No
        // compiled registration can name it, so a miss on it runs none, and reading the dynamic assembly's references
        // must not throw.
        Assembly blind = Compile("keysynth", FlagOnly, references: []);

        Queue(GoDeferredRegistrations.EscapeRegistry, blind);

        Type synthesized = GoStructSynthesis.SynthesizeStructType([new GoSynthField("KeySynth" + Guid.NewGuid().ToString("N"), typeof(long), "", false, null, null, "")], "");

        Assert.IsTrue(synthesized.Assembly.IsDynamic, "control: the key is a dynamic assembly's type");
        Assert.IsNotNull(GoTypeOps.Of(synthesized), "the miss answered through the fallback");
        Assert.IsFalse(Ran(blind), "no compiled registration can name a type minted at run time, so none ran");

        GoDeferredRegistrations.EscapeRegistry.Run();

        Assert.IsTrue(Ran(blind), "control: a full run does run it");
    }

    public struct RememberedNeedy : IGoZeroConstructed
    {
        public array<int> cells = new(3);

        public RememberedNeedy() { }

        object IGoZeroConstructed.GoZeroNew() => new RememberedNeedy();
    }

    // A flag-only registration that names RememberedNeedy, so its metadata references this assembly (a reference no
    // code uses is not emitted).
    private const string FlagSighted = """
        namespace keyfixture
        {
            public static class Registrations
            {
                public static bool Ran;

                public static System.Type Seen;

                public static void Register()
                {
                    Ran = true;
                    Seen = typeof(GolibTests.DeferredRegistrationKeyTests.RememberedNeedy);
                }
            }
        }
        """;

    [TestMethod]
    public void AMissRememberedAsUnanswerableIsAskedAgainAfterTheNextDefer()
    {
        // P3's SHOULD-FIX 2: a key no queued registration can name is remembered, so a miss that keeps standing scans the
        // queue once. A registration queued later may name it, so the next Defer must make the next miss scan again.
        Assembly blind = Compile("keyremember", FlagOnly, references: []);

        Queue(GoDeferredRegistrations.ZeroFactories, blind);

        _ = GoZero<RememberedNeedy>();
        _ = GoZero<RememberedNeedy>();

        Assert.IsFalse(Ran(blind), "control: the queue holds nothing that names RememberedNeedy, and the miss stood");

        Assembly sighted = Compile("keyremembersighted", FlagSighted, references: [typeof(DeferredRegistrationKeyTests).Assembly]);

        Queue(GoDeferredRegistrations.ZeroFactories, sighted);

        _ = GoZero<RememberedNeedy>();

        Assert.IsTrue(Ran(sighted), "a registration queued after the miss was remembered is run by the next miss");

        GoDeferredRegistrations.ZeroFactories.Run();

        Assert.IsTrue(Ran(blind), "control: a full run does run the blind one");
    }

    [TestMethod]
    public void ARunWhoseRegistrationThrewAfterRegisteringStillSaysLookAgain() =>
        AThrowingRegistrationCounts(static queue => queue.Run());

    [TestMethod]
    public void AKeyedRunWhoseRegistrationThrewAfterRegisteringStillSaysLookAgain() =>
        AThrowingRegistrationCounts(static queue => queue.RunFor(typeof(object)));

    // P3's NIT 1 (2026-11-29): a registration that registers its answer and then throws has still run, so a caller whose
    // lookup missed before it must be told to look again once the queue is empty. On a queue of the row's own, so no
    // other row's run is what answers.
    private static void AThrowingRegistrationCounts(Func<GoDeferredRegistrations, bool> run)
    {
        GoDeferredRegistrations queue = NewQueue();
        bool registered = false;

        queue.Defer(() =>
        {
            registered = true;
            throw new InvalidOperationException("registered, then threw");
        });

        Assert.ThrowsException<InvalidOperationException>(() => run(queue), "control: the registration's throw reaches the caller");
        Assert.IsTrue(registered, "control: the registration ran and registered");

        // The throw left the queue unreset; the next run finds nothing left to run and resets it.
        Assert.IsTrue(run(queue), "control: the run that resets the queue says look again");
        Assert.IsTrue(run(queue), "with nothing pending, a caller that missed before the throwing registration is told to look again");
    }

    [TestMethod]
    public void AMissKeyedOnAnUnreadableAssemblyRunsAndDoesNotThrow()
    {
        // P3's NIT 2 (2026-11-29): on a runtime that reads assembly references, one assembly whose references cannot be
        // read must not throw out of the caller's lookup. Its type is left out of the key, and a smaller key runs more
        // registrations, never fewer.
        GoDeferredRegistrations queue = NewQueue();
        bool ran = false;

        queue.Defer(() => ran = true);

        Assert.IsTrue(queue.RunFor(new UnreadableAssemblyType(typeof(KeyNeedy))), "the miss says look again");
        Assert.IsTrue(ran, "the queued registration ran");
    }

    private static GoDeferredRegistrations NewQueue() =>
        (GoDeferredRegistrations)Activator.CreateInstance(typeof(GoDeferredRegistrations), nonPublic: true)!;

    // An assembly whose references cannot be read, and a type that reports it as its own.
    private sealed class UnreadableAssembly : Assembly
    {
        public override AssemblyName GetName(bool copiedName) => new("keyunreadable");

        public override AssemblyName[] GetReferencedAssemblies() => throw new NotSupportedException("references unreadable");
    }

    private sealed class UnreadableAssemblyType(Type delegatingType) : TypeDelegator(delegatingType)
    {
        public override Assembly Assembly { get; } = new UnreadableAssembly();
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
