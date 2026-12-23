namespace go;

using fmt = fmt_package;
using lib = ForeignDefinedEmbedNames.lib_package;
using ForeignDefinedEmbedNames;

partial class main_package {

partial struct lowG {
    internal nint id;
}
partial struct midG {
    /*embed*/ internal lowG lowG;
}
partial struct aG {
    /*embed*/ internal midG midG;
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.DB<nint> DB;
}
partial struct xG /*global::go.ForeignDefinedEmbedNames.lib_package.DB<@string>*/;
partial struct x2G<T> /*global::go.ForeignDefinedEmbedNames.lib_package.DB<T>*/;
partial struct x3G /*x2G<nint>*/;
partial struct x4G {
    /*embed*/ internal midG midG;
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.DB<@string> DB;
}
partial struct x5G {
    /*embed*/ internal x3G x3G;
}
partial struct x6G {
    /*embed*/ internal x4G x4G;
}
partial struct diG /*global::go.ForeignDefinedEmbedNames.lib_package.DI*/;
partial struct x7G {
    /*embed*/ internal midG midG;
    /*embed*/ internal diG diG;
}

partial struct lboxG<T> {
    /*embed*/ internal linG<T> linG;
}
partial struct linG<T> {
    public T Kind;
}
partial struct ldbG<T> /*lboxG<T>*/;

internal static @string Kind<T>(this ldbG<T> l) { return "ldb"; }

partial struct l2G<T> /*ldbG<T>*/;
partial struct l3G /*l2G<nint>*/;
partial struct l4G {
    /*embed*/ internal ldbG<nint> ldbG;
}
partial struct l5G {
    /*embed*/ internal l2G<@string> l2G;
}

internal static void generic() {
    ref var v = ref heap<aG>(new aG(new midG(new lowG(8)), lib.NewDB<nint>(3)), out var Ꮡv);
    v.id++;
    var pv = Ꮡv;
    pv.id++;
    pv.Val++;
    v.Val++;
    var evalᴛ1 = lib.IDOf(v.DB);
    var evalᴛ2 = v.DB.Kind();
    var evalᴛ3 = pv.Value.DB.Kind();
    fmt.Println(v.id, v.midG.id, evalᴛ1, v.Val, evalᴛ2, evalᴛ3, v.GInner.Kind);
    ref var s = ref heap<xG>((xG)lib.NewDB<@string>((@string)"s"), out var Ꮡs);
    s.Kind += "1"u8;
    var ps = Ꮡs;
    ps.Value.Kind += "2"u8;
    var evalᴛ4 = ((lib.DB<@string>)s).Kind();
    fmt.Println(s.Kind, s.Val, evalᴛ4);
    ref var t = ref heap<x2G<nint>>((x2G<nint>)lib.NewDB<nint>(5), out var Ꮡt);
    t.Kind++;
    var pt = Ꮡt;
    pt.Value.Kind++;
    ref var u = ref heap<x3G>((x3G)t, out var Ꮡu);
    u.Kind++;
    var pu = Ꮡu;
    pu.Value.Kind++;
    var q = pu.of(x3G.ᏑKind);
    q.Value++;
    fmt.Println(t.Kind, u.Kind, u.Val);
    ref var w = ref heap<x4G>(new x4G(new midG(new lowG(1)), lib.NewDB<@string>((@string)"w")), out var Ꮡw);
    w.id++;
    var pw = Ꮡw;
    pw.id++;
    w.GInner.Kind += "1"u8;
    pw.GInner.Kind += "2"u8;
    var evalᴛ5 = w.DB.Kind();
    fmt.Println(w.id, evalᴛ5, w.GInner.Kind, w.Val);
    ref var z = ref heap<x5G>(new x5G(u), out var Ꮡz);
    z.Kind++;
    var pz = Ꮡz;
    pz.Value.Kind++;
    ref var y = ref heap<x6G>(new x6G(w), out var Ꮡy);
    y.GInner.Kind += "3"u8;
    y.id++;
    var py = Ꮡy;
    py.GInner.Kind += "4"u8;
    py.id++;
    var evalᴛ6 = y.x4G.DB.Kind();
    fmt.Println(z.Kind, evalᴛ6, y.GInner.Kind, y.id);
    ref var d = ref heap<x7G>(new x7G(new midG(new lowG(40)), (diG)lib.NewDI(9)), out var Ꮡd);
    d.id++;
    d.Kind++;
    var pd = Ꮡd;
    pd.id++;
    pd.Value.Kind++;
    fmt.Println(d.id, d.Kind, d.Val);
    var l = new ldbG<nint>(new lboxG<nint>(new linG<nint>(1)));
    ref var m = ref heap<l2G<nint>>((l2G<nint>)l, out var Ꮡm);
    m.Kind++;
    var pm = Ꮡm;
    pm.Value.Kind++;
    ref var n = ref heap<l3G>((l3G)m, out var Ꮡn);
    n.Kind++;
    var pn = Ꮡn;
    pn.Value.Kind++;
    ref var o = ref heap<l4G>(new l4G(l), out var Ꮡo);
    var po = Ꮡo;
    po.Value.linG.Kind++;
    ref var p = ref heap<l5G>(new l5G(new l2G<@string>(new lboxG<@string>(new linG<@string>("p")))), out var Ꮡp);
    p.Kind += "1"u8;
    var pp = Ꮡp;
    pp.Value.Kind += "2"u8;
    var evalᴛ7 = l.Kind();
    var evalᴛ8 = o.Kind();
    var evalᴛ9 = po.Kind();
    fmt.Println(evalᴛ7, m.Kind, n.Kind, evalᴛ8, evalᴛ9, o.linG.Kind, p.Kind);
}

} // end main_package
