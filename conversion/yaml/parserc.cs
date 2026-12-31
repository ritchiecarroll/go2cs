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

// Converted from Go source: "parserc.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.go.yaml.@in.yaml.v3;

using bytes = bytes_package;

partial class yaml_package {

internal static ж<yaml_token_t> peek_token(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.token_available || yaml_parser_fetch_more_tokens(Ꮡparser)) {
        var token = Ꮡ(parser.tokens, parser.tokens_head);
        yaml_parser_unfold_comments(Ꮡparser, ref (token).DerefOrNull());
        return token;
    }
    return default;
}

internal static void yaml_parser_unfold_comments(ж<yaml_parser_t> Ꮡparser, ref yaml_token_t token) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    while (parser.comments_head < len(parser.comments) && token.start_mark.index >= parser.comments[parser.comments_head].token_mark.index) {
        var comment = Ꮡ(parser.comments, parser.comments_head);
        if (len(comment.head) > 0) {
            if (token.typ == yaml_BLOCK_END_TOKEN) {
                break;
            }
            if (len(parser.head_comment) > 0) {
                parser.head_comment = append(parser.head_comment, (byte)'\n');
            }
            parser.head_comment = appendꓸꓸꓸ(parser.head_comment, comment.head);
        }
        if (len(comment.foot) > 0) {
            if (len(parser.foot_comment) > 0) {
                parser.foot_comment = append(parser.foot_comment, (byte)'\n');
            }
            parser.foot_comment = appendꓸꓸꓸ(parser.foot_comment, comment.foot);
        }
        if (len(comment.line) > 0) {
            if (len(parser.line_comment) > 0) {
                parser.line_comment = append(parser.line_comment, (byte)'\n');
            }
            parser.line_comment = appendꓸꓸꓸ(parser.line_comment, comment.line);
        }
        comment.Value = new yaml_comment_t();
        parser.comments_head++;
    }
}

internal static void skip_token(ref yaml_parser_t parser) {
    parser.token_available = false;
    parser.tokens_parsed++;
    parser.stream_end_produced = parser.tokens[parser.tokens_head].typ == yaml_STREAM_END_TOKEN;
    parser.tokens_head++;
}

internal static bool yaml_parser_parse(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    @event = new yaml_event_t();

    if (parser.stream_end_produced || parser.error != yaml_NO_ERROR || parser.state == yaml_PARSE_END_STATE) {
        return true;
    }

    return yaml_parser_state_machine(Ꮡparser, ref @event);
}

internal static bool yaml_parser_set_parser_error(ref yaml_parser_t parser, @string problem, yaml_mark_t problem_mark) {
    parser.error = yaml_PARSER_ERROR;
    parser.problem = problem;
    parser.problem_mark = problem_mark;
    return false;
}

internal static bool yaml_parser_set_parser_error_context(ref yaml_parser_t parser, @string context, yaml_mark_t context_mark, @string problem, yaml_mark_t problem_mark) {
    parser.error = yaml_PARSER_ERROR;
    parser.context = context;
    parser.context_mark = context_mark;
    parser.problem = problem;
    parser.problem_mark = problem_mark;
    return false;
}

