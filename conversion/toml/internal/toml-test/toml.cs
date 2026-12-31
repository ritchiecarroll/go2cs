namespace go.github.com.BurntSushi.toml.@internal.toml_test;

using fmt = fmt_package;
using math = math_package;
using reflect = reflect_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;

partial class tomltest_package {

internal static Test CompareTOML⁔(/*this*/ Test r, any want, any have) {
    if (isTomlValue(want)) {
        if (!isTomlValue(have)) {
            return r.fail("Type for key %q differs:\n"u8 + "  Expected:     %s (%s)\n"u8 + "  Your encoder: %s (%s)"u8,
                r.Key, fmtVal(want), fmtType(want), fmtVal(have), fmtType(have));
        }

        if (!deepEqual(want, have)) {
            return r.fail("Values for key %q differ:\n"u8 + "  Expected:     %s (%s)\n"u8 + "  Your encoder: %s (%s)"u8,
                r.Key, fmtVal(want), fmtType(want), fmtVal(have), fmtType(have));
        }
        return r;
    }

    switch (want.type()) {
    case map<@string, any> w: {
        return r.cmpTOMLMap(w, have);
    }
    case slice<map<@string, any>> w: {
        var ww = new slice<any>(0, len(w));
        foreach (var (_, v) in range(w)) {
            ww = append(ww, (any)(v));
        }
        return r.cmpTOMLArrays(ww, have);
    }
    case slice<any> w: {
        return r.cmpTOMLArrays(w, have);
    }
    default: {
        var w = want;
        return r.fail("Unrecognized TOML structure: %s", fmtType(want));
    }}
}

internal static Test cmpTOMLMap⁔(/*this*/ Test r, map<@string, any> want, any have) {
    var (haveMap, ok) = have._<map<@string, any>>(ᐧ);
    if (!ok) {
        return r.mismatch("table", want, haveMap);
    }

    var (wantKeys, haveKeys) = (mapKeys<map<@string, any>, any>(want), mapKeys<map<@string, any>, any>(haveMap));

    foreach (var (_, k) in range(wantKeys)) {
        var (_, okΔ1) = haveMap[k, ꟷ]; if (!okΔ1) {
            var bunk = r.kjoin(k);
            return bunk.fail("Could not find key %q in encoder output", bunk.Key);
        }
    }
    foreach (var (_, k) in range(haveKeys)) {
        var (_, okΔ2) = want[k, ꟷ]; if (!okΔ2) {
            var bunk = r.kjoin(k);
            return bunk.fail("Could not find key %q in expected output", bunk.Key);
        }
    }

    foreach (var (_, k) in range(wantKeys)) {
        var sub = r.kjoin(k).CompareTOML(want[k], haveMap[k]); if (sub.Failed()) {
            return sub;
        }
    }
    return r;
}

internal static Test cmpTOMLArrays⁔(/*this*/ Test r, slice<any> want, any have) {
    var (haveSlice, ok) = have._<slice<any>>(ᐧ);
    if (!ok) {
        var (tblArray, okΔ1) = have._<slice<map<@string, any>>>(ᐧ);
        if (!okΔ1) {
            return r.mismatch("array", want, have);
        }

        haveSlice = new slice<any>(len(tblArray));
        foreach (var i in range(len(tblArray))) {
            haveSlice[i] = tblArray[i];
        }
    }

    if (len(want) != len(haveSlice)) {
        return r.fail("Array lengths differ for key %q"u8 + "  Expected:     %[2]v (len=%[4]d)\n"u8 + "  Your encoder: %[3]v (len=%[5]d)"u8,
            r.Key, want, haveSlice, len(want), len(haveSlice));
    }
    for (nint i = 0; i < len(want); i++) {
        var sub = r.CompareTOML(want[i], haveSlice[i]); if (sub.Failed()) {
            return sub;
        }
    }
    return r;
}

internal static bool deepEqual(any want, any have) {
    float64 wantF = default, haveF = default;
    switch (want.type()) {
    case float32 f: {
        wantF = (float64)f;
        break;
    }
    case float64 f: {
        wantF = f;
        break;
    }}
    switch (have.type()) {
    case float32 f: {
        haveF = (float64)f;
        break;
    }
    case float64 f: {
        haveF = f;
        break;
    }}
    if (math.IsNaN(wantF) && math.IsNaN(haveF)) {
        return true;
    }

    var (haveT, ok) = have._<time.Time>(ᐧ); if (ok) {
        var (wantT, okΔ1) = want._<time.Time>(ᐧ); if (okΔ1) {
            return wantT.Equal(haveT);
        }
    }

    return reflect.DeepEqual(want, have);
}

internal static bool isTomlValue(any v) {
    switch (v.type()) {
    case map<@string, any> _:
    case slice<map<@string, any>> _:
    case slice<any> _: {
        return false;
    }}

    return true;
}

internal static @string fmtType(any t) { return strings.ReplaceAll(fmt.Sprintf("%T"u8, t), "interface {}", "any"); }
internal static @string fmtHashV(any t) { return strings.ReplaceAll(fmt.Sprintf("%#v"u8, t), "interface {}", "any"); }

internal static @string fmtVal(any v) {
    switch (v.type()) {
    case float64 vv: {
        return strconv.FormatFloat(vv, (byte)'f', -1, 64);
    }
    default: {
        var vv = v;
        return fmt.Sprintf("%v"u8, vv);
    }}
}

internal static slice<@string> mapKeys<M, V>(M m)
    where M : /* ~map[string]V */ IMap<@string, V>, ISupportMake<M>, new()
{
    var keys = new slice<@string>(0, len(m));
    foreach (var (k, _) in m) {
        keys = append(keys, k);
    }
    sort.Strings(keys);
    return keys;
}

} // end tomltest_package
