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
[assembly: GoImplement<P1, go.PromotedShallowestSelection.lib_package.Decoder>]
[assembly: GoImplement<P2, go.PromotedShallowestSelection.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<P2, go.PromotedShallowestSelection.lib_package.Decoder>]
[assembly: GoImplement<P4, go.PromotedShallowestSelection.lib_package.Decoder>]
[assembly: GoImplement<S9, go.PromotedShallowestSelection.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<S9, go.PromotedShallowestSelection.lib_package.Decoder>]
[assembly: GoImplement<T9, go.PromotedShallowestSelection.lib_package.Decoder>(Pointer = true)]
[assembly: GoImplement<T9, go.PromotedShallowestSelection.lib_package.Decoder>]
[assembly: GoImplement<deep, Namer>]
[assembly: GoImplement<mid, Namer>]
[assembly: GoImplement<o1, Bumper>]
[assembly: GoImplement<o1, Namer>]
[assembly: GoImplement<o2, Bumper>(Pointer = true)]
[assembly: GoImplement<o2, Namer>]
[assembly: GoImplement<o3, Bumper>]
[assembly: GoImplement<o3, Namer>(Pointer = true)]
[assembly: GoImplement<o3, Namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(LC))]
[assembly: GoFieldAccess(typeof(LF))]
[assembly: GoFieldAccess(typeof(go.PromotedShallowestSelection.lib_package.Args))]
[assembly: GoFieldAccess(typeof(go.PromotedShallowestSelection.lib_package.Box))]
[assembly: GoFieldAccess(typeof(go.PromotedShallowestSelection.lib_package.Meta))]
[assembly: GoFieldAccess(typeof(mid))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA0+yABv1gGUABcslJYAYb4BgoKClIKCgpQACg6CgpQAM2iCgoKCgoKCgoKCgoKCgpSCgoKCgoKCgoKCgoKCgoKCgoKClLKCgoKClIKCgoKCgoKCgoKCgoKCgoKCgoKClIKCgoKCgoKCgoKCgoKUgoKCgoKCgpSCgoKCgoKCgoKCgoKCgoKUgoKCgoI=")]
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
    internal partial interface elemer {}
    internal partial struct deep {}
    internal partial struct ein {}
    internal partial struct ein2 {}
    internal partial struct ein2d {}
    internal partial struct ein3 {}
    [GoValueClone("v")] internal partial struct gin2<T> {}
    [GoBoxViews] internal partial struct mid {}
    internal partial struct o1 {}
    [GoBoxViews] internal partial struct o2 {}
    internal partial struct o3 {}
    public partial interface Bumper {}
    public partial interface Namer {}
    public partial struct A {}
    public partial struct D {}
    public partial struct D5 {}
    public partial struct DirectLocal {}
    public partial struct ET {}
    public partial struct EU {}
    public partial struct EU2 {}
    public partial struct Field2 {}
    public partial struct G {}
    public partial struct GV2a {}
    public partial struct GV2b {}
    public partial struct GV2c1 {}
    public partial struct GV2c2 {}
    public partial struct GV2d {}
    public partial struct Gn<T> {}
    public partial struct L {}
    public partial struct LA {}
    [GoBoxViews] public partial struct LB {}
    [GoBoxViews] public partial struct LC {}
    public partial struct LD {}
    public partial struct LE {}
    [GoBoxViews] public partial struct LF {}
    public partial struct LG {}
    [GoBoxViews] public partial struct LH {}
    public partial struct LibField {}
    public partial struct LibMethod {}
    public partial struct M {}
    public partial struct M2 {}
    public partial struct Method2 {}
    public partial struct OwnField {}
    public partial struct P1 {}
    public partial struct P2 {}
    public partial struct P3 {}
    public partial struct P4 {}
    public partial struct P5 {}
    public partial struct P6 {}
    public partial struct P7 {}
    public partial struct S9 {}
    public partial struct T0 {}
    public partial struct T9 {}
    public partial struct Tie2 {}
    public partial struct Tie2D {}
    public partial struct Tie2G {}
    public partial struct Tie2P {}
    public partial struct WD {}
    public partial struct WDd {}
    public partial struct WWD {}
    public partial struct WX {}
    public partial struct X {}
    public partial struct Y {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
