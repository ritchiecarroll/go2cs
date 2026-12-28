namespace go.github.com.joho;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using regexp = regexp_package;
using strings = strings_package;
using unicode = unicode_package;

partial class godotenv_package {

internal static UntypedInt charComment => /* '#' */ 35;
internal static UntypedInt prefixSingleQuote => /* '\'' */ 39;
internal static UntypedInt prefixDoubleQuote => /* '"' */ 34;
internal static readonly @string exportPrefix = "export"u8;

internal static error parseBytes(slice<byte> src, map<@string, @string> @out) {
    src = bytes.Replace(src, slice<byte>("\r\n"u8), slice<byte>("\n"u8), -1);
    var cutset = src;
    for (;;) {
        cutset = getStatementStart(cutset);
        if (cutset == nil) {
            break;
        }

        var (key, left, err) = locateKeyName(cutset);
        if (err != nil) {
            return err;
        }

        (var value, left, err) = extractVarValue(left, @out);
        if (err != nil) {
            return err;
        }

        @out[key] = value;
        cutset = left;
    }

    return default;
}

internal static slice<byte> getStatementStart(slice<byte> src) {
    nint pos = indexOfNonSpaceChar(src);
    if (pos == -1) {
        return default;
    }

    src = src.slice(pos);
    if (src[0] != charComment) {
        return src;
    }

    pos = bytes.IndexFunc(src, isCharFunc('\n'));
    if (pos == -1) {
        return default;
    }

    return getStatementStart(src.slice(pos));
}

internal static (@string key, slice<byte> cutset, error err) locateKeyName(slice<byte> src) {
    @string key = default;
    slice<byte> cutset = default;

    src = bytes.TrimLeftFunc(src, isSpace);
    if (bytes.HasPrefix(src, slice<byte>(exportPrefix))) {
        var trimmed = bytes.TrimPrefix(src, slice<byte>(exportPrefix));
        if (bytes.IndexFunc(trimmed, isSpace) == 0) {
            src = bytes.TrimLeftFunc(trimmed, isSpace);
        }
    }

    nint offset = 0;
loop:
    foreach (var (i, @char) in range(src)) {
        var rchar = (rune)@char;
        if (isSpace(rchar)) {
            continue;
        }

        switch (@char) {
        case (byte)'=' or (byte)':': {
            key = (@string)(src.slice(0, i));
            offset = i + 1;
            goto break_loop;
            break;
        }
        case (byte)'_': {
            break;
        }
        default: {
            if (unicode.IsLetter(rchar) || unicode.IsNumber(rchar) || rchar == '.') {
                continue;
            }

            return ("", default, fmt.Errorf(
                @"unexpected character %q in variable name near %q"u8,
                (@string)@char, (@string)src));
        }}

continue_loop:;
    }
break_loop:;

    if (len(src) == 0) {
        return ("", default, errors.New("zero length string"));
    }

    key = strings.TrimRightFunc(key, unicode.IsSpace);
    cutset = bytes.TrimLeftFunc(src.slice(offset), isSpace);
    return (key, cutset, default);
}

internal static (@string value, slice<byte> rest, error err) extractVarValue(slice<byte> src, map<@string, @string> vars) {
    @string value = default;

    var (quote, hasPrefix) = hasQuotePrefix(src);
    if (!hasPrefix) {
        nint endOfLine = bytes.IndexFunc(src, isLineEnd);

        if (endOfLine == -1) {
            endOfLine = len(src);

            if (endOfLine == 0) {
                return ("", default, default);
            }
        }

        var line = slice<rune>((@string)(src.slice(0, endOfLine)));

        nint endOfVar = len(line);
        if (endOfVar == 0) {
            return ("", src.slice(endOfLine), default);
        }

        for (nint i = endOfVar - 1; i >= 0; i--) {
            if (line[i] == charComment && i > 0) {
                if (isSpace(line[i - 1])) {
                    endOfVar = i;
                    break;
                }
            }
        }

        @string trimmed = strings.TrimFunc((@string)(line.slice(0, endOfVar)), isSpace);

        return (expandVariables(trimmed, vars), src.slice(endOfLine), default);
    }

    for (nint i = 1; i < len(src); i++) {
        var @char = src[i]; if (@char != quote) {
            continue;
        }

        var prevChar = src[i - 1]; if (prevChar == '\\') {
            continue;
        }

        var trimFunc = isCharFunc((rune)quote);
        value = (@string)bytes.TrimLeftFunc(bytes.TrimRightFunc(src.slice(0, i), trimFunc), trimFunc);
        if (quote == prefixDoubleQuote) {
            value = expandVariables(expandEscapes(value), vars);
        }

        return (value, src.slice(i + 1), default);
    }

    nint valEndIndex = bytes.IndexFunc(src, isCharFunc('\n'));
    if (valEndIndex == -1) {
        valEndIndex = len(src);
    }

    return ("", default, fmt.Errorf("unterminated quoted value %s"u8, src.slice(0, valEndIndex)));
}

internal static @string expandEscapes(@string str) {
    @string @out = escapeRegex.ReplaceAllStringFunc(str, [GoFunc("expandEscapes.func1")] (@string match) => {
        @string c = strings.TrimPrefix(match, @"\");
        switch (ᐧ) {
        case {} when c == "n"u8: {
            return "\n";
        }
        case {} when c == "r"u8: {
            return "\r";
        }
        default: {
            return match;
        }}

    });
    return unescapeCharsRegex.ReplaceAllString(@out, "$1");
}

internal static nint indexOfNonSpaceChar(slice<byte> src) {
    return bytes.IndexFunc(src, [GoFunc("indexOfNonSpaceChar.func1")] (rune r) => !unicode.IsSpace(r));
}

internal static (byte prefix, bool isQuored) hasQuotePrefix(slice<byte> src) {
    if (len(src) == 0) {
        return (0, false);
    }

    var prefixΔ1 = src[0];
    switch (prefixΔ1) {
    case var ᴛ when ᴛ == prefixDoubleQuote || ᴛ == prefixSingleQuote: {
        return (prefixΔ1, true);
    }
    default: {
        return (0, false);
    }}

}

internal static Func<rune, bool> isCharFunc(rune @char) {
    return [GoFunc("isCharFunc.func1")] (rune v) => v == @char;
}

internal static bool isSpace(rune r) {
    switch (r) {
    case '\t' or '\v' or '\f' or '\r' or ' ' or 0x85 or 0xA0: {
        return true;
    }}

    return false;
}

internal static bool isLineEnd(rune r) {
    if (r == '\n' || r == '\r') {
        return true;
    }
    return false;
}

internal static ж<regexp.Regexp> escapeRegex = regexp.MustCompile(@"\\.");
internal static ж<regexp.Regexp> expandVarRegex = regexp.MustCompile(@"(\\)?(\$)(\()?\{?([A-Z0-9_]+)?\}?");
internal static ж<regexp.Regexp> unescapeCharsRegex = regexp.MustCompile(@"\\([^$])");

internal static @string expandVariables(@string v, map<@string, @string> m) {
    var mʗ1 = m;
    return expandVarRegex.ReplaceAllStringFunc(v, [GoFunc("expandVariables.func1")] (@string s) => {
        var submatch = expandVarRegex.FindStringSubmatch(s);

        if (submatch == nil) {
            return s;
        }
        if (submatch[1] == "\\" || submatch[2] == "(") {
            return submatch[0][1..];
        } else if (submatch[4] != "") {
            return mʗ1[submatch[4]];
        }
        return s;
    });
}

} // end godotenv_package
