// Go MySQL Driver - A MySQL-Driver for Go's database/sql package
//
// Copyright 2012 The Go-MySQL-Driver Authors. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

namespace go.github.com.go_sql_driver;

using tls = crypto.tls_package;
using sql = database.sql_package;
using driver = database.sql.driver_package;
using binary = encoding.binary_package;
using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using crypto;
using database;
using database.sql;
using encoding;
using go.sync;

partial class mysql_package {

internal static readonly ж<sync.RWMutex> ᏑtlsConfigLock = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex tlsConfigLock => ref ((StaticBox<sync.RWMutex>)ᏑtlsConfigLock).ValueSlot;
internal static map<@string, ж<tls.Config>> tlsConfigRegistry;

public static error RegisterTLSConfig(@string key, ж<tls.Config> config) {
    var (_, isBool) = readBool(key); if (isBool || strings.ToLower(key) == "skip-verify"u8 || strings.ToLower(key) == "preferred"u8) {
        return fmt.Errorf("key '%s' is reserved"u8, key);
    }

    ᏑtlsConfigLock.Lock();
    if (tlsConfigRegistry == nil) {
        tlsConfigRegistry = new map<@string, ж<tls.Config>>();
    }

    tlsConfigRegistry[key] = config;
    ᏑtlsConfigLock.Unlock();
    return default;
}

public static void DeregisterTLSConfig(@string key) {
    ᏑtlsConfigLock.Lock();
    if (tlsConfigRegistry != nil) {
        delete(tlsConfigRegistry, key);
    }
    ᏑtlsConfigLock.Unlock();
}

internal static ж<tls.Config> /*config*/ getTLSConfigClone(@string key) {
    ж<tls.Config> config = default;

    ᏑtlsConfigLock.RLock();
    var (v, ok) = tlsConfigRegistry[key, ꟷ]; if (ok) {
        config = v.Clone();
    }
    ᏑtlsConfigLock.RUnlock();
    return config;
}

internal static (bool value, bool valid) readBool(@string input) {
    bool value = default;
    bool valid = default;

    switch (ᐧ) {
    case {} when input == "1"u8 || input == "true"u8 || input == "TRUE"u8 || input == "True"u8: {
        return (true, true);
    }
    case {} when input == "0"u8 || input == "false"u8 || input == "FALSE"u8 || input == "False"u8: {
        return (false, true);
    }}

    return (value, valid);
}

internal static (time.Time, error) parseDateTime(slice<byte> b, ж<time.Location> loc) {
    @string @base = "0000-00-00 00:00:00.000000";
    switch (len(b)) {
    case 10 or 19 or 21 or 22 or 23 or 24 or 25 or 26: {
        if (((@string)b) == @base.slice(0, len(b))) {
            return (new time.Time(), default);
        }

        var (year, err) = parseByteYear(b);
        if (err != nil) {
            return (new time.Time(), err);
        }
        if (b[4] != '-') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[4]));
        }

        (var m, err) = parseByte2Digits(b[5], b[6]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        time.Month month = (time.Month)m;

        if (b[7] != '-') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[7]));
        }

        (var day, err) = parseByte2Digits(b[8], b[9]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        if (len(b) == 10) {
            return (time.Date(year, month, day, 0, 0, 0, 0, loc), default);
        }

        if (b[10] != ' ') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[10]));
        }

        (var hour, err) = parseByte2Digits(b[11], b[12]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        if (b[13] != ':') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[13]));
        }

        (var min, err) = parseByte2Digits(b[14], b[15]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        if (b[16] != ':') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[16]));
        }

        (var sec, err) = parseByte2Digits(b[17], b[18]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        if (len(b) == 19) {
            return (time.Date(year, month, day, hour, min, sec, 0, loc), default);
        }

        if (b[19] != '.') {
            return (new time.Time(), fmt.Errorf("bad value for field: `%c`"u8, b[19]));
        }
        (var nsec, err) = parseByteNanoSec(b[20..]);
        if (err != nil) {
            return (new time.Time(), err);
        }
        return (time.Date(year, month, day, hour, min, sec, nsec, loc), default);
    }
    default: {
        return (new time.Time(), fmt.Errorf("invalid time bytes: %s"u8, b));
    }}

}

