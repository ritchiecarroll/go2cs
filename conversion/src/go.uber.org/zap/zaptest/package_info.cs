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
using static go.go.uber.org.zap.zaptest_package;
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
[assembly: GoTypeAlias("Buffer", "go.go.uber.org.zap.@internal.ztest_package.Buffer")]
[assembly: GoTypeAlias("Discarder", "go.go.uber.org.zap.@internal.ztest_package.Discarder")]
[assembly: GoTypeAlias("FailWriter", "go.go.uber.org.zap.@internal.ztest_package.FailWriter")]
[assembly: GoTypeAlias("ShortWriter", "go.go.uber.org.zap.@internal.ztest_package.ShortWriter")]
[assembly: GoTypeAlias("Syncer", "go.go.uber.org.zap.@internal.ztest_package.Syncer")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<TestingWriter, go.go.uber.org.zap.zapcore_package.WriteSyncer>]
[assembly: GoImplement<loggerOptionFunc, LoggerOption>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(loggerOptions))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/zaptest/logger.go", "logger.cs", "ACtUgqqCgrqikgADKKKmgqaCmpQADESCqoKCqKKWloKCpqiC", "49-51:1;56-58:1", "", "74=WithMarkFailed/1/1/3,ErrorOutput/1/1/3;78=NewDevelopmentEncoderConfig/1/1/2,NewConsoleEncoder/1/1/2,NewCore/1/1/1")]
[assembly: GoPositionMap("go.uber.org/zap@/zaptest/timeout.go", "timeout.cs", "ABxEggACEII=")]
// </GoSourcePositionMaps>

namespace go.go.uber.org.zap;

using static global::go.go.uber.org.zap.zaptest_package;

[GoPackage("zaptest", ImportPath = "go.uber.org/zap/zaptest")]
public static partial class zaptest_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface LoggerOption {}
    public partial interface TestingT {}
    public partial struct TestingWriter {}
    public partial struct loggerOptions {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzap() => builtin.initPackage(typeof(global::go.go.uber.org.zap_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸinternalꓸztest() => builtin.initPackage(typeof(global::go.go.uber.org.zap.@internal.ztest_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸzapcore() => builtin.initPackage(typeof(global::go.go.uber.org.zap.zapcore_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(zaptest_package.TestingWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zaptestᴛTestingWriter;
[GoMethodHost(typeof(zaptest_package.loggerOptionFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zaptestᴛloggerOptionFunc;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class zaptestᴛTestingWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static TestingWriter WithMarkFailed(this TestingWriter w, bool v) => zaptest_package.WithMarkFailed⁔(w, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint n, error err) Write(this TestingWriter w, slice<byte> p) => zaptest_package.Write⁔(w, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Sync(this TestingWriter w) => zaptest_package.Sync⁔(w);
}
partial class zaptestᴛloggerOptionFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void applyLoggerOption(this loggerOptionFunc f, ж<loggerOptions> Ꮡopts) => zaptest_package.applyLoggerOption⁔(f, Ꮡopts);
}
// </MethodForwarders>
