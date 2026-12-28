namespace go.github.com.stretchr;

using bytes = bytes_package;
using base64 = encoding.base64_package;
using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using url = net.url_package;
using strconv = strconv_package;
using encoding;
using io = io_package;
using net;

partial class objx_package {

public static readonly @string SignatureSeparator = "_"u8;

internal static @string urlValuesSliceKeySuffix = "[]";

public static readonly @string URLValuesSliceKeySuffixEmpty = ""u8;
public static readonly @string URLValuesSliceKeySuffixArray = "[]"u8;
public static readonly @string URLValuesSliceKeySuffixIndex = "[i]"u8;

public static error SetURLValuesSliceKeySuffix(@string s) {
    if (s == URLValuesSliceKeySuffixEmpty || s == URLValuesSliceKeySuffixArray || s == URLValuesSliceKeySuffixIndex) {
        urlValuesSliceKeySuffix = s;
        return default;
    }

    return errors.New("objx: Invalid URLValuesSliceKeySuffix provided.");
}

internal static (@string, error) JSON⁔(/*this*/ Map m) {
    foreach (var (k, v) in m) {
        m[k] = cleanUp(v);
    }

    var (result, err) = json.Marshal(m);
    if (err != nil) {
        err = errors.New("objx: JSON encode failed with: "u8 + err.Error());
    }
    return ((@string)result, err);
}

internal static slice<any> cleanUpInterfaceArray(slice<any> @in) {
    var result = new slice<any>(len(@in));
    foreach (var (i, v) in range(@in)) {
        result[i] = cleanUp(v);
    }
    return result;
}

internal static Map cleanUpInterfaceMap(map<any, any> @in) {
    var result = new Map(new map<@string, any>{});
    foreach (var (k, v) in @in) {
        result[fmt.Sprintf("%v"u8, k)] = cleanUp(v);
    }
    return result;
}

internal static Map cleanUpStringMap(map<@string, any> @in) {
    var result = new Map(new map<@string, any>{});
    foreach (var (k, v) in @in) {
        result[k] = cleanUp(v);
    }
    return result;
}

internal static slice<Map> cleanUpMSIArray(slice<map<@string, any>> @in) {
    var result = new slice<Map>(len(@in));
    foreach (var (i, v) in range(@in)) {
        result[i] = cleanUpStringMap(v);
    }
    return result;
}

internal static slice<Map> cleanUpMapArray(slice<Map> @in) {
    var result = new slice<Map>(len(@in));
    foreach (var (i, v) in range(@in)) {
        result[i] = cleanUpStringMap(v);
    }
    return result;
}

internal static any cleanUp(any v) {
    switch (v.type()) {
    case slice<any> vΔ1: {
        return cleanUpInterfaceArray(vΔ1);
    }
    case slice<map<@string, any>> vΔ1: {
        return cleanUpMSIArray(vΔ1);
    }
    case map<any, any> vΔ1: {
        return cleanUpInterfaceMap(vΔ1);
    }
    case Map vΔ1: {
        return cleanUpStringMap(vΔ1);
    }
    case slice<Map> vΔ1: {
        return cleanUpMapArray(vΔ1);
    }
    default: {
        var vΔ1 = v;
        return vΔ1;
    }}
}

internal static partial @string MustJSON⁔(/*this*/ Map m) {
    var (result, err) = m.JSON();
    if (err != nil) {
        throw panic(err.Error());
    }
    return result;
}

internal static partial (@string, error) Base64⁔(/*this*/ Map m) {
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);

    var (jsonData, err) = m.JSON();
    if (err != nil) {
        return ("", err);
    }

    var encoder = base64.NewEncoder(base64.StdEncoding, new bytes_BufferжWriter(Ꮡbuf));
    (_, _) = encoder.Write(slice<byte>(jsonData));
    _ = encoder.Close();

    return (Ꮡbuf.String(), default);
}

internal static partial @string MustBase64⁔(/*this*/ Map m) {
    var (result, err) = m.Base64();
    if (err != nil) {
        throw panic(err.Error());
    }
    return result;
}

