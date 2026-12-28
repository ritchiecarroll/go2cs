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

namespace go.go.uber.org;

using errors = errors_package;
using sort = sort_package;
using time = time_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using ꓸꓸꓸOption = variadic<zap_package.Option>;

partial class zap_package {

partial struct SamplingConfig {
    public nint Initial; /*`json:"initial" yaml:"initial"`*/
    public nint Thereafter; /*`json:"thereafter" yaml:"thereafter"`*/
    public Action<zapcore.Entry, zapcore.SamplingDecision> Hook; /*`json:"-" yaml:"-"`*/
}

partial struct Config {
    public AtomicLevel Level; /*`json:"level" yaml:"level"`*/
    public bool Development; /*`json:"development" yaml:"development"`*/
    public bool DisableCaller; /*`json:"disableCaller" yaml:"disableCaller"`*/
    public bool DisableStacktrace; /*`json:"disableStacktrace" yaml:"disableStacktrace"`*/
    public ж<SamplingConfig> Sampling; /*`json:"sampling" yaml:"sampling"`*/
    public @string Encoding; /*`json:"encoding" yaml:"encoding"`*/
    public zapcore.EncoderConfig EncoderConfig; /*`json:"encoderConfig" yaml:"encoderConfig"`*/
    public slice<@string> OutputPaths; /*`json:"outputPaths" yaml:"outputPaths"`*/
    public slice<@string> ErrorOutputPaths; /*`json:"errorOutputPaths" yaml:"errorOutputPaths"`*/
    public map<@string, any> InitialFields; /*`json:"initialFields" yaml:"initialFields"`*/
}

public static zapcore.EncoderConfig NewProductionEncoderConfig() {
    return new zapcore.EncoderConfig(
        TimeKey: "ts",
        LevelKey: "level",
        NameKey: "logger",
        CallerKey: "caller",
        FunctionKey: zapcore.OmitKey,
        MessageKey: "msg",
        StacktraceKey: "stacktrace",
        LineEnding: zapcore.DefaultLineEnding,
        EncodeLevel: new zapcore.LevelEncoder(zapcore.LowercaseLevelEncoder),
        EncodeTime: new zapcore.TimeEncoder(zapcore.EpochTimeEncoder),
        EncodeDuration: new zapcore.DurationEncoder(zapcore.SecondsDurationEncoder),
        EncodeCaller: new zapcore.CallerEncoder(zapcore.ShortCallerEncoder)
    );
}

public static Config NewProductionConfig() {
    return new Config(
        Level: NewAtomicLevelAt(InfoLevel),
        Development: false,
        Sampling: Ꮡ(new SamplingConfig(
            Initial: 100,
            Thereafter: 100
        )),
        Encoding: "json",
        EncoderConfig: NewProductionEncoderConfig(),
        OutputPaths: ["stderr"],
        ErrorOutputPaths: ["stderr"]
    );
}

public static zapcore.EncoderConfig NewDevelopmentEncoderConfig() {
    return new zapcore.EncoderConfig(
        TimeKey: "T",
        LevelKey: "L",
        NameKey: "N",
        CallerKey: "C",
        FunctionKey: zapcore.OmitKey,
        MessageKey: "M",
        StacktraceKey: "S",
        LineEnding: zapcore.DefaultLineEnding,
        EncodeLevel: new zapcore.LevelEncoder(zapcore.CapitalLevelEncoder),
        EncodeTime: new zapcore.TimeEncoder(zapcore.ISO8601TimeEncoder),
        EncodeDuration: new zapcore.DurationEncoder(zapcore.StringDurationEncoder),
        EncodeCaller: new zapcore.CallerEncoder(zapcore.ShortCallerEncoder)
    );
}

public static Config NewDevelopmentConfig() {
    return new Config(
        Level: NewAtomicLevelAt(DebugLevel),
        Development: true,
        Encoding: "console",
        EncoderConfig: NewDevelopmentEncoderConfig(),
        OutputPaths: ["stderr"],
        ErrorOutputPaths: ["stderr"]
    );
}

internal static (ж<Logger>, error) Build⁔(/*this*/ Config cfg, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.slice();

    var (enc, err) = cfg.buildEncoder();
    if (err != nil) {
        return (default, err);
    }

    (var sink, var errSink, err) = cfg.openSinks();
    if (err != nil) {
        return (default, err);
    }

    if (cfg.Level == (new AtomicLevel())) {
        return (default, errors.New("missing Level"));
    }

    var log = New(
        zapcore.NewCore(enc, sink, cfg.Level),
        cfg.buildOptions(errSink).ꓸꓸꓸ);
    if (len(opts) > 0) {
        log = log.WithOptions(opts.ꓸꓸꓸ);
    }
    return (log, default);
}

internal static slice<Option> buildOptions⁔(/*this*/ Config cfg, zapcore.WriteSyncer errSink) {
    var keysᴷ = new stackAppend<@string>();

    var opts = slice<Option>([ErrorOutput(errSink)]);

    if (cfg.Development) {
        opts = append(opts, Development());
    }

    if (!cfg.DisableCaller) {
        opts = append(opts, AddCaller());
    }

    var stackLevel = ErrorLevel;
    if (cfg.Development) {
        stackLevel = WarnLevel;
    }
    if (!cfg.DisableStacktrace) {
        opts = append(opts, AddStacktrace(stackLevel));
    }

    {
        var scfg = cfg.Sampling; if (scfg != nil) {
            var cfgʗ1 = cfg;
            var scfgʗ1 = scfg;
            opts = append(opts, WrapCore([GoFunc("Config.buildOptions.func1")] (zapcore.Core core) => {
                var samplerOptsᴷ = new stackAppend<zapcore.SamplerOption>();
                slice<zapcore.SamplerOption> samplerOpts = default;
                if (scfgʗ1.Hook != nil) {
                    samplerOpts = append(samplerOptsᴷ, samplerOpts, zapcore.SamplerHook(scfgʗ1.Hook));
                }
                return zapcore.NewSamplerWithOptions(
                    core,
                    time.Second,
                    cfgʗ1.Sampling.Initial,
                    cfgʗ1.Sampling.Thereafter,
                    samplerOpts.ꓸꓸꓸ);
            }));
        }
    }

    if (len(cfg.InitialFields) > 0) {
        var fs = new slice<Field>(0, len(cfg.InitialFields));
        var keys = new slice<@string>(0, len(cfg.InitialFields));
        foreach (var (k, _) in cfg.InitialFields) {
            keys = append(keysᴷ, keys, k);
        }
        sort.Strings(keys);
        foreach (var (_, k) in range(keys)) {
            fs = append(fs, Any(k, cfg.InitialFields[k]));
        }
        opts = append(opts, Fields(fs.ꓸꓸꓸ));
    }

    return opts;
}

internal static partial (zapcore.WriteSyncer, zapcore.WriteSyncer, error) openSinks⁔(/*this*/ Config cfg) {
    var (sink, closeOut, err) = Open(cfg.OutputPaths.ꓸꓸꓸ);
    if (err != nil) {
        return (default, default, err);
    }
    (var errSink, _, err) = Open(cfg.ErrorOutputPaths.ꓸꓸꓸ);
    if (err != nil) {
        closeOut();
        return (default, default, err);
    }
    return (sink, errSink, default);
}

internal static (zapcore.Encoder, error) buildEncoder⁔(/*this*/ Config cfg) {
    return newEncoder(cfg.Encoding, cfg.EncoderConfig);
}

} // end zap_package
