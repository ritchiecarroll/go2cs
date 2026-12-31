namespace go.github.com.BurntSushi;

using fmt = fmt_package;
using math = math_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using utf8 = go.unicode.utf8_package;
using @internal = go.github.com.BurntSushi.toml.internal_package;
using go.github.com.BurntSushi.toml;
using go.unicode;
using ꓸꓸꓸany = variadic<any>;

partial class toml_package {

partial struct parser {
    internal ж<lexer> lx;
    internal Key context;
    internal @string currentKey;
    internal Position pos;
    internal slice<Key> ordered;
    internal map<@string, keyInfo> keyInfo;
    internal map<@string, any> mapping;
    internal map<@string, EmptyStruct> implicits;
}

partial struct keyInfo {
    internal Position pos;
    internal tomlType tomlType;
}

internal static (ж<parser> p, error err) parse(@string data) { ж<parser> p = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("parse.func1")] () => {
        var r = recover(); if (r != nil) {
            ref var pErr = ref heap<ParseError>(out var ᏑpErr);
            (pErr, var ok) = r._<ParseError>(ᐧ); if (ok) {
                pErr.input = data;
                err = pErr;
                return;
            }
            throw panic(r);
        }
    }, ref ᒐ);

    if (strings.HasPrefix(data, ((@string)(new byte[]{0xff, 0xfe}))) || strings.HasPrefix(data, ((@string)(new byte[]{0xfe, 0xff})))) {
        data = data[2..];
    } else if (strings.HasPrefix(data, ((@string)(new byte[]{0xef, 0xbb, 0xbf})))) {
        data = data[3..];
    }

    nint ex = 6;
    if (len(data) < 6) {
        ex = len(data);
    }
    nint i = strings.IndexRune(data.slice(0, ex), 0); if (i > -1) {
        (p, err) = (default, new ParseError(
            Message: "files cannot contain NULL bytes; probably using UTF-16; TOML files must be UTF-8",
            Position: new Position(Line: 1, Col: 1, Start: i, Len: 1),
            Line: 1,
            input: data
        )); goto ᒐdone;
    }

    p = Ꮡ(new parser(
        keyInfo: new map<@string, keyInfo>(),
        mapping: new map<@string, any>(),
        lx: lex(data),
        ordered: new slice<Key>(0),
        implicits: new map<@string, EmptyStruct>()
    ));
    for (;;) {
        var item = p.next();
        if (item.typ == itemEOF) {
            break;
        }
        p.topLevel(item);
    }

    (p, err) = (p, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (p, err); }

internal static partial void panicErr⁔(/*this*/ ref parser p, item it, error err) {
    throw panic(new ParseError(
        Message: err.Error(),
        err: err,
        Position: it.pos.withCol(p.lx.input),
        Line: it.pos.Len,
        LastKey: p.current()
    ));
}

internal static void panicItemf⁔(/*this*/ ref parser p, item it, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    throw panic(new ParseError(
        Message: fmt.Sprintf(format, v.ꓸꓸꓸ),
        Position: it.pos.withCol(p.lx.input),
        Line: it.pos.Len,
        LastKey: p.current()
    ));
}

internal static void panicf⁔(/*this*/ ref parser p, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    var evalᴛ1 = fmt.Sprintf(format, v.ꓸꓸꓸ);
    var evalᴛ2 = p.pos.withCol(p.lx.input);
    var evalᴛ3 = p.current();
    throw panic(new ParseError(
        Message: evalᴛ1,
        Position: evalᴛ2,
        Line: p.pos.Line,
        LastKey: evalᴛ3
    ));
}

internal static partial item next⁔(/*this*/ ref parser p) {
    var it = p.lx.nextItem();
    if (it.typ == itemError) {
        if (it.err != nil) {
            throw panic(new ParseError(
                Message: it.err.Error(),
                err: it.err,
                Position: it.pos.withCol(p.lx.input),
                Line: it.pos.Line,
                LastKey: p.current()
            ));
        }

        p.panicItemf(it, "%s", it.val);
    }
    return it;
}

internal static item nextPos⁔(/*this*/ ref parser p) {
    var it = p.next();
    p.pos = it.pos;
    return it;
}

internal static void bug⁔(/*this*/ ref parser p, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    throw panic(fmt.Sprintf("BUG: "u8 + format + "\n\n"u8, v.ꓸꓸꓸ));
}

internal static item expect⁔(/*this*/ ref parser p, itemType typ) {
    var it = p.next();
    p.assertEqual(typ, it.typ);
    return it;
}

