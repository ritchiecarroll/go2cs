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
using static go.SealedInterfaceHiddenField.held_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoForeignPromotion(typeof(D), "m", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(E), "m", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(HU), "get", "H", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(P), "m", "D", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(U), "m", "T", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(V), "m", "D", Forwarded = true)]
[assembly: GoForeignPromotion(typeof(go.SealedInterfaceHiddenField.held.lib_package.H<>), "get", Forwarded = true)]
[assembly: GoImplement(typeof(go.SealedInterfaceHiddenField.held.lib_package.H<>), typeof(go.SealedInterfaceHiddenField.held.lib_package.Getter<>))]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.held.lib_package.I>(Pointer = true)]
[assembly: GoImplement<D, go.SealedInterfaceHiddenField.held.lib_package.I>]
[assembly: GoImplement<E, go.SealedInterfaceHiddenField.held.lib_package.I>(Pointer = true)]
[assembly: GoImplement<E, go.SealedInterfaceHiddenField.held.lib_package.I>]
[assembly: GoImplement<HU, go.SealedInterfaceHiddenField.held.lib_package.Getter<nint>>]
[assembly: GoImplement<P, go.SealedInterfaceHiddenField.held.lib_package.I>(Pointer = true)]
[assembly: GoImplement<P, go.SealedInterfaceHiddenField.held.lib_package.I>]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.held.lib_package.I>(Pointer = true)]
[assembly: GoImplement<U, go.SealedInterfaceHiddenField.held.lib_package.I>]
[assembly: GoImplement<V, go.SealedInterfaceHiddenField.held.lib_package.I>(Pointer = true)]
[assembly: GoImplement<V, go.SealedInterfaceHiddenField.held.lib_package.I>]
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
[assembly: GoPositionMap("held.go", "held.cs", "ABciloKCgoKCgoKCgoKCgg==")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceHiddenField;

using static go.SealedInterfaceHiddenField.held_package;

[GoPackage("held")]
public static partial class held_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct D {}
    public partial struct E {}
    public partial struct HU {}
    public partial struct P {}
    public partial struct U {}
    public partial struct V {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸSealedInterfaceHiddenFieldꓸheldꓸlib() => builtin.initPackage(typeof(go.SealedInterfaceHiddenField.held.lib_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(held_package.U)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class heldᴛU;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class heldᴛU {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this U _) => held_package.m⁔(_);
}
// </MethodForwarders>
