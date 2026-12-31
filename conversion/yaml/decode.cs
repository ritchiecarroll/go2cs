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

// Converted from Go source: "decode.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.go.yaml.@in.yaml.v3;

using encoding = encoding_package;
using base64 = global::go.encoding.base64_package;
using fmt = fmt_package;
using io = io_package;
using math = math_package;
using reflect = reflect_package;
using strconv = strconv_package;
using time = time_package;
using global::go.encoding;

partial class yaml_package {

partial struct parser {
    internal yaml_parser_t Δparser;
    internal yaml_event_t @event;
    internal ж<Node> doc;
    internal map<@string, ж<Node>> anchors;
    internal bool doneInit;
    internal bool textless;
}

internal static ж<parser> newParser(slice<byte> b) {
    ref var p = ref heap<parser>(new parser(), out var Ꮡp);
    if (!yaml_parser_initialize(ref p.Δparser)) {
        throw panic("failed to initialize YAML emitter");
    }
    if (len(b) == 0) {
        b = [(byte)'\n'];
    }
    yaml_parser_set_input_string(ref p.Δparser, b);
    return Ꮡp;
}

internal static ж<parser> newParserFromReader(io.Reader r) {
    ref var p = ref heap<parser>(new parser(), out var Ꮡp);
    if (!yaml_parser_initialize(ref p.Δparser)) {
        throw panic("failed to initialize YAML emitter");
    }
    yaml_parser_set_input_reader(ref p.Δparser, r);
    return Ꮡp;
}

internal static void init⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (p.doneInit) {
        return;
    }
    p.anchors = new map<@string, ж<Node>>();
    Ꮡp.expect(yaml_STREAM_START_EVENT);
    p.doneInit = true;
}

internal static void destroy⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (p.@event.typ != yaml_NO_EVENT) {
        yaml_event_delete(ref builtin.nonnil(ref p).@event);
    }
    yaml_parser_delete(ref builtin.nonnil(ref p).Δparser);
}

internal static void expect⁔(/*this*/ ж<parser> Ꮡp, yaml_event_type_t e) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (p.@event.typ == yaml_NO_EVENT) {
        if (!yaml_parser_parse(Ꮡp.ᏑΔparser, ref builtin.nonnil(ref p).@event)) {
            p.fail();
        }
    }
    if (p.@event.typ == yaml_STREAM_END_EVENT) {
        failf("attempted to go past the end of stream; corrupted value?");
    }
    if (p.@event.typ != e) {
        p.Δparser.problem = fmt.Sprintf("expected %s event but got %s"u8, e, p.@event.typ);
        p.fail();
    }
    yaml_event_delete(ref builtin.nonnil(ref p).@event);
    p.@event.typ = yaml_NO_EVENT;
}

internal static yaml_event_type_t peek⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (p.@event.typ != yaml_NO_EVENT) {
        return p.@event.typ;
    }
    if (!yaml_parser_parse(Ꮡp.ᏑΔparser, ref builtin.nonnil(ref p).@event) || p.Δparser.error != yaml_NO_ERROR) {
        p.fail();
    }
    return p.@event.typ;
}

internal static void fail⁔(/*this*/ ref parser p) {
    @string where = default;
    nint line = default;
    if (p.Δparser.context_mark.line != 0) {
        line = p.Δparser.context_mark.line;
        if (p.Δparser.error == yaml_SCANNER_ERROR) {
            line++;
        }
    } else if (p.Δparser.problem_mark.line != 0) {
        line = p.Δparser.problem_mark.line;
        if (p.Δparser.error == yaml_SCANNER_ERROR) {
            line++;
        }
    }
    if (line != 0) {
        where = "line "u8 + strconv.Itoa(line) + ": "u8;
    }
    @string msg = default;
    if (len(p.Δparser.problem) > 0) {
        msg = p.Δparser.problem;
    } else {
        msg = "unknown problem parsing YAML content";
    }
    failf("%s%s", where, msg);
}

internal static void anchor⁔(/*this*/ ref parser p, ж<Node> Ꮡn, slice<byte> anchor) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (anchor != nil) {
        n.Anchor = (@string)anchor;
        p.anchors[n.Anchor] = Ꮡn;
    }
}

