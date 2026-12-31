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

// Converted from Go source: "readerc.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.go.yaml.@in.yaml.v3;

using io = io_package;

partial class yaml_package {

internal static bool yaml_parser_set_reader_error(ref yaml_parser_t parser, @string problem, nint offset, nint value) {
    parser.error = yaml_READER_ERROR;
    parser.problem = problem;
    parser.problem_offset = offset;
    parser.problem_value = value;
    return false;
}

internal static readonly @string bom_UTF8 = ((@string)(new byte[]{0xef, 0xbb, 0xbf}));
internal static readonly @string bom_UTF16LE = ((@string)(new byte[]{0xff, 0xfe}));
internal static readonly @string bom_UTF16BE = ((@string)(new byte[]{0xfe, 0xff}));

internal static bool yaml_parser_determine_encoding(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    while (!parser.eof && len(parser.raw_buffer) - parser.raw_buffer_pos < 3) {
        if (!yaml_parser_update_raw_buffer(Ꮡparser)) {
            return false;
        }
    }

    var buf = parser.raw_buffer;
    nint pos = parser.raw_buffer_pos;
    nint avail = len(buf) - pos;
    if (avail >= 2 && buf[pos] == bom_UTF16LE[0] && buf[pos + 1] == bom_UTF16LE[1]) {
        parser.encoding = yaml_UTF16LE_ENCODING;
        parser.raw_buffer_pos += 2;
        parser.offset += 2;
    } else if (avail >= 2 && buf[pos] == bom_UTF16BE[0] && buf[pos + 1] == bom_UTF16BE[1]) {
        parser.encoding = yaml_UTF16BE_ENCODING;
        parser.raw_buffer_pos += 2;
        parser.offset += 2;
    } else if (avail >= 3 && buf[pos] == bom_UTF8[0] && buf[pos + 1] == bom_UTF8[1] && buf[pos + 2] == bom_UTF8[2]) {
        parser.encoding = yaml_UTF8_ENCODING;
        parser.raw_buffer_pos += 3;
        parser.offset += 3;
    } else {
        parser.encoding = yaml_UTF8_ENCODING;
    }
    return true;
}

internal static partial bool yaml_parser_update_raw_buffer(ж<yaml_parser_t> Ꮡparser) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    nint size_read = 0;

    if (parser.raw_buffer_pos == 0 && len(parser.raw_buffer) == cap(parser.raw_buffer)) {
        return true;
    }

    if (parser.eof) {
        return true;
    }

    if (parser.raw_buffer_pos > 0 && parser.raw_buffer_pos < len(parser.raw_buffer)) {
        copy(parser.raw_buffer, parser.raw_buffer.slice(parser.raw_buffer_pos));
    }
    parser.raw_buffer = parser.raw_buffer.slice(0, len(parser.raw_buffer) - parser.raw_buffer_pos);
    parser.raw_buffer_pos = 0;

    (size_read, var err) = parser.read_handler(Ꮡparser, parser.raw_buffer.slice(len(parser.raw_buffer), cap(parser.raw_buffer)));
    parser.raw_buffer = parser.raw_buffer.slice(0, len(parser.raw_buffer) + size_read);
    if (AreEqual(err, io.EOF)) {
        parser.eof = true;
    } else if (err != nil) {
        return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(), "input error: "u8 + err.Error(), parser.offset, -1);
    }
    return true;
}

