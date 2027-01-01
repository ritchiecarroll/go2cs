namespace go.CallerViaCallDepth;

using fmt = fmt_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using logr = github.com.go_logr.logr_package;
using System.Runtime.CompilerServices;
using github.com.go_logr;
using path;
using ꓸꓸꓸany = variadic<any>;

partial class kloglike_package {

partial struct Verbose {
    internal bool enabled;
    internal logr.Logger logger;
}

public static Verbose V(logr.Logger logger) { return new Verbose(enabled: true, logger: logger); }

internal static partial void infoS(logr.Logger logger, nint depth, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    if (msg == ""u8) {
        return;
    }
    logger.WithCallDepth(depth + 2).Info(msg, keysAndValues.ꓸꓸꓸ);
}

internal static partial void InfoS⁔(/*this*/ Verbose v, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    if (v.enabled) {
        infoS(v.logger, 0, msg, keysAndValues.ꓸꓸꓸ);
    }
}

internal static partial void InfoSDepth⁔(/*this*/ Verbose v, nint depth, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    if (v.enabled) {
        infoS(v.logger, depth, msg, keysAndValues.ꓸꓸꓸ);
    }
}

public static partial void Helper(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    logger.WithCallDepth(1).Info(msg, keysAndValues.ꓸꓸꓸ);
}

public static partial void Ping(logr.Logger logger, nint depth, nint n, @string msg) {
    if (n > 0) {
        Pong(logger, depth + 1, n - 1, msg);
        return;
    }
    infoS(logger, depth, msg);
}

public static partial void Pong(logr.Logger logger, nint depth, nint n, @string msg) {
    if (n > 0) {
        Ping(logger, depth + 1, n - 1, msg);
        return;
    }
    infoS(logger, depth, msg);
}

public delegate void Handler(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp);

public static readonly ж<slice<Handler>> ᏑHandlers = new StaticBox<slice<Handler>>([logHandler]);
public static ref slice<Handler> Handlers => ref ((StaticBox<slice<Handler>>)ᏑHandlers).ValueSlot;

internal static partial void logHandler(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    logger.WithCallDepth(3).Info(msg, keysAndValues.ꓸꓸꓸ);
}

internal static partial void runHandlers(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    foreach (var (_, fn) in range(Handlers)) {
        fn(logger, msg, keysAndValues.ꓸꓸꓸ);
    }
}

public static partial void Report(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    runHandlers(logger, msg, keysAndValues.ꓸꓸꓸ);
}

partial interface writer {
    void write(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp);
}

partial struct infoWriter {
}

internal static partial void write⁔(/*this*/ infoWriter _, logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    logger.WithCallDepth(3).Info(msg, keysAndValues.ꓸꓸꓸ);
}

internal static slice<writer> writers = [new infoWriter()];

internal static partial void runWriters(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    foreach (var (_, w) in range(writers)) {
        w.write(logger, msg, keysAndValues.ꓸꓸꓸ);
    }
}

public static partial void Dispatch(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    runWriters(logger, msg, keysAndValues.ꓸꓸꓸ);
}

[GoLazy] partial class lazyᴛliterals { internal static slice<Action<logr.Logger, @string, nint>> literals = new Action<logr.Logger, @string, nint>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] (logr.Logger logger, @string msg, nint value) => {
    logger.WithCallDepth(3).Info(msg, (@string)"k", value);
}
}.slice(); }

internal static partial void runLiterals(logr.Logger logger, @string msg, nint value) {
    foreach (var (_, fn) in range(literals)) {
        fn(logger, msg, value);
    }
}

public static partial void ReportLiteral(logr.Logger logger, @string msg, nint value) {
    runLiterals(logger, msg, value);
}

internal static nint skip = 3;

[GoLazy] partial class lazyᴛlocators { internal static slice<Func<@string, @string>> locators = new Func<@string, @string>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] (@string msg) => {
    var (_, @file, line, _) = runtime.Caller(skip);
    return fmt.Sprintf("%s %s:%d"u8, msg, filepath.Base(@file), line);
}
}.slice(); }

internal static partial @string /*found*/ runLocators(@string msg) {
    @string found = default;

    foreach (var (_, fn) in range(locators)) {
        found = fn(msg);
    }
    return found;
}

public static partial @string Locate(@string msg) {
    return runLocators(msg);
}

} // end kloglike_package