internal static ж<Node> parse⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp.init();
    switch (Ꮡp.peek()) {
    case var ᴛ when ᴛ == yaml_SCALAR_EVENT: {
        return Ꮡp.scalar();
    }
    case var ᴛ when ᴛ == yaml_ALIAS_EVENT: {
        return Ꮡp.alias();
    }
    case var ᴛ when ᴛ == yaml_MAPPING_START_EVENT: {
        return Ꮡp.mapping();
    }
    case var ᴛ when ᴛ == yaml_SEQUENCE_START_EVENT: {
        return Ꮡp.sequence();
    }
    case var ᴛ when ᴛ == yaml_DOCUMENT_START_EVENT: {
        return Ꮡp.document();
    }
    case var ᴛ when ᴛ == yaml_STREAM_END_EVENT: {
        return default;
    }
    case var ᴛ when ᴛ == yaml_TAIL_COMMENT_EVENT: {
        throw panic("internal error: unexpected tail comment event (please report)");
        break;
    }
    default: {
        throw panic("internal error: attempted to parse unknown event (please report): " + p.@event.typ.String());
        break;
    }}

}

internal static ж<Node> node⁔(/*this*/ ref parser p, Kind kind, @string defaultTag, @string tag, @string value) {
    ref var style = ref heap(new Style(), out var Ꮡstyle);
    if (tag != ""u8 && tag != "!"u8) {
        tag = shortTag(tag);
        style = TaggedStyle;
    } else if (defaultTag != ""u8) {
        tag = defaultTag;
    } else if (kind == ScalarNode) {
        (tag, _) = resolve("", value);
    }
    var n = Ꮡ(new Node(
        Kind: kind,
        Tag: tag,
        Value: value,
        Style: style
    ));
    if (!p.textless) {
        n.Line = p.@event.start_mark.line + 1;
        n.Column = p.@event.start_mark.column + 1;
        n.HeadComment = (@string)p.@event.head_comment;
        n.LineComment = (@string)p.@event.line_comment;
        n.FootComment = (@string)p.@event.foot_comment;
    }
    return n;
}

internal static ж<Node> parseChild⁔(/*this*/ ж<parser> Ꮡp, ж<Node> Ꮡparent) {
    ref var parent = ref Ꮡparent.DerefOrNull();

    var child = Ꮡp.parse();
    parent.Content = append(parent.Content, child);
    return child;
}

internal static ж<Node> document⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var n = p.node(DocumentNode, "", "", "");
    p.doc = n;
    Ꮡp.expect(yaml_DOCUMENT_START_EVENT);
    Ꮡp.parseChild(n);
    if (Ꮡp.peek() == yaml_DOCUMENT_END_EVENT) {
        n.FootComment = (@string)p.@event.foot_comment;
    }
    Ꮡp.expect(yaml_DOCUMENT_END_EVENT);
    return n;
}

internal static ж<Node> alias⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var n = p.node(AliasNode, "", "", (@string)p.@event.anchor);
    n.Alias = p.anchors[(~n).Value];
    if (n.Alias == nil) {
        failf("unknown anchor '%s' referenced", (~n).Value);
    }
    Ꮡp.expect(yaml_ALIAS_EVENT);
    return n;
}

internal static ж<Node> scalar⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    yaml_scalar_style_t parsedStyle = p.@event.scalar_style();
    Style nodeStyle = default;
    switch (ᐧ) {
    case {} when (yaml_scalar_style_t)(parsedStyle & yaml_DOUBLE_QUOTED_SCALAR_STYLE) != 0: {
        nodeStyle = DoubleQuotedStyle;
        break;
    }
    case {} when (yaml_scalar_style_t)(parsedStyle & yaml_SINGLE_QUOTED_SCALAR_STYLE) != 0: {
        nodeStyle = SingleQuotedStyle;
        break;
    }
    case {} when (yaml_scalar_style_t)(parsedStyle & yaml_LITERAL_SCALAR_STYLE) != 0: {
        nodeStyle = LiteralStyle;
        break;
    }
    case {} when (yaml_scalar_style_t)(parsedStyle & yaml_FOLDED_SCALAR_STYLE) != 0: {
        nodeStyle = FoldedStyle;
        break;
    }}

    @string nodeValue = ((@string)p.@event.value);
    @string nodeTag = ((@string)p.@event.tag);
    @string defaultTag = default;
    if (nodeStyle == 0) {
        if (nodeValue == "<<"u8) {
            defaultTag = mergeTag;
        }
    } else {
        defaultTag = strTag;
    }
    var n = p.node(ScalarNode, defaultTag, nodeTag, nodeValue);
    n.Style |= (Style)(nodeStyle);
    p.anchor(n, p.@event.anchor);
    Ꮡp.expect(yaml_SCALAR_EVENT);
    return n;
}

internal static ж<Node> sequence⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var n = p.node(SequenceNode, seqTag, (@string)p.@event.tag, "");
    if ((yaml_sequence_style_t)(p.@event.sequence_style() & yaml_FLOW_SEQUENCE_STYLE) != 0) {
        n.Style |= (Style)(FlowStyle);
    }
    p.anchor(n, p.@event.anchor);
    Ꮡp.expect(yaml_SEQUENCE_START_EVENT);
    while (Ꮡp.peek() != yaml_SEQUENCE_END_EVENT) {
        Ꮡp.parseChild(n);
    }
    n.LineComment = (@string)p.@event.line_comment;
    n.FootComment = (@string)p.@event.foot_comment;
    Ꮡp.expect(yaml_SEQUENCE_END_EVENT);
    return n;
}

