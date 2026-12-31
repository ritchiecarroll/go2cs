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

// Converted from Go source: "encode.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.go.yaml.@in.yaml.v3;

using encoding = encoding_package;
using fmt = fmt_package;
using io = io_package;
using reflect = reflect_package;
using regexp = regexp_package;
using sort = sort_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;
using utf8 = global::go.unicode.utf8_package;
using global::go.unicode;

partial class yaml_package {

partial struct encoder {
    internal yaml_emitter_t emitter;
    internal yaml_event_t @event;
    internal slice<byte> @out;
    internal bool flow;
    internal nint indent;
    internal bool doneInit;
}

internal static ж<encoder> newEncoder() {
    var e = Ꮡ(new encoder());
    yaml_emitter_initialize(ref (e.Ꮡemitter).DerefOrNull());
    yaml_emitter_set_output_string(ref (e.Ꮡemitter).DerefOrNull(), e.Ꮡout);
    yaml_emitter_set_unicode(ref (e.Ꮡemitter).DerefOrNull(), true);
    return e;
}

internal static ж<encoder> newEncoderWithWriter(io.Writer w) {
    var e = Ꮡ(new encoder());
    yaml_emitter_initialize(ref (e.Ꮡemitter).DerefOrNull());
    yaml_emitter_set_output_writer(ref (e.Ꮡemitter).DerefOrNull(), w);
    yaml_emitter_set_unicode(ref (e.Ꮡemitter).DerefOrNull(), true);
    return e;
}

internal static void init⁔(/*this*/ ж<encoder> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    if (e.doneInit) {
        return;
    }
    if (e.indent == 0) {
        e.indent = 4;
    }
    e.emitter.best_indent = e.indent;
    yaml_stream_start_event_initialize(ref builtin.nonnil(ref e).@event, yaml_UTF8_ENCODING);
    Ꮡe.emit();
    e.doneInit = true;
}

internal static void finish⁔(/*this*/ ж<encoder> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.emitter.open_ended = false;
    yaml_stream_end_event_initialize(ref builtin.nonnil(ref e).@event);
    Ꮡe.emit();
}

internal static void destroy⁔(/*this*/ ж<encoder> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    yaml_emitter_delete(ref builtin.nonnil(ref e).emitter);
}

internal static void emit⁔(/*this*/ ж<encoder> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.must(yaml_emitter_emit(Ꮡe.Ꮡemitter, ref builtin.nonnil(ref e).@event));
}

internal static void must⁔(/*this*/ ref encoder e, bool ok) {
    if (!ok) {
        @string msg = e.emitter.problem;
        if (msg == ""u8) {
            msg = "unknown problem generating YAML content";
        }
        failf("%s", msg);
    }
}

internal static void marshalDoc⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    ref var e = ref Ꮡe.DerefOrNull();

    Ꮡe.init();
    ж<Node> node = default;
    if (@in.IsValid()) {
        (node, _) = @in.Interface()._<ж<Node>>(ᐧ);
    }
    if (node != nil && node.Kind == DocumentNode) {
        Ꮡe.nodev(@in);
    } else {
        yaml_document_start_event_initialize(ref builtin.nonnil(ref e).@event, nil, default, true);
        Ꮡe.emit();
        Ꮡe.marshal(tag, @in);
        yaml_document_end_event_initialize(ref builtin.nonnil(ref e).@event, true);
        Ꮡe.emit();
    }
}

