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
using static go.@internal.bisect_package;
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
[assembly: GoImplement<parseError, error>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("", Standard = true)]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Matcher))]
[assembly: GoFieldAccess(typeof(cond))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("internal/bisect/bisect.go", "bisect.cs", "ALsBggMACAKCppSmgoKCgriCgoKCgtyCgoKCgriUgriCgoKClIKClIKCgpSkpIKUpIKkgpSCpIKUpJSUgoKClIKUgpSCgpSUgoKCpgAUMsKosoKUqLKClKiSgoKCpqqigpSqwoKCgpSmqJKCgoKCgoKokoKCgoKClIKCgoKClIKssoKUqsKCgpSCppSCpoKCgoKCgpSCgriCgqaUgpS4AAgWooKCgoKqopSClIKCgoKCgoKCgoKCpoKCgqyy6JKCgoKCgpSCAAYQAAkEgoKCgpSCyoKClIK4gpSClIKCpLS0yIKmgoKkpAAIEIKCgoKUgqrCgoL+tLS0tLS0tLS0tILGgsaCxoLGgsaCxoLGgsaCyAAKEgAHFoKCgqaCgoKUpoKCgoKUpoKCgoKUABEqwoKClIKCgq7CgoKCyoKClII=")]
// </GoSourcePositionMaps>

namespace go.@internal;

using static go.@internal.bisect_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("bisect")]
public static partial class bisect_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct cond {}
    [GoValueClone("recent")] internal partial struct dedup {}
    internal partial struct parseError {}
    public partial interface Writer {}
    [GoBoxViews] public partial struct Matcher {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(go.sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(bisect_package.Matcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class bisectᴛMatcher;
[GoMethodHost(typeof(bisect_package.dedup)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class bisectᴛdedup;
[GoMethodHost(typeof(bisect_package.parseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class bisectᴛparseError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class bisectᴛMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool MarkerOnly(this ref Matcher m) => bisect_package.MarkerOnly⁔(ref m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ShouldEnable(this ж<Matcher> Ꮡm, uint64 id) => bisect_package.ShouldEnable⁔(Ꮡm, id);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ShouldPrint(this ж<Matcher> Ꮡm, uint64 id) => bisect_package.ShouldPrint⁔(Ꮡm, id);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool matchResult(this ref Matcher m, uint64 id) => bisect_package.matchResult⁔(ref m, id);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool FileLine(this ж<Matcher> Ꮡm, Writer w, @string @file, nint line) => bisect_package.FileLine⁔(Ꮡm, w, @file, line);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool fileLine(this ж<Matcher> Ꮡm, Writer w, @string @file, nint line) => bisect_package.fileLine⁔(Ꮡm, w, @file, line);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Stack(this ж<Matcher> Ꮡm, Writer w) => bisect_package.Stack⁔(Ꮡm, w);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool stack(this ж<Matcher> Ꮡm, Writer w) => bisect_package.stack⁔(Ꮡm, w);
}
partial class bisectᴛdedup {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool seen(this ж<dedup> Ꮡd, uint64 h) => bisect_package.seen⁔(Ꮡd, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool seenLossy(this ref dedup d, uint64 h) => bisect_package.seenLossy⁔(ref d, h);
}
partial class bisectᴛparseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref parseError e) => bisect_package.Error⁔(ref e);
}
// </MethodForwarders>
