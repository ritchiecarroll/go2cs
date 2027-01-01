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

// Go method set entry for the promoted 'Handle.Decode()'
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this Outer recvᴛ) => recvᴛ.Handle.Decode();

partial struct PtrOuter {
    /*embed*/ public ж<PromotedThroughExportedForeignEmbed.lib_package.Handle> Handle;
}

// Go method set entry for the promoted 'Handle.Value.Decode()'
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this PtrOuter recvᴛ) => recvᴛ.Handle.Value.Decode();

partial struct BoxOuter {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Box Box;
}

partial struct H {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Hidden Hidden;
}

// Go method set entry for the promoted 'Hidden.Name()'
[global::go.GoPromoted(Depth = 2)] public static @string Name(this H recvᴛ) => recvᴛ.Hidden.Name();

partial struct PtrH {
    /*embed*/ public ж<PromotedThroughExportedForeignEmbed.lib_package.Hidden> Hidden;
}

// Go method set entry for the promoted 'Hidden.Value.Name()'
[global::go.GoPromoted(Depth = 2)] public static @string Name(this PtrH recvᴛ) => recvᴛ.Hidden.Value.Name();

partial struct Wrap {
    /*embed*/ public Outer Outer;
}

// Go method set entry for the promoted 'Outer.Decode()'
[global::go.GoPromoted(Depth = 4)] public static @string Decode(this Wrap recvᴛ) => recvᴛ.Outer.Decode();

partial struct Both {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Hidden Hidden;
}

// Go method set entry for the promoted 'Handle.Decode()'
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this Both recvᴛ) => recvᴛ.Handle.Decode();

// Go method set entry for the promoted 'Hidden.Name()'
[global::go.GoPromoted(Depth = 2)] public static @string Name(this Both recvᴛ) => recvᴛ.Hidden.Name();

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

// Go method set entry for the promoted 'L.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this Shallow recvᴛ) => recvᴛ.L.Decode();

partial struct W2 {
    /*embed*/ public PtrOuter PtrOuter;
}

// Go method set entry for the promoted 'PtrOuter.Decode()'
[global::go.GoPromoted(Depth = 4)] public static @string Decode(this W2 recvᴛ) => recvᴛ.PtrOuter.Decode();

partial struct Gn<T> {
    /*embed*/ public X X;
}

partial struct A3 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public Gn<nint> Gn;
}

// Go method set entry for the promoted 'Gn.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this A3 recvᴛ) => recvᴛ.Gn.Decode();

partial struct L6 {
    /*embed*/ public XA XA;
}

partial struct A6 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public L6 L6;
}

// Go method set entry for the promoted 'L6.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this A6 recvᴛ) => recvᴛ.L6.Decode();

partial struct Mid9 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
}

// Go method set entry for the promoted 'Handle.Decode()'
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this Mid9 recvᴛ) => recvᴛ.Handle.Decode();

partial struct NA {
    /*embed*/ public net.netip_package.Addr Addr;
    /*embed*/ public Gn<nint> Gn;
}

partial struct A9 {
    /*embed*/ public Mid9 Mid9;
    /*embed*/ public Gn<nint> Gn;
}

partial struct D /*Gn<nint>*/;

// Go method set entry for 'D.Decode()', which Gn promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Decode(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, Gn<nint>>(ref recvᴛ).X.Decode();

partial struct B4 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public D D;
}

// Go method set entry for the promoted 'D.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this B4 recvᴛ) => recvᴛ.D.Decode();

partial struct D5 /*L*/;

// Go method set entry for 'D5.Decode()', which L promotes from an embedded field; D5 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Decode(this D5 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D5, L>(ref recvᴛ).X.Decode();

partial struct B5 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public D5 D5;
}

// Go method set entry for the promoted 'D5.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this B5 recvᴛ) => recvᴛ.D5.Decode();

partial struct AX {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public XA XA;
}

partial struct NB {
    /*embed*/ public net.netip_package.Addr Addr;
    /*embed*/ public XA XA;
}

partial struct DG /*global::go.PromotedThroughExportedForeignEmbed.lib_package.Gen<nint>*/;

// Go method set entry for 'DG.Decode()', which Gen promotes from an embedded field; DG is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Decode(this DG recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DG, lib.Gen<nint>>(ref recvᴛ).Decode();

partial struct BG {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Handle Handle;
    /*embed*/ public DG DG;
}

// Go method set entry for the promoted 'DG.Decode()'
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this BG recvᴛ) => recvᴛ.DG.Decode();

partial struct DH /*global::go.PromotedThroughExportedForeignEmbed.lib_package.Handle*/;

