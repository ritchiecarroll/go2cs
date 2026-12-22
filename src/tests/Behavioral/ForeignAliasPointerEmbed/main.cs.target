global using IB = go.ForeignAliasPointerEmbed.impl_package.Box<nint>;
global using IP = go.ForeignAliasPointerEmbed.impl_package.Plain;

namespace go;

using fmt = fmt_package;
using impl = ForeignAliasPointerEmbed.impl_package;
using ForeignAliasPointerEmbed;

partial class main_package {

partial interface Getter {
    nint Get();
}

partial interface Setter {
    void Set(nint _);
}

partial interface Valer {
    nint Val();
}

partial struct W {
    /*embed*/ public ж<IB> IB;
}

partial struct WP {
    /*embed*/ public ж<IP> IP;
}

partial struct WV {
    /*embed*/ public IB IB;
}

partial struct WPV {
    /*embed*/ public IP IP;
}

partial struct WV0 {
    /*embed*/ public ForeignAliasPointerEmbed.impl_package.Box<nint> Box;
}

partial struct WPV0 {
    /*embed*/ public ForeignAliasPointerEmbed.impl_package.Plain Plain;
}

internal static partial void main() {
    var w = new W(Ꮡ(new IB(V: 2)));
    Getter g = w;
    Setter s = w;
    s.Set(6);
    var evalᴛ1 = g.Get();
    var evalᴛ2 = w.Get();
    var evalᴛ3 = w.Self();
    var evalᴛ4 = w.IB.Value.Val();
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3.V, w.V, evalᴛ4, w.IB.V);

    var wp = new WP(Ꮡ(new IP(N: 3)));
    Getter gp = wp;
    Setter sp = wp;
    Valer vp = wp;
    sp.Set(7);
    fmt.Println(gp.Get(), vp.Val(), wp.N);

    var wv = Ꮡ(new WV());
    Setter sv = new WVжSetter(wv);
    Getter gv = new WVжGetter(wv);
    sv.Set(9);
    fmt.Println(gv.Get(), wv.Value.IB.Val(), wv.V);

    var wpv = Ꮡ(new WPV());
    Setter spv = new WPVжSetter(wpv);
    Valer vpv = wpv.Value;
    spv.Set(4);
    fmt.Println(wpv.of(WPV.ᏑIP).Get(), vpv.Val(), wpv.N);

    var wv0 = Ꮡ(new WV0());
    Setter sv0 = new WV0жSetter(wv0);
    Valer vv0 = new WV0жValer(wv0);
    sv0.Set(5);
    var wpv0 = Ꮡ(new WPV0());
    Setter spv0 = new WPV0жSetter(wpv0);
    Valer vpv0 = new WPV0жValer(wpv0);
    spv0.Set(8);
    fmt.Println(vv0.Val(), wv0.of(WV0.ᏑBox).Get(), vpv0.Val(), wpv0.of(WPV0.ᏑPlain).Get());

    reexportArm();
}

} // end main_package
