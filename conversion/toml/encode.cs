namespace go.github.com.BurntSushi;

using bufio = bufio_package;
using bytes = bytes_package;
using encoding = encoding_package;
using json = go.encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using reflect = reflect_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using @internal = go.github.com.BurntSushi.toml.internal_package;
using go.encoding;
using go.github.com.BurntSushi.toml;
using ꓸꓸꓸany = variadic<any>;

partial class toml_package {

partial struct tomlEncodeError {
    /*embed*/ internal error error;
}

internal static error errArrayNilElement = errors.New("toml: cannot encode array with nil element");
internal static error errNonString = errors.New("toml: cannot encode a map with non-string key type");
internal static error errNoKey = errors.New("toml: top-level values must be Go maps or structs");
internal static error errAnything = errors.New("");

internal static ж<strings.Replacer> dblQuotedReplacer;
internal static void initᴛdblQuotedReplacer() { dblQuotedReplacer = strings.NewReplacer(
    "\"", "\\\"",
    "\\", "\\\\",
    "\x00", @"\u0000",
    "\x01", @"\u0001",
    "\x02", @"\u0002",
    "\x03", @"\u0003",
    "\x04", @"\u0004",
    "\x05", @"\u0005",
    "\x06", @"\u0006",
    "\x07", @"\u0007",
    "\b", @"\b",
    "\t", @"\t",
    "\n", @"\n",
    "\x0b", @"\u000b",
    "\f", @"\f",
    "\r", @"\r",
    "\x0e", @"\u000e",
    "\x0f", @"\u000f",
    "\x10", @"\u0010",
    "\x11", @"\u0011",
    "\x12", @"\u0012",
    "\x13", @"\u0013",
    "\x14", @"\u0014",
    "\x15", @"\u0015",
    "\x16", @"\u0016",
    "\x17", @"\u0017",
    "\x18", @"\u0018",
    "\x19", @"\u0019",
    "\x1a", @"\u001a",
    "\x1b", @"\u001b",
    "\x1c", @"\u001c",
    "\x1d", @"\u001d",
    "\x1e", @"\u001e",
    "\x1f", @"\u001f",
    "\x7f", @"\u007f"); }

internal static reflect.Type marshalToml;
internal static void initᴛmarshalToml() { marshalToml = reflect.TypeOf((ж<Marshaler>)nil).Elem(); }
internal static reflect.Type marshalText;
internal static void initᴛmarshalText() { marshalText = reflect.TypeOf((ж<encoding.TextMarshaler>)nil).Elem(); }
internal static reflect.Type timeType;
internal static void initᴛtimeType() { timeType = reflect.TypeOf((ж<time.Time>)nil).Elem(); }

partial interface Marshaler {
    (slice<byte>, error) MarshalTOML();
}

public static (slice<byte>, error) Marshal(any v) {
    var buff = @new<bytes.Buffer>();
    var err = NewEncoder(new bytes_BufferжWriter(buff)).Encode(v); if (err != nil) {
        return (default, err);
    }
    return (buff.Bytes(), default);
}

partial struct Encoder {
    public @string Indent;
    internal bool hasWritten;
    internal ж<bufio.Writer> w;
}

public static ж<Encoder> NewEncoder(io.Writer w) {
    return Ꮡ(new Encoder(w: bufio.NewWriter(w), Indent: "  "));
}

internal static error Encode⁔(/*this*/ ж<Encoder> Ꮡenc, any v) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    var rv = eindirect(reflect.ValueOf(v));
    var err = Ꮡenc.safeEncode((Key)slice<@string>([]), rv);
    if (err != nil) {
        return err;
    }
    return enc.w.Flush();
}

