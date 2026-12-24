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
[assembly: GoDynamicTypeLift("696e746572666163657b76616c282920696e747d", "main_an")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<a<nint>, src<nint>>(Pointer = true)]
[assembly: GoImplement<b<@string, nint>, gen<nint>>(Pointer = true)]
[assembly: GoImplement<b<@string, nint>, gen<nint>>]
[assembly: GoImplement<b<@string, nint>, main_an>(Closed = true)]
[assembly: GoImplement<b<@string, nint>, ptrs>(Pointer = true, Closed = true)]
[assembly: GoImplement<b<@string, nint>, vals>(Closed = true)]
[assembly: GoImplement<b<nint, @string>, gen<@string>>]
[assembly: GoImplement<b<nint, @string>, strs>(Pointer = true, Closed = true)]
[assembly: GoImplement<deep<nint>, gen<slice<nint>>>(Pointer = true)]
[assembly: GoImplement<deep<nint>, ints>(Closed = true)]
[assembly: GoImplement<deep<nint>, ints>(Pointer = true, Closed = true)]
[assembly: GoImplement<emb<nint>, getInt>(Closed = true)]
[assembly: GoImplement<emb<nint>, getInt>(Pointer = true, Closed = true)]
[assembly: GoImplement<fo<nint>, libp>(Pointer = true, Closed = true)]
[assembly: GoImplement<fo<nint>, libv>(Closed = true)]
[assembly: GoImplement<foo<nint>, libp>(Closed = true)]
[assembly: GoImplement<foo<nint>, libp>(Pointer = true, Closed = true)]
[assembly: GoImplement<own<nint>, main_an>(Pointer = true, Closed = true)]
[assembly: GoImplement<own<nint>, ptrs>(Pointer = true, Closed = true)]
[assembly: GoImplement<own<nint>, vals>(Closed = true)]
[assembly: GoImplement<pb<nint>, ptrs>(Closed = true)]
[assembly: GoImplement<pb<nint>, ptrs>(Pointer = true, Closed = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(deep<>))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("spawn.cs", 59, 5, 0)]
[assembly: GoBoundedGoroutine("spawn.cs", 61, 5, 1)]
[assembly: GoBoundedGoroutine("spawn.cs", 63, 5, 2)]
[assembly: GoBoundedGoroutine("spawn.cs", 65, 5, 3)]
[assembly: GoBoundedGoroutine("spawn.cs", 67, 5, 4)]
[assembly: GoBoundedGoroutine("spawn.cs", 71, 5, 5)]
[assembly: GoBoundedGoroutine("spawn.cs", 74, 5, 6)]
[assembly: GoBoundedGoroutine("spawn.cs", 78, 5, 7)]
[assembly: GoBoundedGoroutine("spawn.cs", 81, 5, 8)]
[assembly: GoBoundedGoroutine("spawn.cs", 84, 5, 9)]
[assembly: GoBoundedGoroutine("spawn.cs", 88, 5, 10)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AA4egoKSoKKgogARIAA6VoKClIKClJKAgKLUgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKUgoI=", "81-81:1")]
[assembly: GoPositionMap("spawn.go", "spawn.cs", "7tiAgKKSoICigICigIAAFiyCgoKCgoKCgoKCgoKCkoKSgoKSgpKCgoKCgpI=", "", "", "", "59:15,63:15,65:15,67:15,71:15,74:15,78:15,81:15,84:15,88:15")]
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
    internal partial interface gen<V> {}
    internal partial interface getInt {}
    internal partial interface ints {}
    internal partial interface libp {}
    internal partial interface libv {}
    internal partial interface main_an {}
    internal partial interface ptrs {}
    internal partial interface src<V> {}
    internal partial interface strs {}
    internal partial interface vals {}
    [GoValueClone("v")] internal partial struct a<V> {}
    [GoValueClone("a", "k")] internal partial struct b<K, V> {}
    [GoValueClone("v")] internal partial struct cell<V> {}
    [GoBoxViews] internal partial struct deep<V> {}
    [GoValueClone("k")] internal partial struct emb<V> {}
    [GoValueClone("Box")] internal partial struct fo<V> {}
    internal partial struct foo<V> {}
    [GoBoxViews] [GoValueClone("cell")] internal partial struct over<T> {}
    [GoValueClone("a", "w")] internal partial struct own<V> {}
    internal partial struct pb<V> {}
    internal partial struct ptrwrap {}
    [GoBoxViews] internal partial struct twice {}
    [GoBoxViews] internal partial struct wrap {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
