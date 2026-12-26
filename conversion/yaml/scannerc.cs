//
// Copyright (c) 2011-2019 Canonical Ltd
// Copyright (c) 2006-2010 Kirill Simonov
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of
// this software and associated documentation files (the "Software"), to deal in
// the Software without restriction, including without limitation the rights to
// use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
// of the Software, and to permit persons to whom the Software is furnished to do
// so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Converted from Go source: "scannerc.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

using bytes = bytes_package;
using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class yaml_package {

internal static bool cache(ж<yaml_parser_t> Ꮡparser, nint length) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    return parser.unread >= length || yaml_parser_update_buffer(Ꮡparser, length);
}

internal static void skip(ref yaml_parser_t parser) {
    if (!is_blank(parser.buffer, parser.buffer_pos)) {
        parser.newlines = 0;
    }
    parser.mark.index++;
    parser.mark.column++;
    parser.unread--;
    var evalᴛ1 = width(parser.buffer[parser.buffer_pos]);
    parser.buffer_pos += evalᴛ1;
}

internal static void skip_line(ref yaml_parser_t parser) {
    if (is_crlf(parser.buffer, parser.buffer_pos)) {
        parser.mark.index += 2;
        parser.mark.column = 0;
        parser.mark.line++;
        parser.unread -= 2;
        parser.buffer_pos += 2;
        parser.newlines++;
    } else if (is_break(parser.buffer, parser.buffer_pos)) {
        parser.mark.index++;
        parser.mark.column = 0;
        parser.mark.line++;
        parser.unread--;
        var evalᴛ1 = width(parser.buffer[parser.buffer_pos]);
        parser.buffer_pos += evalᴛ1;
        parser.newlines++;
    }
}

internal static slice<byte> read(ref yaml_parser_t parser, slice<byte> s) {
    if (!is_blank(parser.buffer, parser.buffer_pos)) {
        parser.newlines = 0;
    }
    nint w = width(parser.buffer[parser.buffer_pos]);
    if (w == 0) {
        throw panic("invalid character sequence");
    }
    if (len(s) == 0) {
        s = new slice<byte>(0, 32);
    }
    if (w == 1 && len(s) + w <= cap(s)) {
        s = s.slice(0, len(s) + 1);
        s[len(s) - 1] = parser.buffer[parser.buffer_pos];
        parser.buffer_pos++;
    } else {
        s = appendꓸꓸꓸ(s, parser.buffer.slice(parser.buffer_pos, parser.buffer_pos + w));
        parser.buffer_pos += w;
    }
    parser.mark.index++;
    parser.mark.column++;
    parser.unread--;
    return s;
}

internal static slice<byte> read_line(ref yaml_parser_t parser, slice<byte> s) {
    var buf = parser.buffer;
    nint pos = parser.buffer_pos;
    switch (ᐧ) {
    case {} when buf[pos] == (byte)'\r' && buf[pos + 1] == (byte)'\n': {
        s = append(s, (byte)'\n');
        parser.buffer_pos += 2;
        parser.mark.index++;
        parser.unread--;
        break;
    }
    case {} when buf[pos] == (byte)'\r' || buf[pos] == (byte)'\n': {
        s = append(s, (byte)'\n');
        parser.buffer_pos += 1;
        break;
    }
    case {} when buf[pos] == (byte)'\xC2' && buf[pos + 1] == (byte)'\x85': {
        s = append(s, (byte)'\n');
        parser.buffer_pos += 2;
        break;
    }
    case {} when buf[pos] == (byte)'\xE2' && buf[pos + 1] == (byte)'\x80' && (buf[pos + 2] == (byte)'\xA8' || buf[pos + 2] == (byte)'\xA9'): {
        s = appendꓸꓸꓸ(s, buf.slice(parser.buffer_pos, pos + 3));
        parser.buffer_pos += 3;
        break;
    }
    default: {
        return s;
    }}

    parser.mark.index++;
    parser.mark.column = 0;
    parser.mark.line++;
    parser.unread--;
    parser.newlines++;
    return s;
}

internal static bool yaml_parser_scan(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    token = new yaml_token_t();

    if (parser.stream_end_produced || parser.error != yaml_NO_ERROR) {
        return true;
    }

    if (!parser.token_available) {
        if (!yaml_parser_fetch_more_tokens(Ꮡparser)) {
            return false;
        }
    }

    token = parser.tokens[parser.tokens_head];
    parser.tokens_head++;
    parser.tokens_parsed++;
    parser.token_available = false;

    if (token.typ == yaml_STREAM_END_TOKEN) {
        parser.stream_end_produced = true;
    }
    return true;
}

internal static bool yaml_parser_set_scanner_error(ref yaml_parser_t parser, @string context, yaml_mark_t context_mark, @string problem) {
    parser.error = yaml_SCANNER_ERROR;
    parser.context = context;
    parser.context_mark = context_mark;
    parser.problem = problem;
    parser.problem_mark = parser.mark;
    return false;
}

internal static bool yaml_parser_set_scanner_tag_error(ref yaml_parser_t parser, bool directive, yaml_mark_t context_mark, @string problem) {
    @string context = "while parsing a tag";
    if (directive) {
        context = "while parsing a %TAG directive";
    }
    return yaml_parser_set_scanner_error(ref parser, context, context_mark, problem);
}

internal static Action trace(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    var pargs = appendꓸꓸꓸ(slice<any>([(@string)"+++"]), args);
    fmt.Println(pargs.ꓸꓸꓸ);
    pargs = appendꓸꓸꓸ(slice<any>([(@string)"---"]), args);
    var pargsʗ1 = pargs;
    return [GoFunc("trace.func1")] () => {
        fmt.Println(pargsʗ1.ꓸꓸꓸ);
    };
}

internal static bool yaml_parser_fetch_more_tokens(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    for (;;) {
        if (parser.tokens_head < len(parser.tokens) - 2) {
            var (head_tok_idx, ok) = parser.simple_keys_by_tok[parser.tokens_parsed, ꟷ];
            if (!ok) {
                break;
            } else if (yaml_simple_key_is_valid(ref (Ꮡparser).DerefOrNull(), ref builtin.nonnil(ref parser).simple_keys[head_tok_idx]) is var (valid, okΔ1) && !okΔ1) {
                return false;
            } else if (!valid) {
                break;
            }
        }
        if (!yaml_parser_fetch_next_token(Ꮡparser)) {
            return false;
        }
    }

    parser.token_available = true;
    return true;
}

