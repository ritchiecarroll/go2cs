//
// Copyright (c) 2011-2019 Canonical Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Converted from Go source: "resolve.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

using base64 = global::go.encoding.base64_package;
using math = math_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using global::go.encoding;

partial class yaml_package {

partial struct resolveMapItem {
    internal any value;
    internal @string tag;
}

internal static slice<byte> resolveTable = new slice<byte>(256);
internal static map<@string, resolveMapItem> resolveMap = new map<@string, resolveMapItem>();

internal partial struct init_type /*dyn*/ {
    internal any v;
    internal @string tag;
    internal slice<@string> l;
}

internal static void init() {
    var t = resolveTable;
    t[(nint)'+'] = (byte)'S';
    t[(nint)'-'] = (byte)'S';
    foreach (var (_, c) in (@string)"0123456789") {
        t[(nint)c] = (byte)'D';
    }
    foreach (var (_, c) in (@string)"yYnNtTfFoO~") {
        t[(nint)c] = (byte)'M';
    }
    t[(nint)'.'] = (byte)'.';

    slice<init_type> resolveMapList = slice<init_type>([
        new(true, boolTag, ["true", "True", "TRUE"]),
        new(false, boolTag, ["false", "False", "FALSE"]),
        new(default, nullTag, ["", "~", "null", "Null", "NULL"]),
        new(math.NaN(), floatTag, [".nan", ".NaN", ".NAN"]),
        new(math.Inf(+1), floatTag, [".inf", ".Inf", ".INF"]),
        new(math.Inf(+1), floatTag, ["+.inf", "+.Inf", "+.INF"]),
        new(math.Inf(-1), floatTag, ["-.inf", "-.Inf", "-.INF"]),
        new((@string)"<<", mergeTag, ["<<"])
    ]);

    var m = resolveMap;
    foreach (var (_, item) in range(resolveMapList)) {
        foreach (var (_, s) in range(item.l)) {
            m[s] = new resolveMapItem(item.v, item.tag);
        }
    }
}

internal static readonly @string nullTag = "!!null"u8;
internal static readonly @string boolTag = "!!bool"u8;
internal static readonly @string strTag = "!!str"u8;
internal static readonly @string intTag = "!!int"u8;
internal static readonly @string floatTag = "!!float"u8;
internal static readonly @string timestampTag = "!!timestamp"u8;
internal static readonly @string seqTag = "!!seq"u8;
internal static readonly @string mapTag = "!!map"u8;
internal static readonly @string binaryTag = "!!binary"u8;
internal static readonly @string mergeTag = "!!merge"u8;

internal static map<@string, @string> longTags = new map<@string, @string>();
internal static map<@string, @string> shortTags = new map<@string, @string>();

internal static void initΔ1() {
    foreach (var (_, stag) in range(slice<@string>([nullTag, boolTag, strTag, intTag, floatTag, timestampTag, seqTag, mapTag, binaryTag, mergeTag]))) {
        @string ltag = longTag(stag);
        longTags[stag] = ltag;
        shortTags[ltag] = stag;
    }
}

internal static readonly @string longTagPrefix = "tag:yaml.org,2002:"u8;

internal static @string shortTag(@string tag) {
    if (strings.HasPrefix(tag, longTagPrefix)) {
        var (stag, ok) = shortTags[tag, ꟷ]; if (ok) {
            return stag;
        }
        return "!!" + tag[(int)(len(longTagPrefix))..];
    }
    return tag;
}

internal static @string longTag(@string tag) {
    if (strings.HasPrefix(tag, "!!")) {
        var (ltag, ok) = longTags[tag, ꟷ]; if (ok) {
            return ltag;
        }
        return longTagPrefix + tag[2..];
    }
    return tag;
}

internal static bool resolvableTag(@string tag) {
    switch (ᐧ) {
    case {} when tag == ""u8 || tag == strTag || tag == boolTag || tag == intTag || tag == floatTag || tag == nullTag || tag == timestampTag: {
        return true;
    }}

    return false;
}

internal static ж<regexp.Regexp> yamlStyleFloat = regexp.MustCompile(@"^[-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?$");

internal static (@string rtag, any @out) resolve(@string tag, @string @in) { @string rtag = default; any @out = default; GoFrame ᒐ = default; try {
    tag = shortTag(tag);
    if (!resolvableTag(tag)) {
        (rtag, @out) = (tag, @in); goto ᒐdone;
    }

    defer([GoFunc("resolve.func1")] () => {
        var tagᴛ1 = tag;
        switch (ᐧ) {
        case {} when tagᴛ1 == ""u8 || tagᴛ1 == rtag || tagᴛ1 == strTag || tagᴛ1 == binaryTag: {
            return;
        }
        case {} when tagᴛ1 == floatTag: {
            if (rtag == intTag) {
                switch (@out.type()) {
                case int64 v: {
                    rtag = floatTag;
                    @out = (float64)v;
                    return;
                }
                case nint v: {
                    rtag = floatTag;
                    @out = (float64)v;
                    return;
                }}
            }
            break;
        }}

        failf("cannot decode %s `%s` as a %s", shortTag(rtag), @in, shortTag(tag));
    }, ref ᒐ);

    var hint = (byte)'N';
    if (@in != ""u8) {
        hint = resolveTable[@in[0]];
    }
    if (hint != 0 && tag != strTag && tag != binaryTag) {
        if (resolveMap[@in, ꟷ] is (var item, true)) {
            (rtag, @out) = (item.tag, item.value); goto ᒐdone;
        }

        switch (hint) {
        case (byte)'M': {
            break;
        }
        case (byte)'.': {
            var (floatv, err) = strconv.ParseFloat(@in, 64);
            if (err == nil) {
                (rtag, @out) = (floatTag, floatv); goto ᒐdone;
            }
            break;
        }
        case (byte)'D' or (byte)'S': {
            if (tag == ""u8 || tag == timestampTag) {
                var (t, ok) = parseTimestamp(@in);
                if (ok) {
                    (rtag, @out) = (timestampTag, t); goto ᒐdone;
                }
            }

            @string plain = strings.Replace(@in, "_", "", -1);
            var (intv, err) = strconv.ParseInt(plain, 0, 64);
            if (err == nil) {
                if (intv == (int64)(nint)intv) {
                    (rtag, @out) = (intTag, (nint)intv); goto ᒐdone;
                } else {
                    (rtag, @out) = (intTag, intv); goto ᒐdone;
                }
            }
            (var uintv, err) = strconv.ParseUint(plain, 0, 64);
            if (err == nil) {
                (rtag, @out) = (intTag, uintv); goto ᒐdone;
            }
            if (yamlStyleFloat.MatchString(plain)) {
                var (floatv, errΔ1) = strconv.ParseFloat(plain, 64);
                if (errΔ1 == nil) {
                    (rtag, @out) = (floatTag, floatv); goto ᒐdone;
                }
            }
            if (strings.HasPrefix(plain, "0b")) {
                var (intvΔ1, errΔ2) = strconv.ParseInt(plain[2..], 2, 64);
                if (errΔ2 == nil) {
                    if (intvΔ1 == (int64)(nint)intvΔ1) {
                        (rtag, @out) = (intTag, (nint)intvΔ1); goto ᒐdone;
                    } else {
                        (rtag, @out) = (intTag, intvΔ1); goto ᒐdone;
                    }
                }
                (var uintvΔ1, errΔ2) = strconv.ParseUint(plain[2..], 2, 64);
                if (errΔ2 == nil) {
                    (rtag, @out) = (intTag, uintvΔ1); goto ᒐdone;
                }
            } else if (strings.HasPrefix(plain, "-0b")) {
                var (intvΔ2, errΔ3) = strconv.ParseInt("-" + plain[3..], 2, 64);
                if (errΔ3 == nil) {
                    if (true || intvΔ2 == (int64)(nint)intvΔ2) {
                        (rtag, @out) = (intTag, (nint)intvΔ2); goto ᒐdone;
                    } else {
                        (rtag, @out) = (intTag, intvΔ2); goto ᒐdone;
                    }
                }
            }
            if (strings.HasPrefix(plain, "0o")) {
                var (intvΔ3, errΔ4) = strconv.ParseInt(plain[2..], 8, 64);
                if (errΔ4 == nil) {
                    if (intvΔ3 == (int64)(nint)intvΔ3) {
                        (rtag, @out) = (intTag, (nint)intvΔ3); goto ᒐdone;
                    } else {
                        (rtag, @out) = (intTag, intvΔ3); goto ᒐdone;
                    }
                }
                (var uintvΔ2, errΔ4) = strconv.ParseUint(plain[2..], 8, 64);
                if (errΔ4 == nil) {
                    (rtag, @out) = (intTag, uintvΔ2); goto ᒐdone;
                }
            } else if (strings.HasPrefix(plain, "-0o")) {
                var (intvΔ4, errΔ5) = strconv.ParseInt("-" + plain[3..], 8, 64);
                if (errΔ5 == nil) {
                    if (true || intvΔ4 == (int64)(nint)intvΔ4) {
                        (rtag, @out) = (intTag, (nint)intvΔ4); goto ᒐdone;
                    } else {
                        (rtag, @out) = (intTag, intvΔ4); goto ᒐdone;
                    }
                }
            }
            break;
        }
        default: {
            throw panic("internal error: missing handler for resolver table: " + ((@string)(rune)hint) + " (with " + @in + ")");
            break;
        }}

    }
    (rtag, @out) = (strTag, @in);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (rtag, @out); }

internal static @string encodeBase64(@string s) {
    const nint lineLen = 70;
    nint encLen = base64.StdEncoding.EncodedLen(len(s));
    nint lines = encLen / lineLen + 1;
    var buf = new slice<byte>(encLen * 2 + lines);
    var @in = buf.slice(0, encLen);
    var @out = buf.slice(encLen);
    base64.StdEncoding.Encode(@in, slice<byte>(s));
    nint k = 0;
    for (nint i = 0; i < len(@in); i += lineLen) {
        nint j = i + lineLen;
        if (j > len(@in)) {
            j = len(@in);
        }
        k += copy(@out.slice(k), @in.slice(i, j));
        if (lines > 1) {
            @out[k] = (byte)'\n';
            k++;
        }
    }
    return (@string)(@out.slice(0, k));
}

internal static slice<@string> allowedTimestampFormats = [
    "2006-1-2T15:4:5.999999999Z07:00",
    "2006-1-2t15:4:5.999999999Z07:00",
    "2006-1-2 15:4:5.999999999",
    "2006-1-2"
];

internal static (time.Time, bool) parseTimestamp(@string s) {
    nint i = 0;
    for (; i < len(s); i++) {
        var c = s[i]; if (c < '0' || c > '9') {
            break;
        }
    }
    if (i != 4 || i == len(s) || s[i] != '-') {
        return (new time.Time(), false);
    }
    foreach (var (_, format) in range(allowedTimestampFormats)) {
        var (t, err) = time.Parse(format, s); if (err == nil) {
            return (t, true);
        }
    }
    return (new time.Time(), false);
}

} // end yaml_package
