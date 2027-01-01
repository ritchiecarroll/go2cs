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
using static go.ForeignPromotionAtRunTime.trees.lib_package;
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
[assembly: GoImplement<E0, HasM>]
[assembly: GoImplement<E0, Mer>(Pointer = true)]
[assembly: GoImplement<E0, Mer>]
[assembly: GoImplement<E1, HasM>(Pointer = true)]
[assembly: GoImplement<E1, HasM>]
[assembly: GoImplement<E1, Mer>(Pointer = true)]
[assembly: GoImplement<E1, Mer>]
[assembly: GoImplement<E2, HasM>(Pointer = true)]
[assembly: GoImplement<E2, HasM>]
[assembly: GoImplement<E2, Mer>(Pointer = true)]
[assembly: GoImplement<E2, Mer>]
[assembly: GoImplement<E6, HasM>]
[assembly: GoImplement<E6, Mer>(Pointer = true)]
[assembly: GoImplement<E6, Mer>]
[assembly: GoImplement<E7, HasM>(Pointer = true)]
[assembly: GoImplement<E7, HasM>]
[assembly: GoImplement<E7, Mer>(Pointer = true)]
[assembly: GoImplement<E7, Mer>]
[assembly: GoImplement<I0, HasM>]
[assembly: GoImplement<I0, Mer>(Pointer = true)]
[assembly: GoImplement<I0, Mer>(Promoted = true)]
[assembly: GoImplement<I0, Mer>]
[assembly: GoImplement<I1, Mer>(Promoted = true)]
[assembly: GoImplement<L0, HasM>(Pointer = true)]
[assembly: GoImplement<L0, HasM>]
[assembly: GoImplement<L0, Mer>(Pointer = true)]
[assembly: GoImplement<L0, Mer>]
[assembly: GoImplement<L1, HasM>(Pointer = true)]
[assembly: GoImplement<L1, Mer>(Pointer = true)]
[assembly: GoImplement<L2, HasM>(Pointer = true)]
[assembly: GoImplement<L2, HasM>]
[assembly: GoImplement<L2, Mer>(Pointer = true)]
[assembly: GoImplement<L2, Mer>]
[assembly: GoImplement<L3, HasM>(Pointer = true)]
[assembly: GoImplement<L3, Mer>(Pointer = true)]
[assembly: GoImplement<L4, HasM>(Pointer = true)]
[assembly: GoImplement<L4, HasM>]
[assembly: GoImplement<L4, Mer>(Pointer = true)]
[assembly: GoImplement<L4, Mer>]
[assembly: GoImplement<L5, HasM>(Pointer = true)]
[assembly: GoImplement<L5, Mer>(Pointer = true)]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAoOgtiC2ILYgtiC2IIADxSC7oIAFCKCABMcgoKCpoKUlIKCgqaClJQ=", "85-89:1;96-100:1", "", "", "", "115:41,116:9,126:39,127:9")]
// </GoSourcePositionMaps>

namespace go.ForeignPromotionAtRunTime.trees;

using static go.ForeignPromotionAtRunTime.trees.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface hasm {}
    public partial interface HasM {}
    public partial interface Mer {}
    public partial struct E0 {}
    public partial struct E1 {}
    public partial struct E2 {}
    public partial struct E3 {}
    public partial struct E4 {}
    public partial struct E5 {}
    public partial struct E6 {}
    public partial struct E7 {}
    public partial struct F0 {}
    public partial struct I0 {}
    public partial struct I1 {}
    public partial struct L0 {}
    public partial struct L1 {}
    public partial struct L2 {}
    public partial struct L3 {}
    public partial struct L4 {}
    public partial struct L5 {}
    public partial struct L6 {}
    public partial struct L7 {}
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
[GoMethodHost(typeof(lib_package.E1)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛE1;
[GoMethodHost(typeof(lib_package.E2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛE2;
[GoMethodHost(typeof(lib_package.E7)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛE7;
[GoMethodHost(typeof(lib_package.L0)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL0;
[GoMethodHost(typeof(lib_package.L1)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL1;
[GoMethodHost(typeof(lib_package.L2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL2;
[GoMethodHost(typeof(lib_package.L3)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL3;
[GoMethodHost(typeof(lib_package.L4)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL4;
[GoMethodHost(typeof(lib_package.L5)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛL5;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛE1 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this E1 _) => lib_package.m⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this E1 _) => lib_package.M⁔(_);
}
partial class libᴛE2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this E2 _) => lib_package.m⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this E2 _) => lib_package.M⁔(_);
}
partial class libᴛE7 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this E7 _) => lib_package.m⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this E7 _) => lib_package.M⁔(_);
}
partial class libᴛL0 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this L0 x) => lib_package.m⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this L0 x) => lib_package.M⁔(x);
}
partial class libᴛL1 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this ref L1 x) => lib_package.m⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this ref L1 x) => lib_package.M⁔(ref x);
}
partial class libᴛL2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this L2 x) => lib_package.m⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this L2 x) => lib_package.M⁔(x);
}
partial class libᴛL3 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this ref L3 x) => lib_package.m⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this ref L3 x) => lib_package.M⁔(ref x);
}
partial class libᴛL4 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this L4 x) => lib_package.m⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this L4 x) => lib_package.M⁔(x);
}
partial class libᴛL5 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string m(this ref L5 x) => lib_package.m⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string M(this ref L5 x) => lib_package.M⁔(ref x);
}
// </MethodForwarders>
