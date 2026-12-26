namespace go.github.com.stretchr;

using base64 = encoding.base64_package;
using json = encoding.json_package;
using errors = errors_package;
using ioutil = io.ioutil_package;
using url = net.url_package;
using strings = strings_package;
using encoding;
using io;
using io = io_package;
using net;
using ꓸꓸꓸany = variadic<any>;

partial class objx_package {

partial interface MSIConvertable {
    map<@string, any> MSI();
}

partial struct Map /*map[@string, any]*/;

internal static ж<Value> Value⁔(/*this*/ Map m) {
    return Ꮡ(new Value(data: m));
}

public static readonly ж<Map> ᏑNil = new StaticBox<Map>(New(default));
public static ref Map Nil => ref ((StaticBox<Map>)ᏑNil).ValueSlot;

public static partial Map New(any data) {
    var (_, ok) = data._<map<@string, any>>(ᐧ); if (!ok) {
        var (converter, okΔ1) = data._<MSIConvertable>(ᐧ); if (okΔ1) {
            data = converter.MSI();
        } else {
            return default;
        }
    }
    return (Map)(data._<map<@string, any>>());
}

public static Map MSI(params ꓸꓸꓸany keyAndValuePairsʗp) {
    var keyAndValuePairs = keyAndValuePairsʗp.sslice();

    var newMap = new Map(new map<@string, any>{});
    nint keyAndValuePairsLen = len(keyAndValuePairs);
    if (keyAndValuePairsLen % 2 != 0) {
        return default;
    }
    for (nint i = 0; i < keyAndValuePairsLen; i = i + 2) {
        var key = keyAndValuePairs[i];
        var value = keyAndValuePairs[i + 1];

        var (keyString, keyStringOK) = key._<@string>(ᐧ);
        if (!keyStringOK) {
            return default;
        }
        newMap[keyString] = value;
    }
    return newMap;
}

public static partial Map MustFromJSON(@string jsonString) {
    var (o, err) = FromJSON(jsonString);
    if (err != nil) {
        throw panic("objx: MustFromJSON failed with error: " + err.Error());
    }
    return o;
}

public static partial slice<Map> MustFromJSONSlice(@string jsonString) {
    var (Δslice, err) = FromJSONSlice(jsonString);
    if (err != nil) {
        throw panic("objx: MustFromJSONSlice failed with error: " + err.Error());
    }
    return Δslice;
}

public static (Map, error) FromJSON(@string jsonString) {
    ref var m = ref heap<Map>(out var Ꮡm);
    var err = json.Unmarshal(slice<byte>(jsonString), Ꮡm);
    if (err != nil) {
        return (Nil, err);
    }
    return (m, default);
}

public static (slice<Map>, error) FromJSONSlice(@string jsonString) {
    ref var Δslice = ref heap<slice<Map>>(out var Ꮡslice);
    var err = json.Unmarshal(slice<byte>(jsonString), Ꮡslice);
    if (err != nil) {
        return (default, err);
    }
    return (Δslice, default);
}

public static (Map, error) FromBase64(@string base64String) {
    var evalᴛ1 = strings.NewReader(base64String);
    var decoder = base64.NewDecoder(base64.StdEncoding, new strings_ReaderжReader(evalᴛ1));
    var (decoded, err) = ioutil.ReadAll(decoder);
    if (err != nil) {
        return (default, err);
    }
    return FromJSON((@string)decoded);
}

public static partial Map MustFromBase64(@string base64String) {
    var (result, err) = FromBase64(base64String);
    if (err != nil) {
        throw panic("objx: MustFromBase64 failed with error: " + err.Error());
    }
    return result;
}

public static (Map, error) FromSignedBase64(@string base64String, @string key) {
    var parts = strings.Split(base64String, SignatureSeparator);
    if (len(parts) != 2) {
        return (default, errors.New("objx: Signed base64 string is malformed"));
    }

    @string sig = HashWithKey(parts[0], key);
    if (parts[1] != sig) {
        return (default, errors.New("objx: Signature for base64 data does not match"));
    }
    return FromBase64(parts[0]);
}

public static partial Map MustFromSignedBase64(@string base64String, @string key) {
    var (result, err) = FromSignedBase64(base64String, key);
    if (err != nil) {
        throw panic("objx: MustFromSignedBase64 failed with error: " + err.Error());
    }
    return result;
}

public static (Map, error) FromURLQuery(@string query) {
    var (vals, err) = url.ParseQuery(query);
    if (err != nil) {
        return (default, err);
    }
    var m = new Map(new map<@string, any>{});
    foreach (var (k, valsΔ1) in vals) {
        m[k] = valsΔ1[0];
    }
    return (m, default);
}

public static partial Map MustFromURLQuery(@string query) {
    var (o, err) = FromURLQuery(query);
    if (err != nil) {
        throw panic("objx: MustFromURLQuery failed with error: " + err.Error());
    }
    return o;
}

} // end objx_package
