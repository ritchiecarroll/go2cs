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
}

} // end main_package
