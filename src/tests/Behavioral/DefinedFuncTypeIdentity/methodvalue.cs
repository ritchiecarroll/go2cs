namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate nint NF();

public static nint Peek(this NF f) { return f() + 100; }

partial struct counter {
    internal nint n;
}

internal static nint Get(this counter c) { return c.n; }

internal static nint seven() { return 7; }

internal static nint useNF(NF f) { return f.Peek(); }

partial struct lexer {
    internal nint steps;
}

internal delegate stateFn stateFn(ж<lexer> _);

internal static @string Name(this stateFn s) { return "state"; }

internal static stateFn lexStart(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.steps++;
    return lexEnd;
}

internal static stateFn lexEnd(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.steps += 10;
    return default;
}

public delegate @string innerHandler(nint _);

public delegate innerHandler Middleware(innerHandler _);

public static @string Name(this Middleware m) { return "middleware"; }

internal static innerHandler loud(innerHandler h) {
    return [GoFunc("loud.func1")] (nint n) => h(n) + "!"u8;
}

internal static @string echo(nint n) { return fmt.Sprint(n); }

internal delegate pong ping(ж<lexer> _);

internal delegate ping pong(ж<lexer> _);

internal static pong pingStart(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.steps += 100;
    return pongEnd;
}

internal static ping pongEnd(ж<lexer> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    l.steps += 1000;
    return default;
}

internal static void methodValueLocals() {
    var c = new counter(4);
    
    var cʗ1 = c;
    var tg = () => cʗ1.Get();
    fmt.Printf("method value local: %%T=%T\n"u8, (tg).OrTypedNilFunc());
    switch (((any)(tg).OrTypedNilFunc()).type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<NF>(out var _): {
        fmt.Println("method value local switch: NF");
        break;
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<nint>>(out var _): {
        fmt.Println("method value local switch: unnamed");
        break;
    }}

    Func<nint> f = tg;
    var fs = slice<Func<nint>>([tg]);
    fmt.Println("method value local uses", tg(), f(), fs[0](), builtin.NilSafeDelegateConversion<NF, Func<nint>>(tg)(), builtin.NilSafeDelegateConversion<NF, Func<nint>>(tg).Peek(), useNF(builtin.NilSafeDelegateConversion<NF, Func<nint>>(tg)));

    var sv = seven;
    fmt.Printf("func local: %%T=%T %d\n"u8, (sv).OrTypedNilFunc(), sv());
    Func<nint> g = sv;
    fmt.Println("func local uses", g(), slice<Func<nint>>([sv])[0](), builtin.NilSafeDelegateConversion<NF, Func<nint>>(sv).Peek());

    var l = Ꮡ(new lexer());
    stateFn st = lexStart;
    while (st != nil) {
        st = st(l);
    }
    fmt.Println("state machine", l.steps);

    var mw = loud;
    fmt.Printf("middleware local: %%T=%T\n"u8, (mw).OrTypedNilFunc());
    switch (((any)(mw).OrTypedNilFunc()).type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Middleware>(out var _): {
        fmt.Println("middleware local switch: Middleware");
        break;
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Func<innerHandler, innerHandler>>(out var _): {
        fmt.Println("middleware local switch: unnamed");
        break;
    }}

    Func<innerHandler, innerHandler> wrap = mw;
    var wraps = slice<Func<innerHandler, innerHandler>>([mw]);
    fmt.Println("middleware local uses", mw(new innerHandler(echo))(1), wrap(new innerHandler(echo))(2), wraps[0](new innerHandler(echo))(3), builtin.NilSafeDelegateConversion<Middleware, Func<innerHandler, innerHandler>>(mw).Name());

    ping pp = pingStart;
    var nx = pp(l);
    while (nx != nil) {
        pp = nx(l);
        nx = default;
        if (pp != nil) {
            nx = pp(l);
        }
    }
    fmt.Println("ping pong", l.steps);
}

} // end main_package
