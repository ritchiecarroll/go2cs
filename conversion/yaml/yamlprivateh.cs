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

// Converted from Go source: "yamlprivateh.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.2.

namespace go.go.yaml.@in.yaml.v3;

partial class yaml_package {

internal static UntypedInt input_raw_buffer_size => 512;
internal static UntypedInt input_buffer_size => /* input_raw_buffer_size * 3 */ 1536;
internal static UntypedInt output_buffer_size => 128;
internal static UntypedInt output_raw_buffer_size => /* (output_buffer_size*2 + 2) */ 258;
internal static UntypedInt initial_stack_size => 16;
internal static UntypedInt initial_queue_size => 16;
internal static UntypedInt initial_string_size => 16;

internal static bool is_alpha(slice<byte> b, nint i) {
    return b[i] >= '0' && b[i] <= '9' || b[i] >= 'A' && b[i] <= 'Z' || b[i] >= 'a' && b[i] <= 'z' || b[i] == '_' || b[i] == '-';
}

internal static bool is_digit(slice<byte> b, nint i) {
    return b[i] >= '0' && b[i] <= '9';
}

internal static nint as_digit(slice<byte> b, nint i) {
    return (nint)b[i] - '0';
}

internal static bool is_hex(slice<byte> b, nint i) {
    return b[i] >= '0' && b[i] <= '9' || b[i] >= 'A' && b[i] <= 'F' || b[i] >= 'a' && b[i] <= 'f';
}

internal static nint as_hex(slice<byte> b, nint i) {
    var bi = b[i];
    if (bi >= 'A' && bi <= 'F') {
        return (nint)bi - 'A' + 10;
    }
    if (bi >= 'a' && bi <= 'f') {
        return (nint)bi - 'a' + 10;
    }
    return (nint)bi - '0';
}

internal static bool is_ascii(slice<byte> b, nint i) {
    return b[i] <= 0x7F;
}

internal static bool is_printable(slice<byte> b, nint i) {
    return ((b[i] == 0x0A) || (b[i] >= 0x20 && b[i] <= 0x7E) || (b[i] == 0xC2 && b[i + 1] >= 0xA0) || (b[i] > 0xC2 && b[i] < 0xED) || (b[i] == 0xED && b[i + 1] < 0xA0) || (b[i] == 0xEE) || (b[i] == 0xEF && !(b[i + 1] == 0xBB && b[i + 2] == 0xBF) && !(b[i + 1] == 0xBF && (b[i + 2] == 0xBE || b[i + 2] == 0xBF))));
}

internal static bool is_z(slice<byte> b, nint i) {
    return b[i] == 0x00;
}

internal static bool is_bom(slice<byte> b, nint i) {
    return b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF;
}

internal static bool is_space(slice<byte> b, nint i) {
    return b[i] == ' ';
}

internal static bool is_tab(slice<byte> b, nint i) {
    return b[i] == '\t';
}

internal static bool is_blank(slice<byte> b, nint i) {
    return b[i] == ' ' || b[i] == '\t';
}

internal static bool is_break(slice<byte> b, nint i) {
    return (b[i] == '\r' || b[i] == '\n' || b[i] == 0xC2 && b[i + 1] == 0x85 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA8 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA9);
}

internal static bool is_crlf(slice<byte> b, nint i) {
    return b[i] == '\r' && b[i + 1] == '\n';
}

internal static bool is_breakz(slice<byte> b, nint i) {
    return (b[i] == '\r' || b[i] == '\n' || b[i] == 0xC2 && b[i + 1] == 0x85 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA8 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA9 || b[i] == 0);
}

internal static bool is_spacez(slice<byte> b, nint i) {
    return (b[i] == ' ' || b[i] == '\r' || b[i] == '\n' || b[i] == 0xC2 && b[i + 1] == 0x85 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA8 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA9 || b[i] == 0);
}

internal static bool is_blankz(slice<byte> b, nint i) {
    return (b[i] == ' ' || b[i] == '\t' || b[i] == '\r' || b[i] == '\n' || b[i] == 0xC2 && b[i + 1] == 0x85 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA8 || b[i] == 0xE2 && b[i + 1] == 0x80 && b[i + 2] == 0xA9 || b[i] == 0);
}

internal static nint width(byte b) {
    if ((byte)(b & 0x80) == 0x00) {
        return 1;
    }
    if ((byte)(b & 0xE0) == 0xC0) {
        return 2;
    }
    if ((byte)(b & 0xF0) == 0xE0) {
        return 3;
    }
    if ((byte)(b & 0xF8) == 0xF0) {
        return 4;
    }
    return 0;
}

} // end yaml_package
