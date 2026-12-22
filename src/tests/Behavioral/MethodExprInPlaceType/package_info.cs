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
[assembly: GoDynamicTypeLift("696e746572666163657b4572726f72282920737472696e677d", "interfaces_typeᴛ3")]
[assembly: GoDynamicTypeLift("696e746572666163657b676f3263732f4d6574686f6445787072496e506c616365547970652e646f75626c65727d", "interfaces_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b6a6f696e282e2e2e737472696e672920737472696e677d", "interfaces_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b7477696365282920696e747d", "interfaces_type")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f4d6574686f6445787072496e506c616365547970652e646f75626c65727d", "structs_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f4d6574686f6445787072496e506c616365547970652e6f757465727d", "structs_i")]
[assembly: GoDynamicTypeLift("7374727563747b74696d652e4475726174696f6e7d", "structs_d")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<box, interfaces_type>(Pointer = true)]
[assembly: GoImplement<box, interfaces_typeᴛ1>(Pointer = true)]
[assembly: GoImplement<error, interfaces_typeᴛ3>]
[assembly: GoImplement<num, interfaces_type>]
[assembly: GoImplement<num, interfaces_typeᴛ1>]
[assembly: GoImplement<num, interfaces_typeᴛ2>]
[assembly: GoImplement<structs_typeᴛ2, doubler>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(box))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAwakoCAoqDogIDoAA0Q1IKCgqaCgpSmABIEgoKCsoKCgoKCgpKSggAaBoKCgoKCooKCgoKCgoKCgoKCgqaCgg==", "34-38:1", "", "", "", "60:44,61:9")]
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
    internal partial interface doubler {}
    internal partial interface get_type<T> {}
    internal partial interface interfaces_type {}
    internal partial interface interfaces_typeᴛ1 {}
    internal partial interface interfaces_typeᴛ2 {}
    internal partial interface interfaces_typeᴛ3 {}
    internal partial struct box {}
    [GoValueClone("v")] internal partial struct getter<T> {}
    internal partial struct inner {}
    internal partial struct num {}
    internal partial struct outer {}
    internal partial struct structs_d {}
    internal partial struct structs_i {}
    [GoBoxViews] internal partial struct structs_sb {}
    internal partial struct structs_type {}
    internal partial struct structs_typeᴛ1 {}
    internal partial struct structs_typeᴛ2 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
