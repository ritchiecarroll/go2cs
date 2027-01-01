namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct innerM {
    public nint Mark;
    internal nint other;
}

partial struct midM {
    /*embed*/ internal innerM innerM;
}

internal static @string Mark(this midM m) { return "mid"; }

partial struct baseM {
    /*embed*/ internal midM midM;
}

partial struct overM /*baseM*/;

// Go method set entry for 'overM.Mark()', which baseM promotes from an embedded field; overM is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Mark(this overM recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overM, baseM>(ref recvᴛ).midM.Mark();

partial struct topM {
    /*embed*/ internal overM overM;
}

partial struct top2M {
    /*embed*/ internal ж<topM> topM;
}

partial struct lowM {
    public @string Mark;
}
partial struct low2M {
    /*embed*/ internal lowM lowM;
}
partial struct low3M {
    /*embed*/ internal low2M low2M;
}
partial struct low4M {
    /*embed*/ internal low3M low3M;
}
partial struct low5M {
    /*embed*/ internal low4M low4M;
}

partial struct bothM {
    /*embed*/ internal low5M low5M;
    /*embed*/ internal topM topM;
}

partial struct dtopM /*topM*/;

// Go method set entry for 'dtopM.Mark()', which topM promotes from an embedded field; dtopM is defined over it.
[global::go.GoPromoted(Depth = 2)] internal static @string Mark(this dtopM recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<dtopM, topM>(ref recvᴛ).overM.midM.Mark();

partial struct a9 {
    /*embed*/ internal innerM innerM;
}
partial struct a12M /*a9*/;

internal static @string Mark(this a12M a) { return "a12"; }

partial struct a15M {
    /*embed*/ internal a12M a12M;
}
partial struct a16M /*a15M*/;

// Go method set entry for 'a16M.Mark()', which a15M promotes from an embedded field; a16M is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Mark(this a16M recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<a16M, a15M>(ref recvᴛ).a12M.Mark();
partial struct a17M {
    /*embed*/ internal ж<a12M> a12M;
}

partial interface markerM {
    @string Mark();
}

internal static partial void embeddedLocal() {
    ref var t = ref heap(new topM(), out var Ꮡt);
    t.innerM.Mark = 3;
    var p = Ꮡt;
    p.Value.other = 4;
    p.Value.innerM.Mark++;
    fmt.Println(t.Mark(), p.Mark(), t.innerM.Mark, (~p).other);
    ref var t2 = ref heap<top2M>(new top2M(Ꮡt), out var Ꮡt2);
    var p2 = Ꮡt2;
    p2.Value.other++;
    fmt.Println(t2.Mark(), p2.Mark(), t2.innerM.Mark, (~p2).other, t.other);
    ref var b = ref heap<bothM>(new bothM(topM: t), out var Ꮡb);
    var pb = Ꮡb;
    pb.Value.other++;
    pb.lowM.Mark = "low";
    fmt.Println(b.Mark(), pb.Mark(), pb.lowM.Mark, b.other);
    ref var d = ref heap<dtopM>((dtopM)t, out var Ꮡd);
    var pd = Ꮡd;
    pd.Value.other++;
    fmt.Println(d.Mark(), pd.Mark(), (~pd).innerM.Mark, d.other);
    ref var a = ref heap<a15M>(new a15M(new a12M(new a9(new innerM(7, 8)))), out var Ꮡa);
    var pa = Ꮡa;
    pa.Value.other++;
    ref var e = ref heap<a16M>((a16M)a, out var Ꮡe);
    var pe = Ꮡe;
    pe.Value.other++;
    var evalᴛ1 = a.Mark();
    var evalᴛ2 = pa.Mark();
    var evalᴛ3 = e.Mark();
    var evalᴛ4 = pe.Mark();
    fmt.Println(evalᴛ1, evalᴛ2, a.innerM.Mark, a.other, evalᴛ3, evalᴛ4, e.other);
    ref var g = ref heap<a17M>(new a17M(Ꮡa.Ꮡa12M), out var Ꮡg);
    var pg = Ꮡg;
    pg.Value.other++;
    pg.Value.innerM.Mark++;
    fmt.Println(g.Mark(), pg.Mark(), a.other, a.innerM.Mark);
    foreach (var (_, m) in range(slice<markerM>([t, new topMжmarkerM(p), t2, new top2MжmarkerM(p2), b, new bothMжmarkerM(pb), d, new dtopMжmarkerM(pd), a, new a15MжmarkerM(pa), e, new a16MжmarkerM(pe), g, new a17MжmarkerM(pg)]))) {
        fmt.Print(m.Mark(), " ");
    }
    fmt.Println();
    var recvʗ1 = pg.Value.a12M.Value;
    var f = [GoWrapper("a12M.Mark-fm")] () => recvʗ1.Mark();
    fmt.Println(f(), ((Func<markerM, @string>)([GoWrapper("markerM.Mark")] (p0) => builtin.wrapperRecv(p0).Mark()))(a));
}

} // end main_package
