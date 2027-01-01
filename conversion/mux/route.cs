// Copyright 2012 The Gorilla Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using errors = errors_package;
using fmt = fmt_package;
using http = net.http_package;
using url = net.url_package;
using regexp = regexp_package;
using strings = strings_package;
using net;
using ꓸꓸꓸstring = variadic<@string>;

partial class mux_package {

partial struct Route {
    internal http.Handler handler;
    internal bool buildOnly;
    internal @string name;
    internal error err;
    internal map<@string, ж<Route>> namedRoutes;
    /*embed*/ internal routeConf routeConf;
}

internal static bool SkipClean⁔(/*this*/ ref Route r) {
    return r.skipClean;
}

internal static bool Match⁔(/*this*/ ж<Route> Ꮡr, ж<http.Request> req, ж<RouteMatch> Ꮡmatch) {
    ref var r = ref Ꮡr.DerefOrNull();
    ref var match = ref Ꮡmatch.DerefOrNull();

    if (r.buildOnly || r.err != nil) {
        return false;
    }

    error matchErr = default;

    foreach (var (_, m) in range(r.matchers)) {
        var matched = m.Match(req, Ꮡmatch); if (!matched) {
            var (_, ok) = m._<methodMatcher>(ᐧ); if (ok) {
                matchErr = ErrMethodMismatch;
                continue;
            }

            if (AreEqual(match.MatchErr, ErrNotFound)) {
                match.MatchErr = default;
            }

            matchErr = default;
            return false;
        } else {
            if (AreEqual(match.MatchErr, ErrMethodMismatch)) {
                match.MatchErr = default;
            }
        }
    }

    if (matchErr != nil) {
        match.MatchErr = matchErr;
        return false;
    }

    if (AreEqual(match.MatchErr, ErrMethodMismatch) && r.handler != nil) {
        match.MatchErr = default;
        match.Handler = r.handler;
    }

    if (match.Route == nil) {
        match.Route = Ꮡr;
    }
    if (match.Handler == nil) {
        match.Handler = r.handler;
    }
    if (match.Vars == nil) {
        match.Vars = new map<@string, @string>();
    }

    r.regexp.setMatch(req, Ꮡmatch, Ꮡr);
    return true;
}

internal static error GetError⁔(/*this*/ ref Route r) {
    return r.err;
}

internal static ж<Route> BuildOnly⁔(/*this*/ ж<Route> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.buildOnly = true;
    return Ꮡr;
}

internal static ж<Route> Handler⁔(/*this*/ ж<Route> Ꮡr, http.Handler handler) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.err == nil) {
        r.handler = handler;
    }
    return Ꮡr;
}

internal static ж<Route> HandlerFunc⁔(/*this*/ ж<Route> Ꮡr, Action<http.ResponseWriter, ж<http.Request>> f) {
    return Ꮡr.Handler(new http_HandlerFuncᴠHandler((f is {} fnᴛ1 ? new http.HandlerFunc(fnᴛ1) : null)));
}

internal static http.Handler GetHandler⁔(/*this*/ ref Route r) {
    return r.handler;
}

internal static ж<Route> Name⁔(/*this*/ ж<Route> Ꮡr, @string name) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.name != ""u8) {
        r.err = fmt.Errorf("mux: route already has name %q, can't set %q"u8,
            r.name, name);
    }
    if (r.err == nil) {
        r.name = name;
        r.namedRoutes[name] = Ꮡr;
    }
    return Ꮡr;
}

internal static @string GetName⁔(/*this*/ ref Route r) {
    return r.name;
}

partial interface matcher {
    bool Match(ж<http.Request> _Δp0, ж<RouteMatch> _Δp1);
}

internal static ж<Route> addMatcher⁔(/*this*/ ж<Route> Ꮡr, matcher m) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.err == nil) {
        r.matchers = append(r.matchers, m);
    }
    return Ꮡr;
}