internal static void assertEqual⁔(/*this*/ ref parser p, itemType expected, itemType got) {
    if (expected != got) {
        p.bug("Expected '%s' but got '%s'.", expected, got);
    }
}

internal static void topLevel⁔(/*this*/ ref parser p, item item) {
    var keyᴷ = new stackAppend<@string>();

    switch (item.typ) {
    case var ᴛ when ᴛ == itemCommentStart: {
        p.expect(itemText);
        break;
    }
    case var ᴛ when ᴛ == itemTableStart: {
        var name = p.nextPos();

        Key key = default;
        for (; name.typ != itemTableEnd && name.typ != itemEOF; name = p.next()) {
            key = append(key, p.keyString(name));
        }
        p.assertEqual(itemTableEnd, name.typ);

        p.addContext(key, false);
        p.setType("", tomlHash, item.pos);
        p.ordered = append(p.ordered, key);
        break;
    }
    case var ᴛ when ᴛ == itemArrayTableStart: {
        var name = p.nextPos();

        Key key = default;
        for (; name.typ != itemArrayTableEnd && name.typ != itemEOF; name = p.next()) {
            key = append(key, p.keyString(name));
        }
        p.assertEqual(itemArrayTableEnd, name.typ);

        p.addContext(key, true);
        p.setType("", tomlArrayHash, item.pos);
        p.ordered = append(p.ordered, key);
        break;
    }
    case var ᴛ when ᴛ == itemKeyStart: {
        var outerContext = p.context;
        var k = p.nextPos();
        Key key = default;
        for (; k.typ != itemKeyEnd && k.typ != itemEOF; k = p.next()) {
            key = append(keyᴷ, key, p.keyString(k));
        }
        p.assertEqual(itemKeyEnd, k.typ);

        p.currentKey = key.last();

        var context = key.parent();
        foreach (var i in range(len(context))) {
            p.addImplicitContext(appendꓸꓸꓸ(p.context, context.slice(i, i + 1)));
        }
        var evalᴛ1 = p.context.add(p.currentKey);
        p.ordered = append(p.ordered, evalᴛ1);

        var vItem = p.next();
        var (val, typ) = p.value(vItem, false);
        p.setValue(p.currentKey, val);
        p.setType(p.currentKey, typ, vItem.pos);

        p.context = outerContext;
        p.currentKey = "";
        break;
    }
    default: {
        p.bug("Unexpected type at top level: %s", item.typ);
        break;
    }}

}

internal static @string keyString⁔(/*this*/ ref parser p, item it) {
    switch (it.typ) {
    case var ᴛ when ᴛ == itemText: {
        return it.val;
    }
    case var ᴛ when ᴛ == itemString || ᴛ == itemStringEsc || ᴛ == itemMultilineString || ᴛ == itemRawString || ᴛ == itemRawMultilineString: {
        var (s, _) = p.value(it, false);
        return s._<@string>();
    }
    default: {
        p.bug("Unexpected key type: %s", it.typ);
        break;
    }}

    throw panic("unreachable");
}

internal static ж<strings.Replacer> datetimeRepl;
internal static void initᴛdatetimeRepl() { datetimeRepl = strings.NewReplacer(
    "z", "Z",
    "t", "T",
    " ", "T"); }

internal static (any, tomlType) value⁔(/*this*/ ref parser p, item it, bool parentIsArray) {
    switch (it.typ) {
    case var ᴛ when ᴛ == itemString: {
        return (it.val, p.typeOfPrimitive(it));
    }
    case var ᴛ when ᴛ == itemStringEsc: {
        return (p.replaceEscapes(it, it.val), p.typeOfPrimitive(it));
    }
    case var ᴛ when ᴛ == itemMultilineString: {
        return (p.replaceEscapes(it, p.stripEscapedNewlines(stripFirstNewline(it.val))), p.typeOfPrimitive(it));
    }
    case var ᴛ when ᴛ == itemRawString: {
        return (it.val, p.typeOfPrimitive(it));
    }
    case var ᴛ when ᴛ == itemRawMultilineString: {
        return (stripFirstNewline(it.val), p.typeOfPrimitive(it));
    }
    case var ᴛ when ᴛ == itemInteger: {
        return p.valueInteger(it);
    }
    case var ᴛ when ᴛ == itemFloat: {
        return p.valueFloat(it);
    }
    case var ᴛ when ᴛ == itemBool: {
        var exprᴛ2 = it.val;
        switch (ᐧ) {
        case {} when exprᴛ2 == "true"u8: {
            return (true, p.typeOfPrimitive(it));
        }
        case {} when exprᴛ2 == "false"u8: {
            return (false, p.typeOfPrimitive(it));
        }
        default: {
            p.bug("Expected boolean value, but got '%s'.", it.val);
            break;
        }}

        break;
    }
    case var ᴛ when ᴛ == itemDatetime: {
        return p.valueDatetime(it);
    }
    case var ᴛ when ᴛ == itemArray: {
        return p.valueArray(it);
    }
    case var ᴛ when ᴛ == itemInlineTableStart: {
        return p.valueInlineTable(it, parentIsArray);
    }
    default: {
        p.bug("Unexpected value type: %s", it.typ);
        break;
    }}

    throw panic("unreachable");
}

