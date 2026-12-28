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
using static go.BoundPastHiddenEmbed.flushed.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b436c6f7365282920737472696e677d", "Use_c")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(val<>), typeof(getter<>))]
[assembly: GoImplement<Close, closer>(Promoted = true)]
[assembly: GoImplement<Flush, flusher>(Promoted = true)]
[assembly: GoImplement<Size, flusher>(Promoted = true)]
[assembly: GoImplement<Two, flusher>(Promoted = true)]
[assembly: GoImplement<cl, closer>]
[assembly: GoImplement<impl, flusher>(Pointer = true)]
[assembly: GoImplement<mid, flusher>(Promoted = true)]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA4SoICiABEMggAICgAJCO7qAAkOgsI=")]
// </GoSourcePositionMaps>

namespace go.BoundPastHiddenEmbed.flushed;

using static go.BoundPastHiddenEmbed.flushed.lib_package;
using ꓸꓸꓸnint = variadic<nint>;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface closer {}
    internal partial interface flusher {}
    internal partial interface getter<T> {}
    internal partial struct cl {}
    internal partial struct impl {}
    internal partial struct mid {}
    [GoValueClone("v")] internal partial struct val<T> {}
    public partial interface Use_c {}
    public partial struct Close {}
    public partial struct Flush {}
    public partial struct Get<T> {}
    public partial struct Size {}
    public partial struct Two {}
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
[GoMethodHost(typeof(lib_package.Close)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛClose;
[GoMethodHost(typeof(lib_package.Flush)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFlush;
[GoMethodHost(typeof(lib_package.Get<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛGet;
[GoMethodHost(typeof(lib_package.Size)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSize;
[GoMethodHost(typeof(lib_package.Two)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTwo;
[GoMethodHost(typeof(lib_package.cl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛcl;
[GoMethodHost(typeof(lib_package.impl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛimpl;
[GoMethodHost(typeof(lib_package.val<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛval;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛClose {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Close(this Close recvᴛ) => lib_package.Close⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Twice(this ref Close c) => lib_package.Twice⁔(ref c);
}
partial class libᴛFlush {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Flush(this Flush recvᴛ, params ꓸꓸꓸnint nʗp) => lib_package.Flush⁔(recvᴛ, nʗp);
}
partial class libᴛGet {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Get<T>(this Get<T> recvᴛ) => lib_package.Get⁔<T>(recvᴛ);
}
partial class libᴛSize {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this Size recvᴛ) => lib_package.Size⁔(recvᴛ);
}
partial class libᴛTwo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this Two t) => lib_package.Size⁔(t);
}
partial class libᴛcl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Close(this cl c) => lib_package.Close⁔(c);
}
partial class libᴛimpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Flush(this ref impl i, params ꓸꓸꓸnint nʗp) => lib_package.Flush⁔(ref i, nʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Size(this ref impl i) => lib_package.Size⁔(ref i);
}
partial class libᴛval {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Get<T>(this val<T> v) => lib_package.Get⁔<T>(v);
}
// </MethodForwarders>