internal static error /*err*/ safeEncode⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv) { error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("(*Encoder).safeEncode.func1")] () => {
        var r = recover(); if (r != nil) {
            ref var terr = ref heap<tomlEncodeError>(out var Ꮡterr);
            (terr, var ok) = r._<tomlEncodeError>(ᐧ); if (ok) {
                err = terr.error;
                return;
            }
            throw panic(r);
        }
    }, ref ᒐ);
    Ꮡenc.encode(key, rv);
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static void encode⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv) {
    switch (ᐧ) {
    case {} when isMarshaler(rv): {
        Ꮡenc.writeKeyValue(key, rv, false);
        return;
    }
    case {} when AreEqual(rv.Type(), primitiveType): {
        Ꮡenc.encode(key, reflect.ValueOf(rv.Interface()._<Primitive>().undecoded));
        return;
    }}

    reflect.Kind k = rv.Kind();
    switch (k) {
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Float32 || ᴛ == reflect.Float64 || ᴛ == reflect.String || ᴛ == reflect.Bool: {
        Ꮡenc.writeKeyValue(key, rv, false);
        break;
    }
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice: {
        var evalᴛ1 = tomlTypeOfGo(rv);
        if (typeEqual(tomlArrayHash, evalᴛ1)) {
            Ꮡenc.eArrayOfTables(key, rv);
        } else {
            Ꮡenc.writeKeyValue(key, rv, false);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        if (rv.IsNil()) {
            return;
        }
        Ꮡenc.encode(key, rv.Elem());
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        if (rv.IsNil()) {
            return;
        }
        Ꮡenc.eTable(key, rv);
        break;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        if (rv.IsNil()) {
            return;
        }
        Ꮡenc.encode(key, rv.Elem());
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        Ꮡenc.eTable(key, rv);
        break;
    }
    default: {
        encPanic(fmt.Errorf("unsupported type for key '%s': %s"u8, key, k));
        break;
    }}

}

internal static void eElement⁔(/*this*/ ж<Encoder> Ꮡenc, reflect.Value rv) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    switch (rv.Interface().type()) {
    case time.Time v: {
        @string format = time.RFC3339Nano;
        switch (v.Location()) {
        case var ᴛ when ᴛ == @internal.LocalDatetime: {
            format = "2006-01-02T15:04:05.999999999";
            break;
        }
        case var ᴛ when ᴛ == @internal.LocalDate: {
            format = "2006-01-02";
            break;
        }
        case var ᴛ when ᴛ == @internal.LocalTime: {
            format = "15:04:05.999999999";
            break;
        }}

        switch (v.Location()) {
        default: {
            enc.write(v.Format(format));
            break;
        }
        case var ᴛ when ᴛ == @internal.LocalDatetime || ᴛ == @internal.LocalDate || ᴛ == @internal.LocalTime: {
            enc.write(v.In(time.UTC).Format(format));
            break;
        }}

        return;
    }
    case {} Δv when Δv._<Marshaler>(out var v): {
        var (s, err) = v.MarshalTOML();
        if (err != nil) {
            encPanic(err);
        }
        if (s == nil) {
            encPanic(errors.New("MarshalTOML returned nil and no error"));
        }
        enc.w.Write(s);
        return;
    }
    case {} Δv when Δv._<encoding.TextMarshaler>(out var v): {
        var (s, err) = v.MarshalText();
        if (err != nil) {
            encPanic(err);
        }
        if (s == nil) {
            encPanic(errors.New("MarshalText returned nil and no error"));
        }
        enc.writeQuoted((@string)s);
        return;
    }
    case time.Duration v: {
        enc.writeQuoted(v.String());
        return;
    }
    case json.Number v: {
        var (n, _) = rv.Interface()._<json.Number>(ᐧ);

        if (n == ""u8) {
            enc.w.WriteByte((byte)'0');
            return;
        } else if (n.Int64() is var (vΔ1, err) && err == nil) {
            Ꮡenc.eElement(reflect.ValueOf(vΔ1));
            return;
        } else if (n.Float64() is var (vΔ2, errΔ1) && errΔ1 == nil) {
            Ꮡenc.eElement(reflect.ValueOf(vΔ2));
            return;
        }
        encPanic(fmt.Errorf("unable to convert %q to int64 or float64"u8, n));
        break;
    }}

    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Ptr: {
        Ꮡenc.eElement(rv.Elem());
        return;
    }
    case var ᴛ when ᴛ == reflect.String: {
        enc.writeQuoted(rv.String());
        break;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        enc.write(strconv.FormatBool(rv.Bool()));
        break;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        enc.write(strconv.FormatInt(rv.Int(), 10));
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64: {
        enc.write(strconv.FormatUint(rv.Uint(), 10));
        break;
    }
    case var ᴛ when ᴛ == reflect.Float32: {
        var f = rv.Float();
        if (math.IsNaN(f)) {
            if (math.Signbit(f)) {
                enc.write("-");
            }
            enc.write("nan");
        } else if (math.IsInf(f, 0)) {
            if (math.Signbit(f)) {
                enc.write("-");
            }
            enc.write("inf");
        } else {
            enc.write(floatAddDecimal(strconv.FormatFloat(f, (byte)'g', -1, 32)));
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Float64: {
        var f = rv.Float();
        if (math.IsNaN(f)) {
            if (math.Signbit(f)) {
                enc.write("-");
            }
            enc.write("nan");
        } else if (math.IsInf(f, 0)) {
            if (math.Signbit(f)) {
                enc.write("-");
            }
            enc.write("inf");
        } else {
            enc.write(floatAddDecimal(strconv.FormatFloat(f, (byte)'g', -1, 64)));
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice: {
        Ꮡenc.eArrayOrSliceElement(rv);
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        Ꮡenc.eStruct(default, rv, true);
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        Ꮡenc.eMap(default, rv, true);
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        Ꮡenc.eElement(rv.Elem());
        break;
    }
    default: {
        encPanic(fmt.Errorf("unexpected type: %s"u8, fmtType(rv.Interface())));
        break;
    }}

}

internal static @string floatAddDecimal(@string fstr) {
    foreach (var (_, c) in fstr) {
        if (c == 'e') {
            return fstr;
        }
        if (c == '.') {
            return fstr;
        }
    }
    return fstr + ".0"u8;
}

internal static void writeQuoted⁔(/*this*/ ref Encoder enc, @string s) {
    enc.write(@""""u8 + dblQuotedReplacer.Replace(s) + @""""u8);
}

internal static void eArrayOrSliceElement⁔(/*this*/ ж<Encoder> Ꮡenc, reflect.Value rv) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    nint length = rv.Len();
    enc.write("[");
    for (nint i = 0; i < length; i++) {
        var elem = eindirect(rv.Index(i));
        Ꮡenc.eElement(elem);
        if (i != length - 1) {
            enc.write(", ");
        }
    }
    enc.write("]");
}

internal static void eArrayOfTables⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    if (len(key) == 0) {
        encPanic(errNoKey);
    }
    for (nint i = 0; i < rv.Len(); i++) {
        var trv = eindirect(rv.Index(i));
        if (isNil(trv)) {
            continue;
        }
        enc.newline();
        enc.writef("%s[[%s]]", enc.indentStr(key), key);
        enc.newline();
        Ꮡenc.eMapOrStruct(key, trv, false);
    }
}

internal static void eTable⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    if (len(key) == 1) {
        enc.newline();
    }
    if (len(key) > 0) {
        enc.writef("%s[%s]", enc.indentStr(key), key);
        enc.newline();
    }
    Ꮡenc.eMapOrStruct(key, rv, false);
}

internal static void eMapOrStruct⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) {
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Map: {
        Ꮡenc.eMap(key, rv, inline);
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        Ꮡenc.eStruct(key, rv, inline);
        break;
    }
    default: {
        throw panic("eTable: unhandled reflect.Value Kind: " + rv.Kind().String());
        break;
    }}

}

