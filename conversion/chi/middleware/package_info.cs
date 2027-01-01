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
using bufio = go.bufio_package;
using http = go.net.http_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.go_chi.chi.v5.middleware_package;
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
[assembly: GoImplement<DefaultLogFormatter, LogFormatter>(Pointer = true)]
[assembly: GoImplement<basicWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<basicWriter, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<basicWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<compressResponseWriter, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<defaultLogEntry, LogEntry>(Pointer = true)]
[assembly: GoImplement<defaultLogEntry, LogFormatter>]
[assembly: GoImplement<flushHijackWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<flushHijackWriter, go.net.http_package.Flusher>(Pointer = true)]
[assembly: GoImplement<flushHijackWriter, go.net.http_package.Hijacker>(Pointer = true)]
[assembly: GoImplement<flushWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<flushWriter, go.net.http_package.Flusher>(Pointer = true)]
[assembly: GoImplement<go.compress.flate_package.Writer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.compress.gzip_package.Writer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<go.net.http_package.ResponseWriter, io_package.Writer>]
[assembly: GoImplement<hijackWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<hijackWriter, go.net.http_package.Hijacker>(Pointer = true)]
[assembly: GoImplement<http2FancyWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<http2FancyWriter, go.net.http_package.Flusher>(Pointer = true)]
[assembly: GoImplement<http2FancyWriter, go.net.http_package.Pusher>(Pointer = true)]
[assembly: GoImplement<httpFancyWriter, WrapResponseWriter>(Pointer = true)]
[assembly: GoImplement<httpFancyWriter, go.net.http_package.Flusher>(Pointer = true)]
[assembly: GoImplement<httpFancyWriter, go.net.http_package.Hijacker>(Pointer = true)]
[assembly: GoImplement<httpFancyWriter, io_package.ReaderFrom>(Pointer = true)]
[assembly: GoImplement<log_package.Logger, LoggerInterface>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(compressResponseWriter))]
[assembly: GoFieldAccess(typeof(defaultLogEntry))]
[assembly: GoFieldAccess(typeof(go.github.com.go_chi.chi.v5.chi_package.Context))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(httpFancyWriter))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/basic_auth.go", "basic_auth.cs", "AAoUgpKSgoKCpoKCgqbKgoI=", "11-27:1;12-26:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/clean_path.go", "clean_path.cs", "AAsYgoKUgoKClJSm", "13-27:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/client_ip.go", "client_ip.cs", "AA4aAANeooKCkpKCgoKClIKUAAReooKUgpKSgoCClJKCgpSClIK2gpQABEaCgpSEgoKCgoKClJSCgqYAAyKCgoKUvoKCgpSugoIAAhaCgICAgICCgoKClJSCgpSCgKaQgIC4goKClKyigpSCgpasgoKClIKClKiCgoKmAAIYgoKClA==", "63-76:1;64-75:1.1;126-149:1;127-148:1.1;132-142:1.1.1;186-205:1;187-204:1.1;190-197:1.1.1;221-226:1;258-274:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/compress.go", "compress.cs", "ABIgABE6ooIACzKmgoKCgoKUgoKUlLiCuAAHQpieAAI0ooKClIKqgpaCgIKqpoKmgoK4qoKCpAAHEIKWkqSCqIKWloKCgIKCopSCpoCC7raCgoKmABg4hIKWgpSCgpSmooKClIKWgqaCgqaCgoKWlJSigqamgoKU7oKAgqiAgpaC2oKClKaCgpSmgoKUpoKmgoKClKaCgoKU", "185-187:1;208-227:1;242-244:1;250-250:2;257-257:3", "", "", "148:21")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/content_charset.go", "content_charset.cs", "AAscooKmkpKCgqaCgqbMooKCqIKCgqiCgoKCpg==", "19-33:1;20-32:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/content_encoding.go", "content_encoding.cs", "AAkUooKClJKShIKCloKCgqaU", "15-33:1;16-31:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/content_type.go", "content_type.cs", "AAkSgoSCvqKCgqaSkoSCpoKUgoKm", "10-15:1;11-14:1.1;26-44:1;27-43:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/deprecation.go", "deprecation.cs", "AAosooKolJKSlIKU", "30-39:1;31-38:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/get_head.go", "get_head.cs", "AAoUgoKCgoKCgpS6moKCgoK4", "11-38:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/heartbeat.go", "heartbeat.cs", "AAgYgoKCgoKCgpSUlA==", "13-24:1;14-22:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/logger.go", "logger.cs", "AA8eAAMwgqiCgoKClIKypoKCAAwkooKoooIACx6ylILugoKUgpSCgpSUgoKClIKUAAkUgpS0tLS0tpSCgoKClKa2gqaCgoKU", "45-58:1;46-56:1.1;51-53:1.1.1", "", "", "", "34:61,35:17")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/maybe.go", "maybe.cs", "AAcQgoKCkoKU", "9-18:1;11-17:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/middleware.go", "middleware.cs", "/IKEAAcYgg==", "7-11:1;8-10:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/nocache.go", "nocache.cs", "AAgYlu4ACCSChoKCuoKmpg==", "41-56:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/page_route.go", "page_route.cs", "AAgUgoSCgpQ=", "11-19:1;12-18:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/path_rewrite.go", "path_rewrite.cs", "AAgSgoSS", "10-15:1;11-14:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/profiler.go", "profiler.cs", "AAwsgoKUgpSCpoKCgoKClIKCgoKClA==", "26-28:1;29-31:2")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/realip.go", "realip.cs", "AAoYkpIAARyCgoKUpqaClIKCgIKCgIK0gpQ=", "29-34:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/recoverer.go", "recoverer.cs", "ABAsgoKCgoamgoKUpoLKgpS4lIKsgoKCgoKW7qKClIKCgpaCloKCgoK6goKogoKCuIKUpoKCgpSClIKUpoKCgqaChJSCgoKmgoKCgqaClIKCgpSUgoSmgoKCpoKClIKClIKClIKUgoKClJSCgoKClJQ=", "23-46:1;24-43:1.1", "", "", "", "19:93,20:13")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/request_id.go", "request_id.cs", "ABxcgoKClIKCgoKCpgACEIKCgoKCgpSClKqCgpSClKiC", "68-77:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/request_size.go", "request_size.cs", "AAgSgoKCgpSU", "10-16:1;11-14:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/route_headers.go", "route_headers.cs", "AAhUgsqCgoKClJKmgoKCgpSCgpSCpoKCpoKShIKogoKClIKCgoLMgoKClAAJFIKCgoKmgpQACBKCgoKmgoKU", "78-107:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/strip.go", "strip.cs", "AAwcgoKCgoKUlIKCgpSmlAACEIKCgoKClKaGlpSClIKmlKqC", "15-32:1;42-67:1;74-76:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/sunset.go", "sunset.cs", "AAksooKmoqKUgpQ=", "27-36:1;28-35:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/supress_notfound.go", "supress_notfound.cs", "AAoegoSCkoKClA==", "16-26:1;17-25:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/terminal.go", "terminal.cs", "AAscgoKCgoKCgoSCgoKCgoKChMoAABSCgoK6ooKUgoI=")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/throttle.go", "throttle.cs", "ABhGgqyCqIKCpoKmgoKmAAcSgoKUppKSlLaCgraiqLSilILagsSCgqSCgoK0soKUpKaCgrgADiKCgpiCgoKCgpQ=", "77-133:1;78-130:1.1;89-91:1.1.1;96-98:1.1.2;117-120:1.1.3", "", "", "", "80:68,81:21,90:72,91:25,121:72,122:25")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/timeout.go", "timeout.cs", "AAlAgoKCgqKCgriCgoI=", "33-47:1;34-45:1.1;36-41:1.1.1", "", "", "", "16:55,17:17")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/url_format.go", "url_format.cs", "AAscAAFAgoKUgpSCgqaCgpSCgpSCypSU", "47-75:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/value.go", "value.cs", "AAgSgoKCgpQ=", "10-16:1;11-14:1.1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/middleware/wrap_writer.go", "wrap_writer.cs", "AAoegpSUgoKCpoKCgpSClIK4gqYAGVCCgoKUgoKCgsqygoKCgoSCpoKUlIKmgoK4goKCuIKmgqaCpoKmggAKEIKmAAkOgoKmAAkOgqaCgqaCAAkUgqaCgqaCpqKMgpSCgoKCpoKCggAJFIKm")]
// </GoSourcePositionMaps>

