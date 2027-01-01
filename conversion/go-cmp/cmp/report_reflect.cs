// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using bytes = bytes_package;
using fmt = fmt_package;
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using unicode = unicode_package;
using utf8 = go.unicode.utf8_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;
using go.github.com.google.go_cmp.cmp.@internal;
using go.unicode;

partial class cmp_package {

internal static reflect.Type anyType = reflect.TypeOf((ж<any>)nil).Elem();
internal static reflect.Type stringType = reflect.TypeOf((ж<@string>)nil).Elem();
internal static reflect.Type bytesType = reflect.TypeOf((ж<slice<byte>>)nil).Elem();
internal static reflect.Type byteType = reflect.TypeOf((ж<byte>)nil).Elem();

partial struct formatValueOptions {
    public bool AvoidStringer;
    public bool PrintAddresses;
    public bool QualifiedNames;
    public nint VerbosityLevel;
    public bool LimitVerbosity;
}

internal static textNode FormatType⁔(/*this*/ formatOptions opts, reflect.Type t, textNode s) {
    switch (opts.TypeMode) {
    case var ᴛ when ᴛ == autoType: {
        switch (t.Kind()) {
        case var ᴛ2 when ᴛ2 == reflect.Struct || ᴛ2 == reflect.Slice || ᴛ2 == reflect.Array || ᴛ2 == reflect.Map: {
            if (s.Equal(textNil)) {
                return s;
            }
            break;
        }
        default: {
            return s;
        }}

        if (opts.DiffMode == diffIdentical) {
            return s;
        }
        break;
    }
    case var ᴛ when ᴛ == elideType: {
        return s;
    }}

    ref var typeName = ref heap<@string>(value.TypeString(t, opts.QualifiedNames), out var ᏑtypeName);
    if (t.Name() == ""u8) {
        switch (t.Kind()) {
        case var ᴛ when ᴛ == reflect.Chan || ᴛ == reflect.Func || ᴛ == reflect.Ptr: {
            typeName = "("u8 + typeName + ")"u8;
            break;
        }}

    }
    return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: typeName, Value: wrapParens(s))));
}

internal static textNode wrapParens(textNode s) {
    ж<textWrap> refNode = default;
    var (s2, ok) = s._<ж<textWrap>>(ᐧ); if (ok) {
        switch (s2.Metadata.type()) {
        case leafReference _:
        case trunkReference _:
        case trunkReferences _: {
            refNode = s2;
            var (s3, okΔ1) = (~refNode).Value._<ж<textWrap>>(ᐧ); if (okΔ1) {
                s2 = s3;
            }
            break;
        }}

        var hasParens = strings.HasPrefix(s2.Prefix, "(") && strings.HasSuffix(s2.Suffix, ")");
        var hasBraces = strings.HasPrefix(s2.Prefix, "{") && strings.HasSuffix(s2.Suffix, "}");
        if (hasParens || hasBraces) {
            return s;
        }
    }
    if (refNode != nil) {
        refNode.Value.Value = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "(", Value: (~refNode).Value, Suffix: ")")));
        return s;
    }
    return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "(", Value: s, Suffix: ")")));
}

