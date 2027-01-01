namespace go;

using fmt = fmt_package;
using lib = StructLoadCycleGeneric.lib_package;
using StructLoadCycleGeneric;

partial class main_package {

partial struct PA {
    internal PB b;
    internal nint v;
}
partial struct PB {
    [global::go.golib.GoTwinField(typeof(lib.Wrap<PA>), "kids")] internal lib.Wrap<EmptyStruct> ᵂkids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref lib.Wrap<PA> kids => ref global::go.golib.GoTwin.Shape<lib.Wrap<EmptyStruct>, lib.Wrap<PA>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂkids));
}

partial struct Mine /*global::go.StructLoadCycleGeneric.lib_package.PubIn*/;
partial struct Emb {
    /*embed*/ public StructLoadCycleGeneric.lib_package.PubIn PubIn;
    public nint X;
}
partial struct PD /*PB*/;

internal static partial void packages() {
    var a = new PA(v: 1);
    a.b.kids.Add(new PA(v: 2));
    fmt.Println(a.b.kids.N(), a.b.kids.Items[0].v);
    ref var p = ref heap<lib.Pub>(new lib.Pub(ID: 1), out var Ꮡp);
    p.In.Kids.Add(new lib.Pub(ID: 2));
    p.In.Kids.Items[0].ID = 5;
    Ꮡp.ᏑIn.Small().Add(p);
    var q = Ꮡp.ᏑIn.ᏑKids;
    q.Items = append(q.Items, p);
    fmt.Println(p.In.Kids.N(), len(p.In.Kids.Items), Ꮡp.ᏑIn.Small().N(), p.In.Kids.Items[0].ID);
    var m = (Mine)p.In;
    m.Kids.Items = default;
    m.Kids.Add(p);
    fmt.Println(len(m.Kids.Items), len(p.In.Kids.Items), m.Kids.N());
    ref var e = ref heap<Emb>(new Emb(PubIn: p.In), out var Ꮡe);
    e.Kids.Add(p);
    var ep = Ꮡe;
    ep.of(Emb.ᏑKids).Add(p);
    ep.PubIn.Kids.Items[1].ID = 8;
    fmt.Println(len(e.Kids.Items), e.PubIn.Kids.N(), ep.Kids.Items[1].ID);
    ref var h = ref heap(new lib.Holder(), out var Ꮡh);
    h.Kids.Add(p);
    Ꮡh.of(lib.Holder.ᏑPubIn).Small().Add(p);
    fmt.Println(h.Kids.N(), Ꮡh.of(lib.Holder.ᏑPubIn).Small().N());
    var d = (PD)a.b;
    d.kids.Add(a);
    fmt.Println(d.kids.N(), a.b.kids.N());
    [GoFunc("packages.func1")] lib.PubIn f() => Ꮡp.Value.In;
    var evalᴛ1 = f();
    var evalᴛ2 = f();
    var evalᴛ3 = evalᴛ2.Kids.N();
    var evalᴛ4 = new lib.PubIn().Kids.N();
    fmt.Println(evalᴛ1.Kids.Items[0].ID, evalᴛ3, evalᴛ4);
    fmt.Printf("%v %T\n"u8, new lib.Pub(ID: 3), e.Kids);
    ref var le = ref heap(new ListEmb(), out var Ꮡle);
    le.Lists = append(le.Lists, new lib.List(ID: 1));
    var lp = Ꮡle.of(ListEmb.ᏑLists);
    lp.ValueSlot = append(lp.ValueSlot, new lib.List(ID: 2));
    (Ꮡle).Lists[0].ID = 3;
    fmt.Println(len(le.Lists), le.ListIn.Lists[0].ID, len((lp.ValueSlot)));
}

partial struct ListEmb {
    /*embed*/ public StructLoadCycleGeneric.lib_package.ListIn ListIn;
    public nint X;
}

} // end main_package