internal static ж<Node> mapping⁔(/*this*/ ж<parser> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var n = p.node(MappingNode, mapTag, (@string)p.@event.tag, "");
    var block = true;
    if ((yaml_mapping_style_t)(p.@event.mapping_style() & yaml_FLOW_MAPPING_STYLE) != 0) {
        block = false;
        n.Style |= (Style)(FlowStyle);
    }
    p.anchor(n, p.@event.anchor);
    Ꮡp.expect(yaml_MAPPING_START_EVENT);
    while (Ꮡp.peek() != yaml_MAPPING_END_EVENT) {
        var k = Ꮡp.parseChild(n);
        if (block && k.FootComment != ""u8) {
            if (len(n.Content) > 2) {
                n.Content[len(n.Content) - 3].FootComment = k.FootComment;
                k.FootComment = "";
            }
        }
        var v = Ꮡp.parseChild(n);
        if (k.FootComment == ""u8 && v.FootComment != ""u8) {
            k.FootComment = v.FootComment;
            v.FootComment = "";
        }
        if (Ꮡp.peek() == yaml_TAIL_COMMENT_EVENT) {
            if (k.FootComment == ""u8) {
                k.FootComment = (@string)p.@event.foot_comment;
            }
            Ꮡp.expect(yaml_TAIL_COMMENT_EVENT);
        }
    }
    n.LineComment = (@string)p.@event.line_comment;
    n.FootComment = (@string)p.@event.foot_comment;
    if ((Style)(n.Style & FlowStyle) == 0 && n.FootComment != ""u8 && len(n.Content) > 1) {
        n.Content[len(n.Content) - 2].FootComment = n.FootComment;
        n.FootComment = "";
    }
    Ꮡp.expect(yaml_MAPPING_END_EVENT);
    return n;
}

partial struct decoder {
    internal ж<Node> doc;
    internal map<ж<Node>, bool> aliases;
    internal slice<@string> terrors;
    internal reflect.Type stringMapType;
    internal reflect.Type generalMapType;
    internal bool knownFields;
    internal bool uniqueKeys;
    internal nint decodeCount;
    internal nint aliasCount;
    internal nint aliasDepth;
    internal map<any, bool> mergedFields;
}

internal static reflect.Type nodeType = reflect.TypeOf(new Node());
internal static reflect.Type durationType = reflect.TypeOf((time.Duration)0);
internal static reflect.Type stringMapType = reflect.TypeOf(new map<@string, any>{});
internal static reflect.Type generalMapType = reflect.TypeOf(new map<any, any>{});
internal static reflect.Type ifaceType = generalMapType.Elem();
internal static reflect.Type timeType = reflect.TypeOf(new time.Time());
internal static reflect.Type ptrTimeType = reflect.TypeOf(Ꮡ(new time.Time()));

internal static ж<decoder> newDecoder() {
    var d = Ꮡ(new decoder(
        stringMapType: stringMapType,
        generalMapType: generalMapType,
        uniqueKeys: true
    ));
    d.aliases = new map<ж<Node>, bool>();
    return d;
}

internal static void terror⁔(/*this*/ ref decoder d, ж<Node> Ꮡn, @string tag, reflect.Value @out) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.Tag != ""u8) {
        tag = n.Tag;
    }
    @string value = n.Value;
    if (tag != seqTag && tag != mapTag) {
        if (len(value) > 10) {
            value = " `" + value[..7] + "...`";
        } else {
            value = " `"u8 + value + "`"u8;
        }
    }
    var evalᴛ1 = shortTag(tag);
    var evalᴛ2 = @out.Type();
    var evalᴛ3 = fmt.Sprintf("line %d: cannot unmarshal %s%s into %s"u8, n.Line, evalᴛ1, value, evalᴛ2);
    d.terrors = append(d.terrors, evalᴛ3);
}

internal static partial bool /*good*/ callUnmarshaler⁔(/*this*/ ref decoder d, ж<Node> n, Unmarshaler u) {
    var err = u.UnmarshalYAML(n);
    var (e, ok) = err._<ж<TypeError>>(ᐧ); if (ok) {
        d.terrors = appendꓸꓸꓸ(d.terrors, e.Errors);
        return false;
    }
    if (err != nil) {
        fail(err);
    }
    return true;
}

