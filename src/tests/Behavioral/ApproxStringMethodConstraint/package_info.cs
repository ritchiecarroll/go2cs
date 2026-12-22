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
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e673b207e737472696e677d", "inline_T")]
[assembly: GoInlineConstraintLift("inline", 0, "inline_T")]
[assembly: GoInlineConstraintLift("oneSelf", 0, "oneSelf_T")]
[assembly: GoInlineConstraintLift("topInline", 0, "topInline_T")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Ints), typeof(Lener<Ints>))]
[assembly: GoImplement(typeof(Level), typeof(Leveler<Level>))]
[assembly: GoImplement(typeof(Mode), typeof(Stringer<Mode>))]
[assembly: GoImplement(typeof(Mode), typeof(inline_T<Mode>))]
[assembly: GoImplement(typeof(Table), typeof(Namer<Table>))]
[assembly: GoImplement(typeof(Text), typeof(Texty<Text>))]
[assembly: GoImplement<Pair, equaler<Pair>>]
[assembly: GoImplement<Pair, oneSelf_T<Pair>>]
[assembly: GoImplement<Rank, lesser<Rank>>]
[assembly: GoImplement<Rank, topInline_T<Rank>>]
[assembly: GoImplement<Word, joiner<Word>>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AAgS/pD2qKqQlJCUkJSQuv6QlJC8/qKCgpTK/pC4/pC6sAAIBNgACBCQuv6igpQACAaogpTK/pDEgoKCgoKCkoKCgg==")]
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
    internal partial interface equaler<T> {}
    internal partial interface inline_T<ΔT> {}
    internal partial interface joiner<T> {}
    internal partial interface lesser<T> {}
    internal partial interface oneSelf_T<T> {}
    internal partial interface topInline_T<T> {}
    public partial interface Lener<ΔT> {}
    public partial interface Leveler<ΔT> {}
    public partial interface Namer<ΔT> {}
    public partial interface Stringer<ΔT> {}
    public partial interface Texty<ΔT> {}
    public partial struct Ints {}
    public partial struct Level {}
    public partial struct Mode {}
    public partial struct Pair {}
    public partial struct Rank {}
    public partial struct Table {}
    public partial struct Text {}
    public partial struct Word {}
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
