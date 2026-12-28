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

// Converted from Go source: "emitterc.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.2.

namespace go.go.yaml.@in.yaml.v3;

using bytes = bytes_package;
using fmt = fmt_package;

partial class yaml_package {

internal static bool flush(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.buffer_pos + 5 >= len(emitter.buffer)) {
        return yaml_emitter_flush(Ꮡemitter);
    }
    return true;
}

internal static bool put(ж<yaml_emitter_t> Ꮡemitter, byte value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.buffer_pos + 5 >= len(emitter.buffer) && !yaml_emitter_flush(Ꮡemitter)) {
        return false;
    }
    emitter.buffer[emitter.buffer_pos] = value;
    emitter.buffer_pos++;
    emitter.column++;
    return true;
}

internal static bool put_break(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.buffer_pos + 5 >= len(emitter.buffer) && !yaml_emitter_flush(Ꮡemitter)) {
        return false;
    }
    switch (emitter.line_break) {
    case var ᴛ when ᴛ == yaml_CR_BREAK: {
        emitter.buffer[emitter.buffer_pos] = (byte)'\r';
        emitter.buffer_pos += 1;
        break;
    }
    case var ᴛ when ᴛ == yaml_LN_BREAK: {
        emitter.buffer[emitter.buffer_pos] = (byte)'\n';
        emitter.buffer_pos += 1;
        break;
    }
    case var ᴛ when ᴛ == yaml_CRLN_BREAK: {
        emitter.buffer[emitter.buffer_pos + 0] = (byte)'\r';
        emitter.buffer[emitter.buffer_pos + 1] = (byte)'\n';
        emitter.buffer_pos += 2;
        break;
    }
    default: {
        throw panic("unknown line break setting");
        break;
    }}

    if (emitter.column == 0) {
        emitter.space_above = true;
    }
    emitter.column = 0;
    emitter.line++;
    emitter.indention = true;
    return true;
}

internal static bool write(ж<yaml_emitter_t> Ꮡemitter, slice<byte> s, ref nint i) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.buffer_pos + 5 >= len(emitter.buffer) && !yaml_emitter_flush(Ꮡemitter)) {
        return false;
    }
    nint p = emitter.buffer_pos;
    nint w = width(s[i]);
    var matchᴛ1 = false;
    if (w is 4) { matchᴛ1 = true;
        emitter.buffer[p + 3] = s[i + 3];
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && w is 3) { matchᴛ1 = true;
        emitter.buffer[p + 2] = s[i + 2];
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && w is 2) { matchᴛ1 = true;
        emitter.buffer[p + 1] = s[i + 1];
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && w is 1) {
        emitter.buffer[p + 0] = s[i + 0];
    }
    else if (!matchᴛ1) { /* default: */
        throw panic("unknown character width");
    }

    emitter.column++;
    emitter.buffer_pos += w;
    i += w;
    return true;
}

internal static bool write_all(ж<yaml_emitter_t> emitter, slice<byte> s) {
    for (nint i = 0; i < len(s); ) {
        if (!write(emitter, s, ref i)) {
            return false;
        }
    }
    return true;
}

internal static bool write_break(ж<yaml_emitter_t> Ꮡemitter, slice<byte> s, ref nint i) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (s[i] == '\n') {
        if (!put_break(Ꮡemitter)) {
            return false;
        }
        i++;
    } else {
        if (!write(Ꮡemitter, s, ref i)) {
            return false;
        }
        if (emitter.column == 0) {
            emitter.space_above = true;
        }
        emitter.column = 0;
        emitter.line++;
        emitter.indention = true;
    }
    return true;
}

internal static bool yaml_emitter_set_emitter_error(ref yaml_emitter_t emitter, @string problem) {
    emitter.error = yaml_EMITTER_ERROR;
    emitter.problem = problem;
    return false;
}

internal static bool yaml_emitter_emit(ж<yaml_emitter_t> Ꮡemitter, ref yaml_event_t @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    emitter.events = append(emitter.events, @event);
    while (!yaml_emitter_need_more_events(ref (Ꮡemitter).DerefOrNull())) {
        var eventΔ1 = Ꮡ(emitter.events, emitter.events_head);
        if (!yaml_emitter_analyze_event(Ꮡemitter, ref (eventΔ1).DerefOrNull())) {
            return false;
        }
        if (!yaml_emitter_state_machine(Ꮡemitter, eventΔ1)) {
            return false;
        }
        yaml_event_delete(ref (eventΔ1).DerefOrNull());
        emitter.events_head++;
    }
    return true;
}

internal static bool yaml_emitter_need_more_events(ref yaml_emitter_t emitter) {
    if (emitter.events_head == len(emitter.events)) {
        return true;
    }
    nint accumulate = default;
    switch (emitter.events[emitter.events_head].typ) {
    case var ᴛ when ᴛ == yaml_DOCUMENT_START_EVENT: {
        accumulate = 1;
        break;
        break;
    }
    case var ᴛ when ᴛ == yaml_SEQUENCE_START_EVENT: {
        accumulate = 2;
        break;
        break;
    }
    case var ᴛ when ᴛ == yaml_MAPPING_START_EVENT: {
        accumulate = 3;
        break;
        break;
    }
    default: {
        return false;
    }}

    if (len(emitter.events) - emitter.events_head > accumulate) {
        return false;
    }
    nint level = default;
    for (nint i = emitter.events_head; i < len(emitter.events); i++) {
        switch (emitter.events[i].typ) {
        case var ᴛ when ᴛ == yaml_STREAM_START_EVENT || ᴛ == yaml_DOCUMENT_START_EVENT || ᴛ == yaml_SEQUENCE_START_EVENT || ᴛ == yaml_MAPPING_START_EVENT: {
            level++;
            break;
        }
        case var ᴛ when ᴛ == yaml_STREAM_END_EVENT || ᴛ == yaml_DOCUMENT_END_EVENT || ᴛ == yaml_SEQUENCE_END_EVENT || ᴛ == yaml_MAPPING_END_EVENT: {
            level--;
            break;
        }}

        if (level == 0) {
            return false;
        }
    }
    return true;
}

internal static bool yaml_emitter_append_tag_directive(ref yaml_emitter_t emitter, ref yaml_tag_directive_t value, bool allow_duplicates) {
    for (nint i = 0; i < len(emitter.tag_directives); i++) {
        if (bytes.Equal(value.handle, emitter.tag_directives[i].handle)) {
            if (allow_duplicates) {
                return true;
            }
            return yaml_emitter_set_emitter_error(ref emitter, "duplicate %TAG directive");
        }
    }

    var tag_copy = new yaml_tag_directive_t(
        handle: new slice<byte>(len(value.handle)),
        prefix: new slice<byte>(len(value.prefix))
    );
    copy(tag_copy.handle, value.handle);
    copy(tag_copy.prefix, value.prefix);
    emitter.tag_directives = append(emitter.tag_directives, tag_copy);
    return true;
}

internal static bool yaml_emitter_increase_indent_compact(ref yaml_emitter_t emitter, bool flow, bool indentless, bool compact_seq) {
    emitter.indents = append(emitter.indents, emitter.indent);
    if (emitter.indent < 0) {
        if (flow) {
            emitter.indent = emitter.best_indent;
        } else {
            emitter.indent = 0;
        }
    } else if (!indentless) {
        if (emitter.states[len(emitter.states) - 1] == yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE) {
            emitter.indent += 2;
        } else {
            emitter.indent = emitter.best_indent * (quo((emitter.indent + emitter.best_indent), emitter.best_indent));
            if (compact_seq) {
                emitter.indent = emitter.indent - 2;
            }
        }
    }
    return true;
}

