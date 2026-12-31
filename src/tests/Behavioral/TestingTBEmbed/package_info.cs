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
[assembly: GoDynamicTypeLift("7374727563747b74657374696e672e54427d", "main_v")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(overFake), "private", "TB")]
[assembly: GoImplement(typeof(generic<>), typeof(testing_package.TB), Promoted = true)]
[assembly: GoImplement<@base, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<both, testing_package.TB>(Promoted = true)]
[assembly: GoImplement<both, testing_package.TB>]
[assembly: GoImplement<fake, testingT>(Pointer = true)]
[assembly: GoImplement<fake, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<generic<nint>, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<generic<nint>, testing_package.TB>]
[assembly: GoImplement<holdsT, go.TestingTBEmbed.lib_package.Reporter>(Pointer = true)]
[assembly: GoImplement<holdsT, go.TestingTBEmbed.lib_package.Reporter>]
[assembly: GoImplement<holdsT, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<holdsTValue, go.TestingTBEmbed.lib_package.Reporter>(Pointer = true)]
[assembly: GoImplement<holdsTValue, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<main_v, testing_package.TB>(Promoted = true)]
[assembly: GoImplement<overFake, go.TestingTBEmbed.lib_package.Reporter>(Pointer = true)]
[assembly: GoImplement<overFake, go.TestingTBEmbed.lib_package.Reporter>]
[assembly: GoImplement<overFake, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<viaBoth, testing_package.TB>]
[assembly: GoImplement<viaPointer, testingT>]
[assembly: GoImplement<viaPointer, testing_package.TB>]
[assembly: GoImplement<wrapped, testing_package.TB>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(fake))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AGkgooKU2KIACBKgogDhAhyg7oKCgqaCgpSkgICk1IKCgoKCgoK0goKCgoKClIKCgoKClIKClIKCgoKCgoCSgoKWgoI=", "105-108:1;106-106:1.1", "", "559=Invoke/1/1/3", "", "560:46,561:13")]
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
    internal partial interface testingT {}
    internal partial struct @base {}
    internal partial struct both {}
    internal partial struct fake {}
    [GoValueClone("v")] internal partial struct generic<T> {}
    internal partial struct holdsT {}
    internal partial struct holdsTValue {}
    internal partial struct logger {}
    internal partial struct main_v {}
    internal partial struct overFake {}
    internal partial struct viaBoth {}
    internal partial struct viaPointer {}
    internal partial struct wrapped {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸTestingTBEmbedꓸlib() => builtin.initPackage(typeof(TestingTBEmbed.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}
