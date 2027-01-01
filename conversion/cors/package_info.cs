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
using static go.github.com.rs.cors_package;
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
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<log_package.Logger, Logger>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cors))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/rs/cors@v1.11.1/cors.go", "cors.cs", "AA9CgoIAKNIBgtyCqJS0yMiExoKCpoKEgoKCgoCEgpQABhKElIKCgoKCgsyElKiClKiCqIKUqIKCgqaogqqCAA4igoKCgoqClKaCgsyigoKUlIK6ooKCioKUpoKCuqKClIKCmoKUlIKCpoKClIKCpoKCgp6CgoKUgpSYgoaUgpSClIKUqKKClJaClJSClIKClIKCroKClIKUlIKUgpSoooK6ooKCqoKClIKUgoKCpoKCpqqChJSElIKCpg==", "156-158:1;160-162:2;273-291:1")]
[assembly: GoPositionMap("github.com/rs/cors@v1.11.1/utils.go", "utils.cs", "AAsYgqyCgoKU", "", "", "13=HasPrefix/1/1/1,HasSuffix/1/1/2")]
// </GoSourcePositionMaps>

namespace go.github.com.rs;

using static go.github.com.rs.cors_package;
using http = go.net.http_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("cors", ImportPath = "github.com/rs/cors")]
public static partial class cors_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct wildcard {}
    public partial interface Logger {}
    public partial struct Cors {}
    public partial struct Options {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸrsꓸcorsꓸinternal() => builtin.initPackage(typeof(go.github.com.rs.cors.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cors_package.Cors)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class corsᴛCors;
[GoMethodHost(typeof(cors_package.wildcard)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class corsᴛwildcard;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class corsᴛCors {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler Handler(this ж<Cors> Ꮡc, http.Handler h) => cors_package.Handler⁔(Ꮡc, h);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void HandlerFunc(this ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) => cors_package.HandlerFunc⁔(ref c, w, Ꮡr);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void ServeHTTP(this ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr, http.HandlerFunc next) => cors_package.ServeHTTP⁔(ref c, w, Ꮡr, next);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void handlePreflight(this ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) => cors_package.handlePreflight⁔(ref c, w, Ꮡr);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void handleActualRequest(this ref Cors c, http.ResponseWriter w, ж<http.Request> Ꮡr) => cors_package.handleActualRequest⁔(ref c, w, Ꮡr);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void logf(this ref Cors c, @string format, params ꓸꓸꓸany aʗp) => cors_package.logf⁔(ref c, format, aʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool OriginAllowed(this ref Cors c, ж<http.Request> Ꮡr) => cors_package.OriginAllowed⁔(ref c, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool allowed, slice<@string> varyHeaders) isOriginAllowed(this ref Cors c, ж<http.Request> Ꮡr, @string origin) => cors_package.isOriginAllowed⁔(ref c, Ꮡr, origin);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isMethodAllowed(this ref Cors c, @string method) => cors_package.isMethodAllowed⁔(ref c, method);
}
partial class corsᴛwildcard {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool match(this wildcard w, @string s) => cors_package.match⁔(w, s);
}
// </MethodForwarders>
