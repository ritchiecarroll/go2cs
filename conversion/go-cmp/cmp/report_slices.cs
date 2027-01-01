// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using bytes = bytes_package;
using fmt = fmt_package;
using math = math_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using unicode = unicode_package;
using utf8 = go.unicode.utf8_package;
using diff = go.github.com.google.go_cmp.cmp.@internal.diff_package;
using go.github.com.google.go_cmp.cmp.@internal;
using go.unicode;

partial class cmp_package {

internal static bool CanFormatDiffSlice⁔(/*this*/ formatOptions opts, ж<valueNode> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    switch (ᐧ) {
    case {} when opts.DiffMode != diffUnknown: {
        return false;
    }
    case {} when v.NumDiff is 0: {
        return false;
    }
    case {} when !v.ValueX.IsValid() || !v.ValueY.IsValid(): {
        return false;
    }
    case {} when v.NumIgnored is > 0: {
        return false;
    }
    case {} when v.NumTransformed is > 0: {
        return false;
    }
    case {} when v.NumCompared is > 1: {
        return false;
    }
    case {} when v.NumCompared == 1 && v.Type.Name() != ""u8: {
        return false;
    }}

    var t = v.Type;
    var (vx, vy) = (v.ValueX, v.ValueY);
    if (t.Kind() == reflect.Interface && !vx.IsNil() && !vy.IsNil() && AreEqual(vx.Elem().Type(), vy.Elem().Type())) {
        (vx, vy) = (vx.Elem(), vy.Elem());
        t = vx.Type();
    }

    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.String: {
        break;
    }
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice: {
        switch (t.Elem().Kind()) {
        case var ᴛ2 when ᴛ2 == reflect.Int || ᴛ2 == reflect.Int8 || ᴛ2 == reflect.Int16 || ᴛ2 == reflect.Int32 || ᴛ2 == reflect.Int64 || ᴛ2 == reflect.Uint || ᴛ2 == reflect.Uint8 || ᴛ2 == reflect.Uint16 || ᴛ2 == reflect.Uint32 || ᴛ2 == reflect.Uint64 || ᴛ2 == reflect.Uintptr || ᴛ2 == reflect.Bool || ᴛ2 == reflect.Float32 || ᴛ2 == reflect.Float64 || ᴛ2 == reflect.Complex64 || ᴛ2 == reflect.Complex128: {
            break;
        }
        default: {
            return false;
        }}

        if (t.Kind() == reflect.Slice && (vx.Len() == 0 || vy.Len() == 0)) {
            return false;
        }

        if (v.NumDiff > v.NumSame) {
            return true;
        }
        break;
    }
    default: {
        return false;
    }}

    const nint minLength = 32;
    return vx.Len() >= minLength && vy.Len() >= minLength;
}

