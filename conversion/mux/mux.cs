// Copyright 2012 The Gorilla Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using context = context_package;
using errors = errors_package;
using fmt = fmt_package;
using http = net.http_package;
using path = path_package;
using regexp = regexp_package;
using net;
using ꓸꓸꓸstring = variadic<@string>;

partial class mux_package {

public static error ErrMethodMismatch = errors.New("method is not allowed");
public static error ErrNotFound = errors.New("no matching route was found");

public static ж<Router> NewRouter() {
    return Ꮡ(new Router(namedRoutes: new map<@string, ж<Route>>()));
}

partial struct Router {
    public http.Handler NotFoundHandler;
    public http.Handler MethodNotAllowedHandler;
    internal slice<ж<Route>> routes;
    internal map<@string, ж<Route>> namedRoutes;
    public bool KeepContext;
    internal slice<middleware> middlewares;
    /*embed*/ internal routeConf routeConf;
}

partial struct routeConf {
    internal bool useEncodedPath;
    internal bool strictSlash;
    internal bool skipClean;
    internal routeRegexpGroup regexp;
    internal slice<matcher> matchers;
    internal @string buildScheme;
    internal BuildVarsFunc buildVarsFunc;
}

internal static routeConf copyRouteConf(routeConf r) {
    var c = r;

    if (r.regexp.path != nil) {
        c.regexp.path = copyRouteRegexp(ref (r.regexp.path).DerefOrNull());
    }

    if (r.regexp.host != nil) {
        c.regexp.host = copyRouteRegexp(ref (r.regexp.host).DerefOrNull());
    }

    c.regexp.queries = new slice<ж<routeRegexp>>(0, len(r.regexp.queries));
    foreach (var (_, q) in range(r.regexp.queries)) {
        c.regexp.queries = append(c.regexp.queries, copyRouteRegexp(ref (q).DerefOrNull()));
    }

    c.matchers = new slice<matcher>(len(r.matchers));
    copy(c.matchers, r.matchers);

    return c;
}

internal static ж<routeRegexp> copyRouteRegexp(ref routeRegexp r) {
    ref var c = ref heap<routeRegexp>(r, out var Ꮡc);
    return Ꮡc;
}

internal static bool Match⁔(/*this*/ ref Router r, ж<http.Request> req, ж<RouteMatch> Ꮡmatch) {
    ref var match = ref Ꮡmatch.DerefOrNull();

    foreach (var (_, route) in range(r.routes)) {
        if (route.Match(req, Ꮡmatch)) {
            if (match.MatchErr == nil) {
                for (nint i = len(r.middlewares) - 1; i >= 0; i--) {
                    match.Handler = r.middlewares[i].Middleware(match.Handler);
                }
            }
            return true;
        }
    }

    if (AreEqual(match.MatchErr, ErrMethodMismatch)) {
        if (r.MethodNotAllowedHandler != nil) {
            match.Handler = r.MethodNotAllowedHandler;
            return true;
        }

        return false;
    }

    if (r.NotFoundHandler != nil) {
        match.Handler = r.NotFoundHandler;
        match.MatchErr = ErrNotFound;
        return true;
    }

    match.MatchErr = ErrNotFound;
    return false;
}

internal static partial void ServeHTTP⁔(/*this*/ ref Router r, http.ResponseWriter w, ж<http.Request> Ꮡreq) {
    ref var req = ref Ꮡreq.DerefOrNull();

    if (!r.skipClean) {
        @string path = req.URL.Path;
        if (r.useEncodedPath) {
            path = req.URL.EscapedPath();
        }
        @string p = cleanPath(path); if (p != path) {
            var url = req.URL.Value;
            url.Path = p;
            p = url.String();

            w.Header().Set("Location", p);
            w.WriteHeader(http.StatusMovedPermanently);
            return;
        }
    }
    ref var match = ref heap(new RouteMatch(), out var Ꮡmatch);
    http.Handler handler = default;
    if (r.Match(Ꮡreq, Ꮡmatch)) {
        handler = match.Handler;
        Ꮡreq = requestWithVars(Ꮡreq, match.Vars); req = ref Ꮡreq.DerefOrNull();
        Ꮡreq = requestWithRoute(Ꮡreq, match.Route); req = ref Ꮡreq.DerefOrNull();
    }

    if (handler == nil && AreEqual(match.MatchErr, ErrMethodMismatch)) {
        handler = methodNotAllowedHandler();
    }

    if (handler == nil) {
        handler = http.NotFoundHandler();
    }

    handler.ServeHTTP(w, Ꮡreq);
}

internal static ж<Route> Get⁔(/*this*/ ref Router r, @string name) {
    return r.namedRoutes[name];
}

internal static ж<Route> GetRoute⁔(/*this*/ ref Router r, @string name) {
    return r.namedRoutes[name];
}

internal static ж<Router> StrictSlash⁔(/*this*/ ж<Router> Ꮡr, bool value) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.strictSlash = value;
    return Ꮡr;
}