internal static bool yaml_parser_state_machine(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    switch (parser.state) {
    case var ᴛ when ᴛ == yaml_PARSE_STREAM_START_STATE: {
        return yaml_parser_parse_stream_start(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE: {
        return yaml_parser_parse_document_start(Ꮡparser, ref @event, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_START_STATE: {
        return yaml_parser_parse_document_start(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_CONTENT_STATE: {
        return yaml_parser_parse_document_content(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_END_STATE: {
        return yaml_parser_parse_document_end(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_NODE_STATE: {
        return yaml_parser_parse_node(Ꮡparser, ref @event, true, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE: {
        return yaml_parser_parse_node(Ꮡparser, ref @event, true, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_NODE_STATE: {
        return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE: {
        return yaml_parser_parse_block_sequence_entry(Ꮡparser, ref @event, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE: {
        return yaml_parser_parse_block_sequence_entry(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE: {
        return yaml_parser_parse_indentless_sequence_entry(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE: {
        return yaml_parser_parse_block_mapping_key(Ꮡparser, ref @event, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_KEY_STATE: {
        return yaml_parser_parse_block_mapping_key(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_VALUE_STATE: {
        return yaml_parser_parse_block_mapping_value(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE: {
        return yaml_parser_parse_flow_sequence_entry(Ꮡparser, ref @event, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE: {
        return yaml_parser_parse_flow_sequence_entry(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE: {
        return yaml_parser_parse_flow_sequence_entry_mapping_key(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE: {
        return yaml_parser_parse_flow_sequence_entry_mapping_value(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE: {
        return yaml_parser_parse_flow_sequence_entry_mapping_end(Ꮡparser, ref @event);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE: {
        return yaml_parser_parse_flow_mapping_key(Ꮡparser, ref @event, true);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_KEY_STATE: {
        return yaml_parser_parse_flow_mapping_key(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_VALUE_STATE: {
        return yaml_parser_parse_flow_mapping_value(Ꮡparser, ref @event, false);
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE: {
        return yaml_parser_parse_flow_mapping_value(Ꮡparser, ref @event, true);
    }
    default: {
        throw panic("invalid parser state");
        break;
    }}

}

internal static bool yaml_parser_parse_stream_start(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (token.typ != yaml_STREAM_START_TOKEN) {
        return yaml_parser_set_parser_error(ref (Ꮡparser).DerefOrNull(), "did not find expected <stream-start>", token.start_mark);
    }
    parser.state = yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE;
    @event = new yaml_event_t(
        typ: yaml_STREAM_START_EVENT,
        start_mark: token.start_mark,
        end_mark: token.end_mark,
        encoding: token.encoding
    );
    skip_token(ref (Ꮡparser).DerefOrNull());
    return true;
}

internal static bool yaml_parser_parse_document_start(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool @implicit) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (!@implicit) {
        while (token.typ == yaml_DOCUMENT_END_TOKEN) {
            skip_token(ref (Ꮡparser).DerefOrNull());
            token = peek_token(Ꮡparser);
            if (token == nil) {
                return false;
            }
        }
    }

    if (@implicit && token.typ != yaml_VERSION_DIRECTIVE_TOKEN && token.typ != yaml_TAG_DIRECTIVE_TOKEN && token.typ != yaml_DOCUMENT_START_TOKEN && token.typ != yaml_STREAM_END_TOKEN) {
        if (!yaml_parser_process_directives(Ꮡparser, nil, nil)) {
            return false;
        }
        parser.states = append(parser.states, yaml_PARSE_DOCUMENT_END_STATE);
        parser.state = yaml_PARSE_BLOCK_NODE_STATE;

        slice<byte> head_comment = default;
        if (len(parser.head_comment) > 0) {
            for (nint i = len(parser.head_comment) - 1; i > 0; i--) {
                if (parser.head_comment[i] == '\n') {
                    if (i == len(parser.head_comment) - 1) {
                        head_comment = parser.head_comment.slice(0, i);
                        parser.head_comment = parser.head_comment.slice(i + 1);
                        break;
                    } else if (parser.head_comment[i - 1] == '\n') {
                        head_comment = parser.head_comment.slice(0, i - 1);
                        parser.head_comment = parser.head_comment.slice(i + 1);
                        break;
                    }
                }
            }
        }

        @event = new yaml_event_t(
            typ: yaml_DOCUMENT_START_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark,

            head_comment: head_comment
        );
    } else if (token.typ != yaml_STREAM_END_TOKEN) {
        ref var version_directive = ref heap<ж<yaml_version_directive_t>>(out var Ꮡversion_directive);
        ref var tag_directives = ref heap<slice<yaml_tag_directive_t>>(out var Ꮡtag_directives);
        var start_mark = token.start_mark;
        if (!yaml_parser_process_directives(Ꮡparser, Ꮡversion_directive, Ꮡtag_directives)) {
            return false;
        }
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_DOCUMENT_START_TOKEN) {
            yaml_parser_set_parser_error(ref (Ꮡparser).DerefOrNull(),
                "did not find expected <document start>", token.start_mark);
            return false;
        }
        parser.states = append(parser.states, yaml_PARSE_DOCUMENT_END_STATE);
        parser.state = yaml_PARSE_DOCUMENT_CONTENT_STATE;
        var end_mark = token.end_mark;

        @event = new yaml_event_t(
            typ: yaml_DOCUMENT_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            version_directive: version_directive,
            tag_directives: tag_directives,
            @implicit: false
        );
        skip_token(ref (Ꮡparser).DerefOrNull());
    } else {
        parser.state = yaml_PARSE_END_STATE;
        @event = new yaml_event_t(
            typ: yaml_STREAM_END_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark
        );
        skip_token(ref (Ꮡparser).DerefOrNull());
    }

    return true;
}

internal static bool yaml_parser_parse_document_content(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (token.typ == yaml_VERSION_DIRECTIVE_TOKEN || token.typ == yaml_TAG_DIRECTIVE_TOKEN || token.typ == yaml_DOCUMENT_START_TOKEN || token.typ == yaml_DOCUMENT_END_TOKEN || token.typ == yaml_STREAM_END_TOKEN) {
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);
        return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event,
            token.start_mark);
    }
    return yaml_parser_parse_node(Ꮡparser, ref @event, true, false);
}

internal static bool yaml_parser_parse_document_end(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    var start_mark = token.start_mark;
    var end_mark = token.start_mark;

    var @implicit = true;
    if (token.typ == yaml_DOCUMENT_END_TOKEN) {
        end_mark = token.end_mark;
        skip_token(ref (Ꮡparser).DerefOrNull());
        @implicit = false;
    }

    parser.tag_directives = parser.tag_directives[..0];

    parser.state = yaml_PARSE_DOCUMENT_START_STATE;
    @event = new yaml_event_t(
        typ: yaml_DOCUMENT_END_EVENT,
        start_mark: start_mark,
        end_mark: end_mark,
        @implicit: @implicit
    );
    yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
    if (len(@event.head_comment) > 0 && len(@event.foot_comment) == 0) {
        @event.foot_comment = @event.head_comment;
        @event.head_comment = default;
    }
    return true;
}

internal static void yaml_parser_set_event_comments(ref yaml_parser_t parser, ref yaml_event_t @event) {
    @event.head_comment = parser.head_comment;
    @event.line_comment = parser.line_comment;
    @event.foot_comment = parser.foot_comment;
    parser.head_comment = default;
    parser.line_comment = default;
    parser.foot_comment = default;
    parser.tail_comment = default;
    parser.stem_comment = default;
}

internal static bool yaml_parser_parse_node(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool block, bool indentless_sequence) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (token.typ == yaml_ALIAS_TOKEN) {
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);
        @event = new yaml_event_t(
            typ: yaml_ALIAS_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark,
            anchor: token.value
        );
        yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
        skip_token(ref (Ꮡparser).DerefOrNull());
        return true;
    }

    var start_mark = token.start_mark;
    var end_mark = token.start_mark;

    bool tag_token = default;
    slice<byte> tag_handle = default, tag_suffix = default, anchor = default;
    yaml_mark_t tag_mark = default;
    if (token.typ == yaml_ANCHOR_TOKEN) {
        anchor = token.value;
        start_mark = token.start_mark;
        end_mark = token.end_mark;
        skip_token(ref (Ꮡparser).DerefOrNull());
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ == yaml_TAG_TOKEN) {
            tag_token = true;
            tag_handle = token.value;
            tag_suffix = token.suffix;
            tag_mark = token.start_mark;
            end_mark = token.end_mark;
            skip_token(ref (Ꮡparser).DerefOrNull());
            token = peek_token(Ꮡparser);
            if (token == nil) {
                return false;
            }
        }
    } else if (token.typ == yaml_TAG_TOKEN) {
        tag_token = true;
        tag_handle = token.value;
        tag_suffix = token.suffix;
        start_mark = token.start_mark;
        tag_mark = token.start_mark;
        end_mark = token.end_mark;
        skip_token(ref (Ꮡparser).DerefOrNull());
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ == yaml_ANCHOR_TOKEN) {
            anchor = token.value;
            end_mark = token.end_mark;
            skip_token(ref (Ꮡparser).DerefOrNull());
            token = peek_token(Ꮡparser);
            if (token == nil) {
                return false;
            }
        }
    }

    slice<byte> tag = default;
    if (tag_token) {
        if (len(tag_handle) == 0) {
            tag = tag_suffix;
            tag_suffix = default;
        } else {
            foreach (var i in range(len(parser.tag_directives))) {
                if (bytes.Equal(parser.tag_directives[i].handle, tag_handle)) {
                    tag = appendꓸꓸꓸ(slice<byte>(default), parser.tag_directives[i].prefix);
                    tag = appendꓸꓸꓸ(tag, tag_suffix);
                    break;
                }
            }
            if (len(tag) == 0) {
                yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(),
                    "while parsing a node", start_mark,
                    "found undefined tag handle", tag_mark);
                return false;
            }
        }
    }

    var @implicit = len(tag) == 0;
    if (indentless_sequence && token.typ == yaml_BLOCK_ENTRY_TOKEN) {
        end_mark = token.end_mark;
        parser.state = yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE;
        @event = new yaml_event_t(
            typ: yaml_SEQUENCE_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            style: ((yaml_style_t)(int8)yaml_BLOCK_SEQUENCE_STYLE)
        );
        return true;
    }
    if (token.typ == yaml_SCALAR_TOKEN) {
        bool plain_implicit = default, quoted_implicit = default;
        end_mark = token.end_mark;
        if ((len(tag) == 0 && token.style == yaml_PLAIN_SCALAR_STYLE) || (len(tag) == 1 && tag[0] == '!')) {
            plain_implicit = true;
        } else if (len(tag) == 0) {
            quoted_implicit = true;
        }
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);

        @event = new yaml_event_t(
            typ: yaml_SCALAR_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            value: token.value,
            @implicit: plain_implicit,
            quoted_implicit: quoted_implicit,
            style: ((yaml_style_t)(int8)token.style)
        );
        yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
        skip_token(ref (Ꮡparser).DerefOrNull());
        return true;
    }
    if (token.typ == yaml_FLOW_SEQUENCE_START_TOKEN) {
        end_mark = token.end_mark;
        parser.state = yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE;
        @event = new yaml_event_t(
            typ: yaml_SEQUENCE_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            style: ((yaml_style_t)(int8)yaml_FLOW_SEQUENCE_STYLE)
        );
        yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
        return true;
    }
    if (token.typ == yaml_FLOW_MAPPING_START_TOKEN) {
        end_mark = token.end_mark;
        parser.state = yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE;
        @event = new yaml_event_t(
            typ: yaml_MAPPING_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            style: ((yaml_style_t)(int8)yaml_FLOW_MAPPING_STYLE)
        );
        yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
        return true;
    }
    if (block && token.typ == yaml_BLOCK_SEQUENCE_START_TOKEN) {
        end_mark = token.end_mark;
        parser.state = yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE;
        @event = new yaml_event_t(
            typ: yaml_SEQUENCE_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            style: ((yaml_style_t)(int8)yaml_BLOCK_SEQUENCE_STYLE)
        );
        if (parser.stem_comment != nil) {
            @event.head_comment = parser.stem_comment;
            parser.stem_comment = default;
        }
        return true;
    }
    if (block && token.typ == yaml_BLOCK_MAPPING_START_TOKEN) {
        end_mark = token.end_mark;
        parser.state = yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE;
        @event = new yaml_event_t(
            typ: yaml_MAPPING_START_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            style: ((yaml_style_t)(int8)yaml_BLOCK_MAPPING_STYLE)
        );
        if (parser.stem_comment != nil) {
            @event.head_comment = parser.stem_comment;
            parser.stem_comment = default;
        }
        return true;
    }
    if (len(anchor) > 0 || len(tag) > 0) {
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);

        @event = new yaml_event_t(
            typ: yaml_SCALAR_EVENT,
            start_mark: start_mark,
            end_mark: end_mark,
            anchor: anchor,
            tag: tag,
            @implicit: @implicit,
            quoted_implicit: false,
            style: ((yaml_style_t)(int8)yaml_PLAIN_SCALAR_STYLE)
        );
        return true;
    }

    @string context = "while parsing a flow node";
    if (block) {
        context = "while parsing a block node";
    }
    yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(), context, start_mark,
        "did not find expected node content", token.start_mark);
    return false;
}

internal static bool yaml_parser_parse_block_sequence_entry(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool first) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (first) {
        var tokenΔ1 = peek_token(Ꮡparser);
        if (tokenΔ1 == nil) {
            return false;
        }
        parser.marks = append(parser.marks, tokenΔ1.start_mark);
        skip_token(ref (Ꮡparser).DerefOrNull());
    }

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (token.typ == yaml_BLOCK_ENTRY_TOKEN) {
        var mark = token.end_mark;
        nint prior_head_len = len(parser.head_comment);
        skip_token(ref (Ꮡparser).DerefOrNull());
        yaml_parser_split_stem_comment(Ꮡparser, prior_head_len);
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_BLOCK_ENTRY_TOKEN && token.typ != yaml_BLOCK_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, true, false);
        } else {
            parser.state = yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE;
            return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, mark);
        }
    }
    if (token.typ == yaml_BLOCK_END_TOKEN) {
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);
        parser.marks = parser.marks.slice(0, len(parser.marks) - 1);

        @event = new yaml_event_t(
            typ: yaml_SEQUENCE_END_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark
        );

        skip_token(ref (Ꮡparser).DerefOrNull());
        return true;
    }

    var context_mark = parser.marks[len(parser.marks) - 1];
    parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
    return yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(),
        "while parsing a block collection", context_mark,
        "did not find expected '-' indicator", token.start_mark);
}

internal static bool yaml_parser_parse_indentless_sequence_entry(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (token.typ == yaml_BLOCK_ENTRY_TOKEN) {
        var mark = token.end_mark;
        nint prior_head_len = len(parser.head_comment);
        skip_token(ref (Ꮡparser).DerefOrNull());
        yaml_parser_split_stem_comment(Ꮡparser, prior_head_len);
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_BLOCK_ENTRY_TOKEN && token.typ != yaml_KEY_TOKEN && token.typ != yaml_VALUE_TOKEN && token.typ != yaml_BLOCK_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, true, false);
        }
        parser.state = yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE;
        return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, mark);
    }
    parser.state = parser.states[len(parser.states) - 1];
    parser.states = parser.states.slice(0, len(parser.states) - 1);

    @event = new yaml_event_t(
        typ: yaml_SEQUENCE_END_EVENT,
        start_mark: token.start_mark,
        end_mark: token.start_mark
    );
    return true;
}

internal static void yaml_parser_split_stem_comment(ж<yaml_parser_t> Ꮡparser, nint stem_len) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (stem_len == 0) {
        return;
    }

    var token = peek_token(Ꮡparser);
    if (token == nil || token.typ != yaml_BLOCK_SEQUENCE_START_TOKEN && token.typ != yaml_BLOCK_MAPPING_START_TOKEN) {
        return;
    }

    parser.stem_comment = parser.head_comment.slice(0, stem_len);
    if (len(parser.head_comment) == stem_len) {
        parser.head_comment = default;
    } else {
        parser.head_comment = appendꓸꓸꓸ(slice<byte>(default), parser.head_comment.slice(stem_len + 1));
    }
}

internal static bool yaml_parser_parse_block_mapping_key(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool first) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (first) {
        var tokenΔ1 = peek_token(Ꮡparser);
        if (tokenΔ1 == nil) {
            return false;
        }
        parser.marks = append(parser.marks, tokenΔ1.start_mark);
        skip_token(ref (Ꮡparser).DerefOrNull());
    }

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (len(parser.tail_comment) > 0) {
        @event = new yaml_event_t(
            typ: yaml_TAIL_COMMENT_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark,
            foot_comment: parser.tail_comment
        );
        parser.tail_comment = default;
        return true;
    }

    if (token.typ == yaml_KEY_TOKEN) {
        var mark = token.end_mark;
        skip_token(ref (Ꮡparser).DerefOrNull());
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_KEY_TOKEN && token.typ != yaml_VALUE_TOKEN && token.typ != yaml_BLOCK_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_BLOCK_MAPPING_VALUE_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, true, true);
        } else {
            parser.state = yaml_PARSE_BLOCK_MAPPING_VALUE_STATE;
            return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, mark);
        }
    } else if (token.typ == yaml_BLOCK_END_TOKEN) {
        parser.state = parser.states[len(parser.states) - 1];
        parser.states = parser.states.slice(0, len(parser.states) - 1);
        parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
        @event = new yaml_event_t(
            typ: yaml_MAPPING_END_EVENT,
            start_mark: token.start_mark,
            end_mark: token.end_mark
        );
        yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
        skip_token(ref (Ꮡparser).DerefOrNull());
        return true;
    }

    var context_mark = parser.marks[len(parser.marks) - 1];
    parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
    return yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(),
        "while parsing a block mapping", context_mark,
        "did not find expected key", token.start_mark);
}

internal static bool yaml_parser_parse_block_mapping_value(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (token.typ == yaml_VALUE_TOKEN) {
        var mark = token.end_mark;
        skip_token(ref (Ꮡparser).DerefOrNull());
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_KEY_TOKEN && token.typ != yaml_VALUE_TOKEN && token.typ != yaml_BLOCK_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_BLOCK_MAPPING_KEY_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, true, true);
        }
        parser.state = yaml_PARSE_BLOCK_MAPPING_KEY_STATE;
        return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, mark);
    }
    parser.state = yaml_PARSE_BLOCK_MAPPING_KEY_STATE;
    return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, token.start_mark);
}

internal static bool yaml_parser_parse_flow_sequence_entry(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool first) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (first) {
        var tokenΔ1 = peek_token(Ꮡparser);
        if (tokenΔ1 == nil) {
            return false;
        }
        parser.marks = append(parser.marks, tokenΔ1.start_mark);
        skip_token(ref (Ꮡparser).DerefOrNull());
    }
    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (token.typ != yaml_FLOW_SEQUENCE_END_TOKEN) {
        if (!first) {
            if (token.typ == yaml_FLOW_ENTRY_TOKEN) {
                skip_token(ref (Ꮡparser).DerefOrNull());
                token = peek_token(Ꮡparser);
                if (token == nil) {
                    return false;
                }
            } else {
                var context_mark = parser.marks[len(parser.marks) - 1];
                parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
                return yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(),
                    "while parsing a flow sequence", context_mark,
                    "did not find expected ',' or ']'", token.start_mark);
            }
        }

        if (token.typ == yaml_KEY_TOKEN) {
            parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE;
            @event = new yaml_event_t(
                typ: yaml_MAPPING_START_EVENT,
                start_mark: token.start_mark,
                end_mark: token.end_mark,
                @implicit: true,
                style: ((yaml_style_t)(int8)yaml_FLOW_MAPPING_STYLE)
            );
            skip_token(ref (Ꮡparser).DerefOrNull());
            return true;
        } else if (token.typ != yaml_FLOW_SEQUENCE_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
        }
    }

    parser.state = parser.states[len(parser.states) - 1];
    parser.states = parser.states.slice(0, len(parser.states) - 1);
    parser.marks = parser.marks.slice(0, len(parser.marks) - 1);

    @event = new yaml_event_t(
        typ: yaml_SEQUENCE_END_EVENT,
        start_mark: token.start_mark,
        end_mark: token.end_mark
    );
    yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);

    skip_token(ref (Ꮡparser).DerefOrNull());
    return true;
}

internal static bool yaml_parser_parse_flow_sequence_entry_mapping_key(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (token.typ != yaml_VALUE_TOKEN && token.typ != yaml_FLOW_ENTRY_TOKEN && token.typ != yaml_FLOW_SEQUENCE_END_TOKEN) {
        parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE);
        return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
    }
    var mark = token.end_mark;
    skip_token(ref (Ꮡparser).DerefOrNull());
    parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE;
    return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, mark);
}

internal static bool yaml_parser_parse_flow_sequence_entry_mapping_value(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (token.typ == yaml_VALUE_TOKEN) {
        skip_token(ref (Ꮡparser).DerefOrNull());
        var tokenΔ1 = peek_token(Ꮡparser);
        if (tokenΔ1 == nil) {
            return false;
        }
        if (tokenΔ1.typ != yaml_FLOW_ENTRY_TOKEN && tokenΔ1.typ != yaml_FLOW_SEQUENCE_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
        }
    }
    parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE;
    return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, token.start_mark);
}

internal static bool yaml_parser_parse_flow_sequence_entry_mapping_end(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    parser.state = yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE;
    @event = new yaml_event_t(
        typ: yaml_MAPPING_END_EVENT,
        start_mark: token.start_mark,
        end_mark: token.start_mark
    );
    return true;
}

internal static bool yaml_parser_parse_flow_mapping_key(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool first) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (first) {
        var tokenΔ1 = peek_token(Ꮡparser);
        parser.marks = append(parser.marks, tokenΔ1.start_mark);
        skip_token(ref (Ꮡparser).DerefOrNull());
    }

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }

    if (token.typ != yaml_FLOW_MAPPING_END_TOKEN) {
        if (!first) {
            if (token.typ == yaml_FLOW_ENTRY_TOKEN) {
                skip_token(ref (Ꮡparser).DerefOrNull());
                token = peek_token(Ꮡparser);
                if (token == nil) {
                    return false;
                }
            } else {
                var context_mark = parser.marks[len(parser.marks) - 1];
                parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
                return yaml_parser_set_parser_error_context(ref (Ꮡparser).DerefOrNull(),
                    "while parsing a flow mapping", context_mark,
                    "did not find expected ',' or '}'", token.start_mark);
            }
        }

        if (token.typ == yaml_KEY_TOKEN) {
            skip_token(ref (Ꮡparser).DerefOrNull());
            token = peek_token(Ꮡparser);
            if (token == nil) {
                return false;
            }
            if (token.typ != yaml_VALUE_TOKEN && token.typ != yaml_FLOW_ENTRY_TOKEN && token.typ != yaml_FLOW_MAPPING_END_TOKEN) {
                parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_VALUE_STATE);
                return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
            } else {
                parser.state = yaml_PARSE_FLOW_MAPPING_VALUE_STATE;
                return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, token.start_mark);
            }
        } else if (token.typ != yaml_FLOW_MAPPING_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
        }
    }

    parser.state = parser.states[len(parser.states) - 1];
    parser.states = parser.states.slice(0, len(parser.states) - 1);
    parser.marks = parser.marks.slice(0, len(parser.marks) - 1);
    @event = new yaml_event_t(
        typ: yaml_MAPPING_END_EVENT,
        start_mark: token.start_mark,
        end_mark: token.end_mark
    );
    yaml_parser_set_event_comments(ref (Ꮡparser).DerefOrNull(), ref @event);
    skip_token(ref (Ꮡparser).DerefOrNull());
    return true;
}

