namespace go.CallerViaCallDepth;

using logr = github.com.go_logr.logr_package;
using github.com.go_logr;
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

} // end kloglike_package
