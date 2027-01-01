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
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220696e747d", "Local_s")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<@file, go.MethodsWithUnnamedTypes.lib_package.Walk_func_c>(Pointer = true)]
[assembly: GoImplement<files, go.MethodsWithUnnamedTypes.lib_package.Walker>(Pointer = true)]
[assembly: GoImplement<go.MethodsWithUnnamedTypes.lib_package.List, go.MethodsWithUnnamedTypes.lib_package.Backend_x>]
[assembly: GoImplement<go.MethodsWithUnnamedTypes.lib_package.List, go.MethodsWithUnnamedTypes.lib_package.Backend_xᴛ1>]
[assembly: GoImplement<io_package.ReadCloser, go.MethodsWithUnnamedTypes.lib_package.Walk_func_c>]
[assembly: GoImplement<own, Local>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(files))]
[assembly: GoFieldAccess(typeof(go.MethodsWithUnnamedTypes.lib_package.Pair<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABIiwpiClJSCgoLmgoiCgpQADBSCAAkQgICkgoKUpoKCgoKCsoKCgoLSgoKC", "18-26:1;34-43:1", "", "42=Add/1/1/9")]
// </GoSourcePositionMaps>

namespace go;

using go.MethodsWithUnnamedTypes;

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
    internal partial struct @file {}
    internal partial struct files {}
    internal partial struct own {}
    public partial interface Local {}
    [GoTypeArgs("T")] [GoValueClone("V")] public partial struct Box<T, TΔBackend> {}
    public partial struct Local_s {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸMethodsWithUnnamedTypesꓸlib() => builtin.initPackage(typeof(MethodsWithUnnamedTypes.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface libꓸBackendΔshape<T> { static abstract nint Add(T self, MethodsWithUnnamedTypes.lib_package.Backend_m k, params global::go.variadic<MethodsWithUnnamedTypes.lib_package.Backend_m> more); static abstract nint Each(T self, Func<MethodsWithUnnamedTypes.lib_package.Each_f, nint> f); static abstract MethodsWithUnnamedTypes.lib_package.Backend_y Grow(T self, MethodsWithUnnamedTypes.lib_package.Backend_x x); static abstract @string Name(T self); static abstract nint Nest(T self, MethodsWithUnnamedTypes.lib_package.Backend_xᴛ1 x); static abstract (slice<MethodsWithUnnamedTypes.lib_package.Backend_r>, map<@string, ж<MethodsWithUnnamedTypes.lib_package.Backend_m>>) Rows(T self, nint n); }
    public readonly partial struct libꓸBackendΔshapeOf<T> : libꓸBackendΔshape<T> where T : MethodsWithUnnamedTypes.lib_package.Backend { public static nint Add(T self, MethodsWithUnnamedTypes.lib_package.Backend_m k, params global::go.variadic<MethodsWithUnnamedTypes.lib_package.Backend_m> more) => self.Add(k, more); public static nint Each(T self, Func<MethodsWithUnnamedTypes.lib_package.Each_f, nint> f) => self.Each(f); public static MethodsWithUnnamedTypes.lib_package.Backend_y Grow(T self, MethodsWithUnnamedTypes.lib_package.Backend_x x) => self.Grow(x); public static @string Name(T self) => self.Name(); public static nint Nest(T self, MethodsWithUnnamedTypes.lib_package.Backend_xᴛ1 x) => self.Nest(x); public static (slice<MethodsWithUnnamedTypes.lib_package.Backend_r>, map<@string, ж<MethodsWithUnnamedTypes.lib_package.Backend_m>>) Rows(T self, nint n) => self.Rows(n); }
    public readonly partial struct libꓸImplжlibꓸBackendΔshape : libꓸBackendΔshape<ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl>> { public static nint Add(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self, global::go.MethodsWithUnnamedTypes.lib_package.Backend_m k, params global::go.variadic<global::go.MethodsWithUnnamedTypes.lib_package.Backend_m> more) => self.Add(k, more); public static nint Each(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self, Func<global::go.MethodsWithUnnamedTypes.lib_package.Each_f, nint> f) => self.Each(f); public static global::go.MethodsWithUnnamedTypes.lib_package.Backend_y Grow(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self, global::go.MethodsWithUnnamedTypes.lib_package.Backend_x x) => self.Grow(x); public static @string Name(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self) => self.Name(); public static nint Nest(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self, global::go.MethodsWithUnnamedTypes.lib_package.Backend_xᴛ1 x) => self.Nest(x); public static (slice<global::go.MethodsWithUnnamedTypes.lib_package.Backend_r>, map<@string, ж<global::go.MethodsWithUnnamedTypes.lib_package.Backend_m>>) Rows(ж<global::go.MethodsWithUnnamedTypes.lib_package.Impl> self, nint n) => self.Rows(n); }
    // </ShapeWitnesses>
}