internal static error addRegexpMatcher⁔(/*this*/ ж<Route> Ꮡr, @string tpl, regexpType typ) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.err != nil) {
        return r.err;
    }
    if (typ == regexpTypePath || typ == regexpTypePrefix) {
        if (len(tpl) > 0 && tpl[0] != '/') {
            return fmt.Errorf("mux: path must start with a slash, got %q"u8, tpl);
        }
        if (r.regexp.path != nil) {
            tpl = strings.TrimRight(r.regexp.path.template, "/") + tpl;
        }
    }
    var (rr, err) = newRouteRegexp(tpl, typ, new routeRegexpOptions(
        strictSlash: r.strictSlash,
        useEncodedPath: r.useEncodedPath
    ));
    if (err != nil) {
        return err;
    }
    foreach (var (_, q) in range(r.regexp.queries)) {
        err = uniqueVars(rr.varsN, q.varsN); if (err != nil) {
            return err;
        }
    }
    if (typ == regexpTypeHost) {
        if (r.regexp.path != nil) {
            err = uniqueVars(rr.varsN, r.regexp.path.varsN); if (err != nil) {
                return err;
            }
        }
        r.regexp.host = rr;
    } else {
        if (r.regexp.host != nil) {
            err = uniqueVars(rr.varsN, r.regexp.host.varsN); if (err != nil) {
                return err;
            }
        }
        if (typ == regexpTypeQuery) {
            r.regexp.queries = append(r.regexp.queries, rr);
        } else {
            r.regexp.path = rr;
        }
    }
    Ꮡr.addMatcher(new routeRegexpжmatcher(rr));
    return default;
}

partial struct headerMatcher /*map[@string, @string]*/;

internal static bool Match⁔(/*this*/ headerMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> match) {
    ref var r = ref Ꮡr.DerefOrNull();

    return matchMapWithString(m, r.Header, true);
}

internal static ж<Route> Headers⁔(/*this*/ ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.err == nil) {
        map<@string, @string> headers = default;
        (headers, r.err) = mapFromPairsToString(pairs.ꓸꓸꓸ);
        return Ꮡr.addMatcher((headerMatcher)headers);
    }
    return Ꮡr;
}

partial struct headerRegexMatcher /*map[@string, ж<regexp.Regexp>]*/;

internal static bool Match⁔(/*this*/ headerRegexMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> match) {
    ref var r = ref Ꮡr.DerefOrNull();

    return matchMapWithRegex(m, r.Header, true);
}

internal static ж<Route> HeadersRegexp⁔(/*this*/ ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.err == nil) {
        map<@string, ж<regexp.Regexp>> headers = default;
        (headers, r.err) = mapFromPairsToRegex(pairs.ꓸꓸꓸ);
        return Ꮡr.addMatcher((headerRegexMatcher)headers);
    }
    return Ꮡr;
}

internal static ж<Route> Host⁔(/*this*/ ж<Route> Ꮡr, @string tpl) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.err = Ꮡr.addRegexpMatcher(tpl, regexpTypeHost);
    return Ꮡr;
}

public delegate bool MatcherFunc(ж<http.Request> _Δp0, ж<RouteMatch> _Δp1);

internal static partial bool Match⁔(/*this*/ MatcherFunc m, ж<http.Request> r, ж<RouteMatch> match) {
    return m(r, match);
}

internal static ж<Route> MatcherFunc⁔(/*this*/ ж<Route> Ꮡr, MatcherFunc f) {
    return Ꮡr.addMatcher(new MatcherFuncᴠmatcher(f));
}

partial struct methodMatcher /*[]@string*/;

internal static bool Match⁔(/*this*/ methodMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> match) {
    ref var r = ref Ꮡr.DerefOrNull();

    return matchInArray(m, r.Method);
}

internal static ж<Route> Methods⁔(/*this*/ ж<Route> Ꮡr, params ꓸꓸꓸstring methodsʗp) {
    var methods = methodsʗp.slice();

    foreach (var (k, v) in range(methods)) {
        methods[k] = strings.ToUpper(v);
    }
    return Ꮡr.addMatcher((methodMatcher)methods);
}

internal static ж<Route> Path⁔(/*this*/ ж<Route> Ꮡr, @string tpl) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.err = Ꮡr.addRegexpMatcher(tpl, regexpTypePath);
    return Ꮡr;
}

internal static ж<Route> PathPrefix⁔(/*this*/ ж<Route> Ꮡr, @string tpl) {
    ref var r = ref Ꮡr.DerefOrNull();

    r.err = Ꮡr.addRegexpMatcher(tpl, regexpTypePrefix);
    return Ꮡr;
}