internal static bool /*good*/ callObsoleteUnmarshaler⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> n, obsoleteUnmarshaler u) {
    ref var d = ref Ꮡd.DerefOrNull();

    nint terrlen = len(d.terrors);
    var err = u.UnmarshalYAML([GoFunc("(*decoder).callObsoleteUnmarshaler.func1")] error (any v) => { heap<error>(out var ᏑerrΔ1); GoFrame ᒐ = default; try {
        ref var errΔ1 = ref ᏑerrΔ1.ValueSlot;
        defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), ᏑerrΔ1, ref ᒐ, recovers: true);
        Ꮡd.unmarshal(n, reflect.ValueOf(v));
        if (len(Ꮡd.Value.terrors) > terrlen) {
            var issues = Ꮡd.Value.terrors.slice(terrlen);
            Ꮡd.Value.terrors = Ꮡd.Value.terrors.slice(0, terrlen);
            ᏑerrΔ1.ValueSlot = new TypeErrorжerror(Ꮡ(new TypeError(issues))); goto ᒐdone;
        }
        ᏑerrΔ1.ValueSlot = default; goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return ᏑerrΔ1.ValueSlot; });
    var (e, ok) = err._<ж<TypeError>>(ᐧ); if (ok) {
        d.terrors = appendꓸꓸꓸ(d.terrors, e.Errors);
        return false;
    }
    if (err != nil) {
        fail(err);
    }
    return true;
}

internal static (reflect.Value newout, bool unmarshaled, bool good) prepare⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    bool good = default;
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.ShortTag() == nullTag) {
        return (@out, false, false);
    }
    var again = true;
    while (again) {
        again = false;
        if (@out.Kind() == reflect.Ptr) {
            if (@out.IsNil()) {
                @out.Set(reflect.New(@out.Type().Elem()));
            }
            @out = @out.Elem();
            again = true;
        }
        if (@out.CanAddr()) {
            var outi = @out.Addr().Interface();
            {
                var (u, ok) = outi._<Unmarshaler>(ᐧ); if (ok) {
                    good = d.callUnmarshaler(Ꮡn, u);
                    return (@out, true, good);
                }
            }
            {
                var (u, ok) = outi._<obsoleteUnmarshaler>(ᐧ); if (ok) {
                    good = Ꮡd.callObsoleteUnmarshaler(Ꮡn, u);
                    return (@out, true, good);
                }
            }
        }
    }
    return (@out, false, false);
}

internal static reflect.Value /*field*/ fieldByIndex⁔(/*this*/ ref decoder d, ж<Node> Ꮡn, reflect.Value v, slice<nint> index) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.ShortTag() == nullTag) {
        return new reflect.Value();
    }
    foreach (var (_, num) in range(index)) {
        for (;;) {
            if (v.Kind() == reflect.Ptr) {
                if (v.IsNil()) {
                    v.Set(reflect.New(v.Type().Elem()));
                }
                v = v.Elem();
                continue;
            }
            break;
        }
        v = v.Field(num);
    }
    return v;
}

internal static UntypedInt alias_ratio_range_low => 400000;
internal static UntypedInt alias_ratio_range_high => 4000000;
internal const float64 alias_ratio_range = /* float64(alias_ratio_range_high - alias_ratio_range_low) */ 3.6e+06;

internal static float64 allowedAliasRatio(nint decodeCount) {
    switch (ᐧ) {
    case {} when decodeCount <= alias_ratio_range_low: {
        return 0.99D;
    }
    case {} when decodeCount >= alias_ratio_range_high: {
        return 0.10D;
    }
    default: {
        return 0.99D - 0.89D * ((float64)(decodeCount - (nint)alias_ratio_range_low) / alias_ratio_range);
    }}

}

internal static bool /*good*/ unmarshal⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    bool good = default;
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    d.decodeCount++;
    if (d.aliasDepth > 0) {
        d.aliasCount++;
    }
    if (d.aliasCount > 100 && d.decodeCount > 1000 && ((allowedAliasRatio(d.decodeCount)) is var evalᴛ1 && (float64)d.aliasCount / (float64)d.decodeCount > evalᴛ1)) {
        failf("document contains excessive aliasing");
    }
    if (AreEqual(@out.Type(), nodeType)) {
        @out.Set(reflect.ValueOf(Ꮡn.OrTypedNil()).Elem());
        return true;
    }
    switch (n.Kind) {
    case var ᴛ when ᴛ == DocumentNode: {
        return Ꮡd.document(Ꮡn, @out);
    }
    case var ᴛ when ᴛ == AliasNode: {
        return Ꮡd.alias(Ꮡn, @out);
    }}

    (@out, var unmarshaled, good) = Ꮡd.prepare(Ꮡn, @out);
    if (unmarshaled) {
        return good;
    }
    var exprᴛ2 = n.Kind;
    var matchᴛ1 = false;
    if (exprᴛ2 == ScalarNode) { matchᴛ1 = true;
        good = d.scalar(Ꮡn, @out);
    }
    else if (exprᴛ2 == MappingNode) { matchᴛ1 = true;
        good = Ꮡd.mapping(Ꮡn, @out);
    }
    else if (exprᴛ2 == SequenceNode) { matchᴛ1 = true;
        good = Ꮡd.sequence(Ꮡn, @out);
    }
    else if (exprᴛ2 == (Kind)(0)) { matchᴛ1 = true;
        if (n.IsZero()) {
            return d.@null(@out);
        }
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1) { /* default: */
        failf("cannot decode node with unknown kind %d", n.Kind);
    }

    return good;
}