internal static void eMap⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    var rt = rv.Type();
    if (rt.Key().Kind() != reflect.String) {
        encPanic(errNonString);
    }

    slice<reflect.Value> mapKeysDirect = default, mapKeysSub = default;
    foreach (var (_, mapKey) in range(rv.MapKeys())) {
        if (typeIsTable(tomlTypeOfGo(eindirect(rv.MapIndex(mapKey))))) {
            mapKeysSub = append(mapKeysSub, mapKey);
        } else {
            mapKeysDirect = append(mapKeysDirect, mapKey);
        }
    }

    var keyʗ1 = key;
    var rvʗ1 = rv;
    [GoFunc("(*Encoder).eMap.func1")] void writeMapKeys(slice<reflect.Value> mapKeys, bool trailC) {
        var mapKeysʗ1 = mapKeys;
        sort.Slice(mapKeys, [GoFunc("(*Encoder).eMap.func1.1")] (nint i, nint j) => mapKeysʗ1[i].String() < mapKeysʗ1[j].String());
        foreach (var (i, mapKey) in range(mapKeys)) {
            var val = eindirect(rvʗ1.MapIndex(mapKey));
            if (isNil(val)) {
                continue;
            }

            if (inline) {
                Ꮡenc.writeKeyValue(new Key(new @string[]{mapKey.String()}.slice()), val, true);
                if (trailC || i != len(mapKeys) - 1) {
                    Ꮡenc.Value.write(", ");
                }
            } else {
                Ꮡenc.encode(keyʗ1.add(mapKey.String()), val);
            }
        }
    }

    if (inline) {
        enc.write("{");
    }
    writeMapKeys(mapKeysDirect, len(mapKeysSub) > 0);
    writeMapKeys(mapKeysSub, false);
    if (inline) {
        enc.write("}");
    }
}

