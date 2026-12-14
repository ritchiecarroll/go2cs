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
[assembly: GoFieldAccess(typeof(ArrA))]
[assembly: GoFieldAccess(typeof(E))]
[assembly: GoFieldAccess(typeof(GKids<>))]
[assembly: GoFieldAccess(typeof(Message))]
[assembly: GoFieldAccess(typeof(MessageL1))]
[assembly: GoFieldAccess(typeof(Messages))]
[assembly: GoFieldAccess(typeof(Outer))]
[assembly: GoFieldAccess(typeof(RKids))]
[assembly: GoFieldAccess(typeof(SHolder))]
[assembly: GoFieldAccess(typeof(Schema))]
[assembly: GoFieldAccess(typeof(SchemaProps))]
[assembly: GoFieldAccess(typeof(go.go.twinlib_package.Kids))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AHfGAYKCgqaCgoKUppSCgoKCgoKCgoSCqIKCgqaCgoKCgoKClKKCgoSCgoKCgqaCgoKmgoKCgoKCgoKUgpSCgoKC2IKCgoKClIKCgoKmgoKCgoKCgoKClIKCgoKCgoKmgoKCguaCgoKCopQABxaCgoKCgoKClIKmgoKCgoKUpoKCgoKCgoKClIKCgoKCpoKCgoKCgoKCgoKC", "", "", "162=TypeOf/3/3/1,Comparable/3/3/1;201=DeepEqual/1/1/1;239=DeepEqual/2/2/1;288=TypeOf/1/2/1,Field/1/2/1,TypeOf/2/2/1,Field/2/2/1")]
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
    [GoBoxViews] [GoValueClone("b")] public partial struct ArrA {}
    [GoValueClone("arr")] public partial struct ArrB {}
    public partial struct ChanA {}
    public partial struct ChanB {}
    public partial struct DHolder {}
    public partial struct DNode {}
    [GoBoxViews] public partial struct E {}
    [GoBoxViews] [GoValueClone("v")] public partial struct GKids<T> {}
    [GoValueClone("g")] public partial struct GNode<T> {}
    public partial struct Inner {}
    [GoBoxViews] public partial struct Message {}
    [GoBoxViews] public partial struct MessageL1 {}
    [GoBoxViews] public partial struct Messages {}
    public partial struct ONode {}
    [GoBoxViews] public partial struct Outer {}
    public partial struct PHolder {}
    [GoBoxViews] public partial struct RKids {}
    public partial struct RNode {}
    [GoBoxViews] public partial struct SHolder {}
    public partial struct SNode {}
    [GoBoxViews] public partial struct Schema {}
    [GoBoxViews] public partial struct SchemaProps {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    // </ImportInitializers>
}
