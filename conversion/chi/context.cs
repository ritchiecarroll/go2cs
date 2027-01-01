namespace go.github.com.go_chi.chi.v5;

using context = context_package;
using http = net.http_package;
using slices = slices_package;
using strings = strings_package;
using iter = iter_package;
using net;

partial class chi_package {

public static @string URLParam(ж<http.Request> Ꮡr, @string key) {
    ref var r = ref Ꮡr.DerefOrNull();

    return URLParamFromCtx(r.Context(), key);
}

public static @string URLParamFromCtx(context.Context ctx, @string key) {
    var rctx = RouteContext(ctx); if (rctx != nil) {
        return rctx.URLParam(key);
    }
    return "";
}

public static partial ж<Context> RouteContext(context.Context ctx) {
    var (val, _) = ctx.Value(RouteCtxKey.OrTypedNil())._<ж<Context>>(ᐧ);
    return val;
}

public static ж<Context> NewRouteContext() {
    return Ꮡ(new Context());
}

public static ж<contextKey> RouteCtxKey = Ꮡ(new contextKey("RouteContext"));

partial struct Context {
    public Routes Routes;
    internal context.Context parentCtx;
    public @string RoutePath;
    public @string RouteMethod;
    public RouteParams URLParams;
    internal RouteParams routeParams;
    internal @string routePattern;
    public slice<@string> RoutePatterns;
    internal slice<methodTyp> methodsAllowed;
    internal bool methodNotAllowed;
}

internal static void Reset⁔(/*this*/ ref Context x) {
    x.Routes = default;
    x.RoutePath = "";
    x.RouteMethod = "";
    x.RoutePatterns = x.RoutePatterns[..0];
    x.URLParams.Keys = x.URLParams.Keys[..0];
    x.URLParams.Values = x.URLParams.Values[..0];

    x.routePattern = "";
    x.routeParams.Keys = x.routeParams.Keys[..0];
    x.routeParams.Values = x.routeParams.Values[..0];
    x.methodNotAllowed = false;
    x.methodsAllowed = x.methodsAllowed[..0];
    x.parentCtx = default;
}

internal static ж<Context> Clone⁔(/*this*/ ref Context x) {
    ref var clone = ref heap<Context>(x, out var Ꮡclone);

    clone.parentCtx = default;

    clone.URLParams.Keys = slices.Clone<slice<@string>, @string>(x.URLParams.Keys);
    clone.URLParams.Values = slices.Clone<slice<@string>, @string>(x.URLParams.Values);

    clone.routeParams.Keys = slices.Clone<slice<@string>, @string>(x.routeParams.Keys);
    clone.routeParams.Values = slices.Clone<slice<@string>, @string>(x.routeParams.Values);

    clone.RoutePatterns = slices.Clone<slice<@string>, @string>(x.RoutePatterns);
    clone.methodsAllowed = slices.Clone<slice<methodTyp>, methodTyp>(x.methodsAllowed);

    return Ꮡclone;
}

internal static @string URLParam⁔(/*this*/ ж<Context> Ꮡx, @string key) {
    ref var x = ref Ꮡx.DerefOrNull();

    @string retᴛ1 = default;
    // for i, k := range slices.Backward(x.URLParams.Keys)
    var seqᴛ1 = slices.Backward<slice<@string>, @string>(x.URLParams.Keys);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    seqᴛ1([GoFunc("(*Context).URLParam-range1")] (nint i, @string k) => {
        rangeᴛ1.Enter();
        if (k == key) {
            retᴛ1 = Ꮡx.Value.URLParams.Values[i];
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return retᴛ1;
    }
    return "";
}

internal static @string RoutePattern⁔(/*this*/ ж<Context> Ꮡx) {
    ref var x = ref Ꮡx.DerefOrNull();

    if (Ꮡx == nil) {
        return "";
    }
    @string routePattern = strings.Join(x.RoutePatterns, "");
    routePattern = replaceWildcards(routePattern);
    if (routePattern != "/"u8) {
        routePattern = strings.TrimSuffix(routePattern, "//");
        routePattern = strings.TrimSuffix(routePattern, "/");
    }
    return routePattern;
}

internal static @string replaceWildcards(@string p) {
    while (strings.Contains(p, "/*/")) {
        p = strings.ReplaceAll(p, "/*/", "/");
    }
    return p;
}

partial struct RouteParams {
    public slice<@string> Keys, Values;
}

internal static void Add⁔(/*this*/ ref RouteParams s, @string key, @string value) {
    s.Keys = append(s.Keys, key);
    s.Values = append(s.Values, value);
}

public partial struct contextKey {
    internal @string name;
}

internal static @string String⁔(/*this*/ ref contextKey k) {
    return "chi context value "u8 + k.name;
}

} // end chi_package
