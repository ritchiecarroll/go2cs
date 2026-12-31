namespace go.github.com.lib;

using bytes = bytes_package;
using binary = encoding.binary_package;
using hex = encoding.hex_package;
using errors = errors_package;
using fmt = fmt_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using pqtime = go.github.com.lib.pq.@internal.pqtime_package;
using oid = go.github.com.lib.pq.oid_package;
using encoding;
using go.github.com.lib.pq;
using go.github.com.lib.pq.@internal;

partial class pq_package {

internal static (slice<byte>, error) binaryEncode(any x) {
    switch (x.type()) {
    case slice<byte> v: {
        return (v, default);
    }
    default: {
        var v = x;
        return encode(x, oid.T_unknown);
    }}
}

internal static (slice<byte>, error) encode(any x, oid.Oid pgtypOid) {
    switch (x.type()) {
    case int64 v: {
        return (strconv.AppendInt(default, v, 10), default);
    }
    case float64 v: {
        return (strconv.AppendFloat(default, v, (byte)'f', -1, 64), default);
    }
    case slice<byte> v: {
        if (v == nil) {
            return (default, default);
        }
        if (pgtypOid == oid.T_bytea) {
            return (encodeBytea(v), default);
        }
        return (v, default);
    }
    case @string v: {
        if (pgtypOid == oid.T_bytea) {
            return (encodeBytea(slice<byte>(v)), default);
        }
        return (slice<byte>(v), default);
    }
    case bool v: {
        return (strconv.AppendBool(default, v), default);
    }
    case time.Time v: {
        return (formatTS(v), default);
    }
    default: {
        var v = x;
        return (default, fmt.Errorf("pq: encode: unknown type for %T"u8, v));
    }}
}

internal static (any, error) decode(ж<parameterStatus> ps, slice<byte> s, oid.Oid typ, format f) {
    switch (f) {
    case var ᴛ when ᴛ == formatBinary: {
        return binaryDecode(s, typ);
    }
    case var ᴛ when ᴛ == formatText: {
        return textDecode(ref (ps).DerefOrNull(), s, typ);
    }
    default: {
        throw panic("unreachable");
        break;
    }}

}

internal static (any, error) binaryDecode(slice<byte> s, oid.Oid typ) {
    switch (typ) {
    case var ᴛ when ᴛ == oid.T_bytea: {
        return (s, default);
    }
    case var ᴛ when ᴛ == oid.T_int8: {
        return ((int64)binary.BigEndian.Uint64(s), default);
    }
    case var ᴛ when ᴛ == oid.T_int4: {
        return ((int64)(int32)binary.BigEndian.Uint32(s), default);
    }
    case var ᴛ when ᴛ == oid.T_int2: {
        return ((int64)(int16)binary.BigEndian.Uint16(s), default);
    }
    case var ᴛ when ᴛ == oid.T_uuid: {
        var (ᴛ1, ᴛ2) = decodeUUIDBinary(s);
        return (ᴛ1, ᴛ2);
    }
    default: {
        return (default, fmt.Errorf("pq: don't know how to decode binary parameter of type %d"u8, (uint32)typ));
    }}

}

internal static (slice<byte>, error) decodeUUIDBinary(slice<byte> src) {
    if (len(src) != 16) {
        return (default, fmt.Errorf("pq: unable to decode uuid; bad length: %d"u8, len(src)));
    }

    var dst = new slice<byte>(36);
    (dst[8], dst[13], dst[18], dst[23]) = ((byte)'-', (byte)'-', (byte)'-', (byte)'-');
    hex.Encode(dst[0..], src[0..4]);
    hex.Encode(dst[9..], src[4..6]);
    hex.Encode(dst[14..], src[6..8]);
    hex.Encode(dst[19..], src[8..10]);
    hex.Encode(dst[24..], src[10..16]);
    return (dst, default);
}

internal static (any, error) textDecode(ref parameterStatus ps, slice<byte> s, oid.Oid typ) {
    switch (typ) {
    case var ᴛ when ᴛ == oid.T_char || ᴛ == oid.T_bpchar || ᴛ == oid.T_varchar || ᴛ == oid.T_text: {
        return ((@string)s, default);
    }
    case var ᴛ when ᴛ == oid.T_bytea: {
        var (b, err) = parseBytea(s);
        if (err != nil) {
            err = errors.New("pq: "u8 + err.Error());
        }
        return (b, err);
    }
    case var ᴛ when ᴛ == oid.T_timestamptz: {
        return parseTS(ps.currentLocation, (@string)s);
    }
    case var ᴛ when ᴛ == oid.T_timestamp || ᴛ == oid.T_date: {
        return parseTS(nil, (@string)s);
    }
    case var ᴛ when ᴛ == oid.T_time: {
        var (ᴛ3, ᴛ4) = parseTime(typ, s);
        return (ᴛ3, ᴛ4);
    }
    case var ᴛ when ᴛ == oid.T_timetz: {
        var (ᴛ5, ᴛ6) = parseTime(typ, s);
        return (ᴛ5, ᴛ6);
    }
    case var ᴛ when ᴛ == oid.T_bool: {
        return (s[0] == 't', default);
    }
    case var ᴛ when ᴛ == oid.T_int8 || ᴛ == oid.T_int4 || ᴛ == oid.T_int2: {
        var (i, err) = strconv.ParseInt((@string)s, 10, 64);
        if (err != nil) {
            err = errors.New("pq: "u8 + err.Error());
        }
        return (i, err);
    }
    case var ᴛ when ᴛ == oid.T_float4 || ᴛ == oid.T_float8: {
        var (f, err) = strconv.ParseFloat((@string)s, 64);
        if (err != nil) {
            err = errors.New("pq: "u8 + err.Error());
        }
        return (f, err);
    }}

    return (s, default);
}

internal static (slice<byte>, error) appendEncodedText(slice<byte> buf, any x) {
    switch (x.type()) {
    case int64 v: {
        return (strconv.AppendInt(buf, v, 10), default);
    }
    case float64 v: {
        return (strconv.AppendFloat(buf, v, (byte)'f', -1, 64), default);
    }
    case slice<byte> v: {
        var encodedBytea = encodeBytea(v);
        return (appendEscapedText(buf, (@string)encodedBytea), default);
    }
    case @string v: {
        return (appendEscapedText(buf, v), default);
    }
    case bool v: {
        return (strconv.AppendBool(buf, v), default);
    }
    case time.Time v: {
        return (appendꓸꓸꓸ(buf, formatTS(v)), default);
    }
    case null: {
        return (append(buf, ((@string)@"\N").ꓸꓸꓸ), default);
    }
    default: {
        var v = x;
        return (default, fmt.Errorf("pq: encode: unknown type for %T"u8, v));
    }}
}

internal static slice<byte> appendEscapedText(slice<byte> buf, @string text) {
    var escapeNeeded = false;
    nint startPos = 0;

    for (nint i = 0; i < len(text); i++) {
        var c = text[i];
        if (c == '\\' || c == '\n' || c == '\r' || c == '\t') {
            escapeNeeded = true;
            startPos = i;
            break;
        }
    }
    if (!escapeNeeded) {
        return append(buf, text.ꓸꓸꓸ);
    }

    var result = append(buf, text.slice(0, startPos).ꓸꓸꓸ);
    for (nint i = startPos; i < len(text); i++) {
        var c = text[i];
        switch (c) {
        case (byte)'\\': {
            result = append(result, (byte)'\\', (byte)'\\');
            break;
        }
        case (byte)'\n': {
            result = append(result, (byte)'\\', (byte)'n');
            break;
        }
        case (byte)'\r': {
            result = append(result, (byte)'\\', (byte)'r');
            break;
        }
        case (byte)'\t': {
            result = append(result, (byte)'\\', (byte)'t');
            break;
        }
        default: {
            result = append(result, c);
            break;
        }}

    }
    return result;
}

internal static partial (time.Time, error) parseTime(oid.Oid typ, slice<byte> s) {
    @string str = (@string)s;

    @string f = "15:04:05";
    if (typ == oid.T_timetz) {
        f = "15:04:05-07";
        nint c = strings.Count(str, ":");
        if (c > 3) {
            f = "15:04:05-07:00:00";
        } else if (c > 2) {
            f = "15:04:05-07:00";
        }
    }

    bool is2400Time = default;
    if (strings.HasPrefix(str, "24:00:00")) {
        is2400Time = true;
        if (len(str) > 8) {
            str = "00:00:00" + str[8..];
        } else {
            str = "00:00:00";
        }
    }

    var (t, err) = time.Parse(f, str);
    if (err != nil) {
        return (new time.Time(), errors.New("pq: "u8 + err.Error()));
    }
    if (is2400Time) {
        t = t.Add((time.Duration)(86400000000000L));
    }
    return (t, default);
}

internal static bool infinityTSEnabled = false;
internal static time.Time infinityTSNegative;
internal static time.Time infinityTSPositive;

public static void EnableInfinityTs(time.Time negative, time.Time positive) {
    if (infinityTSEnabled) {
        throw panic("pq: infinity timestamp already enabled");
    }
    if (!negative.Before(positive)) {
        throw panic("pq: infinity timestamp: negative value must be smaller (before) than positive");
    }
    infinityTSEnabled = true;
    infinityTSNegative = negative;
    infinityTSPositive = positive;
}

internal static void disableInfinityTS() {
    infinityTSEnabled = false;
}

internal static (any, error) parseTS(ж<time.Location> currentLocation, @string str) {
    switch (ᐧ) {
    case {} when str == "-infinity"u8: {
        if (infinityTSEnabled) {
            return (infinityTSNegative, default);
        }
        return (slice<byte>(str), default);
    }
    case {} when str == "infinity"u8: {
        if (infinityTSEnabled) {
            return (infinityTSPositive, default);
        }
        return (slice<byte>(str), default);
    }}

    var (t, err) = ParseTimestamp(currentLocation, str);
    if (err != nil) {
        err = errors.New("pq: "u8 + err.Error());
    }
    return (t, err);
}

public static (time.Time, error) ParseTimestamp(ж<time.Location> currentLocation, @string str) {
    return pqtime.Parse(currentLocation, str);
}

internal static slice<byte> formatTS(time.Time t) {
    if (infinityTSEnabled) {
        if (!t.After(infinityTSNegative)) {
            return slice<byte>("-infinity"u8);
        }
        if (!t.Before(infinityTSPositive)) {
            return slice<byte>("infinity"u8);
        }
    }
    return FormatTimestamp(t);
}

public static slice<byte> FormatTimestamp(time.Time t) {
    return pqtime.Format(t);
}

internal static (slice<byte> result, error err) parseBytea(slice<byte> s) {
    slice<byte> result = default;

    if (len(s) >= 2 && bytes.Equal(s[..2], slice<byte>("\\x"u8))) {
        s = s[2..];
        result = new slice<byte>(hex.DecodedLen(len(s)));
        var (_, errΔ1) = hex.Decode(result, s);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        return (result, default);
    }

    while (len(s) > 0) {
        if (s[0] == '\\') {
            if (len(s) >= 2 && s[1] == '\\') {
                result = append(result, (byte)'\\');
                s = s[2..];
                continue;
            }

            if (len(s) < 4) {
                return (default, fmt.Errorf("invalid bytea sequence %v"u8, s));
            }
            var (r, errΔ2) = strconv.ParseUint((@string)(s[1..4]), 8, 8);
            if (errΔ2 != nil) {
                return (default, fmt.Errorf("could not parse bytea value: %w"u8, errΔ2));
            }
            result = append(result, (byte)r);
            s = s[4..];
        } else {
            nint i = bytes.IndexByte(s, (byte)'\\');
            if (i == -1) {
                result = appendꓸꓸꓸ(result, s);
                break;
            }
            result = appendꓸꓸꓸ(result, s.slice(0, i));
            s = s.slice(i);
        }
    }
    return (result, default);
}

internal static slice<byte> /*result*/ encodeBytea(slice<byte> v) {
    slice<byte> result = default;

    result = new slice<byte>(2 + hex.EncodedLen(len(v)));
    result[0] = (byte)'\\';
    result[1] = (byte)'x';
    hex.Encode(result[2..], v);
    return result;
}

} // end pq_package
