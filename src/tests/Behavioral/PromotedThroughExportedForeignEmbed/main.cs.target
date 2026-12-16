namespace go;

using fmt = fmt_package;
using lib = PromotedThroughExportedForeignEmbed.lib_package;
using PromotedThroughExportedForeignEmbed;

partial class main_package {

partial struct Outer {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
}

partial struct PtrOuter {
    /*embed*/ public ж<PromotedThroughExportedForeignEmbed.lib_package.Handle> Handle;
}

partial struct BoxOuter {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Box Box;
}

partial struct H {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Hidden Hidden;
}

partial struct PtrH {
    /*embed*/ public ж<PromotedThroughExportedForeignEmbed.lib_package.Hidden> Hidden;
}

partial struct Wrap {
    /*embed*/ public Outer Outer;
}

partial struct Both {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Hidden Hidden;
}

internal static void main() {
    var o = Ꮡ(new Outer(lib.NewHandle("p")));
    var ov = new Outer(lib.NewHandle("v"));
    fmt.Println(o.Value.Handle.Decode(), ov.Handle.Decode(), o.Value.Handle.N(), ov.Handle.N());

    var f = o.Value.Handle.Decode;
    
    var ovʗ1 = ov;
    var g = () => ovʗ1.Handle.N();
    
    var ovʗ2 = ov;
    var fv = ovʗ2.Handle.Decode;
    o.Handle = lib.NewHandle("later");
    fmt.Println(f(), g(), fv(), o.Value.Handle.Decode());

    ref var h = ref heap<lib.Handle>(lib.NewHandle("ptr"), out var Ꮡh);
    ref var po = ref heap<PtrOuter>(new PtrOuter(Ꮡh), out var Ꮡpo);
    fmt.Println(po.Handle.Value.Decode(), po.Handle.Value.N());

    ref var b = ref heap<BoxOuter>(new BoxOuter(lib.NewBox("box")), out var Ꮡb);
    fmt.Println(b.Name(), (Ꮡb).Name());

    lib.Decoder d = ov;
    lib.Decoder dp = new OuterжDecoder(o);
    fmt.Println(d.Decode(), dp.Decode());

    lib.Namer n = b;
    fmt.Println(n.Name());

    var q = Ꮡ(new Outer(lib.NewHandle("q")));
    
    var qʗ1 = q;
    var bump = () => qʗ1.Bump();
    fmt.Println(q.Bump(), bump(), q.Value.Handle.Decode());
    fmt.Println(((Func<Outer, nint>)((p0) => p0.Handle.N()))(ov), ((Func<ж<Outer>, nint>)([GoWrapper("(*Outer).N")] (p0) => builtin.wrapperRecv(p0).Value.Handle.N()))(o), ((Func<Outer, @string>)((p0) => p0.Handle.Decode()))(ov), ((Func<ж<Outer>, @string>)([GoWrapper("(*Outer).Decode")] (p0) => builtin.wrapperRecv(p0).Value.Handle.Decode()))(o), ((Func<ж<Outer>, nint>)([GoWrapper("(*Outer).Bump")] (p0) => builtin.wrapperRecv(p0).of(Outer.ᏑHandle).Bump()))(q), ((Func<BoxOuter, @string>)((p0) => p0.Box.Name()))(b));

    var hv = new H(lib.NewHidden("hidden"));
    var hp = Ꮡ(new H(lib.NewHidden("hptr")));
    
    var hvʗ1 = hv;
    var name = hvʗ1.Hidden.Name;
    lib.Namer hn = hv;
    lib.Namer hpn = new HжNamer(hp);
    fmt.Println(hv.Hidden.Name(), hp.Value.Hidden.Name(), name(), ((Func<H, @string>)((p0) => p0.Hidden.Name()))(hv), ((Func<ж<H>, @string>)([GoWrapper("(*H).Name")] (p0) => builtin.wrapperRecv(p0).Value.Hidden.Name()))(hp), hn.Name(), hpn.Name());

    lib.Decoder pd = po;
    lib.Decoder ppd = new PtrOuterжDecoder(Ꮡpo);
    var pf = po.Handle.Value.Decode;
    ref var hh = ref heap<lib.Hidden>(lib.NewHidden("ph"), out var Ꮡhh);
    ref var ph = ref heap<PtrH>(new PtrH(Ꮡhh), out var Ꮡph);
    lib.Namer phn = ph;
    lib.Namer phpn = new PtrHжNamer(Ꮡph);
    var pn = ph.Hidden.Value.Name;
    fmt.Println(pd.Decode(), ppd.Decode(), pf(), ph.Hidden.Value.Name(), phn.Name(), phpn.Name(), pn());

    ref var w = ref heap<Wrap>(new Wrap(new Outer(lib.NewHandle("w"))), out var Ꮡw);
    lib.Decoder wd = w;
    lib.Decoder wpd = new WrapжDecoder(Ꮡw);
    
    var wʗ1 = w;
    var wf = wʗ1.Outer.Handle.Decode;
    fmt.Println(w.Outer.Handle.Decode(), w.Outer.Handle.N(), wd.Decode(), wpd.Decode(), wf());

    ref var bo = ref heap<Both>(new Both(lib.NewHandle("both"), lib.NewHidden("both")), out var Ꮡbo);
    lib.Namer bn = bo;
    lib.Namer bpn = new BothжNamer(Ꮡbo);
    lib.Decoder bd = bo;
    lib.Decoder bpd = new BothжDecoder(Ꮡbo);
    fmt.Println(bo.Hidden.Name(), bo.Handle.Decode(), bn.Name(), bpn.Name(), bd.Decode(), bpd.Decode());
}

} // end main_package
