namespace go;

using fmt = fmt_package;
using lib = ForeignDefinedEmbedNames.lib_package;
using lib2 = ForeignDefinedEmbedNames.lib2_package;
using ForeignDefinedEmbedNames;

partial class main_package {

partial struct low {
    internal nint id;
}
partial struct mid {
    /*embed*/ internal low low;
}
partial struct b {
    /*embed*/ internal mid mid;
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.Def Def;
}
partial struct b2 {
    /*embed*/ internal mid mid;
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.Def2 Def2;
}
partial struct b3 {
    /*embed*/ internal mid mid;
    /*embed*/ public ж<ForeignDefinedEmbedNames.lib_package.Def> Def;
}
partial struct b4 {
    /*embed*/ internal mid mid;
    /*embed*/ public ForeignDefinedEmbedNames.lib2_package.D D;
}
partial struct myDef /*global::go.ForeignDefinedEmbedNames.lib_package.Def*/;
partial struct b5 {
    /*embed*/ internal mid mid;
    /*embed*/ internal myDef myDef;
}

partial struct x /*global::go.ForeignDefinedEmbedNames.lib_package.MD*/;
partial struct x2 /*x*/;
partial struct px /*global::go.ForeignDefinedEmbedNames.lib_package.PMD*/;
partial struct xo /*global::go.ForeignDefinedEmbedNames.lib_package.Own*/;
partial struct xe /*global::go.ForeignDefinedEmbedNames.lib2_package.E*/;
partial struct xg /*global::go.ForeignDefinedEmbedNames.lib2_package.G*/;

// Go method set entry for 'xg.Kind()', which G promotes from an embedded field; xg is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Kind(this xg recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<xg, lib2.G>(ref recvᴛ).MD.Kind();

// Go method set entry for 'xg.Kinds()', which G promotes from an embedded field; xg is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Kinds(this xg recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<xg, lib2.G>(ref recvᴛ).MD.Kinds();
partial struct hx {
    /*embed*/ internal x x;
}
partial struct hm {
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.MD MD;
}
partial struct hmLow {
    /*embed*/ internal hm hm;
    /*embed*/ internal deep deep;
}
partial struct y /*global::go.ForeignDefinedEmbedNames.lib_package.Wrap*/;

internal static @string Kind(this y v) { return "y"; }

partial struct y2 /*y*/;
partial struct y3 {
    /*embed*/ internal y2 y2;
}
partial struct y4 {
    /*embed*/ internal y y;
}
partial struct plain {
    /*embed*/ internal mid mid;
    /*embed*/ public ForeignDefinedEmbedNames.lib_package.Base Base;
}
partial struct d1 /*global::go.ForeignDefinedEmbedNames.lib_package.Base*/;
partial struct d2 /*d1*/;
partial struct d3 {
    /*embed*/ internal d2 d2;
}

partial struct deep {
    /*embed*/ internal deep1 deep1;
}
partial struct deep1 {
    /*embed*/ internal deep2 deep2;
}
partial struct deep2 {
    public @string Kind;
}

partial interface kinder {
    @string Kind();
}

internal static void main() {
    foreign();
    definedLocal();
    embeddedLocal();
    generic();
    ownMethods();
    throughPointers();
}

internal static partial void foreign() {
    ref var v = ref heap<b>(new b(new mid(new low(8)), lib.NewDef("def")), out var Ꮡv);
    fmt.Println(v.id, v.Name);
    v.id = 80;
    var pv = Ꮡv;
    pv.id++;
    pv.Name += "+"u8;
    var evalᴛ1 = lib.ID(v.Def);
    fmt.Println(v.mid.low.id, evalᴛ1, v.Name);
    ref var v2 = ref heap<b2>(new b2(new mid(new low(8)), (lib.Def2)lib.NewDef("def2")), out var Ꮡv2);
    v2.id++;
    var p2 = Ꮡv2;
    p2.id++;
    var evalᴛ2 = lib.ID((lib.Def)v2.Def2);
    fmt.Println(v2.id, v2.mid.id, v2.Name, evalᴛ2);
    ref var d = ref heap<lib.Def>(lib.NewDef("ptr"), out var Ꮡd);
    ref var v3 = ref heap<b3>(new b3(new mid(new low(8)), Ꮡd), out var Ꮡv3);
    v3.id++;
    var p3 = Ꮡv3;
    p3.id++;
    p3.Name += "+"u8;
    var evalᴛ3 = lib.ID(d);
    fmt.Println(v3.id, v3.mid.id, d.Name, evalᴛ3);
    ref var v4 = ref heap<b4>(new b4(new mid(new low(8)), new lib2.D(new lib.Base(Name: "d"))), out var Ꮡv4);
    var p4 = Ꮡv4;
    p4.id++;
    fmt.Println(v4.id, p4.Name);
    ref var v5 = ref heap<b5>(new b5(new mid(new low(8)), (myDef)lib.NewDef("my")), out var Ꮡv5);
    var p5 = Ꮡv5;
    p5.id++;
    v5.id++;
    var evalᴛ4 = lib.ID((lib.Def)v5.myDef);
    fmt.Println(v5.id, (~p5).Name, evalᴛ4);

    ref var a = ref heap<x>((x)lib.NewMD(1), out var Ꮡa);
    a.Kind++;
    var pa = Ꮡa;
    pa.Value.Kind++;
    var q = pa.of(x.ᏑKind);
    q.Value++;
    var evalᴛ5 = ((lib.MD)a).Kind();
    var evalᴛ6 = ((lib.MD)a).Kinds();
    fmt.Println(a.Kind, evalᴛ5, evalᴛ6);
    ref var a2 = ref heap<x2>((x2)a, out var Ꮡa2);
    a2.Kind++;
    var pa2 = Ꮡa2;
    pa2.Value.Kind++;
    fmt.Println(a2.Kind);
    ref var pm = ref heap<px>((px)lib.NewPMD(5), out var Ꮡpm);
    pm.Kind++;
    var pp = Ꮡpm;
    pp.Value.Kind++;
    fmt.Println(pm.Kind);
    ref var o = ref heap<xo>(new xo(new lib.Own(new lib.Inner(Kind: 3))), out var Ꮡo);
    o.Kind++;
    var po = Ꮡo;
    po.Value.Kind++;
    fmt.Println(o.Kind);
    ref var e = ref heap<xe>((xe)lib2.NewE(9), out var Ꮡe);
    e.Kind++;
    var pe = Ꮡe;
    pe.Value.Kind++;
    fmt.Println(e.Kind);
    ref var g = ref heap<xg>((xg)new lib2.G(new lib2.F(lib.NewMD(6))), out var Ꮡg);
    var pg = Ꮡg;
    fmt.Println(g.MD.Kind(), pg.Value.MD.Kind(), g.Inner.Kind);
    ref var h = ref heap<hx>(new hx(a), out var Ꮡh);
    h.Kind++;
    var ph = Ꮡh;
    ph.Value.Kind++;
    fmt.Println(h.Kind);
    var yv = new y(new lib.Wrap(new lib.Inner(Kind: 20)));
    ref var yw = ref heap<y2>((y2)yv, out var Ꮡyw);
    yw.Kind++;
    var py = Ꮡyw;
    py.Value.Kind++;
    var qy = py.of(y2.ᏑKind);
    qy.Value++;
    ref var y3v = ref heap<y3>(new y3(yw), out var Ꮡy3v);
    y3v.Kind++;
    var py3 = Ꮡy3v;
    py3.Value.Kind++;
    ref var y4v = ref heap<y4>(new y4(yv), out var Ꮡy4v);
    var py4 = Ꮡy4v;
    py4.Value.Inner.Kind++;
    var evalᴛ7 = yv.Kind();
    var evalᴛ8 = y4v.Kind();
    var evalᴛ9 = py4.Kind();
    fmt.Println(evalᴛ7, yw.Kind, y3v.Kind, evalᴛ8, evalᴛ9, y4v.Inner.Kind);
    ref var pl = ref heap<plain>(new plain(mid: new mid(new low(30))), out var Ꮡpl);
    pl.id++;
    var ppl = Ꮡpl;
    ppl.id++;
    ppl.Name = "plain";
    fmt.Println(pl.id, pl.Name);
    ref var dd = ref heap<d3>(new d3(new d2(new lib.Base(Name: "d3"))), out var Ꮡdd);
    var pd = Ꮡdd;
    pd.Value.Name += "!"u8;
    dd.d2.Name += "?"u8;
    fmt.Println(dd.Name);
    ref var m = ref heap<hmLow>(new hmLow(hm: new hm(lib.NewMD(4))), out var Ꮡm);
    m.deep.Kind = "deep";
    var pm2 = Ꮡm;
    pm2.deep2.Kind += "!"u8;
    fmt.Println(m.hm.MD.Kind(), pm2.Value.hm.MD.Kind(), m.Inner.Kind, m.deep.Kind);
    foreach (var (_, k) in range(slice<kinder>([new lib_MDᴠkinder(lib.NewMD(1)), m, new hmLowжkinder(pm2), g, new xgжkinder(pg)]))) {
        fmt.Print(k.Kind(), " ");
    }
    fmt.Println();
    hidden();
}

} // end main_package