internal static bool yaml_emitter_state_machine(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    switch (emitter.state) {
    default: {
        break;
    }
    case var ᴛ when ᴛ == yaml_EMIT_STREAM_START_STATE: {
        return yaml_emitter_emit_stream_start(Ꮡemitter, ref (@event).DerefOrNull());
    }
    case var ᴛ when ᴛ == yaml_EMIT_FIRST_DOCUMENT_START_STATE: {
        return yaml_emitter_emit_document_start(Ꮡemitter, @event, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_DOCUMENT_START_STATE: {
        return yaml_emitter_emit_document_start(Ꮡemitter, @event, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_DOCUMENT_CONTENT_STATE: {
        return yaml_emitter_emit_document_content(Ꮡemitter, @event);
    }
    case var ᴛ when ᴛ == yaml_EMIT_DOCUMENT_END_STATE: {
        return yaml_emitter_emit_document_end(Ꮡemitter, ref (@event).DerefOrNull());
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE: {
        return yaml_emitter_emit_flow_sequence_item(Ꮡemitter, @event, true, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE: {
        return yaml_emitter_emit_flow_sequence_item(Ꮡemitter, @event, false, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE: {
        return yaml_emitter_emit_flow_sequence_item(Ꮡemitter, @event, false, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE: {
        return yaml_emitter_emit_flow_mapping_key(Ꮡemitter, @event, true, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE: {
        return yaml_emitter_emit_flow_mapping_key(Ꮡemitter, @event, false, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_MAPPING_KEY_STATE: {
        return yaml_emitter_emit_flow_mapping_key(Ꮡemitter, @event, false, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE: {
        return yaml_emitter_emit_flow_mapping_value(Ꮡemitter, @event, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_FLOW_MAPPING_VALUE_STATE: {
        return yaml_emitter_emit_flow_mapping_value(Ꮡemitter, @event, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE: {
        return yaml_emitter_emit_block_sequence_item(Ꮡemitter, @event, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE: {
        return yaml_emitter_emit_block_sequence_item(Ꮡemitter, @event, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE: {
        return yaml_emitter_emit_block_mapping_key(Ꮡemitter, @event, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_MAPPING_KEY_STATE: {
        return yaml_emitter_emit_block_mapping_key(Ꮡemitter, @event, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE: {
        return yaml_emitter_emit_block_mapping_value(Ꮡemitter, @event, true);
    }
    case var ᴛ when ᴛ == yaml_EMIT_BLOCK_MAPPING_VALUE_STATE: {
        return yaml_emitter_emit_block_mapping_value(Ꮡemitter, @event, false);
    }
    case var ᴛ when ᴛ == yaml_EMIT_END_STATE: {
        return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(), "expected nothing after STREAM-END");
    }}

    throw panic("invalid emitter state");
}

internal static bool yaml_emitter_emit_stream_start(ж<yaml_emitter_t> Ꮡemitter, ref yaml_event_t @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (@event.typ != yaml_STREAM_START_EVENT) {
        return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(), "expected STREAM-START");
    }
    if (emitter.encoding == yaml_ANY_ENCODING) {
        emitter.encoding = @event.encoding;
        if (emitter.encoding == yaml_ANY_ENCODING) {
            emitter.encoding = yaml_UTF8_ENCODING;
        }
    }
    if (emitter.best_indent < 2 || emitter.best_indent > 9) {
        emitter.best_indent = 2;
    }
    if (emitter.best_width >= 0 && emitter.best_width <= emitter.best_indent * 2) {
        emitter.best_width = 80;
    }
    if (emitter.best_width < 0) {
        emitter.best_width = (nint)(2147483648L - 1);
    }
    if (emitter.line_break == yaml_ANY_BREAK) {
        emitter.line_break = yaml_LN_BREAK;
    }

    emitter.indent = -1;
    emitter.line = 0;
    emitter.column = 0;
    emitter.whitespace = true;
    emitter.indention = true;
    emitter.space_above = true;
    emitter.foot_indent = -1;

    if (emitter.encoding != yaml_UTF8_ENCODING) {
        if (!yaml_emitter_write_bom(Ꮡemitter)) {
            return false;
        }
    }
    emitter.state = yaml_EMIT_FIRST_DOCUMENT_START_STATE;
    return true;
}

internal static bool yaml_emitter_emit_document_start(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool first) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (@event.typ == yaml_DOCUMENT_START_EVENT) {
        if (@event.version_directive != nil) {
            if (!yaml_emitter_analyze_version_directive(ref (Ꮡemitter).DerefOrNull(), ref (@event.version_directive).DerefOrNull())) {
                return false;
            }
        }

        for (nint i = 0; i < len(@event.tag_directives); i++) {
            var tag_directive = Ꮡ(@event.tag_directives, i);
            if (!yaml_emitter_analyze_tag_directive(ref (Ꮡemitter).DerefOrNull(), ref (tag_directive).DerefOrNull())) {
                return false;
            }
            if (!yaml_emitter_append_tag_directive(ref (Ꮡemitter).DerefOrNull(), ref (tag_directive).DerefOrNull(), false)) {
                return false;
            }
        }

        for (nint i = 0; i < len(default_tag_directives); i++) {
            var tag_directive = Ꮡ(default_tag_directives, i);
            if (!yaml_emitter_append_tag_directive(ref (Ꮡemitter).DerefOrNull(), ref (tag_directive).DerefOrNull(), true)) {
                return false;
            }
        }

        var @implicit = @event.@implicit;
        if (!first || emitter.canonical) {
            @implicit = false;
        }

        if (emitter.open_ended && (@event.version_directive != nil || len(@event.tag_directives) > 0)) {
            if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("..."u8), true, false, false)) {
                return false;
            }
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }

        if (@event.version_directive != nil) {
            @implicit = false;
            if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("%YAML"u8), true, false, false)) {
                return false;
            }
            if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("1.1"u8), true, false, false)) {
                return false;
            }
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }

        if (len(@event.tag_directives) > 0) {
            @implicit = false;
            for (nint i = 0; i < len(@event.tag_directives); i++) {
                var tag_directive = Ꮡ(@event.tag_directives, i);
                if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("%TAG"u8), true, false, false)) {
                    return false;
                }
                if (!yaml_emitter_write_tag_handle(Ꮡemitter, tag_directive.handle)) {
                    return false;
                }
                if (!yaml_emitter_write_tag_content(Ꮡemitter, tag_directive.prefix, true)) {
                    return false;
                }
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
            }
        }

        if (yaml_emitter_check_empty_document(ref (Ꮡemitter).DerefOrNull())) {
            @implicit = false;
        }
        if (!@implicit) {
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
            if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("---"u8), true, false, false)) {
                return false;
            }
            if (emitter.canonical || true) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
            }
        }

        if (len(emitter.head_comment) > 0) {
            if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
                return false;
            }
            if (!put_break(Ꮡemitter)) {
                return false;
            }
        }

        emitter.state = yaml_EMIT_DOCUMENT_CONTENT_STATE;
        return true;
    }

    if (@event.typ == yaml_STREAM_END_EVENT) {
        if (emitter.open_ended) {
            if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("..."u8), true, false, false)) {
                return false;
            }
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }
        if (!yaml_emitter_flush(Ꮡemitter)) {
            return false;
        }
        emitter.state = yaml_EMIT_END_STATE;
        return true;
    }

    return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(), "expected DOCUMENT-START or STREAM-END");
}

internal static bool yaml_emitter_increase_indent(ref yaml_emitter_t emitter, bool flow, bool indentless) {
    return yaml_emitter_increase_indent_compact(ref emitter, flow, indentless, false);
}

internal static bool yaml_emitter_process_line_comment(ж<yaml_emitter_t> emitter) {
    return yaml_emitter_process_line_comment_linebreak(emitter, false);
}

internal static bool yaml_emitter_emit_document_content(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    emitter.states = append(emitter.states, yaml_EMIT_DOCUMENT_END_STATE);

    if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_emit_node(Ꮡemitter, @event, true, false, false, false)) {
        return false;
    }
    if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    return true;
}

internal static bool yaml_emitter_emit_document_end(ж<yaml_emitter_t> Ꮡemitter, ref yaml_event_t @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (@event.typ != yaml_DOCUMENT_END_EVENT) {
        return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(), "expected DOCUMENT-END");
    }
    emitter.foot_indent = 0;
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    emitter.foot_indent = -1;
    if (!yaml_emitter_write_indent(Ꮡemitter)) {
        return false;
    }
    if (!@event.@implicit) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("..."u8), true, false, false)) {
            return false;
        }
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
    }
    if (!yaml_emitter_flush(Ꮡemitter)) {
        return false;
    }
    emitter.state = yaml_EMIT_DOCUMENT_START_STATE;
    emitter.tag_directives = emitter.tag_directives[..0];
    return true;
}

internal static bool yaml_emitter_emit_flow_sequence_item(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool first, bool trail) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (first) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'['], true, true, false)) {
            return false;
        }
        if (!yaml_emitter_increase_indent(ref (Ꮡemitter).DerefOrNull(), true, false)) {
            return false;
        }
        emitter.flow_level++;
    }

    if (@event.typ == yaml_SEQUENCE_END_EVENT) {
        if (emitter.canonical && !first && !trail) {
            if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
                return false;
            }
        }
        emitter.flow_level--;
        emitter.indent = emitter.indents[len(emitter.indents) - 1];
        emitter.indents = emitter.indents.slice(0, len(emitter.indents) - 1);
        if (emitter.column == 0 || emitter.canonical && !first) {
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)']'], false, false, false)) {
            return false;
        }
        if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
            return false;
        }
        if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
            return false;
        }
        emitter.state = emitter.states[len(emitter.states) - 1];
        emitter.states = emitter.states.slice(0, len(emitter.states) - 1);

        return true;
    }

    if (!first && !trail) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
            return false;
        }
    }

    if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
        return false;
    }
    if (emitter.column == 0) {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
    }

    if (emitter.canonical || emitter.column > emitter.best_width) {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
    }
    if (len(emitter.line_comment) + len(emitter.foot_comment) + len(emitter.tail_comment) > 0) {
        emitter.states = append(emitter.states, yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE);
    } else {
        emitter.states = append(emitter.states, yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE);
    }
    if (!yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, true, false, false)) {
        return false;
    }
    if (len(emitter.line_comment) + len(emitter.foot_comment) + len(emitter.tail_comment) > 0) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
            return false;
        }
    }
    if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    return true;
}