internal static textNode /*out*/ FormatValue⁔(/*this*/ formatOptions opts, reflect.Value v, reflect.Kind parentKind, ж<pointerReferences> Ꮡptrs) { textNode @out = default; GoFrame ᒐ = default; try {
    ref var ptrs = ref Ꮡptrs.DerefOrNull();

    if (!v.IsValid()) {
        @out = default; goto ᒐdone;
    }
    var t = v.Type();

    if (parentKind == reflect.Slice) {
        ref var ptrRef = ref heap<value.Pointer>(out var ᏑptrRef);
        (ptrRef, var visited) = ptrs.Push(v.Addr());
        if (visited) {
            @out = makeLeafReference(ptrRef, false); goto ᒐdone;
        }
        defer(Ꮡptrs.Pop, ref ᒐ);
        var ptrRefʗ1 = ptrRef;
        defer([GoFunc("formatOptions.FormatValue.func1")] () => {
            @out = wrapTrunkReference(ptrRefʗ1, false, @out);
        }, ref ᒐ);
    }

    if (!opts.AvoidStringer && v.CanInterface()) {
        if ((t.Kind() != reflect.Ptr && t.Kind() != reflect.Interface) || !v.IsNil()) {
            @string prefix = default, strVal = default;
            var vʗ1 = v;
            func([GoFunc("formatOptions.FormatValue.func2")] () => { GoFrame ᒐ = default; try {
                defer([GoFunc("formatOptions.FormatValue.func2.1")] () => {
                    recover();
                }, ref ᒐ);
                switch (vʗ1.Interface().type()) {
                case {} ΔvΔ1 when ΔvΔ1._<error>(out var vΔ1): {
                    strVal = vΔ1.Error();
                    prefix = "e";
                    break;
                }
                case {} ΔvΔ1 when ΔvΔ1._<fmt.Stringer>(out var vΔ1): {
                    strVal = vΔ1.String();
                    prefix = "s";
                    break;
                }}
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
            if (prefix != ""u8) {
                @out = opts.formatString(prefix, strVal); goto ᒐdone;
            }
        }
    }

    bool skipType = default;
    var tʗ1 = t;
    defer([GoFunc("formatOptions.FormatValue.func3")] () => {
        if (!skipType) {
            @out = opts.FormatType(tʗ1, @out);
        }
    }, ref ᒐ);

    var exprᴛ1 = t.Kind();
    var matchᴛ1 = false;
    if (exprᴛ1 == reflect.Bool) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Bool()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Int || exprᴛ1 == reflect.Int8 || exprᴛ1 == reflect.Int16 || exprᴛ1 == reflect.Int32 || exprᴛ1 == reflect.Int64) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Int()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Uint || exprᴛ1 == reflect.Uint16 || exprᴛ1 == reflect.Uint32 || exprᴛ1 == reflect.Uint64) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Uint()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Uint8) { matchᴛ1 = true;
        if (parentKind == reflect.Slice || parentKind == reflect.Array) {
            @out = ((textLine)slice<byte>(formatHex(v.Uint()))); goto ᒐdone;
        }
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Uint()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Uintptr) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(formatHex(v.Uint()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Float32 || exprᴛ1 == reflect.Float64) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Float()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Complex64 || exprᴛ1 == reflect.Complex128) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(fmt.Sprint(v.Complex()))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.String) { matchᴛ1 = true;
        var evalᴛ1 = v.String();
        @out = opts.formatString("", evalᴛ1); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.UnsafePointer || exprᴛ1 == reflect.Chan || exprᴛ1 == reflect.Func) { matchᴛ1 = true;
        @out = ((textLine)slice<byte>(formatPointer(value.PointerOf(v), true))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Struct) { matchᴛ1 = true;
        textList list = default;
        var vΔ3 = makeAddressable(v);
        nint maxLen = vΔ3.NumField();
        if (opts.LimitVerbosity) {
            maxLen = ((((nint)1).Lsh(opts.verbosity())) >> 1) << 2;
            opts.VerbosityLevel--;
        }
        for (nint i = 0; i < vΔ3.NumField(); i++) {
            var vv = vΔ3.Field(i);
            if (vv.IsZero()) {
                continue;
            }
            if (len(list) == maxLen) {
                list.AppendEllipsis(new diffStats());
                break;
            }
            var sf = t.Field(i);
            if (!isExported(sf.Name)) {
                vv = retrieveUnexportedField(vΔ3, sf, true);
            }
            var s = opts.WithTypeMode(autoType).FormatValue(vv, t.Kind(), Ꮡptrs);
            list = append(list, new textRecord(Key: sf.Name, Value: s));
        }
        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: list, Suffix: "}"))); goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Slice) { matchᴛ1 = true;
        if (v.IsNil()) {
            @out = textNil; goto ᒐdone;
        }

        if (AreEqual(t.Elem(), byteType)) {
            var b = v.Bytes();
            var isPrintSpace = [GoFunc("formatOptions.FormatValue.func4")] (rune r) => unicode.IsPrint(r) || unicode.IsSpace(r);
            if (len(b) > 0 && utf8.Valid(b) && len(bytes.TrimFunc(b, isPrintSpace)) == 0) {
                @out = opts.formatString("", (@string)b);
                skipType = true;
                @out = opts.FormatType(t, @out); goto ᒐdone;
            }
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && exprᴛ1 == reflect.Array) { matchᴛ1 = true;
        nint maxLen = v.Len();
        if (opts.LimitVerbosity) {
            maxLen = ((((nint)1).Lsh(opts.verbosity())) >> 1) << 2;
            opts.VerbosityLevel--;
        }
        textList list = default;
        for (nint i = 0; i < v.Len(); i++) {
            if (len(list) == maxLen) {
                list.AppendEllipsis(new diffStats());
                break;
            }
            var s = opts.WithTypeMode(elideType).FormatValue(v.Index(i), t.Kind(), Ꮡptrs);
            list = append(list, new textRecord(Value: s));
        }

        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: list, Suffix: "}")));
        if (t.Kind() == reflect.Slice && opts.PrintAddresses) {
            @string header = fmt.Sprintf("ptr:%v, len:%d, cap:%d"u8, formatPointer(value.PointerOf(v), false), v.Len(), v.Cap());
            @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: pointerDelimPrefix + header + pointerDelimSuffix, Value: @out)));
        }
        goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Map) { matchᴛ1 = true;
        if (v.IsNil()) {
            @out = textNil; goto ᒐdone;
        }

        var (ptrRef, visited) = ptrs.Push(v);
        if (visited) {
            @out = makeLeafReference(ptrRef, opts.PrintAddresses); goto ᒐdone;
        }
        defer(Ꮡptrs.Pop, ref ᒐ);

        nint maxLen = v.Len();
        if (opts.LimitVerbosity) {
            maxLen = ((((nint)1).Lsh(opts.verbosity())) >> 1) << 2;
            opts.VerbosityLevel--;
        }
        textList list = default;
        foreach (var (_, k) in range(value.SortKeys(v.MapKeys()))) {
            if (len(list) == maxLen) {
                list.AppendEllipsis(new diffStats());
                break;
            }
            @string sk = formatMapKey(k, false, Ꮡptrs);
            var sv = opts.WithTypeMode(elideType).FormatValue(v.MapIndex(k), t.Kind(), Ꮡptrs);
            list = append(list, new textRecord(Key: sk, Value: sv));
        }

        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: list, Suffix: "}")));
        @out = wrapTrunkReference(ptrRef, opts.PrintAddresses, @out);
        goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Ptr) { matchᴛ1 = true;
        if (v.IsNil()) {
            @out = textNil; goto ᒐdone;
        }

        var (ptrRef, visited) = ptrs.Push(v);
        if (visited) {
            @out = makeLeafReference(ptrRef, opts.PrintAddresses);
            @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "&", Value: @out))); goto ᒐdone;
        }
        defer(Ꮡptrs.Pop, ref ᒐ);

        if (v.Type().Name() == ""u8) {
            skipType = true;
        }
        var evalᴛ2 = v.Elem();
        var evalᴛ3 = t.Kind();
        @out = opts.FormatValue(evalᴛ2, evalᴛ3, Ꮡptrs);
        @out = wrapTrunkReference(ptrRef, opts.PrintAddresses, @out);
        @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "&", Value: @out)));
        goto ᒐdone;
    }
    if (exprᴛ1 == reflect.Interface) {
        if (v.IsNil()) {
            @out = textNil; goto ᒐdone;
        }
        @out = opts.WithTypeMode(emitType).FormatValue(v.Elem(), t.Kind(), Ꮡptrs); goto ᒐdone;
    }
    if (!matchᴛ1) { /* default: */
        throw panic(fmt.Sprintf("%v kind not handled"u8, v.Kind()));
    }

} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return @out; }

