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

// Converted from Go source: "apic.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

using io = io_package;

partial class yaml_package {

internal static void yaml_insert_token(ref yaml_parser_t parser, nint pos, ref yaml_token_t token) {
    if (parser.tokens_head > 0 && len(parser.tokens) == cap(parser.tokens)) {
        if (parser.tokens_head != len(parser.tokens)) {
            copy(parser.tokens, parser.tokens.slice(parser.tokens_head));
        }
        parser.tokens = parser.tokens.slice(0, len(parser.tokens) - parser.tokens_head);
        parser.tokens_head = 0;
    }
    parser.tokens = append(parser.tokens, token);
    if (pos < 0) {
        return;
    }
    copy(parser.tokens.slice(parser.tokens_head + pos + 1), parser.tokens.slice(parser.tokens_head + pos));
    parser.tokens[parser.tokens_head + pos] = token;
}

internal static bool yaml_parser_initialize(ref yaml_parser_t parser) {
    parser = new yaml_parser_t(
        raw_buffer: new slice<byte>(0, input_raw_buffer_size),
        buffer: new slice<byte>(0, input_buffer_size)
    );
    return true;
}

internal static void yaml_parser_delete(ref yaml_parser_t parser) {
    parser = new yaml_parser_t();
}

internal static (nint n, error err) yaml_string_read_handler(ж<yaml_parser_t> Ꮡparser, slice<byte> buffer) {
    nint n = default;
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.input_pos == len(parser.input)) {
        return (0, io.EOF);
    }
    n = copy(buffer, parser.input.slice(parser.input_pos));
    parser.input_pos += n;
    return (n, default);
}

internal static partial (nint n, error err) yaml_reader_read_handler(ж<yaml_parser_t> Ꮡparser, slice<byte> buffer) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    return parser.input_reader.Read(buffer);
}

internal static void yaml_parser_set_input_string(ref yaml_parser_t parser, slice<byte> input) {
    if (parser.read_handler != nil) {
        throw panic("must set the input source only once");
    }
    parser.read_handler = yaml_string_read_handler;
    parser.input = input;
    parser.input_pos = 0;
}

internal static void yaml_parser_set_input_reader(ref yaml_parser_t parser, io.Reader r) {
    if (parser.read_handler != nil) {
        throw panic("must set the input source only once");
    }
    parser.read_handler = yaml_reader_read_handler;
    parser.input_reader = r;
}

internal static void yaml_parser_set_encoding(ref yaml_parser_t parser, yaml_encoding_t encoding) {
    if (parser.encoding != yaml_ANY_ENCODING) {
        throw panic("must set the encoding only once");
    }
    parser.encoding = encoding;
}

internal static void yaml_emitter_initialize(ref yaml_emitter_t emitter) {
    emitter = new yaml_emitter_t(
        buffer: new slice<byte>(output_buffer_size),
        raw_buffer: new slice<byte>(0, output_raw_buffer_size),
        states: new slice<yaml_emitter_state_t>(0, initial_stack_size),
        events: new slice<yaml_event_t>(0, initial_queue_size),
        best_width: -1
    );
}

internal static void yaml_emitter_delete(ref yaml_emitter_t emitter) {
    emitter = new yaml_emitter_t();
}

internal static error yaml_string_write_handler(ж<yaml_emitter_t> Ꮡemitter, slice<byte> buffer) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    emitter.output_buffer.ValueSlot = appendꓸꓸꓸ(emitter.output_buffer.ValueSlot, buffer);
    return default;
}

internal static partial error yaml_writer_write_handler(ж<yaml_emitter_t> Ꮡemitter, slice<byte> buffer) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    var (_, err) = emitter.output_writer.Write(buffer);
    return err;
}

internal static void yaml_emitter_set_output_string(ref yaml_emitter_t emitter, ж<slice<byte>> Ꮡoutput_buffer) {
    ref var output_buffer = ref Ꮡoutput_buffer.DerefOrNull();

    if (emitter.write_handler != nil) {
        throw panic("must set the output target only once");
    }
    emitter.write_handler = yaml_string_write_handler;
    emitter.output_buffer = Ꮡoutput_buffer;
}

internal static void yaml_emitter_set_output_writer(ref yaml_emitter_t emitter, io.Writer w) {
    if (emitter.write_handler != nil) {
        throw panic("must set the output target only once");
    }
    emitter.write_handler = yaml_writer_write_handler;
    emitter.output_writer = w;
}

