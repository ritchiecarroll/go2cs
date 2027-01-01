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
using static go.github.com.google.go_cmp.cmp.@internal.diff_package;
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
[assembly: GoDynamicTypeLift("7374727563747b4e4920696e743b204e5820696e743b204e5920696e743b204e4d20696e747d", "stats_s")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/google/go-cmp/cmp")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(path))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/diff/debug_disable.go", "debug_disable.cs", "AA0cgpSC")]
[assembly: GoPositionMap("github.com/google/go-cmp@v0.7.0/cmp/internal/diff/diff.go", "diff.cs", "ABdUgoKClLS0tLTG6KKClLS0tLTGqpaWAAcYgoKUvJ6EpgABIAAAVIKCgpqaAAE8gpSmgoSClISCgpS0toKEgoKUlIK0tJaClJSmgoSClISCgpS0toKEgoKUlIK0tJaClJSmhIKCgoKUggAIFoKEgqS0tLTGgpSCqIKktLS0xoKUgsqCgpS0tLTqgICqgoKU")]
// </GoSourcePositionMaps>

namespace go.github.com.google.go_cmp.cmp.@internal;

using static go.github.com.google.go_cmp.cmp.@internal.diff_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("diff", ImportPath = "github.com/google/go-cmp/cmp/internal/diff")]
public static partial class diff_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct debugger {}
    [GoBoxViews] internal partial struct path {}
    internal partial struct point {}
    internal partial struct stats_s {}
    public partial struct EditScript {}
    public partial struct EditType {}
    public partial struct Result {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(diff_package.EditScript)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class diffᴛEditScript;
[GoMethodHost(typeof(diff_package.Result)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class diffᴛResult;
[GoMethodHost(typeof(diff_package.debugger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class diffᴛdebugger;
[GoMethodHost(typeof(diff_package.path)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class diffᴛpath;
[GoMethodHost(typeof(diff_package.point)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class diffᴛpoint;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class diffᴛEditScript {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this EditScript es) => diff_package.String⁔(es);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stats_s /*s*/ stats(this EditScript es) => diff_package.stats⁔(es);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Dist(this EditScript es) => diff_package.Dist⁔(es);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint LenX(this EditScript es) => diff_package.LenX⁔(es);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint LenY(this EditScript es) => diff_package.LenY⁔(es);
}
partial class diffᴛResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Equal(this Result r) => diff_package.Equal⁔(r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Similar(this Result r) => diff_package.Similar⁔(r);
}
partial class diffᴛdebugger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static EqualFunc Begin(this debugger _Δp0, nint _Δp1, nint _Δp2, EqualFunc f, ж<EditScript> _Δp4, ж<EditScript> _Δp5) => diff_package.Begin⁔(_Δp0, _Δp1, _Δp2, f, _Δp4, _Δp5);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Update(this debugger _) => diff_package.Update⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Finish(this debugger _) => diff_package.Finish⁔(_);
}
partial class diffᴛpath {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void connect(this ref path p, point dst, EqualFunc f) => diff_package.connect⁔(ref p, dst, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void append(this ref path p, EditType t) => diff_package.append⁔(ref p, t);
}
partial class diffᴛpoint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void add(this ref point p, nint dx, nint dy) => diff_package.add⁔(ref p, dx, dy);
}
// </MethodForwarders>
