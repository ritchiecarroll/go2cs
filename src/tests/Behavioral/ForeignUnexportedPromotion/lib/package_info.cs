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
using static go.ForeignUnexportedPromotion.lib_package;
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
[assembly: GoImplement(typeof(Box<>), typeof(Getter))]
[assembly: GoImplement<CountingOption, CallOption>(Pointer = true)]
[assembly: GoImplement<CountingOption, Preparer>(Pointer = true)]
[assembly: GoImplement<EmptyCallOption, CallOption>(Pointer = true)]
[assembly: GoImplement<EmptyCallOption, CallOption>]
[assembly: GoImplement<EmptyCallOption, Preparer>(Pointer = true)]
[assembly: GoImplement<EmptyCallOption, Preparer>]
[assembly: GoImplement<NamedOption, CallOption>(Pointer = true)]
[assembly: GoImplement<NamedOption, CallOption>]
[assembly: GoImplement<NamedOption, Preparer>(Pointer = true)]
[assembly: GoImplement<NamedOption, Preparer>]
[assembly: GoImplement<Quiet, CallOption>(Pointer = true)]
[assembly: GoImplement<Quiet, Preparer>(Pointer = true)]
[assembly: GoImplement<Square, Shape>(Pointer = true)]
[assembly: GoImplement<Square, Shape>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(callInfo))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("lib.go", "lib.cs", "ABUsgsqggKKg6qKCpoKmoOqigpKmlqKUgoK4gqbugoKUqMAADhyClJSilIKmppaClOzYgIAABxLakoCAgAAMFpQ=")]
// </GoSourcePositionMaps>

namespace go.ForeignUnexportedPromotion;

using static go.ForeignUnexportedPromotion.lib_package;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface CallOption {}
    public partial interface Cell {}
    public partial interface Getter {}
    public partial interface Preparer {}
    public partial interface Shape {}
    public partial interface Sided {}
    [GoValueClone("Value")] public partial struct Box<T> {}
    public partial struct CountingOption {}
    public partial struct EmptyCallOption {}
    public partial struct Labels {}
    public partial struct NamedOption {}
    public partial struct Quiet {}
    public partial struct Sides {}
    public partial struct Square {}
    public partial struct callInfo {}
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
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.CountingOption)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCountingOption;
[GoMethodHost(typeof(lib_package.EmptyCallOption)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛEmptyCallOption;
[GoMethodHost(typeof(lib_package.Labels)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛLabels;
[GoMethodHost(typeof(lib_package.NamedOption)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamedOption;
[GoMethodHost(typeof(lib_package.Quiet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛQuiet;
[GoMethodHost(typeof(lib_package.Sides)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSides;
[GoMethodHost(typeof(lib_package.Square)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛSquare;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any get<T>(this Box<T> b) => lib_package.get⁔<T>(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool set<T>(this ref Box<T> b, any v) => lib_package.set⁔<T>(ref b, v);
}
partial class libᴛCountingOption {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error before(this ref CountingOption o, ж<callInfo> Ꮡc) => lib_package.before⁔(ref o, Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void after(this ref CountingOption o, ж<callInfo> Ꮡc, @string tag) => lib_package.after⁔(ref o, Ꮡc, tag);
}
partial class libᴛEmptyCallOption {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error before(this EmptyCallOption _Δp0, ж<callInfo> _Δp1) => lib_package.before⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void after(this EmptyCallOption _Δp0, ж<callInfo> _Δp1, @string _Δp2) => lib_package.after⁔(_Δp0, _Δp1, _Δp2);
}
partial class libᴛLabels {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string label(this ref Labels l) => lib_package.label⁔(ref l);
}
partial class libᴛNamedOption {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error before(this NamedOption o, ж<callInfo> Ꮡc) => lib_package.before⁔(o, Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void after(this NamedOption o, ж<callInfo> Ꮡc, @string tag) => lib_package.after⁔(o, Ꮡc, tag);
}
partial class libᴛQuiet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error before(this ref Quiet _, ж<callInfo> Ꮡc) => lib_package.before⁔(ref _, Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void after(this ref Quiet _, ж<callInfo> Ꮡc, @string tag) => lib_package.after⁔(ref _, Ꮡc, tag);
}
partial class libᴛSides {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint sides(this Sides s) => lib_package.sides⁔(s);
}
partial class libᴛSquare {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this Square s) => lib_package.Name⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint sides(this Square s) => lib_package.sides⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string left, @string right) split(this Square s, nint at) => lib_package.split⁔(s, at);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string join(this Square s, @string separator, params ꓸꓸꓸstring partsʗp) => lib_package.join⁔(s, separator, partsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this Square s) => lib_package.string⁔(s);
}
// </MethodForwarders>
