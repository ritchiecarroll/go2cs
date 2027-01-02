namespace go;

using fmt = fmt_package;
using lib = PromotedInterfaceDepth.lib_package;
using PromotedInterfaceDepth;

partial class main_package {

partial struct F /*global::go.PromotedInterfaceDepth.lib_package.Wrap*/;

// Go method set entry for 'F.Speak()', which Wrap promotes from an embedded field; F is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Speak(this F recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<F, lib.Wrap>(ref recvᴛ).Speaker.Speak();
partial struct G {
    /*embed*/ public F F;
}
partial struct H {
    /*embed*/ public G G;
}
partial struct P {
    /*embed*/ public ж<F> F;
}
partial struct HP {
    /*embed*/ public ж<G> G;
}
partial struct FF /*F*/;

// Go method set entry for 'FF.Speak()', which F promotes from an embedded field; FF is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Speak(this FF recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<FF, F>(ref recvᴛ).Speaker.Speak();
partial struct GF {
    /*embed*/ public FF FF;
}
partial struct L {
    /*embed*/ public PromotedInterfaceDepth.lib_package.Def Def;
}
partial struct LO {
    /*embed*/ public PromotedInterfaceDepth.lib_package.OverDef OverDef;
}
partial struct T {
    /*embed*/ public PromotedInterfaceDepth.lib_package.DefTwo DefTwo;
}
partial struct FT /*global::go.PromotedInterfaceDepth.lib_package.HasTwo*/;

// Go method set entry for 'FT.More()', which HasTwo promotes from an embedded field; FT is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint More(this FT recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<FT, lib.HasTwo>(ref recvᴛ).Two.More();

// Go method set entry for 'FT.Speak()', which HasTwo promotes from an embedded field; FT is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Speak(this FT recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<FT, lib.HasTwo>(ref recvᴛ).Two.Speak();
partial struct GT {
    /*embed*/ public FT FT;
    internal nint n;
}
partial struct over {
    /*embed*/ public F F;
}

internal static partial @string Speak(this over o) { return "over "u8 + o.F.Speaker.Speak(); }

partial struct OO {
    /*embed*/ internal over over;
}
partial struct Gen<X> {
    /*embed*/ public F F;
    internal X x;
}

internal static partial (@string, nint) both<T>(T x)
    where T : lib.Two
{
    x = x.ΔCopy();

    return (x.Speak(), x.More());
}

internal static partial void definedOver() {
    var w = new lib.Say(S: "w");
    ref var f = ref heap<F>(new F(new lib.Wrap(new lib_SayᴠSpeaker(w))), out var Ꮡf);
    ref var g = ref heap<G>(new G(f), out var Ꮡg);
    ref var h = ref heap<H>(out var Ꮡh);
    h = new H(g);
    ref var p = ref heap<P>(out var Ꮡp);
    p = new P(Ꮡf);
    ref var hp = ref heap<HP>(out var Ꮡhp);
    hp = new HP(Ꮡg);
    ref var gf = ref heap<GF>(out var Ꮡgf);
    gf = new GF(new FF(new lib.Wrap(new lib_SayᴠSpeaker(w))));
    ref var l = ref heap<L>(out var Ꮡl);
    l = new L(new lib.Def(new lib.Wrap(Speaker: new lib_SayᴠSpeaker(w))));
    ref var lo = ref heap<LO>(out var Ꮡlo);
    lo = new LO(new lib.OverDef(Def: new lib.Def(new lib.Wrap(Speaker: new lib_SayᴠSpeaker(w)))));
    ref var t = ref heap<T>(out var Ꮡt);
    t = new T(new lib.DefTwo(new lib.HasTwo(Two: w)));
    ref var gt = ref heap<GT>(out var Ꮡgt);
    gt = new GT(FT: new FT(new lib.HasTwo(w)));
    ref var oo = ref heap<OO>(out var Ꮡoo);
    oo = new OO(new over(f));
    ref var gen = ref heap<Gen<nint>>(out var Ꮡgen);
    gen = new Gen<nint>(F: f);
    fmt.Println(show<ж<G>, GжlibꓸSpeakerΔshape>(Ꮡg), show<ж<H>, HжlibꓸSpeakerΔshape>(Ꮡh), show<ж<P>, PжlibꓸSpeakerΔshape>(Ꮡp), show<ж<HP>, HPжlibꓸSpeakerΔshape>(Ꮡhp), show<ж<GF>, GFжlibꓸSpeakerΔshape>(Ꮡgf), show<ж<L>, LжlibꓸSpeakerΔshape>(Ꮡl), show<ж<LO>, LOжlibꓸSpeakerΔshape>(Ꮡlo), show<ж<T>, TжlibꓸSpeakerΔshape>(Ꮡt), show<ж<GT>, GTжlibꓸSpeakerΔshape>(Ꮡgt), show<ж<OO>, OOжlibꓸSpeakerΔshape>(Ꮡoo), show<ж<Gen<nint>>, GenжlibꓸSpeakerΔshape<nint>>(Ꮡgen), show<ж<F>, FжlibꓸSpeakerΔshape>(Ꮡf));
    fmt.Println(show<G, libꓸSpeakerΔshapeOf<G>>(g), show<H, libꓸSpeakerΔshapeOf<H>>(h), show<P, libꓸSpeakerΔshapeOf<P>>(p), show<HP, libꓸSpeakerΔshapeOf<HP>>(hp), show<GF, libꓸSpeakerΔshapeOf<GF>>(gf), show<L, libꓸSpeakerΔshapeOf<L>>(l), show<LO, libꓸSpeakerΔshapeOf<LO>>(lo), show<T, libꓸSpeakerΔshapeOf<T>>(t), show<GT, libꓸSpeakerΔshapeOf<GT>>(gt), show<OO, libꓸSpeakerΔshapeOf<OO>>(oo), show<Gen<nint>, libꓸSpeakerΔshapeOf<Gen<nint>>>(gen), show<F, libꓸSpeakerΔshapeOf<F>>(f));
    var (ᴛ1, ᴛ2) = both<TжTwoᴾ>(Ꮡt);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = both(gt);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(all<G, Gжall_PΔshape>(g), all<H, Hжall_PΔshape>(h), all<P, Pжall_PΔshape>(p), all<HP, HPжall_PΔshape>(hp), all<GF, GFжall_PΔshape>(gf), all<L, Lжall_PΔshape>(l), all<LO, LOжall_PΔshape>(lo), all<T, Tжall_PΔshape>(t), all<GT, GTжall_PΔshape>(gt), all<OO, OOжall_PΔshape>(oo), all<Gen<nint>, Genжall_PΔshape<nint>>(gen), all<F, Fжall_PΔshape>(f));
    var (pg, ph, pl) = (Ꮡg, Ꮡh, Ꮡlo);
    fmt.Println(pg.Speak(), ph.Speak(), pl.Speak(), ((Func<ж<G>, @string>)([GoWrapper("(*G).Speak")] (p0) => builtin.wrapperRecv(p0).Value.F.Speaker.Speak()))(pg), ((Func<G, @string>)((p0) => p0.F.Speaker.Speak()))(g), (Ꮡgt).More());
    lib.Speaker s = new GenжSpeaker<nint>(Ꮡgen);
    fmt.Println(s.Speak(), (Ꮡgen).Speak());
}

} // end main_package
