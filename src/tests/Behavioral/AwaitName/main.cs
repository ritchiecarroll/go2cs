namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static nint @await(channel<nint> c) {
    return ᐸꟷ(c);
}

partial struct gate {
    internal nint @await;
    internal channel<nint> c;
}

internal static nint Await(this ref gate g) {
    var evalᴛ1 = ᐸꟷ(g.c);
    return g.@await + evalᴛ1;
}

partial interface waiter {
    nint @await(nint n);
}

partial struct door {
    internal channel<nint> c;
}

internal static nint await⁔(/*this*/ door d, nint n) { return n + ᐸꟷ(d.c); }

internal static nint param(channel<nint> @await) {
    nint v = ᐸꟷ(@await);
    return v + len(@await);
}

internal static (nint @await, error err) result(channel<nint> c) {
    nint @await = default;
    error err = default;

    @await = ᐸꟷ(c);
    @await++;
    return (@await, err);
}

internal static partial nint local(channel<nint> c) {
    nint @await = 10;
    var cʗ1 = c;
    [GoFunc("local.func1")] nint f() {
        var evalᴛ1 = ᐸꟷ(cʗ1);
        @await += evalᴛ1;
        return @await;
    }
    return f() + @await;
}

internal static nint /*sum*/ loop(channel<nint> c) {
    nint sum = default;

@await:
    for (;;) {
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var @await, out var ok): {
            if (!ok) {
                goto break_await;
            }
            sum += @await;
            break;
        }}
continue_await:;
    }
break_await:;
    foreach (var @await in range(3)) {
        sum += @await;
    }
    return sum;
}

internal static void send(channel<nint> c, params ꓸꓸꓸnint valuesʗp) {
    var values = valuesʗp.sslice();

    foreach (var (_, v) in range(values)) {
        c.ᐸꟷ(v);
    }
}

internal static void relay(channel<nint> @in, channel<nint> @out) {
    @out.ᐸꟷ(@await(@in));
}

internal static partial void main() {
    var c = new channel<nint>(0);

    goǃ(ᴛ1 => send(ᴛ1, 1), c);
    fmt.Println("function", @await(c));

    var @out = new channel<nint>(0);
    goǃ(relay, c, @out);
    goǃ(ᴛ1 => send(ᴛ1, 2), c);
    fmt.Println("goroutine", @await(@out));

    var f = @await;
    goǃ(ᴛ1 => send(ᴛ1, 3), c);
    fmt.Println("value", f(c));

    var g = Ꮡ(new gate(@await: 40, c: c));
    goǃ(ᴛ1 => send(ᴛ1, 4), c);
    fmt.Println("field", g.Await(), g.@await);

    waiter w = new door(c);
    goǃ(ᴛ1 => send(ᴛ1, 5), c);
    fmt.Println("interface", w.@await(50));

    goǃ(ᴛ1 => send(ᴛ1, 6), c);
    fmt.Println("parameter", param(c));

    goǃ(ᴛ1 => send(ᴛ1, 7), c);
    var (awaitΔ1, err) = result(c);
    fmt.Println("result", awaitΔ1, err);

    goǃ(ᴛ1 => send(ᴛ1, 8), c);
    fmt.Println("local", local(c));

    var d = new channel<nint>(0);
    var dʗ1 = d;
    goǃ([GoFunc("main.func1")] () => {
        send(dʗ1, 1, 2, 3);
        close(dʗ1);
    });
    fmt.Println("loop", loop(d));
}

} // end main_package
