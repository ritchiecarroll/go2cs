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

internal static partial nint pick(Func<nint> f) { return f(); }

internal static partial void literals() {
    var xs = slice<nint>([0, 0, 0]);
    nint k = 1;
    xs[pick([GoFunc("literals.func1")] () => k)]++;
    k = 2;
    xs[pick([GoFunc("literals.func2")] () => k)]--;
    ref var t = ref heap<C>(new C(0), out var Ꮡt);
    xs[pick([GoFunc("literals.func3")] () => Ꮡt.Value.n)]++;
    xs[store([GoFunc("literals.func4")] () => Ꮡt.Value.n)]++;
    t.n = 5;
    var evalᴛ1 = kept();
    fmt.Println(xs, k, evalᴛ1);
    for (nint i = 0; i < 2; xs[pick([GoFunc("literals.func5")] () => k)]++) {
        i++;
        k--;
    }
    fmt.Println(xs, k);

    var wants = slice<nint>(default);
    wants = append(wants, (nint)1, (nint)2, (nint)4);
    var seen = new map<nint, nint>{};
    foreach (var i in range(len(wants))) {
        var wantsʗ1 = wants;
        xs[pick([GoFunc("literals.func6")] () => wantsʗ1[i] % 3)]++;
        var wantsʗ2 = wants;
        seen[pick([GoFunc("literals.func7")] () => len(wantsʗ2) + i)]--;
    }
    var wantsʗ3 = wants;
    xs[store([GoFunc("literals.func8")] () => wantsʗ3[0])]++;
    wants[0] = 7;
    fmt.Println(xs, seen, kept());
    bool againᴛ1 = false;
    for (nint iᴛ1 = 0; ; againᴛ1 = true) {
        var i = iᴛ1;
        if (againᴛ1) {
            var wantsʗ4 = wants;
            xs[pick([GoFunc("literals.func9")] () => wantsʗ4[i] % 3)]--;
        }
        if (!(i < 2)) break;
        i++;
        iᴛ1 = i;
    }
    fmt.Println(xs);
}

internal static partial void main() {
    literals();
    var xs = slice<nint>([0, 0, 0, 0, 0]);
    var o = new C(1);
    var oʗ1 = o;
    xs[store([GoWrapper("C.Get-fm")] () => oʗ1.Get())]++;
    o.n = 9;
    fmt.Println(kept(), xs);

    o.n = 2;
    for (nint iΔ1 = 0; iΔ1 < 2; ) {
        iΔ1++;
        o.n += iΔ1;
        var oʗ2 = o;
        xs[store([GoWrapper("C.Get-fm")] () => oʗ2.Get())]--;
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
        xs[store([GoWrapper("C.Get-fm")] () => oʗ3.Get())]++; if (xs[0] != 0) {
            fmt.Println("if", xs);
        }
    }
    {
        var oʗ4 = o;
        xs[store([GoWrapper("C.Get-fm")] () => oʗ4.Get())]--;
        switch (xs[0]) {
        default: {
            fmt.Println("switch", xs);
            break;
        }}
    }

    var oʗ5 = o;
    var p = Ꮡ(xs, store([GoWrapper("C.Get-fm")] () => oʗ5.Get()));
    p.Value++;
    fmt.Println(p.Value);
}

} // end main_package
