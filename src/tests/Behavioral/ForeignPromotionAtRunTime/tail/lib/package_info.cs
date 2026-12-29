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
using static go.ForeignPromotionAtRunTime.tail.lib_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b61726728696e742c20737472696e672c202e2e2e696e742920737472696e673b20706c61696e282920737472696e677d", "Many_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b61726728696e742c20737472696e672c202e2e2e696e742920737472696e677d", "Asks_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b7072696e746628737472696e672c202e2e2e616e79297d", "Printf_type")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement(typeof(G<>), typeof(Arger))]
[assembly: GoImplement<Hold, Arger>(Pointer = true)]
[assembly: GoImplement<Hold, Arger>(Promoted = true)]
[assembly: GoImplement<Hold, Arger>]
[assembly: GoImplement<Mid, Arger>(Pointer = true)]
[assembly: GoImplement<Mid, Arger>]
[assembly: GoImplement<MidP, Arger>(Pointer = true)]
[assembly: GoImplement<MidP, Arger>]
[assembly: GoImplement<P, Arger>(Pointer = true)]
[assembly: GoImplement<S, Arger>(Pointer = true)]
[assembly: GoImplement<S, Arger>]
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
[assembly: GoPositionMap("generic.go", "generic.cs", "AAsQoKQADQyigoK2gqSCkoKkgqQ=", "17-21:1", "", "", "", "35:44,36:9")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwQoKLYsoKUgoKUABUcoLLYsOSChpSCgoKUgqKCqIKGooLUooKCgpTkgoiClA==")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime.tail;

using static go.ForeignPromotionAtRunTime.tail.lib_package;
using ꓸꓸꓸany = variadic<any>;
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
    internal partial interface Asks_type {}
    internal partial interface Many_type {}
    internal partial interface Printf_type {}
    internal partial interface Try_type<T> {}
    internal partial interface arger {}
    internal partial interface args<T> {}
    internal partial interface ones<T> {}
    public partial interface Arger {}
    [GoValueClone("V")] public partial struct G<T> {}
    public partial struct Hold {}
    public partial struct L {}
    public partial struct Mid {}
    public partial struct MidP {}
    public partial struct P {}
    public partial struct S {}
    public partial struct V {}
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
[GoMethodHost(typeof(lib_package.G<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛG;
[GoMethodHost(typeof(lib_package.L)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL;
[GoMethodHost(typeof(lib_package.P)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛP;
[GoMethodHost(typeof(lib_package.S)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛS;
[GoMethodHost(typeof(lib_package.V)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛV;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string arg<T>(this G<T> g, nint a, @string b, params ꓸꓸꓸnint cʗp) => lib_package.arg⁔<T>(g, a, b, cʗp);
}
partial class libᴛL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void printf(this ref L l, @string f, params ꓸꓸꓸany aʗp) => lib_package.printf⁔(ref l, f, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Log(this ref L l) => lib_package.Log⁔(ref l);
}
partial class libᴛP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string arg(this ж<P> Ꮡp, nint a, @string b, params ꓸꓸꓸnint cʗp) => lib_package.arg⁔(Ꮡp, a, b, cʗp);
}
partial class libᴛS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string arg(this S s, nint a, @string b, params ꓸꓸꓸnint cʗp) => lib_package.arg⁔(s, a, b, cʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string plain(this S s) => lib_package.plain⁔(s);
}
partial class libᴛV {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string arg(this V s, params ꓸꓸꓸnint cʗp) => lib_package.arg⁔(s, cʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string one(this V s, nint c) => lib_package.one⁔(s, c);
}
// </MethodForwarders>
