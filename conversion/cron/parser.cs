namespace go.github.com.robfig.cron.v3;

using fmt = fmt_package;
using math = math_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;

partial class cron_package {

partial struct ParseOption /*num:nint*/;

public static ParseOption Second => /* 1 << iota */ 1;
public static ParseOption SecondOptional => 2;
public static ParseOption Minute => 4;
public static ParseOption Hour => 8;
public static ParseOption Dom => 16;
public static ParseOption Month => 32;
public static ParseOption Dow => 64;
public static ParseOption DowOptional => 128;
public static ParseOption Descriptor => 256;

internal static slice<ParseOption> places = [
    Second,
    Minute,
    Hour,
    Dom,
    Month,
    Dow
];

internal static slice<@string> defaults = [
    "0",
    "0",
    "0",
    "*",
    "*",
    "*"
];

partial struct Parser {
    internal ParseOption options;
}

public static Parser NewParser(ParseOption options) {
    nint optionals = 0;
    if ((ParseOption)(options & DowOptional) > 0) {
        optionals++;
    }
    if ((ParseOption)(options & SecondOptional) > 0) {
        optionals++;
    }
    if (optionals > 1) {
        throw panic("multiple optionals may not be configured");
    }
    return new Parser(options);
}

internal static (Schedule, error) Parse⁔(/*this*/ Parser p, @string spec) {
    if (len(spec) == 0) {
        return (default, fmt.Errorf("empty spec string"u8));
    }

    ж<time.Location> loc = time.Local;
    if (strings.HasPrefix(spec, "TZ=") || strings.HasPrefix(spec, "CRON_TZ=")) {
        error errΔ1 = default;
        nint i = strings.Index(spec, " ");
        nint eq = strings.Index(spec, "=");
        (loc, errΔ1) = time.LoadLocation(spec.slice(eq + 1, i)); if (errΔ1 != nil) {
            return (default, fmt.Errorf("provided bad location %s: %v"u8, spec.slice(eq + 1, i), errΔ1));
        }
        spec = strings.TrimSpace(spec.slice(i));
    }

    if (strings.HasPrefix(spec, "@")) {
        if ((ParseOption)(p.options & Descriptor) == 0) {
            return (default, fmt.Errorf("parser does not accept descriptors: %v"u8, spec));
        }
        return parseDescriptor(spec, loc);
    }

    var fields = strings.Fields(spec);

    ref var err = ref heap<error>(out var Ꮡerr);
    (fields, err) = normalizeFields(fields, p.options);
    if (err != nil) {
        return (default, err);
    }

    [GoFunc("Parser.Parse.func1")] uint64 field(@string fieldΔ1, bounds r) {
        if (Ꮡerr.ValueSlot != nil) {
            return (uint64)(0);
        }
        uint64 bits = default;
        (bits, Ꮡerr.ValueSlot) = getField(fieldΔ1, r);
        return bits;
    }

    ref var second = ref heap(new uint64(), out var Ꮡsecond);

    second = field(fields[0], seconds);
    ref var minute = ref heap(new uint64(), out var Ꮡminute);

    minute = field(fields[1], minutes);
    ref var hour = ref heap(new uint64(), out var Ꮡhour);

    hour = field(fields[2], hours);
    ref var dayofmonth = ref heap(new uint64(), out var Ꮡdayofmonth);

    dayofmonth = field(fields[3], dom);
    ref var month = ref heap(new uint64(), out var Ꮡmonth);

    month = field(fields[4], months);
    ref var dayofweek = ref heap(new uint64(), out var Ꮡdayofweek);

    dayofweek = field(fields[5], dow);
    if (err != nil) {
        return (default, err);
    }

    return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
        Second: second,
        Minute: minute,
        Hour: hour,
        Dom: dayofmonth,
        Month: month,
        Dow: dayofweek,
        Location: loc
    ))), default);
}

