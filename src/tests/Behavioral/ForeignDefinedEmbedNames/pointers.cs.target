namespace go;

using fmt = fmt_package;
using lib3 = ForeignDefinedEmbedNames.lib3_package;
using own = ForeignDefinedEmbedNames.own_package;
using ForeignDefinedEmbedNames;

partial class main_package {

partial struct l0P {
    public nint ID;
}
public partial struct l1P {
    /*embed*/ internal l0P l0P;
}
partial struct DP /*l1P*/;
partial struct zP {
    /*embed*/ internal l0P l0P;
}
partial struct z1P {
    /*embed*/ internal zP zP;
}
partial struct z2P {
    /*embed*/ internal z1P z1P;
}
partial struct XPP {
    /*embed*/ public DP DP;
    /*embed*/ internal z2P z2P;
}
partial struct XPQ {
    /*embed*/ public ж<DP> DP;
    /*embed*/ internal z2P z2P;
}

partial struct w1P {
    /*embed*/ public ForeignDefinedEmbedNames.lib3_package.D4 D4;
}
partial struct w2P {
    /*embed*/ internal w1P w1P;
}
partial struct AP {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.Top Top;
    /*embed*/ internal w2P w2P;
}
partial struct BP {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.Def Def;
    /*embed*/ internal w2P w2P;
}
partial struct CP {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.PT PT;
    /*embed*/ internal w2P w2P;
}
partial struct n0P {
    public nint V;
}
partial struct n1P {
    /*embed*/ internal n0P n0P;
}
partial struct n2P {
    /*embed*/ internal n1P n1P;
}
partial struct n3P {
    /*embed*/ internal n2P n2P;
}
partial struct n4P {
    /*embed*/ internal n3P n3P;
}
partial struct FP {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.Top Top;
    /*embed*/ internal n4P n4P;
}
partial struct GP {
    /*embed*/ public ж<ForeignDefinedEmbedNames.own_package.Def> Def;
    /*embed*/ internal n4P n4P;
}

partial struct o1P {
    public nint ID;
}
partial struct o2P {
    /*embed*/ internal o1P o1P;
}
partial struct o3P {
    /*embed*/ internal o2P o2P;
}
partial struct o4P {
    /*embed*/ internal o3P o3P;
}
partial struct overDef {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.PubDef PubDef;
    /*embed*/ internal o4P o4P;
}
partial struct overPtr {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.PtrDef PtrDef;
    /*embed*/ internal o4P o4P;
}
partial struct overDeep {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.PubDeep PubDeep;
    /*embed*/ internal o3P o3P;
}
partial struct onlyDeep {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.PubDeep PubDeep;
}

internal static void throughPointers() {
    ref var x = ref heap<XPP>(new XPP(), out var Ꮡx);
    x.z2P.ID = 100;
    x.ID = 1;
    var p = Ꮡx;
    p.Value.ID++;
    fmt.Println(x.ID, (~p).ID, x.z2P.ID);
    ref var xp = ref heap<XPQ>(new XPQ(DP: Ꮡ(new DP(new l1P()))), out var Ꮡxp);
    var q = Ꮡxp;
    q.Value.ID = 7;
    fmt.Println(xp.ID, (~q).ID, xp.z2P.ID);
    ref var a = ref heap<AP>(new AP(), out var Ꮡa);
    var pa = Ꮡa;
    pa.ID = 5;
    a.ID++;
    fmt.Println(a.ID, pa.ID, a.Top.ID, a.w2P.ID);
    ref var b = ref heap<BP>(new BP(), out var Ꮡb);
    var pb = Ꮡb;
    pb.ID = 5;
    b.ID++;
    fmt.Println(b.ID, pb.ID, b.Def.ID, b.w2P.ID);
    ref var c = ref heap<CP>(new CP(PT: own.NewPT()), out var Ꮡc);
    var pc = Ꮡc;
    pc.ID++;
    c.ID++;
    fmt.Println(c.ID, pc.ID, c.PT.ID, c.w2P.ID);
    ref var f = ref heap<FP>(new FP(), out var Ꮡf);
    var pf = Ꮡf;
    pf.V = 3;
    f.V++;
    fmt.Println(f.V, pf.V, f.Top.V, f.n4P.V);
    ref var g = ref heap<GP>(new GP(Def: Ꮡ(new own.Def())), out var Ꮡg);
    var pg = Ꮡg;
    pg.V = 3;
    g.V++;
    var r = pg.of(GP.ᏑV);
    r.Value++;
    fmt.Println(g.V, pg.V, g.Def.V, g.n4P.V);
    ref var e = ref heap<own.PE>(own.NewPE(), out var Ꮡe);
    var pe = Ꮡe;
    pe.ID++;
    e.V++;
    fmt.Println(e.ID, pe.ID, pe.V, pe.Note);

    ref var od = ref heap<overDef>(new overDef(own.NewPubDef(), new o4P(new o3P(new o2P(new o1P(9))))), out var Ꮡod);
    var pd = Ꮡod;
    od.ID = 20;
    fmt.Println(pd.ID, od.ID, od.o4P.ID);
    pd.ID = 21;
    pd.V++;
    var evalᴛ1 = od.PubDef.Get();
    fmt.Println(pd.ID, od.ID, evalᴛ1, od.o4P.ID, pd.V);
    ref var op = ref heap<overPtr>(new overPtr(PtrDef: own.NewPtrDef()), out var Ꮡop);
    var pp = Ꮡop;
    pp.ID = 5;
    op.ID++;
    fmt.Println(pp.ID, op.ID, op.o4P.ID);
    ref var oe = ref heap<overDeep>(new overDeep(own.NewPubDeep(), new o3P(new o2P(new o1P(8)))), out var Ꮡoe);
    var po = Ꮡoe;
    po.ID++;
    oe.ID++;
    fmt.Println(po.ID, oe.ID, oe.PubDeep.ID, oe.o3P.ID, po.V);
    ref var on = ref heap<onlyDeep>(new onlyDeep(own.NewPubDeep()), out var Ꮡon);
    var pn = Ꮡon;
    pn.ID++;
    fmt.Println(pn.ID, on.ID);
}

} // end main_package
