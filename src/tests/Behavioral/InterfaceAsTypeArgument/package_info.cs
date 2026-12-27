// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.main_package;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "remaining_R")]
[assembly: GoDynamicTypeLift("696e746572666163657b696f2e5265616465727d", "readAll_R")]
[assembly: GoInlineConstraintLift("readAll", 0, "readAll_R")]
[assembly: GoInlineConstraintLift("remaining", 0, "remaining_R")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<count, TraceSink>]
[assembly: GoImplement<count, go.InterfaceAsTypeArgument.proxysink_package.Backend<@string>>]
[assembly: GoImplement<io_package.Reader, readAll_R>]
[assembly: GoImplement<sized, readAll_R>]
[assembly: GoImplement<sized, remaining_R>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, sized>(Pointer = true)]
[assembly: GoImplement<trace, TraceSink>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(sink<,,>))]
[assembly: GoFieldAccess(typeof(trace))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABUouJTCgoKUptKClPjCggAMEJAACA7AgOSClIKCgpSCgICkgoKClIKCgpSCgoKClIKCgoKUgoKCgpSAkoI=", "64-64:1;69-69:2;70-70:3;73-73:4;84-84:5;100-100:6", "", "", "", "142:40,143:9")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface readAll_R {}
    internal partial interface remaining_R {}
    internal partial interface sized {}
    internal partial struct count {}
    [GoTypeArgs("T", "S")] [GoValueClone("s")] internal partial struct sink<T, S, SΔBackend> {}
    internal partial struct trace {}
    public partial interface TraceSink {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸInterfaceAsTypeArgumentꓸerrsink() => builtin.initPackage(typeof(InterfaceAsTypeArgument.errsink_package));
    [GoInit] internal static void initᴛᴛimportꓸInterfaceAsTypeArgumentꓸproxysink() => builtin.initPackage(typeof(InterfaceAsTypeArgument.proxysink_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface readAll_RΔshape<T> { static abstract (nint, error) Read(T self, slice<byte> p); }
    internal interface remaining_RΔshape<T> { static abstract nint Len(T self); }
    internal readonly partial struct readAll_RΔshapeDyn<T> : readAll_RΔshape<T> { static global::System.Func<T, slice<byte>, (nint, error)> ᴛRead; public static (nint, error) Read(T self, slice<byte> p) => global::go.golib.GoShapeWitness.Bind(ref ᴛRead, typeof(T), "Read")(self, p); }
    internal readonly partial struct readAll_RΔshapeOf<T> : readAll_RΔshape<T> where T : readAll_R { public static (nint, error) Read(T self, slice<byte> p) => self.Read(p); }
    internal readonly partial struct remaining_RΔshapeDyn<T> : remaining_RΔshape<T> { static global::System.Func<T, nint> ᴛLen; public static nint Len(T self) => global::go.golib.GoShapeWitness.Bind(ref ᴛLen, typeof(T), "Len")(self); }
    internal readonly partial struct remaining_RΔshapeOf<T> : remaining_RΔshape<T> where T : remaining_R { public static nint Len(T self) => self.Len(); }
    internal readonly partial struct stringsꓸReaderжreadAll_RΔshape : readAll_RΔshape<ж<global::go.strings_package.Reader>> { public static (nint, error) Read(ж<global::go.strings_package.Reader> self, slice<byte> p) => self.Read(p); }
    internal readonly partial struct traceжproxysinkꓸBackendΔshape : proxysinkꓸBackendΔshape<ж<trace>, @string> { public static void Put(ж<trace> self, context_package.Context p0, @string p1) => self.Put(p0, p1); }
    public interface proxysinkꓸBackendΔshape<TΔself, T> { static abstract void Put(TΔself self, context_package.Context p0, T p1); }
    public readonly partial struct proxysinkꓸBackendΔshapeDyn<TΔself, T> : proxysinkꓸBackendΔshape<TΔself, T> { static global::System.Action<TΔself, context_package.Context, T> ᴛPut; public static void Put(TΔself self, context_package.Context p0, T p1) => global::go.golib.GoShapeWitness.Bind(ref ᴛPut, typeof(TΔself), "Put")(self, p0, p1); }
    public readonly partial struct proxysinkꓸBackendΔshapeOf<TΔself, T> : proxysinkꓸBackendΔshape<TΔself, T> where TΔself : InterfaceAsTypeArgument.proxysink_package.Backend<T> { public static void Put(TΔself self, context_package.Context p0, T p1) => self.Put(p0, p1); }
    // </ShapeWitnesses>
}
