namespace go.github.com.BurntSushi.toml.@internal;

using fmt = fmt_package;
using strconv = strconv_package;
using time = time_package;
using @internal = go.github.com.BurntSushi.toml.internal_package;
using go.github.com.BurntSushi.toml;

partial class tag_package {

public static (any, error) Remove(any typedJson) {
    switch (typedJson.type()) {
    case map<@string, any> v: {
        if (len(v) == 2 && @in("type", v) && @in("value", v)) {
            var (ut, err) = untag(v);
            if (err != nil) {
                return (ut, fmt.Errorf("tag.Remove: %w"u8, err));
            }
            return (ut, default);
        }

        var m = new map<@string, any>(len(v));
        foreach (var (k, v2) in v) {
            error err = default;
            (m[k], err) = Remove(v2);
            if (err != nil) {
                return (default, err);
            }
        }
        return (m, default);
    }
    case slice<any> v: {
        var a = new slice<any>(len(v));
        foreach (var i in range(len(v))) {
            error err = default;
            (a[i], err) = Remove(v[i]);
            if (err != nil) {
                return (default, err);
            }
        }
        return (a, default);
    }}

    return (default, fmt.Errorf("tag.Remove: unrecognized JSON format '%T'"u8, typedJson));
}

internal static bool @in(@string key, map<@string, any> m) {
    var (_, ok) = m[key, ꟷ];
    return ok;
}

internal static (any, error) untag(map<@string, any> typed) {
    @string t = typed["type"]._<@string>();
    @string v = typed["value"]._<@string>();
    switch (ᐧ) {
    case {} when t == "string"u8: {
        return (v, default);
    }
    case {} when t == "integer"u8: {
        var (n, err) = strconv.ParseInt(v, 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf("untag: %w"u8, err));
        }
        return (n, default);
    }
    case {} when t == "float"u8: {
        var (f, err) = strconv.ParseFloat(v, 64);
        if (err != nil) {
            return (default, fmt.Errorf("untag: %w"u8, err));
        }
        return (f, default);
    }
    case {} when t == "datetime"u8: {
        var (ᴛ3, ᴛ4) = parseTime(v, "2006-01-02T15:04:05.999999999Z07:00", nil);
        return (ᴛ3, ᴛ4);
    }
    case {} when t == "datetime-local"u8: {
        var (ᴛ5, ᴛ6) = parseTime(v, "2006-01-02T15:04:05.999999999", @internal.LocalDatetime);
        return (ᴛ5, ᴛ6);
    }
    case {} when t == "date-local"u8: {
        var (ᴛ7, ᴛ8) = parseTime(v, "2006-01-02", @internal.LocalDate);
        return (ᴛ7, ᴛ8);
    }
    case {} when t == "time-local"u8: {
        var (ᴛ9, ᴛ10) = parseTime(v, "15:04:05.999999999", @internal.LocalTime);
        return (ᴛ9, ᴛ10);
    }
    case {} when t == "bool"u8: {
        switch (ᐧ) {
        case {} when v == "true"u8: {
            return (true, default);
        }
        case {} when v == "false"u8: {
            return (false, default);
        }}

        return (default, fmt.Errorf("untag: could not parse %q as a boolean"u8, v));
    }}

    return (default, fmt.Errorf("untag: unrecognized tag type %q"u8, t));
}

internal static (time.Time, error) parseTime(@string v, @string format, ж<time.Location> l) {
    var (t, err) = time.Parse(format, v);
    if (err != nil) {
        return (new time.Time(), fmt.Errorf("could not parse %q as a datetime: %w"u8, v, err));
    }
    if (l != nil) {
        t = t.In(l);
    }
    return (t, default);
}

} // end tag_package
