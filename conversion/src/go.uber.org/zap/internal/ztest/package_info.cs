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
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.go.uber.org.zap.@internal.ztest_package;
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
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("go.uber.org/zap")]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(MockClock))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/internal/ztest/clock.go", "clock.cs", "ACJegsyigoIAAhaClIKSgqKU/pSUqqKCgoIABiCigqaClJiagoKClIKYmIKGgqaC", "72-85:1;74-84:1.1;121-123:1", "", "36=Now/1/1/1")]
[assembly: GoPositionMap("go.uber.org/zap@/internal/ztest/timeout.go", "timeout.cs", "AB9CgqiCqoKCgpSCgoC2goKC", "51-51:1")]
[assembly: GoPositionMap("go.uber.org/zap@/internal/ztest/writer.go", "writer.cs", "ACJKgqqCgqiC7oLuggAGEIIABxiCgqqC")]
// </GoSourcePositionMaps>

namespace go.go.uber.org.zap.@internal;

using static global::go.go.uber.org.zap.@internal.ztest_package;
using time = global::go.time_package;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("ztest", ImportPath = "go.uber.org/zap/internal/ztest")]
public static partial class ztest_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct waiter {}
    [GoBoxViews] public partial struct Buffer {}
    public partial struct Discarder {}
    public partial struct FailWriter {}
    [GoBoxViews] public partial struct MockClock {}
    public partial struct ShortWriter {}
    public partial struct Syncer {}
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
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(ztest_package.Buffer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛBuffer;
[GoMethodHost(typeof(ztest_package.Discarder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛDiscarder;
[GoMethodHost(typeof(ztest_package.FailWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛFailWriter;
[GoMethodHost(typeof(ztest_package.MockClock)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛMockClock;
[GoMethodHost(typeof(ztest_package.ShortWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛShortWriter;
[GoMethodHost(typeof(ztest_package.Syncer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class ztestᴛSyncer;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class ztestᴛBuffer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Lines(this ж<Buffer> Ꮡb) => ztest_package.Lines⁔(Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Stripped(this ж<Buffer> Ꮡb) => ztest_package.Stripped⁔(Ꮡb);
}
partial class ztestᴛDiscarder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Write(this ref Discarder d, slice<byte> b) => ztest_package.Write⁔(ref d, b);
}
partial class ztestᴛFailWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Write(this FailWriter w, slice<byte> b) => ztest_package.Write⁔(w, b);
}
partial class ztestᴛMockClock {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Time Now(this ж<MockClock> Ꮡc) => ztest_package.Now⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Ticker> NewTicker(this ж<MockClock> Ꮡc, time.Duration d) => ztest_package.NewTicker⁔(Ꮡc, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void runAt(this ж<MockClock> Ꮡc, time.Time t, Action fn) => ztest_package.runAt⁔(Ꮡc, t, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add(this ж<MockClock> Ꮡc, time.Duration d) => ztest_package.Add⁔(Ꮡc, d);
}
partial class ztestᴛShortWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) Write(this ShortWriter w, slice<byte> b) => ztest_package.Write⁔(w, b);
}
partial class ztestᴛSyncer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetError(this ref Syncer s, error err) => ztest_package.SetError⁔(ref s, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Sync(this ref Syncer s) => ztest_package.Sync⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Called(this ref Syncer s) => ztest_package.Called⁔(ref s);
}
// </MethodForwarders>
