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
using lib = go.NilInterfaceMethodValue.lib_package;
// </ImportedTypeAliases>

using go;
using static go.NilInterfaceMethodValue.defined_package;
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
[assembly: GoTypeAlias("AH", "go.NilInterfaceMethodValue.defined_package.DH")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(G<>), typeof(go.NilInterfaceMethodValue.lib_package.Speaker), Promoted = true)]
[assembly: GoImplement<D, go.NilInterfaceMethodValue.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<ODef, go.NilInterfaceMethodValue.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<Own, tie>(Promoted = true)]
[assembly: GoImplement<PD, go.NilInterfaceMethodValue.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<S, go.NilInterfaceMethodValue.lib_package.Speaker>(Promoted = true)]
[assembly: GoImplement<go.NilInterfaceMethodValue.lib_package.Say, tie>]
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
[assembly: GoPositionMap("defined.go", "defined.cs", "AFk+AAwMgoKCpoKCgpaCgoCAkoKCgoKCgoKAgJKCgICAgICSgoCAgICSgoI=", "38-42:1;50-50:1;51-51:2;52-52:3;53-53:4;54-54:5;55-55:6;56-56:7;57-57:8;58-58:9;59-59:10;60-60:11;61-61:12;62-62:13;63-63:14;64-64:15", "", "", "", "104:39,105:9")]
// </GoSourcePositionMaps>

namespace go.NilInterfaceMethodValue;

using static go.NilInterfaceMethodValue.defined_package;
using lib = go.NilInterfaceMethodValue.lib_package;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("defined")]
public static partial class defined_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface tie {}
    public partial struct D {}
    public partial struct DG {}
    public partial struct DGE {}
    public partial struct DH {}
    public partial struct DH2 {}
    public partial struct DHE {}
    public partial struct Def {}
    public partial struct G<T> {}
    public partial struct ODef {}
    public partial struct OH {}
    public partial struct OT {}
    public partial struct Own {}
    public partial struct PD {}
    public partial struct PDH {}
    public partial struct S {}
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
[GoMethodHost(typeof(defined_package.DG)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDG;
[GoMethodHost(typeof(defined_package.DGE)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDGE;
[GoMethodHost(typeof(defined_package.DH)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDH;
[GoMethodHost(typeof(defined_package.DH2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDH2;
[GoMethodHost(typeof(defined_package.DHE)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDHE;
[GoMethodHost(typeof(defined_package.Def)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛDef;
[GoMethodHost(typeof(defined_package.OH)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛOH;
[GoMethodHost(typeof(defined_package.OT)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛOT;
[GoMethodHost(typeof(defined_package.Own)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛOwn;
[GoMethodHost(typeof(defined_package.PDH)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class definedᴛPDH;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class definedᴛDG {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this DG recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this DG recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛDGE {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this DGE recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this DGE recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛDH {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this DH recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this DH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛDHE {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this DHE recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this DHE recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛDef {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this Def recvᴛ) => defined_package.Speak⁔(recvᴛ);
}
partial class definedᴛOH {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this OH recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this OH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛOT {
    [global::go.GoPromoted(Depth = 3)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this OT recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 3)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this OT recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
partial class definedᴛOwn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref Own o, @string s) => defined_package.Set⁔(ref o, s);
}
partial class definedᴛPDH {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Speak(this PDH recvᴛ) => defined_package.Speak⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string With(this PDH recvᴛ, nint n, params ꓸꓸꓸstring sʗp) => defined_package.With⁔(recvᴛ, n, sʗp);
}
// </MethodForwarders>
