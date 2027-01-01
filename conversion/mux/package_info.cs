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
using url = go.net.url_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.gorilla.mux_package;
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
[assembly: GoImplement<MatcherFunc, matcher>]
[assembly: GoImplement<MiddlewareFunc, middleware>]
[assembly: GoImplement<Router, matcher>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<headerMatcher, matcher>]
[assembly: GoImplement<headerRegexMatcher, matcher>]
[assembly: GoImplement<methodMatcher, matcher>]
[assembly: GoImplement<routeRegexp, matcher>(Pointer = true)]
[assembly: GoImplement<schemeMatcher, matcher>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Route))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(routeRegexp))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/gorilla/mux@v1.8.1/middleware.go", "middleware.cs", "AA8mgqiigrqCroKEgoKCgsq+gpSCgoKCgqa4", "40-53:1;41-52:1.1")]
[assembly: GoPositionMap("github.com/gorilla/mux@v1.8.1/mux.go", "mux.cs", "ABEmhJiCABaUAYKUgqaCpoKCpoKUpoKCAAIcooKEgoKmuIKCgqaogoKCpoKuooKCgpaKgoKUgoKmgoKCgoKmgqaCpqiCqoIAAiyiggACFqKCAAISooIAAhCEgoKqgqqCqoSqoqqCqoKqoqqCqoKqoqqiqoKsgqq+ooKCgpSClIKCgoKClKaAgoKCgpS2AA42ooKUrqKClKaigqaiggACEoKClIKUhoKmqIKCgoK4qqKCgqaqooKClIKClKqigoKUgoKCgpSUqIKCgqaogqSClIKChoKCgoKmgriqgqSClIKChoKCgoKmgriogqo=")]
[assembly: GoPositionMap("github.com/gorilla/mux@v1.8.1/regexp.go", "regexp.cs", "AB5ShIKCloSCgoKCloKWgoKClIKCgoKCgoKEgoKCgoKCloKolpaCgoKogoKClISCpoKmgoKCpoKCloKCqIKqABZEooKChIKmpoKUgoKUqIKCgoKClIKUlIKIgoLsrKKClIKCgpSqgoKCgoCClKSClIKAgqSElIKClIKUgoKUlKaCuqKCgoKUgsaCgoLYgpS4ggAIHsSCgoSCpoKCpoKCloKCgoSCgoKCgoKUlMyCgoKCAAQQgoKUpoKC", "", "", "114=String/1/1/5;176=String/1/1/2")]
[assembly: GoPositionMap("github.com/gorilla/mux@v1.8.1/route.go", "route.cs", "ABpIgqiygqaWgoKCggACFIKmggABEILKgoKmhISogpSClIKoggACEIKoooKsooKUqIKogq6igqaCgpSoggAGGqKClKiigpSCgpSCpriClIKCpoKCgqaUgoKmgpSmggAEEKIAAhiygoKClMyiAAIasoKCgpQAAiyiggAEEoKoggAEEKKsooKUAAIwooIAAhyiggACLLKCgpSUgoK4AAQQooyCgpSmAAIWsoKUgpQABBaihIKolAACIqSCggACWrKClIKClKKCgoKUgoKmgoKmgoKClJQABxaigpSClIKClJKClLiClKyigpSClIKClJKClAAEFIKClIKUroKClIKUAAIQgoKUgpSCgpQAAhCCgpSClIKClK6CgpSCgqYAAhCCgpSClKqCgpSCgpSClIKUqqKCgpSmgoKU", "471-473:1", "", "388=Join/1/1/4")]
[assembly: GoPositionMap("github.com/gorilla/mux@v1.8.1/test_helpers.go", "test_helpers.cs", "AAsigg==")]
// </GoSourcePositionMaps>

namespace go.github.com.gorilla;

