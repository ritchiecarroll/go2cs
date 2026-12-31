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
[assembly: GoDynamicTypeLift("676f3263732f4c6f63616c47656e65726963547970654964656e746974792e676574746572", "declared_getter")]
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "declared_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(closed_wrap<,>), typeof(keyed<>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1) })]
[assembly: GoImplement(typeof(closed_wrap<,>), typeof(words), StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) })]
[assembly: GoImplement(typeof(one), typeof(faces_getter<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement(typeof(tagged_tag<,>), typeof(fmt_package.Stringer))]
[assembly: GoImplement(typeof(two<>), typeof(faces_both<,>), Pointer = true, InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(nint) })]
[assembly: GoImplement<declared_getter, declared_type>]
[assembly: GoImplement<declared_type, declared_getter>]
[assembly: GoImplement<one, declared_type>]
[assembly: GoImplement<one, getters_getter>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(withOuter_box<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("forms.go", "forms.cs", "AAsU7tgACQSChqKCgoKCggANBoIAABCCggAPEIKKgoL4ggAGEpTkooKKgpT2ggAKDoIADQqChpaC5oLoggAKDIKChIKCgoKmgoKCgrSCgoKCgoKCgoKCgoI=", "82-90:1")]
[assembly: GoPositionMap("main.go", "main.cs", "ABAmggAICIKMgoKCggAOBoKMgoKCgpCSggAKCoLogoSUpKTmgoSUpoLmgqiCgoKCgoKCgoKUgoKClA==", "49-49:1")]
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
    [GoLocalName("getter")] internal partial interface declared_getter {}
    internal partial interface declared_type {}
    [GoLocalName("both", Enclosing = 1)] internal partial interface faces_both<T, E> {}
    [GoLocalName("getter", Enclosing = 1)] internal partial interface faces_getter<T, E> {}
    [GoLocalName("getter")] internal partial interface getters_getter {}
    internal partial interface keyed<K> {}
    [GoLocalName("iface", Enclosing = 1)] internal partial interface kinds_iface<T, E> {}
    internal partial interface words {}
    [GoValueClone("k")] internal partial struct @base<K> {}
    [GoLocalName("loc", Number = 14)] internal partial struct after_loc {}
    [GoLocalName("box", Enclosing = 1)] [GoValueClone("k")] internal partial struct boxOf_box<T, K> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base")] internal partial struct closed_wrap<T, K> {}
    [GoLocalName("box", Enclosing = 1, Number = 7)] [GoValueClone("k", "t")] internal partial struct closures_box<T, K> {}
    [GoLocalName("inner")] [GoValueClone("t")] internal partial struct embeds_inner<T> {}
    [GoLocalName("wrap", Enclosing = 1)] [GoValueClone("@base", "@in", "arr")] internal partial struct embeds_wrap<T, K> {}
    [GoValueClone("h")] internal partial struct holder<H> {}
    [GoLocalName("dict", Enclosing = 1)] internal partial struct kinds_dict<T, K, V> {}
    [GoLocalName("list", Enclosing = 1, Number = 19)] internal partial struct kinds_list<T, E> {}
    [GoLocalName("num", Enclosing = 1)] internal partial struct kinds_num<T, E> {}
    internal partial struct label {}
    [GoLocalName("box", Enclosing = 1)] [GoValueClone("k")] internal partial struct local_box<H, K> {}
    internal partial struct one {}
    [GoValueClone("a", "b")] internal partial struct pair<A, B> {}
    [GoLocalName("loc", Number = 11)] internal partial struct plainLocals_loc {}
    [GoLocalName("loc", Number = 13)] internal partial struct plainLocals_locᴛ1 {}
    [GoLocalName("unused", Number = 12)] internal partial struct plainLocals_unused {}
    [GoLocalName("box")] [GoValueClone("k")] internal partial struct plain_box<K> {}
    [GoLocalName("box", Enclosing = 1)] [GoValueClone("k")] internal partial struct self_box<T, K> {}
    [GoLocalName("gen", Enclosing = 1, Number = 10)] [GoValueClone("l")] internal partial struct shadow_gen<T, K> {}
    [GoLocalName("loc", Number = 9)] [GoValueClone("t")] internal partial struct shadow_loc<T> {}
    [GoLocalName("tag", Enclosing = 1)] [GoValueClone("k")] internal partial struct tagged_tag<T, K> {}
    [GoLocalName("box", Enclosing = 2)] [GoValueClone("k", "v")] internal partial struct two2_box<A, B, K, V> {}
    [GoValueClone("t")] internal partial struct two<T> {}
    [GoLocalName("box", Enclosing = 1)] [GoValueClone("k", "t")] internal partial struct withOuter_box<T, K> {}
    [GoLocalName("box", Enclosing = 1)] [GoValueClone("k")] internal partial struct zeroed_box<T, K> {}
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
