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
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using io = io_package;
using ꓸꓸꓸField = variadic<Field>;

partial class zap_package {

partial interface Option {
    void apply(ж<Logger> _);
}

internal delegate void optionFunc(ж<Logger> _);

internal static partial void apply⁔(/*this*/ optionFunc f, ж<Logger> log) {
    f(log);
}

public static Option WrapCore(Func<zapcore.Core, zapcore.Core> f) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WrapCore.func1")] (ж<Logger> log) => {
        log.core = f(log.core);
    }));
}

public static Option Hooks(params variadic<Func<zapcore.Entry, error>> hooksʗp) {
    var hooks = hooksʗp.slice();

    var hooksʗ1 = hooks;
    return new optionFuncᴠOption(new optionFunc([GoFunc("Hooks.func1")] (ж<Logger> log) => {
        log.core = zapcore.RegisterHooks(log.core, hooksʗ1.ꓸꓸꓸ);
    }));
}

public static Option Fields(params ꓸꓸꓸField fsʗp) {
    var fs = fsʗp.slice();

    var fsʗ1 = fs;
    return new optionFuncᴠOption(new optionFunc([GoFunc("Fields.func1")] (ж<Logger> log) => {
        log.core = log.core.With(fsʗ1);
    }));
}

public static Option ErrorOutput(zapcore.WriteSyncer w) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("ErrorOutput.func1")] (ж<Logger> log) => {
        log.errorOutput = w;
    }));
}

public static Option Development() {
    return new optionFuncᴠOption(new optionFunc([GoFunc("Development.func1")] (ж<Logger> log) => {
        log.development = true;
    }));
}

public static Option AddCaller() {
    return WithCaller(true);
}

public static Option WithCaller(bool enabled) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WithCaller.func1")] (ж<Logger> log) => {
        log.addCaller = enabled;
    }));
}

public static Option AddCallerSkip(nint skip) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("AddCallerSkip.func1")] (ж<Logger> log) => {
        log.callerSkip += skip;
    }));
}

public static Option AddStacktrace(zapcore.LevelEnabler lvl) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("AddStacktrace.func1")] (ж<Logger> log) => {
        log.addStack = lvl;
    }));
}

public static Option IncreaseLevel(zapcore.LevelEnabler lvl) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("IncreaseLevel.func1")] (ж<Logger> log) => {
        var (core, err) = zapcore.NewIncreaseLevelCore(log.core, lvl);
        if (err != nil) {
            (_, _) = fmt.Fprintf(
                log.errorOutput,
                "failed to IncreaseLevel: %v\n"u8,
                err);
        } else {
            log.core = core;
        }
    }));
}

public static Option WithPanicHook(zapcore.CheckWriteHook hook) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WithPanicHook.func1")] (ж<Logger> log) => {
        log.onPanic = hook;
    }));
}

public static Option OnFatal(zapcore.CheckWriteAction action) {
    return WithFatalHook(action);
}

public static Option WithFatalHook(zapcore.CheckWriteHook hook) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WithFatalHook.func1")] (ж<Logger> log) => {
        log.onFatal = hook;
    }));
}

public static Option WithClock(zapcore.Clock clock) {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WithClock.func1")] (ж<Logger> log) => {
        log.clock = clock;
    }));
}

} // end zap_package
