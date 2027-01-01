namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct msg {
    internal @string s;
}

internal static nint calls;

internal static @string key() {
    calls++;
    return "a";
}

partial struct Session {
    internal nint n;
}

internal static void stdin(this ref Session s) { s.n += 1; }
internal static void stdout(this ref Session s) { s.n += 10; }

internal static @string show(this Session s) { return fmt.Sprint("n=", s.n); }

public delegate void F(ж<Session> _);
public delegate @string V(Session _);

internal static void commaOk() {
    var ch = new channel<ж<msg>>(1);
    ch.ᐸꟷ(Ꮡ(new msg("hi")));
    var (m, ok) = (ᐸꟷ(ch, ꟷ));
    fmt.Println("A1", m.s, ok);
    close(ch);
    (m, ok) = (ᐸꟷ(ch, ꟷ));
    fmt.Println("A1=", m == nil, ok);

    var mm = new map<@string, nint>{["a"] = 1};
    var (v, found) = (mm[key(), ꟷ]);
    fmt.Println("A2", v, found, calls);
    (v, found) = (mm["zz", ꟷ]);
    fmt.Println("A2=", v, found);

    var ms = new map<@string, @string>{["a"] = "x"};
    var (s, sfound) = (ms[key(), ꟷ]);
    fmt.Println("A2s", s, sfound, calls);

    any x = (nint)3;
    var (i, isInt) = (x._<nint>(ᐧ));
    fmt.Println("A3", i, isInt);
    var (str, isStr) = (x._<@string>(ᐧ));
    fmt.Println("A3s", str == ""u8, isStr);

    var mi = new map<@string, nint>{["a"] = 1};
    var (_, okB) = (mi["zz", ꟷ]);
    fmt.Println("A4", okB);

    var (a, b) = (two());
    fmt.Println("A5", a, b, twoCalls);

    var (vv, okΔ1) = (mi["a", ꟷ]); if (okΔ1) {
        fmt.Println("A6", vv, okΔ1);
    }

    var (lv, lok) = lookup(mi, "a");
    fmt.Println("A7", lv, lok);

    any node = Ꮡ(new msg("n"));
    var (pm, isMsg) = (node._<ж<msg>>(ᐧ));
    fmt.Println("C1", pm.s, isMsg);
    var c = new channel<nint>(1);
    c.ᐸꟷ(12);

    var (m2, ok2) = ᐸꟷ(c, ꟷ);
    fmt.Println("C2", m2, ok2);
    c.ᐸꟷ(7);
    var (m3, ok3) = ᐸꟷ(c, ꟷ);
    fmt.Println("C3", m3, ok3);
}

internal static partial void methodExprElems() {
    var s = Ꮡ(new Session());

    foreach (var (_, fn) in range(slice<F>([new F(((Action<ж<Session>>)(main_package.stdin))), new F(((Action<ж<Session>>)(main_package.stdout)))]))) {
        fn(s);
    }
    fmt.Println("B1", s.n);

    var arr = array<F>([new F(((Action<ж<Session>>)(main_package.stdin)))]);
    arr[0](s);
    var keyed = new slice<F>(2){[1] = new F(((Action<ж<Session>>)(main_package.stdout)))};
    keyed[1](s);
    fmt.Println("B2", s.n, keyed[0] == nil);

    foreach (var (_, f) in range(slice<V>([new V(((Func<Session, @string>)(main_package.show)))]))) {
        fmt.Println("B3", f(s.Value));
    }

    s.start();
    fmt.Println("B4", s.n);

    var mp = new map<@string, F>{["out"] = new F(((Action<ж<Session>>)(main_package.stdout)))};
    mp["out"](s);
    F g = new F(((Action<ж<Session>>)(main_package.stdin)));
    g(s);
    V h = new V(((Func<Session, @string>)(main_package.show)));
    fmt.Println("C4", h(s.Value));
}

[GoLocalName("L")] internal delegate void start_L(ж<Session> _);

internal static partial void start(this ж<Session> Ꮡs) {
    foreach (var (_, setupFd) in range(slice<start_L>([new start_L(((Action<ж<Session>>)(main_package.stdin))), new start_L(((Action<ж<Session>>)(main_package.stdout)))]))) {
        setupFd(Ꮡs);
    }
}

internal static void main() {
    commaOk();
    methodExprElems();
}

internal static nint twoCalls;

internal static (nint, @string) two() {
    twoCalls++;
    return (5, "five");
}

internal static (nint, bool) lookup<M>(M m, @string k)
    where M : /* ~map[string]int */ IMap<@string, nint>, ISupportMake<M>, new()
{
    var (v, ok) = (m[k, ꟷ]);
    return (v, ok);
}

} // end main_package
