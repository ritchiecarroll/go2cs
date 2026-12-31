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
[assembly: GoDynamicTypeLift("7374727563747b4b696473205374727563744c6f61644379636c6547656e657269632e45315b5374727563744c6f61644379636c6547656e657269632e547265655d3b204e20696e747d", "Tree_In")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<CA, Namer>(Pointer = true)]
[assembly: GoImplement<CA, Namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(A))]
[assembly: GoFieldAccess(typeof(B))]
[assembly: GoFieldAccess(typeof(Doc))]
[assembly: GoFieldAccess(typeof(E1<>))]
[assembly: GoFieldAccess(typeof(Emb))]
[assembly: GoFieldAccess(typeof(G1<>))]
[assembly: GoFieldAccess(typeof(G2<>))]
[assembly: GoFieldAccess(typeof(ListEmb))]
[assembly: GoFieldAccess(typeof(Node))]
[assembly: GoFieldAccess(typeof(Wrap<>))]
[assembly: GoFieldAccess(typeof(go.StructLoadCycleGeneric.lib_package.Pub))]
[assembly: GoFieldAccess(typeof(go.StructLoadCycleGeneric.lib_package.PubIn))]
[assembly: GoFieldAccess(typeof(go.StructLoadCycleGeneric.lib_package.Wrap<>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("blanks.go", "blanks.cs", "ABcugoKCAAsUgoKCgpKUgoKUgoKSpg==")]
[assembly: GoPositionMap("constraints.go", "constraints.cs", "ABAckILCgpQAFh4AEx6CgoKCgoKCgoKCgoKCgoKC")]
[assembly: GoPositionMap("main.go", "main.cs", "AAwagICAogAOGpSCgoKCgoKmgoKCgoKCgoKCgoKCgoKigoKCgoKC")]
[assembly: GoPositionMap("packages.go", "packages.cs", "ABgugoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoLCgoKCgoKC", "51-51:1")]
[assembly: GoPositionMap("shapes.go", "shapes.cs", "AFGKAYKCgoKCgoKCgoKClIKCgoKCgoKCgtSCgoKCkJKCgoKCgoKCooKClIKClIKClIKCwoI=", "97-97:1")]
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
    public partial interface Namer {}
    [GoBoxViews] public partial struct A {}
    [GoBoxViews] public partial struct B {}
    public partial struct BKids {}
    public partial struct BNode {}
    public partial struct BWrap<T> {}
    public partial struct Block {}
    public partial struct C {}
    public partial struct CA {}
    public partial struct CB {}
    public partial struct CK {}
    public partial struct Cmp<T> {}
    public partial struct Con<T> {}
    [GoValueClone("A", "Z")] public partial struct Deep<T> {}
    public partial struct Doc {}
    public partial struct E1<T> {}
    [GoBoxViews] public partial struct Emb {}
    [GoValueClone("Value")] public partial struct Expected<T> {}
    public partial struct F {}
    [GoBoxViews] [GoValueClone("X")] public partial struct G1<T> {}
    [GoBoxViews] public partial struct G2<T> {}
    [GoValueClone("X")] public partial struct H1<T> {}
    public partial struct H2<T> {}
    public partial struct KB {}
    public partial struct KC {}
    [GoValueClone("D")] public partial struct Link {}
    public partial struct List<T> {}
    [GoBoxViews] public partial struct ListEmb {}
    public partial struct Mine {}
    [GoValueClone("L")] public partial struct Node {}
    public partial struct PA {}
    public partial struct PB {}
    public partial struct PD {}
    [GoValueClone("Key")] public partial struct Pair<K, V> {}
    public partial struct Plain<T> {}
    public partial struct Ptrs<T> {}
    public partial struct Tree {}
    public partial struct Tree_In {}
    public partial struct Wrap<T> {}
    public partial struct chan2<T> {}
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
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    // </ImportInitializers>
}
