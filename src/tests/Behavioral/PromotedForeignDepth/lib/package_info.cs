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
using static go.PromotedForeignDepth.lib_package;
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
[assembly: GoImplement<Box, Sealed>(Pointer = true)]
[assembly: GoImplement<Box, Sealed>(Promoted = true)]
[assembly: GoImplement<Box, Sealed>]
[assembly: GoImplement<Case, Sealed>(Promoted = true)]
[assembly: GoImplement<Coded, Decoder2>]
[assembly: GoImplement<Coded, Decoder>(Promoted = true)]
[assembly: GoImplement<Coded, Decoder>]
[assembly: GoImplement<DefinedMethod, Decoder2>(Pointer = true)]
[assembly: GoImplement<DefinedMethod, Decoder2>]
[assembly: GoImplement<DefinedMethod, Decoder>(Pointer = true)]
[assembly: GoImplement<DefinedMethod, Decoder>]
[assembly: GoImplement<DefinedOne, Decoder2>]
[assembly: GoImplement<DefinedOne, Decoder>]
[assembly: GoImplement<Direct, Decoder2>(Pointer = true)]
[assembly: GoImplement<Direct, Decoder2>]
[assembly: GoImplement<Direct, Decoder>(Pointer = true)]
[assembly: GoImplement<Direct, Decoder>]
[assembly: GoImplement<Holder, Decoder2>]
[assembly: GoImplement<Holder, Decoder>]
[assembly: GoImplement<Mid, Decoder2>]
[assembly: GoImplement<Mid, Decoder>]
[assembly: GoImplement<MixedNear, Decoder2>]
[assembly: GoImplement<MixedNear, Decoder>(Promoted = true)]
[assembly: GoImplement<MixedNear, Decoder>]
[assembly: GoImplement<Other, Decoder2>(Pointer = true)]
[assembly: GoImplement<Other, Decoder2>]
[assembly: GoImplement<Other, Decoder>(Pointer = true)]
[assembly: GoImplement<Other, Decoder>]
[assembly: GoImplement<Retold, Teller>]
[assembly: GoImplement<Stamp, Sealed>(Pointer = true)]
[assembly: GoImplement<Stamp, Sealed>]
[assembly: GoImplement<TieOver, Decoder2>(Pointer = true)]
[assembly: GoImplement<TieOver, Decoder2>]
[assembly: GoImplement<TieOver, Decoder>(Pointer = true)]
[assembly: GoImplement<TieOver, Decoder>]
[assembly: GoImplement<Told, Teller>(Promoted = true)]
[assembly: GoImplement<Told, Teller>]
[assembly: GoImplement<Voice, Teller>(Pointer = true)]
[assembly: GoImplement<Voice, Teller>]
[assembly: GoImplement<Wax, Sealed>(Pointer = true)]
[assembly: GoImplement<far0, Decoder2>]
[assembly: GoImplement<far0, Decoder>]
[assembly: GoImplement<far1, Decoder2>]
[assembly: GoImplement<far1, Decoder>]
[assembly: GoImplement<near0, Decoder2>]
[assembly: GoImplement<near0, Decoder>]
[assembly: GoImplement<near1, Decoder2>]
[assembly: GoImplement<near1, Decoder>]
[assembly: GoImplement<tied, Decoder2>]
[assembly: GoImplement<tied, Decoder>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(bfar0))]
[assembly: GoFieldAccess(typeof(bnear0))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("definedtie.go", "definedtie.cs", "AAgMggAVIA==")]
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwQABMWAA0U2AATFgAPGICAABQYgIAADhLYACE+")]
[assembly: GoPositionMap("ranked.go", "ranked.cs", "ABYogtqAgKKWloKClKjA")]
[assembly: GoPositionMap("twonames.go", "twonames.cs", "ABswlA==")]
// </GoSourcePositionMaps>

namespace go.PromotedForeignDepth;