internal static ж<Route> Queries⁔(/*this*/ ж<Route> Ꮡr, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp.slice();
    ref var r = ref Ꮡr.DerefOrNull();

    nint length = len(pairs);
    if (length % 2 != 0) {
        r.err = fmt.Errorf(
            "mux: number of parameters must be multiple of 2, got %v"u8, pairs);
        return default;
    }
    for (nint i = 0; i < length; i += 2) {
        r.err = Ꮡr.addRegexpMatcher(pairs[i] + "=" + pairs[i + 1], regexpTypeQuery); if (r.err != nil) {
            return Ꮡr;
        }
    }

    return Ꮡr;
}

partial struct schemeMatcher /*[]@string*/;

internal static bool Match⁔(/*this*/ schemeMatcher m, ж<http.Request> Ꮡr, ж<RouteMatch> match) {
    ref var r = ref Ꮡr.DerefOrNull();

    @string scheme = r.URL.Scheme;
    if (scheme == ""u8) {
        if (r.TLS == nil) {
            scheme = "http";
        } else {
            scheme = "https";
        }
    }
    return matchInArray(m, scheme);
}

internal static ж<Route> Schemes⁔(/*this*/ ж<Route> Ꮡr, params ꓸꓸꓸstring schemesʗp) {
    var schemes = schemesʗp.slice();
    ref var r = ref Ꮡr.DerefOrNull();

    foreach (var (k, v) in range(schemes)) {
        schemes[k] = strings.ToLower(v);
    }
    if (len(schemes) > 0) {
        r.buildScheme = schemes[0];
    }
    return Ꮡr.addMatcher((schemeMatcher)schemes);
}

public delegate map<@string, @string> BuildVarsFunc(map<@string, @string> _);

internal static ж<Route> BuildVarsFunc⁔(/*this*/ ж<Route> Ꮡr, BuildVarsFunc f) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (r.buildVarsFunc != nil) {
        var old = r.buildVarsFunc;
        var oldʗ1 = old;
        r.buildVarsFunc = [GoFunc("(*Route).BuildVarsFunc.func1")] (map<@string, @string> m) => f(oldʗ1(m));
    } else {
        r.buildVarsFunc = f;
    }
    return Ꮡr;
}

internal static ж<Router> Subrouter⁔(/*this*/ ж<Route> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var router = Ꮡ(new Router(routeConf: copyRouteConf(r.routeConf), namedRoutes: r.namedRoutes));
    Ꮡr.addMatcher(new Routerжmatcher(router));
    return router;
}

