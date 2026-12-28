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
using static go.BoundPastHiddenEmbed.deeper.lib_package;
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
[assembly: GoImplement<Named, Namer>(Promoted = true)]
[assembly: GoImplement<Named, hidden>(Promoted = true)]
[assembly: GoImplement<hid, hidden>(Pointer = true)]
[assembly: GoImplement<holder, Namer>(Promoted = true)]
[assembly: GoImplement<holder, Namer>]
[assembly: GoImplement<holder2, hidden>(Promoted = true)]
[assembly: GoImplement<nm, Namer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(holder2))]
[assembly: GoFieldAccess(typeof(mid))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "AAwWoKKAgIAACQyCggALDoIACAwACwwACRCSgIDqgtiC")]
// </GoSourcePositionMaps>

namespace go.BoundPastHiddenEmbed.deeper;

using static go.BoundPastHiddenEmbed.deeper.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface hidden {}
    [GoValueClone("v")] internal partial struct cell<T> {}
    [GoValueClone("A")] internal partial struct counter {}
    internal partial struct hid {}
    internal partial struct holder {}
    internal partial struct holder2 {}
    [GoValueClone("counter")] internal partial struct low {}
    internal partial struct mid {}
    internal partial struct nm {}
    internal partial struct wrap {}
    public partial interface Namer {}
    public partial struct Box<T> {}
    public partial struct Mixed {}
    public partial struct Named {}
    public partial struct Two {}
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
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Mixed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛMixed;
[GoMethodHost(typeof(lib_package.Named)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
[GoMethodHost(typeof(lib_package.Two)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛTwo;
[GoMethodHost(typeof(lib_package.cell<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛcell;
[GoMethodHost(typeof(lib_package.counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛcounter;
[GoMethodHost(typeof(lib_package.hid)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛhid;
[GoMethodHost(typeof(lib_package.nm)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛnm;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap<T>(this ref Box<T> b, T v) => lib_package.Swap⁔<T>(ref b, v);
}
partial class libᴛMixed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Swap(this ref Mixed m, nint n) => lib_package.Swap⁔(ref m, n);
}
partial class libᴛNamed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this Named n, @string s) => lib_package.Set⁔(n, s);
}
partial class libᴛTwo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SwapLow(this Two t, nint n) => lib_package.SwapLow⁔(t, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SwapHigh(this ref Two t, nint n) => lib_package.SwapHigh⁔(ref t, n);
}
partial class libᴛcell {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static T Get<T>(this cell<T> c) => lib_package.Get⁔<T>(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Put<T>(this ref cell<T> c, T v) => lib_package.Put⁔<T>(ref c, v);
}
partial class libᴛcounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Read(this counter c) => lib_package.Read⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Inc(this ref counter c, nint d) => lib_package.Inc⁔(ref c, d);
}
partial class libᴛhid {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Hid(this ref hid h) => lib_package.Hid⁔(ref h);
}
partial class libᴛnm {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this nm n, @string p) => lib_package.Name⁔(n, p);
}
// </MethodForwarders>
