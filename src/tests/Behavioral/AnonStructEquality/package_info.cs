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
[assembly: GoDynamicTypeLift("7374727563747b4120737472696e673b204220737472696e677d", "main_x")]
[assembly: GoDynamicTypeLift("7374727563747b7573657220737472696e673b207265706f20737472696e677d", "store_key")]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAwUwtQACAIACAKC1ILY0oLqggAKDAAIAgAIBIIACA6CAAoQAAgC1MLU1MIADAyCggAWBoKCgpSigpSWgoKCgoKC4oKSpJS0tqaAkoI=", "110-110:1", "", "206=refs/3/4/1,refs2/3/4/1,refs/4/4/1,refs2/4/4/1;239=generic/2/3/1,genericEqual/3/4/1,generic/3/3/1,genericEqual/4/4/1", "", "242:40,243:9")]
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
    internal partial struct a_type {}
    [GoValueClone("L")] internal partial struct arr2_type {}
    internal partial struct arr2_type_L {}
    [GoValueClone("L")] internal partial struct arr_type {}
    internal partial struct arr_type_L {}
    internal partial struct b_type {}
    internal partial struct blank2_type {}
    internal partial struct blank_type {}
    internal partial struct float2_type {}
    internal partial struct float_type {}
    internal partial struct fn_type {}
    [GoValueClone("A", "B")] internal partial struct genericEqual_type<T> {}
    [GoValueClone("A", "B")] internal partial struct generic_type<T> {}
    internal partial struct holder {}
    internal partial struct inner2_type {}
    internal partial struct inner2_type_P {}
    internal partial struct inner_type {}
    internal partial struct inner_type_P {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    internal partial struct main_typeᴛ2 {}
    internal partial struct main_typeᴛ3 {}
    internal partial struct main_x {}
    internal partial struct nested2_type {}
    internal partial struct nested2_type_In {}
    internal partial struct nested_type {}
    internal partial struct nested_type_In {}
    internal partial struct refs2_type {}
    internal partial struct refs_type {}
    internal partial struct store_key {}
    internal partial struct tagged_type {}
    internal partial struct unexported_type {}
    internal partial struct untagged_type {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
