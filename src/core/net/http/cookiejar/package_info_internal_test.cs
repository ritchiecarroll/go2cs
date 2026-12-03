// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using testing = go.testing_package;
// </ImportedTypeAliases>

using go;
using static go.net.http.cookiejar_package;
using static go.net.http.cookiejar_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b686f737420737472696e673b20646f6d61696e20737472696e673b2077616e74446f6d61696e20737472696e673b2077616e74486f73744f6e6c7920626f6f6c3b2077616e74457272206572726f727d", "domainAndTypeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b20656e636f64656420737472696e677d", "punycodeTestCasesᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b2073756666697820737472696e677d", "hasDotSuffixTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<testPSL, global::go.net.http.cookiejar_package.PublicSuffixList>]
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
[assembly: GoPositionMap("net/http/cookiejar/jar_test.go", "jar_test.cs", "ABIkAA4UggAJBIKClIKUgpSokoKClNYAPYABgoKCgoLKABgygoKCgoKUlIKClIKCygAIEoKCgsoAFzCCgoLKABUsgoKCygAKFoKCgsoADh6CgoIADAoAG0SCgoKCgpSUgpSCAAYQkoKokoKClAAYNNKmgoKCgpSUgpaSgoKCpoKClKaCpoLKgoKCgpSC7gCaArYEgoKC3ACLAZgCgoKCuIKCAB9CAMQBigOCgoLcADNogoKCzAA6doKCgtwApAHKAoKCgriCgrKCgoCCpIKAgg==", "", "", "752=expiresIn/1/3/43,expiresIn/2/3/44,expiresIn/3/3/45;901=expiresIn/1/2/6,expiresIn/2/2/8,run/1/1/19;1199=expiresIn/1/2/25,expiresIn/2/2/53")]
[assembly: GoPositionMap("net/http/cookiejar/punycode_test.go", "punycode_test.cs", "AA0WAG+cAoKCgoKC")]
// </GoSourcePositionMaps>

namespace go.net.http;

using static go.net.http.cookiejar_package;
using static go.net.http.cookiejar_internal_test_package;
using testing = go.testing_package;

[GoPackage("cookiejar")]
public static partial class cookiejar_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸcookiejar() => builtin.initPackage(typeof(go.net.http.cookiejar_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cookiejar_internal_test_package.jarTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cookiejar_internal_testᴛjarTest;
[GoMethodHost(typeof(cookiejar_internal_test_package.testPSL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cookiejar_internal_testᴛtestPSL;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cookiejar_internal_testᴛjarTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void run(this jarTest test, ж<testing.T> Ꮡt, ж<global::go.net.http.cookiejar_package.Jar> Ꮡjar) => cookiejar_internal_test_package.run⁔(test, Ꮡt, Ꮡjar);
}
partial class cookiejar_internal_testᴛtestPSL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this testPSL _) => cookiejar_internal_test_package.String⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string PublicSuffix(this testPSL _, @string d) => cookiejar_internal_test_package.PublicSuffix⁔(_, d);
}
// </MethodForwarders>
