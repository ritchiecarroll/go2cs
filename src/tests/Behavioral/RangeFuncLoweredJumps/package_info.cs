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
[assembly: GoPositionMap("main.go", "main.cs", "AAgkhIKCgriogoKCgICAgIKAgICAgoKAlIKQgICAkoKQgqiCgoKAgICAgoCAgICCgoCUgpCAgICSgpCCqoKCgoCAgICCgoCAgIKCgICAgpSApICkgKSCgpSCpoKQgICAkICSgpCAgICQgICSgpCCqKKAgICAgIKAgICAgoKCgJSQgICSkICAgJKCgqiCgoKCgoCAgICAgoCAgICCgoKCgJSQgICSkICAgJKogoKCgoCAgICAgIKCgoKAlJCAgICyqIKCgpKCgoCAgICAgoKAlIKAlIKAlIKQgICAkICAkICA9oKUgICAgICCgoCUgpCAgICSxKiCgoCAgICAgoKSgICAgIKCgJSCgJSCgJSCkICAgJCAgJCAgMSCgpCCqIKCgICAgIKCgoKClIKUxoKUgoKQgqiAgIKCgoCAgICCgICAgIKCgICUgoCUgoCUgoCUgpCAgJCAgJKQgICAkICSgoKqgoKigJKAgICAgIKCgJSCgJSCkICAgJCAgJK0gpqigoCAgICCkoCSgoKmgoKUgpSCgJSUgpCAgICSgoKqooKAgICAgoKSgJKCgqaCgICAgIKCgoCUgoCUgoCUgoCUgpCAgICQgICQgICQgICStIKQgqqigoKAgICAgICCgICAgIKCgJSCgoCUgpCAgJCAgJKQgICAsqqigoCAgICAgoKAgICAgIKAgICAgoKCgoCUkICAkpCAgICygpCCpoKCgoKCgoKCgoKCkpKSgoKCgoKC", "20-26:1;34-42:1;35-40:1.1;50-58:1;51-56:1.1;67-93:1;69-91:1.1;71-89:1.1.1;99-106:1;100-105:1.1;118-126:1;119-125:1.1;135-141:1;152-163:1;169-174:2;183-201:1;186-197:1.1;208-226:1;234-250:1;235-249:1.1;261-261:1;262-270:2;281-302:1;282-289:1.1;283-283:1.1.1;312-341:1;314-321:1.1;315-315:1.1.1;322-337:1.2;350-361:1;351-360:1.1;369-381:1;371-379:1.1;372-378:1.1.1", "", "", "", "484:49,485:13,531:55,532:17,577:56,578:17", "", "261-271:keptOuter-range1;290-299:keptInner-range2:keptInner-range1;322-338:threeMixed-range2:threeMixed-range1")]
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
