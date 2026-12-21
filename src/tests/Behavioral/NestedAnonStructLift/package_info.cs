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
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "holder_f")]
[assembly: GoDynamicTypeLift("7374727563747b4220696e747d", "aliasᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4220737472696e677d", "main_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4320696e747d", "globalᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4420696e747d", "main_lf")]
[assembly: GoDynamicTypeLift("7374727563747b4520696e747d", "takes_cb")]
[assembly: GoDynamicTypeLift("7374727563747b4520737472696e677d", "main_p")]
[assembly: GoDynamicTypeLift("7374727563747b4620696e747d", "ret_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4720696e747d", "main_lc")]
[assembly: GoDynamicTypeLift("7374727563747b4820696e747d", "main_lcᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4920696e747d", "main_type")]
[assembly: GoDynamicTypeLift("7374727563747b4a20696e747d", "main_lv")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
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
[assembly: GoPositionMap("NestedAnonStructLift.go", "NestedAnonStructLift.cs", "AB4yguaCpqCksAAnDoSCloKWgpaCgoKWlpaCgoKCgpaCloKWgoKC", "30-30:1;44-44:1;48-48:2;52-52:3;57-57:4;62-62:5;69-69:6;72-72:7;84-84:8")]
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
    internal partial struct aliasᴛ1 {}
    internal partial struct globalᴛ1 {}
    internal partial struct holder {}
    internal partial struct holder_f {}
    internal partial struct main_func_s {}
    internal partial struct main_lc {}
    internal partial struct main_lcᴛ1 {}
    internal partial struct main_lf {}
    internal partial struct main_lv {}
    internal partial struct main_p {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    [GoValueClone("a", "b")] internal partial struct pair<A, B> {}
    internal partial struct ret_R0 {}
    internal partial struct takes_cb {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
