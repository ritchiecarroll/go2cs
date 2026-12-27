// NewCallbackShapeGeneratorTests.cs - Gbtc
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

namespace go2cs.Tests;

/// <summary>
/// The registrations <see cref="NewCallbackShapeGenerator"/> emits for each shape a converted call site passes
/// to <c>syscall.NewCallback</c> (docs/phase4/DESIGN-newcallback-native-aot.md section 4).
/// </summary>
[TestClass]
public class NewCallbackShapeGeneratorTests
{
    // A stand-in for the converted syscall package, compiled as its own assembly, as the real one is.
    private const string SyscallStub =
        """
        namespace go;

        public static partial class syscall_package
        {
            public static uintptr NewCallback(object fn) => default;
            public static uintptr NewCallbackCDecl(object fn) => default;

            public static class GoNewCallbackShapes
            {
                public static void Register<TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<TR>> f) { }
                public static void Register<T1, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, TR>> f) { }
                public static void Register<T1, T2, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, TR>> f) { }
                public static void Register<T1, T2, T3, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, TR>> f) { }
                public static void Register<T1, T2, T3, T4, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, TR>> f) { }
                public static void Register<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, TR>> f) { }
                public static void Pointer<P>(System.Func<nuint, P> from, System.Func<P, nuint> to) { }
                public static void Refusal(System.Type t, int arity, bool hasResult, bool floatResult,
                    bool floatArgument) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public sealed class GoNewCallbackForwarderAttribute(System.Type holder, string method, int parameter)
                : System.Attribute { }
        }
        """;

    // A syscall from before arities 3 and 5 to 16: Register for 0, 1, 2 and 4 only.
    private const string FourAritySyscallStub =
        """
        namespace go;

        public static partial class syscall_package
        {
            public static uintptr NewCallback(object fn) => default;
            public static uintptr NewCallbackCDecl(object fn) => default;

            public static class GoNewCallbackShapes
            {
                public static void Register<TR>(System.Type t, System.Func<System.Delegate, System.Func<TR>> f) { }
                public static void Register<T1, TR>(System.Type t, System.Func<System.Delegate, System.Func<T1, TR>> f) { }
                public static void Register<T1, T2, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, TR>> f) { }
                public static void Register<T1, T2, T3, T4, TR>(System.Type t,
                    System.Func<System.Delegate, System.Func<T1, T2, T3, T4, TR>> f) { }
                public static void Refusal(System.Type t, int arity, bool hasResult, bool floatResult,
                    bool floatArgument) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)]
            public sealed class GoNewCallbackForwarderAttribute(System.Type holder, string method, int parameter)
                : System.Attribute { }
        }
        """;

    // An older syscall: NewCallback, and no registration.
    private const string OlderSyscallStub =
        """
        namespace go;

        public static partial class syscall_package
        {
            public static uintptr NewCallback(object fn) => default;
        }
        """;

    private static readonly CSharpParseOptions s_options = new(LanguageVersion.Preview);

