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
using dom = go.DefinedForeignStructChain.dom_package;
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
[assembly: GoImplicitConv<box<nint>, ownInt>]
[assembly: GoImplicitConv<dom.Body, dom.Other>]
[assembly: GoImplicitConv<dom.Box, dom.BoxOver2>]
[assembly: GoImplicitConv<dom.BoxOver, ownBox>]
[assembly: GoImplicitConv<dom.BoxOver2, dom.Box>]
[assembly: GoImplicitConv<dom.BoxOver2, ownBox>]
[assembly: GoImplicitConv<dom.Deep, dom.Body>]
[assembly: GoImplicitConv<dom.Deep, dom.Other>]
[assembly: GoImplicitConv<dom.Deep, dom.User>]
[assembly: GoImplicitConv<dom.Deep, ownDeep>]
[assembly: GoImplicitConv<dom.Deep, plain>]
[assembly: GoImplicitConv<dom.Deep, unnamed_lit>]
[assembly: GoImplicitConv<dom.GenInt, ownInts>]
[assembly: GoImplicitConv<dom.GenInts, ownInt>]
[assembly: GoImplicitConv<dom.Grid, dom.GridOver2>]
[assembly: GoImplicitConv<dom.GridOver2, dom.Grid>]
[assembly: GoImplicitConv<dom.Nest, dom.NestOver2>]
[assembly: GoImplicitConv<dom.Nest, ownNest>]
[assembly: GoImplicitConv<dom.NestOver2, dom.Nest>]
[assembly: GoImplicitConv<dom.NestOver2, ownNest>]
[assembly: GoImplicitConv<dom.OtherBody, dom.PostUser>]
[assembly: GoImplicitConv<dom.OtherBody, dom.User>]
[assembly: GoImplicitConv<dom.PostUser, dom.OtherBody>]
[assembly: GoImplicitConv<dom.PostUser, dom.User>]
[assembly: GoImplicitConv<dom.PostUser, ownDeep>]
[assembly: GoImplicitConv<dom.Rival<nint>, ownInt>]
[assembly: GoImplicitConv<dom.Twin, dom.PostUser>]
[assembly: GoImplicitConv<dom.TwinBody, dom.Deep>]
[assembly: GoImplicitConv<dom.TwinBody, dom.PostUser>]
[assembly: GoImplicitConv<dom.TwinBody, dom.User>]
[assembly: GoImplicitConv<dom.User, dom.Deep>]
[assembly: GoImplicitConv<dom.User, dom.PostUser>]
[assembly: GoImplicitConv<dom.User, dom.Twin>]
[assembly: GoImplicitConv<dom.User, dom.TwinBody>]
[assembly: GoImplicitConv<dom.User, own>]
[assembly: GoImplicitConv<dom.User, ownDeep>]
[assembly: GoImplicitConv<dom.User, plain>]
[assembly: GoImplicitConv<own, dom.Deep>]
[assembly: GoImplicitConv<own, dom.TwinBody>]
[assembly: GoImplicitConv<ownBox, dom.BoxOver>]
[assembly: GoImplicitConv<ownDeep, dom.User>]
[assembly: GoImplicitConv<ownDeep, plain>]
[assembly: GoImplicitConv<ownInt, dom.GenInts>]
[assembly: GoImplicitConv<ownInts, box<nint>>]
[assembly: GoImplicitConv<ownInts, dom.Rival<nint>>]
[assembly: GoImplicitConv<ownNest, dom.NestOver2>]
[assembly: GoImplicitConv<ownStr, ownGen<@string>>]
[assembly: GoImplicitConv<plain, dom.Deep>]
[assembly: GoImplicitConv<plain, own>]
[assembly: GoImplicitConv<unnamed_lit, dom.Deep>]
[assembly: GoImplicitConv<unnamed_lit, dom.OtherBody>]
[assembly: GoImplicitConv<unnamed_lit, dom.PostUser>]
[assembly: GoImplicitConv<unnamed_lit, own>]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.DefinedForeignStructChain.dom_package.PostUser))]
[assembly: GoFieldAccess(typeof(go.DefinedForeignStructChain.dom_package.TwinBody))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABIsAAwWgoKCgoKCgqiCgoKCgpSCgqiCgoKC9oKIlIKCgqaCgoCSlIKCpoKCgoKCgpSCgoKCqIKCgqaCgoKCgoKC", "79-79:1")]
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
    [GoValueClone("V")] internal partial struct box<T> {}
    internal partial struct own {}
    internal partial struct ownBox {}
    internal partial struct ownDeep {}
    internal partial struct ownGen<T> {}
    internal partial struct ownInt {}
    internal partial struct ownInts {}
    internal partial struct ownNest {}
    internal partial struct ownPair<T> {}
    internal partial struct ownStr {}
    internal partial struct plain {}
    internal partial struct unnamed_lit {}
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
