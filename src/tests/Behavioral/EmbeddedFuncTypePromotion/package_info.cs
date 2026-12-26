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
[assembly: GoDynamicTypeLift("696e746572666163657b476574286b657920737472696e672920737472696e677d", "main_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b4e616d65282920737472696e677d", "main_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b5477696365287820696e742920696e747d", "main_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(holder<>), typeof(runner<>))]
[assembly: GoImplement<Client, Pinger>(Pointer = true)]
[assembly: GoImplement<Client, Pinger>]
[assembly: GoImplement<byPointer<nint>, runner<nint>>]
[assembly: GoImplement<cellHolder<@string, nint>, oncer<nint>>]
[assembly: GoImplement<cellHolder<@string, nint>, putter<nint>>(Pointer = true)]
[assembly: GoImplement<cellPointer<@string>, putter<@string>>]
[assembly: GoImplement<deep<nint>, runner<nint>>(Pointer = true)]
[assembly: GoImplement<deep<nint>, runner<nint>>]
[assembly: GoImplement<holder<@string>, runner<@string>>]
[assembly: GoImplement<holder<nint>, runner<nint>>]
[assembly: GoImplement<holder<nint>, setter<nint>>(Pointer = true)]
[assembly: GoImplement<keyed<@string, @string>, runner<@string>>]
[assembly: GoImplement<keyed<@string, nint>, runner<nint>>]
[assembly: GoImplement<keyed<nint, @string>, oncer<@string>>(Pointer = true)]
[assembly: GoImplement<pairHolder<nint, @string>, flipper<nint, @string>>]
[assembly: GoImplement<redisClient, Pinger>]
[assembly: GoImplement<redisClient, pingProcessor>(Pointer = true)]
[assembly: GoImplement<redisClient, pingProcessor>]
[assembly: GoImplement<server, go.EmbeddedFuncTypePromotion.fnlib_package.Server>(Pointer = true)]
[assembly: GoImplement<server, go.EmbeddedFuncTypePromotion.fnlib_package.Server>]
[assembly: GoImplement<typeDecoder, Decoder>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Client))]
[assembly: GoFieldAccess(typeof(cell<>))]
[assembly: GoFieldAccess(typeof(cellHolder<,>))]
[assembly: GoFieldAccess(typeof(typeDecoder))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("generic.go", "generic.cs", "AAgQlKCmACU8lKKCAAcQABgklJSCgpSCgoKClIKUgoKClIKCgpSCgoK0goKUgg==", "78-78:1;79-79:2;85-85:3;85-85:4;92-92:5")]
[assembly: GoPositionMap("main.go", "main.cs", "AAoYlJagAA0clO6CgpKmAAkS2gAdLIKClIKUgpSCloKClIKUgpSClIKUgpSClIKWgoKClIKCgoKCgoKWgpKCgoKUgg==", "83-83:1;109-109:2")]
[assembly: GoPositionMap("tie.go", "tie.cs", "AAsWAFGUAdiCgoKClKqCgoKCgoKCgoKCgoKCgoKCgg==")]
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
    internal partial interface flipper<A, B> {}
    internal partial interface main_type {}
    internal partial interface main_typeᴛ1 {}
    internal partial interface main_typeᴛ2 {}
    internal partial interface oncer<T> {}
    internal partial interface pingProcessor {}
    internal partial interface putter<T> {}
    internal partial interface runner<T> {}
    internal partial interface setter<T> {}
    internal partial interface tieNamer {}
    internal partial struct baseClient {}
    internal partial struct both {}
    internal partial struct both2 {}
    internal partial struct bothG {}
    internal partial struct bothMap {}
    internal partial struct byPointer<T> {}
    [GoBoxViews] [GoValueClone("v")] internal partial struct cell<T> {}
    [GoBoxViews] [GoValueClone("cell", "key")] internal partial struct cellHolder<K, V> {}
    internal partial struct cellPointer<T> {}
    internal partial struct deep<T> {}
    internal partial struct deepTie {}
    internal partial struct fieldDeeper {}
    internal partial struct fieldTie {}
    internal partial struct funcFirst {}
    internal partial struct hasName {}
    internal partial struct holder<T> {}
    internal partial struct hooks {}
    internal partial struct inner {}
    [GoValueClone("key")] internal partial struct keyed<K, V> {}
    internal partial struct local {}
    internal partial struct localFirst {}
    internal partial struct one {}
    internal partial struct own {}
    [GoValueClone("key", "val")] internal partial struct pair<K, V> {}
    [GoValueClone("pair")] internal partial struct pairHolder<X, Y> {}
    internal partial struct ptrTie {}
    internal partial struct redisClient {}
    internal partial struct server {}
    [GoBoxViews] internal partial struct typeDecoder {}
    internal partial struct under {}
    internal partial struct wrapFunc {}
    internal partial struct wrapLocal {}
    public partial interface Decoder {}
    public partial interface Pinger {}
    public partial struct Client {}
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
