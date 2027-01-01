global using DecodeHookFunc = object;

namespace go.github.com.go_viper.mapstructure.v2;

using json = go.encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using errors = go.github.com.go_viper.mapstructure.v2.@internal.errors_package;
using go.encoding;
using go.github.com.go_viper.mapstructure.v2.@internal;

partial class mapstructure_package {

public delegate (any, error) DecodeHookFuncType(reflect.Type _Δp0, reflect.Type _Δp1, any _Δp2);

public delegate (any, error) DecodeHookFuncKind(reflect.Kind _Δp0, reflect.Kind _Δp1, any _Δp2);

public delegate (any, error) DecodeHookFuncValue(reflect.Value from, reflect.Value to);

partial interface Unmarshaler {
    error UnmarshalMapstructure(any _);
}

partial struct DecoderConfig {
    public DecodeHookFunc DecodeHook;
    public bool ErrorUnused;
    public bool ErrorUnset;
    public bool AllowUnsetPointer;
    public bool ZeroFields;
    public bool WeaklyTypedInput;
    public bool Squash;
    public bool Deep;
    public ж<Metadata> Metadata;
    public any Result;
    public @string TagName;
    public @string RootName;
    public @string SquashTagOption;
    public bool IgnoreUntaggedFields;
    public Func<@string, @string, bool> MatchName;
    public bool DecodeNil;
    public Func<@string, @string> MapFieldName;
    public bool DisableUnmarshaler;
}

partial struct Decoder {
    internal ж<DecoderConfig> config;
    internal Func<reflect.Value, reflect.Value, (any, error)> cachedDecodeHook;
}

partial struct Metadata {
    public slice<@string> Keys;
    public slice<@string> Unused;
    public slice<@string> Unset;
}

public static error Decode(any input, any output) {
    var config = Ꮡ(new DecoderConfig(
        Metadata: nil,
        Result: output
    ));

    var (decoder, err) = NewDecoder(config);
    if (err != nil) {
        return err;
    }

    return decoder.Decode(input);
}

public static error WeakDecode(any input, any output) {
    var config = Ꮡ(new DecoderConfig(
        Metadata: nil,
        Result: output,
        WeaklyTypedInput: true
    ));

    var (decoder, err) = NewDecoder(config);
    if (err != nil) {
        return err;
    }

    return decoder.Decode(input);
}

public static error DecodeMetadata(any input, any output, ж<Metadata> metadata) {
    var config = Ꮡ(new DecoderConfig(
        Metadata: metadata,
        Result: output
    ));

    var (decoder, err) = NewDecoder(config);
    if (err != nil) {
        return err;
    }

    return decoder.Decode(input);
}

public static error WeakDecodeMetadata(any input, any output, ж<Metadata> metadata) {
    var config = Ꮡ(new DecoderConfig(
        Metadata: metadata,
        Result: output,
        WeaklyTypedInput: true
    ));

    var (decoder, err) = NewDecoder(config);
    if (err != nil) {
        return err;
    }

    return decoder.Decode(input);
}

public static (ж<Decoder>, error) NewDecoder(ж<DecoderConfig> Ꮡconfig) {
    ref var config = ref Ꮡconfig.DerefOrNull();

    var val = reflect.ValueOf(config.Result);
    if (val.Kind() != reflect.Pointer) {
        return (default, errors.New("result must be a pointer"));
    }

    val = val.Elem();
    if (!val.CanAddr()) {
        return (default, errors.New("result must be addressable (a pointer)"));
    }

    if (config.Metadata != nil) {
        if (config.Metadata.Keys == nil) {
            config.Metadata.Keys = new slice<@string>(0);
        }

        if (config.Metadata.Unused == nil) {
            config.Metadata.Unused = new slice<@string>(0);
        }

        if (config.Metadata.Unset == nil) {
            config.Metadata.Unset = new slice<@string>(0);
        }
    }

    if (config.TagName == ""u8) {
        config.TagName = "mapstructure";
    }

    if (config.SquashTagOption == ""u8) {
        config.SquashTagOption = "squash";
    }

    if (config.MatchName == nil) {
        config.MatchName = strings.EqualFold;
    }

    if (config.MapFieldName == nil) {
        config.MapFieldName = [GoFunc("NewDecoder.func1")] @string (@string s) => s;
    }

    var result = Ꮡ(new Decoder(
        config: Ꮡconfig
    ));
    if (config.DecodeHook != nil) {
        result.cachedDecodeHook = cachedDecodeHook(config.DecodeHook);
    }

    return (result, default);
}

internal partial interface Decode_joinedErr /*dyn*/ {
    slice<error> Unwrap();
}

internal static error Decode⁔(/*this*/ ref Decoder d, any input) {
    var evalᴛ1 = reflect.ValueOf(d.config.Result);
    var evalᴛ2 = evalᴛ1.Elem();
    var err = d.decode(d.config.RootName, input, evalᴛ2);

    ref var joinedErr = ref heap<Decode_joinedErr>(out var ᏑjoinedErr);
    if (errors.As(err, ᏑjoinedErr)) {
        return fmt.Errorf("decoding failed due to the following error(s):\n\n%w"u8, err);
    }

    return err;
}

internal static bool isNil(any input) {
    if (input == nil) {
        return true;
    }
    var val = reflect.ValueOf(input);
    return val.Kind() == reflect.Pointer && val.IsNil();
}

internal static error decode⁔(/*this*/ ref Decoder d, @string name, any input, reflect.Value outVal) {
    reflect.Value inputVal = reflect.ValueOf(input);
    reflect.Kind outputKind = getKind(outVal);
    bool decodeNil = d.config.DecodeNil && d.cachedDecodeHook != nil;
    if (isNil(input)) {
        input = default;
    }
    if (input == nil) {
        if (d.config.ZeroFields) {
            outVal.Set(reflect.Zero(outVal.Type()));

            if (d.config.Metadata != nil && name != ""u8) {
                d.config.Metadata.Keys = append(d.config.Metadata.Keys, name);
            }
        }
        if (!decodeNil) {
            return default;
        }
    }
    if (!inputVal.IsValid()) {
        if (!decodeNil) {
            outVal.Set(reflect.Zero(outVal.Type()));
            if (d.config.Metadata != nil && name != ""u8) {
                d.config.Metadata.Keys = append(d.config.Metadata.Keys, name);
            }
            return default;
        }
        switch (outputKind) {
        case var ᴛ when ᴛ == reflect.Struct || ᴛ == reflect.Map: {
            map<@string, any> mapVal = default;
            inputVal = reflect.ValueOf(mapVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Array: {
            slice<any> sliceVal = default;
            inputVal = reflect.ValueOf(sliceVal);
            break;
        }
        default: {
            inputVal = reflect.Zero(outVal.Type());
            break;
        }}

    }

    if (d.cachedDecodeHook != nil) {
        error errΔ1 = default;
        (input, errΔ1) = d.cachedDecodeHook(inputVal, outVal);
        if (errΔ1 != nil) {
            return new DecodeErrorжerror(newDecodeError(name, errΔ1));
        }
    }
    if (isNil(input)) {
        return default;
    }

    error err = default;
    var addMetaKey = true;

    var unmarshaled = false;
    if (!d.config.DisableUnmarshaler) {
        var (unmarshaler, ok) = getUnmarshaler(outVal); if (ok) {
            err = unmarshaler.UnmarshalMapstructure(input); if (err != nil) {
                err = new DecodeErrorжerror(newDecodeError(name, err));
            }
            unmarshaled = true;
        }
    }

    if (!unmarshaled) {
        switch (outputKind) {
        case var ᴛ when ᴛ == reflect.Bool: {
            err = d.decodeBool(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Interface: {
            err = d.decodeBasic(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.String: {
            err = d.decodeString(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Int: {
            err = d.decodeInt(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Uint: {
            err = d.decodeUint(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Float32: {
            err = d.decodeFloat(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Complex64: {
            err = d.decodeComplex(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Struct: {
            err = d.decodeStruct(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Map: {
            err = d.decodeMap(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Pointer: {
            (addMetaKey, err) = d.decodePtr(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Slice: {
            err = d.decodeSlice(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Array: {
            err = d.decodeArray(name, input, outVal);
            break;
        }
        case var ᴛ when ᴛ == reflect.Func: {
            err = d.decodeFunc(name, input, outVal);
            break;
        }
        default: {
            return new DecodeErrorжerror(newDecodeError(name, fmt.Errorf("unsupported type: %s"u8, outputKind)));
        }}

    }

    if (addMetaKey && d.config.Metadata != nil && name != ""u8) {
        d.config.Metadata.Keys = append(d.config.Metadata.Keys, name);
    }

    return err;
}

internal static partial error decodeBasic⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    if (val.IsValid() && val.Elem().IsValid()) {
        var elem = val.Elem();

        var copied = false;
        if (!elem.CanAddr()) {
            copied = true;

            var copy = reflect.New(elem.Type());

            copy.Elem().Set(elem);

            elem = copy;
        }

        var err = d.decode(name, data, elem); if (err != nil || !copied) {
            return err;
        }

        val.Set(elem.Elem());
        return default;
    }

    var dataVal = reflect.ValueOf(data);

    if (dataVal.Kind() == reflect.Pointer && AreEqual(dataVal.Type().Elem(), val.Type())) {
        dataVal = reflect.Indirect(dataVal);
    }

    if (!dataVal.IsValid()) {
        dataVal = reflect.Zero(val.Type());
    }

    var dataValType = dataVal.Type();
    if (!dataValType.AssignableTo(val.Type())) {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }

    val.Set(dataVal);
    return default;
}

internal static error decodeString⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);

    var converted = true;
    switch (ᐧ) {
    case {} when dataKind == reflect.String: {
        val.SetString(dataVal.String());
        break;
    }
    case {} when dataKind == reflect.Bool && d.config.WeaklyTypedInput: {
        if (dataVal.Bool()) {
            val.SetString("1");
        } else {
            val.SetString("0");
        }
        break;
    }
    case {} when dataKind == reflect.Int && d.config.WeaklyTypedInput: {
        val.SetString(strconv.FormatInt(dataVal.Int(), 10));
        break;
    }
    case {} when dataKind == reflect.Uint && d.config.WeaklyTypedInput: {
        val.SetString(strconv.FormatUint(dataVal.Uint(), 10));
        break;
    }
    case {} when dataKind == reflect.Float32 && d.config.WeaklyTypedInput: {
        val.SetString(strconv.FormatFloat(dataVal.Float(), (byte)'f', -1, 64));
        break;
    }
    case {} when (dataKind == reflect.Slice && d.config.WeaklyTypedInput) || (dataKind == reflect.Array && d.config.WeaklyTypedInput): {
        var dataType = dataVal.Type();
        reflect.Kind elemKind = dataType.Elem().Kind();
        switch (elemKind) {
        case var ᴛ when ᴛ == reflect.Uint8: {
            slice<uint8> uints = default;
            if (dataKind == reflect.Array) {
                uints = new slice<uint8>(dataVal.Len());
                foreach (var i in range(len(uints))) {
                    uints[i] = (uint8)dataVal.Index(i).Uint();
                }
            } else {
                uints = dataVal.Bytes();
            }
            val.SetString((@string)uints);
            break;
        }
        default: {
            converted = false;
            break;
        }}

        break;
    }
    default: {
        converted = false;
        break;
    }}

    if (!converted) {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }

    return default;
}

internal static error decodeInt⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);
    var dataType = dataVal.Type();

    switch (ᐧ) {
    case {} when dataKind == reflect.Int: {
        val.SetInt(dataVal.Int());
        break;
    }
    case {} when dataKind == reflect.Uint: {
        val.SetInt((int64)dataVal.Uint());
        break;
    }
    case {} when dataKind == reflect.Float32: {
        val.SetInt(trunc<int64>(dataVal.Float()));
        break;
    }
    case {} when dataKind == reflect.Bool && d.config.WeaklyTypedInput: {
        if (dataVal.Bool()) {
            val.SetInt(1);
        } else {
            val.SetInt(0);
        }
        break;
    }
    case {} when dataKind == reflect.String && d.config.WeaklyTypedInput: {
        @string str = dataVal.String();
        if (str == ""u8) {
            str = "0";
        }

        var (i, err) = strconv.ParseInt(str, 0, val.Type().Bits());
        if (err == nil) {
            val.SetInt(i);
        } else {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: wrapStrconvNumError(err)
            )))));
        }
        break;
    }
    case {} when dataType.PkgPath() == "encoding/json"u8 && dataType.Name() == "Number"u8: {
        json.Number jn = dataVal.Interface()._<json.Number>();
        var (i, err) = jn.Int64();
        if (err != nil) {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: err
            )))));
        }
        val.SetInt(i);
        break;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }}

    return default;
}

internal static error decodeUint⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);
    var dataType = dataVal.Type();

    switch (ᐧ) {
    case {} when dataKind == reflect.Int: {
        var i = dataVal.Int();
        if (i < 0 && !d.config.WeaklyTypedInput) {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: fmt.Errorf("%d overflows uint"u8, i)
            )))));
        }
        val.SetUint((uint64)i);
        break;
    }
    case {} when dataKind == reflect.Uint: {
        val.SetUint(dataVal.Uint());
        break;
    }
    case {} when dataKind == reflect.Float32: {
        var f = dataVal.Float();
        if (f < 0D && !d.config.WeaklyTypedInput) {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: fmt.Errorf("%f overflows uint"u8, f)
            )))));
        }
        val.SetUint(trunc<uint64>(f));
        break;
    }
    case {} when dataKind == reflect.Bool && d.config.WeaklyTypedInput: {
        if (dataVal.Bool()) {
            val.SetUint(1);
        } else {
            val.SetUint(0);
        }
        break;
    }
    case {} when dataKind == reflect.String && d.config.WeaklyTypedInput: {
        @string str = dataVal.String();
        if (str == ""u8) {
            str = "0";
        }

        var (i, err) = strconv.ParseUint(str, 0, val.Type().Bits());
        if (err == nil) {
            val.SetUint(i);
        } else {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: wrapStrconvNumError(err)
            )))));
        }
        break;
    }
    case {} when dataType.PkgPath() == "encoding/json"u8 && dataType.Name() == "Number"u8: {
        json.Number jn = dataVal.Interface()._<json.Number>();
        var (i, err) = strconv.ParseUint((@string)jn, 0, 64);
        if (err != nil) {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: wrapStrconvNumError(err)
            )))));
        }
        val.SetUint(i);
        break;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }}

    return default;
}