internal static bool yaml_emitter_emit_flow_mapping_key(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool first, bool trail) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (first) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'{'], true, true, false)) {
            return false;
        }
        if (!yaml_emitter_increase_indent(ref (Ꮡemitter).DerefOrNull(), true, false)) {
            return false;
        }
        emitter.flow_level++;
    }

    if (@event.typ == yaml_MAPPING_END_EVENT) {
        if ((emitter.canonical || len(emitter.head_comment) + len(emitter.foot_comment) + len(emitter.tail_comment) > 0) && !first && !trail) {
            if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
                return false;
            }
        }
        if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
            return false;
        }
        emitter.flow_level--;
        emitter.indent = emitter.indents[len(emitter.indents) - 1];
        emitter.indents = emitter.indents.slice(0, len(emitter.indents) - 1);
        if (emitter.canonical && !first) {
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'}'], false, false, false)) {
            return false;
        }
        if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
            return false;
        }
        if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
            return false;
        }
        emitter.state = emitter.states[len(emitter.states) - 1];
        emitter.states = emitter.states.slice(0, len(emitter.states) - 1);
        return true;
    }

    if (!first && !trail) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
            return false;
        }
    }

    if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
        return false;
    }

    if (emitter.column == 0) {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
    }

    if (emitter.canonical || emitter.column > emitter.best_width) {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
    }

    if (!emitter.canonical && yaml_emitter_check_simple_key(ref (Ꮡemitter).DerefOrNull())) {
        emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE);
        return yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, false, true, true);
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'?'], true, false, false)) {
        return false;
    }
    emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_VALUE_STATE);
    return yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, false, true, false);
}

internal static bool yaml_emitter_emit_flow_mapping_value(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> @event, bool simple) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (simple) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)':'], false, false, false)) {
            return false;
        }
    } else {
        if (emitter.canonical || emitter.column > emitter.best_width) {
            if (!yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
        }
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)':'], true, false, false)) {
            return false;
        }
    }
    if (len(emitter.line_comment) + len(emitter.foot_comment) + len(emitter.tail_comment) > 0) {
        emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE);
    } else {
        emitter.states = append(emitter.states, yaml_EMIT_FLOW_MAPPING_KEY_STATE);
    }
    if (!yaml_emitter_emit_node(Ꮡemitter, @event, false, false, true, false)) {
        return false;
    }
    if (len(emitter.line_comment) + len(emitter.foot_comment) + len(emitter.tail_comment) > 0) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)','], false, false, false)) {
            return false;
        }
    }
    if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    return true;
}

internal static bool yaml_emitter_emit_block_sequence_item(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool first) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (first) {
        var seq = emitter.mapping_context && (emitter.column == 0 || !emitter.indention) && emitter.compact_sequence_indent;
        if (!yaml_emitter_increase_indent_compact(ref (Ꮡemitter).DerefOrNull(), false, false, seq)) {
            return false;
        }
    }
    if (@event.typ == yaml_SEQUENCE_END_EVENT) {
        emitter.indent = emitter.indents[len(emitter.indents) - 1];
        emitter.indents = emitter.indents.slice(0, len(emitter.indents) - 1);
        emitter.state = emitter.states[len(emitter.states) - 1];
        emitter.states = emitter.states.slice(0, len(emitter.states) - 1);
        return true;
    }
    if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_write_indent(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'-'], true, false, true)) {
        return false;
    }
    emitter.states = append(emitter.states, yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE);
    if (!yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, true, false, false)) {
        return false;
    }
    if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    return true;
}

internal static bool yaml_emitter_emit_block_mapping_key(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool first) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (first) {
        if (!yaml_emitter_increase_indent(ref (Ꮡemitter).DerefOrNull(), false, false)) {
            return false;
        }
    }
    if (!yaml_emitter_process_head_comment(Ꮡemitter)) {
        return false;
    }
    if (@event.typ == yaml_MAPPING_END_EVENT) {
        emitter.indent = emitter.indents[len(emitter.indents) - 1];
        emitter.indents = emitter.indents.slice(0, len(emitter.indents) - 1);
        emitter.state = emitter.states[len(emitter.states) - 1];
        emitter.states = emitter.states.slice(0, len(emitter.states) - 1);
        return true;
    }
    if (!yaml_emitter_write_indent(Ꮡemitter)) {
        return false;
    }
    if (len(emitter.line_comment) > 0) {
        emitter.key_line_comment = emitter.line_comment;
        emitter.line_comment = default;
    }
    if (yaml_emitter_check_simple_key(ref (Ꮡemitter).DerefOrNull())) {
        emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE);
        return yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, false, true, true);
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'?'], true, false, true)) {
        return false;
    }
    emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_VALUE_STATE);
    return yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, false, true, false);
}