internal static (any, tomlType) valueInteger⁔(/*this*/ ref parser p, item it) {
    if (!numUnderscoresOK(it.val)) {
        p.panicItemf(it, "Invalid integer %q: underscores must be surrounded by digits", it.val);
    }
    if (numHasLeadingZero(it.val)) {
        p.panicItemf(it, "Invalid integer %q: cannot have leading zeroes", it.val);
    }

    var (num, err) = strconv.ParseInt(it.val, 0, 64);
    if (err != nil) {
        var (e, ok) = err._<ж<strconv.NumError>>(ᐧ); if (ok && AreEqual(e.Err, strconv.ErrRange)) {
            p.panicErr(it, new errParseRange(i: it.val, size: "int64"));
        } else {
            p.bug("Expected integer value, but got '%s'.", it.val);
        }
    }
    return (num, p.typeOfPrimitive(it));
}

internal static (any, tomlType) valueFloat⁔(/*this*/ ref parser p, item it) {
    var parts = strings.FieldsFunc(it.val, [GoFunc("(*parser).valueFloat.func1")] (rune r) => {
        switch (r) {
        case '.' or 'e' or 'E': {
            return true;
        }}

        return false;
    });
    foreach (var (_, part) in range(parts)) {
        if (!numUnderscoresOK(part)) {
            p.panicItemf(it, "Invalid float %q: underscores must be surrounded by digits", it.val);
        }
    }
    if (len(parts) > 0 && numHasLeadingZero(parts[0])) {
        p.panicItemf(it, "Invalid float %q: cannot have leading zeroes", it.val);
    }
    if (!numPeriodsOK(it.val)) {
        p.panicItemf(it, "Invalid float %q: '.' must be followed by one or more digits", it.val);
    }
    @string val = strings.Replace(it.val, "_", "", -1);
    var signbit = false;
    if (val == "+nan"u8 || val == "-nan"u8) {
        signbit = val == "-nan"u8;
        val = "nan";
    }
    var (num, err) = strconv.ParseFloat(val, 64);
    if (err != nil) {
        var (e, ok) = err._<ж<strconv.NumError>>(ᐧ); if (ok && AreEqual(e.Err, strconv.ErrRange)) {
            p.panicErr(it, new errParseRange(i: it.val, size: "float64"));
        } else {
            p.panicItemf(it, "Invalid float value: %q", it.val);
        }
    }
    if (signbit) {
        num = math.Copysign(num, -1D);
    }
    return (num, p.typeOfPrimitive(it));
}


partial struct dtTypesᴛ1 /*dyn*/ {
    internal @string fmt;
    internal ж<time.Location> zone;
}
internal static slice<dtTypesᴛ1> dtTypes;
internal static void initᴛdtTypes() { dtTypes = [
    new(time.RFC3339Nano, time.Local),
    new("2006-01-02T15:04:05.999999999", @internal.LocalDatetime),
    new("2006-01-02", @internal.LocalDate),
    new("15:04:05.999999999", @internal.LocalTime),
    new("2006-01-02T15:04Z07:00", time.Local),
    new("2006-01-02T15:04", @internal.LocalDatetime),
    new("15:04", @internal.LocalTime)
]; }

internal static (any, tomlType) valueDatetime⁔(/*this*/ ref parser p, item it) {
    it.val = datetimeRepl.Replace(it.val);
    time.Time t = default;
    bool ok = default;
    error err = default;
    foreach (var (_, dt) in range(dtTypes)) {
        (t, err) = time.ParseInLocation(dt.fmt, it.val, dt.zone);
        if (err == nil) {
            if (missingLeadingZero(it.val, dt.fmt)) {
                p.panicErr(it, new errParseDate(it.val));
            }
            ok = true;
            break;
        }
    }
    if (!ok) {
        p.panicErr(it, new errParseDate(it.val));
    }
    return (t, p.typeOfPrimitive(it));
}

