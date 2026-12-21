namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    internal nint n;
}

public static void Inc(this ref S s) { s.n++; }

partial struct Sl /*[]S*/;

internal static void parenDeref(this ref Sl r) {
    ((r))[1].Inc();
    var p = Ꮡ(((r)), 0);
    p.n += 10;
}

partial struct Arr /*[2]S*/;

internal static void parenDeref(this ref Arr r) {
    ((r))[1].Inc();
    ((r))[0].Inc();
}

internal static partial void parenIdent(this ref Arr r) {
    Ꮡ(r.Value, 1).Inc();
    var f = Ꮡ(r.Value, 0).Inc;
    f();
}

partial struct Ms /*map[@string, ж<S>]*/;

internal static void parenDeref(this ref Ms r) { ((r))["a"].Inc(); }

partial struct C {
    internal S x;
}

internal static ж<S> get(this ж<C> Ꮡc) { return Ꮡc.Ꮡx; }

internal static void bump(this ref C c) { c.x.n += 100; }

partial struct Cs /*[2]C*/;

internal static partial void indexCall(this ref Cs r) {
    (Ꮡ(r.Value, 1).get().Value).Inc();
    Ꮡ(r.Value, 0).bump();
    var f = Ꮡ(r.Value, 1).bump;
    f();
}

internal static void main() {
    var s = new Sl(new S[]{new(n: 1), new(n: 1)}.slice());
    s.parenDeref();
    fmt.Println("slice", s[0].n, s[1].n);

    var a = new Arr(new S[]{new(n: 1), new(n: 1)}.array());
    a.parenDeref();
    fmt.Println("array", a[0].n, a[1].n);
    a.parenIdent();
    fmt.Println("array paren", a[0].n, a[1].n);

    var m = new Ms(new map<@string, ж<S>>{["a"] = Ꮡ(new S(n: 1))});
    m.parenDeref();
    fmt.Println("map", m["a"].n);

    var c = new Cs(new C[]{new(x: new S(n: 1)), new(x: new S(n: 1))}.array());
    c.indexCall();
    fmt.Println("index-call", c[0].x.n, c[1].x.n);
}

} // end main_package
