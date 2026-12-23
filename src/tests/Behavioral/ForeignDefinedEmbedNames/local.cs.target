namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct innerL {
    public nint Mark;
}

partial struct wrapL {
    /*embed*/ internal innerL innerL;
}

partial struct namedL /*wrapL*/;

internal static @string Mark(this namedL n) { return "method"; }

partial struct outerL /*namedL*/;
partial struct outer2L /*outerL*/;

partial struct ptrsL {
    /*embed*/ internal ж<innerL> innerL;
}
partial struct pnamedL /*ptrsL*/;

internal static @string Mark(this ref pnamedL n) { return "pmethod"; }

partial struct pouterL /*pnamedL*/;

partial struct ownL {
    /*embed*/ internal innerL innerL;
}

internal static @string Mark(this ownL o) { return "own"; }

partial struct overL /*ownL*/;

internal static void definedLocal() {
    var n = new namedL(new wrapL(new innerL(1)));
    fmt.Println(n.Mark(), n.innerL.Mark);
    ref var o = ref heap<outerL>((outerL)n, out var Ꮡo);
    o.Mark++;
    var p = Ꮡo;
    p.Value.Mark++;
    (Ꮡo.of(outerL.ᏑMark)).Value += 1;
    var q = p.of(outerL.ᏑMark);
    q.Value++;
    var evalᴛ1 = ((namedL)o).Mark();
    fmt.Println(o.Mark, (~p).Mark, evalᴛ1, o);
    var o2 = (outer2L)o;
    o2.Mark++;
    fmt.Println(o2.Mark, o.Mark);
    ref var po = ref heap<pouterL>(new pouterL(new ptrsL(Ꮡ(new innerL(5)))), out var Ꮡpo);
    po.Mark++;
    var pp = Ꮡpo;
    pp.Value.Mark++;
    var r = pp.of(pouterL.ᏑMark);
    r.Value++;
    var pn = (pnamedL)po;
    var evalᴛ2 = pn.Mark();
    fmt.Println(po.Mark, (~pp).Mark, evalᴛ2);
    ref var v = ref heap<overL>(new overL(new ownL(new innerL(7))), out var Ꮡv);
    v.Mark++;
    var pv = Ꮡv;
    pv.Value.Mark++;
    (Ꮡv.of(overL.ᏑMark)).Value += 1;
    var evalᴛ3 = ((ownL)v).Mark();
    fmt.Println(v.Mark, evalᴛ3);
}

} // end main_package
