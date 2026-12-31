// EscapeRegistryGeneratorTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Linq;
using System.Text.RegularExpressions;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Guards the generated escape registry (trim stage 3c-2b(iii)): every CLOSED container a package converts to an
/// interface, or reaches through a converted value's fields or a pointer's target, is registered with golib's GoTypeOps;
/// a container that never escapes is not, and an open one (inside generic code) cannot be. A container the registry
/// misses is one reflect.New / Zero(*C) cannot serve under Native AOT (row G's container probe, measured). The fixture's
/// seven shapes: direct to object, via any, via a struct field, a private element type, via a pointer's target, never
/// escaping (absent), open generic (absent).
/// </summary>
[TestClass]
public class EscapeRegistryGeneratorTests
{
    private const string Path = @"C:\go2cs\src\core\etest\etest.cs";

    private const string Package =
        """
        namespace go;

        [GoPackage("etest")]
        public static partial class etest_package
        {
            partial struct Holder { internal slice<@string> names; internal map<@string, nint> counts; }

            private partial struct Secret { internal nint x; }

            internal static void Use()
            {
                object direct = default(slice<nint>);
                any viaAny = default(array<byte>);
                object viaField = default(Holder);
                object privateElement = default(slice<Secret>);
                object viaPointer = default(ж<channel<int>>);
                channel<bool> local = default;
                _ = local;
            }

            internal static object Generic<T>(slice<T> s) => s;
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static (string[] registered, Compilation output) Run()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("etest",
            [CSharpSyntaxTree.ParseText(Package, options, path: Path), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\etest\obj\etest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new EscapeRegistryGenerator()).WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string[] registered = output.SyntaxTrees.Select(tree => WalkedPart(tree.ToString()))
            .SelectMany(source => Regex.Matches(source, @"global::go\.GoTypeOps\.Register\(global::go\.GoTypeOps<(.+)>\.Instance\);").Select(match => match.Groups[1].Value))
            .OrderBy(name => name, StringComparer.Ordinal).ToArray();

        return (registered, output);
    }

    [TestMethod]
    public void EveryEscapingClosedContainerIsRegistered()
    {
        (string[] registered, Compilation output) = Run();

        string[] expected =
        [
            "global::go.array<byte>",                                  // converted to any
            "global::go.channel<int>",                                 // reached through a pointer's target
            "global::go.map<global::go.@string, nint>",                // reached through a converted struct's field
            "global::go.slice<global::go.@string>",                    // reached through a converted struct's field
            "global::go.slice<global::go.etest_package.Secret>",       // a private element: registered inside the package class
            "global::go.slice<nint>",                                  // converted to object
        ];

        CollectionAssert.AreEqual(expected.OrderBy(name => name, StringComparer.Ordinal).ToArray(), registered, "registered: " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("channel<bool>")), "a container that never escapes is not registered");
        Assert.IsFalse(registered.Any(name => name.Contains("<T>")), "an open container cannot be registered");

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();
        Assert.AreEqual(0, errors.Length, "the registry binds: " + string.Join("; ", errors.Take(3)));
    }

    // The containers a library makes from a value's type with reflect.SliceOf, ArrayOf and MapOf (issue 163), one step only:
    // a map's keys as a slice name no array of them.
    [TestMethod]
    [DataRow("a slice", "object x = default(slice<uint>);", "array<uint>")]
    [DataRow("an array", "object x = default(array<uint>);", "slice<uint>")]
    [DataRow("a slice of slices", "object x = default(slice<slice<uint>>);", "array<slice<uint>>", "array<uint>")]
    [DataRow("a map", "object x = default(map<ulong, short>);", "map<ulong, EmptyStruct>", "slice<short>", "slice<ulong>")]
    [DataRow("a map of structs", "object x = default(map<ulong, Point>);", "map<ulong, EmptyStruct>", "slice<P.Point>", "slice<ulong>")]
    [DataRow("a slice of pointers", "object x = default(slice<ж<Point>>);")]
    [DataRow("a map of pointers", "object x = default(map<ж<Point>, any>);", "map<ж<P.Point>, EmptyStruct>")]
    [DataRow("a channel", "object x = default(channel<uint>);")]
    public void TheContainersALibraryBuildsFromATypeAreRegistered(string shape, string statements, params string[] expected)
    {
        (_, string[] generated, Diagnostic[] errors) = RunOn("neighbours", $$"""
            partial struct Point { internal nint x; }

