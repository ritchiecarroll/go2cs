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
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoDynamicTypeLift("67656e6572696320696e746572666163652061742047656e65726963496e506c616365496e746572666163652e676f3a3131323a3137", "held_src")]
[assembly: GoDynamicTypeLift("67656e6572696320696e746572666163652061742047656e65726963496e506c616365496e746572666163652e676f3a3131353a3331", "read_s")]
[assembly: GoDynamicTypeLift("67656e6572696320696e746572666163652061742047656e65726963496e506c616365496e746572666163652e676f3a3131373a3434", "readAll_s")]
[assembly: GoDynamicTypeLift("67656e6572696320696e746572666163652061742047656e65726963496e506c616365496e746572666163652e676f3a3132313a3138", "pair_conv")]
[assembly: GoDynamicTypeLift("67656e6572696320696e746572666163652061742047656e65726963496e506c616365496e746572666163652e676f3a38303a3431", "again_R0")]
[assembly: GoDynamicTypeLift("676f3263732f47656e65726963496e506c616365496e746572666163652e736f75726365", "local_source")]
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920696e747d", "made_R0")]
[assembly: GoDynamicTypeLift("696e746572666163657b476574282920737472696e677d", "local_source")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(counter<>), typeof(held_src<>), Pointer = true)]
[assembly: GoImplement(typeof(getter<>), typeof(held_src<>))]
[assembly: GoImplement(typeof(held_src<>), typeof(again_R0<>))]
[assembly: GoImplement(typeof(held_src<>), typeof(getter<>))]
[assembly: GoImplement(typeof(held_src<>), typeof(read_s<>))]
[assembly: GoImplement(typeof(inverse<,>), typeof(pair_conv<,>), Pointer = true, InterfaceArguments = new[] { 1, 0 })]
[assembly: GoImplement(typeof(value<>), typeof(held_src<>))]
[assembly: GoImplement(typeof(value<>), typeof(read_s<>))]
[assembly: GoImplement<counter<@string>, read_s<@string>>(Pointer = true)]
[assembly: GoImplement<counter<bool>, read_s<bool>>(Pointer = true)]
[assembly: GoImplement<counter<nint>, held_src<nint>>(Pointer = true)]
[assembly: GoImplement<held_src<nint>, made_R0>]
[assembly: GoImplement<ints, held_src<nint>>(Pointer = true)]
[assembly: GoImplement<ints, made_R0>(Pointer = true)]
[assembly: GoImplement<ints, readAll_s<nint>>(Pointer = true)]
[assembly: GoImplement<ints, read_s<nint>>(Pointer = true)]
[assembly: GoImplement<local_source, read_s<@string>>]
[assembly: GoImplement<made_R0, read_s<nint>>]
[assembly: GoImplement<table, pair_conv<@string, nint>>]
[assembly: GoImplement<value<@string>, held_src<@string>>]
[assembly: GoImplement<value<@string>, local_source>(Closed = true)]
[assembly: GoImplement<value<@string>, read_s<@string>>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ints))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("GenericInPlaceInterface.go", "GenericInPlaceInterface.cs", "AAYSgoKCgoKCpoKCgoKCgoKCgoKCgoKCgoKCpoKCqIKCgoKCgoKCgoKCgoLoloKCgoKCgoKCgvrUlIKCgoKCgoL6lJKg6JTYABMQ1AAMEoCA6KKCgqaWgoKCgqaU1IKEppA=")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface again_R0<T> {}
    internal partial interface getter<T> {}
    internal partial interface held_src<T> {}
    [GoLocalName("source")] internal partial interface local_source {}
    internal partial interface made_R0 {}
    internal partial interface pair_conv<K, V> {}
    internal partial interface readAll_s<T> {}
    internal partial interface read_s<T> {}
    internal partial struct box {}
    [GoValueClone("v")] internal partial struct counter<T> {}
    internal partial struct held<T> {}
    internal partial struct ints {}
    internal partial struct inverse<K, V> {}
    internal partial struct pair<K, V> {}
    internal partial struct table {}
    [GoValueClone("v")] internal partial struct value<T> {}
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

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.held<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛheld;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛheld {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T read<T>(this held<T> h) => main_package.read⁔<T>(h);
}
// </MethodForwarders>
