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

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAgkgoKCgt6CgoKAgICAgoCAgICCgoCUgpCAgICSgpCCqIKCgoCAgICCgICAgIKCgJSCkICAgJKCkIKqgoKCgICAgIKCgICAgoKAgICClICkgKSApIKClIKmgpCAgICQgJKCkICAgJCAgJKCkIKoooCAgICAgoCAgICCgoKAlJCAgJKQgICAkoKCqIKCgoKCgICAgICCgICAgIKCgoKAlJCAgJKQgICAkqiCgoKCgICAgICAgoKCgoCUkICAgLKogoKCkoKCgICAgICCgoCUgoCUgoCUgpCAgICQgICQgID2gpSAgICAgIKCgJSCkICAgJLEqIKCgICAgICCgpKAgICAgoKAlIKAlIKAlIKQgICAkICAkICAxIKCkIKogoKAgICAgoKCgoKUgpTGgpSCgpCCqICAgoKCgICAgIKAgICAgoKAgJSCgJSCgJSCgJSCkICAkICAkpCAgICQgJKCgqqCgqKAkoCAgICAgoKAlIKAlIKQgICAkICAkrSCmqKCgICAgIKSgJKCgqaCgpSClIKAlJSCkICAgJKCgqqigoCAgICCgpKAkoKCpoKAgICAgoKCgJSCgJSCgJSCgJSCkICAgJCAgJCAgJCAgJK0gpCCqqKCgoCAgICAgIKAgICAgoKAlIKCgJSCkICAkICAkpCAgICyqqKCgICAgICCgoCAgICAgoCAgICCgoKCgJSQgICSkICAgLKCkIKmgoKCgoKCgoKCgoKSkpKCgoKCgoI=", "19-25:1;32-40:1;33-38:1.1;48-56:1;49-54:1.1;65-91:1;67-89:1.1;69-87:1.1.1;97-104:1;98-103:1.1;116-124:1;117-123:1.1;133-139:1;150-161:1;167-172:2;181-199:1;184-195:1.1;206-224:1;232-248:1;233-247:1.1;259-259:1;260-268:2;279-300:1;280-287:1.1;281-281:1.1.1;310-339:1;312-319:1.1;313-313:1.1.1;320-335:1.2;348-359:1;349-358:1.1;367-379:1;369-377:1.1;370-376:1.1.1", "", "", "", "483:49,484:13,530:55,531:17,576:56,577:17", "", "259-269:keptOuter-range1;288-297:keptInner-range2:keptInner-range1;320-336:threeMixed-range2:threeMixed-range1")]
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
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    // </ImportInitializers>
}
