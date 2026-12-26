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

// Converted from Go source: "yaml.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using reflect = reflect_package;
using strings = strings_package;
using sync = sync_package;
using utf8 = global::go.unicode.utf8_package;
using global::go.unicode;
using ꓸꓸꓸany = variadic<any>;

partial class yaml_package {

partial interface Unmarshaler {
    error UnmarshalYAML(ж<Node> value);
}

partial interface obsoleteUnmarshaler {
    error UnmarshalYAML(Func<any, error> unmarshal);
}

partial interface Marshaler {
    (any, error) MarshalYAML();
}

public static error /*err*/ Unmarshal(slice<byte> @in, any @out) {
    return unmarshal(@in, @out, false);
}

partial struct Decoder {
    internal ж<parser> parser;
    internal bool knownFields;
}

public static ж<Decoder> NewDecoder(io.Reader r) {
    return Ꮡ(new Decoder(
        parser: newParserFromReader(r)
    ));
}

internal static void KnownFields⁔(/*this*/ ref Decoder dec, bool enable) {
    dec.knownFields = enable;
}

internal static error /*err*/ Decode⁔(/*this*/ ж<Decoder> Ꮡdec, any v) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var dec = ref Ꮡdec.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    var d = newDecoder();
    d.knownFields = dec.knownFields;
    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var node = dec.parser.parse();
    if (node == nil) {
        err = io.EOF; goto ᒐdone;
    }
    var @out = reflect.ValueOf(v);
    if (@out.Kind() == reflect.Ptr && !@out.IsNil()) {
        @out = @out.Elem();
    }
    d.unmarshal(node, @out);
    if (len(d.terrors) > 0) {
        err = new TypeErrorжerror(Ꮡ(new TypeError(d.terrors))); goto ᒐdone;
    }
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return Ꮡerr.ValueSlot; }

internal static error /*err*/ Decode⁔(/*this*/ ж<Node> Ꮡn, any v) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.ValueSlot;

    var d = newDecoder();
    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var @out = reflect.ValueOf(v);
    if (@out.Kind() == reflect.Ptr && !@out.IsNil()) {
        @out = @out.Elem();
    }
    d.unmarshal(Ꮡn, @out);
    if (len(d.terrors) > 0) {
        err = new TypeErrorжerror(Ꮡ(new TypeError(d.terrors))); goto ᒐdone;
    }
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return Ꮡerr.ValueSlot; }

internal static error /*err*/ unmarshal(slice<byte> @in, any @out, bool strict) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.ValueSlot;

    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var d = newDecoder();
    var p = newParser(@in);
    var pʗ1 = p;
    defer(pʗ1.destroy, ref ᒐ);
    var node = p.parse();
    if (node != nil) {
        var v = reflect.ValueOf(@out);
        if (v.Kind() == reflect.Ptr && !v.IsNil()) {
            v = v.Elem();
        }
        d.unmarshal(node, v);
    }
    if (len(d.terrors) > 0) {
        err = new TypeErrorжerror(Ꮡ(new TypeError(d.terrors))); goto ᒐdone;
    }
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return Ꮡerr.ValueSlot; }

public static (slice<byte> @out, error err) Marshal(any @in) { slice<byte> @out = default; heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.ValueSlot;

    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var e = newEncoder();
    var eʗ1 = e;
    defer(eʗ1.destroy, ref ᒐ);
    e.marshalDoc("", reflect.ValueOf(@in));
    e.finish();
    @out = e.@out;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (@out, Ꮡerr.ValueSlot); }

partial struct Encoder {
    internal ж<encoder> encoder;
}

public static ж<Encoder> NewEncoder(io.Writer w) {
    return Ꮡ(new Encoder(
        encoder: newEncoderWithWriter(w)
    ));
}

internal static error /*err*/ Encode⁔(/*this*/ ж<Encoder> Ꮡe, any v) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var e = ref Ꮡe.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var evalᴛ1 = reflect.ValueOf(v);
    e.encoder.marshalDoc("", evalᴛ1);
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡerr.ValueSlot; }