internal static partial reflect.Type pointerTo(reflect.Type t) {
    if (t.Kind() == reflect.Ptr) {
        return pointerTo(t.Elem());
    }
    return t;
}

internal static void eStruct⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    reflect.Type rt = rv.Type();
    ref var fieldsDirect = ref heap<slice<slice<nint>>>(out var ᏑfieldsDirect);
    ref var fieldsSub = ref heap<slice<slice<nint>>>(out var ᏑfieldsSub);
    ref var addFields = ref heap<Action<reflect.Type, reflect.Value, slice<nint>>>(out var ᏑaddFields);
    addFields = [GoFunc("(*Encoder).eStruct.func1")] (reflect.Type rtΔ1, reflect.Value rvΔ1, slice<nint> start) => {
        for (nint i = 0; i < rtΔ1.NumField(); i++) {
            var f = rtΔ1.Field(i);
            var isEmbed = f.Anonymous && pointerTo(f.Type).Kind() == reflect.Struct;
            if (f.PkgPath != ""u8 && !isEmbed) {
                continue;
            }
            var opts = getOptions(f.Tag);
            if (opts.skip) {
                continue;
            }

            var frv = eindirect(rvΔ1.Field(i));

            var copyStart = new slice<nint>(len(start));
            copy(copyStart, start);
            start = copyStart;

            if (isEmbed) {
                if (getOptions(f.Tag).name == ""u8 && frv.Kind() == reflect.Struct) {
                    ᏑaddFields.ValueSlot(frv.Type(), frv, appendꓸꓸꓸ(start, f.Index));
                    continue;
                }
            }

            if (typeIsTable(tomlTypeOfGo(frv))) {
                ᏑfieldsSub.ValueSlot = append(ᏑfieldsSub.ValueSlot, appendꓸꓸꓸ(start, f.Index));
            } else {
                ᏑfieldsDirect.ValueSlot = append(ᏑfieldsDirect.ValueSlot, appendꓸꓸꓸ(start, f.Index));
            }
        }
    };
    addFields(rt, rv, default);

    var keyʗ1 = key;
    var rtʗ1 = rt;
    var rvʗ1 = rv;
    [GoFunc("(*Encoder).eStruct.func2")] void writeFields(slice<slice<nint>> fields, nint totalFields) {
        foreach (var (_, fieldIndex) in range(fields)) {
            var fieldType = rtʗ1.FieldByIndex(fieldIndex);
            var fieldVal = rvʗ1.FieldByIndex(fieldIndex);

            var opts = getOptions(fieldType.Tag);
            if (opts.skip) {
                continue;
            }
            if (opts.omitempty && isEmpty(fieldVal)) {
                continue;
            }

            fieldVal = eindirect(fieldVal);

            if (isNil(fieldVal)) {
                continue;
            }

            @string keyName = fieldType.Name;
            if (opts.name != ""u8) {
                keyName = opts.name;
            }

            if (opts.omitzero && isZero(fieldVal)) {
                continue;
            }

            if (inline) {
                Ꮡenc.writeKeyValue(new Key(new @string[]{keyName}.slice()), fieldVal, true);
                if (fieldIndex[0] != totalFields - 1) {
                    Ꮡenc.Value.write(", ");
                }
            } else {
                Ꮡenc.encode(keyʗ1.add(keyName), fieldVal);
            }
        }
    }

    if (inline) {
        enc.write("{");
    }

    nint l = len(fieldsDirect) + len(fieldsSub);
    writeFields(fieldsDirect, l);
    writeFields(fieldsSub, l);
    if (inline) {
        enc.write("}");
    }
}

internal static tomlType tomlTypeOfGo(reflect.Value rv) {
    if (isNil(rv) || !rv.IsValid()) {
        return default;
    }

    if (rv.Kind() == reflect.Struct) {
        if (AreEqual(rv.Type(), timeType)) {
            return tomlDatetime;
        }
        if (isMarshaler(rv)) {
            return tomlString;
        }
        return tomlHash;
    }

    if (isMarshaler(rv)) {
        return tomlString;
    }

    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Bool: {
        return tomlBool;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64: {
        return tomlInteger;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return tomlFloat;
    }
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice: {
        if (isTableArray(rv)) {
            return tomlArrayHash;
        }
        return tomlArray;
    }
    case var ᴛ when ᴛ == reflect.Ptr || ᴛ == reflect.Interface: {
        return tomlTypeOfGo(rv.Elem());
    }
    case var ᴛ when ᴛ == reflect.String: {
        return tomlString;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return tomlHash;
    }
    default: {
        encPanic(errors.New("unsupported type: "u8 + rv.Kind().String()));
        throw panic("unreachable");
        break;
    }}

}

