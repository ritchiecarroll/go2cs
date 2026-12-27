namespace go.github.com.BurntSushi.toml.@internal;

using fmt = fmt_package;
using math = math_package;
using strconv = strconv_package;
using time = time_package;
using @internal = go.github.com.BurntSushi.toml.internal_package;
using go.github.com.BurntSushi.toml;

partial class tag_package {

public static any Add(@string key, any tomlData) {
    switch (tomlData.type()) {
    default: {
        var orig = tomlData;
        throw panic(fmt.Sprintf("Unknown type: %T"u8, tomlData));
        break;
    }
    case map<@string, any> orig: {
        var typed = new map<@string, any>(len(orig));
        foreach (var (k, v) in orig) {
            typed[k] = Add(k, v);
        }
        return typed;
    }
    case slice<map<@string, any>> orig: {
        var typed = new slice<map<@string, any>>(len(orig));
        foreach (var (i, v) in range(orig)) {
            typed[i] = Add("", v)._<map<@string, any>>();
        }
        return typed;
    }
    case slice<any> orig: {
        var typed = new slice<any>(len(orig));
        foreach (var (i, v) in range(orig)) {
            typed[i] = Add("", v);
        }
        return typed;
    }
    case time.Time orig: {
        switch (orig.Location()) {
        default: {
            return tag("datetime", orig.Format("2006-01-02T15:04:05.999999999Z07:00"));
        }
        case var ᴛ when ᴛ == @internal.LocalDatetime: {
            return tag("datetime-local", orig.Format("2006-01-02T15:04:05.999999999"));
        }
        case var ᴛ when ᴛ == @internal.LocalDate: {
            return tag("date-local", orig.Format("2006-01-02"));
        }
        case var ᴛ when ᴛ == @internal.LocalTime: {
            return tag("time-local", orig.Format("15:04:05.999999999"));
        }}

        break;
    }
    case bool orig: {
        return tag("bool", fmt.Sprintf("%v"u8, orig));
    }
    case @string orig: {
        return tag("string", orig);
    }
    case int64 orig: {
        return tag("integer", fmt.Sprintf("%d"u8, orig));
    }
    case float64 orig: {
        switch (ᐧ) {
        case {} when math.IsNaN(orig): {
            return tag("float", "nan");
        }
        case {} when math.IsInf(orig, 1): {
            return tag("float", "inf");
        }
        case {} when math.IsInf(orig, -1): {
            return tag("float", "-inf");
        }
        default: {
            return tag("float", strconv.FormatFloat(orig, (byte)'g', -1, 64));
        }}

        break;
    }}
}

internal static map<@string, any> tag(@string typeName, any data) {
    return new map<@string, any>{
        ["type"] = typeName,
        ["value"] = data
    };
}

} // end tag_package