internal static bool yaml_emitter_emit_block_mapping_value(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool simple) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (simple) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)':'], false, false, false)) {
            return false;
        }
    } else {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)':'], true, false, true)) {
            return false;
        }
    }
    if (len(emitter.key_line_comment) > 0) {
        if (@event.typ == yaml_SCALAR_EVENT) {
            if (len(emitter.line_comment) == 0) {
                emitter.line_comment = emitter.key_line_comment;
                emitter.key_line_comment = default;
            }
        } else if (@event.sequence_style() != yaml_FLOW_SEQUENCE_STYLE && (@event.typ == yaml_MAPPING_START_EVENT || @event.typ == yaml_SEQUENCE_START_EVENT)) {
            (emitter.line_comment, emitter.key_line_comment) = (emitter.key_line_comment, emitter.line_comment);
            if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
                return false;
            }
            (emitter.line_comment, emitter.key_line_comment) = (emitter.key_line_comment, emitter.line_comment);
        }
    }
    emitter.states = append(emitter.states, yaml_EMIT_BLOCK_MAPPING_KEY_STATE);
    if (!yaml_emitter_emit_node(Ꮡemitter, Ꮡevent, false, false, true, false)) {
        return false;
    }
    if (!yaml_emitter_process_line_comment(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_foot_comment(Ꮡemitter)) {
        return false;
    }
    return true;
}

internal static bool yaml_emitter_silent_nil_event(ref yaml_emitter_t emitter, ref yaml_event_t @event) {
    return @event.typ == yaml_SCALAR_EVENT && @event.@implicit && !emitter.canonical && len(emitter.scalar_data.value) == 0;
}

internal static bool yaml_emitter_emit_node(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent, bool root, bool sequence, bool mapping, bool simple_key) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    emitter.root_context = root;
    emitter.sequence_context = sequence;
    emitter.mapping_context = mapping;
    emitter.simple_key_context = simple_key;

    switch (@event.typ) {
    case var ᴛ when ᴛ == yaml_ALIAS_EVENT: {
        return yaml_emitter_emit_alias(Ꮡemitter, ref (Ꮡevent).DerefOrNull());
    }
    case var ᴛ when ᴛ == yaml_SCALAR_EVENT: {
        return yaml_emitter_emit_scalar(Ꮡemitter, Ꮡevent);
    }
    case var ᴛ when ᴛ == yaml_SEQUENCE_START_EVENT: {
        return yaml_emitter_emit_sequence_start(Ꮡemitter, Ꮡevent);
    }
    case var ᴛ when ᴛ == yaml_MAPPING_START_EVENT: {
        return yaml_emitter_emit_mapping_start(Ꮡemitter, Ꮡevent);
    }
    default: {
        return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(),
            fmt.Sprintf("expected SCALAR, SEQUENCE-START, MAPPING-START, or ALIAS, but got %v"u8, @event.typ));
    }}

}

internal static bool yaml_emitter_emit_alias(ж<yaml_emitter_t> Ꮡemitter, ref yaml_event_t @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!yaml_emitter_process_anchor(Ꮡemitter)) {
        return false;
    }
    emitter.state = emitter.states[len(emitter.states) - 1];
    emitter.states = emitter.states.slice(0, len(emitter.states) - 1);
    return true;
}

internal static bool yaml_emitter_emit_scalar(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!yaml_emitter_select_scalar_style(ref (Ꮡemitter).DerefOrNull(), @event)) {
        return false;
    }
    if (!yaml_emitter_process_anchor(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_tag(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_increase_indent(ref (Ꮡemitter).DerefOrNull(), true, false)) {
        return false;
    }
    if (!yaml_emitter_process_scalar(Ꮡemitter)) {
        return false;
    }
    emitter.indent = emitter.indents[len(emitter.indents) - 1];
    emitter.indents = emitter.indents.slice(0, len(emitter.indents) - 1);
    emitter.state = emitter.states[len(emitter.states) - 1];
    emitter.states = emitter.states.slice(0, len(emitter.states) - 1);
    return true;
}

internal static bool yaml_emitter_emit_sequence_start(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (!yaml_emitter_process_anchor(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_tag(Ꮡemitter)) {
        return false;
    }
    if (emitter.flow_level > 0 || emitter.canonical || @event.sequence_style() == yaml_FLOW_SEQUENCE_STYLE || yaml_emitter_check_empty_sequence(ref (Ꮡemitter).DerefOrNull())) {
        emitter.state = yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE;
    } else {
        emitter.state = yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE;
    }
    return true;
}

internal static bool yaml_emitter_emit_mapping_start(ж<yaml_emitter_t> Ꮡemitter, ж<yaml_event_t> Ꮡevent) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();
    ref var @event = ref Ꮡevent.DerefOrNull();

    if (!yaml_emitter_process_anchor(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_process_tag(Ꮡemitter)) {
        return false;
    }
    if (emitter.flow_level > 0 || emitter.canonical || @event.mapping_style() == yaml_FLOW_MAPPING_STYLE || yaml_emitter_check_empty_mapping(ref (Ꮡemitter).DerefOrNull())) {
        emitter.state = yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE;
    } else {
        emitter.state = yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE;
    }
    return true;
}

internal static bool yaml_emitter_check_empty_document(ref yaml_emitter_t emitter) {
    return false;
}

internal static bool yaml_emitter_check_empty_sequence(ref yaml_emitter_t emitter) {
    if (len(emitter.events) - emitter.events_head < 2) {
        return false;
    }
    return emitter.events[emitter.events_head].typ == yaml_SEQUENCE_START_EVENT && emitter.events[emitter.events_head + 1].typ == yaml_SEQUENCE_END_EVENT;
}

internal static bool yaml_emitter_check_empty_mapping(ref yaml_emitter_t emitter) {
    if (len(emitter.events) - emitter.events_head < 2) {
        return false;
    }
    return emitter.events[emitter.events_head].typ == yaml_MAPPING_START_EVENT && emitter.events[emitter.events_head + 1].typ == yaml_MAPPING_END_EVENT;
}

internal static bool yaml_emitter_check_simple_key(ref yaml_emitter_t emitter) {
    nint length = 0;
    switch (emitter.events[emitter.events_head].typ) {
    case var ᴛ when ᴛ == yaml_ALIAS_EVENT: {
        length += len(emitter.anchor_data.anchor);
        break;
    }
    case var ᴛ when ᴛ == yaml_SCALAR_EVENT: {
        if (emitter.scalar_data.multiline) {
            return false;
        }
        length += len(emitter.anchor_data.anchor) + len(emitter.tag_data.handle) + len(emitter.tag_data.suffix) + len(emitter.scalar_data.value);
        break;
    }
    case var ᴛ when ᴛ == yaml_SEQUENCE_START_EVENT: {
        if (!yaml_emitter_check_empty_sequence(ref emitter)) {
            return false;
        }
        length += len(emitter.anchor_data.anchor) + len(emitter.tag_data.handle) + len(emitter.tag_data.suffix);
        break;
    }
    case var ᴛ when ᴛ == yaml_MAPPING_START_EVENT: {
        if (!yaml_emitter_check_empty_mapping(ref emitter)) {
            return false;
        }
        length += len(emitter.anchor_data.anchor) + len(emitter.tag_data.handle) + len(emitter.tag_data.suffix);
        break;
    }
    default: {
        return false;
    }}

    return length <= 128;
}

internal static bool yaml_emitter_select_scalar_style(ref yaml_emitter_t emitter, ж<yaml_event_t> Ꮡevent) {
    ref var @event = ref Ꮡevent.DerefOrNull();

    var no_tag = len(emitter.tag_data.handle) == 0 && len(emitter.tag_data.suffix) == 0;
    if (no_tag && !@event.@implicit && !@event.quoted_implicit) {
        return yaml_emitter_set_emitter_error(ref emitter, "neither tag nor implicit flags are specified");
    }

    var style = @event.scalar_style();
    if (style == yaml_ANY_SCALAR_STYLE) {
        style = yaml_PLAIN_SCALAR_STYLE;
    }
    if (emitter.canonical) {
        style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
    }
    if (emitter.simple_key_context && emitter.scalar_data.multiline) {
        style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
    }

    if (style == yaml_PLAIN_SCALAR_STYLE) {
        if (emitter.flow_level > 0 && !emitter.scalar_data.flow_plain_allowed || emitter.flow_level == 0 && !emitter.scalar_data.block_plain_allowed) {
            style = yaml_SINGLE_QUOTED_SCALAR_STYLE;
        }
        if (len(emitter.scalar_data.value) == 0 && (emitter.flow_level > 0 || emitter.simple_key_context)) {
            style = yaml_SINGLE_QUOTED_SCALAR_STYLE;
        }
        if (no_tag && !@event.@implicit) {
            style = yaml_SINGLE_QUOTED_SCALAR_STYLE;
        }
    }
    if (style == yaml_SINGLE_QUOTED_SCALAR_STYLE) {
        if (!emitter.scalar_data.single_quoted_allowed) {
            style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
        }
    }
    if (style == yaml_LITERAL_SCALAR_STYLE || style == yaml_FOLDED_SCALAR_STYLE) {
        if (!emitter.scalar_data.block_allowed || emitter.flow_level > 0 || emitter.simple_key_context) {
            style = yaml_DOUBLE_QUOTED_SCALAR_STYLE;
        }
    }

    if (no_tag && !@event.quoted_implicit && style != yaml_PLAIN_SCALAR_STYLE) {
        emitter.tag_data.handle = [(byte)'!'];
    }
    emitter.scalar_data.style = style;
    return true;
}

internal static bool yaml_emitter_process_anchor(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.anchor_data.anchor == nil) {
        return true;
    }
    var c = slice<byte>([(byte)'&']);
    if (emitter.anchor_data.alias) {
        c[0] = (byte)'*';
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, c, true, false, false)) {
        return false;
    }
    return yaml_emitter_write_anchor(Ꮡemitter, emitter.anchor_data.anchor);
}