            internal static void Use() { {{statements}} }
            """, null, false);

        string[] names = Registered(generated.Select(source => source[WalkedPart(source).Length..])).Select(name => name.Replace("global::go.neighbours_package.", "P.").Replace("global::go.", "")).ToArray();

        CollectionAssert.AreEqual(expected, names, $"{shape}: {string.Join(", ", names)}");
        Assert.AreEqual(0, errors.Length, "the registry binds: " + string.Join("; ", errors.Take(3)));
    }

    // No generator sees what another wrote, and TypeGenerator writes a struct's constructor and its field references,
    // RecvGenerator a method's pointer twin. A container that reached an interface only through one of them was registered
    // nowhere: json-iterator's Marshal of a `row{"results", []result{...}}` field panicked under Native AOT (2026-12-23).
    // Each shape below has a type of its own; GeneratedSignatures declares what the call needs.
    [TestMethod]
    [DataRow("a literal by position", "var x = new Reply(1, new slice<uint>(1));")]
    [DataRow("a literal by name", "var x = new Reply(Data: new slice<uint>(1));")]
    [DataRow("a literal in a literal", "var x = new Outer(new Reply(1, new slice<uint>(1)), 2);")]
    [DataRow("a pointer to a literal", "var x = Ꮡ(new Reply(1, new slice<uint>(1)));")]
    [DataRow("a target-typed literal in a slice", "var x = slice<Reply>([new(1, new slice<uint>(1))]);")]
    [DataRow("a pointer in a field", "var x = new Reply(1, Ꮡ(new slice<uint>(1)));")]
    [DataRow("a field behind a ref property", "var x = new Embeds(new Item(1), 1, new slice<uint>(1));")]
    [DataRow("a generic struct", "var x = new Box<nint>(1, new slice<uint>(1));")]
    [DataRow("a generic struct over any", "var x = new Box<any>(new slice<uint>(1), 1);")]
    [DataRow("a pointer method", "ж<Item> p = default!; p.put(new slice<uint>(1));")]
    [DataRow("a pointer method's variadic tail", "ж<Item> p = default!; p.puts(1, new slice<uint>(1));")]
    [DataRow("a value method through a pointer", "ж<Item> p = default!; p.with(new slice<uint>(1));")]
    [DataRow("a promoted pointer method", "ж<Embeds> p = default!; p.of(Embeds.ᏑItem).put(new slice<uint>(1));")]
    [DataRow("a pointer method's result", "ж<Item> p = default!; object x = p.items();")]
    [DataRow("a variable of a pointer method's result", "ж<Item> p = default!; var x = p.items(); object y = x;")]
    public void AContainerIsRegisteredThroughWhatTheOtherGeneratorsWrite(string shape, string statements)
    {
        Assert.AreEqual("global::go.slice<uint>", string.Join(", ", RegisteredBy(statements)), shape);
    }

    [TestMethod]
    [DataRow("a field that is no interface", "var x = new Plain(1, new slice<uint>(1));")]
    [DataRow("a parameter that is no interface", "ж<Item> p = default!; p.take(new slice<uint>(1));")]
    [DataRow("a twin source declares itself", "ж<Item> p = default!; p.own(new slice<uint>(1));")]
    public void AContainerThatReachesNoInterfaceIsNotRegistered(string shape, string statements)
    {
        Assert.AreEqual("", string.Join(", ", RegisteredBy(statements)), shape);
    }

    // A table generator writes one string to a line and joins them, thousands deep. The rewriter that declares the signatures
    // went down the initializer one call per level, and the generator failed (CS8785, InsufficientExecutionStackException)
    // for 5,000 of them, so nothing of the package was registered.
    [TestMethod]
    [DataRow("joined strings", "internal static string table = \"\"", " + \"0123\"", ";")]
    [DataRow("a constant of joined strings", "internal const string table = \"\"", " + \"0123\"", ";")]
    [DataRow("joined strings in a property", "internal static string table { get; } = \"\"", " + \"0123\"", ";")]
    [DataRow("elements", "internal static int[] table = [0", ", 1", "];")]
    [DataRow("elements of a slice", "internal static slice<nint> table = new nint[]{0", ", 1", "}.slice();")]
    public void APackageWithAVeryLongInitializerIsRead(string shape, string start, string item, string end)
    {
        string members = start + string.Concat(Enumerable.Repeat("\n" + item, 10_000)) + end + " internal static void Use() { object x = new slice<uint>(1); }";
        string[] registered = [];

        // A build's compiler works on threads of about this size; a test's own thread has several times as much.
        System.Threading.Thread thread = new(() => registered = RunOn("tpkg", members, goTargetOS: null, perOSSource: false).registered, 1024 * 1024);
        thread.Start();
        thread.Join();

        CollectionAssert.Contains(registered, "global::go.slice<uint>", shape);
    }

    // `decode[T]` hands its *T to json.Unmarshal, so the container stands in no conversion of a closed type: it is the
    // type argument of the call. A decode into a struct with a map of slices panicked under Native AOT (2026-12-23).
    [TestMethod]
    [DataRow("the type argument", "decode<slice<uint>>();")]
    [DataRow("a field of the type argument", "decode<Plain>();")]
    [DataRow("a container over the type parameter", "list<uint>();")]
    [DataRow("through another generic function", "both<slice<uint>, bool>();")]
    [DataRow("a type parameter's container handed on", "nested<uint>();")]
    [DataRow("a generic type's method", "Client<slice<uint>> c = default; c.get();")]
    [DataRow("a generic type's method through a pointer", "ж<Client<slice<uint>>> c = default!; c.fetch();")]
    [DataRow("a function value", "Action f = decode<slice<uint>>;")]
    [DataRow("a function that calls itself", "again<slice<uint>>(1);")]
    [DataRow("a type defined over a struct", "decode<Other>();")]
    public void AContainerIsRegisteredThroughAGenericFunction(string shape, string statements)
    {
        Assert.AreEqual("global::go.slice<uint>", string.Join(", ", RegisteredBy(statements)), shape);
    }

    [TestMethod]
    [DataRow("Index", "global::go.map<global::go.@string, global::go.slice<uint>>")]
    [DataRow("Rows", "global::go.slice<global::go.slice<uint>>")]
    [DataRow("Pair", "global::go.array<global::go.slice<uint>>")]
    [DataRow("Queue", "global::go.channel<global::go.slice<uint>>")]
    public void TheContainerATypeIsDefinedOverIsRegisteredWithItsElements(string type, string underlying)
    {
        CollectionAssert.AreEquivalent(new[] { underlying, "global::go.slice<uint>" }, RegisteredBy($"object x = default({type});"));
    }

    [TestMethod]
    public void TheContainerATypeOfAnotherPackageIsDefinedOverIsRegisteredWithItsElements()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation library = CSharpCompilation.Create("olib",
            [CSharpSyntaxTree.ParseText("namespace go; [GoPackage(\"olib\")] public static partial class olib_package { [GoType(\"map[@string, slice<uint>]\")] public partial struct Table; }", options),
             CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            References(), new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create([new TypeGenerator()], parseOptions: options).RunGeneratorsAndUpdateCompilation(library, out Compilation output, out _);

        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = output.Emit(image);
        Assert.IsTrue(emitted.Success, string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Take(3)));

        string[] registered = RunOn("lpkg", "internal static void Use() { object x = default(olib_package.Table); }", goTargetOS: null, perOSSource: false, MetadataReference.CreateFromImage(image.ToArray())).registered;
        CollectionAssert.AreEquivalent(new[] { "global::go.map<global::go.@string, global::go.slice<uint>>", "global::go.slice<uint>" }, registered);
    }

    [TestMethod]
    [DataRow("a generic function that converts nothing", "first<slice<uint>>(default);")]
    [DataRow("a type parameter that is not converted", "both<bool, slice<uint>>();")]
    [DataRow("golib's own", "var x = append(default(slice<slice<uint>>), default(slice<uint>));")]
    public void AContainerThatAGenericFunctionKeepsIsNotRegistered(string shape, string statements)
    {
        Assert.AreEqual("", string.Join(", ", RegisteredBy(statements)), shape);
    }

    // `func Decode[T any](s string) (map[string][]T, error)` in another package: its body is not in this compilation, so its
    // own package records the containers over T that it converts. Four such cases panicked under Native AOT (P6, 2026-12-28).
    [TestMethod]
    [DataRow("a map of slices", "mlib_package.Groups<Item>();", "global::go.map<global::go.@string, global::go.slice<Item>> global::go.slice<Item>")]
    [DataRow("a slice", "mlib_package.List<Item>();", "global::go.slice<Item>")]
    [DataRow("a field that is not exported", "mlib_package.Fetch<Item>();", "global::go.channel<global::go.slice<Item>> global::go.slice<Item>")]
    [DataRow("through a function that is not exported", "mlib_package.Both<bool, Item>();", "global::go.slice<Item>")]
    [DataRow("through a function of a third package", "mlib_package.Deep<Item>();", "global::go.array<global::go.slice<Item>> global::go.slice<Item>")]
    [DataRow("a method", "mlib_package.Page<Item> p = default; p.All();", "global::go.channel<global::go.slice<Item>> global::go.slice<Item>")]
    [DataRow("a method through a pointer", "ж<mlib_package.Page<Item>> p = default!; p.All();", "global::go.channel<global::go.slice<Item>> global::go.slice<Item>")]
    [DataRow("a function value", "Action f = mlib_package.List<Item>;", "global::go.slice<Item>")]
    [DataRow("in a generic function of this package", "own<Item>();", "global::go.slice<Item> global::go.slice<global::go.slice<Item>>")]
    [DataRow("the type argument alone", "mlib_package.One<slice<Item>>();", "global::go.slice<Item>")]
    [DataRow("a type of that package", "mlib_package.Shown<Item>();", "global::go.slice<global::go.mlib_package.Row<Item>>")]
    [DataRow("a type of that package that is not exported", "mlib_package.Hidden<Item>();", "")]
    [DataRow("a container that is not converted", "mlib_package.Keep<Item>();", "")]
    public void AContainerIsRegisteredThroughAGenericFunctionOfAnotherPackage(string shape, string statements, string expected)
    {
        MetadataReference deep = EmitGenerated("dlib", "public static void Rows<T>() { array<T> v = default; any x = v; }");

        MetadataReference library = EmitGenerated("mlib",
            """
            partial struct entry<T> { internal T v; }
            public partial struct Page<T> { public nint Next; internal channel<slice<T>> rows; }

