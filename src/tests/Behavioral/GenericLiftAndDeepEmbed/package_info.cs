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
[assembly: GoDynamicTypeLift("7374727563747b4b204b3b205620567d", "entries_R0")]
[assembly: GoDynamicTypeLift("7374727563747b4b657920413b2056616c20427d", "Items_R0")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(Box<>), typeof(Getter<>))]
[assembly: GoImplement(typeof(Mid<>), typeof(Getter<>))]
[assembly: GoImplement(typeof(Pair<,>), typeof(Getter<>), InterfaceArguments = new[] { 1 })]
[assembly: GoImplement(typeof(gval<>), typeof(Getter<>))]
[assembly: GoImplement(typeof(gval<>), typeof(localEmbeds_both<>), Pointer = true)]
[assembly: GoImplement(typeof(gval<>), typeof(localIfaceSecondValue_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(gval<>), typeof(localIfaceSecond_setter<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter0) })]
[assembly: GoImplement(typeof(gval<>), typeof(localIface_getter<>))]
[assembly: GoImplement(typeof(localWrapped_tagged<>), typeof(fmt_package.Stringer))]
[assembly: GoImplement(typeof(localWrapped_wrap<>), typeof(localWrapped_getter<>))]
[assembly: GoImplement(typeof(localWrapped_wrap<>), typeof(localWrapped_getter<>), Pointer = true)]
[assembly: GoImplement(typeof(localWrapped_wrap<>), typeof(peeker<>))]
[assembly: GoImplement<Named, Getter<slice<nint>>>]
[assembly: GoImplement<go.main_package.Single, Getter<float64>>]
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
[assembly: GoPositionMap("localembed.go", "localembed.cs", "ABQQgo6CggAIDgAOBIKOgoKCAAsKgoyCpoKCgoKCgoKC")]
[assembly: GoPositionMap("localiface.go", "localiface.cs", "AAoUlNSChIKC5oKEguaChIKmgoKCgg==")]
[assembly: GoPositionMap("localtypes.go", "localtypes.cs", "AA4cgoQADAayjIKCgoKCguaihqaCgg==", "28-28:1")]
[assembly: GoPositionMap("main.go", "main.cs", "AAs8goIAHzKC5IiagqykAAwQgp6CpvaomoKspKaCgoKCgoKClIKCgoKUgpSClIKmgpSCpoKC", "76-76:1;117-117:1;143-143:1;147-147:2")]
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
    [GoLocalName("both")] internal partial interface localEmbeds_both<T> {}
    [GoLocalName("getter")] internal partial interface localEmbeds_getter<T> {}
    [GoLocalName("setter")] internal partial interface localEmbeds_setter<T> {}
    [GoLocalName("getter")] internal partial interface localIfaceSecondValue_getter<K, V> {}
    [GoLocalName("setter")] internal partial interface localIfaceSecond_setter<K, V> {}
    [GoLocalName("getter")] internal partial interface localIface_getter<T> {}
    [GoLocalName("getter")] internal partial interface localWrapped_getter<T> {}
    internal partial interface peeker<T> {}
    [GoLocalName("entry")] [GoValueClone("k", "v")] internal partial struct Count_entry<K, V> {}
    internal partial struct bag<T> {}
    [GoValueClone("ΔK", "ΔV")] internal partial struct entries_R0<K, V> {}
    [GoLocalName("inner")] [GoValueClone("x")] internal partial struct fieldThroughLocal_inner<K> {}
    [GoLocalName("outer")] [GoValueClone("@in")] internal partial struct fieldThroughLocal_outer<K> {}
    [GoValueClone("v")] internal partial struct gval<T> {}
    internal partial struct label {}
    [GoLocalName("ap")] internal partial struct localKinds_ap<K, V> {}
    [GoLocalName("arr")] internal partial struct localKinds_arr<K, V> {}
    [GoLocalName("ch")] internal partial struct localKinds_ch<K, V> {}
    [GoLocalName("nest")] internal partial struct localKinds_nest<K, V> {}
    [GoLocalName("ks")] internal partial struct localOneOfTwo_ks<K, V> {}
    [GoLocalName("vs")] internal partial struct localOneOfTwo_vs<K, V> {}
    [GoLocalName("tagged")] [GoValueClone("v")] internal partial struct localWrapped_tagged<T> {}
    [GoLocalName("wrap")] [GoValueClone("gval")] internal partial struct localWrapped_wrap<T> {}
    [GoLocalName("ts")] internal partial struct size_ts<T> {}
    public partial interface Getter<T> {}
    [GoValueClone("Val")] public partial struct Box<T> {}
    [GoValueClone("k", "v")] public partial struct Entry<Key, Value> {}
    [GoValueClone("Key", "Val")] public partial struct Items_R0<A, B> {}
    [GoValueClone("Box")] public partial struct Mid<E> {}
    public partial struct Named {}
    public partial struct OM<K, V> {}
    [GoValueClone("Mid")] public partial struct Outer<E> {}
    [GoValueClone("Box", "Key")] public partial struct Pair<K, V> {}
    public partial struct Single {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(sync.atomic_package));
    // </ImportInitializers>
}
