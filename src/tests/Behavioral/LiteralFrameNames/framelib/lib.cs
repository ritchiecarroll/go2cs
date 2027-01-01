namespace go.LiteralFrameNames;

using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class framelib_package {

partial struct counter {
    internal nint n;
}

partial struct gauge {
    internal nint v;
}

internal static partial @string Name⁔(/*this*/ ж<counter> Ꮡc) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*counter).Name.func1")] @string f() {
        Ꮡc.Value.n++;
        return here();
    }
    return f();
}

internal static partial @string Name⁔(/*this*/ gauge g) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("gauge.Name.func1")] @string f() {
        g.v++;
        return here();
    }
    return f();
}

public static partial @string CounterName() { return (Ꮡ(new counter())).Name(); }

public static partial @string GaugeName() { return new gauge().Name(); }

internal static partial @string here() {
    var (pc, _, _, _) = runtime.Caller(1);
    return runtime.FuncForPC(pc).Name();
}

} // end framelib_package