internal static bool /*ok*/ yaml_parser_fetch_next_token(ж<yaml_parser_t> Ꮡparser) { bool ok = default; GoFrame ᒐ = default; try {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        ok = false; goto ᒐdone;
    }

    if (!parser.stream_start_produced) {
        ok = yaml_parser_fetch_stream_start(ref (Ꮡparser).DerefOrNull()); goto ᒐdone;
    }

    var scan_mark = parser.mark;

    if (!yaml_parser_scan_to_next_token(Ꮡparser)) {
        ok = false; goto ᒐdone;
    }

    if (!yaml_parser_unroll_indent(Ꮡparser, parser.mark.column, scan_mark)) {
        ok = false; goto ᒐdone;
    }

    if (parser.unread < 4 && !yaml_parser_update_buffer(Ꮡparser, 4)) {
        ok = false; goto ᒐdone;
    }

    if (is_z(parser.buffer, parser.buffer_pos)) {
        ok = yaml_parser_fetch_stream_end(Ꮡparser); goto ᒐdone;
    }

    if (parser.mark.column == 0 && parser.buffer[parser.buffer_pos] == '%') {
        ok = yaml_parser_fetch_directive(Ꮡparser); goto ᒐdone;
    }

    var buf = parser.buffer;
    nint pos = parser.buffer_pos;

    if (parser.mark.column == 0 && buf[pos] == '-' && buf[pos + 1] == '-' && buf[pos + 2] == '-' && is_blankz(buf, pos + 3)) {
        ok = yaml_parser_fetch_document_indicator(Ꮡparser, yaml_DOCUMENT_START_TOKEN); goto ᒐdone;
    }

    if (parser.mark.column == 0 && buf[pos] == '.' && buf[pos + 1] == '.' && buf[pos + 2] == '.' && is_blankz(buf, pos + 3)) {
        ok = yaml_parser_fetch_document_indicator(Ꮡparser, yaml_DOCUMENT_END_TOKEN); goto ᒐdone;
    }

    ref var comment_mark = ref heap<yaml_mark_t>(parser.mark, out var Ꮡcomment_mark);
    if (len(parser.tokens) > 0 && (parser.flow_level == 0 && buf[pos] == ':' || parser.flow_level > 0 && buf[pos] == ',')) {
        comment_mark = parser.tokens[len(parser.tokens) - 1].start_mark;
    }
    var comment_markʗ1 = comment_mark;
    defer([GoFunc("yaml_parser_fetch_next_token.func1")] () => {
        if (!ok) {
            return;
        }
        if (len(Ꮡparser.Value.tokens) > 0 && Ꮡparser.Value.tokens[len(Ꮡparser.Value.tokens) - 1].typ == yaml_BLOCK_ENTRY_TOKEN) {
            return;
        }
        if (!yaml_parser_scan_line_comment(Ꮡparser, comment_markʗ1)) {
            ok = false;
            return;
        }
    }, ref ᒐ);

    if (buf[pos] == '[') {
        ok = yaml_parser_fetch_flow_collection_start(ref (Ꮡparser).DerefOrNull(), yaml_FLOW_SEQUENCE_START_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '{') {
        ok = yaml_parser_fetch_flow_collection_start(ref (Ꮡparser).DerefOrNull(), yaml_FLOW_MAPPING_START_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == ']') {
        ok = yaml_parser_fetch_flow_collection_end(ref (Ꮡparser).DerefOrNull(),
            yaml_FLOW_SEQUENCE_END_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '}') {
        ok = yaml_parser_fetch_flow_collection_end(ref (Ꮡparser).DerefOrNull(),
            yaml_FLOW_MAPPING_END_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == ',') {
        ok = yaml_parser_fetch_flow_entry(ref (Ꮡparser).DerefOrNull()); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '-' && is_blankz(parser.buffer, parser.buffer_pos + 1)) {
        ok = yaml_parser_fetch_block_entry(ref (Ꮡparser).DerefOrNull()); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '?' && (parser.flow_level > 0 || is_blankz(parser.buffer, parser.buffer_pos + 1))) {
        ok = yaml_parser_fetch_key(ref (Ꮡparser).DerefOrNull()); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == ':' && (parser.flow_level > 0 || is_blankz(parser.buffer, parser.buffer_pos + 1))) {
        ok = yaml_parser_fetch_value(Ꮡparser); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '*') {
        ok = yaml_parser_fetch_anchor(Ꮡparser, yaml_ALIAS_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '&') {
        ok = yaml_parser_fetch_anchor(Ꮡparser, yaml_ANCHOR_TOKEN); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '!') {
        ok = yaml_parser_fetch_tag(Ꮡparser); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '|' && parser.flow_level == 0) {
        ok = yaml_parser_fetch_block_scalar(Ꮡparser, true); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '>' && parser.flow_level == 0) {
        ok = yaml_parser_fetch_block_scalar(Ꮡparser, false); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '\'') {
        ok = yaml_parser_fetch_flow_scalar(Ꮡparser, true); goto ᒐdone;
    }

    if (parser.buffer[parser.buffer_pos] == '"') {
        ok = yaml_parser_fetch_flow_scalar(Ꮡparser, false); goto ᒐdone;
    }

    if (!(is_blankz(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '-' || parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':' || parser.buffer[parser.buffer_pos] == ',' || parser.buffer[parser.buffer_pos] == '[' || parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '{' || parser.buffer[parser.buffer_pos] == '}' || parser.buffer[parser.buffer_pos] == '#' || parser.buffer[parser.buffer_pos] == '&' || parser.buffer[parser.buffer_pos] == '*' || parser.buffer[parser.buffer_pos] == '!' || parser.buffer[parser.buffer_pos] == '|' || parser.buffer[parser.buffer_pos] == '>' || parser.buffer[parser.buffer_pos] == '\'' || parser.buffer[parser.buffer_pos] == '"' || parser.buffer[parser.buffer_pos] == '%' || parser.buffer[parser.buffer_pos] == '@' || parser.buffer[parser.buffer_pos] == '`') || (parser.buffer[parser.buffer_pos] == '-' && !is_blank(parser.buffer, parser.buffer_pos + 1)) || (parser.flow_level == 0 && (parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':') && !is_blankz(parser.buffer, parser.buffer_pos + 1))) {
        ok = yaml_parser_fetch_plain_scalar(Ꮡparser); goto ᒐdone;
    }

    ok = yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(),
        "while scanning for the next token", parser.mark,
        "found character that cannot start any token");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return ok; }

internal static (bool valid, bool ok) yaml_simple_key_is_valid(ref yaml_parser_t parser, ref yaml_simple_key_t simple_key) {
    if (!simple_key.possible) {
        return (false, true);
    }

    if (simple_key.mark.line < parser.mark.line || simple_key.mark.index + 1024 < parser.mark.index) {
        if (simple_key.@required) {
            return (false, yaml_parser_set_scanner_error(ref parser,
                "while scanning a simple key", simple_key.mark,
                "could not find expected ':'"));
        }
        simple_key.possible = false;
        return (false, true);
    }
    return (true, true);
}

internal static bool yaml_parser_save_simple_key(ref yaml_parser_t parser) {
    var @required = parser.flow_level == 0 && parser.indent == parser.mark.column;

    if (parser.simple_key_allowed) {
        var simple_key = new yaml_simple_key_t(
            possible: true,
            @required: @required,
            token_number: parser.tokens_parsed + (len(parser.tokens) - parser.tokens_head),
            mark: parser.mark
        );

        if (!yaml_parser_remove_simple_key(ref parser)) {
            return false;
        }
        parser.simple_keys[len(parser.simple_keys) - 1] = simple_key;
        parser.simple_keys_by_tok[simple_key.token_number] = len(parser.simple_keys) - 1;
    }
    return true;
}

internal static bool yaml_parser_remove_simple_key(ref yaml_parser_t parser) {
    nint i = len(parser.simple_keys) - 1;
    if (parser.simple_keys[i].possible) {
        if (parser.simple_keys[i].@required) {
            return yaml_parser_set_scanner_error(ref parser,
                "while scanning a simple key", parser.simple_keys[i].mark,
                "could not find expected ':'");
        }
        parser.simple_keys[i].possible = false;
        delete(parser.simple_keys_by_tok, parser.simple_keys[i].token_number);
    }
    return true;
}

internal static UntypedInt max_flow_level => 10000;

internal static bool yaml_parser_increase_flow_level(ref yaml_parser_t parser) {
    parser.simple_keys = append(parser.simple_keys, new yaml_simple_key_t(
        possible: false,
        @required: false,
        token_number: parser.tokens_parsed + (len(parser.tokens) - parser.tokens_head),
        mark: parser.mark
    ));

    parser.flow_level++;
    if (parser.flow_level > max_flow_level) {
        var evalᴛ1 = len(parser.simple_keys);
        var evalᴛ2 = fmt.Sprintf("exceeded max depth of %d"u8, (nint)(max_flow_level));
        return yaml_parser_set_scanner_error(ref parser,
            "while increasing flow level", parser.simple_keys[evalᴛ1 - 1].mark,
            evalᴛ2);
    }
    return true;
}

internal static bool yaml_parser_decrease_flow_level(ref yaml_parser_t parser) {
    if (parser.flow_level > 0) {
        parser.flow_level--;
        nint last = len(parser.simple_keys) - 1;
        delete(parser.simple_keys_by_tok, parser.simple_keys[last].token_number);
        parser.simple_keys = parser.simple_keys.slice(0, last);
    }
    return true;
}

internal static UntypedInt max_indents => 10000;

internal static bool yaml_parser_roll_indent(ref yaml_parser_t parser, nint column, nint number, yaml_token_type_t typ, yaml_mark_t mark) {
    if (parser.flow_level > 0) {
        return true;
    }

    if (parser.indent < column) {
        parser.indents = append(parser.indents, parser.indent);
        parser.indent = column;
        if (len(parser.indents) > max_indents) {
            var evalᴛ1 = len(parser.simple_keys);
            var evalᴛ2 = fmt.Sprintf("exceeded max depth of %d"u8, (nint)(max_indents));
            return yaml_parser_set_scanner_error(ref parser,
                "while increasing indent level", parser.simple_keys[evalᴛ1 - 1].mark,
                evalᴛ2);
        }

        var token = new yaml_token_t(
            typ: typ,
            start_mark: mark,
            end_mark: mark
        );
        if (number > -1) {
            number -= parser.tokens_parsed;
        }
        yaml_insert_token(ref parser, number, ref token);
    }
    return true;
}

internal static bool yaml_parser_unroll_indent(ж<yaml_parser_t> Ꮡparser, nint column, yaml_mark_t scan_mark) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.flow_level > 0) {
        return true;
    }

    var block_mark = scan_mark;
    block_mark.index--;

    while (parser.indent > column) {
        nint stop_index = block_mark.index;
        for (nint i = len(parser.comments) - 1; i >= 0; i--) {
            var comment = Ꮡ(parser.comments, i);

            if (comment.end_mark.index < stop_index) {
                break;
            }
            if (comment.start_mark.column == parser.indent + 1) {
                block_mark = comment.start_mark;
            }

            stop_index = comment.scan_mark.index;
        }

        var token = new yaml_token_t(
            typ: yaml_BLOCK_END_TOKEN,
            start_mark: block_mark,
            end_mark: block_mark
        );
        yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);

        parser.indent = parser.indents[len(parser.indents) - 1];
        parser.indents = parser.indents.slice(0, len(parser.indents) - 1);
    }
    return true;
}

internal static bool yaml_parser_fetch_stream_start(ref yaml_parser_t parser) {
    parser.indent = -1;

    parser.simple_keys = append(parser.simple_keys, new yaml_simple_key_t());

    parser.simple_keys_by_tok = new map<nint, nint>();

    parser.simple_key_allowed = true;

    parser.stream_start_produced = true;

    var token = new yaml_token_t(
        typ: yaml_STREAM_START_TOKEN,
        start_mark: parser.mark,
        end_mark: parser.mark,
        encoding: parser.encoding
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_stream_end(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.mark.column != 0) {
        parser.mark.column = 0;
        parser.mark.line++;
    }

    if (!yaml_parser_unroll_indent(Ꮡparser, -1, parser.mark)) {
        return false;
    }

    if (!yaml_parser_remove_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    var token = new yaml_token_t(
        typ: yaml_STREAM_END_TOKEN,
        start_mark: parser.mark,
        end_mark: parser.mark
    );
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_directive(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_unroll_indent(Ꮡparser, -1, parser.mark)) {
        return false;
    }

    if (!yaml_parser_remove_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    var token = new yaml_token_t();
    if (!yaml_parser_scan_directive(Ꮡparser, ref token)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_document_indicator(ж<yaml_parser_t> Ꮡparser, yaml_token_type_t typ) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_unroll_indent(Ꮡparser, -1, parser.mark)) {
        return false;
    }

    if (!yaml_parser_remove_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    var start_mark = parser.mark;

    skip(ref (Ꮡparser).DerefOrNull());
    skip(ref (Ꮡparser).DerefOrNull());
    skip(ref (Ꮡparser).DerefOrNull());

    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: typ,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_flow_collection_start(ref yaml_parser_t parser, yaml_token_type_t typ) {
    if (!yaml_parser_save_simple_key(ref parser)) {
        return false;
    }

    if (!yaml_parser_increase_flow_level(ref parser)) {
        return false;
    }

    parser.simple_key_allowed = true;

    var start_mark = parser.mark;
    skip(ref parser);
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: typ,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_flow_collection_end(ref yaml_parser_t parser, yaml_token_type_t typ) {
    if (!yaml_parser_remove_simple_key(ref parser)) {
        return false;
    }

    if (!yaml_parser_decrease_flow_level(ref parser)) {
        return false;
    }

    parser.simple_key_allowed = false;

    var start_mark = parser.mark;
    skip(ref parser);
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: typ,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_flow_entry(ref yaml_parser_t parser) {
    if (!yaml_parser_remove_simple_key(ref parser)) {
        return false;
    }

    parser.simple_key_allowed = true;

    var start_mark = parser.mark;
    skip(ref parser);
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: yaml_FLOW_ENTRY_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_block_entry(ref yaml_parser_t parser) {
    if (parser.flow_level == 0) {
        if (!parser.simple_key_allowed) {
            return yaml_parser_set_scanner_error(ref parser, "", parser.mark,
                "block sequence entries are not allowed in this context");
        }
        if (!yaml_parser_roll_indent(ref parser, parser.mark.column, -1, yaml_BLOCK_SEQUENCE_START_TOKEN, parser.mark)) {
            return false;
        }
    } else {
    }

    if (!yaml_parser_remove_simple_key(ref parser)) {
        return false;
    }

    parser.simple_key_allowed = true;

    var start_mark = parser.mark;
    skip(ref parser);
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: yaml_BLOCK_ENTRY_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_key(ref yaml_parser_t parser) {
    if (parser.flow_level == 0) {
        if (!parser.simple_key_allowed) {
            return yaml_parser_set_scanner_error(ref parser, "", parser.mark,
                "mapping keys are not allowed in this context");
        }
        if (!yaml_parser_roll_indent(ref parser, parser.mark.column, -1, yaml_BLOCK_MAPPING_START_TOKEN, parser.mark)) {
            return false;
        }
    }

    if (!yaml_parser_remove_simple_key(ref parser)) {
        return false;
    }

    parser.simple_key_allowed = parser.flow_level == 0;

    var start_mark = parser.mark;
    skip(ref parser);
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: yaml_KEY_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref parser, -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_value(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var simple_key = Ꮡ(parser.simple_keys, len(parser.simple_keys) - 1);

    var (valid, ok) = yaml_simple_key_is_valid(ref (Ꮡparser).DerefOrNull(), ref (simple_key).DerefOrNull()); if (!ok) {
        return false;
    } else if (valid) {
        var tokenΔ1 = new yaml_token_t(
            typ: yaml_KEY_TOKEN,
            start_mark: simple_key.mark,
            end_mark: simple_key.mark
        );
        yaml_insert_token(ref (Ꮡparser).DerefOrNull(), simple_key.token_number - parser.tokens_parsed, ref tokenΔ1);

        if (!yaml_parser_roll_indent(ref (Ꮡparser).DerefOrNull(), simple_key.mark.column,
            simple_key.token_number,
            yaml_BLOCK_MAPPING_START_TOKEN, simple_key.mark)) {
            return false;
        }

        simple_key.possible = false;
        delete(parser.simple_keys_by_tok, simple_key.token_number);

        parser.simple_key_allowed = false;
    } else {
        if (parser.flow_level == 0) {
            if (!parser.simple_key_allowed) {
                return yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "", parser.mark,
                    "mapping values are not allowed in this context");
            }

            if (!yaml_parser_roll_indent(ref (Ꮡparser).DerefOrNull(), parser.mark.column, -1, yaml_BLOCK_MAPPING_START_TOKEN, parser.mark)) {
                return false;
            }
        }

        parser.simple_key_allowed = parser.flow_level == 0;
    }

    var start_mark = parser.mark;
    skip(ref (Ꮡparser).DerefOrNull());
    var end_mark = parser.mark;

    var token = new yaml_token_t(
        typ: yaml_VALUE_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark
    );
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_anchor(ж<yaml_parser_t> Ꮡparser, yaml_token_type_t typ) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_save_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    yaml_token_t token = default;
    if (!yaml_parser_scan_anchor(Ꮡparser, ref token, typ)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_tag(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_save_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    yaml_token_t token = default;
    if (!yaml_parser_scan_tag(Ꮡparser, ref token)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_block_scalar(ж<yaml_parser_t> Ꮡparser, bool literal) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_remove_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = true;

    yaml_token_t token = default;
    if (!yaml_parser_scan_block_scalar(Ꮡparser, ref token, literal)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_flow_scalar(ж<yaml_parser_t> Ꮡparser, bool single) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_save_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    yaml_token_t token = default;
    if (!yaml_parser_scan_flow_scalar(Ꮡparser, ref token, single)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_fetch_plain_scalar(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (!yaml_parser_save_simple_key(ref (Ꮡparser).DerefOrNull())) {
        return false;
    }

    parser.simple_key_allowed = false;

    yaml_token_t token = default;
    if (!yaml_parser_scan_plain_scalar(Ꮡparser, ref token)) {
        return false;
    }
    yaml_insert_token(ref (Ꮡparser).DerefOrNull(), -1, ref token);
    return true;
}

internal static bool yaml_parser_scan_to_next_token(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var scan_mark = parser.mark;

    for (;;) {
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
        if (parser.mark.column == 0 && is_bom(parser.buffer, parser.buffer_pos)) {
            skip(ref (Ꮡparser).DerefOrNull());
        }

        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }

        while (parser.buffer[parser.buffer_pos] == ' ' || ((parser.flow_level > 0 || !parser.simple_key_allowed) && parser.buffer[parser.buffer_pos] == '\t')) {
            skip(ref (Ꮡparser).DerefOrNull());
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }

        if (len(parser.comments) > 0 && len(parser.tokens) > 1) {
            var tokenA = parser.tokens[len(parser.tokens) - 2];
            var tokenB = parser.tokens[len(parser.tokens) - 1];
            var comment = Ꮡ(parser.comments, len(parser.comments) - 1);
            if (tokenA.typ == yaml_BLOCK_SEQUENCE_START_TOKEN && tokenB.typ == yaml_BLOCK_ENTRY_TOKEN && len(comment.line) > 0 && !is_break(parser.buffer, parser.buffer_pos)) {
                comment.head = comment.line;
                comment.line = default;
                if (comment.start_mark.line == parser.mark.line - 1) {
                    comment.token_mark = parser.mark;
                }
            }
        }

        if (parser.buffer[parser.buffer_pos] == '#') {
            if (!yaml_parser_scan_comments(Ꮡparser, scan_mark)) {
                return false;
            }
        }

        if (is_break(parser.buffer, parser.buffer_pos)) {
            if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                return false;
            }
            skip_line(ref (Ꮡparser).DerefOrNull());

            if (parser.flow_level == 0) {
                parser.simple_key_allowed = true;
            }
        } else {
            break;
        }
    }

    return true;
}

internal static bool yaml_parser_scan_directive(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var start_mark = parser.mark;
    skip(ref (Ꮡparser).DerefOrNull());

    ref var name = ref heap<slice<byte>>(out var Ꮡname);
    if (!yaml_parser_scan_directive_name(Ꮡparser, start_mark, ref name)) {
        return false;
    }

    if (bytes.Equal(name, slice<byte>("YAML"u8))) {
        int8 major = default, minor = default;
        if (!yaml_parser_scan_version_directive_value(Ꮡparser, start_mark, ref major, ref minor)) {
            return false;
        }
        var end_mark = parser.mark;

        token = new yaml_token_t(
            typ: yaml_VERSION_DIRECTIVE_TOKEN,
            start_mark: start_mark,
            end_mark: end_mark,
            major: major,
            minor: minor
        );
    } else if (bytes.Equal(name, slice<byte>("TAG"u8))) {
        ref var handle = ref heap<slice<byte>>(out var Ꮡhandle);
        ref var prefix = ref heap<slice<byte>>(out var Ꮡprefix);
        if (!yaml_parser_scan_tag_directive_value(Ꮡparser, start_mark, ref handle, ref prefix)) {
            return false;
        }
        var end_mark = parser.mark;

        token = new yaml_token_t(
            typ: yaml_TAG_DIRECTIVE_TOKEN,
            start_mark: start_mark,
            end_mark: end_mark,
            value: handle,
            prefix: prefix
        );
    } else {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a directive",
            start_mark, "found unknown directive name");
        return false;
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    while (is_blank(parser.buffer, parser.buffer_pos)) {
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (parser.buffer[parser.buffer_pos] == '#') {
        while (!is_breakz(parser.buffer, parser.buffer_pos)) {
            skip(ref (Ꮡparser).DerefOrNull());
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }
    }

    if (!is_breakz(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a directive",
            start_mark, "did not find expected comment or line break");
        return false;
    }

    if (is_break(parser.buffer, parser.buffer_pos)) {
        if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
            return false;
        }
        skip_line(ref (Ꮡparser).DerefOrNull());
    }

    return true;
}

internal static bool yaml_parser_scan_directive_name(ж<yaml_parser_t> Ꮡparser, yaml_mark_t start_mark, ref slice<byte> name) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    slice<byte> s = default;
    while (is_alpha(parser.buffer, parser.buffer_pos)) {
        s = read(ref (Ꮡparser).DerefOrNull(), s);
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (len(s) == 0) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a directive",
            start_mark, "could not find expected directive name");
        return false;
    }

    if (!is_blankz(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a directive",
            start_mark, "found unexpected non-alphabetical character");
        return false;
    }
    name = s;
    return true;
}

internal static bool yaml_parser_scan_version_directive_value(ж<yaml_parser_t> Ꮡparser, yaml_mark_t start_mark, ref int8 major, ref int8 minor) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    while (is_blank(parser.buffer, parser.buffer_pos)) {
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (!yaml_parser_scan_version_directive_number(Ꮡparser, start_mark, ref major)) {
        return false;
    }

    if (parser.buffer[parser.buffer_pos] != '.') {
        return yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a %YAML directive",
            start_mark, "did not find expected digit or '.' character");
    }

    skip(ref (Ꮡparser).DerefOrNull());

    if (!yaml_parser_scan_version_directive_number(Ꮡparser, start_mark, ref minor)) {
        return false;
    }
    return true;
}

internal static UntypedInt max_number_length => 2;

internal static bool yaml_parser_scan_version_directive_number(ж<yaml_parser_t> Ꮡparser, yaml_mark_t start_mark, ref int8 number) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    int8 value = default, length = default;
    while (is_digit(parser.buffer, parser.buffer_pos)) {
        length++;
        if (length > max_number_length) {
            return yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a %YAML directive",
                start_mark, "found extremely long version number");
        }
        value = (int8)(value * 10 + (int8)as_digit(parser.buffer, parser.buffer_pos));
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (length == 0) {
        return yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a %YAML directive",
            start_mark, "did not find expected version number");
    }
    number = value;
    return true;
}

internal static bool yaml_parser_scan_tag_directive_value(ж<yaml_parser_t> Ꮡparser, yaml_mark_t start_mark, ref slice<byte> handle, ref slice<byte> prefix) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    ref var handle_value = ref heap<slice<byte>>(out var Ꮡhandle_value);
    ref var prefix_value = ref heap<slice<byte>>(out var Ꮡprefix_value);

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    while (is_blank(parser.buffer, parser.buffer_pos)) {
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (!yaml_parser_scan_tag_handle(Ꮡparser, true, start_mark, ref handle_value)) {
        return false;
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    if (!is_blank(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a %TAG directive",
            start_mark, "did not find expected whitespace");
        return false;
    }

    while (is_blank(parser.buffer, parser.buffer_pos)) {
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (!yaml_parser_scan_tag_uri(Ꮡparser, true, default, start_mark, ref prefix_value)) {
        return false;
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    if (!is_blankz(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a %TAG directive",
            start_mark, "did not find expected whitespace or line break");
        return false;
    }

    handle = handle_value;
    prefix = prefix_value;
    return true;
}

internal static bool yaml_parser_scan_anchor(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token, yaml_token_type_t typ) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    slice<byte> s = default;

    var start_mark = parser.mark;
    skip(ref (Ꮡparser).DerefOrNull());

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    while (is_alpha(parser.buffer, parser.buffer_pos)) {
        s = read(ref (Ꮡparser).DerefOrNull(), s);
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    var end_mark = parser.mark;

    if (len(s) == 0 || !(is_blankz(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':' || parser.buffer[parser.buffer_pos] == ',' || parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '}' || parser.buffer[parser.buffer_pos] == '%' || parser.buffer[parser.buffer_pos] == '@' || parser.buffer[parser.buffer_pos] == '`')) {
        @string context = "while scanning an alias";
        if (typ == yaml_ANCHOR_TOKEN) {
            context = "while scanning an anchor";
        }
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), context, start_mark,
            "did not find expected alphabetic or numeric character");
        return false;
    }

    token = new yaml_token_t(
        typ: typ,
        start_mark: start_mark,
        end_mark: end_mark,
        value: s
    );

    return true;
}

internal static bool yaml_parser_scan_tag(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    ref var handle = ref heap<slice<byte>>(out var Ꮡhandle);
    ref var suffix = ref heap<slice<byte>>(out var Ꮡsuffix);

    var start_mark = parser.mark;

    if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
        return false;
    }

    if (parser.buffer[parser.buffer_pos + 1] == '<') {
        skip(ref (Ꮡparser).DerefOrNull());
        skip(ref (Ꮡparser).DerefOrNull());

        if (!yaml_parser_scan_tag_uri(Ꮡparser, false, default, start_mark, ref suffix)) {
            return false;
        }

        if (parser.buffer[parser.buffer_pos] != '>') {
            yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a tag",
                start_mark, "did not find the expected '>'");
            return false;
        }

        skip(ref (Ꮡparser).DerefOrNull());
    } else {
        if (!yaml_parser_scan_tag_handle(Ꮡparser, false, start_mark, ref handle)) {
            return false;
        }

        if (handle[0] == '!' && len(handle) > 1 && handle[len(handle) - 1] == '!') {
            if (!yaml_parser_scan_tag_uri(Ꮡparser, false, default, start_mark, ref suffix)) {
                return false;
            }
        } else {
            if (!yaml_parser_scan_tag_uri(Ꮡparser, false, handle, start_mark, ref suffix)) {
                return false;
            }

            handle = [(byte)'!'];

            if (len(suffix) == 0) {
                (handle, suffix) = (suffix, handle);
            }
        }
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    if (!is_blankz(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a tag",
            start_mark, "did not find expected whitespace or line break");
        return false;
    }

    var end_mark = parser.mark;

    token = new yaml_token_t(
        typ: yaml_TAG_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark,
        value: handle,
        suffix: suffix
    );
    return true;
}

internal static bool yaml_parser_scan_tag_handle(ж<yaml_parser_t> Ꮡparser, bool directive, yaml_mark_t start_mark, ref slice<byte> handle) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    if (parser.buffer[parser.buffer_pos] != '!') {
        yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
            start_mark, "did not find expected '!'");
        return false;
    }

    slice<byte> s = default;

    s = read(ref (Ꮡparser).DerefOrNull(), s);

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    while (is_alpha(parser.buffer, parser.buffer_pos)) {
        s = read(ref (Ꮡparser).DerefOrNull(), s);
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }

    if (parser.buffer[parser.buffer_pos] == '!') {
        s = read(ref (Ꮡparser).DerefOrNull(), s);
    } else {
        if (directive && ((sstring)s) != "!"u8) {
            yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
                start_mark, "did not find expected '!'");
            return false;
        }
    }

    handle = s;
    return true;
}

internal static bool yaml_parser_scan_tag_uri(ж<yaml_parser_t> Ꮡparser, bool directive, slice<byte> head, yaml_mark_t start_mark, ref slice<byte> uri) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    ref var s = ref heap<slice<byte>>(out var Ꮡs);
    var hasTag = len(head) > 0;

    if (len(head) > 1) {
        s = appendꓸꓸꓸ(s, head[1..]);
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    while (is_alpha(parser.buffer, parser.buffer_pos) || parser.buffer[parser.buffer_pos] == ';' || parser.buffer[parser.buffer_pos] == '/' || parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == ':' || parser.buffer[parser.buffer_pos] == '@' || parser.buffer[parser.buffer_pos] == '&' || parser.buffer[parser.buffer_pos] == '=' || parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '$' || parser.buffer[parser.buffer_pos] == ',' || parser.buffer[parser.buffer_pos] == '.' || parser.buffer[parser.buffer_pos] == '!' || parser.buffer[parser.buffer_pos] == '~' || parser.buffer[parser.buffer_pos] == '*' || parser.buffer[parser.buffer_pos] == '\'' || parser.buffer[parser.buffer_pos] == '(' || parser.buffer[parser.buffer_pos] == ')' || parser.buffer[parser.buffer_pos] == '[' || parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '%') {
        if (parser.buffer[parser.buffer_pos] == '%') {
            if (!yaml_parser_scan_uri_escapes(Ꮡparser, directive, start_mark, ref s)) {
                return false;
            }
        } else {
            s = read(ref (Ꮡparser).DerefOrNull(), s);
        }
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
        hasTag = true;
    }

    if (!hasTag) {
        yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
            start_mark, "did not find expected tag URI");
        return false;
    }
    uri = s;
    return true;
}

internal static bool yaml_parser_scan_uri_escapes(ж<yaml_parser_t> Ꮡparser, bool directive, yaml_mark_t start_mark, ref slice<byte> s) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    nint w = 1024;
    while (w > 0) {
        if (parser.unread < 3 && !yaml_parser_update_buffer(Ꮡparser, 3)) {
            return false;
        }

        if (!(parser.buffer[parser.buffer_pos] == '%' && is_hex(parser.buffer, parser.buffer_pos + 1) && is_hex(parser.buffer, parser.buffer_pos + 2))) {
            return yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
                start_mark, "did not find URI escaped octet");
        }

        var octet = (byte)((as_hex(parser.buffer, parser.buffer_pos + 1) << 4) + as_hex(parser.buffer, parser.buffer_pos + 2));

        if (w == 1024) {
            w = width(octet);
            if (w == 0) {
                return yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
                    start_mark, "found an incorrect leading UTF-8 octet");
            }
        } else {
            if ((byte)(octet & 0xC0) != 0x80) {
                return yaml_parser_set_scanner_tag_error(ref (Ꮡparser).DerefOrNull(), directive,
                    start_mark, "found an incorrect trailing UTF-8 octet");
            }
        }

        s = append(s, octet);
        skip(ref (Ꮡparser).DerefOrNull());
        skip(ref (Ꮡparser).DerefOrNull());
        skip(ref (Ꮡparser).DerefOrNull());
        w--;
    }
    return true;
}

internal static bool yaml_parser_scan_block_scalar(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token, bool literal) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var start_mark = parser.mark;
    skip(ref (Ꮡparser).DerefOrNull());

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }

    nint chomping = default, increment = default;
    if (parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '-') {
        if (parser.buffer[parser.buffer_pos] == '+') {
            chomping = +1;
        } else {
            chomping = -1;
        }
        skip(ref (Ꮡparser).DerefOrNull());

        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
        if (is_digit(parser.buffer, parser.buffer_pos)) {
            if (parser.buffer[parser.buffer_pos] == '0') {
                yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a block scalar",
                    start_mark, "found an indentation indicator equal to 0");
                return false;
            }

            increment = as_digit(parser.buffer, parser.buffer_pos);
            skip(ref (Ꮡparser).DerefOrNull());
        }
    } else if (is_digit(parser.buffer, parser.buffer_pos)) {
        if (parser.buffer[parser.buffer_pos] == '0') {
            yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a block scalar",
                start_mark, "found an indentation indicator equal to 0");
            return false;
        }
        increment = as_digit(parser.buffer, parser.buffer_pos);
        skip(ref (Ꮡparser).DerefOrNull());

        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
        if (parser.buffer[parser.buffer_pos] == '+' || parser.buffer[parser.buffer_pos] == '-') {
            if (parser.buffer[parser.buffer_pos] == '+') {
                chomping = +1;
            } else {
                chomping = -1;
            }
            skip(ref (Ꮡparser).DerefOrNull());
        }
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    while (is_blank(parser.buffer, parser.buffer_pos)) {
        skip(ref (Ꮡparser).DerefOrNull());
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
    }
    if (parser.buffer[parser.buffer_pos] == '#') {
        if (!yaml_parser_scan_line_comment(Ꮡparser, start_mark)) {
            return false;
        }
        while (!is_breakz(parser.buffer, parser.buffer_pos)) {
            skip(ref (Ꮡparser).DerefOrNull());
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }
    }

    if (!is_breakz(parser.buffer, parser.buffer_pos)) {
        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a block scalar",
            start_mark, "did not find expected comment or line break");
        return false;
    }

    if (is_break(parser.buffer, parser.buffer_pos)) {
        if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
            return false;
        }
        skip_line(ref (Ꮡparser).DerefOrNull());
    }

    var end_mark = parser.mark;

    nint indent = default;
    if (increment > 0) {
        if (parser.indent >= 0) {
            indent = parser.indent + increment;
        } else {
            indent = increment;
        }
    }

    slice<byte> s = default, leading_break = default;
    ref var trailing_breaks = ref heap<slice<byte>>(out var Ꮡtrailing_breaks);
    if (!yaml_parser_scan_block_scalar_breaks(Ꮡparser, ref indent, ref trailing_breaks, start_mark, ref end_mark)) {
        return false;
    }

    if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
        return false;
    }
    bool leading_blank = default, trailing_blank = default;
    while (parser.mark.column == indent && !is_z(parser.buffer, parser.buffer_pos)) {
        trailing_blank = is_blank(parser.buffer, parser.buffer_pos);

        if (!literal && !leading_blank && !trailing_blank && len(leading_break) > 0 && leading_break[0] == '\n') {
            if (len(trailing_breaks) == 0) {
                s = append(s, (byte)' ');
            }
        } else {
            s = appendꓸꓸꓸ(s, leading_break);
        }
        leading_break = leading_break[..0];

        s = appendꓸꓸꓸ(s, trailing_breaks);
        trailing_breaks = trailing_breaks[..0];

        leading_blank = is_blank(parser.buffer, parser.buffer_pos);

        while (!is_breakz(parser.buffer, parser.buffer_pos)) {
            s = read(ref (Ꮡparser).DerefOrNull(), s);
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }

        if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
            return false;
        }

        leading_break = read_line(ref (Ꮡparser).DerefOrNull(), leading_break);

        if (!yaml_parser_scan_block_scalar_breaks(Ꮡparser, ref indent, ref trailing_breaks, start_mark, ref end_mark)) {
            return false;
        }
    }

    if (chomping != -1) {
        s = appendꓸꓸꓸ(s, leading_break);
    }
    if (chomping == 1) {
        s = appendꓸꓸꓸ(s, trailing_breaks);
    }

    token = new yaml_token_t(
        typ: yaml_SCALAR_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark,
        value: s,
        style: yaml_LITERAL_SCALAR_STYLE
    );
    if (!literal) {
        token.style = yaml_FOLDED_SCALAR_STYLE;
    }
    return true;
}