internal static textNode FormatDiffSlice⁔(/*this*/ formatOptions opts, ж<valueNode> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    assert(opts.DiffMode == diffUnknown);
    var (t, vx, vy) = (v.Type, v.ValueX, v.ValueY);
    if (t.Kind() == reflect.Interface) {
        (vx, vy) = (vx.Elem(), vy.Elem());
        t = vx.Type();
        opts = opts.WithTypeMode(emitType);
    }

    @string sx = default, sy = default;
    slice<@string> ssx = default, ssy = default;
    bool isString = default, isMostlyText = default, isPureLinedText = default, isBinary = default;
    switch (ᐧ) {
    case {} when t.Kind() == reflect.String: {
        (sx, sy) = (vx.String(), vy.String());
        isString = true;
        break;
    }
    case {} when t.Kind() == reflect.Slice && AreEqual(t.Elem(), byteType): {
        var evalᴛ1 = vx.Bytes();
        var evalᴛ2 = vy.Bytes();
        (sx, sy) = ((@string)evalᴛ1, (@string)evalᴛ2);
        isString = true;
        break;
    }
    case {} when t.Kind() == reflect.Array: {
        var (vx2, vy2) = (reflect.New(t).Elem(), reflect.New(t).Elem());
        vx2.Set(vx);
        vy2.Set(vy);
        (vx, vy) = (vx2, vy2);
        break;
    }}

    if (isString) {
        nint numTotalRunes = default, numValidRunes = default, numLines = default, lastLineIdx = default, maxLineLen = default;
        foreach (var (i, r) in sx + sy) {
            numTotalRunes++;
            if ((unicode.IsPrint(r) || unicode.IsSpace(r)) && r != utf8.RuneError) {
                numValidRunes++;
            }
            if (r == '\n') {
                if (maxLineLen < i - lastLineIdx) {
                    maxLineLen = i - lastLineIdx;
                }
                lastLineIdx = i + 1;
                numLines++;
            }
        }
        var isPureText = numValidRunes == numTotalRunes;
        isMostlyText = (float64)numValidRunes > math.Floor(0.90D * (float64)numTotalRunes);
        isPureLinedText = isPureText && numLines >= 4 && maxLineLen <= 1024;
        isBinary = !isMostlyText;

        if (isPureLinedText) {
            ssx = strings.Split(sx, "\n");
            ssy = strings.Split(sy, "\n");
            var ssxʗ1 = ssx;
            var ssyʗ1 = ssy;
            var esLines = diff.Difference(len(ssx), len(ssy), [GoFunc("formatOptions.FormatDiffSlice.func1")] (nint ix, nint iy) => diff.BoolResult(ssxʗ1[ix] == ssyʗ1[iy]));
            var esBytes = diff.Difference(len(sx), len(sy), [GoFunc("formatOptions.FormatDiffSlice.func2")] (nint ix, nint iy) => diff.BoolResult(sx[ix] == sy[iy]));
            var efficiencyLines = (float64)esLines.Dist() / (float64)len(esLines);
            var efficiencyBytes = (float64)esBytes.Dist() / (float64)len(esBytes);
            nint quotedLength = len(strconv.Quote(sx + sy));
            nint unquotedLength = len(sx) + len(sy);
            var escapeExpansionRatio = (float64)quotedLength / (float64)unquotedLength;
            isPureLinedText = efficiencyLines < 4D * efficiencyBytes || escapeExpansionRatio > 1.1D;
        }
    }

    textList list = default;
    @string delim = default;
    switch (ᐧ) {
    case {} when isPureLinedText: {
        list = opts.formatDiffSlice(
            reflect.ValueOf(ssx), reflect.ValueOf(ssy), 1, "line",
            [GoFunc("formatOptions.FormatDiffSlice.func3")] (reflect.Value vΔ5, diffMode d) => {
                @string s = formatString(vΔ5.Index(0).String());
                return new textRecord(Diff: d, Value: ((textLine)slice<byte>(s)));
            });
        delim = "\n";

        var isTripleQuoted = true;
        var prevRemoveLines = new map<@string, bool>{};
        var prevInsertLines = new map<@string, bool>{};
        textList list2 = default;
        list2 = append(list2, new textRecord(Value: ((textLine)slice<byte>((@string)@""""""""u8)), ElideComma: true));
        foreach (var (_, vᴛ1) in range<textRecord>(list)) {
            var r = vᴛ1;

            if (!r.Value.Equal(textEllipsis)) {
                var (line, _) = strconv.Unquote(((@string)(slice<byte>)r.Value._<textNode, textLine>()));
                line = strings.TrimPrefix(strings.TrimSuffix(line, "\r"), "\r");
                @string normLine = strings.Map([GoFunc("formatOptions.FormatDiffSlice.func4")] (rune rΔ1) => {
                    if (unicode.IsSpace(rΔ1)) {
                        return -1;
                    }
                    return rΔ1;
                }, line);
                var isPrintable = [GoFunc("formatOptions.FormatDiffSlice.func5")] (rune rΔ2) => unicode.IsPrint(rΔ2) || rΔ2 == '\t';
                isTripleQuoted = !strings.HasPrefix(line, @"""""""") && !strings.HasPrefix(line, "...") && strings.TrimFunc(line, isPrintable) == ""u8;
                switch (r.Diff) {
                case var ᴛ when ᴛ == diffRemoved: {
                    isTripleQuoted = isTripleQuoted && !prevInsertLines[normLine];
                    prevRemoveLines[normLine] = true;
                    break;
                }
                case var ᴛ when ᴛ == diffInserted: {
                    isTripleQuoted = isTripleQuoted && !prevRemoveLines[normLine];
                    prevInsertLines[normLine] = true;
                    break;
                }}

                if (!isTripleQuoted) {
                    break;
                }
                r.Value = ((textLine)slice<byte>(line));
                r.ElideComma = true;
            }
            if (!(r.Diff == diffRemoved || r.Diff == diffInserted)) {
                prevRemoveLines = new map<@string, bool>{};
                prevInsertLines = new map<@string, bool>{};
            }
            list2 = append(list2, r);
        }
        {
            var r = list2[len(list2) - 1]; if (r.Diff == diffIdentical && len(r.Value._<textNode, textLine>()) == 0) {
                list2 = list2.slice(0, len(list2) - 1);
            }
        }
        list2 = append(list2, new textRecord(Value: ((textLine)slice<byte>((@string)@""""""""u8)), ElideComma: true));
        if (isTripleQuoted) {
            textNode outΔ2 = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "(", Value: list2, Suffix: ")")));
            switch (t.Kind()) {
            case var ᴛ when ᴛ == reflect.String: {
                if (!AreEqual(t, stringType)) {
                    outΔ2 = opts.FormatType(t, outΔ2);
                }
                break;
            }
            case var ᴛ when ᴛ == reflect.Slice: {
                opts = opts.WithTypeMode(emitType);
                outΔ2 = opts.FormatType(t, outΔ2);
                break;
            }}

            return outΔ2;
        }
        break;
    }
    case {} when isMostlyText: {
        list = opts.formatDiffSlice(
            reflect.ValueOf(sx), reflect.ValueOf(sy), 64, "byte",
            [GoFunc("formatOptions.FormatDiffSlice.func6")] (reflect.Value vΔ6, diffMode d) => {
                @string s = formatString(vΔ6.String());
                return new textRecord(Diff: d, Value: ((textLine)slice<byte>(s)));
            });
        break;
    }
    case {} when isBinary: {
        list = opts.formatDiffSlice(
            reflect.ValueOf(sx), reflect.ValueOf(sy), 16, "byte",
            [GoFunc("formatOptions.FormatDiffSlice.func7")] (reflect.Value vΔ7, diffMode d) => {
                var ssᴷ = new stackAppend<@string>();
                slice<@string> ss = default;
                for (nint i = 0; i < vΔ7.Len(); i++) {
                    ss = append(ssᴷ, ss, formatHex(vΔ7.Index(i).Uint()));
                }
                @string s = strings.Join(ss, ", ");
                commentString comment = (commentString)fmt.Sprintf("%c|%v|"u8, d, formatASCII(vΔ7.String()));
                return new textRecord(Diff: d, Value: ((textLine)slice<byte>(s)), Comment: comment);
            });
        break;
    }
    default: {
        nint chunkSize = default;
        if (t.Elem().Kind() == reflect.Bool) {
            chunkSize = 16;
        } else {
            switch (t.Elem().Bits()) {
            case 8: {
                chunkSize = 16;
                break;
            }
            case 16: {
                chunkSize = 12;
                break;
            }
            case 32: {
                chunkSize = 8;
                break;
            }
            default: {
                chunkSize = 8;
                break;
            }}

        }
            var tʗ1 = t;
        list = opts.formatDiffSlice(
            vx, vy, chunkSize, t.Elem().Kind().String(),
            [GoFunc("formatOptions.FormatDiffSlice.func8")] (reflect.Value vΔ8, diffMode d) => {
                var ssᴷ = new stackAppend<@string>();
                slice<@string> ss = default;
                for (nint i = 0; i < vΔ8.Len(); i++) {
                    switch (tʗ1.Elem().Kind()) {
                    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
                        ss = append(ssᴷ, ss, fmt.Sprint(vΔ8.Index(i).Int()));
                        break;
                    }
                    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64: {
                        ss = append(ss, fmt.Sprint(vΔ8.Index(i).Uint()));
                        break;
                    }
                    case var ᴛ when ᴛ == reflect.Uint8 || ᴛ == reflect.Uintptr: {
                        ss = append(ss, formatHex(vΔ8.Index(i).Uint()));
                        break;
                    }
                    case var ᴛ when ᴛ == reflect.Bool || ᴛ == reflect.Float32 || ᴛ == reflect.Float64 || ᴛ == reflect.Complex64 || ᴛ == reflect.Complex128: {
                        ss = append(ss, fmt.Sprint(vΔ8.Index(i).Interface()));
                        break;
                    }}

                }
                @string s = strings.Join(ss, ", ");
                return new textRecord(Diff: d, Value: ((textLine)slice<byte>(s)));
            });
        break;
    }}

    textNode @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: list, Suffix: "}")));
    if (!isMostlyText) {
        if (t.Kind() == reflect.String) {
            opts = opts.WithTypeMode(emitType);
        }
        return opts.FormatType(t, @out);
    }
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.String: {
        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "strings.Join(", Value: @out, Suffix: fmt.Sprintf(", %q)"u8, delim))));
        if (!AreEqual(t, stringType)) {
            @out = opts.FormatType(t, @out);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "bytes.Join(", Value: @out, Suffix: fmt.Sprintf(", %q)"u8, delim))));
        if (!AreEqual(t, bytesType)) {
            @out = opts.FormatType(t, @out);
        }
        break;
    }}

    return @out;
}

