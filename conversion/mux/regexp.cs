// Copyright 2012 The Gorilla Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using bytes = bytes_package;
using fmt = fmt_package;
using http = net.http_package;
using url = net.url_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using io = io_package;
using net;

partial class mux_package {

partial struct routeRegexpOptions {
    internal bool strictSlash;
    internal bool useEncodedPath;
}

partial struct regexpType /*num:nint*/;

internal static regexpType regexpTypePath => /* iota */ 0;
internal static regexpType regexpTypeHost => 1;
internal static regexpType regexpTypePrefix => 2;
internal static regexpType regexpTypeQuery => 3;

internal static (ж<routeRegexp>, error) newRouteRegexp(@string tpl, regexpType typ, routeRegexpOptions options) {
    var (idxs, errBraces) = braceIndices(tpl);
    if (errBraces != nil) {
        return (default, errBraces);
    }
    ref var template = ref heap<@string>(tpl, out var Ꮡtemplate);
    @string defaultPattern = "[^/]+";
    if (typ == regexpTypeQuery) {
        defaultPattern = ".*";
    } else if (typ == regexpTypeHost) {
        defaultPattern = "[^.]+";
    }
    if (typ != regexpTypePath) {
        options.strictSlash = false;
    }
    var endSlash = false;
    if (options.strictSlash && strings.HasSuffix(tpl, "/")) {
        tpl = tpl.slice(0, len(tpl) - 1);
        endSlash = true;
    }
    var varsN = new slice<@string>(len(idxs) / 2);
    var varsR = new slice<ж<regexp.Regexp>>(len(idxs) / 2);
    var pattern = bytes.NewBufferString("");
    pattern.WriteByte((byte)'^');
    var reverse = bytes.NewBufferString("");
    nint end = default;
    error err = default;
    for (nint i = 0; i < len(idxs); i += 2) {
        @string rawΔ1 = tpl.slice(end, idxs[i]);
        end = idxs[i + 1];
        var parts = strings.SplitN(tpl.slice(idxs[i] + 1, end - 1), ":", 2);
        @string name = parts[0];
        @string patt = defaultPattern;
        if (len(parts) == 2) {
            patt = parts[1];
        }
        if (name == ""u8 || patt == ""u8) {
            return (default, fmt.Errorf("mux: missing name or pattern in %q"u8,
                tpl.slice(idxs[i], end)));
        }
        fmt.Fprintf(new bytes_BufferжWriter(pattern), "%s(?P<%s>%s)"u8, regexp.QuoteMeta(rawΔ1), varGroupName(i / 2), patt);

        fmt.Fprintf(new bytes_BufferжWriter(reverse), "%s%%s"u8, rawΔ1);

        varsN[i / 2] = name;
        (varsR[i / 2], err) = regexp.Compile(fmt.Sprintf("^%s$"u8, patt));
        if (err != nil) {
            return (default, err);
        }
    }
    @string raw = tpl.slice(end);
    pattern.WriteString(regexp.QuoteMeta(raw));
    if (options.strictSlash) {
        pattern.WriteString("[/]?");
    }
    if (typ == regexpTypeQuery) {
        @string queryVal = strings.SplitN(template, "=", 2)[1]; if (queryVal == ""u8) {
            pattern.WriteString(defaultPattern);
        }
    }
    if (typ != regexpTypePrefix) {
        pattern.WriteByte((byte)'$');
    }

    ref var wildcardHostPort = ref heap(new bool(), out var ᏑwildcardHostPort);
    if (typ == regexpTypeHost) {
        if (!strings.Contains(pattern.String(), ":")) {
            wildcardHostPort = true;
        }
    }
    reverse.WriteString(raw);
    if (endSlash) {
        reverse.WriteByte((byte)'/');
    }
    var (reg, errCompile) = regexp.Compile(pattern.String());
    if (errCompile != nil) {
        return (default, errCompile);
    }

    if (reg.NumSubexp() != len(idxs) / 2) {
        throw panic(fmt.Sprintf("route %s contains capture groups in its regexp. "u8, template) + "Only non-capturing groups are accepted: e.g. (?:pattern) instead of (pattern)");
    }

    return (Ꮡ(new routeRegexp(
        template: template,
        regexpType: typ,
        options: options,
        regexp: reg,
        reverse: reverse.String(),
        varsN: varsN,
        varsR: varsR,
        wildcardHostPort: wildcardHostPort
    )), default);
}

partial struct routeRegexp {
    internal @string template;
    internal regexpType regexpType;
    internal routeRegexpOptions options;
    internal ж<regexp.Regexp> regexp;
    internal @string reverse;
    internal slice<@string> varsN;
    internal slice<ж<regexp.Regexp>> varsR;
    internal bool wildcardHostPort;
}

internal static bool Match⁔(/*this*/ ref routeRegexp r, ж<http.Request> Ꮡreq, ж<RouteMatch> match) {
    ref var req = ref Ꮡreq.DerefOrNull();

    if (r.regexpType == regexpTypeHost) {
        @string host = getHost(ref (Ꮡreq).DerefOrNull());
        if (r.wildcardHostPort) {
            nint i = strings.Index(host, ":"); if (i != -1) {
                host = host.slice(0, i);
            }
        }
        return r.regexp.MatchString(host);
    }

    if (r.regexpType == regexpTypeQuery) {
        return r.matchQueryString(Ꮡreq);
    }
    @string path = req.URL.Path;
    if (r.options.useEncodedPath) {
        path = req.URL.EscapedPath();
    }
    return r.regexp.MatchString(path);
}

internal static (@string, error) url⁔(/*this*/ ref routeRegexp r, map<@string, @string> values) {
    var urlValues = new slice<any>(len(r.varsN));
    foreach (var (k, v) in range(r.varsN)) {
        var (value, ok) = values[v, ꟷ];
        if (!ok) {
            return ("", fmt.Errorf("mux: missing route variable %q"u8, v));
        }
        if (r.regexpType == regexpTypeQuery) {
            value = url.QueryEscape(value);
        }
        urlValues[k] = value;
    }
    @string rv = fmt.Sprintf(r.reverse, urlValues.ꓸꓸꓸ);
    if (!r.regexp.MatchString(rv)) {
        foreach (var (k, v) in range(r.varsN)) {
            if (!r.varsR[k].MatchString(values[v])) {
                var evalᴛ1 = r.varsR[k].String();
                return ("", fmt.Errorf(
                    "mux: variable %q doesn't match, expected %q"u8, values[v],
                    evalᴛ1));
            }
        }
    }
    return (rv, default);
}

internal static @string getURLQuery⁔(/*this*/ ref routeRegexp r, ж<http.Request> Ꮡreq) {
    ref var req = ref Ꮡreq.DerefOrNull();

    if (r.regexpType != regexpTypeQuery) {
        return "";
    }
    @string templateKey = strings.SplitN(r.template, "=", 2)[0];
    var (val, ok) = findFirstQueryKey(req.URL.RawQuery, templateKey);
    if (ok) {
        return templateKey + "="u8 + val;
    }
    return "";
}

internal static (@string value, bool ok) findFirstQueryKey(@string rawQuery, @string key) {
    var query = slice<byte>(rawQuery);
    while (len(query) > 0) {
        var foundKey = query;
        {
            nint i = bytes.IndexAny(foundKey, "&;"); if (i >= 0) {
                (foundKey, query) = (foundKey.slice(0, i), foundKey.slice(i + 1));
            } else {
                query = query[..0];
            }
        }
        if (len(foundKey) == 0) {
            continue;
        }
        slice<byte> valueΔ1 = default;
        {
            nint i = bytes.IndexByte(foundKey, (byte)'='); if (i >= 0) {
                (foundKey, valueΔ1) = (foundKey.slice(0, i), foundKey.slice(i + 1));
            }
        }
        if (len(foundKey) < len(key)) {
            continue;
        }
        var (keyString, err) = url.QueryUnescape((@string)foundKey);
        if (err != nil) {
            continue;
        }
        if (keyString != key) {
            continue;
        }
        (var valueString, err) = url.QueryUnescape((@string)valueΔ1);
        if (err != nil) {
            continue;
        }
        return (valueString, true);
    }
    return ("", false);
}

internal static bool matchQueryString⁔(/*this*/ ref routeRegexp r, ж<http.Request> req) {
    var evalᴛ1 = r.getURLQuery(req);
    return r.regexp.MatchString(evalᴛ1);
}

internal static (slice<nint>, error) braceIndices(@string s) {
    var idxsᴷ = new stackAppend<nint>(moves: true);

    nint level = default, idx = default;
    slice<nint> idxs = default;
    for (nint i = 0; i < len(s); i++) {
        switch (s[i]) {
        case (byte)'{': {
            level++; if (level == 1) {
                idx = i;
            }
            break;
        }
        case (byte)'}': {
            level--; if (level == 0) {
                idxs = append(idxsᴷ, idxs, idx, i + 1);
            } else if (level < 0) {
                return (default, fmt.Errorf("mux: unbalanced braces in %q"u8, s));
            }
            break;
        }}

    }
    if (level != 0) {
        return (default, fmt.Errorf("mux: unbalanced braces in %q"u8, s));
    }
    idxs = builtin.move2heap(idxsᴷ, idxs);
    return (idxs, default);
}

internal static @string varGroupName(nint idx) {
    return "v"u8 + strconv.Itoa(idx);
}

partial struct routeRegexpGroup {
    internal ж<routeRegexp> host;
    internal ж<routeRegexp> path;
    internal slice<ж<routeRegexp>> queries;
}

internal static void setMatch⁔(/*this*/ routeRegexpGroup v, ж<http.Request> Ꮡreq, ж<RouteMatch> Ꮡm, ж<Route> Ꮡr) {
    ref var req = ref Ꮡreq.DerefOrNull();
    ref var m = ref Ꮡm.DerefOrNull();
    ref var r = ref Ꮡr.DerefOrNull();

    if (v.host != nil) {
        @string host = getHost(ref (Ꮡreq).DerefOrNull());
        if (v.host.wildcardHostPort) {
            nint i = strings.Index(host, ":"); if (i != -1) {
                host = host.slice(0, i);
            }
        }
        var matches = v.host.regexp.FindStringSubmatchIndex(host);
        if (len(matches) > 0) {
            extractVars(host, matches, v.host.varsN, m.Vars);
        }
    }
    @string path = req.URL.Path;
    if (r.useEncodedPath) {
        path = req.URL.EscapedPath();
    }
    if (v.path != nil) {
        var matches = v.path.regexp.FindStringSubmatchIndex(path);
        if (len(matches) > 0) {
            extractVars(path, matches, v.path.varsN, m.Vars);
            if (v.path.options.strictSlash) {
                var p1 = strings.HasSuffix(path, "/");
                var p2 = strings.HasSuffix(v.path.template, "/");
                if (p1 != p2) {
                    var (u, _) = url.Parse(req.URL.String());
                    if (p1) {
                        u.Path = u.Path.slice(0, len(u.Path) - 1);
                    } else {
                        u.Path += "/"u8;
                    }
                    m.Handler = http.RedirectHandler(u.String(), http.StatusMovedPermanently);
                }
            }
        }
    }
    foreach (var (_, q) in range(v.queries)) {
        @string queryURL = q.getURLQuery(Ꮡreq);
        var matches = q.regexp.FindStringSubmatchIndex(queryURL);
        if (len(matches) > 0) {
            extractVars(queryURL, matches, q.varsN, m.Vars);
        }
    }
}

internal static @string getHost(ref http.Request r) {
    if (r.URL.IsAbs()) {
        return r.URL.Host;
    }
    return r.Host;
}

internal static void extractVars(@string input, slice<nint> matches, slice<@string> names, map<@string, @string> output) {
    foreach (var (i, name) in range(names)) {
        output[name] = input.slice(matches[2 * i + 2], matches[2 * i + 3]);
    }
}

} // end mux_package