internal static bool yaml_parser_parse_flow_mapping_value(ж<yaml_parser_t> Ꮡparser, ref yaml_event_t @event, bool empty) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    var token = peek_token(Ꮡparser);
    if (token == nil) {
        return false;
    }
    if (empty) {
        parser.state = yaml_PARSE_FLOW_MAPPING_KEY_STATE;
        return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, token.start_mark);
    }
    if (token.typ == yaml_VALUE_TOKEN) {
        skip_token(ref (Ꮡparser).DerefOrNull());
        token = peek_token(Ꮡparser);
        if (token == nil) {
            return false;
        }
        if (token.typ != yaml_FLOW_ENTRY_TOKEN && token.typ != yaml_FLOW_MAPPING_END_TOKEN) {
            parser.states = append(parser.states, yaml_PARSE_FLOW_MAPPING_KEY_STATE);
            return yaml_parser_parse_node(Ꮡparser, ref @event, false, false);
        }
    }
    parser.state = yaml_PARSE_FLOW_MAPPING_KEY_STATE;
    return yaml_parser_process_empty_scalar(ref (Ꮡparser).DerefOrNull(), ref @event, token.start_mark);
}

internal static bool yaml_parser_process_empty_scalar(ref yaml_parser_t parser, ref yaml_event_t @event, yaml_mark_t mark) {
    @event = new yaml_event_t(
        typ: yaml_SCALAR_EVENT,
        start_mark: mark,
        end_mark: mark,
        value: default,
        @implicit: true,
        style: ((yaml_style_t)(int8)yaml_PLAIN_SCALAR_STYLE)
    );
    return true;
}

