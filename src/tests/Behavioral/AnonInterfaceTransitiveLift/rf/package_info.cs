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
using static go.AnonInterfaceTransitiveLift.rf_package;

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
[assembly: GoDynamicTypeLift("696e746572666163657b46696e6442794e616d6528416e6f6e496e746572666163655472616e7369746976654c6966742f72662e46756c6c4e616d65292028696e742c206572726f72297d", "unmarshalInputᴛ1_Resolver")]
[assembly: GoDynamicTypeLift("696e746572666163657b46696e6442794e616d65286e616d6520416e6f6e496e746572666163655472616e7369746976654c6966742f72662e46756c6c4e616d65292028696e742c206572726f72297d", "unmarshalInputᴛ1_Resolver")]
[assembly: GoDynamicTypeLift("7374727563747b5265736f6c76657220696e746572666163657b46696e6442794e616d6528416e6f6e496e746572666163655472616e7369746976654c6966742f72662e46756c6c4e616d65292028696e742c206572726f72297d3b20446570746820696e747d", "unmarshalInputᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5265736f6c76657220696e746572666163657b46696e6442794e616d65286e616d6520416e6f6e496e746572666163655472616e7369746976654c6966742f72662e46756c6c4e616d65292028696e742c206572726f72297d3b20446570746820696e747d", "unmarshalInputᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b556e6d61727368616c2066756e6328416e6f6e496e746572666163655472616e7369746976654c6966742f72662e756e6d61727368616c496e7075742920696e747d", "Methodsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b556e6d61727368616c2066756e63287374727563747b5265736f6c76657220696e746572666163657b46696e6442794e616d6528416e6f6e496e746572666163655472616e7369746976654c6966742f72662e46756c6c4e616d65292028696e742c206572726f72297d3b20446570746820696e747d2920696e747d", "Methodsᴛ1")]
[assembly: GoTypeAlias("Methods", "go.AnonInterfaceTransitiveLift.rf_package.Methodsᴛ1")]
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
// </GoSourcePositionMaps>

namespace go.AnonInterfaceTransitiveLift;

[GoPackage("rf")]
public static partial class rf_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface unmarshalInputᴛ1_Resolver {}
    public partial struct FullName {}
    public partial struct Methodsᴛ1 {}
    public partial struct unmarshalInputᴛ1 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}
