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
using static go.ForeignInterfaceFieldPromotion.lib_package;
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
[assembly: GoImplement<ByPointer, Writer>]
[assembly: GoImplement<Counter, Writer>(Pointer = true)]
[assembly: GoImplement<Decoder, decoder>]
[assembly: GoImplement<Far, Decoder>(Promoted = true)]
[assembly: GoImplement<Hidden, Decoder>]
[assembly: GoImplement<Hidden, decoder>(Promoted = true)]
[assembly: GoImplement<Near, Decoder>(Promoted = true)]
[assembly: GoImplement<Near, Decoder>]
[assembly: GoImplement<Outer, decoder>(Promoted = true)]
[assembly: GoImplement<T, I>(Pointer = true)]
[assembly: GoImplement<T, I>]
[assembly: GoImplement<Text, stringer>(Promoted = true)]
[assembly: GoImplement<ToHidden, decoder>(Promoted = true)]
[assembly: GoImplement<V, Decoder>(Pointer = true)]
[assembly: GoImplement<V, Decoder>]
[assembly: GoImplement<mark, Sentinel>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AA0egpaWAAgQlpaCgg==")]
[assembly: GoPositionMap("missed.go", "missed.cs", "ABoeAAgMAAwS2oCA")]
// </GoSourcePositionMaps>

namespace go.ForeignInterfaceFieldPromotion;

using static go.ForeignInterfaceFieldPromotion.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface decoder {}
    internal partial struct mark {}
    public partial interface Decoder {}
    public partial interface I {}
    public partial interface Sentinel {}
    public partial interface Writer {}
    public partial interface stringer {}
    public partial struct ByPointer {}
    public partial struct ByPointer2 {}
    public partial struct ByValue {}
    public partial struct Counter {}
    public partial struct Far {}
    public partial struct Hidden {}
    public partial struct Near {}
    public partial struct Outer {}
    public partial struct T {}
    public partial struct Text {}
    public partial struct ToHidden {}
    public partial struct V {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounter;
[GoMethodHost(typeof(lib_package.T)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛT;
[GoMethodHost(typeof(lib_package.V)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛV;
[GoMethodHost(typeof(lib_package.mark)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛmark;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Write(this ref Counter c) => lib_package.Write⁔(ref c);
}
partial class libᴛT {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this T t) => lib_package.m⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this T t) => lib_package.Name⁔(t);
}
partial class libᴛV {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this V v) => lib_package.Decode⁔(v);
}
partial class libᴛmark {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void sentinel(this mark _) => lib_package.sentinel⁔(_);
}
// </MethodForwarders>
