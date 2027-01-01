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
[assembly: GoImplement<cat, speaker>]
[assembly: GoImplement<dog, speaker>(Pointer = true)]
[assembly: GoImplement<item, fmt_package.Stringer>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(1, "b1493a3f43370764")]
[assembly: go.golib.GoInlineArrayType("rtype")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(dog))]
[assembly: GoFieldAccess(typeof(emptyInterface))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(itabHeader))]
[assembly: GoFieldAccess(typeof(opaqueHeader))]
[assembly: GoFieldAccess(typeof(plainHeader))]
[assembly: GoFieldAccess(typeof(rec))]
[assembly: GoFieldAccess(typeof(rtype))]
[assembly: GoFieldAccess(typeof(words))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forms.go", "forms.cs", "ABosuO7uooKmxIKCooKSooKCgoKCgpSigpKUooKCgpSigoKUkJKQgJKigqTEtoKCooKCgoKClJKCgoI=", "51-60:1;61-65:2;66-71:3;72-76:4;77-77:5;78-78:6;79-87:7;88-97:8;98-103:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABw6lKCkgqaCgoKQgJKSgoKUkoKClIKAkoKAkoKAkoKClICSgICSkoKClJKigoKCgpSSooKCgriCgoKC", "40-40:1;41-45:2;46-50:3;52-52:4;54-54:5;56-56:6;58-60:7;61-61:8;62-62:9;63-67:10;68-75:11;76-82:12")]
[assembly: GoPositionMap("typed.go", "typed.cs", "ACM+uIKCgqaCgpSgpKCkggAHEKKCkpKmgoKCkpSSguSilKCAkoKAkoCAkoKAkoKQkoKAkoCSgJKggJKSooKClKKCgpSSgoKCgpSigoKCgpSCgoKUooKCgoKCgpSigoKUooKUgoKClJDWAAgEgoKSgoKCooKSgoKCgoKCgoKCgrg=", "36-40:1;68-70:1;71-74:2;75-77:3;78-78:4;80-80:5;81-81:6;83-83:7;85-85:8;87-87:9;88-88:10;89-89:11;90-90:12;91-96:13;97-101:14;102-108:15;109-115:16;116-120:17;121-129:18;130-134:19;135-138:20;139-143:21;144-144:22;150-169:1", "", "", "", "41:39,42:9")]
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
    internal partial interface speaker {}
    internal partial struct cat {}
    internal partial struct decoder {}
    internal partial struct dog {}
    internal partial struct emptyInterface {}
    internal partial struct faceWords {}
    [GoBoxViews] internal partial struct holder {}
    internal partial struct itabHeader {}
    internal partial struct item {}
    internal partial struct named {}
    internal partial struct opaque {}
    internal partial struct opaqueHeader {}
    internal partial struct pair<T> {}
    internal partial struct plainHeader {}
    internal partial struct plainWords {}
    internal partial struct rec {}
    internal partial struct rtype {}
    [GoBoxViews] internal partial struct stores_o {}
    internal partial struct words {}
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