internal static error decodeBool⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);

    switch (ᐧ) {
    case {} when dataKind == reflect.Bool: {
        val.SetBool(dataVal.Bool());
        break;
    }
    case {} when dataKind == reflect.Int && d.config.WeaklyTypedInput: {
        val.SetBool(dataVal.Int() != 0);
        break;
    }
    case {} when dataKind == reflect.Uint && d.config.WeaklyTypedInput: {
        val.SetBool(dataVal.Uint() != 0);
        break;
    }
    case {} when dataKind == reflect.Float32 && d.config.WeaklyTypedInput: {
        val.SetBool(dataVal.Float() != 0D);
        break;
    }
    case {} when dataKind == reflect.String && d.config.WeaklyTypedInput: {
        var (b, err) = strconv.ParseBool(dataVal.String());
        if (err == nil) {
            val.SetBool(b);
        } else if (dataVal.String() == ""u8) {
            val.SetBool(false);
        } else {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: wrapStrconvNumError(err)
            )))));
        }
        break;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }}

    return default;
}

internal static error decodeFloat⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);
    var dataType = dataVal.Type();

    switch (ᐧ) {
    case {} when dataKind == reflect.Int: {
        val.SetFloat((float64)dataVal.Int());
        break;
    }
    case {} when dataKind == reflect.Uint: {
        val.SetFloat((float64)dataVal.Uint());
        break;
    }
    case {} when dataKind == reflect.Float32: {
        val.SetFloat(dataVal.Float());
        break;
    }
    case {} when dataKind == reflect.Bool && d.config.WeaklyTypedInput: {
        if (dataVal.Bool()) {
            val.SetFloat(1D);
        } else {
            val.SetFloat(0D);
        }
        break;
    }
    case {} when dataKind == reflect.String && d.config.WeaklyTypedInput: {
        @string str = dataVal.String();
        if (str == ""u8) {
            str = "0";
        }

        var (f, err) = strconv.ParseFloat(str, val.Type().Bits());
        if (err == nil) {
            val.SetFloat(f);
        } else {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: wrapStrconvNumError(err)
            )))));
        }
        break;
    }
    case {} when dataType.PkgPath() == "encoding/json"u8 && dataType.Name() == "Number"u8: {
        json.Number jn = dataVal.Interface()._<json.Number>();
        var (i, err) = jn.Float64();
        if (err != nil) {
            return new DecodeErrorжerror(newDecodeError(name, new ParseErrorжerror(Ꮡ(new ParseError(
                Expected: val,
                Value: data,
                Err: err
            )))));
        }
        val.SetFloat(i);
        break;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }}

    return default;
}

