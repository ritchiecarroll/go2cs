namespace go.github.com.lib.pq.@internal;

using errors = errors_package;
using fmt = fmt_package;
using math = math_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;

partial class pqtime_package {

internal static error errInvalidTimestamp = errors.New("invalid timestamp");

partial struct timestampParser {
    internal error err;
}

internal static void expect⁔(/*this*/ ref timestampParser p, @string str, byte @char, nint pos) {
    if (p.err != nil) {
        return;
    }
    if (pos + 1 > len(str)) {
        p.err = errInvalidTimestamp;
        return;
    }
    var c = str[pos]; if (c != @char && p.err == nil) {
        p.err = fmt.Errorf("expected '%v' at position %v; got '%v'"u8, @char, pos, c);
    }
}

internal static nint mustAtoi⁔(/*this*/ ref timestampParser p, @string str, nint begin, nint end) {
    if (p.err != nil) {
        return 0;
    }
    if (begin < 0 || end < 0 || begin > end || end > len(str)) {
        p.err = errInvalidTimestamp;
        return 0;
    }
    var (result, err) = strconv.Atoi(str.slice(begin, end));
    if (err != nil) {
        if (p.err == nil) {
            p.err = fmt.Errorf("expected number; got '%v'"u8, str);
        }
        return 0;
    }
    return result;
}

public static (time.Time, error) Parse(ж<time.Location> currentLocation, @string str) {
    var p = new timestampParser();

    nint monSep = strings.IndexRune(str, '-');
    nint year = p.mustAtoi(str, 0, monSep);
    nint daySep = monSep + 3;
    nint month = p.mustAtoi(str, monSep + 1, daySep);
    p.expect(str, (byte)'-', daySep);
    nint timeSep = daySep + 3;
    nint day = p.mustAtoi(str, daySep + 1, timeSep);

    nint minLen = monSep + len("01-01") + 1;

    var isBC = strings.HasSuffix(str, " BC");
    if (isBC) {
        minLen += 3;
    }

    nint hour = default, minute = default, second = default;
    if (len(str) > minLen) {
        p.expect(str, (byte)' ', timeSep);
        nint minSep = timeSep + 3;
        p.expect(str, (byte)':', minSep);
        hour = p.mustAtoi(str, timeSep + 1, minSep);
        nint secSep = minSep + 3;
        p.expect(str, (byte)':', secSep);
        minute = p.mustAtoi(str, minSep + 1, secSep);
        nint secEnd = secSep + 3;
        second = p.mustAtoi(str, secSep + 1, secEnd);
    }
    nint remainderIdx = monSep + len("01-01 00:00:00") + 1;

    nint nanoSec = 0;
    nint tzOff = 0;

    if (remainderIdx < len(str) && str[remainderIdx] == '.') {
        nint fracStart = remainderIdx + 1;
        nint fracOff = strings.IndexAny(str.slice(fracStart), "-+Z ");
        if (fracOff < 0) {
            fracOff = len(str) - fracStart;
        }
        nint fracSec = p.mustAtoi(str, fracStart, fracStart + fracOff);
        nanoSec = fracSec * (1000000000 / trunc<nint>(math.Pow(10D, (float64)fracOff)));

        remainderIdx += fracOff + 1;
    }
    nint tzStart = remainderIdx; if (tzStart < len(str) && (str[tzStart] == '-' || str[tzStart] == '+')) {
        nint tzSign = default;
        var c = str[tzStart];
        switch (c) {
        case (byte)'-': {
            tzSign = -1;
            break;
        }
        case (byte)'+': {
            tzSign = +1;
            break;
        }
        default: {
            return (new time.Time(), fmt.Errorf("expected '-' or '+' at position %v; got %v"u8, tzStart, c));
        }}

        nint tzHours = p.mustAtoi(str, tzStart + 1, tzStart + 3);
        remainderIdx += 3;
        nint tzMin = default, tzSec = default;
        if (remainderIdx < len(str) && str[remainderIdx] == ':') {
            tzMin = p.mustAtoi(str, remainderIdx + 1, remainderIdx + 3);
            remainderIdx += 3;
        }
        if (remainderIdx < len(str) && str[remainderIdx] == ':') {
            tzSec = p.mustAtoi(str, remainderIdx + 1, remainderIdx + 3);
            remainderIdx += 3;
        }
        tzOff = tzSign * ((tzHours * 60 * 60) + (tzMin * 60) + tzSec);
    } else if (tzStart < len(str) && str[tzStart] == 'Z') {
        remainderIdx += 1;
    }

    nint isoYear = default;

    if (isBC) {
        isoYear = 1 - year;
        remainderIdx += 3;
    } else {
        isoYear = year;
    }
    if (remainderIdx < len(str)) {
        return (new time.Time(), fmt.Errorf("expected end of input, got %v"u8, str.slice(remainderIdx)));
    }
    var t = time.Date(isoYear, (time.Month)month, day,
        hour, minute, second, nanoSec,
        globalLocationCache.getLocation(tzOff));

    if (currentLocation != nil) {
        var lt = t.In(currentLocation);
        var (_, newOff) = lt.Zone();
        if (newOff == tzOff) {
            t = lt;
        }
    }

    return (t, p.err);
}

public static slice<byte> Format(time.Time t) {
    var bc = false;
    if (t.Year() <= 0) {
        t = t.AddDate((-t.Year()) * 2 + 1, 0, 0);
        bc = true;
    }
    var b = slice<byte>(t.Format("2006-01-02 15:04:05.999999999Z07:00"));

    var (_, offset) = t.Zone();
    offset %= 60;
    if (offset != 0) {
        if (offset < 0) {
            offset = -offset;
        }

        b = append(b, (byte)':');
        if (offset < 10) {
            b = append(b, (byte)'0');
        }
        b = strconv.AppendInt(b, (int64)offset, 10);
    }

    if (bc) {
        b = append(b, ((@string)" BC").ꓸꓸꓸ);
    }
    return b;
}

} // end pqtime_package
