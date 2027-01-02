namespace go.CallerSkipInASum;

using fmt = fmt_package;
using path = path_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class lib_package {

internal static @string name(uintptr pc, @string @file, nint line) {
    return fmt.Sprintf("%s %s:%d"u8, runtime.FuncForPC(pc).Name(), path.Base(@file), line);
}

public static partial @string Where(nint skip) {
    var (pc, @file, line, _) = runtime.Caller(skip + 1);
    return name(pc, @file, line);
}

public static partial @string Above(nint skip) {
    @string s = Where(skip + 1);
    return s;
}

public static partial @string Trace(nint skip) {
    var pcs = new slice<uintptr>(1);
    nint n = runtime.Callers(2 + skip, pcs);
    var (frame, _) = runtime.CallersFrames(pcs.slice(0, n)).Next();
    return name(frame.PC, frame.File, frame.Line);
}

public static partial @string Own() {
    @string s = Where(1);
    return s;
}

public static partial @string Own2() {
    @string s = own();
    return s;
}

internal static partial @string own() {
    @string s = Where(2);
    return s;
}

public static partial @string OwnUp() {
    @string s = Above(1);
    return s;
}

partial struct Logger {
    public nint Depth;
}

internal static partial @string output⁔(/*this*/ ref Logger l) {
    var (pc, @file, line, _) = runtime.Caller(l.Depth + 2);
    return name(pc, @file, line);
}

internal static partial @string Info⁔(/*this*/ ref Logger l) {
    @string s = l.output();
    return s;
}

internal static partial @string Print⁔(/*this*/ ref Logger l) {
    @string s = l.Info();
    return s;
}

public static partial Func<@string> Valuer(nint depth) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Valuer.func1")] () => {
        var (pc, @file, line, _) = runtime.Caller(depth);
        return name(pc, @file, line);
    };
}

} // end lib_package
