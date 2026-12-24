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
using other = go.ForeignTwinNameConversion.other_package;
using uv = go.ForeignTwinNameConversion.uv_package;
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
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<Count, uv.Mod>(Inverted = false, ValueType = "float64")]
[assembly: GoImplicitConv<Key, other.Key>]
[assembly: GoImplicitConv<Key, uv.Key>]
[assembly: GoImplicitConv<Mod, uv.Mod>(Inverted = false, ValueType = "float64")]
[assembly: GoImplicitConv<Mouse, uv.Mouse>]
[assembly: GoImplicitConv<Mouse, uv.Wheel>]
[assembly: GoImplicitConv<Size, uv.Mod>(Inverted = true, ValueType = "float64")]
[assembly: GoImplicitConv<Wheel, uv.Mouse>]
[assembly: GoImplicitConv<at, uv.Wheel>]
[assembly: GoImplicitConv<main_anon, Key>]
[assembly: GoImplicitConv<main_anon, uv.Key>]
[assembly: GoImplicitConv<other.Key, Key>]
[assembly: GoImplicitConv<other.Key, uv.Key>]
[assembly: GoImplicitConv<uv.Key, other.Key>]
[assembly: GoImplicitConv<uv.Mouse, Mouse>]
[assembly: GoImplicitConv<uv.Mouse, Wheel>]
[assembly: GoImplicitConv<uv.Wheel, Mouse>]
[assembly: GoImplicitConv<uv.Wheel, at>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.ForeignTwinNameConversion.uv_package.Key))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA4mggAPGuSCgqKCgoKCgoKCiIKCgpKCgoKC")]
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
    internal partial struct main_anon {}
    public partial struct Count {}
    public partial struct Key {}
    public partial struct Mod {}
    public partial struct Mouse {}
    [GoValueClone("A", "B")] public partial struct Pair<T> {}
    public partial struct Size {}
    public partial struct Wheel {}
    public partial struct at {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignTwinNameConversionꓸuv() => builtin.initPackage(typeof(ForeignTwinNameConversion.uv_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
