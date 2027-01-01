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
using static go.go.dtpmlib_package;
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
[assembly: GoImplement<Failure, error>(Promoted = true)]
[assembly: GoImplement<Holder, hidden>(Promoted = true)]
[assembly: GoImplement<OverGetter, getter<nint>>(Promoted = true)]
[assembly: GoImplement<Shown, Labeler>(Promoted = true)]
[assembly: GoImplement<Wrapped, hidden>(Promoted = true)]
[assembly: GoImplement<middle, hidden>(Promoted = true)]
[assembly: GoImplement<secret, Labeler>]
[assembly: GoImplement<secret, hidden>]
[assembly: GoImplement<seven, getter<nint>>]
[assembly: GoImplement<shown, Labeler>(Promoted = true)]
[assembly: GoImplement<shown, Labeler>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "AAsWgoKmlAAGEAAJDIKCpgAHEJTY2AAJDAANEMjYlAAhLtrckoCAABIUgg==")]
// </GoSourcePositionMaps>

namespace go.go;

using static global::go.go.dtpmlib_package;

[GoPackage("dtpmlib")]
public static partial class dtpmlib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface getter<T> {}
    internal partial interface hidden {}
    [GoValueClone("val")] internal partial struct cell<T> {}
    internal partial struct hides {}
    internal partial struct inner {}
    internal partial struct middle {}
    internal partial struct plain {}
    internal partial struct secret {}
    internal partial struct seven {}
    internal partial struct shown {}
    public partial interface Labeler {}
    [GoValueClone("val")] public partial struct Cell<T> {}
    public partial struct CellPanel {}
    public partial struct D {}
    public partial struct Dial {}
    public partial struct Failure {}
    [GoValueClone("Knob")] public partial struct GenericPanel<T> {}
    public partial struct HiddenPanel {}
    public partial struct Holder {}
    [GoValueClone("Val")] public partial struct Knob<T> {}
    public partial struct Outer {}
    public partial struct OverCell {}
    public partial struct OverDeep {}
    public partial struct OverGetter {}
    public partial struct OverHidden {}
    public partial struct OverPointer {}
    public partial struct Panel {}
    public partial struct PanelPointer {}
    public partial struct Shown {}
    public partial struct Wrapped {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(dtpmlib_package.D)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛD;
[GoMethodHost(typeof(dtpmlib_package.Dial)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛDial;
[GoMethodHost(typeof(dtpmlib_package.Knob<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛKnob;
[GoMethodHost(typeof(dtpmlib_package.Outer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛOuter;
[GoMethodHost(typeof(dtpmlib_package.cell<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛcell;
[GoMethodHost(typeof(dtpmlib_package.inner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛinner;
[GoMethodHost(typeof(dtpmlib_package.plain)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛplain;
[GoMethodHost(typeof(dtpmlib_package.secret)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛsecret;
[GoMethodHost(typeof(dtpmlib_package.seven)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class dtpmlibᴛseven;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class dtpmlibᴛD {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Bump(this ref D recvᴛ, @string s) => dtpmlib_package.Bump⁔(ref recvᴛ, s);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this D recvᴛ) => dtpmlib_package.Count⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void BumpTwice(this ref D d, @string s) => dtpmlib_package.BumpTwice⁔(ref d, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref D d) => dtpmlib_package.Name⁔(ref d);
}
partial class dtpmlibᴛDial {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Read(this Dial d, nint step) => dtpmlib_package.Read⁔(d, step);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Turn(this ref Dial d, nint by) => dtpmlib_package.Turn⁔(ref d, by);
}
partial class dtpmlibᴛKnob {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static T Held<T>(this Knob<T> k) => dtpmlib_package.Held⁔<T>(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Hold<T>(this ref Knob<T> k, T v) => dtpmlib_package.Hold⁔<T>(ref k, v);
}
partial class dtpmlibᴛOuter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Own(this ref Outer o) => dtpmlib_package.Own⁔(ref o);
}
partial class dtpmlibᴛcell {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Own<T>(this cell<T> _) => dtpmlib_package.Own⁔<T>(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Bump<T>(this ref cell<T> _Δp0, @string _Δp1) => dtpmlib_package.Bump⁔<T>(ref _Δp0, _Δp1);
}
partial class dtpmlibᴛinner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Bump(this ref inner @in, @string s) => dtpmlib_package.Bump⁔(ref @in, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Count(this inner @in) => dtpmlib_package.Count⁔(@in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref inner @in) => dtpmlib_package.Name⁔(ref @in);
}
partial class dtpmlibᴛplain {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Own(this plain _) => dtpmlib_package.Own⁔(_);
}
partial class dtpmlibᴛsecret {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Hid(this secret s) => dtpmlib_package.Hid⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Label(this secret s) => dtpmlib_package.Label⁔(s);
}
partial class dtpmlibᴛseven {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Get(this seven _) => dtpmlib_package.Get⁔(_);
}
// </MethodForwarders>