internal static (nint, error) parseByteYear(slice<byte> b) {
    nint year = 0;
    nint n = 1000;
    foreach (var i in range(4)) {
        var (v, err) = bToi(b[i]);
        if (err != nil) {
            return (0, err);
        }
        year += v * n;
        n /= 10;
    }
    return (year, default);
}

internal static (nint, error) parseByte2Digits(byte b1, byte b2) {
    var (d1, err) = bToi(b1);
    if (err != nil) {
        return (0, err);
    }
    (var d2, err) = bToi(b2);
    if (err != nil) {
        return (0, err);
    }
    return (d1 * 10 + d2, default);
}

internal static (nint, error) parseByteNanoSec(slice<byte> b) {
    nint ns = 0;
    nint digit = 100000;
    foreach (var i in range(len(b))) {
        var (v, err) = bToi(b[i]);
        if (err != nil) {
            return (0, err);
        }
        ns += v * digit;
        digit /= 10;
    }
    return (ns * 1000, default);
}

internal static (nint, error) bToi(byte b) {
    if (b < '0' || b > '9') {
        return (0, errors.New("not [0-9]"));
    }
    return ((nint)((byte)(b - '0')), default);
}

internal static (driverꓸValue, error) parseBinaryDateTime(uint64 num, slice<byte> data, ж<time.Location> loc) {
    switch (num) {
    case 0: {
        return (new time.Time(), default);
    }
    case 4: {
        return (time.Date(
            (nint)binary.LittleEndian.Uint16(data[..2]),
            (time.Month)(nint)data[2],
            (nint)data[3],
            0, 0, 0, 0,
            loc), default);
    }
    case 7: {
        return (time.Date(
            (nint)binary.LittleEndian.Uint16(data[..2]),
            (time.Month)(nint)data[2],
            (nint)data[3],
            (nint)data[4],
            (nint)data[5],
            (nint)data[6],
            0,
            loc), default);
    }
    case 11: {
        var evalᴛ1 = data[..2];
        var evalᴛ2 = binary.LittleEndian.Uint16(evalᴛ1);
        var evalᴛ3 = data[7..11];
        var evalᴛ4 = binary.LittleEndian.Uint32(evalᴛ3);
        return (time.Date(
            (nint)evalᴛ2,
            (time.Month)(nint)data[2],
            (nint)data[3],
            (nint)data[4],
            (nint)data[5],
            (nint)data[6],
            (nint)evalᴛ4 * 1000,
            loc), default);
    }}

    return (default, fmt.Errorf("invalid DATETIME packet length %d"u8, num));
}