internal static error decodeComplex⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataKind = getKind(dataVal);

    switch (ᐧ) {
    case {} when dataKind == reflect.Complex64: {
        val.SetComplex(dataVal.Complex());
        break;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }}

    return default;
}

internal static error decodeMap⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var valType = val.Type();
    var valKeyType = valType.Key();
    var valElemType = valType.Elem();

    var valMap = val;

    if (valMap.IsNil() || d.config.ZeroFields) {
        var mapType = reflect.MapOf(valKeyType, valElemType);
        valMap = reflect.MakeMap(mapType);
    }

    var dataVal = reflect.ValueOf(data);

    while (dataVal.Kind() == reflect.Pointer) {
        dataVal = reflect.Indirect(dataVal);
    }

    var exprᴛ1 = dataVal.Kind();
    var matchᴛ1 = false;
    if (exprᴛ1 == reflect.Map) { matchᴛ1 = true;
        return d.decodeMapFromMap(name, dataVal, val, valMap);
    }
    if (exprᴛ1 == reflect.Struct) { matchᴛ1 = true;
        return d.decodeMapFromStruct(name, dataVal, val, valMap);
    }
    if (exprᴛ1 == reflect.Array || exprᴛ1 == reflect.Slice) { matchᴛ1 = true;
        if (d.config.WeaklyTypedInput) {
            return d.decodeMapFromSlice(name, dataVal, val, valMap);
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1) { /* default: */
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }
    return default;

}