// Go method set entry for 'DH.Bump()', which Handle promotes from an embedded field; DH is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Bump(this ж<DH> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<DH, lib.Handle>().Bump();

// Go method set entry for 'DH.Decode()', which Handle promotes from an embedded field; DH is defined over it.
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this DH recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DH, lib.Handle>(ref recvᴛ).Decode();

// Go method set entry for 'DH.N()', which Handle promotes from an embedded field; DH is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint N(this DH recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DH, lib.Handle>(ref recvᴛ).N();

partial struct DirD {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Direct Direct;
    /*embed*/ public D D;
}

partial struct DirG {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Direct Direct;
    /*embed*/ public DG DG;
}

partial struct DirH {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Direct Direct;
    /*embed*/ public DH DH;
}

partial struct Dir5 {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.Direct Direct;
    /*embed*/ public D5 D5;
}

partial struct Y {
}

public static @string Decode(this Y _) { return "Y.Decode"; }

partial struct YD {
    /*embed*/ public Y Y;
    /*embed*/ public D D;
}

partial struct YG {
    /*embed*/ public Y Y;
    /*embed*/ public DG DG;
}

partial struct Y2 {
    /*embed*/ public Y Y;
}

partial struct WD {
    /*embed*/ public D D;
}

partial struct Y2WD {
    /*embed*/ public Y2 Y2;
    /*embed*/ public WD WD;
}

partial struct YD5 {
    /*embed*/ public Y Y;
    /*embed*/ public D5 D5;
}

partial struct deep {
}

internal static @string Name(this deep _) { return "deep.Name"; }

internal static nint Bump(this ref deep _) { return -1; }

partial struct mid {
    /*embed*/ internal deep deep;
}

partial struct outer {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.NBox NBox;
    /*embed*/ internal mid mid;
}

partial interface Bumper {
    nint Bump();
}