[GoLazy] partial class lazyᴛdefault_tag_directives { internal static readonly ж<slice<yaml_tag_directive_t>> Ꮡdefault_tag_directives = new StaticBox<slice<yaml_tag_directive_t>>([
    new(slice<byte>("!"u8), slice<byte>("!"u8)),
    new(slice<byte>("!!"u8), slice<byte>("tag:yaml.org,2002:"u8))
]); }
internal static ref slice<yaml_tag_directive_t> default_tag_directives => ref ((StaticBox<slice<yaml_tag_directive_t>>)Ꮡdefault_tag_directives).ValueSlot;

internal static bool yaml_parser_process_directives(ж<yaml_parser_t> parser, ж<ж<yaml_version_directive_t>> Ꮡversion_directive_ref, ж<slice<yaml_tag_directive_t>> Ꮡtag_directives_ref) {
    ref var version_directive_ref = ref Ꮡversion_directive_ref.DerefOrNull();
    ref var tag_directives_ref = ref Ꮡtag_directives_ref.DerefOrNull();

    ж<yaml_version_directive_t> version_directive = default;
    slice<yaml_tag_directive_t> tag_directives = default;

    var token = peek_token(parser);
    if (token == nil) {
        return false;
    }

    while (token.typ == yaml_VERSION_DIRECTIVE_TOKEN || token.typ == yaml_TAG_DIRECTIVE_TOKEN) {
        if (token.typ == yaml_VERSION_DIRECTIVE_TOKEN) {
            if (version_directive != nil) {
                yaml_parser_set_parser_error(ref (parser).DerefOrNull(),
                    "found duplicate %YAML directive", token.start_mark);
                return false;
            }
            if (token.major != 1 || token.minor != 1) {
                yaml_parser_set_parser_error(ref (parser).DerefOrNull(),
                    "found incompatible YAML document", token.start_mark);
                return false;
            }
            version_directive = Ꮡ(new yaml_version_directive_t(
                major: token.major,
                minor: token.minor
            ));
        } else if (token.typ == yaml_TAG_DIRECTIVE_TOKEN) {
            var value = new yaml_tag_directive_t(
                handle: token.value,
                prefix: token.prefix
            );
            if (!yaml_parser_append_tag_directive(ref (parser).DerefOrNull(), value, false, token.start_mark)) {
                return false;
            }
            tag_directives = append(tag_directives, value);
        }

        skip_token(ref (parser).DerefOrNull());
        token = peek_token(parser);
        if (token == nil) {
            return false;
        }
    }

    foreach (var i in range(len(default_tag_directives))) {
        if (!yaml_parser_append_tag_directive(ref (parser).DerefOrNull(), default_tag_directives[i], true, token.start_mark)) {
            return false;
        }
    }

    if (Ꮡversion_directive_ref != nil) {
        version_directive_ref = version_directive;
    }
    if (Ꮡtag_directives_ref != nil) {
        tag_directives_ref = tag_directives;
    }
    return true;
}

internal static bool yaml_parser_append_tag_directive(ref yaml_parser_t parser, yaml_tag_directive_t value, bool allow_duplicates, yaml_mark_t mark) {
    foreach (var i in range(len(parser.tag_directives))) {
        if (bytes.Equal(value.handle, parser.tag_directives[i].handle)) {
            if (allow_duplicates) {
                return true;
            }
            return yaml_parser_set_parser_error(ref parser, "found duplicate %TAG directive", mark);
        }
    }

    var value_copy = new yaml_tag_directive_t(
        handle: new slice<byte>(len(value.handle)),
        prefix: new slice<byte>(len(value.prefix))
    );
    copy(value_copy.handle, value.handle);
    copy(value_copy.prefix, value.prefix);
    parser.tag_directives = append(parser.tag_directives, value_copy);
    return true;
}

} // end yaml_package
