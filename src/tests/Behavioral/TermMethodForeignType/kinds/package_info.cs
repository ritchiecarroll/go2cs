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
using static go.TermMethodForeignType.kinds_package;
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
[assembly: GoImplement<Dec128, Num<Dec128>>]
[assembly: GoImplement<Dec32, Num<Dec32>>]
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
[assembly: GoPositionMap("kinds.go", "kinds.cs", "AAgQuLiUlNiUlJQAEBi4uLigyJSU")]
// </GoSourcePositionMaps>

namespace go.TermMethodForeignType;

using static go.TermMethodForeignType.kinds_package;

[GoPackage("kinds")]
public static partial class kinds_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Decimals<ΔT> {}
    public partial interface Num<T> {}
    public partial struct Date32 {}
    public partial struct Date64 {}
    public partial struct Dec128 {}
    public partial struct Dec32 {}
    public partial struct K {}
    public partial struct List {}
    public partial struct Set {}
    public partial struct Tag {}
    public partial struct Vec {}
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
[GoMethodHost(typeof(kinds_package.Date32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛDate32;
[GoMethodHost(typeof(kinds_package.Date64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛDate64;
[GoMethodHost(typeof(kinds_package.Dec128)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛDec128;
[GoMethodHost(typeof(kinds_package.Dec32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛDec32;
[GoMethodHost(typeof(kinds_package.K)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛK;
[GoMethodHost(typeof(kinds_package.List)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛList;
[GoMethodHost(typeof(kinds_package.Set)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛSet;
[GoMethodHost(typeof(kinds_package.Tag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛTag;
[GoMethodHost(typeof(kinds_package.Vec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class kindsᴛVec;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class kindsᴛDate32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Text(this Date32 d) => kinds_package.Text⁔(d);
}
partial class kindsᴛDate64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Text(this Date64 d) => kinds_package.Text⁔(d);
}
partial class kindsᴛDec128 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Dec128 Add(this Dec128 a, Dec128 b) => kinds_package.Add⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this Dec128 a, Dec128 b) => kinds_package.Less⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Dec128 a) => kinds_package.String⁔(a);
}
partial class kindsᴛDec32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Dec32 Add(this Dec32 a, Dec32 b) => kinds_package.Add⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Less(this Dec32 a, Dec32 b) => kinds_package.Less⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Dec32 a) => kinds_package.String⁔(a);
}
partial class kindsᴛK {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this K k) => kinds_package.Name⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this K k) => kinds_package.Count⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static K Next(this K k, K o) => kinds_package.Next⁔(k, o);
}
partial class kindsᴛList {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this List l) => kinds_package.Name⁔(l);
}
partial class kindsᴛSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Set s) => kinds_package.Name⁔(s);
}
partial class kindsᴛTag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Tag t) => kinds_package.Name⁔(t);
}
partial class kindsᴛVec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Vec v) => kinds_package.Name⁔(v);
}
// </MethodForwarders>