internal static @string formatASCII(@string s) {
    var b = bytes.Repeat([(byte)'.'], len(s));
    for (nint i = 0; i < len(s); i++) {
        if (' ' <= s[i] && s[i] <= '~') {
            b[i] = s[i];
        }
    }
    return (@string)b;
}

internal static textList /*list*/ formatDiffSlice⁔(/*this*/ formatOptions opts, reflect.Value vx, reflect.Value vy, nint chunkSize, @string name, Func<reflect.Value, diffMode, textRecord> makeRec) {
    textList list = default;

    var eq = [GoFunc("formatOptions.formatDiffSlice.func1")] (nint ix, nint iy) => AreEqual(vx.Index(ix).Interface(), vy.Index(iy).Interface());
    var eqʗ1 = eq;
    var es = diff.Difference(vx.Len(), vy.Len(), [GoFunc("formatOptions.formatDiffSlice.func2")] (nint ix, nint iy) => diff.BoolResult(eqʗ1(ix, iy)));

    [GoFunc("formatOptions.formatDiffSlice.func3")] nint appendChunks(reflect.Value v, diffMode d) {
        nint n0 = v.Len();
        while (v.Len() > 0) {
            nint n = chunkSize;
            if (n > v.Len()) {
                n = v.Len();
            }
            var evalᴛ1 = v.Slice(0, n);
            var evalᴛ2 = makeRec(evalᴛ1, d);
            list = append(list, evalᴛ2);
            v = v.Slice(n, v.Len());
        }
        return n0 - v.Len();
    }

    nint numDiffs = default;
    nint maxLen = -1;
    if (opts.LimitVerbosity) {
        maxLen = (((nint)1).Lsh(opts.verbosity())) << 2;
        opts.VerbosityLevel--;
    }

    var groups = coalesceAdjacentEdits(name, es);
    groups = coalesceInterveningIdentical(groups, chunkSize / 4);
    groups = cleanupSurroundingIdentical(groups, eq);
    var maxGroup = new diffStats(Name: name);
    foreach (var (i, vᴛ1) in range(groups)) {
        var ds = vᴛ1;

        if (maxLen >= 0 && numDiffs >= maxLen) {
            maxGroup = maxGroup.Append(ds);
            continue;
        }

        if (ds.NumDiff() == 0) {
            nint numLo = default, numHi = default;
            nint numEqual = ds.NumIgnored + ds.NumIdentical;
            while (numLo < chunkSize * (nint)numContextRecords && numLo + numHi < numEqual && i != 0) {
                numLo++;
            }
            while (numHi < chunkSize * (nint)numContextRecords && numLo + numHi < numEqual && i != len(groups) - 1) {
                numHi++;
            }
            if (numEqual - (numLo + numHi) <= chunkSize && ds.NumIgnored == 0) {
                numHi = numEqual - numLo;
            }

            appendChunks(vx.Slice(0, numLo), diffIdentical);
            if (numEqual > numLo + numHi) {
                ds.NumIdentical -= numLo + numHi;
                list.AppendEllipsis(ds);
            }
            appendChunks(vx.Slice(numEqual - numHi, numEqual), diffIdentical);
            var evalᴛ3 = vx.Len();
            vx = vx.Slice(numEqual, evalᴛ3);
            var evalᴛ4 = vy.Len();
            vy = vy.Slice(numEqual, evalᴛ4);
            continue;
        }

        nint len0 = len(list);
        nint nx = appendChunks(vx.Slice(0, ds.NumIdentical + ds.NumRemoved + ds.NumModified), diffRemoved);
        var evalᴛ5 = vx.Len();
        vx = vx.Slice(nx, evalᴛ5);
        nint ny = appendChunks(vy.Slice(0, ds.NumIdentical + ds.NumInserted + ds.NumModified), diffInserted);
        var evalᴛ6 = vy.Len();
        vy = vy.Slice(ny, evalᴛ6);
        numDiffs += len(list) - len0;
    }
    if (maxGroup.IsZero()) {
        assert(vx.Len() == 0 && vy.Len() == 0);
    } else {
        list.AppendEllipsis(maxGroup);
    }
    return list;
}