internal static bool yaml_parser_update_buffer(ж<yaml_parser_t> Ꮡparser, nint length) {
    ref var parser = ref Ꮡparser.DerefOrNull();

    if (parser.read_handler == nil) {
        throw panic("read handler must be set");
    }

    if (builtin.nonnil(ref parser).eof && parser.raw_buffer_pos == len(parser.raw_buffer)) {
    }

    if (parser.unread >= length) {
        return true;
    }

    if (parser.encoding == yaml_ANY_ENCODING) {
        if (!yaml_parser_determine_encoding(Ꮡparser)) {
            return false;
        }
    }

    nint buffer_len = len(parser.buffer);
    if (parser.buffer_pos > 0 && parser.buffer_pos < buffer_len) {
        copy(parser.buffer, parser.buffer.slice(parser.buffer_pos));
        buffer_len -= parser.buffer_pos;
        parser.buffer_pos = 0;
    } else if (parser.buffer_pos == buffer_len) {
        buffer_len = 0;
        parser.buffer_pos = 0;
    }

    parser.buffer = parser.buffer.slice(0, cap(parser.buffer));

    var first = true;
    while (parser.unread < length) {
        if (!first || parser.raw_buffer_pos == len(parser.raw_buffer)) {
            if (!yaml_parser_update_raw_buffer(Ꮡparser)) {
                parser.buffer = parser.buffer.slice(0, buffer_len);
                return false;
            }
        }
        first = false;

inner:
        while (parser.raw_buffer_pos != len(parser.raw_buffer)) {
            rune value = default;
            nint width = default;

            nint raw_unread = len(parser.raw_buffer) - parser.raw_buffer_pos;

            switch (parser.encoding) {
            case var ᴛ when ᴛ == yaml_UTF8_ENCODING: {
                var octet = parser.raw_buffer[parser.raw_buffer_pos];
                switch (ᐧ) {
                case {} when (byte)(octet & 0x80) == 0x00: {
                    width = 1;
                    break;
                }
                case {} when (byte)(octet & 0xE0) == 0xC0: {
                    width = 2;
                    break;
                }
                case {} when (byte)(octet & 0xF0) == 0xE0: {
                    width = 3;
                    break;
                }
                case {} when (byte)(octet & 0xF8) == 0xF0: {
                    width = 4;
                    break;
                }
                default: {
                    return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                        "invalid leading UTF-8 octet",
                        parser.offset, (nint)octet);
                }}

                if (width > raw_unread) {
                    if (parser.eof) {
                        return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                            "incomplete UTF-8 octet sequence",
                            parser.offset, -1);
                    }
                    goto break_inner;
                }

                switch (ᐧ) {
                case {} when (byte)(octet & 0x80) == 0x00: {
                    value = (rune)((byte)(octet & 0x7F));
                    break;
                }
                case {} when (byte)(octet & 0xE0) == 0xC0: {
                    value = (rune)((byte)(octet & 0x1F));
                    break;
                }
                case {} when (byte)(octet & 0xF0) == 0xE0: {
                    value = (rune)((byte)(octet & 0x0F));
                    break;
                }
                case {} when (byte)(octet & 0xF8) == 0xF0: {
                    value = (rune)((byte)(octet & 0x07));
                    break;
                }
                default: {
                    value = 0;
                    break;
                }}

                for (nint k = 1; k < width; k++) {
                    octet = parser.raw_buffer[parser.raw_buffer_pos + k];

                    if (((byte)(octet & 0xC0)) != 0x80) {
                        return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                            "invalid trailing UTF-8 octet",
                            parser.offset + k, (nint)octet);
                    }

                    value = (value << 6) + (rune)((byte)(octet & 0x3F));
                }

                switch (ᐧ) {
                case {} when width is 1: {
                    break;
                }
                case {} when width == 2 && value >= 0x80: {
                    break;
                }
                case {} when width == 3 && value >= 0x800: {
                    break;
                }
                case {} when width == 4 && value >= 0x10000: {
                    break;
                }
                default: {
                    return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                        "invalid length of a UTF-8 sequence",
                        parser.offset, -1);
                }}

                if (value >= 0xD800 && value <= 0xDFFF || value > 0x10FFFF) {
                    return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                        "invalid Unicode character",
                        parser.offset, (nint)value);
                }
                break;
            }
            case var ᴛ when ᴛ == yaml_UTF16LE_ENCODING || ᴛ == yaml_UTF16BE_ENCODING: {
                nint low = default, high = default;
                if (parser.encoding == yaml_UTF16LE_ENCODING) {
                    (low, high) = (0, 1);
                } else {
                    (low, high) = (1, 0);
                }

                if (raw_unread < 2) {
                    if (parser.eof) {
                        return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                            "incomplete UTF-16 character",
                            parser.offset, -1);
                    }
                    goto break_inner;
                }

                value = (rune)parser.raw_buffer[parser.raw_buffer_pos + low] + ((rune)parser.raw_buffer[parser.raw_buffer_pos + high] << 8);

                if ((value & 0xFC00) == 0xDC00) {
                    return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                        "unexpected low surrogate area",
                        parser.offset, (nint)value);
                }

                if ((value & 0xFC00) == 0xD800) {
                    width = 4;

                    if (raw_unread < 4) {
                        if (parser.eof) {
                            return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                                "incomplete UTF-16 surrogate pair",
                                parser.offset, -1);
                        }
                        goto break_inner;
                    }

                    var value2 = (rune)parser.raw_buffer[parser.raw_buffer_pos + low + 2] + ((rune)parser.raw_buffer[parser.raw_buffer_pos + high + 2] << 8);

                    if ((value2 & 0xFC00) != 0xDC00) {
                        return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                            "expected low surrogate area",
                            parser.offset + 2, (nint)value2);
                    }

                    value = 0x10000 + ((value & 0x3FF) << 10) + (value2 & 0x3FF);
                } else {
                    width = 2;
                }
                break;
            }
            default: {
                throw panic("impossible");
                break;
            }}

            switch (ᐧ) {
            case {} when value is 0x09: {
                break;
            }
            case {} when value is 0x0A: {
                break;
            }
            case {} when value is 0x0D: {
                break;
            }
            case {} when value >= 0x20 && value <= 0x7E: {
                break;
            }
            case {} when value is 0x85: {
                break;
            }
            case {} when value >= 0xA0 && value <= 0xD7FF: {
                break;
            }
            case {} when value >= 0xE000 && value <= 0xFFFD: {
                break;
            }
            case {} when value >= 0x10000 && value <= 0x10FFFF: {
                break;
            }
            default: {
                return yaml_parser_set_reader_error(ref (Ꮡparser).DerefOrNull(),
                    "control characters are not allowed",
                    parser.offset, (nint)value);
            }}

            parser.raw_buffer_pos += width;
            parser.offset += width;

            if (value <= 0x7F) {
                parser.buffer[buffer_len + 0] = (byte)value;
                buffer_len += 1;
            } else if (value <= 0x7FF) {
                parser.buffer[buffer_len + 0] = (byte)(0xC0 + (value >> 6));
                parser.buffer[buffer_len + 1] = (byte)(0x80 + (value & 0x3F));
                buffer_len += 2;
            } else if (value <= 0xFFFF) {
                parser.buffer[buffer_len + 0] = (byte)(0xE0 + (value >> 12));
                parser.buffer[buffer_len + 1] = (byte)(0x80 + ((value >> 6) & 0x3F));
                parser.buffer[buffer_len + 2] = (byte)(0x80 + (value & 0x3F));
                buffer_len += 3;
            } else {
                parser.buffer[buffer_len + 0] = (byte)(0xF0 + (value >> 18));
                parser.buffer[buffer_len + 1] = (byte)(0x80 + ((value >> 12) & 0x3F));
                parser.buffer[buffer_len + 2] = (byte)(0x80 + ((value >> 6) & 0x3F));
                parser.buffer[buffer_len + 3] = (byte)(0x80 + (value & 0x3F));
                buffer_len += 4;
            }

            parser.unread++;
continue_inner:;
        }
break_inner:;

        if (parser.eof) {
            parser.buffer[buffer_len] = 0;
            buffer_len++;
            parser.unread++;
            break;
        }
    }
    while (buffer_len < length) {
        parser.buffer[buffer_len] = 0;
        buffer_len++;
    }
    parser.buffer = parser.buffer.slice(0, buffer_len);
    return true;
}

} // end yaml_package
