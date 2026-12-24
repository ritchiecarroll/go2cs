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
[assembly: GoDynamicTypeLift("7374727563747b4220696e747d", "Mixed_W")]
[assembly: GoDynamicTypeLift("7374727563747b496e207374727563747b5820696e747d3b204f7574207374727563747b5920737472696e677d7d", "main_w")]
[assembly: GoDynamicTypeLift("7374727563747b4b20737472696e6720226a736f6e3a5c226b5c22227d", "Tagged_b_c_M")]
[assembly: GoDynamicTypeLift("7374727563747b4b20737472696e677d", "Plain_b_c_M")]
[assembly: GoDynamicTypeLift("7374727563747b4d207374727563747b4b20737472696e6720226a736f6e3a5c226b5c22227d7d", "Tagged_b_c")]
[assembly: GoDynamicTypeLift("7374727563747b4d207374727563747b4b20737472696e677d7d", "Plain_b_c")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e7420226a736f6e3a5c226e5c22227d", "Tagged_A")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "Plain_A")]
[assembly: GoDynamicTypeLift("7374727563747b5320737472696e677d", "Mixed_P")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "Two_In")]
[assembly: GoDynamicTypeLift("7374727563747b58207374727563747b646565705f657220696e747d7d", "Under_in_side")]
[assembly: GoDynamicTypeLift("7374727563747b5920737472696e677d", "Two_Out")]
[assembly: GoDynamicTypeLift("7374727563747b646565705f657220696e747d", "Under_in_side_X")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<Mixed, Mixed2>]
[assembly: GoImplicitConv<Mixed2, Mixed>]
[assembly: GoImplicitConv<Other, Two>]
[assembly: GoImplicitConv<Plain, Tagged>]
[assembly: GoImplicitConv<Plain_A, Tagged_A>]
[assembly: GoImplicitConv<Plain_b_c, Tagged_b_c>]
[assembly: GoImplicitConv<Plain_b_c_M, Tagged_b_c_M>]
[assembly: GoImplicitConv<Score, Under>]
[assembly: GoImplicitConv<Tagged, Plain>]
[assembly: GoImplicitConv<Tagged_A, Plain_A>]
[assembly: GoImplicitConv<Tagged_b_c, Plain_b_c>]
[assembly: GoImplicitConv<Tagged_b_c_M, Plain_b_c_M>]
[assembly: GoImplicitConv<Two, Other>]
[assembly: GoImplicitConv<Two, main_w>]
[assembly: GoImplicitConv<Under, Score>]
[assembly: GoImplicitConv<main_l, main_local>]
[assembly: GoImplicitConv<main_local, main_l>]
[assembly: GoImplicitConv<main_w, Other>]
[assembly: GoImplicitConv<main_w, Two>]
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AHZ0goKCgoKUgoKCgpSCgoKClIiCiIKUgoKCgoKUgoKEgg==")]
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
    internal partial struct main_l {}
    [GoLocalName("local")] internal partial struct main_local {}
    internal partial struct main_w {}
    [GoValueClone("W")] public partial struct Mixed {}
    [GoValueClone("W")] public partial struct Mixed2 {}
    public partial struct Mixed_P {}
    public partial struct Mixed_W {}
    public partial struct Other {}
    public partial struct Plain {}
    public partial struct Plain_A {}
    public partial struct Plain_b_c {}
    public partial struct Plain_b_c_M {}
    public partial struct Score {}
    public partial struct Tagged {}
    public partial struct Tagged_A {}
    public partial struct Tagged_b_c {}
    public partial struct Tagged_b_c_M {}
    public partial struct Two {}
    public partial struct Two_In {}
    public partial struct Two_Out {}
    public partial struct Under {}
    public partial struct Under_in_side {}
    public partial struct Under_in_side_X {}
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
