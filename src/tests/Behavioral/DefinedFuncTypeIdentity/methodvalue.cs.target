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
}

} // end main_package