internal static bool yaml_emitter_process_tag(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(emitter.tag_data.handle) == 0 && len(emitter.tag_data.suffix) == 0) {
        return true;
    }
    if (len(emitter.tag_data.handle) > 0) {
        if (!yaml_emitter_write_tag_handle(Ꮡemitter, emitter.tag_data.handle)) {
            return false;
        }
        if (len(emitter.tag_data.suffix) > 0) {
            if (!yaml_emitter_write_tag_content(Ꮡemitter, emitter.tag_data.suffix, false)) {
                return false;
            }
        }
    } else {
        if (!yaml_emitter_write_indicator(Ꮡemitter, slice<byte>("!<"u8), true, false, false)) {
            return false;
        }
        if (!yaml_emitter_write_tag_content(Ꮡemitter, emitter.tag_data.suffix, false)) {
            return false;
        }
        if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'>'], false, false, false)) {
            return false;
        }
    }
    return true;
}

internal static bool yaml_emitter_process_scalar(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    switch (emitter.scalar_data.style) {
    case var ᴛ when ᴛ == yaml_PLAIN_SCALAR_STYLE: {
        return yaml_emitter_write_plain_scalar(Ꮡemitter, emitter.scalar_data.value, !emitter.simple_key_context);
    }
    case var ᴛ when ᴛ == yaml_SINGLE_QUOTED_SCALAR_STYLE: {
        return yaml_emitter_write_single_quoted_scalar(Ꮡemitter, emitter.scalar_data.value, !emitter.simple_key_context);
    }
    case var ᴛ when ᴛ == yaml_DOUBLE_QUOTED_SCALAR_STYLE: {
        return yaml_emitter_write_double_quoted_scalar(Ꮡemitter, emitter.scalar_data.value, !emitter.simple_key_context);
    }
    case var ᴛ when ᴛ == yaml_LITERAL_SCALAR_STYLE: {
        return yaml_emitter_write_literal_scalar(Ꮡemitter, emitter.scalar_data.value);
    }
    case var ᴛ when ᴛ == yaml_FOLDED_SCALAR_STYLE: {
        return yaml_emitter_write_folded_scalar(Ꮡemitter, emitter.scalar_data.value);
    }}

    throw panic("unknown scalar style");
}

internal static bool yaml_emitter_process_head_comment(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(emitter.tail_comment) > 0) {
        if (!yaml_emitter_write_indent(Ꮡemitter)) {
            return false;
        }
        if (!yaml_emitter_write_comment(Ꮡemitter, emitter.tail_comment)) {
            return false;
        }
        emitter.tail_comment = emitter.tail_comment[..0];
        emitter.foot_indent = emitter.indent;
        if (emitter.foot_indent < 0) {
            emitter.foot_indent = 0;
        }
    }

    if (len(emitter.head_comment) == 0) {
        return true;
    }
    if (!yaml_emitter_write_indent(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_write_comment(Ꮡemitter, emitter.head_comment)) {
        return false;
    }
    emitter.head_comment = emitter.head_comment[..0];
    return true;
}

internal static bool yaml_emitter_process_line_comment_linebreak(ж<yaml_emitter_t> Ꮡemitter, bool linebreak) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(emitter.line_comment) == 0) {
        if (linebreak && !put_break(Ꮡemitter)) {
            return false;
        }
        return true;
    }
    if (!emitter.whitespace) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }
    if (!yaml_emitter_write_comment(Ꮡemitter, emitter.line_comment)) {
        return false;
    }
    emitter.line_comment = emitter.line_comment[..0];
    return true;
}

internal static bool yaml_emitter_process_foot_comment(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(emitter.foot_comment) == 0) {
        return true;
    }
    if (!yaml_emitter_write_indent(Ꮡemitter)) {
        return false;
    }
    if (!yaml_emitter_write_comment(Ꮡemitter, emitter.foot_comment)) {
        return false;
    }
    emitter.foot_comment = emitter.foot_comment[..0];
    emitter.foot_indent = emitter.indent;
    if (emitter.foot_indent < 0) {
        emitter.foot_indent = 0;
    }
    return true;
}

internal static bool yaml_emitter_analyze_version_directive(ref yaml_emitter_t emitter, ref yaml_version_directive_t version_directive) {
    if (version_directive.major != 1 || version_directive.minor != 1) {
        return yaml_emitter_set_emitter_error(ref emitter, "incompatible %YAML directive");
    }
    return true;
}

internal static bool yaml_emitter_analyze_tag_directive(ref yaml_emitter_t emitter, ref yaml_tag_directive_t tag_directive) {
    var handle = tag_directive.handle;
    var prefix = tag_directive.prefix;
    if (len(handle) == 0) {
        return yaml_emitter_set_emitter_error(ref emitter, "tag handle must not be empty");
    }
    if (handle[0] != '!') {
        return yaml_emitter_set_emitter_error(ref emitter, "tag handle must start with '!'");
    }
    if (handle[len(handle) - 1] != '!') {
        return yaml_emitter_set_emitter_error(ref emitter, "tag handle must end with '!'");
    }
    for (nint i = 1; i < len(handle) - 1; i += width(handle[i])) {
        if (!is_alpha(handle, i)) {
            return yaml_emitter_set_emitter_error(ref emitter, "tag handle must contain alphanumerical characters only");
        }
    }
    if (len(prefix) == 0) {
        return yaml_emitter_set_emitter_error(ref emitter, "tag prefix must not be empty");
    }
    return true;
}

internal static bool yaml_emitter_analyze_anchor(ref yaml_emitter_t emitter, slice<byte> anchor, bool alias) {
    if (len(anchor) == 0) {
        @string problem = "anchor value must not be empty";
        if (alias) {
            problem = "alias value must not be empty";
        }
        return yaml_emitter_set_emitter_error(ref emitter, problem);
    }
    for (nint i = 0; i < len(anchor); i += width(anchor[i])) {
        if (!is_alpha(anchor, i)) {
            @string problem = "anchor value must contain alphanumerical characters only";
            if (alias) {
                problem = "alias value must contain alphanumerical characters only";
            }
            return yaml_emitter_set_emitter_error(ref emitter, problem);
        }
    }
    emitter.anchor_data.anchor = anchor;
    emitter.anchor_data.alias = alias;
    return true;
}

