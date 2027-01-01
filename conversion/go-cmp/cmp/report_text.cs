// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using bytes = bytes_package;
using fmt = fmt_package;
using rand = go.math.rand_package;
using strings = strings_package;
using time = time_package;
using utf8 = go.unicode.utf8_package;
using flags = go.github.com.google.go_cmp.cmp.@internal.flags_package;
using go.github.com.google.go_cmp.cmp.@internal;
using go.math;
using go.unicode;

partial class cmp_package {

internal static bool randBool;
internal static void initᴛrandBool() { randBool = rand.New(rand.NewSource(time.Now().Unix())).Intn(2) == 0; }

internal static UntypedInt maxColumnLength => 80;

public partial struct indentMode /*num:nint*/;

internal static slice<byte> appendIndent⁔(/*this*/ indentMode n, slice<byte> b, diffMode d) {
    if (flags.Deterministic || randBool) {
        switch (d) {
        case var ᴛ when ᴛ == diffUnknown || ᴛ == diffIdentical: {
            b = append(b, ((@string)"  ").ꓸꓸꓸ);
            break;
        }
        case var ᴛ when ᴛ == diffRemoved: {
            b = append(b, ((@string)"- ").ꓸꓸꓸ);
            break;
        }
        case var ᴛ when ᴛ == diffInserted: {
            b = append(b, ((@string)"+ ").ꓸꓸꓸ);
            break;
        }}

    } else {
        switch (d) {
        case var ᴛ when ᴛ == diffUnknown || ᴛ == diffIdentical: {
            b = append(b, ((@string)"  ").ꓸꓸꓸ);
            break;
        }
        case var ᴛ when ᴛ == diffRemoved: {
            b = append(b, ((@string)"- ").ꓸꓸꓸ);
            break;
        }
        case var ᴛ when ᴛ == diffInserted: {
            b = append(b, ((@string)"+ ").ꓸꓸꓸ);
            break;
        }}

    }
    return ((repeatCount)(nint)n).appendChar(b, (byte)'\t');
}

partial struct repeatCount /*num:nint*/;

internal static slice<byte> appendChar⁔(/*this*/ repeatCount n, slice<byte> b, byte c) {
    for (; n > 0; n--) {
        b = append(b, c);
    }
    return b;
}

public partial interface textNode :
    fmt.Stringer
{
    nint Len();
    bool Equal(textNode _);
    (slice<byte>, textNode) formatCompactTo(slice<byte> _Δp0, diffMode _Δp1);
    slice<byte> formatExpandedTo(slice<byte> _Δp0, diffMode _Δp1, indentMode _Δp2);
}

partial struct textWrap {
    public @string Prefix;
    public textNode Value;
    public @string Suffix;
    public any Metadata;
}

internal static partial nint Len⁔(/*this*/ ref textWrap s) {
    return len(s.Prefix) + s.Value.Len() + len(s.Suffix);
}
internal static partial bool Equal⁔(/*this*/ ref textWrap s1, textNode s2) {
    var (s2Δ1, ok) = s2._<ж<textWrap>>(ᐧ); if (ok) {
        return s1.Prefix == s2Δ1.Prefix && s1.Value.Equal((~s2Δ1).Value) && s1.Suffix == s2Δ1.Suffix;
    }
    return false;
}
internal static partial @string String⁔(/*this*/ ж<textWrap> Ꮡs) {
    diffMode d = default;
    indentMode n = default;
    var (_, s2) = Ꮡs.formatCompactTo(default, d);
    var b = n.appendIndent(default, d);
    b = s2.formatExpandedTo(b, d, n);
    b = append(b, (byte)'\n');
    return (@string)b;
}
internal static partial (slice<byte>, textNode) formatCompactTo⁔(/*this*/ ж<textWrap> Ꮡs, slice<byte> b, diffMode d) {
    ref var s = ref Ꮡs.DerefOrNull();

    nint n0 = len(b);
    b = append(b, s.Prefix.ꓸꓸꓸ);
    (b, s.Value) = s.Value.formatCompactTo(b, d);
    b = append(b, s.Suffix.ꓸꓸꓸ);
    var (_, ok) = s.Value._<textLine>(ᐧ); if (ok) {
        return (b, ((textLine)(b.slice(n0))));
    }
    return (b, new textWrapжtextNode(Ꮡs));
}
internal static partial slice<byte> formatExpandedTo⁔(/*this*/ ref textWrap s, slice<byte> b, diffMode d, indentMode n) {
    b = append(b, s.Prefix.ꓸꓸꓸ);
    b = s.Value.formatExpandedTo(b, d, n);
    b = append(b, s.Suffix.ꓸꓸꓸ);
    return b;
}

partial struct textList /*[]textRecord*/;
partial struct textRecord {
    public diffMode Diff;
    public @string Key;
    public textNode Value;
    public bool ElideComma;
    public fmt.Stringer Comment;
}

internal static partial void AppendEllipsis⁔(/*this*/ ref textList s, diffStats ds) {
    var hasStats = !ds.IsZero();
    if (len(s) == 0 || !(s)[len(s) - 1].Value.Equal(textEllipsis)) {
        if (hasStats) {
            s = append(s, new textRecord(Value: textEllipsis, ElideComma: true, Comment: ds));
        } else {
            s = append(s, new textRecord(Value: textEllipsis, ElideComma: true));
        }
        return;
    }
    if (hasStats) {
        var evalᴛ1 = len(s);
        var evalᴛ2 = len(s);
        var evalᴛ3 = (s)[evalᴛ2 - 1].Comment._<diffStats>();
        var evalᴛ4 = evalᴛ3.Append(ds);
        (s)[evalᴛ1 - 1].Comment = evalᴛ4;
    }
}

internal static nint /*n*/ Len⁔(/*this*/ textList s) {
    nint n = default;

    foreach (var (i, r) in range<textRecord>(s)) {
        n += len(r.Key);
        if (r.Key != ""u8) {
            n += len(": ");
        }
        n += r.Value.Len();
        if (i < len(s) - 1) {
            n += len(", ");
        }
    }
    return n;
}

internal static bool Equal⁔(/*this*/ textList s1, textNode s2) {
    var (s2Δ1, ok) = s2._<textList>(ᐧ); if (ok) {
        if (len(s1) != len(s2Δ1)) {
            return false;
        }
        foreach (var i in range(len(s1))) {
            var (r1, r2) = (s1[i], s2Δ1[i]);
            if (!(r1.Diff == r2.Diff && r1.Key == r2.Key && r1.Value.Equal(r2.Value) && AreEqual(r1.Comment, r2.Comment))) {
                return false;
            }
        }
        return true;
    }
    return false;
}

internal static partial @string String⁔(/*this*/ textList s) {
    return (Ꮡ(new textWrap(Prefix: "{", Value: s, Suffix: "}"))).String();
}

internal static (slice<byte>, textNode) formatCompactTo⁔(/*this*/ textList s, slice<byte> b, diffMode d) {
    s = appendꓸꓸꓸ((textList)default, s);

    nint n0 = len(b);
    bool multiLine = default;
    foreach (var (i, r) in range<textRecord>(s)) {
        if (r.Diff == diffInserted || r.Diff == diffRemoved) {
            multiLine = true;
        }
        b = append(b, r.Key.ꓸꓸꓸ);
        if (r.Key != ""u8) {
            b = append(b, ((@string)": ").ꓸꓸꓸ);
        }
        (b, s[i].Value) = r.Value.formatCompactTo(b, (diffMode)(d | r.Diff));
        var (_, ok) = s[i].Value._<textLine>(ᐧ); if (!ok) {
            multiLine = true;
        }
        if (r.Comment != nil) {
            multiLine = true;
        }
        if (i < len(s) - 1) {
            b = append(b, ((@string)", ").ꓸꓸꓸ);
        }
    }
    if ((d == diffInserted || d == diffRemoved) && len(b.slice(n0)) > maxColumnLength) {
        multiLine = true;
    }
    if (!multiLine) {
        return (b, ((textLine)(b.slice(n0))));
    }
    return (b, s);
}

internal static slice<byte> formatExpandedTo⁔(/*this*/ textList s, slice<byte> b, diffMode d, indentMode n) {
    var alignKeyLens = s.alignLens(
        [GoFunc("textList.formatExpandedTo.func1")] (textRecord r) => {
            var (_, isLine) = r.Value._<textLine>(ᐧ);
            return r.Key == ""u8 || !isLine;
        },
        [GoFunc("textList.formatExpandedTo.func2")] (textRecord r) => utf8.RuneCountInString(r.Key));
    var alignValueLens = s.alignLens(
        [GoFunc("textList.formatExpandedTo.func3")] (textRecord r) => {
            var (_, isLine) = r.Value._<textLine>(ᐧ);
            return !isLine || r.Value.Equal(textEllipsis) || r.Comment == nil;
        },
        [GoFunc("textList.formatExpandedTo.func4")] (textRecord r) => utf8.RuneCount(r.Value._<textNode, textLine>()));

    bool isSimple = default;
    foreach (var (_, r) in range<textRecord>(s)) {
        var (_, isLine) = r.Value._<textLine>(ᐧ);
        isSimple = r.Diff == 0 && r.Key == ""u8 && isLine && r.Comment == nil;
        if (!isSimple) {
            break;
        }
    }
    if (isSimple) {
        n++;
        ref var batch = ref heap<slice<byte>>(out var Ꮡbatch);
        [GoFunc("textList.formatExpandedTo.func5")] void emitBatch() {
            if (len(Ꮡbatch.ValueSlot) > 0) {
                b = n.appendIndent(append(b, (byte)'\n'), d);
                var evalᴛ1 = bytes.TrimRight(Ꮡbatch.ValueSlot, " ");
                b = appendꓸꓸꓸ(b, evalᴛ1);
                Ꮡbatch.ValueSlot = Ꮡbatch.ValueSlot[..0];
            }
        }
        foreach (var (_, r) in range<textRecord>(s)) {
            var line = r.Value._<textNode, textLine>();
            if (len(batch) + len(line) + len(", ") > maxColumnLength) {
                emitBatch();
            }
            batch = appendꓸꓸꓸ(batch, line);
            batch = append(batch, ((@string)", ").ꓸꓸꓸ);
        }
        emitBatch();
        n--;
        return n.appendIndent(append(b, (byte)'\n'), d);
    }

    n++;
    foreach (var (i, r) in range<textRecord>(s)) {
        b = n.appendIndent(append(b, (byte)'\n'), (diffMode)(d | r.Diff));
        if (r.Key != ""u8) {
            b = append(b, ((@string)(r.Key + ": "u8)).ꓸꓸꓸ);
        }
        b = alignKeyLens[i].appendChar(b, (byte)' ');

        b = r.Value.formatExpandedTo(b, (diffMode)(d | r.Diff), n);
        if (!r.ElideComma) {
            b = append(b, (byte)',');
        }
        b = alignValueLens[i].appendChar(b, (byte)' ');

        if (r.Comment != nil) {
            var evalᴛ2 = r.Comment.String();
            b = append(b, ((@string)(" // "u8 + evalᴛ2)).ꓸꓸꓸ);
        }
    }
    n--;

    return n.appendIndent(append(b, (byte)'\n'), d);
}

internal static slice<repeatCount> alignLens⁔(/*this*/ textList s, Func<textRecord, bool> skipFunc, Func<textRecord, nint> lenFunc) {
    nint startIdx = default, endIdx = default, maxLen = default;
    var lens = new slice<repeatCount>(len(s));
    foreach (var (i, r) in range<textRecord>(s)) {
        if (skipFunc(r)) {
            for (nint j = startIdx; j < endIdx && j < len(s); j++) {
                lens[j] = (repeatCount)(maxLen - lenFunc(s[j]));
            }
            (startIdx, endIdx, maxLen) = (i + 1, i + 1, 0);
        } else {
            if (maxLen < lenFunc(r)) {
                maxLen = lenFunc(r);
            }
            endIdx = i + 1;
        }
    }
    for (nint j = startIdx; j < endIdx && j < len(s); j++) {
        lens[j] = (repeatCount)(maxLen - lenFunc(s[j]));
    }
    return lens;
}

partial struct textLine /*[]byte*/;

internal static textLine textNil = ((textLine)slice<byte>((@string)"nil"u8));
internal static textLine textEllipsis = ((textLine)slice<byte>((@string)"..."u8));

internal static nint Len⁔(/*this*/ textLine s) {
    return len(s);
}
internal static bool Equal⁔(/*this*/ textLine s1, textNode s2) {
    var (s2Δ1, ok) = s2._<textLine>(ᐧ); if (ok) {
        return bytes.Equal((slice<byte>)s1, (slice<byte>)s2Δ1);
    }
    return false;
}
internal static @string String⁔(/*this*/ textLine s) {
    return (@string)(slice<byte>)s;
}
internal static (slice<byte>, textNode) formatCompactTo⁔(/*this*/ textLine s, slice<byte> b, diffMode d) {
    return (appendꓸꓸꓸ(b, s), s);
}
internal static slice<byte> formatExpandedTo⁔(/*this*/ textLine s, slice<byte> b, diffMode _Δp2, indentMode _Δp3) {
    return appendꓸꓸꓸ(b, s);
}

partial struct diffStats {
    public @string Name;
    public nint NumIgnored;
    public nint NumIdentical;
    public nint NumRemoved;
    public nint NumInserted;
    public nint NumModified;
}

internal static bool IsZero⁔(/*this*/ diffStats s) {
    s.Name = "";
    return s == new diffStats();
}

internal static nint NumDiff⁔(/*this*/ diffStats s) {
    return s.NumRemoved + s.NumInserted + s.NumModified;
}

internal static diffStats Append⁔(/*this*/ diffStats s, diffStats ds) {
    assert(s.Name == ds.Name);
    s.NumIgnored += ds.NumIgnored;
    s.NumIdentical += ds.NumIdentical;
    s.NumRemoved += ds.NumRemoved;
    s.NumInserted += ds.NumInserted;
    s.NumModified += ds.NumModified;
    return s;
}

internal static @string String⁔(/*this*/ diffStats s) {
    var ssᴷ = new stackAppend<@string>();

    slice<@string> ss = default;
    nint sum = default;
    var labels = array<@string>(["ignored", "identical", "removed", "inserted", "modified"]);
    var counts = array<nint>([s.NumIgnored, s.NumIdentical, s.NumRemoved, s.NumInserted, s.NumModified]);
    foreach (var (i, n) in range(counts.ΔRangeSnapshot())) {
        if (n > 0) {
            ss = append(ssᴷ, ss, fmt.Sprintf("%d %v"u8, n, labels[i]));
        }
        sum += n;
    }

    @string name = s.Name;
    if (sum > 1) {
        name += "s"u8;
        if (strings.HasSuffix(name, "ys")) {
            name = name.slice(0, len(name) - 2) + "ies";
        }
    }

    {
        nint n = len(ss);
        switch (n) {
        case 0: {
            return "";
        }
        case 1 or 2: {
            return strings.Join(ss, " and ") + " "u8 + name;
        }
        default: {
            return strings.Join(ss.slice(0, n - 1), ", ") + ", and " + ss[n - 1] + " " + name;
        }}
    }

}

partial struct commentString /*@string*/;

internal static @string String⁔(/*this*/ commentString s) { return (@string)s; }

} // end cmp_package
