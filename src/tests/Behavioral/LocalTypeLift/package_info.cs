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
[assembly: GoDynamicTypeLift("696e746572666163657b676574284c6f63616c547970654c6966742e6172672920696e747d", "ask_i")]
[assembly: GoDynamicTypeLift("7374727563747b506c61696e204c6f63616c547970654c6966742e706c61696e3b204b696e6420737472696e677d", "show_a")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<getter<ask_arg>, ask_i>(Closed = true)]
[assembly: GoImplement<getter<ask_argᴛ1>, ask_iᴛ1>(Closed = true)]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABssgo6CkgALBoKOgpIADhKiAAkOgoqClIKUAA0QogAJDoKKABESggANGIIACxCCAAsQgoqCiIiCgogAFAiigoqUgoqUABAQgoQACgaChOqUgoKCgpSCgoKCgpSCgoKUgpKC", "188-188:1;194-194:1")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface ask_i {}
    internal partial interface ask_iᴛ1 {}
    [GoLocalName("Alias")] internal partial struct MarshalJSON_Alias {}
    [GoLocalName("Alias")] internal partial struct MarshalJSON_Aliasᴛ1 {}
    internal partial struct MarshalJSON_type {}
    internal partial struct MarshalJSON_typeᴛ1 {}
    [GoLocalName("Alias")] internal partial struct UnmarshalJSON_Alias {}
    [GoLocalName("Alias")] internal partial struct UnmarshalJSON_Aliasᴛ1 {}
    internal partial struct UnmarshalJSON_aux {}
    internal partial struct UnmarshalJSON_auxᴛ1 {}
    internal partial struct UnmarshalJSON_s {}
    internal partial struct UnmarshalJSON_sᴛ1 {}
    [GoLocalName("tmp")] internal partial struct UnmarshalJSON_tmp {}
    [GoLocalName("tmp")] internal partial struct UnmarshalJSON_tmpᴛ1 {}
    [GoLocalName("arg", Number = 13)] internal partial struct ask_arg {}
    [GoLocalName("arg", Number = 14)] internal partial struct ask_argᴛ1 {}
    [GoLocalName("part")] internal partial struct blocks_part {}
    [GoLocalName("part")] internal partial struct blocks_partᴛ1 {}
    internal partial struct blocks_v {}
    internal partial struct blocks_vᴛ1 {}
    [GoValueClone("V")] internal partial struct box<T> {}
    internal partial struct getter<T> {}
    internal partial struct left {}
    internal partial struct point {}
    internal partial struct result {}
    internal partial struct right {}
    internal partial struct service {}
    [GoValueClone("Plain")] internal partial struct show_a<T> {}
    internal partial struct show_aᴛ1 {}
    internal partial struct show_aᴛ2 {}
    [GoLocalName("plain")] [GoValueClone("V")] internal partial struct show_plain<T> {}
    [GoLocalName("plain")] internal partial struct show_plainᴛ1 {}
    [GoLocalName("plain")] internal partial struct show_plainᴛ2 {}
    internal partial struct tag {}
    internal partial struct twice_a {}
    [GoLocalName("item")] internal partial struct twice_item {}
    internal partial struct uptime {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛbox;
[GoMethodHost(typeof(main_package.tag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛtag;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛbox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string show<T>(this box<T> b) => main_package.show⁔<T>(b);
}
partial class mainᴛtag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string show(this tag t) => main_package.show⁔(t);
}
// </MethodForwarders>