using static go.github.com.gorilla.mux_package;
using http = go.net.http_package;
using url = go.net.url_package;
using ꓸꓸꓸMiddlewareFunc = variadic<mux_package.MiddlewareFunc>;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("mux", ImportPath = "github.com/gorilla/mux")]
public static partial class mux_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface matcher {}
    internal partial interface middleware {}
    internal partial struct contextKey {}
    internal partial struct headerMatcher {}
    internal partial struct headerRegexMatcher {}
    internal partial struct methodMatcher {}
    internal partial struct regexpType {}
    internal partial struct routeConf {}
    internal partial struct routeRegexp {}
    internal partial struct routeRegexpGroup {}
    internal partial struct routeRegexpOptions {}
    internal partial struct schemeMatcher {}
    [GoBoxViews] public partial struct Route {}
    public partial struct RouteMatch {}
    public partial struct Router {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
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
[GoMethodHost(typeof(mux_package.MatcherFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛMatcherFunc;
[GoMethodHost(typeof(mux_package.MiddlewareFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛMiddlewareFunc;
[GoMethodHost(typeof(mux_package.Route)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛRoute;
[GoMethodHost(typeof(mux_package.Router)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛRouter;
[GoMethodHost(typeof(mux_package.headerMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛheaderMatcher;
[GoMethodHost(typeof(mux_package.headerRegexMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛheaderRegexMatcher;
[GoMethodHost(typeof(mux_package.methodMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛmethodMatcher;
[GoMethodHost(typeof(mux_package.routeRegexp)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛrouteRegexp;
[GoMethodHost(typeof(mux_package.routeRegexpGroup)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛrouteRegexpGroup;
[GoMethodHost(typeof(mux_package.schemeMatcher)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class muxᴛschemeMatcher;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class muxᴛMatcherFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static bool Match(this MatcherFunc m, ж<http.Request> Ꮡr, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(m, Ꮡr, Ꮡmatch);
}
partial class muxᴛMiddlewareFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static http.Handler Middleware(this MiddlewareFunc mw, http.Handler handler) => mux_package.Middleware⁔(mw, handler);
}
partial class muxᴛRoute {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool SkipClean(this ref Route r) => mux_package.SkipClean⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Match(this ж<Route> Ꮡr, ж<http.Request> Ꮡreq, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(Ꮡr, Ꮡreq, Ꮡmatch);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GetError(this ref Route r) => mux_package.GetError⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> BuildOnly(this ж<Route> Ꮡr) => mux_package.BuildOnly⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Handler(this ж<Route> Ꮡr, http.Handler handler) => mux_package.Handler⁔(Ꮡr, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> HandlerFunc(this ж<Route> Ꮡr, Action<http.ResponseWriter, ж<http.Request>> f) => mux_package.HandlerFunc⁔(Ꮡr, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler GetHandler(this ref Route r) => mux_package.GetHandler⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Name(this ж<Route> Ꮡr, @string name) => mux_package.Name⁔(Ꮡr, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetName(this ref Route r) => mux_package.GetName⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Route> addMatcher(this ж<Route> Ꮡr, matcher m) => mux_package.addMatcher⁔(Ꮡr, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error addRegexpMatcher(this ж<Route> Ꮡr, @string tpl, regexpType typ) => mux_package.addRegexpMatcher⁔(Ꮡr, tpl, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Headers(this ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) => mux_package.Headers⁔(Ꮡr, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> HeadersRegexp(this ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) => mux_package.HeadersRegexp⁔(Ꮡr, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Host(this ж<Route> Ꮡr, @string tpl) => mux_package.Host⁔(Ꮡr, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> MatcherFunc(this ж<Route> Ꮡr, MatcherFunc f) => mux_package.MatcherFunc⁔(Ꮡr, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Methods(this ж<Route> Ꮡr, params ꓸꓸꓸstring methodsʗp) => mux_package.Methods⁔(Ꮡr, methodsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Path(this ж<Route> Ꮡr, @string tpl) => mux_package.Path⁔(Ꮡr, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> PathPrefix(this ж<Route> Ꮡr, @string tpl) => mux_package.PathPrefix⁔(Ꮡr, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Queries(this ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) => mux_package.Queries⁔(Ꮡr, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Schemes(this ж<Route> Ꮡr, params ꓸꓸꓸstring schemesʗp) => mux_package.Schemes⁔(Ꮡr, schemesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> BuildVarsFunc(this ж<Route> Ꮡr, BuildVarsFunc f) => mux_package.BuildVarsFunc⁔(Ꮡr, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Router> Subrouter(this ж<Route> Ꮡr) => mux_package.Subrouter⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<url.URL>, error) URL(this ref Route r, params ꓸꓸꓸstring pairsʗp) => mux_package.URL⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<url.URL>, error) URLHost(this ref Route r, params ꓸꓸꓸstring pairsʗp) => mux_package.URLHost⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<url.URL>, error) URLPath(this ref Route r, params ꓸꓸꓸstring pairsʗp) => mux_package.URLPath⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetPathTemplate(this ref Route r) => mux_package.GetPathTemplate⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetPathRegexp(this ref Route r) => mux_package.GetPathRegexp⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetQueriesRegexp(this ref Route r) => mux_package.GetQueriesRegexp⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetQueriesTemplates(this ref Route r) => mux_package.GetQueriesTemplates⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetMethods(this ref Route r) => mux_package.GetMethods⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetHostTemplate(this ref Route r) => mux_package.GetHostTemplate⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetVarNames(this ref Route r) => mux_package.GetVarNames⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (map<@string, @string>, error) prepareVars(this ref Route r, params ꓸꓸꓸstring pairsʗp) => mux_package.prepareVars⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static map<@string, @string> buildVars(this ref Route r, map<@string, @string> m) => mux_package.buildVars⁔(ref r, m);
}
partial class muxᴛRouter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Use(this ref Router r, params ꓸꓸꓸMiddlewareFunc mwfʗp) => mux_package.Use⁔(ref r, mwfʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void useInterface(this ref Router r, middleware mw) => mux_package.useInterface⁔(ref r, mw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Match(this ref Router r, ж<http.Request> Ꮡreq, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(ref r, Ꮡreq, Ꮡmatch);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void ServeHTTP(this ref Router r, http.ResponseWriter w, ж<http.Request> Ꮡreq) => mux_package.ServeHTTP⁔(ref r, w, Ꮡreq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Get(this ref Router r, @string name) => mux_package.Get⁔(ref r, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> GetRoute(this ref Router r, @string name) => mux_package.GetRoute⁔(ref r, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Router> StrictSlash(this ж<Router> Ꮡr, bool value) => mux_package.StrictSlash⁔(Ꮡr, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Router> SkipClean(this ж<Router> Ꮡr, bool value) => mux_package.SkipClean⁔(Ꮡr, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Router> UseEncodedPath(this ж<Router> Ꮡr) => mux_package.UseEncodedPath⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> NewRoute(this ref Router r) => mux_package.NewRoute⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Name(this ref Router r, @string name) => mux_package.Name⁔(ref r, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Handle(this ref Router r, @string path, http.Handler handler) => mux_package.Handle⁔(ref r, path, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> HandleFunc(this ref Router r, @string path, Action<http.ResponseWriter, ж<http.Request>> f) => mux_package.HandleFunc⁔(ref r, path, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Headers(this ref Router r, params ꓸꓸꓸstring pairsʗp) => mux_package.Headers⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Host(this ref Router r, @string tpl) => mux_package.Host⁔(ref r, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> MatcherFunc(this ref Router r, MatcherFunc f) => mux_package.MatcherFunc⁔(ref r, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Methods(this ref Router r, params ꓸꓸꓸstring methodsʗp) => mux_package.Methods⁔(ref r, methodsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Path(this ref Router r, @string tpl) => mux_package.Path⁔(ref r, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> PathPrefix(this ref Router r, @string tpl) => mux_package.PathPrefix⁔(ref r, tpl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Queries(this ref Router r, params ꓸꓸꓸstring pairsʗp) => mux_package.Queries⁔(ref r, pairsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> Schemes(this ref Router r, params ꓸꓸꓸstring schemesʗp) => mux_package.Schemes⁔(ref r, schemesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Route> BuildVarsFunc(this ref Router r, BuildVarsFunc f) => mux_package.BuildVarsFunc⁔(ref r, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Walk(this ж<Router> Ꮡr, WalkFunc walkFn) => mux_package.Walk⁔(Ꮡr, walkFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error walk(this ж<Router> Ꮡr, WalkFunc walkFn, slice<ж<Route>> ancestors) => mux_package.walk⁔(Ꮡr, walkFn, ancestors);
}
partial class muxᴛheaderMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Match(this headerMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(m, Ꮡr, Ꮡmatch);
}
partial class muxᴛheaderRegexMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Match(this headerRegexMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(m, Ꮡr, Ꮡmatch);
}
partial class muxᴛmethodMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Match(this methodMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(m, Ꮡr, Ꮡmatch);
}
partial class muxᴛrouteRegexp {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Match(this ref routeRegexp r, ж<http.Request> Ꮡreq, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(ref r, Ꮡreq, Ꮡmatch);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) url(this ref routeRegexp r, map<@string, @string> values) => mux_package.url⁔(ref r, values);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string getURLQuery(this ref routeRegexp r, ж<http.Request> Ꮡreq) => mux_package.getURLQuery⁔(ref r, Ꮡreq);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool matchQueryString(this ref routeRegexp r, ж<http.Request> Ꮡreq) => mux_package.matchQueryString⁔(ref r, Ꮡreq);
}
partial class muxᴛrouteRegexpGroup {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setMatch(this routeRegexpGroup v, ж<http.Request> Ꮡreq, ж<RouteMatch> Ꮡm, ж<Route> Ꮡr) => mux_package.setMatch⁔(v, Ꮡreq, Ꮡm, Ꮡr);
}
partial class muxᴛschemeMatcher {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Match(this schemeMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> Ꮡmatch) => mux_package.Match⁔(m, Ꮡr, Ꮡmatch);
}
// </MethodForwarders>