            public static void Groups<T>() { ж<map<@string, slice<T>>> v = default!; any x = v; }
            public static void List<T>() => list<T>();
            internal static void list<T>() { any x = default(slice<T>); }
            public static void Both<T, U>() { any x = default(T)!; list<U>(); }
            public static void Fetch<T>() { any x = default(ж<Page<T>>)!; }
            [GoRecv] public static void All<T>(this ref Page<T> p) { any x = p; }
            public static void Deep<T>() => dlib_package.Rows<slice<T>>();
            public static void One<T>() { any x = default(ж<T>)!; }
            public partial struct Row<T> { public T V; }
            public static void Shown<T>() { any x = default(slice<Row<T>>); }
            public static void Hidden<T>() { any x = default(slice<entry<T>>); }
            public static slice<T> Keep<T>() => default;
            """, deep);

        (string[] registered, _, Diagnostic[] errors) = RunOn("lpkg",
            $$"""
            public partial struct Item { internal nint n; }
            internal static void own<T>() => mlib_package.List<slice<T>>();
            internal static void Use() { {{statements}} }
            """, goTargetOS: null, perOSSource: false, library, deep);

        Assert.AreEqual(0, errors.Length, string.Join("; ", errors.Take(3)));
        Assert.AreEqual(expected.Replace("<Item>", "<global::go.lpkg_package.Item>"), string.Join(" ", registered), shape);
    }

    // A package as its build leaves it: with what RecvGenerator and EscapeRegistryGenerator write.
    private static MetadataReference EmitGenerated(string name, string members, params MetadataReference[] references)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation library = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText($"namespace go; [GoPackage(\"{name}\")] public static partial class {name}_package {{ {members} }}", options, path: $"{name}.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            [.. References(), .. references], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create([new RecvGenerator(), new EscapeRegistryGenerator()], parseOptions: options).RunGeneratorsAndUpdateCompilation(library, out Compilation output, out _);

        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = output.Emit(image);
        Assert.IsTrue(emitted.Success, $"{name} compiles: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Take(3)));

        return MetadataReference.CreateFromImage(image.ToArray());
    }

    private static string[] RegisteredBy(string statements) =>
        RunOn("lpkg",
            $$"""
            partial struct Item { internal nint n; }
            partial struct Reply { internal nint Code; internal any Data; }
            partial struct Outer { internal Reply r; internal nint n; }
            partial struct Embeds { internal partial ref Item Item { get; } internal nint Code; internal any Data; }
            partial struct Box<T> { internal T V; internal any Data; }
            partial struct Plain { internal nint Code; internal slice<uint> Data; }

