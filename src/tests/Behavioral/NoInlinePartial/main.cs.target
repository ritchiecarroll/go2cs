namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static partial @string here() {
    var (pc, _, _, ok) = runtime.Caller(1);
    if (!ok) {
        return "<no caller>";
    }
    return runtime.FuncForPC(pc).Name();
}

internal static partial @string plain() { return here(); }

internal static partial @string variadic(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    return here();
}

internal static partial (@string name, nint n) pair() {
    var (pc, _, _, _) = runtime.Caller(0);
    return (runtime.FuncForPC(pc).Name(), 1);
}

internal static partial @string generic<T>(T x) { return here(); }

partial struct counter {
    internal nint n;
}

internal static partial @string ptr(this ref counter c) { return here(); }

internal static partial @string val(this counter c) { return here(); }

partial struct box<T> {
    internal T v;
}

internal static partial @string get<T>(this ref box<T> b) { return here(); }

internal static @string fromInit;

[MethodImpl(MethodImplOptions.NoInlining)] internal static void init() {
    var (pc, _, _, _) = runtime.Caller(0);
    fromInit = runtime.FuncForPC(pc).Name();
}

internal static partial void main() {
    var c = Ꮡ(new counter());
    var b = Ꮡ(new box<nint>(v: 1));

    var lit = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] @string () => here();
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] @string call(Func<@string> f) => f();

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] @string local() {
        var (pc, _, _, _) = runtime.Caller(0);
        return runtime.FuncForPC(pc).Name();
    }

    var (name, n) = pair();

    fmt.Println(plain());
    fmt.Println(variadic(1, 2));
    fmt.Println(name, n);
    fmt.Println(generic<nint>(1));
    fmt.Println(c.ptr());
    fmt.Println(c.val());
    fmt.Println(b.get());
    fmt.Println(fromInit);
    fmt.Println(call(lit));
    fmt.Println(local());
}

} // end main_package