internal static slice<diffStats> /*groups*/ coalesceAdjacentEdits(@string name, diff.EditScript es) {
    ref var groups = ref heap<slice<diffStats>>(out var Ꮡgroups);

    byte prevMode = default;
    [GoFunc("coalesceAdjacentEdits.func1")] ж<diffStats> lastStats(byte mode) {
        if (prevMode != mode) {
            Ꮡgroups.ValueSlot = append(Ꮡgroups.ValueSlot, new diffStats(Name: name));
            prevMode = mode;
        }
        return Ꮡ(Ꮡgroups.ValueSlot, len(Ꮡgroups.ValueSlot) - 1);
    }
    foreach (var (_, e) in range<diff.EditType>(es)) {
        switch (e) {
        case var ᴛ when ᴛ == diff.Identity: {
            lastStats((byte)'=').NumIdentical++;
            break;
        }
        case var ᴛ when ᴛ == diff.UniqueX: {
            lastStats((byte)'!').NumRemoved++;
            break;
        }
        case var ᴛ when ᴛ == diff.UniqueY: {
            lastStats((byte)'!').NumInserted++;
            break;
        }
        case var ᴛ when ᴛ == diff.Modified: {
            lastStats((byte)'!').NumModified++;
            break;
        }}

    }
    return groups;
}

