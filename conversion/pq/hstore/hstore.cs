namespace go.github.com.lib.pq;

using bytes = bytes_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using binary = encoding.binary_package;
using math = math_package;
using strings = strings_package;
using database;
using database.sql;
using encoding;

partial class hstore_package {

partial struct Hstore {
    public map<@string, sql.NullString> Map;
}

internal static error Scan⁔(/*this*/ ref Hstore h, any value) {
    if (value == nil) {
        h.Map = default;
        return default;
    }
    h.Map = new map<@string, sql.NullString>();
    byte b = default;
    var pair = slice<slice<byte>>([[], []]);
    nint pi = 0;
    var inQuote = false;
    var didQuote = false;
    var sawSlash = false;
    nint bindex = 0;
    foreach (var (iᴛ1, vᴛ1) in range(value._<slice<byte>>())) {
        bindex = iᴛ1;
        b = vᴛ1;

        if (sawSlash) {
            pair[pi] = append(pair[pi], b);
            sawSlash = false;
            continue;
        }

        switch (b) {
        case (byte)'\\': {
            sawSlash = true;
            continue;
            break;
        }
        case (byte)'"': {
            inQuote = !inQuote;
            if (!didQuote) {
                didQuote = true;
            }
            continue;
            break;
        }
        default: {
            if (!inQuote) {
                switch (b) {
                case (byte)' ' or (byte)'\t' or (byte)'\n' or (byte)'\r': {
                    continue;
                    break;
                }
                case (byte)'=': {
                    continue;
                    break;
                }
                case (byte)'>': {
                    pi = 1;
                    didQuote = false;
                    continue;
                    break;
                }
                case (byte)',': {
                    @string s = (@string)pair[1];
                    if (!didQuote && len(s) == 4 && strings.ToLower(s) == "null"u8) {
                        h.Map[((@string)pair[0])] = new sql.NullString(String: "", Valid: false);
                    } else {
                        h.Map[((@string)pair[0])] = new sql.NullString(String: ((@string)pair[1]), Valid: true);
                    }
                    pair[0] = [];
                    pair[1] = [];
                    pi = 0;
                    continue;
                    break;
                }}

            }
            break;
        }}

        pair[pi] = append(pair[pi], b);
    }
    if (bindex > 0) {
        @string s = (@string)pair[1];
        if (!didQuote && len(s) == 4 && strings.ToLower(s) == "null"u8) {
            h.Map[((@string)pair[0])] = new sql.NullString(String: "", Valid: false);
        } else {
            h.Map[((@string)pair[0])] = new sql.NullString(String: ((@string)pair[1]), Valid: true);
        }
    }
    return default;
}

internal static ж<strings.Replacer> hQuoteRepl = strings.NewReplacer("\\", "\\\\", "\"", "\\\"");

internal static void hQuote(ж<bytes.Buffer> Ꮡb, any s) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string str = default;
    switch (s.type()) {
    case sql.NullString v: {
        if (!v.Valid) {
            b.WriteString("NULL");
            return;
        }
        str = v.String;
        break;
    }
    case @string v: {
        str = v;
        break;
    }
    default: {
        var v = s;
        throw panic("not a string or sql.NullString");
        break;
    }}

    b.WriteByte((byte)'"');
    b.WriteString(hQuoteRepl.Replace(str));
    b.WriteByte((byte)'"');
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Hstore h) {
    if (h.Map == nil) {
        return (default, default);
    }
    if (len(h.Map) == 0) {
        return (slice<byte>(""u8), default);
    }

    var b = @new<bytes.Buffer>();
    b.Grow(len(h.Map) * 8);
    foreach (var (k, v) in h.Map) {
        if (b.Len() > 0) {
            b.WriteByte((byte)',');
        }
        hQuote(b, k);
        b.WriteString("=>");
        hQuote(b, v);
    }
    return (b.Bytes(), default);
}

internal static (slice<byte>, error) BinaryValue⁔(/*this*/ Hstore h) {
    if (h.Map == nil) {
        return (default, default);
    }

    var b = new slice<byte>(0, len(h.Map) * 12);
    b = binary.BigEndian.AppendUint32(b, (uint32)len(h.Map));
    foreach (var (k, v) in h.Map) {
        b = binary.BigEndian.AppendUint32(b, (uint32)len(k));
        b = append(b, k.ꓸꓸꓸ);
        if (v.Valid) {
            b = binary.BigEndian.AppendUint32(b, (uint32)len(v.String));
            b = append(b, v.String.ꓸꓸꓸ);
        } else {
            b = binary.BigEndian.AppendUint32(b, math.MaxUint32);
        }
    }
    return (b, default);
}

} // end hstore_package