internal static error decodeMapFromSlice⁔(/*this*/ ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) {
    if (dataVal.Len() == 0) {
        val.Set(valMap);
        return default;
    }

    for (nint i = 0; i < dataVal.Len(); i++) {
        var currentVal = val;
        if (d.config.ZeroFields) {
            currentVal = reflect.New(val.Type()).Elem();
            currentVal.Set(val);
        }

        var err = d.decode(
            name + "["u8 + strconv.Itoa(i) + "]"u8,
            dataVal.Index(i).Interface(), currentVal);
        if (d.config.ZeroFields) {
            foreach (var (_, key) in range(currentVal.MapKeys())) {
                valMap.SetMapIndex(key, currentVal.MapIndex(key));
            }
            val.Set(valMap);
        }
        if (err != nil) {
            return err;
        }
    }

    return default;
}

internal static error decodeMapFromMap⁔(/*this*/ ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) {
    var errsᴷ = new stackAppend<error>();

    var valType = val.Type();
    var valKeyType = valType.Key();
    var valElemType = valType.Elem();

    slice<error> errs = default;

    if (dataVal.Len() == 0) {
        if (dataVal.IsNil()) {
            if (!val.IsNil()) {
                val.Set(reflect.Zero(valType));
            }
        } else {
            val.Set(valMap);
        }

        return default;
    }

    foreach (var (_, k) in range(dataVal.MapKeys())) {
        @string fieldName = name + "["u8 + k.String() + "]"u8;

        var currentKey = reflect.Indirect(reflect.New(valKeyType));
        {
            var err = d.decode(fieldName, k.Interface(), currentKey); if (err != nil) {
                errs = append(errsᴷ, errs, err);
                continue;
            }
        }

        var v = dataVal.MapIndex(k).Interface();
        var currentVal = reflect.Indirect(reflect.New(valElemType));
        {
            var err = d.decode(fieldName, v, currentVal); if (err != nil) {
                errs = append(errs, err);
                continue;
            }
        }

        valMap.SetMapIndex(currentKey, currentVal);
    }

    val.Set(valMap);

    return errors.Join(errs.ꓸꓸꓸ);
}