internal static slice<diffStats> coalesceInterveningIdentical(slice<diffStats> groups, nint windowSize) {
    (groups, var groupsOrig) = (groups[..0], groups);
    foreach (var (i, ds) in range(groupsOrig)) {
        if (len(groups) >= 2 && ds.NumDiff() > 0) {
            var prev = Ꮡ(groups, len(groups) - 2);
            var curr = Ꮡ(groups, len(groups) - 1);
            var next = Ꮡ(groupsOrig, i);
            var (hadX, hadY) = (prev.NumRemoved > 0, prev.NumInserted > 0);
            var (hasX, hasY) = (next.NumRemoved > 0, next.NumInserted > 0);
            if (((hadX || hasX) && (hadY || hasY)) && curr.NumIdentical <= windowSize) {
                prev.Value = prev.Append(curr.Value).Append(next.Value);
                groups = groups.slice(0, len(groups) - 1);
                continue;
            }
        }
        groups = append(groups, ds);
    }
    return groups;
}

internal static slice<diffStats> cleanupSurroundingIdentical(slice<diffStats> groups, Func<nint, nint, bool> eq) { GoFrame ᒐ = default; try {
    nint ix = default, iy = default;
    foreach (var (i, ds) in range(groups)) {
        if (ds.NumDiff() == 0) {
            ix += ds.NumIdentical;
            iy += ds.NumIdentical;
            continue;
        }

        nint nx = ds.NumIdentical + ds.NumRemoved + ds.NumModified;
        nint ny = ds.NumIdentical + ds.NumInserted + ds.NumModified;
        nint numLeadingIdentical = default, numTrailingIdentical = default;
        for (nint j = 0; j < nx && j < ny && eq(ix + j, iy + j); j++) {
            numLeadingIdentical++;
        }
        for (nint j = 0; j < nx && j < ny && eq(ix + nx - 1 - j, iy + ny - 1 - j); j++) {
            numTrailingIdentical++;
        }
        {
            nint numIdentical = numLeadingIdentical + numTrailingIdentical; if (numIdentical > 0) {
                if (numLeadingIdentical > 0) {
                    if (i - 1 >= 0) {
                        groups[i - 1].NumIdentical += numLeadingIdentical;
                    } else {
                        defer([GoFunc("cleanupSurroundingIdentical.func1")] () => {
                            groups = appendꓸꓸꓸ(slice<diffStats>([new(Name: groups[0].Name, NumIdentical: numLeadingIdentical)]), groups);
                        }, ref ᒐ);
                    }
                    ix += numLeadingIdentical;
                    iy += numLeadingIdentical;
                }
                if (numTrailingIdentical > 0) {
                    if (i + 1 < len(groups)) {
                        groups[i + 1].NumIdentical += numTrailingIdentical;
                    } else {
                        defer([GoFunc("cleanupSurroundingIdentical.func2")] () => {
                            groups = append(groups, new diffStats(Name: groups[len(groups) - 1].Name, NumIdentical: numTrailingIdentical));
                        }, ref ᒐ);
                    }
                }

                nx -= numIdentical;
                ny -= numIdentical;
                groups[i] = new diffStats(Name: ds.Name, NumRemoved: nx, NumInserted: ny);
            }
        }
        ix += nx;
        iy += ny;
    }
    return groups;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end cmp_package
