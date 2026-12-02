namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    internal nint n;
}

public static void Inc(this ref S s) { s.n++; }

partial struct N /*num:nint*/;

public static void Inc(this ref N n) { n += 10; }

partial struct G<T> {
    internal T v;
}

public static void Set<T>(this ref G<T> g, T v) { g.v = v; }

partial struct Inner {
    internal S f;
    internal N k;
    internal G<@string> g;
}
partial struct E {
    internal Inner e;
}
partial struct Outer {
    /*embed*/ public ж<E> E;
}

partial struct Deep {
    /*embed*/ public Outer Outer;
}

internal static Outer newOuter() { return new Outer(Ꮡ(new E(e: new Inner(f: new S(n: 1), k: 1)))); }

internal static readonly ж<Outer> Ꮡglobal = new StaticBox<Outer>(newOuter());
internal static ref Outer global => ref ((StaticBox<Outer>)Ꮡglobal).ValueSlot;

internal static void valueRecv(this Outer r) {
    var p = Ꮡ(r).of(Outer.Ꮡe).Ꮡf;
    p.n += 5;
}

internal static void viaParam(Outer r) {
    r.e.f.Inc();
    r.e.k.Inc();
}

internal static Outer /*r*/ viaResult() {
    Outer r = new(nil);

    r = newOuter();
    var p = Ꮡ(r).of(Outer.Ꮡe).Ꮡf;
    p.n += 100;
    return r;
}

internal static ж<S> kept;

internal static void keep(ж<S> p) { kept = p; }

partial struct M2 {
    internal S f;
}
partial struct M1 {
    internal M2 f;
}

partial struct Box {
    internal M1 m;
}

internal static ж<Box> box = Ꮡ(new Box(m: new M1(f: new M2(f: new S(n: 1)))));

internal static ж<Box> getBox() { return box; }

partial struct L2 {
    internal S f;
}
partial struct L1 {
    internal L2 f;
}
partial struct LS /*[]L1*/;
partial struct LP {
    internal ж<LS> p;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string setˢ = "set"u8;

internal static void main() {
    ref var r = ref heap<Outer>(newOuter(), out var Ꮡr);
    var p = Ꮡr.of(Outer.Ꮡe).Ꮡf;
    p.n += 5;
    fmt.Println("local", r.e.f.n);

    r.e.f.Inc();
    var inc = Ꮡr.of(Outer.Ꮡe).Ꮡf.Inc;
    inc();
    func([GoFunc("main.func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer(Ꮡr.of(Outer.Ꮡe).Ꮡf.Inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    fmt.Println("methods", r.e.f.n);

    r.e.k.Inc();
    var q = Ꮡr.of(Outer.Ꮡe).Ꮡk;
    q.Value += 1;
    var g = Ꮡr.of(Outer.Ꮡe).Ꮡg;
    g.Set(setˢ);
    r.e.g.Set(r.e.g.v + "!"u8);
    fmt.Println("leaves", r.e.k, r.e.g.v);

    keep(Ꮡr.of(Outer.Ꮡe).Ꮡf);
    kept.n = 42;
    fmt.Println("kept", r.e.f.n);

    var v = newOuter();
    v.valueRecv();
    viaParam(v);
    fmt.Println("recv+param", v.e.f.n, v.e.k);
    fmt.Println("result", viaResult().e.f.n);
    var gp = Ꮡglobal.of(Outer.Ꮡe).Ꮡf;
    gp.n = 7;
    fmt.Println("global", global.e.f.n);

    var all = slice<Outer>([newOuter(), newOuter()]);
    foreach (var (_, vᴛ1) in range(all)) {
        var o = vᴛ1;

        o.e.f.Inc();
    }
    for (nint i = 0; i < 2; i++) {
        var o = all[i];
        var w = Ꮡ(o).of(Outer.Ꮡe).Ꮡf;
        w.n += 10;
    }
    fmt.Println("range+loop", all[0].e.f.n, all[1].e.f.n);

    var d = new Deep(newOuter());
    var t = Ꮡ(d).of(Deep.Ꮡe).Ꮡf;
    t.n = 9;
    fmt.Println("deep", d.e.f.n);

    var m = new map<@string, ж<M1>>{["a"] = Ꮡ(new M1(f: new M2(f: new S(n: 1))))};
    m["a"].Ꮡf.Ꮡf.Inc();
    var mp = m["a"].Ꮡf.Ꮡf;
    mp.n += 5;
    fmt.Println("map", m["a"].f.f.n);

    var mo = new map<@string, ж<Outer>>{["a"] = Ꮡ(new Outer(Ꮡ(new E(e: new Inner(f: new S(n: 1))))))};
    mo["a"].of(Outer.Ꮡe).Ꮡf.Inc();
    var mop = mo["a"].of(Outer.Ꮡe).Ꮡf;
    mop.n += 5;
    fmt.Println("map embed", mo["a"].e.f.n);

    getBox().Ꮡm.Ꮡf.Ꮡf.Inc();
    var cp = getBox().Ꮡm.Ꮡf.Ꮡf;
    cp.n += 5;
    fmt.Println("call", box.m.f.f.n);

    ref var ls = ref heap<LS>(new LS(new L1[]{new(f: new L2(f: new S(n: 1))), new(f: new L2(f: new S(n: 1)))}.slice()), out var Ꮡls);
    var lp = new LP(p: Ꮡls);
    var sp = Ꮡ((lp.p.ValueSlot), 1).Ꮡf.Ꮡf;
    sp.n += 5;
    (lp.p.ValueSlot)[0].f.f.Inc();
    fmt.Println("slice", ls[0].f.f.n, ls[1].f.f.n);
}

} // end main_package