internal static bool yaml_parser_scan_block_scalar_breaks(ж<yaml_parser_t> Ꮡparser, ref nint indent, ref slice<byte> breaks, yaml_mark_t start_mark, ref yaml_mark_t end_mark) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    end_mark = parser.mark;

    nint max_indent = 0;
    for (;;) {
        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }
        while ((indent == 0 || parser.mark.column < indent) && is_space(parser.buffer, parser.buffer_pos)) {
            skip(ref (Ꮡparser).DerefOrNull());
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }
        if (parser.mark.column > max_indent) {
            max_indent = parser.mark.column;
        }

        if ((indent == 0 || parser.mark.column < indent) && is_tab(parser.buffer, parser.buffer_pos)) {
            return yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a block scalar",
                start_mark, "found a tab character where an indentation space is expected");
        }

        if (!is_break(parser.buffer, parser.buffer_pos)) {
            break;
        }

        if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
            return false;
        }
        breaks = read_line(ref (Ꮡparser).DerefOrNull(), breaks);
        end_mark = parser.mark;
    }

    if (indent == 0) {
        indent = max_indent;
        if (indent < parser.indent + 1) {
            indent = parser.indent + 1;
        }
        if (indent < 1) {
            indent = 1;
        }
    }
    return true;
}

internal static bool yaml_parser_scan_flow_scalar(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token, bool single) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var start_mark = parser.mark;
    skip(ref (Ꮡparser).DerefOrNull());

    slice<byte> s = default, leading_break = default, trailing_breaks = default, whitespaces = default;
    for (;;) {
        if (parser.unread < 4 && !yaml_parser_update_buffer(Ꮡparser, 4)) {
            return false;
        }

        if (parser.mark.column == 0 && ((parser.buffer[parser.buffer_pos + 0] == '-' && parser.buffer[parser.buffer_pos + 1] == '-' && parser.buffer[parser.buffer_pos + 2] == '-') || (parser.buffer[parser.buffer_pos + 0] == '.' && parser.buffer[parser.buffer_pos + 1] == '.' && parser.buffer[parser.buffer_pos + 2] == '.')) && is_blankz(parser.buffer, parser.buffer_pos + 3)) {
            yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a quoted scalar",
                start_mark, "found unexpected document indicator");
            return false;
        }

        if (is_z(parser.buffer, parser.buffer_pos)) {
            yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a quoted scalar",
                start_mark, "found unexpected end of stream");
            return false;
        }

        var leading_blanks = false;
        while (!is_blankz(parser.buffer, parser.buffer_pos)) {
            if (single && parser.buffer[parser.buffer_pos] == '\'' && parser.buffer[parser.buffer_pos + 1] == '\'') {
                s = append(s, (byte)'\'');
                skip(ref (Ꮡparser).DerefOrNull());
                skip(ref (Ꮡparser).DerefOrNull());
            } else if (single && parser.buffer[parser.buffer_pos] == '\'') {
                break;
            } else if (!single && parser.buffer[parser.buffer_pos] == '"') {
                break;
            } else if (!single && parser.buffer[parser.buffer_pos] == '\\' && is_break(parser.buffer, parser.buffer_pos + 1)) {
                if (parser.unread < 3 && !yaml_parser_update_buffer(Ꮡparser, 3)) {
                    return false;
                }
                skip(ref (Ꮡparser).DerefOrNull());
                skip_line(ref (Ꮡparser).DerefOrNull());
                leading_blanks = true;
                break;
            } else if (!single && parser.buffer[parser.buffer_pos] == '\\') {
                nint code_length = 0;

                switch (parser.buffer[parser.buffer_pos + 1]) {
                case (byte)'0': {
                    s = append(s, (byte)0);
                    break;
                }
                case (byte)'a': {
                    s = append(s, (byte)'\x07');
                    break;
                }
                case (byte)'b': {
                    s = append(s, (byte)'\x08');
                    break;
                }
                case (byte)'t' or (byte)'\t': {
                    s = append(s, (byte)'\x09');
                    break;
                }
                case (byte)'n': {
                    s = append(s, (byte)'\x0A');
                    break;
                }
                case (byte)'v': {
                    s = append(s, (byte)'\x0B');
                    break;
                }
                case (byte)'f': {
                    s = append(s, (byte)'\x0C');
                    break;
                }
                case (byte)'r': {
                    s = append(s, (byte)'\x0D');
                    break;
                }
                case (byte)'e': {
                    s = append(s, (byte)'\x1B');
                    break;
                }
                case (byte)' ': {
                    s = append(s, (byte)'\x20');
                    break;
                }
                case (byte)'"': {
                    s = append(s, (byte)'"');
                    break;
                }
                case (byte)'\'': {
                    s = append(s, (byte)'\'');
                    break;
                }
                case (byte)'\\': {
                    s = append(s, (byte)'\\');
                    break;
                }
                case (byte)'N': {
                    s = append(s, (byte)'\xC2');
                    s = append(s, (byte)'\x85');
                    break;
                }
                case (byte)'_': {
                    s = append(s, (byte)'\xC2');
                    s = append(s, (byte)'\xA0');
                    break;
                }
                case (byte)'L': {
                    s = append(s, (byte)'\xE2');
                    s = append(s, (byte)'\x80');
                    s = append(s, (byte)'\xA8');
                    break;
                }
                case (byte)'P': {
                    s = append(s, (byte)'\xE2');
                    s = append(s, (byte)'\x80');
                    s = append(s, (byte)'\xA9');
                    break;
                }
                case (byte)'x': {
                    code_length = 2;
                    break;
                }
                case (byte)'u': {
                    code_length = 4;
                    break;
                }
                case (byte)'U': {
                    code_length = 8;
                    break;
                }
                default: {
                    yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while parsing a quoted scalar",
                        start_mark, "found unknown escape character");
                    return false;
                }}

                skip(ref (Ꮡparser).DerefOrNull());
                skip(ref (Ꮡparser).DerefOrNull());

                if (code_length > 0) {
                    nint value = default;

                    if (parser.unread < code_length && !yaml_parser_update_buffer(Ꮡparser, code_length)) {
                        return false;
                    }
                    for (nint k = 0; k < code_length; k++) {
                        if (!is_hex(parser.buffer, parser.buffer_pos + k)) {
                            yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while parsing a quoted scalar",
                                start_mark, "did not find expected hexdecimal number");
                            return false;
                        }
                        value = (value << 4) + as_hex(parser.buffer, parser.buffer_pos + k);
                    }

                    if ((value >= 0xD800 && value <= 0xDFFF) || value > 0x10FFFF) {
                        yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while parsing a quoted scalar",
                            start_mark, "found invalid Unicode character escape code");
                        return false;
                    }
                    if (value <= 0x7F) {
                        s = append(s, (byte)value);
                    } else if (value <= 0x7FF) {
                        s = append(s, (byte)(0xC0 + (value >> 6)));
                        s = append(s, (byte)(0x80 + (value & 0x3F)));
                    } else if (value <= 0xFFFF) {
                        s = append(s, (byte)(0xE0 + (value >> 12)));
                        s = append(s, (byte)(0x80 + ((value >> 6) & 0x3F)));
                        s = append(s, (byte)(0x80 + (value & 0x3F)));
                    } else {
                        s = append(s, (byte)(0xF0 + (value >> 18)));
                        s = append(s, (byte)(0x80 + ((value >> 12) & 0x3F)));
                        s = append(s, (byte)(0x80 + ((value >> 6) & 0x3F)));
                        s = append(s, (byte)(0x80 + (value & 0x3F)));
                    }

                    for (nint k = 0; k < code_length; k++) {
                        skip(ref (Ꮡparser).DerefOrNull());
                    }
                }
            } else {
                s = read(ref (Ꮡparser).DerefOrNull(), s);
            }
            if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                return false;
            }
        }

        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }

        if (single) {
            if (parser.buffer[parser.buffer_pos] == '\'') {
                break;
            }
        } else {
            if (parser.buffer[parser.buffer_pos] == '"') {
                break;
            }
        }

        while (is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos)) {
            if (is_blank(parser.buffer, parser.buffer_pos)) {
                if (!leading_blanks) {
                    whitespaces = read(ref (Ꮡparser).DerefOrNull(), whitespaces);
                } else {
                    skip(ref (Ꮡparser).DerefOrNull());
                }
            } else {
                if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                    return false;
                }

                if (!leading_blanks) {
                    whitespaces = whitespaces[..0];
                    leading_break = read_line(ref (Ꮡparser).DerefOrNull(), leading_break);
                    leading_blanks = true;
                } else {
                    trailing_breaks = read_line(ref (Ꮡparser).DerefOrNull(), trailing_breaks);
                }
            }
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }

        if (leading_blanks) {
            if (len(leading_break) > 0 && leading_break[0] == '\n') {
                if (len(trailing_breaks) == 0) {
                    s = append(s, (byte)' ');
                } else {
                    s = appendꓸꓸꓸ(s, trailing_breaks);
                }
            } else {
                s = appendꓸꓸꓸ(s, leading_break);
                s = appendꓸꓸꓸ(s, trailing_breaks);
            }
            trailing_breaks = trailing_breaks[..0];
            leading_break = leading_break[..0];
        } else {
            s = appendꓸꓸꓸ(s, whitespaces);
            whitespaces = whitespaces[..0];
        }
    }

    skip(ref (Ꮡparser).DerefOrNull());
    var end_mark = parser.mark;

    token = new yaml_token_t(
        typ: yaml_SCALAR_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark,
        value: s,
        style: yaml_SINGLE_QUOTED_SCALAR_STYLE
    );
    if (!single) {
        token.style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
    }
    return true;
}

