namespace go.TypeNamedSystem;

using fmt = fmt_package;
using static go.TypeNamedSystem.dot_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using dot = go.TypeNamedSystem.dot_package;

partial class dotted_package {

partial interface named {
    @string Name();
}

partial interface upper {
    void Up();
}

partial struct wide {
    /*embed*/ public ж<Inner> Inner;
    internal Func<dot.Microsoft, Action> f;
}

partial struct Inner {
    internal dot.Microsoft sys;
}

internal static partial (@string, error) Run⁔(/*this*/ ref Inner i, Func<nint, @string> f) { return (f(i.sys(3).N), default); }

public static partial void Values() {
    var m = new dot.Microsoft([GoFunc("Values.func1")] (nint nΔ1) => {
        dot.System r = default;
        r.N = nΔ1;
        return r;
    });
    named n = new dot_Microsoftᴠnamed(m);
    fmt.Println(n.Name());
    var w = new wide(Ꮡ(new Inner(m)), [GoFunc("Values.func2")] (dot.Microsoft mΔ1) => [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Values.func2.1")] () => {
            fmt.Println(mΔ1(9).N);
        });
    var (ᴛ1, ᴛ2) = w.Run([GoFunc("Values.func3")] (nint nΔ2) => fmt.Sprint("run ", nΔ2));
    fmt.Println(ᴛ1, ᴛ2);
    w.f(m)();
    ref var x = ref heap<dot.System>(m(4), out var Ꮡx);
    upper u = new dot_Systemжupper(Ꮡx);
    u.Up();
    fmt.Println(x.N, x);
}

} // end dotted_package
