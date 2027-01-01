namespace go.github.com.stretchr;

using reflect = reflect_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;

partial class objx_package {

public static readonly @string PathSeparator = "."u8;
internal static readonly @string arrayAccessRegexString = @"^(.+)\[([0-9]+)\]$"u8;
internal static readonly @string mapAccessRegexString = @"^([^\[]*)\[([^\]]+)\](.*)$"u8;

internal static ж<regexp.Regexp> arrayAccessRegex = regexp.MustCompile(arrayAccessRegexString);

internal static ж<regexp.Regexp> mapAccessRegex = regexp.MustCompile(mapAccessRegexString);

internal static ж<Value> Get⁔(/*this*/ Map m, @string selector) {
    var rawObj = access(m, selector, default, false);
    return Ꮡ(new Value(data: rawObj));
}

internal static Map Set⁔(/*this*/ Map m, @string selector, any value) {
    access(m, selector, value, true);
    return m;
}

internal static (nint, @string) getIndex(@string s) {
    var arrayMatches = arrayAccessRegex.FindStringSubmatch(s);
    if (len(arrayMatches) > 0) {
        @string selector = arrayMatches[1];
        var (index, _) = strconv.Atoi(arrayMatches[2]);
        return (index, selector);
    }
    return (-1, s);
}

internal static (@string, @string) getKey(@string s) {
    var selSegs = strings.SplitN(s, PathSeparator, 2);
    @string thisSel = selSegs[0];
    @string nextSel = "";

    if (len(selSegs) > 1) {
        nextSel = selSegs[1];
    }

    var mapMatches = mapAccessRegex.FindStringSubmatch(s);
    if (len(mapMatches) > 0) {
        var (_, err) = strconv.Atoi(mapMatches[2]); if (err != nil) {
            thisSel = mapMatches[1];
            nextSel = "[" + mapMatches[2] + "]" + mapMatches[3];

            if (thisSel == ""u8) {
                thisSel = mapMatches[2];
                nextSel = mapMatches[3];
            }

            if (nextSel == ""u8) {
                selSegs = ["", ""];
            } else if (nextSel[0] == '.') {
                nextSel = nextSel[1..];
            }
        }
    }

    return (thisSel, nextSel);
}

internal static any access(any current, @string selector, any value, bool isSet) {
    var indexesᴷ = new stackAppend<nint>();

    var (thisSel, nextSel) = getKey(selector);

    var indexes = slice<nint>([]);
    while (strings.Contains(thisSel, "[")) {
        @string prevSel = thisSel;
        nint index = -1;
        (index, thisSel) = getIndex(thisSel);
        indexes = append(indexesᴷ, indexes, index);
        if (prevSel == thisSel) {
            break;
        }
    }

    if (current._<Map>(out var curMap)) {
        current = (map<@string, any>)curMap;
    }
    switch (current.type()) {
    case map<@string, any>: {
        var curMSI = current._<map<@string, any>>();
        if (nextSel == ""u8 && isSet) {
            curMSI[thisSel] = value;
            return default;
        }

        var (_, ok) = curMSI[thisSel]._<map<@string, any>>(ᐧ);
        if (!ok) {
            (_, ok) = curMSI[thisSel]._<Map>(ᐧ);
        }

        if ((curMSI[thisSel] == nil || !ok) && len(indexes) == 0 && isSet) {
            curMSI[thisSel] = new map<@string, any>{};
        }

        current = curMSI[thisSel];
        break;
    }
    default: {
        current = default;
        break;
    }}

    if (len(indexes) > 0) {
        nint num = len(indexes);
        while (num > 0) {
            num--;
            nint index = indexes[num];
            indexes = indexes.slice(0, num);
            var (Δarray, ok) = interSlice(current); if (ok) {
                if (index < len(Δarray)) {
                    current = Δarray[index];
                } else {
                    current = default;
                    break;
                }
            }
        }
    }

    if (nextSel != ""u8) {
        current = access(current, nextSel, value, isSet);
    }
    return current;
}

internal static (slice<any>, bool) interSlice(any Δslice) {
    var (Δarray, ok) = Δslice._<slice<any>>(ᐧ); if (ok) {
        return (Δarray, ok);
    }

    var s = reflect.ValueOf(Δslice);
    if (s.Kind() != reflect.Slice) {
        return (default, false);
    }

    var ret = new slice<any>(s.Len());

    for (nint i = 0; i < s.Len(); i++) {
        ret[i] = s.Index(i).Interface();
    }

    return (ret, true);
}

} // end objx_package
