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
global using overꓸToken = object;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4572726f72282920287331205072656465636c61726564547970654e616d65732e666d74537472696e67297d", "std_r_err")]
[assembly: GoDynamicTypeLift("696e746572666163657b4661696c282920696e747d", "foreign_type")]
[assembly: GoDynamicTypeLift("7374727563747b65727220696e746572666163657b4572726f72282920287331205072656465636c61726564547970654e616d65732e666d74537472696e67297d7d", "std_r")]
[assembly: GoDynamicTypeLift("7374727563747b73205072656465636c61726564547970654e616d65732e737472696e677d", "rec_an")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<mk, maker>]
[assembly: GoImplement<rec, Δerror>(Promoted = true)]
[assembly: GoImplement<rec, Δerror>]
[assembly: GoImplement<text, Δerror>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.PredeclaredTypeNames.lib_package.Δfloat64<>))]
[assembly: GoFieldAccess(typeof(go.PredeclaredTypeNames.lib_package.Δint64))]
[assembly: GoFieldAccess(typeof(Δbyte))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("foreign.go", "foreign.cs", "AA0YoAAKBoKCgoKC8oKCgoKCgtKCkJKCgoKCgvKCgsKAooCAgJKCgoKCgoKUoA==", "29-29:1;39-39:2;40-40:3;49-49:1", "", "", "", "78:43,79:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AA4UpLiygpSmgoCSAAoGpvqCgoKCgoKCgpCSkpKCkoKCgoKCgoKCggAJAoKCgoKCgoKCgoKCgoKkkoKKgpKCgoKCgoKCgoK0tLS0xLaCgoKAkoKC", "24-24:1;44-44:1;74-74:2;82-82:3;108-108:4", "", "", "", "33:41,34:9,156:82,157:9")]
[assembly: GoPositionMap("over.go", "over.cs", "AAgUgoKCgvKCgoI=")]
[assembly: GoPositionMap("types.go", "types.cs", "ABUegpKAgAAiOoKQgqI=")]
// </GoSourcePositionMaps>

namespace go;

[GoTestMatchingConsoleOutput]
[GoPackage("main")]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface foreign_type {}
    internal partial interface maker {}
    internal partial interface std_r_err {}
    internal partial interface Δerror {}
    internal partial struct back {}
    internal partial struct both {}
    internal partial struct errs {}
    internal partial struct foreign_arr {}
    internal partial struct list {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct mk {}
    internal partial struct overLib {}
    [GoValueClone("a", "b")] internal partial struct pair<A, B> {}
    internal partial struct pipe {}
    internal partial struct ptr {}
    internal partial struct rec {}
    internal partial struct rec_an {}
    internal partial struct std_r {}
    internal partial struct table {}
    internal partial struct text {}
    internal partial struct Δbyte {}
    internal partial struct Δstring {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸPredeclaredTypeNamesꓸover() => builtin.initPackage(typeof(PredeclaredTypeNames.over_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
