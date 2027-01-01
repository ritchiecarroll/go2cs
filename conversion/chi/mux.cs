namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using fmt = fmt_package;
using http = net.http_package;
using strings = strings_package;
using sync = sync_package;
using net;
using ꓸꓸꓸmethodTyp = variadic<chi_package.methodTyp>;

partial class chi_package {

internal static Router _ᴛ1ʗ = new MuxжRouter(Ꮡ(new Mux()));

partial struct Mux {
    internal http.Handler handler;
    internal ж<node> tree;
    internal http.HandlerFunc methodNotAllowedHandler;
    internal ж<Mux> parent;
    internal ж<sync.Pool> pool;
    internal http.HandlerFunc notFoundHandler;
    internal slice<Func<http.Handler, http.Handler>> middlewares;
    internal bool inline;
}

public static ж<Mux> NewMux() {
    var mux = Ꮡ(new Mux(tree: Ꮡ(new node()), pool: Ꮡ(new sync.Pool())));
    mux.pool.New = [GoFunc("NewMux.func1")] () => NewRouteContext().OrTypedNil();
    return mux;
}

internal static partial void ServeHTTP⁔(/*this*/ ж<Mux> Ꮡmx, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var mx = ref Ꮡmx.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    if (mx.handler == nil) {
        mx.NotFoundHandler().ServeHTTP(w, Ꮡr);
        return;
    }

    var (rctx, _) = r.Context().Value(RouteCtxKey.OrTypedNil())._<ж<Context>>(ᐧ);
    if (rctx != nil) {
        mx.handler.ServeHTTP(w, Ꮡr);
        return;
    }

    rctx = mx.pool.Get()._<ж<Context>>();
    rctx.Reset();
    rctx.Routes = new MuxжRoutes(Ꮡmx);
    rctx.parentCtx = r.Context();

    Ꮡr = r.WithContext(context.WithValue(r.Context(), RouteCtxKey.OrTypedNil(), rctx.OrTypedNil())); r = ref Ꮡr.DerefOrNull();

    mx.handler.ServeHTTP(w, Ꮡr);
    mx.pool.Put(rctx.OrTypedNil());
}

internal static void Use⁔(/*this*/ ref Mux mx, params variadic<Func<http.Handler, http.Handler>> middlewaresʗp) {
    var middlewares = middlewaresʗp.sslice();

    if (mx.handler != nil) {
        throw panic("chi: all middlewares must be defined before routes on a mux");
    }
    mx.middlewares = appendꓸꓸꓸ(mx.middlewares, middlewares);
}

internal static void Handle⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.Handler handler) {
    nint i = strings.IndexAny(pattern, " \t"); if (i >= 0) {
        @string method = pattern.slice(0, i);
        @string rest = strings.TrimLeft(pattern.slice(i + 1), " \t");
        Ꮡmx.Method(method, rest, handler);
        return;
    }

    Ꮡmx.handle(mALL, pattern, handler);
}