internal static textNode formatString⁔(/*this*/ formatOptions opts, @string prefix, @string s) {
    nint maxLen = len(s);
    nint maxLines = strings.Count(s, "\n") + 1;
    if (opts.LimitVerbosity) {
        maxLen = (((nint)1).Lsh(opts.verbosity())) << 5;
        maxLines = (((nint)1).Lsh(opts.verbosity())) << 2;
    }

    var lines = strings.Split(strings.TrimSuffix(s, "\n"), "\n");
    var isTripleQuoted = len(lines) >= 4 && (opts.DiffMode == (rune)'-' || opts.DiffMode == (rune)'+');
    for (nint i = 0; i < len(lines) && isTripleQuoted; i++) {
        lines[i] = strings.TrimPrefix(strings.TrimSuffix(lines[i], "\r"), "\r");
        var isPrintable = [GoFunc("formatOptions.formatString.func1")] (rune r) => unicode.IsPrint(r) || r == '\t';
        @string line = lines[i];
        isTripleQuoted = !strings.HasPrefix(strings.TrimPrefix(line, prefix), @"""""""") && !strings.HasPrefix(line, "...") && strings.TrimFunc(line, isPrintable) == ""u8 && len(line) <= maxLen;
    }
    if (isTripleQuoted) {
        textList list = default;
        list = append(list, new textRecord(Diff: opts.DiffMode, Value: ((textLine)slice<byte>(prefix + @""""""""u8)), ElideComma: true));
        foreach (var (i, line) in range(lines)) {
            nint numElided = len(lines) - i; if (i == maxLines - 1 && numElided > 1) {
                commentString comment = (commentString)fmt.Sprintf("%d elided lines"u8, numElided);
                list = append(list, new textRecord(Diff: opts.DiffMode, Value: textEllipsis, ElideComma: true, Comment: comment));
                break;
            }
            list = append(list, new textRecord(Diff: opts.DiffMode, Value: ((textLine)slice<byte>(line)), ElideComma: true));
        }
        list = append(list, new textRecord(Diff: opts.DiffMode, Value: ((textLine)slice<byte>(prefix + @""""""""u8)), ElideComma: true));
        return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "(", Value: list, Suffix: ")")));
    }

    if (len(s) > maxLen + len(textEllipsis)) {
        return ((textLine)slice<byte>(prefix + formatString(s.slice(0, maxLen)) + ((@string)(slice<byte>)textEllipsis)));
    }
    return ((textLine)slice<byte>(prefix + formatString(s)));
}

