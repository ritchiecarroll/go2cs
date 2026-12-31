namespace go.github.com.BurntSushi.toml.@internal.toml_test;

using strconv = strconv_package;
using strings = strings_package;
using time = time_package;

partial class tomltest_package {

internal static Test CompareJSON⁔(/*this*/ Test r, any want, any have) {
    switch (want.type()) {
    case map<@string, any> w: {
        return r.cmpJSONMaps(w, have);
    }
    case slice<any> w: {
        return r.cmpJSONArrays(w, have);
    }
    default: {
        var w = want;
        return r.fail("Key %q in expected output should be a map or a list of maps, but it's a %s", r.Key, fmtType(want));
    }}
}

internal static Test cmpJSONMaps⁔(/*this*/ Test r, map<@string, any> want, any have) {
    var (haveMap, ok) = have._<map<@string, any>>(ᐧ);
    if (!ok) {
        return r.mismatch("table", want, haveMap);
    }

    if (isValue(want) && !isValue(haveMap)) {
        return r.fail("Key %q is supposed to be a value, but the parser reports it as a table", r.Key);
    }
    if (!isValue(want) && isValue(haveMap)) {
        return r.fail("Key %q is supposed to be a table, but the parser reports it as a value", r.Key);
    }
    if (isValue(want) && isValue(haveMap)) {
        return r.cmpJSONValues(want, haveMap);
    }

    var (wantKeys, haveKeys) = (mapKeys<map<@string, any>, any>(want), mapKeys<map<@string, any>, any>(haveMap));

    foreach (var (_, k) in range(wantKeys)) {
        var (_, okΔ1) = haveMap[k, ꟷ]; if (!okΔ1) {
            var bunk = r.kjoin(k);
            return bunk.fail("Could not find key %q in parser output.", bunk.Key);
        }
    }
    foreach (var (_, k) in range(haveKeys)) {
        var (_, okΔ2) = want[k, ꟷ]; if (!okΔ2) {
            var bunk = r.kjoin(k);
            return bunk.fail("Could not find key %q in expected output.", bunk.Key);
        }
    }

    foreach (var (_, k) in range(wantKeys)) {
        var sub = r.kjoin(k).CompareJSON(want[k], haveMap[k]); if (sub.Failed()) {
            return sub;
        }
    }
    return r;
}

internal static Test cmpJSONArrays⁔(/*this*/ Test r, any want, any have) {
    var (wantSlice, ok) = want._<slice<any>>(ᐧ);
    if (!ok) {
        return r.bug("'value' should be a JSON array when 'type=array', but it is a %s", fmtType(want));
    }

    (var haveSlice, ok) = have._<slice<any>>(ᐧ);
    if (!ok) {
        return r.fail(
            "Malformed output from your encoder: 'value' is not a JSON array: %s", fmtType(have));
    }

    if (len(wantSlice) != len(haveSlice)) {
        return r.fail("Array lengths differ for key %q:\n"u8 + "  Expected:     %d\n"u8 + "  Your encoder: %d"u8,
            r.Key, len(wantSlice), len(haveSlice));
    }
    for (nint i = 0; i < len(wantSlice); i++) {
        var sub = r.CompareJSON(wantSlice[i], haveSlice[i]); if (sub.Failed()) {
            return sub;
        }
    }
    return r;
}

internal static Test cmpJSONValues⁔(/*this*/ Test r, map<@string, any> want, map<@string, any> have) {
    var (wantType, ok) = want["type"]._<@string>(ᐧ);
    if (!ok) {
        return r.bug("'type' should be a string, but it is a %s", fmtType(want["type"]));
    }

    (var haveType, ok) = have["type"]._<@string>(ᐧ);
    if (!ok) {
        return r.fail("Malformed output from your encoder: 'type' is not a string: %s", fmtType(have["type"]));
    }

    if (wantType == "integer"u8 && r.IntAsFloat) {
        wantType = "float";
    }

    if (wantType != haveType) {
        return r.valMismatch(wantType, haveType, want, have);
    }

    if (wantType == "array"u8) {
        return r.cmpJSONArrays(want, have);
    }

    (var wantVal, ok) = want["value"]._<@string>(ᐧ);
    if (!ok) {
        var evalᴛ1 = fmtType(want["value"]);
        return r.bug("'value' %v should be a string, but it is a %s", want["value"], evalᴛ1);
    }

    (var haveVal, ok) = have["value"]._<@string>(ᐧ);
    if (!ok) {
        return r.fail("Malformed output from your encoder: %s is not a string", fmtType(have["value"]));
    }

    switch (ᐧ) {
    case {} when wantType == "float"u8: {
        return r.cmpFloats(wantVal, haveVal);
    }
    case {} when wantType == "datetime"u8 || wantType == "datetime-local"u8 || wantType == "date-local"u8 || wantType == "time-local"u8: {
        return r.cmpAsDatetimes(wantType, wantVal, haveVal);
    }
    default: {
        if (wantType == "bool"u8) {
            (wantVal, haveVal) = (strings.ToLower(wantVal), strings.ToLower(haveVal));
        }
        return r.cmpAsStrings(wantVal, haveVal);
    }}

}

internal static Test cmpAsStrings⁔(/*this*/ Test r, @string want, @string have) {
    if (want != have) {
        return r.fail("Values for key %q don't match:\n"u8 + "  Expected:     %s\n"u8 + "  Your encoder: %s"u8,
            r.Key, want, have);
    }
    return r;
}

internal static Test cmpFloats⁔(/*this*/ Test r, @string want, @string have) {
    (want, have) = (strings.ToLower(want), strings.ToLower(have));
    if (strings.HasSuffix(want, "nan") || strings.HasSuffix(have, "nan")) {
        @string wantΔ1 = strings.TrimLeft(want, "-+");
        @string haveΔ1 = strings.TrimLeft(have, "-+");
        if (wantΔ1 != haveΔ1) {
            return r.fail("Values for key %q don't match:\n"u8 + "  Expected:     %v\n"u8 + "  Your encoder: %v"u8,
                r.Key, wantΔ1, haveΔ1);
        }
        return r;
    }

    var (wantF, err) = strconv.ParseFloat(want, 64);
    if (err != nil) {
        return r.bug("Could not read %q as a float value for key %q", want, r.Key);
    }

    (var haveF, err) = strconv.ParseFloat(have, 64);
    if (err != nil) {
        return r.fail("Malformed output from your encoder: key %q is not a float: %q", r.Key, have);
    }

    if (wantF != haveF) {
        return r.fail("Values for key %q don't match:\n"u8 + "  Expected:     %v\n"u8 + "  Your encoder: %v"u8,
            r.Key, wantF, haveF);
    }
    return r;
}

internal static ж<strings.Replacer> datetimeRepl = strings.NewReplacer(
    " ", "T",
    "t", "T",
    "z", "Z");

internal static map<@string, @string> layouts = new map<@string, @string>{
    ["datetime"] = time.RFC3339Nano,
    ["datetime-local"] = "2006-01-02T15:04:05.999999999",
    ["date-local"] = "2006-01-02",
    ["time-local"] = "15:04:05"
};

internal static Test cmpAsDatetimes⁔(/*this*/ Test r, @string kind, @string want, @string have) {
    var (layout, ok) = layouts[kind, ꟷ];
    if (!ok) {
        throw panic("should never happen");
    }

    var (wantT, err) = time.Parse(layout, datetimeRepl.Replace(want));
    if (err != nil) {
        return r.bug("Could not read %q as a datetime value for key %q", want, r.Key);
    }

    (var haveT, err) = time.Parse(layout, datetimeRepl.Replace(want));
    if (err != nil) {
        return r.fail("Malformed output from your encoder: key %q is not a datetime: %q", r.Key, have);
    }
    if (!wantT.Equal(haveT)) {
        return r.fail("Values for key %q don't match:\n"u8 + "  Expected:     %v\n"u8 + "  Your encoder: %v"u8,
            r.Key, wantT, haveT);
    }
    return r;
}

internal static Test kjoin⁔(/*this*/ Test r, @string key) {
    if (len(r.Key) == 0) {
        r.Key = key;
    } else {
        r.Key += "."u8 + key;
    }
    return r;
}

internal static bool isValue(map<@string, any> m) {
    if (len(m) != 2) {
        return false;
    }
    if (m["type", ꟷ] is not (_, true)) {
        return false;
    }
    if (m["value", ꟷ] is not (_, true)) {
        return false;
    }
    return true;
}

internal static Test mismatch⁔(/*this*/ Test r, @string wantType, any want, any have) {
    return r.fail("Key %[1]q (type %[2]q):\n"u8 + "  Expected:     %s\n"u8 + "  Your encoder: %s"u8,
        r.Key, wantType, fmtHashV(have), fmtType(have));
}

internal static Test valMismatch⁔(/*this*/ Test r, @string wantType, @string haveType, any want, any have) {
    return r.fail("Key %q is not %q but %q:\n"u8 + "  Expected:     %s\n"u8 + "  Your encoder: %s"u8,
        r.Key, wantType, haveType, fmtHashV(want), fmtHashV(have));
}

} // end tomltest_package