internal static partial void main() {
    var o = Ꮡ(new Outer(lib.NewHandle("p")));
    var ov = new Outer(lib.NewHandle("v"));
    fmt.Println(o.Value.Handle.Decode(), ov.Handle.Decode(), o.Value.Handle.N(), ov.Handle.N());

    var f = builtin.nonnilEmbed(o.Value.Handle, "holder", "decoderI").Decode;
    
    var ovʗ1 = ov;
    var g = [GoWrapper("holder.N-fm", "PromotedThroughExportedForeignEmbed/lib")] () => ovʗ1.Handle.N();
    var fv = builtin.nonnilEmbed(ov.Handle, "holder", "decoderI").Decode;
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
    var bump = [GoWrapper("(*holder).Bump-fm", "PromotedThroughExportedForeignEmbed/lib")] () => qʗ1.Bump();
    fmt.Println(q.Bump(), bump(), q.Value.Handle.Decode());
    fmt.Println(((Func<Outer, nint>)((p0) => p0.Handle.N()))(ov), ((Func<ж<Outer>, nint>)([GoWrapper("(*Outer).N")] (p0) => builtin.wrapperRecv(p0).Value.Handle.N()))(o), ((Func<Outer, @string>)((p0) => p0.Handle.Decode()))(ov), ((Func<ж<Outer>, @string>)([GoWrapper("(*Outer).Decode")] (p0) => builtin.wrapperRecv(p0).Value.Handle.Decode()))(o), ((Func<ж<Outer>, nint>)([GoWrapper("(*Outer).Bump")] (p0) => builtin.wrapperRecv(p0).of(Outer.ᏑHandle).Bump()))(q), ((Func<BoxOuter, @string>)((p0) => p0.Box.Name()))(b));

    var hv = new H(lib.NewHidden("hidden"));
    var hp = Ꮡ(new H(lib.NewHidden("hptr")));
    var name = builtin.nonnilEmbed(hv.Hidden, "namer").Name;
    lib.Namer hn = hv;
    lib.Namer hpn = new HжNamer(hp);
    fmt.Println(hv.Hidden.Name(), hp.Value.Hidden.Name(), name(), ((Func<H, @string>)((p0) => p0.Hidden.Name()))(hv), ((Func<ж<H>, @string>)([GoWrapper("(*H).Name")] (p0) => builtin.wrapperRecv(p0).Value.Hidden.Name()))(hp), hn.Name(), hpn.Name());

    lib.Decoder pd = po;
    lib.Decoder ppd = new PtrOuterжDecoder(Ꮡpo);
    var pf = builtin.nonnilEmbed(po.Handle.Value, "holder", "decoderI").Decode;
    ref var hh = ref heap<lib.Hidden>(lib.NewHidden("ph"), out var Ꮡhh);
    ref var ph = ref heap<PtrH>(new PtrH(Ꮡhh), out var Ꮡph);
    lib.Namer phn = ph;
    lib.Namer phpn = new PtrHжNamer(Ꮡph);
    var pn = builtin.nonnilEmbed(ph.Hidden.Value, "namer").Name;
    fmt.Println(pd.Decode(), ppd.Decode(), pf(), ph.Hidden.Value.Name(), phn.Name(), phpn.Name(), pn());

    ref var w = ref heap<Wrap>(new Wrap(new Outer(lib.NewHandle("w"))), out var Ꮡw);
    lib.Decoder wd = w;
    lib.Decoder wpd = new WrapжDecoder(Ꮡw);
    var wf = builtin.nonnilEmbed(w.Outer.Handle, "holder", "decoderI").Decode;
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
    var shf = [GoWrapper("X.Decode-fm")] () => shʗ1.Decode();
    fmt.Println(sh.Decode(), shd.Decode(), shpd.Decode(), shf());

    ref var h2 = ref heap<lib.Handle>(lib.NewHandle("w2"), out var Ꮡh2);
    ref var w2 = ref heap<W2>(new W2(new PtrOuter(Ꮡh2)), out var Ꮡw2);
    lib.Decoder w2d = w2;
    lib.Decoder w2pd = new W2жDecoder(Ꮡw2);
    var w2f = builtin.nonnilEmbed(w2.PtrOuter.Handle.Value, "holder", "decoderI").Decode;
    fmt.Println(w2.PtrOuter.Handle.Value.Decode(), w2d.Decode(), w2pd.Decode(), w2f());

    ref var a3 = ref heap<A3>(new A3(lib.NewHandle("a3"), new Gn<nint>()), out var Ꮡa3);
    ref var a6 = ref heap<A6>(new A6(lib.NewHandle("a6"), new L6()), out var Ꮡa6);
    ref var a9 = ref heap<A9>(new A9(new Mid9(lib.NewHandle("a9")), new Gn<nint>()), out var Ꮡa9);
    lib.Decoder a3d = a3, a3pd = new A3жDecoder(Ꮡa3);
    lib.Decoder a6d = a6, a6pd = new A6жDecoder(Ꮡa6);
    lib.Decoder a9d = a9, a9pd = new A9жDecoder(Ꮡa9);
    
    var a3ʗ1 = a3;
    var a3f = [GoWrapper("X.Decode-fm")] () => a3ʗ1.Decode();
    
    var a6ʗ1 = a6;
    var a6f = [GoWrapper("X.Decode-fm")] () => a6ʗ1.Decode();
    
    var a9ʗ1 = a9;
    var a9f = [GoWrapper("X.Decode-fm")] () => a9ʗ1.Decode();
    fmt.Println(a3.Decode(), a3d.Decode(), a3pd.Decode(), a3f());
    fmt.Println(a6.Decode(), a6d.Decode(), a6pd.Decode(), a6f());
    fmt.Println(a9.Decode(), a9d.Decode(), a9pd.Decode(), a9f());

    ref var na = ref heap<NA>(new NA(netip.AddrFrom4(array<byte>([192, 0, 2, 1])), new Gn<nint>()), out var Ꮡna);
    fmt.Stringer nas = na, nap = new NAжStringer(Ꮡna);
    fmt.Println(na.Addr.String(), nas.String(), nap.String(), na.Decode());
    ref var b4 = ref heap<B4>(new B4(lib.NewHandle("b4"), new D(new Gn<nint>())), out var Ꮡb4);
    ref var b5 = ref heap<B5>(new B5(lib.NewHandle("b5"), new D5(new L())), out var Ꮡb5);
    ref var ax = ref heap<AX>(new AX(lib.NewHandle("ax"), new XA()), out var Ꮡax);
    lib.Decoder b4d = b4, b4pd = new B4жDecoder(Ꮡb4);
    lib.Decoder b5d = b5, b5pd = new B5жDecoder(Ꮡb5);
    lib.Decoder axd = ax, axpd = new AXжDecoder(Ꮡax);
    
    var b4ʗ1 = b4;
    var b4f = [GoWrapper("X.Decode-fm")] () => b4ʗ1.Decode();
    
    var b5ʗ1 = b5;
    var b5f = [GoWrapper("X.Decode-fm")] () => b5ʗ1.Decode();
    
    var axʗ1 = ax;
    var axf = [GoWrapper("X.Decode-fm")] () => axʗ1.Decode();
    fmt.Println(b4.Decode(), b4d.Decode(), b4pd.Decode(), b4f());
    fmt.Println(b5.Decode(), b5d.Decode(), b5pd.Decode(), b5f());
    fmt.Println(ax.Decode(), axd.Decode(), axpd.Decode(), axf());
    ref var nb = ref heap<NB>(new NB(netip.AddrFrom4(array<byte>([198, 51, 100, 7])), new XA()), out var Ꮡnb);
    fmt.Stringer nbs = nb, nbp = new NBжStringer(Ꮡnb);
    fmt.Println(nb.Addr.String(), nbs.String(), nbp.String(), nb.Decode());
    ref var bg = ref heap<BG>(new BG(lib.NewHandle("bg"), (DG)lib.NewGen<nint>("dg")), out var Ꮡbg);
    lib.Decoder bgd = bg, bgpd = new BGжDecoder(Ꮡbg);
    var bgf = builtin.nonnilEmbed((lib.Gen<nint>)(bg.DG), "decoderI").Decode;
    fmt.Println(bg.DG.Decode(), bgd.Decode(), bgpd.Decode(), bgf(), bg.DG.Decode());

    ref var dirD = ref heap<DirD>(new DirD(new lib.Direct(), new D(new Gn<nint>())), out var ᏑdirD);
    ref var dirG = ref heap<DirG>(new DirG(new lib.Direct(), (DG)lib.NewGen<nint>("dirg")), out var ᏑdirG);
    ref var dirH = ref heap<DirH>(new DirH(new lib.Direct(), (DH)lib.NewHandle("dirh")), out var ᏑdirH);
    ref var dir5 = ref heap<Dir5>(new Dir5(new lib.Direct(), new D5(new L())), out var Ꮡdir5);
    lib.Decoder dd = dirD, ddp = new DirDжDecoder(ᏑdirD);
    lib.Decoder dg = dirG, dgp = new DirGжDecoder(ᏑdirG);
    lib.Decoder dh = dirH, dhp = new DirHжDecoder(ᏑdirH);
    lib.Decoder d5 = dir5, d5p = new Dir5жDecoder(Ꮡdir5);
    fmt.Println("DirD", dirD.Direct.Decode(), dd.Decode(), ddp.Decode());
    fmt.Println("DirG", dirG.Direct.Decode(), dg.Decode(), dgp.Decode());
    fmt.Println("DirH", dirH.Direct.Decode(), dh.Decode(), dhp.Decode());
    fmt.Println("Dir5", dir5.Direct.Decode(), d5.Decode(), d5p.Decode());

    ref var yd = ref heap<YD>(new YD(new Y(), new D(new Gn<nint>())), out var Ꮡyd);
    ref var yg = ref heap<YG>(new YG(new Y(), (DG)lib.NewGen<nint>("yg")), out var Ꮡyg);
    ref var y2wd = ref heap<Y2WD>(new Y2WD(new Y2(new Y()), new WD(new D(new Gn<nint>()))), out var Ꮡy2wd);
    ref var yd5 = ref heap<YD5>(new YD5(new Y(), new D5(new L())), out var Ꮡyd5);
    lib.Decoder ydd = yd, ydp = new YDжDecoder(Ꮡyd);
    lib.Decoder ygd = yg, ygp = new YGжDecoder(Ꮡyg);
    lib.Decoder ywd = y2wd, ywp = new Y2WDжDecoder(Ꮡy2wd);
    lib.Decoder y5d = yd5, y5p = new YD5жDecoder(Ꮡyd5);
    fmt.Println("YD", yd.Decode(), ydd.Decode(), ydp.Decode());
    fmt.Println("YG", yg.Decode(), ygd.Decode(), ygp.Decode());
    fmt.Println("Y2WD", y2wd.Decode(), ywd.Decode(), ywp.Decode());
    fmt.Println("YD5", yd5.Decode(), y5d.Decode(), y5p.Decode());

    ref var ou = ref heap<outer>(new outer(new lib.NBox(S: "o"), new mid()), out var Ꮡou);
    lib.Namer oun = ou;
    Bumper oub = new outerжBumper(Ꮡou);
    fmt.Println("outer", ou.NBox.Name(), oun.Name(), oub.Bump(), ou.NBox.S);

    fmt.Println("MX", ((Func<D, @string>)(main_package.Decode))(new D(new Gn<nint>())), ((Func<ж<D>, @string>)([GoWrapper("(*D).Decode")] (p0) => main_package.Decode(builtin.wrapperRecv(p0).Value)))(Ꮡ(new D(new Gn<nint>()))), ((Func<DG, @string>)(main_package.Decode))((DG)lib.NewGen<nint>("mx")), ((Func<D5, @string>)(main_package.Decode))(new D5(new L())), ((Func<DH, @string>)(main_package.Decode))((DH)lib.NewHandle("mh")));

    chains();
}

} // end main_package