            internal static void put(this ref Item r, any v) { }
            internal static void puts(this ref Item r, nint n, params Span<any> v) { }
            internal static void take(this ref Item r, slice<uint> v) { }
            internal static void own(this ref Item r, any v) { }
            internal static void own(this ж<Item> r, slice<uint> v) { }
            internal static void with(this Item r, any v) { }
            internal static slice<uint> items(this ref Item r) => default;

            partial struct Client<T> { internal @string body; }
            partial struct Index /*map[@string, slice<uint>]*/;
            [GoType("[]slice<uint>")] partial struct Rows;
            partial struct Pair /*[2]slice<uint>*/;
            partial struct Queue /*chan slice<uint>*/;
            partial struct Other /*Plain*/;

            internal static void decode<T>() { ж<T> v = default!; any x = v; }
            internal static void list<T>() { slice<T> v = default; any x = v; }
            internal static void both<T, U>() { U u = default!; decode<T>(); first(u); }
            internal static void nested<T>() => decode<slice<T>>();
            internal static T first<T>(T v) => v;
            internal static void again<T>(nint n) { if (n == 0) decode<T>(); else again<T>(n - 1); }
            internal static void get<T>(this Client<T> c) => decode<T>();
            internal static void fetch<T>(this ref Client<T> c) => decode<T>();

            internal static void Use()
            {
                {{statements}}
            }
            """, goTargetOS: null, perOSSource: false).registered;

    // A variadic func value reflect can hold is called through a trampoline closed over its signature, which Native AOT has
    // only when compiled code names it (golib's GoReflect.VariadicRegistry.cs; the varfunc probe threw NotSupportedException
    // at `reflect.ValueOf(join).Call`, 2026-10-21). The registry names the family of every variadic func type the package
    // converts to an interface or reaches through a converted value, spelled from the delegate's Invoke, so the C# natural
    // type of a method group or lambda registers too. The fixture's shapes: a method group, a lambda, a func field, a
    // pointer's target, a func variable through golib's typed-nil carrier (the varfunc probe's third line), a variadic
    // func in another func's parameters and in its multi-return (all registered, the last with the container beside it);
    // a variadic func that never escapes, a non-variadic func and an open one (absent).
    [TestMethod]
    public void EveryEscapingVariadicFuncSignatureIsRegistered()
    {
        const string package =
            """
            namespace go;

            [GoPackage("vtest")]
            public static partial class vtest_package
            {
                partial struct Holder { internal Funcꓸꓸꓸ<bool, byte, nint> f; }

                internal static @string join(@string sep, params variadic<@string> parts) => sep;

                internal static void Use()
                {
                    object declared = join;
                    any literal = (nint n, params variadic<nint> xs) => n + xs.Length;
                    object viaField = default(Holder);
                    object viaPointer = default(ж<Actionꓸꓸꓸ<int, uint>>);
                    Actionꓸꓸꓸ<short> local = static (params variadic<short> xs) => { };
                    _ = local;
                    object plain = (Func<nint, nint>)(x => x);
                    var held = (byte b, params variadic<byte> bs) => b;
                    object carried = held.OrTypedNilFunc();
                    object stated = global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<channel<uint>, uint>>(static (params variadic<channel<uint>> xs) => 1, typeof(Funcꓸꓸꓸ<global::go.golib.RecvChanᴅ<uint>, uint>));
                    object chans = global::go.golib.DeclaredType.Of(default(slice<channel<ushort>>), typeof(slice<global::go.golib.RecvChanᴅ<ushort>>));
                    object nested = default(Func<Funcꓸꓸꓸ<sbyte, sbyte, sbyte>, (Actionꓸꓸꓸ<long, ulong>, slice<short>)>);
                }

