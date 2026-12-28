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
using embedded = go.PromotedMethodNamedLikeStruct.embedded_package;
using trace = go.PromotedMethodNamedLikeStruct.trace_package;
// </ImportedTypeAliases>

using go;
using static go.PromotedMethodNamedLikeStruct.sdk_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b52656164282920737472696e677d", "Hidden_byValue")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<TracerProvider, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>]
[assembly: GoImplement<byOrdinary, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>]
[assembly: GoImplement<byPointer, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>(Pointer = true)]
[assembly: GoImplement<byPointer, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>(Promoted = true)]
[assembly: GoImplement<inner, reader>(Promoted = true)]
[assembly: GoImplement<mixed, Hidden_byValue>(Pointer = true)]
[assembly: GoImplement<mixed, Hidden_byValue>]
[assembly: GoImplement<namedField, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>(Promoted = true)]
[assembly: GoImplement<providerCore, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>(Promoted = true)]
[assembly: GoImplement<reads, reader>(Promoted = true)]
[assembly: GoImplement<source, reader>]
[assembly: GoImplement<span, go.PromotedMethodNamedLikeStruct.embedded_package.Span>(Promoted = true)]
[assembly: GoImplement<span, go.PromotedMethodNamedLikeStruct.trace_package.Span>(Pointer = true)]
[assembly: GoImplement<tracer, go.PromotedMethodNamedLikeStruct.embedded_package.Tracer>(Promoted = true)]
[assembly: GoImplement<tracer, go.PromotedMethodNamedLikeStruct.trace_package.Tracer>(Pointer = true)]
[assembly: GoImplement<tracerProvider, go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider>(Promoted = true)]
[assembly: GoImplement<tracerProvider, go.PromotedMethodNamedLikeStruct.trace_package.TracerProvider>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(byPointer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("sdk.go", "sdk.cs", "AA8k7gAKFJSYgoKCgoKCgoIANj7WgoKCgpSCgpS4goKC")]
// </GoSourcePositionMaps>

namespace go.PromotedMethodNamedLikeStruct;

using static go.PromotedMethodNamedLikeStruct.sdk_package;
using embedded = go.PromotedMethodNamedLikeStruct.embedded_package;
using trace = go.PromotedMethodNamedLikeStruct.trace_package;

[GoPackage("sdk")]
public static partial class sdk_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface Hidden_byValue {}
    internal partial interface reader {}
    internal partial struct byOrdinary {}
    internal partial struct byPointer {}
    internal partial struct inner {}
    internal partial struct mixed {}
    internal partial struct namedField {}
    internal partial struct providerCore {}
    internal partial struct reads {}
    internal partial struct source {}
    internal partial struct span {}
    internal partial struct tracer {}
    internal partial struct tracerProvider {}
    public partial struct TracerProvider {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸPromotedMethodNamedLikeStructꓸnoop() => builtin.initPackage(typeof(go.PromotedMethodNamedLikeStruct.noop_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(sdk_package.TracerProvider)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛTracerProvider;
[GoMethodHost(typeof(sdk_package.byOrdinary)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛbyOrdinary;
[GoMethodHost(typeof(sdk_package.mixed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛmixed;
[GoMethodHost(typeof(sdk_package.source)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛsource;
[GoMethodHost(typeof(sdk_package.span)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛspan;
[GoMethodHost(typeof(sdk_package.tracer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛtracer;
[GoMethodHost(typeof(sdk_package.tracerProvider)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sdkᴛtracerProvider;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sdkᴛTracerProvider {
    [global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider))] [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void tracerProvider(this TracerProvider recvᴛ) => sdk_package.tracerProvider⁔(recvᴛ);
}
partial class sdkᴛbyOrdinary {
    [global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.PromotedMethodNamedLikeStruct.embedded_package.TracerProvider))] [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void tracerProvider(this byOrdinary recvᴛ) => sdk_package.tracerProvider⁔(recvᴛ);
}
partial class sdkᴛmixed {
    [global::go.GoPromoted(Depth = 3)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Read(this mixed recvᴛ) => sdk_package.Read⁔(recvᴛ);
}
partial class sdkᴛsource {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Read(this source s) => sdk_package.Read⁔(s);
}
partial class sdkᴛspan {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref span s) => sdk_package.Name⁔(ref s);
}
partial class sdkᴛtracer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static trace.Span Start(this ref tracer t, @string name) => sdk_package.Start⁔(ref t, name);
}
partial class sdkᴛtracerProvider {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static trace.Tracer Tracer(this ref tracerProvider p, @string name) => sdk_package.Tracer⁔(ref p, name);
}
// </MethodForwarders>
