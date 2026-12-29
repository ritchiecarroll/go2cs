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
[assembly: GoImplement(typeof(@object<>), typeof(@this), Promoted = true)]
[assembly: GoImplement<@base, @this>(Pointer = true)]
[assembly: GoImplement<@base, @this>(Promoted = true)]
[assembly: GoImplement<@base, @this>]
[assembly: GoImplement<@char, @fixed>(Promoted = true)]
[assembly: GoImplement<@char, @ref>(Promoted = true)]
[assembly: GoImplement<@char, both>(Pointer = true)]
[assembly: GoImplement<@char, both>]
[assembly: GoImplement<@event, @fixed>(Promoted = true)]
[assembly: GoImplement<@event, @this>(ConstraintProxy = true)]
[assembly: GoImplement<@event, @this>(Pointer = true)]
[assembly: GoImplement<@event, @this>(Promoted = true)]
[assembly: GoImplement<@event, both>(Pointer = true)]
[assembly: GoImplement<@lock, @fixed>(Promoted = true)]
[assembly: GoImplement<@lock, @this>(Promoted = true)]
[assembly: GoImplement<@lock, both>(Pointer = true)]
[assembly: GoImplement<@lock, both>]
[assembly: GoImplement<@object<nint>, getter<nint>>(Pointer = true)]
[assembly: GoImplement<@object<nint>, getter<nint>>]
[assembly: GoImplement<@params, @fixed>(Promoted = true)]
[assembly: GoImplement<@params, @this>(Promoted = true)]
[assembly: GoImplement<@params, both>(Pointer = true)]
[assembly: GoImplement<@params, both>]
[assembly: GoImplement<@sealed, @fixed>(Promoted = true)]
[assembly: GoImplement<@sealed, @this>(Promoted = true)]
[assembly: GoImplement<@sealed, both>(Pointer = true)]
[assembly: GoImplement<@void, Δbool>(Pointer = true)]
[assembly: GoImplement<@void, Δbool>(Promoted = true)]
[assembly: GoImplement<@void, Δbool>]
[assembly: GoImplement<door, Δbool>(Pointer = true)]
[assembly: GoImplement<door, Δbool>(Promoted = true)]
[assembly: GoImplement<door, Δbool>]
[assembly: GoImplement<dst, sink>(Pointer = true)]
[assembly: GoImplement<duplex, conn>(Pointer = true)]
[assembly: GoImplement<duplex, sink>(Promoted = true)]
[assembly: GoImplement<duplex, source>(Promoted = true)]
[assembly: GoImplement<only, @this>(ConstraintProxy = true)]
[assembly: GoImplement<only, @this>(Pointer = true)]
[assembly: GoImplement<only, @this>(Promoted = true)]
[assembly: GoImplement<only, @this>]
[assembly: GoImplement<port, @fixed>]
[assembly: GoImplement<port, @this>]
[assembly: GoImplement<port, Δbool>]
[assembly: GoImplement<seven, @is<nint>>]
[assembly: GoImplement<src, source>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(dst))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("keywordnames.go", "keywordnames.cs", "ABgkggAGEAAHEICAABEaAAoY7gAGEgATHJSQlIKUmKaCpoKmgqaUgKSCgg==", "118-118:1", "", "", "", "134:49,135:9")]
[assembly: GoPositionMap("main.go", "main.cs", "ABMygoKUgoLuggAHEoIACBaCgoKCgoKU")]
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
    internal partial interface @fixed {}
    internal partial interface @is<T> {}
    internal partial interface @this {}
    internal partial interface both {}
    internal partial interface conn {}
    internal partial interface getter<T> {}
    internal partial interface sink {}
    internal partial interface source {}
    internal partial interface Δbool {}
    internal partial struct @base {}
    internal partial struct @char {}
    internal partial struct @event {}
    internal partial struct @lock {}
    internal partial struct @object<T> {}
    internal partial struct @params {}
    internal partial struct @sealed {}
    internal partial struct @void {}
    internal partial struct door {}
    internal partial struct dst {}
    internal partial struct duplex {}
    internal partial struct only {}
    internal partial struct port {}
    internal partial struct seven {}
    internal partial struct src {}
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
// </MethodHolders>