internal static bool yaml_emitter_analyze_tag(ж<yaml_emitter_t> Ꮡemitter, slice<byte> tag) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(tag) == 0) {
        return yaml_emitter_set_emitter_error(ref (Ꮡemitter).DerefOrNull(), "tag value must not be empty");
    }
    for (nint i = 0; i < len(emitter.tag_directives); i++) {
        var tag_directive = Ꮡ(emitter.tag_directives, i);
        if (bytes.HasPrefix(tag, tag_directive.prefix)) {
            emitter.tag_data.handle = tag_directive.handle;
            emitter.tag_data.suffix = tag.slice(len(tag_directive.prefix));
            return true;
        }
    }
    emitter.tag_data.suffix = tag;
    return true;
}

internal static bool yaml_emitter_analyze_scalar(ref yaml_emitter_t emitter, slice<byte> value) {
    bool block_indicators = false;
    bool flow_indicators = false;
    bool line_breaks = false;
    bool special_characters = false;
    bool tab_characters = false;
    bool leading_space = false;
    bool leading_break = false;
    bool trailing_space = false;
    bool trailing_break = false;
    bool break_space = false;
    bool space_break = false;
    bool preceded_by_whitespace = false;
    bool followed_by_whitespace = false;
    bool previous_space = false;
    bool previous_break = false;

    emitter.scalar_data.value = value;

    if (len(value) == 0) {
        emitter.scalar_data.multiline = false;
        emitter.scalar_data.flow_plain_allowed = false;
        emitter.scalar_data.block_plain_allowed = true;
        emitter.scalar_data.single_quoted_allowed = true;
        emitter.scalar_data.block_allowed = false;
        return true;
    }

    if (len(value) >= 3 && ((value[0] == '-' && value[1] == '-' && value[2] == '-') || (value[0] == '.' && value[1] == '.' && value[2] == '.'))) {
        block_indicators = true;
        flow_indicators = true;
    }

    preceded_by_whitespace = true;
    for ((nint i, nint w) = (0, 0); i < len(value); i += w) {
        w = width(value[i]);
        followed_by_whitespace = i + w >= len(value) || is_blank(value, i + w);

        if (i == 0) {
            switch (value[i]) {
            case (byte)'#' or (byte)',' or (byte)'[' or (byte)']' or (byte)'{' or (byte)'}' or (byte)'&' or (byte)'*' or (byte)'!' or (byte)'|' or (byte)'>' or (byte)'\'' or (byte)'"' or (byte)'%' or (byte)'@' or (byte)'`': {
                flow_indicators = true;
                block_indicators = true;
                break;
            }
            case (byte)'?' or (byte)':': {
                flow_indicators = true;
                if (followed_by_whitespace) {
                    block_indicators = true;
                }
                break;
            }
            case (byte)'-': {
                if (followed_by_whitespace) {
                    flow_indicators = true;
                    block_indicators = true;
                }
                break;
            }}

        } else {
            switch (value[i]) {
            case (byte)',' or (byte)'?' or (byte)'[' or (byte)']' or (byte)'{' or (byte)'}': {
                flow_indicators = true;
                break;
            }
            case (byte)':': {
                flow_indicators = true;
                if (followed_by_whitespace) {
                    block_indicators = true;
                }
                break;
            }
            case (byte)'#': {
                if (preceded_by_whitespace) {
                    flow_indicators = true;
                    block_indicators = true;
                }
                break;
            }}

        }

        if (value[i] == '\t') {
            tab_characters = true;
        } else if (!is_printable(value, i) || !is_ascii(value, i) && !emitter.unicode) {
            special_characters = true;
        }
        if (is_space(value, i)) {
            if (i == 0) {
                leading_space = true;
            }
            if (i + width(value[i]) == len(value)) {
                trailing_space = true;
            }
            if (previous_break) {
                break_space = true;
            }
            previous_space = true;
            previous_break = false;
        } else if (is_break(value, i)) {
            line_breaks = true;
            if (i == 0) {
                leading_break = true;
            }
            if (i + width(value[i]) == len(value)) {
                trailing_break = true;
            }
            if (previous_space) {
                space_break = true;
            }
            previous_space = false;
            previous_break = true;
        } else {
            previous_space = false;
            previous_break = false;
        }

        preceded_by_whitespace = is_blankz(value, i);
    }

    emitter.scalar_data.multiline = line_breaks;
    emitter.scalar_data.flow_plain_allowed = true;
    emitter.scalar_data.block_plain_allowed = true;
    emitter.scalar_data.single_quoted_allowed = true;
    emitter.scalar_data.block_allowed = true;

    if (leading_space || leading_break || trailing_space || trailing_break) {
        emitter.scalar_data.flow_plain_allowed = false;
        emitter.scalar_data.block_plain_allowed = false;
    }
    if (trailing_space) {
        emitter.scalar_data.block_allowed = false;
    }
    if (break_space) {
        emitter.scalar_data.flow_plain_allowed = false;
        emitter.scalar_data.block_plain_allowed = false;
        emitter.scalar_data.single_quoted_allowed = false;
    }
    if (space_break || tab_characters || special_characters) {
        emitter.scalar_data.flow_plain_allowed = false;
        emitter.scalar_data.block_plain_allowed = false;
        emitter.scalar_data.single_quoted_allowed = false;
    }
    if (space_break || special_characters) {
        emitter.scalar_data.block_allowed = false;
    }
    if (line_breaks) {
        emitter.scalar_data.flow_plain_allowed = false;
        emitter.scalar_data.block_plain_allowed = false;
    }
    if (flow_indicators) {
        emitter.scalar_data.flow_plain_allowed = false;
    }
    if (block_indicators) {
        emitter.scalar_data.block_plain_allowed = false;
    }
    return true;
}

internal static bool yaml_emitter_analyze_event(ж<yaml_emitter_t> Ꮡemitter, ref yaml_event_t @event) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    emitter.anchor_data.anchor = default;
    emitter.tag_data.handle = default;
    emitter.tag_data.suffix = default;
    emitter.scalar_data.value = default;

    if (len(@event.head_comment) > 0) {
        emitter.head_comment = @event.head_comment;
    }
    if (len(@event.line_comment) > 0) {
        emitter.line_comment = @event.line_comment;
    }
    if (len(@event.foot_comment) > 0) {
        emitter.foot_comment = @event.foot_comment;
    }
    if (len(@event.tail_comment) > 0) {
        emitter.tail_comment = @event.tail_comment;
    }

    switch (@event.typ) {
    case var ᴛ when ᴛ == yaml_ALIAS_EVENT: {
        if (!yaml_emitter_analyze_anchor(ref (Ꮡemitter).DerefOrNull(), @event.anchor, true)) {
            return false;
        }
        break;
    }
    case var ᴛ when ᴛ == yaml_SCALAR_EVENT: {
        if (len(@event.anchor) > 0) {
            if (!yaml_emitter_analyze_anchor(ref (Ꮡemitter).DerefOrNull(), @event.anchor, false)) {
                return false;
            }
        }
        if (len(@event.tag) > 0 && (emitter.canonical || (!@event.@implicit && !@event.quoted_implicit))) {
            if (!yaml_emitter_analyze_tag(Ꮡemitter, @event.tag)) {
                return false;
            }
        }
        if (!yaml_emitter_analyze_scalar(ref (Ꮡemitter).DerefOrNull(), @event.value)) {
            return false;
        }
        break;
    }
    case var ᴛ when ᴛ == yaml_SEQUENCE_START_EVENT: {
        if (len(@event.anchor) > 0) {
            if (!yaml_emitter_analyze_anchor(ref (Ꮡemitter).DerefOrNull(), @event.anchor, false)) {
                return false;
            }
        }
        if (len(@event.tag) > 0 && (emitter.canonical || !@event.@implicit)) {
            if (!yaml_emitter_analyze_tag(Ꮡemitter, @event.tag)) {
                return false;
            }
        }
        break;
    }
    case var ᴛ when ᴛ == yaml_MAPPING_START_EVENT: {
        if (len(@event.anchor) > 0) {
            if (!yaml_emitter_analyze_anchor(ref (Ꮡemitter).DerefOrNull(), @event.anchor, false)) {
                return false;
            }
        }
        if (len(@event.tag) > 0 && (emitter.canonical || !@event.@implicit)) {
            if (!yaml_emitter_analyze_tag(Ꮡemitter, @event.tag)) {
                return false;
            }
        }
        break;
    }}

    return true;
}

