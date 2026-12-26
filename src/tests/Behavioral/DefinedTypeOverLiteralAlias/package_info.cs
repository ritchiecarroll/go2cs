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
global using libꓸSA = go.slice<go.io.fs_package.FileMode>;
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
[assembly: GoDynamicTypeLift("696e746572666163657b696f2f66732e446972456e7472797d", "EIAᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b4d20696f2f66732e46696c654d6f64657d", "STAᴛ1")]
[assembly: GoTypeAlias("AA", "go.slice<go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("AR", "go.array<go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("CH", "go.channel<go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("DE", "object")]
[assembly: GoTypeAlias("EA", "object")]
[assembly: GoTypeAlias("EIA", "go.main_package.EIAᴛ1")]
[assembly: GoTypeAlias("FA", "System.Func<go.io.fs_package.FileMode, bool>")]
[assembly: GoTypeAlias("IA", "go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1")]
[assembly: GoTypeAlias("LI", "go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1")]
[assembly: GoTypeAlias("MA", "go.map<go.@string, go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("NA", "go.array<nint>")]
[assembly: GoTypeAlias("PA", "go.ж<go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("SA", "go.slice<go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("STA", "go.main_package.STAᴛ1")]
[assembly: GoTypeAlias("XE", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<dirent, DI>]
[assembly: GoImplement<dirent, REI>]
[assembly: GoImplement<dirent, XI>]
[assembly: GoImplement<dirent, go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1>]
[assembly: GoImplement<go.io.fs_package.FileMode, DI>]
[assembly: GoImplement<go.io.fs_package.FileMode, XI>]
[assembly: GoImplement<go.io.fs_package.FileMode, go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1>]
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
[assembly: GoPositionMap("main.go", "main.cs", "AEt8goKClqKCgqamlJSCgrSCgoKUgoKC1IKCgoKUgpSygoKClIKCgpSCgoKUgoKUgoKClIKCgoKCgoKCggAJBIKCgg==", "101-101:1;101-101:2")]
[assembly: GoPositionMap("rebound.go", "rebound.cs", "AAwU")]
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
    internal partial struct dirent {}
    [GoLocalName("DE", Underlying = typeof(object))] public partial interface DEᴅ {}
    public partial interface DI {}
    public partial interface EIAᴛ1 {}
    [GoLocalName("LI", Underlying = typeof(go.DefinedTypeOverLiteralAlias.lib_package.IAᴛ1))] public partial interface LIᴅ {}
    public partial interface REI {}
    [GoLocalName("XE", Underlying = typeof(object))] public partial interface XEᴅ {}
    public partial interface XI {}
    public partial struct DAA {}
    public partial struct DAR {}
    public partial struct DCH {}
    public partial struct DM {}
    public partial struct DNA {}
    public partial struct DP {}
    public partial struct DS {}
    public partial struct DST {}
    public partial struct LAR {}
    public partial struct LCH {}
    public partial struct LM {}
    public partial struct LP {}
    public partial struct LS {}
    public partial struct RP {}
    public partial struct STAᴛ1 {}
    public partial struct XAR {}
    public partial struct XCH {}
    public partial struct XM {}
    public partial struct XP {}
    public partial struct XS {}
    public partial struct XST {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸDefinedTypeOverLiteralAliasꓸlib() => builtin.initPackage(typeof(DefinedTypeOverLiteralAlias.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(io.fs_package));
    // </ImportInitializers>
}
