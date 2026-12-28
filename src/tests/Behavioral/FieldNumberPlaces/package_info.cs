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
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206d20676f3263732f4669656c644e756d626572506c616365732e6d61747269787d", "flatWalks_type")]
[assembly: GoDynamicTypeLift("7374727563747b7720666c6f617433323b206279746573205b355d5b335d696e74383b2070747320676f3263732f4669656c644e756d626572506c616365732e706169727d", "defined_in")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(4, "25c5ca4f88af610a")]
[assembly: go.golib.GoInlineArrayType("cell")]
[assembly: go.golib.GoInlineArrayType("mid")]
[assembly: go.golib.GoInlineArrayType("numbers")]
[assembly: go.golib.GoInlineArrayType("row")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(@in))]
[assembly: GoFieldAccess(typeof(T))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(defined))]
[assembly: GoFieldAccess(typeof(flat))]
[assembly: GoFieldAccess(typeof(mid))]
[assembly: GoFieldAccess(typeof(nestedTables_holder))]
[assembly: GoFieldAccess(typeof(numbers))]
[assembly: GoFieldAccess(typeof(outer))]
[assembly: GoFieldAccess(typeof(point))]
[assembly: GoFieldAccess(typeof(row))]
[assembly: GoFieldAccess(typeof(sheet))]
[assembly: GoFieldAccess(typeof(Δrecord))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("defined.go", "defined.cs", "AB48soKCpoKCgpSCgoKCgoKCgoKCgoKC", "31-35:1", "", "", "", "35:49,36:9")]
[assembly: GoPositionMap("flat.go", "flat.cs", "AA8iooKCpqaigpQACgqCgpSCgpSIgpSCgpSCgpSCgpaCgg==")]
[assembly: GoPositionMap("main.go", "main.cs", "ABs8lKKClIKCyoKClIKCgoKUgoKCgoKClIKUgqqUloKygoKCgoKUgoKCgpSCgoIACQaCgoKCgoKCgoKCgoKC", "", "", "62=Sprintf/1/2/1,Sprintf/2/2/1")]
[assembly: GoPositionMap("nested.go", "nested.cs", "ACxaAA0egqKCgoKCgoKCgpSCgoKktLS0tLSCgoLKAAoKgoKAgJKClpKAooCigKSYioKCloKC", "101-101:1;102-102:2;103-103:3;104-104:4;108-108:5;109-109:6;110-110:7")]
[assembly: GoPositionMap("rows.go", "rows.cs", "ABw6ooKSgoKUgpSCgoKCgoKmooKCggAIDoKCgoKCgpSCgoKCgg==")]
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
    [GoBoxViews] internal partial struct @in {}
    [GoBoxViews] internal partial struct cell {}
    [GoBoxViews] [GoValueClone("first", "@in", "tab")] internal partial struct defined {}
    [GoBoxViews] [GoValueClone("bytes", "pts")] internal partial struct defined_in {}
    [GoBoxViews] [GoValueClone("rows", "tail")] internal partial struct flat {}
    [GoBoxViews] [GoValueClone("m")] internal partial struct flatWalks_type {}
    internal partial struct matrix {}
    [GoBoxViews] internal partial struct mid {}
    [GoBoxViews] [GoLocalName("holder", Number = 1)] [GoValueClone("arr")] internal partial struct nestedTables_holder {}
    [GoBoxViews] internal partial struct numbers {}
    [GoBoxViews] [GoValueClone("arr", "t")] internal partial struct outer {}
    internal partial struct pair {}
    internal partial struct place {}
    [GoBoxViews] internal partial struct point {}
    [GoBoxViews] internal partial struct row {}
    [GoBoxViews] [GoValueClone("rows", "tail")] internal partial struct sheet {}
    internal partial struct table {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct Δrecord {}
    [GoBoxViews] [GoValueClone("arr")] public partial struct T {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