internal static (@string, error) SignedBase64⁔(/*this*/ Map m, @string key) {
    var (base64, err) = m.Base64();
    if (err != nil) {
        return ("", err);
    }

    @string sig = HashWithKey(base64, key);
    return (base64 + SignatureSeparator + sig, default);
}

internal static partial @string MustSignedBase64⁔(/*this*/ Map m, @string key) {
    var (result, err) = m.SignedBase64(key);
    if (err != nil) {
        throw panic(err.Error());
    }
    return result;
}

internal static url.Values URLValues⁔(/*this*/ Map m) {
    var vals = new url.Values(0);

    m.parseURLValues(m, vals, "");

    return vals;
}

internal static void parseURLValues⁔(/*this*/ Map m, Map queryMap, url.Values vals, @string key) {
    var useSliceIndex = false;
    if (urlValuesSliceKeySuffix == "[i]"u8) {
        useSliceIndex = true;
    }

    foreach (var (k, v) in queryMap) {
        var val = Ꮡ(new Value(data: v));
        switch (ᐧ) {
        case {} when val.IsObjxMap(): {
            if (key == ""u8) {
                m.parseURLValues(val.ObjxMap(), vals, k);
            } else {
                m.parseURLValues(val.ObjxMap(), vals, key + "["u8 + k + "]"u8);
            }
            break;
        }
        case {} when val.IsObjxMapSlice(): {
            @string sliceKey = k;
            if (key != ""u8) {
                sliceKey = key + "["u8 + k + "]"u8;
            }

            if (useSliceIndex) {
                foreach (var (i, sv) in range(val.MustObjxMapSlice())) {
                    @string sk = sliceKey + "["u8 + strconv.FormatInt((int64)i, 10) + "]"u8;
                    m.parseURLValues(sv, vals, sk);
                }
            } else {
                sliceKey = sliceKey + urlValuesSliceKeySuffix;
                foreach (var (_, sv) in range(val.MustObjxMapSlice())) {
                    m.parseURLValues(sv, vals, sliceKey);
                }
            }
            break;
        }
        case {} when val.IsMSISlice(): {
            @string sliceKey = k;
            if (key != ""u8) {
                sliceKey = key + "["u8 + k + "]"u8;
            }

            if (useSliceIndex) {
                foreach (var (i, sv) in range(val.MustMSISlice())) {
                    @string sk = sliceKey + "["u8 + strconv.FormatInt((int64)i, 10) + "]"u8;
                    m.parseURLValues(New(sv), vals, sk);
                }
            } else {
                sliceKey = sliceKey + urlValuesSliceKeySuffix;
                foreach (var (_, sv) in range(val.MustMSISlice())) {
                    m.parseURLValues(New(sv), vals, sliceKey);
                }
            }
            break;
        }
        case {} when (val.IsStrSlice()) || (val.IsBoolSlice()) || (val.IsFloat32Slice()) || (val.IsFloat64Slice()) || (val.IsIntSlice()) || (val.IsInt8Slice()) || (val.IsInt16Slice()) || (val.IsInt32Slice()) || (val.IsInt64Slice()) || (val.IsUintSlice()) || (val.IsUint8Slice()) || (val.IsUint16Slice()) || (val.IsUint32Slice()) || (val.IsUint64Slice()): {
            @string sliceKey = k;
            if (key != ""u8) {
                sliceKey = key + "["u8 + k + "]"u8;
            }

            if (useSliceIndex) {
                foreach (var (i, sv) in range(val.StringSlice())) {
                    @string sk = sliceKey + "["u8 + strconv.FormatInt((int64)i, 10) + "]"u8;
                    vals.Set(sk, sv);
                }
            } else {
                sliceKey = sliceKey + urlValuesSliceKeySuffix;
                vals[sliceKey] = val.StringSlice();
            }
            break;
        }
        default: {
            if (key == ""u8) {
                vals.Set(k, val.String());
            } else {
                vals.Set(key + "["u8 + k + "]"u8, val.String());
            }
            break;
        }}

    }
}

internal static (@string, error) URLQuery⁔(/*this*/ Map m) {
    return (m.URLValues().Encode(), default);
}

} // end objx_package