    private static List<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return
        [
            .. trusted.Split(System.IO.Path.PathSeparator).Select(path => MetadataReference.CreateFromFile(path)),
            MetadataReference.CreateFromFile(typeof(golib::go.uintptr).Assembly.Location)
        ];
    }

    private static MetadataReference Library(string name, string source, List<MetadataReference> references,
        bool generate = false)
    {
        CSharpCompilation compilation = CSharpCompilation.Create(name, [CSharpSyntaxTree.ParseText(source, s_options)],
            references, new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        if (generate)
        {
            CSharpGeneratorDriver.Create(new NewCallbackShapeGenerator()).WithUpdatedParseOptions(s_options)
                .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

            return output.ToMetadataReference();
        }

        return compilation.ToMetadataReference();
    }

    // Runs the generator over `program` against a syscall stub; returns the generated text (or null) and the
    // compile errors of the result.
    private static (string? generated, string[] errors) Run(string program, string syscall = SyscallStub,
        params (string Name, string Source, bool Generate)[] libraries)
    {
        List<MetadataReference> references = References();
        references.Add(Library("syscall", syscall, references));

        foreach ((string name, string source, bool generate) in libraries)
            references.Add(Library(name, source, references, generate));

        CSharpCompilation compilation = CSharpCompilation.Create("program",
            [CSharpSyntaxTree.ParseText(program, s_options)], references,
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new NewCallbackShapeGenerator()).WithUpdatedParseOptions(s_options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string? generated = output.SyntaxTrees.Select(tree => tree.ToString())
            .FirstOrDefault(source => source.Contains("ᴛNewCallbackShapes", StringComparison.Ordinal) ||
                                      source.Contains("GoNewCallbackForwarder(", StringComparison.Ordinal));

        string[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error)
            .Select(diagnostic => diagnostic.ToString()).ToArray();

        return (generated, errors);
    }

    private static void AssertCompiles(string[] errors) =>
        Assert.AreEqual(0, errors.Length, "the generated registrations must compile: " + string.Join("; ", errors));

    private const string U = "global::go.uintptr";

    [TestMethod]
    public void EachConvertedShapeRegistersItsType()
    {
        // The shapes as the converter emits them (section 2's table): a lambda and a method group bare, a local,
        // a field of a named func type and a returned func through OrTypedNilFunc.
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            using syscall = syscall_package;

            internal delegate uintptr cbT(uintptr p);

            public static partial class main_package
            {
                private static uintptr none() => default;
                private static uintptr add1(uintptr p) => p;
                private static uintptr two(uintptr a, uintptr b) => a;
                private static uintptr four(uintptr a, uintptr b, uintptr c, uintptr d) => a;
                private static System.Func<uintptr, uintptr, uintptr> make() => two;

                internal static void main()
                {
                    cbT fn = new cbT(add1);
                    var f = add1;
                    syscall.NewCallback(uintptr (uintptr p) => p);
                    syscall.NewCallback(add1);
                    syscall.NewCallback(none);
                    syscall.NewCallback((f).OrTypedNilFunc());
                    syscall.NewCallback((fn).OrTypedNilFunc());
                    syscall.NewCallbackCDecl((object)(make()).OrTypedNilFunc());
                    syscall.NewCallback(four);
                }
            }
            """);

        Assert.IsNotNull(generated, "a compilation that calls NewCallback gets registrations");
        AssertCompiles(errors);
        StringAssert.Contains(generated, "[global::System.Runtime.CompilerServices.ModuleInitializer]");
        StringAssert.Contains(generated, $"Register<{U}>(typeof(global::System.Func<{U}>), static d => (global::System.Func<{U}>)d);");
        StringAssert.Contains(generated,
            $"Register<{U}, {U}>(typeof(global::System.Func<{U}, {U}>), static d => (global::System.Func<{U}, {U}>)d);");
        StringAssert.Contains(generated,
            $"Register<{U}, {U}>(typeof(global::go.cbT), static d => {{ var f = (global::go.cbT)d; return (a1) => f(a1); }});");
        StringAssert.Contains(generated, $"Register<{U}, {U}, {U}>(typeof(global::System.Func<{U}, {U}, {U}>)");
        StringAssert.Contains(generated, $"Register<{U}, {U}, {U}, {U}, {U}>(typeof(global::System.Func<{U}, {U}, {U}, {U}, {U}>)");

        int once = generated.Split('\n').Count(line => line.Contains($"typeof(global::System.Func<{U}, {U}>)"));
        Assert.AreEqual(1, once, "a type passed at two sites is registered once");
    }

    [TestMethod]
    public void AritiesThreeAndSixteenRegister()
    {
        // syscall binds every arity a Func can name, 0 to 16, so arities 3 and 16 register as 1 and 4 do.
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static uintptr three(uintptr a1, uintptr a2, uintptr a3) => a1;
                private static uintptr sixteen(uintptr a1, uintptr a2, uintptr a3, uintptr a4, uintptr a5, uintptr a6, uintptr a7, uintptr a8, uintptr a9, uintptr a10, uintptr a11, uintptr a12, uintptr a13, uintptr a14, uintptr a15, uintptr a16) => a1;

                internal static void main()
                {
                    syscall_package.NewCallback(three);
                    syscall_package.NewCallback(sixteen);
                }
            }
            """);

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        string four = string.Join(", ", Enumerable.Repeat(U, 4));
        string seventeen = string.Join(", ", Enumerable.Repeat(U, 17));
        StringAssert.Contains(generated, $"Register<{four}>(typeof(global::System.Func<{four}>)");
        StringAssert.Contains(generated, $"Register<{seventeen}>(typeof(global::System.Func<{seventeen}>)");
        Assert.IsFalse(generated.Contains("Refusal(", StringComparison.Ordinal), "nothing here refuses: " + generated);
    }

    [TestMethod]
    public void AnArityTheSyscallHasNoRegisterForIsARefusal()
    {
        // A syscall from before arities 3 and 5 to 16 has no Register overload for them; naming one would break the
        // build, so the shape is registered as a refusal, which that syscall reads as its own arity limit.
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static uintptr three(uintptr a1, uintptr a2, uintptr a3) => a1;

                internal static void main() => syscall_package.NewCallback(three);
            }
            """, FourAritySyscallStub);

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        StringAssert.Contains(generated, $"Refusal(typeof(global::System.Func<{U}, {U}, {U}, {U}>), 3, true, false, false);");
    }

    [TestMethod]
    public void AShapeNoBinderTakesRegistersARefusalWithItsFacts()
    {
        // No result is a shape no binder takes on any syscall; an arity-3 float argument is one only on a syscall that
        // binds 0, 1, 2 and 4 (on today's, arity 3 registers and its Check refuses the float).
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static void noResult(uintptr p) { }
                private static uintptr three(uintptr a, double b, uintptr c) => a;

                internal static void main()
                {
                    syscall_package.NewCallback(noResult);
                    syscall_package.NewCallback(three);
                }
            }
            """, FourAritySyscallStub);

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        StringAssert.Contains(generated, $"Refusal(typeof(global::System.Action<{U}>), 1, false, false, false);");
        StringAssert.Contains(generated,
            $"Refusal(typeof(global::System.Func<{U}, global::System.Double, {U}, {U}>), 3, true, false, true);");
    }

    [TestMethod]
    public void AForwarderIsMarkedAndItsCallsAreSitesInAnotherAssembly()
    {
        const string forwarder =
            """
            namespace go;

            public static partial class fwd_package
            {
                public static uintptr NewCallback(object fn) => syscall_package.NewCallback(fn);
            }
            """;

        (string? marked, _) = Run(forwarder);

        Assert.IsNotNull(marked, "a method passing its own object parameter to NewCallback is marked");
        StringAssert.Contains(marked,
            "[assembly: global::go.syscall_package.GoNewCallbackForwarder(typeof(global::go.fwd_package), \"NewCallback\", 0)]");

        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static uintptr add1(uintptr p) => p;

                internal static void main() => fwd_package.NewCallback(add1);
            }
            """, SyscallStub, ("fwd", forwarder, true));

        Assert.IsNotNull(generated, "a call of a marked method in a referencing assembly is a site");
        AssertCompiles(errors);
        StringAssert.Contains(generated, $"Register<{U}, {U}>(typeof(global::System.Func<{U}, {U}>)");
    }

    [TestMethod]
    public void AGoMethodForwarderMatchesWhenCalledThroughItsReceiver()
    {
        // A Go method converts to an extension method whose receiver is parameter 0; its call binds the reduced
        // method, whose parameters leave the receiver out.
        const string forwarder =
            """
            namespace go;

            public partial struct Proc { }

            public static partial class fwd_package
            {
                public static uintptr NewCallback(this ref Proc p, object fn) => syscall_package.NewCallback(fn);
            }
            """;

        (string? marked, _) = Run(forwarder);

        Assert.IsNotNull(marked);
        StringAssert.Contains(marked,
            "[assembly: global::go.syscall_package.GoNewCallbackForwarder(typeof(global::go.fwd_package), \"NewCallback\", 1)]");

        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static uintptr add1(uintptr p) => p;

                internal static void main()
                {
                    Proc p = default;
                    p.NewCallback(add1);
                }
            }
            """, SyscallStub, ("fwd", forwarder, true));

        Assert.IsNotNull(generated, "a receiver call of a marked Go method is a site");
        AssertCompiles(errors);
        StringAssert.Contains(generated, $"Register<{U}, {U}>(typeof(global::System.Func<{U}, {U}>)");
    }

    [TestMethod]
    public void APointerReceiverForwarderCalledOnABoxInItsOwnAssemblyIsASite()
    {
        // `func (p *Proc) NewCallback(fn any) uintptr` called as `p.NewCallback(add1)` with `p` a `*Proc`, in the
        // forwarder's own package: the converter declares the method on `this ref Proc`, and the call binds
        // RecvGenerator's `this ж<Proc>` overload, which this generator cannot see (P3's delta read, SHOULD 1).
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                public partial struct Proc { }

                public static uintptr NewCallback(this ref Proc p, object fn) => syscall_package.NewCallback(fn);

                private static uintptr add1(uintptr p) => p;

                internal static void main()
                {
                    ж<Proc> p = null!;
                    p.NewCallback(add1);
                }
            }
            """);

        Assert.IsNotNull(generated);
        StringAssert.Contains(generated,
            "[assembly: global::go.syscall_package.GoNewCallbackForwarder(typeof(global::go.main_package), \"NewCallback\", 1)]");
        StringAssert.Contains(generated, $"Register<{U}, {U}>(typeof(global::System.Func<{U}, {U}>)",
            "the call on the box is a site: " + generated);
        Assert.IsFalse(errors.Any(error => error.Contains("newcallback-shapes", StringComparison.Ordinal)),
            "the generated registrations must compile: " + string.Join("; ", errors));
    }

    [TestMethod]
    public void AGenericPointerReceiverForwarderCalledOnABoxIsASite()
    {
        // `func (p *Proc[T]) NewCallback(fn any) uintptr` called on a `*Proc[int]`: the converter declares the
        // method generic, `NewCallback<T>(this ref Proc<T> p, ...)`, so its receiver is matched by definition and
        // the method is reduced on the constructed box (P3's delta read, NIT 1).
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                public partial struct Proc<T> { }

                public static uintptr NewCallback<T>(this ref Proc<T> p, object fn) => syscall_package.NewCallback(fn);

                private static uintptr add1(uintptr p) => p;

                internal static void main()
                {
                    ж<Proc<int>> p = null!;
                    p.NewCallback(add1);
                }
            }
            """);

        Assert.IsNotNull(generated);
        StringAssert.Contains(generated,
            "[assembly: global::go.syscall_package.GoNewCallbackForwarder(typeof(global::go.main_package), \"NewCallback\", 1)]");
        StringAssert.Contains(generated, $"Register<{U}, {U}>(typeof(global::System.Func<{U}, {U}>)",
            "the call on the generic box is a site: " + generated);
        Assert.IsFalse(errors.Any(error => error.Contains("newcallback-shapes", StringComparison.Ordinal)),
            "the generated registrations must compile: " + string.Join("; ", errors));
    }

    [TestMethod]
    public void AMethodValueRegistersItsType()
    {
        // `syscall.NewCallback(w.wndProc)`: the converter passes a Go method value as a bare method group of the
        // reduced extension method, its receiver a pointer box (`p.pointerMethod`, MethodValueFuncNames).
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public sealed class window { }

            public readonly struct msgW { }

            public static partial class main_package
            {
                internal static uintptr wndProc(this window w, msgW m) => default;

                internal static void main()
                {
                    window w = new();
                    syscall_package.NewCallback(w.wndProc);
                }
            }
            """);

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        StringAssert.Contains(generated, $"Register<global::go.msgW, {U}>(typeof(global::System.Func<global::go.msgW, {U}>)");
    }

    [TestMethod]
    public void APointerMethodValueRegistersItsType()
    {
        // `w.wndProc` with `w` a `*window`: the converter declares wndProc on `this ref window` and RecvGenerator
        // adds the `this ж<window>` overload the call binds. That overload is another generator's output, which
        // this one cannot see, so here the call does not bind; the registration is still the overload's type, and
        // the generated file itself must compile.
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public readonly struct msgW { }

            public static partial class main_package
            {
                public partial struct window { }

                internal static uintptr wndProc(this ref window w, msgW m) => default;

                internal static void main()
                {
                    ж<window> w = null!;
                    syscall_package.NewCallback(w.wndProc);
                }
            }
            """);

        Assert.IsNotNull(generated);
        StringAssert.Contains(generated, $"Register<global::go.msgW, {U}>(typeof(global::System.Func<global::go.msgW, {U}>)");
        Assert.IsFalse(errors.Any(error => error.Contains("newcallback-shapes", StringComparison.Ordinal)),
            "the generated registrations must compile: " + string.Join("; ", errors));
    }

    [TestMethod]
    public void AGenericPointerMethodValueRegistersItsType()
    {
        // `w.wndProc` with `w` a `*window[int]`: the method is declared `wndProc<T>(this ref window<T> w, ...)`,
        // so it is matched by definition and reduced on the constructed box, leaving no type parameter in its type.
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public readonly struct msgW { }

            public static partial class main_package
            {
                public partial struct window<T> { }

                internal static uintptr wndProc<T>(this ref window<T> w, msgW m) => default;

                internal static void main()
                {
                    ж<window<int>> w = null!;
                    syscall_package.NewCallback(w.wndProc);
                }
            }
            """);

        Assert.IsNotNull(generated);
        StringAssert.Contains(generated, $"Register<global::go.msgW, {U}>(typeof(global::System.Func<global::go.msgW, {U}>)");
        Assert.IsFalse(errors.Any(error => error.Contains("newcallback-shapes", StringComparison.Ordinal)),
            "the generated registrations must compile: " + string.Join("; ", errors));
    }

    [TestMethod]
    public void APointerInTheSignatureIsLeftUnregistered()
    {
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public ref struct span { }

            file delegate nuint fileLocal(nuint p);

            file static class holder
            {
                public delegate nuint nested(nuint p);
            }

            public static unsafe partial class main_package
            {
                private static nuint raw(void* p) => default;
                private static nuint byFunction(delegate* unmanaged<void> p) => default;
                private static nuint bySpan(span s) => default;

                internal static void main()
                {
                    syscall_package.NewCallback((System.Func<nint, nuint>)(p => default));
                    syscall_package.NewCallback(raw);
                    syscall_package.NewCallback(byFunction);
                    syscall_package.NewCallback(bySpan);
                    syscall_package.NewCallback((fileLocal)(p => p));
                    syscall_package.NewCallback((holder.nested)(p => p));
                }
            }
            """);

        AssertCompiles(errors);
        Assert.IsNotNull(generated, "the nint shape still registers");
        Assert.IsFalse(generated.Contains("void*", StringComparison.Ordinal) || generated.Contains("delegate*", StringComparison.Ordinal),
            "a pointer or function-pointer type is never a registration's type argument: " + generated);
        Assert.IsFalse(
            generated.Contains("span", StringComparison.Ordinal) || generated.Contains("fileLocal", StringComparison.Ordinal) ||
            generated.Contains("nested", StringComparison.Ordinal),
            "a ref-like or file-local type, or one nested in a file-local type, is never named: " + generated);
    }

    [TestMethod]
    public void ShapesThatCannotBeNamedAreLeftUnregistered()
    {
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private delegate uintptr byRef(ref uintptr p);

                internal static uintptr reg<T>(System.Func<T, uintptr> f) => syscall_package.NewCallback(f);

                internal static void main()
                {
                    syscall_package.NewCallback((ref uintptr p) => p);
                    other.call();
                }
            }

            internal static class other
            {
                private delegate uintptr hidden(uintptr p);

                internal static void call() => syscall_package.NewCallback((hidden)(p => p));
            }
            """);

        AssertCompiles(errors);
        Assert.IsNull(generated, "a type parameter, a compiler-made type and an inaccessible type register nothing: " +
                                 generated);
    }

    // A Go pointer is a .NET object, so the library makes it from the word Windows passes. Native AOT has the conversion
    // of a pointee type only where it is named. A pointer to an array is left out: the library refuses it (J416).
    [TestMethod]
    public void EachPointeeOfACallbackRegistersItsConversion()
    {
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            using syscall = syscall_package;

            public static partial class main_package
            {
                internal partial struct pair { public uint a; }
                [GoType("ж<pair>")] internal partial struct pairPtr;
                [GoType("ж<array<byte>>")] internal partial struct bytesPtr;

                // go2cs-gen writes these in the part it generates.
                partial struct pairPtr
                {
                    public static implicit operator pairPtr(uintptr value) => default;
                    public static implicit operator uintptr(pairPtr value) => default;
                }

                internal static void main()
                {
                    syscall.NewCallback(uintptr (ж<pair> p, uintptr q) => q);
                    syscall.NewCallback(ж<ushort> (uintptr q, ж<pair> p) => null!);
                    syscall.NewCallback(uintptr (ж<array<byte>> p) => default);
                    syscall.NewCallback(uintptr (pairPtr p) => default);
                    syscall.NewCallback(uintptr (bytesPtr p) => default);
                }
            }
            """);

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        string[] pointers = [.. generated.Split('\n').Where(line => line.Contains("GoNewCallbackShapes.Pointer(")).Select(line => line.Trim())];
        CollectionAssert.AreEquivalent(new[]
        {
            Conversion("global::go.main_package.pairPtr"),
            Conversion("global::go.ж<global::go.main_package.pair>"),
            Conversion("global::go.ж<global::System.UInt16>")
        }, pointers, string.Join("\r\n", pointers));

        static string Conversion(string type) =>
            $"global::go.syscall_package.GoNewCallbackShapes.Pointer(static word => ({type})(global::go.uintptr)word, static ({type} value) => (global::go.uintptr)value);";
    }

    // The packages of 1.26.12.1 and earlier have GoNewCallbackShapes without Pointer.
    [TestMethod]
    public void ASyscallWithoutPointerConversionsGetsNoCallOfThem()
    {
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                internal static void main() => syscall_package.NewCallback(uintptr (ж<uint> p) => default);
            }
            """, SyscallStub.Replace("public static void Pointer<P>(System.Func<nuint, P> from, System.Func<P, nuint> to) { }", ""));

        Assert.IsNotNull(generated);
        AssertCompiles(errors);
        Assert.IsFalse(generated.Contains("Shapes.Pointer", StringComparison.Ordinal), generated);
    }

    [TestMethod]
    public void AnOlderSyscallGetsNothing()
    {
        (string? generated, string[] errors) = Run(
            """
            namespace go;

            public static partial class main_package
            {
                private static uintptr add1(uintptr p) => p;

                internal static void main() => syscall_package.NewCallback(add1);
            }
            """, OlderSyscallStub);

        AssertCompiles(errors);
        Assert.IsNull(generated, "a syscall without GoNewCallbackShapes must not get calls it cannot bind");
    }
}
