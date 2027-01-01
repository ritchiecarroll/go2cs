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
using static go.github.com.go_chi.chi.v5.chi_package;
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
[assembly: GoImplement<ChainHandler, go.net.http_package.Handler>(Pointer = true)]
[assembly: GoImplement<Mux, Router>(Pointer = true)]
[assembly: GoImplement<Mux, Routes>(Pointer = true)]
[assembly: GoImplement<Mux, go.net.http_package.Handler>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.HandlerFunc, go.net.http_package.Handler>]
[assembly: GoImplement<nodes, sort_package.Interface>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ChainHandler))]
[assembly: GoFieldAccess(typeof(Context))]
[assembly: GoFieldAccess(typeof(Mux))]
[assembly: GoFieldAccess(typeof(endpoint))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(sync_package.Pool))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/chain.go", "chain.cs", "/KKqgqqCAAgWgqqEgqiCgqY=")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/chi.go", "chi.cs", "AAd8gg==")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/context.go", "context.cs", "AAsWoqiCgpSqgoKogqoADlqCgoKCgoKUgoKCgoIAAhKClpSClIKUgpSqoIKAgICAgIKCgICUkICAkgACIqKClIKCgoKUrIKClAAGEoKCAAYUgg==", "125-129:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/mux.go", "mux.cs", "AAwWAAxSgoKGrLSCgqiCgoKugoKClpaCAAISooKUqoKCkoKmqoKqgpKClKqCqoKqgqqCqoKqgqqCqoKqgqqCqoKqpIKCgoK4gpKCzqSCgoKCuIKSgsy2gqiCgoKUlMqsgoKClKqCgpSCgoIAAhSigqqCqJqCpoKUgqaClpaCgqamgoKCpoKCgpSUgryCqIIAAhKCAAIQooKCpoKUgoKCpoKCgqaCpqqCgpSqooKUqqKCqIKogoKClKiqpJaCgoKUlIK6gpSCgoKohIKClJSClIKUuKKCgoKUqIKCgoKUAAMQoqyikoKUgg==", "54-56:1;214-218:1;234-238:1;323-336:1;533-539:1")]
[assembly: GoPositionMap("github.com/go-chi/chi/v5@v5.5.0/tree.go", "tree.cs", "ACFUAAwaAAwegoKUgoKUgoKUgoKCABxsgoKCgpSmooKUhISCqqKCgoKCgqaCgqiCloKCgpSqiIKqgoaCqLiWgoKWgoKCqMqCggADEKKYlrYABBKCgoKUgqaElIKUlIKUlIqUypaIgoKWlMrKgoKmooKCgoKCpqaCgoKCgpSmpoSCppSClIKCgoKCgoKCgqaCgoK4pIKCloKCqIKWgoKmqqKClIKCgqaClIKCppSCgpS4gqiklIKClJSCpoKClISmgoKUgoKCgoKmgoKUgry6goKogqa4goK2gqiCgoKCgqaCgpSCvLqCgqiCgsymgoKClJSSgoKCgoKUpoKUpsiCpqKCgoKmgoKmgpSUgoLItra2goKmlKaClISCgqiUgoKUgoKClKaCmIKCuIKClIK6gqaCpqasgoKmgoKCpoKUgpSmhIKogoKCuKqCgpSCqIKmlISWgoKCgoKCgoKCuIKmgpSCpoKCpoKClIK4qIKUpoKCgoKCgpSCgqaCuqKCgqbMgICigoKYgoCAgICQgoKCgJSQgIC2goKCkoKCgoKClKaClAAKHoKmooKUgoKCuIKUpoKEpoKUgoKmgtw=", "636-688:1;842-847:1")]
// </GoSourcePositionMaps>

namespace go.github.com.go_chi.chi.v5;

using static go.github.com.go_chi.chi.v5.chi_package;
using http = go.net.http_package;
using ꓸꓸꓸmethodTyp = variadic<chi_package.methodTyp>;

