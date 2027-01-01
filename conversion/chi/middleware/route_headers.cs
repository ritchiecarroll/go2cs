namespace go.github.com.go_chi.chi.v5;

using http = go.net.http_package;
using strings = strings_package;
using go.net;

partial class middleware_package {

public static HeaderRouter RouteHeaders() {
    return new HeaderRouter(new map<@string, slice<HeaderRoute>>{});
}

partial struct HeaderRouter /*map[@string, slice<HeaderRoute>]*/;

internal static HeaderRouter Route⁔(/*this*/ HeaderRouter hr, @string header, @string match, Func<http.Handler, http.Handler> middlewareHandler) {
    header = strings.ToLower(header);
    var k = hr[header];
    if (k == nil) {
        hr[header] = [];
    }
    var evalᴛ1 = NewPattern(match);
    hr[header] = append(hr[header], new HeaderRoute(MatchOne: evalᴛ1, Middleware: middlewareHandler));
    return hr;
}

internal static HeaderRouter RouteAny⁔(/*this*/ HeaderRouter hr, @string header, slice<@string> match, Func<http.Handler, http.Handler> middlewareHandler) {
    header = strings.ToLower(header);
    var k = hr[header];
    if (k == nil) {
        hr[header] = [];
    }
    var patterns = slice<Pattern>([]);
    foreach (var (_, m) in range(match)) {
        patterns = append(patterns, NewPattern(m));
    }
    hr[header] = append(hr[header], new HeaderRoute(MatchAny: patterns, Middleware: middlewareHandler));
    return hr;
}

internal static HeaderRouter RouteDefault⁔(/*this*/ HeaderRouter hr, Func<http.Handler, http.Handler> handler) {
    hr["*"] = [new(Middleware: handler)];
    return hr;
}

internal static http.Handler Handler⁔(/*this*/ HeaderRouter hr, http.Handler next) {
    var hrʗ1 = hr;
    return new http_HandlerFuncᴠHandler(new http.HandlerFunc([GoFunc("HeaderRouter.Handler.func1")] (http.ResponseWriter w, ж<http.Request> r) => {
        if (len(hrʗ1) == 0) {
            next.ServeHTTP(w, r);
            return;
        }

        foreach (var (header, matchers) in hrʗ1) {
            @string headerValue = r.Header.Get(header);
            if (headerValue == ""u8) {
                continue;
            }
            headerValue = strings.ToLower(headerValue);
            foreach (var (_, matcherΔ1) in range(matchers)) {
                if (matcherΔ1.IsMatch(headerValue)) {
                    matcherΔ1.Middleware(next).ServeHTTP(w, r);
                    return;
                }
            }
        }

        var (matcher, ok) = hrʗ1["*", ꟷ];
        if (!ok || matcher[0].Middleware == nil) {
            next.ServeHTTP(w, r);
            return;
        }
        matcher[0].Middleware(next).ServeHTTP(w, r);
    }));
}

partial struct HeaderRoute {
    public Func<http.Handler, http.Handler> Middleware;
    public Pattern MatchOne;
    public slice<Pattern> MatchAny;
}

internal static bool IsMatch⁔(/*this*/ HeaderRoute r, @string value) {
    if (len(r.MatchAny) > 0) {
        foreach (var (_, m) in range(r.MatchAny)) {
            if (m.Match(value)) {
                return true;
            }
        }
    } else if (r.MatchOne.Match(value)) {
        return true;
    }
    return false;
}

partial struct Pattern {
    internal @string prefix;
    internal @string suffix;
    internal bool wildcard;
}

public static Pattern NewPattern(@string value) {
    var p = new Pattern();
    (p.prefix, p.suffix, p.wildcard) = strings.Cut(value, "*");
    return p;
}

internal static bool Match⁔(/*this*/ Pattern p, @string v) {
    if (!p.wildcard) {
        return p.prefix == v;
    }
    return len(v) >= len(p.prefix + p.suffix) && strings.HasPrefix(v, p.prefix) && strings.HasSuffix(v, p.suffix);
}

} // end middleware_package