internal static ж<Router> SkipClean⁔(/*this*/ ж<Router> Ꮡr, bool value) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.skipClean = value;
    return Ꮡr;
}

internal static ж<Router> UseEncodedPath⁔(/*this*/ ж<Router> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.useEncodedPath = true;
    return Ꮡr;
}

internal static ж<Route> NewRoute⁔(/*this*/ ref Router r) {
    var route = Ꮡ(new Route(routeConf: copyRouteConf(r.routeConf), namedRoutes: r.namedRoutes));
    r.routes = append(r.routes, route);
    return route;
}

internal static ж<Route> Name⁔(/*this*/ ref Router r, @string name) {
    return r.NewRoute().Name(name);
}

internal static ж<Route> Handle⁔(/*this*/ ref Router r, @string path, http.Handler handler) {
    return r.NewRoute().Path(path).Handler(handler);
}

internal static ж<Route> HandleFunc⁔(/*this*/ ref Router r, @string path, Action<http.ResponseWriter, ж<http.Request>> f) {
    return r.NewRoute().Path(path).HandlerFunc(f);
}

internal static ж<Route> Headers⁔(/*this*/ ref Router r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;

    return r.NewRoute().Headers(pairs.ꓸꓸꓸ);
}

internal static ж<Route> Host⁔(/*this*/ ref Router r, @string tpl) {
    return r.NewRoute().Host(tpl);
}

internal static ж<Route> MatcherFunc⁔(/*this*/ ref Router r, MatcherFunc f) {
    return r.NewRoute().MatcherFunc(f);
}

internal static ж<Route> Methods⁔(/*this*/ ref Router r, params ꓸꓸꓸstring methodsʗp) {
    var methods = methodsʗp;

    return r.NewRoute().Methods(methods.ꓸꓸꓸ);
}

internal static ж<Route> Path⁔(/*this*/ ref Router r, @string tpl) {
    return r.NewRoute().Path(tpl);
}

internal static ж<Route> PathPrefix⁔(/*this*/ ref Router r, @string tpl) {
    return r.NewRoute().PathPrefix(tpl);
}

internal static ж<Route> Queries⁔(/*this*/ ref Router r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;

    return r.NewRoute().Queries(pairs.ꓸꓸꓸ);
}

internal static ж<Route> Schemes⁔(/*this*/ ref Router r, params ꓸꓸꓸstring schemesʗp) {
    var schemes = schemesʗp;

    return r.NewRoute().Schemes(schemes.ꓸꓸꓸ);
}

internal static ж<Route> BuildVarsFunc⁔(/*this*/ ref Router r, BuildVarsFunc f) {
    return r.NewRoute().BuildVarsFunc(f);
}

internal static error Walk⁔(/*this*/ ж<Router> Ꮡr, WalkFunc walkFn) {
    return Ꮡr.walk(walkFn, []);
}

public static error SkipRouter = errors.New("skip this router");

public delegate error WalkFunc(ж<Route> route, ж<Router> router, slice<ж<Route>> ancestors);

internal static error walk⁔(/*this*/ ж<Router> Ꮡr, WalkFunc walkFn, slice<ж<Route>> ancestors) {
    ref var r = ref Ꮡr.DerefOrNull();

    foreach (var (_, t) in range(r.routes)) {
        var err = walkFn(t, Ꮡr, ancestors);
        if (AreEqual(err, SkipRouter)) {
            continue;
        }
        if (err != nil) {
            return err;
        }
        foreach (var (_, sr) in range(t.matchers)) {
            var (h, ok) = sr._<ж<Router>>(ᐧ); if (ok) {
                ancestors = append(ancestors, t);
                var errΔ1 = h.walk(walkFn, ancestors);
                if (errΔ1 != nil) {
                    return errΔ1;
                }
                ancestors = ancestors.slice(0, len(ancestors) - 1);
            }
        }
        {
            var (h, ok) = t.handler._<ж<Router>>(ᐧ); if (ok) {
                ancestors = append(ancestors, t);
                var errΔ2 = h.walk(walkFn, ancestors);
                if (errΔ2 != nil) {
                    return errΔ2;
                }
                ancestors = ancestors.slice(0, len(ancestors) - 1);
            }
        }
    }
    return default;
}

partial struct RouteMatch {
    public ж<Route> Route;
    public http.Handler Handler;
    public map<@string, @string> Vars;
    public error MatchErr;
}