internal static (slice<@string>, error) normalizeFields(slice<@string> fields, ParseOption options) {
    nint optionals = 0;
    if ((ParseOption)(options & SecondOptional) > 0) {
        options |= (ParseOption)(Second);
        optionals++;
    }
    if ((ParseOption)(options & DowOptional) > 0) {
        options |= (ParseOption)(Dow);
        optionals++;
    }
    if (optionals > 1) {
        return (default, fmt.Errorf("multiple optionals may not be configured"u8));
    }

    nint max = 0;
    foreach (var (_, place) in range(places)) {
        if ((ParseOption)(options & place) > 0) {
            max++;
        }
    }
    nint min = max - optionals;

    nint count = len(fields); if (count < min || count > max) {
        if (min == max) {
            return (default, fmt.Errorf("expected exactly %d fields, found %d: %s"u8, min, count, fields));
        }
        return (default, fmt.Errorf("expected %d to %d fields, found %d: %s"u8, min, max, count, fields));
    }

    if (min < max && len(fields) == min) {
        switch (ᐧ) {
        case {} when (ParseOption)(options & DowOptional) > 0: {
            fields = append(fields, defaults[5]);
            break;
        }
        case {} when (ParseOption)(options & SecondOptional) > 0: {
            fields = appendꓸꓸꓸ(slice<@string>([defaults[0]]), fields);
            break;
        }
        default: {
            return (default, fmt.Errorf("unknown optional field"u8));
        }}

    }

    nint n = 0;
    var expandedFields = new slice<@string>(len(places));
    copy(expandedFields, defaults);
    foreach (var (i, place) in range(places)) {
        if ((ParseOption)(options & place) > 0) {
            expandedFields[i] = fields[n];
            n++;
        }
    }
    return (expandedFields, default);
}

internal static Parser standardParser;
internal static void initᴛstandardParser() { standardParser = NewParser(
    (ParseOption)((ParseOption)((ParseOption)((ParseOption)((ParseOption)(Minute | Hour) | Dom) | Month) | Dow) | Descriptor)); }

public static (Schedule, error) ParseStandard(@string standardSpec) {
    return standardParser.Parse(standardSpec);
}

internal static (uint64, error) getField(@string field, bounds r) {
    uint64 bits = default;
    var ranges = strings.FieldsFunc(field, [GoFunc("getField.func1")] (rune rΔ1) => rΔ1 == ',');
    foreach (var (_, expr) in range(ranges)) {
        var (bit, err) = getRange(expr, r);
        if (err != nil) {
            return (bits, err);
        }
        bits |= (uint64)(bit);
    }
    return (bits, default);
}

internal static (uint64, error) getRange(@string expr, bounds r) {
    nuint start = default, end = default, step = default;
    slice<@string> rangeAndStep = strings.Split(expr, "/");
    slice<@string> lowAndHigh = strings.Split(rangeAndStep[0], "-");
    bool singleDigit = len(lowAndHigh) == 1;
    error err = default;

    uint64 extra = default;
    if (lowAndHigh[0] == "*" || lowAndHigh[0] == "?") {
        start = r.min;
        end = r.max;
        extra = starBit;
    } else {
        (start, err) = parseIntOrName(lowAndHigh[0], r.names);
        if (err != nil) {
            return (0, err);
        }
        switch (len(lowAndHigh)) {
        case 1: {
            end = start;
            break;
        }
        case 2: {
            (end, err) = parseIntOrName(lowAndHigh[1], r.names);
            if (err != nil) {
                return (0, err);
            }
            break;
        }
        default: {
            return (0, fmt.Errorf("too many hyphens: %s"u8, expr));
        }}

    }

    switch (len(rangeAndStep)) {
    case 1: {
        step = 1;
        break;
    }
    case 2: {
        (step, err) = mustParseInt(rangeAndStep[1]);
        if (err != nil) {
            return (0, err);
        }

        if (singleDigit) {
            end = r.max;
        }
        if (step > 1) {
            extra = 0;
        }
        break;
    }
    default: {
        return (0, fmt.Errorf("too many slashes: %s"u8, expr));
    }}

    if (start < r.min) {
        return (0, fmt.Errorf("beginning of range (%d) below minimum (%d): %s"u8, start, r.min, expr));
    }
    if (end > r.max) {
        return (0, fmt.Errorf("end of range (%d) above maximum (%d): %s"u8, end, r.max, expr));
    }
    if (start > end) {
        return (0, fmt.Errorf("beginning of range (%d) beyond end of range (%d): %s"u8, start, end, expr));
    }
    if (step == 0) {
        return (0, fmt.Errorf("step of range should be a positive number: %s"u8, expr));
    }

    return (getBits(start, end, step) | extra, default);
}

