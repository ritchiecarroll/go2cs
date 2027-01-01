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
using http = go.net.http_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.golang_jwt.jwt.v5.request_package;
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
[assembly: GoImplement<ArgumentExtractor, Extractor>(Pointer = true)]
[assembly: GoImplement<ArgumentExtractor, Extractor>]
[assembly: GoImplement<BearerExtractor, Extractor>(Pointer = true)]
[assembly: GoImplement<BearerExtractor, Extractor>]
[assembly: GoImplement<HeaderExtractor, Extractor>(Pointer = true)]
[assembly: GoImplement<HeaderExtractor, Extractor>]
[assembly: GoImplement<MultiExtractor, Extractor>(Pointer = true)]
[assembly: GoImplement<MultiExtractor, Extractor>]
[assembly: GoImplement<PostExtractionFilter, Extractor>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(fromRequestParser))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/request/extractor.go", "extractor.cs", "AAkWAAccpIKCpgAEEKSWgoK4zISCgoKCpgAHFIKClAAGEqKGgpQ=")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/request/oauth2.go", "oauth2.cs", "AAcQhIKUqs4=")]
[assembly: GoPositionMap("github.com/golang-jwt/jwt/v5@v5.3.1/request/request.go", "request.cs", "AAoetJaCqIKUgqiCgqisggALGoKCuqKC", "60-62:1;67-69:1")]
// </GoSourcePositionMaps>

namespace go.github.com.golang_jwt.jwt.v5;

using static go.github.com.golang_jwt.jwt.v5.request_package;
using http = go.net.http_package;

[GoPackage("request", ImportPath = "github.com/golang-jwt/jwt/v5/request")]
public static partial class request_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Extractor {}
    public partial struct ArgumentExtractor {}
    public partial struct BearerExtractor {}
    public partial struct HeaderExtractor {}
    public partial struct MultiExtractor {}
    public partial struct PostExtractionFilter {}
    public partial struct fromRequestParser {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgolang_jwtꓸjwtꓸv5() => builtin.initPackage(typeof(go.github.com.golang_jwt.jwt.v5.jwt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(request_package.ArgumentExtractor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requestᴛArgumentExtractor;
[GoMethodHost(typeof(request_package.BearerExtractor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requestᴛBearerExtractor;
[GoMethodHost(typeof(request_package.HeaderExtractor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requestᴛHeaderExtractor;
[GoMethodHost(typeof(request_package.MultiExtractor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requestᴛMultiExtractor;
[GoMethodHost(typeof(request_package.PostExtractionFilter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class requestᴛPostExtractionFilter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class requestᴛArgumentExtractor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) ExtractToken(this ArgumentExtractor e, ж<http.Request> Ꮡreq) => request_package.ExtractToken⁔(e, Ꮡreq);
}
partial class requestᴛBearerExtractor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) ExtractToken(this BearerExtractor e, ж<http.Request> Ꮡreq) => request_package.ExtractToken⁔(e, Ꮡreq);
}
partial class requestᴛHeaderExtractor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) ExtractToken(this HeaderExtractor e, ж<http.Request> Ꮡreq) => request_package.ExtractToken⁔(e, Ꮡreq);
}
partial class requestᴛMultiExtractor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) ExtractToken(this MultiExtractor e, ж<http.Request> Ꮡreq) => request_package.ExtractToken⁔(e, Ꮡreq);
}
partial class requestᴛPostExtractionFilter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (@string, error) ExtractToken(this ref PostExtractionFilter e, ж<http.Request> Ꮡreq) => request_package.ExtractToken⁔(ref e, Ꮡreq);
}
// </MethodForwarders>
