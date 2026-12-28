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

using bytes = bytes_package;
using fmt = fmt_package;
using log = log_package;
using os = os_package;
using sync = sync_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using io = io_package;
using ꓸꓸꓸField = variadic<Field>;

partial class zap_package {

internal static UntypedInt _stdLogDefaultDepth => 1;
internal static UntypedInt _loggerWriterDepth => 2;
internal static readonly @string _programmerErrorTemplate = "You've found a bug in zap! Please file a bug at https://github.com/uber-go/zap/issues/new and reference this error: %v";

internal static readonly ж<sync.RWMutex> Ꮡ_globalMu = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex _globalMu => ref ((StaticBox<sync.RWMutex>)Ꮡ_globalMu).ValueSlot;
internal static ж<Logger> _globalL;
internal static void initᴛ_globalL() { _globalL = NewNop(); }
internal static ж<SugaredLogger> _globalS;
internal static void initᴛ_globalS() { _globalS = _globalL.Sugar(); }

public static ж<Logger> L() {
    Ꮡ_globalMu.RLock();
    var l = _globalL;
    Ꮡ_globalMu.RUnlock();
    return l;
}

public static ж<SugaredLogger> S() {
    Ꮡ_globalMu.RLock();
    var s = _globalS;
    Ꮡ_globalMu.RUnlock();
    return s;
}

public static Action ReplaceGlobals(ж<Logger> Ꮡlogger) {
    ref var logger = ref Ꮡlogger.DerefOrNull();

    Ꮡ_globalMu.Lock();
    var prev = _globalL;
    _globalL = Ꮡlogger;
    _globalS = logger.Sugar();
    Ꮡ_globalMu.Unlock();
    var prevʗ1 = prev;
    return [GoFunc("ReplaceGlobals.func1")] () => {
        ReplaceGlobals(prevʗ1);
    };
}

public static ж<log.Logger> NewStdLog(ж<Logger> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    var logger = l.WithOptions(AddCallerSkip(_stdLogDefaultDepth + _loggerWriterDepth));
    
    var loggerʗ1 = logger;
    Actionꓸꓸꓸ<@string, Field> f = (@string p1, params ꓸꓸꓸField p2) => loggerʗ1.Info(p1, p2);
    return log.New(new loggerWriterжWriter(Ꮡ(new loggerWriter(f))), "", 0);
}

public static (ж<log.Logger>, error) NewStdLogAt(ж<Logger> Ꮡl, zapcore.Level level) {
    ref var l = ref Ꮡl.DerefOrNull();

    var logger = l.WithOptions(AddCallerSkip(_stdLogDefaultDepth + _loggerWriterDepth));
    var (logFunc, err) = levelToFunc(logger, level);
    if (err != nil) {
        return (default, err);
    }
    return (log.New(new loggerWriterжWriter(Ꮡ(new loggerWriter(logFunc))), "", 0), default);
}

public static Action RedirectStdLog(ж<Logger> l) {
    var (f, err) = redirectStdLogAt(l, InfoLevel);
    if (err != nil) {
        throw panic(fmt.Sprintf(_programmerErrorTemplate, err));
    }
    return f;
}

public static (Action, error) RedirectStdLogAt(ж<Logger> l, zapcore.Level level) {
    return redirectStdLogAt(l, level);
}

internal static (Action, error) redirectStdLogAt(ж<Logger> Ꮡl, zapcore.Level level) {
    ref var l = ref Ꮡl.DerefOrNull();

    nint flags = log.Flags();
    @string prefix = log.Prefix();
    log.SetFlags(0);
    log.SetPrefix("");
    var logger = l.WithOptions(AddCallerSkip(_stdLogDefaultDepth + _loggerWriterDepth));
    var (logFunc, err) = levelToFunc(logger, level);
    if (err != nil) {
        return (default, err);
    }
    log.SetOutput(new loggerWriterжWriter(Ꮡ(new loggerWriter(logFunc))));
    return ([GoFunc("redirectStdLogAt.func1")] () => {
        log.SetFlags(flags);
        log.SetPrefix(prefix);
        log.SetOutput(new os.FileжWriter(os.Stderr));
    }, default);
}

internal static (Actionꓸꓸꓸ<@string, Field>, error) levelToFunc(ж<Logger> logger, zapcore.Level lvl) {
    switch (lvl) {
    case var ᴛ when ᴛ == DebugLevel: {
        return (logger.Debug, default);
    }
    case var ᴛ when ᴛ == InfoLevel: {
        return (logger.Info, default);
    }
    case var ᴛ when ᴛ == WarnLevel: {
        return (logger.Warn, default);
    }
    case var ᴛ when ᴛ == ErrorLevel: {
        return (logger.Error, default);
    }
    case var ᴛ when ᴛ == DPanicLevel: {
        return (logger.DPanic, default);
    }
    case var ᴛ when ᴛ == PanicLevel: {
        return (logger.Panic, default);
    }
    case var ᴛ when ᴛ == FatalLevel: {
        return (logger.Fatal, default);
    }}

    return (default, fmt.Errorf("unrecognized level: %q"u8, lvl));
}

partial struct loggerWriter {
    internal Actionꓸꓸꓸ<@string, Field> logFunc;
}

internal static partial (nint, error) Write⁔(/*this*/ ref loggerWriter l, slice<byte> p) {
    p = bytes.TrimSpace(p);
    l.logFunc((@string)p);
    return (len(p), default);
}

} // end zap_package
