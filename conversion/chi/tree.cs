namespace go.github.com.go_chi.chi.v5;

using fmt = fmt_package;
using http = net.http_package;
using reflect = reflect_package;
using regexp = regexp_package;
using slices = slices_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using iter = iter_package;
using net;

partial class chi_package {

public partial struct methodTyp /*num:nuint*/;

internal static methodTyp mSTUB => /* 1 << iota */ 1;
internal static methodTyp mCONNECT => 2;
internal static methodTyp mDELETE => 4;
internal static methodTyp mGET => 8;
internal static methodTyp mHEAD => 16;
internal static methodTyp mOPTIONS => 32;
internal static methodTyp mPATCH => 64;
internal static methodTyp mPOST => 128;
internal static methodTyp mPUT => 256;
internal static methodTyp mQUERY => 512;
internal static methodTyp mTRACE => 1024;

internal static methodTyp mALL = (methodTyp)((methodTyp)((methodTyp)((methodTyp)((methodTyp)((methodTyp)((methodTyp)((methodTyp)((methodTyp)(mCONNECT | mDELETE) | mGET) | mHEAD) | mOPTIONS) | mPATCH) | mPOST) | mPUT) | mQUERY) | mTRACE);

internal static readonly @string methodQuery = "QUERY"u8;

[GoLazy] partial class lazyᴛmethodMap { internal static map<@string, methodTyp> methodMap = new map<@string, methodTyp>{
    [http.MethodConnect] = mCONNECT,
    [http.MethodDelete] = mDELETE,
    [http.MethodGet] = mGET,
    [http.MethodHead] = mHEAD,
    [http.MethodOptions] = mOPTIONS,
    [http.MethodPatch] = mPATCH,
    [http.MethodPost] = mPOST,
    [http.MethodPut] = mPUT,
    [methodQuery] = mQUERY,
    [http.MethodTrace] = mTRACE
}; }

[GoLazy] partial class lazyᴛreverseMethodMap { internal static map<methodTyp, @string> reverseMethodMap = new map<methodTyp, @string>{
    [mCONNECT] = http.MethodConnect,
    [mDELETE] = http.MethodDelete,
    [mGET] = http.MethodGet,
    [mHEAD] = http.MethodHead,
    [mOPTIONS] = http.MethodOptions,
    [mPATCH] = http.MethodPatch,
    [mPOST] = http.MethodPost,
    [mPUT] = http.MethodPut,
    [mQUERY] = methodQuery,
    [mTRACE] = http.MethodTrace
}; }

public static void RegisterMethod(@string method) {
    if (method == ""u8) {
        return;
    }
    method = strings.ToUpper(method);
    var (_, ok) = methodMap[method, ꟷ]; if (ok) {
        return;
    }
    nint n = len(methodMap);
    if (n > (nint)(strconv.IntSize - 2)) {
        throw panic(fmt.Sprintf("chi: max number of methods reached (%d)"u8, (nint)(strconv.IntSize)));
    }
    methodTyp mt = (methodTyp)(((nuint)2).Lsh((int64)(n)));
    methodMap[method] = mt;
    reverseMethodMap[mt] = method;
    mALL |= (methodTyp)(mt);
}

partial struct nodeTyp /*num:uint8*/;

internal static nodeTyp ntStatic => /* iota */ 0;
internal static nodeTyp ntRegexp => 1;
internal static nodeTyp ntParam => 2;
internal static nodeTyp ntCatchAll => 3;

partial struct node {
    internal Routes subroutes;
    internal ж<regexp.Regexp> rex;
    internal endpoints endpoints;
    internal @string prefix;
    internal array<nodes> children = new(ntCatchAll + 1);
    internal byte tail;
    internal nodeTyp typ;
    internal byte label;
}

partial struct endpoints /*map[methodTyp, ж<endpoint>]*/;

partial struct endpoint {
    internal http.Handler handler;
    internal @string pattern;
    internal slice<@string> paramKeys;
}

internal static ж<endpoint> Value⁔(/*this*/ endpoints s, methodTyp method) {
    var (mh, ok) = s[method, ꟷ];
    if (!ok) {
        mh = Ꮡ(new endpoint());
        s[method] = mh;
    }
    return mh;
}

internal static ж<node> InsertRoute⁔(/*this*/ ж<node> Ꮡn, methodTyp method, @string pattern, http.Handler handler) {
    ref var n = ref Ꮡn.DerefOrNull();

    ж<node> parent = default;
    ref var search = ref heap<@string>(pattern, out var Ꮡsearch);

    for (;;) {
        if (len(search) == 0) {
            n.setEndpoint(method, handler, pattern);
            return Ꮡn;
        }

        ref var label = ref heap(new byte(), out var Ꮡlabel);

        label = search[0];
        ref var segTail = ref heap(new byte(), out var ᏑsegTail);
        nint segEndIdx = default;
        nodeTyp segTyp = default;
        @string segRexpat = default;
        if (label == '{' || label == '*') {
            (segTyp, _, segRexpat, segTail, _, segEndIdx) = patNextSegment(search);
        }

        @string prefix = default;
        if (segTyp == ntRegexp) {
            prefix = segRexpat;
        }

        parent = Ꮡn;
        Ꮡn = n.getEdge(segTyp, label, segTail, prefix); n = ref Ꮡn.DerefOrNull();

        if (Ꮡn == nil) {
            var childΔ1 = Ꮡ(new node(label: label, tail: segTail, prefix: search));
            var hnΔ1 = parent.addChild(childΔ1, search);
            hnΔ1.setEndpoint(method, handler, pattern);

            return hnΔ1;
        }

        if (n.typ > ntStatic) {
            search = search.slice(segEndIdx);
            continue;
        }

        nint commonPrefix = longestPrefix(search, n.prefix);
        if (commonPrefix == len(n.prefix)) {
            search = search.slice(commonPrefix);
            continue;
        }

        var child = Ꮡ(new node(
            typ: ntStatic,
            prefix: search.slice(0, commonPrefix)
        ));
        parent.replaceChild(search[0], segTail, child);

        n.label = n.prefix[commonPrefix];
        n.prefix = n.prefix.slice(commonPrefix);
        child.addChild(Ꮡn, n.prefix);

        search = search.slice(commonPrefix);
        if (len(search) == 0) {
            child.setEndpoint(method, handler, pattern);
            return child;
        }

        var subchild = Ꮡ(new node(
            typ: ntStatic,
            label: search[0],
            prefix: search
        ));
        var hn = child.addChild(subchild, search);
        hn.setEndpoint(method, handler, pattern);
        return hn;
    }
}

internal static ж<node> addChild⁔(/*this*/ ref node n, ж<node> Ꮡchild, @string prefix) {
    ref var child = ref Ꮡchild.DerefOrNull();

    ref var search = ref heap<@string>(prefix, out var Ꮡsearch);

    var hn = Ꮡchild;

    ref var segTyp = ref heap<nodeTyp>(out var ᏑsegTyp);
    ref var segTail = ref heap<byte>(out var ᏑsegTail);
    (segTyp, _, var segRexpat, segTail, var segStartIdx, var segEndIdx) = patNextSegment(search);

    switch (segTyp) {
    case var ᴛ when ᴛ == ntStatic: {
        break;
    }
    default: {
        if (segTyp == ntRegexp) {
            var (rex, err) = regexp.Compile(segRexpat);
            if (err != nil) {
                throw panic(fmt.Sprintf("chi: invalid regexp pattern '%s' in route param"u8, segRexpat));
            }
            child.prefix = segRexpat;
            child.rex = rex;
        }

        if (segStartIdx == 0) {
            child.typ = segTyp;

            if (segTyp == ntCatchAll) {
                segStartIdx = -1;
            } else {
                segStartIdx = segEndIdx;
            }
            if (segStartIdx < 0) {
                segStartIdx = len(search);
            }
            child.tail = segTail;

            if (segStartIdx != len(search)) {
                search = search.slice(segStartIdx);

                var nn = Ꮡ(new node(
                    typ: ntStatic,
                    label: search[0],
                    prefix: search
                ));
                hn = child.addChild(nn, search);
            }
        } else if (segStartIdx > 0) {
            child.typ = ntStatic;
            child.prefix = search.slice(0, segStartIdx);
            child.rex = default;

            search = search.slice(segStartIdx);

            var nn = Ꮡ(new node(
                typ: segTyp,
                label: search[0],
                tail: segTail
            ));
            hn = child.addChild(nn, search);
        }
        break;
    }}

    n.children[child.typ] = append(n.children[child.typ], Ꮡchild);
    n.children[child.typ].Sort();
    return hn;
}

internal static void replaceChild⁔(/*this*/ ref node n, byte label, byte tail, ж<node> Ꮡchild) {
    ref var child = ref Ꮡchild.DerefOrNull();

    for (nint i = 0; i < len(n.children[child.typ]); i++) {
        if (n.children[child.typ][i].label == label && n.children[child.typ][i].tail == tail) {
            n.children[child.typ][i] = Ꮡchild;
            n.children[child.typ][i].label = label;
            n.children[child.typ][i].tail = tail;
            return;
        }
    }
    throw panic("chi: replacing missing child");
}

internal static ж<node> getEdge⁔(/*this*/ ref node n, nodeTyp ntyp, byte label, byte tail, @string prefix) {
    var nds = n.children[ntyp];
    foreach (var i in range(len(nds))) {
        if (nds[i].label == label && nds[i].tail == tail) {
            if (ntyp == ntRegexp && nds[i].prefix != prefix) {
                continue;
            }
            return nds[i];
        }
    }
    return default;
}

internal static void setEndpoint⁔(/*this*/ ref node n, methodTyp method, http.Handler handler, @string pattern) {
    if (n.endpoints == nil) {
        n.endpoints = new endpoints(0);
    }

    var paramKeys = patParamKeys(pattern);

    if ((methodTyp)(method & mSTUB) == mSTUB) {
        n.endpoints.Value(mSTUB).handler = handler;
    }
    if ((methodTyp)(method & mALL) == mALL) {
        var h = n.endpoints.Value(mALL);
        h.handler = handler;
        h.pattern = pattern;
        h.paramKeys = paramKeys;
        foreach (var (_, m) in methodMap) {
            var hΔ1 = n.endpoints.Value(m);
            hΔ1.handler = handler;
            hΔ1.pattern = pattern;
            hΔ1.paramKeys = paramKeys;
        }
    } else {
        var h = n.endpoints.Value(method);
        h.handler = handler;
        h.pattern = pattern;
        h.paramKeys = paramKeys;
    }
}

internal static (ж<node>, endpoints, http.Handler) FindRoute⁔(/*this*/ ж<node> Ꮡn, ж<Context> Ꮡrctx, methodTyp method, @string path) {
    ref var rctx = ref Ꮡrctx.DerefOrNull();

    rctx.routePattern = "";
    rctx.routeParams.Keys = rctx.routeParams.Keys[..0];
    rctx.routeParams.Values = rctx.routeParams.Values[..0];

    var rn = Ꮡn.findRoute(Ꮡrctx, method, path);
    if (rn == nil) {
        return (default, default, default);
    }

    rctx.URLParams.Keys = appendꓸꓸꓸ(rctx.URLParams.Keys, rctx.routeParams.Keys);
    rctx.URLParams.Values = appendꓸꓸꓸ(rctx.URLParams.Values, rctx.routeParams.Values);

    if (rn.endpoints[method].pattern != ""u8) {
        rctx.routePattern = rn.endpoints[method].pattern;
        rctx.RoutePatterns = append(rctx.RoutePatterns, rctx.routePattern);
    }

    return (rn, rn.endpoints, rn.endpoints[method].handler);
}

internal static ж<node> findRoute⁔(/*this*/ ж<node> Ꮡn, ж<Context> Ꮡrctx, methodTyp method, @string path) {
    ref var rctx = ref Ꮡrctx.DerefOrNull();

    var nn = Ꮡn;
    @string search = path;

    foreach (var (t, nds) in range(nn.children.ΔRangeSnapshot())) {
        var ntyp = (nodeTyp)(uint8)t;
        if (len(nds) == 0) {
            continue;
        }

        ж<node> xn = default;
        @string xsearch = search;

        byte label = default;
        if (search != ""u8) {
            label = search[0];
        }

        switch (ntyp) {
        case var ᴛ when ᴛ == ntStatic: {
            xn = nds.findEdge(label);
            if (xn == nil || !strings.HasPrefix(xsearch, xn.prefix)) {
                continue;
            }
            xsearch = xsearch.slice(len(xn.prefix));
            break;
        }
        case var ᴛ when ᴛ == ntParam || ᴛ == ntRegexp: {
            if (xsearch == ""u8) {
                continue;
            }

            foreach (var (_, vᴛ1) in range<ж<node>>(nds)) {
                xn = vᴛ1;

                nint p = strings.IndexByte(xsearch, xn.tail);

                if (p < 0) {
                    if (xn.tail == '/') {
                        p = len(xsearch);
                    } else {
                        continue;
                    }
                } else if (ntyp == ntRegexp && p == 0) {
                    continue;
                }

                if (ntyp == ntRegexp && xn.rex != nil) {
                    if (!xn.rex.MatchString(xsearch.slice(0, p))) {
                        continue;
                    }
                } else if (strings.IndexByte(xsearch.slice(0, p), (byte)'/') != -1) {
                    continue;
                }

                nint prevlen = len(rctx.routeParams.Values);
                rctx.routeParams.Values = append(rctx.routeParams.Values, xsearch.slice(0, p));
                xsearch = xsearch.slice(p);

                if (len(xsearch) == 0) {
                    if (xn.isLeaf()) {
                        var h = xn.endpoints[method];
                        if (h != nil && h.handler != nil) {
                            rctx.routeParams.Keys = appendꓸꓸꓸ(rctx.routeParams.Keys, h.paramKeys);
                            return xn;
                        }

                        foreach (var (endpoints, _) in xn.endpoints) {
                            if (endpoints == mALL || endpoints == mSTUB) {
                                continue;
                            }
                            if (!slices.Contains(rctx.methodsAllowed, endpoints)) {
                                rctx.methodsAllowed = append(rctx.methodsAllowed, endpoints);
                            }
                        }

                        rctx.methodNotAllowed = true;
                    }
                }

                var finΔ2 = xn.findRoute(Ꮡrctx, method, xsearch);
                if (finΔ2 != nil) {
                    return finΔ2;
                }

                rctx.routeParams.Values = rctx.routeParams.Values.slice(0, prevlen);
                xsearch = search;
            }

            rctx.routeParams.Values = append(rctx.routeParams.Values, ""u8);
            break;
        }
        default: {
            rctx.routeParams.Values = append(rctx.routeParams.Values, search);
            xn = nds[0];
            xsearch = "";
            break;
        }}

        if (xn == nil) {
            continue;
        }

        if (len(xsearch) == 0) {
            if (xn.isLeaf()) {
                var h = xn.endpoints[method];
                if (h != nil && h.handler != nil) {
                    rctx.routeParams.Keys = appendꓸꓸꓸ(rctx.routeParams.Keys, h.paramKeys);
                    return xn;
                }

                foreach (var (endpoints, _) in xn.endpoints) {
                    if (endpoints == mALL || endpoints == mSTUB) {
                        continue;
                    }
                    if (!slices.Contains(rctx.methodsAllowed, endpoints)) {
                        rctx.methodsAllowed = append(rctx.methodsAllowed, endpoints);
                    }
                }

                rctx.methodNotAllowed = true;
            }
        }

        var fin = xn.findRoute(Ꮡrctx, method, xsearch);
        if (fin != nil) {
            return fin;
        }

        if (xn.typ > ntStatic) {
            if (len(rctx.routeParams.Values) > 0) {
                rctx.routeParams.Values = rctx.routeParams.Values.slice(0, len(rctx.routeParams.Values) - 1);
            }
        }
    }

    return default;
}

internal static ж<node> findEdge⁔(/*this*/ ref node n, nodeTyp ntyp, byte label) {
    var nds = n.children[ntyp];
    nint num = len(nds);
    nint idx = 0;

    switch (ntyp) {
    case var ᴛ when ᴛ == ntStatic || ᴛ == ntParam || ᴛ == ntRegexp: {
        nint i = 0;
        nint j = num - 1;
        while (i <= j) {
            idx = i + (j - i) / 2;
            if (label > nds[idx].label) {
                i = idx + 1;
            } else if (label < nds[idx].label) {
                j = idx - 1;
            } else {
                i = num;
            }
        }
        if (nds[idx].label != label) {
            return default;
        }
        return nds[idx];
    }
    default: {
        return nds[idx];
    }}

}

internal static bool isLeaf⁔(/*this*/ ref node n) {
    return n.endpoints != nil;
}

internal static bool findPattern⁔(/*this*/ ж<node> Ꮡn, @string pattern) {
    ref var n = ref Ꮡn.DerefOrNull();

    var nn = Ꮡn;
    foreach (var (_, nds) in range(nn.children.ΔRangeSnapshot())) {
        if (len(nds) == 0) {
            continue;
        }

        Ꮡn = nn.findEdge(nds[0].typ, pattern[0]); n = ref Ꮡn.DerefOrNull();
        if (Ꮡn == nil) {
            continue;
        }

        nint idx = default;
        @string xpattern = default;

        switch (n.typ) {
        case var ᴛ when ᴛ == ntStatic: {
            idx = longestPrefix(pattern, n.prefix);
            if (idx < len(n.prefix)) {
                continue;
            }
            break;
        }
        case var ᴛ when ᴛ == ntParam || ᴛ == ntRegexp: {
            idx = strings.IndexByte(pattern, (byte)'}') + 1;
            break;
        }
        case var ᴛ when ᴛ == ntCatchAll: {
            idx = longestPrefix(pattern, "*");
            break;
        }
        default: {
            throw panic("chi: unknown node type");
            break;
        }}

        xpattern = pattern.slice(idx);
        if (len(xpattern) == 0) {
            return true;
        }

        return Ꮡn.findPattern(xpattern);
    }
    return false;
}

internal static slice<Route> routes⁔(/*this*/ ref node n) {
    ref var rts = ref heap<slice<Route>>(slice<Route>([]), out var Ꮡrts);

    n.walk([GoFunc("(*node).routes.func1")] (endpoints eps, Routes subroutes) => {
        http.Handler stubHandler = default;
        if (eps[mSTUB] != nil) {
            stubHandler = eps[mSTUB].handler;
        }

        var pats = new map<@string, endpoints>();

        foreach (var (mt, h) in eps) {
            if (h.pattern == ""u8) {
                continue;
            }
            var (p, ok) = pats[h.pattern, ꟷ];
            if (!ok) {
                p = new endpoints(new map<methodTyp, ж<endpoint>>{});
                pats[h.pattern] = p;
            }
            p[mt] = h;
        }

        foreach (var (p, mh) in pats) {
            var hs = new map<@string, http.Handler>();

            if (mh[mALL] != nil && mh[mALL].handler != nil) {
                if (subroutes != nil || !equalHandlers(mh[mALL].handler, stubHandler)) {
                    hs["*"] = mh[mALL].handler;
                }
            }

            foreach (var (mt, h) in mh) {
                if (h.handler == nil || equalHandlers(h.handler, stubHandler)) {
                    continue;
                }
                var (m, ok) = reverseMethodMap[mt, ꟷ]; if (ok) {
                    hs[m] = h.handler;
                }
            }

            if (len(hs) == 0 && subroutes == nil) {
                continue;
            }

            var rt = new Route(subroutes, hs, p);
            Ꮡrts.ValueSlot = append(Ꮡrts.ValueSlot, rt);
        }

        return false;
    });

    return rts;
}

internal static partial bool equalHandlers(http.Handler a, http.Handler b) {
    if (a == nil || b == nil) {
        return AreEqual(a, b);
    }

    var av = reflect.ValueOf(a);
    var bv = reflect.ValueOf(b);
    if (!AreEqual(av.Type(), bv.Type())) {
        return false;
    }

    if (av.Kind() == reflect.Func) {
        return av.Pointer() == bv.Pointer();
    }
    if (av.Type().Comparable()) {
        return AreEqual(a, b);
    }
    return false;
}

internal static bool walk⁔(/*this*/ ref node n, Func<endpoints, Routes, bool> fn) {
    if ((n.endpoints != nil || n.subroutes != nil) && fn(n.endpoints, n.subroutes)) {
        return true;
    }

    foreach (var (_, ns) in range(n.children.ΔRangeSnapshot())) {
        foreach (var (_, cn) in range<ж<node>>(ns)) {
            if (cn.walk(fn)) {
                return true;
            }
        }
    }
    return false;
}

internal static (nodeTyp, @string, @string, byte, nint, nint) patNextSegment(@string pattern) {
    nint ps = strings.Index(pattern, "{");
    nint ws = strings.Index(pattern, "*");

    if (ps < 0 && ws < 0) {
        return (ntStatic, "", "", 0, 0, len(pattern));
    }

    if (ps >= 0 && ws >= 0 && ws < ps) {
        throw panic("chi: wildcard '*' must be the last pattern in a route, otherwise use a '{param}'");
    }

    byte tail = (byte)'/';

    if (ps >= 0) {
        var nt = ntParam;

        nint cc = 0;
        nint pe = ps;
        foreach (var (i, c) in pattern.slice(ps)) {
            if (c == '{') {
                cc++;
            } else if (c == '}') {
                cc--;
                if (cc == 0) {
                    pe = ps + i;
                    break;
                }
            }
        }
        if (pe == ps) {
            throw panic("chi: route param closing delimiter '}' is missing");
        }

        @string key = pattern.slice(ps + 1, pe);
        pe++;

        if (pe < len(pattern)) {
            tail = pattern[pe];
        }

        (key, var rexpat, var isRegexp) = strings.Cut(key, ":");
        if (isRegexp) {
            nt = ntRegexp;
        }

        if (len(rexpat) > 0) {
            if (rexpat[0] != '^') {
                rexpat = "^"u8 + rexpat;
            }
            if (rexpat[len(rexpat) - 1] != '$') {
                rexpat += "$"u8;
            }
        }

        return (nt, key, rexpat, tail, ps, pe);
    }

    if (ws < len(pattern) - 1) {
        throw panic("chi: wildcard '*' must be the last value in a route. trim trailing text or use a '{param}' instead");
    }
    return (ntCatchAll, "*", "", 0, ws, len(pattern));
}

internal static slice<@string> patParamKeys(@string pattern) {
    @string pat = pattern;
    var paramKeys = slice<@string>([]);
    for (;;) {
        var (ptyp, paramKey, _, _, _, e) = patNextSegment(pat);
        if (ptyp == ntStatic) {
            return paramKeys;
        }
        for (nint i = 0; i < len(paramKeys); i++) {
            if (paramKeys[i] == paramKey) {
                throw panic(fmt.Sprintf("chi: routing pattern '%s' contains duplicate param key, '%s'"u8, pattern, paramKey));
            }
        }
        paramKeys = append(paramKeys, paramKey);
        pat = pat.slice(e);
    }
}

internal static nint /*i*/ longestPrefix(@string k1, @string k2) {
    nint i = default;

    for (i = 0; i < min(len(k1), len(k2)); i++) {
        if (k1[i] != k2[i]) {
            break;
        }
    }
    return i;
}

partial struct nodes /*[]ж<node>*/;

internal static void Sort⁔(/*this*/ nodes ns) {
    sort.Sort(ns);
    ns.tailSort();
}

internal static nint Len⁔(/*this*/ nodes ns) { return len(ns); }
internal static void Swap⁔(/*this*/ nodes ns, nint i, nint j) { (ns[i], ns[j]) = (ns[j], ns[i]); }
internal static bool Less⁔(/*this*/ nodes ns, nint i, nint j) { return ns[i].label < ns[j].label; }

internal static void tailSort⁔(/*this*/ nodes ns) {
    // for i, n := range slices.Backward(ns)
    var seqᴛ1 = slices.Backward<nodes, ж<node>>(ns);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    var nsʗ1 = ns;
    seqᴛ1([GoFunc("nodes.tailSort-range1")] (nint i, ж<node> n) => {
        rangeᴛ1.Enter();
        if (n.typ > ntStatic && n.tail == '/') {
            nsʗ1.Swap(i, len(nsʗ1) - 1);
            nextᴛ1 = -1;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return;
    }
}

internal static ж<node> findEdge⁔(/*this*/ nodes ns, byte label) {
    nint num = len(ns);
    nint idx = 0;
    nint i = 0;
    nint j = num - 1;
    while (i <= j) {
        idx = i + (j - i) / 2;
        if (label > ns[idx].label) {
            i = idx + 1;
        } else if (label < ns[idx].label) {
            j = idx - 1;
        } else {
            i = num;
        }
    }
    if (ns[idx].label != label) {
        return default;
    }
    return ns[idx];
}

partial struct Route {
    public Routes SubRoutes;
    public map<@string, http.Handler> Handlers;
    public @string Pattern;
}

public delegate error WalkFunc(@string method, @string route, http.Handler handler, params variadic<Func<http.Handler, http.Handler>> middlewaresʗp);

public static error Walk(Routes r, WalkFunc walkFn) {
    return walk(r, walkFn, "");
}

internal static error walk(Routes r, WalkFunc walkFn, @string parentRoute, params variadic<Func<http.Handler, http.Handler>> parentMwʗp) {
    var parentMw = parentMwʗp.slice();

    foreach (var (_, route) in range(r.Routes())) {
        var mws = slices.Concat<Middlewares, Func<http.Handler, http.Handler>>(parentMw, r.Middlewares());

        if (route.SubRoutes != nil) {
            var (handler, ok) = route.Handlers["*", ꟷ]; if (ok) {
                var (chain, okΔ1) = handler._<ж<ChainHandler>>(ᐧ); if (okΔ1) {
                    mws = appendꓸꓸꓸ(mws, chain.Middlewares);
                }
            }

            var err = walk(route.SubRoutes, walkFn, parentRoute + route.Pattern, mws.ꓸꓸꓸ); if (err != nil) {
                return err;
            }
            continue;
        }

        foreach (var (method, handler) in route.Handlers) {
            if (method == "*"u8) {
                continue;
            }

            @string fullRoute = parentRoute + route.Pattern;
            fullRoute = strings.ReplaceAll(fullRoute, "/*/", "/");

            var (chain, ok) = handler._<ж<ChainHandler>>(ᐧ); if (ok) {
                var err = walkFn(method, fullRoute, chain.Endpoint, appendꓸꓸꓸ(mws, chain.Middlewares).ꓸꓸꓸ); if (err != nil) {
                    return err;
                }
            } else {
                var err = walkFn(method, fullRoute, handler, mws.ꓸꓸꓸ); if (err != nil) {
                    return err;
                }
            }
        }
    }

    return default;
}

} // end chi_package
