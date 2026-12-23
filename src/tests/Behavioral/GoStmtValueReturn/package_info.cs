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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 32, 5, 0)]
[assembly: GoBoundedGoroutine("main.cs", 35, 5, 1)]
[assembly: GoBoundedGoroutine("main.cs", 38, 5, 2)]
[assembly: GoBoundedGoroutine("main.cs", 42, 5, 3)]
[assembly: GoBoundedGoroutine("main.cs", 47, 5, 4)]
[assembly: GoBoundedGoroutine("main.cs", 50, 5, 5)]
[assembly: GoBoundedGoroutine("main.cs", 80, 5, 7)]
[assembly: GoBoundedGoroutine("main.cs", 85, 5, 8)]
[assembly: GoBoundedGoroutine("main.cs", 90, 5, 9)]
[assembly: GoBoundedGoroutine("main.cs", 96, 9, 10)]
[assembly: GoBoundedGoroutine("main.cs", 103, 5, 11)]
[assembly: GoBoundedGoroutine("main.cs", 108, 5, 12)]
[assembly: GoBoundedGoroutine("main.cs", 113, 5, 13)]
[assembly: GoBoundedGoroutine("main.cs", 118, 5, 14)]
[assembly: GoBoundedGoroutine("main.cs", 123, 5, 15)]
[assembly: GoBoundedGoroutine("main.cs", 137, 5, 17)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "7pyCgoKqgoKqgoKqgqaClIKUgpSClJCSlIIAARCCkJKUAAESgoKClJSUAAcQgoKCkJKCkJKCkJKCgpCAkpSQkoKQkoKQkoKQkoKQkoKQkpKCgqKQkoKCgg==", "51-51:1;63-66:2;64-64:2.1;76-82:3;96-96:1;98-98:2;100-100:3;103-103:4;106-106:5;108-108:6;110-110:7;112-112:8;114-114:9;116-116:10;120-123:11;121-121:11.1", "", "", "32:15,35:15,38:15", "52:46,53:13,139:59,140:13")]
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
    internal partial struct label {}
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
