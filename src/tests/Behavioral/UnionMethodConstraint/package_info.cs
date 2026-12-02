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
[assembly: GoInlineConstraintLift("holder", 1, "holder_T")]
[assembly: GoInlineConstraintLift("keyOf", 1, "keyOf_T")]
[assembly: GoInlineConstraintLift("keyOne", 1, "keyOne_T")]
[assembly: GoInlineConstraintLift("same", 0, "same_T")]
[assembly: GoInlineConstraintLift("twins", 0, "twins_T")]
[assembly: GoInlineConstraintLift("with", 1, "with_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Box), typeof(named<Box>))]
[assembly: GoImplement(typeof(Ints), typeof(list<Ints>))]
[assembly: GoImplement(typeof(Pair), typeof(named<Pair>))]
[assembly: GoImplement(typeof(Tri), typeof(triple<Tri>))]
[assembly: GoImplement<Box, keyOf_T<@string>>]
[assembly: GoImplement<Box, same_T<Box>>]
[assembly: GoImplement<Box, with_T<nint, Box>>]
[assembly: GoImplement<Pair, holder_T<nint>>]
[assembly: GoImplement<Pair, keyOf_T<nint>>]
[assembly: GoImplement<Pair, keyOne_T<nint>>]
[assembly: GoImplement<Pair, same_T<Pair>>]
[assembly: GoImplement<Pair, twins_T<Pair>>]
[assembly: GoImplement<Pair, with_T<nint, Pair>>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AA4esKTCgoKCgpQAChSgpKKCgoKClAAKFqDolJCYsKT0qAAICMiooKKSoKL0qAAIBqgACAbIAA4SkJSCgoKCgoKCgpI=")]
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
    internal partial interface holder_T<K> {}
    internal partial interface keyOf_T<K> {}
    internal partial interface keyOne_T<K> {}
    internal partial interface list<ΔT> {}
    internal partial interface named<ΔT> {}
    internal partial interface same_T<T> {}
    internal partial interface triple<ΔT> {}
    internal partial interface twins_T<T> {}
    internal partial interface with_T<K, T> {}
    [GoValueClone("v")] internal partial struct holder<K, T> {}
    public partial struct Box {}
    public partial struct Ints {}
    public partial struct Pair {}
    public partial struct Tri {}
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
