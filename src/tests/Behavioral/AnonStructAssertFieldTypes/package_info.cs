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
[assembly: GoDynamicTypeLift("696e746572666163657b48656674282920737472696e677d", "main_x_V")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e747d", "nils_type_S")]
[assembly: GoDynamicTypeLift("7374727563747b4220696e747d", "nils_type_F")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e743b204e657874202a7374727563747b4e20696e747d7d", "nilsInside_type_A")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "grid_type_G")]
[assembly: GoDynamicTypeLift("7374727563747b4f7468657220696e747d", "main_typeᴛ1_Next")]
[assembly: GoDynamicTypeLift("7374727563747b5620696e746572666163657b48656674282920737472696e677d7d", "main_x")]
[assembly: GoDynamicTypeLift("7374727563747b56616c20696e747d", "leaf_type_Next")]
[assembly: GoDynamicTypeLift("7374727563747b76616c20696e747d", "main_typeᴛ15_Next")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<go.AnonStructAssertFieldTypes.lib_package.Stone, go.AnonStructAssertFieldTypes.lib_package.Interface_v>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABYgggAVDIIACxiCAAsMggAHFsLCAF8EgoiCiIKIlAAAFIKClIKIgoKCiJSMgoKUmrq2goKCgoKCgoKClIKCgoKSkoiCgoKSkpKSgog=")]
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
    [GoLocalName("dynamic", Underlying = typeof(object))] internal partial interface dynamicᴅ {}
    internal partial interface main_x_V {}
    [GoValueClone("A")] internal partial struct arrayOfSlices_type {}
    [GoMemberRecord("V", GoMemberFact.Descriptor, typeof(dynamicᴅ))] internal partial struct definedAny_type {}
    [GoValueClone("G", "L")] internal partial struct grid_type {}
    internal partial struct grid_type_G {}
    internal partial struct keyed_type {}
    internal partial struct leaf_type {}
    internal partial struct leaf_type_Next {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    [GoMemberRecord("V", GoMemberFact.Descriptor, typeof(dynamicᴅ))] internal partial struct main_typeᴛ10 {}
    internal partial struct main_typeᴛ11 {}
    internal partial struct main_typeᴛ12 {}
    internal partial struct main_typeᴛ13 {}
    internal partial struct main_typeᴛ14 {}
    internal partial struct main_typeᴛ15 {}
    internal partial struct main_typeᴛ15_Next {}
    internal partial struct main_typeᴛ1_Next {}
    internal partial struct main_typeᴛ2 {}
    internal partial struct main_typeᴛ3 {}
    [GoValueClone("G", "L")] internal partial struct main_typeᴛ4 {}
    [GoValueClone("G", "L")] internal partial struct main_typeᴛ5 {}
    [GoValueClone("A")] internal partial struct main_typeᴛ6 {}
    [GoValueClone("A")] internal partial struct main_typeᴛ7 {}
    internal partial struct main_typeᴛ8 {}
    internal partial struct main_typeᴛ9 {}
    internal partial struct main_x {}
    internal partial struct names {}
    [GoValueClone("A")] internal partial struct nilsInside_type {}
    internal partial struct nilsInside_type_A {}
    internal partial struct nils_type {}
    internal partial struct nils_type_F {}
    internal partial struct nils_type_S {}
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
