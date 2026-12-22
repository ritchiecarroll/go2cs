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
[assembly: GoDynamicTypeLift("67656e6572696320696e74657266616365206174206d61696e2e676f3a33343a3331", "pass_s")]
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "main_g")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Getter<>), typeof(go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<>))]
[assembly: GoImplement(typeof(Getter<>), typeof(go.GenericInPlaceInterfaceCrossPackage.slots_package.Wrap_s<>))]
[assembly: GoImplement(typeof(cell<>), typeof(go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<>), Pointer = true)]
[assembly: GoImplement(typeof(go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<>), typeof(Getter<>))]
[assembly: GoImplement(typeof(pass_s<>), typeof(go.GenericInPlaceInterfaceCrossPackage.slots_package.Read_s<>))]
[assembly: GoImplement<go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<nint>, main_g>]
[assembly: GoImplement<ints, Getter<nint>>(Pointer = true)]
[assembly: GoImplement<ints, go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<nint>>(Pointer = true)]
[assembly: GoImplement<ints, go.GenericInPlaceInterfaceCrossPackage.slots_package.Read_s<nint>>(Pointer = true)]
[assembly: GoImplement<ints, main_g>(Pointer = true)]
[assembly: GoImplement<ints, pass_s<nint>>(Pointer = true)]
[assembly: GoImplement<main_g, go.GenericInPlaceInterfaceCrossPackage.slots_package.Held_Src<nint>>]
[assembly: GoImplement<main_g, go.GenericInPlaceInterfaceCrossPackage.slots_package.Read_s<nint>>]
[assembly: GoImplement<names, go.GenericInPlaceInterfaceCrossPackage.slots_package.Table_Src<@string, nint>>]
[assembly: GoImplement<word, Getter<@string>>]
[assembly: GoImplement<word, go.GenericInPlaceInterfaceCrossPackage.slots_package.Read_s<@string>>]
[assembly: GoImplement<word, go.GenericInPlaceInterfaceCrossPackage.slots_package.Wrap_s<@string>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ints))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAwWuLiCgurYguaU1IKCgpSCgpSUgoKUgpSCgpSClA==")]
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
    internal partial interface main_g {}
    internal partial interface pass_s<T> {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    internal partial struct ints {}
    internal partial struct names {}
    internal partial struct word {}
    public partial interface Getter<T> {}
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
