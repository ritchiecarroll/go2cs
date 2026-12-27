// Copyright (c) 2016-2022 Uber Technologies, Inc.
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

namespace go.go.uber.org;

using fmt = fmt_package;
using io = io_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using multierr = global::go.go.uber.org.multierr_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸzapcoreꓸWriteSyncer = variadic<global::go.go.uber.org.zap.zapcore_package.WriteSyncer>;

partial class zap_package {

public static (zapcore.WriteSyncer, Action, error) Open(params ꓸꓸꓸstring pathsʗp) {
    var paths = pathsʗp.slice();

    var (writers, closeAll, err) = open(paths);
    if (err != nil) {
        return (default, default, err);
    }

    var writer = CombineWriteSyncers(writers.ꓸꓸꓸ);
    return (writer, closeAll, default);
}

internal static (slice<zapcore.WriteSyncer>, Action, error) open(slice<@string> paths) {
    var writers = new slice<zapcore.WriteSyncer>(0, len(paths));
    ref var closers = ref heap<slice<io.Closer>>(new slice<io.Closer>(0, len(paths)), out var Ꮡclosers);
    var closeAll = [GoFunc("open.func1")] () => {
        foreach (var (_, c) in range(Ꮡclosers.ValueSlot)) {
            _ = c.Close();
        }
    };

    error openErr = default;
    foreach (var (_, path) in range(paths)) {
        var (sink, err) = _sinkRegistry.newSink(path);
        if (err != nil) {
            openErr = multierr.Append(openErr, fmt.Errorf("open sink %q: %w"u8, path, err));
            continue;
        }
        writers = append(writers, (zapcore.WriteSyncer)(sink));
        closers = append(closers, (io.Closer)(sink));
    }
    if (openErr != nil) {
        closeAll();
        return (default, default, openErr);
    }

    return (writers, closeAll, default);
}

public static zapcore.WriteSyncer CombineWriteSyncers(params ꓸꓸꓸzapcoreꓸWriteSyncer writersʗp) {
    var writers = writersʗp.slice();

    if (len(writers) == 0) {
        return zapcore.AddSync(io.Discard);
    }
    return zapcore.Lock(zapcore.NewMultiWriteSyncer(writers.ꓸꓸꓸ));
}

} // end zap_package
