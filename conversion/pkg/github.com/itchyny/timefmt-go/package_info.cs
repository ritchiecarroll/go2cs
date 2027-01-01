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
using static go.github.com.itchyny.timefmt_go.timefmt_package;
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
[assembly: GoImplement<expectedColonForZFormatError, error>]
[assembly: GoImplement<expectedFormatError, error>]
[assembly: GoImplement<expectedZAfterColonError, error>]
[assembly: GoImplement<parseFormatError, error>]
[assembly: GoImplement<parseZFormatError, error>]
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
[assembly: GoPositionMap("github.com/itchyny/timefmt-go@v0.1.8/format.go", "format.cs", "AAcSgqiCgoKCgoKCgoKCgpSCgrSCgpSClIKCtIKUgoKkgpSCgqSClIKCpIKUgoKkgoKClKaClIKUpKSkgoKClIKCtoKkgqSkpKS0tKSkgqSCpIKClIKkgpSkpKSClKSkgpSkpIKkgpS2pKSClKS0goKClIKCgqaCgoKUlIKCgpSCgpSCgoKmgoKCgoLYgpSCgoKUtIKClIK05oKCtqSkpKSkpKSkpKSkgpS0goKmpoKCAAQegoKUpKSkpKSkpIKCgqaUgoKkgoKkgoKk2IKClIKCgpSCgoKCgoKmpoKCgpSUgqakgoKUlLSCtqSmgoKCgqamgoKUpoKClMoADh4ADh4ACRQ=")]
[assembly: GoPositionMap("github.com/itchyny/timefmt-go@v0.1.8/parse.go", "parse.cs", "AAgUgqqCpqLigoKmgpKCgoKCgoKUgoKkgqSCgpSkgqSClIKUtoKCgpSCtoK2graCtoK2graClKSClKSClIKkgpSCpIKUgqSClKSCtoK2gpSkgraClKSClIK2goKUpIK2graCgoKUgoKCgqSSgpSClKSCgoKmgoKClIKCgpSUpIKClIKkgqSygoKUgoKClICCpIKCgoKUgoKCgoKmgoKCgpS4goKUgqSkgsaCgoKUlIKCgoCCgoK2graCgoLG5oKCtoKClKSkpKSkpKSkpIKClIKClLSCgpSCgpSmgoKUgpSClIKCgoKUlIKCgoKUgoKUgpSClJSmgsqCyoLKgsqCyoKmgoKUrIKCgoKClKaClKaCgoKCgpSmgpSmgoKCgoKClIKmtA==", "22-26:1", "", "", "", "27:41,28:9")]
// </GoSourcePositionMaps>

namespace go.github.com.itchyny.timefmt_go;

using static go.github.com.itchyny.timefmt_go.timefmt_package;

[GoPackage("timefmt", ImportPath = "github.com/itchyny/timefmt-go")]
public static partial class timefmt_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct expectedColonForZFormatError {}
    internal partial struct expectedFormatError {}
    internal partial struct expectedZAfterColonError {}
    internal partial struct parseFormatError {}
    internal partial struct parseZFormatError {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(timefmt_package.expectedColonForZFormatError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class timefmtᴛexpectedColonForZFormatError;
[GoMethodHost(typeof(timefmt_package.expectedFormatError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class timefmtᴛexpectedFormatError;
[GoMethodHost(typeof(timefmt_package.expectedZAfterColonError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class timefmtᴛexpectedZAfterColonError;
[GoMethodHost(typeof(timefmt_package.parseFormatError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class timefmtᴛparseFormatError;
[GoMethodHost(typeof(timefmt_package.parseZFormatError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class timefmtᴛparseZFormatError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class timefmtᴛexpectedColonForZFormatError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this expectedColonForZFormatError err) => timefmt_package.Error⁔(err);
}
partial class timefmtᴛexpectedFormatError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this expectedFormatError err) => timefmt_package.Error⁔(err);
}
partial class timefmtᴛexpectedZAfterColonError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this expectedZAfterColonError err) => timefmt_package.Error⁔(err);
}
partial class timefmtᴛparseFormatError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this parseFormatError err) => timefmt_package.Error⁔(err);
}
partial class timefmtᴛparseZFormatError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this parseZFormatError err) => timefmt_package.Error⁔(err);
}
// </MethodForwarders>