internal static void yaml_emitter_set_encoding(ref yaml_emitter_t emitter, yaml_encoding_t encoding) {
    if (emitter.encoding != yaml_ANY_ENCODING) {
        throw panic("must set the output encoding only once");
    }
    emitter.encoding = encoding;
}

internal static void yaml_emitter_set_canonical(ref yaml_emitter_t emitter, bool canonical) {
    emitter.canonical = canonical;
}

internal static void yaml_emitter_set_indent(ref yaml_emitter_t emitter, nint indent) {
    if (indent < 2 || indent > 9) {
        indent = 2;
    }
    emitter.best_indent = indent;
}

internal static void yaml_emitter_set_width(ref yaml_emitter_t emitter, nint width) {
    if (width < 0) {
        width = -1;
    }
    emitter.best_width = width;
}

internal static void yaml_emitter_set_unicode(ref yaml_emitter_t emitter, bool unicode) {
    emitter.unicode = unicode;
}

internal static void yaml_emitter_set_break(ref yaml_emitter_t emitter, yaml_break_t line_break) {
    emitter.line_break = line_break;
}

internal static void yaml_stream_start_event_initialize(ref yaml_event_t @event, yaml_encoding_t encoding) {
    @event = new yaml_event_t(
        typ: yaml_STREAM_START_EVENT,
        encoding: encoding
    );
}

internal static void yaml_stream_end_event_initialize(ref yaml_event_t @event) {
    @event = new yaml_event_t(
        typ: yaml_STREAM_END_EVENT
    );
}

internal static void yaml_document_start_event_initialize(ref yaml_event_t @event, ж<yaml_version_directive_t> version_directive, slice<yaml_tag_directive_t> tag_directives, bool @implicit) {
    @event = new yaml_event_t(
        typ: yaml_DOCUMENT_START_EVENT,
        version_directive: version_directive,
        tag_directives: tag_directives,
        @implicit: @implicit
    );
}

internal static void yaml_document_end_event_initialize(ref yaml_event_t @event, bool @implicit) {
    @event = new yaml_event_t(
        typ: yaml_DOCUMENT_END_EVENT,
        @implicit: @implicit
    );
}

internal static bool yaml_alias_event_initialize(ref yaml_event_t @event, slice<byte> anchor) {
    @event = new yaml_event_t(
        typ: yaml_ALIAS_EVENT,
        anchor: anchor
    );
    return true;
}

internal static bool yaml_scalar_event_initialize(ref yaml_event_t @event, slice<byte> anchor, slice<byte> tag, slice<byte> value, bool plain_implicit, bool quoted_implicit, yaml_scalar_style_t style) {
    @event = new yaml_event_t(
        typ: yaml_SCALAR_EVENT,
        anchor: anchor,
        tag: tag,
        value: value,
        @implicit: plain_implicit,
        quoted_implicit: quoted_implicit,
        style: ((yaml_style_t)(int8)style)
    );
    return true;
}

internal static bool yaml_sequence_start_event_initialize(ref yaml_event_t @event, slice<byte> anchor, slice<byte> tag, bool @implicit, yaml_sequence_style_t style) {
    @event = new yaml_event_t(
        typ: yaml_SEQUENCE_START_EVENT,
        anchor: anchor,
        tag: tag,
        @implicit: @implicit,
        style: ((yaml_style_t)(int8)style)
    );
    return true;
}

internal static bool yaml_sequence_end_event_initialize(ref yaml_event_t @event) {
    @event = new yaml_event_t(
        typ: yaml_SEQUENCE_END_EVENT
    );
    return true;
}

internal static void yaml_mapping_start_event_initialize(ref yaml_event_t @event, slice<byte> anchor, slice<byte> tag, bool @implicit, yaml_mapping_style_t style) {
    @event = new yaml_event_t(
        typ: yaml_MAPPING_START_EVENT,
        anchor: anchor,
        tag: tag,
        @implicit: @implicit,
        style: ((yaml_style_t)(int8)style)
    );
}

internal static void yaml_mapping_end_event_initialize(ref yaml_event_t @event) {
    @event = new yaml_event_t(
        typ: yaml_MAPPING_END_EVENT
    );
}

internal static void yaml_event_delete(ref yaml_event_t @event) {
    @event = new yaml_event_t();
}

} // end yaml_package
