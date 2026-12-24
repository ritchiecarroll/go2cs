namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct position {
    internal nint line, col;
}

partial struct expr {
    internal position pos;
    internal any Δexpr;
}

partial struct andExpr /*expr*/;
partial struct notExpr /*expr*/;
partial struct deepExpr /*notExpr*/;

partial struct rule {
    internal @string name;
    internal any expr;
}

[GoLazy] partial class lazyᴛgrammar { internal static slice<ж<rule>> grammar = [
    Ꮡ(new rule(name: "a", expr: Ꮡ(new andExpr(new expr(pos: new position(1, 2), Δexpr: Ꮡ(new notExpr(new expr(Δexpr: new deepExpr(new expr(new position(line: 3), (@string)"x")))))))))),
    Ꮡ(new rule("b", new expr(Δexpr: (nint)5)))
]; }

internal static @string walk(any e) {
    switch (e.type()) {
    case ж<andExpr> eΔ1: {
        var evalᴛ1 = walk((~eΔ1).Δexpr);
        return fmt.Sprint("and ", (~eΔ1).pos.line, " (", evalᴛ1, ")");
    }
    case ж<notExpr> eΔ1: {
        var evalᴛ2 = walk((~eΔ1).Δexpr);
        return fmt.Sprint("not ", (~eΔ1).pos, " (", evalᴛ2, ")");
    }
    case deepExpr eΔ1: {
        return fmt.Sprint("deep ", eΔ1.pos.line, " ", eΔ1.Δexpr);
    }
    case expr eΔ1: {
        return fmt.Sprint("expr ", eΔ1.Δexpr);
    }}

    return fmt.Sprint(e);
}

partial struct Duration {
    /*embed*/ public time_package.Duration ΔDuration;
}
partial struct Timeout /*Duration*/;

// Go method set entry for 'Timeout.Abs()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static time.Duration Abs(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Abs();

// Go method set entry for 'Timeout.Hours()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static float64 Hours(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Hours();

// Go method set entry for 'Timeout.Microseconds()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static int64 Microseconds(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Microseconds();

// Go method set entry for 'Timeout.Milliseconds()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static int64 Milliseconds(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Milliseconds();

// Go method set entry for 'Timeout.Minutes()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static float64 Minutes(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Minutes();

// Go method set entry for 'Timeout.Nanoseconds()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static int64 Nanoseconds(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Nanoseconds();

// Go method set entry for 'Timeout.Round()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static time.Duration Round(this Timeout recvᴛ, time.Duration m) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Round(m);

// Go method set entry for 'Timeout.Seconds()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static float64 Seconds(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Seconds();

// Go method set entry for 'Timeout.String()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string String(this Timeout recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.String();

// Go method set entry for 'Timeout.Truncate()', which Duration promotes from an embedded field; Timeout is defined over it.
[global::go.GoPromoted(Depth = 1)] public static time.Duration Truncate(this Timeout recvᴛ, time.Duration m) => global::System.Runtime.CompilerServices.Unsafe.As<Timeout, Duration>(ref recvᴛ).ΔDuration.Truncate(m);

internal static void definedOver() {
    foreach (var (_, r) in range(grammar)) {
        var evalᴛ1 = walk(r.expr);
        fmt.Println(r.name, evalᴛ1);
    }

    ref var x = ref heap<expr>(new expr(Δexpr: (nint)1), out var Ꮡx);
    var y = (notExpr)x;
    y.Δexpr = (@string)"y";
    var p = Ꮡx.ᏑΔexpr;
    p.ValueSlot = (nint)3;
    fmt.Println(x, y, ((expr)y).Δexpr, x == new expr(Δexpr: (nint)3));
    fmt.Printf("%+v %T\n"u8, y, y);

    var d = new Timeout(new Duration(time.Second));
    d.ΔDuration += time.Minute;
    fmt.Println(d.ΔDuration, ((Duration)d).ΔDuration.Seconds(), new Timeout(new Duration(ΔDuration: 5)).ΔDuration);
}

} // end main_package