internal static bool yaml_parser_scan_plain_scalar(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    slice<byte> s = default, leading_break = default, trailing_breaks = default, whitespaces = default;
    bool leading_blanks = default;
    nint indent = parser.indent + 1;

    var start_mark = parser.mark;
    var end_mark = parser.mark;

    for (;;) {
        if (parser.unread < 4 && !yaml_parser_update_buffer(Ꮡparser, 4)) {
            return false;
        }
        if (parser.mark.column == 0 && ((parser.buffer[parser.buffer_pos + 0] == '-' && parser.buffer[parser.buffer_pos + 1] == '-' && parser.buffer[parser.buffer_pos + 2] == '-') || (parser.buffer[parser.buffer_pos + 0] == '.' && parser.buffer[parser.buffer_pos + 1] == '.' && parser.buffer[parser.buffer_pos + 2] == '.')) && is_blankz(parser.buffer, parser.buffer_pos + 3)) {
            break;
        }

        if (parser.buffer[parser.buffer_pos] == '#') {
            break;
        }

        while (!is_blankz(parser.buffer, parser.buffer_pos)) {
            if ((parser.buffer[parser.buffer_pos] == ':' && is_blankz(parser.buffer, parser.buffer_pos + 1)) || (parser.flow_level > 0 && (parser.buffer[parser.buffer_pos] == ',' || parser.buffer[parser.buffer_pos] == '?' || parser.buffer[parser.buffer_pos] == '[' || parser.buffer[parser.buffer_pos] == ']' || parser.buffer[parser.buffer_pos] == '{' || parser.buffer[parser.buffer_pos] == '}'))) {
                break;
            }

            if (leading_blanks || len(whitespaces) > 0) {
                if (leading_blanks) {
                    if (leading_break[0] == '\n') {
                        if (len(trailing_breaks) == 0) {
                            s = append(s, (byte)' ');
                        } else {
                            s = appendꓸꓸꓸ(s, trailing_breaks);
                        }
                    } else {
                        s = appendꓸꓸꓸ(s, leading_break);
                        s = appendꓸꓸꓸ(s, trailing_breaks);
                    }
                    trailing_breaks = trailing_breaks[..0];
                    leading_break = leading_break[..0];
                    leading_blanks = false;
                } else {
                    s = appendꓸꓸꓸ(s, whitespaces);
                    whitespaces = whitespaces[..0];
                }
            }

            s = read(ref (Ꮡparser).DerefOrNull(), s);

            end_mark = parser.mark;
            if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                return false;
            }
        }

        if (!(is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos))) {
            break;
        }

        if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
            return false;
        }

        while (is_blank(parser.buffer, parser.buffer_pos) || is_break(parser.buffer, parser.buffer_pos)) {
            if (is_blank(parser.buffer, parser.buffer_pos)) {
                if (leading_blanks && parser.mark.column < indent && is_tab(parser.buffer, parser.buffer_pos)) {
                    yaml_parser_set_scanner_error(ref (Ꮡparser).DerefOrNull(), "while scanning a plain scalar",
                        start_mark, "found a tab character that violates indentation");
                    return false;
                }

                if (!leading_blanks) {
                    whitespaces = read(ref (Ꮡparser).DerefOrNull(), whitespaces);
                } else {
                    skip(ref (Ꮡparser).DerefOrNull());
                }
            } else {
                if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                    return false;
                }

                if (!leading_blanks) {
                    whitespaces = whitespaces[..0];
                    leading_break = read_line(ref (Ꮡparser).DerefOrNull(), leading_break);
                    leading_blanks = true;
                } else {
                    trailing_breaks = read_line(ref (Ꮡparser).DerefOrNull(), trailing_breaks);
                }
            }
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
        }

        if (parser.flow_level == 0 && parser.mark.column < indent) {
            break;
        }
    }

    token = new yaml_token_t(
        typ: yaml_SCALAR_TOKEN,
        start_mark: start_mark,
        end_mark: end_mark,
        value: s,
        style: yaml_PLAIN_SCALAR_STYLE
    );

    if (leading_blanks) {
        parser.simple_key_allowed = true;
    }
    return true;
}