[GoPackage("chi", ImportPath = "github.com/go-chi/chi/v5")]
public static partial class chi_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct endpoint {}
    internal partial struct endpoints {}
    [GoValueClone("children")] internal partial struct node {}
    internal partial struct nodeTyp {}
    internal partial struct nodes {}
    public partial interface Router {}
    public partial interface Routes {}
    public partial struct ChainHandler {}
    public partial struct Context {}
    public partial struct Middlewares {}
    public partial struct Mux {}
    public partial struct Route {}
    public partial struct RouteParams {}
    public partial struct contextKey {}
    public partial struct methodTyp {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(chi_package.ChainHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛChainHandler;
[GoMethodHost(typeof(chi_package.Context)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛContext;
[GoMethodHost(typeof(chi_package.Middlewares)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛMiddlewares;
[GoMethodHost(typeof(chi_package.Mux)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛMux;
[GoMethodHost(typeof(chi_package.RouteParams)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛRouteParams;
[GoMethodHost(typeof(chi_package.contextKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛcontextKey;
[GoMethodHost(typeof(chi_package.endpoints)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛendpoints;
[GoMethodHost(typeof(chi_package.node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛnode;
[GoMethodHost(typeof(chi_package.nodes)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class chiᴛnodes;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class chiᴛChainHandler {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void ServeHTTP(this ref ChainHandler c, http.ResponseWriter w, ж<http.Request> Ꮡr) => chi_package.ServeHTTP⁔(ref c, w, Ꮡr);
}
partial class chiᴛContext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ref Context x) => chi_package.Reset⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Context> Clone(this ref Context x) => chi_package.Clone⁔(ref x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string URLParam(this ж<Context> Ꮡx, @string key) => chi_package.URLParam⁔(Ꮡx, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string RoutePattern(this ж<Context> Ꮡx) => chi_package.RoutePattern⁔(Ꮡx);
}
partial class chiᴛMiddlewares {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler Handler(this Middlewares mws, http.Handler h) => chi_package.Handler⁔(mws, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.Handler HandlerFunc(this Middlewares mws, http.HandlerFunc h) => chi_package.HandlerFunc⁔(mws, h);
}
partial class chiᴛMux {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void ServeHTTP(this ж<Mux> Ꮡmx, http.ResponseWriter w, ж<http.Request> Ꮡr) => chi_package.ServeHTTP⁔(Ꮡmx, w, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Use(this ref Mux mx, params variadic<Func<http.Handler, http.Handler>> middlewaresʗp) => chi_package.Use⁔(ref mx, middlewaresʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Handle(this ж<Mux> Ꮡmx, @string pattern, http.Handler handler) => chi_package.Handle⁔(Ꮡmx, pattern, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void HandleFunc(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.HandleFunc⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method(this ж<Mux> Ꮡmx, @string method, @string pattern, http.Handler handler) => chi_package.Method⁔(Ꮡmx, method, pattern, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void MethodFunc(this ж<Mux> Ꮡmx, @string method, @string pattern, http.HandlerFunc handlerFn) => chi_package.MethodFunc⁔(Ꮡmx, method, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Connect(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Connect⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Delete(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Delete⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Get(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Get⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Head(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Head⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Options(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Options⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Patch(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Patch⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Post(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Post⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Put(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Put⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Query(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Query⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Trace(this ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) => chi_package.Trace⁔(Ꮡmx, pattern, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NotFound(this ж<Mux> Ꮡmx, http.HandlerFunc handlerFn) => chi_package.NotFound⁔(Ꮡmx, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void MethodNotAllowed(this ж<Mux> Ꮡmx, http.HandlerFunc handlerFn) => chi_package.MethodNotAllowed⁔(Ꮡmx, handlerFn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Router With(this ж<Mux> Ꮡmx, params variadic<Func<http.Handler, http.Handler>> middlewaresʗp) => chi_package.With⁔(Ꮡmx, middlewaresʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static Router Group(this ж<Mux> Ꮡmx, Action<Router> fn) => chi_package.Group⁔(Ꮡmx, fn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static Router Route(this ж<Mux> Ꮡmx, @string pattern, Action<Router> fn) => chi_package.Route⁔(Ꮡmx, pattern, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Mount(this ж<Mux> Ꮡmx, @string pattern, http.Handler handler) => chi_package.Mount⁔(Ꮡmx, pattern, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Route> Routes(this ref Mux mx) => chi_package.Routes⁔(ref mx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Middlewares Middlewares(this ref Mux mx) => chi_package.Middlewares⁔(ref mx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Match(this ref Mux mx, ж<Context> Ꮡrctx, @string method, @string path) => chi_package.Match⁔(ref mx, Ꮡrctx, method, path);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Find(this ref Mux mx, ж<Context> Ꮡrctx, @string method, @string path) => chi_package.Find⁔(ref mx, Ꮡrctx, method, path);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.HandlerFunc NotFoundHandler(this ref Mux mx) => chi_package.NotFoundHandler⁔(ref mx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static http.HandlerFunc MethodNotAllowedHandler(this ref Mux mx, params ꓸꓸꓸmethodTyp methodsAllowedʗp) => chi_package.MethodNotAllowedHandler⁔(ref mx, methodsAllowedʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> handle(this ж<Mux> Ꮡmx, methodTyp method, @string pattern, http.Handler handler) => chi_package.handle⁔(Ꮡmx, method, pattern, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void routeHTTP(this ref Mux mx, http.ResponseWriter w, ж<http.Request> Ꮡr) => chi_package.routeHTTP⁔(ref mx, w, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string nextRoutePath(this ref Mux mx, ж<Context> Ꮡrctx) => chi_package.nextRoutePath⁔(ref mx, Ꮡrctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void updateSubRoutes(this ref Mux mx, Action<ж<Mux>> fn) => chi_package.updateSubRoutes⁔(ref mx, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void updateRouteHandler(this ж<Mux> Ꮡmx) => chi_package.updateRouteHandler⁔(Ꮡmx);
}
partial class chiᴛRouteParams {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add(this ref RouteParams s, @string key, @string value) => chi_package.Add⁔(ref s, key, value);
}
partial class chiᴛcontextKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref contextKey k) => chi_package.String⁔(ref k);
}
partial class chiᴛendpoints {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<endpoint> Value(this endpoints s, methodTyp method) => chi_package.Value⁔(s, method);
}
partial class chiᴛnode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> InsertRoute(this ж<node> Ꮡn, methodTyp method, @string pattern, http.Handler handler) => chi_package.InsertRoute⁔(Ꮡn, method, pattern, handler);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> addChild(this ref node n, ж<node> Ꮡchild, @string prefix) => chi_package.addChild⁔(ref n, Ꮡchild, prefix);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void replaceChild(this ref node n, byte label, byte tail, ж<node> Ꮡchild) => chi_package.replaceChild⁔(ref n, label, tail, Ꮡchild);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> getEdge(this ref node n, nodeTyp ntyp, byte label, byte tail, @string prefix) => chi_package.getEdge⁔(ref n, ntyp, label, tail, prefix);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setEndpoint(this ref node n, methodTyp method, http.Handler handler, @string pattern) => chi_package.setEndpoint⁔(ref n, method, handler, pattern);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<node>, endpoints, http.Handler) FindRoute(this ж<node> Ꮡn, ж<Context> Ꮡrctx, methodTyp method, @string path) => chi_package.FindRoute⁔(Ꮡn, Ꮡrctx, method, path);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> findRoute(this ж<node> Ꮡn, ж<Context> Ꮡrctx, methodTyp method, @string path) => chi_package.findRoute⁔(Ꮡn, Ꮡrctx, method, path);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> findEdge(this ref node n, nodeTyp ntyp, byte label) => chi_package.findEdge⁔(ref n, ntyp, label);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isLeaf(this ref node n) => chi_package.isLeaf⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool findPattern(this ж<node> Ꮡn, @string pattern) => chi_package.findPattern⁔(Ꮡn, pattern);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Route> routes(this ref node n) => chi_package.routes⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool walk(this ref node n, Func<endpoints, Routes, bool> fn) => chi_package.walk⁔(ref n, fn);
}
partial class chiᴛnodes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Sort(this nodes ns) => chi_package.Sort⁔(ns);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this nodes ns) => chi_package.Len⁔(ns);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this nodes ns, nint i, nint j) => chi_package.Swap⁔(ns, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this nodes ns, nint i, nint j) => chi_package.Less⁔(ns, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void tailSort(this nodes ns) => chi_package.tailSort⁔(ns);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<node> findEdge(this nodes ns, byte label) => chi_package.findEdge⁔(ns, label);
}
// </MethodForwarders>
