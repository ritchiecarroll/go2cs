namespace go;

using fmt = fmt_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using time = time_package;
using sinklib = CallerViaInterface.sinklib_package;
using CallerViaInterface;
using System.Runtime.CompilerServices;
using path;

partial class main_package {

internal static partial @string where(nint skip, @string msg) {
    var (_, @file, line, ok) = runtime.Caller(skip + 1);
    if (!ok) {
        return msg + " ???"u8;
    }
    return fmt.Sprintf("%s %s:%d"u8, msg, filepath.Base(@file), line);
}

partial struct valueSink {
    internal nint @base;
}

internal static partial @string Info(this valueSink s, nint depth, @string msg) { return where(s.@base + depth, msg); }

partial struct ptrSink {
    internal nint @base;
}

internal static partial @string Info(this ref ptrSink s, nint depth, @string msg) { return where(s.@base + depth, msg); }

partial interface localSink {
    @string Info(nint depth, @string msg);
}

internal static partial @string viaIface(localSink s, @string msg) { return s.Info(0, msg); }

internal static partial @string helper(sinklib.Logger l, @string msg) { return l.WithCallDepth(1).Info(msg); }

internal static partial void run(Func<@string> f) {
    @string first = f();
    for (nint i = 0; i < 200; i++) {
        f();
    }
    time.Sleep(300 * time.Millisecond);
    fmt.Println(first, f() == first);
}

internal static partial void main() {
    ref var vl = ref heap<sinklib.Logger>(sinklib.New(new valueSink(@base: 2)), out var Ꮡvl);
    ref var pl = ref heap<sinklib.Logger>(sinklib.New(new ptrSinkжSink(Ꮡ(new ptrSink(@base: 2)))), out var Ꮡpl);
    var core = Ꮡ(new sinklib.Core());

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => where(0, "direct"));
    var vlʗ1 = vl;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => vlʗ1.Info("value sink"));
    var plʗ1 = pl;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => plʗ1.Info("pointer sink"));
    var vlʗ2 = vl;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => helper(vlʗ2, "call depth"));
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => viaIface(new valueSink(@base: 2), "local value"));
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => viaIface(new ptrSinkжlocalSink(Ꮡ(new ptrSink(@base: 2))), "local pointer"));
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => sinklib.Emit([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7.1")] (@string msg) => where(2, msg), "func value"));
    var coreʗ1 = core;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => coreʗ1.Info("cross-package callers"));
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => sinklib.Stack("skip handed on"));
}

} // end main_package