internal static bool yaml_parser_scan_line_comment(ж<yaml_parser_t> Ꮡparser, yaml_mark_t token_mark) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.newlines > 0) {
        return true;
    }

    yaml_mark_t start_mark = default;
    slice<byte> text = default;

    for (nint peek = 0; peek < 512; peek++) {
        if (parser.unread < peek + 1 && !yaml_parser_update_buffer(Ꮡparser, peek + 1)) {
            break;
        }
        if (is_blank(parser.buffer, parser.buffer_pos + peek)) {
            continue;
        }
        if (parser.buffer[parser.buffer_pos + peek] == '#') {
            nint seen = parser.mark.index + peek;
            for (;;) {
                if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                    return false;
                }
                if (is_breakz(parser.buffer, parser.buffer_pos)) {
                    if (parser.mark.index >= seen) {
                        break;
                    }
                    if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                        return false;
                    }
                    skip_line(ref (Ꮡparser).DerefOrNull());
                } else if (parser.mark.index >= seen) {
                    if (len(text) == 0) {
                        start_mark = parser.mark;
                    }
                    text = read(ref (Ꮡparser).DerefOrNull(), text);
                } else {
                    skip(ref (Ꮡparser).DerefOrNull());
                }
            }
        }
        break;
    }
    if (len(text) > 0) {
        parser.comments = append(parser.comments, new yaml_comment_t(
            token_mark: token_mark,
            start_mark: start_mark,
            line: text
        ));
    }
    return true;
}