internal static error decodeMapFromStruct⁔(/*this*/ ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val, reflect.Value valMap) {
    var typ = dataVal.Type();
    for (nint i = 0; i < typ.NumField(); i++) {
        var f = typ.Field(i);
        if (f.PkgPath != ""u8) {
            continue;
        }

        var fieldValue = dataVal.Field(i);
        if (!fieldValue.Type().AssignableTo(valMap.Type().Elem())) {
            return new DecodeErrorжerror(newDecodeError(
                name + "."u8 + f.Name,
                fmt.Errorf("cannot assign type %q to map value field of type %q"u8, fieldValue.Type(), valMap.Type().Elem())));
        }

        var (tagValue, _) = getTagValue(f, d.config.TagName);
        @string keyName = d.config.MapFieldName(f.Name);

        if (tagValue == ""u8 && d.config.IgnoreUntaggedFields) {
            continue;
        }

        var squash = d.config.Squash && fieldValue.Kind() == reflect.Struct && f.Anonymous;

        var deep = d.config.Deep;

        var v = dereferencePtrToStructIfNeeded(fieldValue, d.config.TagName);

        nint index = strings.Index(tagValue, ","); if (index != -1) {
            if (tagValue.slice(0, index) == "-") {
                continue;
            }
            if (strings.Contains(tagValue.slice(index + 1), "omitempty") && isEmptyValue(v)) {
                continue;
            }

            if (strings.Contains(tagValue.slice(index + 1), "omitzero") && fieldValue.IsZero()) {
                continue;
            }

            squash = squash || strings.Contains(tagValue.slice(index + 1), d.config.SquashTagOption);
            if (squash) {
                if (v.Kind() == reflect.Pointer && v.Elem().Kind() == reflect.Struct) {
                    v = v.Elem();
                }

                if (v.Kind() != reflect.Struct) {
                    return new DecodeErrorжerror(newDecodeError(
                        name + "."u8 + f.Name,
                        fmt.Errorf("cannot squash non-struct type %q"u8, v.Type())));
                }
            } else {
                if (strings.Contains(tagValue.slice(index + 1), "remain")) {
                    if (v.Kind() != reflect.Map) {
                        return new DecodeErrorжerror(newDecodeError(
                            name + "."u8 + f.Name,
                            fmt.Errorf("error remain-tag field with invalid type: %q"u8, v.Type())));
                    }

                    var ptr = v.MapRange();
                    while (ptr.Next()) {
                        valMap.SetMapIndex(ptr.Key(), ptr.Value());
                    }
                    continue;
                }
            }

            deep = deep || strings.Contains(tagValue.slice(index + 1), "deep");

            @string keyNameTagValue = tagValue.slice(0, index); if (keyNameTagValue != ""u8) {
                keyName = keyNameTagValue;
            }
        } else if (len(tagValue) > 0) {
            if (tagValue == "-"u8) {
                continue;
            }
            keyName = tagValue;
        }

        var exprᴛ1 = v.Kind();
        var matchᴛ1 = false;
        if (exprᴛ1 == reflect.Struct) { matchᴛ1 = true;
            var x = reflect.New(v.Type());
            x.Elem().Set(v);

            var vType = valMap.Type();
            var vKeyType = vType.Key();
            var vElemType = vType.Elem();
            var mType = reflect.MapOf(vKeyType, vElemType);
            var vMap = reflect.MakeMap(mType);

            var addrVal = reflect.New(vMap.Type());
            reflect.Indirect(addrVal).Set(vMap);

            var err = d.decode(keyName, x.Interface(), reflect.Indirect(addrVal));
            if (err != nil) {
                return err;
            }

            vMap = reflect.Indirect(addrVal);

            if (squash) {
                foreach (var (_, k) in range(vMap.MapKeys())) {
                    valMap.SetMapIndex(k, vMap.MapIndex(k));
                }
            } else {
                valMap.SetMapIndex(reflect.ValueOf(keyName), vMap);
            }
        }
        else if (exprᴛ1 == reflect.Slice) { matchᴛ1 = true;
            do {
                if (deep) {
                    reflect.Type childType = default;
                    switch (v.Type().Elem().Kind()) {
                    case var ᴛ when ᴛ == reflect.Struct: {
                        childType = reflect.TypeOf(new map<@string, any>{});
                        break;
                    }
                    default: {
                        childType = v.Type().Elem();
                        break;
                    }}

                    var sType = reflect.SliceOf(childType);

                    var addrVal = reflect.New(sType);

                    var vSlice = reflect.MakeSlice(sType, v.Len(), v.Cap());

                    if (v.Len() > 0) {
                        reflect.Indirect(addrVal).Set(vSlice);

                        var err = d.decode(keyName, v.Interface(), reflect.Indirect(addrVal));
                        if (err != nil) {
                            return err;
                        }
                    }

                    vSlice = reflect.Indirect(addrVal);

                    valMap.SetMapIndex(reflect.ValueOf(keyName), vSlice);

                    break;
                }
                fallthrough = true;
            } while (false);
        }
        if (fallthrough || !matchᴛ1) { /* default: */
            valMap.SetMapIndex(reflect.ValueOf(keyName), v);
        }

    }

    if (val.CanAddr()) {
        val.Set(valMap);
    }

    return default;
}

internal static (bool, error) decodePtr⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var isNil = data == nil;
    if (!isNil) {
        var v = reflect.Indirect(reflect.ValueOf(data));
        switch (v.Kind()) {
        case var ᴛ when ᴛ == reflect.Chan || ᴛ == reflect.Func || ᴛ == reflect.Interface || ᴛ == reflect.Map || ᴛ == reflect.Pointer || ᴛ == reflect.Slice: {
            isNil = v.IsNil();
            break;
        }}

    }
    if (isNil) {
        if (!val.IsNil() && val.CanSet()) {
            var nilValue = reflect.New(val.Type()).Elem();
            val.Set(nilValue);
        }

        return (true, default);
    }

    var valType = val.Type();
    var valElemType = valType.Elem();
    if (val.CanSet()) {
        var realVal = val;
        if (realVal.IsNil() || d.config.ZeroFields) {
            realVal = reflect.New(valElemType);
        }

        var err = d.decode(name, data, reflect.Indirect(realVal)); if (err != nil) {
            return (false, err);
        }

        val.Set(realVal);
    } else {
        var err = d.decode(name, data, reflect.Indirect(val)); if (err != nil) {
            return (false, err);
        }
    }
    return (false, default);
}

internal static error decodeFunc⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    if (!AreEqual(val.Type(), dataVal.Type())) {
        return new DecodeErrorжerror(newDecodeError(name, new UnconvertibleTypeErrorжerror(Ꮡ(new UnconvertibleTypeError(
            Expected: val,
            Value: data
        )))));
    }
    val.Set(dataVal);
    return default;
}

