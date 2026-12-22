global using IP2 = go.ForeignAliasPointerEmbed.impl_package.Plain;
global using BB = go.bytes_package.Buffer;

namespace go;

using bytes = bytes_package;
using fmt = fmt_package;
using Δio = io_package;
using impl = ForeignAliasPointerEmbed.impl_package;
using mid = ForeignAliasPointerEmbed.mid_package;
using ForeignAliasPointerEmbed;

partial class main_package {

partial struct WM {
    /*embed*/ public ж<midꓸIP> IP;
}

partial struct WMB {
    /*embed*/ public ж<midꓸIB> IB;
}

partial struct WMV {
    /*embed*/ public midꓸIP IP;
}

partial struct WA {
    /*embed*/ public ж<IP2> IP2;
}

partial struct WS {
    /*embed*/ public ж<BB> BB;
}

partial struct WN {
    public ж<IP> IP;
    /*embed*/ public ж<ForeignAliasPointerEmbed.impl_package.Box<nint>> Box;
}

internal static partial void reexportArm() {
    var wm = new WM(Ꮡ(new midꓸIP(N: 1)));
    Getter g = wm;
    Setter s = wm;
    Valer v = wm;
    s.Set(11);
    fmt.Println(g.Get(), v.Val(), wm.Get(), wm.IP.N);

    var wmb = new WMB(Ꮡ(new midꓸIB(V: 2)));
    (g, s, v) = (wmb, wmb, wmb);
    s.Set(12);
    fmt.Println(g.Get(), v.Val(), wmb.Get(), wmb.IB.V);

    var wmv = Ꮡ(new WMV());
    (g, s, v) = (new WMVжGetter(wmv), new WMVжSetter(wmv), new WMVжValer(wmv));
    s.Set(13);
    fmt.Println(g.Get(), v.Val(), wmv.of(WMV.ᏑIP).Get(), wmv.IP.N);

    var wa = new WA(Ꮡ(new IP2(N: 3)));
    (g, s, v) = (wa, wa, wa);
    s.Set(14);
    fmt.Println(g.Get(), v.Val(), wa.Get(), wa.IP2.N);

    var ws = new WS(Ꮡ(new BB()));
    Δio.Writer w = ws;
    var (n, err) = w.Write(slice<byte>("abc"u8));
    fmt.Println(n, err, ws.Len(), ws.String());

    var wn = new WN(Ꮡ(new IP(N: 4)), Ꮡ(new impl.Box<nint>(V: 5)));
    (g, s) = (wn, wn);
    s.Set(15);
    fmt.Println(g.Get(), wn.Box.Value.Get(), wn.IP.N);
}

} // end main_package