namespace go.github.com.go_chi.chi.v5;

using static go.github.com.go_chi.chi.v5.middleware_package;
using bufio = go.bufio_package;
using http = go.net.http_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;

[GoPackage("middleware", ImportPath = "github.com/go-chi/chi/v5/middleware")]
public static partial class middleware_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface compressFlusher {}
    internal partial interface ioResetterWriter {}
    internal partial struct basicWriter {}
    internal partial struct compressResponseWriter {}
    internal partial struct defaultLogEntry {}
    internal partial struct flushHijackWriter {}
    internal partial struct flushWriter {}
    internal partial struct hijackWriter {}
    internal partial struct http2FancyWriter {}
    [GoBoxViews] internal partial struct httpFancyWriter {}
    internal partial struct prettyStack {}
    internal partial struct throttler {}
    internal partial struct token {}
    public partial interface LogEntry {}
    public partial interface LogFormatter {}
    public partial interface LoggerInterface {}
    public partial interface WrapResponseWriter {}
    public partial struct Compressor {}
    public partial struct DefaultLogFormatter {}
    public partial struct HeaderRoute {}
    public partial struct HeaderRouter {}
    public partial struct Pattern {}
    public partial struct ThrottleOpts {}
    public partial struct contextKey {}
    public partial struct ctxKeyRequestID {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸflate() => builtin.initPackage(typeof(compress.flate_package));
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸgzip() => builtin.initPackage(typeof(compress.gzip_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsubtle() => builtin.initPackage(typeof(crypto.subtle_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸexpvar() => builtin.initPackage(typeof(expvar_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸgo_chiꓸchiꓸv5() => builtin.initPackage(typeof(go.github.com.go_chi.chi.v5.chi_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmime() => builtin.initPackage(typeof(mime_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸpprof() => builtin.initPackage(typeof(go.net.http.pprof_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(go.net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(middleware_package.Compressor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛCompressor;
[GoMethodHost(typeof(middleware_package.DefaultLogFormatter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛDefaultLogFormatter;
[GoMethodHost(typeof(middleware_package.HeaderRoute)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛHeaderRoute;
[GoMethodHost(typeof(middleware_package.HeaderRouter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛHeaderRouter;
[GoMethodHost(typeof(middleware_package.Pattern)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛPattern;
[GoMethodHost(typeof(middleware_package.basicWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛbasicWriter;
[GoMethodHost(typeof(middleware_package.compressResponseWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛcompressResponseWriter;
[GoMethodHost(typeof(middleware_package.contextKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛcontextKey;
[GoMethodHost(typeof(middleware_package.defaultLogEntry)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛdefaultLogEntry;
[GoMethodHost(typeof(middleware_package.flushHijackWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛflushHijackWriter;
[GoMethodHost(typeof(middleware_package.flushWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛflushWriter;
[GoMethodHost(typeof(middleware_package.hijackWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛhijackWriter;
[GoMethodHost(typeof(middleware_package.http2FancyWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛhttp2FancyWriter;
[GoMethodHost(typeof(middleware_package.httpFancyWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛhttpFancyWriter;
[GoMethodHost(typeof(middleware_package.prettyStack)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛprettyStack;
[GoMethodHost(typeof(middleware_package.throttler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class middlewareᴛthrottler;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class middlewareᴛCompressor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetEncoder(this ж<Compressor> Ꮡc, @string encoding, EncoderFunc fn) => middleware_package.SetEncoder⁔(Ꮡc, encoding, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler Handler(this ж<Compressor> Ꮡc, http.Handler next) => middleware_package.Handler⁔(Ꮡc, next);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (io.Writer, @string, Action) selectEncoder(this ref Compressor c, http.Header h, io.Writer w) => middleware_package.selectEncoder⁔(ref c, h, w);
}
partial class middlewareᴛDefaultLogFormatter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static LogEntry NewLogEntry(this ж<DefaultLogFormatter> Ꮡl, ж<http.Request> Ꮡr) => middleware_package.NewLogEntry⁔(Ꮡl, Ꮡr);
}
partial class middlewareᴛHeaderRoute {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsMatch(this HeaderRoute r, @string value) => middleware_package.IsMatch⁔(r, value);
}
partial class middlewareᴛHeaderRouter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static HeaderRouter Route(this HeaderRouter hr, @string header, @string match, Func<http.Handler, http.Handler> middlewareHandler) => middleware_package.Route⁔(hr, header, match, middlewareHandler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static HeaderRouter RouteAny(this HeaderRouter hr, @string header, slice<@string> match, Func<http.Handler, http.Handler> middlewareHandler) => middleware_package.RouteAny⁔(hr, header, match, middlewareHandler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static HeaderRouter RouteDefault(this HeaderRouter hr, Func<http.Handler, http.Handler> handler) => middleware_package.RouteDefault⁔(hr, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler Handler(this HeaderRouter hr, http.Handler next) => middleware_package.Handler⁔(hr, next);
}
partial class middlewareᴛPattern {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Match(this Pattern p, @string v) => middleware_package.Match⁔(p, v);
}
partial class middlewareᴛbasicWriter {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this basicWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void WriteHeader(this ref basicWriter b, nint code) => middleware_package.WriteHeader⁔(ref b, code);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint n, error err) Write(this ref basicWriter b, slice<byte> buf) => middleware_package.Write⁔(ref b, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void maybeWriteHeader(this ref basicWriter b) => middleware_package.maybeWriteHeader⁔(ref b);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void flush(this ref basicWriter b) => middleware_package.flush⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Status(this ref basicWriter b) => middleware_package.Status⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint BytesWritten(this ref basicWriter b) => middleware_package.BytesWritten⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Tee(this ref basicWriter b, io.Writer w) => middleware_package.Tee⁔(ref b, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.ResponseWriter Unwrap(this ref basicWriter b) => middleware_package.Unwrap⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Discard(this ref basicWriter b) => middleware_package.Discard⁔(ref b);
}
partial class middlewareᴛcompressResponseWriter {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this compressResponseWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isCompressible(this ref compressResponseWriter cw) => middleware_package.isCompressible⁔(ref cw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void WriteHeader(this ж<compressResponseWriter> Ꮡcw, nint code) => middleware_package.WriteHeader⁔(Ꮡcw, code);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this ж<compressResponseWriter> Ꮡcw, slice<byte> p) => middleware_package.Write⁔(Ꮡcw, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static io.Writer writer(this ref compressResponseWriter cw) => middleware_package.writer⁔(ref cw);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Flush(this ref compressResponseWriter cw) => middleware_package.Flush⁔(ref cw);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, ж<bufio.ReadWriter>, error) Hijack(this ref compressResponseWriter cw) => middleware_package.Hijack⁔(ref cw);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Push(this ref compressResponseWriter cw, @string target, ж<http.PushOptions> Ꮡopts) => middleware_package.Push⁔(ref cw, target, Ꮡopts);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ref compressResponseWriter cw) => middleware_package.Close⁔(ref cw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.ResponseWriter Unwrap(this ref compressResponseWriter cw) => middleware_package.Unwrap⁔(ref cw);
}
partial class middlewareᴛcontextKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref contextKey k) => middleware_package.String⁔(ref k);
}
partial class middlewareᴛdefaultLogEntry {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Write(this ref defaultLogEntry l, nint status, nint bytes, http.Header header, time.Duration elapsed, any extra) => middleware_package.Write⁔(ref l, status, bytes, header, elapsed, extra);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Panic(this ref defaultLogEntry l, any v, slice<byte> stack) => middleware_package.Panic⁔(ref l, v, stack);
}
partial class middlewareᴛflushHijackWriter {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this flushHijackWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Flush(this ref flushHijackWriter f) => middleware_package.Flush⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, ж<bufio.ReadWriter>, error) Hijack(this ref flushHijackWriter f) => middleware_package.Hijack⁔(ref f);
}
partial class middlewareᴛflushWriter {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this flushWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Flush(this ref flushWriter f) => middleware_package.Flush⁔(ref f);
}
partial class middlewareᴛhijackWriter {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this hijackWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, ж<bufio.ReadWriter>, error) Hijack(this ref hijackWriter f) => middleware_package.Hijack⁔(ref f);
}
partial class middlewareᴛhttp2FancyWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Push(this ref http2FancyWriter f, @string target, ж<http.PushOptions> Ꮡopts) => middleware_package.Push⁔(ref f, target, Ꮡopts);
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this http2FancyWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Flush(this ref http2FancyWriter f) => middleware_package.Flush⁔(ref f);
}
partial class middlewareᴛhttpFancyWriter {
    [global::go.GoPromoted(Depth = 2)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static http.Header Header(this httpFancyWriter recvᴛ) => middleware_package.Header⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void Flush(this ref httpFancyWriter f) => middleware_package.Flush⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (net.Conn, ж<bufio.ReadWriter>, error) Hijack(this ref httpFancyWriter f) => middleware_package.Hijack⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (int64, error) ReadFrom(this ж<httpFancyWriter> Ꮡf, io.Reader r) => middleware_package.ReadFrom⁔(Ꮡf, r);
}
partial class middlewareᴛprettyStack {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) parse(this prettyStack s, slice<byte> debugStack, any rvr, bool useColor) => middleware_package.parse⁔(s, debugStack, rvr, useColor);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) decorateLine(this prettyStack s, @string line, bool useColor, nint num) => middleware_package.decorateLine⁔(s, line, useColor, num);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) decorateFuncCallLine(this prettyStack s, @string line, bool useColor, nint num) => middleware_package.decorateFuncCallLine⁔(s, line, useColor, num);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) decorateSourceLine(this prettyStack s, @string line, bool useColor, nint num) => middleware_package.decorateSourceLine⁔(s, line, useColor, num);
}
partial class middlewareᴛthrottler {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void setRetryAfterHeaderIfNeeded(this throttler t, http.ResponseWriter w, bool ctxDone) => middleware_package.setRetryAfterHeaderIfNeeded⁔(t, w, ctxDone);
}
// </MethodForwarders>
