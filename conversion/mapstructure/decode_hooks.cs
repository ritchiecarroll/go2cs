namespace go.github.com.go_viper.mapstructure.v2;

using encoding = encoding_package;
using errors = errors_package;
using fmt = fmt_package;
using net = net_package;
using netip = go.net.netip_package;
using url = go.net.url_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using go.net;
using ꓸꓸꓸDecodeHookFunc = variadic<DecodeHookFunc>;

partial class mapstructure_package {

internal static any safeInterface(reflect.Value v) {
    if (!v.IsValid()) {
        return default;
    }
    return v.Interface();
}

internal static DecodeHookFunc typedDecodeHook(DecodeHookFunc h) {
    DecodeHookFuncType f1 = default;
    DecodeHookFuncKind f2 = default;
    DecodeHookFuncValue f3 = default;

    var potential = slice<any>([(f1).OrTypedNilFunc(), (f2).OrTypedNilFunc(), (f3).OrTypedNilFunc()]);

    var v = reflect.ValueOf(h);
    var vt = v.Type();
    foreach (var (_, raw) in range(potential)) {
        var pt = reflect.ValueOf(raw).Type();
        if (vt.ConvertibleTo(pt)) {
            return v.Convert(pt).Interface();
        }
    }

    return default;
}

internal static Func<reflect.Value, reflect.Value, (any, error)> cachedDecodeHook(DecodeHookFunc raw) {
    var switchᴛ1 = typedDecodeHook(raw);
    switch (switchᴛ1.type()) {
    case {} Δf when Δf._ᶠ<DecodeHookFuncType>(out var f): {
        return [GoFunc("cachedDecodeHook.func1")] (reflect.Value from, reflect.Value to) => {
            if (!from.IsValid()) {
                return f(reflect.TypeOf((ж<any>)nil).Elem(), to.Type(), default);
            }
            return f(from.Type(), to.Type(), from.Interface());
        };
    }
    case {} Δf when Δf._ᶠ<DecodeHookFuncKind>(out var f): {
        return [GoFunc("cachedDecodeHook.func2")] (reflect.Value from, reflect.Value to) => {
            if (!from.IsValid()) {
                return f(reflect.Invalid, to.Kind(), default);
            }
            return f(from.Kind(), to.Kind(), from.Interface());
        };
    }
    case {} Δf when Δf._ᶠ<DecodeHookFuncValue>(out var f): {
        return [GoFunc("cachedDecodeHook.func3")] (reflect.Value from, reflect.Value to) => f(from, to);
    }
    default: {
        var f = switchᴛ1;
        return [GoFunc("cachedDecodeHook.func4")] (reflect.Value from, reflect.Value to) => (default, errors.New("invalid decode hook signature"));
    }}
}

public static (any, error) DecodeHookExec(DecodeHookFunc raw, reflect.Value from, reflect.Value to) {
    var switchᴛ2 = typedDecodeHook(raw);
    switch (switchᴛ2.type()) {
    case {} Δf when Δf._ᶠ<DecodeHookFuncType>(out var f): {
        if (!from.IsValid()) {
            return f(reflect.TypeOf((ж<any>)nil).Elem(), to.Type(), default);
        }
        return f(from.Type(), to.Type(), from.Interface());
    }
    case {} Δf when Δf._ᶠ<DecodeHookFuncKind>(out var f): {
        if (!from.IsValid()) {
            return f(reflect.Invalid, to.Kind(), default);
        }
        return f(from.Kind(), to.Kind(), from.Interface());
    }
    case {} Δf when Δf._ᶠ<DecodeHookFuncValue>(out var f): {
        return f(from, to);
    }
    default: {
        var f = switchᴛ2;
        return (default, errors.New("invalid decode hook signature"));
    }}
}

public static DecodeHookFunc ComposeDecodeHookFunc(params ꓸꓸꓸDecodeHookFunc fsʗp) {
    var fs = fsʗp.sslice();

    var cached = new slice<Func<reflect.Value, reflect.Value, (any, error)>>(0, len(fs));
    foreach (var (_, f) in range(fs)) {
        var evalᴛ1 = cachedDecodeHook(f);
        cached = append(cached, evalᴛ1);
    }
    var cachedʗ1 = cached;
    return [GoFunc("ComposeDecodeHookFunc.func1")] (any, error) (reflect.Value f, reflect.Value t) => {
        error err = default;
        var data = safeInterface(f);

        var newFrom = f;
        foreach (var (_, c) in range(cachedʗ1)) {
            (data, err) = c(newFrom, t);
            if (err != nil) {
                return (default, err);
            }
            var (v, ok) = data._<reflect.Value>(ᐧ); if (ok) {
                newFrom = v;
            } else if (data != nil) {
                newFrom = reflect.ValueOf(data);
            } else {
                newFrom = new reflect.Value();
            }
        }

        return (data, default);
    };
}

public static DecodeHookFunc OrComposeDecodeHookFunc(params ꓸꓸꓸDecodeHookFunc ffʗp) {
    var ff = ffʗp.sslice();

    var cached = new slice<Func<reflect.Value, reflect.Value, (any, error)>>(0, len(ff));
    foreach (var (_, f) in range(ff)) {
        var evalᴛ1 = cachedDecodeHook(f);
        cached = append(cached, evalᴛ1);
    }
    var cachedʗ1 = cached;
    return [GoFunc("OrComposeDecodeHookFunc.func1")] (any, error) (reflect.Value a, reflect.Value b) => {
        @string allErrs = default;
        any @out = default;
        error err = default;

        foreach (var (_, c) in range(cachedʗ1)) {
            (@out, err) = c(a, b);
            if (err != nil) {
                allErrs += err.Error() + "\n"u8;
                continue;
            }

            return (@out, default);
        }

        return (default, errors.New(allErrs));
    };
}

public static DecodeHookFunc StringToSliceHookFunc(@string sep) {
    return [GoFunc("StringToSliceHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.SliceOf(f))) {
            return (data, default);
        }

        @string raw = reflect.ValueOf(data).String();
        if (raw == ""u8) {
            return (slice<@string>([]), default);
        }

        return (strings.Split(raw, sep), default);
    };
}

public static DecodeHookFunc StringToWeakSliceHookFunc(@string sep) {
    return [GoFunc("StringToWeakSliceHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Slice) {
            return (data, default);
        }

        @string raw = reflect.ValueOf(data).String();
        if (raw == ""u8) {
            return (slice<@string>([]), default);
        }

        return (strings.Split(raw, sep), default);
    };
}

public static DecodeHookFunc StringToTimeDurationHookFunc() {
    return [GoFunc("StringToTimeDurationHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf((time.Duration)5))) {
            return (data, default);
        }

        var (d, err) = time.ParseDuration(reflect.ValueOf(data).String());

        return (d, wrapTimeParseDurationError(err));
    };
}

public static DecodeHookFunc StringToTimeLocationHookFunc() {
    return [GoFunc("StringToTimeLocationHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(time.Local.OrTypedNil()))) {
            return (data, default);
        }
        var (d, err) = time.LoadLocation(reflect.ValueOf(data).String());

        return (d.OrTypedNil(), wrapTimeParseLocationError(err));
    };
}

public static DecodeHookFunc StringToURLHookFunc() {
    return [GoFunc("StringToURLHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(Ꮡ(new url.URL())))) {
            return (data, default);
        }

        var (u, err) = url.Parse(reflect.ValueOf(data).String());

        return (u.OrTypedNil(), wrapUrlError(err));
    };
}

public static DecodeHookFunc StringToIPHookFunc() {
    return [GoFunc("StringToIPHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new net.IP(new byte[]{}.slice())))) {
            return (data, default);
        }

        var ip = net.ParseIP(reflect.ValueOf(data).String());
        if (ip == nil) {
            return (new net.IP(new byte[]{}.slice()), fmt.Errorf("failed parsing ip"u8));
        }

        return (ip, default);
    };
}

public static DecodeHookFunc StringToIPNetHookFunc() {
    return [GoFunc("StringToIPNetHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new net.IPNet()))) {
            return (data, default);
        }

        var (_, netΔ1, err) = net.ParseCIDR(reflect.ValueOf(data).String());
        return (netΔ1.OrTypedNil(), wrapNetParseError(err));
    };
}

public static DecodeHookFunc StringToTimeHookFunc(@string layout) {
    return [GoFunc("StringToTimeHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new time.Time()))) {
            return (data, default);
        }

        var (ti, err) = time.Parse(layout, reflect.ValueOf(data).String());

        return (ti, wrapTimeParseError(err));
    };
}

public static (any, error) WeaklyTypedHook(reflect.Kind f, reflect.Kind t, any data) {
    var dataVal = reflect.ValueOf(data);
    switch (t) {
    case var ᴛ when ᴛ == reflect.String: {
        switch (f) {
        case var ᴛ2 when ᴛ2 == reflect.Bool: {
            if (dataVal.Bool()) {
                return ((@string)"1", default);
            }
            return ((@string)"0", default);
        }
        case var ᴛ2 when ᴛ2 == reflect.Float32 || ᴛ2 == reflect.Float64: {
            return (strconv.FormatFloat(dataVal.Float(), (byte)'f', -1, 64), default);
        }
        case var ᴛ2 when ᴛ2 == reflect.Int || ᴛ2 == reflect.Int8 || ᴛ2 == reflect.Int16 || ᴛ2 == reflect.Int32 || ᴛ2 == reflect.Int64: {
            return (strconv.FormatInt(dataVal.Int(), 10), default);
        }
        case var ᴛ2 when ᴛ2 == reflect.Slice: {
            var dataType = dataVal.Type();
            reflect.Kind elemKind = dataType.Elem().Kind();
            if (elemKind == reflect.Uint8) {
                return ((@string)(dataVal.Interface()._<slice<uint8>>()), default);
            }
            break;
        }
        case var ᴛ2 when ᴛ2 == reflect.Uint || ᴛ2 == reflect.Uint8 || ᴛ2 == reflect.Uint16 || ᴛ2 == reflect.Uint32 || ᴛ2 == reflect.Uint64: {
            return (strconv.FormatUint(dataVal.Uint(), 10), default);
        }}

        break;
    }}

    return (data, default);
}

public static DecodeHookFunc RecursiveStructToMapHookFunc() {
    return [GoFunc("RecursiveStructToMapHookFunc.func1")] (any, error) (reflect.Value f, reflect.Value t) => {
        if (f.Kind() != reflect.Struct) {
            return (f.Interface(), default);
        }

        ref var i = ref heap<any>(out var Ꮡi);

        i = new EmptyStruct();
        if (!AreEqual(t.Type(), reflect.TypeOf(Ꮡi).Elem())) {
            return (f.Interface(), default);
        }

        var m = new map<@string, any>();
        t.Set(reflect.ValueOf(m));

        return (f.Interface(), default);
    };
}

public static DecodeHookFuncType TextUnmarshallerHookFunc() {
    return [GoFunc("TextUnmarshallerHookFunc.func1")] (reflect.Type f, reflect.Type t, any dataʗp) => {
        ref var data = ref heap(dataʗp, out var Ꮡdata);
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        var result = reflect.New(t).Interface();
        var (unmarshaller, ok) = result._<encoding.TextUnmarshaler>(ᐧ);
        if (!ok) {
            return (data, default);
        }
        (var str, ok) = data._<@string>(ᐧ);
        if (!ok) {
            str = reflect.Indirect(reflect.ValueOf(Ꮡdata)).Elem().String();
        }
        var err = unmarshaller.UnmarshalText(slice<byte>(str)); if (err != nil) {
            return (default, err);
        }
        return (result, default);
    };
}

public static DecodeHookFunc StringToNetIPAddrHookFunc() {
    return [GoFunc("StringToNetIPAddrHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new netip.Addr()))) {
            return (data, default);
        }

        var (addr, err) = netip.ParseAddr(reflect.ValueOf(data).String());

        return (addr, wrapNetIPParseAddrError(err));
    };
}

public static DecodeHookFunc StringToNetIPAddrPortHookFunc() {
    return [GoFunc("StringToNetIPAddrPortHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new netip.AddrPort()))) {
            return (data, default);
        }

        var (addrPort, err) = netip.ParseAddrPort(reflect.ValueOf(data).String());

        return (addrPort, wrapNetIPParseAddrPortError(err));
    };
}

public static DecodeHookFunc StringToNetIPPrefixHookFunc() {
    return [GoFunc("StringToNetIPPrefixHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String) {
            return (data, default);
        }
        if (!AreEqual(t, reflect.TypeOf(new netip.Prefix()))) {
            return (data, default);
        }

        var (prefix, err) = netip.ParsePrefix(reflect.ValueOf(data).String());

        return (prefix, wrapNetIPParsePrefixError(err));
    };
}

public static DecodeHookFunc StringToBasicTypeHookFunc() {
    return ComposeDecodeHookFunc(
        StringToInt8HookFunc(),
        StringToUint8HookFunc(),
        StringToInt16HookFunc(),
        StringToUint16HookFunc(),
        StringToInt32HookFunc(),
        StringToUint32HookFunc(),
        StringToInt64HookFunc(),
        StringToUint64HookFunc(),
        StringToIntHookFunc(),
        StringToUintHookFunc(),
        StringToFloat32HookFunc(),
        StringToFloat64HookFunc(),
        StringToBoolHookFunc(),
        StringToComplex64HookFunc(),
        StringToComplex128HookFunc());
}

public static DecodeHookFunc StringToInt8HookFunc() {
    return [GoFunc("StringToInt8HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Int8) {
            return (data, default);
        }

        var (i64, err) = strconv.ParseInt(reflect.ValueOf(data).String(), 0, 8);
        return ((int8)i64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToUint8HookFunc() {
    return [GoFunc("StringToUint8HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Uint8) {
            return (data, default);
        }

        var (u64, err) = strconv.ParseUint(reflect.ValueOf(data).String(), 0, 8);
        return ((uint8)u64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToInt16HookFunc() {
    return [GoFunc("StringToInt16HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Int16) {
            return (data, default);
        }

        var (i64, err) = strconv.ParseInt(reflect.ValueOf(data).String(), 0, 16);
        return ((int16)i64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToUint16HookFunc() {
    return [GoFunc("StringToUint16HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Uint16) {
            return (data, default);
        }

        var (u64, err) = strconv.ParseUint(reflect.ValueOf(data).String(), 0, 16);
        return ((uint16)u64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToInt32HookFunc() {
    return [GoFunc("StringToInt32HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Int32) {
            return (data, default);
        }

        var (i64, err) = strconv.ParseInt(reflect.ValueOf(data).String(), 0, 32);
        return ((int32)i64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToUint32HookFunc() {
    return [GoFunc("StringToUint32HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Uint32) {
            return (data, default);
        }

        var (u64, err) = strconv.ParseUint(reflect.ValueOf(data).String(), 0, 32);
        return ((uint32)u64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToInt64HookFunc() {
    return [GoFunc("StringToInt64HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Int64) {
            return (data, default);
        }

        var (i64, err) = strconv.ParseInt(reflect.ValueOf(data).String(), 0, 64);
        return ((int64)i64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToUint64HookFunc() {
    return [GoFunc("StringToUint64HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Uint64) {
            return (data, default);
        }

        var (u64, err) = strconv.ParseUint(reflect.ValueOf(data).String(), 0, 64);
        return ((uint64)u64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToIntHookFunc() {
    return [GoFunc("StringToIntHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Int) {
            return (data, default);
        }

        var (i64, err) = strconv.ParseInt(reflect.ValueOf(data).String(), 0, 0);
        return ((nint)i64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToUintHookFunc() {
    return [GoFunc("StringToUintHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Uint) {
            return (data, default);
        }

        var (u64, err) = strconv.ParseUint(reflect.ValueOf(data).String(), 0, 0);
        return ((nuint)u64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToFloat32HookFunc() {
    return [GoFunc("StringToFloat32HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Float32) {
            return (data, default);
        }

        var (f64, err) = strconv.ParseFloat(reflect.ValueOf(data).String(), 32);
        return ((float32)f64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToFloat64HookFunc() {
    return [GoFunc("StringToFloat64HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Float64) {
            return (data, default);
        }

        var (f64, err) = strconv.ParseFloat(reflect.ValueOf(data).String(), 64);
        return (f64, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToBoolHookFunc() {
    return [GoFunc("StringToBoolHookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Bool) {
            return (data, default);
        }

        var (b, err) = strconv.ParseBool(reflect.ValueOf(data).String());
        return (b, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToByteHookFunc() {
    return StringToUint8HookFunc();
}

public static DecodeHookFunc StringToRuneHookFunc() {
    return StringToInt32HookFunc();
}

public static DecodeHookFunc StringToComplex64HookFunc() {
    return [GoFunc("StringToComplex64HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Complex64) {
            return (data, default);
        }

        var (c128, err) = strconv.ParseComplex(reflect.ValueOf(data).String(), 64);
        return ((complex64)c128, wrapStrconvNumError(err));
    };
}

public static DecodeHookFunc StringToComplex128HookFunc() {
    return [GoFunc("StringToComplex128HookFunc.func1")] (any, error) (reflect.Type f, reflect.Type t, any data) => {
        if (f.Kind() != reflect.String || t.Kind() != reflect.Complex128) {
            return (data, default);
        }

        var (c128, err) = strconv.ParseComplex(reflect.ValueOf(data).String(), 128);
        return (c128, wrapStrconvNumError(err));
    };
}

} // end mapstructure_package