internal static (slice<byte>, error) appendDateTime(slice<byte> buf, time.Time t, time.Duration timeTruncate) {
    if (timeTruncate > 0) {
        t = t.Truncate(timeTruncate);
    }

    var (year, month, day) = t.Date();
    var (hour, min, sec) = t.Clock();
    nint nsec = t.Nanosecond();

    if (year < 1 || year > 9999) {
        return (buf, errors.New("year is not in the range [1, 9999]: "u8 + strconv.Itoa(year)));
    }
    nint year100 = year / 100;
    nint year1 = year % 100;

    array<byte> localBuf = new(29); /* len("2006-01-02T15:04:05.999999999") */
    (localBuf[0], localBuf[1], localBuf[2], localBuf[3]) = (digits10[year100], digits01[year100], digits10[year1], digits01[year1]);
    localBuf[4] = (byte)'-';
    (localBuf[5], localBuf[6]) = (digits10[month], digits01[month]);
    localBuf[7] = (byte)'-';
    (localBuf[8], localBuf[9]) = (digits10[day], digits01[day]);

    if (hour == 0 && min == 0 && sec == 0 && nsec == 0) {
        return (appendꓸꓸꓸ(buf, localBuf[..10]), default);
    }

    localBuf[10] = (byte)' ';
    (localBuf[11], localBuf[12]) = (digits10[hour], digits01[hour]);
    localBuf[13] = (byte)':';
    (localBuf[14], localBuf[15]) = (digits10[min], digits01[min]);
    localBuf[16] = (byte)':';
    (localBuf[17], localBuf[18]) = (digits10[sec], digits01[sec]);

    if (nsec == 0) {
        return (appendꓸꓸꓸ(buf, localBuf[..19]), default);
    }
    nint nsec100000000 = nsec / 100000000;
    nint nsec1000000 = (nsec / 1000000) % 100;
    nint nsec10000 = (nsec / 10000) % 100;
    nint nsec100 = (nsec / 100) % 100;
    nint nsec1 = nsec % 100;
    localBuf[19] = (byte)'.';

    (localBuf[20], localBuf[21], localBuf[22]) = (digits01[nsec100000000], digits10[nsec1000000], digits01[nsec1000000]);
    (localBuf[23], localBuf[24], localBuf[25]) = (digits10[nsec10000], digits01[nsec10000], digits10[nsec100]);
    (localBuf[26], localBuf[27], localBuf[28]) = (digits01[nsec100], digits10[nsec1], digits01[nsec1]);

    nint n = len(localBuf);
    while (n > 0 && localBuf[n - 1] == '0') {
        n--;
    }

    return (appendꓸꓸꓸ(buf, localBuf.slice(0, n)), default);
}

internal static slice<byte> zeroDateTime = slice<byte>("0000-00-00 00:00:00.000000"u8);

internal static readonly @string digits01 = "0123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789"u8;
internal static readonly @string digits10 = "0000000000111111111122222222223333333333444444444455555555556666666666777777777788888888889999999999"u8;

internal static slice<byte> appendMicrosecs(slice<byte> dst, slice<byte> src, nint decimals) {
    if (decimals <= 0) {
        return dst;
    }
    if (len(src) == 0) {
        return append(dst, ".000000"u8.slice(0, decimals + 1));
    }

    var microsecs = binary.LittleEndian.Uint32(src[..4]);
    var p1 = (byte)(microsecs / 10000);
    microsecs -= 10000 * (uint32)p1;
    var p2 = (byte)(microsecs / 100);
    microsecs -= 100 * (uint32)p2;
    var p3 = (byte)microsecs;

    switch (decimals) {
    default: {
        return append(dst, (byte)'.',
            digits10[p1], digits01[p1],
            digits10[p2], digits01[p2],
            digits10[p3], digits01[p3]);
    }
    case 1: {
        return append(dst, (byte)'.',
            digits10[p1]);
    }
    case 2: {
        return append(dst, (byte)'.',
            digits10[p1], digits01[p1]);
    }
    case 3: {
        return append(dst, (byte)'.',
            digits10[p1], digits01[p1],
            digits10[p2]);
    }
    case 4: {
        return append(dst, (byte)'.',
            digits10[p1], digits01[p1],
            digits10[p2], digits01[p2]);
    }
    case 5: {
        return append(dst, (byte)'.',
            digits10[p1], digits01[p1],
            digits10[p2], digits01[p2],
            digits10[p3]);
    }}

}

