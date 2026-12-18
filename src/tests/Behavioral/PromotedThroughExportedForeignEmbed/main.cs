global using XA = go.main_package.X;

namespace go;

using fmt = fmt_package;
using netip = net.netip_package;
using lib = PromotedThroughExportedForeignEmbed.lib_package;
using PromotedThroughExportedForeignEmbed;
using net;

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

partial struct X {
}

public static @string Decode(this X _) { return "X.Decode"; }

partial struct L {
    /*embed*/ public X X;
}

partial struct Shallow {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public L L;
}

partial struct W2 {
    /*embed*/ public PtrOuter PtrOuter;
}

partial struct Gn<T> {
    /*embed*/ public X X;
}

partial struct A3 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public Gn<nint> Gn;
}

partial struct L6 {
    /*embed*/ public XA XA;
}

partial struct A6 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public L6 L6;
}

partial struct Mid9 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
}

partial struct NA {
    /*embed*/ public net.netip_package.Addr Addr;
    /*embed*/ public Gn<nint> Gn;
}

partial struct A9 {
    /*embed*/ public Mid9 Mid9;
    /*embed*/ public Gn<nint> Gn;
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

    ref var sh = ref heap<Shallow>(new Shallow(lib.NewHandle("shallow"), new L()), out var Ꮡsh);
    lib.Decoder shd = sh;
    lib.Decoder shpd = new ShallowжDecoder(Ꮡsh);
    
    var shʗ1 = sh;
    var shf = () => shʗ1.Decode();
    fmt.Println(sh.Decode(), shd.Decode(), shpd.Decode(), shf());

    ref var h2 = ref heap<lib.Handle>(lib.NewHandle("w2"), out var Ꮡh2);
    ref var w2 = ref heap<W2>(new W2(new PtrOuter(Ꮡh2)), out var Ꮡw2);
    lib.Decoder w2d = w2;
    lib.Decoder w2pd = new W2жDecoder(Ꮡw2);
    var w2f = w2.PtrOuter.Handle.Value.Decode;
    fmt.Println(w2.PtrOuter.Handle.Value.Decode(), w2d.Decode(), w2pd.Decode(), w2f());

    ref var a3 = ref heap<A3>(new A3(lib.NewHandle("a3"), new Gn<nint>()), out var Ꮡa3);
    ref var a6 = ref heap<A6>(new A6(lib.NewHandle("a6"), new L6()), out var Ꮡa6);
    ref var a9 = ref heap<A9>(new A9(new Mid9(lib.NewHandle("a9")), new Gn<nint>()), out var Ꮡa9);
    lib.Decoder a3d = a3, a3pd = new A3жDecoder(Ꮡa3);
    lib.Decoder a6d = a6, a6pd = new A6жDecoder(Ꮡa6);
    lib.Decoder a9d = a9, a9pd = new A9жDecoder(Ꮡa9);
    
    var a3ʗ1 = a3;
    var a3f = () => a3ʗ1.Decode();
    
    var a6ʗ1 = a6;
    var a6f = () => a6ʗ1.Decode();
    
    var a9ʗ1 = a9;
    var a9f = () => a9ʗ1.Decode();
    fmt.Println(a3.Decode(), a3d.Decode(), a3pd.Decode(), a3f());
    fmt.Println(a6.Decode(), a6d.Decode(), a6pd.Decode(), a6f());
    fmt.Println(a9.Decode(), a9d.Decode(), a9pd.Decode(), a9f());

    ref var na = ref heap<NA>(new NA(netip.AddrFrom4(array<byte>([192, 0, 2, 1])), new Gn<nint>()), out var Ꮡna);
    fmt.Stringer nas = na, nap = new NAжStringer(Ꮡna);
    fmt.Println(na.Addr.String(), nas.String(), nap.String(), na.Decode());
}

} // end main_package
