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

using fmt = fmt_package;
using io = io_package;
using os = os_package;
using strings = strings_package;
using bufferpool = global::go.go.uber.org.zap.@internal.bufferpool_package;
using stacktrace = global::go.go.uber.org.zap.@internal.stacktrace_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;
using runtime = runtime_package;
using time = time_package;
using ꓸꓸꓸField = variadic<Field>;
using ꓸꓸꓸOption = variadic<zap_package.Option>;

partial class zap_package {

partial struct Logger {
    internal zapcore.Core core;
    internal bool development;
    internal bool addCaller;
    internal zapcore.CheckWriteHook onPanic;
    internal zapcore.CheckWriteHook onFatal;
    internal @string name;
    internal zapcore.WriteSyncer errorOutput;
    internal zapcore.LevelEnabler addStack;
    internal nint callerSkip;
    internal zapcore.Clock clock;
}

public static ж<Logger> New(zapcore.Core core, params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp;

    if (core == nil) {
        return NewNop();
    }
    var log = Ꮡ(new Logger(
        core: core,
        errorOutput: zapcore.Lock(new os_FileжWriteSyncer(os.Stderr)),
        addStack: zapcore.FatalLevel + 1,
        clock: zapcore.DefaultClock
    ));
    return log.WithOptions(options.ꓸꓸꓸ);
}

public static ж<Logger> NewNop() {
    return Ꮡ(new Logger(
        core: zapcore.NewNopCore(),
        errorOutput: zapcore.AddSync(io.Discard),
        addStack: zapcore.FatalLevel + 1,
        clock: zapcore.DefaultClock
    ));
}

public static (ж<Logger>, error) NewProduction(params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp;

    return NewProductionConfig().Build(options.ꓸꓸꓸ);
}

public static (ж<Logger>, error) NewDevelopment(params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp;

    return NewDevelopmentConfig().Build(options.ꓸꓸꓸ);
}

public static ж<Logger> Must(ж<Logger> logger, error err) {
    if (err != nil) {
        throw panic(err);
    }

    return logger;
}

public static ж<Logger> NewExample(params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp;

    var encoderCfg = new zapcore.EncoderConfig(
        MessageKey: "msg",
        LevelKey: "level",
        NameKey: "logger",
        EncodeLevel: new zapcore.LevelEncoder(zapcore.LowercaseLevelEncoder),
        EncodeTime: new zapcore.TimeEncoder(zapcore.ISO8601TimeEncoder),
        EncodeDuration: new zapcore.DurationEncoder(zapcore.StringDurationEncoder)
    );
    var core = zapcore.NewCore(zapcore.NewJSONEncoder(encoderCfg), new os_FileжWriteSyncer(os.Stdout), DebugLevel);
    return New(core).WithOptions(options.ꓸꓸꓸ);
}

internal static ж<SugaredLogger> Sugar⁔(/*this*/ ref Logger log) {
    var core = log.clone();
    core.callerSkip += 2;
    return Ꮡ(new SugaredLogger(core));
}

internal static ж<Logger> Named⁔(/*this*/ ж<Logger> Ꮡlog, @string s) {
    ref var log = ref Ꮡlog.DerefOrNull();

    if (s == ""u8) {
        return Ꮡlog;
    }
    var l = log.clone();
    if (log.name == ""u8) {
        l.name = s;
    } else {
        l.name = strings.Join([l.name, s], ".");
    }
    return l;
}

internal static ж<Logger> WithOptions⁔(/*this*/ ref Logger log, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    var c = log.clone();
    foreach (var (_, opt) in range(opts)) {
        opt.apply(c);
    }
    return c;
}

internal static partial ж<Logger> With⁔(/*this*/ ж<Logger> Ꮡlog, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp.slice();
    ref var log = ref Ꮡlog.DerefOrNull();

    if (len(fields) == 0) {
        return Ꮡlog;
    }
    var l = log.clone();
    l.core = l.core.With(fields);
    return l;
}

internal static ж<Logger> WithLazy⁔(/*this*/ ж<Logger> Ꮡlog, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp.slice();
    ref var log = ref Ꮡlog.DerefOrNull();

    if (len(fields) == 0) {
        return Ꮡlog;
    }
    var fieldsʗ1 = fields;
    return log.WithOptions(WrapCore([GoFunc("(*Logger).WithLazy.func1")] (zapcore.Core core) => zapcore.NewLazyWith(core, fieldsʗ1)));
}

internal static zapcore.Level Level⁔(/*this*/ ref Logger log) {
    return zapcore.LevelOf(log.core);
}

internal static partial ж<zapcore.CheckedEntry> Check⁔(/*this*/ ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg) {
    return Ꮡlog.check(lvl, msg);
}

internal static partial void Log⁔(/*this*/ ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(lvl, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Debug⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(DebugLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Info⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(InfoLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Warn⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(WarnLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Error⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(ErrorLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void DPanic⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(DPanicLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Panic⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(PanicLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial void Fatal⁔(/*this*/ ж<Logger> Ꮡlog, @string msg, params ꓸꓸꓸField fieldsʗp) {
    var fields = fieldsʗp;

    var ce = Ꮡlog.check(FatalLevel, msg); if (ce != nil) {
        ce.Write(fields.ꓸꓸꓸ);
    }
}

internal static partial error Sync⁔(/*this*/ ref Logger log) {
    return log.core.Sync();
}

internal static zapcore.Core Core⁔(/*this*/ ref Logger log) {
    return log.core;
}

internal static @string Name⁔(/*this*/ ref Logger log) {
    return log.name;
}

internal static ж<Logger> clone⁔(/*this*/ ref Logger log) {
    ref var clone = ref heap<Logger>(log, out var Ꮡclone);
    return Ꮡclone;
}

internal static partial ж<zapcore.CheckedEntry> check⁔(/*this*/ ж<Logger> Ꮡlog, zapcore.Level lvl, @string msg) { GoFrame ᒐ = default; try {
    ref var log = ref Ꮡlog.DerefOrNull();

    const nint callerSkipOffset = 2;

    if (lvl < zapcore.DPanicLevel && !log.core.Enabled(lvl)) {
        return default;
    }

    var evalᴛ1 = log.clock.Now();
    var ent = new zapcore.Entry(
        LoggerName: log.name,
        Time: evalᴛ1,
        Level: lvl,
        Message: msg
    );
    var ce = log.core.Check(ent, nil);
    var willWrite = ce != nil;

    switch (ent.Level) {
    case var ᴛ when ᴛ == zapcore.PanicLevel: {
        ce = ce.After(ent, terminalHookOverride(zapcore.WriteThenPanic, log.onPanic));
        break;
    }
    case var ᴛ when ᴛ == zapcore.FatalLevel: {
        ce = ce.After(ent, terminalHookOverride(zapcore.WriteThenFatal, log.onFatal));
        break;
    }
    case var ᴛ when ᴛ == zapcore.DPanicLevel: {
        if (log.development) {
            ce = ce.After(ent, terminalHookOverride(zapcore.WriteThenPanic, log.onPanic));
        }
        break;
    }}

    if (!willWrite) {
        return ce;
    }

    ce.ErrorOutput = log.errorOutput;

    var addStack = log.addStack.Enabled(ce.Level);
    if (!log.addCaller && !addStack) {
        return ce;
    }

    stacktrace.Depth stackDepth = stacktrace.First;
    if (addStack) {
        stackDepth = stacktrace.Full;
    }
    var stack = stacktrace.Capture(log.callerSkip + callerSkipOffset, stackDepth);
    var stackʗ1 = stack;
    defer(stackʗ1.Free, ref ᒐ);

    if (stack.Count() == 0) {
        if (log.addCaller) {
            var evalᴛ2 = ent.Time.UTC();
            (_, _) = fmt.Fprintf(
                log.errorOutput,
                "%v Logger.check error: failed to get caller\n"u8,
                evalᴛ2);
            _ = log.errorOutput.Sync();
        }
        return ce;
    }

    var (frame, more) = stack.Next();

    if (log.addCaller) {
        ce.Caller = new zapcore.EntryCaller(
            Defined: frame.PC != 0,
            PC: frame.PC,
            File: frame.File,
            Line: frame.Line,
            Function: frame.Function
        );
    }

    if (addStack) {
        var buffer = bufferpool.Get();
        var bufferʗ1 = buffer;
        defer(bufferʗ1.Free, ref ᒐ);

        var stackfmt = stacktrace.NewFormatter(buffer);

        stackfmt.FormatFrame(frame);
        if (more) {
            stackfmt.FormatStack(stack);
        }
        ce.Stack = buffer.String();
    }

    return ce;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static zapcore.CheckWriteHook terminalHookOverride(zapcore.CheckWriteHook defaultHook, zapcore.CheckWriteHook @override) {
    if (@override == nil || AreEqual(@override, zapcore.WriteThenNoop)) {
        return defaultHook;
    }
    return @override;
}

} // end zap_package
