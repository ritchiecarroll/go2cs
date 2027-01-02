namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = PromotedShallowestSelection.lib_package;
using PromotedShallowestSelection;
using System.Runtime.InteropServices;

partial class main_package {

partial struct X {
}

public static @string Decode(this X _) { return "X.Decode"; }

partial struct Y {
}

public static @string Decode(this Y _) { return "Y.Decode"; }

partial struct Gn<T> {
    /*embed*/ public X X;
}

partial struct D /*Gn<nint>*/;

// Go method set entry for 'D.Decode()', which Gn promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Decode(this D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D, Gn<nint>>(ref recvᴛ).X.Decode();

partial struct L {
    /*embed*/ public X X;
}

partial struct D5 /*L*/;

// Go method set entry for 'D5.Decode()', which L promotes from an embedded field; D5 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Decode(this D5 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<D5, L>(ref recvᴛ).X.Decode();

partial struct M {
    /*embed*/ public X X;
}

partial struct M2 {
    /*embed*/ public M M;
}

partial struct WDd {
    /*embed*/ public D D;
}

partial struct S9 {
    /*embed*/ public Y Y;
    /*embed*/ public ж<D> D;
}

partial struct T9 {
    /*embed*/ public Y Y;
    /*embed*/ public ж<D5> D5;
}

partial struct T0 {
    /*embed*/ public ж<Y> Y;
    /*embed*/ public L L;
}

partial struct P1 {
    /*embed*/ public Y Y;
    /*embed*/ public ж<M> M;
}

partial struct P2 {
    /*embed*/ public PromotedShallowestSelection.lib_package.Direct Direct;
    /*embed*/ public ж<M> M;
}

partial struct P3 {
    /*embed*/ public PromotedShallowestSelection.lib_package.Direct Direct;
    /*embed*/ public M M;
}

partial struct P4 {
    /*embed*/ public PromotedShallowestSelection.lib_package.Wrap Wrap;
    /*embed*/ public M2 M2;
}

partial struct P5 {
    /*embed*/ public PromotedShallowestSelection.lib_package.Wrap Wrap;
    /*embed*/ public M M;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct P6 {
    [FieldOffset(0)] /*embed*/ public readonly X X;
    [FieldOffset(0)] public nint Decode;
}

partial struct P7 {
    /*embed*/ public ж<Y> Y;
    /*embed*/ public M M;
}

partial struct DirectLocal {
    /*embed*/ public PromotedShallowestSelection.lib_package.Direct Direct;
    /*embed*/ public X X;
}

partial struct WX {
    /*embed*/ public PromotedShallowestSelection.lib_package.Wrap Wrap;
    /*embed*/ public X X;
}

partial struct WD {
    /*embed*/ public PromotedShallowestSelection.lib_package.Wrap Wrap;
    /*embed*/ public D D;
}

partial struct WWD {
    /*embed*/ public PromotedShallowestSelection.lib_package.Wrap Wrap;
    /*embed*/ public WDd WDd;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct OwnField {
    [FieldOffset(0)] /*embed*/ public readonly PromotedShallowestSelection.lib_package.Direct Direct;
    [FieldOffset(0)] /*embed*/ public readonly D D;
    [FieldOffset(0)] public nint Decode;
}

partial struct deep {
    public nint N;
}

internal static @string Name(this deep _) { return "deep"; }

internal static void Bump(this ref deep d) { d.N += 100; }

partial struct mid {
    /*embed*/ internal deep deep;
}

partial struct o1 {
    /*embed*/ public ж<PromotedShallowestSelection.lib_package.Box> Box;
    /*embed*/ internal mid mid;
}

partial struct o2 {
    /*embed*/ public PromotedShallowestSelection.lib_package.Box Box;
    /*embed*/ internal ж<mid> mid;
}

partial struct o3 {
    /*embed*/ public ж<PromotedShallowestSelection.lib_package.Box> Box;
    /*embed*/ internal ж<mid> mid;
}

partial struct ET {
}

public static @string Elem(this ET _) { return "ET.Elem"; }

public static @string Kind(this ET _) { return "ET.Kind"; }

internal static @string elem(this ET _) { return "ET.elem"; }

partial struct EU {
    /*embed*/ public ET ET;
}

partial struct EU2 {
    /*embed*/ public EU EU;
}

partial struct ein {
    public nint Elem;
}

partial struct ein2 {
    /*embed*/ internal ein ein;
}

partial struct ein3 {
    /*embed*/ internal ein2 ein2;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Tie2 {
    [FieldOffset(0)] /*embed*/ public readonly EU EU;
    [FieldOffset(0)] /*embed*/ internal ein2 ein2;
}

partial struct Tie2P {
    /*embed*/ public ж<EU> EU;
    /*embed*/ internal ж<ein2> ein2;
}

partial struct ein2d /*ein2*/;

partial struct gin2<T> {
    /*embed*/ internal ein ein;
    internal T v;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Tie2D {
    [FieldOffset(0)] /*embed*/ public readonly EU EU;
    [FieldOffset(0)] /*embed*/ internal ein2d ein2d;
}

[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Tie2G {
    [FieldOffset(0)] /*embed*/ public readonly EU EU;
    [FieldOffset(0)] /*embed*/ internal gin2<nint> gin2;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Field2 {
    [FieldOffset(0)] /*embed*/ public readonly EU2 EU2;
    [FieldOffset(0)] /*embed*/ internal ein2 ein2;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Method2 {
    [FieldOffset(0)] /*embed*/ public readonly EU EU;
    [FieldOffset(0)] /*embed*/ internal ein3 ein3;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct LibField {
    [FieldOffset(0)] /*embed*/ public readonly EU EU;
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.EDeep EDeep;
}

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct LibMethod {
    [FieldOffset(0)] /*embed*/ public readonly PromotedShallowestSelection.lib_package.EWrap EWrap;
    [FieldOffset(0)] /*embed*/ internal ein2 ein2;
}

[StructLayout(LayoutKind.Explicit, Size = 24)] partial struct GV2a {
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.VHold VHold;
    [FieldOffset(16)] /*embed*/ public readonly EU EU;
}

[StructLayout(LayoutKind.Explicit, Size = 24)] partial struct GV2b {
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.VHold VHold;
    [FieldOffset(16)] /*embed*/ public readonly EU2 EU2;
}

[StructLayout(LayoutKind.Explicit, Size = 24)] partial struct GV2d {
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.VHold2 VHold2;
    [FieldOffset(16)] /*embed*/ public readonly EU2 EU2;
}

[StructLayout(LayoutKind.Explicit, Size = 24)] partial struct GV2c1 {
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.VHold VHold;
    [FieldOffset(16)] /*embed*/ public readonly ET ET;
}

[StructLayout(LayoutKind.Explicit, Size = 24)] partial struct GV2c2 {
    [FieldOffset(0)] /*embed*/ public PromotedShallowestSelection.lib_package.VHold2 VHold2;
    [FieldOffset(16)] /*embed*/ public readonly EU EU;
}

partial interface elemer {
    @string Elem();
}

internal static partial void elems(@string name, any v) {
    @string got = "none";
    var (e, ok) = v._<elemer>(ᐧ); if (ok) {
        got = e.Elem();
    }
    var t = reflect.TypeOf(v);
    @string s = fmt.Sprint(t.NumMethod());
    for (nint i = 0; i < t.NumMethod(); i++) {
        s += " "u8 + t.Method(i).Name;
    }
    fmt.Println(name, got, "|", s);
}

partial interface Namer {
    @string Name();
}

partial interface Bumper {
    void Bump();
}

internal static partial @string has(any v) {
    var (d, ok) = v._<lib.Decoder>(ᐧ); if (ok) {
        return d.Decode();
    }
    return "none";
}

partial struct LA {
    /*embed*/ public PromotedShallowestSelection.lib_package.Meta Meta;
    /*embed*/ public PromotedShallowestSelection.lib_package.Args Args;
}

partial struct LB {
    /*embed*/ public PromotedShallowestSelection.lib_package.Args Args;
    /*embed*/ public PromotedShallowestSelection.lib_package.Meta Meta;
}

partial struct LC {
    /*embed*/ public ж<PromotedShallowestSelection.lib_package.Args> Args;
    /*embed*/ public ж<PromotedShallowestSelection.lib_package.Meta> Meta;
}

partial struct LD {
    /*embed*/ public PromotedShallowestSelection.lib_package.Hidden Hidden;
    /*embed*/ public PromotedShallowestSelection.lib_package.OverArgs OverArgs;
    /*embed*/ public PromotedShallowestSelection.lib_package.Meta Meta;
}

partial struct LE {
    /*embed*/ public PromotedShallowestSelection.lib_package.Far Far;
    /*embed*/ public A A;
}

partial struct A {
    /*embed*/ public PromotedShallowestSelection.lib_package.GArgs GArgs;
}

partial struct LG {
    /*embed*/ public PromotedShallowestSelection.lib_package.Args Args;
    /*embed*/ public G G;
}

partial struct G {
    /*embed*/ public PromotedShallowestSelection.lib_package.Over2 Over2;
}

partial struct LH {
    /*embed*/ public PromotedShallowestSelection.lib_package.Args Args;
    /*embed*/ public PromotedShallowestSelection.lib_package.Over2Far Over2Far;
}

partial struct LF {
    /*embed*/ public LB LB;
    internal nint n;
}

internal static partial void main() {
    ref var s9 = ref heap<S9>(new S9(new Y(), Ꮡ(new D(new Gn<nint>()))), out var Ꮡs9);
    ref var t9 = ref heap<T9>(new T9(new Y(), Ꮡ(new D5(new L()))), out var Ꮡt9);
    ref var t0 = ref heap<T0>(new T0(Ꮡ(new Y()), new L()), out var Ꮡt0);
    fmt.Println("S9", has(s9), has(Ꮡs9), s9.Decode());
    fmt.Println("T9", has(t9), has(Ꮡt9), t9.Decode());
    fmt.Println("T0", has(t0), has(Ꮡt0), t0.Decode());
    lib.Decoder d = s9;
    fmt.Println(d.Decode());
    d = new S9жDecoder(Ꮡs9);
    fmt.Println(d.Decode());
    d = t9;
    fmt.Println(d.Decode());
    d = new T9жDecoder(Ꮡt9);
    fmt.Println(d.Decode());

    ref var p1 = ref heap<P1>(new P1(new Y(), Ꮡ(new M())), out var Ꮡp1);
    ref var p2 = ref heap<P2>(new P2(new lib.Direct(), Ꮡ(new M())), out var Ꮡp2);
    ref var p3 = ref heap<P3>(new P3(), out var Ꮡp3);
    ref var p4 = ref heap<P4>(new P4(), out var Ꮡp4);
    ref var p7 = ref heap<P7>(new P7(Ꮡ(new Y()), new M()), out var Ꮡp7);
    fmt.Println("P1", has(p1), has(Ꮡp1), p1.Decode());
    fmt.Println("P2", has(p2), has(Ꮡp2), p2.Direct.Decode());
    fmt.Println("P3", has(p3), has(Ꮡp3), p3.Direct.Decode());
    fmt.Println("P4", has(p4), has(Ꮡp4), p4.Wrap.Direct.Decode());
    fmt.Println("P5", has(new P5()), has(Ꮡ(new P5())));
    fmt.Println("P6", has(new P6()), has(Ꮡ(new P6())), new P6(Decode: 3).Decode);
    fmt.Println("P7", has(p7), has(Ꮡp7), p7.Decode());
    d = p1;
    fmt.Println(d.Decode());
    d = p2;
    fmt.Println(d.Decode());
    d = new P2жDecoder(Ꮡp2);
    fmt.Println(d.Decode());
    d = p4;
    fmt.Println(d.Decode());

    ref var wx = ref heap<WX>(out var Ꮡwx);
    wx = new WX();
    ref var wwd = ref heap<WWD>(out var Ꮡwwd);
    wwd = new WWD();
    fmt.Println("DirectLocal", has(new DirectLocal()), has(Ꮡ(new DirectLocal())));
    fmt.Println("WX", has(wx), has(Ꮡwx), wx.Decode());
    fmt.Println("WD", has(new WD()), has(Ꮡ(new WD())));
    fmt.Println("WWD", has(wwd), has(Ꮡwwd), wwd.Wrap.Direct.Decode());
    fmt.Println("OwnField", has(new OwnField()), has(Ꮡ(new OwnField())), new OwnField(Decode: 4).Decode);

    var a = new o1(Ꮡ(new lib.Box()), new mid());
    ref var b = ref heap<o2>(new o2(new lib.Box(), Ꮡ(new mid())), out var Ꮡb);
    ref var c = ref heap<o3>(new o3(Ꮡ(new lib.Box()), Ꮡ(new mid())), out var Ꮡc);
    a.Box.Bump();
    Ꮡb.of(o2.ᏑBox).Bump();
    c.Box.Bump();
    fmt.Println(a.Box.Value.Name(), b.Box.Name(), c.Box.Value.Name());
    fmt.Println(a.N, a.Box.N, a.mid.N, b.N, b.Box.N, b.mid.N, c.N, c.Box.N, c.mid.N);
    Namer n = a;
    Bumper bm = a;
    bm.Bump();
    fmt.Println(n.Name(), a.Box.N, a.mid.N);
    (n, bm) = (b, new o2жBumper(Ꮡb));
    bm.Bump();
    fmt.Println(n.Name(), b.Box.N, b.mid.N);
    (n, bm) = (new o3жNamer(Ꮡc), c);
    bm.Bump();
    fmt.Println(n.Name(), c.Box.N, c.mid.N);
    var (_, ok) = ((any)b)._<Bumper>(ᐧ);
    fmt.Println(ok);
    fmt.Println(lib.NewGen<nint>("g").Decode());

    elems("Tie2", new Tie2());
    elems("&Tie2", Ꮡ(new Tie2()));
    elems("Tie2P", new Tie2P(Ꮡ(new EU()), Ꮡ(new ein2())));
    elems("Tie2D", new Tie2D());
    elems("Tie2G", new Tie2G());
    elems("Field2", new Field2());
    elems("Method2", new Method2());
    elems("&Method2", Ꮡ(new Method2()));
    elems("LibField", new LibField());
    elems("LibMethod", new LibMethod());
    var f = new Field2();
    f.Elem = 3;
    var m = new Method2();
    fmt.Println(f.Elem, f.EU2.Elem(), m.Elem(), m.ein3.Elem, new Tie2().Kind());

    elems("GV2a", new GV2a());
    elems("GV2b", new GV2b());
    elems("GV2d", new GV2d());
    elems("GV2c1", new GV2c1());
    elems("GV2c2", new GV2c2());
    var g = new GV2b();
    g.Elem = 7;
    fmt.Println(g.Elem, g.EU2.Elem(), new GV2a().elem(), new GV2b().elem(), new GV2d().elem());

    var la = new LA(new lib.Meta(Label: "meta"), lib.NewArgs("args"));
    ref var lb = ref heap<LB>(new LB(lib.NewArgs("args"), new lib.Meta(Label: "meta")), out var Ꮡlb);
    ref var args = ref heap<lib.Args>(lib.NewArgs("args"), out var Ꮡargs);
    ref var lc = ref heap<LC>(new LC(Ꮡargs, Ꮡ(new lib.Meta(Label: "meta"))), out var Ꮡlc);
    var ld = new LD(lib.NewHidden("hidden"), (lib.OverArgs)lib.NewArgs("over"), new lib.Meta(Label: "meta"));
    var le = new LE(new lib.Far(Args: lib.NewArgs("far")), new A(new lib.GArgs(Label: "near", Count: 2)));
    ref var lf = ref heap<LF>(new LF(lb, 1), out var Ꮡlf);
    fmt.Println(la.Label, lb.Label, lc.Label, ld.Label, le.Label, lf.Label);
    fmt.Println(la.Args.Label, lb.Args.Label, lc.Args.Label, ld.Hidden.Label, ld.OverArgs.Label, le.Far.Label, lf.Args.Label);
    la.Label += "+"u8;
    (Ꮡlb.of(LB.ᏑLabel)).Value += "+"u8;
    var (pc, pf) = (Ꮡlc, Ꮡlf);
    pc.Label += "+"u8;
    (pf.of(LF.ᏑLabel)).Value += "+"u8;
    pf.Count++;
    fmt.Println(la.Meta.Label, lb.Meta.Label, lc.Meta.Label, lf.LB.Meta.Label, lf.LB.Args.Count, le.Count);

    var lg = new LG(lib.NewArgs("args"), new G(lib.NewOver2("over2")));
    ref var lh = ref heap<LH>(new LH(lib.NewArgs("args"), lib.NewOver2Far("over2far")), out var Ꮡlh);
    fmt.Println(lg.Label, lg.Args.Label, lg.G.Label, lh.Label, lh.Args.Label, lh.Over2Far.Label);
    lg.Label += "+"u8;
    (Ꮡlh.of(LH.ᏑLabel)).Value += "+"u8;
    fmt.Println(lg.Args.Label, lg.G.Label, lh.Args.Label, lh.Over2Far.Label);
}

} // end main_package
