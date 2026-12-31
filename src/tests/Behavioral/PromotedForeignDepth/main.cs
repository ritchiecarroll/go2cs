namespace go;

using fmt = fmt_package;
using lib = PromotedForeignDepth.lib_package;
using lib2 = PromotedForeignDepth.lib2_package;
using PromotedForeignDepth;

partial class main_package {

partial struct WNear {
    /*embed*/ public PromotedForeignDepth.lib_package.Near Near;
}

partial struct ByValue {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public WNear WNear;
}

partial struct OtherOrder {
    /*embed*/ public WNear WNear;
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
}

partial struct PointerFar {
    /*embed*/ public ж<PromotedForeignDepth.lib_package.Far> Far;
    /*embed*/ public WNear WNear;
}

partial struct PointerNear {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public ж<WNear> WNear;
}

partial struct SecondPackage {
    /*embed*/ public PromotedForeignDepth.lib2_package.Z Z;
    /*embed*/ public WNear WNear;
}

partial struct Outer {
    /*embed*/ public ByValue ByValue;
}

partial struct Defined /*ByValue*/;

// Go method set entry for 'Defined.Decode()', which ByValue promotes from an embedded field; Defined is defined over it.
[global::go.GoPromoted(Depth = 4)] public static @string Decode(this Defined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined, ByValue>(ref recvᴛ).Decode();

partial struct DNear /*WNear*/;

// Go method set entry for 'DNear.Decode()', which WNear promotes from an embedded field; DNear is defined over it.
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this DNear recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DNear, WNear>(ref recvᴛ).Decode();

partial struct OverDefined {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public DNear DNear;
}

partial struct GNear<T> {
    /*embed*/ public PromotedForeignDepth.lib_package.Near Near;
    internal T v;
}

partial struct OverGeneric {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public GNear<nint> GNear;
}

partial struct OverPointerGeneric {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public ж<GNear<@string>> GNear;
}

partial struct OnlyGeneric {
    /*embed*/ public GNear<nint> GNear;
}

partial struct X {
    internal @string s;
}

public static @string Decode(this X _) { return "x"; }

partial struct L2 {
    /*embed*/ public X X;
}
partial struct LX {
    /*embed*/ public L2 L2;
}
partial struct L4 {
    /*embed*/ public LX LX;
}
partial struct L5 {
    /*embed*/ public L4 L4;
}

partial struct WDirect {
    /*embed*/ public PromotedForeignDepth.lib_package.Direct Direct;
}

partial struct DeepLocal {
    /*embed*/ public LX LX;
    /*embed*/ public WDirect WDirect;
}

partial struct NearLocal {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public LX LX;
}

partial struct impl {
}

internal static @string Decode(this impl _) { return "iface"; }

partial struct WIface {
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
}
partial struct WWIface {
    /*embed*/ public WIface WIface;
}

partial struct DeepIface {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public WWIface WWIface;
}

// Go method set entry for the promoted 'Decoder.Decode()' - selected through an interface embedded
// below a struct embed of DeepIface; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this DeepIface recvᴛ) => recvᴛ.Decoder.Decode();

partial struct WPNear {
    /*embed*/ public PromotedForeignDepth.lib_package.PNear PNear;
}

partial struct Pointers {
    /*embed*/ public PromotedForeignDepth.lib_package.PFar PFar;
    /*embed*/ public WPNear WPNear;
}

partial struct PointersThroughPointer {
    /*embed*/ public PromotedForeignDepth.lib_package.PFar PFar;
    /*embed*/ public ж<WPNear> WPNear;
}

partial struct WBNear {
    /*embed*/ public PromotedForeignDepth.lib_package.BNear BNear;
}

partial struct Boxes {
    /*embed*/ public PromotedForeignDepth.lib_package.BFar BFar;
    /*embed*/ public WBNear WBNear;
}

partial struct BoxOverLocal {
    /*embed*/ public PromotedForeignDepth.lib_package.BNear BNear;
    /*embed*/ public L5 L5;
}

partial struct BoxOverValue {
    /*embed*/ public PromotedForeignDepth.lib_package.BNear BNear;
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
}

partial struct LocalOverBox {
    /*embed*/ public PromotedForeignDepth.lib_package.BFar BFar;
    /*embed*/ public LX LX;
}

partial struct MidOverLocal {
    /*embed*/ public PromotedForeignDepth.lib2_package.Mid Mid;
    /*embed*/ public LX LX;
}

partial struct WMid {
    /*embed*/ public PromotedForeignDepth.lib2_package.Mid Mid;
}

partial struct MidOverFar {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public WMid WMid;
}

partial struct MidPOverLocal {
    /*embed*/ public PromotedForeignDepth.lib2_package.MidP MidP;
    /*embed*/ public L5 L5;
}

partial struct LocalOverMid {
    /*embed*/ public PromotedForeignDepth.lib2_package.MidFar MidFar;
    /*embed*/ public LX LX;
}

partial struct NearOverMid {
    /*embed*/ public PromotedForeignDepth.lib2_package.MidFar MidFar;
    /*embed*/ public PromotedForeignDepth.lib_package.Near Near;
}

partial struct Tied {
    /*embed*/ public PromotedForeignDepth.lib_package.Tie Tie;
    /*embed*/ public WDirect WDirect;
}
partial struct TiedPointer {
    /*embed*/ public ж<PromotedForeignDepth.lib_package.HiddenTie> HiddenTie;
    /*embed*/ public WDirect WDirect;
}
partial struct WWDirect {
    /*embed*/ public WDirect WDirect;
}
partial struct TiedShallower {
    /*embed*/ public PromotedForeignDepth.lib_package.Tie Tie;
    /*embed*/ public WWDirect WWDirect;
}
partial struct WTie {
    /*embed*/ public PromotedForeignDepth.lib_package.HiddenTie HiddenTie;
}
partial struct TiedBelow {
    /*embed*/ public WTie WTie;
    /*embed*/ public WWDirect WWDirect;
}
partial struct TiedOverLocal {
    /*embed*/ public PromotedForeignDepth.lib_package.HiddenTie HiddenTie;
    /*embed*/ public LX LX;
}
partial struct TiedInterfaces {
    /*embed*/ public WDirect WDirect;
    /*embed*/ public PromotedForeignDepth.lib_package.IfaceTie IfaceTie;
}
partial struct TiedDeep {
    /*embed*/ public PromotedForeignDepth.lib_package.DeepTie DeepTie;
    /*embed*/ public WWWDirect WWWDirect;
}
partial struct WWWDirect {
    /*embed*/ public WWDirect WWDirect;
}
partial struct TiedFurther {
    /*embed*/ public PromotedForeignDepth.lib2_package.Over Over;
    /*embed*/ public WWDirect WWDirect;
}
partial struct TiedMixed {
    /*embed*/ public PromotedForeignDepth.lib2_package.Mixed Mixed;
    /*embed*/ public LX LX;
}

partial struct OverTie {
    /*embed*/ public PromotedForeignDepth.lib_package.DeepTie DeepTie;
    /*embed*/ public WDirect WDirect;
}
partial struct DirectOverTie {
    /*embed*/ public PromotedForeignDepth.lib_package.Tie Tie;
    /*embed*/ public X X;
}
partial struct TieDeclared {
    /*embed*/ public PromotedForeignDepth.lib_package.TieOver TieOver;
    /*embed*/ public WDirect WDirect;
}

internal static partial void has(@string name, any v) {
    var (d, ok) = v._<lib.Decoder>(ᐧ);

    if (!ok) {
        fmt.Println(name, "is no Decoder");
        return;
    }

    fmt.Println(name, d.Decode());
}

internal static partial void show(@string name, lib.Decoder d, @string direct) {
    fmt.Println(name, d.Decode(), direct);
}

internal partial struct main_local /*dyn*/ {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public WNear WNear;
}

internal partial struct main_anon /*dyn*/ {
    /*embed*/ public PromotedForeignDepth.lib_package.Far Far;
    /*embed*/ public WNear WNear;
}

internal static partial void main() {
    ref var v = ref heap(new ByValue(), out var Ꮡv);
    var evalᴛ1 = v.WNear.Near.Decode();
    show("ByValue", v, evalᴛ1);
    show("&ByValue", new ByValueжDecoder(Ꮡv), (Ꮡv).Value.WNear.Near.Decode());
    fmt.Println("assert", ((any)v)._<lib.Decoder>().Decode(), ((any)(Ꮡv))._<lib.Decoder>().Decode());
    var vʗ1 = v;
    var recvʗ1 = v;
    var f = [GoWrapper("near0.Decode-fm", "PromotedForeignDepth/lib")] () => recvʗ1.WNear.Near.Decode();
    var g = ((Func<ByValue, @string>)((p0) => p0.WNear.Near.Decode()));
    fmt.Println("method value", f(), "method expression", g(v));

    show("OtherOrder", new OtherOrder(), new OtherOrder().WNear.Near.Decode());
    ref var pf = ref heap<PointerFar>(new PointerFar(Far: Ꮡ(new lib.Far())), out var Ꮡpf);
    var evalᴛ2 = pf.WNear.Near.Decode();
    show("PointerFar", pf, evalᴛ2);
    show("&PointerFar", new PointerFarжDecoder(Ꮡpf), pf.WNear.Near.Decode());
    ref var pn = ref heap<PointerNear>(new PointerNear(WNear: Ꮡ(new WNear())), out var Ꮡpn);
    var evalᴛ3 = pn.WNear.Value.Near.Decode();
    show("PointerNear", pn, evalᴛ3);
    show("&PointerNear", new PointerNearжDecoder(Ꮡpn), pn.WNear.Value.Near.Decode());
    show("SecondPackage", new SecondPackage(), new SecondPackage().WNear.Near.Decode());
    show("Outer", new Outer(), new Outer().ByValue.WNear.Near.Decode());
    show("Defined", new Defined(new ByValue()), new Defined(new ByValue()).WNear.Near.Decode());
    show("OverDefined", new OverDefined(), new OverDefined().DNear.Near.Decode());
    show("OverGeneric", new OverGeneric(), new OverGeneric().GNear.Near.Decode());
    var pg = new OverPointerGeneric(GNear: Ꮡ(new GNear<@string>()));
    show("OverPointerGeneric", pg, pg.GNear.Value.Near.Decode());
    show("OnlyGeneric", new OnlyGeneric(), new OnlyGeneric().GNear.Near.Decode());
    show("local", new main_local(), new main_local().WNear.Near.Decode());
    var anon = new main_anon();
    show("anonymous", anon, anon.Decode());

    show("DeepLocal", new DeepLocal(), new DeepLocal().WDirect.Direct.Decode());
    show("NearLocal", new NearLocal(), new NearLocal().Decode());
    ref var di = ref heap<DeepIface>(new DeepIface(WWIface: new WWIface(new WIface(new impl()))), out var Ꮡdi);
    var evalᴛ4 = di.Decode();
    show("DeepIface", di, evalᴛ4);
    show("&DeepIface", new DeepIfaceжDecoder(Ꮡdi), di.Decode());

    ref var ps = ref heap(new Pointers(), out var Ꮡps);
    show("&Pointers", new PointersжDecoder(Ꮡps), ps.Decode());
    var (_, isDecoder) = ((any)ps)._<lib.Decoder>(ᐧ);
    fmt.Println("Pointers by value is a Decoder:", isDecoder);
    ref var pp = ref heap<PointersThroughPointer>(new PointersThroughPointer(WPNear: Ꮡ(new WPNear())), out var Ꮡpp);
    var evalᴛ5 = pp.WPNear.Decode();
    show("PointersThroughPointer", pp, evalᴛ5);
    show("&PointersThroughPointer", new PointersThroughPointerжDecoder(Ꮡpp), pp.WPNear.Decode());
    ref var bx = ref heap(new Boxes(), out var Ꮡbx);
    show("&Boxes", new BoxesжDecoder(Ꮡbx), Ꮡbx.Decode());
    ref var bl = ref heap(new BoxOverLocal(), out var Ꮡbl);
    show("&BoxOverLocal", new BoxOverLocalжDecoder(Ꮡbl), Ꮡbl.Decode());
    ref var bv = ref heap(new BoxOverValue(), out var Ꮡbv);
    show("&BoxOverValue", new BoxOverValueжDecoder(Ꮡbv), Ꮡbv.Decode());
    ref var lb = ref heap(new LocalOverBox(), out var Ꮡlb);
    show("&LocalOverBox", new LocalOverBoxжDecoder(Ꮡlb), lb.Decode());

    show("MidOverLocal", new MidOverLocal(), new MidOverLocal().Mid.Direct.Decode());
    show("MidOverFar", new MidOverFar(), new MidOverFar().WMid.Mid.Direct.Decode());
    ref var mp = ref heap(new MidPOverLocal(), out var Ꮡmp);
    show("&MidPOverLocal", new MidPOverLocalжDecoder(Ꮡmp), mp.Decode());
    show("LocalOverMid", new LocalOverMid(), new LocalOverMid().Decode());
    show("NearOverMid", new NearOverMid(), new NearOverMid().Near.Decode());

    has("Tied", new Tied());
    has("&Tied", Ꮡ(new Tied()));
    has("TiedPointer", new TiedPointer());
    has("&TiedPointer", Ꮡ(new TiedPointer()));
    has("TiedShallower", new TiedShallower());
    has("&TiedBelow", Ꮡ(new TiedBelow()));
    has("TiedOverLocal", new TiedOverLocal());
    has("TiedInterfaces", new TiedInterfaces());
    has("TiedDeep", new TiedDeep());
    has("TiedFurther", new TiedFurther());
    has("&TiedMixed", Ꮡ(new TiedMixed()));
    show("OverTie", new OverTie(), new OverTie().WDirect.Direct.Decode());
    show("DirectOverTie", new DirectOverTie(), new DirectOverTie().Decode());
    show("TieDeclared", new TieDeclared(), new TieDeclared().TieOver.Decode());

    ref var t = ref heap(new lib2.Third(), out var Ꮡt);
    var evalᴛ6 = t.Direct.Decode();
    show("Third", new lib2_ThirdᴠDecoder(t), evalᴛ6);
    show("&Third", new lib2_ThirdжDecoder(Ꮡt), t.Direct.Decode());
    ref var tp = ref heap<lib2.ThirdPointer>(new lib2.ThirdPointer(Direct: Ꮡ(new lib.Direct())), out var Ꮡtp);
    show("&ThirdPointer", new lib2_ThirdPointerжDecoder(Ꮡtp), tp.Direct.Value.Decode());
    ref var tf = ref heap<lib2.ThirdFarPointer>(new lib2.ThirdFarPointer(Far: Ꮡ(new lib.Far())), out var Ꮡtf);
    show("&ThirdFarPointer", new lib2_ThirdFarPointerжDecoder(Ꮡtf), tf.Direct.Decode());
    ref var tm = ref heap(new lib2.ThirdMethod(), out var Ꮡtm);
    show("&ThirdMethod", new lib2_ThirdMethodжDecoder(Ꮡtm), tm.Decode());
    ref var tb = ref heap(new lib2.ThirdBox(), out var Ꮡtb);
    show("&ThirdBox", new lib2_ThirdBoxжDecoder(Ꮡtb), Ꮡtb.Decode());
    ref var ti = ref heap<lib2.ThirdInterface>(new lib2.ThirdInterface(Decoder: new impl()), out var Ꮡti);
    show("&ThirdInterface", new lib2_ThirdInterfaceжDecoder(Ꮡti), ti.Decoder.Decode());
    ref var th = ref heap(new lib2.ThirdHidden(), out var Ꮡth);
    show("&ThirdHidden", new lib2_ThirdHiddenжDecoder(Ꮡth), th.Decode());
    ref var tu = ref heap(new lib2.ThirdFurther(), out var Ꮡtu);
    show("&ThirdFurther", new lib2_ThirdFurtherжDecoder(Ꮡtu), tu.Third.Direct.Decode());
    ref var td = ref heap(new lib2.ThirdDefined(), out var Ꮡtd);
    show("&ThirdDefined", new lib2_ThirdDefinedжDecoder(Ꮡtd), td.Direct.Decode());
    ref var tg = ref heap(new lib2.ThirdGeneric<nint>(), out var Ꮡtg);
    show("&ThirdGeneric", new lib2_ThirdGenericжDecoder(Ꮡtg), tg.Direct.Decode());

    generics();
    interfaceTies();
    definedTies();
    twoNames();
    recorded();
    twoPointers();
}

} // end main_package
