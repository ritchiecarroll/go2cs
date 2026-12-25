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
using static go.DynamicInterfaceKeywordMethod.lib_package;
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
[assembly: GoForeignPromotion(typeof(Named), "lock", "Gate")]
[assembly: GoImplement<Both, Gate>(Pointer = true)]
[assembly: GoImplement<Both, Gate>(Promoted = true)]
[assembly: GoImplement<Both, Gate>]
[assembly: GoImplement<Both, Mark>(Pointer = true)]
[assembly: GoImplement<Both, Mark>(Promoted = true)]
[assembly: GoImplement<Both, Mark>]
[assembly: GoImplement<Door, Gate>(Pointer = true)]
[assembly: GoImplement<Door, Gate>]
[assembly: GoImplement<Holds, Gate>(Pointer = true)]
[assembly: GoImplement<Holds, Gate>(Promoted = true)]
[assembly: GoImplement<Holds, Gate>]
[assembly: GoImplement<HoldsPointer, Gate>(Promoted = true)]
[assembly: GoImplement<Knob, Gate>(Pointer = true)]
[assembly: GoImplement<Named, Gate>(Pointer = true)]
[assembly: GoImplement<Named, Gate>]
[assembly: GoImplement<Tag, Mark>(Pointer = true)]
[assembly: GoImplement<Tag, Mark>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABEagtiSgIDoABYclIKUgqaCpg==")]
// </GoSourcePositionMaps>

namespace go.DynamicInterfaceKeywordMethod;

using static go.DynamicInterfaceKeywordMethod.lib_package;

[GoPackage("lib", ImportPath = "go2cs/DynamicInterfaceKeywordMethod/lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Gate {}
    public partial interface Mark {}
    public partial struct Both {}
    public partial struct Door {}
    public partial struct Holds {}
    public partial struct HoldsPointer {}
    public partial struct Knob {}
    public partial struct Named {}
    public partial struct Tag {}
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
[GoMethodHost(typeof(lib_package.Door)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛDoor;
[GoMethodHost(typeof(lib_package.Knob)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛKnob;
[GoMethodHost(typeof(lib_package.Named)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
[GoMethodHost(typeof(lib_package.Tag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTag;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛDoor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Door d) => lib_package.Name⁔(d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @lock(this Door d) => lib_package.lock⁔(d);
}
partial class libᴛKnob {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Knob k) => lib_package.Name⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @lock(this ref Knob k) => lib_package.lock⁔(ref k);
}
partial class libᴛNamed {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @lock(this Named recvᴛ) => lib_package.lock⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Named recvᴛ) => lib_package.Name⁔(recvᴛ);
}
partial class libᴛTag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @base(this Tag t) => lib_package.base⁔(t);
}
// </MethodForwarders>
