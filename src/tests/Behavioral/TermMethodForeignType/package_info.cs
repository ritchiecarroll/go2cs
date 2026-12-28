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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b2074696d652e4475726174696f6e207c2074696d652e4d6f6e74687d", "inPlace_T")]
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b207e696e7436347d", "forward_T")]
[assembly: GoInlineConstraintLift("column", 0, "inPlace_T")]
[assembly: GoInlineConstraintLift("forward", 0, "forward_T")]
[assembly: GoInlineConstraintLift("inPlace", 0, "inPlace_T")]
[assembly: GoInlineConstraintLift("run", 0, "run_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(own), typeof(go.TermMethodForeignType.lib_package.counted<own>))]
[assembly: GoImplement(typeof(wait), typeof(Stringish<wait>))]
[assembly: GoImplement(typeof(wait), typeof(forward_T<wait>))]
[assembly: GoImplement<go.TermMethodForeignType.lib_package.Dec128Builder, go.TermMethodForeignType.lib_package.Builder>(Pointer = true)]
[assembly: GoImplement<go.TermMethodForeignType.lib_package.Dec128Builder, go.TermMethodForeignType.lib_package.Builder>]
[assembly: GoImplement<own, run_T<own>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAweuJSU/qD0uAAJEKD0yAAKBvyClIKCgpSClIKCgqaCgpSClIKC5IKUgoKmgoKUgpSCkg==")]
// </GoSourcePositionMaps>

namespace go;

using go.TermMethodForeignType;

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
    internal partial interface forward_T<ΔT> {}
    internal partial interface inPlace_T<ΔT> {}
    internal partial interface run_T<T> {}
    [GoTypeArgs("T")] internal partial struct column<T, TΔinPlace_T> {}
    internal partial struct own {}
    internal partial struct wait {}
    public partial interface Stringish<ΔT> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸTermMethodForeignTypeꓸkinds() => builtin.initPackage(typeof(TermMethodForeignType.kinds_package));
    [GoInit] internal static void initᴛᴛimportꓸTermMethodForeignTypeꓸlib() => builtin.initPackage(typeof(TermMethodForeignType.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    internal interface forward_TΔshape<T> { static abstract @string String(T self); }
    internal interface inPlace_TΔshape<T> { static abstract @string String(T self); }
    internal interface run_TΔshape<TΔself, T> { static abstract nint Count(TΔself self); static abstract @string Name(TΔself self); static abstract T Next(TΔself self, T p0); }
    internal readonly partial struct forward_TΔshapeOf<T> : forward_TΔshape<T> where T : forward_T<T> { public static @string String(T self) => self.String(); }
    internal readonly partial struct inPlace_TΔshapeOf<T> : inPlace_TΔshape<T> where T : inPlace_T<T> { public static @string String(T self) => self.String(); }
    internal readonly partial struct kindsꓸKᴠrun_TΔshape : run_TΔshape<global::go.TermMethodForeignType.kinds_package.K, global::go.TermMethodForeignType.kinds_package.K> { public static nint Count(global::go.TermMethodForeignType.kinds_package.K self) => self.Count(); public static @string Name(global::go.TermMethodForeignType.kinds_package.K self) => self.Name(); public static global::go.TermMethodForeignType.kinds_package.K Next(global::go.TermMethodForeignType.kinds_package.K self, global::go.TermMethodForeignType.kinds_package.K p0) => self.Next(p0); }
    internal readonly partial struct run_TΔshapeOf<TΔself, T> : run_TΔshape<TΔself, T> where TΔself : run_T<T> { public static nint Count(TΔself self) => self.Count(); public static @string Name(TΔself self) => self.Name(); public static T Next(TΔself self, T p0) => self.Next(p0); }
    internal readonly partial struct timeꓸDurationᴠforward_TΔshape : forward_TΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    internal readonly partial struct timeꓸDurationᴠinPlace_TΔshape : inPlace_TΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    internal readonly partial struct timeꓸMonthᴠinPlace_TΔshape : inPlace_TΔshape<global::go.time_package.Month> { public static @string String(global::go.time_package.Month self) => self.String(); }
    public interface StringishΔshape<T> { static abstract @string String(T self); }
    public readonly partial struct StringishΔshapeOf<T> : StringishΔshape<T> where T : Stringish<T> { public static @string String(T self) => self.String(); }
    public readonly partial struct timeꓸDurationᴠStringishΔshape : StringishΔshape<global::go.time_package.Duration> { public static @string String(global::go.time_package.Duration self) => self.String(); }
    // </ShapeWitnesses>
}
