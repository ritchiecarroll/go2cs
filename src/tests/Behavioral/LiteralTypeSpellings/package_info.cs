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
[assembly: GoDynamicTypeLift("696e746572666163657b4d28616e79293b2068696428297d", "nestedEmbedSpellings_hidden")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d28616e79297d", "take_ms")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d28696e746572666163657b7d297d", "take_ms")]
[assembly: GoDynamicTypeLift("696e746572666163657b526561642870205b5d627974652920286e20696e742c20657272206572726f72293b20696f2e5772697465727d", "embedSpellings_rw")]
[assembly: GoDynamicTypeLift("696e746572666163657b526561642870205b5d627974652920286e20696e742c20657272206572726f72297d", "embedSpellings_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b676f3263732f4c69746572616c547970655370656c6c696e67732e626f74687d", "take_ms")]
[assembly: GoDynamicTypeLift("696e746572666163657b676f3263732f4c69746572616c547970655370656c6c696e67732e6d6f7665727d", "take_ms")]
[assembly: GoDynamicTypeLift("696e746572666163657b68696428293b20676f3263732f4c69746572616c547970655370656c6c696e67732e6d6f7665727d", "nestedEmbedSpellings_hidden")]
[assembly: GoDynamicTypeLift("696e746572666163657b696f2e5265616465723b20696f2e5772697465727d", "embedSpellings_rw")]
[assembly: GoDynamicTypeLift("696e746572666163657b696f2e5265616465727d", "embedSpellings_type")]
[assembly: GoDynamicTypeLift("7374727563747b4120616e797d", "kind_type")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e746572666163657b7d7d", "kind_type")]
[assembly: GoDynamicTypeLift("7374727563747b4220616e797d", "main_v")]
[assembly: GoDynamicTypeLift("7374727563747b4220627974657d", "main_type")]
[assembly: GoDynamicTypeLift("7374727563747b422075696e74387d", "main_type")]
[assembly: GoDynamicTypeLift("7374727563747b43205b5d616e797d", "main_typeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b43205b5d696e746572666163657b7d7d", "main_typeᴛ4")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e6328616e79297d", "main_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b462066756e6328696e746572666163657b7d297d", "main_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b4e20676f3263732f4c69746572616c547970655370656c6c696e67732e416c6961737d", "main_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "main_typeᴛ2")]
[assembly: GoDynamicTypeLift("7374727563747b5220696e7433327d", "main_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b522072756e657d", "main_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b5620616e797d", "mk_type")]
[assembly: GoDynamicTypeLift("7374727563747b5620696e746572666163657b7d7d", "mk_type")]
[assembly: GoDynamicTypeLift("7374727563747b627974657d", "main_typeᴛ5")]
[assembly: GoDynamicTypeLift("7374727563747b75696e74387d", "main_vᴛ1")]
[assembly: GoTypeAlias("Alias", "nint")]
[assembly: GoTypeAlias("C", "go.@string")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<impl, take_ms>]
[assembly: GoImplement<leg, take_ms>]
[assembly: GoImplement<strings_package.Reader, embedSpellings_type>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("aliases.go", "aliases.cs", "ACMQgoKCgoSCgoKCgoKUgoSCgoKCgoKUgoKChIb4guiC6II=")]
[assembly: GoPositionMap("embeds.go", "embeds.cs", "AAwWAAgElAAMBoKCgoKClIKClJS0toKCgpSCgoKUgoKUgJKClIKGgoiCgoKIiIKUAAYQ2IKCgoKCABUQgoKCgoKCgoKCgoKCgoKIiA==", "50-50:1;105-105:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABEcgpSCguaClKSkpJQACQ4AIQSCgoKUgpSCgoKClpSCgoKCgoKClIKCgg==")]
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
    internal partial interface embedSpellings_rw {}
    internal partial interface embedSpellings_type {}
    internal partial interface nestedEmbedSpellings_hidden {}
    internal partial struct firstC_type {}
    internal partial struct impl {}
    internal partial struct kind_type {}
    internal partial struct leg {}
    internal partial struct localAliases_first {}
    internal partial struct localAliases_firstField {}
    internal partial struct localAliases_type {}
    internal partial struct localAliases_typeᴛ1 {}
    internal partial struct localAliases_typeᴛ2 {}
    internal partial struct main_type {}
    internal partial struct main_typeᴛ1 {}
    internal partial struct main_typeᴛ2 {}
    internal partial struct main_typeᴛ3 {}
    internal partial struct main_typeᴛ4 {}
    internal partial struct main_typeᴛ5 {}
    internal partial struct main_v {}
    internal partial struct main_vᴛ1 {}
    internal partial struct mk_type {}
    internal partial struct nest {}
    internal partial struct nestedEmbedSpellings_type {}
    internal partial struct secondC_type {}
    internal partial struct thirdC_type {}
    public partial interface both {}
    public partial interface mover {}
    public partial interface take_ms {}
    public partial struct Rows {}
    public partial struct Set<T> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
