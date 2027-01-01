namespace go;

using fmt = fmt_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using time = time_package;
using logr = github.com.go_logr.logr_package;
using kloglike = CallerViaCallDepth.kloglike_package;
using CallerViaCallDepth;
using System.Runtime.CompilerServices;
using github.com.go_logr;
using path;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static @string last;

partial struct sink {
}

internal static partial void Info(this sink _Δp0, nint depth, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.sslice();

    var (_, @file, line, ok) = runtime.Caller(depth + 2);
    if (!ok) {
        last = msg + " ???"u8;
        return;
    }
    last = fmt.Sprintf("%s %s:%d %d"u8, msg, filepath.Base(@file), line, len(keysAndValues));
}

partial struct bridge {
    internal nint depth;
}

partial interface infoer {
    void Info(logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp);
}

internal static partial void Info(this ref bridge b, logr.Logger logger, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    kloglike.V(logger).InfoSDepth(b.depth + 1, msg, keysAndValues.ꓸꓸꓸ);
}

internal static void logDirect(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        logger.Info("direct", "k", i);
    }
}

internal static void logVerbose(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.V(logger).InfoS("verbose", (@string)"k", i);
    }
}

internal static void logVerboseDepth(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.V(logger).InfoSDepth(0, "verbose depth", (@string)"k", i);
    }
}

internal static partial void logBridge(logr.Logger logger, infoer b) {
    for (nint i = 0; i < 1; i++) {
        b.Info(logger, "bridge", "k", i);
    }
}

internal static void logHelper(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.Helper(logger, "helper", "k", i);
    }
}

internal static void logCycle(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.Ping(logger, 0, 3, "cycle");
    }
}

internal static bool on = true;

internal static partial void viaExpr(logr.Logger logger) {
    if (on) {
        ((Actionꓸꓸꓸ<kloglike.Verbose, nint, @string, any>)(global::go.CallerViaCallDepth.kloglikeᴛVerbose.InfoSDepth))(kloglike.V(logger), 1, "expr");
    }
}

internal static void logExpr(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        viaExpr(logger);
    }
}

internal static void logReport(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.Report(logger, "report", "k", i);
    }
}

internal static void logDispatch(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.Dispatch(logger, "dispatch", "k", i);
    }
}

internal static void logLiteral(logr.Logger logger) {
    for (nint i = 0; i < 1; i++) {
        kloglike.ReportLiteral(logger, "literal", i);
    }
}

internal static void logLocate() {
    for (nint i = 0; i < 1; i++) {
        last = kloglike.Locate("locate");
    }
}

internal static partial void run(Action f) {
    f();
    @string first = last;
    for (nint i = 0; i < 200; i++) {
        f();
    }
    time.Sleep(300 * time.Millisecond);
    f();
    fmt.Println(first, last == first);
}

internal static void main() {
    ref var logger = ref heap<logr.Logger>(logr.New(new sink()), out var Ꮡlogger);
    var b = Ꮡ(new bridge());

    var loggerʗ1 = logger;
    run([GoFunc("main.func1")] () => {
        logDirect(loggerʗ1);
    });
    var loggerʗ2 = logger;
    run([GoFunc("main.func2")] () => {
        logVerbose(loggerʗ2);
    });
    var loggerʗ3 = logger;
    run([GoFunc("main.func3")] () => {
        logVerboseDepth(loggerʗ3);
    });
    var bʗ1 = b;
    var loggerʗ4 = logger;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        logBridge(loggerʗ4, new bridgeжinfoer(bʗ1));
    });
    var loggerʗ5 = logger;
    run([GoFunc("main.func5")] () => {
        logHelper(loggerʗ5);
    });
    var loggerʗ6 = logger;
    run([GoFunc("main.func6")] () => {
        logCycle(loggerʗ6);
    });
    var loggerʗ7 = logger;
    run([GoFunc("main.func7")] () => {
        logExpr(loggerʗ7);
    });
    var loggerʗ8 = logger;
    run([GoFunc("main.func8")] () => {
        logReport(loggerʗ8);
    });
    var loggerʗ9 = logger;
    run([GoFunc("main.func9")] () => {
        logDispatch(loggerʗ9);
    });
    var loggerʗ10 = logger;
    run([GoFunc("main.func10")] () => {
        logLiteral(loggerʗ10);
    });
    run([GoFunc("main.func11")] () => {
        logLocate();
    });
}

} // end main_package