internal static void marshal⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    tag = shortTag(tag);
    if (!@in.IsValid() || @in.Kind() == reflect.Ptr && @in.IsNil()) {
        Ꮡe.nilv();
        return;
    }
    var iface = @in.Interface();
    switch (iface.type()) {
    case ж<Node> value: {
        Ꮡe.nodev(@in);
        return;
    }
    case Node value: {
        if (!@in.CanAddr()) {
            reflect.Value n = reflect.New(@in.Type()).Elem();
            n.Set(@in);
            @in = n;
        }
        Ꮡe.nodev(@in.Addr());
        return;
    }
    case time.Time value: {
        Ꮡe.timev(tag, @in);
        return;
    }
    case ж<time.Time> value: {
        Ꮡe.timev(tag, @in.Elem());
        return;
    }
    case time.Duration value: {
        Ꮡe.stringv(tag, reflect.ValueOf(value.String()));
        return;
    }
    case {} Δvalue when Δvalue._<Marshaler>(out var value): {
        var (v, err) = value.MarshalYAML();
        if (err != nil) {
            fail(err);
        }
        if (v == nil) {
            Ꮡe.nilv();
            return;
        }
        Ꮡe.marshal(tag, reflect.ValueOf(v));
        return;
    }
    case {} Δvalue when Δvalue._<encoding.TextMarshaler>(out var value): {
        var (text, err) = value.MarshalText();
        if (err != nil) {
            fail(err);
        }
        @in = reflect.ValueOf((@string)text);
        break;
    }
    case null: {
        Ꮡe.nilv();
        return;
    }}
    switch (@in.Kind()) {
    case var ᴛ when ᴛ == reflect.Interface: {
        Ꮡe.marshal(tag, @in.Elem());
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        Ꮡe.mapv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        Ꮡe.marshal(tag, @in.Elem());
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        Ꮡe.structv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Array: {
        Ꮡe.slicev(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.String: {
        Ꮡe.stringv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        Ꮡe.intv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        Ꮡe.uintv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        Ꮡe.floatv(tag, @in);
        break;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        Ꮡe.boolv(tag, @in);
        break;
    }
    default: {
        throw panic("cannot marshal type: " + @in.Type().String());
        break;
    }}

}

internal static partial void mapv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    var inʗ1 = @in;
    Ꮡe.mappingv(tag, [GoFunc("(*encoder).mapv.func1")] () => {
        var keys = (keyList)inʗ1.MapKeys();
        sort.Sort(keys);
        foreach (var (_, k) in range<reflect.Value>(keys)) {
            Ꮡe.marshal("", k);
            Ꮡe.marshal("", inʗ1.MapIndex(k));
        }
    });
}

internal static reflect.Value /*field*/ fieldByIndex⁔(/*this*/ ref encoder e, reflect.Value v, slice<nint> index) {
    foreach (var (_, num) in range(index)) {
        for (;;) {
            if (v.Kind() == reflect.Ptr) {
                if (v.IsNil()) {
                    return new reflect.Value();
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

internal static void structv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    var (sinfo, err) = getStructInfo(@in.Type());
    if (err != nil) {
        throw panic(err);
    }
    var inʗ1 = @in;
    var sinfoʗ1 = sinfo;
    Ꮡe.mappingv(tag, [GoFunc("(*encoder).structv.func1")] () => {
        foreach (var (_, info) in range(sinfoʗ1.FieldsList)) {
            reflect.Value value = new(nil);
            if (info.Inline == nil) {
                value = inʗ1.Field(info.Num);
            } else {
                value = Ꮡe.fieldByIndex(inʗ1, info.Inline);
                if (!value.IsValid()) {
                    continue;
                }
            }
            if (info.OmitEmpty && isZero(value)) {
                continue;
            }
            Ꮡe.marshal("", reflect.ValueOf(info.Key));
            Ꮡe.Value.flow = info.Flow;
            Ꮡe.marshal("", value);
        }
        if (sinfoʗ1.InlineMap >= 0) {
            var m = inʗ1.Field(sinfoʗ1.InlineMap);
            if (m.Len() > 0) {
                Ꮡe.Value.flow = false;
                var keys = (keyList)m.MapKeys();
                sort.Sort(keys);
                foreach (var (_, k) in range<reflect.Value>(keys)) {
                    var evalᴛ1 = k.String();
                    var (_, found) = sinfoʗ1.FieldsMap[evalᴛ1, ꟷ]; if (found) {
                        throw panic(fmt.Sprintf("cannot have key %q in inlined map: conflicts with struct field"u8, k.String()));
                    }
                    Ꮡe.marshal("", k);
                    Ꮡe.Value.flow = false;
                    Ꮡe.marshal("", m.MapIndex(k));
                }
            }
        }
    });
}

internal static partial void mappingv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, Action f) {
    ref var e = ref Ꮡe.DerefOrNull();

    var @implicit = tag == ""u8;
    var style = yaml_BLOCK_MAPPING_STYLE;
    if (e.flow) {
        e.flow = false;
        style = yaml_FLOW_MAPPING_STYLE;
    }
    yaml_mapping_start_event_initialize(ref builtin.nonnil(ref e).@event, default, slice<byte>(tag), @implicit, style);
    Ꮡe.emit();
    f();
    yaml_mapping_end_event_initialize(ref builtin.nonnil(ref e).@event);
    Ꮡe.emit();
}

internal static void slicev⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    ref var e = ref Ꮡe.DerefOrNull();

    var @implicit = tag == ""u8;
    var style = yaml_BLOCK_SEQUENCE_STYLE;
    if (e.flow) {
        e.flow = false;
        style = yaml_FLOW_SEQUENCE_STYLE;
    }
    e.must(yaml_sequence_start_event_initialize(ref builtin.nonnil(ref e).@event, default, slice<byte>(tag), @implicit, style));
    Ꮡe.emit();
    nint n = @in.Len();
    for (nint i = 0; i < n; i++) {
        Ꮡe.marshal("", @in.Index(i));
    }
    e.must(yaml_sequence_end_event_initialize(ref builtin.nonnil(ref e).@event));
    Ꮡe.emit();
}

internal static bool /*result*/ isBase60Float(@string s) {
    if (s == ""u8) {
        return false;
    }
    var c = s[0];
    if (!(c == '+' || c == '-' || c >= '0' && c <= '9') || strings.IndexByte(s, (byte)':') < 0) {
        return false;
    }
    return base60float.MatchString(s);
}

internal static ж<regexp.Regexp> base60float = regexp.MustCompile(@"^[-+]?[0-9][0-9_]*(?::[0-5]?[0-9])+(?:\.[0-9_]*)?$");

internal static bool /*result*/ isOldBool(@string s) {
    switch (ᐧ) {
    case {} when s == "y"u8 || s == "Y"u8 || s == "yes"u8 || s == "Yes"u8 || s == "YES"u8 || s == "on"u8 || s == "On"u8 || s == "ON"u8 || s == "n"u8 || s == "N"u8 || s == "no"u8 || s == "No"u8 || s == "NO"u8 || s == "off"u8 || s == "Off"u8 || s == "OFF"u8: {
        return true;
    }
    default: {
        return false;
    }}

}

internal static void stringv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    ref var e = ref Ꮡe.DerefOrNull();

    yaml_scalar_style_t style = default;
    @string s = @in.String();
    var canUsePlain = true;
    switch (ᐧ) {
    case {} when !utf8.ValidString(s): {
        if (tag == binaryTag) {
            failf("explicitly tagged !!binary data must be base64-encoded");
        }
        if (tag != ""u8) {
            failf("cannot marshal invalid UTF-8 data as %s", shortTag(tag));
        }
        tag = binaryTag;
        s = encodeBase64(s);
        break;
    }
    case {} when tag == ""u8: {
        var (rtag, _) = resolve("", s);
        canUsePlain = rtag == strTag && !(isBase60Float(s) || isOldBool(s));
        break;
    }}

    switch (ᐧ) {
    case {} when strings.Contains(s, "\n"): {
        if (e.flow) {
            style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
        } else {
            style = yaml_LITERAL_SCALAR_STYLE;
        }
        break;
    }
    case {} when canUsePlain: {
        style = yaml_PLAIN_SCALAR_STYLE;
        break;
    }
    default: {
        style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
        break;
    }}

    Ꮡe.emitScalar(s, "", tag, style, default, default, default, default);
}

internal static void boolv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    @string s = default;
    if (@in.Bool()) {
        s = "true";
    } else {
        s = "false";
    }
    Ꮡe.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void intv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    @string s = strconv.FormatInt(@in.Int(), 10);
    Ꮡe.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void uintv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    @string s = strconv.FormatUint(@in.Uint(), 10);
    Ꮡe.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void timev⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    var t = @in.Interface()._<time.Time>();
    @string s = t.Format(time.RFC3339Nano);
    Ꮡe.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void floatv⁔(/*this*/ ж<encoder> Ꮡe, @string tag, reflect.Value @in) {
    nint precision = 64;
    if (@in.Kind() == reflect.Float32) {
        precision = 32;
    }

    @string s = strconv.FormatFloat(@in.Float(), (byte)'g', -1, precision);
    switch (ᐧ) {
    case {} when s == "+Inf"u8: {
        s = ".inf";
        break;
    }
    case {} when s == "-Inf"u8: {
        s = "-.inf";
        break;
    }
    case {} when s == "NaN"u8: {
        s = ".nan";
        break;
    }}

    Ꮡe.emitScalar(s, "", tag, yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void nilv⁔(/*this*/ ж<encoder> Ꮡe) {
    Ꮡe.emitScalar("null", "", "", yaml_PLAIN_SCALAR_STYLE, default, default, default, default);
}

internal static void emitScalar⁔(/*this*/ ж<encoder> Ꮡe, @string value, @string anchor, @string tag, yaml_scalar_style_t style, slice<byte> head, slice<byte> line, slice<byte> foot, slice<byte> tail) {
    ref var e = ref Ꮡe.DerefOrNull();

    var @implicit = tag == ""u8;
    if (!@implicit) {
        tag = longTag(tag);
    }
    e.must(yaml_scalar_event_initialize(ref builtin.nonnil(ref e).@event, slice<byte>(anchor), slice<byte>(tag), slice<byte>(value), @implicit, @implicit, style));
    e.@event.head_comment = head;
    e.@event.line_comment = line;
    e.@event.foot_comment = foot;
    e.@event.tail_comment = tail;
    Ꮡe.emit();
}

internal static void nodev⁔(/*this*/ ж<encoder> Ꮡe, reflect.Value @in) {
    Ꮡe.node(@in.Interface()._<ж<Node>>(), "");
}

internal static void node⁔(/*this*/ ж<encoder> Ꮡe, ж<Node> Ꮡnode, @string tail) {
    ref var e = ref Ꮡe.DerefOrNull();
    ref var node = ref Ꮡnode.DerefOrNull();

    if (node.Kind == 0 && node.IsZero()) {
        Ꮡe.nilv();
        return;
    }

    @string tag = node.Tag;
    @string stag = shortTag(tag);
    bool forceQuoting = default;
    if (tag != ""u8 && (Style)(node.Style & TaggedStyle) == 0) {
        if (node.Kind == ScalarNode) {
            if (stag == strTag && (Style)(node.Style & ((Style)((Style)((Style)(SingleQuotedStyle | DoubleQuotedStyle) | LiteralStyle) | FoldedStyle))) != 0) {
                tag = "";
            } else {
                var (rtag, _) = resolve("", node.Value);
                if (rtag == stag) {
                    tag = "";
                } else if (stag == strTag) {
                    tag = "";
                    forceQuoting = true;
                }
            }
        } else {
            @string rtag = default;
            switch (node.Kind) {
            case var ᴛ when ᴛ == MappingNode: {
                rtag = mapTag;
                break;
            }
            case var ᴛ when ᴛ == SequenceNode: {
                rtag = seqTag;
                break;
            }}

            if (rtag == stag) {
                tag = "";
            }
        }
    }

    switch (node.Kind) {
    case var ᴛ when ᴛ == DocumentNode: {
        yaml_document_start_event_initialize(ref builtin.nonnil(ref e).@event, nil, default, true);
        e.@event.head_comment = slice<byte>(node.HeadComment);
        Ꮡe.emit();
        foreach (var (_, nodeΔ3) in range(node.Content)) {
            Ꮡe.node(nodeΔ3, "");
        }
        yaml_document_end_event_initialize(ref builtin.nonnil(ref e).@event, true);
        e.@event.foot_comment = slice<byte>(node.FootComment);
        Ꮡe.emit();
        break;
    }
    case var ᴛ when ᴛ == SequenceNode: {
        var style = yaml_BLOCK_SEQUENCE_STYLE;
        if ((Style)(node.Style & FlowStyle) != 0) {
            style = yaml_FLOW_SEQUENCE_STYLE;
        }
        var evalᴛ1 = slice<byte>(node.Anchor);
        var evalᴛ2 = longTag(tag);
        e.must(yaml_sequence_start_event_initialize(ref builtin.nonnil(ref e).@event, evalᴛ1, slice<byte>(evalᴛ2), tag == ""u8, style));
        e.@event.head_comment = slice<byte>(node.HeadComment);
        Ꮡe.emit();
        foreach (var (_, nodeΔ4) in range(node.Content)) {
            Ꮡe.node(nodeΔ4, "");
        }
        e.must(yaml_sequence_end_event_initialize(ref builtin.nonnil(ref e).@event));
        e.@event.line_comment = slice<byte>(node.LineComment);
        e.@event.foot_comment = slice<byte>(node.FootComment);
        Ꮡe.emit();
        break;
    }
    case var ᴛ when ᴛ == MappingNode: {
        var style = yaml_BLOCK_MAPPING_STYLE;
        if ((Style)(node.Style & FlowStyle) != 0) {
            style = yaml_FLOW_MAPPING_STYLE;
        }
        var evalᴛ3 = slice<byte>(node.Anchor);
        var evalᴛ4 = longTag(tag);
        yaml_mapping_start_event_initialize(ref builtin.nonnil(ref e).@event, evalᴛ3, slice<byte>(evalᴛ4), tag == ""u8, style);
        e.@event.tail_comment = slice<byte>(tail);
        e.@event.head_comment = slice<byte>(node.HeadComment);
        Ꮡe.emit();

        @string tailΔ2 = default;
        for (nint i = 0; i + 1 < len(node.Content); i += 2) {
            var k = node.Content[i];
            @string foot = k.FootComment;
            if (foot != ""u8) {
                ref var kopy = ref heap<Node>(k.Value, out var Ꮡkopy);
                kopy.FootComment = "";
                k = Ꮡkopy;
            }
            Ꮡe.node(k, tailΔ2);
            tailΔ2 = foot;

            var v = node.Content[i + 1];
            Ꮡe.node(v, "");
        }

        yaml_mapping_end_event_initialize(ref builtin.nonnil(ref e).@event);
        e.@event.tail_comment = slice<byte>(tailΔ2);
        e.@event.line_comment = slice<byte>(node.LineComment);
        e.@event.foot_comment = slice<byte>(node.FootComment);
        Ꮡe.emit();
        break;
    }
    case var ᴛ when ᴛ == AliasNode: {
        yaml_alias_event_initialize(ref builtin.nonnil(ref e).@event, slice<byte>(node.Value));
        e.@event.head_comment = slice<byte>(node.HeadComment);
        e.@event.line_comment = slice<byte>(node.LineComment);
        e.@event.foot_comment = slice<byte>(node.FootComment);
        Ꮡe.emit();
        break;
    }
    case var ᴛ when ᴛ == ScalarNode: {
        @string value = node.Value;
        if (!utf8.ValidString(value)) {
            if (stag == binaryTag) {
                failf("explicitly tagged !!binary data must be base64-encoded");
            }
            if (stag != ""u8) {
                failf("cannot marshal invalid UTF-8 data as %s", stag);
            }
            tag = binaryTag;
            value = encodeBase64(value);
        }

        var style = yaml_PLAIN_SCALAR_STYLE;
        switch (ᐧ) {
        case {} when (Style)(node.Style & DoubleQuotedStyle) != 0: {
            style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
            break;
        }
        case {} when (Style)(node.Style & SingleQuotedStyle) != 0: {
            style = yaml_SINGLE_QUOTED_SCALAR_STYLE;
            break;
        }
        case {} when (Style)(node.Style & LiteralStyle) != 0: {
            style = yaml_LITERAL_SCALAR_STYLE;
            break;
        }
        case {} when (Style)(node.Style & FoldedStyle) != 0: {
            style = yaml_FOLDED_SCALAR_STYLE;
            break;
        }
        case {} when strings.Contains(value, "\n"): {
            style = yaml_LITERAL_SCALAR_STYLE;
            break;
        }
        case {} when forceQuoting: {
            style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
            break;
        }}

        Ꮡe.emitScalar(value, node.Anchor, tag, style, slice<byte>(node.HeadComment), slice<byte>(node.LineComment), slice<byte>(node.FootComment), slice<byte>(tail));
        break;
    }
    default: {
        failf("cannot encode node with unknown kind %d", node.Kind);
        break;
    }}

}

} // end yaml_package