internal static error /*err*/ Encode⁔(/*this*/ ж<Node> Ꮡn, any v) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var n = ref Ꮡn.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    var e = newEncoder();
    var eʗ1 = e;
    defer(eʗ1.destroy, ref ᒐ);
    e.marshalDoc("", reflect.ValueOf(v));
    e.finish();
    var p = newParser(e.@out);
    p.textless = true;
    var pʗ1 = p;
    defer(pʗ1.destroy, ref ᒐ);
    var doc = p.parse();
    n = doc.Content[0].Value;
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡerr.ValueSlot; }

internal static void SetIndent⁔(/*this*/ ref Encoder e, nint spaces) {
    if (spaces < 0) {
        throw panic("yaml: cannot indent to a negative number of spaces");
    }
    e.encoder.indent = spaces;
}

internal static void CompactSeqIndent⁔(/*this*/ ref Encoder e) {
    e.encoder.emitter.compact_sequence_indent = true;
}

internal static void DefaultSeqIndent⁔(/*this*/ ref Encoder e) {
    e.encoder.emitter.compact_sequence_indent = false;
}

internal static error /*err*/ Close⁔(/*this*/ ж<Encoder> Ꮡe) { heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var e = ref Ꮡe.DerefOrNull();
    ref var err = ref Ꮡerr.ValueSlot;

    defer(ᴛ1 => handleErr(ref ᴛ1.DerefOrNull()), Ꮡerr, ref ᒐ, recovers: true);
    e.encoder.finish();
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡerr.ValueSlot; }

