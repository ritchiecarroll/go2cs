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
using static go.SealedInterfaceThroughEmbed.lib_package;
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
[assembly: GoImplement(typeof(GenericBox<>), typeof(Sealed), Promoted = true)]
[assembly: GoImplement(typeof(keeper<>), typeof(Keeps<>))]
[assembly: GoImplement<Both, Decoder>]
[assembly: GoImplement<Both, Marked>(Pointer = true)]
[assembly: GoImplement<Both, Marked>]
[assembly: GoImplement<Both, Marker>(Pointer = true)]
[assembly: GoImplement<Both, Marker>]
[assembly: GoImplement<Both, Sealed>(Pointer = true)]
[assembly: GoImplement<Box, Decoder>]
[assembly: GoImplement<Box, Sealed>(Pointer = true)]
[assembly: GoImplement<Box, Sealed>(Promoted = true)]
[assembly: GoImplement<Box, Sealed>]
[assembly: GoImplement<Counted, Marker>(Pointer = true)]
[assembly: GoImplement<Counter, Decoder>(Pointer = true)]
[assembly: GoImplement<Counter, Sealed>(Pointer = true)]
[assembly: GoImplement<Decodes, Decoder>(Promoted = true)]
[assembly: GoImplement<Decodes, Decoder>]
[assembly: GoImplement<DecodesBelow, Decoder>(Promoted = true)]
[assembly: GoImplement<Door, Gate>(Pointer = true)]
[assembly: GoImplement<Door, Gate>]
[assembly: GoImplement<Hall, Gate>(Pointer = true)]
[assembly: GoImplement<Hall, Gate>(Promoted = true)]
[assembly: GoImplement<Hall, Gate>]
[assembly: GoImplement<HiddenBox, Sealed>(Promoted = true)]
[assembly: GoImplement<M, Marker>(Pointer = true)]
[assembly: GoImplement<M, Marker>]
[assembly: GoImplement<Sealed, unnamed>]
[assembly: GoImplement<Stepper, Decoder>]
[assembly: GoImplement<Stepper, Sealed>(Pointer = true)]
[assembly: GoImplement<Stepper, Step>(Pointer = true)]
[assembly: GoImplement<Stepper, Step>]
[assembly: GoImplement<UnnamedBox, unnamed>(Promoted = true)]
[assembly: GoImplement<V, Decoder>(Pointer = true)]
[assembly: GoImplement<V, Decoder>]
[assembly: GoImplement<V, Sealed>(Pointer = true)]
[assembly: GoImplement<V, Sealed>]
[assembly: GoImplement<hidden, Decoder>]
[assembly: GoImplement<hidden, Sealed>(Promoted = true)]
[assembly: GoImplement<hidden, Sealed>]
[assembly: GoImplement<holdsUnnamed, Decoder>]
[assembly: GoImplement<holdsUnnamed, Sealed>]
[assembly: GoImplement<holdsUnnamed, unnamed>(Promoted = true)]
[assembly: GoImplement<inner, Decoder>]
[assembly: GoImplement<inner, Sealed>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(step))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ABksgsjagICigIAACQyUgpSCpqaClKSkpIKmABYaABwkgpSCAA4WoKSCgqYADBgABhCClIKmlAAKFJKwpJSigqYAChSC2A==")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceThroughEmbed;

using static go.SealedInterfaceThroughEmbed.lib_package;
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
    internal partial interface unnamed {}
    internal partial struct hidden {}
    internal partial struct holdsUnnamed {}
    internal partial struct inner {}
    [GoValueClone("value")] internal partial struct keeper<T> {}
    public partial interface Decoder {}
    public partial interface Gate {}
    public partial interface Keeps<T> {}
    public partial interface Marked {}
    public partial interface Marker {}
    public partial interface Other {}
    public partial interface Sealed {}
    public partial interface Step {}
    public partial struct Both {}
    public partial struct Box {}
    public partial struct Counted {}
    public partial struct Counter {}
    public partial struct Decodes {}
    public partial struct DecodesBelow {}
    public partial struct Door {}
    public partial struct FieldBox {}
    [GoValueClone("Value")] public partial struct GenericBox<T> {}
    public partial struct Hall {}
    public partial struct HiddenBox {}
    public partial struct Holder {}
    public partial struct M {}
    public partial struct Stepper {}
    public partial struct UnnamedBox {}
    public partial struct V {}
    public partial struct step {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Counted)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounted;
[GoMethodHost(typeof(lib_package.Counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounter;
[GoMethodHost(typeof(lib_package.Door)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDoor;
[GoMethodHost(typeof(lib_package.FieldBox)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛFieldBox;
[GoMethodHost(typeof(lib_package.M)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛM;
[GoMethodHost(typeof(lib_package.Stepper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛStepper;
[GoMethodHost(typeof(lib_package.V)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛV;
[GoMethodHost(typeof(lib_package.keeper<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛkeeper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛCounted {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mark(this ref Counted c) => lib_package.mark⁔(ref c);
}
partial class libᴛCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this ref Counter c) => lib_package.Decode⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string seal(this ref Counter c) => lib_package.seal⁔(ref c);
}
partial class libᴛDoor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Door d) => lib_package.Name⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @lock(this Door d) => lib_package.lock⁔(d);
}
partial class libᴛFieldBox {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this FieldBox recvᴛ) => lib_package.Decode⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string seal(this FieldBox recvᴛ) => lib_package.seal⁔(recvᴛ);
}
partial class libᴛM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mark(this M _) => lib_package.mark⁔(_);
}
partial class libᴛStepper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<step> step(this Stepper v, step s, params ꓸꓸꓸnint moreʗp) => lib_package.step⁔(v, s, moreʗp);
}
partial class libᴛV {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Decode(this V v) => lib_package.Decode⁔(v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string seal(this V v) => lib_package.seal⁔(v);
}
partial class libᴛkeeper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Kept<T>(this keeper<T> k) => lib_package.Kept⁔<T>(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string keep<T>(this keeper<T> k, T value) => lib_package.keep⁔<T>(k, value);
}
// </MethodForwarders>