internal static (ж<url.URL>, error) URL⁔(/*this*/ ref Route r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;
    var queriesᴷ = new stackAppend<@string>();

    if (r.err != nil) {
        return (default, r.err);
    }
    var (values, err) = r.prepareVars(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    ref var scheme = ref heap(new @string(), out var Ꮡscheme);
    ref var host = ref heap(new @string(), out var Ꮡhost);
    ref var path = ref heap(new @string(), out var Ꮡpath);
    var queries = new slice<@string>(0, len(r.regexp.queries));
    if (r.regexp.host != nil) {
        (host, err) = r.regexp.host.url(values); if (err != nil) {
            return (default, err);
        }
        scheme = "http";
        if (r.buildScheme != ""u8) {
            scheme = r.buildScheme;
        }
    }
    if (r.regexp.path != nil) {
        (path, err) = r.regexp.path.url(values); if (err != nil) {
            return (default, err);
        }
    }
    foreach (var (_, q) in range(r.regexp.queries)) {
        @string query = default;
        (query, err) = q.url(values); if (err != nil) {
            return (default, err);
        }
        queries = append(queriesᴷ, queries, query);
    }
    return (Ꮡ(new url.URL(
        Scheme: scheme,
        Host: host,
        Path: path,
        RawQuery: strings.Join(queries, "&")
    )), default);
}

internal static (ж<url.URL>, error) URLHost⁔(/*this*/ ref Route r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;

    if (r.err != nil) {
        return (default, r.err);
    }
    if (r.regexp.host == nil) {
        return (default, errors.New("mux: route doesn't have a host"));
    }
    var (values, err) = r.prepareVars(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    ref var host = ref heap<@string>(out var Ꮡhost);
    (host, err) = r.regexp.host.url(values);
    if (err != nil) {
        return (default, err);
    }
    var u = Ꮡ(new url.URL(
        Scheme: "http",
        Host: host
    ));
    if (r.buildScheme != ""u8) {
        u.Scheme = r.buildScheme;
    }
    return (u, default);
}

internal static (ж<url.URL>, error) URLPath⁔(/*this*/ ref Route r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;

    if (r.err != nil) {
        return (default, r.err);
    }
    if (r.regexp.path == nil) {
        return (default, errors.New("mux: route doesn't have a path"));
    }
    var (values, err) = r.prepareVars(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    ref var path = ref heap<@string>(out var Ꮡpath);
    (path, err) = r.regexp.path.url(values);
    if (err != nil) {
        return (default, err);
    }
    return (Ꮡ(new url.URL(
        Path: path
    )), default);
}

internal static (@string, error) GetPathTemplate⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return ("", r.err);
    }
    if (r.regexp.path == nil) {
        return ("", errors.New("mux: route doesn't have a path"));
    }
    return (r.regexp.path.template, default);
}

internal static (@string, error) GetPathRegexp⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return ("", r.err);
    }
    if (r.regexp.path == nil) {
        return ("", errors.New("mux: route does not have a path"));
    }
    return (r.regexp.path.regexp.String(), default);
}

internal static (slice<@string>, error) GetQueriesRegexp⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return (default, r.err);
    }
    if (r.regexp.queries == nil) {
        return (default, errors.New("mux: route doesn't have queries"));
    }
    var queries = new slice<@string>(0, len(r.regexp.queries));
    foreach (var (_, query) in range(r.regexp.queries)) {
        queries = append(queries, query.regexp.String());
    }
    return (queries, default);
}

internal static (slice<@string>, error) GetQueriesTemplates⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return (default, r.err);
    }
    if (r.regexp.queries == nil) {
        return (default, errors.New("mux: route doesn't have queries"));
    }
    var queries = new slice<@string>(0, len(r.regexp.queries));
    foreach (var (_, query) in range(r.regexp.queries)) {
        queries = append(queries, query.template);
    }
    return (queries, default);
}

internal static (slice<@string>, error) GetMethods⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return (default, r.err);
    }
    foreach (var (_, m) in range(r.matchers)) {
        var (methods, ok) = m._<methodMatcher>(ᐧ); if (ok) {
            return ((slice<@string>)methods, default);
        }
    }
    return (default, errors.New("mux: route doesn't have methods"));
}

internal static (@string, error) GetHostTemplate⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return ("", r.err);
    }
    if (r.regexp.host == nil) {
        return ("", errors.New("mux: route doesn't have a host"));
    }
    return (r.regexp.host.template, default);
}

internal static (slice<@string>, error) GetVarNames⁔(/*this*/ ref Route r) {
    if (r.err != nil) {
        return (default, r.err);
    }
    slice<@string> varNames = default;
    if (r.regexp.host != nil) {
        varNames = appendꓸꓸꓸ(varNames, r.regexp.host.varsN);
    }
    if (r.regexp.path != nil) {
        varNames = appendꓸꓸꓸ(varNames, r.regexp.path.varsN);
    }
    foreach (var (_, regx) in range(r.regexp.queries)) {
        varNames = appendꓸꓸꓸ(varNames, regx.varsN);
    }
    return (varNames, default);
}

internal static (map<@string, @string>, error) prepareVars⁔(/*this*/ ref Route r, params ꓸꓸꓸstring pairsʗp) {
    var pairs = pairsʗp;

    var (m, err) = mapFromPairsToString(pairs.ꓸꓸꓸ);
    if (err != nil) {
        return (default, err);
    }
    return (r.buildVars(m), default);
}

internal static partial map<@string, @string> buildVars⁔(/*this*/ ref Route r, map<@string, @string> m) {
    if (r.buildVarsFunc != nil) {
        m = r.buildVarsFunc(m);
    }
    return m;
}

} // end mux_package
