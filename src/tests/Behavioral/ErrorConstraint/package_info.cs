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
[assembly: GoDynamicTypeLift("696e746572666163657b556e777261702829206572726f723b206572726f727d", "both_B")]
[assembly: GoInlineConstraintLift("both", 1, "both_B")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<APIError, both_B>(ConstraintProxy = true)]
[assembly: GoImplement<APIError, error>(Pointer = true)]
[assembly: GoImplement<APIError, go.error>(ConstraintProxy = true)]
[assembly: GoImplement<Code, error>]
[assembly: GoImplement<Emb, error>(Promoted = true)]
[assembly: GoImplement<Emb, error>]
[assembly: GoImplement<Wrapped, error>]
[assembly: GoImplement<Wrapped, go.error>(ConstraintProxy = true)]
[assembly: GoImplement<go.ErrorConstraint.lib_package.LibErr, go.error>(ConstraintProxy = true)]
[assembly: GoImplement<go.io.fs_package.PathError, go.error>(ConstraintProxy = true)]
[assembly: GoImplement<printer, Handler<ж<APIError>>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.ErrorConstraint.lib.mid_package.Holder<,,>))]
[assembly: GoFieldAccess(typeof(go.ErrorConstraint.lib_package.Box<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABIeooKUprgACQyigqbCgqbCgqbApKCklJTAgAAIBNimwoKUAAkQwoKUAAoOoKTApKKAkqaCgoKQkoKAkoKCgoKCgoKClIKCgoKCkoKCgoKCgoKCgg==", "92-92:1;99-99:1;101-101:2", "", "", "", "163:49,164:9")]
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
    internal partial interface both_B {}
    [GoTypeArgs("E")] [GoValueClone("e")] internal partial struct list<E, EΔerror> {}
    internal partial struct printer {}
    public partial interface Handler<E> {}
    public partial struct APIError {}
    public partial struct Code {}
    public partial struct Emb {}
    public partial struct Wrapped {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸErrorConstraintꓸlib() => builtin.initPackage(typeof(ErrorConstraint.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸErrorConstraintꓸlibꓸmid() => builtin.initPackage(typeof(ErrorConstraint.lib.mid_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface errorΔshape<T> { static abstract @string Error(T self); }
    public readonly partial struct APIErrorжerrorΔshape : errorΔshape<ж<APIError>> { public static @string Error(ж<APIError> self) => self.Error(); }
    public readonly partial struct errorΔshapeOf<T> : errorΔshape<T> where T : error { public static @string Error(T self) => self.Error(); }
    // </ShapeWitnesses>
}
