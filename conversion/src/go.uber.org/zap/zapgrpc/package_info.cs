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
using static go.go.uber.org.zap.zapgrpc_package;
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
[assembly: GoImplement<optionFunc, Option>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Logger))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.uber.org/zap@/zapgrpc/zapgrpc.go", "zapgrpc.cs", "ACVSAAwcggACEIKCAAgWgoIACBSyuNzcgpQACRyipqKmooIACiKirKKsoqiiqKKCyqKooqiigsqiqKKoooLKoqiiqKKooqiCpoKE", "65-72:1;78-85:1", "", "81=Sugar/1/1/1,Core/1/1/2")]
// </GoSourcePositionMaps>

namespace go.go.uber.org.zap;

using static global::go.go.uber.org.zap.zapgrpc_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("zapgrpc", ImportPath = "go.uber.org/zap/zapgrpc")]
public static partial class zapgrpc_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct printer {}
    public partial interface Option {}
    public partial struct Logger {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzap() => builtin.initPackage(typeof(global::go.go.uber.org.zap_package));
    [GoInit] internal static void initᴛᴛimportꓸgo_uber_orgꓸzapꓸzapcore() => builtin.initPackage(typeof(global::go.go.uber.org.zap.zapcore_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(zapgrpc_package.Logger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapgrpcᴛLogger;
[GoMethodHost(typeof(zapgrpc_package.optionFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapgrpcᴛoptionFunc;
[GoMethodHost(typeof(zapgrpc_package.printer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class zapgrpcᴛprinter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class zapgrpcᴛLogger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Print(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Print⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Printf(this ref Logger l, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Printf⁔(ref l, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Println(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Println⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Info(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Info⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Infoln(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Infoln⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Infof(this ref Logger l, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Infof⁔(ref l, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warning(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Warning⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warningln(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Warningln⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Warningf(this ref Logger l, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Warningf⁔(ref l, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Error(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Error⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorln(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Errorln⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Errorf(this ref Logger l, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Errorf⁔(ref l, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatal(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Fatal⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatalln(this ref Logger l, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Fatalln⁔(ref l, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fatalf(this ref Logger l, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Fatalf⁔(ref l, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool V(this ref Logger l, nint level) => zapgrpc_package.V⁔(ref l, level);
}
partial class zapgrpcᴛoptionFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void apply(this optionFunc f, ж<Logger> Ꮡlog) => zapgrpc_package.apply⁔(f, Ꮡlog);
}
partial class zapgrpcᴛprinter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Print(this ref printer v, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Print⁔(ref v, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Printf(this ref printer v, @string format, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Printf⁔(ref v, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Println(this ref printer v, params ꓸꓸꓸany argsʗp) => zapgrpc_package.Println⁔(ref v, argsʗp);
}
// </MethodForwarders>
