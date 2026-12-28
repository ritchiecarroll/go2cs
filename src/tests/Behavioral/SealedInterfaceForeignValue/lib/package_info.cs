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
using static go.SealedInterfaceForeignValue.lib_package;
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
[assembly: GoImplement(typeof(Box<>), typeof(Describer))]
[assembly: GoImplement(typeof(BoxHolder<>), typeof(Describer))]
[assembly: GoImplement<Counter, Describer>(Pointer = true)]
[assembly: GoImplement<Hits, Describer>(Pointer = true)]
[assembly: GoImplement<Holder, Describer>(Pointer = true)]
[assembly: GoImplement<Holder, Describer>]
[assembly: GoImplement<Named, Describer>(Pointer = true)]
[assembly: GoImplement<Named, Describer>]
[assembly: GoImplement<Named, describer>]
[assembly: GoImplement<Path, Describer>(Pointer = true)]
[assembly: GoImplement<Path, Describer>]
[assembly: GoImplement<Renamed, Describer>(Pointer = true)]
[assembly: GoImplement<Renamed, Describer>]
[assembly: GoImplement<SharedHits, Describer>(Pointer = true)]
[assembly: GoImplement<SharedHits, Describer>]
[assembly: GoImplement<WithName, Option>(Pointer = true)]
[assembly: GoImplement<WithName, Option>]
[assembly: GoImplement<Wrapped, Describer>(Pointer = true)]
[assembly: GoImplement<Wrapped, Describer>]
[assembly: GoImplement<secret, Describer>]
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
[assembly: GoPositionMap("lib.go", "lib.cs", "ABMk2qCmopSCgqbsopSCpgAGEoKUgqYABhCCguyC7IKCAA0U2IKCABQWgoK62tqWgoKm")]
// </GoSourcePositionMaps>

namespace go.SealedInterfaceForeignValue;

using static go.SealedInterfaceForeignValue.lib_package;

[GoPackage("lib")]
public static partial class lib_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct secret {}
    public partial interface Describer {}
    public partial interface Option {}
    public partial interface describer {}
    public partial interface option {}
    [GoValueClone("Value")] public partial struct Box<T> {}
    [GoValueClone("Box")] public partial struct BoxHolder<T> {}
    public partial struct Counter {}
    public partial struct DeepHolder {}
    public partial struct Hits {}
    public partial struct Holder {}
    public partial struct Named {}
    public partial struct Path {}
    public partial struct Renamed {}
    public partial struct Settings {}
    public partial struct SharedHits {}
    public partial struct Twice {}
    public partial struct WithName {}
    public partial struct Wrapped {}
    public partial struct hits {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(lib_package.Box<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛBox;
[GoMethodHost(typeof(lib_package.Counter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛCounter;
[GoMethodHost(typeof(lib_package.Named)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛNamed;
[GoMethodHost(typeof(lib_package.OptionFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛOptionFunc;
[GoMethodHost(typeof(lib_package.Path)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛPath;
[GoMethodHost(typeof(lib_package.Renamed)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛRenamed;
[GoMethodHost(typeof(lib_package.WithName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛWithName;
[GoMethodHost(typeof(lib_package.hits)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛhits;
[GoMethodHost(typeof(lib_package.secret)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class libᴛsecret;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class libᴛBox {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe<T>(this Box<T> b, nint _) => lib_package.describe⁔<T>(b, _);
}
partial class libᴛCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this ref Counter c, nint indent) => lib_package.describe⁔(ref c, indent);
}
partial class libᴛNamed {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this Named n, nint indent) => lib_package.describe⁔(n, indent);
}
partial class libᴛOptionFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void apply(this OptionFunc f, ж<Settings> Ꮡs) => lib_package.apply⁔(f, Ꮡs);
}
partial class libᴛPath {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this Path p, nint _) => lib_package.describe⁔(p, _);
}
partial class libᴛRenamed {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this Renamed recvᴛ, nint arg1ᴛ) => lib_package.describe⁔(recvᴛ, arg1ᴛ);
}
partial class libᴛWithName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this WithName w, ж<Settings> Ꮡs) => lib_package.apply⁔(w, Ꮡs);
}
partial class libᴛhits {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this ref hits h, nint indent) => lib_package.describe⁔(ref h, indent);
}
partial class libᴛsecret {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) describe(this secret s, nint _) => lib_package.describe⁔(s, _);
}
// </MethodForwarders>
