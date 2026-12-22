namespace go;

using fmt = fmt_package;
using hoplib = CrossPackagePointerEmbedHop.hoplib_package;
using CrossPackagePointerEmbedHop;

partial class main_package {

partial struct Outer {
    /*embed*/ public ж<CrossPackagePointerEmbedHop.hoplib_package.EI> EI;
}

partial struct Handler {
    /*embed*/ public CrossPackagePointerEmbedHop.hoplib_package.Session Session;
}

internal static slice<ж<Outer>> kept;

internal static void keep(ж<Outer> o) { kept = append(kept, o); }

internal static void deferHop(map<@string, ж<Outer>> mo) { GoFrame ᒐ = default; try {
    var moʗ1 = mo;
    defer(moʗ1["a"].of(Outer.ᏑIn).ᏑS.Inc, ref ᒐ);
    mo["a"].EI = Ꮡ(new hoplib.EI());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ref var o = ref heap<Outer>(new Outer(Ꮡ(new hoplib.EI())), out var Ꮡo);
    keep(Ꮡo);
    var old = o.EI;
    var p = Ꮡo.of(Outer.ᏑIn).ᏑS;
    o.EI = Ꮡ(new hoplib.EI());
    p.Inc();
    fmt.Println("address", old.In.S.N, o.In.S.N);

    var mo = new map<@string, ж<Outer>>{["a"] = Ꮡ(new Outer(Ꮡ(new hoplib.EI())))};
    var first = mo["a"].EI;
    deferHop(mo);
    fmt.Println("defer", first.In.S.N, mo["a"].In.S.N);

    ref var q = ref heap<Outer>(new Outer(Ꮡ(new hoplib.EI())), out var Ꮡq);
    keep(Ꮡq);
    var qold = q.EI;
    var f = Ꮡq.of(Outer.ᏑIn).ᏑS.Inc;
    q.EI = Ꮡ(new hoplib.EI());
    f();
    fmt.Println("method value", qold.In.S.N, q.In.S.N);

    var h = Ꮡ(new Handler(new hoplib.Session(EI: Ꮡ(new hoplib.EI()))));
    var hold = h.EI;
    var hp = h.of(Handler.ᏑIn).ᏑS;
    var hf = h.of(Handler.ᏑIn).ᏑS.Inc;
    h.EI = Ꮡ(new hoplib.EI());
    hp.Inc();
    hf();
    fmt.Println("value embed", hold.In.S.N, h.In.S.N, hp == hold.ᏑIn.ᏑS);
}

} // end main_package