internal static bool yaml_parser_scan_comments(ж<yaml_parser_t> Ꮡparser, yaml_mark_t scan_mark) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = parser.tokens[len(parser.tokens) - 1];

    if (token.typ == yaml_FLOW_ENTRY_TOKEN && len(parser.tokens) > 1) {
        token = parser.tokens[len(parser.tokens) - 2];
    }

    yaml_mark_t token_mark = token.start_mark;
    yaml_mark_t start_mark = default;
    nint next_indent = parser.indent;
    if (next_indent < 0) {
        next_indent = 0;
    }

    bool recent_empty = false;
    bool first_empty = parser.newlines <= 1;

    nint line = parser.mark.line;
    nint column = parser.mark.column;

    slice<byte> text = default;

    nint foot_line = -1;
    if (scan_mark.line > 0) {
        foot_line = parser.mark.line - parser.newlines + 1;
        if (parser.newlines == 0 && parser.mark.column > 1) {
            foot_line++;
        }
    }

    nint peek = 0;
    for (; peek < 512; peek++) {
        if (parser.unread < peek + 1 && !yaml_parser_update_buffer(Ꮡparser, peek + 1)) {
            break;
        }
        column++;
        if (is_blank(parser.buffer, parser.buffer_pos + peek)) {
            continue;
        }
        var c = parser.buffer[parser.buffer_pos + peek];
        bool close_flow = parser.flow_level > 0 && (c == ']' || c == '}');
        if (close_flow || is_breakz(parser.buffer, parser.buffer_pos + peek)) {
            if (close_flow || !recent_empty) {
                if (close_flow || first_empty && (start_mark.line == foot_line && token.typ != yaml_VALUE_TOKEN || start_mark.column - 1 < next_indent)) {
                    if (len(text) > 0) {
                        if (start_mark.column - 1 < next_indent) {
                            token_mark = start_mark;
                        }
                        parser.comments = append(parser.comments, new yaml_comment_t(
                            scan_mark: scan_mark,
                            token_mark: token_mark,
                            start_mark: start_mark,
                            end_mark: new yaml_mark_t(parser.mark.index + peek, line, column),
                            foot: text
                        ));
                        scan_mark = new yaml_mark_t(parser.mark.index + peek, line, column);
                        token_mark = scan_mark;
                        text = default;
                    }
                } else {
                    if (len(text) > 0 && parser.buffer[parser.buffer_pos + peek] != 0) {
                        text = append(text, (byte)'\n');
                    }
                }
            }
            if (!is_break(parser.buffer, parser.buffer_pos + peek)) {
                break;
            }
            first_empty = false;
            recent_empty = true;
            column = 0;
            line++;
            continue;
        }

        if (len(text) > 0 && (close_flow || column - 1 < next_indent && column != start_mark.column)) {
            parser.comments = append(parser.comments, new yaml_comment_t(
                scan_mark: scan_mark,
                token_mark: token_mark,
                start_mark: start_mark,
                end_mark: new yaml_mark_t(parser.mark.index + peek, line, column),
                foot: text
            ));
            scan_mark = new yaml_mark_t(parser.mark.index + peek, line, column);
            token_mark = scan_mark;
            text = default;
        }

        if (parser.buffer[parser.buffer_pos + peek] != '#') {
            break;
        }

        if (len(text) == 0) {
            start_mark = new yaml_mark_t(parser.mark.index + peek, line, column);
        } else {
            text = append(text, (byte)'\n');
        }

        recent_empty = false;

        nint seen = parser.mark.index + peek;
        for (;;) {
            if (parser.unread < 1 && !yaml_parser_update_buffer(Ꮡparser, 1)) {
                return false;
            }
            if (is_breakz(parser.buffer, parser.buffer_pos)) {
                if (parser.mark.index >= seen) {
                    break;
                }
                if (parser.unread < 2 && !yaml_parser_update_buffer(Ꮡparser, 2)) {
                    return false;
                }
                skip_line(ref (Ꮡparser).DerefOrNull());
            } else if (parser.mark.index >= seen) {
                text = read(ref (Ꮡparser).DerefOrNull(), text);
            } else {
                skip(ref (Ꮡparser).DerefOrNull());
            }
        }

        peek = 0;
        column = 0;
        line = parser.mark.line;
        next_indent = parser.indent;
        if (next_indent < 0) {
            next_indent = 0;
        }
    }

    if (len(text) > 0) {
        parser.comments = append(parser.comments, new yaml_comment_t(
            scan_mark: scan_mark,
            token_mark: start_mark,
            start_mark: start_mark,
            end_mark: new yaml_mark_t(parser.mark.index + peek - 1, line, column),
            head: text
        ));
    }
    return true;
}

} // end yaml_package