internal static bool missingLeadingZero(@string d, @string l) {
    foreach (var (i, c) in range(slice<byte>(l))) {
        if (c == '.' || c == 'Z') {
            return false;
        }
        if ((c < '0' || c > '9') && d[i] != c) {
            return true;
        }
    }
    return false;
}

internal static (any, tomlType) valueArray⁔(/*this*/ ref parser p, item it) {
    p.setType(p.currentKey, tomlArray, it.pos);

    slice<any> Δarray = new slice<any>(0, 2);
    for (it = p.next(); it.typ != itemArrayEnd; it = p.next()) {
        if (it.typ == itemCommentStart) {
            p.expect(itemText);
            continue;
        }

        var (val, typ) = p.value(it, true);
        Δarray = append(Δarray, val);

        _ = typ;
    }
    return (Δarray, tomlArray);
}

internal static (any, tomlType) valueInlineTable⁔(/*this*/ ref parser p, item it, bool parentIsArray) {
    var keyᴷ = new stackAppend<@string>();

    map<@string, any> topHash = new map<@string, any>();
    Key outerContext = p.context;
    @string outerKey = p.currentKey;

    p.context = append(p.context, p.currentKey);
    var prevContext = p.context;
    p.currentKey = "";

    p.addImplicit(p.context);
    p.addContext(p.context, parentIsArray);

    for (var itΔ1 = p.next(); itΔ1.typ != itemInlineTableEnd; itΔ1 = p.next()) {
        if (itΔ1.typ == itemCommentStart) {
            p.expect(itemText);
            continue;
        }

        var k = p.nextPos();
        Key key = default;
        for (; k.typ != itemKeyEnd && k.typ != itemEOF; k = p.next()) {
            key = append(keyᴷ, key, p.keyString(k));
        }
        p.assertEqual(itemKeyEnd, k.typ);

        p.currentKey = key.last();

        var context = key.parent();
        foreach (var i in range(len(context))) {
            p.addImplicitContext(appendꓸꓸꓸ(p.context, context.slice(i, i + 1)));
        }
        var evalᴛ1 = p.context.add(p.currentKey);
        p.ordered = append(p.ordered, evalᴛ1);

        var (val, typ) = p.value(p.next(), false);
        p.setValue(p.currentKey, val);
        p.setType(p.currentKey, typ, itΔ1.pos);

        var hash = topHash;
        foreach (var (_, c) in range<@string>(context)) {
            var (h, ok) = hash[c, ꟷ];
            if (!ok) {
                h = new map<@string, any>();
                hash[c] = h;
            }
            (hash, ok) = h._<map<@string, any>>(ᐧ);
            if (!ok) {
                p.panicf("%q is not a table", p.context);
            }
        }
        hash[p.currentKey] = val;

        p.context = prevContext;
    }
    p.context = outerContext;
    p.currentKey = outerKey;
    return (topHash, tomlHash);
}

internal static bool numHasLeadingZero(@string s) {
    if (len(s) > 1 && s[0] == '0' && !(s[1] == 'b' || s[1] == 'o' || s[1] == 'x')) {
        return true;
    }
    if (len(s) > 2 && (s[0] == '-' || s[0] == '+') && s[1] == '0') {
        return true;
    }
    return false;
}

internal static bool numUnderscoresOK(@string s) {
    switch (ᐧ) {
    case {} when s == "nan"u8 || s == "+nan"u8 || s == "-nan"u8 || s == "inf"u8 || s == "-inf"u8 || s == "+inf"u8: {
        return true;
    }}

    var accept = false;
    foreach (var (_, r) in s) {
        if (r == '_') {
            if (!accept) {
                return false;
            }
        }

        accept = isHex(r);
    }
    return accept;
}

internal static bool numPeriodsOK(@string s) {
    var period = false;
    foreach (var (_, r) in s) {
        if (period && !isDigit(r)) {
            return false;
        }
        period = r == '.';
    }
    return !period;
}

