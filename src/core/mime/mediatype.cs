// Copyright 2010 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using errors = errors_package;
using fmt = fmt_package;
using parsemediatype = @internal.mediatype_package;
using maps = maps_package;
using slices = slices_package;
using strings = strings_package;
using iter = iter_package;

partial class mime_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string utf8ˢ3 => ref utf8ˢ3ᵇ;
private static readonly @string utf8ˢ3ᵇ = "utf-8''"u8;

// FormatMediaType serializes mediatype t and the parameters
// param as a media type conforming to RFC 2045 and RFC 2616.
// The type and parameter names are written in lower-case.
// When any of the arguments result in a standard violation then
// FormatMediaType returns the empty string.
public static @string FormatMediaType(@string t, map<@string, @string> param) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    var (major, sub, ok) = strings.Cut(t, "/"); if (!ok) {
        if (!isToken(t)) {
            return ""u8;
        }
        Ꮡb.WriteString(strings.ToLower(t));
    } else {
        if (!isToken(major) || !isToken(sub)) {
            return ""u8;
        }
        Ꮡb.WriteString(strings.ToLower(major));
        Ꮡb.WriteByte((byte)'/');
        Ꮡb.WriteString(strings.ToLower(sub));
    }

    foreach (var (_, attribute) in range(slices.Sorted(maps.Keys<map<@string, @string>, @string, @string>(param)))) {
        @string value = param[attribute];
        Ꮡb.WriteByte((byte)';');
        Ꮡb.WriteByte((byte)' ');
        if (!isToken(attribute)) {
            return ""u8;
        }
        Ꮡb.WriteString(strings.ToLower(attribute));

        var needEnc = needsEncoding(value);
        if (needEnc) {
            // RFC 2231 section 4
            Ꮡb.WriteByte((byte)'*');
        }
        Ꮡb.WriteByte((byte)'=');

        if (needEnc) {
            Ꮡb.WriteString(utf8ˢ3);

            nint offsetΔ1 = 0;
            for (nint index = 0; index < len(value); index++) {
                var ch = value[index];
                // {RFC 2231 section 7}
                // attribute-char := <any (US-ASCII) CHAR except SPACE, CTLs, "*", "'", "%", or tspecials>
                if (ch <= ' ' || ch >= 0x7F || ch == '*' || ch == '\'' || ch == '%' || isTSpecial(ch)) {
                    Ꮡb.WriteString(value.slice(offsetΔ1, index));
                    offsetΔ1 = index + 1;

                    Ꮡb.WriteByte((byte)'%');
                    Ꮡb.WriteByte(upperhex[(ch >> 4)]);
                    Ꮡb.WriteByte(upperhex[(byte)(ch & 0x0F)]);
                }
            }
            Ꮡb.WriteString(value.slice(offsetΔ1));
            continue;
        }

        if (isToken(value)) {
            Ꮡb.WriteString(value);
            continue;
        }

        Ꮡb.WriteByte((byte)'"');
        nint offset = 0;
        for (nint index = 0; index < len(value); index++) {
            var character = value[index];
            if (character == '"' || character == '\\') {
                Ꮡb.WriteString(value.slice(offset, index));
                offset = index;
                Ꮡb.WriteByte((byte)'\\');
            }
        }
        Ꮡb.WriteString(value.slice(offset));
        Ꮡb.WriteByte((byte)'"');
    }
    return b.String();
}

// ErrInvalidMediaParameter is returned by [ParseMediaType] if
// the media type value was found but there was an error parsing
// the optional parameters
public static error ErrInvalidMediaParameter = parsemediatype.ErrInvalidMediaParameter;

// ParseMediaType parses a media type value and any optional
// parameters, per RFC 1521.  Media types are the values in
// Content-Type and Content-Disposition headers (RFC 2183).
// On success, ParseMediaType returns the media type converted
// to lowercase and trimmed of white space and a non-nil map.
// If there is an error parsing the optional parameter,
// the media type will be returned along with the error
// [ErrInvalidMediaParameter].
// The returned map, params, maps from the lowercase
// attribute to the attribute value with its case preserved.
public static (@string mediatype, map<@string, @string> @params, error err) ParseMediaType(@string v) {
    @string mediatype = default;
    map<@string, @string> @params = default;
    error err = default;

    (mediatype, v, err) = parsemediatype.Parse(v);
    if (err != nil) {
        return ("", default, err);
    }

    @params = new map<@string, @string>();

    // Map of base parameter name -> parameter name -> value
    // for parameters containing a '*' character.
    // Lazily initialized.
    map<@string, map<@string, @string>> continuation = default;

    while (v != ""u8) {
        @string key = default, value = default, rest = default;
        (key, value, rest, err) = parsemediatype.NextParam(v);
        if (err != nil) {
            return (mediatype, default, err);
        }
        if (key == ""u8) {
            break;
        }

        var pmap = @params;
        var (baseName, _, ok) = strings.Cut(key, "*"); if (ok) {
            if (continuation == nil) {
                continuation = new map<@string, map<@string, @string>>();
            }
            (pmap, ok) = continuation[baseName, ꟷ]; if (!ok) {
                continuation[baseName] = new map<@string, @string>();
                pmap = continuation[baseName];
            }
        }
        var (vΔ1, exists) = pmap[key, ꟷ]; if (exists && vΔ1 != value) {
            // Duplicate parameter names are incorrect, but we allow them if they are equal.
            return ("", default, errDuplicateParamName);
        }
        pmap[key] = value;
        v = rest;
    }

    // Stitch together any continuations or things with stars
    // (i.e. RFC 2231 things with stars: "foo*0" or "foo*")
    ref var buf = ref heap(new strings.Builder(), out var Ꮡbuf);
    foreach (var (key, pieceMap) in continuation) {
        @string singlePartKey = key + "*"u8;
        if (pieceMap[singlePartKey, ꟷ] is (var vΔ2, true)) {
            var (decv, okΔ1) = parsemediatype.DecodeExtValue(vΔ2); if (okΔ1) {
                @params[key] = decv;
            }
            continue;
        }

        buf.Reset();
        var valid = false;
        for (nint n = 0; ; n++) {
            @string simplePart = fmt.Sprintf("%s*%d"u8, key, n);
            var (vΔ3, okΔ2) = pieceMap[simplePart, ꟷ]; if (okΔ2) {
                valid = true;
                Ꮡbuf.WriteString(vΔ3);
                continue;
            }
            @string encodedPart = simplePart + "*"u8;
            var (vΔ4, ok) = pieceMap[encodedPart, ꟷ];
            if (!ok) {
                break;
            }
            valid = true;
            if (n == 0) {
                var (decv, okΔ3) = parsemediatype.DecodeExtValue(vΔ4); if (okΔ3) {
                    Ꮡbuf.WriteString(decv);
                }
            } else {
                var (decv, _) = parsemediatype.PercentHexUnescape(vΔ4);
                Ꮡbuf.WriteString(decv);
            }
        }
        if (valid) {
            @params[key] = buf.String();
        }
    }

    return (mediatype, @params, err);
}

internal static error errDuplicateParamName = errors.New("mime: duplicate parameter name");

} // end mime_package
