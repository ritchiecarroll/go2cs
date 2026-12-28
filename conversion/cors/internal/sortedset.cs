namespace go.github.com.rs.cors;

using sort = sort_package;
using strings = strings_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class internal_package {

partial struct SortedSet {
    internal map<@string, nint> m;
    internal nint maxLen;
}

public static SortedSet NewSortedSet(params ꓸꓸꓸstring elemsʗp) {
    var elems = elemsʗp.slice();

    sort.Strings(elems);
    var m = new map<@string, nint>();
    nint maxLen = default;
    nint i = 0;
    foreach (var (_, s) in range(elems)) {
        var (_, exists) = m[s, ꟷ]; if (exists) {
            continue;
        }
        m[s] = i;
        i++;
        maxLen = max(maxLen, len(s));
    }
    return new SortedSet(
        m: m,
        maxLen: maxLen
    );
}

internal static nint Size⁔(/*this*/ SortedSet set) {
    return len(set.m);
}

internal static @string String⁔(/*this*/ SortedSet set) {
    var elems = new slice<@string>(len(set.m));
    foreach (var (elem, i) in set.m) {
        elems[i] = elem;
    }
    return strings.Join(elems, ",");
}

internal static bool Accepts⁔(/*this*/ SortedSet set, slice<@string> values) {
    nint maxLen = (nint)maxOWSBytes + set.maxLen + (nint)maxOWSBytes + 1;
    nint posOfLastNameSeen = -1;
    @string name = default;
    bool commaFound = default;
    nint emptyElements = default;
    bool ok = default;
    foreach (var (_, vᴛ1) in range(values)) {
        var s = vᴛ1;

        for (;;) {
            (name, s, commaFound) = cutAtComma(s, maxLen);
            (name, ok) = trimOWS(name, maxOWSBytes);
            if (!ok) {
                return false;
            }
            if (name == ""u8) {
                emptyElements++;
                if (emptyElements > maxEmptyElements) {
                    return false;
                }
                if (!commaFound) {
                    break;
                }
                continue;
            }
            var (pos, okΔ1) = set.m[name, ꟷ];
            if (!okΔ1) {
                return false;
            }
            if (pos <= posOfLastNameSeen) {
                return false;
            }
            posOfLastNameSeen = pos;
            if (!commaFound) {
                break;
            }
        }
    }
    return true;
}

internal static UntypedInt maxOWSBytes => 1;
internal static UntypedInt maxEmptyElements => 16;

internal static (@string before, @string after, bool found) cutAtComma(@string s, nint n) {
    @string after = default;

    nint end = min(len(s), n);
    nint i = strings.IndexByte(s.slice(0, end), (byte)','); if (i >= 0) {
        after = s.slice(i + 1);
        return (s.slice(0, i), after, true);
    }
    return (s, "", false);
}

internal static (@string trimmed, bool ok) trimOWS(@string s, nint n) {
    @string trimmed = default;
    bool ok = default;

    if (s == ""u8) {
        return (s, true);
    }
    (trimmed, ok) = trimRightOWS(s, n);
    if (!ok) {
        return (s, false);
    }
    (trimmed, ok) = trimLeftOWS(trimmed, n);
    if (!ok) {
        return (s, false);
    }
    return (trimmed, true);
}

internal static (@string, bool) trimLeftOWS(@string s, nint n) {
    @string sCopy = s;
    nint i = default;
    while (len(s) > 0) {
        if (i > n) {
            return (sCopy, false);
        }
        if (!(s[0] == ' ' || s[0] == '\t')) {
            break;
        }
        s = s[1..];
        i++;
    }
    return (s, true);
}

internal static (@string, bool) trimRightOWS(@string s, nint n) {
    @string sCopy = s;
    nint i = default;
    while (len(s) > 0) {
        if (i > n) {
            return (sCopy, false);
        }
        nint last = len(s) - 1;
        if (!(s[last] == ' ' || s[last] == '\t')) {
            break;
        }
        s = s.slice(0, last);
        i++;
    }
    return (s, true);
}

internal static nint min(nint a, nint b) {
    if (a < b) {
        return a;
    }
    return b;
}

internal static nint max(nint a, nint b) {
    if (a > b) {
        return a;
    }
    return b;
}

} // end internal_package