internal static void addContext⁔(/*this*/ ref parser p, Key key, bool Δarray) {
    var hashContext = p.mapping;
    var keyContext = new Key(0, len(key) - 1);

    foreach (var (_, k) in range<@string>(key.parent())) {
        var (_, ok) = hashContext[k, ꟷ];
        keyContext = append(keyContext, k);

        if (!ok) {
            p.addImplicit(keyContext);
            hashContext[k] = new map<@string, any>();
        }

        switch (hashContext[k].type()) {
        case slice<map<@string, any>> t: {
            hashContext = t[len(t) - 1];
            break;
        }
        case map<@string, any> t: {
            hashContext = t;
            break;
        }
        default: {
            var t = hashContext[k];
            p.panicf("Key '%s' was already created as a hash.", keyContext);
            break;
        }}
    }

    p.context = keyContext;
    if (Δarray) {
        @string k = key.last();
        if (hashContext[k, ꟷ] is not (_, true)) {
            hashContext[k] = new slice<map<@string, any>>(0, 4);
        }

        if (hashContext[k]._<slice<map<@string, any>>>(out var hash)) {
            hashContext[k] = append(hash, new map<@string, any>());
        } else {
            p.panicf("Key '%s' was already created and cannot be used as an array.", key);
        }
    } else {
        p.setValue(key.last(), new map<@string, any>());
    }
    var evalᴛ1 = key.last();
    p.context = append(p.context, evalᴛ1);
}

internal static void setValue⁔(/*this*/ ref parser p, @string key, any value) {
    any tmpHash = default;
    bool ok = default;
    map<@string, any> hash = p.mapping;
    Key keyContext = new Key(0, len(p.context) + 1);
    foreach (var (_, k) in range<@string>(p.context)) {
        keyContext = append(keyContext, k);
        (tmpHash, ok) = hash[k, ꟷ]; if (!ok) {
            p.bug("Context for key '%s' has not been established.", keyContext);
        }
        switch (tmpHash.type()) {
        case slice<map<@string, any>> t: {
            hash = t[len(t) - 1];
            break;
        }
        case map<@string, any> t: {
            hash = t;
            break;
        }
        default: {
            var t = tmpHash;
            p.panicf("Key '%s' has already been defined.", keyContext);
            break;
        }}
    }
    keyContext = append(keyContext, key);

    var (_, okΔ1) = hash[key, ꟷ]; if (okΔ1) {
        if (p.isArray(keyContext)) {
            if (!p.isImplicit(keyContext)) {
                var (_, okΔ2) = hash[key, ꟷ]; if (okΔ2) {
                    p.panicf("Key '%s' has already been defined.", keyContext);
                }
            }
            p.removeImplicit(keyContext);
            hash[key] = value;
            return;
        }
        if (p.isImplicit(keyContext)) {
            p.removeImplicit(keyContext);
            return;
        }
        p.panicf("Key '%s' has already been defined.", keyContext);
    }

    hash[key] = value;
}

internal static void setType⁔(/*this*/ ref parser p, @string key, tomlType typ, Position pos) {
    var keyContextᴷ = new stackAppend<@string>();

    var keyContext = new Key(0, len(p.context) + 1);
    keyContext = appendꓸꓸꓸ(keyContext, p.context);
    if (len(key) > 0) {
        keyContext = append(keyContextᴷ, keyContext, key);
    }
    if (len(keyContext) == 0) {
        keyContext = new Key(new @string[]{""}.slice());
    }
    var evalᴛ1 = keyContext.String();
    p.keyInfo[evalᴛ1] = new keyInfo(tomlType: typ, pos: pos);
}

internal static void addImplicit⁔(/*this*/ ref parser p, Key key) {
    var evalᴛ1 = key.String();
    p.implicits[evalᴛ1] = new EmptyStruct();
}

internal static void removeImplicit⁔(/*this*/ ref parser p, Key key) {
    var evalᴛ1 = key.String();
    delete(p.implicits, evalᴛ1);
}

internal static bool isImplicit⁔(/*this*/ ref parser p, Key key) {
    var evalᴛ1 = key.String();
    var (_, ok) = p.implicits[evalᴛ1, ꟷ];
    return ok;
}

internal static bool isArray⁔(/*this*/ ref parser p, Key key) {
    var evalᴛ1 = key.String();
    return AreEqual(p.keyInfo[evalᴛ1].tomlType, tomlArray);
}

internal static void addImplicitContext⁔(/*this*/ ref parser p, Key key) {
    p.addImplicit(key);
    p.addContext(key, false);
}

