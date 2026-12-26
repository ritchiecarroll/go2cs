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

// Converted from Go source: "yamlh.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

using fmt = fmt_package;
using io = io_package;

partial class yaml_package {

partial struct yaml_version_directive_t {
    internal int8 major;
    internal int8 minor;
}

partial struct yaml_tag_directive_t {
    internal slice<byte> handle;
    internal slice<byte> prefix;
}

partial struct yaml_encoding_t /*num:nint*/;

internal static yaml_encoding_t yaml_ANY_ENCODING => /* iota */ 0;
internal static yaml_encoding_t yaml_UTF8_ENCODING => 1;
internal static yaml_encoding_t yaml_UTF16LE_ENCODING => 2;
internal static yaml_encoding_t yaml_UTF16BE_ENCODING => 3;

partial struct yaml_break_t /*num:nint*/;

internal static yaml_break_t yaml_ANY_BREAK => /* iota */ 0;
internal static yaml_break_t yaml_CR_BREAK => 1;
internal static yaml_break_t yaml_LN_BREAK => 2;
internal static yaml_break_t yaml_CRLN_BREAK => 3;

partial struct yaml_error_type_t /*num:nint*/;

internal static yaml_error_type_t yaml_NO_ERROR => /* iota */ 0;
internal static yaml_error_type_t yaml_MEMORY_ERROR => 1;
internal static yaml_error_type_t yaml_READER_ERROR => 2;
internal static yaml_error_type_t yaml_SCANNER_ERROR => 3;
internal static yaml_error_type_t yaml_PARSER_ERROR => 4;
internal static yaml_error_type_t yaml_COMPOSER_ERROR => 5;
internal static yaml_error_type_t yaml_WRITER_ERROR => 6;
internal static yaml_error_type_t yaml_EMITTER_ERROR => 7;

partial struct yaml_mark_t {
    internal nint index;
    internal nint line;
    internal nint column;
}

partial struct yaml_style_t /*num:int8*/;

partial struct yaml_scalar_style_t /*num:int8*/;

internal static yaml_scalar_style_t yaml_ANY_SCALAR_STYLE => 0;
internal static yaml_scalar_style_t yaml_PLAIN_SCALAR_STYLE => /* 1 << iota */ 2;
internal static yaml_scalar_style_t yaml_SINGLE_QUOTED_SCALAR_STYLE => 4;
internal static yaml_scalar_style_t yaml_DOUBLE_QUOTED_SCALAR_STYLE => 8;
internal static yaml_scalar_style_t yaml_LITERAL_SCALAR_STYLE => 16;
internal static yaml_scalar_style_t yaml_FOLDED_SCALAR_STYLE => 32;

partial struct yaml_sequence_style_t /*num:int8*/;

internal static yaml_sequence_style_t yaml_ANY_SEQUENCE_STYLE => /* iota */ 0;
internal static yaml_sequence_style_t yaml_BLOCK_SEQUENCE_STYLE => 1;
internal static yaml_sequence_style_t yaml_FLOW_SEQUENCE_STYLE => 2;

partial struct yaml_mapping_style_t /*num:int8*/;

internal static yaml_mapping_style_t yaml_ANY_MAPPING_STYLE => /* iota */ 0;
internal static yaml_mapping_style_t yaml_BLOCK_MAPPING_STYLE => 1;
internal static yaml_mapping_style_t yaml_FLOW_MAPPING_STYLE => 2;

partial struct yaml_token_type_t /*num:nint*/;

internal static yaml_token_type_t yaml_NO_TOKEN => /* iota */ 0;
internal static yaml_token_type_t yaml_STREAM_START_TOKEN => 1;
internal static yaml_token_type_t yaml_STREAM_END_TOKEN => 2;
internal static yaml_token_type_t yaml_VERSION_DIRECTIVE_TOKEN => 3;
internal static yaml_token_type_t yaml_TAG_DIRECTIVE_TOKEN => 4;
internal static yaml_token_type_t yaml_DOCUMENT_START_TOKEN => 5;
internal static yaml_token_type_t yaml_DOCUMENT_END_TOKEN => 6;
internal static yaml_token_type_t yaml_BLOCK_SEQUENCE_START_TOKEN => 7;
internal static yaml_token_type_t yaml_BLOCK_MAPPING_START_TOKEN => 8;
internal static yaml_token_type_t yaml_BLOCK_END_TOKEN => 9;
internal static yaml_token_type_t yaml_FLOW_SEQUENCE_START_TOKEN => 10;
internal static yaml_token_type_t yaml_FLOW_SEQUENCE_END_TOKEN => 11;
internal static yaml_token_type_t yaml_FLOW_MAPPING_START_TOKEN => 12;
internal static yaml_token_type_t yaml_FLOW_MAPPING_END_TOKEN => 13;
internal static yaml_token_type_t yaml_BLOCK_ENTRY_TOKEN => 14;
internal static yaml_token_type_t yaml_FLOW_ENTRY_TOKEN => 15;
internal static yaml_token_type_t yaml_KEY_TOKEN => 16;
internal static yaml_token_type_t yaml_VALUE_TOKEN => 17;
internal static yaml_token_type_t yaml_ALIAS_TOKEN => 18;
internal static yaml_token_type_t yaml_ANCHOR_TOKEN => 19;
internal static yaml_token_type_t yaml_TAG_TOKEN => 20;
internal static yaml_token_type_t yaml_SCALAR_TOKEN => 21;

internal static @string String⁔(/*this*/ yaml_token_type_t tt) {
    switch (tt) {
    case var ᴛ when ᴛ == yaml_NO_TOKEN: {
        return "yaml_NO_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_STREAM_START_TOKEN: {
        return "yaml_STREAM_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_STREAM_END_TOKEN: {
        return "yaml_STREAM_END_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_VERSION_DIRECTIVE_TOKEN: {
        return "yaml_VERSION_DIRECTIVE_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_TAG_DIRECTIVE_TOKEN: {
        return "yaml_TAG_DIRECTIVE_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_DOCUMENT_START_TOKEN: {
        return "yaml_DOCUMENT_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_DOCUMENT_END_TOKEN: {
        return "yaml_DOCUMENT_END_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_BLOCK_SEQUENCE_START_TOKEN: {
        return "yaml_BLOCK_SEQUENCE_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_BLOCK_MAPPING_START_TOKEN: {
        return "yaml_BLOCK_MAPPING_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_BLOCK_END_TOKEN: {
        return "yaml_BLOCK_END_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_FLOW_SEQUENCE_START_TOKEN: {
        return "yaml_FLOW_SEQUENCE_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_FLOW_SEQUENCE_END_TOKEN: {
        return "yaml_FLOW_SEQUENCE_END_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_FLOW_MAPPING_START_TOKEN: {
        return "yaml_FLOW_MAPPING_START_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_FLOW_MAPPING_END_TOKEN: {
        return "yaml_FLOW_MAPPING_END_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_BLOCK_ENTRY_TOKEN: {
        return "yaml_BLOCK_ENTRY_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_FLOW_ENTRY_TOKEN: {
        return "yaml_FLOW_ENTRY_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_KEY_TOKEN: {
        return "yaml_KEY_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_VALUE_TOKEN: {
        return "yaml_VALUE_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_ALIAS_TOKEN: {
        return "yaml_ALIAS_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_ANCHOR_TOKEN: {
        return "yaml_ANCHOR_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_TAG_TOKEN: {
        return "yaml_TAG_TOKEN";
    }
    case var ᴛ when ᴛ == yaml_SCALAR_TOKEN: {
        return "yaml_SCALAR_TOKEN";
    }}

    return "<unknown token>";
}

partial struct yaml_token_t {
    internal yaml_token_type_t typ;
    internal yaml_mark_t start_mark, end_mark;
    internal yaml_encoding_t encoding;
    internal slice<byte> value;
    internal slice<byte> suffix;
    internal slice<byte> prefix;
    internal yaml_scalar_style_t style;
    internal int8 major, minor;
}

partial struct yaml_event_type_t /*num:int8*/;

internal static yaml_event_type_t yaml_NO_EVENT => /* iota */ 0;
internal static yaml_event_type_t yaml_STREAM_START_EVENT => 1;
internal static yaml_event_type_t yaml_STREAM_END_EVENT => 2;
internal static yaml_event_type_t yaml_DOCUMENT_START_EVENT => 3;
internal static yaml_event_type_t yaml_DOCUMENT_END_EVENT => 4;
internal static yaml_event_type_t yaml_ALIAS_EVENT => 5;
internal static yaml_event_type_t yaml_SCALAR_EVENT => 6;
internal static yaml_event_type_t yaml_SEQUENCE_START_EVENT => 7;
internal static yaml_event_type_t yaml_SEQUENCE_END_EVENT => 8;
internal static yaml_event_type_t yaml_MAPPING_START_EVENT => 9;
internal static yaml_event_type_t yaml_MAPPING_END_EVENT => 10;
internal static yaml_event_type_t yaml_TAIL_COMMENT_EVENT => 11;

[GoLazy] partial class lazyᴛeventStrings { internal static slice<@string> eventStrings = new golib.SparseArray<@string>{
    [yaml_NO_EVENT] = "none",
    [yaml_STREAM_START_EVENT] = "stream start",
    [yaml_STREAM_END_EVENT] = "stream end",
    [yaml_DOCUMENT_START_EVENT] = "document start",
    [yaml_DOCUMENT_END_EVENT] = "document end",
    [yaml_ALIAS_EVENT] = "alias",
    [yaml_SCALAR_EVENT] = "scalar",
    [yaml_SEQUENCE_START_EVENT] = "sequence start",
    [yaml_SEQUENCE_END_EVENT] = "sequence end",
    [yaml_MAPPING_START_EVENT] = "mapping start",
    [yaml_MAPPING_END_EVENT] = "mapping end",
    [yaml_TAIL_COMMENT_EVENT] = "tail comment"
}.slice(); }

internal static @string String⁔(/*this*/ yaml_event_type_t e) {
    if (e < 0 || (nint)e >= len(eventStrings)) {
        return fmt.Sprintf("unknown event %d"u8, e);
    }
    return eventStrings[e];
}

partial struct yaml_event_t {
    internal yaml_event_type_t typ;
    internal yaml_mark_t start_mark, end_mark;
    internal yaml_encoding_t encoding;
    internal ж<yaml_version_directive_t> version_directive;
    internal slice<yaml_tag_directive_t> tag_directives;
    internal slice<byte> head_comment;
    internal slice<byte> line_comment;
    internal slice<byte> foot_comment;
    internal slice<byte> tail_comment;
    internal slice<byte> anchor;
    internal slice<byte> tag;
    internal slice<byte> value;
    internal bool @implicit;
    internal bool quoted_implicit;
    internal yaml_style_t style;
}

internal static yaml_scalar_style_t scalar_style⁔(/*this*/ ref yaml_event_t e) { return (yaml_scalar_style_t)(int8)e.style; }
internal static yaml_sequence_style_t sequence_style⁔(/*this*/ ref yaml_event_t e) { return (yaml_sequence_style_t)(int8)e.style; }
internal static yaml_mapping_style_t mapping_style⁔(/*this*/ ref yaml_event_t e) { return (yaml_mapping_style_t)(int8)e.style; }

internal static readonly @string yaml_NULL_TAG = "tag:yaml.org,2002:null"u8;
internal static readonly @string yaml_BOOL_TAG = "tag:yaml.org,2002:bool"u8;
internal static readonly @string yaml_STR_TAG = "tag:yaml.org,2002:str"u8;
internal static readonly @string yaml_INT_TAG = "tag:yaml.org,2002:int"u8;
internal static readonly @string yaml_FLOAT_TAG = "tag:yaml.org,2002:float"u8;
internal static readonly @string yaml_TIMESTAMP_TAG = "tag:yaml.org,2002:timestamp"u8;
internal static readonly @string yaml_SEQ_TAG = "tag:yaml.org,2002:seq"u8;
internal static readonly @string yaml_MAP_TAG = "tag:yaml.org,2002:map"u8;
internal static readonly @string yaml_BINARY_TAG = "tag:yaml.org,2002:binary"u8;
internal static readonly @string yaml_MERGE_TAG = "tag:yaml.org,2002:merge"u8;
internal static readonly @string yaml_DEFAULT_SCALAR_TAG = "tag:yaml.org,2002:str";
internal static readonly @string yaml_DEFAULT_SEQUENCE_TAG = "tag:yaml.org,2002:seq";
internal static readonly @string yaml_DEFAULT_MAPPING_TAG = "tag:yaml.org,2002:map";

partial struct yaml_node_type_t /*num:nint*/;

internal static yaml_node_type_t yaml_NO_NODE => /* iota */ 0;
internal static yaml_node_type_t yaml_SCALAR_NODE => 1;
internal static yaml_node_type_t yaml_SEQUENCE_NODE => 2;
internal static yaml_node_type_t yaml_MAPPING_NODE => 3;

partial struct yaml_node_item_t /*num:nint*/;

partial struct yaml_node_pair_t {
    internal nint key;
    internal nint value;
}

partial struct yaml_node_t_scalar /*dyn*/ {
    internal slice<byte> value;
    internal nint length;
    internal yaml_scalar_style_t style;
}

partial struct yaml_node_t_sequence /*dyn*/ {
    internal slice<yaml_node_item_t> items_data;
    internal yaml_sequence_style_t style;
}

partial struct yaml_node_t_mapping /*dyn*/ {
    internal slice<yaml_node_pair_t> pairs_data;
    internal ж<yaml_node_pair_t> pairs_start;
    internal ж<yaml_node_pair_t> pairs_end;
    internal ж<yaml_node_pair_t> pairs_top;
    internal yaml_mapping_style_t style;
}

partial struct yaml_node_t {
    internal yaml_node_type_t typ;
    internal slice<byte> tag;
    internal yaml_node_t_scalar scalar;
    internal yaml_node_t_sequence sequence;
    internal yaml_node_t_mapping mapping;
    internal yaml_mark_t start_mark;
    internal yaml_mark_t end_mark;
}

partial struct yaml_document_t {
    internal slice<yaml_node_t> nodes;
    internal ж<yaml_version_directive_t> version_directive;
    internal slice<yaml_tag_directive_t> tag_directives_data;
    internal nint tag_directives_start;
    internal nint tag_directives_end;
    internal nint start_implicit;
    internal nint end_implicit;
    internal yaml_mark_t start_mark, end_mark;
}

internal delegate (nint n, error err) yaml_read_handler_t(ж<yaml_parser_t> parser, slice<byte> buffer);

partial struct yaml_simple_key_t {
    internal bool possible;
    internal bool @required;
    internal nint token_number;
    internal yaml_mark_t mark;
}

partial struct yaml_parser_state_t /*num:nint*/;

internal static yaml_parser_state_t yaml_PARSE_STREAM_START_STATE => /* iota */ 0;
internal static yaml_parser_state_t yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE => 1;
internal static yaml_parser_state_t yaml_PARSE_DOCUMENT_START_STATE => 2;
internal static yaml_parser_state_t yaml_PARSE_DOCUMENT_CONTENT_STATE => 3;
internal static yaml_parser_state_t yaml_PARSE_DOCUMENT_END_STATE => 4;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_NODE_STATE => 5;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE => 6;
internal static yaml_parser_state_t yaml_PARSE_FLOW_NODE_STATE => 7;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE => 8;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE => 9;
internal static yaml_parser_state_t yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE => 10;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE => 11;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_MAPPING_KEY_STATE => 12;
internal static yaml_parser_state_t yaml_PARSE_BLOCK_MAPPING_VALUE_STATE => 13;
internal static yaml_parser_state_t yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE => 14;
internal static yaml_parser_state_t yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE => 15;
internal static yaml_parser_state_t yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE => 16;
internal static yaml_parser_state_t yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE => 17;
internal static yaml_parser_state_t yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE => 18;
internal static yaml_parser_state_t yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE => 19;
internal static yaml_parser_state_t yaml_PARSE_FLOW_MAPPING_KEY_STATE => 20;
internal static yaml_parser_state_t yaml_PARSE_FLOW_MAPPING_VALUE_STATE => 21;
internal static yaml_parser_state_t yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE => 22;
internal static yaml_parser_state_t yaml_PARSE_END_STATE => 23;

internal static @string String⁔(/*this*/ yaml_parser_state_t ps) {
    switch (ps) {
    case var ᴛ when ᴛ == yaml_PARSE_STREAM_START_STATE: {
        return "yaml_PARSE_STREAM_START_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE: {
        return "yaml_PARSE_IMPLICIT_DOCUMENT_START_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_START_STATE: {
        return "yaml_PARSE_DOCUMENT_START_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_CONTENT_STATE: {
        return "yaml_PARSE_DOCUMENT_CONTENT_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_DOCUMENT_END_STATE: {
        return "yaml_PARSE_DOCUMENT_END_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_NODE_STATE: {
        return "yaml_PARSE_BLOCK_NODE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE: {
        return "yaml_PARSE_BLOCK_NODE_OR_INDENTLESS_SEQUENCE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_NODE_STATE: {
        return "yaml_PARSE_FLOW_NODE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE: {
        return "yaml_PARSE_BLOCK_SEQUENCE_FIRST_ENTRY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE: {
        return "yaml_PARSE_BLOCK_SEQUENCE_ENTRY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE: {
        return "yaml_PARSE_INDENTLESS_SEQUENCE_ENTRY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE: {
        return "yaml_PARSE_BLOCK_MAPPING_FIRST_KEY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_KEY_STATE: {
        return "yaml_PARSE_BLOCK_MAPPING_KEY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_BLOCK_MAPPING_VALUE_STATE: {
        return "yaml_PARSE_BLOCK_MAPPING_VALUE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE: {
        return "yaml_PARSE_FLOW_SEQUENCE_FIRST_ENTRY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE: {
        return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE: {
        return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_KEY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE: {
        return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_VALUE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE: {
        return "yaml_PARSE_FLOW_SEQUENCE_ENTRY_MAPPING_END_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE: {
        return "yaml_PARSE_FLOW_MAPPING_FIRST_KEY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_KEY_STATE: {
        return "yaml_PARSE_FLOW_MAPPING_KEY_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_VALUE_STATE: {
        return "yaml_PARSE_FLOW_MAPPING_VALUE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE: {
        return "yaml_PARSE_FLOW_MAPPING_EMPTY_VALUE_STATE";
    }
    case var ᴛ when ᴛ == yaml_PARSE_END_STATE: {
        return "yaml_PARSE_END_STATE";
    }}

    return "<unknown parser state>";
}

partial struct yaml_alias_data_t {
    internal slice<byte> anchor;
    internal nint index;
    internal yaml_mark_t mark;
}

partial struct yaml_parser_t {
    internal yaml_error_type_t error;
    internal @string problem;
    internal nint problem_offset;
    internal nint problem_value;
    internal yaml_mark_t problem_mark;
    internal @string context;
    internal yaml_mark_t context_mark;
    internal yaml_read_handler_t read_handler;
    internal io.Reader input_reader;
    internal slice<byte> input;
    internal nint input_pos;
    internal bool eof;
    internal slice<byte> buffer;
    internal nint buffer_pos;
    internal nint unread;
    internal nint newlines;
    internal slice<byte> raw_buffer;
    internal nint raw_buffer_pos;
    internal yaml_encoding_t encoding;
    internal nint offset;
    internal yaml_mark_t mark;
    internal slice<byte> head_comment;
    internal slice<byte> line_comment;
    internal slice<byte> foot_comment;
    internal slice<byte> tail_comment;
    internal slice<byte> stem_comment;
    internal slice<yaml_comment_t> comments;
    internal nint comments_head;
    internal bool stream_start_produced;
    internal bool stream_end_produced;
    internal nint flow_level;
    internal slice<yaml_token_t> tokens;
    internal nint tokens_head;
    internal nint tokens_parsed;
    internal bool token_available;
    internal nint indent;
    internal slice<nint> indents;
    internal bool simple_key_allowed;
    internal slice<yaml_simple_key_t> simple_keys;
    internal map<nint, nint> simple_keys_by_tok;
    internal yaml_parser_state_t state;
    internal slice<yaml_parser_state_t> states;
    internal slice<yaml_mark_t> marks;
    internal slice<yaml_tag_directive_t> tag_directives;
    internal slice<yaml_alias_data_t> aliases;
    internal ж<yaml_document_t> document;
}

partial struct yaml_comment_t {
    internal yaml_mark_t scan_mark;
    internal yaml_mark_t token_mark;
    internal yaml_mark_t start_mark;
    internal yaml_mark_t end_mark;
    internal slice<byte> head;
    internal slice<byte> line;
    internal slice<byte> foot;
}

internal delegate error yaml_write_handler_t(ж<yaml_emitter_t> emitter, slice<byte> buffer);

partial struct yaml_emitter_state_t /*num:nint*/;

internal static yaml_emitter_state_t yaml_EMIT_STREAM_START_STATE => /* iota */ 0;
internal static yaml_emitter_state_t yaml_EMIT_FIRST_DOCUMENT_START_STATE => 1;
internal static yaml_emitter_state_t yaml_EMIT_DOCUMENT_START_STATE => 2;
internal static yaml_emitter_state_t yaml_EMIT_DOCUMENT_CONTENT_STATE => 3;
internal static yaml_emitter_state_t yaml_EMIT_DOCUMENT_END_STATE => 4;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_SEQUENCE_FIRST_ITEM_STATE => 5;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_SEQUENCE_TRAIL_ITEM_STATE => 6;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_SEQUENCE_ITEM_STATE => 7;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_MAPPING_FIRST_KEY_STATE => 8;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_MAPPING_TRAIL_KEY_STATE => 9;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_MAPPING_KEY_STATE => 10;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_MAPPING_SIMPLE_VALUE_STATE => 11;
internal static yaml_emitter_state_t yaml_EMIT_FLOW_MAPPING_VALUE_STATE => 12;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_SEQUENCE_FIRST_ITEM_STATE => 13;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_SEQUENCE_ITEM_STATE => 14;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_MAPPING_FIRST_KEY_STATE => 15;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_MAPPING_KEY_STATE => 16;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_MAPPING_SIMPLE_VALUE_STATE => 17;
internal static yaml_emitter_state_t yaml_EMIT_BLOCK_MAPPING_VALUE_STATE => 18;
internal static yaml_emitter_state_t yaml_EMIT_END_STATE => 19;

partial struct yaml_emitter_t_anchor_data /*dyn*/ {
    internal slice<byte> anchor;
    internal bool alias;
}

partial struct yaml_emitter_t_tag_data /*dyn*/ {
    internal slice<byte> handle;
    internal slice<byte> suffix;
}

partial struct yaml_emitter_t_scalar_data /*dyn*/ {
    internal slice<byte> value;
    internal bool multiline;
    internal bool flow_plain_allowed;
    internal bool block_plain_allowed;
    internal bool single_quoted_allowed;
    internal bool block_allowed;
    internal yaml_scalar_style_t style;
}

partial struct yaml_emitter_t_anchors /*dyn*/ {
    internal nint references;
    internal nint anchor;
    internal bool serialized;
}

partial struct yaml_emitter_t {
    internal yaml_error_type_t error;
    internal @string problem;
    internal yaml_write_handler_t write_handler;
    internal ж<slice<byte>> output_buffer;
    internal io.Writer output_writer;
    internal slice<byte> buffer;
    internal nint buffer_pos;
    internal slice<byte> raw_buffer;
    internal nint raw_buffer_pos;
    internal yaml_encoding_t encoding;
    internal bool canonical;
    internal nint best_indent;
    internal nint best_width;
    internal bool unicode;
    internal yaml_break_t line_break;
    internal yaml_emitter_state_t state;
    internal slice<yaml_emitter_state_t> states;
    internal slice<yaml_event_t> events;
    internal nint events_head;
    internal slice<nint> indents;
    internal slice<yaml_tag_directive_t> tag_directives;
    internal nint indent;
    internal bool compact_sequence_indent;
    internal nint flow_level;
    internal bool root_context;
    internal bool sequence_context;
    internal bool mapping_context;
    internal bool simple_key_context;
    internal nint line;
    internal nint column;
    internal bool whitespace;
    internal bool indention;
    internal bool open_ended;
    internal bool space_above;
    internal nint foot_indent;
    internal yaml_emitter_t_anchor_data anchor_data;
    internal yaml_emitter_t_tag_data tag_data;
    internal yaml_emitter_t_scalar_data scalar_data;
    internal slice<byte> head_comment;
    internal slice<byte> line_comment;
    internal slice<byte> foot_comment;
    internal slice<byte> tail_comment;
    internal slice<byte> key_line_comment;
    internal bool opened;
    internal bool closed;
    internal ж<yaml_emitter_t_anchors> anchors;
    internal nint last_anchor_id;
    internal ж<yaml_document_t> document;
}

} // end yaml_package
