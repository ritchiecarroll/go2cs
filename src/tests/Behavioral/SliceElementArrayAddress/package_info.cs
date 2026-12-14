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

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(S))]
[assembly: GoFieldAccess(typeof(counter))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(mid))]
[assembly: GoFieldAccess(typeof(outer))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("main.cs", 237, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAoaACEmqIKCgoKmgoKmgoKmooKmgoKCgqaCgoKCgqaCgoKCpoKCgoKCgoKogoKCgoKCpoKCgu7qgoKCgpSCgoIADhKCgoKClIKCgpSCgoLcpIKCpoKCgpSCggAMEoKCgoKCAAoQgoKCgpSogoKSkoKCopCSkoKCqIKCgoKolNiCgoKCgoKCgoKogoKSkpKCqIKCgqKSkpKShIKSkpKCggAJDoKCgoKCgoKCgqiCgoKCgoKCpoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgg==", "201-203:1;205-208:2;206-206:2.1;243-246:1;254-259:1;262-265:2", "", "229=Invoke/1/1/2;278=Invoke/1/1/3;291=Invoke/1/1/5;304=Invoke/1/1/3", "", "239:57,240:13")]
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
    [GoBoxViews] internal partial struct counter {}
    [GoBoxViews] internal partial struct holder {}
    [GoBoxViews] internal partial struct mid {}
    [GoBoxViews] [GoValueClone("mids")] internal partial struct outer {}
    [GoBoxViews] internal partial struct pmid {}
    [GoBoxViews] [GoValueClone("mids")] internal partial struct pouter {}
    [GoBoxViews] [GoValueClone("cells")] internal partial struct row {}
    internal partial struct sh {}
    [GoBoxViews] [GoValueClone("Δslots")] internal partial struct slots {}
    internal partial struct wrap {}
    internal partial struct wrap2 {}
    public partial struct A1 {}
    public partial struct A2 {}
    public partial struct A3 {}
    public partial struct Ap {}
    public partial struct Arr {}
    [GoValueClone("e")] public partial struct E {}
    [GoValueClone("e")] public partial struct E3 {}
    [GoBoxViews] [GoValueClone("f")] public partial struct El {}
    [GoBoxViews] public partial struct Elp {}
    public partial struct Ep {}
    public partial struct Grid {}
    [GoValueClone("a")] public partial struct Hp {}
    [GoBoxViews] public partial struct O {}
    [GoBoxViews] [GoValueClone("f")] public partial struct R {}
    [GoBoxViews] [GoValueClone("E3")] public partial struct R3 {}
    public partial struct Row {}
    [GoBoxViews] public partial struct S {}
    public partial struct Sa {}
    public partial struct Sl {}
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
