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
[assembly: GoDynamicTypeLift("7374727563747b5820696e743b205920696e747d", "pointsᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<done, error>]
[assembly: GoImplement<done, fmt_package.Stringer>]
// </InterfaceImplementations>

// <ImplicitConversions>
[assembly: GoImplicitConv<point, pointsᴛ1>]
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAsigoKCgoKClIKCnIKCgoKegoKCgpSCgoKCggANJoKCgoKCgoKCgoKCgpSCgoKCgoKCABYwgoKCgoKUgoKCgpSCgpSCgpSCgoKUgoKUgoKCABYkgoKCgoKClIKUgpSCqoKUlLS0tLTEABculJSigoKClIKmlJSCgoK4gKSCgriUgoKmpoKCpoKUkpKEkt6CgoKC", "184-184:1;184-184:2;234-234:1;235-235:2;235-235:3;247-250:4;253-253:5;253-253:6;261-261:7;263-269:8;276-276:9;276-276:10;279-279:11;280-280:12;280-280:13;283-283:14;283-283:15")]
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
    internal partial struct ages {}
    internal partial struct byName {}
    internal partial struct calls {}
    internal partial struct chain {}
    internal partial struct checks {}
    internal partial struct cleanups {}
    internal partial struct count {}
    internal partial struct counts {}
    internal partial struct done {}
    internal partial struct flag {}
    internal partial struct flags {}
    internal partial struct label {}
    internal partial struct labels {}
    internal partial struct list<T> {}
    internal partial struct lookups {}
    internal partial struct makers {}
    internal partial struct nums {}
    internal partial struct point {}
    internal partial struct points {}
    internal partial struct pointsᴛ1 {}
    internal partial struct readings {}
    internal partial struct row {}
    internal partial struct rows {}
    internal partial struct small {}
    internal partial struct tags {}
    internal partial struct temps {}
    internal partial struct verdict {}
    internal partial struct wides {}
    internal partial struct words {}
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
