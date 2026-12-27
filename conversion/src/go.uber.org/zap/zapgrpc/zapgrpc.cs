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

namespace go.go.uber.org.zap;

using fmt = fmt_package;
using zap = global::go.go.uber.org.zap_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;
using ꓸꓸꓸOption = variadic<zapgrpc_package.Option>;
using ꓸꓸꓸany = variadic<any>;

partial class zapgrpc_package {

internal const nint grpcLvlInfo = iota;
internal const nint grpcLvlWarn = 1;
internal const nint grpcLvlError = 2;
internal const nint grpcLvlFatal = 3;

[GoLazy] partial class lazyᴛ_grpcToZapLevel { internal static map<nint, zapcore.Level> _grpcToZapLevel = new map<nint, zapcore.Level>{
    [grpcLvlInfo] = zapcore.InfoLevel,
    [grpcLvlWarn] = zapcore.WarnLevel,
    [grpcLvlError] = zapcore.ErrorLevel,
    [grpcLvlFatal] = zapcore.FatalLevel
}; }

partial interface Option {
    void apply(ж<Logger> _);
}

internal delegate void optionFunc(ж<Logger> _);

internal static partial void apply⁔(/*this*/ optionFunc f, ж<Logger> log) {
    f(log);
}

public static Option WithDebug() {
    return new optionFuncᴠOption(new optionFunc([GoFunc("WithDebug.func1")] (ж<Logger> logger) => {
        logger.print = Ꮡ(new printer(
            enab: logger.levelEnabler,
            level: zapcore.DebugLevel,
            print: logger.@delegate.Debug,
            printf: logger.@delegate.Debugf
        ));
    }));
}

internal static Option withWarn() {
    return new optionFuncᴠOption(new optionFunc([GoFunc("withWarn.func1")] (ж<Logger> logger) => {
        logger.fatal = Ꮡ(new printer(
            enab: logger.levelEnabler,
            level: zapcore.WarnLevel,
            print: logger.@delegate.Warn,
            printf: logger.@delegate.Warnf
        ));
    }));
}

public static ж<Logger> NewLogger(ж<zap.Logger> Ꮡl, params ꓸꓸꓸOption optionsʗp) {
    var options = optionsʗp.sslice();
    ref var l = ref Ꮡl.DerefOrNull();

    var logger = Ꮡ(new Logger(
        @delegate: l.Sugar(),
        levelEnabler: l.Core()
    ));
    logger.print = Ꮡ(new printer(
        enab: logger.levelEnabler,
        level: zapcore.InfoLevel,
        print: logger.@delegate.Info,
        printf: logger.@delegate.Infof
    ));
    logger.fatal = Ꮡ(new printer(
        enab: logger.levelEnabler,
        level: zapcore.FatalLevel,
        print: logger.@delegate.Fatal,
        printf: logger.@delegate.Fatalf
    ));
    foreach (var (_, option) in range(options)) {
        option.apply(logger);
    }
    return logger;
}

partial struct printer {
    internal zapcore.LevelEnabler enab;
    internal zapcore.Level level;
    internal Actionꓸꓸꓸ<any> print;
    internal Actionꓸꓸꓸ<@string, any> printf;
}

internal static partial void Print⁔(/*this*/ ref printer v, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    v.print(args.ꓸꓸꓸ);
}

internal static partial void Printf⁔(/*this*/ ref printer v, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    v.printf(format, args.ꓸꓸꓸ);
}

internal static partial void Println⁔(/*this*/ ref printer v, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    if (v.enab.Enabled(v.level)) {
        v.print(sprintln(args));
    }
}

partial struct Logger {
    internal ж<zap.SugaredLogger> @delegate;
    internal zapcore.LevelEnabler levelEnabler;
    internal ж<printer> print;
    internal ж<printer> fatal;
}

internal static partial void Print⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.print.Print(args.ꓸꓸꓸ);
}

internal static partial void Printf⁔(/*this*/ ref Logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.print.Printf(format, args.ꓸꓸꓸ);
}

internal static partial void Println⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.print.Println(args.ꓸꓸꓸ);
}

internal static partial void Info⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Info(args.ꓸꓸꓸ);
}

internal static partial void Infoln⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    if (l.levelEnabler.Enabled(zapcore.InfoLevel)) {
        var evalᴛ1 = sprintln(args);
        l.@delegate.Info(evalᴛ1);
    }
}

internal static partial void Infof⁔(/*this*/ ref Logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Infof(format, args.ꓸꓸꓸ);
}

internal static partial void Warning⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Warn(args.ꓸꓸꓸ);
}

internal static partial void Warningln⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    if (l.levelEnabler.Enabled(zapcore.WarnLevel)) {
        var evalᴛ1 = sprintln(args);
        l.@delegate.Warn(evalᴛ1);
    }
}

internal static partial void Warningf⁔(/*this*/ ref Logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Warnf(format, args.ꓸꓸꓸ);
}

internal static partial void Error⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Error(args.ꓸꓸꓸ);
}

internal static partial void Errorln⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    if (l.levelEnabler.Enabled(zapcore.ErrorLevel)) {
        var evalᴛ1 = sprintln(args);
        l.@delegate.Error(evalᴛ1);
    }
}

internal static partial void Errorf⁔(/*this*/ ref Logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.@delegate.Errorf(format, args.ꓸꓸꓸ);
}

internal static partial void Fatal⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.fatal.Print(args.ꓸꓸꓸ);
}

internal static partial void Fatalln⁔(/*this*/ ref Logger l, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.fatal.Println(args.ꓸꓸꓸ);
}

internal static partial void Fatalf⁔(/*this*/ ref Logger l, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    l.fatal.Printf(format, args.ꓸꓸꓸ);
}

internal static partial bool V⁔(/*this*/ ref Logger l, nint level) {
    return l.levelEnabler.Enabled(_grpcToZapLevel[level]);
}

internal static @string sprintln(slice<any> args) {
    @string s = fmt.Sprintln(args.ꓸꓸꓸ);
    return s.slice(0, len(s) - 1);
}

} // end zapgrpc_package
