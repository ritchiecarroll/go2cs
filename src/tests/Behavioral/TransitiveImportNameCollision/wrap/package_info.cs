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
using conn = go.TransitiveImportNameCollision.conn_package;
using stats = go.TransitiveImportNameCollision.old.stats_package;
// </ImportedTypeAliases>

using go;
using static go.TransitiveImportNameCollision.wrap_package;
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
[assembly: GoImplement<counted, go.TransitiveImportNameCollision.conn_package.Counter>(Pointer = true)]
[assembly: GoImplement<mixed, go.TransitiveImportNameCollision.conn_package.Mixer>(Pointer = true)]
[assembly: GoImplement<next, stepper>(Pointer = true)]
[assembly: GoImplement<wrapped, go.TransitiveImportNameCollision.conn_package.Conn>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(counted))]
[assembly: GoFieldAccess(typeof(mixed))]
[assembly: GoFieldAccess(typeof(next))]
[assembly: GoFieldAccess(typeof(wrapped))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("both.go", "both.cs", "ABgigICmgoKClII=")]
[assembly: GoPositionMap("hidden.go", "hidden.cs", "AA4WgoKCqII=")]
[assembly: GoPositionMap("mixed.go", "mixed.cs", "ABgegICmgoKCgg==")]
[assembly: GoPositionMap("one.go", "one.cs", "ABMggICmgoKC")]
[assembly: GoPositionMap("sibling.go", "sibling.cs", "AAwWxoKC")]
// </GoSourcePositionMaps>

namespace go.TransitiveImportNameCollision;

using static go.TransitiveImportNameCollision.wrap_package;
using conn = go.TransitiveImportNameCollision.conn_package;
using stats = go.TransitiveImportNameCollision.old.stats_package;

[GoPackage("wrap")]
public static partial class wrap_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface stepper {}
    internal partial struct counted {}
    internal partial struct mixed {}
    internal partial struct next {}
    internal partial struct tagger {}
    internal partial struct wrapped {}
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
[GoMethodHost(typeof(wrap_package.counted)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wrapᴛcounted;
[GoMethodHost(typeof(wrap_package.mixed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wrapᴛmixed;
[GoMethodHost(typeof(wrap_package.next)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wrapᴛnext;
[GoMethodHost(typeof(wrap_package.tagger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wrapᴛtagger;
[GoMethodHost(typeof(wrap_package.wrapped)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class wrapᴛwrapped;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class wrapᴛcounted {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.TransitiveImportNameCollision.next.stats_package.Recorder Recorder(this counted recvᴛ) => wrap_package.Recorder⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Close(this ref counted c) => wrap_package.Close⁔(ref c);
}
partial class wrapᴛmixed {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.TransitiveImportNameCollision.old.stats_package.Handler Back(this mixed recvᴛ, global::go.TransitiveImportNameCollision.next.stats_package.Recorder r) => wrap_package.Back⁔(recvᴛ, r);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.TransitiveImportNameCollision.next.stats_package.Recorder Mix(this mixed recvᴛ, global::go.TransitiveImportNameCollision.old.stats_package.Handler h) => wrap_package.Mix⁔(recvᴛ, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Close(this ref mixed m) => wrap_package.Close⁔(ref m);
}
partial class wrapᴛnext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stepper Step(this ref wrap_package.next p) => wrap_package.Step⁔(ref p);
}
partial class wrapᴛtagger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (stats.Handler, bool) with(this tagger t, stats.Handler h) => wrap_package.with⁔(t, h);
}
partial class wrapᴛwrapped {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stats.Handler Handler(this wrapped recvᴛ) => wrap_package.Handler⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.TransitiveImportNameCollision.next.stats_package.Recorder Recorder(this wrapped recvᴛ) => wrap_package.Recorder⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Close(this ref wrapped w) => wrap_package.Close⁔(ref w);
}
// </MethodForwarders>
