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
[assembly: GoImplement<cell, runner>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(cell))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 344, 9, 0, false)]
[assembly: GoBoundedGoroutine("main.cs", 411, 9, 1)]
[assembly: GoBoundedGoroutine("main.cs", 553, 9, 2)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAwckoCAoqKClKaCgoKSgoKCgpS2goKCgoKSgoCAkoKClIKUgraCgoKSoqKCkICAkoKUkraCgpKSgoKSgoCAkoKClIKClMiCgoKigoKSgoKCgpS2goKCgoKCgoKClKaCgoKClIKCgpKCgoKUgpSCgraigoKCkoKCgpSClKSUgpKCgoKUgpTElIKSgoKCxqaCgoKCkqKCgoKU6oKCgoKCgoKCksKigoKUkpKCgoKUtoKCgoKSsoCitIKClKaClIKCgoKCgoKSgpKiwpCSgoKClIKSlIKCgoKCgpKCgoK2koKCgoK2poKCkoKCgoKAgKKCgpS2goKCkpKCgoKCgoKCgoKClIK2goKCgpKCgICSgoKClKSmgoKCgoKClIKUxIKCgpS2goKCgoKClKaCgoKSgoCAgIKClIKQgoKUtqKCgpKCkoKUgpQAChSAgICApoKCgoKCgoKCkqKClIKCgpSmgoKCgoKCgoKCgoKCgoKCgoKCgoKCgJKC", "28-28:1;40-40:1;43-43:2;62-62:1;66-66:2;75-75:1;78-78:2;99-99:1;113-113:1;132-132:1;150-150:1;164-164:2;178-178:3;258-258:1;276-276:1;284-284:2;299-299:1;314-319:1;330-341:1;334-334:1.1;359-359:1;382-387:1;386-386:1.1;399-399:1;461-461:1", "191=main.cell.get;211=main.cell.get;212=main.cell.get;217=main.cell.get;218=main.cell.get;232=main.cell.get;233=main.cell.get;257=main.cell.get", "428=Invoke/1/1/11", "327:17,332:17,387:21,388:21,553:19", "340:57,341:13,389:48,390:13")]
[assembly: GoPositionMap("scope.go", "scope.cs", "+oKCpqqCgoK4goKUgoKCpqaigoKmgoKUgoKUgqampqKigqaCgpSCgriUgoKmgpSCgqa2prKigIK2gpSCgqa0gqbYpoKSkpKCgpSCgqaCgpSCgoKm", "131-147:1", "", "153=Invoke/1/1/16")]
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
    internal partial interface runner {}
    internal partial struct cell {}
    internal partial struct worker {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}