internal static bool /*good*/ document⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    if (len(n.Content) == 1) {
        d.doc = Ꮡn;
        Ꮡd.unmarshal(n.Content[0], @out);
        return true;
    }
    return false;
}

internal static bool /*good*/ alias⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    bool good = default;
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    if (d.aliases[Ꮡn]) {
        failf("anchor '%s' value contains itself", n.Value);
    }
    d.aliases[Ꮡn] = true;
    d.aliasDepth++;
    good = Ꮡd.unmarshal(n.Alias, @out);
    d.aliasDepth--;
    delete(d.aliases, Ꮡn);
    return good;
}

internal static reflect.Value zeroValue = new(nil);

internal static void resetMap(reflect.Value @out) {
    foreach (var (_, k) in range(@out.MapKeys())) {
        @out.SetMapIndex(k, zeroValue);
    }
}

internal static bool null⁔(/*this*/ ref decoder d, reflect.Value @out) {
    if (@out.CanAddr()) {
        switch (@out.Kind()) {
        case var ᴛ when ᴛ == reflect.Interface || ᴛ == reflect.Ptr || ᴛ == reflect.Map || ᴛ == reflect.Slice: {
            @out.Set(reflect.Zero(@out.Type()));
            return true;
        }}

    }
    return false;
}

internal static bool scalar⁔(/*this*/ ref decoder d, ж<Node> Ꮡn, reflect.Value @out) {
    ref var n = ref Ꮡn.DerefOrNull();

    @string tag = default;
    any resolved = default;
    if (n.indicatedString()) {
        tag = strTag;
        resolved = n.Value;
    } else {
        (tag, resolved) = resolve(n.Tag, n.Value);
        if (tag == binaryTag) {
            var (data, err) = base64.StdEncoding.DecodeString(resolved._<@string>());
            if (err != nil) {
                failf("!!binary value contains invalid base64 data");
            }
            resolved = (@string)data;
        }
    }
    if (resolved == nil) {
        return d.@null(@out);
    }
    {
        var resolvedv = reflect.ValueOf(resolved); if (AreEqual(@out.Type(), resolvedv.Type())) {
            @out.Set(resolvedv);
            return true;
        }
    }
    if (@out.CanAddr()) {
        var (u, ok) = @out.Addr().Interface()._<encoding.TextUnmarshaler>(ᐧ);
        if (ok) {
            slice<byte> text = default;
            if (tag == binaryTag) {
                text = slice<byte>(resolved._<@string>());
            } else {
                text = slice<byte>(n.Value);
            }
            var err = u.UnmarshalText(text);
            if (err != nil) {
                fail(err);
            }
            return true;
        }
    }
    switch (@out.Kind()) {
    case var ᴛ when ᴛ == reflect.String: {
        if (tag == binaryTag) {
            @out.SetString(resolved._<@string>());
            return true;
        }
        @out.SetString(n.Value);
        return true;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        @out.Set(reflect.ValueOf(resolved));
        return true;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        var isDuration = AreEqual(@out.Type(), durationType);

        switch (resolved.type()) {
        case nint resolvedΔ5: {
            if (!isDuration && !@out.OverflowInt((int64)resolvedΔ5)) {
                @out.SetInt((int64)resolvedΔ5);
                return true;
            }
            break;
        }
        case int64 resolvedΔ5: {
            if (!isDuration && !@out.OverflowInt(resolvedΔ5)) {
                @out.SetInt(resolvedΔ5);
                return true;
            }
            break;
        }
        case uint64 resolvedΔ5: {
            if (!isDuration && resolvedΔ5 <= math.MaxInt64 && !@out.OverflowInt((int64)resolvedΔ5)) {
                @out.SetInt((int64)resolvedΔ5);
                return true;
            }
            break;
        }
        case float64 resolvedΔ5: {
            if (!isDuration && resolvedΔ5 <= math.MaxInt64 && !@out.OverflowInt(trunc<int64>(resolvedΔ5))) {
                @out.SetInt(trunc<int64>(resolvedΔ5));
                return true;
            }
            break;
        }
        case @string resolvedΔ5: {
            if (AreEqual(@out.Type(), durationType)) {
                var (dΔ2, err) = time.ParseDuration(resolvedΔ5);
                if (err == nil) {
                    @out.SetInt((int64)dΔ2);
                    return true;
                }
            }
            break;
        }}
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        switch (resolved.type()) {
        case nint resolvedΔ6: {
            if (resolvedΔ6 >= 0 && !@out.OverflowUint((uint64)resolvedΔ6)) {
                @out.SetUint((uint64)resolvedΔ6);
                return true;
            }
            break;
        }
        case int64 resolvedΔ6: {
            if (resolvedΔ6 >= 0 && !@out.OverflowUint((uint64)resolvedΔ6)) {
                @out.SetUint((uint64)resolvedΔ6);
                return true;
            }
            break;
        }
        case uint64 resolvedΔ6: {
            if (!@out.OverflowUint((uint64)resolvedΔ6)) {
                @out.SetUint((uint64)resolvedΔ6);
                return true;
            }
            break;
        }
        case float64 resolvedΔ6: {
            if (resolvedΔ6 <= math.MaxUint64 && !@out.OverflowUint(trunc<uint64>(resolvedΔ6))) {
                @out.SetUint(trunc<uint64>(resolvedΔ6));
                return true;
            }
            break;
        }}
        break;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        switch (resolved.type()) {
        case bool resolvedΔ7: {
            @out.SetBool(resolvedΔ7);
            return true;
        }
        case @string resolvedΔ7: {
            switch (ᐧ) {
            case {} when resolvedΔ7 == "y"u8 || resolvedΔ7 == "Y"u8 || resolvedΔ7 == "yes"u8 || resolvedΔ7 == "Yes"u8 || resolvedΔ7 == "YES"u8 || resolvedΔ7 == "on"u8 || resolvedΔ7 == "On"u8 || resolvedΔ7 == "ON"u8: {
                @out.SetBool(true);
                return true;
            }
            case {} when resolvedΔ7 == "n"u8 || resolvedΔ7 == "N"u8 || resolvedΔ7 == "no"u8 || resolvedΔ7 == "No"u8 || resolvedΔ7 == "NO"u8 || resolvedΔ7 == "off"u8 || resolvedΔ7 == "Off"u8 || resolvedΔ7 == "OFF"u8: {
                @out.SetBool(false);
                return true;
            }}

            break;
        }}
        break;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        switch (resolved.type()) {
        case nint resolvedΔ8: {
            @out.SetFloat((float64)resolvedΔ8);
            return true;
        }
        case int64 resolvedΔ8: {
            @out.SetFloat((float64)resolvedΔ8);
            return true;
        }
        case uint64 resolvedΔ8: {
            @out.SetFloat((float64)resolvedΔ8);
            return true;
        }
        case float64 resolvedΔ8: {
            @out.SetFloat(resolvedΔ8);
            return true;
        }}
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        var resolvedv = reflect.ValueOf(resolved); if (AreEqual(@out.Type(), resolvedv.Type())) {
            @out.Set(resolvedv);
            return true;
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        throw panic("yaml internal error: please report the issue");
        break;
    }}

    d.terror(Ꮡn, tag, @out);
    return false;
}

internal static reflect.Value settableValueOf(any i) {
    var v = reflect.ValueOf(i);
    var sv = reflect.New(v.Type()).Elem();
    sv.Set(v);
    return sv;
}

internal static bool /*good*/ sequence⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    nint l = len(n.Content);

    reflect.Value iface = new(nil);
    switch (@out.Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        @out.Set(reflect.MakeSlice(@out.Type(), l, l));
        break;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        if (l != @out.Len()) {
            failf("invalid array: want %d elements but got %d", @out.Len(), l);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        iface = @out;
        @out = settableValueOf(new slice<any>(l));
        break;
    }
    default: {
        d.terror(Ꮡn, seqTag, @out);
        return false;
    }}

    var et = @out.Type().Elem();

    nint j = 0;
    for (nint i = 0; i < l; i++) {
        var e = reflect.New(et).Elem();
        var ok = Ꮡd.unmarshal(n.Content[i], e); if (ok) {
            @out.Index(j).Set(e);
            j++;
        }
    }
    if (@out.Kind() != reflect.Array) {
        @out.Set(@out.Slice(0, j));
    }
    if (iface.IsValid()) {
        iface.Set(@out);
    }
    return true;
}