internal static (nuint, error) parseIntOrName(@string expr, map<@string, nuint> names) {
    if (names != nil) {
        var (namedInt, ok) = names[strings.ToLower(expr), ꟷ]; if (ok) {
            return (namedInt, default);
        }
    }
    return mustParseInt(expr);
}

internal static (nuint, error) mustParseInt(@string expr) {
    var (num, err) = strconv.Atoi(expr);
    if (err != nil) {
        return (0, fmt.Errorf("failed to parse int from %s: %s"u8, expr, err));
    }
    if (num < 0) {
        return (0, fmt.Errorf("negative number (%d) not allowed: %s"u8, num, expr));
    }

    return ((nuint)num, default);
}

internal static uint64 getBits(nuint min, nuint max, nuint step) {
    uint64 bits = default;

    if (step == 1) {
        return ~(((uint64)math.MaxUint64).Lsh((max + 1))) & (((uint64)math.MaxUint64).Lsh(min));
    }

    for (nuint i = min; i <= max; i += step) {
        bits |= (uint64)(((uint64)1).Lsh(i));
    }
    return bits;
}

internal static uint64 all(bounds r) {
    return getBits(r.min, r.max, 1) | (uint64)starBit;
}

internal static (Schedule, error) parseDescriptor(@string descriptor, ж<time.Location> loc) {
    switch (ᐧ) {
    case {} when descriptor == "@yearly"u8 || descriptor == "@annually"u8: {
        var evalᴛ1 = all(dow);
        return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
            Second: ((uint64)1).Lsh(seconds.min),
            Minute: ((uint64)1).Lsh(minutes.min),
            Hour: ((uint64)1).Lsh(hours.min),
            Dom: ((uint64)1).Lsh(dom.min),
            Month: ((uint64)1).Lsh(months.min),
            Dow: evalᴛ1,
            Location: loc
        ))), default);
    }
    case {} when descriptor == "@monthly"u8: {
        var evalᴛ2 = all(months);
        var evalᴛ3 = all(dow);
        return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
            Second: ((uint64)1).Lsh(seconds.min),
            Minute: ((uint64)1).Lsh(minutes.min),
            Hour: ((uint64)1).Lsh(hours.min),
            Dom: ((uint64)1).Lsh(dom.min),
            Month: evalᴛ2,
            Dow: evalᴛ3,
            Location: loc
        ))), default);
    }
    case {} when descriptor == "@weekly"u8: {
        var evalᴛ4 = all(dom);
        var evalᴛ5 = all(months);
        return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
            Second: ((uint64)1).Lsh(seconds.min),
            Minute: ((uint64)1).Lsh(minutes.min),
            Hour: ((uint64)1).Lsh(hours.min),
            Dom: evalᴛ4,
            Month: evalᴛ5,
            Dow: ((uint64)1).Lsh(dow.min),
            Location: loc
        ))), default);
    }
    case {} when descriptor == "@daily"u8 || descriptor == "@midnight"u8: {
        var evalᴛ6 = all(dom);
        var evalᴛ7 = all(months);
        var evalᴛ8 = all(dow);
        return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
            Second: ((uint64)1).Lsh(seconds.min),
            Minute: ((uint64)1).Lsh(minutes.min),
            Hour: ((uint64)1).Lsh(hours.min),
            Dom: evalᴛ6,
            Month: evalᴛ7,
            Dow: evalᴛ8,
            Location: loc
        ))), default);
    }
    case {} when descriptor == "@hourly"u8: {
        var evalᴛ9 = all(hours);
        var evalᴛ10 = all(dom);
        var evalᴛ11 = all(months);
        var evalᴛ12 = all(dow);
        return (new SpecScheduleжSchedule(Ꮡ(new SpecSchedule(
            Second: ((uint64)1).Lsh(seconds.min),
            Minute: ((uint64)1).Lsh(minutes.min),
            Hour: evalᴛ9,
            Dom: evalᴛ10,
            Month: evalᴛ11,
            Dow: evalᴛ12,
            Location: loc
        ))), default);
    }}

    @string every = "@every ";
    if (strings.HasPrefix(descriptor, every)) {
        var (duration, err) = time.ParseDuration(descriptor[(int)(len(every))..]);
        if (err != nil) {
            return (default, fmt.Errorf("failed to parse duration %s: %s"u8, descriptor, err));
        }
        return (Every(duration), default);
    }

    return (default, fmt.Errorf("unrecognized descriptor: %s"u8, descriptor));
}

} // end cron_package
