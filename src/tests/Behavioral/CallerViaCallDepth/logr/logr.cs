namespace go.github.com.go_logr;

using ꓸꓸꓸany = variadic<any>;

partial class logr_package {

partial interface LogSink {
    void Info(nint depth, @string msg, params ꓸꓸꓸany keysAndValuesʗp);
}

partial struct Logger {
    internal LogSink sink;
    internal nint depth;
}

public static Logger New(LogSink sink) { return new Logger(sink: sink); }

internal static Logger WithCallDepth⁔(/*this*/ Logger l, nint depth) {
    l.depth += depth;
    return l;
}

internal static partial void Info⁔(/*this*/ Logger l, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp;

    if (l.sink == nil) {
        return;
    }
    l.sink.Info(l.depth, msg, keysAndValues.ꓸꓸꓸ);
}

} // end logr_package