internal static (driverꓸValue, error) formatBinaryDateTime(slice<byte> src, uint8 length) {
    if (len(src) == 0) {
        return (zeroDateTime.slice(0, length), default);
    }
    slice<byte> dst = default;
    byte p1 = default, p2 = default, p3 = default;

    switch (length) {
    case 10 or 19 or 21 or 22 or 23 or 24 or 25 or 26: {
        break;
    }
    default: {
        @string t = "DATE";
        if (length > 10) {
            t += "TIME"u8;
        }
        return (default, fmt.Errorf("illegal %s length %d"u8, t, length));
    }}

    switch (len(src)) {
    case 4 or 7 or 11: {
        break;
    }
    default: {
        @string t = "DATE";
        if (length > 10) {
            t += "TIME"u8;
        }
        return (default, fmt.Errorf("illegal %s packet length %d"u8, t, len(src)));
    }}

    dst = new slice<byte>(0, length);
    var year = binary.LittleEndian.Uint16(src[..2]);
    var pt = (uint16)(year / 100);
    p1 = (byte)(year - 100 * (uint16)pt);
    (p2, p3) = (src[2], src[3]);
    dst = append(dst,
        digits10[pt], digits01[pt],
        digits10[p1], digits01[p1], (byte)'-',
        digits10[p2], digits01[p2], (byte)'-',
        digits10[p3], digits01[p3]);
    if (length == 10) {
        return (dst, default);
    }
    if (len(src) == 4) {
        return (appendꓸꓸꓸ(dst, zeroDateTime.slice(10, length)), default);
    }
    dst = append(dst, (byte)' ');
    p1 = src[4];
    src = src[5..];

    (p2, p3) = (src[0], src[1]);
    dst = append(dst,
        digits10[p1], digits01[p1], (byte)':',
        digits10[p2], digits01[p2], (byte)':',
        digits10[p3], digits01[p3]);
    return (appendMicrosecs(dst, src[2..], (nint)length - 20), default);
}

internal static (driverꓸValue, error) formatBinaryTime(slice<byte> src, uint8 length) {
    if (len(src) == 0) {
        return (zeroDateTime.slice(11, (uint8)(11 + length)), default);
    }
    slice<byte> dst = default;

    switch (length) {
    case 8 or 10 or 11 or 12 or 13 or 14 or 15: {
        break;
    }
    default: {
        return (default, fmt.Errorf("illegal TIME length %d"u8, length));
    }}

    switch (len(src)) {
    case 8 or 12: {
        break;
    }
    default: {
        return (default, fmt.Errorf("invalid TIME packet length %d"u8, len(src)));
    }}

    dst = new slice<byte>(0, (uint8)(length + 2));
    if (src[0] == 1) {
        dst = append(dst, (byte)'-');
    }
    var days = binary.LittleEndian.Uint32(src[1..5]);
    var hours = (int64)days * 24 + (int64)src[5];

    if (hours >= 100) {
        dst = strconv.AppendInt(dst, hours, 10);
    } else {
        dst = append(dst, digits10[(nint)(hours)], digits01[(nint)(hours)]);
    }

    var (min, sec) = (src[6], src[7]);
    dst = append(dst, (byte)':',
        digits10[min], digits01[min], (byte)':',
        digits10[sec], digits01[sec]);
    return (appendMicrosecs(dst, src[8..], (nint)length - 9), default);
}

internal static void putUint24(slice<byte> data, nint n) {
    data[2] = (byte)(n >> 16);
    data[1] = (byte)(n >> 8);
    data[0] = (byte)n;
}

internal static nint getUint24(slice<byte> data) {
    return (nint)data[2] << 16 | (nint)data[1] << 8 | (nint)data[0];
}

internal static slice<byte> uint64ToString(uint64 n) {
    array<byte> a = new(20);
    nint i = 20;

    uint64 q = default;
    while (n >= 10) {
        i--;
        q = n / 10;
        a[i] = (byte)((uint8)(n - q * 10) + 0x30);
        n = q;
    }

    i--;
    a[i] = (byte)((uint8)n + 0x30);

    return a.slice(i);
}

internal static (slice<byte>, bool, nint, error) readLengthEncodedString(slice<byte> b) {
    var (num, isNull, n) = readLengthEncodedInteger(b);
    if (num < 1) {
        return (b.slice(n, n), isNull, n, default);
    }

    n += (nint)num;

    if (len(b) >= n) {
        return (b.slice(n - (nint)num, n, n), false, n, default);
    }
    return (default, false, n, io.EOF);
}

