// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org.zap.@internal;

using bytes = bytes_package;
using errors = errors_package;
using io = io_package;
using strings = strings_package;

partial class ztest_package {

partial struct Syncer {
    internal error err;
    internal bool called;
}

internal static void SetError⁔(/*this*/ ref Syncer s, error err) {
    s.err = err;
}

internal static error Sync⁔(/*this*/ ref Syncer s) {
    s.called = true;
    return s.err;
}

internal static bool Called⁔(/*this*/ ref Syncer s) {
    return s.called;
}

partial struct Discarder {
    /*embed*/ public Syncer Syncer;
}

internal static partial (nint, error) Write⁔(/*this*/ ref Discarder d, slice<byte> b) {
    return io.Discard.Write(b);
}

partial struct FailWriter {
    /*embed*/ public Syncer Syncer;
}

internal static (nint, error) Write⁔(/*this*/ FailWriter w, slice<byte> b) {
    return (len(b), errors.New("failed"));
}

partial struct ShortWriter {
    /*embed*/ public Syncer Syncer;
}

internal static (nint, error) Write⁔(/*this*/ ShortWriter w, slice<byte> b) {
    return (len(b) - 1, default);
}

partial struct Buffer {
    /*embed*/ public bytes_package.Buffer ΔBuffer;
    /*embed*/ public Syncer Syncer;
}

internal static slice<@string> Lines⁔(/*this*/ ж<Buffer> Ꮡb) {
    var output = strings.Split(Ꮡb.of(Buffer.ᏑΔBuffer).String(), "\n");
    return output.slice(0, len(output) - 1);
}

internal static @string Stripped⁔(/*this*/ ж<Buffer> Ꮡb) {
    return strings.TrimRight(Ꮡb.of(Buffer.ᏑΔBuffer).String(), "\n");
}

} // end ztest_package
