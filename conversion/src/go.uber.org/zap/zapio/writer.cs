// Copyright (c) 2021 Uber Technologies, Inc.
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

namespace go.go.uber.org.zap;

using bytes = bytes_package;
using io = io_package;
using zap = global::go.go.uber.org.zap_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;

partial class zapio_package {

partial struct Writer {
    public ж<zap.Logger> Log;
    public zapcore.Level Level;
    internal bytes.Buffer buff;
}

internal static zapcore.WriteSyncer _ᴛ1ʗ = new WriterжWriteSyncer(((ж<Writer>)nil));
internal static io.Closer _ᴛ2ʗ = new WriterжCloser(((ж<Writer>)nil));

internal static (nint n, error err) Write⁔(/*this*/ ref Writer w, slice<byte> bs) {
    nint n = default;

    if (!w.Log.Core().Enabled(w.Level)) {
        return (len(bs), default);
    }

    n = len(bs);
    while (len(bs) > 0) {
        bs = w.writeLine(bs);
    }

    return (n, default);
}

internal static slice<byte> /*remaining*/ writeLine⁔(/*this*/ ref Writer w, slice<byte> line) {
    slice<byte> remaining = default;

    nint idx = bytes.IndexByte(line, (byte)'\n');
    if (idx < 0) {
        w.buff.Write(line);
        return default;
    }

    (line, remaining) = (line.slice(0, idx), line.slice(idx + 1));

    if (w.buff.Len() == 0) {
        w.log(line);
        return remaining;
    }

    w.buff.Write(line);

    w.flush(true);

    return remaining;
}

internal static error Close⁔(/*this*/ ref Writer w) {
    return w.Sync();
}

internal static error Sync⁔(/*this*/ ref Writer w) {
    w.flush(false);
    return default;
}

internal static void flush⁔(/*this*/ ref Writer w, bool allowEmpty) {
    if (allowEmpty || w.buff.Len() > 0) {
        w.log(w.buff.Bytes());
    }
    w.buff.Reset();
}

internal static void log⁔(/*this*/ ref Writer w, slice<byte> b) {
    var ce = w.Log.Check(w.Level, (@string)b); if (ce != nil) {
        ce.Write();
    }
}

} // end zapio_package