                internal static object Generic<T>(Actionꓸꓸꓸ<T> f) => f;
            }
            """;

        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("vtest",
            [CSharpSyntaxTree.ParseText(package, options, path: @"C:\go2cs\src\core\vtest\vtest.cs"), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\vtest\obj\vtest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new EscapeRegistryGenerator()).WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string[] registered = output.SyntaxTrees.Select(tree => WalkedPart(tree.ToString()))
            .SelectMany(source => Regex.Matches(source, @"global::go\.GoReflect\.(RegisterVariadic\w+<.+>)\(\);").Select(match => match.Groups[1].Value))
            .OrderBy(name => name, StringComparer.Ordinal).ToArray();

        string[] expected =
        [
            "RegisterVariadicAction<int, uint>",                                               // a pointer's target
            "RegisterVariadicFunc<byte, byte, byte>",                                          // through golib's typed-nil carrier (OrTypedNilFunc)
            "RegisterVariadicFunc<global::go.channel<uint>, uint>",                            // with its Go type stated (DeclaredType.Of)
            "RegisterVariadicFunc<bool, byte, nint>",                                          // a converted struct's func field
            "RegisterVariadicFunc<global::go.@string, global::go.@string, global::go.@string>", // a method group (natural type)
            "RegisterVariadicFunc<nint, nint, nint>",                                          // a lambda (natural type)
            "RegisterVariadicFunc<sbyte, sbyte, sbyte>",                                       // a func's parameter
            "RegisterVariadicAction<long, ulong>",                                             // inside a func's multi-return
        ];

        CollectionAssert.AreEqual(expected.OrderBy(name => name, StringComparer.Ordinal).ToArray(), registered, "registered: " + string.Join(", ", registered));
        Assert.IsTrue(output.SyntaxTrees.Any(tree => tree.ToString().Contains("global::go.GoTypeOps.Register(global::go.GoTypeOps<global::go.slice<short>>.Instance);")),
            "a container inside a func's multi-return is walked like any other element");
        Assert.IsTrue(output.SyntaxTrees.Any(tree => tree.ToString().Contains("global::go.GoTypeOps.Register(global::go.GoTypeOps<global::go.slice<global::go.channel<ushort>>>.Instance);")),
            "a container whose Go type is stated is registered as one that is converted to object");

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();
        Assert.AreEqual(0, errors.Length, "the registry binds: " + string.Join("; ", errors.Take(3)));
    }

    // TRAIN T3 (2026-10-10): a *.tests.csproj sets DisableTransitiveProjectReferences, so a type the compilation reaches
    // only through a referenced assembly's field signature can live in an assembly it does not reference -- and a
    // registry line naming it fails to compile (CS0234: go/internal/srcimporter naming go.ast_package, internal/testenv
    // and testing naming go.io_package). Two hops: A references B, B references C, and A sees C's type only through B's
    // field. The registry keeps what A can name and skips the rest (that container falls to golib's fallback: trim
    // stage 3d's boundary under Native AOT, never a wrong answer).
    [TestMethod]
    public void AContainerTheCompilationCannotNameIsNotRegistered()
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        MetadataReference[] platform = [.. References()];

        MetadataReference Emit(string name, string source, params MetadataReference[] references)
        {
            CSharpCompilation library = CSharpCompilation.Create(name,
                [CSharpSyntaxTree.ParseText(source, options), CSharpSyntaxTree.ParseText(TemplateUsings, options)],
                [.. platform, .. references], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

            using System.IO.MemoryStream image = new();
            Microsoft.CodeAnalysis.Emit.EmitResult emitted = library.Emit(image);
            Assert.IsTrue(emitted.Success, $"{name} compiles: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Take(3)));

            return MetadataReference.CreateFromImage(image.ToArray());
        }

        MetadataReference c = Emit("cpkg", "namespace go; [GoPackage(\"cpkg\")] public static partial class cpkg_package { public partial struct Deep { public nint x; } }");
        MetadataReference b = Emit("bpkg", "namespace go; [GoPackage(\"bpkg\")] public static partial class bpkg_package { public partial struct Holder { public slice<cpkg_package.Deep> deep; public slice<nint> nums; } }", c);

        // A references B only, as a tests project with DisableTransitiveProjectReferences does.
        CSharpCompilation a = CSharpCompilation.Create("apkg",
            [CSharpSyntaxTree.ParseText("namespace go; [GoPackage(\"apkg\")] public static partial class apkg_package { internal static object Use() => default(bpkg_package.Holder); }", options, path: @"C:\go2cs\src\core\apkg\apkg.cs"),
             CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            [.. platform, b], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new EscapeRegistryGenerator()).WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(a, out Compilation output, out _);

        string[] registered = output.SyntaxTrees.Select(tree => WalkedPart(tree.ToString()))
            .SelectMany(source => Regex.Matches(source, @"global::go\.GoTypeOps\.Register\(global::go\.GoTypeOps<(.+)>\.Instance\);").Select(match => match.Groups[1].Value))
            .ToArray();

        Diagnostic[] errors = output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray();
        Assert.AreEqual(0, errors.Length, "the registry compiles: " + string.Join("; ", errors.Take(3)));

        CollectionAssert.Contains(registered, "global::go.slice<nint>", "what A can name through B's field is registered");
        Assert.IsFalse(registered.Any(name => name.Contains("cpkg_package")), "a container over C's type, which A cannot name, is not: " + string.Join(", ", registered));
    }

    // the 1.24.13 r6 release rehearsal (2026-10-11): a PLATFORM-NEUTRAL package's registry walked a PER-OS assembly's struct
    // fields and registered go.slice<go.syscall_package.WSABuf>, a type only syscall's windows flavor has, so the neutral
    // assembly differed per OS. A neutral compilation still walks a NEUTRAL foreign struct's fields (N below: coverage
    // kept), but never a per-OS assembly's (P, marked go2cs.PlatformVariant): only a per-OS assembly's fields vary by OS,
    // so the neutral registry is OS-invariant by construction. What it skips falls to golib's fallback: trim stage 3d's
    // boundary under Native AOT, never a wrong answer.
    [TestMethod]
    public void ANeutralPackageDoesNotWalkAPerOSAssemblysFields()
    {
        MetadataReference p = EmitLibrary("ppkg", "[assembly: global::System.Reflection.AssemblyMetadata(\"go2cs.PlatformVariant\", \"true\")] namespace go; [GoPackage(\"ppkg\")] public static partial class ppkg_package { public partial struct OnlyHere { public nint x; } public partial struct Holder { public slice<ppkg_package.OnlyHere> only; } }");
        MetadataReference n = EmitLibrary("npkg", "namespace go; [GoPackage(\"npkg\")] public static partial class npkg_package { public partial struct Inner { public nint x; } public partial struct Holder { public slice<npkg_package.Inner> inner; } }");

        (string[] registered, string[] generated, Diagnostic[] errors) = RunOn("apkg",
            "partial struct Mine { internal slice<ppkg_package.Holder> holders; } internal static object Use() => default(ppkg_package.Holder); internal static object UseN() => default(npkg_package.Holder); internal static object UseMine() => default(Mine);",
            goTargetOS: null, perOSSource: false, p, n);

        Assert.AreEqual(0, errors.Length, "the registry compiles: " + string.Join("; ", errors.Take(3)));
        CollectionAssert.Contains(registered, "global::go.slice<global::go.ppkg_package.Holder>", "a container the package reaches through its OWN field is registered");
        CollectionAssert.Contains(registered, "global::go.slice<global::go.npkg_package.Inner>", "a NEUTRAL foreign struct's fields are still walked");
        Assert.IsFalse(registered.Any(name => name.Contains("OnlyHere")), "a PER-OS foreign struct's fields are not: " + string.Join(", ", registered));
        Assert.IsFalse(generated.Any(source => source.Contains("go2cs.PlatformVariant")), "a neutral package carries no per-OS marker");
    }

    // The marker's source: a compilation is PER-OS exactly when one of its source files sits in <project>/<GoTargetOS>/,
    // the folder the L3 csproj's `$(GoTargetOS)/*.cs` glob compiles (core/Directory.Build.props makes both properties
    // visible to the generator). Such an assembly is stamped go2cs.PlatformVariant, and walks any assembly's fields: its
    // own output is per-OS anyway.
    [TestMethod]
    public void APerOSPackageIsMarkedAndWalksFreely()
    {
        MetadataReference p = EmitLibrary("ppkg", "[assembly: global::System.Reflection.AssemblyMetadata(\"go2cs.PlatformVariant\", \"true\")] namespace go; [GoPackage(\"ppkg\")] public static partial class ppkg_package { public partial struct OnlyHere { public nint x; } public partial struct Holder { public slice<ppkg_package.OnlyHere> only; } }");

        (string[] registered, string[] generated, Diagnostic[] errors) = RunOn("opkg", "internal static object Use() => default(ppkg_package.Holder);", goTargetOS: "linux", perOSSource: true, p);

        Assert.AreEqual(0, errors.Length, "the marker and registry compile: " + string.Join("; ", errors.Take(3)));
        Assert.IsTrue(generated.Any(source => source.Contains("[assembly: global::System.Reflection.AssemblyMetadata(\"go2cs.PlatformVariant\", \"true\")]")), "a per-OS package is stamped");
        CollectionAssert.Contains(registered, "global::go.slice<global::go.ppkg_package.OnlyHere>", "and walks a per-OS assembly's fields");

        (_, string[] neutral, _) = RunOn("opkg", "internal static object Use() => default(ppkg_package.Holder);", goTargetOS: "linux", perOSSource: false, p);
        Assert.IsFalse(neutral.Any(source => source.Contains("go2cs.PlatformVariant")), "the same package with its sources at the project root is neutral");
    }

    // The arch axis (docs/phase4/DESIGN-linux-arm64-flavour.md): with linux/arm64 in the universe a package's platform
    // sources can sit in <GoTargetArch>/ or <GoTargetOS>-<GoTargetArch>/ ALONE (most packages that gain an `amd64/` folder
    // carry no GOOS folder at all). Such a package differs between two flavours exactly as a per-GOOS one does,
    // so it is stamped the same way; a predicate that knew only <GoTargetOS>/ read it neutral, and a neutral package walking
    // its fields would differ between linux/amd64 and linux/arm64. A folder that is no key of THIS build's target is not a
    // platform folder, and a project that does not expose GoTargetArch keeps the GOOS reading.
    [TestMethod]
    public void APackageWhoseOnlyPlatformFolderIsAnArchOrPairKeyIsMarked()
    {
        const string Members = "internal static object Use() => default(slice<nint>);";
        static bool Marked(string[] generated) => generated.Any(source => source.Contains("[assembly: global::System.Reflection.AssemblyMetadata(\"go2cs.PlatformVariant\", \"true\")]"));

        foreach (string folder in (string[])["amd64", "linux-amd64", "linux"])
        {
            (_, string[] generated, Diagnostic[] errors) = RunIn("opkg", Members, "linux", "amd64", folder);

            Assert.AreEqual(0, errors.Length, $"{folder}: the marker and registry compile: " + string.Join("; ", errors.Take(3)));
            Assert.IsTrue(Marked(generated), $"a package whose only platform folder is {folder}/ is stamped at linux/amd64");
        }

        foreach (string folder in (string[])["arm64", "linux-arm64", "windows-amd64", "amd64x", "linux-amd64-extra"])
        {
            (_, string[] generated, _) = RunIn("opkg", Members, "linux", "amd64", folder);
            Assert.IsFalse(Marked(generated), $"{folder}/ is no key of linux/amd64, so its package reads neutral there");
        }

        (_, string[] root, _) = RunIn("opkg", Members, "linux", "amd64", null);
        Assert.IsFalse(Marked(root), "the same package with its sources at the project root is neutral");

        (_, string[] hidden, _) = RunIn("opkg", Members, "linux", null, "amd64");
        Assert.IsFalse(Marked(hidden), "a project that does not expose GoTargetArch has no arch folder to read");
    }

    // The per-OS marker's one lost type (2026-10-11, the six-build count against 0904171759): expvar boxes runtime.MemStats,
    // whose BySize field is array<runtime.MemStats_BySize>; once expvar (neutral) stopped at runtime (per-OS), no registry
    // named it. A per-OS package therefore registers what a referencing compilation reaches through its EXPORTED structs:
    // their public fields, and the public fields of its own structs reached through them -- the metadata view a neutral
    // walk had. Not a non-exported struct, not a non-public field, not a generic struct; and a neutral package, which every
    // walk still reaches, adds nothing.
    [TestMethod]
    public void APerOSPackageRegistersWhatItsExportedStructsReach()
    {
        const string Members =
            "public partial struct Sz { public uint Size; public slice<nint> sizes; } " +
            "public partial struct Stats { public array<Sz> BySize; public Inner inner; internal slice<Sz> hidden; } " +
            "public partial struct Inner { public map<nint, Sz> byKey; internal channel<Sz> notThis; } " +
            "internal partial struct Unexported { public slice<bool> no; } " +
            "public partial struct Gen<T> { public slice<T> open; public slice<byte> closedButGeneric; }";

        (string[] registered, _, Diagnostic[] errors) = RunOn("opkg", Members, goTargetOS: "linux", perOSSource: true);

        Assert.AreEqual(0, errors.Length, "the registry compiles: " + string.Join("; ", errors.Take(3)));
        CollectionAssert.Contains(registered, "global::go.array<global::go.opkg_package.Sz>", "an exported struct's public field");
        CollectionAssert.Contains(registered, "global::go.slice<nint>", "through a container's element type, the element struct's public field");
        CollectionAssert.Contains(registered, "global::go.map<nint, global::go.opkg_package.Sz>", "through a public field of its own struct type");
        Assert.IsFalse(registered.Any(name => name.Contains("slice<global::go.opkg_package.Sz>") || name.Contains("channel<")), "a non-public field is not walked: " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("slice<bool>")), "a non-exported struct is not a root: " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("slice<byte>")), "a generic struct is not a root: " + string.Join(", ", registered));

        (string[] neutral, _, _) = RunOn("opkg", Members, goTargetOS: "linux", perOSSource: false);
        Assert.AreEqual(0, neutral.Length, "a neutral package registers only what it converts: " + string.Join(", ", neutral));
    }

    // Seat #34, gap 1: a struct's operations face (IGoTypeOpsSource) is generated in its OWN compilation, and until
    // 2026-12-09 only when that compilation spelled a pointer to it. A pointer to it spelled in ANOTHER compilation therefore
    // reached golib's dynamic fallback for its operations, which Native AOT cannot run for a value type it never compiled (the
    // AotReflectGaps probe's fmt %v over a nil *lib.Hidden field: "GoTypeOps`1[Hidden] is missing native code"). The walk
    // registers GoTypeOps<X> where it crosses ж<X> for a struct X of another assembly that lacks the face; X with the face
    // is never registered twice (the control), nor is the compilation's own struct (its face is generated beside it), nor a
    // pointer that never reaches an interface.
    [TestMethod]
    public void AForeignStructWithoutTheFaceIsRegisteredWhereItsPointerEscapes()
    {
        MetadataReference f = EmitLibrary("fpkg",
            "namespace go; [GoPackage(\"fpkg\")] public static partial class fpkg_package { " +
            "public partial struct Bare { public nint x; } " +
            "public partial struct Faced : IGoTypeOpsSource { public nint y; IGoTypeOps IGoTypeOpsSource.TypeOps => GoTypeOps<Faced>.Instance; } " +
            "public partial struct Quiet { public nint z; } }");

        (string[] registered, _, Diagnostic[] errors) = RunOn("apkg",
            "partial struct Own { internal nint w; } " +
            "partial struct Holder { public ж<fpkg_package.Bare> bare; public ж<fpkg_package.Faced> faced; public ж<Own> own; } " +
            "internal static object Use() => default(Holder); " +
            "internal static void Local() { ж<fpkg_package.Quiet> quiet = default; _ = quiet; }",
            goTargetOS: null, perOSSource: false, f);

        Assert.AreEqual(0, errors.Length, "the registry compiles: " + string.Join("; ", errors.Take(3)));
        CollectionAssert.Contains(registered, "global::go.fpkg_package.Bare", "a foreign struct without the face, reached through an escaping pointer: " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("Faced")), "a foreign struct WITH the face is not registered again: " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("Own")), "the compilation's own struct is not (its face is generated beside it): " + string.Join(", ", registered));
        Assert.IsFalse(registered.Any(name => name.Contains("Quiet")), "a pointer that never reaches an interface is not: " + string.Join(", ", registered));
    }

    private const string ProjectDirectory = @"C:\go2cs\src\core\opkg";

    private static MetadataReference EmitLibrary(string name, string source, params MetadataReference[] references)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation library = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText(source, options), CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            [.. References(), .. references], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        using System.IO.MemoryStream image = new();
        Microsoft.CodeAnalysis.Emit.EmitResult emitted = library.Emit(image);
        Assert.IsTrue(emitted.Success, $"{name} compiles: " + string.Join("; ", emitted.Diagnostics.Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).Take(3)));

        return MetadataReference.CreateFromImage(image.ToArray());
    }

    // Runs the generator over <name>_package holding `members`. goTargetOS non-null sets the two build properties the
    // generator reads (build_property.GoTargetOS, build_property.MSBuildProjectDirectory = ProjectDirectory); perOSSource
    // places the package's source file in ProjectDirectory/<goTargetOS>/ instead of ProjectDirectory/.
    private static (string[] registered, string[] generated, Diagnostic[] errors) RunOn(string name, string members, string? goTargetOS, bool perOSSource, params MetadataReference[] references) =>
        RunIn(name, members, goTargetOS, null, perOSSource ? goTargetOS : null, references);

    private static string[] Registered(IEnumerable<string> sources) =>
        [.. sources.SelectMany(source => Regex.Matches(source, @"global::go\.GoTypeOps\.Register\(global::go\.GoTypeOps<(.+)>\.Instance\);").Select(match => match.Groups[1].Value))];

    // A registry names what the walk found, then what a library builds from it (NeighbourTypes). Every test here but one asks
    // for the first part.
    private static string WalkedPart(string source) => source.Split(EscapeRegistryGenerator.NeighboursComment)[0];

    // RunOn with the arch axis: goTargetArch non-null also sets build_property.GoTargetArch, and folder non-null places the
    // package's source file in ProjectDirectory/<folder>/ (null: at the project root).
    private static (string[] registered, string[] generated, Diagnostic[] errors) RunIn(string name, string members, string? goTargetOS, string? goTargetArch, string? folder, params MetadataReference[] references)
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);
        string path = folder is not null ? $@"{ProjectDirectory}\{folder}\{name}.cs" : $@"{ProjectDirectory}\{name}.cs";

        CSharpCompilation compilation = CSharpCompilation.Create(name,
            [CSharpSyntaxTree.ParseText($"namespace go; [GoPackage(\"{name}\")] public static partial class {name}_package {{ {members} }}", options, path: path),
             CSharpSyntaxTree.ParseText(TemplateUsings, options)],
            [.. References(), .. references], new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        Dictionary<string, string> properties = goTargetOS is null ? [] : new()
        {
            ["build_property.GoTargetOS"] = goTargetOS,
            ["build_property.MSBuildProjectDirectory"] = ProjectDirectory
        };

        if (goTargetOS is not null && goTargetArch is not null)
            properties["build_property.GoTargetArch"] = goTargetArch;

        CSharpGeneratorDriver.Create([new EscapeRegistryGenerator()], parseOptions: options, optionsProvider: new BuildProperties(properties))
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        string[] generated = [.. output.SyntaxTrees.Skip(compilation.SyntaxTrees.Length).Select(tree => tree.ToString())];
        string[] registered = Registered(generated.Select(WalkedPart));

        return (registered, generated, output.GetDiagnostics().Where(diagnostic => diagnostic.Severity == DiagnosticSeverity.Error).ToArray());
    }

    private sealed class BuildProperties(Dictionary<string, string> properties) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptionsProvider
    {
        private readonly Options m_global = new(properties);

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GlobalOptions => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(SyntaxTree tree) => m_global;

        public override Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions GetOptions(AdditionalText textFile) => m_global;

        private sealed class Options(Dictionary<string, string> values) : Microsoft.CodeAnalysis.Diagnostics.AnalyzerConfigOptions
        {
            public override bool TryGetValue(string key, [System.Diagnostics.CodeAnalysis.NotNullWhen(true)] out string? value) => values.TryGetValue(key, out value);
        }
    }
}