using static go.PromotedForeignDepth.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct below {}
    [GoBoxViews] internal partial struct bfar0 {}
    internal partial struct bfar1 {}
    internal partial struct bfar2 {}
    internal partial struct bfar3 {}
    [GoBoxViews] internal partial struct bnear0 {}
    internal partial struct bnear1 {}
    internal partial struct far0 {}
    internal partial struct far1 {}
    internal partial struct far2 {}
    internal partial struct far3 {}
    internal partial struct near0 {}
    internal partial struct near1 {}
    internal partial struct pfar0 {}
    internal partial struct pfar1 {}
    internal partial struct pfar2 {}
    internal partial struct pfar3 {}
    internal partial struct pnear0 {}
    internal partial struct pnear1 {}
    internal partial struct ptied {}
    internal partial struct tied {}
    public partial interface Decoder {}
    public partial interface Decoder2 {}
    public partial interface Sealed {}
    public partial interface Teller {}
    public partial struct BFar {}
    public partial struct BNear {}
    public partial struct Box {}
    public partial struct Case {}
    public partial struct Coded {}
    public partial struct DeepTie {}
    public partial struct DefinedBelow {}
    public partial struct DefinedFields {}
    [GoAmbiguousPromotion("Decode", 1)] public partial struct DefinedGeneric {}
    public partial struct DefinedHidden {}
    [GoAmbiguousPromotion("Decode", 1)] public partial struct DefinedIfaceTie {}
    public partial struct DefinedMethod {}
    public partial struct DefinedOne {}
    [GoAmbiguousPromotion("Decode", 1)] public partial struct DefinedPointers {}
    [GoAmbiguousPromotion("Decode", 1)] public partial struct DefinedTie {}
    [GoAmbiguousPromotion("Decode", 1)] public partial struct DefinedTieAgain {}
    public partial struct Direct {}
    public partial struct Far {}
    public partial struct HiddenTie {}
    public partial struct Holder {}
    public partial struct IfaceTie {}
    public partial struct Mid {}
    public partial struct MixedNear {}
    public partial struct MixedTie {}
    public partial struct Named {}
    public partial struct Near {}
    public partial struct Other {}
    public partial struct PFar {}
    public partial struct PNear {}
    public partial struct Retold {}
    public partial struct Stamp {}
    public partial struct Tie {}
    public partial struct TieOver {}
    public partial struct Told {}
    public partial struct Twin {}
    public partial struct Voice {}
    public partial struct Wax {}
    public partial struct ifaceTie {}
    public partial struct named {}
    public partial struct overNamed {}
    public partial struct pointers {}
    [GoValueClone("V")] public partial struct twinOf<T> {}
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
[GoMethodHost(typeof(lib_package.DefinedGeneric)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedGeneric;
[GoMethodHost(typeof(lib_package.DefinedMethod)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedMethod;
[GoMethodHost(typeof(lib_package.DefinedOne)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedOne;
[GoMethodHost(typeof(lib_package.DefinedPointers)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedPointers;
[GoMethodHost(typeof(lib_package.DefinedTie)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedTie;
[GoMethodHost(typeof(lib_package.DefinedTieAgain)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDefinedTieAgain;
[GoMethodHost(typeof(lib_package.Direct)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDirect;
[GoMethodHost(typeof(lib_package.Other)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛOther;
[GoMethodHost(typeof(lib_package.Retold)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛRetold;
[GoMethodHost(typeof(lib_package.Stamp)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStamp;
[GoMethodHost(typeof(lib_package.TieOver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTieOver;
[GoMethodHost(typeof(lib_package.Voice)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛVoice;
[GoMethodHost(typeof(lib_package.Wax)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWax;
[GoMethodHost(typeof(lib_package.bfar0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbfar0;
[GoMethodHost(typeof(lib_package.bnear0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛbnear0;
[GoMethodHost(typeof(lib_package.far0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛfar0;
[GoMethodHost(typeof(lib_package.near0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛnear0;
[GoMethodHost(typeof(lib_package.pfar0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛpfar0;
[GoMethodHost(typeof(lib_package.pnear0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛpnear0;
[GoMethodHost(typeof(lib_package.ptied)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛptied;
[GoMethodHost(typeof(lib_package.tied)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛtied;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛDefinedGeneric {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this DefinedGeneric recvᴛ) => lib_package.Only⁔(recvᴛ);
}
partial class libᴛDefinedMethod {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this DefinedMethod recvᴛ) => lib_package.Only⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this DefinedMethod _) => lib_package.Decode⁔(_);
}
partial class libᴛDefinedOne {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this DefinedOne recvᴛ) => lib_package.Decode⁔(recvᴛ);
}
partial class libᴛDefinedPointers {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this DefinedPointers recvᴛ) => lib_package.Only⁔(recvᴛ);
}
partial class libᴛDefinedTie {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this DefinedTie recvᴛ) => lib_package.Only⁔(recvᴛ);
}
partial class libᴛDefinedTieAgain {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this DefinedTieAgain recvᴛ) => lib_package.Only⁔(recvᴛ);
}
partial class libᴛDirect {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this Direct _) => lib_package.Decode⁔(_);
}
partial class libᴛOther {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this Other _) => lib_package.Decode⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Only(this Other _) => lib_package.Only⁔(_);
}
partial class libᴛRetold {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this Retold recvᴛ) => lib_package.Count⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Tell(this Retold recvᴛ) => lib_package.Tell⁔(recvᴛ);
}
partial class libᴛStamp {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string seal(this Stamp s) => lib_package.seal⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Open(this Stamp s) => lib_package.Open⁔(s);
}
partial class libᴛTieOver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this TieOver _) => lib_package.Decode⁔(_);
}
partial class libᴛVoice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Tell(this Voice v) => lib_package.Tell⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this Voice v) => lib_package.Count⁔(v);
}
partial class libᴛWax {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string seal(this ref Wax w) => lib_package.seal⁔(ref w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Open(this ref Wax w) => lib_package.Open⁔(ref w);
}
partial class libᴛbfar0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this ж<bfar0> Ꮡb) => lib_package.Decode⁔(Ꮡb);
}
partial class libᴛbnear0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this ж<bnear0> Ꮡb) => lib_package.Decode⁔(Ꮡb);
}
partial class libᴛfar0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this far0 _) => lib_package.Decode⁔(_);
}
partial class libᴛnear0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this near0 _) => lib_package.Decode⁔(_);
}
partial class libᴛpfar0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this ref pfar0 p) => lib_package.Decode⁔(ref p);
}
partial class libᴛpnear0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this ref pnear0 p) => lib_package.Decode⁔(ref p);
}
partial class libᴛptied {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this ref ptied p) => lib_package.Decode⁔(ref p);
}
partial class libᴛtied {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Decode(this tied _) => lib_package.Decode⁔(_);
}
// </MethodForwarders>