internal static error decodeSlice⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var errsᴷ = new stackAppend<error>();

    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataValKind = dataVal.Kind();
    var valType = val.Type();
    var valElemType = valType.Elem();
    var sliceType = reflect.SliceOf(valElemType);

    if (dataValKind != reflect.Array && dataValKind != reflect.Slice) {
        if (d.config.WeaklyTypedInput) {
            switch (ᐧ) {
            case {} when (dataValKind == reflect.Slice) || (dataValKind == reflect.Array): {
                break;
                break;
            }
            case {} when dataValKind == reflect.Map: {
                if (dataVal.Len() == 0) {
                    val.Set(reflect.MakeSlice(sliceType, 0, 0));
                    return default;
                }
                return d.decodeSlice(name, slice<any>([data]), val);
            }
            case {} when dataValKind == reflect.String && valElemType.Kind() == reflect.Uint8: {
                return d.decodeSlice(name, slice<byte>(dataVal.String()), val);
            }
            default: {
                return d.decodeSlice(name, slice<any>([data]), val);
            }}

        }

        return new DecodeErrorжerror(newDecodeError(name,
            fmt.Errorf("source data must be an array or slice, got %s"u8, dataValKind)));
    }

    if (dataValKind != reflect.Array && dataVal.IsNil()) {
        return default;
    }

    var valSlice = val;
    if (valSlice.IsNil() || d.config.ZeroFields) {
        valSlice = reflect.MakeSlice(sliceType, dataVal.Len(), dataVal.Len());
    } else if (valSlice.Len() > dataVal.Len()) {
        valSlice = valSlice.Slice(0, dataVal.Len());
    }

    slice<error> errs = default;

    for (nint i = 0; i < dataVal.Len(); i++) {
        var currentData = dataVal.Index(i).Interface();
        while (valSlice.Len() <= i) {
            valSlice = reflect.Append(valSlice, reflect.Zero(valElemType));
        }
        var currentField = valSlice.Index(i);

        @string fieldName = name + "["u8 + strconv.Itoa(i) + "]"u8;
        var err = d.decode(fieldName, currentData, currentField); if (err != nil) {
            errs = append(errsᴷ, errs, err);
        }
    }

    val.Set(valSlice);

    return errors.Join(errs.ꓸꓸꓸ);
}

internal static error decodeArray⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var errsᴷ = new stackAppend<error>();

    var dataVal = reflect.Indirect(reflect.ValueOf(data));
    reflect.Kind dataValKind = dataVal.Kind();
    var valType = val.Type();
    var valElemType = valType.Elem();
    var arrayType = reflect.ArrayOf(valType.Len(), valElemType);

    var valArray = val;

    if (dataValKind != reflect.Array && dataValKind != reflect.Slice) {
        if (d.config.WeaklyTypedInput) {
            switch (ᐧ) {
            case {} when dataValKind == reflect.Map: {
                if (dataVal.Len() == 0) {
                    val.Set(reflect.Zero(arrayType));
                    return default;
                }
                break;
            }
            default: {
                return d.decodeArray(name, slice<any>([data]), val);
            }}

        }

        return new DecodeErrorжerror(newDecodeError(name,
            fmt.Errorf("source data must be an array or slice, got %s"u8, dataValKind)));
    }
    if (dataVal.Len() > arrayType.Len()) {
        return new DecodeErrorжerror(newDecodeError(name,
            fmt.Errorf("expected source data to have length less or equal to %d, got %d"u8, arrayType.Len(), dataVal.Len())));
    }

    if (isComparable(valArray) && AreEqual(valArray.Interface(), reflect.Zero(valArray.Type()).Interface()) || d.config.ZeroFields) {
        valArray = reflect.New(arrayType).Elem();
    }

    slice<error> errs = default;

    for (nint i = 0; i < dataVal.Len(); i++) {
        var currentData = dataVal.Index(i).Interface();
        var currentField = valArray.Index(i);

        @string fieldName = name + "["u8 + strconv.Itoa(i) + "]"u8;
        var err = d.decode(fieldName, currentData, currentField); if (err != nil) {
            errs = append(errsᴷ, errs, err);
        }
    }

    val.Set(valArray);

    return errors.Join(errs.ꓸꓸꓸ);
}

internal static error decodeStruct⁔(/*this*/ ref Decoder d, @string name, any data, reflect.Value val) {
    var dataVal = reflect.Indirect(reflect.ValueOf(data));

    if (AreEqual(dataVal.Type(), val.Type())) {
        val.Set(dataVal);
        return default;
    }

    reflect.Kind dataValKind = dataVal.Kind();
    switch (dataValKind) {
    case var ᴛ when ᴛ == reflect.Map: {
        return d.decodeStructFromMap(name, dataVal, val);
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        var mapType = reflect.TypeOf((map<@string, any>)default);
        var mval = reflect.MakeMap(mapType);

        var addrVal = reflect.New(mval.Type());

        reflect.Indirect(addrVal).Set(mval);
        var err = d.decodeMapFromStruct(name, dataVal, reflect.Indirect(addrVal), mval); if (err != nil) {
            return err;
        }

        var result = d.decodeStructFromMap(name, reflect.Indirect(addrVal), val);
        return result;
    }
    default: {
        return new DecodeErrorжerror(newDecodeError(name,
            fmt.Errorf("expected a map or struct, got %q"u8, dataValKind)));
    }}

}

internal partial struct decodeStructFromMap_field /*dyn*/ {
    internal reflect.StructField field;
    internal reflect.Value val;
}

