namespace go.github.com.BurntSushi;

using bytes = bytes_package;
using encoding = encoding_package;
using json = go.encoding.json_package;
using fmt = fmt_package;
using io = io_package;
using fs = go.io.fs_package;
using math = math_package;
using os = os_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using go.encoding;
using go.io;
using ꓸꓸꓸany = variadic<any>;

partial class toml_package {

partial interface Unmarshaler {
    error UnmarshalTOML(any _);
}

public static error Unmarshal(slice<byte> data, any v) {
    var (_, err) = NewDecoder(new bytes_ReaderжReader(bytes.NewReader(data))).Decode(v);
    return err;
}

public static partial (MetaData, error) Decode(@string data, any v) {
    return NewDecoder(new strings_ReaderжReader(strings.NewReader(data))).Decode(v);
}

public static (MetaData, error) DecodeFile(@string path, any v) { GoFrame ᒐ = default; try {
    var (fp, err) = os.Open(path);
    if (err != nil) {
        return (new MetaData(), err);
    }
    var fpʗ1 = fp;
    defer(() => fpʗ1.Close(), ref ᒐ);
    return NewDecoder(new os_FileжReader(fp)).Decode(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (MetaData, error) DecodeFS(fs.FS fsys, @string path, any v) { GoFrame ᒐ = default; try {
    var (fp, err) = fsys.Open(path);
    if (err != nil) {
        return (new MetaData(), err);
    }
    deferᶠ(fp.Close, ref ᒐ);
    return NewDecoder(fs_FileᴠReader.ᐧFrom(fp)).Decode(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct Primitive {
    internal any undecoded;
    internal Key context;
}

internal static UntypedInt maxSafeFloat32Int => 16777215;
internal const int64 maxSafeFloat64Int = /* int64(9007199254740991) */ 9007199254740991;

partial struct Decoder {
    internal io.Reader r;
}

public static ж<Decoder> NewDecoder(io.Reader r) {
    return Ꮡ(new Decoder(r: r));
}

internal static reflect.Type unmarshalToml = reflect.TypeOf((ж<Unmarshaler>)nil).Elem();
internal static reflect.Type unmarshalText = reflect.TypeOf((ж<encoding.TextUnmarshaler>)nil).Elem();
internal static reflect.Type primitiveType = reflect.TypeOf((ж<Primitive>)nil).Elem();

internal static partial (MetaData, error) Decode⁔(/*this*/ ref Decoder dec, any v) {
    var rv = reflect.ValueOf(v);
    if (rv.Kind() != reflect.Ptr) {
        @string s = "%q";
        if (reflect.TypeOf(v) == nil) {
            s = "%v";
        }

        return (new MetaData(), fmt.Errorf("toml: cannot decode to non-pointer "u8 + s, reflect.TypeOf(v)));
    }
    if (rv.IsNil()) {
        return (new MetaData(), fmt.Errorf("toml: cannot decode to nil value of %q"u8, reflect.TypeOf(v)));
    }

    rv = indirect(rv);
    var rt = rv.Type();
    if (rv.Kind() != reflect.Struct && rv.Kind() != reflect.Map && !(rv.Kind() == reflect.Interface && rv.NumMethod() == 0) && !rt.Implements(unmarshalToml) && !rt.Implements(unmarshalText)) {
        return (new MetaData(), fmt.Errorf("toml: cannot decode to type %s"u8, rt));
    }

    var (data, err) = io.ReadAll(dec.r);
    if (err != nil) {
        return (new MetaData(), err);
    }

    (var p, err) = parse((@string)data);
    if (err != nil) {
        return (new MetaData(), err);
    }

    ref var md = ref heap<MetaData>(new MetaData(
        mapping: p.mapping,
        keyInfo: p.keyInfo,
        keys: p.ordered,
        decoded: new map<@string, EmptyStruct>(len(p.ordered)),
        context: default,
        data: data
    ), out var Ꮡmd);
    var evalᴛ1 = Ꮡmd.unify(p.mapping, rv);
    return (md, evalᴛ1);
}

internal static error PrimitiveDecode⁔(/*this*/ ж<MetaData> Ꮡmd, Primitive primValue, any v) { GoFrame ᒐ = default; try {
    ref var md = ref Ꮡmd.DerefOrNull();

    md.context = primValue.context;
    defer([GoFunc("(*MetaData).PrimitiveDecode.func1")] () => {
        Ꮡmd.Value.context = default;
    }, ref ᒐ);
    return Ꮡmd.unify(primValue.undecoded, rvalue(v));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void markDecodedRecursive(ref MetaData md, map<@string, any> tmap) {
    foreach (var (key, _) in tmap) {
        var evalᴛ1 = md.context.add(key);
        var evalᴛ2 = evalᴛ1.String();
        md.decoded[evalᴛ2] = new EmptyStruct();
        if (tmap[key]._<map<@string, any>>(out var tmapΔ1)) {
            md.context = append(md.context, key);
            markDecodedRecursive(ref md, tmapΔ1);
            md.context = md.context.slice(0, len(md.context) - 1);
        }
        if (tmap[key]._<slice<map<@string, any>>>(out var tarr)) {
            foreach (var (_, elm) in range(tarr)) {
                md.context = append(md.context, key);
                markDecodedRecursive(ref md, elm);
                md.context = md.context.slice(0, len(md.context) - 1);
            }
        }
    }
}

internal static error unify⁔(/*this*/ ж<MetaData> Ꮡmd, any data, reflect.Value rv) {
    ref var md = ref Ꮡmd.DerefOrNull();

    if (AreEqual(rv.Type(), primitiveType)) {
        var context = new Key(len(md.context));
        copy(context, md.context);
        rv.Set(reflect.ValueOf(new Primitive(
            undecoded: data,
            context: context
        )));
        return default;
    }

    var rvi = rv.Interface();
    {
        var (v, ok) = rvi._<Unmarshaler>(ᐧ); if (ok) {
            var err = v.UnmarshalTOML(data);
            if (err != nil) {
                return md.parseErr(err);
            }
            {
                var (tmap, okΔ1) = data._<map<@string, any>>(ᐧ); if (okΔ1) {
                    markDecodedRecursive(ref (Ꮡmd).DerefOrNull(), tmap);
                }
            }
            var (aot, okΔ2) = data._<slice<map<@string, any>>>(ᐧ); if (okΔ2) {
                foreach (var (_, tmap) in range(aot)) {
                    markDecodedRecursive(ref (Ꮡmd).DerefOrNull(), tmap);
                }
            }
            return default;
        }
    }
    {
        var (v, ok) = rvi._<encoding.TextUnmarshaler>(ᐧ); if (ok) {
            return md.unifyText(data, v);
        }
    }

    reflect.Kind k = rv.Kind();

    if (k >= reflect.Int && k <= reflect.Uint64) {
        return md.unifyInt(data, rv);
    }
    switch (k) {
    case var ᴛ when ᴛ == reflect.Struct: {
        return Ꮡmd.unifyStruct(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return Ꮡmd.unifyMap(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Array: {
        return Ꮡmd.unifyArray(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        return Ꮡmd.unifySlice(data, rv);
    }
    case var ᴛ when ᴛ == reflect.String: {
        return md.unifyString(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return md.unifyBool(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        if (rv.NumMethod() > 0) {
            return md.e("unsupported type %s", rv.Type());
        }
        return md.unifyAnything(data, rv);
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return md.unifyFloat64(data, rv);
    }}

    return md.e("unsupported type %s", rv.Kind());
}

internal static error unifyStruct⁔(/*this*/ ж<MetaData> Ꮡmd, any mapping, reflect.Value rv) {
    ref var md = ref Ꮡmd.DerefOrNull();

    var (tmap, ok) = mapping._<map<@string, any>>(ᐧ);
    if (!ok) {
        if (mapping == nil) {
            return default;
        }
        return md.e("type mismatch for %s: expected table but found %s", rv.Type().String(), fmtType(mapping));
    }

    foreach (var (key, datum) in tmap) {
        ж<field> f = default;
        var fields = cachedTypeFields(rv.Type());
        foreach (var i in range(len(fields))) {
            var ff = Ꮡ(fields, i);
            if (ff.name == key) {
                f = ff;
                break;
            }
            if (f == nil && strings.EqualFold(ff.name, key)) {
                f = ff;
            }
        }
        if (f != nil) {
            var subv = rv;
            foreach (var (_, i) in range(f.index)) {
                subv = indirect(subv.Field(i));
            }

            if (isUnifiable(subv)) {
                var evalᴛ1 = md.context.add(key);
                var evalᴛ2 = evalᴛ1.String();
                md.decoded[evalᴛ2] = new EmptyStruct();
                md.context = append(md.context, key);

                var err = Ꮡmd.unify(datum, subv);
                if (err != nil) {
                    return err;
                }
                md.context = md.context.slice(0, len(md.context) - 1);
            } else if (f.name != ""u8) {
                return md.e("cannot write unexported field %s.%s", rv.Type().String(), f.name);
            }
        }
    }
    return default;
}

internal static error unifyMap⁔(/*this*/ ж<MetaData> Ꮡmd, any mapping, reflect.Value rv) {
    ref var md = ref Ꮡmd.DerefOrNull();

    reflect.Kind keyType = rv.Type().Key().Kind();
    if (keyType != reflect.String && keyType != reflect.Interface) {
        return fmt.Errorf("toml: cannot decode to a map with non-string key type (%s in %q)"u8,
            keyType, rv.Type());
    }

    var (tmap, ok) = mapping._<map<@string, any>>(ᐧ);
    if (!ok) {
        if (tmap == nil) {
            return default;
        }
        return md.badtype("map", mapping);
    }
    if (rv.IsNil()) {
        rv.Set(reflect.MakeMap(rv.Type()));
    }
    foreach (var (k, v) in tmap) {
        var evalᴛ1 = md.context.add(k);
        var evalᴛ2 = evalᴛ1.String();
        md.decoded[evalᴛ2] = new EmptyStruct();
        md.context = append(md.context, k);

        var rvval = reflect.Indirect(reflect.New(rv.Type().Elem()));

        var err = Ꮡmd.unify(v, indirect(rvval));
        if (err != nil) {
            return err;
        }
        md.context = md.context.slice(0, len(md.context) - 1);

        var rvkey = indirect(reflect.New(rv.Type().Key()));

        switch (keyType) {
        case var ᴛ when ᴛ == reflect.Interface: {
            rvkey.Set(reflect.ValueOf(k));
            break;
        }
        case var ᴛ when ᴛ == reflect.String: {
            rvkey.SetString(k);
            break;
        }}

        rv.SetMapIndex(rvkey, rvval);
    }
    return default;
}

internal static error unifyArray⁔(/*this*/ ж<MetaData> Ꮡmd, any data, reflect.Value rv) {
    ref var md = ref Ꮡmd.DerefOrNull();

    var datav = reflect.ValueOf(data);
    if (datav.Kind() != reflect.Slice) {
        if (!datav.IsValid()) {
            return default;
        }
        return md.badtype("slice", data);
    }
    nint l = datav.Len(); if (l != rv.Len()) {
        return md.e("expected array length %d; got TOML array of length %d", rv.Len(), l);
    }
    return Ꮡmd.unifySliceArray(datav, rv);
}

internal static error unifySlice⁔(/*this*/ ж<MetaData> Ꮡmd, any data, reflect.Value rv) {
    ref var md = ref Ꮡmd.DerefOrNull();

    var datav = reflect.ValueOf(data);
    if (datav.Kind() != reflect.Slice) {
        if (!datav.IsValid()) {
            return default;
        }
        return md.badtype("slice", data);
    }
    nint n = datav.Len();
    if (rv.IsNil() || rv.Cap() < n) {
        rv.Set(reflect.MakeSlice(rv.Type(), n, n));
    }
    rv.SetLen(n);
    return Ꮡmd.unifySliceArray(datav, rv);
}

internal static error unifySliceArray⁔(/*this*/ ж<MetaData> Ꮡmd, reflect.Value data, reflect.Value rv) {
    nint l = data.Len();
    for (nint i = 0; i < l; i++) {
        var err = Ꮡmd.unify(data.Index(i).Interface(), indirect(rv.Index(i)));
        if (err != nil) {
            return err;
        }
    }
    return default;
}

internal static error unifyString⁔(/*this*/ ref MetaData md, any data, reflect.Value rv) {
    var (_, ok) = rv.Interface()._<json.Number>(ᐧ);
    if (ok) {
        var (i, okΔ1) = data._<int64>(ᐧ); if (okΔ1) {
            rv.SetString(strconv.FormatInt(i, 10));
        } else if (data._<float64>(out var f)) {
            rv.SetString(strconv.FormatFloat(f, (byte)'g', -1, 64));
        } else {
            return md.badtype("string", data);
        }
        return default;
    }

    var (s, okΔ3) = data._<@string>(ᐧ); if (okΔ3) {
        rv.SetString(s);
        return default;
    }
    return md.badtype("string", data);
}

internal static error unifyFloat64⁔(/*this*/ ref MetaData md, any data, reflect.Value rv) {
    reflect.Kind rvk = rv.Kind();

    {
        var (num, ok) = data._<float64>(ᐧ); if (ok) {
            var matchᴛ1 = false;
            if (rvk == reflect.Float32) { matchᴛ1 = true;
                if (num < /* -math.MaxFloat32 */ -3.4028234663852886e+38D || num > math.MaxFloat32) {
                    return md.parseErr(new errParseRange(i: num, size: rvk.String()));
                }
                fallthrough = true;
            }
            if (fallthrough || !matchᴛ1 && rvk == reflect.Float64) {
                rv.SetFloat(num);
            }
            else if (!matchᴛ1) { /* default: */
                throw panic("bug");
            }

            return default;
        }
    }

    {
        var (num, ok) = data._<int64>(ᐧ); if (ok) {
            if ((rvk == reflect.Float32 && (num < (int64)(-maxSafeFloat32Int) || num > maxSafeFloat32Int)) || (rvk == reflect.Float64 && (num < -maxSafeFloat64Int || num > maxSafeFloat64Int))) {
                return md.parseErr(new errUnsafeFloat(i: num, size: rvk.String()));
            }
            rv.SetFloat((float64)num);
            return default;
        }
    }

    return md.badtype("float", data);
}

internal static error unifyInt⁔(/*this*/ ref MetaData md, any data, reflect.Value rv) {
    var (_, ok) = rv.Interface()._<time.Duration>(ᐧ);
    if (ok) {
        var (s, okΔ1) = data._<@string>(ᐧ); if (okΔ1) {
            var (dur, err) = time.ParseDuration(s);
            if (err != nil) {
                return md.parseErr(new errParseDuration(s));
            }
            rv.SetInt((int64)dur);
            return default;
        }
    }

    (var num, ok) = data._<int64>(ᐧ);
    if (!ok) {
        return md.badtype("integer", data);
    }

    reflect.Kind rvk = rv.Kind();
    switch (ᐧ) {
    case {} when rvk >= reflect.Int && rvk <= reflect.Int64: {
        if ((rvk == reflect.Int8 && (num < math.MinInt8 || num > math.MaxInt8)) || (rvk == reflect.Int16 && (num < math.MinInt16 || num > math.MaxInt16)) || (rvk == reflect.Int32 && (num < math.MinInt32 || num > math.MaxInt32))) {
            return md.parseErr(new errParseRange(i: num, size: rvk.String()));
        }
        rv.SetInt(num);
        break;
    }
    case {} when rvk >= reflect.Uint && rvk <= reflect.Uint64: {
        var unum = (uint64)num;
        if (rvk == reflect.Uint8 && (num < 0 || unum > math.MaxUint8) || rvk == reflect.Uint16 && (num < 0 || unum > math.MaxUint16) || rvk == reflect.Uint32 && (num < 0 || unum > math.MaxUint32)) {
            return md.parseErr(new errParseRange(i: num, size: rvk.String()));
        }
        rv.SetUint(unum);
        break;
    }
    default: {
        throw panic("unreachable");
        break;
    }}

    return default;
}

internal static error unifyBool⁔(/*this*/ ref MetaData md, any data, reflect.Value rv) {
    var (b, ok) = data._<bool>(ᐧ); if (ok) {
        rv.SetBool(b);
        return default;
    }
    return md.badtype("boolean", data);
}

internal static error unifyAnything⁔(/*this*/ ref MetaData md, any data, reflect.Value rv) {
    rv.Set(reflect.ValueOf(data));
    return default;
}

internal static error unifyText⁔(/*this*/ ref MetaData md, any data, encoding.TextUnmarshaler v) {
    @string s = default;
    switch (data.type()) {
    case {} Δsdata when Δsdata._<Marshaler>(out var sdata): {
        var (text, err) = sdata.MarshalTOML();
        if (err != nil) {
            return err;
        }
        s = (@string)text;
        break;
    }
    case {} Δsdata when Δsdata._<encoding.TextMarshaler>(out var sdata): {
        var (text, err) = sdata.MarshalText();
        if (err != nil) {
            return err;
        }
        s = (@string)text;
        break;
    }
    case {} Δsdata when Δsdata._<fmt.Stringer>(out var sdata): {
        s = sdata.String();
        break;
    }
    case @string sdata: {
        s = sdata;
        break;
    }
    case bool sdata: {
        s = fmt.Sprintf("%v"u8, sdata);
        break;
    }
    case int64 sdata: {
        s = fmt.Sprintf("%d"u8, sdata);
        break;
    }
    case float64 sdata: {
        s = fmt.Sprintf("%f"u8, sdata);
        break;
    }
    default: {
        var sdata = data;
        return md.badtype("primitive (string-like)", data);
    }}
    {
        var err = v.UnmarshalText(slice<byte>(s)); if (err != nil) {
            return md.parseErr(err);
        }
    }
    return default;
}

internal static error badtype⁔(/*this*/ ref MetaData md, @string dst, any data) {
    return md.e("incompatible types: TOML value has type %s; destination has type %s", fmtType(data), dst);
}

internal static partial error parseErr⁔(/*this*/ ref MetaData md, error err) {
    @string k = md.context.String();
    @string d = (@string)md.data;
    return new ParseError(
        Message: err.Error(),
        err: err,
        LastKey: k,
        Position: md.keyInfo[k].pos.withCol(d),
        Line: md.keyInfo[k].pos.Line,
        input: d
    );
}

internal static error e⁔(/*this*/ ref MetaData md, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    @string f = "toml: ";
    if (len(md.context) > 0) {
        f = fmt.Sprintf("toml: (last key %q): "u8, md.context);
        var evalᴛ1 = md.context.String();
        var p = md.keyInfo[evalᴛ1].pos;
        if (p.Line > 0) {
            f = fmt.Sprintf("toml: line %d (last key %q): "u8, p.Line, md.context);
        }
    }
    return fmt.Errorf(f + format, args.ꓸꓸꓸ);
}

internal static partial reflect.Value rvalue(any v) {
    return indirect(reflect.ValueOf(v));
}

internal static partial reflect.Value indirect(reflect.Value v) {
    if (v.Kind() != reflect.Ptr) {
        if (v.CanSet()) {
            var pv = v.Addr();
            var pvi = pv.Interface();
            if (pvi._<encoding.TextUnmarshaler>(out _)) {
                return pv;
            }
            if (pvi._<Unmarshaler>(out _)) {
                return pv;
            }
        }
        return v;
    }
    if (v.IsNil()) {
        v.Set(reflect.New(v.Type().Elem()));
    }
    return indirect(reflect.Indirect(v));
}

internal static bool isUnifiable(reflect.Value rv) {
    if (rv.CanSet()) {
        return true;
    }
    var rvi = rv.Interface();
    if (rvi._<encoding.TextUnmarshaler>(out _)) {
        return true;
    }
    if (rvi._<Unmarshaler>(out _)) {
        return true;
    }
    return false;
}

internal static @string fmtType(any t) {
    return strings.ReplaceAll(fmt.Sprintf("%T"u8, t), "interface {}", "any");
}

} // end toml_package
