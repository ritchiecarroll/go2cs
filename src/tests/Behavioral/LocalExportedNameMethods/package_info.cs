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
[assembly: GoDynamicTypeLift("696e746572666163657b4465736372696265282920737472696e677d", "locals_n")]
[assembly: GoDynamicTypeLift("7374727563747b676f3263732f4c6f63616c4578706f727465644e616d654d6574686f64732e416c6961733b205768656e20737472696e677d", "MarshalJSON_v")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<failure, error>(Promoted = true)]
[assembly: GoImplement<locals_B, io_package.Writer>]
[assembly: GoImplement<locals_D, locals_n>]
[assembly: GoImplement<locals_S, sort_package.Interface>]
[assembly: GoImplement<set, sort_package.Interface>(Promoted = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABIggoIAFxCCABIOooqClIKCAJMBEIKE6gAbIqKEAA0GggAcJoKOAFMGggAAEILCgoKCgoKCgoKCgoKCgoKC9oL4goS4goKCgoKigoKCgpKCpg==", "", "", "424=Invoke/1/1/3")]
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
    internal partial interface locals_n {}
    internal partial struct @base {}
    [GoLocalName("Alias")] [GoValueClone("Value")] internal partial struct Lit_Alias<T> {}
    [GoLocalName("Alias")] internal partial struct Literal_Alias {}
    [GoLocalName("Alias")] internal partial struct MarshalJSON_Alias {}
    [GoLocalName("Alias")] [GoValueClone("Value")] internal partial struct MarshalJSON_Aliasᴛ1<T> {}
    internal partial struct MarshalJSON_v {}
    [GoLocalName("Plain")] internal partial struct Text_Plain {}
    [GoLocalName("Alias")] internal partial struct UnmarshalJSON_Alias {}
    internal partial struct UnmarshalJSON_aux {}
    internal partial struct builder {}
    internal partial struct failure {}
    [GoLocalName("Alias")] [GoValueClone("Value")] internal partial struct generic_Alias<K, V> {}
    [GoLocalName("Pair")] [GoValueClone("k", "v")] internal partial struct generic_Pair<K, V> {}
    [GoBoxViews] internal partial struct guarded {}
    [GoLocalName("Alias")] internal partial struct init_Alias {}
    internal partial struct inner {}
    [GoLocalName("B")] internal partial struct locals_B {}
    [GoLocalName("D")] internal partial struct locals_D {}
    [GoLocalName("E")] internal partial struct locals_E {}
    [GoLocalName("F")] internal partial struct locals_F {}
    [GoBoxViews] [GoLocalName("G")] internal partial struct locals_G {}
    [GoLocalName("ID")] internal partial struct locals_ID {}
    [GoLocalName("S")] internal partial struct locals_S {}
    internal partial struct set {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct Event {}
    public partial struct Meta {}
    public partial struct Stamp {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}