internal static error decodeStructFromMap⁔(/*this*/ ref Decoder d, @string name, reflect.Value dataVal, reflect.Value val) {
    var structsᴷ = new stackAppend<reflect.Value>();
    var errsᴷ = new stackAppend<error>();
    var keysᴷ = new stackAppend<@string>();
    var keysᴷΔ1 = new stackAppend<@string>();

    var dataValType = dataVal.Type();
    reflect.Kind kind = dataValType.Key().Kind(); if (kind != reflect.String && kind != reflect.Interface) {
        return new DecodeErrorжerror(newDecodeError(name,
            fmt.Errorf("needs a map with string keys, has %q keys"u8, kind)));
    }

    var dataValKeys = new map<reflect.Value, EmptyStruct>();
    var dataValKeysUnused = new map<any, EmptyStruct>();
    foreach (var (_, dataValKey) in range(dataVal.MapKeys())) {
        dataValKeys[dataValKey] = new EmptyStruct();
        dataValKeysUnused[dataValKey.Interface()] = new EmptyStruct();
    }

    var targetValKeysUnused = new map<any, EmptyStruct>();

    slice<error> errs = default;

    var structs = new slice<reflect.Value>(1, () => new(nil), 5);
    structs[0] = val;

    ж<decodeStructFromMap_field> remainField = default;

    var fields = slice<decodeStructFromMap_field>([]);
    while (len(structs) > 0) {
        var structVal = structs[0];
        structs = structs[1..];

        var structType = structVal.Type();

        for (nint i = 0; i < structType.NumField(); i++) {
            ref var fieldType = ref heap<reflect.StructField>(structType.Field(i), out var ᏑfieldType);
            ref var fieldVal = ref heap<reflect.Value>(structVal.Field(i), out var ᏑfieldVal);
            if (fieldVal.Kind() == reflect.Pointer && fieldVal.Elem().Kind() == reflect.Struct) {
                fieldVal = fieldVal.Elem();
            }

            var squash = d.config.Squash && fieldVal.Kind() == reflect.Struct && fieldType.Anonymous;
            var remain = false;

            var tagParts = getTagParts(fieldType, d.config.TagName);
            if (len(tagParts) == 0) {
                tagParts = [""];
            }
            foreach (var (_, tag) in range(tagParts[1..])) {
                if (tag == d.config.SquashTagOption) {
                    squash = true;
                    break;
                }

                if (tag == "remain"u8) {
                    remain = true;
                    break;
                }
            }

            if (squash) {
                switch (fieldVal.Kind()) {
                case var ᴛ when ᴛ == reflect.Struct: {
                    structs = append(structsᴷ, structs, fieldVal);
                    break;
                }
                case var ᴛ when ᴛ == reflect.Interface: {
                    if (!fieldVal.IsNil()) {
                        structs = append(structs, fieldVal.Elem().Elem());
                    }
                    break;
                }
                case var ᴛ when ᴛ == reflect.Pointer: {
                    if (fieldVal.Type().Elem().Kind() == reflect.Struct) {
                        if (fieldVal.IsNil()) {
                            if (!fieldVal.CanSet()) {
                                errs = append(errsᴷ, errs, (error)(new DecodeErrorжerror(newDecodeError(
                                    name + "."u8 + fieldType.Name,
                                    fmt.Errorf("unsupported type for squash: %s"u8, fieldVal.Kind())))));
                                continue;
                            }
                            fieldVal.Set(reflect.New(fieldVal.Type().Elem()));
                        }
                        structs = append(structs, fieldVal.Elem());
                    } else {
                        errs = append(errs, (error)(new DecodeErrorжerror(newDecodeError(
                            name + "."u8 + fieldType.Name,
                            fmt.Errorf("unsupported type for squashed pointer: %s"u8, fieldVal.Type().Elem().Kind())))));
                    }
                    break;
                }
                default: {
                    errs = append(errs, (error)(new DecodeErrorжerror(newDecodeError(
                        name + "."u8 + fieldType.Name,
                        fmt.Errorf("unsupported type for squash: %s"u8, fieldVal.Kind())))));
                    break;
                }}

                continue;
            }

            if (remain) {
                remainField = Ꮡ(new decodeStructFromMap_field(fieldType, fieldVal));
            } else {
                fields = append(fields, new decodeStructFromMap_field(fieldType, fieldVal));
            }
        }
    }

    foreach (var (_, f) in range(fields)) {
        var (field, fieldValue) = (f.field, f.val);
        @string fieldName = field.Name;

        var (tagValue, _) = getTagValue(field, d.config.TagName);
        if (tagValue == ""u8 && d.config.IgnoreUntaggedFields) {
            continue;
        }
        tagValue = strings.SplitN(tagValue, ",", 2)[0];
        if (tagValue != ""u8) {
            fieldName = tagValue;
        } else {
            fieldName = d.config.MapFieldName(fieldName);
        }

        var rawMapKey = reflect.ValueOf(fieldName);
        var rawMapVal = dataVal.MapIndex(rawMapKey);
        if (!rawMapVal.IsValid()) {
            foreach (var (dataValKey, _) in dataValKeys) {
                var (mK, ok) = dataValKey.Interface()._<@string>(ᐧ);
                if (!ok) {
                    continue;
                }

                if (d.config.MatchName(mK, fieldName)) {
                    rawMapKey = dataValKey;
                    rawMapVal = dataVal.MapIndex(dataValKey);
                    break;
                }
            }

            if (!rawMapVal.IsValid()) {
                if (!(d.config.AllowUnsetPointer && fieldValue.Kind() == reflect.Pointer)) {
                    targetValKeysUnused[fieldName] = new EmptyStruct();
                }
                continue;
            }
        }

        if (!fieldValue.IsValid()) {
            throw panic("field is not valid");
        }

        if (!fieldValue.CanSet()) {
            continue;
        }

        delete(dataValKeysUnused, rawMapKey.Interface());

        if (name != ""u8) {
            fieldName = name + "."u8 + fieldName;
        }

        var err = d.decode(fieldName, rawMapVal.Interface(), fieldValue); if (err != nil) {
            errs = append(errs, err);
        }
    }

    if (remainField != nil && len(dataValKeysUnused) > 0) {
        var remain = new map<any, any>{};
        foreach (var (key, _) in dataValKeysUnused) {
            remain[key] = dataVal.MapIndex(reflect.ValueOf(key)).Interface();
        }

        var err = d.decodeMap(name, remain, remainField.val); if (err != nil) {
            errs = append(errs, err);
        }

        dataValKeysUnused = default;
    }

    if (d.config.ErrorUnused && len(dataValKeysUnused) > 0) {
        var keys = new slice<@string>(0, len(dataValKeysUnused));
        foreach (var (rawKey, _) in dataValKeysUnused) {
            keys = append(keysᴷ, keys, fmt.Sprint(rawKey));
        }
        sort.Strings(keys);

        @string errorName = name;
        if (errorName == ""u8) {
            errorName = val.Type().String();
        }
        errs = append(errs, (error)(new DecodeErrorжerror(newDecodeError(
            errorName,
            fmt.Errorf("has invalid keys: %s"u8, strings.Join(keys, ", "))))));
    }

    if (d.config.ErrorUnset && len(targetValKeysUnused) > 0) {
        var keys = new slice<@string>(0, len(targetValKeysUnused));
        foreach (var (rawKey, _) in targetValKeysUnused) {
            keys = append(keysᴷΔ1, keys, rawKey._<@string>());
        }
        sort.Strings(keys);

        errs = append(errs, (error)(new DecodeErrorжerror(newDecodeError(
            name,
            fmt.Errorf("has unset fields: %s"u8, strings.Join(keys, ", "))))));
    }

    {
        var err = errors.Join(errs.ꓸꓸꓸ); if (err != nil) {
            return err;
        }
    }

    if (d.config.Metadata != nil) {
        foreach (var (rawKey, _) in dataValKeysUnused) {
            @string key = fmt.Sprint(rawKey);
            if (name != ""u8) {
                key = name + "."u8 + key;
            }

            d.config.Metadata.Unused = append(d.config.Metadata.Unused, key);
        }
        foreach (var (rawKey, _) in targetValKeysUnused) {
            @string key = rawKey._<@string>();
            if (name != ""u8) {
                key = name + "."u8 + key;
            }

            d.config.Metadata.Unset = append(d.config.Metadata.Unset, key);
        }
    }

    return default;
}

