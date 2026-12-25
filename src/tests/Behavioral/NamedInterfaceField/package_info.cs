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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Generic<>), typeof(Node))]
[assembly: GoImplement(typeof(GenericList<>), typeof(Node))]
[assembly: GoImplement(typeof(List<>), typeof(Node))]
[assembly: GoImplement<Below, Node>(Pointer = true)]
[assembly: GoImplement<Below, Node>]
[assembly: GoImplement<Chain, Node>(Pointer = true)]
[assembly: GoImplement<Chain, Node>]
[assembly: GoImplement<Deeper, Node>(Pointer = true)]
[assembly: GoImplement<Embeds, Both>(Pointer = true)]
[assembly: GoImplement<Embeds, Both>]
[assembly: GoImplement<Embeds, Node>(Promoted = true)]
[assembly: GoImplement<Embeds, Node>]
[assembly: GoImplement<Foreign, Node>(Pointer = true)]
[assembly: GoImplement<Foreign, Node>]
[assembly: GoImplement<ForeignBox, Node>(Pointer = true)]
[assembly: GoImplement<ForeignBox, Node>]
[assembly: GoImplement<ForeignChain, Node>(Pointer = true)]
[assembly: GoImplement<ForeignChain, Node>]
[assembly: GoImplement<ForeignPlace, Node>(Pointer = true)]
[assembly: GoImplement<ForeignPlace, Node>]
[assembly: GoImplement<ForeignPointer, Node>(Pointer = true)]
[assembly: GoImplement<ForeignPointer, Node>]
[assembly: GoImplement<ForeignStruct, Node>(Pointer = true)]
[assembly: GoImplement<ForeignStruct, Node>]
[assembly: GoImplement<Front, Node>]
[assembly: GoImplement<Generic<nint>, Node>(Pointer = true)]
[assembly: GoImplement<Generic<nint>, Node>]
[assembly: GoImplement<GenericList<nint>, Node>(Pointer = true)]
[assembly: GoImplement<GenericList<nint>, Node>]
[assembly: GoImplement<Leaf, Both>(Pointer = true)]
[assembly: GoImplement<Leaf, Both>]
[assembly: GoImplement<Leaf, Node>(Pointer = true)]
[assembly: GoImplement<Leaf, Node>]
[assembly: GoImplement<Leaf, go.NamedInterfaceField.lib_package.Node>(Pointer = true)]
[assembly: GoImplement<Other, Node>]
[assembly: GoImplement<Pos, Node>(Pointer = true)]
[assembly: GoImplement<Pos, Node>]
[assembly: GoImplement<Two, Both>(Pointer = true)]
[assembly: GoImplement<Two, Both>]
[assembly: GoImplement<Two, Node>]
[assembly: GoImplement<Under, Node>(Pointer = true)]
[assembly: GoImplement<Under, Node>]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.Chain, Node>(Pointer = true)]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.Chain, Node>]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.Over, Node>(Pointer = true)]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.Over, Node>]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.OverPointer, Node>(Pointer = true)]
[assembly: GoImplement<go.NamedInterfaceField.lib_package.OverPointer, Node>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAsYuAA8cgApXJSUgoKUgoKCgoKCgoKCgoKUgpSCgoKCgoKClIKCgoKCgoKCgoKClIKCgoI=")]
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
    public partial interface Both {}
    public partial interface Node {}
    public partial struct Below {}
    public partial struct Chain {}
    public partial struct Deeper {}
    public partial struct Embeds {}
    public partial struct Foreign {}
    public partial struct ForeignBox {}
    public partial struct ForeignChain {}
    public partial struct ForeignPlace {}
    public partial struct ForeignPointer {}
    public partial struct ForeignStruct {}
    public partial struct Front {}
    [GoValueClone("Value")] public partial struct Generic<T> {}
    public partial struct GenericList<T> {}
    public partial struct Leaf {}
    public partial struct List<T> {}
    public partial struct Mark {}
    public partial struct Other {}
    public partial struct Pos {}
    public partial struct Two {}
    public partial struct Under {}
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