internal static bool yaml_emitter_write_bom(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!flush(Ꮡemitter)) {
        return false;
    }
    nint pos = emitter.buffer_pos;
    emitter.buffer[pos + 0] = (byte)'\xEF';
    emitter.buffer[pos + 1] = (byte)'\xBB';
    emitter.buffer[pos + 2] = (byte)'\xBF';
    emitter.buffer_pos += 3;
    return true;
}

internal static bool yaml_emitter_write_indent(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    nint indent = emitter.indent;
    if (indent < 0) {
        indent = 0;
    }
    if (!emitter.indention || emitter.column > indent || (emitter.column == indent && !emitter.whitespace)) {
        if (!put_break(Ꮡemitter)) {
            return false;
        }
    }
    if (emitter.foot_indent == indent) {
        if (!put_break(Ꮡemitter)) {
            return false;
        }
    }
    while (emitter.column < indent) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }
    emitter.whitespace = true;
    emitter.space_above = false;
    emitter.foot_indent = -1;
    return true;
}

internal static bool yaml_emitter_write_indicator(ж<yaml_emitter_t> Ꮡemitter, slice<byte> indicator, bool need_whitespace, bool is_whitespace, bool is_indention) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (need_whitespace && !emitter.whitespace) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }
    if (!write_all(Ꮡemitter, indicator)) {
        return false;
    }
    emitter.whitespace = is_whitespace;
    emitter.indention = (emitter.indention && is_indention);
    emitter.open_ended = false;
    return true;
}

internal static bool yaml_emitter_write_anchor(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!write_all(Ꮡemitter, value)) {
        return false;
    }
    emitter.whitespace = false;
    emitter.indention = false;
    return true;
}

internal static bool yaml_emitter_write_tag_handle(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!emitter.whitespace) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }
    if (!write_all(Ꮡemitter, value)) {
        return false;
    }
    emitter.whitespace = false;
    emitter.indention = false;
    return true;
}

internal static bool yaml_emitter_write_tag_content(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value, bool need_whitespace) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (need_whitespace && !emitter.whitespace) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }
    for (nint i = 0; i < len(value); ) {
        bool must_write = default;
        switch (value[i]) {
        case (byte)';' or (byte)'/' or (byte)'?' or (byte)':' or (byte)'@' or (byte)'&' or (byte)'=' or (byte)'+' or (byte)'$' or (byte)',' or (byte)'_' or (byte)'.' or (byte)'~' or (byte)'*' or (byte)'\'' or (byte)'(' or (byte)')' or (byte)'[' or (byte)']': {
            must_write = true;
            break;
        }
        default: {
            must_write = is_alpha(value, i);
            break;
        }}

        if (must_write) {
            if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
        } else {
            nint w = width(value[i]);
            for (nint k = 0; k < w; k++) {
                var octet = value[i];
                i++;
                if (!put(Ꮡemitter, (byte)'%')) {
                    return false;
                }

                var c = (byte)((octet >> 4));
                if (c < 10) {
                    c += (byte)'0';
                } else {
                    c += (byte)((rune)'A' - 10);
                }
                if (!put(Ꮡemitter, c)) {
                    return false;
                }

                c = (byte)(octet & 0x0f);
                if (c < 10) {
                    c += (byte)'0';
                } else {
                    c += (byte)((rune)'A' - 10);
                }
                if (!put(Ꮡemitter, c)) {
                    return false;
                }
            }
        }
    }
    emitter.whitespace = false;
    emitter.indention = false;
    return true;
}

internal static bool yaml_emitter_write_plain_scalar(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value, bool allow_breaks) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (len(value) > 0 && !emitter.whitespace) {
        if (!put(Ꮡemitter, (byte)' ')) {
            return false;
        }
    }

    var spaces = false;
    var breaks = false;
    for (nint i = 0; i < len(value); ) {
        if (is_space(value, i)) {
            if (allow_breaks && !spaces && emitter.column > emitter.best_width && !is_space(value, i + 1)) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
                var evalᴛ1 = width(value[i]);
                i += evalᴛ1;
            } else {
                if (!write(Ꮡemitter, value, ref i)) {
                    return false;
                }
            }
            spaces = true;
        } else if (is_break(value, i)) {
            if (!breaks && value[i] == '\n') {
                if (!put_break(Ꮡemitter)) {
                    return false;
                }
            }
            if (!write_break(Ꮡemitter, value, ref i)) {
                return false;
            }
            breaks = true;
        } else {
            if (breaks) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
            }
            if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
            emitter.indention = false;
            spaces = false;
            breaks = false;
        }
    }

    if (len(value) > 0) {
        emitter.whitespace = false;
    }
    emitter.indention = false;
    if (emitter.root_context) {
        emitter.open_ended = true;
    }

    return true;
}

internal static bool yaml_emitter_write_single_quoted_scalar(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value, bool allow_breaks) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'\''], true, false, false)) {
        return false;
    }

    var spaces = false;
    var breaks = false;
    for (nint i = 0; i < len(value); ) {
        if (is_space(value, i)) {
            if (allow_breaks && !spaces && emitter.column > emitter.best_width && i > 0 && i < len(value) - 1 && !is_space(value, i + 1)) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
                var evalᴛ1 = width(value[i]);
                i += evalᴛ1;
            } else {
                if (!write(Ꮡemitter, value, ref i)) {
                    return false;
                }
            }
            spaces = true;
        } else if (is_break(value, i)) {
            if (!breaks && value[i] == '\n') {
                if (!put_break(Ꮡemitter)) {
                    return false;
                }
            }
            if (!write_break(Ꮡemitter, value, ref i)) {
                return false;
            }
            breaks = true;
        } else {
            if (breaks) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
            }
            if (value[i] == '\'') {
                if (!put(Ꮡemitter, (byte)'\'')) {
                    return false;
                }
            }
            if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
            emitter.indention = false;
            spaces = false;
            breaks = false;
        }
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'\''], false, false, false)) {
        return false;
    }
    emitter.whitespace = false;
    emitter.indention = false;
    return true;
}