internal static bool /*good*/ mapping⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    nint l = len(n.Content);
    if (d.uniqueKeys) {
        nint nerrs = len(d.terrors);
        for (nint i = 0; i < l; i += 2) {
            var ni = n.Content[i];
            for (nint j = i + 2; j < l; j += 2) {
                var nj = n.Content[j];
                if (ni.Kind == nj.Kind && (~ni).Value == (~nj).Value) {
                    var evalᴛ1 = fmt.Sprintf("line %d: mapping key %#v already defined at line %d"u8, nj.Line, (~nj).Value, ni.Line);
                    d.terrors = append(d.terrors, evalᴛ1);
                }
            }
        }
        if (len(d.terrors) > nerrs) {
            return false;
        }
    }
    switch (@out.Kind()) {
    case var ᴛ when ᴛ == reflect.Struct: {
        return Ꮡd.mappingStruct(Ꮡn, @out);
    }
    case var ᴛ when ᴛ == reflect.Map: {
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        var iface = @out;
        if (isStringMap(ref (Ꮡn).DerefOrNull())) {
            @out = reflect.MakeMap(d.stringMapType);
        } else {
            @out = reflect.MakeMap(d.generalMapType);
        }
        iface.Set(@out);
        break;
    }
    default: {
        d.terror(Ꮡn, mapTag, @out);
        return false;
    }}

    var outt = @out.Type();
    var kt = outt.Key();
    var et = outt.Elem();

    var stringMapType = d.stringMapType;
    var generalMapType = d.generalMapType;
    if (AreEqual(outt.Elem(), ifaceType)) {
        if (outt.Key().Kind() == reflect.String) {
            d.stringMapType = outt;
        } else if (AreEqual(outt.Key(), ifaceType)) {
            d.generalMapType = outt;
        }
    }

    var mergedFields = d.mergedFields;
    d.mergedFields = default;

    ж<Node> mergeNode = default;

    var mapIsNew = false;
    if (@out.IsNil()) {
        @out.Set(reflect.MakeMap(outt));
        mapIsNew = true;
    }
    for (nint i = 0; i < l; i += 2) {
        if (isMerge(ref (n.Content[i]).DerefOrNull())) {
            mergeNode = n.Content[i + 1];
            continue;
        }
        var k = reflect.New(kt).Elem();
        if (Ꮡd.unmarshal(n.Content[i], k)) {
            if (mergedFields != nil) {
                var ki = k.Interface();
                if (d.getPossiblyUnhashableKey(mergedFields, ki)) {
                    continue;
                }
                d.setPossiblyUnhashableKey(mergedFields, ki, true);
            }
            reflect.Kind kkind = k.Kind();
            if (kkind == reflect.Interface) {
                kkind = k.Elem().Kind();
            }
            if (kkind == reflect.Map || kkind == reflect.Slice) {
                failf("invalid map key: %#v", k.Interface());
            }
            var e = reflect.New(et).Elem();
            if (Ꮡd.unmarshal(n.Content[i + 1], e) || n.Content[i + 1].ShortTag() == nullTag && (mapIsNew || !@out.MapIndex(k).IsValid())) {
                @out.SetMapIndex(k, e);
            }
        }
    }

    d.mergedFields = mergedFields;
    if (mergeNode != nil) {
        Ꮡd.merge(Ꮡn, mergeNode, @out);
    }

    d.stringMapType = stringMapType;
    d.generalMapType = generalMapType;
    return true;
}

