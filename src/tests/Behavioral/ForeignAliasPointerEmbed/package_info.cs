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
global using midꓸIB = go.ForeignAliasPointerEmbed.impl_package.Box<nint>;
global using midꓸIP = go.ForeignAliasPointerEmbed.impl_package.Plain;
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
[assembly: GoTypeAlias("BB", "go.bytes_package.Buffer")]
[assembly: GoTypeAlias("IB", "go.ForeignAliasPointerEmbed.impl_package.Box<nint>")]
[assembly: GoTypeAlias("IP", "go.ForeignAliasPointerEmbed.impl_package.Plain")]
[assembly: GoTypeAlias("IP2", "go.ForeignAliasPointerEmbed.impl_package.Plain")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<W, Getter>]
[assembly: GoImplement<W, Setter>]
[assembly: GoImplement<W, Valer>]
[assembly: GoImplement<WA, Getter>]
[assembly: GoImplement<WA, Setter>]
[assembly: GoImplement<WA, Valer>]
[assembly: GoImplement<WM, Getter>]
[assembly: GoImplement<WM, Setter>]
[assembly: GoImplement<WM, Valer>]
[assembly: GoImplement<WMB, Getter>]
[assembly: GoImplement<WMB, Setter>]
[assembly: GoImplement<WMB, Valer>]
[assembly: GoImplement<WMV, Getter>(Pointer = true)]
[assembly: GoImplement<WMV, Setter>(Pointer = true)]
[assembly: GoImplement<WMV, Valer>(Pointer = true)]
[assembly: GoImplement<WMV, Valer>]
[assembly: GoImplement<WN, Getter>]
[assembly: GoImplement<WN, Setter>]
[assembly: GoImplement<WN, Valer>]
[assembly: GoImplement<WP, Getter>]
[assembly: GoImplement<WP, Setter>]
[assembly: GoImplement<WP, Valer>]
[assembly: GoImplement<WPV, Setter>(Pointer = true)]
[assembly: GoImplement<WPV, Valer>]
[assembly: GoImplement<WPV0, Setter>(Pointer = true)]
[assembly: GoImplement<WPV0, Valer>(Pointer = true)]
[assembly: GoImplement<WPV0, Valer>]
[assembly: GoImplement<WS, io_package.Writer>]
[assembly: GoImplement<WV, Getter>(Pointer = true)]
[assembly: GoImplement<WV, Setter>(Pointer = true)]
[assembly: GoImplement<WV, Valer>]
[assembly: GoImplement<WV0, Setter>(Pointer = true)]
[assembly: GoImplement<WV0, Valer>(Pointer = true)]
[assembly: GoImplement<WV0, Valer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(IB))]
[assembly: GoFieldAccess(typeof(IP))]
[assembly: GoFieldAccess(typeof(IP2))]
[assembly: GoFieldAccess(typeof(WMV))]
[assembly: GoFieldAccess(typeof(WPV))]
[assembly: GoFieldAccess(typeof(WV))]
[assembly: GoFieldAccess(typeof(go.ForeignAliasPointerEmbed.impl_package.Box<>))]
[assembly: GoFieldAccess(typeof(midꓸIB))]
[assembly: GoFieldAccess(typeof(midꓸIP))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AC9IgoKCgoLUgoKCgoKUgoKCgpSCgoKClIKCgoKCgoKClA==")]
[assembly: GoPositionMap("reexport.go", "reexport.cs", "ACdIgoKCgoKClIKCgpSCgoKUgoKClIKCgpSCgoI=")]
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
    public partial interface Getter {}
    public partial interface Setter {}
    public partial interface Valer {}
    public partial struct W {}
    public partial struct WA {}
    public partial struct WM {}
    public partial struct WMB {}
    [GoBoxViews] public partial struct WMV {}
    public partial struct WN {}
    public partial struct WP {}
    [GoBoxViews] public partial struct WPV {}
    [GoBoxViews] public partial struct WPV0 {}
    public partial struct WS {}
    [GoBoxViews] public partial struct WV {}
    [GoBoxViews] public partial struct WV0 {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    // </ImportInitializers>
}
