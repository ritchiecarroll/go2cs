namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct C {
    internal nint n;
}

public static nint Get(this C c) { return c.n; }

partial struct box {
    internal array<nint> xs = new(9);
    internal nint at;
}

internal static nint bump(this ref box b) {
    b.at++;
    return 0;
}

internal static /*[9]*/ ж<array<nint>> arr(this ж<box> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.at++;
    return Ꮡb.Ꮡxs;
}

internal static Func<nint> kept;

internal static nint store(Func<nint> f) {
    kept = f;
    return 0;
}

internal static (nint, nint) two() { return (1, 2); }

internal static nint add(nint a, nint b) { return a + b; }

internal static void main() {
    var xs = slice<nint>([0, 0, 0, 0, 0]);
    var o = new C(1);
    var oʗ1 = o;
    xs[store(() => oʗ1.Get())]++;
    o.n = 9;
    fmt.Println(kept(), xs);

    o.n = 2;
    for (nint iΔ1 = 0; iΔ1 < 2; ) {
        iΔ1++;
        o.n += iΔ1;
        var oʗ2 = o;
        xs[store(() => oʗ2.Get())]--;
    }
    o.n = 9;
    fmt.Println(kept(), xs);

    ref var b = ref heap<box>(new box(), out var Ꮡb);
    var evalᴛ1 = b.bump();
    xs[b.at + evalᴛ1]++;
    fmt.Println(xs, b.at);
    var (ᴛ1, ᴛ2) = two();
    xs[add(ᴛ1, ᴛ2)]++;
    Ꮡb.arr().Value[b.at]++;
    Ꮡb.arr().Value[b.bump() + b.at]++;
    fmt.Println(xs, b);

    nint i = 1;
    var m = new map<@string, nint>{};
    @string k = "a";
    m[func([GoFunc("main.func1")] @string () => {
        i = 7;
        return k;
    })()]++;
    (Ꮡb.arr().Value)[1]++;
    fmt.Println(m, i, b);

    {
        var oʗ3 = o;
        xs[store(() => oʗ3.Get())]++; if (xs[0] != 0) {
            fmt.Println("if", xs);
        }
    }
    {
        var oʗ4 = o;
        xs[store(() => oʗ4.Get())]--;
        switch (xs[0]) {
        default: {
            fmt.Println("switch", xs);
            break;
        }}
    }

    var oʗ5 = o;
    var p = Ꮡ(xs, store(() => oʗ5.Get()));
    p.Value++;
    fmt.Println(p.Value);
}

} // end main_package
