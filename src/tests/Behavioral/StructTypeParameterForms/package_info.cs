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
[assembly: GoDynamicTypeLift("7374727563747b496e205b325d737472696e677d", "grid_N")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "backTo_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(pt), typeof(M<pt>))]
[assembly: GoImplement<nm, go.StructTypeParameterForms.lib_package.Named_I>]
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<backTo_type, farther_type>]
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("constraints.go", "constraints.cs", "ABUikIKQgpDiquTA8rgABxCQgqIACBCCkJSC4oKigoI=", "58-58:1")]
[assembly: GoPositionMap("elsewhere.go", "elsewhere.cs", "AAkWkIKQwpD0oqaCgoI=")]
[assembly: GoPositionMap("literals.go", "literals.cs", "ACpMAAkEzoKCgoLkyJTCgoKCpMCAgKLAgIDyyIKCgoKCgoKCgpTKgoKCgoKmgoKCgpSUgpKCgpKCgoKigpIAChDCgoKUwoKCgoKUwoKC", "48-48:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABsmwKKQgpCCkJLAopCSwKLAosimgoKCgoKCgqaCgoKCgoKC")]
[assembly: GoPositionMap("moves.go", "moves.cs", "AAgUkILCgoKCgoKkwKKQgpCUgoKSAAcQooLkqKyCkpKSlMqCpoKC")]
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
    internal partial struct @in {}
    internal partial struct anon {}
    internal partial struct anon2 {}
    [GoValueClone("A")] internal partial struct arr_type {}
    internal partial struct backTo_type {}
    [GoValueClone("Value")] internal partial struct board {}
    internal partial struct emb {}
    internal partial struct embedded_type {}
    internal partial struct farther_type {}
    [GoValueClone("Key")] internal partial struct gen<K> {}
    [GoValueClone("Key")] internal partial struct generic_type<K> {}
    [GoValueClone("A")] internal partial struct gr {}
    [GoValueClone("Cells", "N")] internal partial struct grid {}
    [GoValueClone("In")] internal partial struct grid_N {}
    [GoValueClone("Cells", "N")] internal partial struct grids_w {}
    [GoValueClone("In")] internal partial struct inner {}
    [GoValueClone("ΔK")] internal partial struct keyed_type<K> {}
    internal partial struct lits_type {}
    internal partial struct mix {}
    internal partial struct named {}
    internal partial struct named2 {}
    internal partial struct nest {}
    [GoValueClone("ΔT")] internal partial struct nested_type<T> {}
    internal partial struct nm {}
    [GoValueClone("V")] internal partial struct pair<E> {}
    internal partial struct point {}
    [GoValueClone("Cells")] internal partial struct temp {}
    internal partial struct vec {}
    internal partial struct when_type {}
    public partial interface M<ΔT> {}
    [GoValueClone("Cells")] public partial struct cells {}
    public partial struct pt {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸStructTypeParameterFormsꓸlib() => builtin.initPackage(typeof(StructTypeParameterForms.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
