namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = PromotedForeignDepth.lib_package;
using PromotedForeignDepth;

partial class main_package {

partial struct IfaceTied {
    /*embed*/ public X X;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
}

partial struct IfaceTiedPointer {
    /*embed*/ public ж<X> X;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
}

partial struct Ptr {
    internal nint n;
}

public static @string Decode(this ref Ptr p) {
    p.n++;
    return "ptr";
}

partial struct IfaceTiedReceiver {
    /*embed*/ public Ptr Ptr;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
}

partial struct IfaceNearer {
    /*embed*/ public L2 L2;
    /*embed*/ public PromotedForeignDepth.lib_package.Decoder Decoder;
}

partial struct IfaceFarther {
    /*embed*/ public X X;
    /*embed*/ public WIface WIface;
}

partial struct IfaceTiedBelow {
    /*embed*/ public L2 L2;
    /*embed*/ public WIface WIface;
}

partial struct IfaceTiedInside {
    /*embed*/ public IfaceTied IfaceTied;
}

partial struct IfaceTiedAbroad {
    /*embed*/ public L2 L2;
    /*embed*/ public PromotedForeignDepth.lib_package.Coded Coded;
}

partial struct IfaceNearerAbroad {
    /*embed*/ public LX LX;
    /*embed*/ public PromotedForeignDepth.lib_package.Coded Coded;
}

partial struct Named {
}

public static @string String(this Named _) { return "named"; }

partial struct IfaceTiedString {
    /*embed*/ public Named Named;
    /*embed*/ public fmt_package.Stringer Stringer;
}

internal partial interface ranked_type /*dyn*/ {
    @string Decode();
}

internal static void ranked(@string name, any v) {
    var (d, ok) = v._<lib.Decoder>(ᐧ);
    var t = reflect.TypeOf(v);
    var (m, has) = t.MethodByName("Decode");
    @string kind = "other";
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<ranked_type>(out var _): {
        kind = "decoder";
        break;
    }}

    fmt.Print(name, " ", ok, " ", has, " ", t.NumMethod(), " ", kind);
    if (ok && has) {
        var r = reflect.ValueOf(v);
        var evalᴛ1 = d.Decode();
        var evalᴛ2 = r.MethodByName("Decode");
        var evalᴛ3 = evalᴛ2.Call(default);
        var evalᴛ4 = r.Method(m.Index);
        var evalᴛ5 = evalᴛ4.Call(default);
        fmt.Print(" ", evalᴛ1, " ", evalᴛ3[0], " ", evalᴛ5[0]);
    }
    fmt.Println();
}

internal static partial void interfaceTies() {
    ranked("IfaceTied", new IfaceTied(Decoder: new impl()));
    ranked("&IfaceTied", Ꮡ(new IfaceTied(Decoder: new impl())));
    ranked("IfaceTiedPointer", new IfaceTiedPointer(X: Ꮡ(new X()), Decoder: new impl()));
    ranked("&IfaceTiedReceiver", Ꮡ(new IfaceTiedReceiver(Decoder: new impl())));
    ranked("IfaceNearer", new IfaceNearer(Decoder: new impl()));
    ranked("&IfaceNearer", Ꮡ(new IfaceNearer(Decoder: new impl())));
    ranked("IfaceFarther", new IfaceFarther(WIface: new WIface(new impl())));
    ranked("&IfaceFarther", Ꮡ(new IfaceFarther(WIface: new WIface(new impl()))));
    ranked("IfaceTiedBelow", new IfaceTiedBelow(WIface: new WIface(new impl())));
    ranked("IfaceTiedInside", new IfaceTiedInside(new IfaceTied(Decoder: new impl())));
    ranked("IfaceTiedAbroad", new IfaceTiedAbroad(Coded: new lib.Coded(Decoder: new impl())));
    ranked("IfaceNearerAbroad", new IfaceNearerAbroad(Coded: new lib.Coded(Decoder: new impl())));
    ranked("lib.MixedTie", new lib.MixedTie(Decoder: new impl()));
    ranked("&lib.MixedTie", Ꮡ(new lib.MixedTie(Decoder: new impl())));
    ranked("lib.MixedNear", new lib.MixedNear(Decoder: new impl()));
    ranked("&lib.MixedNear", Ꮡ(new lib.MixedNear(Decoder: new impl())));
    fmt.Println(new IfaceTiedString(), new IfaceTiedString(Stringer: new Named()));
    var n = new IfaceNearer(Decoder: new impl());
    
    var nʗ1 = n;
    var f = nʗ1.Decode;
    fmt.Println(n.Decoder.Decode(), f(), ((Func<IfaceNearer, @string>)((p0) => p0.Decoder.Decode()))(n), n.X.Decode());
}

} // end main_package
