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
[assembly: GoDynamicTypeLift("696e746572666163657b4d282920696e747d", "Iᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e743b204220696e747d", "Kᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4320696e747d", "Nᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4420696e747d", "Nᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4520696e747d", "Tᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4720696e747d", "Tᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4b20696e747d", "Bᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5120696e747d", "Aᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5220696e747d", "Qᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5620737472696e677d", "Bᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b5720696e747d", "Sᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5820696e747d", "Uᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5a20696e747d", "Pᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<v, Iᴛ1>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAYagoKogoIAUDr0goKCgoSEgoKCgpSCpqKy")]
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
    internal partial struct main_L {}
    [GoLocalName("L")] internal partial struct main_Lᴛ1 {}
    internal partial struct v {}
    public partial interface Iᴛ1 {}
    public partial struct A {}
    public partial struct Aᴛ1 {}
    public partial struct B {}
    public partial struct Bᴛ1 {}
    public partial struct Bᴛ2 {}
    public partial struct F {}
    public partial struct I {}
    public partial struct K {}
    public partial struct Kᴛ1 {}
    public partial struct N {}
    public partial struct Nᴛ1 {}
    public partial struct Nᴛ2 {}
    public partial struct P {}
    public partial struct Pᴛ1 {}
    public partial struct Q {}
    public partial struct Qᴛ1 {}
    public partial struct S {}
    public partial struct Sᴛ1 {}
    public partial struct T {}
    public partial struct Tᴛ1 {}
    public partial struct Tᴛ2 {}
    public partial struct U {}
    public partial struct Uᴛ1 {}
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
