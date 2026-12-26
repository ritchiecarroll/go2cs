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

// Converted from Go source: "writerc.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.go.yaml.@in.yaml.v3;

partial class yaml_package {

internal static bool yaml_emitter_set_writer_error(ref yaml_emitter_t emitter, @string problem) {
    emitter.error = yaml_WRITER_ERROR;
    emitter.problem = problem;
    return false;
}

internal static partial bool yaml_emitter_flush(ж<yaml_emitter_t> Ꮡemitter) {
    ref var emitter = ref Ꮡemitter.DerefOrNull();

    if (emitter.write_handler == nil) {
        throw panic("write handler not set");
    }

    if (emitter.buffer_pos == 0) {
        return true;
    }

    var err = emitter.write_handler(Ꮡemitter, emitter.buffer.slice(0, emitter.buffer_pos)); if (err != nil) {
        return yaml_emitter_set_writer_error(ref (Ꮡemitter).DerefOrNull(), "write error: "u8 + err.Error());
    }
    emitter.buffer_pos = 0;
    return true;
}

} // end yaml_package