internal static (nint, error) skipLengthEncodedString(slice<byte> b) {
    var (num, _, n) = readLengthEncodedInteger(b);
    if (num < 1) {
        return (n, default);
    }

    n += (nint)num;

    if (len(b) >= n) {
        return (n, default);
    }
    return (n, io.EOF);
}

internal static (uint64, bool, nint) readLengthEncodedInteger(slice<byte> b) {
    if (len(b) == 0) {
        return (0, true, 1);
    }

    switch (b[0]) {
    case 0xfb: {
        return (0, true, 1);
    }
    case 0xfc: {
        return ((uint64)binary.LittleEndian.Uint16(b[1..]), false, 3);
    }
    case 0xfd: {
        return ((uint64)getUint24(b[1..]), false, 4);
    }
    case 0xfe: {
        return ((uint64)binary.LittleEndian.Uint64(b[1..]), false, 9);
    }}

    return ((uint64)b[0], false, 1);
}

internal static slice<byte> appendLengthEncodedInteger(slice<byte> b, uint64 n) {
    switch (ᐧ) {
    case {} when n is <= 250: {
        return append(b, (byte)n);
    }
    case {} when n is <= 0xffff: {
        b = append(b, (byte)0xfc);
        return binary.LittleEndian.AppendUint16(b, (uint16)n);
    }
    case {} when n is <= 0xffffff: {
        return append(b, (byte)0xfd, (byte)n, (byte)(n >> 8), (byte)(n >> 16));
    }}

    b = append(b, (byte)0xfe);
    return binary.LittleEndian.AppendUint64(b, n);
}

internal static slice<byte> appendLengthEncodedString(slice<byte> b, @string s) {
    b = appendLengthEncodedInteger(b, (uint64)len(s));
    return append(b, s.ꓸꓸꓸ);
}

internal static slice<byte> reserveBuffer(slice<byte> buf, nint appendSize) {
    nint newSize = len(buf) + appendSize;
    if (cap(buf) < newSize) {
        var newBuf = new slice<byte>(len(buf) * 2 + appendSize);
        copy(newBuf, buf);
        buf = newBuf;
    }
    return buf.slice(0, newSize);
}

internal static array<byte> backslashEscapeTable = new(256);

internal static void initΔ2() {
    backslashEscapeTable[(rune)'\x00'] = (byte)'0';
    backslashEscapeTable[(rune)'\n'] = (byte)'n';
    backslashEscapeTable[(rune)'\r'] = (byte)'r';
    backslashEscapeTable[(rune)'\x1a'] = (byte)'Z';
    backslashEscapeTable[(rune)'\''] = (byte)'\'';
    backslashEscapeTable[(rune)'"'] = (byte)'"';
    backslashEscapeTable[(rune)'\\'] = (byte)'\\';
}

internal static slice<byte> escapeStringBackslash(slice<byte> buf, @string v) {
    nint pos = len(buf);
    buf = reserveBuffer(buf, len(v) * 2 + 2);
    buf[pos] = (byte)'\'';
    pos++;
    for (nint i = 0; i < len(v); i++) {
        var c = v[i];
        var esc = backslashEscapeTable[c]; if (esc != 0) {
            buf[pos + 1] = esc;
            buf[pos] = (byte)'\\';
            pos += 2;
        } else {
            buf[pos] = c;
            pos++;
        }
    }
    buf[pos] = (byte)'\'';
    pos++;
    return buf.slice(0, pos);
}

