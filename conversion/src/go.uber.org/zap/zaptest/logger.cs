// Copyright (c) 2017 Uber Technologies, Inc.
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
using zap = global::go.go.uber.org.zap_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;
using ꓸꓸꓸLoggerOption = variadic<zaptest_package.LoggerOption>;
using ꓸꓸꓸzapꓸOption = variadic<global::go.go.uber.org.zap_package.Option>;

partial class zaptest_package {

partial interface LoggerOption {
    void applyLoggerOption(ж<loggerOptions> _);
}

public partial struct loggerOptions {
    public zapcore.LevelEnabler Level;
    internal slice<zap.Option> zapOptions;
}

internal delegate void loggerOptionFunc(ж<loggerOptions> _);

internal static partial void applyLoggerOption⁔(/*this*/ loggerOptionFunc f, ж<loggerOptions> opts) {
    f(opts);
}

public static LoggerOption Level(zapcore.LevelEnabler enab) {
    return new loggerOptionFuncᴠLoggerOption(new loggerOptionFunc([GoFunc("Level.func1")] (ж<loggerOptions> opts) => {
        opts.Level = enab;
    }));
}

public static LoggerOption WrapOptions(params ꓸꓸꓸzapꓸOption zapOptsʗp) {
    var zapOpts = zapOptsʗp.slice();

    var zapOptsʗ1 = zapOpts;
    return new loggerOptionFuncᴠLoggerOption(new loggerOptionFunc([GoFunc("WrapOptions.func1")] (ж<loggerOptions> opts) => {
        opts.zapOptions = zapOptsʗ1;
    }));
}

public static ж<zap.Logger> NewLogger(TestingT t, params ꓸꓸꓸLoggerOption optsʗp) {
    var opts = optsʗp.sslice();

    ref var cfg = ref heap<loggerOptions>(new loggerOptions(
        Level: zapcore.DebugLevel
    ), out var Ꮡcfg);
    foreach (var (_, o) in range(opts)) {
        o.applyLoggerOption(Ꮡcfg);
    }

    var writer = NewTestingWriter(t);
    var zapOptions = slice<zap.Option>([zap.ErrorOutput(writer.WithMarkFailed(true))
    ]);
    zapOptions = appendꓸꓸꓸ(zapOptions, cfg.zapOptions);

    return zap.New(
        zapcore.NewCore(
            zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()),
            writer,
            cfg.Level),
        zapOptions.ꓸꓸꓸ);
}

partial struct TestingWriter {
    internal TestingT t;
    internal bool markFailed;
}

public static TestingWriter NewTestingWriter(TestingT t) {
    return new TestingWriter(t: t);
}

internal static TestingWriter WithMarkFailed⁔(/*this*/ TestingWriter w, bool v) {
    w.markFailed = v;
    return w;
}

internal static partial (nint n, error err) Write⁔(/*this*/ TestingWriter w, slice<byte> p) {
    nint n = default;

    n = len(p);

    p = bytes.TrimRight(p, "\n");

    w.t.Logf("%s", p);
    if (w.markFailed) {
        w.t.Fail();
    }

    return (n, default);
}

internal static error Sync⁔(/*this*/ TestingWriter w) {
    return default;
}

} // end zaptest_package
