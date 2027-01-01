// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using rand = crypto.rand_package;
using sha1 = crypto.sha1_package;
using base64 = encoding.base64_package;
using io = io_package;
using http = go.net.http_package;
using strings = strings_package;
using utf8 = unicode.utf8_package;
using crypto;
using encoding;
using go.net;
using hash = hash_package;
using unicode;

partial class websocket_package {

internal static slice<byte> keyGUID = slice<byte>("258EAFA5-E914-47DA-95CA-C5AB0DC85B11"u8);

internal static partial @string computeAcceptKey(@string challengeKey) {
    var h = sha1.New();
    h.Write(slice<byte>(challengeKey));
    h.Write(keyGUID);
    var evalᴛ1 = h.Sum(default);
    return base64.StdEncoding.EncodeToString(evalᴛ1);
}

internal static (@string, error) generateChallengeKey() {
    var p = new slice<byte>(16);
    var (_, err) = io.ReadFull(rand.Reader, p); if (err != nil) {
        return ("", err);
    }
    return (base64.StdEncoding.EncodeToString(p), default);
}

[GoLazy] partial class lazyᴛisTokenOctet { internal static array<bool> isTokenOctet = new array<bool>(256){
    ['!'] = true,
    ['#'] = true,
    ['$'] = true,
    ['%'] = true,
    ['&'] = true,
    ['\''] = true,
    ['*'] = true,
    ['+'] = true,
    ['-'] = true,
    ['.'] = true,
    ['0'] = true,
    ['1'] = true,
    ['2'] = true,
    ['3'] = true,
    ['4'] = true,
    ['5'] = true,
    ['6'] = true,
    ['7'] = true,
    ['8'] = true,
    ['9'] = true,
    ['A'] = true,
    ['B'] = true,
    ['C'] = true,
    ['D'] = true,
    ['E'] = true,
    ['F'] = true,
    ['G'] = true,
    ['H'] = true,
    ['I'] = true,
    ['J'] = true,
    ['K'] = true,
    ['L'] = true,
    ['M'] = true,
    ['N'] = true,
    ['O'] = true,
    ['P'] = true,
    ['Q'] = true,
    ['R'] = true,
    ['S'] = true,
    ['T'] = true,
    ['U'] = true,
    ['W'] = true,
    ['V'] = true,
    ['X'] = true,
    ['Y'] = true,
    ['Z'] = true,
    ['^'] = true,
    ['_'] = true,
    ['`'] = true,
    ['a'] = true,
    ['b'] = true,
    ['c'] = true,
    ['d'] = true,
    ['e'] = true,
    ['f'] = true,
    ['g'] = true,
    ['h'] = true,
    ['i'] = true,
    ['j'] = true,
    ['k'] = true,
    ['l'] = true,
    ['m'] = true,
    ['n'] = true,
    ['o'] = true,
    ['p'] = true,
    ['q'] = true,
    ['r'] = true,
    ['s'] = true,
    ['t'] = true,
    ['u'] = true,
    ['v'] = true,
    ['w'] = true,
    ['x'] = true,
    ['y'] = true,
    ['z'] = true,
    ['|'] = true,
    ['~'] = true
}; }

internal static @string /*rest*/ skipSpace(@string s) {
    nint i = 0;
    for (; i < len(s); i++) {
        var b = s[i]; if (b != ' ' && b != '\t') {
            break;
        }
    }
    return s.slice(i);
}

internal static (@string token, @string rest) nextToken(@string s) {
    nint i = 0;
    for (; i < len(s); i++) {
        if (!isTokenOctet[s[i]]) {
            break;
        }
    }
    return (s.slice(0, i), s.slice(i));
}

internal static (@string value, @string rest) nextTokenOrQuoted(@string s) {
    if (!strings.HasPrefix(s, "\"")) {
        return nextToken(s);
    }
    s = s[1..];
    for (nint i = 0; i < len(s); i++) {
        switch (s[i]) {
        case (byte)'"': {
            return (s.slice(0, i), s.slice(i + 1));
        }
        case (byte)'\\': {
            var p = new slice<byte>(len(s) - 1);
            nint j = copy(p, s.slice(0, i));
            var escape = true;
            for (i = i + 1; i < len(s); i++) {
                var b = s[i];
                switch (ᐧ) {
                case {} when escape: {
                    escape = false;
                    p[j] = b;
                    j++;
                    break;
                }
                case {} when b is (byte)'\\': {
                    escape = true;
                    break;
                }
                case {} when b is (byte)'"': {
                    return ((@string)(p.slice(0, j)), s.slice(i + 1));
                }
                default: {
                    p[j] = b;
                    j++;
                    break;
                }}

            }
            return ("", "");
        }}

    }
    return ("", "");
}

internal static bool equalASCIIFold(@string s, @string t) {
    while (s != ""u8 && t != ""u8) {
        var (sr, size) = utf8.DecodeRuneInString(s);
        s = s.slice(size);
        (var tr, size) = utf8.DecodeRuneInString(t);
        t = t.slice(size);
        if (sr == tr) {
            continue;
        }
        if ('A' <= sr && sr <= 'Z') {
            sr = sr + 'a' - 'A';
        }
        if ('A' <= tr && tr <= 'Z') {
            tr = tr + 'a' - 'A';
        }
        if (sr != tr) {
            return false;
        }
    }
    return s == t;
}

internal static bool tokenListContainsValue(http.Header header, @string name, @string value) {
headers:
    foreach (var (_, vᴛ1) in range(header[name])) {
        var s = vᴛ1;

        for (;;) {
            @string t = default;
            (t, s) = nextToken(skipSpace(s));
            if (t == ""u8) {
                goto continue_headers;
            }
            s = skipSpace(s);
            if (s != ""u8 && s[0] != ',') {
                goto continue_headers;
            }
            if (equalASCIIFold(t, value)) {
                return true;
            }
            if (s == ""u8) {
                goto continue_headers;
            }
            s = s[1..];
        }
continue_headers:;
    }
break_headers:;
    return false;
}

internal static slice<map<@string, @string>> parseExtensions(http.Header header) {
    var resultᴷ = new stackAppend<map<@string, @string>>(moves: true);

    slice<map<@string, @string>> result = default;
headers:
    foreach (var (_, vᴛ1) in range(header["Sec-Websocket-Extensions"])) {
        var s = vᴛ1;

        for (;;) {
            @string t = default;
            (t, s) = nextToken(skipSpace(s));
            if (t == ""u8) {
                goto continue_headers;
            }
            var ext = new map<@string, @string>{[""] = t};
            for (;;) {
                s = skipSpace(s);
                if (!strings.HasPrefix(s, ";")) {
                    break;
                }
                @string k = default;
                (k, s) = nextToken(skipSpace(s[1..]));
                if (k == ""u8) {
                    goto continue_headers;
                }
                s = skipSpace(s);
                @string v = default;
                if (strings.HasPrefix(s, "=")) {
                    (v, s) = nextTokenOrQuoted(skipSpace(s[1..]));
                    s = skipSpace(s);
                }
                if (s != ""u8 && s[0] != ',' && s[0] != ';') {
                    goto continue_headers;
                }
                ext[k] = v;
            }
            if (s != ""u8 && s[0] != ',') {
                goto continue_headers;
            }
            result = append(resultᴷ, result, ext);
            if (s == ""u8) {
                goto continue_headers;
            }
            s = s[1..];
        }
continue_headers:;
    }
break_headers:;
    result = builtin.move2heap(resultᴷ, result);
    return result;
}

internal static bool isValidChallengeKey(@string s) {
    if (s == ""u8) {
        return false;
    }
    var (decoded, err) = base64.StdEncoding.DecodeString(s);
    return err == nil && len(decoded) == 16;
}

} // end websocket_package
