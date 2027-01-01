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
using static go.BoundPastHiddenEmbed.positions_package;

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
[assembly: GoPositionMap("positions.go", "positions.cs", "ABckgLKAwrKSlIK4oKSigoKUprqCgpKCgoKCgoLCgoKSkoKCgJKCgJK0goKAkqSCgIKUgoKCgoKUmZ6CgrKUgoKAxMSCgpIACQiigoCigoKAooKCgsKCgoKQkoKCgpKCgoKCgoKCooKCgpKkgoKCooKCkoKCgpKUgoLmlICA", "24-24:1;103-103:1;106-106:2;113-116:3;114-114:3.1;118-118:4", "18=BoundPastHiddenEmbed/positions/lib.counter.Read;19=BoundPastHiddenEmbed/positions/lib.counter.Read;21=BoundPastHiddenEmbed/positions/lib.counter.Read;53=BoundPastHiddenEmbed/positions/lib.counter.Read;56=BoundPastHiddenEmbed/positions/lib.counter.Read;57=BoundPastHiddenEmbed/positions/lib.counter.Read;60=BoundPastHiddenEmbed/positions/lib.counter.Read;62=BoundPastHiddenEmbed/positions/lib.counter.Read;67=BoundPastHiddenEmbed/positions/lib.counter.Read;71=BoundPastHiddenEmbed/positions/lib.counter.Read;76=BoundPastHiddenEmbed/positions/lib.counter.Read;85=BoundPastHiddenEmbed/positions/lib.counter.Read;90=BoundPastHiddenEmbed/positions/lib.counter.Read;91=BoundPastHiddenEmbed/positions/lib.counter.Read;96=BoundPastHiddenEmbed/positions/lib.counter.Read;98=BoundPastHiddenEmbed/positions/lib.counter.Read;103=BoundPastHiddenEmbed/positions/lib.counter.Read;106=BoundPastHiddenEmbed/positions/lib.counter.Read;110=BoundPastHiddenEmbed/positions/lib.counter.Read;114=BoundPastHiddenEmbed/positions/lib.counter.Read;118=BoundPastHiddenEmbed/positions/lib.counter.Read;122=BoundPastHiddenEmbed/positions/lib.counter.Read;126=BoundPastHiddenEmbed/positions/lib.counter.Read;130=BoundPastHiddenEmbed/positions/lib.counter.Read;136=BoundPastHiddenEmbed/positions/lib.counter.Read;143=BoundPastHiddenEmbed/positions/lib.counter.Read", "185=Invoke/1/1/3", "", "187:91,188:13")]
// </GoSourcePositionMaps>

namespace go.BoundPastHiddenEmbed;

[GoPackage("positions")]
public static partial class positions_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct h {}
    internal partial struct rec {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸBoundPastHiddenEmbedꓸpositionsꓸlib() => builtin.initPackage(typeof(go.BoundPastHiddenEmbed.positions.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    // </ImportInitializers>
}