internal static bool yaml_emitter_write_double_quoted_scalar(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value, bool allow_breaks) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    var spaces = false;
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'"'], true, false, false)) {
        return false;
    }

    for (nint i = 0; i < len(value); ) {
        if (!is_printable(value, i) || (!emitter.unicode && !is_ascii(value, i)) || is_bom(value, i) || is_break(value, i) || value[i] == '"' || value[i] == '\\') {
            var octet = value[i];

            nint w = default;
            rune v = default;
            switch (ᐧ) {
            case {} when (byte)(octet & 0x80) == 0x00: {
                (w, v) = (1, (rune)((byte)(octet & 0x7F)));
                break;
            }
            case {} when (byte)(octet & 0xE0) == 0xC0: {
                (w, v) = (2, (rune)((byte)(octet & 0x1F)));
                break;
            }
            case {} when (byte)(octet & 0xF0) == 0xE0: {
                (w, v) = (3, (rune)((byte)(octet & 0x0F)));
                break;
            }
            case {} when (byte)(octet & 0xF8) == 0xF0: {
                (w, v) = (4, (rune)((byte)(octet & 0x07)));
                break;
            }}

            for (nint k = 1; k < w; k++) {
                octet = value[i + k];
                v = (v << 6) + ((rune)octet & 0x3F);
            }
            i += w;

            if (!put(Ꮡemitter, (byte)'\\')) {
                return false;
            }

            bool ok = default;
            switch (v) {
            case 0x00: {
                ok = put(Ꮡemitter, (byte)'0');
                break;
            }
            case 0x07: {
                ok = put(Ꮡemitter, (byte)'a');
                break;
            }
            case 0x08: {
                ok = put(Ꮡemitter, (byte)'b');
                break;
            }
            case 0x09: {
                ok = put(Ꮡemitter, (byte)'t');
                break;
            }
            case 0x0A: {
                ok = put(Ꮡemitter, (byte)'n');
                break;
            }
            case 0x0b: {
                ok = put(Ꮡemitter, (byte)'v');
                break;
            }
            case 0x0c: {
                ok = put(Ꮡemitter, (byte)'f');
                break;
            }
            case 0x0d: {
                ok = put(Ꮡemitter, (byte)'r');
                break;
            }
            case 0x1b: {
                ok = put(Ꮡemitter, (byte)'e');
                break;
            }
            case 0x22: {
                ok = put(Ꮡemitter, (byte)'"');
                break;
            }
            case 0x5c: {
                ok = put(Ꮡemitter, (byte)'\\');
                break;
            }
            case 0x85: {
                ok = put(Ꮡemitter, (byte)'N');
                break;
            }
            case 0xA0: {
                ok = put(Ꮡemitter, (byte)'_');
                break;
            }
            case 0x2028: {
                ok = put(Ꮡemitter, (byte)'L');
                break;
            }
            case 0x2029: {
                ok = put(Ꮡemitter, (byte)'P');
                break;
            }
            default: {
                if (v <= 0xFF) {
                    ok = put(Ꮡemitter, (byte)'x');
                    w = 2;
                } else if (v <= 0xFFFF) {
                    ok = put(Ꮡemitter, (byte)'u');
                    w = 4;
                } else {
                    ok = put(Ꮡemitter, (byte)'U');
                    w = 8;
                }
                for (nint k = (w - 1) * 4; ok && k >= 0; k -= 4) {
                    var digit = (byte)((v.Rsh((nuint)k)) & 0x0F);
                    if (digit < 10) {
                        ok = put(Ꮡemitter, (byte)(digit + '0'));
                    } else {
                        ok = put(Ꮡemitter, (byte)(digit + 'A' - 10));
                    }
                }
                break;
            }}

            if (!ok) {
                return false;
            }
            spaces = false;
        } else if (is_space(value, i)) {
            if (allow_breaks && !spaces && emitter.column > emitter.best_width && i > 0 && i < len(value) - 1) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
                if (is_space(value, i + 1)) {
                    if (!put(Ꮡemitter, (byte)'\\')) {
                        return false;
                    }
                }
                var evalᴛ1 = width(value[i]);
                i += evalᴛ1;
            } else if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
            spaces = true;
        } else {
            if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
            spaces = false;
        }
    }
    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'"'], false, false, false)) {
        return false;
    }
    emitter.whitespace = false;
    emitter.indention = false;
    return true;
}

internal static bool yaml_emitter_write_block_scalar_hints(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (is_space(value, 0) || is_break(value, 0)) {
        var indent_hint = slice<byte>([(byte)('0' + (byte)emitter.best_indent)]);
        if (!yaml_emitter_write_indicator(Ꮡemitter, indent_hint, false, false, false)) {
            return false;
        }
    }

    emitter.open_ended = false;

    array<byte> chomp_hint = new(1);
    if (len(value) == 0) {
        chomp_hint[0] = (byte)'-';
    } else {
        nint i = len(value) - 1;
        while ((byte)(value[i] & 0xC0) == 0x80) {
            i--;
        }
        if (!is_break(value, i)) {
            chomp_hint[0] = (byte)'-';
        } else if (i == 0) {
            chomp_hint[0] = (byte)'+';
            emitter.open_ended = true;
        } else {
            i--;
            while ((byte)(value[i] & 0xC0) == 0x80) {
                i--;
            }
            if (is_break(value, i)) {
                chomp_hint[0] = (byte)'+';
                emitter.open_ended = true;
            }
        }
    }
    if (chomp_hint[0] != 0) {
        if (!yaml_emitter_write_indicator(Ꮡemitter, chomp_hint[..], false, false, false)) {
            return false;
        }
    }
    return true;
}

internal static bool yaml_emitter_write_literal_scalar(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'|'], true, false, false)) {
        return false;
    }
    if (!yaml_emitter_write_block_scalar_hints(Ꮡemitter, value)) {
        return false;
    }
    if (!yaml_emitter_process_line_comment_linebreak(Ꮡemitter, true)) {
        return false;
    }
    emitter.whitespace = true;
    var breaks = true;
    for (nint i = 0; i < len(value); ) {
        if (is_break(value, i)) {
            if (!write_break(Ꮡemitter, value, ref i)) {
                return false;
            }
            breaks = true;
        } else {
            if (breaks) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
            }
            if (!write(Ꮡemitter, value, ref i)) {
                return false;
            }
            emitter.indention = false;
            breaks = false;
        }
    }

    return true;
}

internal static bool yaml_emitter_write_folded_scalar(ж<yaml_emitter_t> Ꮡemitter, slice<byte> value) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (!yaml_emitter_write_indicator(Ꮡemitter, [(byte)'>'], true, false, false)) {
        return false;
    }
    if (!yaml_emitter_write_block_scalar_hints(Ꮡemitter, value)) {
        return false;
    }
    if (!yaml_emitter_process_line_comment_linebreak(Ꮡemitter, true)) {
        return false;
    }

    emitter.whitespace = true;

    var breaks = true;
    var leading_spaces = true;
    for (nint i = 0; i < len(value); ) {
        if (is_break(value, i)) {
            if (!breaks && !leading_spaces && value[i] == '\n') {
                nint k = 0;
                while (is_break(value, k)) {
                    k += width(value[k]);
                }
                if (!is_blankz(value, k)) {
                    if (!put_break(Ꮡemitter)) {
                        return false;
                    }
                }
            }
            if (!write_break(Ꮡemitter, value, ref i)) {
                return false;
            }
            breaks = true;
        } else {
            if (breaks) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
                leading_spaces = is_blank(value, i);
            }
            if (!breaks && is_space(value, i) && !is_space(value, i + 1) && emitter.column > emitter.best_width) {
                if (!yaml_emitter_write_indent(Ꮡemitter)) {
                    return false;
                }
                var evalᴛ1 = width(value[i]);
                i += evalᴛ1;
            } else {
                if (!write(Ꮡemitter, value, ref i)) {
                    return false;
                }
            }
            emitter.indention = false;
            breaks = false;
        }
    }
    return true;
}

internal static bool yaml_emitter_write_comment(ж<yaml_emitter_t> Ꮡemitter, slice<byte> comment) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    var breaks = false;
    var pound = false;
    for (nint i = 0; i < len(comment); ) {
        if (is_break(comment, i)) {
            if (!write_break(Ꮡemitter, comment, ref i)) {
                return false;
            }
            breaks = true;
            pound = false;
        } else {
            if (breaks && !yaml_emitter_write_indent(Ꮡemitter)) {
                return false;
            }
            if (!pound) {
                if (comment[i] != '#' && (!put(Ꮡemitter, (byte)'#') || !put(Ꮡemitter, (byte)' '))) {
                    return false;
                }
                pound = true;
            }
            if (!write(Ꮡemitter, comment, ref i)) {
                return false;
            }
            emitter.indention = false;
            breaks = false;
        }
    }
    if (!breaks && !put_break(Ꮡemitter)) {
        return false;
    }

    emitter.whitespace = true;
    return true;
}

} // end yaml_package
