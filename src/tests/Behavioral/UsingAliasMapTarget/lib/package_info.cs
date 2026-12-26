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
using static go.UsingAliasMapTarget.lib_package;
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
[assembly: GoTypeAlias("Boxes", "go.map<go.@string, go.UsingAliasMapTarget.lib_package.Box<go.@string>>")]
[assembly: GoTypeAlias("ByName", "go.map<go.@string, object>")]
[assembly: GoTypeAlias("Chans", "go.map<go.@string, go.channel<go.@string>>")]
[assembly: GoTypeAlias("Hdrs", "go.map<go.@string, go.slice<go.UsingAliasMapTarget.lib_package.Header>>")]
[assembly: GoTypeAlias("Headers", "go.map<go.@string, go.net.http_package.Header>")]
[assembly: GoTypeAlias("Held", "go.ж<go.UsingAliasMapTarget.lib_package.Pair<object, go.io_package.Reader>>")]
[assembly: GoTypeAlias("Mixed", "go.UsingAliasMapTarget.lib_package.Pair<go.slice<object>, go.map<nint, go.io_package.Reader>>")]
[assembly: GoTypeAlias("Modes", "go.map<go.@string, go.io.fs_package.FileMode>")]
[assembly: GoTypeAlias("PackageName", "go.@string")]
[assembly: GoTypeAlias("Pairs", "go.map<go.@string, go.array<go.@string>>")]
[assembly: GoTypeAlias("Ptrs", "go.map<go.@string, go.ж<go.UsingAliasMapTarget.lib_package.Header>>")]
[assembly: GoTypeAlias("Queue", "go.channel<object>")]
[assembly: GoTypeAlias("Reads", "System.Func<object, go.io_package.Reader>")]
[assembly: GoTypeAlias("References", "go.map<go.@string, go.map<go.@string, bool>>")]
[assembly: GoTypeAlias("Same", "go.UsingAliasMapTarget.lib_package.Pair<object, object>")]
[assembly: GoTypeAlias("Source", "go.io_package.Reader")]
[assembly: GoTypeAlias("Stringers", "go.map<go.@string, go.fmt_package.Stringer>")]
[assembly: GoTypeAlias("Symbol", "go.@string")]
[assembly: GoTypeAlias("Tables", "go.slice<go.map<go.@string, nint>>")]
[assembly: GoTypeAlias("Value", "object")]
[assembly: GoTypeAlias("Values", "go.slice<object>")]
[assembly: GoTypeAlias("Variadics", "go.slice<go.Funcꓸꓸꓸ<go.@string, go.@string, (nint n, go.error err)>>")]
[assembly: GoTypeAlias("Visitors", "go.map<go.@string, System.Func<go.@string, nint>>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<name, fmt_package.Stringer>]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Header))]
[assembly: GoFieldAccess(typeof(Pair<,>))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "AC1IgoKClMqUgoKCgoKCgoKCgoLmgoKQkoIAByrkgoKCgoKCgoI=", "63-63:1;64-64:2;90-90:1")]
// </GoSourcePositionMaps>

namespace go.UsingAliasMapTarget;

using static go.UsingAliasMapTarget.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct name {}
    [GoLocalName("Source", Underlying = typeof(go.io_package.Reader))] public partial interface Sourceᴅ {}
    [GoLocalName("Value", Underlying = typeof(object))] public partial interface Valueᴅ {}
    [GoValueClone("V")] public partial struct Box<T> {}
    public partial struct Header {}
    [GoValueClone("Key", "Val")] public partial struct Pair<K, V> {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Pair<,>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPair;
[GoMethodHost(typeof(lib_package.name)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛname;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛPair {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Pair<V, K> Swapped<K, V>(this Pair<K, V> p) => lib_package.Swapped⁔<K, V>(p);
}
partial class libᴛname {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this name n) => lib_package.String⁔(n);
}
// </MethodForwarders>
