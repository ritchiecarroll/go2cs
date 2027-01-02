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

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(2, "4c9642a1d33643c6")]
[assembly: go.golib.GoInlineArrayType("inFrame")]
[assembly: go.golib.GoInlineArrayType("inRows")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(@event))]
[assembly: GoFieldAccess(typeof(arr2))]
[assembly: GoFieldAccess(typeof(cell))]
[assembly: GoFieldAccess(typeof(elems))]
[assembly: GoFieldAccess(typeof(emb))]
[assembly: GoFieldAccess(typeof(envelope))]
[assembly: GoFieldAccess(typeof(gen<>))]
[assembly: GoFieldAccess(typeof(head))]
[assembly: GoFieldAccess(typeof(inFrame))]
[assembly: GoFieldAccess(typeof(inWord))]
[assembly: GoFieldAccess(typeof(inWords))]
[assembly: GoFieldAccess(typeof(inline_box))]
[assembly: GoFieldAccess(typeof(keyed))]
[assembly: GoFieldAccess(typeof(kks))]
[assembly: GoFieldAccess(typeof(line))]
[assembly: GoFieldAccess(typeof(more))]
[assembly: GoFieldAccess(typeof(nest))]
[assembly: GoFieldAccess(typeof(num))]
[assembly: GoFieldAccess(typeof(only))]
[assembly: GoFieldAccess(typeof(onlyNest))]
[assembly: GoFieldAccess(typeof(onlyRefs))]
[assembly: GoFieldAccess(typeof(outer))]
[assembly: GoFieldAccess(typeof(pt))]
[assembly: GoFieldAccess(typeof(refs))]
[assembly: GoFieldAccess(typeof(str))]
[assembly: GoFieldAccess(typeof(two))]
[assembly: GoFieldAccess(typeof(wide))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("arrays.go", "arrays.cs", "AB08goKCgoKigoKClIKCgoKCsoKCgpaCgoKCgpaCgoKCgoKC", "31-40:1;41-51:2;53-59:3;61-69:4")]
[assembly: GoPositionMap("inline.go", "inline.cs", "AB02ooKCgoKCgoKCguaCgoKUgoKCgoSC")]
[assembly: GoPositionMap("main.go", "main.cs", "ADBGgoKCpoKUlIKCgoL2goKCgrKClIKCgoKCgpSCgoKCgpSCgoKCgpSCgpSCgoKCgpSCgoKCgoKClIKClIKCgoKCgoKClIKCgoKCgoKClIKIgoKCgoKC", "36-40:1;54-60:1;61-68:2;69-75:3;76-82:4;83-86:5;87-93:6;94-102:7;103-106:8;107-116:9;117-126:10;127-139:11", "", "", "", "50:39,51:9")]
[assembly: GoPositionMap("through.go", "through.cs", "ACZKkqSCloKCgoKCgoKCsoKCgoKCuIKCgoKCgoKCgoKCgoKUgoKCgoKClIKCgoKCgoKCgoKCgoKCgoKClIKCgoKC8oKCgpaCgoKCgoKCgpaCgoKCgoKCgoKCgoKC", "45-61:1;62-76:2;77-84:3;85-103:4;104-114:5;116-125:6;127-141:7")]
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
    [GoBoxViews] internal partial struct @event {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct arr2 {}
    [GoBoxViews] internal partial struct cell {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct elems {}
    [GoBoxViews] [GoValueClone("head")] internal partial struct emb {}
    [GoBoxViews] internal partial struct envelope {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct gen<T> {}
    internal partial struct grid {}
    [GoBoxViews] [GoValueClone("magic", "tail")] internal partial struct head {}
    internal partial struct inBytes {}
    [GoBoxViews] internal partial struct inFrame {}
    internal partial struct inWord {}
    internal partial struct inWords {}
    [GoBoxViews] [GoLocalName("box")] internal partial struct inline_box {}
    internal partial struct key {}
    [GoBoxViews] [GoValueClone("k")] internal partial struct keyed {}
    internal partial struct kk {}
    [GoBoxViews] [GoValueClone("k")] internal partial struct kks {}
    [GoBoxViews] [GoValueClone("c")] internal partial struct line {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct more {}
    [GoBoxViews] [GoValueClone("m")] internal partial struct nest {}
    [GoBoxViews] internal partial struct num {}
    [GoBoxViews] [GoValueClone("o")] internal partial struct one_t {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct only {}
    [GoBoxViews] [GoValueClone("o")] internal partial struct onlyNest {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct onlyRefs {}
    [GoBoxViews] [GoValueClone("@in")] internal partial struct outer {}
    [GoBoxViews] internal partial struct pt {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct refs {}
    [GoBoxViews] internal partial struct str {}
    [GoBoxViews] [GoValueClone("a")] internal partial struct two {}
    [GoBoxViews] [GoValueClone("k")] internal partial struct wide {}
    public partial struct inAddr {}
    public partial struct inRows {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}