internal static partial bool isMarshaler(reflect.Value rv) {
    return rv.Type().Implements(marshalText) || rv.Type().Implements(marshalToml);
}

internal static bool isTableArray(reflect.Value arr) {
    if (isNil(arr) || !arr.IsValid() || arr.Len() == 0) {
        return false;
    }

    var ret = true;
    for (nint i = 0; i < arr.Len(); i++) {
        var tt = tomlTypeOfGo(eindirect(arr.Index(i)));
        if (tt == nil) {
            encPanic(errArrayNilElement);
        }

        if (ret && !typeEqual(tomlHash, tt)) {
            ret = false;
        }
    }
    return ret;
}

partial struct tagOptions {
    internal bool skip;
    internal @string name;
    internal bool omitempty;
    internal bool omitzero;
}

internal static tagOptions getOptions(reflect.StructTag tag) {
    @string t = tag.Get("toml");
    if (t == "-"u8) {
        return new tagOptions(skip: true);
    }
    tagOptions opts = default;
    var parts = strings.Split(t, ",");
    opts.name = parts[0];
    foreach (var (_, s) in range(parts[1..])) {
        switch (ᐧ) {
        case {} when s == "omitempty"u8: {
            opts.omitempty = true;
            break;
        }
        case {} when s == "omitzero"u8: {
            opts.omitzero = true;
            break;
        }}

    }
    return opts;
}

internal static bool isZero(reflect.Value rv) {
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return rv.Int() == 0;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64: {
        return rv.Uint() == 0;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return rv.Float() == 0.0D;
    }}

    return false;
}

internal static bool isEmpty(reflect.Value rv) {
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice || ᴛ == reflect.Map || ᴛ == reflect.String: {
        return rv.Len() == 0;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        if (rv.Type().Comparable()) {
            return AreEqual(reflect.Zero(rv.Type()).Interface(), rv.Interface());
        }
        for (nint i = 0; i < rv.NumField(); i++) {
            if (!isEmpty(rv.Field(i))) {
                return false;
            }
        }
        return true;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return !rv.Bool();
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        return rv.IsNil();
    }}

    return false;
}

internal static void newline⁔(/*this*/ ref Encoder enc) {
    if (enc.hasWritten) {
        enc.write("\n");
    }
}

internal static void writeKeyValue⁔(/*this*/ ж<Encoder> Ꮡenc, Key key, reflect.Value val, bool inline) {
    ref var enc = ref Ꮡenc.DerefOrNull();

    if (len(key) == 0) {
        Ꮡenc.eElement(val);
        return;
    }
    enc.writef("%s%s = ", enc.indentStr(key), key.maybeQuoted(len(key) - 1));
    Ꮡenc.eElement(val);
    if (!inline) {
        enc.newline();
    }
}

internal static void write⁔(/*this*/ ref Encoder enc, @string s) {
    var (_, err) = enc.w.WriteString(s);
    if (err != nil) {
        encPanic(err);
    }
    enc.hasWritten = true;
}

internal static void writef⁔(/*this*/ ref Encoder enc, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    var (_, err) = fmt.Fprintf(new bufio_WriterжWriter(enc.w), format, v.ꓸꓸꓸ);
    if (err != nil) {
        encPanic(err);
    }
    enc.hasWritten = true;
}

internal static @string indentStr⁔(/*this*/ ref Encoder enc, Key key) {
    return strings.Repeat(enc.Indent, len(key) - 1);
}

internal static void encPanic(error err) {
    throw panic(new tomlEncodeError(err));
}

internal static reflect.Value eindirect(reflect.Value v) {
    if (v.Kind() != reflect.Ptr && v.Kind() != reflect.Interface) {
        if (isMarshaler(v)) {
            return v;
        }
        if (v.CanAddr()) {
            var pv = v.Addr(); if (isMarshaler(pv)) {
                return pv;
            }
        }
        return v;
    }

    if (v.IsNil()) {
        return v;
    }

    return eindirect(v.Elem());
}

internal static bool isNil(reflect.Value rv) {
    switch (rv.Kind()) {
    case var ᴛ when ᴛ == reflect.Interface || ᴛ == reflect.Map || ᴛ == reflect.Ptr || ᴛ == reflect.Slice: {
        return rv.IsNil();
    }
    default: {
        return false;
    }}

}

} // end toml_package
