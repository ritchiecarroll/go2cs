namespace go.CallerViaInterface;

using stacklib = go.CallerViaInterface.stacklib_package;
using go.CallerViaInterface;

partial class sinklib_package {

partial interface Sink {
    @string Info(nint depth, @string msg);
}

partial struct Logger {
    internal Sink sink;
    internal nint depth;
}

public static Logger New(Sink s) { return new Logger(sink: s); }

internal static partial @string Info⁔(/*this*/ Logger l, @string msg) {
    if (l.sink == nil) {
        return "no sink";
    }
    return l.sink.Info(l.depth, msg);
}

internal static Logger WithCallDepth⁔(/*this*/ Logger l, nint d) {
    l.depth += d;
    return l;
}

public static partial @string Emit(Func<@string, @string> f, @string msg) { return f(msg); }

partial struct Core {
    internal nint skip;
}

internal static partial @string check⁔(/*this*/ ref Core c, @string msg) { return msg + " "u8 + stacklib.Capture(c.skip + 2); }

internal static partial @string Info⁔(/*this*/ ref Core c, @string msg) { return c.check(msg); }

public static partial @string Stack(@string key) {
    key += ":"u8;
    return StackSkip(key, 1);
}

public static partial @string StackSkip(@string key, nint skip) {
    key += " "u8;
    return key + stacklib.Take(skip + 1);
}

} // end sinklib_package