internal static slice<byte> escapeBytesBackslash(slice<byte> buf, slice<byte> v, bool binary) {
    nint pos = len(buf);
    if (binary) {
        buf = reserveBuffer(buf, len(v) * 2 + 9);
        copy(buf.slice(pos), slice<byte>("_binary'"u8));
        pos += 8;
    } else {
        buf = reserveBuffer(buf, len(v) * 2 + 2);
        buf[pos] = (byte)'\'';
        pos++;
    }
    foreach (var (_, c) in range(v)) {
        var esc = backslashEscapeTable[c]; if (esc != 0) {
            buf[pos + 1] = esc;
            buf[pos] = (byte)'\\';
            pos += 2;
        } else {
            buf[pos] = c;
            pos++;
        }
    }
    buf[pos] = (byte)'\'';
    pos++;
    return buf.slice(0, pos);
}

internal static slice<byte> escapeBytesQuotes(slice<byte> buf, slice<byte> v, bool binary) {
    nint pos = len(buf);
    if (binary) {
        buf = reserveBuffer(buf, len(v) * 2 + 9);
        copy(buf.slice(pos), slice<byte>("_binary'"u8));
        pos += 8;
    } else {
        buf = reserveBuffer(buf, len(v) * 2 + 2);
        buf[pos] = (byte)'\'';
        pos++;
    }
    foreach (var (_, c) in range(v)) {
        if (c == '\'') {
            buf[pos + 1] = (byte)'\'';
            buf[pos] = (byte)'\'';
            pos += 2;
        } else {
            buf[pos] = c;
            pos++;
        }
    }
    buf[pos] = (byte)'\'';
    pos++;
    return buf.slice(0, pos);
}

internal static slice<byte> escapeStringQuotes(slice<byte> buf, @string v) {
    nint pos = len(buf);
    buf = reserveBuffer(buf, len(v) * 2 + 2);
    buf[pos] = (byte)'\'';
    pos++;
    foreach (var i in range(len(v))) {
        var c = v[i];
        if (c == '\'') {
            buf[pos + 1] = (byte)'\'';
            buf[pos] = (byte)'\'';
            pos += 2;
        } else {
            buf[pos] = c;
            pos++;
        }
    }
    buf[pos] = (byte)'\'';
    pos++;
    return buf.slice(0, pos);
}

partial struct noCopy {
}

internal static void Lock⁔(/*this*/ ref noCopy _) { }

internal static void Unlock⁔(/*this*/ ref noCopy _) { }

partial struct atomicError {
    internal noCopy _;
    internal atomic.Value value;
}

internal static void Set⁔(/*this*/ ж<atomicError> Ꮡae, error value) {
    Ꮡae.Ꮡvalue.Store(value);
}

internal static error Value⁔(/*this*/ ж<atomicError> Ꮡae) {
    var v = Ꮡae.Ꮡvalue.Load(); if (v != nil) {
        return v._<error>();
    }
    return default;
}

internal static (slice<driverꓸValue>, error) namedValueToValue(slice<driver.NamedValue> named) {
    var dargs = new slice<driverꓸValue>(len(named));
    foreach (var (n, param) in range(named)) {
        if (len(param.Name) > 0) {
            return (default, errors.New("mysql: driver does not support the use of Named Parameters"));
        }
        dargs[n] = param.Value;
    }
    return (dargs, default);
}

internal static (@string, error) mapIsolationLevel(driver.IsolationLevel level) {
    switch (((sql.IsolationLevel)(nint)level)) {
    case var ᴛ when ᴛ == sql.LevelRepeatableRead: {
        return ("REPEATABLE READ", default);
    }
    case var ᴛ when ᴛ == sql.LevelReadCommitted: {
        return ("READ COMMITTED", default);
    }
    case var ᴛ when ᴛ == sql.LevelReadUncommitted: {
        return ("READ UNCOMMITTED", default);
    }
    case var ᴛ when ᴛ == sql.LevelSerializable: {
        return ("SERIALIZABLE", default);
    }
    default: {
        return ("", fmt.Errorf("mysql: unsupported isolation level: %v"u8, level));
    }}

}

} // end mysql_package
