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
[assembly: GoDynamicTypeLift("7374727563747b4d20696e747d", "main_typeᴛ17_In")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "nested_type_In")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<embeddedInterface_type, error>(Promoted = true)]
[assembly: GoImplement<main_typeᴛ13, error>(Promoted = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA0e1MLC8sLCgtjCwsLCAAgCwsLiguyCmtSCqIKAkoIAaASCgIKkgoKCgoKCgoKCgoKCgoKCgoKChoKGgoKCgoKCgoKCgoKCgoiCgoKCgoKCgoKCgoKCgoKCgoKCioKCgoKCgoKCgoSCgpSClLSUtLS0tLS01MTIgJKAkoCSgA==", "33-33:1;56-56:1;172-172:1;173-173:2;174-174:3;175-175:4", "", "110=New/1/1/3", "", "123:45,124:9")]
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
    internal partial struct anyField_type {}
    [GoValueClone("A")] internal partial struct arrays_type {}
    internal partial struct celsius {}
    internal partial struct containers_type {}
    internal partial struct embeddedInterface_type {}
    internal partial struct embedded_type {}
    internal partial struct fieldNamedLabel_type {}
    internal partial struct funcs_type {}
    internal partial struct ints_type {}
    internal partial struct label {}
    [GoLocalName("pair")] internal partial struct localNamed_pair {}
    [GoLocalName("pair")] internal partial struct main_pair {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    internal partial struct main_typeᴛ10 {}
    internal partial struct main_typeᴛ11 {}
    internal partial struct main_typeᴛ12 {}
    internal partial struct main_typeᴛ13 {}
    [GoValueClone("A")] internal partial struct main_typeᴛ14 {}
    [GoValueClone("A")] internal partial struct main_typeᴛ15 {}
    internal partial struct main_typeᴛ16 {}
    internal partial struct main_typeᴛ17 {}
    internal partial struct main_typeᴛ17_In {}
    internal partial struct main_typeᴛ18 {}
    internal partial struct main_typeᴛ19 {}
    internal partial struct main_typeᴛ2 {}
    internal partial struct main_typeᴛ20 {}
    internal partial struct main_typeᴛ21 {}
    internal partial struct main_typeᴛ22 {}
    internal partial struct main_typeᴛ3 {}
    internal partial struct main_typeᴛ4 {}
    internal partial struct main_typeᴛ5 {}
    internal partial struct main_typeᴛ6 {}
    internal partial struct main_typeᴛ7 {}
    internal partial struct main_typeᴛ8 {}
    internal partial struct main_typeᴛ9 {}
    internal partial struct named_type {}
    internal partial struct nested_type {}
    internal partial struct nested_type_In {}
    internal partial struct one_type {}
    internal partial struct sendOnly_type {}
    internal partial struct strField_type {}
    internal partial struct tagged_type {}
    internal partial struct three_type {}
    internal partial struct unexported_type {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