internal static partial @string formatMapKey(reflect.Value v, bool disambiguate, ж<pointerReferences> ptrs) {
    formatOptions opts = new(nil);
    opts.DiffMode = diffIdentical;
    opts.TypeMode = elideType;
    opts.PrintAddresses = disambiguate;
    opts.AvoidStringer = disambiguate;
    opts.QualifiedNames = disambiguate;
    opts.VerbosityLevel = maxVerbosityPreset;
    opts.LimitVerbosity = true;
    @string s = opts.FormatValue(v, reflect.Map, ptrs).String();
    return strings.TrimSpace(s);
}

internal static @string formatString(@string s) {
    @string qs = strconv.Quote(s);
    if (len(qs) == 1 + len(s) + 1) {
        return qs;
    }

    var rawInvalid = [GoFunc("formatString.func1")] (rune r) => r == '`' || r == '\n' || !(unicode.IsPrint(r) || r == '\t');
    if (utf8.ValidString(s) && strings.IndexFunc(s, rawInvalid) < 0) {
        return "`"u8 + s + "`"u8;
    }
    return qs;
}

internal static @string formatHex(uint64 u) {
    @string f = default;
    switch (ᐧ) {
    case {} when u is <= 0xff: {
        f = "0x%02x";
        break;
    }
    case {} when u is <= 0xffff: {
        f = "0x%04x";
        break;
    }
    case {} when u is <= 0xffffff: {
        f = "0x%06x";
        break;
    }
    case {} when u is <= 0xffffffffU: {
        f = "0x%08x";
        break;
    }
    case {} when u is <= 0xffffffffffUL: {
        f = "0x%010x";
        break;
    }
    case {} when u is <= 0xffffffffffffUL: {
        f = "0x%012x";
        break;
    }
    case {} when u is <= 0xffffffffffffffUL: {
        f = "0x%014x";
        break;
    }
    case {} when u is <= 0xffffffffffffffffUL: {
        f = "0x%016x";
        break;
    }}

    return fmt.Sprintf(f, u);
}

} // end cmp_package