internal static bool isStringMap(ref Node n) {
    if (n.Kind != MappingNode) {
        return false;
    }
    nint l = len(n.Content);
    for (nint i = 0; i < l; i += 2) {
        @string shortTag = n.Content[i].ShortTag();
        if (shortTag != strTag && shortTag != mergeTag) {
            return false;
        }
    }
    return true;
}

internal static bool /*good*/ mappingStruct⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) {
    ref var d = ref Ꮡd.DerefOrNull();
    ref var n = ref Ꮡn.DerefOrNull();

    var (sinfo, err) = getStructInfo(@out.Type());
    if (err != nil) {
        throw panic(err);
    }

    reflect.Value inlineMap = new(nil);
    reflect.Type elemType = default;
    if (sinfo.InlineMap != -1) {
        inlineMap = @out.Field(sinfo.InlineMap);
        elemType = inlineMap.Type().Elem();
    }

    foreach (var (_, index) in range(sinfo.InlineUnmarshalers)) {
        var field = d.fieldByIndex(Ꮡn, @out, index);
        Ꮡd.prepare(Ꮡn, field);
    }

    var mergedFields = d.mergedFields;
    d.mergedFields = default;
    ж<Node> mergeNode = default;
    slice<bool> doneFields = default;
    if (d.uniqueKeys) {
        doneFields = new slice<bool>(len(sinfo.FieldsList));
    }
    var name = settableValueOf("");
    nint l = len(n.Content);
    for (nint i = 0; i < l; i += 2) {
        var ni = n.Content[i];
        if (isMerge(ref (ni).DerefOrNull())) {
            mergeNode = n.Content[i + 1];
            continue;
        }
        if (!Ꮡd.unmarshal(ni, name)) {
            continue;
        }
        @string sname = name.String();
        if (mergedFields != nil) {
            if (mergedFields[sname]) {
                continue;
            }
            mergedFields[sname] = true;
        }
        var (info, ok) = sinfo.FieldsMap[sname, ꟷ]; if (ok) {
            if (d.uniqueKeys) {
                if (doneFields[info.Id]) {
                    var evalᴛ1 = name.String();
                    var evalᴛ2 = @out.Type();
                    var evalᴛ3 = fmt.Sprintf("line %d: field %s already set in type %s"u8, ni.Line, evalᴛ1, evalᴛ2);
                    d.terrors = append(d.terrors, evalᴛ3);
                    continue;
                }
                doneFields[info.Id] = true;
            }
            reflect.Value field = new(nil);
            if (info.Inline == nil) {
                field = @out.Field(info.Num);
            } else {
                field = d.fieldByIndex(Ꮡn, @out, info.Inline);
            }
            Ꮡd.unmarshal(n.Content[i + 1], field);
        } else if (sinfo.InlineMap != -1) {
            if (inlineMap.IsNil()) {
                inlineMap.Set(reflect.MakeMap(inlineMap.Type()));
            }
            var value = reflect.New(elemType).Elem();
            Ꮡd.unmarshal(n.Content[i + 1], value);
            inlineMap.SetMapIndex(name, value);
        } else if (d.knownFields) {
            var evalᴛ4 = name.String();
            var evalᴛ5 = @out.Type();
            var evalᴛ6 = fmt.Sprintf("line %d: field %s not found in type %s"u8, ni.Line, evalᴛ4, evalᴛ5);
            d.terrors = append(d.terrors, evalᴛ6);
        }
    }

    d.mergedFields = mergedFields;
    if (mergeNode != nil) {
        Ꮡd.merge(Ꮡn, mergeNode, @out);
    }
    return true;
}