internal static void handleErr(ref error err) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    var v = recover(calledByDefer); if (v != nil) {
        var (e, ok) = v._<yamlError>(ᐧ); if (ok) {
            err = e.err;
        } else {
            throw panic(v);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct yamlError {
    internal error err;
}

internal static void fail(error err) {
    throw panic(new yamlError(err));
}

internal static void failf(@string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    throw panic(new yamlError(fmt.Errorf("yaml: "u8 + format, args.ꓸꓸꓸ)));
}

partial struct TypeError {
    public slice<@string> Errors;
}

internal static @string Error⁔(/*this*/ ref TypeError e) {
    return fmt.Sprintf("yaml: unmarshal errors:\n  %s"u8, strings.Join(e.Errors, "\n  "));
}

partial struct Kind /*num:uint32*/;

public static Kind DocumentNode => /* 1 << iota */ 1;
public static Kind SequenceNode => 2;
public static Kind MappingNode => 4;
public static Kind ScalarNode => 8;
public static Kind AliasNode => 16;

partial struct Style /*num:uint32*/;

public static Style TaggedStyle => /* 1 << iota */ 1;
public static Style DoubleQuotedStyle => 2;
public static Style SingleQuotedStyle => 4;
public static Style LiteralStyle => 8;
public static Style FoldedStyle => 16;
public static Style FlowStyle => 32;

partial struct Node {
    public Kind Kind;
    public Style Style;
    public @string Tag;
    public @string Value;
    public @string Anchor;
    public ж<Node> Alias;
    public slice<ж<Node>> Content;
    public @string HeadComment;
    public @string LineComment;
    public @string FootComment;
    public nint Line;
    public nint Column;
}

internal static bool IsZero⁔(/*this*/ ref Node n) {
    return n.Kind == 0 && n.Style == 0 && n.Tag == ""u8 && n.Value == ""u8 && n.Anchor == ""u8 && n.Alias == nil && n.Content == nil && n.HeadComment == ""u8 && n.LineComment == ""u8 && n.FootComment == ""u8 && n.Line == 0 && n.Column == 0;
}

internal static @string LongTag⁔(/*this*/ ref Node n) {
    return longTag(n.ShortTag());
}

internal static @string ShortTag⁔(/*this*/ ref Node n) {
    if (n.indicatedString()) {
        return strTag;
    }
    if (n.Tag == ""u8 || n.Tag == "!"u8) {
        switch (n.Kind) {
        case var ᴛ when ᴛ == MappingNode: {
            return mapTag;
        }
        case var ᴛ when ᴛ == SequenceNode: {
            return seqTag;
        }
        case var ᴛ when ᴛ == AliasNode: {
            if (n.Alias != nil) {
                return n.Alias.ShortTag();
            }
            break;
        }
        case var ᴛ when ᴛ == ScalarNode: {
            var (tag, _) = resolve("", n.Value);
            return tag;
        }
        case var ᴛ when ᴛ == (Kind)(0): {
            if (n.IsZero()) {
                return nullTag;
            }
            break;
        }}

        return "";
    }
    return shortTag(n.Tag);
}

internal static bool indicatedString⁔(/*this*/ ref Node n) {
    return n.Kind == ScalarNode && (shortTag(n.Tag) == strTag || (n.Tag == ""u8 || n.Tag == "!"u8) && (Style)(n.Style & ((Style)((Style)((Style)(SingleQuotedStyle | DoubleQuotedStyle) | LiteralStyle) | FoldedStyle))) != 0);
}

internal static void SetString⁔(/*this*/ ref Node n, @string s) {
    n.Kind = ScalarNode;
    if (utf8.ValidString(s)) {
        n.Value = s;
        n.Tag = strTag;
    } else {
        n.Value = encodeBase64(s);
        n.Tag = binaryTag;
    }
    if (strings.Contains(n.Value, "\n")) {
        n.Style = LiteralStyle;
    }
}

partial struct structInfo {
    public map<@string, fieldInfo> FieldsMap;
    public slice<fieldInfo> FieldsList;
    public nint InlineMap;
    public slice<slice<nint>> InlineUnmarshalers;
}

public partial struct fieldInfo {
    public @string Key;
    public nint Num;
    public bool OmitEmpty;
    public bool Flow;
    public nint Id;
    public slice<nint> Inline;
}

internal static map<reflect.Type, ж<structInfo>> structMap = new map<reflect.Type, ж<structInfo>>();
internal static readonly ж<sync.RWMutex> ᏑfieldMapMutex = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex fieldMapMutex => ref ((StaticBox<sync.RWMutex>)ᏑfieldMapMutex).ValueSlot;
internal static reflect.Type unmarshalerType;

internal static void initΔ2() {
    ref var v = ref heap<Unmarshaler>(out var Ꮡv);
    unmarshalerType = reflect.ValueOf(Ꮡv).Elem().Type();
}

internal static (ж<structInfo>, error) getStructInfo(reflect.Type st) {
    ᏑfieldMapMutex.RLock();
    var (sinfo, found) = structMap[st, ꟷ];
    ᏑfieldMapMutex.RUnlock();
    if (found) {
        return (sinfo, default);
    }

    nint n = st.NumField();
    var fieldsMap = new map<@string, fieldInfo>();
    var fieldsList = new slice<fieldInfo>(0, n);
    ref var inlineMap = ref heap<nint>(-1, out var ᏑinlineMap);
    var inlineUnmarshalers = slice<slice<nint>>(default);
    for (nint i = 0; i != n; i++) {
        var field = st.Field(i);
        if (field.PkgPath != ""u8 && !field.Anonymous) {
            continue;
        }

        var info = new fieldInfo(Num: i);

        @string tag = field.Tag.Get("yaml");
        if (tag == ""u8 && strings.Index((@string)field.Tag, ":") < 0) {
            tag = (@string)field.Tag;
        }
        if (tag == "-"u8) {
            continue;
        }

        var inline = false;
        var fields = strings.Split(tag, ",");
        if (len(fields) > 1) {
            foreach (var (_, flag) in range(fields[1..])) {
                switch (ᐧ) {
                case {} when flag == "omitempty"u8: {
                    info.OmitEmpty = true;
                    break;
                }
                case {} when flag == "flow"u8: {
                    info.Flow = true;
                    break;
                }
                case {} when flag == "inline"u8: {
                    inline = true;
                    break;
                }
                default: {
                    return (default, errors.New(fmt.Sprintf("unsupported flag %q in tag %q of type %s"u8, flag, tag, st)));
                }}

            }
            tag = fields[0];
        }

        if (inline) {
            switch (field.Type.Kind()) {
            case var ᴛ when ᴛ == reflect.Map: {
                if (inlineMap >= 0) {
                    return (default, errors.New("multiple ,inline maps in struct "u8 + st.String()));
                }
                if (!AreEqual(field.Type.Key(), reflect.TypeOf(""))) {
                    return (default, errors.New("option ,inline needs a map with string keys in struct "u8 + st.String()));
                }
                inlineMap = info.Num;
                break;
            }
            case var ᴛ when ᴛ == reflect.Struct || ᴛ == reflect.Ptr: {
                var ftype = field.Type;
                while (ftype.Kind() == reflect.Ptr) {
                    ftype = ftype.Elem();
                }
                if (ftype.Kind() != reflect.Struct) {
                    return (default, errors.New("option ,inline may only be used on a struct or map field"));
                }
                if (reflect.PtrTo(ftype).Implements(unmarshalerType)) {
                    inlineUnmarshalers = append(inlineUnmarshalers, slice<nint>([i]));
                } else {
                    var (sinfoΔ2, err) = getStructInfo(ftype);
                    if (err != nil) {
                        return (default, err);
                    }
                    foreach (var (_, index) in range(sinfoΔ2.InlineUnmarshalers)) {
                        inlineUnmarshalers = append(inlineUnmarshalers, appendꓸꓸꓸ(slice<nint>([i]), index));
                    }
                    foreach (var (_, vᴛ1) in range(sinfoΔ2.FieldsList)) {
                        var finfo = vᴛ1;

                        var (_, foundΔ2) = fieldsMap[finfo.Key, ꟷ]; if (foundΔ2) {
                            @string msg = "duplicated key '"u8 + finfo.Key + "' in struct "u8 + st.String();
                            return (default, errors.New(msg));
                        }
                        if (finfo.Inline == nil) {
                            finfo.Inline = [i, finfo.Num];
                        } else {
                            finfo.Inline = appendꓸꓸꓸ(slice<nint>([i]), finfo.Inline);
                        }
                        finfo.Id = len(fieldsList);
                        fieldsMap[finfo.Key] = finfo;
                        fieldsList = append(fieldsList, finfo);
                    }
                }
                break;
            }
            default: {
                return (default, errors.New("option ,inline may only be used on a struct or map field"));
            }}

            continue;
        }

        if (tag != ""u8) {
            info.Key = tag;
        } else {
            info.Key = strings.ToLower(field.Name);
        }

        (_, found) = fieldsMap[info.Key, ꟷ]; if (found) {
            @string msg = "duplicated key '"u8 + info.Key + "' in struct "u8 + st.String();
            return (default, errors.New(msg));
        }

        info.Id = len(fieldsList);
        fieldsList = append(fieldsList, info);
        fieldsMap[info.Key] = info;
    }

    sinfo = Ꮡ(new structInfo(
        FieldsMap: fieldsMap,
        FieldsList: fieldsList,
        InlineMap: inlineMap,
        InlineUnmarshalers: inlineUnmarshalers
    ));

    ᏑfieldMapMutex.Lock();
    structMap[st] = sinfo;
    ᏑfieldMapMutex.Unlock();
    return (sinfo, default);
}

partial interface IsZeroer {
    bool IsZero();
}

internal static bool isZero(reflect.Value v) {
    reflect.Kind kind = v.Kind();
    var (z, ok) = v.Interface()._<IsZeroer>(ᐧ); if (ok) {
        if ((kind == reflect.Ptr || kind == reflect.Interface) && v.IsNil()) {
            return true;
        }
        return z.IsZero();
    }
    switch (kind) {
    case var ᴛ when ᴛ == reflect.String: {
        return len(v.String()) == 0;
    }
    case var ᴛ when ᴛ == reflect.Interface || ᴛ == reflect.Ptr: {
        return v.IsNil();
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        return v.Len() == 0;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return v.Len() == 0;
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return v.Int() == 0;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return v.Float() == 0D;
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        return v.Uint() == 0;
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return !v.Bool();
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        var vt = v.Type();
        for (nint i = v.NumField() - 1; i >= 0; i--) {
            if (vt.Field(i).PkgPath != ""u8) {
                continue;
            }
            if (!isZero(v.Field(i))) {
                return false;
            }
        }
        return true;
    }}

    return false;
}

} // end yaml_package
