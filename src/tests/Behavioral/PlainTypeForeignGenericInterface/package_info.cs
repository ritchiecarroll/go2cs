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
[assembly: GoImplement(typeof(Embeds), typeof(Option<>))]
[assembly: GoImplement(typeof(EmbedsPtr), typeof(Option<>))]
[assembly: GoImplement(typeof(Fn), typeof(Option<>))]
[assembly: GoImplement(typeof(List), typeof(Option<>))]
[assembly: GoImplement(typeof(None), typeof(Option<>))]
[assembly: GoImplement(typeof(None), typeof(Option<>), Pointer = true)]
[assembly: GoImplement(typeof(None), typeof(go.PlainTypeForeignGenericInterface.lib_package.Keyed<,>))]
[assembly: GoImplement(typeof(None), typeof(go.PlainTypeForeignGenericInterface.lib_package.Option<>))]
[assembly: GoImplement(typeof(None), typeof(local_getter<>))]
[assembly: GoImplement(typeof(Table), typeof(Option<>))]
[assembly: GoImplement(typeof(bytes_package.Buffer), typeof(Reader<>), Pointer = true)]
[assembly: GoImplement(typeof(go.PlainTypeForeignGenericInterface.lib_package.Named), typeof(Option<>))]
[assembly: GoImplement(typeof(go.PlainTypeForeignGenericInterface.lib_package.Named), typeof(go.PlainTypeForeignGenericInterface.lib_package.Option<>))]
[assembly: GoImplement(typeof(go.PlainTypeForeignGenericInterface.lib_package.Node), typeof(Option<>), Pointer = true)]
[assembly: GoImplement(typeof(go.PlainTypeForeignGenericInterface.lib_package.Node), typeof(go.PlainTypeForeignGenericInterface.lib_package.Option<>), Pointer = true)]
[assembly: GoImplement<Embeds, Namer>]
[assembly: GoImplement<EmbedsPtr, Namer>]
[assembly: GoImplement<List, Namer>(Pointer = true)]
[assembly: GoImplement<List, Namer>]
[assembly: GoImplement<None, Namer>(Pointer = true)]
[assembly: GoImplement<None, Namer>]
[assembly: GoImplement<None, Option<nint>>]
[assembly: GoImplement<Table, Namer>(Pointer = true)]
[assembly: GoImplement<Table, Namer>]
[assembly: GoImplement<go.PlainTypeForeignGenericInterface.lib_package.Node, Option<nint>>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(go.PlainTypeForeignGenericInterface.lib_package.Node))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "ABYoAAoSuLjYgoKCgoKCgoKCgoKCgtiCAAgEooaCgqaCgqaCgoKmsoKUlIKmgoKCpoKUppSClKSUpKSUpoKCgoKCgoKCggAKAoKCwoKCgoKCgoKCkpKSgoKCgJKC", "52-52:1;88-88:1;92-96:1;148-148:1", "", "", "", "111:45,112:9,187:40,188:9")]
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
    [GoLocalName("getter")] internal partial interface local_getter<T> {}
    [GoLocalName("loc")] internal partial struct local_loc<T> {}
    public partial interface Namer {}
    public partial interface Option<T> {}
    public partial interface Reader<T> {}
    public partial struct Embeds {}
    public partial struct EmbedsPtr {}
    public partial struct List {}
    public partial struct None {}
    public partial struct S<T> {}
    public partial struct Table {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    // </ImportInitializers>
}
