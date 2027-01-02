// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mediatype parses MIME media types.
namespace go.@internal;

using errors = errors_package;
using strings = strings_package;
using unicode = unicode_package;

partial class mediatype_package {

public static error ErrInvalidMediaParameter = errors.New("mime: invalid media parameter");
public static error ErrNoMediaType = errors.New("mime: no media type");
public static error ErrNoSlashAfterFirstToken = errors.New("mime: expected slash after first token");
public static error ErrNoTokenAfterSlash = errors.New("mime: expected token after slash");
public static error ErrUnexpectedContentAfterMediaSubtype = errors.New("mime: unexpected content after media subtype");

// Parse parses the media type (or disposition) prefix of v,
// returning the lowercased, trimmed type and the unparsed parameter remainder.
public static (@string mediatype, @string @params, error err) Parse(@string v) {
    @string mediatype = default;
    @string @params = default;

    var (@base, _, ok) = strings.Cut(v, ";");
    mediatype = strings.TrimSpace(strings.ToLower(@base));
    var errΔ1 = checkMediaTypeDisposition(mediatype); if (errΔ1 != nil) {
        return ("", "", errΔ1);
    }
    if (ok) {
        @params = v.slice(len(@base));
    }
    return (mediatype, @params, default);
}

// A Param specifies a media type parameter to extract with [ParseParams].
partial struct Param {
    public @string Name;  // lowercase
    public bool AllowExt; // permit name*=charset'language'value parameters
    // The remaining fields are set by ParseParams:
    public bool IsSet;
    public @string Value;
    internal @string extValue;
    internal bool extIsSet;
}

// ParseParams parses parameters from v (the params remainder returned by [Parse])
// and populates matching entries in params. Unknown parameters are validated
// syntactically and ignored.
public static error ParseParams(@string v, slice<Param> @params) {
    while (v != ""u8) {
        var (name, val, rest, err) = NextParam(v);
        if (err != nil) {
            return err;
        }
        if (name == ""u8) {
            break;
        }
        v = rest;
        (name, var isExt) = strings.CutSuffix(name, "*");
        foreach (var i in range(len(@params))) {
            var p = Ꮡ(@params, i);
            if (p.Name != name) {
                continue;
            }
            if (isExt) {
                if (!p.AllowExt) {
                    break;
                }
                if (p.extIsSet && p.extValue != val) {
                    return ErrInvalidMediaParameter;
                }
                p.extValue = val;
                p.extIsSet = true;
                break;
            }
            if (p.IsSet && (~p).Value != val) {
                return ErrInvalidMediaParameter;
            }
            p.Value.Value = val;
            p.IsSet = true;
            break;
        }
    }
    foreach (var i in range(len(@params))) {
        var p = Ꮡ(@params, i);
        if (p.extIsSet) {
            var (dec, ok) = DecodeExtValue(p.extValue); if (ok) {
                p.Value.Value = dec;
                p.IsSet = true;
            }
        }
    }
    return default;
}

// NextParam parses the next parameter from params, returning the lowercased
// parameter name, its unquoted value, and the remaining unparsed string.
// When no parameters remain (including after a trailing semicolon),
// NextParam returns "", "", "", nil.
// It does not interpret RFC 2231 continuations or *-encoded parameters.
public static (@string key, @string value, @string rest, error err) NextParam(@string @params) {
    @string key = default;
    @string value = default;
    @string rest = default;

    @string v = strings.TrimLeftFunc(@params, unicode.IsSpace);
    if (len(v) == 0) {
        return ("", "", "", default);
    }
    (key, value, rest) = consumeMediaParam(v);
    if (key == ""u8) {
        if (strings.TrimSpace(rest) == ";"u8) {
            // Ignore trailing semicolons.
            // Not an error.
            return ("", "", "", default);
        }
        return ("", "", "", ErrInvalidMediaParameter);
    }
    return (key, value, rest, default);
}

// DecodeExtValue decodes an RFC 2231 / RFC 5987 extended parameter value
// of the form charset'language'value. Only US-ASCII and UTF-8 charsets
// are supported.
public static (@string, bool) DecodeExtValue(@string v) {
    (var charset, v, var ok) = strings.Cut(v, "'");
    if (!ok) {
        return ("", false);
    }
    (_, var extOtherVals, ok) = strings.Cut(v, "'");
    if (!ok) {
        return ("", false);
    }
    charset = strings.ToLower(charset);
    switch (ᐧ) {
    case {} when charset == "us-ascii"u8 || charset == "utf-8"u8: {
        break;
    }
    default: {
        // Empty or unsupported encoding.
        return ("", false);
    }}
    return PercentHexUnescape(extOtherVals);
}

// PercentHexUnescape unescapes %XX hex sequences in s.
public static (@string, bool) PercentHexUnescape(@string s) {
    // Count %, check that they're well-formed.
    nint percents = 0;
    for (nint i = 0; i < len(s); ) {
        if (s[i] != '%') {
            i++;
            continue;
        }
        percents++;
        if (i + 2 >= len(s) || !ishex(s[i + 1]) || !ishex(s[i + 2])) {
            return ("", false);
        }
        i += 3;
    }
    if (percents == 0) {
        return (s, true);
    }

    var t = new slice<byte>(len(s) - 2 * percents);
    nint j = 0;
    for (nint i = 0; i < len(s); ) {
        switch (s[i]) {
        case (byte)'%': {
            t[j] = (byte)((byte)(unhex(s[i + 1]) << 4) | unhex(s[i + 2]));
            j++;
            i += 3;
            break;
        }
        default: {
            t[j] = s[i];
            j++;
            i++;
            break;
        }}
    }
    return ((@string)t, true);
}

internal static bool ishex(byte c) {
    switch (ᐧ) {
    case {} when (byte)'0' <= c && c <= (byte)'9': {
        return true;
    }
    case {} when (byte)'a' <= c && c <= (byte)'f': {
        return true;
    }
    case {} when (byte)'A' <= c && c <= (byte)'F': {
        return true;
    }}
    return false;
}

internal static byte unhex(byte c) {
    switch (ᐧ) {
    case {} when (byte)'0' <= c && c <= (byte)'9': {
        return (byte)(c - '0');
    }
    case {} when (byte)'a' <= c && c <= (byte)'f': {
        return (byte)(c - 'a' + 10);
    }
    case {} when (byte)'A' <= c && c <= (byte)'F': {
        return (byte)(c - 'A' + 10);
    }}
    return 0;
}

internal static error checkMediaTypeDisposition(@string s) {
    var (typ, rest) = consumeToken(s);
    if (typ == ""u8) {
        return ErrNoMediaType;
    }
    if (rest == ""u8) {
        return default;
    }
    bool ok = default;
    (rest, ok) = strings.CutPrefix(rest, "/"); if (!ok) {
        return ErrNoSlashAfterFirstToken;
    }
    (var subtype, rest) = consumeToken(rest);
    if (subtype == ""u8) {
        return ErrNoTokenAfterSlash;
    }
    if (rest != ""u8) {
        return ErrUnexpectedContentAfterMediaSubtype;
    }
    return default;
}

// consumeToken consumes a token from the beginning of provided
// string, per RFC 2045 section 5.1 (referenced from 2183), and returns
// the token consumed and the rest of the string. Returns ("", v) on
// failure to consume at least one character.
internal static (@string token, @string rest) consumeToken(@string v) {
    foreach (var i in range(len(v))) {
        if (!isTokenChar(v[i])) {
            return (v.slice(0, i), v.slice(i));
        }
    }
    return (v, "");
}

// consumeValue consumes a "value" per RFC 2045, where a value is
// either a 'token' or a 'quoted-string'. On success, consumeValue
// returns the value consumed (and de-quoted/escaped, if a
// quoted-string) and the rest of the string. On failure, returns
// ("", v).
internal static (@string value, @string rest) consumeValue(@string v) {
    @string value = default;
    @string rest = default;

    if (v == ""u8) {
        return (value, rest);
    }
    if (v[0] != '"') {
        return consumeToken(v);
    }

    // parse a quoted-string
    ref var buffer = ref heap(new strings.Builder(), out var Ꮡbuffer);
    var hasEscape = false;
    for (nint i = 1; i < len(v); i++) {
        var r = v[i];
        if (r == '"') {
            if (!hasEscape) {
                return (v.slice(1, i), v.slice(i + 1));
            }
            return (buffer.String(), v.slice(i + 1));
        }
        // When MSIE sends a full file path (in "intranet mode"), it does not
        // escape backslashes: "C:\dev\go\foo.txt", not "C:\\dev\\go\\foo.txt".
        //
        // No known MIME generators emit unnecessary backslash escapes
        // for simple token characters like numbers and letters.
        //
        // If we see an unnecessary backslash escape, assume it is from MSIE
        // and intended as a literal backslash. This makes Go servers deal better
        // with MSIE without affecting the way they handle conforming MIME
        // generators.
        if (r == '\\' && i + 1 < len(v) && isTSpecial(v[i + 1])) {
            if (!hasEscape) {
                Ꮡbuffer.WriteString(v.slice(1, i));
                hasEscape = true;
            }
            Ꮡbuffer.WriteByte(v[i + 1]);
            i++;
            continue;
        }
        if (r == '\r' || r == '\n') {
            return ("", v);
        }
        if (hasEscape) {
            Ꮡbuffer.WriteByte(r);
        }
    }
    // Did not find end quote.
    return ("", v);
}

internal static (@string param, @string value, @string rest) consumeMediaParam(@string v) {
    @string param = default;
    @string value = default;
    @string rest = default;

    rest = strings.TrimLeftFunc(v, unicode.IsSpace);
    bool ok = default;
    (rest, ok) = strings.CutPrefix(rest, ";"); if (!ok) {
        return ("", "", v);
    }

    rest = strings.TrimLeftFunc(rest, unicode.IsSpace);
    (param, rest) = consumeToken(rest);
    param = strings.ToLower(param);
    if (param == ""u8) {
        return ("", "", v);
    }

    rest = strings.TrimLeftFunc(rest, unicode.IsSpace);
    (rest, ok) = strings.CutPrefix(rest, "="); if (!ok) {
        return ("", "", v);
    }
    rest = strings.TrimLeftFunc(rest, unicode.IsSpace);
    (value, var rest2) = consumeValue(rest);
    if (value == ""u8 && rest2 == rest) {
        return ("", "", v);
    }
    rest = rest2;
    return (param, value, rest);
}

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static ref readonly GoBigConst maskᶜ => ref maskᶜᵇ;
private static readonly GoBigConst maskᶜᵇ = GoBigConst.Parse("17331160586600743265244282880");

// isTSpecial reports whether c is in 'tspecials' as defined by RFC
// 1521 and RFC 2045.
internal static bool isTSpecial(byte c) {
    // tspecials :=  "(" / ")" / "<" / ">" / "@" /
    //               "," / ";" / ":" / "\" / <">
    //               "/" / "[" / "]" / "?" / "="
    GoBigConst mask = /* 0 |
	1<<'(' |
	1<<')' |
	1<<'<' |
	1<<'>' |
	1<<'@' |
	1<<',' |
	1<<';' |
	1<<':' |
	1<<'\\' |
	1<<'"' |
	1<<'/' |
	1<<'[' |
	1<<']' |
	1<<'?' |
	1<<'=' */
            maskᶜ;
    return ((uint64)((((uint64)1).Lsh((uint64)(c))) & (/* mask & (1<<64 - 1) */ 18158675342946992128UL)) | (uint64)((((uint64)1).Lsh((uint64)((byte)(c - 64)))) & (/* mask >> 64 */ 939524097UL))) != 0;
}

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static ref readonly GoBigConst maskᶜ1 => ref maskᶜ1ᵇ;
private static readonly GoBigConst maskᶜ1ᵇ = GoBigConst.Parse("170141183443138071145086560442049888256");

// isTokenChar reports whether c is in 'token' as defined by RFC
// 1521 and RFC 2045.
internal static bool isTokenChar(byte c) {
    // token := 1*<any (US-ASCII) CHAR except SPACE, CTLs,
    //             or tspecials>
    GoBigConst mask = /* 0 |
	(1<<(10)-1)<<'0' |
	(1<<(26)-1)<<'a' |
	(1<<(26)-1)<<'A' |
	1<<'!' |
	1<<'#' |
	1<<'$' |
	1<<'%' |
	1<<'&' |
	1<<'\'' |
	1<<'*' |
	1<<'+' |
	1<<'-' |
	1<<'.' |
	1<<'^' |
	1<<'_' |
	1<<'`' |
	1<<'{' |
	1<<'|' |
	1<<'}' |
	1<<'~' */
            maskᶜ1;
    return ((uint64)((((uint64)1).Lsh((uint64)(c))) & (/* mask & (1<<64 - 1) */ 288068722172624896UL)) | (uint64)((((uint64)1).Lsh((uint64)((byte)(c - 64)))) & (/* mask >> 64 */ 9223372035915251710UL))) != 0;
}

} // end mediatype_package