internal static bool isEmptyValue(reflect.Value v) {
    switch (getKind(v)) {
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Map || ᴛ == reflect.Slice || ᴛ == reflect.String: {
        return v.Len() == 0;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return !v.Bool();
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return v.Int() == 0;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        return v.Uint() == 0;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return v.Float() == 0D;
    }
    case var ᴛ when ᴛ == reflect.Interface || ᴛ == reflect.Pointer: {
        return v.IsNil();
    }}

    return false;
}

internal static reflect.Kind getKind(reflect.Value val) {
    reflect.Kind kind = val.Kind();

    switch (ᐧ) {
    case {} when kind >= reflect.Int && kind <= reflect.Int64: {
        return reflect.Int;
    }
    case {} when kind >= reflect.Uint && kind <= reflect.Uint64: {
        return reflect.Uint;
    }
    case {} when kind >= reflect.Float32 && kind <= reflect.Float64: {
        return reflect.Float32;
    }
    case {} when kind >= reflect.Complex64 && kind <= reflect.Complex128: {
        return reflect.Complex64;
    }
    default: {
        return kind;
    }}

}

internal static bool isStructTypeConvertibleToMap(reflect.Type typ, bool checkMapstructureTags, @string tagName) {
    for (nint i = 0; i < typ.NumField(); i++) {
        var f = typ.Field(i);
        if (f.PkgPath == ""u8 && !checkMapstructureTags) {
            return true;
        }
        if (checkMapstructureTags && hasAnyTag(f, tagName)) {
            return true;
        }
    }
    return false;
}

internal static reflect.Value dereferencePtrToStructIfNeeded(reflect.Value v, @string tagName) {
    if (v.Kind() != reflect.Pointer) {
        return v;
    }

    switch (v.Elem().Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        return v.Elem();
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        var deref = v.Elem();
        var derefT = deref.Type();
        if (isStructTypeConvertibleToMap(derefT, true, tagName)) {
            return deref;
        }
        return v;
    }
    default: {
        return v;
    }}

}

internal static bool hasAnyTag(reflect.StructField field, @string tagName) {
    var (_, ok) = getTagValue(field, tagName);
    return ok;
}

internal static slice<@string> getTagParts(reflect.StructField field, @string tagName) {
    var (tagValue, ok) = getTagValue(field, tagName);
    if (!ok) {
        return default;
    }
    return strings.Split(tagValue, ",");
}

internal static (@string, bool) getTagValue(reflect.StructField field, @string tagName) {
    foreach (var (_, name) in range(splitTagNames(tagName))) {
        @string tag = field.Tag.Get(name); if (tag != ""u8) {
            return (tag, true);
        }
    }
    return ("", false);
}

internal static slice<@string> splitTagNames(@string tagName) {
    if (tagName == ""u8) {
        return ["mapstructure"];
    }
    var parts = strings.Split(tagName, ",");
    var result = new slice<@string>(0, len(parts));

    foreach (var (_, vᴛ1) in range(parts)) {
        var name = vᴛ1;

        name = strings.TrimSpace(name);
        if (name != ""u8) {
            result = append(result, name);
        }
    }

    return result;
}

internal static reflect.Type unmarshalerType = reflect.TypeOf((ж<Unmarshaler>)nil).Elem();

internal static (Unmarshaler, bool) getUnmarshaler(reflect.Value val) {
    if (!val.IsValid()) {
        return (default, false);
    }

    switch (val.Kind()) {
    case var ᴛ when ᴛ == reflect.Pointer || ᴛ == reflect.Interface: {
        if (val.IsNil()) {
            return (default, false);
        }
        break;
    }}

    if (val.CanAddr()) {
        var ptrVal = val.Addr();
        if (ptrVal.Type().NumMethod() > 0 && ptrVal.Type().Implements(unmarshalerType)) {
            return (ptrVal.Interface()._<Unmarshaler>(), true);
        }
    }

    if (val.Type().NumMethod() > 0 && val.CanInterface() && val.Type().Implements(unmarshalerType)) {
        return (val.Interface()._<Unmarshaler>(), true);
    }

    return (default, false);
}

} // end mapstructure_package