internal static void failWantMap() {
    failf("map merge requires map or sequence of maps as the value");
}

internal static void setPossiblyUnhashableKey⁔(/*this*/ ref decoder d, map<any, bool> m, any key, bool value) { GoFrame ᒐ = default; try {
    defer([GoFunc("(*decoder).setPossiblyUnhashableKey.func1")] () => {
        var err = recover(); if (err != nil) {
            failf("%v", err);
        }
    }, ref ᒐ);
    m[key] = value;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool getPossiblyUnhashableKey⁔(/*this*/ ref decoder d, map<any, bool> m, any key) { GoFrame ᒐ = default; try {
    defer([GoFunc("(*decoder).getPossiblyUnhashableKey.func1")] () => {
        var err = recover(); if (err != nil) {
            failf("%v", err);
        }
    }, ref ᒐ);
    return m[key];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void merge⁔(/*this*/ ж<decoder> Ꮡd, ж<Node> Ꮡparent, ж<Node> Ꮡmerge, reflect.Value @out) {
    ref var d = ref Ꮡd.DerefOrNull();
    ref var parent = ref Ꮡparent.DerefOrNull();
    ref var merge = ref Ꮡmerge.DerefOrNull();

    var mergedFields = d.mergedFields;
    if (mergedFields == nil) {
        d.mergedFields = new map<any, bool>();
        for (nint i = 0; i < len(parent.Content); i += 2) {
            var k = reflect.New(ifaceType).Elem();
            if (Ꮡd.unmarshal(parent.Content[i], k)) {
                var evalᴛ1 = k.Interface();
                d.setPossiblyUnhashableKey(d.mergedFields, evalᴛ1, true);
            }
        }
    }

    switch (merge.Kind) {
    case var ᴛ when ᴛ == MappingNode: {
        Ꮡd.unmarshal(Ꮡmerge, @out);
        break;
    }
    case var ᴛ when ᴛ == AliasNode: {
        if (merge.Alias != nil && merge.Alias.Kind != MappingNode) {
            failWantMap();
        }
        Ꮡd.unmarshal(Ꮡmerge, @out);
        break;
    }
    case var ᴛ when ᴛ == SequenceNode: {
        for (nint i = 0; i < len(merge.Content); i++) {
            var ni = merge.Content[i];
            if (ni.Kind == AliasNode) {
                if (ni.Alias != nil && ni.Alias.Kind != MappingNode) {
                    failWantMap();
                }
            } else if (ni.Kind != MappingNode) {
                failWantMap();
            }
            Ꮡd.unmarshal(ni, @out);
        }
        break;
    }
    default: {
        failWantMap();
        break;
    }}

    d.mergedFields = mergedFields;
}

internal static bool isMerge(ref Node n) {
    return n.Kind == ScalarNode && n.Value == "<<"u8 && (n.Tag == ""u8 || n.Tag == "!"u8 || shortTag(n.Tag) == mergeTag);
}

} // end yaml_package
