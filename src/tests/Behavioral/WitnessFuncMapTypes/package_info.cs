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
global using geomꓸPoint = go.WitnessFuncMapTypes.geom_package.Pointᴛ1;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<go.WitnessFuncMapTypes.mem_package.Moving, go.WitnessFuncMapTypes.store_package.Surface>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.WitnessFuncMapTypes.mem_package.Moving))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ACI6woKC/JSCgqaCpoKCgqaCgpSCgoKCgpSClIKCkpCSgoaGlJSCkpSCgramgoKCgoKCyIKCgpKSkqaCgoKUgoKCgg==", "30-33:1;46-46:1;56-56:1;64-64:2;72-72:3;74-76:4;77-79:5;80-80:6;85-87:7;88-91:8;90-90:8.1;93-93:9;99-103:1")]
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
    internal partial struct memory {}
    public partial interface Repository {}
    [GoTypeArgs("R")] [GoValueClone("repo")] public partial struct Service<R, RΔRepository> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸWitnessFuncMapTypesꓸloc() => builtin.initPackage(typeof(WitnessFuncMapTypes.loc_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessFuncMapTypesꓸmem() => builtin.initPackage(typeof(WitnessFuncMapTypes.mem_package));
    [GoInit] internal static void initᴛᴛimportꓸWitnessFuncMapTypesꓸstore() => builtin.initPackage(typeof(WitnessFuncMapTypes.store_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal readonly partial struct memoryжRepositoryΔshape : RepositoryΔshape<ж<memory>> { public static @string Name(ж<memory> self) => self.Name(); public static map<@string, Func<context_package.Context, error>> Steps(ж<memory> self) => self.Steps(); public static error WithTx(ж<memory> self, context_package.Context ctx, Func<context_package.Context, error> fn) => self.WithTx(ctx, fn); }
    public interface RepositoryΔshape<T> { static abstract @string Name(T self); static abstract map<@string, Func<context_package.Context, error>> Steps(T self); static abstract error WithTx(T self, context_package.Context ctx, Func<context_package.Context, error> fn); }
    public readonly partial struct RepositoryΔshapeOf<T> : RepositoryΔshape<T> where T : Repository { public static @string Name(T self) => self.Name(); public static map<@string, Func<context_package.Context, error>> Steps(T self) => self.Steps(); public static error WithTx(T self, context_package.Context ctx, Func<context_package.Context, error> fn) => self.WithTx(ctx, fn); }
    // </ShapeWitnesses>
}