internal static @string current⁔(/*this*/ ref parser p) {
    if (len(p.currentKey) == 0) {
        return p.context.String();
    }
    if (len(p.context) == 0) {
        return p.currentKey;
    }
    return fmt.Sprintf("%s.%s"u8, p.context, p.currentKey);
}

internal static @string stripFirstNewline(@string s) {
    if (len(s) > 0 && s[0] == '\n') {
        return s[1..];
    }
    if (len(s) > 1 && s[0] == '\r' && s[1] == '\n') {
        return s[2..];
    }
    return s;
}

internal static @string stripEscapedNewlines⁔(/*this*/ ref parser p, @string s) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    nint i = default;
    Ꮡb.Grow(len(s));
    for (;;) {
        nint ix = strings.Index(s.slice(i), @"\");
        if (ix < 0) {
            Ꮡb.WriteString(s);
            return b.String();
        }
        i += ix;

        if (len(s) > i + 1 && s[i + 1] == '\\') {
            i += 2;
            continue;
        }
        nint j = i + 1;
whitespaceLoop:
        for (; j < len(s); j++) {
            switch (s[j]) {
            case (byte)' ' or (byte)'\t' or (byte)'\r' or (byte)'\n': {
                break;
            }
            default: {
                goto break_whitespaceLoop;
                break;
            }}

continue_whitespaceLoop:;
        }
break_whitespaceLoop:;
        if (j == i + 1) {
            i++;
            continue;
        }
        if (!strings.Contains(s.slice(i, j), "\n")) {
            i++;
            continue;
        }
        Ꮡb.WriteString(s.slice(0, i));
        s = s.slice(j);
        i = 0;
    }
}

internal static @string replaceEscapes⁔(/*this*/ ref parser p, item it, @string str) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    nint skip = 0;
    Ꮡb.Grow(len(str));
    foreach (var (i, c) in str) {
        if (skip > 0) {
            skip--;
            continue;
        }
        if (c != '\\') {
            Ꮡb.WriteRune(c);
            continue;
        }

        if (i >= len(str)) {
            p.bug("Escape sequence at end of string.");
            return "";
        }
        switch (str[i + 1]) {
        default: {
            p.bug("Expected valid escape code after \\, but got %q.", str[i + 1]);
            break;
        }
        case (byte)' ' or (byte)'\t': {
            p.panicItemf(it, "invalid escape: '\\%c'", str[i + 1]);
            break;
        }
        case (byte)'b': {
            Ꮡb.WriteByte(0x08);
            skip = 1;
            break;
        }
        case (byte)'t': {
            Ꮡb.WriteByte(0x09);
            skip = 1;
            break;
        }
        case (byte)'n': {
            Ꮡb.WriteByte(0x0a);
            skip = 1;
            break;
        }
        case (byte)'f': {
            Ꮡb.WriteByte(0x0c);
            skip = 1;
            break;
        }
        case (byte)'r': {
            Ꮡb.WriteByte(0x0d);
            skip = 1;
            break;
        }
        case (byte)'e': {
            Ꮡb.WriteByte(0x1b);
            skip = 1;
            break;
        }
        case (byte)'"': {
            Ꮡb.WriteByte(0x22);
            skip = 1;
            break;
        }
        case (byte)'\\': {
            Ꮡb.WriteByte(0x5c);
            skip = 1;
            break;
        }
        case (byte)'x': {
            var escaped = p.asciiEscapeToUnicode(it, str.slice(i + 2, i + 4));
            Ꮡb.WriteRune(escaped);
            skip = 3;
            break;
        }
        case (byte)'u': {
            var escaped = p.asciiEscapeToUnicode(it, str.slice(i + 2, i + 6));
            Ꮡb.WriteRune(escaped);
            skip = 5;
            break;
        }
        case (byte)'U': {
            var escaped = p.asciiEscapeToUnicode(it, str.slice(i + 2, i + 10));
            Ꮡb.WriteRune(escaped);
            skip = 9;
            break;
        }}

    }
    return b.String();
}

internal static rune asciiEscapeToUnicode⁔(/*this*/ ref parser p, item it, @string s) {
    var (hex, err) = strconv.ParseUint(strings.ToLower(s), 16, 32);
    if (err != nil) {
        p.bug("Could not parse '%s' as a hexadecimal number, but the lexer claims it's OK: %s", s, err);
    }
    if (!utf8.ValidRune((rune)hex)) {
        p.panicItemf(it, "Escaped character '\\u%s' is not valid UTF-8.", s);
    }
    return (rune)hex;
}

} // end toml_package