internal static void HandleFunc⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.Handle(pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Method⁔(/*this*/ ж<Mux> Ꮡmx, @string method, @string pattern, http.Handler handler) {
    var evalᴛ1 = strings.ToUpper(method);
    var (m, ok) = methodMap[evalᴛ1, ꟷ];
    if (!ok) {
        throw panic(fmt.Sprintf("chi: '%s' http method is not supported."u8, method));
    }
    Ꮡmx.handle(m, pattern, handler);
}

internal static void MethodFunc⁔(/*this*/ ж<Mux> Ꮡmx, @string method, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.Method(method, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Connect⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mCONNECT, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Delete⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mDELETE, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Get⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mGET, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Head⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mHEAD, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Options⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mOPTIONS, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Patch⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mPATCH, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Post⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mPOST, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Put⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mPUT, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Query⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mQUERY, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void Trace⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.HandlerFunc handlerFn) {
    Ꮡmx.handle(mTRACE, pattern, new http_HandlerFuncᴠHandler(handlerFn));
}

internal static void NotFound⁔(/*this*/ ж<Mux> Ꮡmx, http.HandlerFunc handlerFn) {
    ref var mx = ref Ꮡmx.DerefOrNull();

    var m = Ꮡmx;
    var hFn = handlerFn;
    if (mx.inline && mx.parent != nil) {
        m = mx.parent;
        var hFnʗ1 = hFn;
                hFn = Chain(Ꮡmx.Value.middlewares.ꓸꓸꓸ).HandlerFunc(hFnʗ1).ServeHTTP;
    }

    m.notFoundHandler = hFn;
    var hFnʗ2 = hFn;
    m.updateSubRoutes([GoFunc("(*Mux).NotFound.func1")] (ж<Mux> subMux) => {
        if (subMux.notFoundHandler == nil) {
            subMux.NotFound(hFnʗ2);
        }
    });
}

internal static void MethodNotAllowed⁔(/*this*/ ж<Mux> Ꮡmx, http.HandlerFunc handlerFn) {
    ref var mx = ref Ꮡmx.DerefOrNull();

    var m = Ꮡmx;
    var hFn = handlerFn;
    if (mx.inline && mx.parent != nil) {
        m = mx.parent;
        var hFnʗ1 = hFn;
                hFn = Chain(Ꮡmx.Value.middlewares.ꓸꓸꓸ).HandlerFunc(hFnʗ1).ServeHTTP;
    }

    m.methodNotAllowedHandler = hFn;
    var hFnʗ2 = hFn;
    m.updateSubRoutes([GoFunc("(*Mux).MethodNotAllowed.func1")] (ж<Mux> subMux) => {
        if (subMux.methodNotAllowedHandler == nil) {
            subMux.MethodNotAllowed(hFnʗ2);
        }
    });
}

internal static Router With⁔(/*this*/ ж<Mux> Ꮡmx, params variadic<Func<http.Handler, http.Handler>> middlewaresʗp) {
    var middlewares = middlewaresʗp.sslice();
    ref var mx = ref Ꮡmx.DerefOrNull();

    if (!mx.inline && mx.handler == nil) {
        Ꮡmx.updateRouteHandler();
    }

    Middlewares mws = default;
    if (mx.inline) {
        mws = new Middlewares(len(mx.middlewares));
        copy(mws, mx.middlewares);
    }
    mws = appendꓸꓸꓸ(mws, middlewares);

    var im = Ꮡ(new Mux(
        pool: mx.pool, inline: true, parent: Ꮡmx, tree: mx.tree, middlewares: mws,
        notFoundHandler: mx.notFoundHandler, methodNotAllowedHandler: mx.methodNotAllowedHandler
    ));

    return new MuxжRouter(im);
}

internal static partial Router Group⁔(/*this*/ ж<Mux> Ꮡmx, Action<Router> fn) {
    var im = Ꮡmx.With();
    if (fn != nil) {
        fn(im);
    }
    return im;
}

internal static partial Router Route⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, Action<Router> fn) {
    if (fn == nil) {
        throw panic(fmt.Sprintf("chi: attempting to Route() a nil subrouter on '%s'"u8, pattern));
    }
    var subRouter = NewRouter();
    fn(new MuxжRouter(subRouter));
    Ꮡmx.Mount(pattern, new MuxжHandler(subRouter));
    return new MuxжRouter(subRouter);
}

internal static void Mount⁔(/*this*/ ж<Mux> Ꮡmx, @string pattern, http.Handler handler) {
    ref var mx = ref Ꮡmx.DerefOrNull();

    if (handler == nil) {
        throw panic(fmt.Sprintf("chi: attempting to Mount() a nil handler on '%s'"u8, pattern));
    }

    if (mx.tree.findPattern(pattern + "*"u8) || mx.tree.findPattern(pattern + "/*"u8)) {
        throw panic(fmt.Sprintf("chi: attempting to Mount() a handler on an existing path, '%s'"u8, pattern));
    }

    var (subr, ok) = handler._<ж<Mux>>(ᐧ);

    if (ok && subr.tree == mx.tree) {
        throw panic(fmt.Sprintf("chi: attempting to Mount() a router onto itself on '%s'"u8, pattern));
    }

    if (ok && subr.notFoundHandler == nil && mx.notFoundHandler != nil) {
        subr.NotFound(mx.notFoundHandler);
    }
    if (ok && subr.methodNotAllowedHandler == nil && mx.methodNotAllowedHandler != nil) {
        subr.MethodNotAllowed(mx.methodNotAllowedHandler);
    }

    var mountHandler = new http.HandlerFunc([GoFunc("(*Mux).Mount.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        var rctx = RouteContext(r.Context());

        rctx.RoutePath = Ꮡmx.nextRoutePath(rctx);

        nint nΔ1 = len(rctx.URLParams.Keys) - 1;
        if (nΔ1 >= 0 && rctx.URLParams.Keys[nΔ1] == "*" && len(rctx.URLParams.Values) > nΔ1) {
            rctx.URLParams.Values[nΔ1] = "";
        }

        handler.ServeHTTP(w, r);
    });

    if (pattern == ""u8 || pattern[len(pattern) - 1] != '/') {
        Ꮡmx.handle((methodTyp)(mALL | mSTUB), pattern, new http_HandlerFuncᴠHandler(mountHandler));
        Ꮡmx.handle((methodTyp)(mALL | mSTUB), pattern + "/"u8, new http_HandlerFuncᴠHandler(mountHandler));
        pattern += "/"u8;
    }

    methodTyp method = mALL;
    var (subroutes, _) = handler._<Routes>(ᐧ);
    if (subroutes != nil) {
        method |= (methodTyp)(mSTUB);
    }
    var n = Ꮡmx.handle(method, pattern + "*"u8, new http_HandlerFuncᴠHandler(mountHandler));

    if (subroutes != nil) {
        n.subroutes = subroutes;
    }
}

internal static slice<Route> Routes⁔(/*this*/ ref Mux mx) {
    return mx.tree.routes();
}

internal static Middlewares Middlewares⁔(/*this*/ ref Mux mx) {
    return mx.middlewares;
}

internal static bool Match⁔(/*this*/ ref Mux mx, ж<Context> rctx, @string method, @string path) {
    return mx.Find(rctx, method, path) != ""u8;
}

internal static partial @string Find⁔(/*this*/ ref Mux mx, ж<Context> Ꮡrctx, @string method, @string path) {
    ref var rctx = ref Ꮡrctx.DerefOrNull();

    var (m, ok) = methodMap[method, ꟷ];
    if (!ok) {
        return "";
    }

    var (node, _, _) = mx.tree.FindRoute(Ꮡrctx, m, path);
    @string pattern = rctx.routePattern;

    if (node != nil) {
        if (node.subroutes == nil) {
            var e = node.endpoints[m];
            return e.pattern;
        }

        rctx.RoutePath = mx.nextRoutePath(Ꮡrctx);
        @string subPattern = node.subroutes.Find(Ꮡrctx, method, rctx.RoutePath);
        if (subPattern == ""u8) {
            return "";
        }

        pattern = strings.TrimSuffix(pattern, "/*");
        pattern += subPattern;
    }

    return pattern;
}

internal static http.HandlerFunc NotFoundHandler⁔(/*this*/ ref Mux mx) {
    if (mx.notFoundHandler != nil) {
        return mx.notFoundHandler;
    }
    return http.NotFound;
}

internal static http.HandlerFunc MethodNotAllowedHandler⁔(/*this*/ ref Mux mx, params ꓸꓸꓸmethodTyp methodsAllowedʗp) {
    var methodsAllowed = methodsAllowedʗp;

    if (mx.methodNotAllowedHandler != nil) {
        return mx.methodNotAllowedHandler;
    }
    return ((methodNotAllowedHandler(methodsAllowed.ꓸꓸꓸ)) is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null);
}

internal static ж<node> handle⁔(/*this*/ ж<Mux> Ꮡmx, methodTyp method, @string pattern, http.Handler handler) {
    ref var mx = ref Ꮡmx.DerefOrNull();

    if (len(pattern) == 0 || pattern[0] != '/') {
        throw panic(fmt.Sprintf("chi: routing pattern must begin with '/' in '%s'"u8, pattern));
    }

    if (!mx.inline && mx.handler == nil) {
        Ꮡmx.updateRouteHandler();
    }

    http.Handler h = default;
    if (mx.inline) {
        mx.handler = new http_HandlerFuncᴠHandler(new http.HandlerFunc(Ꮡmx.routeHTTP));
        h = Chain(mx.middlewares.ꓸꓸꓸ).Handler(handler);
    } else {
        h = handler;
    }

    return mx.tree.InsertRoute(method, pattern, h);
}

internal static void routeHTTP⁔(/*this*/ ref Mux mx, http.ResponseWriter w, ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var rctx = r.Context().Value(RouteCtxKey.OrTypedNil())._<ж<Context>>();

    @string routePath = rctx.RoutePath;
    if (routePath == ""u8) {
        if (r.URL.RawPath != ""u8) {
            routePath = r.URL.RawPath;
        } else {
            routePath = r.URL.Path;
        }
        if (routePath == ""u8) {
            routePath = "/";
        }
    }

    if (rctx.RouteMethod == ""u8) {
        rctx.RouteMethod = r.Method;
    }
    var (method, ok) = methodMap[rctx.RouteMethod, ꟷ];
    if (!ok) {
        mx.MethodNotAllowedHandler().ServeHTTP(w, Ꮡr);
        return;
    }

    var (_, _, h) = mx.tree.FindRoute(rctx, method, routePath); if (h != nil) {
        foreach (var (i, key) in range(rctx.URLParams.Keys)) {
            @string value = rctx.URLParams.Values[i];
            r.SetPathValue(key, value);
        }
        r.Pattern = rctx.RoutePattern();

        h.ServeHTTP(w, Ꮡr);
        return;
    }
    if (rctx.methodNotAllowed) {
        mx.MethodNotAllowedHandler(rctx.methodsAllowed.ꓸꓸꓸ).ServeHTTP(w, Ꮡr);
    } else {
        mx.NotFoundHandler().ServeHTTP(w, Ꮡr);
    }
}

internal static @string nextRoutePath⁔(/*this*/ ref Mux mx, ж<Context> Ꮡrctx) {
    ref var rctx = ref Ꮡrctx.DerefOrNull();

    @string routePath = "/";
    nint nx = len(rctx.routeParams.Keys) - 1;
    if (nx >= 0 && rctx.routeParams.Keys[nx] == "*" && len(rctx.routeParams.Values) > nx) {
        routePath = "/" + rctx.routeParams.Values[nx];
    }
    return routePath;
}

internal static void updateSubRoutes⁔(/*this*/ ref Mux mx, Action<ж<Mux>> fn) {
    foreach (var (_, r) in range(mx.tree.routes())) {
        var (subMux, ok) = r.SubRoutes._<ж<Mux>>(ᐧ);
        if (!ok) {
            continue;
        }
        fn(subMux);
    }
}

internal static void updateRouteHandler⁔(/*this*/ ж<Mux> Ꮡmx) {
    ref var mx = ref Ꮡmx.DerefOrNull();

    mx.handler = chain(mx.middlewares, new http_HandlerFuncᴠHandler(new http.HandlerFunc(Ꮡmx.routeHTTP)));
}

internal static Action<http.ResponseWriter, ж<http.Request>> methodNotAllowedHandler(params ꓸꓸꓸmethodTyp methodsAllowedʗp) {
    var methodsAllowed = methodsAllowedʗp.slice();

    var methodsAllowedʗ1 = methodsAllowed;
    return [GoFunc("methodNotAllowedHandler.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        foreach (var (_, m) in range(methodsAllowedʗ1)) {
            w.Header().Add("Allow", reverseMethodMap[m]);
        }
        w.WriteHeader(405);
        w.Write(default);
    };
}

} // end chi_package