partial struct contextKey /*num:nint*/;

internal static contextKey varsKey => /* iota */ 0;
internal static contextKey routeKey => 1;

public static partial map<@string, @string> Vars(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var rv = r.Context().Value(varsKey); if (rv != nil) {
        return rv._<map<@string, @string>>();
    }
    return default;
}

public static partial ж<Route> CurrentRoute(ж<http.Request> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var rv = r.Context().Value(routeKey); if (rv != nil) {
        return rv._<ж<Route>>();
    }
    return default;
}

internal static ж<http.Request> requestWithVars(ж<http.Request> Ꮡr, map<@string, @string> vars) {
    ref var r = ref Ꮡr.DerefOrNull();

    var ctx = context.WithValue(r.Context(), varsKey, vars);
    return r.WithContext(ctx);
}

internal static ж<http.Request> requestWithRoute(ж<http.Request> Ꮡr, ж<Route> route) {
    ref var r = ref Ꮡr.DerefOrNull();

    var ctx = context.WithValue(r.Context(), routeKey, route.OrTypedNil());
    return r.WithContext(ctx);
}

internal static @string cleanPath(@string p) {
    if (p == ""u8) {
        return "/";
    }
    if (p[0] != '/') {
        p = "/"u8 + p;
    }
    @string np = path.Clean(p);
    if (p[len(p) - 1] == '/' && np != "/"u8) {
        np += "/"u8;
    }

    return np;
}

internal static error uniqueVars(slice<@string> s1, slice<@string> s2) {
    foreach (var (_, v1) in range(s1)) {
        foreach (var (_, v2) in range(s2)) {
            if (v1 == v2) {
                return fmt.Errorf("mux: duplicated route variable %q"u8, v2);
            }
        }
    }
    return default;
}

internal static (nint, error) checkPairs(params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp.slice();

    nint length = len(pairs);
    if (length % 2 != 0) {
        return (length, fmt.Errorf(
            "mux: number of parameters must be multiple of 2, got %v"u8, pairs));
    }
    return (length, default);
}

internal static (map<@string, @string>, error) mapFromPairsToString(params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp.slice();

    var (length, err) = checkPairs(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    var m = new map<@string, @string>(length / 2);
    for (nint i = 0; i < length; i += 2) {
        m[pairs[i]] = pairs[i + 1];
    }
    return (m, default);
}

internal static (map<@string, ж<regexp.Regexp>>, error) mapFromPairsToRegex(params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp.slice();

    var (length, err) = checkPairs(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    var m = new map<@string, ж<regexp.Regexp>>(length / 2);
    for (nint i = 0; i < length; i += 2) {
        var (regex, errΔ1) = regexp.Compile(pairs[i + 1]);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        m[pairs[i]] = regex;
    }
    return (m, default);
}

internal static bool matchInArray(slice<@string> arr, @string value) {
    foreach (var (_, v) in range(arr)) {
        if (v == value) {
            return true;
        }
    }
    return false;
}

internal static bool matchMapWithString(map<@string, @string> toCheck, map<@string, slice<@string>> toMatch, bool canonicalKey) {
    foreach (var (kᴛ1, v) in toCheck) {
        var k = kᴛ1;

        if (canonicalKey) {
            k = http.CanonicalHeaderKey(k);
        }
        var values = toMatch[k]; if (values == nil) {
            return false;
        } else if (v != ""u8) {
            var valueExists = false;
            foreach (var (_, value) in range(values)) {
                if (v == value) {
                    valueExists = true;
                    break;
                }
            }
            if (!valueExists) {
                return false;
            }
        }
    }
    return true;
}

internal static bool matchMapWithRegex(map<@string, ж<regexp.Regexp>> toCheck, map<@string, slice<@string>> toMatch, bool canonicalKey) {
    foreach (var (kᴛ1, v) in toCheck) {
        var k = kᴛ1;

        if (canonicalKey) {
            k = http.CanonicalHeaderKey(k);
        }
        var values = toMatch[k]; if (values == nil) {
            return false;
        } else if (v != nil) {
            var valueExists = false;
            foreach (var (_, value) in range(values)) {
                if (v.MatchString(value)) {
                    valueExists = true;
                    break;
                }
            }
            if (!valueExists) {
                return false;
            }
        }
    }
    return true;
}

internal static partial void methodNotAllowed(http.ResponseWriter w, ж<http.Request> r) {
    w.WriteHeader(http.StatusMethodNotAllowed);
}

internal static http.Handler methodNotAllowedHandler() { return new http_HandlerFuncᴠHandler(new http.HandlerFunc(methodNotAllowed)); }

} // end mux_package
