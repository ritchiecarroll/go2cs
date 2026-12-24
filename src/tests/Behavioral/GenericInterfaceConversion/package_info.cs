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
[assembly: GoDynamicTypeLift("67656e6572696320696e74657266616365206174206d61696e2e676f3a32353a3532", "anonymousOverT_R0")]
[assembly: GoDynamicTypeLift("67656e6572696320696e74657266616365206174206d61696e2e676f3a32363a3435", "fromAnonymousOverT_x")]
[assembly: GoDynamicTypeLift("696e746572666163657b436f756e74282920696e747d", "genericTypes_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4c656e282920696e747d", "size_x")]
[assembly: GoDynamicTypeLift("696e746572666163657b666f6f282920696e747d", "anonymous_R0")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(@ref<>), typeof(Sizer), Pointer = true)]
[assembly: GoImplement(typeof(@ref<>), typeof(Value<>), Pointer = true)]
[assembly: GoImplement(typeof(Holder<>), typeof(Keeper<>))]
[assembly: GoImplement(typeof(Holder<>), typeof(anonymousOverT_R0<>))]
[assembly: GoImplement(typeof(Lister<>), typeof(size_x))]
[assembly: GoImplement(typeof(Pair<,>), typeof(footer))]
[assembly: GoImplement(typeof(Tagged<>), typeof(anonymous_R0))]
[assembly: GoImplement(typeof(Tagged<>), typeof(footer))]
[assembly: GoImplement(typeof(box<>), typeof(Sizer))]
[assembly: GoImplement(typeof(box<>), typeof(Value<>))]
[assembly: GoImplement(typeof(cell<>), typeof(Value<map<@string, go.golib.GoTypeParameter0>>), Pointer = true)]
[assembly: GoImplement(typeof(fn<,>), typeof(go.main_package.Func<slice<go.golib.GoTypeParameter0>, slice<go.golib.GoTypeParameter1>>))]
[assembly: GoImplement(typeof(fromAnonymousOverT_x<>), typeof(Holder<>))]
[assembly: GoImplement(typeof(lens<>), typeof(go.main_package.Func<slice<go.golib.GoTypeParameter0>, any>))]
[assembly: GoImplement(typeof(list<>), typeof(Lister<>))]
[assembly: GoImplement(typeof(once<>), typeof(Value<slice<go.golib.GoTypeParameter0>>))]
[assembly: GoImplement(typeof(table<,>), typeof(Finder<go.golib.GoTypeParameter0, slice<go.golib.GoTypeParameter1>>))]
[assembly: GoImplement<list<@string>, Lister<@string>>]
[assembly: GoImplement<list<nint>, Lister<nint>>]
[assembly: GoImplement<num, Holder<num>>]
[assembly: GoImplement<num, Keeper<num>>]
[assembly: GoImplement<num, Pair<nint, @string>>]
[assembly: GoImplement<num, Pair<nint, nint>>]
[assembly: GoImplement<num, Tagged<bool>>]
[assembly: GoImplement<num, Tagged<nint>>]
[assembly: GoImplement<num, anonymous_R0>]
[assembly: GoImplement<num, footer>]
[assembly: GoImplement<num, fromAnonymousOverT_x<num>>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABgigpTCgoKCwsKCgoKC1ILogoTmgoSCAAgSgtSClIKCgoKSgpaCABMY7oCAoti4goKClOqC2ILYgICkgoKCgoKCgpKwooKC5oKCgoKCgoKCgpKSgoKmgoI=", "141-141:1")]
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
    internal partial interface anonymousOverT_R0<T> {}
    internal partial interface anonymous_R0 {}
    internal partial interface footer {}
    internal partial interface fromAnonymousOverT_x<T> {}
    internal partial interface genericTypes_type {}
    [GoLocalName("inner")] internal partial interface local_inner<T> {}
    internal partial interface size_x {}
    [GoLocalName("inner")] internal partial interface throughLocal_inner<T> {}
    [GoLocalName("inner")] internal partial interface toLocal_inner<T> {}
    [GoValueClone("v")] internal partial struct @ref<T> {}
    [GoValueClone("v")] internal partial struct box<T> {}
    internal partial struct cell<T> {}
    internal partial struct lens<A> {}
    internal partial struct list<T> {}
    internal partial struct num {}
    internal partial struct once<T> {}
    internal partial struct table<K, V> {}
    public partial interface Finder<K, V> {}
    public partial interface Func<A, B> {}
    public partial interface Holder<T> {}
    public partial interface Keeper<T> {}
    public partial interface Lister<T> {}
    public partial interface Pair<K, V> {}
    public partial interface Sizer {}
    public partial interface Tagged<T> {}
    public partial interface Value<T> {}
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
