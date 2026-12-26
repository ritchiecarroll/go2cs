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
using static go.AnonStructAssertFieldTypes.other_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d6279746529205b345d627974653b204e6f74696679286368616e20696e74297d", "Signatures_typeᴛ3_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d6279746529205b345d627974653b204e6f74696679286368616e3c2d20696e74297d", "Signatures_type_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d6279746529205b355d627974653b204e6f74696679286368616e3c2d20696e74297d", "Signatures_typeᴛ2_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d75696e743829205b345d75696e74383b204e6f74696679286368616e20696e74297d", "Signatures_typeᴛ3_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d75696e743829205b345d75696e74383b204e6f74696679286368616e3c2d20696e74297d", "Signatures_type_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b325d75696e743829205b355d75696e74383b204e6f74696679286368616e3c2d20696e74297d", "Signatures_typeᴛ2_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b335d6279746529205b345d627974653b204e6f74696679286368616e3c2d20696e74297d", "Signatures_typeᴛ1_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b446967657374285b335d75696e743829205b345d75696e74383b204e6f74696679286368616e3c2d20696e74297d", "Signatures_typeᴛ1_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b48656674282920696e747d", "Heft_type_V")]
[assembly: GoDynamicTypeLift("696e746572666163657b64726f7028297d", "Drop_type_V")]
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
[assembly: GoPositionMap("other.go", "other.cs", "AAwIgoKClAAKBoKCACYG0oyMjIw=")]
// </GoSourcePositionMaps>

namespace go.AnonStructAssertFieldTypes;

[GoPackage("other", ImportPath = "go2cs/AnonStructAssertFieldTypes/other")]
public static partial class other_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Drop_type_V {}
    internal partial struct Drop_type {}
    internal partial struct Heft_type {}
    internal partial struct Signatures_type {}
    internal partial struct Signatures_typeᴛ1 {}
    internal partial struct Signatures_typeᴛ2 {}
    internal partial struct Signatures_typeᴛ3 {}
    public partial interface Heft_type_V {}
    public partial interface Signatures_type_V {}
    public partial interface Signatures_typeᴛ1_V {}
    public partial interface Signatures_typeᴛ2_V {}
    public partial interface Signatures_typeᴛ3_V {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}
