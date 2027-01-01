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
using lib = go.ForeignPairStructConversion.lib_package;
using other = go.ForeignPairStructConversion.other_package;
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
[assembly: GoTypeAlias("P", "go.ForeignPairStructConversion.lib_package.Pitch")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<go.ForeignPairStructConversion.lib_package.Pairsᴛ1, lib.Pair>]
[assembly: GoImplicitConv<go.ForeignPairStructConversion.lib_package.Rowsᴛ1, lib.Record>]
[assembly: GoImplicitConv<go.ForeignPairStructConversion.lib_package.Rowsᴛ1, lib.Table>]
[assembly: GoImplicitConv<lib.Holder, other.Part>]
[assembly: GoImplicitConv<lib.Note, other.Note>]
[assembly: GoImplicitConv<lib.Pair, go.ForeignPairStructConversion.lib_package.Pairsᴛ1>]
[assembly: GoImplicitConv<lib.Pitch, lib.Twin>]
[assembly: GoImplicitConv<lib.Pitch, other.Pitch>]
[assembly: GoImplicitConv<lib.Record, go.ForeignPairStructConversion.lib_package.Rowsᴛ1>]
[assembly: GoImplicitConv<lib.Record, lib.Table>]
[assembly: GoImplicitConv<lib.Rest, other.Rest>]
[assembly: GoImplicitConv<lib.Signals, other.Watch>]
[assembly: GoImplicitConv<lib.Table, go.ForeignPairStructConversion.lib_package.Rowsᴛ1>]
[assembly: GoImplicitConv<lib.Table, lib.Record>]
[assembly: GoImplicitConv<lib.Twin, lib.Pitch>]
[assembly: GoImplicitConv<other.Note, lib.Note>]
[assembly: GoImplicitConv<other.Part, lib.Holder>]
[assembly: GoImplicitConv<other.Pitch, lib.Pitch>]
[assembly: GoImplicitConv<other.Pitch, other.Tagged>]
[assembly: GoImplicitConv<other.Rest, lib.Rest>]
[assembly: GoImplicitConv<other.Tagged, lib.Pitch>]
[assembly: GoImplicitConv<other.Tagged, other.Pitch>]
[assembly: GoImplicitConv<other.Watch, lib.Signals>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.ForeignPairStructConversion.lib_package.Pitch))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 125, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABJGgoKolJSUlJSUlIKCloKCgpaCloKCloKWgpaWgpaWgoKCgoKCgpaCloKCloKCgoKWgoKCgoKCgoKClpaUlLS0uIKUgpSQpIKUgqiClpSClII=", "146-146:1;152-152:2", "", "", "139:17")]
[assembly: GoPositionMap("nested.go", "nested.cs", "AAkUoqgAAhKmooKCqIKCiIKClIiIgpSIgoiogoKCgoKClIKCgpSCgoKClIKClIKClIKClIKCgoKUgoKCgoKUlIKCgg==", "", "", "37=NewPair/1/1/3;38=NewPair/1/1/3")]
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
    internal partial struct holder {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸForeignPairStructConversionꓸlib() => builtin.initPackage(typeof(ForeignPairStructConversion.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸForeignPairStructConversionꓸother() => builtin.initPackage(typeof(ForeignPairStructConversion.other_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
