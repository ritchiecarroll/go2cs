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
using static go.PromotedThroughExportedForeignEmbed.lib_package;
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
[assembly: GoImplement(typeof(Gen<>), typeof(Decoder))]
[assembly: GoImplement(typeof(Gen<>), typeof(decoderI), Promoted = true)]
[assembly: GoImplement<Box, Namer>(Promoted = true)]
[assembly: GoImplement<Direct, Decoder>(Pointer = true)]
[assembly: GoImplement<Direct, Decoder>]
[assembly: GoImplement<Handle, decoderI>(Promoted = true)]
[assembly: GoImplement<Hidden, Namer>]
[assembly: GoImplement<Hidden, namer>(Promoted = true)]
[assembly: GoImplement<NBox, Namer>(Pointer = true)]
[assembly: GoImplement<NBox, Namer>]
[assembly: GoImplement<dec, Decoder>]
[assembly: GoImplement<dec, decoderI>]
[assembly: GoImplement<holder, Decoder>]
[assembly: GoImplement<holder, decoderI>(Promoted = true)]
[assembly: GoImplement<mid, Namer>(Promoted = true)]
[assembly: GoImplement<mid, Namer>]
[assembly: GoImplement<named, Namer>]
[assembly: GoImplement<named, namer>]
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
[assembly: GoPositionMap("chain.go", "chain.cs", "AAgMooKm2rjYlJQACxIACQ6igqaCAAoQ")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwQ2Jaiguz+AAkOAA0W3MrclIKC")]
// </GoSourcePositionMaps>

namespace go.PromotedThroughExportedForeignEmbed;

using static go.PromotedThroughExportedForeignEmbed.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface decoderI {}
    internal partial interface namer {}
    internal partial struct dec {}
    internal partial struct holder {}
    internal partial struct mid {}
    internal partial struct middle {}
    internal partial struct named {}
    public partial interface Decoder {}
    public partial interface Namer {}
    public partial struct Box {}
    public partial struct DayBuilder {}
    public partial struct Direct {}
    public partial struct Gen<T> {}
    public partial struct Handle {}
    public partial struct Hidden {}
    public partial struct List {}
    public partial struct NBox {}
    public partial struct Pile<T> {}
    public partial struct Value {}
    public partial struct Words {}
    public partial struct builder {}
    public partial struct inner {}
    public partial struct list {}
    public partial struct option<T> {}
    public partial struct pile<T> {}
    public partial struct unit {}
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
[GoMethodHost(typeof(lib_package.Direct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDirect;
[GoMethodHost(typeof(lib_package.NBox)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNBox;
[GoMethodHost(typeof(lib_package.builder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbuilder;
[GoMethodHost(typeof(lib_package.dec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛdec;
[GoMethodHost(typeof(lib_package.holder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛholder;
[GoMethodHost(typeof(lib_package.inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛinner;
[GoMethodHost(typeof(lib_package.list)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛlist;
[GoMethodHost(typeof(lib_package.named)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛnamed;
[GoMethodHost(typeof(lib_package.pile<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛpile;
[GoMethodHost(typeof(lib_package.unit)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛunit;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛDirect {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this Direct _) => lib_package.Decode⁔(_);
}
partial class libᴛNBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this NBox b) => lib_package.Name⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Bump(this ref NBox b) => lib_package.Bump⁔(ref b);
}
partial class libᴛbuilder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<builder> Append(this ж<builder> Ꮡb, nint v) => lib_package.Append⁔(Ꮡb, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this ref builder b) => lib_package.Len⁔(ref b);
}
partial class libᴛdec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this dec d) => lib_package.Decode⁔(d);
}
partial class libᴛholder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint N(this holder h) => lib_package.N⁔(h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Bump(this ж<holder> Ꮡh) => lib_package.Bump⁔(Ꮡh);
}
partial class libᴛinner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static inner With(this inner i, nint n) => lib_package.With⁔(i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static unit Unit(this inner i) => lib_package.Unit⁔(i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref inner i, unit u) => lib_package.Set⁔(ref i, u);
}
partial class libᴛlist {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static list With(this list l, nint v) => lib_package.With⁔(l, v);
}
partial class libᴛnamed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this named n) => lib_package.Name⁔(n);
}
partial class libᴛpile {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<pile<T>> Push<T>(this ж<pile<T>> Ꮡp, T v) => lib_package.Push⁔<T>(Ꮡp, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (T, option<T>) Top<T>(this ref pile<T> p) => lib_package.Top⁔<T>(ref p);
}
partial class libᴛunit {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Text(this unit u) => lib_package.Text⁔(u);
}
// </MethodForwarders>
