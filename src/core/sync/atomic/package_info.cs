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
using static go.sync.atomic_package;
using System.ComponentModel;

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
// </InterfaceImplementations>

// An exported pointer-receiver method that carries a `ref`-receiver primary beside its
// pointer-box twin is recorded here as a `GoRefPrimary` attribute, so a package in another
// assembly can bind the primary at a ref-addressable call site instead of allocating a box.
// Both names are the Go spellings. The section exists only while there is a record to hold.
// <RefVerdicts>
[assembly: GoRefPrimary("Bool", "CompareAndSwap")]
[assembly: GoRefPrimary("Bool", "Load")]
[assembly: GoRefPrimary("Bool", "Store")]
[assembly: GoRefPrimary("Bool", "Swap")]
[assembly: GoRefPrimary("Int32", "Add")]
[assembly: GoRefPrimary("Int32", "And")]
[assembly: GoRefPrimary("Int32", "CompareAndSwap")]
[assembly: GoRefPrimary("Int32", "Load")]
[assembly: GoRefPrimary("Int32", "Or")]
[assembly: GoRefPrimary("Int32", "Store")]
[assembly: GoRefPrimary("Int32", "Swap")]
[assembly: GoRefPrimary("Int64", "Add")]
[assembly: GoRefPrimary("Int64", "And")]
[assembly: GoRefPrimary("Int64", "CompareAndSwap")]
[assembly: GoRefPrimary("Int64", "Load")]
[assembly: GoRefPrimary("Int64", "Or")]
[assembly: GoRefPrimary("Int64", "Store")]
[assembly: GoRefPrimary("Int64", "Swap")]
[assembly: GoRefPrimary("Uint32", "Add")]
[assembly: GoRefPrimary("Uint32", "And")]
[assembly: GoRefPrimary("Uint32", "CompareAndSwap")]
[assembly: GoRefPrimary("Uint32", "Load")]
[assembly: GoRefPrimary("Uint32", "Or")]
[assembly: GoRefPrimary("Uint32", "Store")]
[assembly: GoRefPrimary("Uint32", "Swap")]
[assembly: GoRefPrimary("Uint64", "Add")]
[assembly: GoRefPrimary("Uint64", "And")]
[assembly: GoRefPrimary("Uint64", "CompareAndSwap")]
[assembly: GoRefPrimary("Uint64", "Load")]
[assembly: GoRefPrimary("Uint64", "Or")]
[assembly: GoRefPrimary("Uint64", "Store")]
[assembly: GoRefPrimary("Uint64", "Swap")]
[assembly: GoRefPrimary("Uintptr", "Add")]
[assembly: GoRefPrimary("Uintptr", "And")]
[assembly: GoRefPrimary("Uintptr", "CompareAndSwap")]
[assembly: GoRefPrimary("Uintptr", "Load")]
[assembly: GoRefPrimary("Uintptr", "Or")]
[assembly: GoRefPrimary("Uintptr", "Store")]
[assembly: GoRefPrimary("Uintptr", "Swap")]
[assembly: GoRefPrimary("Value", "CompareAndSwap")]
[assembly: GoRefPrimary("Value", "Load")]
[assembly: GoRefPrimary("Value", "Store")]
[assembly: GoRefPrimary("Value", "Swap")]
// </RefVerdicts>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("sync/atomic/doc.go", "doc.cs", "ADaOAQARDNzYvNzc2LwABRD83u7u7u7u7Nzc2Lzc3Ng=")]
[assembly: GoPositionMap("sync/atomic/doc_64.go", "doc_64.cs", "AAgc7u7u7gAGEgAIDu7u7u7u7u4=")]
// </GoSourcePositionMaps>

namespace go.sync;

[GoPackage("atomic")]
public static partial class atomic_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(atomic_package.Bool)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛBool;
[GoMethodHost(typeof(atomic_package.Int32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛInt32;
[GoMethodHost(typeof(atomic_package.Int64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛInt64;
[GoMethodHost(typeof(atomic_package.Pointer<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛPointer;
[GoMethodHost(typeof(atomic_package.Uint32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛUint32;
[GoMethodHost(typeof(atomic_package.Uint64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛUint64;
[GoMethodHost(typeof(atomic_package.Uintptr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛUintptr;
[GoMethodHost(typeof(atomic_package.Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛValue;
[GoMethodHost(typeof(atomic_package.noCopy)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class atomicᴛnoCopy;
// </MethodHolders>
